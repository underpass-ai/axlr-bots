package daemon

import (
	"net/http"

	"github.com/underpass-ai/axlr-bots/adapters/unixapi"
)

// outside is outer around inner on each listener; a nil inner is outer
// alone.
func outside(outer, inner unixapi.Middleware) unixapi.Middleware {
	if inner == nil {
		return outer
	}
	return func(listener string, next http.Handler) http.Handler {
		return outer(listener, inner(listener, next))
	}
}
