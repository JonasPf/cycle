# Example prompts

Ready-to-use prompt pairs for `cycle`. Each pair uses the placeholder contract
(`{{TASK}}`, `{{ISSUES}}`) and the verdict contract (`VERDICT: PASS|FAIL` with an
`ISSUES:` list). Copy them, adjust the wording to your project, and point
`cycle` at them.

Build the binary first (`make build`), and make sure your chosen agent CLI
(`pi` or `claude`) is on `PATH`.

## `code/` — implement or change code

A worker that implements a task, a verifier that reviews it, and an optional
fixer for repair-specific instructions.

Implement a feature, letting the verifier drive up to 3 fix rounds:

```sh
cycle --agent claude \
      --worker   examples/code/worker.md \
      --verifier examples/code/verifier.md \
      --max-fixes 3 \
      --task "Add a GET /health endpoint that returns 200 and a JSON {\"status\":\"ok\"} body, with a test."
```

Add a deterministic gate so build/test failures are caught before the LLM
reviewer and feed straight into a fix round:

```sh
cycle --agent claude \
      --worker   examples/code/worker.md \
      --verifier examples/code/verifier.md \
      --gate "make check" \
      --max-fixes 4 \
      --task "Add a GET /health endpoint returning 200 OK, with a test."
```

Use the dedicated fixer prompt for fix runs (produce still uses the worker), and
give the reviewer a cheaper model than the worker:

```sh
cycle --agent claude \
      --worker   examples/code/worker.md \
      --verifier examples/code/verifier.md \
      --fixer    examples/code/fixer.md \
      --worker-model claude-opus-4-8 \
      --verifier-model claude-haiku-4-5 \
      --max-fixes 3 \
      --task "Refactor the auth middleware to share one token parser; keep all tests green."
```

## `doc/` — author or revise a document

The same loop applied to writing — proof that `cycle` is not code-specific.

```sh
cycle --agent claude \
      --worker   examples/doc/worker.md \
      --verifier examples/doc/verifier.md \
      --max-fixes 2 \
      --task "Write CONTRIBUTING.md: how to build, run the tests, and open a PR for this repo."
```

## Reading the result

`cycle` streams the whole run to stdout and ends with an `outcome:` line:

- `outcome: pass` — exit `0`, the verifier was satisfied within the budget.
- `outcome: blocked` — exit `2`, the fix budget ran out and the last check still
  failed; the reason is the last unresolved issue.
- `outcome: error` — exit `1`, a precondition failed (bad args, missing prompt
  or agent, a failed step, or an unparseable verdict).

`cycle` never touches version control — inspect the working-directory changes and
commit or discard them yourself.
