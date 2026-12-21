package models

import (
	"testing"

	geminijudge "github.com/hallelx2/llmgate/judge/gemini"
)

func TestJudgeProviderValidation(t *testing.T) {
	cases := map[string]struct {
		j  JudgeSettings
		ok bool
	}{
		"stored before providers existed": {JudgeSettings{APIKey: "k"}, true},
		"typesafe without a key":          {JudgeSettings{Provider: "typesafe"}, false},
		"gemini needs no key":             {JudgeSettings{Provider: "gemini"}, true},
		"gemini in eu":                    {JudgeSettings{Provider: "gemini", Location: "eu"}, true},
		"gemini single region":            {JudgeSettings{Provider: "gemini", Location: "us-central1"}, false},
		"unknown provider":                {JudgeSettings{Provider: "jev", APIKey: "k"}, false},
	}
	for name, tc := range cases {
		if err := tc.j.Validate(); (err == nil) != tc.ok {
			t.Errorf("%s: Validate() = %v, want ok=%v", name, err, tc.ok)
		}
	}
	if (JudgeSettings{APIKey: "k"}).ResolvedProvider() != JudgeTypeSafe {
		t.Error("an empty provider must read as TypeSafe")
	}
}

func TestTrimKeepsGeminiJudgeFields(t *testing.T) {
	j := trimJudge(JudgeSettings{Provider: " Gemini ", Project: " p ", Location: "EU", Priority: true, QuotaProject: " q ", Model: " gemini-decision-2 "})
	if j.Provider != JudgeGemini || j.Project != "p" || j.Location != "eu" || !j.Priority || j.QuotaProject != "q" || j.Model != "gemini-decision-2" {
		t.Errorf("trimmed = %+v", j)
	}
}

// Switching the Judge to Gemini must not carry the stored TypeSafe key
// along, and switching back without a key must be refused rather than
// reusing a key the update never named.
func TestAJudgeKeyIsKeptOnlyForTheSameProvider(t *testing.T) {
	stored := Settings{Judge: &JudgeSettings{APIKey: "typesafe-key-0001"}}
	out, err := Update{Judge: &JudgeSettings{Provider: "gemini", Project: "p"}}.apply(stored)
	if err != nil {
		t.Fatal(err)
	}
	if out.Judge.APIKey != "" {
		t.Errorf("the TypeSafe key leaked into the Gemini settings: %+v", out.Judge)
	}
	if _, err := (Update{Judge: &JudgeSettings{Provider: "typesafe"}}).apply(out); err == nil {
		t.Error("switching back to TypeSafe without a key was accepted")
	}
	// Same provider, model-only edit: the key stays.
	kept, err := Update{Judge: &JudgeSettings{Model: "jev-1.13.0"}}.apply(stored)
	if err != nil || kept.Judge.APIKey != "typesafe-key-0001" {
		t.Errorf("model-only edit lost the key: %+v, %v", kept.Judge, err)
	}
}

func TestBuildJudgeBuildsGeminiDecision(t *testing.T) {
	t.Setenv("GOOGLE_OAUTH_ACCESS_TOKEN", "test-token")
	j, err := BuildJudge(JudgeSettings{Provider: "gemini", Project: "vectorless-test", Location: "eu"})
	if err != nil {
		t.Fatal(err)
	}
	gj, ok := j.(*geminijudge.Judge)
	if !ok {
		t.Fatalf("BuildJudge returned %T, want *gemini.Judge", j)
	}
	if gj.Project() != "vectorless-test" || gj.Location() != "eu" || gj.Model() != geminijudge.DefaultModel {
		t.Errorf("judge = %s %s %s", gj.Project(), gj.Location(), gj.Model())
	}
}
