// Package verdict parses the plaintext VERDICT: contract emitted by a verifier
// step. See specs/contracts.html#verdict.
package verdict

import (
	"regexp"
	"strings"
)

// Verdict is the parsed outcome of a single verify step.
type Verdict struct {
	// Pass is true when the deciding line was VERDICT: PASS.
	Pass bool
	// Reason is a one-line human-readable reason. On FAIL it is the first
	// captured issue (used as the blocked-outcome reason); it is empty on PASS.
	Reason string
}

// verdictLine matches a VERDICT: PASS|FAIL line, tolerating leading whitespace
// and markdown markers (*, #, >) and trailing emphasis/heading markers, so a
// wrapped line such as **VERDICT: PASS** still parses. Case-insensitive.
var verdictLine = regexp.MustCompile(`(?i)^[\s>*#]*verdict:\s*(pass|fail)[\s*#]*$`)

// bulletLine matches a contiguous issue bullet (- or *).
var bulletLine = regexp.MustCompile(`^\s*[-*]\s+(.*\S)\s*$`)

// Parse scans output for the LAST line matching the VERDICT contract and
// returns the resulting Verdict. ok is false when no VERDICT: line is present,
// which the caller must treat as an error (never a silent PASS/FAIL).
func Parse(output string) (v Verdict, ok bool) {
	lines := strings.Split(output, "\n")

	last := -1
	pass := false
	for i, line := range lines {
		if m := verdictLine.FindStringSubmatch(line); m != nil {
			last = i
			pass = strings.EqualFold(m[1], "pass")
		}
	}
	if last == -1 {
		return Verdict{}, false
	}
	if pass {
		return Verdict{Pass: true}, true
	}

	return Verdict{Pass: false, Reason: firstIssue(lines)}, true
}

// firstIssue returns the first bullet of the contiguous ISSUES: list, or a
// generic reason when no issues are listed.
func firstIssue(lines []string) string {
	for i, line := range lines {
		if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(line)), "issues:") {
			continue
		}
		for _, l := range lines[i+1:] {
			if strings.TrimSpace(l) == "" {
				continue
			}
			if m := bulletLine.FindStringSubmatch(l); m != nil {
				return m[1]
			}
			// First non-blank, non-bullet line ends the contiguous list.
			break
		}
		break
	}
	return "verifier returned FAIL"
}
