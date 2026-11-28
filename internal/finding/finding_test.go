package finding

import (
	"strings"
	"testing"
)

func TestFinding_String(t *testing.T) {
	withLine := Finding{File: "Spinloop", Line: 3, Msg: "boom"}
	if got := withLine.String(); got != "Spinloop:3: boom" {
		t.Errorf("String = %q, want %q", got, "Spinloop:3: boom")
	}
	fileLevel := Finding{File: "Spinloop", Msg: "boom"}
	if got := fileLevel.String(); got != "Spinloop: boom" {
		t.Errorf("String = %q, want %q", got, "Spinloop: boom")
	}
}

func TestRender_SortsAndSummarizes(t *testing.T) {
	fs := []Finding{
		{File: "b/Spinloop", Line: 2, Msg: "second"},
		{File: "a/Spinloop", Line: 1, Msg: "first"},
		{File: "a/Spinloop", Line: 0, Msg: "file-level"},
	}
	got := Render(fs)
	if strings.Index(got, "a/Spinloop: boom") < 0 && !strings.Contains(got, "a/Spinloop: file-level") {
		t.Errorf("Render = %q, want file-level finding for a", got)
	}
	lines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	if !strings.Contains(lines[0], "a/Spinloop") {
		t.Errorf("first line = %q, want a/Spinloop first (sorted)", lines[0])
	}
	if !strings.Contains(lines[len(lines)-1], "3 problem(s) in 2 file(s)") {
		t.Errorf("summary = %q, want 3 problems in 2 files", lines[len(lines)-1])
	}
}
