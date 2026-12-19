// Package spinloop parses and validates a Spinloop file against the real
// spinloop dialect (see docs/spinloop-file.md of the spinloop repo and
// docs.spinloop.ai). It is deliberately small and offline: it reports every
// problem it finds, one per finding, and never resolves or fetches anything.
package spinloop

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spinloop-ai/spinloop-lint/internal/envref"
	"github.com/spinloop-ai/spinloop-lint/internal/finding"
)

// Spinloop is one parsed Spinloop file. Keywords keep their line so findings
// can point at the offending line.
type Spinloop struct {
	File string // path as reported

	Provider string
	Model    string
	Alias    string
	Context  string
	Output   string
	Parallel string
	BaseURL  string
	Preset   string

	Params []Param
	Env    []Env

	// Line numbers of the single-occurrence values, for findings.
	ProviderLine int
	ModelLine    int
	AliasLine    int
	ContextLine  int
	OutputLine   int
	ParallelLine int
	BaseURLLine  int
	PresetLine   int
}

// Param is one PARAM instruction: a single engine flag with its value.
type Param struct {
	Key   string
	Value string
	Line  int
}

// Env is one ENV instruction: a KEY=VALUE token.
type Env struct {
	Key   string
	Value string
	Line  int
}

// KnownProviders is the catalogue of providers spinloop knows. Keep this in
// step with internal/catalog/providers.yaml in the canonical spinloop repo —
// the sync check (go test -tags sync ./internal/spinloop/) verifies it.
var KnownProviders = map[string]bool{
	"llamacpp":                true,
	"vllm":                    true,
	"omlx":                    true,
	"mtplx":                   true,
	"unsloth":                 true,
	"openrouter":              true,
	"ollama":                  true,
	"amazon-bedrock":          true,
	"google-vertex":           true,
	"google-vertex-anthropic": true,
	"mistral":                 true,
	"openai-compatible":       true,
}

// ModelParamFlags lists the canonical flag keys under which a PARAM names an
// engine's model — llamacpp's hf-repo/model/hf-file, mtplx's and unsloth's
// model. Engines whose model is positional have none (see serve.go's
// modelSourceFlags). Keep this in step with the canonical table — the sync
// check (go test -tags sync ./internal/spinloop/) verifies it.
func ModelParamFlags(provider string) []string {
	switch provider {
	case "llamacpp":
		return []string{"hf-repo", "model", "hf-file"}
	case "mtplx", "unsloth":
		return []string{"model"}
	}
	return nil
}

