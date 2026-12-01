package main

import (
	"strings"
	"testing"

	"github.com/underpass-ai/axlr-bots/adapters/jev"
)

// The jev runtime is on only with the key of the node's Jev provider:
// OpenRouter's key does not turn on a node that reaches Jev through
// TypeSafe, nor TypeSafe's one through OpenRouter. The lines name the
// provider and the model, or the variable that is missing, never a key.
func TestTheJevRuntimeNeedsTheKeyOfItsProvider(t *testing.T) {
	keys := func(set ...string) func(string) string {
		return func(name string) string {
			for _, variable := range set {
				if variable == name {
					return "test-secret-value"
				}
			}
			return ""
		}
	}
	cases := []struct {
		provider jev.Provider
		model    string
		env      func(string) string
		on       bool
		line     string
	}{
		{jev.ProviderOpenRouter, "", keys("OPENROUTER_API_KEY"), true, "node: jev runtime on (openrouter jev-1.14)"},
		{jev.ProviderOpenRouter, "jev-1.13", keys("OPENROUTER_API_KEY"), true, "node: jev runtime on (openrouter jev-1.13)"},
		{jev.ProviderOpenRouter, "", keys("TYPESAFE_API_KEY"), false, "node: OPENROUTER_API_KEY is not set: Jev bots are not run here (Jev provider openrouter)"},
		{jev.ProviderTypeSafe, "", keys("TYPESAFE_API_KEY"), true, "node: jev runtime on (typesafe jev-1.14.0)"},
		{jev.ProviderTypeSafe, "", keys("OPENROUTER_API_KEY"), false, "node: TYPESAFE_API_KEY is not set: Jev bots are not run here (Jev provider typesafe)"},
		{jev.ProviderTypeSafe, "", keys(), false, "node: TYPESAFE_API_KEY is not set: Jev bots are not run here (Jev provider typesafe)"},
	}
	for _, c := range cases {
		judge, line, err := jevRuntime{Provider: c.provider, Model: c.model, Env: c.env}.judge()
		if err != nil || (judge != nil) != c.on || line != c.line || strings.Contains(line, "test-secret-value") {
			t.Errorf("%s %q: judge %v, line %q, %v", c.provider, c.model, judge != nil, line, err)
		}
		if judge != nil && judge.Provider() != c.provider {
			t.Errorf("%s: the client asks %s", c.provider, judge.Provider())
		}
	}
	// A -latest alias is a setting the node refuses to start with.
	if _, _, err := (jevRuntime{Provider: jev.ProviderOpenRouter, Model: "jev-latest", Env: keys("OPENROUTER_API_KEY")}).judge(); err == nil {
		t.Error("jev-latest accepted")
	}
}

// The node reaches Jev through OpenRouter unless told otherwise, and
// refuses a provider it does not know.
func TestTheNodeDefaultsToOpenRouterAndRefusesAnUnknownProvider(t *testing.T) {
	t.Setenv("AXLR_NODE_JEV_PROVIDER", "")
	if jev.DefaultProvider != jev.ProviderOpenRouter {
		t.Fatalf("default provider = %s", jev.DefaultProvider)
	}
	var stdout, stderr strings.Builder
	if code := run([]string{"--control", "unix:///nonexistent.sock", "--jev-provider", "anthropic", "--state", t.TempDir()}, &stdout, &stderr); code != exitUsage || !strings.Contains(stderr.String(), "--jev-provider") {
		t.Errorf("exit %d: %s", code, stderr.String())
	}
	t.Setenv("AXLR_NODE_JEV_PROVIDER", "other")
	stderr.Reset()
	if code := run([]string{"--control", "unix:///nonexistent.sock", "--state", t.TempDir()}, &stdout, &stderr); code != exitUsage || !strings.Contains(stderr.String(), "typesafe") {
		t.Errorf("exit %d: %s", code, stderr.String())
	}
}
