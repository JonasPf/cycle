// Package loop implements cycle's bounded produce → gate → verify → fix loop
// and the stdout log. See specs/concepts-and-loop.html and specs/behavior.html.
package loop

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"cycle/internal/agent"
	"cycle/internal/config"
	"cycle/internal/prompt"
	"cycle/internal/verdict"
)

// Exit codes per specs/behavior.html#outcomes.
const (
	ExitPass    = 0
	ExitError   = 1
	ExitBlocked = 2
)

// Run executes a full cycle run, streaming the log to out, and returns the
// process exit code.
func Run(cfg *config.Config, out io.Writer) int {
	ag, err := agent.New(cfg.Agent)
	if err != nil {
		return fail(out, err.Error())
	}

	workerTmpl, err := os.ReadFile(cfg.WorkerPath)
	if err != nil {
		return fail(out, fmt.Sprintf("cannot read worker prompt: %v", err))
	}
	verifierTmpl, err := os.ReadFile(cfg.VerifierPath)
	if err != nil {
		return fail(out, fmt.Sprintf("cannot read verifier prompt: %v", err))
	}
	fixerTmpl := workerTmpl
	if cfg.FixerPath != "" {
		fixerTmpl, err = os.ReadFile(cfg.FixerPath)
		if err != nil {
			return fail(out, fmt.Sprintf("cannot read fixer prompt: %v", err))
		}
	}

	// Agent CLI must be on PATH before any step runs.
	if _, err := exec.LookPath(ag.Binary()); err != nil {
		return fail(out, fmt.Sprintf("agent %q not found on PATH", ag.Binary()))
	}

	writeHeader(out, cfg)

	// Worker · produce (runs exactly once).
	section(out, "worker · produce")
	producePrompt := prompt.Render(string(workerTmpl), vars(cfg.Task, ""))
	if code, ok := runStep(out, ag, producePrompt, cfg.WorkerModelResolved()); !ok {
		return code
	}

	fixesUsed := 0
	for round := 1; ; round++ {
		// Gate (when configured) runs before every verify.
		issues := ""
		gateRed := false
		if cfg.Gate != "" {
			section(out, fmt.Sprintf("gate (round %d)", round))
			gout, gexit, runErr := runGate(cfg.Gate)
			if runErr != nil {
				return fail(out, fmt.Sprintf("gate command could not be executed: %v", runErr))
			}
			fmt.Fprintf(out, "$ %s\n%s", cfg.Gate, ensureNL(gout))
			if gexit == 0 {
				fmt.Fprintf(out, "OK  (exit 0)\n\n")
			} else {
				fmt.Fprintf(out, "FAIL  (exit %d)\nverifier skipped — gate red\n\n", gexit)
				gateRed = true
				issues = gout
			}
		}

		reason := ""
		if !gateRed {
			// Verify.
			section(out, fmt.Sprintf("verify (round %d)", round))
			verifyPrompt := prompt.Render(string(verifierTmpl), vars(cfg.Task, ""))
			vout, ok := runStepOut(out, ag, verifyPrompt, cfg.VerifierModelResolved())
			if !ok {
				return fail(out, "agent step failed")
			}
			v, parsed := verdict.Parse(vout)
			if !parsed {
				return fail(out, "no VERDICT: line in verifier output")
			}
			if v.Pass {
				return pass(out, round, fixesUsed)
			}
			issues = vout
			reason = v.Reason
		} else {
			reason = firstLine(issues, "gate command failed")
		}

		// The check failed (red gate or verify FAIL): fix or block.
		if fixesUsed >= cfg.MaxFixes {
			return blocked(out, reason)
		}
		fixesUsed++
		section(out, fmt.Sprintf("worker · fix %d/%d", fixesUsed, cfg.MaxFixes))
		fixPrompt := prompt.Render(string(fixerTmpl), vars(cfg.Task, issues))
		if code, ok := runStep(out, ag, fixPrompt, cfg.FixerModelResolved()); !ok {
			return code
		}
	}
}

// runStep runs an agent step, logs its prompt and output, and reports success.
// On agent failure it logs the output and returns (ExitError, false).
func runStep(out io.Writer, ag agent.Agent, rendered, model string) (int, bool) {
	if _, ok := runStepOut(out, ag, rendered, model); !ok {
		return fail(out, "agent step exited non-zero"), false
	}
	return 0, true
}

// runStepOut is runStep but returns the captured agent output for parsing.
func runStepOut(out io.Writer, ag agent.Agent, rendered, model string) (string, bool) {
	fmt.Fprintf(out, "prompt> %s\n", indent(rendered))
	output, err := ag.Run(rendered, model)
	fmt.Fprintf(out, "agent > %s\n\n", indent(output))
	if err != nil {
		return output, false
	}
	return output, true
}

func runGate(cmd string) (output string, exitCode int, err error) {
	c := exec.Command("sh", "-c", cmd)
	out, runErr := c.CombinedOutput()
	if runErr != nil {
		var ee *exec.ExitError
		if errors.As(runErr, &ee) {
			return string(out), ee.ExitCode(), nil
		}
		return string(out), -1, runErr
	}
	return string(out), 0, nil
}

func writeHeader(out io.Writer, cfg *config.Config) {
	fmt.Fprintf(out, "cycle  agent=%s  gate=%s  max-fixes=%d\n",
		cfg.Agent, gateDisp(cfg.Gate), cfg.MaxFixes)
	fmt.Fprintf(out, "models: worker=%s verifier=%s fixer=%s\n",
		modelDisp(cfg.WorkerModelResolved()),
		modelDisp(cfg.VerifierModelResolved()),
		modelDisp(cfg.FixerModelResolved()))
	fmt.Fprintf(out, "task: %s\n\n", cfg.Task)
}

func vars(task, issues string) map[string]string {
	return map[string]string{"TASK": task, "ISSUES": issues}
}

func section(out io.Writer, title string) {
	const width = 44
	bar := strings.Repeat("─", max(0, width-len([]rune(title))-4))
	fmt.Fprintf(out, "── %s ──%s\n", title, bar)
}

func pass(out io.Writer, round, fixes int) int {
	suffix := ""
	if fixes > 0 {
		suffix = fmt.Sprintf(", after %d fix%s", fixes, plural(fixes))
	}
	fmt.Fprintf(out, "outcome: pass  (verify passed on round %d%s)\n", round, suffix)
	return ExitPass
}

func blocked(out io.Writer, reason string) int {
	fmt.Fprintf(out, "outcome: blocked  (%s)\n", reason)
	return ExitBlocked
}

func fail(out io.Writer, reason string) int {
	fmt.Fprintf(out, "outcome: error  (%s)\n", reason)
	return ExitError
}

func gateDisp(g string) string {
	if g == "" {
		return "(none)"
	}
	return fmt.Sprintf("%q", g)
}

func modelDisp(m string) string {
	if m == "" {
		return "default"
	}
	return m
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "es"
}

func firstLine(s, fallback string) string {
	for _, l := range strings.Split(s, "\n") {
		if t := strings.TrimSpace(l); t != "" {
			return t
		}
	}
	return fallback
}

func ensureNL(s string) string {
	if s == "" || strings.HasSuffix(s, "\n") {
		return s
	}
	return s + "\n"
}

// indent renders multi-line agent text/prompts with a hanging indent so the log
// stays readable.
func indent(s string) string {
	return strings.ReplaceAll(strings.TrimRight(s, "\n"), "\n", "\n         ")
}