// Parse reads a Spinloop file's text, returning the parsed file and every
// finding it produced. Parsing never aborts: a malformed line is a finding
// and parsing continues.
func Parse(data string, file string) (*Spinloop, []finding.Finding) {
	s := &Spinloop{File: file}
	var findings []finding.Finding
	fail := func(line int, msg string) {
		findings = append(findings, finding.Finding{File: file, Line: line, Msg: msg})
	}

	seen := map[string]int{} // canonical keyword -> first line
	for lineNo, raw := range strings.Split(data, "\n") {
		line := lineNo + 1
		text := strings.TrimSpace(stripComment(raw))
		if text == "" {
			continue
		}
		fields := strings.Fields(text)
		kw := strings.ToLower(fields[0])
		canon := canonicalKeyword(kw)
		if canon == "" {
			if kw == "remote" {
				fail(line, "the REMOTE instruction was removed: name the cloud node with `spinloop cloud deploy --node <name>` at deploy time, and pass --node <name> to the commands that act on it (cloud subcommands, apply, unapply, harness)")
				continue
			}
			fail(line, fmt.Sprintf("unknown keyword %q (expected PROVIDER, MODEL, ALIAS, CONTEXT, OUTPUT, PARALLEL, BASEURL, PRESET, PARAM, or ENV)", fields[0]))
			continue
		}

		if canon == "param" {
			rest := strings.TrimSpace(text[len(fields[0]):])
			key, value, _ := strings.Cut(rest, "=")
			key = strings.TrimSpace(key)
			if key == "" || strings.ContainsAny(key, " \t") {
				fail(line, fmt.Sprintf("PARAM takes a non-empty key, optionally followed by ` = value`, got %q", text))
				continue
			}
			s.Params = append(s.Params, Param{Key: key, Value: strings.TrimSpace(value), Line: line})
			continue
		}

		if len(fields) < 2 {
			fail(line, fmt.Sprintf("%s needs a value", strings.ToUpper(canon)))
			continue
		}
		if len(fields) > 2 {
			fail(line, fmt.Sprintf("%s takes a single value, got %d", strings.ToUpper(canon), len(fields)-1))
			continue
		}
		value := fields[1]

		if canon == "env" {
			key, val, ok := strings.Cut(value, "=")
			if !ok || key == "" {
				fail(line, fmt.Sprintf("ENV takes KEY=VALUE with a non-empty key, got %q", value))
				continue
			}
			s.Env = append(s.Env, Env{Key: key, Value: val, Line: line})
			continue
		}

		if prev, ok := seen[canon]; ok {
			fail(line, fmt.Sprintf("duplicate %s (already set on line %d)", strings.ToUpper(canon), prev))
			continue
		}
		seen[canon] = line

		switch canon {
		case "provider":
			s.Provider, s.ProviderLine = value, line
		case "model":
			s.Model, s.ModelLine = value, line
		case "alias":
			s.Alias, s.AliasLine = value, line
		case "context":
			s.Context, s.ContextLine = value, line
		case "output":
			s.Output, s.OutputLine = value, line
		case "parallel":
			s.Parallel, s.ParallelLine = value, line
		case "baseurl":
			s.BaseURL, s.BaseURLLine = value, line
		case "preset":
			s.Preset, s.PresetLine = value, line
		}
	}
	return s, findings
}

// Validate checks a parsed Spinloop against the dialect's semantic rules,
// reporting every problem. Parse findings are already separate; callers
// should report both.
func Validate(s *Spinloop) []finding.Finding {
	var findings []finding.Finding
	fail := func(line int, msg string) {
		findings = append(findings, finding.Finding{File: s.File, Line: line, Msg: msg})
	}

	if s.Provider == "" {
		fail(0, "Spinloop is missing a PROVIDER instruction")
	} else if !KnownProviders[s.Provider] {
		fail(s.ProviderLine, fmt.Sprintf("unknown provider %q (known: %s)", s.Provider, strings.Join(providerList, ", ")))
	}

	// Env-reference grammar on every value. Names are literal; values may
	// carry references, and a malformed one fails naming the keyword.
	for _, v := range []struct {
		line  int
		value string
		name  string
	}{
		{s.ProviderLine, s.Provider, "PROVIDER"},
		{s.ModelLine, s.Model, "MODEL"},
		{s.AliasLine, s.Alias, "ALIAS"},
		{s.ContextLine, s.Context, "CONTEXT"},
		{s.OutputLine, s.Output, "OUTPUT"},
		{s.ParallelLine, s.Parallel, "PARALLEL"},
		{s.BaseURLLine, s.BaseURL, "BASEURL"},
		{s.PresetLine, s.Preset, "PRESET"},
	} {
		if v.value == "" {
			continue
		}
		if err := envref.Validate(v.value); err != nil {
			fail(v.line, fmt.Sprintf("%s: %s", v.name, err))
		}
	}
	for _, p := range s.Params {
		if err := envref.Validate(p.Value); err != nil {
			fail(p.Line, fmt.Sprintf("PARAM %s: %s", p.Key, err))
		}
	}
	for _, e := range s.Env {
		if err := envref.Validate(e.Value); err != nil {
			fail(e.Line, fmt.Sprintf("ENV %s: %s", e.Key, err))
		}
	}

	// ENV keys are names and stay literal; the value may carry references.
	for _, e := range s.Env {
		if !validName(e.Key) {
			fail(e.Line, fmt.Sprintf("ENV key %q is not a valid name (a name starts with a letter or _ and holds letters, digits or _)", e.Key))
		}
	}

	// At least one of MODEL or ALIAS — or a PARAM naming the model — is
	// required. A model-PARAM stands in for MODEL only on engines whose model
	// is a flag; vLLM takes its model positionally and has none.
	hasModel := s.Model != "" || s.Alias != ""
	for _, p := range s.Params {
		key := p.Key
		for _, flag := range ModelParamFlags(s.Provider) {
			if canonicalKey(key) == flag {
				hasModel = true
			}
		}
	}
	if !hasModel {
		fail(0, "at least one of MODEL or ALIAS is required")
	}

	// Sizes.
	var ctx int
	var output int
	if s.Context != "" {
		n, err := parseSize(s.Context)
		if err != nil {
			fail(s.ContextLine, fmt.Sprintf("CONTEXT: %s", err))
		} else {
			ctx = n
		}
	}
	if s.Output != "" {
		n, err := parseSize(s.Output)
		if err != nil {
			fail(s.OutputLine, fmt.Sprintf("OUTPUT: %s", err))
		} else {
			output = n
		}
	}
	if ctx > 0 && output > 0 && output > ctx {
		fail(s.OutputLine, fmt.Sprintf("OUTPUT %d cannot exceed CONTEXT %d", output, ctx))
	}

	if s.Parallel != "" {
		n, err := strconv.Atoi(strings.TrimSpace(s.Parallel))
		if err != nil || n <= 0 {
			fail(s.ParallelLine, fmt.Sprintf("PARALLEL must be a positive integer, got %q", s.Parallel))
		}
	}

	if s.BaseURL != "" && !isAbsoluteURL(s.BaseURL) {
		fail(s.BaseURLLine, fmt.Sprintf("BASEURL must be an absolute URL with a scheme, got %q", s.BaseURL))
	}

	return findings
}

