# cycle

A bounded **produce → gate → verify → fix** loop for coding agents.

`cycle` runs one piece of work to a verified conclusion by chaining two LLM
roles — a **worker** that does the work and a **verifier** that judges it — and
looping the verifier's complaints back into the worker (or an optional dedicated
**fixer**) until the verifier is satisfied or a fix budget is exhausted. An
optional deterministic **gate** (lint/build/test) runs between every worker run
and the verifier, so mechanical failures are caught objectively before an LLM is
asked to judge semantics.

It makes no assumptions about project layout or version control and operates
purely on the files in the current working directory. The full specification
lives in [`specs/`](specs/index.html).

```
worker (produce)              # runs once
gate?  → verify               # verify #1
  PASS            → outcome = pass        (exit 0)
  FAIL, fixes < N → worker (fix); repeat (gate? → verify)
  FAIL, fixes = N → outcome = blocked     (exit 2)
```

## Install / build

Requires Go 1.26+.

```sh
make build      # produces ./cycle
# or
go build -o cycle .
```

The selected agent CLI (`pi` or `claude`) must be installed and on `PATH`.

## Quick start

Ready-to-use prompt pairs live in [`examples/`](examples/) — a `code/` pair
(worker, verifier, optional fixer) and a `doc/` pair, each with sample
invocations. The walkthrough below builds the same idea from scratch.

Write two prompt files. A single worker prompt serves both the produce and fix
runs — `{{ISSUES}}` is empty on the first run and populated on later ones:

`work.md`

```
Do the task below.

Task: {{TASK}}

If issues are listed below, address them; otherwise produce the work.
{{ISSUES}}
```

`verify.md`

```
Judge the working directory against the task. Do NOT edit any files.

Task: {{TASK}}

Reason briefly, then end with exactly one line:
  VERDICT: PASS
or
  VERDICT: FAIL
followed by an ISSUES: bullet list of what to fix.
```

Run the loop:

```sh
cycle --agent claude --worker work.md --verifier verify.md --max-fixes 3 \
      --task "Add a /health endpoint returning 200 OK"
```

Add a deterministic gate (lint/build/test) that runs before every verify; a
non-zero exit skips the verifier and spends one fix:

```sh
cycle --agent claude --worker work.md --verifier verify.md --max-fixes 3 \
      --gate "make check" --task "Add a /health endpoint"
```

## CLI

```
cycle --agent pi|claude --worker FILE --verifier FILE --max-fixes N
      [--fixer FILE] [--gate "CMD"] [--task "STRING"] [--model NAME]
      [--worker-model NAME] [--verifier-model NAME] [--fixer-model NAME]

cycle --help        # usage summary, exit 0
cycle --version     # version string, exit 0
```

| Flag | Required | Meaning |
| --- | --- | --- |
| `--agent` | yes | Agent adapter: `pi` or `claude`. No default. |
| `--worker` | yes | Worker prompt; drives produce and (absent `--fixer`) fix runs. |
| `--verifier` | yes | Verifier prompt; must end in a `VERDICT: PASS\|FAIL` line. |
| `--max-fixes` | yes | Max fix runs (integer ≥ 0). `0` = produce-and-verify-once. |
| `--fixer` | no | Override prompt for fix runs (default: the worker prompt). |
| `--gate` | no | Command run before every verify; non-zero exit spends one fix. |
| `--task` | no | Context injected into all prompts via `{{TASK}}`. |
| `--model` | no | Model for every step unless overridden. |
| `--worker-model` / `--verifier-model` / `--fixer-model` | no | Per-step model; each falls back to `--model`, then the agent default. |

### Prompt placeholders

* `{{TASK}}` — the `--task` string (empty if omitted), in all prompts.
* `{{ISSUES}}` — empty on the produce run; on a fix run, the failing verifier
  verdict (or the red gate's output). Unknown `{{…}}` tokens are left verbatim
  and single braces in code/JSON are untouched.

### Verdict contract

The verifier's output is scanned for the **last** line matching
`VERDICT: PASS|FAIL` (case-insensitive; leading whitespace and markdown markers
like `*`/`#`/`>` are tolerated). On `FAIL`, the following `ISSUES:` bullet list
is captured for the fixer and its first item becomes the reason. Output with no
`VERDICT:` line is an error.

## Exit codes

| Code | Outcome | When |
| --- | --- | --- |
| `0` | **pass** | A verify returned PASS within the fix budget (also `--help`/`--version`). |
| `2` | **blocked** | The fix budget was exhausted and the final check still failed. |
| `1` | **error** | Bad arguments, an unreadable prompt, the agent CLI missing from `PATH`, a step's non-zero exit, an unrunnable gate, or an unparseable verdict. |

Every run prints a final `outcome:` line with a one-line reason. Because exit `0`
is shared by a pass and `--help`/`--version` (which print no `outcome:` line),
callers that must distinguish a verified run should key on the `outcome:` line.

The entire run streams to **stdout** as one human-readable log: a resolved-config
header, each step's rendered prompt and full agent output, gate results, and the
final outcome. There is no on-disk transcript and no token/duration accounting.

## Development

```sh
make test    # builds the binary, runs unit + e2e tests (none skipped)
make lint    # golangci-lint
make check   # lint + test (the CI gate)
```

Unit tests cover the pure logic (verdict parsing, placeholder substitution,
model resolution, argument validation). The end-to-end suite drives the built
binary against a deterministic stub agent, asserting observable behaviour — exit
codes, the final `outcome:` line, and key log markers — never internal
structure.
