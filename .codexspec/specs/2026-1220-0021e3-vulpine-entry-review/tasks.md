# Tasks for retiring the remote services

## P1. Baseline and expected failures

- [x] T01 Establish a passing baseline for `cmd/vulpine`, `internal/session`, `internal/runtime`, `internal/childruntime` and `internal/architecturetest`. Check the SDK consumers. Covers: REQ-002, REQ-003, NFR-001; Plan: P1
  - Test Scenarios
    - S01 Read saved source metadata and select latest CLI history while ignoring a remote record.
    - S02 Preserve ordinary missing-history behavior, child restrictions and session serialization.
- [x] T02 Narrow the profile and runtime import expectations in `internal/runtime/profile_test.go` and `internal/architecturetest/imports_test.go`. Run the changed tests and confirm assertion failures before editing production. Covers: REQ-001, NFR-001; Plan: P1
  - Test Scenarios
    - S03 Expect six retained profiles and no retired catalog entries.
    - S04 Expect precisely the surviving production importers of the runtime.

## P2. Retire the two commands

- [x] T03 Remove `cmd/{agentops,feishu}`, `internal/{agentops,feishu,approval}`, remote-only tests, fixture messenger, runtime and child policy wiring and SDK entries in `go.mod` and `go.sum`. Adapt architecture checks, format touched Go files and rerun focused tests. Covers: REQ-001, REQ-002, NFR-001; Plan: P2
  - Test Scenarios
    - S05 Both retired package lookups fail because the source is absent. No SDK or built-in log search remains.
    - S06 S03 and S04 pass. Invalid profile names remain rejected.
    - S07 Shared MCP and tool approval behavior, denied capabilities, session cleanup and cancellation remain covered.
- [x] T04 Align `README*.md`, `CLAUDE.md`, current guides and diagrams in `docs/` with surviving commands and dependencies. Check XML references, rendered labels and remaining mentions against historical boundaries. Covers: REQ-001, REQ-002, NFR-001; Plan: P2

## P3. Verify and review

- [x] T05 Validate the complete worktree using the P3 commands in [the plan](plan.md), inspect the diff and record results. Covers: REQ-001, REQ-002, REQ-003, NFR-001; Plan: P3
  - Test Scenarios
    - S08 Build surviving commands and run the full suite including Go consumers, Autodev, benchmark and preview.
    - S09 Repeat retained history and runtime tests, including cancellation and concurrent admission under the race detector. Recheck retired packages and dependencies.

## Dependencies

T01 → T02 → T03 → T04 → T05. T03 and T04 form one change for delivery. No unmapped tasks.

## Coverage

| Plan | Requirement | Tasks | Scenarios |
|---|---|---|---|
| P1 | REQ-001, REQ-002, REQ-003, NFR-001 | T01, T02 | S01–S02, S03–S04 |
| P2 | REQ-001, REQ-002, NFR-001 | T03, T04 | S05–S07 and document checks |
| P3 | REQ-001, REQ-002, REQ-003, NFR-001 | T05 | S08–S09 |
