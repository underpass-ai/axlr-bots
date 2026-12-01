# Architecture: layout

One Go module, hexagonal: the domain depends on nothing, the application holds the ports and the use cases, the adapters implement the ports, `compose` wires them and the two commands call it. One file per type; every package keeps at least 80 % statement coverage. How the pieces are split between the control plane, the node and AXLR is in [control plane, node and AXLR](control-plane-node-axlr.md).

## Packages

| Package | Role |
|---|---|
| `domain` | Bot, Task, Execution, Node, Enrollment and Timer aggregates; value objects validated in constructors (autonomy level, semantic version, a bot's staged change, tool rules, triggers with their schedules and credentials, placement, leases); a node's certificate serial and its `Revoked` status; events (vision §11.2) under a schema version with the correlation ids; audit entries |
| `application` | Ports (`BotRepository`, `TaskRepository`, `ExecutionRepository`, `TimerRepository`, `NodeRepository`, `EnrollmentRepository`, `Certifier`, `CertificateDenylist`, `EventPublisher`, `EventReader`, `AuditSink`, `RuntimeExecutor`, `DecisionExecutor`, `TraceLocator`, `ArtifactStore`, `Workspace`, `DeliveryRepository`, `NotificationSender`, `NodeTransport`) and use cases (`RegisterBot`, `EnableBot`, `UpdateBot`, `StageBot`, `ApplyStagedBot`, `UnstageBot`, `GetStagedBot`, `SubmitTask`, `FireTrigger`, `TickTimers`, `RunTask`, `ApproveTask`, `ExpireApprovals`, `DeliverNotifications`, `UploadArtifact`, `GetArtifact`, `DelegateTask`, `GetDelegation`, `CancelTask`, `ListExecutions`, `ListEvents`, `RegisterNode`, `HeartbeatNode`, `NextAssignment`, `RenewLease`, `ReportExecution`, `CreateEnrollmentToken`, `EnrollNode`, `AuthenticateNode`, `RevokeNode`, `MarkOfflineNodes`, `ReconcileTasks`, `RunNextPending`, `GetReport`, …); `SerialRunner` serialises runs, decisions, expiries, assignments, reports and revocations and interrupts the run a cancel names |
| `nodeproto` | The messages of the node protocol, shared by the server and the node's client; the enrollment token's encoding |
| `adapters/pki` | The fleet CA (ECDSA P-256; the key under `<state>/ca`, mode 0600), the node certificates it signs from a node's request (common name = node id, a year), the control plane's own certificate (issued at start for the host's names), the node's key and request, its stored credentials, and the TLS 1.3 configurations of both ends |
| `adapters/filestore` | One JSON file per aggregate under the state directory, written atomically (temp file, fsync, rename); the timers; the enrollments (the hash of each token, never the token); the denylist of revoked certificate serials; the report artifacts |
| `adapters/jsonl` | Append-only `events.jsonl` (read back per bot for `GET /v1/bots/{id}/events`) and `audit.jsonl` |
| `adapters/notify` | One attempt at an approval notification: a signed webhook `POST` or a local command with the JSON on stdin |
| `adapters/axlr` | Runs `axlr-tui --exec --json [--policy <file>] [--correlation <file> --budget <file>] [--skills <file>]` as a subprocess, after installing the catalog skills the task pins, and reads the execution result object; keeps the raw lines as the trace and the policy and correlation files as evidence. Used by the node, and by the control plane in single-process mode |
| `adapters/unixapi` | The API: a `Service` interface with `Local` (in process) and `Client` (HTTP) implementations; the `Server` serves everything on the Unix socket, the node protocol alone on the node TLS address and the operator routes alone on the operator TLS address; the `Client` is also the node's `NodeTransport` |
| `adapters/daemon` | The control plane as a service: the API on the socket and the two TLS addresses, in-process runs for bots no node may run, the timer triggers on every tick, reconciliation and offline nodes on a timer |
| `adapters/jev` | The jev runtime on the node: a bot's fixed program over its MCP server, each decision one question to Jev through the node's Jev provider (OpenRouter or TypeSafe); the receipt of each decision ([bot definition](../reference/bot-definition.md#runtime)) |
| `adapters/codex` | The loopback Responses endpoint on the host user's ChatGPT login: `auth.json` read per request, refreshed and written back as Codex does, each request sent on to Codex's backend ([Codex subscription](../runbooks/codex-subscription.md)) |
| `adapters/bus/nats` | The bus port over a NATS broker: the control plane's publisher with its outbox, the node's subscriber with its durable consumer ([bus port](bus-port.md)); `Topics`, the decorator of the event publisher that copies a team's events to `AXLR_TOPIC` through an outbox, and the consumer `control-plane` of `AXLR_PUBLISH` ([topics on NATS](topics-on-nats.md)) |
| `adapters/bus/topicwire` | A team's topics on the wire ([topics on NATS](topics-on-nats.md)): the DTOs generated from [`docs/reference/topics.asyncapi.json`](../reference/topics.asyncapi.json) (`go generate`, checked by a drift test), the mappers from the recorded events and to the operator's publication, the subjects, the streams and the message ids; an application imports it to read and write the same subjects |
| `adapters/bus/bustest` | The bus port's contract, run against the direct stream and against NATS |
| `adapters/nodeagent` | The node agent's loop: register, heartbeat, poll, run, renew, report; the queue and sender of a run's progress ([live progress](live-progress.md)); one working slot, lent by an execution that waits on a child; the delegation tool's MCP server (newline JSON-RPC over `<node-state>/run/<execution>.sock`) and its calls to the control plane |
| `adapters/systemd` | Renders and installs the two units and the environment file (or the node's alone, for a host that joins a control plane elsewhere); removes them |
| `adapters/tracing` | The decorator of the event publisher that turns an ended task into an OpenTelemetry trace from what is stored, and its OTLP/HTTP exporter ([tracing](tracing.md)) |
| `adapters/system` | Wall clock, random ids |
| `compose` | The composition root the commands share |
| `cmd/axlr-bots`, `cmd/axlr-node` | The two commands; `axlr-node`'s first start from a token file, its `check`, its `mcp-relay`, the stdio end of the delegation tool, and its `codex-proxy` |
| `distribution/node.Dockerfile` | The node image: `axlr-node` and AXLR's `axlr-tui` from its release archive, checked by sha256; distroless, user 65532 |
| `charts/axlr-bots-node` | The Helm chart of the sidecar: the templates another chart includes, the demo StatefulSet, the NetworkPolicy, the chart test ([sidecar](../runbooks/sidecar.md)) |
| `internal/asyncapigen` | Writes Go DTOs from the schemas of an AsyncAPI 3 document that name an `x-go-type`; `go generate` runs its command |
| `internal/fakeaxlr` | A shell stand-in for `axlr-tui` the tests run |
| `panel` | The desktop control panel, a Rust crate of its own (Iced) over the operator API; hexagonal like the Go side, one file per type ([panel](../../panel/README.md)) |

## The state directory

```text
<state>/
  bots/<bot-id>.json       tasks/<task-id>.json      executions/<exec-id>.json   nodes/<node-id>.json
  timers/<bot-id>~<trigger>.json (the next fire)      api.token (0600, with --api-listen)
  enrollments/<enr-id>.json (the hash of each token)  ca/ca.key (0600), ca/ca.crt   pki/revoked.json
  events.jsonl             audit.jsonl               axlr-bots.sock (while the daemon runs)
  policies/<exec-id>.json  correlation/<exec-id>.json  skills/<exec-id>.json  artifacts/<task-id>/report.md
  artifacts/executions/<exec-id>/<name> (+ .listing/<name>.json)   the artifacts an execution delivered
  deliveries/pending/<dlv-id>.json, deliveries/done/   the outbox of approval notifications
  outbox/nats/<node>/<time>-<seq>.json   with serve --bus nats: the pushes the broker has not acknowledged yet
  outbox/topics/topic/<time>-<seq>.json  with serve --topics nats: the copies of a team's events the broker has not taken yet
  traces/, workspaces/     (single-process runs; a node keeps its own under its state)
  .lock                    the daemon holds it while it runs (a command working on the files takes it too)
  <kind>/.quarantine/<id>.json.<unixnano>   a record a listing could not parse or the domain refused, set aside

<node-state>/
  pki/node.key (0600), pki/node.crt, pki/ca.crt, pki/enrollment.json (with the token's id)   (once enrolled)
  traces/, policies/, correlation/, skills/, workspaces/<bot-id>/
  steer/<exec-id>.jsonl    the messages to a running execution, read by its axlr-tui (--steer-file)
  run/<exec-id>.sock (0700 directory, while an execution that may delegate runs)   mcp/<exec-id>.json (its MCP manifest)
```

Every aggregate is one JSON file written atomically; the idempotency key, the Pending tasks and the Running executions are found by scanning the directory, which is enough for a host and is the store to replace first ([control plane, node and AXLR](control-plane-node-axlr.md#what-is-next)).

## Build and test

```bash
go build ./... && go test -race -count=1 -cover ./...
```

On a small machine use `GOFLAGS=-p=2` and run one `go test` at a time. The AXLR adapter is tested against a helper process that imitates `axlr-tui`; the commands, the API, the daemon and the node agent against `internal/fakeaxlr` (a shell stand-in that answers `--help` and `--version`, records its arguments and plays a scenario, including the approval flow with a marker file); the installer renders into a `--destdir`. The node protocol over TLS is tested in `adapters/pki` (the handshakes), `adapters/unixapi` (enrollment end to end, reused and expired tokens, a certificate on another node's routes, a revoked serial on an open and on a new connection, rotation), `application` and `adapters/daemon` (two enrolled nodes and a bot placed by selector). The triggers are tested in `domain` (the HMAC and secret checks, the cron parser, the fire keys), `application` (a redelivered webhook, a timer that catches up once, a paused bot), `adapters/unixapi` (the operator routes, the bearer token, the webhook credentials, `413`) and `adapters/daemon` (a timer fires once more after a restart).

Three tests run the real binary and a model key when asked ([live run](../live-run.md#the-live-tests)):

```bash
AXLR_LIVE=1 AXLR_TUI=/path/to/axlr-tui OPENROUTER_API_KEY=... go test ./adapters/axlr -run TestLiveExec -v
AXLR_BOTS_LIVE=1 AXLR_TUI=/path/to/axlr-tui OPENROUTER_API_KEY=... go test ./adapters/daemon -run TestLiveTwoNodesOverTLS -v
AXLR_BOTS_LIVE=1 go test ./cmd/axlr-bots -run TestLiveWebhookRunsOnTheNode -v    # against the daemon installed on this host
```