// parseSize ports the lenient contextsize.Parse grammar: surrounding
// whitespace, commas and underscores are ignored, an optional k/m/g/t suffix
// is honoured (case-insensitive, decimal — k=1e3, m=1e6, g/b=1e9, t=1e12), a
// fractional value may precede a suffix, and a trailing "tokens" word is
// tolerated.
func parseSize(s string) (int, error) {
	orig := s
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.NewReplacer(",", "", "_", "", " ", "").Replace(s)
	for _, suf := range []string{"tokens", "token", "toks", "tok"} {
		if strings.HasSuffix(s, suf) {
			s = strings.TrimSuffix(s, suf)
			break
		}
	}
	mult := 1.0
	if n := len(s); n > 0 {
		switch s[n-1] {
		case 'k':
			mult, s = 1e3, s[:n-1]
		case 'm':
			mult, s = 1e6, s[:n-1]
		case 'g', 'b':
			mult, s = 1e9, s[:n-1]
		case 't':
			mult, s = 1e12, s[:n-1]
		}
	}
	if s == "" {
		return 0, fmt.Errorf("invalid size %q", orig)
	}
	val, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid size %q", orig)
	}
	tokens := val * mult
	if tokens < 1 {
		return 0, fmt.Errorf("size %q must be at least 1 token", orig)
	}
	return int(tokens), nil
}

