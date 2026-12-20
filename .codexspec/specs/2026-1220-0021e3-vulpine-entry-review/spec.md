# Retire Feishu and AgentOps

## Context and goals

At baseline `e6f13eb`, two independent Go commands serve Feishu messages. AgentOps adds incident analysis and a bounded log search. Maintaining both extends each change to model configuration, approvals and tools. Retiring these applications reduces the responsibilities of the main repository. The released binary already builds from `cmd/vulpine`.

## Requirements and acceptance scenarios

### REQ-001 — Remove both services
Sources: NEED-001, NEED-002, OUT-001

A developer building from source must find neither `cmd/feishu` nor `cmd/agentops`. Running or listing either old Go package must fail with a missing package or directory error. No replacement command or transition stub may start, accept messages, send replies, wait on remote callbacks, schedule incident tasks or register the built-in `log_search`. No retained runtime may select the retired profiles.

### REQ-002 — Preserve the general assistant
Sources: NEED-001, CON-001, DEC-001, OUT-001

Users of the released and development commands retain TUI, single-run execution (`exec`, `-p`, `-print`), configuration, MCP, commands, skills, packages, HTML export and both Autodev launchers. Developers retain preview, evaluation, Go embedding and extension APIs. Child runs, model selection, error behavior, tool restrictions and required approvals for these consumers must remain unchanged. No fallback to a less restrictive execution path is allowed.

### REQ-003 — Read prior records with ordinary session handling
Sources: CON-001, CON-002

Given readable history from either service, ordinary session reading still accepts its existing source and metadata. Given a more recent `feishu` record and an older CLI record, latest CLI continuation selects the CLI record. With no CLI record, the existing no-match behavior applies. Preserve current handling of missing history. No cleanup, conversion, delivery replay or service-specific reader may run.

### NFR-001 — Retire maintenance obligations
Sources: NEED-001, NEED-002, CON-001, CON-002

The repository must shed service-only implementations, dependencies including the Lark SDK, wiring and tests. Package rules, current diagrams and user documentation must describe the remaining behavior. Preserve verification of shared behavior and existing history tests. Historical specifications and frozen evidence remain intact.

## Constraints and decisions

Autodev remains available for a later extraction pilot. New external Feishu and AgentOps projects are possible future pilots. Neither direction adds a delivery dependency.

## Out of scope

No new repository, migration, equivalent service, substitute tool, AskHuman hookup, change to single-run execution or Autodev, deployment operation or release. No modification of user data, settings, logs or deduplication records.

## Open questions and assumptions

None.

## Requirements traceability

| Confirmed entry | Coverage |
|---|---|
| NEED-001 | REQ-001, REQ-002, NFR-001 |
| NEED-002 | REQ-001, NFR-001 |
| CON-001 | REQ-002, REQ-003, NFR-001 |
| CON-002 | REQ-003, NFR-001 |
| DEC-001 | REQ-002, Constraints and decisions |
| OUT-001 | REQ-001, REQ-002, Out of scope |
