package daemon

import (
	"context"
	"net"
	"net/http"
	"strings"
	"testing"
)

// marker names the listener on each answer, as a middleware of another
// binary would see it.
func marker(listener string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Listener", listener)
		next.ServeHTTP(w, r)
	})
}

// socketGet asks the daemon's socket for path and returns the answer's
// listener header.
func socketGet(t *testing.T, socket, path string) string {
	t.Helper()
	client := &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", socket)
	}}}
	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://daemon"+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("%s: %d", path, response.StatusCode)
	}
	return response.Header.Get("X-Listener")
}

func TestTheMiddlewareGoesAroundTheListeners(t *testing.T) {
	f := newFixture(t, "success")
	_, stop := f.startWith(t, func(o *Options) { o.Middleware = marker })
	defer stop()
	if got := socketGet(t, f.socket, "/v1/bots"); got != "socket" {
		t.Errorf("listener header = %q, want socket", got)
	}
}

func TestWithNoMiddlewareTheHandlersAreAsTheyAre(t *testing.T) {
	f := newFixture(t, "success")
	_, stop := f.start(t)
	defer stop()
	if got := socketGet(t, f.socket, "/v1/bots"); got != "" {
		t.Errorf("listener header = %q, want none", got)
	}
}

func TestTheMiddlewareSitsInsideTheMetrics(t *testing.T) {
	f := newFixture(t, "success")
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, stop := f.startWith(t, func(o *Options) {
		o.MetricsListener = listener
		o.Middleware = marker
	})
	defer stop()
	if got := socketGet(t, f.socket, "/v1/bots"); got != "socket" {
		t.Errorf("listener header = %q, want socket", got)
	}
	body := get(t, "http://"+listener.Addr().String()+"/metrics")
	if !strings.Contains(body, `axlr_bots_http_requests_total{code="200",listener="socket",route="GET /v1/bots"} 1`) {
		t.Errorf("the metrics did not count the wrapped request:\n%s", body)
	}
}

func TestOutsideWithoutAnInnerIsTheOuter(t *testing.T) {
	var order []string
	layer := func(name string) func(string, http.Handler) http.Handler {
		return func(_ string, next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order = append(order, name)
				next.ServeHTTP(w, r)
			})
		}
	}
	end := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	outside(layer("outer"), nil)("nodes", end).ServeHTTP(nil, nil)
	outside(layer("outer"), layer("inner"))("nodes", end).ServeHTTP(nil, nil)
	if strings.Join(order, " ") != "outer outer inner" {
		t.Errorf("order = %v", order)
	}
}
