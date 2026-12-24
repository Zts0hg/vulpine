# Design · Host-managed services and a Feishu channel

**Created** 2026-12-23 · [Specification](spec.md) · [Confirmed requirements](requirements.md)

## Context

A scenario invocation is bound to its originating session and ends with its stage token. The new service is installed through the existing package manager but stays active across messages. It runs as a child of the foreground host. A single host schedules tasks, owns all writers for its service and accepts local control requests. The independently built extension handles Feishu. All C1–C8 and E1–E6 transitions preserve a session's identity.

## Architecture & components

### Package and process

Covers: REQ-001, REQ-002, REQ-013, NFR-001

Add an optional `service` declaration to the existing manifest in `internal/packageconfig`, with version 1, a package-relative command vector and explicit credential environment names. A service-only package is valid. Preserve ordinary worker and scenario contracts. Validate names, protocol version, resource containment, executable mode and digests at install and selection. Do not execute the service during a probe, ordinary worker load or list. Use a selected package snapshot from `internal/packageloader`, retaining the lease until child exit. Respect shadowing and project receipts. Reject an invalid effective declaration without falling back.

Route `service` in `cmd/vulpine` before prompt parsing. Start only the explicitly named installed service via `internal/extensionproc`, with bounded diagnostics, separate stdout protocol, process tree cleanup and no shell evaluation. Pass app credentials only to the selected channel. Remove them from inherited task environments before starting Git, workers, MCP or tools. Do not pass model credentials in service messages. On shutdown close admissions, interrupt and settle service work, close owned resources and reap the child before releasing the package lease.

### Configuration and identity

Covers: REQ-001, REQ-002, REQ-003, REQ-007

Use a private per-user directory `~/.vulpine/services/<package>/`. The host reads `host.json` containing a map of project IDs to local Git roots and personal-resource grants, plus scheduling overrides. Resolve configured models through the existing noninteractive selection path. The package reads `channel.json` with group-to-project bindings and per-project sender lists. App ID and secret come from named environment variables. Validate names, bound IDs, directories, settings and credentials before readiness. Report the relevant field without its secret. Credentials never enter persisted event records. Reserve an exclusive service instance per package and OS account.

### Channel adapter

Covers: REQ-001, REQ-002, REQ-003, REQ-004, REQ-005, REQ-008, REQ-009, REQ-013, NFR-001

The new `vulpine-feishu` module owns the app connection, bot identity lookup, persistent event and card callbacks, and outgoing IM API. Keep the connection cancellable through the child lifecycle. Use Feishu SDK types and APIs where supported. Separate an injectable connection and sender from event handling. A successful network connection and usable identity precede ready. Reconnect with bounded backoff. Handle short delivery acknowledgements independently of long agent runs. Use event message ID for deduplication and a separate action identity for callbacks.

Admit valid private and group text from identified senders. In groups match the actual bot open ID in mentions and strip only that marker. Ignore other discussion. Handle `/whoami` before membership checks, returning only the approved identity field. For every other action derive eligible projects from current allowlists. Reject unbound groups, group project changes, malformed actions and empty authorization. Only the adapter translates Feishu identities, UI actions and localized messages. The host receives opaque IDs, never SDK objects.

### Project routing

Covers: REQ-002, REQ-003, REQ-004, REQ-013

Map incoming events to an app identity, chat, sender, eligible project IDs, optional fixed group binding, reply reference, action, arguments and delivery ID. Keep selection per app, private chat and sender. Check membership on every use, including card actions. The host accepts only registered project IDs reachable from the supplied authorized set, with the fixed group binding taking precedence. Select a sole choice on initial use. Multiple unselected projects or a revoked selection require an explicit fresh choice and resubmission. Return permitted selection options for `/project`, and support `/project <name>`. Bind prior tasks and callbacks immutably to their admitted project.

### Conversation selection

Covers: REQ-004, REQ-005, REQ-006, REQ-009

Within a project and chat, key the private conversation by user and a group by group identity. Keep explicit selections per sender. Resolve linked replies or topics first for a single turn. In the absence of a link, create the first session, select the only available session without recording a preference, or require a valid explicit selection among several. A linked target outside the authorized conversation cannot fall through to an unrelated default. Track both received and emitted message IDs for replies. Archive and control states cannot redirect a reply to a different session.

The adapter translates `/new <name>`, `/session`, `/session <name>` and selector actions. Creation explicitly selects for its caller. Reject ambiguous names and present short IDs. Restore the same stored session from the archived view. Allow archive only for idle, service-owned sessions. Keep an unavailable workspace visible as an error rather than recreating its data.

### Workspaces

