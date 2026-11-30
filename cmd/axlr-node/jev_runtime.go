package main

import (
	"fmt"
	"os"

	"github.com/underpass-ai/axlr-bots/adapters/jev"
)

// jevRuntime decides whether the node offers the jev runtime: only when
// the host has the key of the Jev provider it reaches Jev through, so a
// Jev bot is never assigned to a node that cannot ask Jev. The key is
// read, never shown; the lines it logs name the provider, the model and,
// when the key is missing, the variable.
type jevRuntime struct {
	// Provider is the node's Jev provider.
	Provider jev.Provider
	// Model is the version asked for a bot that names none; empty is the
	// provider's default.
	Model string
	// Env reads a variable; nil is os.Getenv.
	Env func(string) string
}

// judge is the client the runtime asks and the line to log; a nil client
// with no error means the runtime is off. An error is a setting the node
// refuses to start with.
func (j jevRuntime) judge() (*jev.Client, string, error) {
	env := j.Env
	if env == nil {
		env = os.Getenv
	}
	variable := j.Provider.KeyEnv()
	key := env(variable)
	if key == "" {
		return nil, fmt.Sprintf("node: %s is not set: Jev bots are not run here (Jev provider %s)", variable, j.Provider), nil
	}
	client, err := jev.NewClient(jev.ClientConfig{Provider: j.Provider, APIKey: key, Model: j.Model})
	if err != nil {
		return nil, "", err
	}
	return client, fmt.Sprintf("node: jev runtime on (%s %s)", client.Provider(), client.Model()), nil
}
