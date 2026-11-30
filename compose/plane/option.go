package plane

import (
	"github.com/underpass-ai/axlr-bots/adapters/daemon"
	"github.com/underpass-ai/axlr-bots/adapters/unixapi"
)

// Option changes what Serve hands the daemon, after its flags are read.
type Option func(*daemon.Options)

// WithMiddleware puts wrap around each listener's handler ("socket",
// "nodes" or "operator"), inside the metrics when they are on.
func WithMiddleware(wrap unixapi.Middleware) Option {
	return func(options *daemon.Options) {
		options.Middleware = wrap
	}
}
