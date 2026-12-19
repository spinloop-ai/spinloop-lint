package spinloop

import (
	"strings"
	"testing"
)

func findings(t *testing.T, data string) []string {
	t.Helper()
	_, fs := Parse(data, "Spinloop")
	msgs := make([]string, 0, len(fs))
	for _, f := range fs {
		msgs = append(msgs, f.Msg)
	}
	return msgs
}

func TestParse_ValidFile(t *testing.T) {
	data := `# a comment
PROVIDER llamacpp
ALIAS my-model
CONTEXT 128k
OUTPUT 32k
PARALLEL 2
BASEURL https://gateway/v1
PRESET ./preset.ini
PARAM ngl = 99
PARAM jinja
ENV AWS_PROFILE=prod
ENV EMPTY=
`
	s, fs := Parse(data, "Spinloop")
	if len(fs) != 0 {
		t.Fatalf("findings = %v, want none", fs)
	}
	if s.Provider != "llamacpp" {
		t.Errorf("Provider = %q, want llamacpp", s.Provider)
	}
	if s.Alias != "my-model" {
		t.Errorf("Alias = %q, want my-model", s.Alias)
	}
	if s.Context != "128k" {
		t.Errorf("Context = %q, want 128k", s.Context)
	}
	if s.Output != "32k" {
		t.Errorf("Output = %q, want 32k", s.Output)
	}
	if s.Parallel != "2" {
		t.Errorf("Parallel = %q, want 2", s.Parallel)
	}
	if s.BaseURL != "https://gateway/v1" {
		t.Errorf("BaseURL = %q, want https://gateway/v1", s.BaseURL)
	}
	if s.Preset != "./preset.ini" {
		t.Errorf("Preset = %q, want ./preset.ini", s.Preset)
	}
	if len(s.Params) != 2 || s.Params[0].Key != "ngl" || s.Params[0].Value != "99" {
		t.Errorf("Params = %+v, want [ngl=99]", s.Params)
	}
	if s.Params[1].Key != "jinja" || s.Params[1].Value != "" {
		t.Errorf("Params[1] = %+v, want bare jinja", s.Params[1])
	}
	if len(s.Env) != 2 || s.Env[0].Key != "AWS_PROFILE" || s.Env[0].Value != "prod" {
		t.Errorf("Env = %+v, want [AWS_PROFILE=prod]", s.Env)
	}
	if s.Env[1].Key != "EMPTY" || s.Env[1].Value != "" {
		t.Errorf("Env[1] = %+v, want [EMPTY=]", s.Env[1])
	}
}

func TestParse_CaseInsensitiveKeywords(t *testing.T) {
	s, fs := Parse("provider llamacpp\nalias my-model\n", "Spinloop")
	if len(fs) != 0 {
		t.Fatalf("findings = %v, want none", fs)
	}
	if s.Provider != "llamacpp" || s.Alias != "my-model" {
		t.Errorf("parsed = %+v, want provider=llamacpp alias=my-model", s)
	}
}

func TestParse_BaseURLAliases(t *testing.T) {
	for _, kw := range []string{"BASEURL", "BASE-URL", "BASE_URL", "URL"} {
		s, fs := Parse("PROVIDER llamacpp\n"+kw+" https://x/v1\nALIAS m\n", "Spinloop")
		if len(fs) != 0 {
			t.Errorf("%s: findings = %v, want none", kw, fs)
		}
		if s.BaseURL != "https://x/v1" {
			t.Errorf("%s: BaseURL = %q", kw, s.BaseURL)
		}
	}
}

func TestParse_Errors(t *testing.T) {
	cases := []struct {
		name string
		data string
		want string
	}{
		{"unknown keyword", "PROVIDER llamacpp\nWAT x\n", "unknown keyword"},
		{"remote", "PROVIDER llamacpp\nREMOTE foo\n", "REMOTE instruction was removed"},
		{"duplicate provider", "PROVIDER llamacpp\nPROVIDER vllm\n", "duplicate PROVIDER"},
		{"duplicate context", "PROVIDER llamacpp\nALIAS m\nCONTEXT 1k\nCONTEXT 2k\n", "duplicate CONTEXT"},
		{"missing value", "PROVIDER\n", "needs a value"},
		{"too many values", "PROVIDER llamacpp extra\n", "takes a single value"},
		{"bad param key", "PROVIDER llamacpp\nALIAS m\nPARAM = 1\n", "PARAM takes a non-empty key"},
		{"bad env", "PROVIDER llamacpp\nALIAS m\nENV =value\n", "ENV takes KEY=VALUE"},
		{"param with empty key", "PROVIDER llamacpp\nALIAS m\nPARAM\n", "PARAM takes a non-empty key"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			msgs := findings(t, c.data)
			if len(msgs) == 0 {
				t.Fatalf("no findings, want one containing %q", c.want)
			}
			found := false
			for _, m := range msgs {
				if strings.Contains(m, c.want) {
					found = true
				}
			}
			if !found {
				t.Errorf("findings = %v, want one containing %q", msgs, c.want)
			}
		})
	}
}

func TestValidate_MissingProvider(t *testing.T) {
	s, _ := Parse("ALIAS m\n", "Spinloop")
	fs := Validate(s)
	if len(fs) == 0 || !strings.Contains(fs[0].Msg, "missing a PROVIDER") {
		t.Errorf("findings = %v, want missing PROVIDER", fs)
	}
}

