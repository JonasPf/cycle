package prompt

import "testing"

func vars(task, issues string) map[string]string {
	return map[string]string{"TASK": task, "ISSUES": issues}
}

func TestTaskAndIssues(t *testing.T) {
	got := Render("do {{TASK}}; fix {{ISSUES}}", vars("build X", "broken Y"))
	want := "do build X; fix broken Y"
	if got != want {
		t.Errorf("Render = %q; want %q", got, want)
	}
}

func TestEmptyValues(t *testing.T) {
	got := Render("[{{TASK}}][{{ISSUES}}]", vars("", ""))
	if got != "[][]" {
		t.Errorf("empty values: Render = %q; want %q", got, "[][]")
	}
}

func TestUnknownTokenVerbatim(t *testing.T) {
	got := Render("keep {{UNKNOWN}} here", vars("t", "i"))
	if got != "keep {{UNKNOWN}} here" {
		t.Errorf("unknown token altered: %q", got)
	}
}

func TestNoPlaceholdersUnchanged(t *testing.T) {
	in := "plain prompt with no tokens"
	if got := Render(in, vars("t", "i")); got != in {
		t.Errorf("Render changed a placeholder-free prompt: %q", got)
	}
}

func TestSingleBracesUntouched(t *testing.T) {
	in := `json: {"a": 1, "b": {"c": 2}} and {{TASK}}`
	want := `json: {"a": 1, "b": {"c": 2}} and go`
	if got := Render(in, vars("go", "")); got != want {
		t.Errorf("single braces touched: %q; want %q", got, want)
	}
}
