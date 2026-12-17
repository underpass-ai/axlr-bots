# An AXLR configuration per team

Every bot run is `axlr-tui --exec` on its node. Until AXLR had profiles, every run of every bot read the operator's own `~/.config/axlr/settings.json`, the one the operator's console reads and changes. On 16 December 2026 a model added there for the console named a key the nodes did not have, and every bot of the host failed at start for a day.

With an AXLR that takes `--profile` (its `docs/configuration.md#profiles`), the node gives each run the configuration of the bot's team:

| The host has | The run reads |
|:--|:--|
| `~/.config/axlr/profiles/<team>/` | that team's profile |
| no profile for the team, but `~/.config/axlr/profiles/bots/` | the bots' profile |
| neither | the operator's `settings.json`, as before |

The team is the bot's first group, the one its memory goes with. A team name that is not a profile name (lower-case letters, digits, `-`, `_`) falls to `bots`. The decision that continues an execution reads the same profile. An AXLR without `--profile` in its `--help` gets no flag and reads the operator's settings.

A profile is a directory: making one is all it takes, and the next run reads it.

```bash
mkdir -p ~/.config/axlr/profiles/bots
cp ~/.config/axlr/settings.json ~/.config/axlr/profiles/bots/   # then remove what the bots must not see
mkdir -p ~/.config/axlr/profiles/qa                              # QA's own, when it needs one
```

A profile holds `settings.json` and `mcp.json`. `--axlr-mcp-config` still wins over the profile's `mcp.json`. Keys are not in the profile: a model whose `api_key_env` the node's environment lacks is unavailable to that run alone, and the other models work.
