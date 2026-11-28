package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeSpinloop(t *testing.T, dir, content string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "Spinloop")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCollect_DirectoryWalks(t *testing.T) {
	dir := t.TempDir()
	writeSpinloop(t, filepath.Join(dir, "a"), "PROVIDER llamacpp\nALIAS a\n")
	writeSpinloop(t, filepath.Join(dir, "b", "nested"), "PROVIDER llamacpp\nALIAS b\n")
	// A non-Spinloop file must not be linted.
	if err := os.WriteFile(filepath.Join(dir, "not-a-spinloop"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A hidden directory must be skipped.
	writeSpinloop(t, filepath.Join(dir, ".hidden"), "PROVIDER llamacpp\nALIAS hidden\n")

	files, err := collect([]string{dir})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Errorf("collect = %v, want 2 files", files)
	}
}

func TestCollect_FilePassthrough(t *testing.T) {
	dir := t.TempDir()
	path := writeSpinloop(t, dir, "PROVIDER llamacpp\nALIAS a\n")
	files, err := collect([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0] != path {
		t.Errorf("collect = %v, want [%s]", files, path)
	}
}

func TestCollect_MissingPath(t *testing.T) {
	_, err := collect([]string{filepath.Join(t.TempDir(), "nope")})
	if err == nil {
		t.Error("collect = nil error, want stat error")
	}
}

func TestCollect_Deduplicates(t *testing.T) {
	dir := t.TempDir()
	path := writeSpinloop(t, dir, "PROVIDER llamacpp\nALIAS a\n")
	files, err := collect([]string{path, dir})
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Errorf("collect = %v, want 1 deduplicated file", files)
	}
}

func TestRun_Clean(t *testing.T) {
	dir := t.TempDir()
	writeSpinloop(t, dir, "PROVIDER llamacpp\nALIAS a\n")
	if code := run([]string{dir}); code != 0 {
		t.Errorf("run = %d, want 0", code)
	}
}

func TestRun_Problems(t *testing.T) {
	dir := t.TempDir()
	writeSpinloop(t, dir, "PROVIDER not-a-provider\nALIAS a\n")
	if code := run([]string{dir}); code != 1 {
		t.Errorf("run = %d, want 1", code)
	}
}

func TestRun_NoArgs(t *testing.T) {
	if code := run([]string{}); code != 2 {
		t.Errorf("run = %d, want 2", code)
	}
}

func TestRun_MissingPath(t *testing.T) {
	if code := run([]string{filepath.Join(t.TempDir(), "nope")}); code != 2 {
		t.Errorf("run = %d, want 2", code)
	}
}

func TestRun_EmptyDir(t *testing.T) {
	if code := run([]string{t.TempDir()}); code != 2 {
		t.Errorf("run = %d, want 2", code)
	}
}

func TestRun_Version(t *testing.T) {
	if code := run([]string{"-version"}); code != 0 {
		t.Errorf("run(-version) = %d, want 0", code)
	}
}

func TestUsage(t *testing.T) {
	// Usage prints to stderr; it must not panic or exit non-zero.
	usage()
}
