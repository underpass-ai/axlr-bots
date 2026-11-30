package plane

import (
	"net/http"
	"testing"

	"github.com/underpass-ai/axlr-bots/adapters/daemon"
)

func TestWithMiddlewareHandsTheDaemonTheMiddleware(t *testing.T) {
	var options daemon.Options
	WithMiddleware(func(listener string, next http.Handler) http.Handler { return next })(&options)
	if options.Middleware == nil {
		t.Fatal("the daemon got no middleware")
	}
}
