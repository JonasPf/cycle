package verdict

import "testing"

func TestParsePass(t *testing.T) {
	cases := []string{
		"VERDICT: PASS",
		"some reasoning here\nVERDICT: PASS",
		"verdict: pass",
		"**VERDICT: PASS**",
		"  > VERDICT:   PASS  ",
		"### VERDICT: PASS",
	}
	for _, in := range cases {
		v, ok := Parse(in)
		if !ok || !v.Pass {
			t.Errorf("Parse(%q) = %+v, ok=%v; want pass", in, v, ok)
		}
	}
}

func TestParseFail(t *testing.T) {
	in := "Looks incomplete.\nVERDICT: FAIL\nISSUES:\n- missing test\n- handler returns 500\nDETAILS:\nmore words"
	v, ok := Parse(in)
	if !ok || v.Pass {
		t.Fatalf("Parse FAIL = %+v, ok=%v; want fail", v, ok)
	}
	if v.Reason != "missing test" {
		t.Errorf("reason = %q; want first issue %q", v.Reason, "missing test")
	}
}

func TestLastMatchWins(t *testing.T) {
	in := "VERDICT: FAIL\nISSUES:\n- early\nafter more work\nVERDICT: PASS"
	v, ok := Parse(in)
	if !ok || !v.Pass {
		t.Errorf("last match should win: got %+v ok=%v", v, ok)
	}
}

func TestFailWithoutIssuesHasReason(t *testing.T) {
	v, ok := Parse("VERDICT: FAIL")
	if !ok || v.Pass {
		t.Fatalf("want fail, got %+v ok=%v", v, ok)
	}
	if v.Reason == "" {
		t.Errorf("fail reason must be non-empty")
	}
}

func TestNoVerdictIsError(t *testing.T) {
	for _, in := range []string{"", "just some prose", "the verdict is good", "VERDICT: MAYBE"} {
		if _, ok := Parse(in); ok {
			t.Errorf("Parse(%q) ok=true; want unparseable", in)
		}
	}
}

func TestVerdictSubstringNotMatched(t *testing.T) {
	// A line mentioning the word verdict mid-sentence must not parse.
	if _, ok := Parse("the final VERDICT: PASS was given"); ok {
		t.Errorf("inline mention should not parse as a verdict line")
	}
}
