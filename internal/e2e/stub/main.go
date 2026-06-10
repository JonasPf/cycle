// Command stub is a deterministic stand-in for a coding-agent CLI (pi/claude)
// used by the end-to-end suite. It reads the rendered prompt from `-p` and emits
// canned output driven entirely by environment variables, so e2e tests are
// offline, free, and reproducible while exercising the genuine loop, parsing,
// gate handling, and logging.
//
// Environment contract:
//
//	STUB_STATE       directory holding per-role call counters (required).
//	STUB_VERDICTS    comma list consumed one-per-verifier-call, clamped to the
//	                 last; each item is PASS, FAIL, or NONE (no VERDICT line).
//	STUB_FAIL_ROLE   "worker" or "verifier": that role exits 1 (agent failure).
//	STUB_TOUCH       filename the worker creates on a FIX run (issues present),
//	                 used to flip a gate from red to green.
//
// Roles are detected from markers the test prompts carry: ROLE=WORKER /
// ROLE=VERIFIER. A worker run is a "fix" when its {{ISSUES}} block is non-empty,
// which the prompt exposes between ISSUES_START and ISSUES_END markers.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	prompt := promptArg()
	role := "worker"
	if strings.Contains(prompt, "ROLE=VERIFIER") {
		role = "verifier"
	}

	n := bumpCounter(role) // 1-based call index for this role

	if os.Getenv("STUB_FAIL_ROLE") == role {
		fmt.Fprintf(os.Stderr, "stub: simulated %s failure\n", role)
		os.Exit(1)
	}

	if role == "verifier" {
		emitVerdict(n)
		return
	}
	runWorker(prompt)
}

func runWorker(prompt string) {
	issues := between(prompt, "ISSUES_START", "ISSUES_END")
	if strings.TrimSpace(issues) != "" {
		// Fix run: optionally create the file that turns a red gate green.
		if touch := os.Getenv("STUB_TOUCH"); touch != "" {
			_ = os.WriteFile(touch, []byte("done\n"), 0o644)
		}
		fmt.Printf("worker: applied fix addressing issues\n")
		return
	}
	fmt.Printf("worker: produced initial work\n")
}

func emitVerdict(call int) {
	seq := strings.Split(os.Getenv("STUB_VERDICTS"), ",")
	idx := call - 1
	if idx >= len(seq) {
		idx = len(seq) - 1
	}
	if idx < 0 {
		idx = 0
	}
	switch strings.ToUpper(strings.TrimSpace(seq[idx])) {
	case "PASS":
		fmt.Printf("verifier: criteria satisfied.\nVERDICT: PASS\n")
	case "NONE":
		fmt.Printf("verifier: I am unsure and will not commit to a verdict.\n")
	default: // FAIL
		fmt.Printf("verifier: not yet there.\nVERDICT: FAIL\nISSUES:\n- defect number %d remains\nDETAILS:\nmore context\n", call)
	}
}

// promptArg returns the value following the -p flag.
func promptArg() string {
	args := os.Args[1:]
	for i, a := range args {
		if a == "-p" && i+1 < len(args) {
			return args[i+1]
		}
		if strings.HasPrefix(a, "-p=") {
			return strings.TrimPrefix(a, "-p=")
		}
	}
	return ""
}

func bumpCounter(role string) int {
	dir := os.Getenv("STUB_STATE")
	path := filepath.Join(dir, role+".count")
	n := 0
	if b, err := os.ReadFile(path); err == nil {
		n, _ = strconv.Atoi(strings.TrimSpace(string(b)))
	}
	n++
	_ = os.WriteFile(path, []byte(strconv.Itoa(n)), 0o644)
	return n
}

func between(s, start, end string) string {
	i := strings.Index(s, start)
	if i < 0 {
		return ""
	}
	i += len(start)
	j := strings.Index(s[i:], end)
	if j < 0 {
		return ""
	}
	return s[i : i+j]
}
