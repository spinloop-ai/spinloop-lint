package preset

import (
	"strings"
	"testing"
)

func TestParse_ValidPreset(t *testing.T) {
	data := `[*]
ctx-size = 262144
# a comment

[my-model]
hf = org/model:quant
top-p: 1.0

[other-model]
top-k = 20
`
	p, fs := Parse(data, "preset.ini")
	if len(fs) != 0 {
		t.Fatalf("findings = %v, want none", fs)
	}
	if len(p.Global) != 1 || p.Global[0].Key != "ctx-size" || p.Global[0].Value != "262144" {
		t.Errorf("Global = %+v, want [ctx-size=262144]", p.Global)
	}
	if len(p.Sections) != 2 {
		t.Fatalf("Sections = %+v, want 2 sections", p.Sections)
	}
	if p.Sections[0].Name != "my-model" || len(p.Sections[0].Params) != 2 {
		t.Errorf("Sections[0] = %+v, want my-model with 2 params", p.Sections[0])
	}
	if p.Sections[1].Name != "other-model" {
		t.Errorf("Sections[1].Name = %q, want other-model", p.Sections[1].Name)
	}
}

func TestParse_GlobalSectionAliases(t *testing.T) {
	for _, name := range []string{"*", "global", "GLOBAL", "*"} {
		p, fs := Parse("["+name+"]\nctx-size = 4096\n[model]\nhf = org/m\n", "preset.ini")
		if len(fs) != 0 {
			t.Errorf("[%s]: findings = %v", name, fs)
		}
		if len(p.Global) != 1 {
			t.Errorf("[%s]: Global = %+v, want 1 global param", name, p.Global)
		}
	}
}

func TestParse_Comments(t *testing.T) {
	// A #/; after whitespace starts a comment; a value embedding # without a
	// preceding space stays intact.
	p, fs := Parse("[*]\ntop-p = 1.0 # a comment\nctx-size = 4096\n", "preset.ini")
	if len(fs) != 0 {
		t.Fatalf("findings = %v", fs)
	}
	if len(p.Global) != 2 || p.Global[0].Value != "1.0" {
		t.Errorf("Global = %+v, want [top-p=1.0, ctx-size=4096]", p.Global)
	}
	p, fs = Parse("[*]\nprompt = a # b\n", "preset.ini")
	if len(fs) != 0 {
		t.Fatalf("findings = %v", fs)
	}
	// "#" after a space IS a comment, so the value is "a".
	if p.Global[0].Value != "a" {
		t.Errorf("value = %q, want %q", p.Global[0].Value, "a")
	}
}

func TestParse_Errors(t *testing.T) {
	cases := []struct {
		name string
		data string
		want string
	}{
		{"malformed header", "[not closed\n", "malformed section header"},
		{"empty section name", "[]\n", "empty section name"},
		{"entry without separator", "[model]\nnot-a-key-value\n", "expected `key = value`"},
		{"entry with empty key", "[model]\n= value\n", "expected `key = value`"},
		{"bad env ref", "[model]\nhf = ${UNTERMINATED\n", "unterminated"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, fs := Parse(c.data, "preset.ini")
			if len(fs) == 0 {
				t.Fatalf("no findings, want one containing %q", c.want)
			}
			found := false
			for _, f := range fs {
				if strings.Contains(f.Msg, c.want) {
					found = true
				}
			}
			if !found {
				t.Errorf("findings = %v, want one containing %q", fs, c.want)
			}
		})
	}
}

func TestValidate_NoSections(t *testing.T) {
	p, _ := Parse("[*]\nctx-size = 4096\n", "preset.ini")
	fs := Validate(p, "model")
	found := false
	for _, f := range fs {
		if strings.Contains(f.Msg, "no model sections") {
			found = true
		}
	}
	if !found {
		t.Errorf("findings = %v, want no-sections finding", fs)
	}
}

func TestValidate_DuplicateSections(t *testing.T) {
	p, _ := Parse("[a]\nhf = org/m\n\n[b]\nhf = org/m2\n\n[a]\nhf = org/m3\n", "preset.ini")
	fs := Validate(p, "a")
	found := false
	for _, f := range fs {
		if strings.Contains(f.Msg, "duplicate section") {
			found = true
		}
	}
	if !found {
		t.Errorf("findings = %v, want duplicate section", fs)
	}
}

func TestValidate_SectionSelection(t *testing.T) {
	// Multi-section preset, ALIAS matches one.
	p, _ := Parse("[*]\nhf = org/m\n\n[a]\ntop-p = 1.0\n\n[b]\ntop-k = 20\n", "preset.ini")
	if fs := Validate(p, "a"); len(fs) != 0 {
		t.Errorf("findings = %v, want none", fs)
	}
	// Multi-section, no match.
	if fs := Validate(p, "c"); len(fs) == 0 {
		t.Error("findings = none, want no-section finding")
	} else {
		found := false
		for _, f := range fs {
			if strings.Contains(f.Msg, "no [c] section") {
				found = true
			}
		}
		if !found {
			t.Errorf("findings = %v, want no-[c]-section finding", fs)
		}
	}
	// Multi-section, no model name at all.
	if fs := Validate(p, ""); len(fs) == 0 {
		t.Error("findings = none, want set-ALIAS finding")
	} else {
		found := false
		for _, f := range fs {
			if strings.Contains(f.Msg, "set ALIAS") {
				found = true
			}
		}
		if !found {
			t.Errorf("findings = %v, want set-ALIAS finding", fs)
		}
	}
	// Single-section preset, no model name: fine.
	p, _ = Parse("[*]\nhf = org/m\n\n[only]\ntop-p = 1.0\n", "preset.ini")
	if fs := Validate(p, ""); len(fs) != 0 {
		t.Errorf("findings = %v, want none for single-section preset", fs)
	}
	// Single-section, mismatched name: fine (label-only serving).
	if fs := Validate(p, "different"); len(fs) != 0 {
		t.Errorf("findings = %v, want none for single-section mismatch", fs)
	}
}
