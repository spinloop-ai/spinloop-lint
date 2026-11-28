// Package lint ties a Spinloop file and its referenced preset together: it
// reads the Spinloop, validates it, and lints the preset it names.
package lint

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spinloop-ai/spinloop-lint/internal/envref"
	"github.com/spinloop-ai/spinloop-lint/internal/finding"
	"github.com/spinloop-ai/spinloop-lint/internal/preset"
	"github.com/spinloop-ai/spinloop-lint/internal/spinloop"
)

// LintSpinloop parses and validates one Spinloop file, and lints the preset
// it references. It returns every finding in the order produced; the caller
// renders them. An unreadable Spinloop file is reported as a finding rather
// than an error.
func LintSpinloop(path string) []finding.Finding {
	data, err := os.ReadFile(path)
	if err != nil {
		return []finding.Finding{{File: path, Line: 0, Msg: fmt.Sprintf("cannot read Spinloop: %s", err)}}
	}

	s, parseFindings := spinloop.Parse(string(data), path)
	findings := append(parseFindings, spinloop.Validate(s)...)

	// Lint the preset the Spinloop names, when it can be checked offline.
	if s.Preset != "" {
		findings = append(findings, lintPreset(s, path)...)
	}
	return findings
}

// lintPreset reads and validates the preset named by a Spinloop. A PRESET
// that is a URL is skipped (offline); one whose path carries an environment
// reference that cannot be resolved is also skipped — the file check is
// environment-dependent, and the Spinloop's own env-ref validation still
// runs. An unreadable or missing preset is a finding.
func lintPreset(s *spinloop.Spinloop, spinloopPath string) []finding.Finding {
	// Resolve the preset path against the Spinloop's directory. A URL is not
	// fetched offline; the Spinloop's own PRESET value is still grammar-
	// checked by Validate.
	presetPath := s.Preset
	if strings.HasPrefix(presetPath, "http://") || strings.HasPrefix(presetPath, "https://") {
		return nil
	}
	if strings.Contains(presetPath, "$") {
		// Env references: resolve against the environment; if that fails,
		// the path cannot be known and the file check is skipped.
		resolved, err := envref.Expand(presetPath)
		if err != nil {
			return []finding.Finding{{File: spinloopPath, Line: s.PresetLine, Msg: fmt.Sprintf("PRESET: %s (preset check skipped)", err)}}
		}
		presetPath = resolved
	}
	if !filepath.IsAbs(presetPath) {
		presetPath = filepath.Join(filepath.Dir(spinloopPath), presetPath)
	}
	data, err := os.ReadFile(presetPath)
	if err != nil {
		return []finding.Finding{{File: spinloopPath, Line: s.PresetLine, Msg: fmt.Sprintf("PRESET %s: cannot read preset file: %s", s.Preset, err)}}
	}

	presetFile := filepath.ToSlash(presetPath)
	p, parseFindings := preset.Parse(string(data), presetFile)
	findings := append(parseFindings, preset.Validate(p, s.Alias)...)
	return findings
}
