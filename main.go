// Command cycle runs one piece of work to a verified conclusion through a
// bounded produce → gate → verify → fix loop. See specs/ for the full
// specification.
package main

import (
	"fmt"
	"os"

	"cycle/internal/config"
	"cycle/internal/loop"
)

// version is the program's semantic version, printed by --version.
const version = "1.0.0"

const usage = `cycle — a bounded produce → gate → verify → fix loop for coding agents.

Usage:
  cycle --agent pi|claude --worker FILE --verifier FILE --max-fixes N
        [--fixer FILE] [--gate "CMD"] [--task "STRING"] [--model NAME]
        [--worker-model NAME] [--verifier-model NAME] [--fixer-model NAME]

  cycle --help        Show this help and exit 0.
  cycle --version     Print the version and exit 0.

Required:
  --agent pi|claude   Agent adapter that executes each step.
  --worker FILE       Worker prompt; drives produce and (absent --fixer) fix runs.
  --verifier FILE     Verifier prompt; must emit a trailing VERDICT: PASS|FAIL line.
  --max-fixes N       Max fix runs (integer >= 0). 0 = produce-and-verify-once.

Optional:
  --fixer FILE        Override prompt for fix runs (default: the worker prompt).
  --gate "CMD"        Deterministic command run before every verify; non-zero exit
                      skips the verifier and spends one fix.
  --task "STRING"     Context injected into all prompts via {{TASK}}.
  --model NAME        Model for every step unless overridden.
  --worker-model,     Per-step model overrides; each falls back to --model, then
  --verifier-model,   to the agent's own default.
  --fixer-model NAME

Exit codes:
  0  pass     a verify returned PASS within the fix budget (also --help/--version)
  2  blocked  the fix budget was exhausted and the final check still failed
  1  error    bad arguments, missing prompt/agent, a failed step, or a bad verdict`

func main() {
	cfg, action, err := config.Parse(os.Args[1:])
	switch {
	case err != nil:
		fmt.Fprintf(os.Stderr, "cycle: %v\n", err)
		fmt.Fprintln(os.Stderr, "run 'cycle --help' for usage")
		fmt.Fprintf(os.Stderr, "outcome: error  (%v)\n", err)
		os.Exit(loop.ExitError)
	case action == config.ActionHelp:
		fmt.Println(usage)
		os.Exit(0)
	case action == config.ActionVersion:
		fmt.Printf("cycle %s\n", version)
		os.Exit(0)
	}

	os.Exit(loop.Run(cfg, os.Stdout))
}
