// Package config parses and validates the cycle command line. See
// specs/cli.html.
package config

import (
	"fmt"
	"strconv"
	"strings"
)

// Action tells the caller what to do after parsing.
type Action int

const (
	// ActionRun means a valid configuration was produced.
	ActionRun Action = iota
	// ActionHelp means --help was requested.
	ActionHelp
	// ActionVersion means --version was requested.
	ActionVersion
)

// Config is a fully resolved, validated invocation.
type Config struct {
	Agent        string
	WorkerPath   string
	VerifierPath string
	FixerPath    string // empty => fix runs reuse the worker prompt
	MaxFixes     int
	Gate         string // empty => no gate
	Task         string

	// Raw model flags, before per-step resolution.
	Model         string
	WorkerModel   string
	VerifierModel string
	FixerModel    string
}

// takesValue lists the flags that consume a following value.
var valueFlags = map[string]bool{
	"--agent": true, "--worker": true, "--verifier": true, "--max-fixes": true,
	"--fixer": true, "--gate": true, "--task": true, "--model": true,
	"--worker-model": true, "--verifier-model": true, "--fixer-model": true,
}

// Parse interprets args (excluding the program name) into a Config. It performs
// pure validation only: no files are read and no steps run. On invalid input it
// returns an error whose message is suitable for a one-line usage diagnostic.
func Parse(args []string) (*Config, Action, error) {
	c := &Config{}
	maxFixesSet := false

	for i := 0; i < len(args); i++ {
		arg := args[i]

		// Support --flag=value as well as --flag value.
		name, inlineVal, hasInline := arg, "", false
		if eq := strings.IndexByte(arg, '='); eq >= 0 && len(arg) > 1 && arg[0] == '-' {
			name, inlineVal, hasInline = arg[:eq], arg[eq+1:], true
		}

		switch name {
		case "--help", "-h":
			return nil, ActionHelp, nil
		case "--version", "-V":
			return nil, ActionVersion, nil
		}

		if !valueFlags[name] {
			return nil, ActionRun, fmt.Errorf("unknown flag %q", arg)
		}

		val := inlineVal
		if !hasInline {
			if i+1 >= len(args) {
				return nil, ActionRun, fmt.Errorf("flag %s requires a value", name)
			}
			i++
			val = args[i]
		}

		switch name {
		case "--agent":
			c.Agent = val
		case "--worker":
			c.WorkerPath = val
		case "--verifier":
			c.VerifierPath = val
		case "--max-fixes":
			n, err := strconv.Atoi(val)
			if err != nil || n < 0 {
				return nil, ActionRun, fmt.Errorf("--max-fixes must be a non-negative integer, got %q", val)
			}
			c.MaxFixes = n
			maxFixesSet = true
		case "--fixer":
			c.FixerPath = val
		case "--gate":
			c.Gate = val
		case "--task":
			c.Task = val
		case "--model":
			c.Model = val
		case "--worker-model":
			c.WorkerModel = val
		case "--verifier-model":
			c.VerifierModel = val
		case "--fixer-model":
			c.FixerModel = val
		}
	}

	switch {
	case c.Agent == "":
		return nil, ActionRun, fmt.Errorf("--agent is required (pi or claude)")
	case c.Agent != "pi" && c.Agent != "claude":
		return nil, ActionRun, fmt.Errorf("unknown --agent %q (want pi or claude)", c.Agent)
	case c.WorkerPath == "":
		return nil, ActionRun, fmt.Errorf("--worker is required")
	case c.VerifierPath == "":
		return nil, ActionRun, fmt.Errorf("--verifier is required")
	case !maxFixesSet:
		return nil, ActionRun, fmt.Errorf("--max-fixes is required")
	}

	return c, ActionRun, nil
}

// WorkerModelResolved returns the model for the produce step.
func (c *Config) WorkerModelResolved() string { return coalesce(c.WorkerModel, c.Model) }

// VerifierModelResolved returns the model for the verify step.
func (c *Config) VerifierModelResolved() string { return coalesce(c.VerifierModel, c.Model) }

// FixerModelResolved returns the model for fix runs (whether they use the
// worker or the --fixer prompt).
func (c *Config) FixerModelResolved() string { return coalesce(c.FixerModel, c.Model) }

func coalesce(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
