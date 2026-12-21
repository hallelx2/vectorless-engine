package config

import "testing"

func TestJudgeKeyFromEnv(t *testing.T) {
	t.Setenv("VLE_TYPESAFE_API_KEY", "")
	t.Setenv("TYPESAFE_API_KEY", "bare")
	c := Default()
	applyEnvOverrides(&c)
	if c.LLM.Judge.TypeSafe.APIKey != "bare" {
		t.Errorf("bare TYPESAFE_API_KEY not picked up: %q", c.LLM.Judge.TypeSafe.APIKey)
	}
	t.Setenv("VLE_TYPESAFE_API_KEY", "prefixed")
	c = Default()
	applyEnvOverrides(&c)
	if c.LLM.Judge.TypeSafe.APIKey != "prefixed" {
		t.Errorf("VLE_ prefix should win: %q", c.LLM.Judge.TypeSafe.APIKey)
	}
}

func TestJudgeIsOffByDefault(t *testing.T) {
	t.Setenv("VLE_TYPESAFE_API_KEY", "")
	t.Setenv("TYPESAFE_API_KEY", "")
	c := Default()
	applyEnvOverrides(&c)
	if c.LLM.Judge.TypeSafe.APIKey != "" {
		t.Errorf("no key configured, got %q", c.LLM.Judge.TypeSafe.APIKey)
	}
}

func TestJudgeDriverResolvesByTheOriginalRuleWhenUnset(t *testing.T) {
	if got := (JudgeBlock{}).JudgeDriver(); got != "none" {
		t.Errorf("no key, no driver = %q, want none", got)
	}
	if got := (JudgeBlock{TypeSafe: TypeSafeBlock{APIKey: "k"}}).JudgeDriver(); got != "typesafe" {
		t.Errorf("key, no driver = %q, want typesafe", got)
	}
	// An explicit driver wins over a key that happens to be set, so a
	// stale TYPESAFE_API_KEY cannot silently put Jev back.
	if got := (JudgeBlock{Driver: "gemini", TypeSafe: TypeSafeBlock{APIKey: "k"}}).JudgeDriver(); got != "gemini" {
		t.Errorf("driver gemini with a key = %q, want gemini", got)
	}
	if got := (JudgeBlock{Driver: "none", TypeSafe: TypeSafeBlock{APIKey: "k"}}).JudgeDriver(); got != "none" {
		t.Errorf("driver none with a key = %q, want none", got)
	}
}

func TestGeminiJudgeFromEnv(t *testing.T) {
	t.Setenv("VLE_LLM_JUDGE_DRIVER", "gemini")
	t.Setenv("VLE_LLM_JUDGE_GEMINI_PROJECT", "vectorless-prod")
	t.Setenv("VLE_LLM_JUDGE_GEMINI_LOCATION", "eu")
	t.Setenv("VLE_LLM_JUDGE_GEMINI_MODEL", "gemini-decision-2")
	t.Setenv("VLE_LLM_JUDGE_GEMINI_PRIORITY", "true")
	t.Setenv("VLE_LLM_JUDGE_GEMINI_QUOTA_PROJECT", "quota-proj")
	c := Default()
	applyEnvOverrides(&c)
	g := c.LLM.Judge.Gemini
	if c.LLM.Judge.Driver != "gemini" || g.Project != "vectorless-prod" || g.Location != "eu" ||
		g.Model != "gemini-decision-2" || !g.Priority || g.QuotaProject != "quota-proj" {
		t.Errorf("judge = %+v", c.LLM.Judge)
	}
}

func TestJudgeDriverIsValidated(t *testing.T) {
	cases := map[string]struct {
		block   JudgeBlock
		wantErr bool
	}{
		"unset":                {JudgeBlock{}, false},
		"gemini":               {JudgeBlock{Driver: "gemini"}, false},
		"none":                 {JudgeBlock{Driver: "none"}, false},
		"typesafe with key":    {JudgeBlock{Driver: "typesafe", TypeSafe: TypeSafeBlock{APIKey: "k"}}, false},
		"typesafe without key": {JudgeBlock{Driver: "typesafe"}, true},
		"unknown":              {JudgeBlock{Driver: "jev"}, true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			c := Default()
			c.Database.URL = defaultLocalDatabaseURL
			c.LLM.Judge = tc.block
			err := c.Validate()
			if (err != nil) != tc.wantErr {
				t.Errorf("Validate() = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
