package plane

import (
	"bytes"
	"context"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/underpass-ai/axlr-bots/adapters/pki"
	"github.com/underpass-ai/axlr-bots/adapters/unixapi"
	"github.com/underpass-ai/axlr-bots/application"
	"github.com/underpass-ai/axlr-bots/compose"
)

func testApp(t *testing.T, state string) application.Dependencies {
	t.Helper()
	deps, err := compose.Dependencies(state, "/nonexistent/axlr-tui", "test:plane")
	if err != nil {
		t.Fatal(err)
	}
	return deps
}

func TestServeRefusesWhatItCannotRun(t *testing.T) {
	for _, env := range []string{"AXLR_BOTS_LISTEN", "AXLR_BOTS_API_LISTEN", "AXLR_BOTS_GRPC_LISTEN", "AXLR_BOTS_BUS", "AXLR_BOTS_TOPICS", "AXLR_BOTS_NATS_URL"} {
		t.Setenv(env, "")
	}
	state := t.TempDir()
	socket := filepath.Join(t.TempDir(), "cp.sock")
	for _, tc := range []struct {
		socket string
		args   []string
		code   int
		text   string
	}{
		{socket, []string{"--no-such-flag"}, exitUsage, "no-such-flag"},
		{socket, []string{"extra"}, exitUsage, "takes no arguments"},
		{"", nil, exitUsage, "needs a socket"},
		{socket, []string{"--bus", "kafka"}, exitUsage, "--bus is direct or nats"},
		{socket, []string{"--bus", "nats"}, exitUsage, "--bus nats needs --nats-url"},
		{socket, []string{"--topics", "kafka"}, exitUsage, "--topics is off or nats"},
		{socket, []string{"--topics", "nats"}, exitUsage, "--topics nats needs --nats-url"},
		{socket, []string{"--nats-cert", "c.pem"}, exitUsage, "go together"},
		{socket, []string{"--min-axlr-version", "v0.20"}, exitUsage, "semantic version"},
		{socket, []string{"--listen", "127.0.0.1:0"}, exitError, "--listen"},
		{socket, []string{"--log-format", "xml"}, exitError, "xml"},
	} {
		var stdout, stderr bytes.Buffer
		code := Serve(context.Background(), testApp(t, state), state, tc.socket, tc.args, &stdout, &stderr)
		if code != tc.code || !strings.Contains(stderr.String(), tc.text) {
			t.Errorf("%v: exit %d %q; want %d with %q", tc.args, code, stderr.String(), tc.code, tc.text)
		}
	}
}

// TestServeRunsThePlaneWithItsOptions runs the plane on every listener
// with a middleware another binary passes, then stops it.
func TestServeRunsThePlaneWithItsOptions(t *testing.T) {
	t.Setenv("OPENROUTER_API_KEY", "test-key")
	t.Setenv("TYPESAFE_API_KEY", "test-key")
	state := t.TempDir()
	if _, err := pki.Generate(filepath.Join(state, pki.CADirName)); err != nil {
		t.Fatal(err)
	}
	socket := filepath.Join(t.TempDir(), "cp.sock")
	seen := make(chan string, 16)
	wrap := func(listener string, next http.Handler) http.Handler {
		seen <- listener
		return next
	}
	args := []string{"--listen", "127.0.0.1:0", "--api-listen", "127.0.0.1:0", "--server-names", "cp.example",
		"--min-axlr-version", "0.20.0", "--tick", "1h", "--log-format", "json"}
	// run serves until the socket answers, then stops the plane and
	// returns how it ended; a plane that never answers is stopped after
	// 10 s and fails the test.
	run := func() (int, string) {
		var stdout, stderr bytes.Buffer
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		done := make(chan int, 1)
		go func() {
			done <- Serve(ctx, testApp(t, state), state, socket, args, &stdout, &stderr, WithMiddleware(wrap))
		}()
		deadline := time.Now().Add(10 * time.Second)
		for !unixapi.Reachable(context.Background(), socket) {
			select {
			case code := <-done:
				t.Fatalf("serve stopped before it answered: exit %d:\n%s", code, stderr.String())
			default:
			}
			if time.Now().After(deadline) {
				cancel()
				<-done
				t.Fatalf("the plane never answered:\n%s", stderr.String())
			}
			time.Sleep(10 * time.Millisecond)
		}
		cancel()
		return <-done, stderr.String()
	}
	code, log := run()
	if code != exitOK {
		t.Fatalf("serve exit %d:\n%s", code, log)
	}
	for _, want := range []string{"operator token written to", "approval notifications link to https://127.0.0.1:", "AXLR 0.20.0 or newer"} {
		if !strings.Contains(log, want) {
			t.Errorf("the log lacks %q:\n%s", want, log)
		}
	}
	listeners := map[string]bool{}
	for len(seen) > 0 {
		listeners[<-seen] = true
	}
	for _, want := range []string{"socket", "nodes", "operator"} {
		if !listeners[want] {
			t.Errorf("the middleware never wrapped %s: %v", want, listeners)
		}
	}
	if code, log := run(); code != exitOK || !strings.Contains(log, "operator token read from") {
		t.Errorf("second start: exit %d:\n%s", code, log)
	}
}