// isAbsoluteURL reports whether s looks like an absolute URL with a scheme.
func isAbsoluteURL(s string) bool {
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

// stripComment removes a comment from a Spinloop line: a line whose first
// non-blank character is `#` is dropped entirely; otherwise a trailing ` #`
// (or tab-`#`) comment is removed.
func stripComment(s string) string {
	if t := strings.TrimLeft(s, " \t"); strings.HasPrefix(t, "#") {
		return ""
	}
	if i := strings.IndexAny(s, " \t"); i >= 0 {
		if j := strings.Index(s[i:], "#"); j >= 0 {
			return s[:i+j]
		}
	}
	return s
}

// canonicalKeywords is the set of keywords the linter accepts, in their
// canonical lower-case form. Keep this in step with the kw* constants in
// internal/spinloop/spinloop.go of the canonical spinloop repo — the sync
// check (go test -tags sync ./internal/spinloop/) verifies it.
var canonicalKeywords = []string{
	"provider", "model", "alias", "context", "output",
	"parallel", "baseurl", "preset", "param", "env",
}

// baseURLAliases are the spellings the canonical CLI accepts for BASEURL.
var baseURLAliases = []string{"baseurl", "base-url", "base_url", "url"}

// Keywords returns the set of canonical keywords the linter accepts.
func Keywords() []string {
	return append([]string(nil), canonicalKeywords...)
}

// BaseURLAliases returns the spellings accepted for BASEURL.
func BaseURLAliases() []string {
	return append([]string(nil), baseURLAliases...)
}

// canonicalKeyword resolves a Spinloop keyword (already lower-cased) to its
// canonical form, accepting the base-URL aliases the real CLI accepts.
func canonicalKeyword(kw string) string {
	for _, k := range canonicalKeywords {
		if k == kw {
			return kw
		}
	}
	for _, a := range baseURLAliases {
		if a == kw {
			return "baseurl"
		}
	}
	return ""
}

// canonicalMap maps llama.cpp short flag aliases — as they appear in preset
// keys, i.e. without the leading dash — to their canonical long-form name.
// Long-form keys are passed through unchanged, since llama-server registers
// them directly; only the short aliases need rewriting. It mirrors the CLI's
// own canonical table (internal/preset) so the model-PARAM check agrees with
// the CLI's.
var canonicalMap = map[string]string{
	"hf": "hf-repo", "hfr": "hf-repo", "hff": "hf-file", "hft": "hf-token",
	"ngl": "n-gpu-layers", "fa": "flash-attn",
	"ctk": "cache-type-k", "ctv": "cache-type-v",
	"ub": "ubatch-size", "np": "parallel", "ns": "sequences",
	"cb": "cont-batching", "dt": "defrag-thold", "dev": "device",
	"ot": "override-tensor", "sm": "split-mode", "ts": "tensor-split",
	"mg": "main-gpu", "mm": "mmproj", "mmu": "mmproj-url",
	"mu": "model-url", "tb": "threads-batch", "to": "timeout",
	"kvu": "kv-unified",
	"md":  "spec-draft-model", "model-draft": "spec-draft-model",
	"hfd": "spec-draft-hf", "hfrd": "spec-draft-hf", "hf-repo-draft": "spec-draft-hf",
	"ngld": "spec-draft-ngl", "gpu-layers-draft": "spec-draft-ngl",
	"n-gpu-layers-draft": "spec-draft-ngl",
	"t":                  "threads", "c": "ctx-size", "n": "n-predict", "b": "batch-size",
	"s": "seed", "m": "model", "a": "alias", "v": "verbose", "p": "prompt",
}

// canonicalKey resolves a PARAM key (as written, without any leading dash) to
// the canonical flag name the CLI would render, for the model-PARAM check.
// Only the aliases the CLI knows for llama.cpp are handled; everything else
// passes through unchanged, lower-cased and trimmed as the CLI does.
func canonicalKey(key string) string {
	name := strings.ToLower(strings.TrimSpace(key))
	if c, ok := canonicalMap[name]; ok {
		return c
	}
	return name
}

var providerList = []string{
	"amazon-bedrock", "google-vertex", "google-vertex-anthropic", "mistral",
	"llamacpp", "ollama", "omlx", "mtplx", "unsloth", "openai-compatible",
	"openrouter", "vllm",
}

// validName reports whether s is a shell-style variable name: it starts with
// a letter or _ and holds letters, digits or _.
func validName(s string) bool {
	if s == "" || !isNameStart(s[0]) {
		return false
	}
	for i := 1; i < len(s); i++ {
		if !isNameChar(s[i]) {
			return false
		}
	}
	return true
}

func isNameStart(c byte) bool {
	return c == '_' || ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z')
}

func isNameChar(c byte) bool {
	return isNameStart(c) || ('0' <= c && c <= '9')
}
