package axlr

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/underpass-ai/axlr-bots/application"
	"github.com/underpass-ai/axlr-bots/domain"
)

func profiles(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range names {
		if err := os.MkdirAll(filepath.Join(dir, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func profileOfRun(t *testing.T, argsFile string) string {
	t.Helper()
	args := readArgs(t, argsFile)
	for i, a := range args {
		if a == "--profile" && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}

// A bot reads its team's AXLR profile when the host has one, the bots'
// profile otherwise, on the execution and on the decision that continues
// it; with neither it reads the operator's settings as before.
func TestExecuteGivesEachTeamItsOwnProfile(t *testing.T) {
	t.Setenv("FAKE_AXLR_PROFILE", "1")
	for name, tc := range map[string]struct {
		dirs []string
		team domain.TeamName
		want string
	}{
		"team profile":              {dirs: []string{"qa", "bots"}, team: "qa", want: "qa"},
		"bots profile for the rest": {dirs: []string{"qa", "bots"}, team: "marketing", want: "bots"},
		"bots profile without team": {dirs: []string{"bots"}, want: "bots"},
		"no profile":                {dirs: nil, team: "qa", want: ""},
		"a team name no profile is": {dirs: []string{"bots"}, team: "qa.night", want: "bots"},
	} {
		t.Run(name, func(t *testing.T) {
			e, argsFile := fake(t, "result-completed")
			e.ProfilesDir = profiles(t, tc.dirs...)
			req := request(0)
			req.MemoryTeam = tc.team
			if _, err := e.Execute(context.Background(), req); err != nil {
				t.Fatal(err)
			}
			if got := profileOfRun(t, argsFile); got != tc.want {
				t.Fatalf("execute profile = %q, want %q", got, tc.want)
			}
			if _, err := e.Decide(context.Background(), application.DecisionRequest{ExecutionID: "exec-2", BotID: "sii", SessionID: "sess-1", CallID: "c2", Decision: "approve", Timeout: time.Minute, MemoryTeam: tc.team}); err != nil {
				t.Fatal(err)
			}
			if got := profileOfRun(t, argsFile); got != tc.want {
				t.Fatalf("decide profile = %q, want %q", got, tc.want)
			}
		})
	}
}

// A build of AXLR without profiles gets no flag it would refuse.
func TestExecuteWithoutProfilesInTheBinaryPassesNone(t *testing.T) {
	e, argsFile := fake(t, "result-completed")
	e.ProfilesDir = profiles(t, "bots")
	if _, err := e.Execute(context.Background(), request(0)); err != nil {
		t.Fatal(err)
	}
	if args := strings.Join(readArgs(t, argsFile), " "); strings.Contains(args, "--profile") {
		t.Fatalf("args = %s", args)
	}
}

func TestProfilesDirFollowsAXLR(t *testing.T) {
	e := &Executor{}
	t.Setenv("XDG_CONFIG_HOME", "/cfg")
	if got := e.profilesDir(); got != "/cfg/axlr/profiles" {
		t.Fatalf("XDG: %s", got)
	}
	t.Setenv("XDG_CONFIG_HOME", "relative")
	t.Setenv("HOME", "/home/bot")
	if got := e.profilesDir(); got != "/home/bot/.config/axlr/profiles" {
		t.Fatalf("HOME: %s", got)
	}
	t.Setenv("HOME", "")
	if got := e.profilesDir(); got != "" {
		t.Fatalf("no HOME: %s", got)
	}
	if args := (&Executor{ProfilesDir: ""}).profilesDir(); args != "" {
		t.Fatalf("no base: %s", args)
	}
}
