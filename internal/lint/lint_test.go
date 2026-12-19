package lint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLintSpinloop_Clean(t *testing.T) {
	dir := t.TempDir()
	spinloop := filepath.Join(dir, "Spinloop")
	write(t, spinloop, "PROVIDER llamacpp\nALIAS my-model\nCONTEXT 128k\n")
	fs := LintSpinloop(spinloop)
	if len(fs) != 0 {
		t.Errorf("findings = %v, want none", fs)
	}
}

func TestLintSpinloop_MistralProvider(t *testing.T) {
	// The hosted mistral provider (spinloop-ai/spinloop#359) must lint clean
	// end-to-end through the entry point the CLI uses — the path that reported
	// `unknown provider "mistral"` before the catalogue was updated.
	dir := t.TempDir()
	spinloop := filepath.Join(dir, "Spinloop")
	write(t, spinloop, "PROVIDER mistral\nMODEL    mistral-5-flash\nALIAS    mistral-5-flash\nCONTEXT  1M\nOUTPUT   256K\n")
	fs := LintSpinloop(spinloop)
	for _, f := range fs {
		if strings.Contains(f.Msg, "unknown provider") {
			t.Errorf("finding = %q, want mistral accepted as a known provider", f.Msg)
		}
	}
	if len(fs) != 0 {
		t.Errorf("findings = %v, want none", fs)
	}
}

func TestLintSpinloop_MissingFile(t *testing.T) {
	fs := LintSpinloop(filepath.Join(t.TempDir(), "Spinloop"))
	if len(fs) == 0 {
		t.Fatal("findings = none, want cannot-read finding")
	}
	if !strings.Contains(fs[0].Msg, "cannot read Spinloop") {
		t.Errorf("finding = %q, want cannot read", fs[0].Msg)
	}
}

func TestLintSpinloop_PresetLint(t *testing.T) {
	dir := t.TempDir()
	spinloop := filepath.Join(dir, "Spinloop")
	write(t, spinloop, "PROVIDER llamacpp\nALIAS my-model\nPRESET ./preset.ini\n")
	write(t, filepath.Join(dir, "preset.ini"), "[*]\nctx-size = 4096\n\n[other]\nhf = org/m\n\n[mine]\nhf = org/m2\n")
	fs := LintSpinloop(spinloop)
	found := false
	for _, f := range fs {
		if strings.Contains(f.Msg, "no [my-model] section") {
			found = true
		}
	}
	if !found {
		t.Errorf("findings = %v, want no-[my-model]-section finding", fs)
	}
}

func TestLintSpinloop_MissingPreset(t *testing.T) {
	dir := t.TempDir()
	spinloop := filepath.Join(dir, "Spinloop")
	write(t, spinloop, "PROVIDER llamacpp\nALIAS m\nPRESET ./missing.ini\n")
	fs := LintSpinloop(spinloop)
	found := false
	for _, f := range fs {
		if strings.Contains(f.Msg, "cannot read preset file") {
			found = true
		}
	}
	if !found {
		t.Errorf("findings = %v, want cannot-read-preset finding", fs)
	}
}

func TestLintSpinloop_PresetURLSkipped(t *testing.T) {
	dir := t.TempDir()
	spinloop := filepath.Join(dir, "Spinloop")
	write(t, spinloop, "PROVIDER llamacpp\nALIAS m\nPRESET https://example.com/preset.ini\n")
	fs := LintSpinloop(spinloop)
	if len(fs) != 0 {
		t.Errorf("findings = %v, want none (URL preset skipped offline)", fs)
	}
}

func TestLintSpinloop_EnvRefPresetPathSkipped(t *testing.T) {
	dir := t.TempDir()
	spinloop := filepath.Join(dir, "Spinloop")
	// ${UNTERMINATED is grammar-invalid, so the preset check is skipped and
	// the Spinloop itself reports the env-ref error.
	write(t, spinloop, "PROVIDER llamacpp\nALIAS m\nPRESET ${UNTERMINATED\n")
	fs := LintSpinloop(spinloop)
	found := false
	for _, f := range fs {
		if strings.Contains(f.Msg, "unterminated") {
			found = true
		}
	}
	if !found {
		t.Errorf("findings = %v, want env-ref finding", fs)
	}
}
