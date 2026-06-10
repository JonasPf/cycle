package config

import "testing"

func valid(extra ...string) []string {
	base := []string{"--agent", "pi", "--worker", "w.md", "--verifier", "v.md", "--max-fixes", "3"}
	return append(base, extra...)
}

func TestValidParse(t *testing.T) {
	c, action, err := Parse(valid())
	if err != nil || action != ActionRun {
		t.Fatalf("valid parse failed: action=%v err=%v", action, err)
	}
	if c.Agent != "pi" || c.WorkerPath != "w.md" || c.VerifierPath != "v.md" || c.MaxFixes != 3 {
		t.Errorf("unexpected config: %+v", c)
	}
}

func TestInlineValueSyntax(t *testing.T) {
	c, _, err := Parse([]string{"--agent=claude", "--worker=w", "--verifier=v", "--max-fixes=0"})
	if err != nil {
		t.Fatalf("inline syntax failed: %v", err)
	}
	if c.Agent != "claude" || c.MaxFixes != 0 {
		t.Errorf("inline parse wrong: %+v", c)
	}
}

func TestHelpVersionShortCircuit(t *testing.T) {
	if _, a, err := Parse([]string{"--help"}); a != ActionHelp || err != nil {
		t.Errorf("--help: action=%v err=%v", a, err)
	}
	if _, a, err := Parse([]string{"--version"}); a != ActionVersion || err != nil {
		t.Errorf("--version: action=%v err=%v", a, err)
	}
	// Short-circuit even when other args are invalid/missing.
	if _, a, _ := Parse([]string{"--worker", "w", "--help"}); a != ActionHelp {
		t.Errorf("--help should short-circuit regardless of other flags")
	}
}

func TestRequiredFlags(t *testing.T) {
	cases := map[string][]string{
		"missing agent":    {"--worker", "w", "--verifier", "v", "--max-fixes", "1"},
		"missing worker":   {"--agent", "pi", "--verifier", "v", "--max-fixes", "1"},
		"missing verifier": {"--agent", "pi", "--worker", "w", "--max-fixes", "1"},
		"missing maxfixes": {"--agent", "pi", "--worker", "w", "--verifier", "v"},
	}
	for name, args := range cases {
		if _, _, err := Parse(args); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestBadValues(t *testing.T) {
	cases := map[string][]string{
		"unknown agent":     valid()[4:], // built below
		"negative maxfixes": {"--agent", "pi", "--worker", "w", "--verifier", "v", "--max-fixes", "-1"},
		"noninteger":        {"--agent", "pi", "--worker", "w", "--verifier", "v", "--max-fixes", "two"},
		"unknown flag":      {"--agent", "pi", "--worker", "w", "--verifier", "v", "--max-fixes", "1", "--bogus", "x"},
		"missing value":     {"--agent"},
	}
	cases["unknown agent"] = []string{"--agent", "gpt", "--worker", "w", "--verifier", "v", "--max-fixes", "1"}
	for name, args := range cases {
		if _, _, err := Parse(args); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestModelResolution(t *testing.T) {
	c, _, _ := Parse(valid("--model", "base", "--verifier-model", "cheap", "--fixer-model", "strong"))
	if got := c.WorkerModelResolved(); got != "base" {
		t.Errorf("worker model = %q; want fallback to --model 'base'", got)
	}
	if got := c.VerifierModelResolved(); got != "cheap" {
		t.Errorf("verifier model = %q; want per-step 'cheap'", got)
	}
	if got := c.FixerModelResolved(); got != "strong" {
		t.Errorf("fixer model = %q; want per-step 'strong'", got)
	}
}

func TestModelDefaultsEmpty(t *testing.T) {
	c, _, _ := Parse(valid())
	if c.WorkerModelResolved() != "" || c.VerifierModelResolved() != "" || c.FixerModelResolved() != "" {
		t.Errorf("with no model flags, all resolve to empty (agent default)")
	}
}
