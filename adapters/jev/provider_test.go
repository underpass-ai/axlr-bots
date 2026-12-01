package jev

import "testing"

// A node reaches Jev through OpenRouter unless it names TypeSafe; each
// provider has its endpoint, its key and its default model.
func TestProviders(t *testing.T) {
	if DefaultProvider != ProviderOpenRouter {
		t.Errorf("default provider = %s", DefaultProvider)
	}
	for name, want := range map[string]Provider{"openrouter": ProviderOpenRouter, " typesafe ": ProviderTypeSafe} {
		if got, err := ParseProvider(name); err != nil || got != want {
			t.Errorf("%q = %q %v", name, got, err)
		}
	}
	for _, bad := range []string{"", "OpenRouter", "anthropic", "typesafe.ai"} {
		if _, err := ParseProvider(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	for provider, want := range map[Provider][4]string{
		ProviderOpenRouter: {"https://openrouter.ai/api/v1/systemone", "OPENROUTER_API_KEY", "jev-1.14", "OpenRouter"},
		ProviderTypeSafe:   {"https://api.typesafe.ai/v1/systemone", "TYPESAFE_API_KEY", "jev-1.14.0", "TypeSafe"},
	} {
		if got := [4]string{provider.Endpoint(), provider.KeyEnv(), provider.DefaultModel(), provider.Name()}; got != want || !provider.Valid() {
			t.Errorf("%s = %v, want %v", provider, got, want)
		}
	}
	if Provider("").Valid() || Provider("other").Valid() {
		t.Error("an unknown provider is valid")
	}
}

// The model an answer names must be the one asked. TypeSafe names it as
// asked; OpenRouter may put its vendor prefix and a snapshot's 8-digit
// date around it, and nothing else.
func TestTheAnsweredModelMustBeTheOneAsked(t *testing.T) {
	cases := []struct {
		provider        Provider
		asked, answered string
		accepted        bool
	}{
		{ProviderOpenRouter, "jev-1.14", "jev-1.14", true},
		{ProviderOpenRouter, "jev-1.14", "typesafe/jev-1.14", true},
		{ProviderOpenRouter, "jev-1.13", "typesafe/jev-1.13-20260917", true},
		{ProviderOpenRouter, "jev-1.14.0", "typesafe/jev-1.14.0-20261120", true},
		{ProviderOpenRouter, "jev-1.13", "typesafe/jev-1.13-2026091", false},
		{ProviderOpenRouter, "jev-1.13", "typesafe/jev-1.13-202609170", false},
		{ProviderOpenRouter, "jev-1.13", "typesafe/jev-1.13-2026091x", false},
		{ProviderOpenRouter, "jev-1.13", "typesafe/jev-1.13_20260917", false},
		{ProviderOpenRouter, "jev-1.13", "typesafe/jev-1.13-", false},
		{ProviderOpenRouter, "jev-1.13", "jev-1.13-20260917", false},
		{ProviderOpenRouter, "jev-1.13", "other/jev-1.13", false},
		{ProviderOpenRouter, "jev-1.13", "other/jev-1.13-20260917", false},
		{ProviderOpenRouter, "jev-1.13", "typesafe/jev-1.14", false},
		{ProviderOpenRouter, "jev-1.1", "typesafe/jev-1.13", false},
		{ProviderOpenRouter, "jev-1.14", "typesafe/jev-latest", false},
		{ProviderOpenRouter, "jev-1.14", "", false},
		{ProviderTypeSafe, "jev-1.14.0", "jev-1.14.0", true},
		{ProviderTypeSafe, "jev-1.14.0", "typesafe/jev-1.14.0", false},
		{ProviderTypeSafe, "jev-1.14.0", "typesafe/jev-1.14.0-20261120", false},
		{ProviderTypeSafe, "jev-1.14.0", "jev-1.14", false},
	}
	for _, c := range cases {
		if got := c.provider.Answered(c.asked, c.answered); got != c.accepted {
			t.Errorf("%s asked %q, answered %q: accepted = %v", c.provider, c.asked, c.answered, got)
		}
	}
}
