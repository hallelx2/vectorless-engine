package models

import "testing"

func TestAnthropicThinkingAndEffortAreValidated(t *testing.T) {
	ok := Generative{Provider: ProviderAnthropic, APIKey: "k", Thinking: "disabled", Effort: "low"}
	if err := ok.Validate(); err != nil {
		t.Fatalf("valid anthropic settings refused: %v", err)
	}
	bad := []Generative{
		{Provider: ProviderAnthropic, APIKey: "k", Thinking: "enabled"},
		{Provider: ProviderAnthropic, APIKey: "k", Effort: "extreme"},
		{Provider: ProviderOpenAI, APIKey: "k", Thinking: "disabled"},
	}
	for _, g := range bad {
		if err := g.Validate(); err == nil {
			t.Errorf("%+v accepted", g)
		}
	}
}
