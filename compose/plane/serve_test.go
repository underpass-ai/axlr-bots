package plane

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOperatorURL(t *testing.T) {
	host, _ := os.Hostname()
	for _, c := range []struct{ explicit, listen, want string }{
		{"https://cp.example.com:7879/", "127.0.0.1:7879", "https://cp.example.com:7879"},
		{"", "127.0.0.1:7879", "https://127.0.0.1:7879"},
		{"", "0.0.0.0:7879", "https://" + host + ":7879"},
		{"", "", ""},
		{"", "nonsense", ""},
	} {
		if got := operatorURL(c.explicit, c.listen); got != c.want {
			t.Errorf("operatorURL(%q, %q) = %q, want %q", c.explicit, c.listen, got, c.want)
		}
	}
}

func TestTheBusAndTopicsDefaults(t *testing.T) {
	if busDefault("") != "direct" || busDefault("nats") != "nats" {
		t.Error("the bus' default")
	}
	if topicsDefault("") != "off" || topicsDefault("nats") != "nats" {
		t.Error("the topics' default")
	}
}

func TestAPITokenFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sub", "api.token")
	token, created, err := loadOrCreateAPIToken(path)
	if err != nil || !created || len(token) != 64 {
		t.Fatalf("create: %v %v %q", err, created, token)
	}
	same, created, err := loadOrCreateAPIToken(path)
	if err != nil || created || same != token {
		t.Errorf("read back: %v %v", err, created)
	}
	empty := filepath.Join(dir, "empty")
	_ = os.WriteFile(empty, []byte("\n"), 0o600)
	if _, _, err := loadOrCreateAPIToken(empty); err == nil {
		t.Error("an empty file accepted")
	}
	if _, _, err := loadOrCreateAPIToken(dir); err == nil {
		t.Error("a directory accepted")
	}
	blocked := filepath.Join(empty, "api.token")
	if _, _, err := loadOrCreateAPIToken(blocked); err == nil {
		t.Error("a path under a file accepted")
	}
}

func TestServerNames(t *testing.T) {
	names := serverNames("127.0.0.1:7878", "cp.example, 10.0.0.9")
	joined := strings.Join(names, " ")
	for _, want := range []string{"127.0.0.1", "localhost", "::1", "cp.example", "10.0.0.9"} {
		if !strings.Contains(joined, want) {
			t.Errorf("names %v lack %s", names, want)
		}
	}
	if strings.Count(joined, "127.0.0.1") != 1 {
		t.Errorf("names repeat: %v", names)
	}
	all := serverNames("0.0.0.0:7878", "")
	if !strings.Contains(strings.Join(all, " "), "127.0.0.1") || strings.Contains(strings.Join(all, " "), "0.0.0.0") {
		t.Errorf("all interfaces: %v", all)
	}
	if bare := serverNames("cp.example", ""); bare[0] != "cp.example" {
		t.Errorf("bare host: %v", bare)
	}
}
