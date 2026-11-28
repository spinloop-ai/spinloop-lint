package envref

import (
	"strings"
	"testing"
)

func TestValidate_ValidReferences(t *testing.T) {
	cases := []string{
		"plain value",
		"$FOO",
		"${FOO}",
		"${FOO:-default}",
		"${FOO:-default} tail",
		"$$literal",
		"costs $5",
		"a $1 b $2",
		"${FOO}/path/${BAR:-baz}",
	}
	for _, c := range cases {
		if err := Validate(c); err != nil {
			t.Errorf("Validate(%q) = %v, want nil", c, err)
		}
	}
}

func TestValidate_MalformedReferences(t *testing.T) {
	cases := []struct {
		in  string
		msg string
	}{
		{"${UNTERMINATED", "unterminated"},
		{"${1FOO}", "invalid"},
		{"${}", "invalid"},
		{"${FOO:+x}", "unsupported"},
		{"${FOO:x}", "unsupported"},
		{"${FOO:-", "unterminated"},
	}
	for _, c := range cases {
		err := Validate(c.in)
		if err == nil {
			t.Errorf("Validate(%q) = nil, want error", c.in)
			continue
		}
		if !strings.Contains(err.Error(), c.msg) {
			t.Errorf("Validate(%q) = %v, want error containing %q", c.in, err, c.msg)
		}
	}
}

func TestExpand_ResolvesAgainstEnvironment(t *testing.T) {
	t.Setenv("SPINLOOP_LINT_TEST_VAR", "resolved")
	t.Setenv("SPINLOOP_LINT_TEST_EMPTY", "")

	got, err := Expand("value $SPINLOOP_LINT_TEST_VAR here")
	if err != nil {
		t.Fatal(err)
	}
	if got != "value resolved here" {
		t.Errorf("Expand = %q, want %q", got, "value resolved here")
	}

	got, err = Expand("${SPINLOOP_LINT_TEST_EMPTY:-fallback}")
	if err != nil {
		t.Fatal(err)
	}
	if got != "fallback" {
		t.Errorf("Expand empty-with-default = %q, want %q", got, "fallback")
	}

	got, err = Expand("$$")
	if err != nil {
		t.Fatal(err)
	}
	if got != "$" {
		t.Errorf("Expand($$) = %q, want %q", got, "$")
	}

	// A $ before anything that cannot start a name stays literal.
	got, err = Expand("cost $5")
	if err != nil {
		t.Fatal(err)
	}
	if got != "cost $5" {
		t.Errorf("Expand literal $ = %q, want %q", got, "cost $5")
	}

	if _, err := Expand("${UNTERMINATED"); err == nil {
		t.Error("Expand(${UNTERMINATED) = nil, want error")
	}
}
