# Implementation plan · Installed Feishu service

**2026-12-23** · [Requirements](requirements.md) · [Specification](spec.md) · [Design](design.md)

## Context and scope

Deliver the host and a separate local package with all 36 confirmed interactions. Keep the standard CLI, TUI and Go contracts compatible. No built-in platform dependency, migration, live deployment, remote publishing, attachment to ordinary terminal sessions or implicit user branch commits. Retain the exclusions in [the specification](spec.md#out-of-scope).

## Stack and constraints

Use the host's Go 1.25-compatible module, separate Go package repository, local Git and the existing package manager. Follow the [constitution](../../memory/constitution.md). Use failing behavioral tests before implementing each unit, minimum changes to pass, then refactor and rerun. Preserve existing tests and vendor files. Update dependency documentation and architecture assertions with changed imports. Keep installation resources and test fixtures offline.

## Plan-level decisions

### Verify both sides against one set of interactions

Covers: REQ-001, REQ-003, REQ-009, NFR-001, NFR-002; Design: Service protocol version 1, Independent module, Offline boundary

Separate repositories cannot rely on host internals. Fix message examples early so the runtime, channel and coordinator can progress independently. The cost is maintaining cross-repository fixtures. Reconcile with an installed-package test, since separate unit tests alone cannot show interoperability.

### Verify state transitions before connecting controllers

Covers: REQ-010, REQ-011, REQ-012, REQ-013; Design: Scheduler, Local control, Return, Recovery

Reproduce late events and crashes with controlled clocks and barriers, then exercise process boundaries. Running only full launches would obscure timing faults. Repeat the focused concurrency checks with the race detector.

## Implementation phases

P1 establishes the common contract. P2, P3 and P4 can then proceed in separate files. P5 joins P1–P3 against the fixture and P6 requires all three implementation paths including P4.

### P1 · Contract and activation

Covers: REQ-001, REQ-002, REQ-013, NFR-001; Design: Package and process, Configuration and identity, Service protocol version 1, Dedicated service declaration

In the managed Vulpine checkout characterize package and command behavior. Freeze service protocol examples and admission outcomes before implementing service declarations, candidate checks, executable selection and cleanup. Isolate credentials at startup. Exercise invalid, shadowed and inactive selections and unmodified normal sessions. Verify A1–A2 and F4 with a fixture executable.

### P2 · Session ownership and scheduling

Covers: REQ-002, REQ-003, REQ-004, REQ-005, REQ-006, REQ-008, REQ-009, REQ-010, REQ-011, REQ-012, REQ-013; Design: Project routing, Conversation selection, Workspaces, Scheduler, Interaction, Recovery, Local control, Return, Host ownership

Use a fake executor and controlled time in the new internal/service package. Verify Git isolation using temporary repositories and failure injection. Implement state transitions and durable intake before concurrency, decision handling, transfers and restart. Gate on B1–B6, C1–C8, D1–D6, E1–E6 and F1–F4, including reversed responses, independent clocks, local recovery and late delivery.

### P3 · Runtime integration

Covers: REQ-002, REQ-006, REQ-007, REQ-008, REQ-010, REQ-011, REQ-012, NFR-001; Design: Runtime, Interaction, Host ownership

Add characterization tests around the existing embedded host before isolating service assembly. Implement resource filtering, service-only memory, tool interaction callbacks and clock control. Exercise actual model protocol locally and verify session continuity in both control modes. Check that cancellation waits for local calls to finish. For an external MCP call, check the uncertainty warning and subsequent scheduling and transfer without manual unlock. Verify no ungranted credential, worker, MCP connection or personal memory side effect. Gate on D1–D5 and E4–E6.

### P4 · Channel integration

Covers: REQ-001, REQ-002, REQ-003, REQ-004, REQ-005, REQ-008, REQ-009, REQ-013, NFR-001, NFR-002; Design: Channel adapter, Presentation, Independent module, Service protocol version 1

In the separately authorized /Users/xiaoming/code/vulpine-feishu local repository test event and card fixtures before implementing translation, authorization, interactive cards, reply mapping and transport. Build the installable dist package and verify A1–A6, B1–B6, C1–C8, D1–D6, pause and resume notices and F3 using offline substitutes. Match the protocol agreed in phase 1.

### P5 · Launch and terminal control

Covers: REQ-001, REQ-002, REQ-007, REQ-008, REQ-009, REQ-010, REQ-011, REQ-012, REQ-013, NFR-001; Design: Local control, Return, Configuration and identity, Package and process, Runtime, Recovery

Connect the package, coordinator and runtime at cmd/vulpine. Implement service startup, control transport and local list, direct attachment, prompts and handoff. Verify A2, D1–D6, E1–E6 and F1–F4 in isolated homes, including crash, withdrawal, unconfirmed return and duplicate attach. Test prompt and progress destinations, shutdown and lease release.

### P6 · Release-independent verification

Covers: REQ-001, REQ-002, REQ-003, REQ-004, REQ-005, REQ-006, REQ-007, REQ-008, REQ-009, REQ-010, REQ-011, REQ-012, REQ-013, NFR-001, NFR-002; Design: Offline boundary, Independent module, Package and process, Channel adapter, Local control

Run the actual package and host together with a local model, simulated tenant and temporary Git projects. Verify A1–F4, regressions, executable architecture boundaries and operator instructions. Supply both configuration examples and manual acceptance steps without a live connection or publication. Record offline evidence separately from the manual procedure.

## Verification and recovery

Covers: REQ-001, REQ-006, REQ-007, REQ-010, REQ-011, REQ-012, REQ-013, NFR-001, NFR-002; Design: Offline boundary, Runtime, Recovery

Use test-owned home directories and local model and transport fixtures. Run focused tests at each boundary, then `gofmt` on changed Go sources, `go test ./...`, focused race checks and `go vet ./...` per module. Check credentials, project scopes and crash recovery with a separate reviewer. A failed verification stays open until corrected. Retain worktrees and history on failure. Offline verification cannot certify real Feishu tenant setup. No new product assumptions.

## Requirements coverage

| Requirement | Phases and design reference |
|---|---|
| REQ-001 | P1, P4, P5, P6 · Package and process |
| REQ-002 | P1, P2, P3, P4, P5, P6 · Configuration and identity |
| REQ-003 | P2, P4, P6 · Channel adapter |
| REQ-004 | P2, P4, P6 · Project routing |
| REQ-005 | P2, P4, P6 · Conversation selection |
| REQ-006 | P2, P3, P6 · Workspaces |
| REQ-007 | P3, P5, P6 · Runtime |
| REQ-008 | P2, P3, P4, P5, P6 · Interaction |
| REQ-009 | P2, P4, P5, P6 · Presentation |
| REQ-010 | P2, P3, P5, P6 · Scheduler |
| REQ-011 | P2, P3, P5, P6 · Local control |
| REQ-012 | P2, P3, P5, P6 · Return |
| REQ-013 | P1, P2, P4, P5, P6 · Recovery |
| NFR-001 | P1, P3, P4, P5, P6 · Package and process |
| NFR-002 | P4, P6 · Offline boundary |