Covers: REQ-005, REQ-006, REQ-011, REQ-012

Allocate a unique internal ID for each service session. Resolve the configured Git repository's current commit. Create a separate branch and worktree via argument-vector Git calls from that commit, deriving filesystem and branch names from internal IDs only. Clear inherited Git repository variables. Retain the canonical project root, branch and worktree identity. Record pending creation before publishing an available session. Reject a collision, foreign checkout, changed ownership or failed Git operation. On recovery verify repository and worktree before reuse. Never check out in the operator's working tree, copy dirty files, clean up user changes, publish or auto-commit. Archive is metadata only. Worktrees separate files, not OS privileges.

### Runtime

Covers: REQ-002, REQ-006, REQ-007, REQ-008, REQ-010, REQ-011, NFR-001

Use an internal service construction path in `internal/agenthost` over the existing runtime harness. A dedicated service policy avoids the Embedded five-minute wall timer and fixed default turn budget. Resolve local turn settings and one model snapshot per run. Use one reusable runtime session per worktree, session-only memory, project instructions, automatic compaction, no automatic memory extraction, and single-level constrained delegation. Use the same scope and memory restrictions on children and takeovers. Keep the service transcript in its own store so ordinary `-session` or continuation cannot acquire service state.

Distinguish the authorized project configuration root from the task working directory. Preserve project receipts. Filter personal resources **before** loading skill directories, mounting or reconnecting MCP, or starting package workers. Default to project resources and explicitly named personal grants. Use the worktree as execution directory. Maintain each session's MCP connections across turns, releasing on closure. Extend the existing tool assembly and Ask permission coordinator with per-task question and approval callbacks. Do not change existing public session methods or regular TUI profiles.

### Interaction

Covers: REQ-007, REQ-008, REQ-009, REQ-010

Bind a pending interaction to a unique opaque request ID, task, initiator, chat, session, current controller, operation and deadline. Preserve tool assessment and feedback or question choices and free text. Send a separate card to the origin. Validate the actor, action, message, current request and session before atomically consuming a response. A forbidden operation never prompts. Denied, failed, expired, duplicate and late inputs cannot grant permission. A valid approval grants one operation only. Local prompts are answered only by the attached controller. End interaction waits on cancellation and disconnect without extending execution time.

### Presentation

Covers: REQ-004, REQ-008, REQ-009, REQ-010, REQ-013

The adapter maps task IDs to progress cards, serializes updates, coalesces repetitive tool summaries and protects terminal status against late progress. Keep a separate message for every decision and a separate final text delivery. Split by encoded size at Unicode boundaries with ordered part labels and preserve the complete result. Keep correlation for reply targets and callbacks. Delivery failures remain visible in diagnostics, never change an execution result or repeat execution. Suppress local transcript forwarding. Use plain messages for selection errors and status, and cards for pickers, questions, approvals and cancellation.

### Scheduler

Covers: REQ-005, REQ-008, REQ-009, REQ-010, REQ-011, REQ-013

The new `internal/service` coordinator owns serial admission transitions. Persist acceptance before acknowledging. Use per-session FIFO queues and a global running limit (default four). Only a ready queue head consumes capacity. Use configurable independent queue, active execution and per-interaction clocks (30 minutes each by default). Pause the execution clock only while waiting for a person. Subtract elapsed active time across successive waits. Accept cancellation from the original sender on that task, distinguish queue removal from running cancellation, and propagate cancellation to children. Complete once with known progress and unresolved effects. Keep a session blocked until its local operations return, independently of other sessions. Track uncertainty at the MCP call boundary and include it in the terminal response before releasing that session. A cancelled external call returns on local completion without waiting for the server to acknowledge termination. Never replay that call or require manual unlocking. Never roll back or replay work automatically.

### Local control

Covers: REQ-005, REQ-007, REQ-011, REQ-012, REQ-013

`vulpine service sessions` uses a private local control endpoint to list project, originating conversation, ID, name, state and directory and offer takeover. `vulpine service takeover <session-id>` resolves the same unique ID. Authenticate the local connection with owner-only OS access or an ephemeral capability in a private owner-only record. The command runs in the selected worktree after acknowledgement. A connected local interactive client renders the saved conversation and new results, routes prompts to the same host and does not reopen the transcript as a second writer.

On request persist draining and refuse new channel submissions with a pause notice. Drain accepted tasks, preserve the cancel control, and allow withdrawal before grant. Atomically change to local control after local operations have settled and any external uncertainty has been reported. A new attachment cannot displace a live one. Issue a fresh control generation on recovery. Stale clients cannot submit work.

### Return

