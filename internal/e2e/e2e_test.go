package e2e

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Built once in TestMain; absolute paths to the cycle binary and the directory
// holding the stub installed under the agent name "pi".
var (
	cycleBin string
	stubDir  string
)

func TestMain(m *testing.M) {
	tmp, err := os.MkdirTemp("", "cycle-e2e-bin")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(tmp)

	cycleBin = filepath.Join(tmp, "cycle")
	if err := goBuild(cycleBin, "cycle"); err != nil {
		panic("build cycle: " + err.Error())
	}
	stubDir = filepath.Join(tmp, "bin")
	if err := os.MkdirAll(stubDir, 0o755); err != nil {
		panic(err)
	}
	// Install the stub under the adapter name the tests select (--agent pi).
	if err := goBuild(filepath.Join(stubDir, "pi"), "cycle/internal/e2e/stub"); err != nil {
		panic("build stub: " + err.Error())
	}

	os.Exit(m.Run())
}

func goBuild(out, pkg string) error {
	cmd := exec.Command("go", "build", "-o", out, pkg)
	if b, err := cmd.CombinedOutput(); err != nil {
		return errors.New(string(b))
	}
	return nil
}

const (
	workerPrompt   = "ROLE=WORKER\ndo {{TASK}}.\nISSUES_START{{ISSUES}}ISSUES_END\n"
	verifierPrompt = "ROLE=VERIFIER\njudge {{TASK}}; do not edit files.\n"
	fixerPrompt    = "ROLE=WORKER\nFIXER-PROMPT repair {{TASK}}.\nISSUES_START{{ISSUES}}ISSUES_END\n"
)

type run struct {
	args   []string
	env    map[string]string
	noStub bool // omit the stub dir from PATH (agent-not-found scenario)
}

type result struct {
	code   int
	stdout string
	stderr string
}

func execCycle(t *testing.T, r run) result {
	t.Helper()
	work := t.TempDir()
	state := t.TempDir()

	writeFile(t, filepath.Join(work, "worker.md"), workerPrompt)
	writeFile(t, filepath.Join(work, "verifier.md"), verifierPrompt)
	writeFile(t, filepath.Join(work, "fixer.md"), fixerPrompt)

	path := stubDir + ":/bin:/usr/bin"
	if r.noStub {
		path = filepath.Join(state, "empty")
		_ = os.MkdirAll(path, 0o755)
	}

	cmd := exec.Command(cycleBin, r.args...)
	cmd.Dir = work
	env := []string{"PATH=" + path, "STUB_STATE=" + state}
	for k, v := range r.env {
		env = append(env, k+"="+v)
	}
	cmd.Env = env

	var out, errb strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errb
	code := 0
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			code = ee.ExitCode()
		} else {
			t.Fatalf("cycle did not run: %v", err)
		}
	}
	return result{code: code, stdout: out.String(), stderr: errb.String()}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func base(extra ...string) []string {
	return append([]string{
		"--agent", "pi",
		"--worker", "worker.md",
		"--verifier", "verifier.md",
	}, extra...)
}

func wantCode(t *testing.T, got result, code int) {
	t.Helper()
	if got.code != code {
		t.Errorf("exit code = %d; want %d\nstdout:\n%s\nstderr:\n%s", got.code, code, got.stdout, got.stderr)
	}
}

func wantContains(t *testing.T, hay, needle string) {
	t.Helper()
	if !strings.Contains(hay, needle) {
		t.Errorf("expected output to contain %q\n--- got ---\n%s", needle, hay)
	}
}

func wantAbsent(t *testing.T, hay, needle string) {
	t.Helper()
	if strings.Contains(hay, needle) {
		t.Errorf("expected output to NOT contain %q\n--- got ---\n%s", needle, hay)
	}
}

// E1 — first-try pass, no gate.
func TestE1FirstTryPass(t *testing.T) {
	got := execCycle(t, run{
		args: base("--max-fixes", "3", "--task", "add health endpoint"),
		env:  map[string]string{"STUB_VERDICTS": "PASS"},
	})
	wantCode(t, got, 0)
	wantContains(t, got.stdout, "outcome: pass")
	wantContains(t, got.stdout, "worker · produce")
	wantContains(t, got.stdout, "verify (round 1)")
	wantAbsent(t, got.stdout, "worker · fix")
}

// E2 — fix-then-pass reusing the worker prompt.
func TestE2FixThenPass(t *testing.T) {
	got := execCycle(t, run{
		args: base("--max-fixes", "3"),
		env:  map[string]string{"STUB_VERDICTS": "FAIL,PASS"},
	})
	wantCode(t, got, 0)
	wantContains(t, got.stdout, "outcome: pass")
	wantContains(t, got.stdout, "worker · fix 1/3")
	wantContains(t, got.stdout, "verify (round 2)")
	// The fix run shows the worker prompt with {{ISSUES}} populated.
	wantContains(t, got.stdout, "defect number 1 remains")
}

