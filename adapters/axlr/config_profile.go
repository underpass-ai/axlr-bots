package axlr

import (
	"context"
	"os"
	"path/filepath"
	"regexp"

	"github.com/underpass-ai/axlr-bots/domain"
)

// profileHelp is how AXLR's --help shows --profile: the build that reads a
// configuration of its own from <config>/axlr/profiles/<name>.
const profileHelp = "-profile string"

// botsProfile is the AXLR profile of every bot whose team has none.
const botsProfile = "bots"

var profileName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,62}$`)

// profileArgs gives the run the AXLR configuration of the bot's team: the
// team's profile when this host has one, else the bots' profile, else
// nothing, and the run reads the operator's own settings as before
// profiles. A profile is a directory under ProfilesDir; creating one is
// all it takes. On 16 December 2026 a model added to the operator's
// settings.json for the console stopped every bot of the host for a day:
// a team with its own configuration is not touched by another's.
func (e *Executor) profileArgs(ctx context.Context, team domain.TeamName) []string {
	if !e.detectFeatures(ctx).profile {
		return nil
	}
	dir := e.profilesDir()
	if dir == "" {
		return nil
	}
	for _, name := range []string{team.String(), botsProfile} {
		if name == "" || !profileName.MatchString(name) {
			continue
		}
		if info, err := os.Stat(filepath.Join(dir, name)); err == nil && info.IsDir() {
			return []string{"--profile", name}
		}
	}
	return nil
}

// profilesDir is ProfilesDir, or AXLR's own: $XDG_CONFIG_HOME/axlr/profiles,
// $HOME/.config/axlr/profiles without it.
func (e *Executor) profilesDir() string {
	if e.ProfilesDir != "" {
		return e.ProfilesDir
	}
	base := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(base) {
		home := os.Getenv("HOME")
		if !filepath.IsAbs(home) {
			return ""
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "axlr", "profiles")
}
