//go:build sync

// sync_test.go verifies that the linter's hand-maintained dialect tables
// agree with the canonical spinloop source. It is not part of the default
// test run — it needs the network and exists to catch drift, so it runs
// explicitly:
//
//	go test -tags sync ./internal/spinloop/
//
// It fetches the canonical files from the spinloop repo (default ref: main,
// override with SPINLOOP_REPO_REF) and compares:
//
//   - KnownProviders against the provider catalogue in internal/catalog/providers.yaml
//   - Keywords() against the kw* constants in internal/spinloop/spinloop.go
//   - BaseURLAliases() against the aliases accepted by canonicalKeyword
//   - ModelParamFlags() against the modelSourceFlags table in cmd/spinloop/cloud.go
//
// The ported algorithms (size, env-ref, preset selection) cannot be
// table-checked; a change to them in the canonical source will not fail
// this test. Keep the tables in step by reviewing the diff when this test
// fails.
package spinloop

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"
)

const (
	canonicalRepo = "spinloop-ai/spinloop"
	rawBase       = "https://raw.githubusercontent.com/" + canonicalRepo + "/"
)

// fetchRaw downloads one file from the canonical repository at the given ref.
func fetchRaw(t *testing.T, ref, path string) string {
	t.Helper()
	url := fmt.Sprintf("%s%s/%s", rawBase, ref, path)
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		t.Fatalf("fetching %s: %s (the sync check needs network access)", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("fetching %s: HTTP %d", url, resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading %s: %s", url, err)
	}
	return string(body)
}

// extractProviders reads the provider catalogue: every key under `providers:`.
func extractProviders(t *testing.T, yaml string) []string {
	t.Helper()
	var providers []string
	inProviders := false
	for _, line := range strings.Split(yaml, "\n") {
		if strings.TrimSpace(line) == "providers:" {
			inProviders = true
			continue
		}
		if !inProviders {
			continue
		}
		// A top-level (unindented) key ends the section.
		if len(line) > 0 && line[0] != ' ' && line[0] != '\t' {
			break
		}
		// Exactly two-space indent, a bare key followed by a colon.
		if len(line) >= 2 && line[0] == ' ' && line[1] == ' ' && (len(line) == 2 || line[2] != ' ') {
			rest := strings.TrimRight(strings.TrimSpace(line[2:]), ":")
			if rest != "" && !strings.ContainsAny(rest, " \t") {
				providers = append(providers, rest)
			}
		}
	}
	if len(providers) == 0 {
		t.Fatal("could not extract providers from canonical providers.yaml")
	}
	return providers
}

// extractKeywords reads the canonical keyword constants and the base-URL
// aliases from the canonical spinloop.go.
func extractKeywords(t *testing.T, src string) (keywords []string, baseURLAliases []string) {
	t.Helper()
	constBlock := regexp.MustCompile(`(?s)const\s*\((.*?)\)`)
	m := constBlock.FindStringSubmatch(src)
	if m == nil {
		t.Fatal("could not find the const block in canonical spinloop.go")
	}
	kwConst := regexp.MustCompile(`kw\w+\s*=\s*"([^"]+)"`)
	for _, match := range kwConst.FindAllStringSubmatch(m[1], -1) {
		keywords = append(keywords, match[1])
	}
	if len(keywords) == 0 {
		t.Fatal("could not extract kw* constants from canonical spinloop.go")
	}
	// Base-URL aliases: the quoted strings on the case line that mentions
	// kwBaseURL.
	for _, line := range strings.Split(src, "\n") {
		if strings.Contains(line, "kwBaseURL") && strings.Contains(line, "case") {
			for _, match := range regexp.MustCompile(`"([^"]+)"`).FindAllStringSubmatch(line, -1) {
				baseURLAliases = append(baseURLAliases, match[1])
			}
			break
		}
	}
	if len(baseURLAliases) == 0 {
		t.Fatal("could not extract base-URL aliases from canonical spinloop.go")
	}
	return keywords, baseURLAliases
}

// extractModelSourceFlags reads the modelSourceFlags table from canonical
// cloud.go: provider -> the canonical flag keys naming its model.
func extractModelSourceFlags(t *testing.T, src string) map[string][]string {
	t.Helper()
	fn := regexp.MustCompile(`(?s)func\s+modelSourceFlags\s*\(runner string\)\s*\[\]string\s*\{(.*?)\n\}`)
	m := fn.FindStringSubmatch(src)
	if m == nil {
		t.Fatal("could not find modelSourceFlags in canonical cloud.go")
	}
	body := m[1]

	type caseInfo struct{ providers []string }
	current := caseInfo{}
	flags := map[string][]string{}
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "case") {
			// case "a": or case "a", "b":
			current = caseInfo{}
			casePart := line
			if colon := strings.Index(casePart, ":"); colon >= 0 {
				casePart = casePart[:colon]
			}
			for _, match := range regexp.MustCompile(`"([^"]+)"`).FindAllStringSubmatch(casePart, -1) {
				current.providers = append(current.providers, match[1])
			}
			continue
		}
		if strings.HasPrefix(line, "return []string{") {
			if len(current.providers) == 0 {
				continue // the `default: return nil` case — no flags
			}
			flagBody := line[strings.Index(line, "{")+1:]
			if end := strings.Index(flagBody, "}"); end >= 0 {
				flagBody = flagBody[:end]
			}
			var flagList []string
			for _, match := range regexp.MustCompile(`"([^"]+)"`).FindAllStringSubmatch(flagBody, -1) {
				flagList = append(flagList, match[1])
			}
			for _, provider := range current.providers {
				flags[provider] = flagList
			}
			current = caseInfo{}
		}
	}
	if len(flags) == 0 {
		t.Fatal("could not extract modelSourceFlags from canonical cloud.go")
	}
	return flags
}

func setEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	as := append([]string(nil), a...)
	bs := append([]string(nil), b...)
	sort.Strings(as)
	sort.Strings(bs)
	for i := range as {
		if as[i] != bs[i] {
			return false
		}
	}
	return true
}

func TestSyncWithCanonicalSource(t *testing.T) {
	ref := os.Getenv("SPINLOOP_REPO_REF")
	if ref == "" {
		ref = "main"
	}

	providersYAML := fetchRaw(t, ref, "internal/catalog/providers.yaml")
	spinloopGo := fetchRaw(t, ref, "internal/spinloop/spinloop.go")
	cloudGo := fetchRaw(t, ref, "cmd/spinloop/cloud.go")

	// Providers
	canonicalProviders := extractProviders(t, providersYAML)
	wantProviders := make([]string, 0, len(canonicalProviders))
	for _, p := range canonicalProviders {
		wantProviders = append(wantProviders, p)
	}
	gotProviders := make([]string, 0, len(KnownProviders))
	for p := range KnownProviders {
		gotProviders = append(gotProviders, p)
	}
	if !setEqual(wantProviders, gotProviders) {
		t.Errorf("provider catalogue drift:\n  canonical: %s\n  linter:    %s",
			strings.Join(canonicalProviders, ", "), strings.Join(gotProviders, ", "))
	}

	// Keywords
	canonicalKeywords, canonicalAliases := extractKeywords(t, spinloopGo)
	gotKeywords := Keywords()
	if !setEqual(canonicalKeywords, gotKeywords) {
		t.Errorf("keyword drift:\n  canonical: %s\n  linter:    %s",
			strings.Join(canonicalKeywords, ", "), strings.Join(gotKeywords, ", "))
	}

	// Base-URL aliases (the canonical case line lists the aliases; the canonical
	// keyword itself is the base URL keyword)
	wantAliases := append([]string{"baseurl"}, canonicalAliases...)
	gotAliases := BaseURLAliases()
	if !setEqual(wantAliases, gotAliases) {
		t.Errorf("base-URL alias drift:\n  canonical: %s\n  linter:    %s",
			strings.Join(wantAliases, ", "), strings.Join(gotAliases, ", "))
	}

	// Model-PARAM flags
	canonicalFlags := extractModelSourceFlags(t, cloudGo)
	for provider, flags := range canonicalFlags {
		got := ModelParamFlags(provider)
		if !setEqual(flags, got) {
			t.Errorf("model-PARAM flag drift for %s:\n  canonical: %s\n  linter:    %s",
				provider, strings.Join(flags, ", "), strings.Join(got, ", "))
		}
	}
	// The linter must not know a provider with flags the canonical source does not.
	for _, provider := range []string{"llamacpp", "mtplx", "unsloth", "vllm", "omlx", "openrouter", "ollama", "amazon-bedrock", "google-vertex", "google-vertex-anthropic", "mistral", "openai-compatible"} {
		if canonicalFlags[provider] == nil {
			if got := ModelParamFlags(provider); len(got) != 0 {
				t.Errorf("linter knows model-PARAM flags for %s the canonical source does not: %s", provider, strings.Join(got, ", "))
			}
		}
	}
}