func TestValidate_UnknownProvider(t *testing.T) {
	s, _ := Parse("PROVIDER not-a-provider\nALIAS m\n", "Spinloop")
	fs := Validate(s)
	found := false
	for _, f := range fs {
		if strings.Contains(f.Msg, "unknown provider") {
			found = true
		}
	}
	if !found {
		t.Errorf("findings = %v, want unknown provider", fs)
	}
}

func TestValidate_MistralProvider(t *testing.T) {
	// mistral is a hosted provider like openrouter: MODEL/ALIAS/CONTEXT/
	// OUTPUT and an optional BASEURL are accepted, with nothing to serve
	// locally.
	s, fs := Parse("PROVIDER mistral\nMODEL    mistral-5-flash\nALIAS    mistral-5-flash\nCONTEXT  1M\nOUTPUT   256K\n", "Spinloop")
	fs = append(fs, Validate(s)...)
	if len(fs) != 0 {
		t.Errorf("findings = %v, want none for a valid mistral Spinloop", fs)
	}
	// An optional BASEURL override is accepted too.
	s, fs = Parse("PROVIDER mistral\nALIAS m\nBASEURL https://api.mistral.ai/v1\n", "Spinloop")
	fs = append(fs, Validate(s)...)
	if len(fs) != 0 {
		t.Errorf("findings = %v, want none for mistral with BASEURL", fs)
	}
}

func TestValidate_MistralKnownInUnknownMessage(t *testing.T) {
	// The unknown-provider message must list mistral among the known ones.
	s, _ := Parse("PROVIDER not-a-provider\nALIAS m\n", "Spinloop")
	fs := Validate(s)
	for _, f := range fs {
		if strings.Contains(f.Msg, "unknown provider") && strings.Contains(f.Msg, "mistral") {
			return
		}
	}
	t.Errorf("findings = %v, want unknown provider listing mistral", fs)
}

func TestValidate_MissingModel(t *testing.T) {
	s, _ := Parse("PROVIDER llamacpp\nCONTEXT 128k\n", "Spinloop")
	fs := Validate(s)
	found := false
	for _, f := range fs {
		if strings.Contains(f.Msg, "at least one of MODEL or ALIAS") {
			found = true
		}
	}
	if !found {
		t.Errorf("findings = %v, want missing MODEL/ALIAS", fs)
	}
}

func TestValidate_ParamModelStandsIn(t *testing.T) {
	// llamacpp: PARAM hf stands in for MODEL.
	s, _ := Parse("PROVIDER llamacpp\nPARAM hf = org/model:quant\n", "Spinloop")
	fs := Validate(s)
	for _, f := range fs {
		if strings.Contains(f.Msg, "at least one of MODEL or ALIAS") {
			t.Errorf("findings = %v, want no missing-model finding", fs)
		}
	}
	// vllm: the model is positional, so no PARAM stands in.
	s, _ = Parse("PROVIDER vllm\nPARAM hf = org/model:quant\n", "Spinloop")
	fs = Validate(s)
	found := false
	for _, f := range fs {
		if strings.Contains(f.Msg, "at least one of MODEL or ALIAS") {
			found = true
		}
	}
	if !found {
		t.Errorf("findings = %v, want missing-model finding for vllm", fs)
	}
	// mistral: hosted, takes no engine PARAMs, so no PARAM stands in.
	s, _ = Parse("PROVIDER mistral\nPARAM model = mistral-5-flash\n", "Spinloop")
	fs = Validate(s)
	found = false
	for _, f := range fs {
		if strings.Contains(f.Msg, "at least one of MODEL or ALIAS") {
			found = true
		}
	}
	if !found {
		t.Errorf("findings = %v, want missing-model finding for mistral", fs)
	}
}

func TestValidate_Sizes(t *testing.T) {
	cases := []struct {
		name string
		data string
		want string
	}{
		{"context parses", "PROVIDER llamacpp\nALIAS m\nCONTEXT 128k\n", ""},
		{"fractional", "PROVIDER llamacpp\nALIAS m\nCONTEXT 1.5m\n", ""},
		{"commas", "PROVIDER llamacpp\nALIAS m\nCONTEXT 128,000\n", ""},
		{"bad size", "PROVIDER llamacpp\nALIAS m\nCONTEXT 12x\n", "invalid size"},
		{"output exceeds context", "PROVIDER llamacpp\nALIAS m\nCONTEXT 128k\nOUTPUT 256k\n", "cannot exceed"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, _ := Parse(c.data, "Spinloop")
			fs := Validate(s)
			if c.want == "" {
				if len(fs) != 0 {
					t.Errorf("findings = %v, want none", fs)
				}
				return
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

func TestValidate_Parallel(t *testing.T) {
	s, _ := Parse("PROVIDER llamacpp\nALIAS m\nPARALLEL 0\n", "Spinloop")
	fs := Validate(s)
	found := false
	for _, f := range fs {
		if strings.Contains(f.Msg, "positive integer") {
			found = true
		}
	}
	if !found {
		t.Errorf("findings = %v, want PARALLEL finding", fs)
	}
}

func TestValidate_EnvName(t *testing.T) {
	s, _ := Parse("PROVIDER llamacpp\nALIAS m\nENV 1BAD=value\n", "Spinloop")
	fs := Validate(s)
	found := false
	for _, f := range fs {
		if strings.Contains(f.Msg, "not a valid name") {
			found = true
		}
	}
	if !found {
		t.Errorf("findings = %v, want ENV name finding", fs)
	}
}

func TestValidate_EnvRefGrammar(t *testing.T) {
	s, _ := Parse("PROVIDER llamacpp\nALIAS m\nCONTEXT ${UNTERMINATED\n", "Spinloop")
	fs := Validate(s)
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
