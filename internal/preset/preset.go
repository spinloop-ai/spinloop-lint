// Package preset parses and validates an engine preset file (llama.cpp's INI
// preset format) the way the spinloop CLI reads it: [*]/[global] holds the
// shared defaults, a named section is one model, and every key is a flag
// name. It is structural only — the per-engine flag catalogue is the CLI's
// concern, not the linter's.
package preset

import (
	"fmt"
	"strings"

	"github.com/spinloop-ai/spinloop-lint/internal/envref"
	"github.com/spinloop-ai/spinloop-lint/internal/finding"
)

// Param is one key = value entry from a preset.
type Param struct {
	Key   string
	Value string
	Line  int
}

// Section is one named model preset: the section header and its parameters.
type Section struct {
	Name   string
	Line   int
	Params []Param
}

// Preset is a parsed INI preset: the shared defaults and every model section,
// in file order.
type Preset struct {
	File     string
	Global   []Param
	Sections []Section
}

// Parse reads an INI preset file's text, returning the parsed preset and
// every finding it produced. Parsing never aborts: a malformed line is a
// finding and parsing continues.
func Parse(data string, file string) (*Preset, []finding.Finding) {
	p := &Preset{File: file}
	var findings []finding.Finding
	fail := func(line int, msg string) {
		findings = append(findings, finding.Finding{File: file, Line: line, Msg: msg})
	}

	cur := -1 // index into p.Sections; -1 means the global section
	for lineNo, raw := range strings.Split(data, "\n") {
		line := lineNo + 1
		text := strings.TrimSpace(stripComment(raw))
		if text == "" {
			continue
		}

		if strings.HasPrefix(text, "[") {
			if !strings.HasSuffix(text, "]") {
				fail(line, fmt.Sprintf("malformed section header %q", text))
				continue
			}
			name := strings.TrimSpace(text[1 : len(text)-1])
			if name == "" {
				fail(line, "empty section name")
				continue
			}
			if isGlobal(name) {
				cur = -1
				continue
			}
			p.Sections = append(p.Sections, Section{Name: name, Line: line})
			cur = len(p.Sections) - 1
			continue
		}

		key, value, ok := splitKeyValue(text)
		if !ok {
			fail(line, fmt.Sprintf("expected `key = value`, got %q", text))
			continue
		}
		if err := envref.Validate(value); err != nil {
			fail(line, err.Error())
			continue
		}
		param := Param{Key: key, Value: value, Line: line}
		if cur < 0 {
			p.Global = append(p.Global, param)
		} else {
			p.Sections[cur].Params = append(p.Sections[cur].Params, param)
		}
	}
	return p, findings
}

// Validate checks a parsed preset for structural problems. effectiveModel is
// the model name the Spinloop selects (its ALIAS, else its MODEL); it may be
// empty when the Spinloop names neither — which is legal only for a
// single-section preset.
func Validate(p *Preset, effectiveModel string) []finding.Finding {
	var findings []finding.Finding
	fail := func(line int, msg string) {
		findings = append(findings, finding.Finding{File: p.File, Line: line, Msg: msg})
	}

	if len(p.Sections) == 0 {
		fail(0, "preset defines no model sections")
		return findings
	}

	// Duplicate section names: the first would win, the rest would be dead.
	seen := map[string]int{}
	for _, sec := range p.Sections {
		key := strings.ToLower(sec.Name)
		if prev, ok := seen[key]; ok {
			fail(sec.Line, fmt.Sprintf("duplicate section [%s] (already defined on line %d)", sec.Name, prev))
			continue
		}
		seen[key] = sec.Line
	}

	// Section selection: a single-section preset is always served, even if the
	// requested name does not match. Anything more needs the name to match.
	if len(p.Sections) > 1 {
		if effectiveModel == "" {
			fail(0, fmt.Sprintf("preset defines %d models (%s); set ALIAS in the Spinloop to choose one", len(p.Sections), strings.Join(sectionNames(p), ", ")))
			return findings
		}
		match := false
		for _, sec := range p.Sections {
			if strings.EqualFold(sec.Name, effectiveModel) {
				match = true
				break
			}
		}
		if !match {
			fail(0, fmt.Sprintf("preset has no [%s] section (available: %s)", effectiveModel, strings.Join(sectionNames(p), ", ")))
		}
	}

	return findings
}

func sectionNames(p *Preset) []string {
	names := make([]string, 0, len(p.Sections))
	for _, sec := range p.Sections {
		names = append(names, sec.Name)
	}
	return names
}

// isGlobal reports whether a section name is the shared-defaults section.
func isGlobal(name string) bool {
	n := strings.ToLower(name)
	return n == "*" || n == "global"
}

// stripComment removes an INI comment: a # or ; is a comment when it starts
// the line or follows whitespace, so values that embed #/; without a
// preceding space — JSON, URLs with fragments — are left intact.
func stripComment(s string) string {
	for i := 0; i < len(s); i++ {
		if (s[i] == '#' || s[i] == ';') && (i == 0 || s[i-1] == ' ' || s[i-1] == '\t') {
			return s[:i]
		}
	}
	return s
}

// splitKeyValue splits an INI entry on the first = or :, trimming both
// sides. It returns ok=false when the key is empty or no separator is
// present.
func splitKeyValue(s string) (key, value string, ok bool) {
	i := strings.IndexAny(s, "=:")
	if i < 0 {
		return "", "", false
	}
	key = strings.TrimSpace(s[:i])
	value = strings.TrimSpace(s[i+1:])
	if key == "" {
		return "", "", false
	}
	return key, value, true
}
