package jev

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Through OpenRouter the request is TypeSafe's, with OpenRouter's key and
// the model as written; the answer names OpenRouter's snapshot id, which
// passes, and an answer for another version does not.
func TestTheClientAsksJevThroughOpenRouter(t *testing.T) {
	answered := ""
	var asked string
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer or-test-key" || r.Method != http.MethodPost {
			rw.WriteHeader(http.StatusUnauthorized)
			return
		}
		var request struct {
			Model string `json:"model"`
		}
		_ = json.NewDecoder(r.Body).Decode(&request)
		asked = request.Model
		_ = json.NewEncoder(rw).Encode(map[string]any{"id": "gen-1", "provider": "TypeSafe", "model": answered,
			"usage":   map[string]any{"input_tokens": 42, "cost": 0.0000018},
			"answers": map[string]any{"q": map[string]any{"type": "choice", "choice": "b", "probabilities": map[string]float64{"a": 0.3, "b": 0.7}, "confidence": 0.9}}})
	}))
	defer server.Close()
	client, err := NewClient(ClientConfig{Provider: ProviderOpenRouter, APIKey: "or-test-key", Endpoint: server.URL, Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	question := Question{State: "s", Question: "q", Options: []string{"a", "b"}}
	answered = "typesafe/jev-1.14-20261120"
	verdict, err := client.Choose(context.Background(), question)
	if err != nil || asked != "jev-1.14" || verdict.Choice != "b" || verdict.Model != answered || verdict.InputTokens != 42 {
		t.Fatalf("asked %q, verdict = %+v %v", asked, verdict, err)
	}
	answered = "typesafe/jev-1.13-20260917"
	if _, err := client.Choose(context.Background(), question); err == nil || !strings.Contains(err.Error(), "OpenRouter answered with another model") {
		t.Errorf("another version: %v", err)
	}
}

func TestClientChecksTheProviderTheKeyAndTheModel(t *testing.T) {
	for _, c := range []ClientConfig{
		{APIKey: "k"}, {Provider: "anthropic", APIKey: "k"},
		{Provider: ProviderOpenRouter}, {Provider: ProviderOpenRouter, APIKey: "k\nx"},
		{Provider: ProviderOpenRouter, APIKey: "k", Model: "jev-latest"}, {Provider: ProviderTypeSafe, APIKey: "k", Model: "jev-1-latest"},
		{Provider: ProviderOpenRouter, APIKey: "k", Model: "bad model"},
	} {
		if _, err := NewClient(c); err == nil {
			t.Errorf("%+v accepted", c)
		}
	}
	// A missing key names the variable of the provider asked.
	for provider, variable := range map[Provider]string{ProviderOpenRouter: "OPENROUTER_API_KEY", ProviderTypeSafe: "TYPESAFE_API_KEY"} {
		if _, err := NewClient(ClientConfig{Provider: provider}); err == nil || !strings.Contains(err.Error(), variable) {
			t.Errorf("%s without a key: %v", provider, err)
		}
	}
	// Each provider has its endpoint and its default model.
	for provider, want := range map[Provider][2]string{
		ProviderOpenRouter: {"https://openrouter.ai/api/v1/systemone", "jev-1.14"},
		ProviderTypeSafe:   {"https://api.typesafe.ai/v1/systemone", "jev-1.14.0"},
	} {
		client, err := NewClient(ClientConfig{Provider: provider, APIKey: " k "})
		if err != nil || client.endpoint != want[0] || client.Model() != want[1] || client.Provider() != provider || client.key != "k" {
			t.Errorf("%s: client = %+v %v", provider, client, err)
		}
	}
}

// A bot's model is sent as written, never translated; a -latest alias
// is refused and no model keeps the node's.
func TestWithModelAsksTheBotsVersion(t *testing.T) {
	client, _ := NewClient(ClientConfig{Provider: ProviderOpenRouter, APIKey: "k"})
	same, err := client.WithModel("")
	if err != nil || same != Judge(client) {
		t.Fatalf("no model: %v %v", same, err)
	}
	pinned, err := client.WithModel("jev-1.13")
	if err != nil || pinned.(*Client).Model() != "jev-1.13" || client.Model() != "jev-1.14" {
		t.Fatalf("jev-1.13: %v %v", pinned, err)
	}
	if _, err := client.WithModel("jev-latest"); err == nil {
		t.Error("jev-latest accepted")
	}
}

func TestQuestionValidation(t *testing.T) {
	good := Question{State: "s", Question: "q", Options: []string{"a", "b"}}
	if err := good.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []Question{
		{Question: "q", Options: []string{"a", "b"}},
		{State: "s", Options: []string{"a", "b"}},
		{State: "s", Question: "q", Options: []string{"a"}},
		{State: "s", Question: "q", Options: []string{"a", "a"}},
		{State: "s", Question: "q", Options: []string{"a", ""}},
		{State: strings.Repeat("x", MaxStateBytes+1), Question: "q", Options: []string{"a", "b"}},
	} {
		if err := bad.Validate(); err == nil {
			t.Errorf("%+v accepted", bad)
		}
	}
}

// The answer is checked as AXLR checks it: the model asked, one answer
// to the one question, a choice among the options with a probability
// for each, and a confidence.
func TestTheVerdictIsCheckedAgainstTheQuestion(t *testing.T) {
	var body string
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer k" || r.Header.Get("Content-Type") != "application/json" {
			rw.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = rw.Write([]byte(body))
	}))
	defer server.Close()
	client, _ := NewClient(ClientConfig{Provider: ProviderTypeSafe, APIKey: "k", Endpoint: server.URL, Timeout: time.Second})
	question := Question{State: "s", Question: "q", Options: []string{"a", "b"}}
	body = `{"model": "jev-1.14.0", "usage": {"input_tokens": 42}, "answers": {"q": {"type": "choice", "choice": "b", "probabilities": {"a": 0.3, "b": 0.7}, "confidence": 0.9}}}`
	verdict, err := client.Choose(context.Background(), question)
	if err != nil || verdict.Choice != "b" || verdict.Probability != 0.7 || verdict.Confidence != 0.9 || verdict.InputTokens != 42 || verdict.Model != TypeSafeDefaultModel {
		t.Fatalf("verdict = %+v %v", verdict, err)
	}
	for name, bad := range map[string]string{
		"another model":   `{"model": "jev-9", "answers": {"q": {"type": "choice", "choice": "b", "probabilities": {"a": 0.3, "b": 0.7}, "confidence": 0.9}}}`,
		"not offered":     `{"model": "jev-1.14.0", "answers": {"q": {"type": "choice", "choice": "c", "probabilities": {"a": 0.3, "b": 0.7}, "confidence": 0.9}}}`,
		"null prob":       `{"model": "jev-1.14.0", "answers": {"q": {"type": "choice", "choice": "b", "probabilities": {"a": null, "b": 0.7}, "confidence": 0.9}}}`,
		"no confidence":   `{"model": "jev-1.14.0", "answers": {"q": {"type": "choice", "choice": "b", "probabilities": {"a": 0.3, "b": 0.7}}}}`,
		"two answers":     `{"model": "jev-1.14.0", "answers": {"q": {"type": "choice", "choice": "b", "probabilities": {"a": 0.3, "b": 0.7}, "confidence": 0.9}, "r": {}}}`,
		"not json":        `nope`,
		"a yes/no answer": `{"model": "jev-1.14.0", "answers": {"q": {"type": "noul", "noul": 0.5}}}`,
	} {
		body = bad
		if _, err := client.Choose(context.Background(), question); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := client.Choose(context.Background(), Question{}); err == nil {
		t.Error("an empty question was sent")
	}
}

