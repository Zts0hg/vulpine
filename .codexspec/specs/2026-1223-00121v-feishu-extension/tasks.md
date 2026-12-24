# Tasks · Feishu service extension

**Feature** `2026-1223-00121v-feishu-extension` · [Plan](plan.md) · [Design](design.md) · [Spec](spec.md) · [A1–F4](requirements.md#interaction-checklist)

Host paths are relative to the managed feature workspace. The separate authorized channel repository is `/Users/xiaoming/code/vulpine-feishu`. No network tenant, remote repository or publication. Each behavior task starts with failing tests for its named scenarios. Verify the expected failure, implement the minimum behavior, rerun focused Go tests, refactor and repeat. Use temporary homes, repositories, clocks, local models and channel substitutes. Maintain package dependency documentation and checks alongside each dependency change.

## P1 · Contract and activation

- [x] T001 Freeze package and service protocol fixtures
  - Paths: internal/packageconfig, internal/service (new), cmd/vulpine
  - Depends on: None
  - Covers: REQ-001, REQ-002, NFR-001; Plan: P1
  - Acceptance: A1–A2
  - Test Scenarios:
    - T001-S1 Record a valid service-only declaration and versioned initialization, input and event exchange.
    - T001-S2 Reject incompatible or malformed service declarations and protocol fields.
    - T001-S3 Retain existing scenario and ordinary CLI behavior.
  - Verify: run focused Go tests in the affected packages, including race checks for concurrent transitions.

- [x] T002 Select a trusted package and control its process without implicit activation
  - Paths: internal/packageconfig, internal/packageinstall, internal/packageloader, internal/extensionproc
  - Depends on: T001
  - Covers: REQ-001, REQ-002, REQ-013, NFR-001; Plan: P1
  - Acceptance: A1–A2, F4
  - Test Scenarios:
    - T002-S1 Install and select an executable with a held generation lease.
    - T002-S2 Reject unsafe paths, changed contents and invalid effective selection without fallback.
    - T002-S3 Prove list, probe and ordinary scenario use do not start a service.
    - T002-S4 Bound child shutdown and check credential separation and resource release.
  - Verify: run focused Go tests in the affected packages, including race checks for concurrent transitions.

## P2 · Session ownership and scheduling

- [x] T003 Resolve project and conversation targets
  - Paths: internal/service
  - Depends on: T001
  - Covers: REQ-002, REQ-003, REQ-004, REQ-005; Plan: P2
  - Acceptance: A3–A6, B1–B6, C1–C6
  - Test Scenarios:
    - T003-S1 Handle sole and multiple choices with resubmission, persisted selection and switching.
    - T003-S2 Reject unavailable projects, group changes, revoked and empty grants.
    - T003-S3 Create, share, list and select while keeping private and group users distinct.
    - T003-S4 Distinguish automatic use, explicit preference and temporary linked reply, including stale links.
  - Verify: run focused Go tests in the affected packages, including race checks for concurrent transitions.

- [x] T004 Materialize and retain separate feature worktrees
  - Paths: internal/service
  - Depends on: T003
  - Covers: REQ-005, REQ-006, REQ-011; Plan: P2
  - Acceptance: C2, C7–C8
  - Test Scenarios:
    - T004-S1 Create two distinct branches from committed HEAD, excluding local changes.
    - T004-S2 Fail closed on missing repository, occupied path or missing restored worktree.
    - T004-S3 Reject archive during work or local control and preserve files and history on restore.
  - Verify: run focused Go tests in the affected packages, including race checks for concurrent transitions.

- [x] T005 Persist admission and recover without replay
  - Paths: internal/service
  - Depends on: T004
  - Covers: REQ-004, REQ-005, REQ-009, REQ-013; Plan: P2
  - Acceptance: B5, F3–F4
  - Test Scenarios:
    - T005-S1 Race duplicate message IDs and repeat at restart inside the 24-hour window.
    - T005-S2 Recover saved choices, local ownership, workspaces and interrupted notice without rerunning tasks.
    - T005-S3 Reject corrupt state or failed admission persistence before starting a task.
  - Verify: run focused Go tests in the affected packages, including race checks for concurrent transitions.

- [x] T006 Schedule, expire and cancel correlated tasks
  - Paths: internal/service
  - Depends on: T005
  - Covers: REQ-008, REQ-009, REQ-010, REQ-013; Plan: P2
  - Acceptance: C7, D1–D6, F1–F3
  - Test Scenarios:
    - T006-S1 Verify FIFO, four running sessions and fifth waiting with adjusted limits.
    - T006-S2 Independently expire queue, execution and each human wait with a controllable clock.
    - T006-S3 Accept one matching answer or decision and reject unauthorized, late, failed or repeated actions.
    - T006-S4 Cancel own queued and active tasks including children, block while a local operation is still running and preserve other sessions. On external MCP cancellation or timeout, wait for local return and report unconfirmed effects before continuing or taking over without manual unlock.
    - T006-S5 Keep delivery failures distinct from outcomes.
  - Verify: run focused Go tests in the affected packages, including race checks for concurrent transitions.

- [x] T007 Enforce exclusive control transitions
  - Paths: internal/service
  - Depends on: T006
  - Covers: REQ-010, REQ-011, REQ-012, REQ-013; Plan: P2
  - Acceptance: E1–E6
  - Test Scenarios:
    - T007-S1 Pause intake, drain existing work and withdraw a pending takeover.
    - T007-S2 Grant one controller after drain and reject concurrent or stale writers.
    - T007-S3 Preserve local control on lost connection, decline and crash.
    - T007-S4 Require destination, consent, settled work, saved state and acknowledgement on return.
  - Verify: run focused Go tests in the affected packages, including race checks for concurrent transitions.

## P3 · Runtime integration

- [x] T008 Assemble a service runtime with the correct resource scope
  - Paths: internal/agenthost, internal/runtime, internal/packageloader, internal/mcpintegration, internal/mcpconfig, internal/slash
  - Depends on: T001
  - Covers: REQ-002, REQ-006, REQ-007, REQ-010, REQ-011, NFR-001; Plan: P3
  - Acceptance: C5–C7, E4
  - Test Scenarios:
    - T008-S1 Use the selected model, local turn budget, bound directory and session memory through resume.
    - T008-S2 Allow project and granted resources only, test before startup and on reconnect.
    - T008-S3 Exclude cross-session memory for parent and child and protect against ordinary resume.
    - T008-S4 Keep existing embedded and interactive behavior.
  - Verify: run focused Go tests in the affected packages, including race checks for concurrent transitions.

- [x] T009 Connect tool, question and progress callbacks to the service run
  - Paths: internal/agenthost, internal/runtime, internal/childruntime
  - Depends on: T008
  - Covers: REQ-007, REQ-008, REQ-009, REQ-010, REQ-012; Plan: P3
  - Acceptance: D1–D5, E4–E5
  - Test Scenarios:
    - T009-S1 Run file, shell, task list and constrained single-level delegation with local model fixtures.
    - T009-S2 Exercise allowed-once, feedback, hard rejection and unavailable decision.
    - T009-S3 Handle free text, choices and cancellation without inherited wall timeout.
    - T009-S4 Keep results and events linked to the current task and controller.
  - Verify: run focused Go tests in the affected packages, including race checks for concurrent transitions.

## P4 · Channel integration

- [x] T010 Implement the independent package's connection and authorized intake
  - Paths: vulpine-feishu repository, module, connection and event handlers
  - Depends on: T001
  - Covers: REQ-001, REQ-002, REQ-003, REQ-004, REQ-005, REQ-013, NFR-001, NFR-002; Plan: P4
  - Acceptance: A1–A6, B1–B6, F3
  - Test Scenarios:
    - T010-S1 Validate credentials and bindings before readiness, connect and reconnect to a local substitute.
    - T010-S2 Parse valid direct text, real mentions, replies and topics, ignoring non-targets and invalid input.
    - T010-S3 Restrict identity discovery and reject unauthorized senders and groups.
    - T010-S4 Build an installable distribution and exchange the versioned service messages.
  - Verify: run focused Go tests in the affected packages, including race checks for concurrent transitions.

- [x] T011 Translate cards, callbacks and complete ordered results
  - Paths: vulpine-feishu repository, channel presentation and action handlers
  - Depends on: T010
  - Covers: REQ-004, REQ-005, REQ-008, REQ-009, REQ-013, NFR-002; Plan: P4
  - Acceptance: B5, C1–C8, D1–D6, E3, E5, F1–F3
  - Test Scenarios:
    - T011-S1 Present project and session choices and map linked messages on restart.
    - T011-S2 Update one progress card while keeping decision cards separate.
    - T011-S3 Validate original chat, actor and fresh action for decisions and cancellations.
    - T011-S4 Split long Unicode output in order, retain attribution and report delivery errors.
    - T011-S5 Display pause, return, interruption and timeout states.
  - Verify: run focused Go tests in the affected packages, including race checks for concurrent transitions.

## P5 · Launch and terminal control

- [x] T012 Start the foreground host with validated configuration and owned shutdown
  - Paths: cmd/vulpine, internal/service, internal/extensionproc
  - Depends on: T002, T006, T009
  - Covers: REQ-001, REQ-002, REQ-003, REQ-007, REQ-008, REQ-009, REQ-010, REQ-013, NFR-001; Plan: P5
  - Acceptance: A2, D1–D6, F1–F4
  - Test Scenarios:
    - T012-S1 Run a fixture child and real local model handler with a temporary project.
    - T012-S2 Reject invalid settings, duplicate service, incompatible handshake or lost connection without credential output.
    - T012-S3 Stop and reap on signal, completing accepted work with explicit outcomes.
  - Verify: run focused Go tests in the affected packages, including race checks for concurrent transitions.

- [x] T013 Open and return the same service session from a local interactive client
  - Paths: cmd/vulpine, internal/service
  - Depends on: T007, T012
  - Covers: REQ-007, REQ-008, REQ-011, REQ-012, REQ-013; Plan: P5
  - Acceptance: E1–E6
  - Test Scenarios:
    - T013-S1 List, select and take over by unique ID and from list in the correct worktree.
    - T013-S2 Reject stale access and unauthorized control commands.
    - T013-S3 Show history, keep local input and tool prompts local and preserve shared context after confirmed return.
    - T013-S4 Withdraw, decline, disconnect and recover after lost acknowledgement.
  - Verify: run focused Go tests in the affected packages, including race checks for concurrent transitions.

## P6 · Release-independent verification

- [x] T014 Verify installed interoperability and preserve dependency boundaries
  - Paths: cmd/vulpine integration tests, internal/architecturetest, docs/package-dependencies.md, vulpine-feishu test harness
  - Depends on: T011, T013
  - Covers: REQ-001, REQ-002, REQ-003, REQ-004, REQ-005, REQ-006, REQ-007, REQ-008, REQ-009, REQ-010, REQ-011, REQ-012, REQ-013, NFR-001, NFR-002; Plan: P6
  - Acceptance: A1–F4
  - Test Scenarios:
    - T014-S1 Install the built package and run it using local channel and model substitutes in isolated homes.
    - T014-S2 Exercise multiple authorized and unauthorized projects, concurrent sessions, approvals and local takeover through the real command.
    - T014-S3 Verify restart deduplication and safe stop with no live credentials.
    - T014-S4 Check executable package dependency assertions and unchanged older entry behavior.
  - Verify: run focused Go tests in the affected packages, including race checks for concurrent transitions.

- [x] T015 Publish local operator guidance and record final verification
  - Paths: docs, vulpine-feishu README and example configuration, this feature directory
  - Depends on: T014
  - Covers: REQ-001, REQ-002, NFR-001, NFR-002; Plan: P6
  - Acceptance: A1–F4
  - Verify: check example files against the actual parser, commands against the built binaries and all manual cases against the checklist. Record formatting, full tests, focused races and vet for both modules. Distinguish offline results from manual tenant checks.

## Checkpoints

Freeze examples at T001. P2, P3 and P4 may then develop independently with isolated fixtures. Coordinate shared package loader edits between P1 and P3. P5 connects the host to the fixture before P6 consumes both built artifacts. Run `go test ./...` and `go vet ./...` in each module after formatting. Review security-sensitive code and the final diff independently. Leave failing checks visible.

## Coverage

| Phase | Task | Requirements | Test scenarios | Examples |
|---|---|---|---|---|
| P1 | T001 | REQ-001, REQ-002, NFR-001 | T001-S1 to T001-S3 | A1–A2 |
| P1 | T002 | REQ-001, REQ-002, REQ-013, NFR-001 | T002-S1 to T002-S4 | A1–A2, F4 |
| P2 | T003 | REQ-002, REQ-003, REQ-004, REQ-005 | T003-S1 to T003-S4 | A3–A6, B1–B6, C1–C6 |
| P2 | T004 | REQ-005, REQ-006, REQ-011 | T004-S1 to T004-S3 | C2, C7–C8 |
| P2 | T005 | REQ-004, REQ-005, REQ-009, REQ-013 | T005-S1 to T005-S3 | B5, F3–F4 |
| P2 | T006 | REQ-008, REQ-009, REQ-010, REQ-013 | T006-S1 to T006-S5 | C7, D1–D6, F1–F3 |
| P2 | T007 | REQ-010, REQ-011, REQ-012, REQ-013 | T007-S1 to T007-S4 | E1–E6 |
| P3 | T008 | REQ-002, REQ-006, REQ-007, REQ-010, REQ-011, NFR-001 | T008-S1 to T008-S4 | C5–C7, E4 |
| P3 | T009 | REQ-007, REQ-008, REQ-009, REQ-010, REQ-012 | T009-S1 to T009-S4 | D1–D5, E4–E5 |
| P4 | T010 | REQ-001, REQ-002, REQ-003, REQ-004, REQ-005, REQ-013, NFR-001, NFR-002 | T010-S1 to T010-S4 | A1–A6, B1–B6, F3 |
| P4 | T011 | REQ-004, REQ-005, REQ-008, REQ-009, REQ-013, NFR-002 | T011-S1 to T011-S5 | B5, C1–C8, D1–D6, E3, E5, F1–F3 |
| P5 | T012 | REQ-001, REQ-002, REQ-003, REQ-007, REQ-008, REQ-009, REQ-010, REQ-013, NFR-001 | T012-S1 to T012-S3 | A2, D1–D6, F1–F4 |
| P5 | T013 | REQ-007, REQ-008, REQ-011, REQ-012, REQ-013 | T013-S1 to T013-S4 | E1–E6 |
| P6 | T014 | REQ-001, REQ-002, REQ-003, REQ-004, REQ-005, REQ-006, REQ-007, REQ-008, REQ-009, REQ-010, REQ-011, REQ-012, REQ-013, NFR-001, NFR-002 | T014-S1 to T014-S4 | A1–F4 |
| P6 | T015 | REQ-001, REQ-002, NFR-001, NFR-002 | Document verification | A1–F4 |

No unmapped tasks or unresolved decisions.
