// Package agent binds cycle to a coding-agent CLI. See specs/cli.html#adapter.
package agent

import (
	"bytes"
	"fmt"
	"os/exec"
)

// Agent runs a single rendered prompt as a headless step.
type Agent interface {
	// Binary is the executable name the adapter invokes (used for the
	// on-PATH precheck).
	Binary() string
	// Run executes the prompt to completion with file edits auto-approved,
	// applying model when non-empty. It returns the agent's full textual
	// output (combined stdout+stderr) verbatim and a non-nil error when the
	// agent itself exits non-zero.
	Run(prompt, model string) (output string, err error)
}

// New returns the adapter selected by name (pi or claude).
func New(name string) (Agent, error) {
	switch name {
	case "pi":
		return cliAgent{bin: "pi"}, nil
	case "claude":
		return cliAgent{bin: "claude", extra: []string{"--permission-mode", "acceptEdits"}}, nil
	default:
		return nil, fmt.Errorf("unknown agent %q", name)
	}
}

// cliAgent invokes a print/headless coding-agent CLI: `<bin> -p <prompt>` with
// an optional `--model NAME` and any adapter-specific auto-approve flags.
type cliAgent struct {
	bin   string
	extra []string
}

func (a cliAgent) Binary() string { return a.bin }

func (a cliAgent) Run(prompt, model string) (string, error) {
	args := []string{"-p", prompt}
	if model != "" {
		args = append(args, "--model", model)
	}
	args = append(args, a.extra...)

	cmd := exec.Command(a.bin, args...)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	return buf.String(), err
}