Covers: REQ-011, REQ-012, REQ-013

On local `/handoff` or normal exit, display original destination and context disclosure warning. Require consent, settled tasks and approvals and successful persistence. Close the writer's admission before changing ownership. Record the service's acceptance and return status, then announce availability to the original chat. If the response is lost, query durable control state before allowing another operation. Decline or crash leaves the session locally recoverable and the channel paused. Do not relay local conversation text. The channel may later receive new answers informed by saved history.

### Recovery

Covers: REQ-001, REQ-004, REQ-008, REQ-009, REQ-010, REQ-011, REQ-012, REQ-013

Under the service instance lock persist versioned, owner-only metadata via a synced temporary file and atomic replacement. Keep distinct records for session ownership and root, sender selections, message references, admitted tasks, deduplication and pending deliveries. Preserve runtime-owned history separately. Deduplicate by app and incoming message ID for at least 24 hours. On restart interrupt all unfinished service tasks, invalidate expired card actions and notify originating chats on connection. Preserve local pauses and resolve interrupted control transitions without ambiguous admission. Reject corrupt state before work. A network reconnect alone cannot replay admitted tasks.

### Offline boundary

Covers: REQ-001, REQ-003, REQ-005, REQ-008, REQ-011, REQ-013, NFR-001, NFR-002

Build both local modules independently. Exercise the actual installed command with a test-only channel transport, local model and temporary repositories. Keep all live tenant access disabled during verification. Provide real operator settings and a separate manual checklist. Synchronize package dependency documentation and architecture tests. Keep Feishu-specific artifacts outside the host source tree.

## Interface contracts

### Service protocol version 1

Covers: REQ-001, REQ-002, REQ-003, REQ-004, REQ-005, REQ-008, REQ-009, REQ-013, NFR-001

Use newline-delimited JSON objects on the explicitly launched child's stdio. Bound untrusted records from the child at the host and network events at the adapter. The child reads a complete trusted host result before splitting it into platform messages. A persisted result can exceed the incoming event limit. A host initialization names the protocol, package, available project IDs and private channel configuration path. A ready event reports a stable app scope. Inputs identify delivery, sender, conversation, project authorization, message reference and operation. For a private refusal after membership validation, an `access` record conveys only the delivery ID, chat, sender and current eligible projects. It can invalidate a preference without submitting any operation. The host acknowledges durable intake separately from execution. Outbound events describe selectors, status, progress, questions, approvals, control changes or final text. Correlate delivery receipts and errors by event ID. Use opaque IDs for links and card actions. Reject unsupported versions and invalid fields. Control verbs for local takeover never travel from a channel. Keep platform credentials, model configuration and repository paths out of task messages.

## Key design decisions

### Dedicated service declaration

Covers: REQ-001, REQ-002, NFR-001

An ordinary worker can be started just for installation validation and its stage authority ends with an invocation. A separate declaration and protocol reuse package lifecycle without connecting during probes or stretching a scenario token into permanent authority. This adds protocol compatibility tests.

### Host ownership

Covers: REQ-007, REQ-008, REQ-011, REQ-012

Single-process runtime leases do not coordinate independent processes. Keep the host as sole session writer and make local takeover an exclusive client. Reopening the transcript from both sides risks conflicting writes. Host availability is required for recovery, and durable ownership survives its restart.

### Independent module

Covers: REQ-001, NFR-001, NFR-002

Keep the existing Go module intact. Maintain the adapter in the separate authorized local repository with its own dependencies. The build and fixture contract must be verified in both modules. No installed host rebuild is needed to update a compatible package.

## Risks and assumptions

Covers: REQ-006, REQ-007, REQ-009, REQ-013, NFR-002

A worktree does not sandbox shell commands. Treat service operators and installed packages as trusted, external input as untrusted and user tools as opt-in. Approval and visibility tests must cover shared chats. Delivery acknowledgements may be lost after a platform effect. Separate that uncertainty from task outcome. Offline simulations cannot prove live tenant configuration or rendering. No new product assumptions.

## Requirements coverage

| Requirement | Primary design section |
|---|---|
| REQ-001 | Package and process |
| REQ-002 | Configuration and identity |
| REQ-003 | Channel adapter |
| REQ-004 | Project routing |
| REQ-005 | Conversation selection |
| REQ-006 | Workspaces |
| REQ-007 | Runtime |
| REQ-008 | Interaction |
| REQ-009 | Presentation |
| REQ-010 | Scheduler |
| REQ-011 | Local control |
| REQ-012 | Return |
| REQ-013 | Recovery |
| NFR-001 | Package and process |
| NFR-002 | Offline boundary |
