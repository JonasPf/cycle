// Package prompt renders prompt templates by substituting {{NAME}}
// placeholders. See specs/contracts.html#prompts.
package prompt

import "regexp"

// placeholder matches a double-brace token such as {{TASK}}. Single braces
// common in code or JSON are deliberately not matched.
var placeholder = regexp.MustCompile(`\{\{(\w+)\}\}`)

// Render substitutes known placeholders in tmpl with their values. Unknown
// {{...}} tokens are left verbatim; a value of "" replaces its placeholder with
// the empty string.
func Render(tmpl string, vars map[string]string) string {
	return placeholder.ReplaceAllStringFunc(tmpl, func(tok string) string {
		name := tok[2 : len(tok)-2]
		if v, ok := vars[name]; ok {
			return v
		}
		return tok
	})
}
