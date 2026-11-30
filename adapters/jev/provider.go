package jev

import (
	"fmt"
	"strings"
)

// Provider is the service a node reaches Jev through: OpenRouter, which
// routes a bare Jev id such as jev-1.14 to TypeSafe's model, or TypeSafe
// itself. Both take the same request and answer the same shape; the
// endpoint, the key, the model ids and the model named in the answer
// differ.
type Provider string

// The providers Jev is reached through.
const (
	ProviderOpenRouter Provider = "openrouter"
	ProviderTypeSafe   Provider = "typesafe"
)

// DefaultProvider is the provider a node uses when it names none.
const DefaultProvider = ProviderOpenRouter

// The judgement endpoints of each provider.
const (
	OpenRouterEndpoint = "https://openrouter.ai/api/v1/systemone"
	TypeSafeEndpoint   = "https://api.typesafe.ai/v1/systemone"
)

// The pinned Jev version each provider is asked by default; never a
// -latest alias. OpenRouter knows Jev by its minor version (jev-1.14 is
// typesafe/jev-1.14), TypeSafe by its full version: one id is never
// translated into the other.
const (
	OpenRouterDefaultModel = "jev-1.14"
	TypeSafeDefaultModel   = "jev-1.14.0"
)

// openRouterVendor is the prefix OpenRouter puts on TypeSafe's models in
// the answer, and snapshotDigits the length of the date that may follow
// the version asked (typesafe/jev-1.13-20260917).
const (
	openRouterVendor = "typesafe/"
	snapshotDigits   = 8
)

// ParseProvider reads a provider's name.
func ParseProvider(name string) (Provider, error) {
	switch provider := Provider(strings.TrimSpace(name)); provider {
	case ProviderOpenRouter, ProviderTypeSafe:
		return provider, nil
	}
	return "", fmt.Errorf("the Jev provider is %s or %s, not %q", ProviderOpenRouter, ProviderTypeSafe, name)
}

// Valid reports whether the provider is one Jev is reached through.
func (p Provider) Valid() bool { return p == ProviderOpenRouter || p == ProviderTypeSafe }

// Endpoint is the provider's judgement API.
func (p Provider) Endpoint() string {
	if p == ProviderTypeSafe {
		return TypeSafeEndpoint
	}
	return OpenRouterEndpoint
}

// KeyEnv names the variable the provider's API key is read from.
func (p Provider) KeyEnv() string {
	if p == ProviderTypeSafe {
		return "TYPESAFE_API_KEY"
	}
	return "OPENROUTER_API_KEY"
}

// DefaultModel is the Jev version asked when neither the node nor the
// bot names one.
func (p Provider) DefaultModel() string {
	if p == ProviderTypeSafe {
		return TypeSafeDefaultModel
	}
	return OpenRouterDefaultModel
}

// Name is how errors name the provider.
func (p Provider) Name() string {
	if p == ProviderTypeSafe {
		return "TypeSafe"
	}
	return "OpenRouter"
}

// Answered reports whether the model an answer names is the one asked.
// TypeSafe names the model asked. OpenRouter names its own id of the
// snapshot that served: the id asked, typesafe/ and the id asked, or
// that followed by a dash and an 8-digit date. Nothing else passes.
func (p Provider) Answered(asked, answered string) bool {
	if answered == asked {
		return true
	}
	if p != ProviderOpenRouter {
		return false
	}
	rest, ok := strings.CutPrefix(answered, openRouterVendor+asked)
	if !ok {
		return false
	}
	if rest == "" {
		return true
	}
	date, ok := strings.CutPrefix(rest, "-")
	if !ok || len(date) != snapshotDigits {
		return false
	}
	for _, digit := range date {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	return true
}
