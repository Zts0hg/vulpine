# Implementation plan for remote service removal

## Context and boundaries

Implement [design A–D](design.md) as one bounded retirement. Avoid deployed services, user data, public API changes, external repositories, substitutes, Autodev changes and edits under `vendor/`. Follow the constitution's test-first rule in the feature worktree.

## Plan-level decisions

The two commands share a gateway. Prove their removal through failing inventory expectations while all old identifiers still compile. Then remove consumers and dedicated dependencies together. This keeps an expected assertion failure distinguishable from a transient compilation failure. Reuse existing session and CLI tests to avoid introducing a service-specific compatibility contract.

## Phases and verification

### P1. Characterize retained behavior and demonstrate the gap
Covers: REQ-001, REQ-002, REQ-003, NFR-001; Design: A, B, C, D

Run existing CLI, session, child, runtime and architecture tests. Check the current module graph. Narrow the runtime catalog and import expectations in tests first. Verify the failures identify the two active services.

### P2. Remove the implementations and update current contracts
Covers: REQ-001, REQ-002, NFR-001; Design: A, B, D

Remove service commands, internal packages, obsolete checks and remote fixture helpers. Prune the profile catalog, remote-only admission and approval wiring, and module dependencies. Keep the ordinary session gate intact. Update active documentation and package assertions together. Run gofmt on touched Go files and repeat the focused checks.

### P3. Validate the complete change
Covers: REQ-001, REQ-002, REQ-003, NFR-001; Design: A, B, C, D

Check missing package diagnostics for each retired command. Inspect retained packages, dependencies, session selection and documents. Run `go build ./...`, `go test ./...`, focused race checks on changed runtime behavior, `go vet ./...` and `git diff --check`. Review the final diff. Resolve regressions before reporting completion.

## Risks and trade-offs

The remote MCP messenger is in a shared test fixture. Removing only the remote part protects unrelated tests. Historical names are legitimate in the original test evidence and saved source values. Review results by ownership instead of applying a global string replacement.

## Requirements coverage

| Requirement | Design | Plan |
|---|---|---|
| REQ-001 | A, B, D | P1–P3 |
| REQ-002 | B, C, D | P1–P3 |
| REQ-003 | C, D | P1, P3 |
| NFR-001 | A, B, D | P1–P3 |

No additional assumptions or unresolved choices.