// E3 — fix-then-pass with a --fixer override.
func TestE3FixerOverride(t *testing.T) {
	got := execCycle(t, run{
		args: base("--max-fixes", "3", "--fixer", "fixer.md"),
		env:  map[string]string{"STUB_VERDICTS": "FAIL,PASS"},
	})
	wantCode(t, got, 0)
	wantContains(t, got.stdout, "outcome: pass")
	// Fix run uses the fixer prompt...
	wantContains(t, got.stdout, "FIXER-PROMPT")
	// ...and the produce run used the worker prompt (no fixer marker in that section).
	produce := section(got.stdout, "worker · produce", "verify")
	wantAbsent(t, produce, "FIXER-PROMPT")
}

// E4 — blocked by exhaustion.
func TestE4Blocked(t *testing.T) {
	got := execCycle(t, run{
		args: base("--max-fixes", "2"),
		env:  map[string]string{"STUB_VERDICTS": "FAIL"},
	})
	wantCode(t, got, 2)
	wantContains(t, got.stdout, "outcome: blocked")
	// Exactly N=2 fix runs and N+1=3 verifies.
	wantContains(t, got.stdout, "worker · fix 1/2")
	wantContains(t, got.stdout, "worker · fix 2/2")
	wantAbsent(t, got.stdout, "worker · fix 3")
	wantContains(t, got.stdout, "verify (round 3)")
	wantAbsent(t, got.stdout, "verify (round 4)")
	// Reason is the last round's first issue.
	wantContains(t, got.stdout, "outcome: blocked  (defect number 3 remains)")
}

// E5 — red-gate-driven fix, then pass.
func TestE5RedGate(t *testing.T) {
	got := execCycle(t, run{
		args: base("--max-fixes", "3", "--gate", "test -f gate_ok || { echo gate_ok-missing; exit 1; }"),
		env: map[string]string{
			"STUB_VERDICTS": "PASS",
			"STUB_TOUCH":    "gate_ok",
		},
	})
	wantCode(t, got, 0)
	wantContains(t, got.stdout, "outcome: pass")
	wantContains(t, got.stdout, "verifier skipped — gate red")
	wantContains(t, got.stdout, "worker · fix 1/3")
	// Gate output reaches the fixer via {{ISSUES}}.
	wantContains(t, got.stdout, "gate_ok-missing")
	// Round 1's verifier was skipped; the only verify is round 2.
	wantAbsent(t, got.stdout, "verify (round 1)")
	wantContains(t, got.stdout, "verify (round 2)")
}

// E6 — --max-fixes 0, both directions.
func TestE6MaxFixesZeroPass(t *testing.T) {
	got := execCycle(t, run{
		args: base("--max-fixes", "0"),
		env:  map[string]string{"STUB_VERDICTS": "PASS"},
	})
	wantCode(t, got, 0)
	wantContains(t, got.stdout, "outcome: pass")
	wantAbsent(t, got.stdout, "worker · fix")
}

func TestE6MaxFixesZeroBlocked(t *testing.T) {
	got := execCycle(t, run{
		args: base("--max-fixes", "0"),
		env:  map[string]string{"STUB_VERDICTS": "FAIL"},
	})
	wantCode(t, got, 2)
	wantContains(t, got.stdout, "outcome: blocked")
	wantAbsent(t, got.stdout, "worker · fix")
}

// E7 — unparseable verdict.
func TestE7Unparseable(t *testing.T) {
	got := execCycle(t, run{
		args: base("--max-fixes", "1"),
		env:  map[string]string{"STUB_VERDICTS": "NONE"},
	})
	wantCode(t, got, 1)
	wantContains(t, got.stdout, "outcome: error")
	wantContains(t, got.stdout, "VERDICT")
}

// E8 — selected agent CLI not on PATH.
func TestE8AgentMissing(t *testing.T) {
	got := execCycle(t, run{
		args:   base("--max-fixes", "1"),
		env:    map[string]string{"STUB_VERDICTS": "PASS"},
		noStub: true,
	})
	wantCode(t, got, 1)
	wantContains(t, got.stdout, "outcome: error")
	wantContains(t, got.stdout, "PATH")
	// No step ran.
	wantAbsent(t, got.stdout, "worker · produce")
}

// E9 — missing --agent (bad-argument case).
func TestE9MissingAgent(t *testing.T) {
	got := execCycle(t, run{
		args: []string{"--worker", "worker.md", "--verifier", "verifier.md", "--max-fixes", "1"},
		env:  map[string]string{"STUB_VERDICTS": "PASS"},
	})
	wantCode(t, got, 1)
	wantContains(t, got.stderr, "usage")
	wantContains(t, got.stderr, "agent")
	wantAbsent(t, got.stdout, "worker · produce")
}

// E10 — a step's agent exits non-zero.
func TestE10StepFails(t *testing.T) {
	got := execCycle(t, run{
		args: base("--max-fixes", "1"),
		env: map[string]string{
			"STUB_VERDICTS":  "PASS",
			"STUB_FAIL_ROLE": "worker",
		},
	})
	wantCode(t, got, 1) // error, distinct from blocked (2)
	wantContains(t, got.stdout, "outcome: error")
}

// section returns the substring of log between the header containing `from` and
// the next header containing `to` (or end of log).
func section(log, from, to string) string {
	i := strings.Index(log, from)
	if i < 0 {
		return ""
	}
	rest := log[i:]
	if j := strings.Index(rest[len(from):], to); j >= 0 {
		return rest[:len(from)+j]
	}
	return rest
}
