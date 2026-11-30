package main

import (
	"context"
	"io"

	"github.com/underpass-ai/axlr-bots/application"
	"github.com/underpass-ai/axlr-bots/compose/plane"
)

// serve runs the control plane as a service until SIGTERM or SIGINT
// (plane.Serve).
func serve(ctx context.Context, app application.Dependencies, stateDir, socketPath string, args []string, stdout, stderr io.Writer) int {
	return plane.Serve(ctx, app, stateDir, socketPath, args, stdout, stderr)
}
