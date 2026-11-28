// Package finding carries the Finding type and the stable output rendering
// shared by every validator.
package finding

import (
	"fmt"
	"sort"
	"strings"
)

// Finding is one problem in one file.
type Finding struct {
	File string // path as reported — the Spinloop or the preset it names
	Line int    // 1-based line within the file; 0 for a file-level problem
	Msg  string
}

// String renders the finding, one line: "path:line: msg" or "path: msg".
func (f Finding) String() string {
	if f.Line > 0 {
		return fmt.Sprintf("%s:%d: %s", f.File, f.Line, f.Msg)
	}
	return fmt.Sprintf("%s: %s", f.File, f.Msg)
}

// Render prints the findings one per line and a trailing summary. Findings are
// sorted by file, then line, so output is stable and grouped by file.
func Render(findings []Finding) string {
	sorted := make([]Finding, len(findings))
	copy(sorted, findings)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].File != sorted[j].File {
			return sorted[i].File < sorted[j].File
		}
		return sorted[i].Line < sorted[j].Line
	})
	var b strings.Builder
	for _, f := range sorted {
		b.WriteString(f.String())
		b.WriteByte('\n')
	}
	files := map[string]bool{}
	for _, f := range sorted {
		files[f.File] = true
	}
	b.WriteString(fmt.Sprintf("\n%d problem(s) in %d file(s)\n", len(sorted), len(files)))
	return b.String()
}