func TestTheClientRetriesOn429AndNamesOtherFailures(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
		calls++
		switch calls {
		case 1:
			rw.Header().Set("Retry-After", "0")
			rw.WriteHeader(http.StatusTooManyRequests)
		default:
			_, _ = rw.Write([]byte(`{"model": "jev-1.14.0", "answers": {"q": {"type": "choice", "choice": "a", "probabilities": {"a": 0.6, "b": 0.4}, "confidence": 0.5}}}`))
		}
	}))
	defer server.Close()
	client, _ := NewClient(ClientConfig{Provider: ProviderTypeSafe, APIKey: "k", Endpoint: server.URL, Timeout: time.Second})
	question := Question{State: "s", Question: "q", Options: []string{"a", "b"}}
	if verdict, err := client.Choose(context.Background(), question); err != nil || verdict.Choice != "a" || calls != 2 {
		t.Fatalf("verdict = %+v %v after %d calls", verdict, err, calls)
	}
	for code, want := range map[int]string{http.StatusForbidden: "refused the API key", http.StatusInternalServerError: "HTTP 500"} {
		failing := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) { rw.WriteHeader(code) }))
		client, _ := NewClient(ClientConfig{Provider: ProviderTypeSafe, APIKey: "k", Endpoint: failing.URL, Timeout: time.Second})
		if _, err := client.Choose(context.Background(), question); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("HTTP %d: %v", code, err)
		}
		failing.Close()
	}
	down, _ := NewClient(ClientConfig{Provider: ProviderTypeSafe, APIKey: "k", Endpoint: "http://127.0.0.1:1", Timeout: time.Second})
	if _, err := down.Choose(context.Background(), question); err == nil || !strings.Contains(err.Error(), "did not answer") {
		t.Errorf("down: %v", err)
	}
}
