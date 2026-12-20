# Implementation record for remote service removal

## Current status

- **Delivery status**: complete
- **Latest code review**: [Round 4](review-code.md#review-4), complete, PASS.
- **Verification**: Build, full ordinary and race suites, static analysis, dependency and documentation checks passed.
- **Authority**: [Requirements](requirements.md) and [tasks](tasks.md)

## Initial implementation

<a id="implementation-1"></a>

### Implementation 1 — Retire remote services

At `e6f13eb`, T01 passed for all five packages in `go test ./cmd/vulpine ./internal/session ./internal/runtime ./internal/childruntime ./internal/architecturetest`. At that revision only the Feishu package directly imported the Lark SDK. Both commands used the Feishu gateway.

T02 changed only the catalog and production importer expectations. `go test ./internal/runtime ./internal/architecturetest -run '^(TestProfilesResolveToConfirmedFlatSnapshots|TestOnlyAuthorizedRuntimeClientsHaveProductionImports)$' -count=1` failed with eight profiles instead of six and both remote commands still importing the runtime. Both failures were assertion differences before production edits.

T03 removed both service commands, the Feishu gateway, AgentOps incident handling and log search, remote approval state and callbacks, dedicated tests and the Lark module. The removed commands were the only production callers of the provider task-login wrapper and the untracked extraction launcher. The retained TUI, CLI and Autodev runners use tracked extraction. The run-filter test now waits for that tracked launch. Shared provider login, MCP fixtures, child restrictions, permission and session gates remain.

The first focused rerun passed S03 and S04 but failed `TestProductionImportsMatchArchitectureAllowlist`. The same edge classifier validates the frozen baseline, which still contains old service imports. Restoring their historical classification preserved that check and the empty live allowlist. The focused suite then passed, including automemory, provider, MCP integration and permission packages.

T04 updated the four readmes, developer instructions, MCP, embedding and package guides and bilingual diagrams. The migration history is explicitly historical. The active dependency table lists six execution profiles. Both XML files have three pages with 40, 36 and 19 cells. Their IDs, parent and endpoint references and translated topology agree. The labels for Go embedding and Autodev replace the two retired services. Current guides and diagram labels passed a search for obsolete capabilities.

## Verification

<a id="verification-1"></a>

### Verification 1 — Complete worktree before review

T05 passed `go mod tidy -diff`, `go build ./...`, `go test ./...`, `go vet ./...` and `git diff --check` on Go 1.26.0, darwin/arm64. Changed Go files were formatted with `gofmt -w`. The retirement checks below tested package absence separately from the build of retained commands.

| Scenarios | Assertions and results |
|---|---|
| S01–S02 | `TestFileStoreOpenAndLatest`, `TestFileStoreListFiltersBySource` and `TestCLIExecTargetSessionSelectionPreservesExactErrorsAndLatestCLISource` verified source selection and missing-session errors. `TestRunnerPreservesExplicitEmptyParentTools` verified deny-all. `TestAgentSessionSerializesRunsWithContextAwareAdmission` exercised blocked and cancelled admission. |
| S03–S04, S06 | The two T02 assertions passed after removal. The profile test also rejects unknown and retired names. `TestSessionSelectionRespectsPerProfileCeilings` covers all three caller-controlled selection modes for restricted profiles. |
| S05 | A subprocess test required nonzero `go list ./cmd/feishu` and `go list ./cmd/agentops` with a missing-directory diagnostic for each. Both returned 1. It asserted that `go list -deps -test ./...` succeeded without retired packages or SDK, that `go.mod` has no SDK entry and that production Go sources under cmd and internal contain no `log_search`. |
| S07 | `TestHostOwnsIsolatedSessionsBorrowersAndGeneration`, `TestRegistryDecoratorDeniesBeforeExecuteAndDisablesParallel`, `TestChildRunnerFailsClosedWithoutRequiredParentPermission` and `TestChildRunnerPropagatesCancellationAndCleansBeforeReturning` exercised ownership, denial and cleanup. |
| S08 | `go list ./cmd/...` returned bench, tui-preview and vulpine. Full build and tests covered all three, public packages and host, including `TestParseArgsPrintFlag`, `TestUIAUT001AutodevRoutingMatrix`, `TestBenchmarkMCPFreezesFidelityAndIsolatesRepeats` and `TestRunRenderSessionReplayWritesHTML`. |
| S09 | Repeated S05. `go test -race -count=1 ./internal/runtime ./internal/childruntime ./internal/session ./internal/automemory` and the CLI selection test under `go test -race -count=1 ./cmd/vulpine -run '^TestCLIExecTargetSessionSelectionPreservesExactErrorsAndLatestCLISource$'` passed, including `TestDistinctAgentSessionsHaveIndependentRunAdmission`. |

No deployment, external account, persisted user data or replacement service was used. The two discontinued build targets are intentionally unavailable.

## Review treatments

<a id="maintenance-1"></a>

### Maintenance 1 — [Round 1](review-code.md#review-1)

The code verdict was PASS with two actionable maintenance suggestions. No defect or scenario decision was reported. Automatic maintenance applies by default.

- **Round 1 M-001**. At the baseline, only the removed log reader called `privatefile.ProtectedHandle`. A symbol search in the remaining sources found no callers. The shared identity and credential helpers remain in use.
- **Round 1 M-002**. The developer benchmark example omitted the required case. The command rejects a missing path with status 2. The repository supplies `benchmarks/cases/counter_race.yaml`.

Removed the orphaned function and its comment. Supplied the checked-in case in the developer example. The credential, tool and benchmark packages passed with `go test -count=1 ./internal/privatefile ./internal/tools ./cmd/bench`. The full suite, build, vet, module check, format, package-test coverage script and diff check passed. [Round 2](review-code.md#review-2) verified both changes. The separate profile-only commit `b178f8c` documents the historical import classifier for future package removals.

<a id="maintenance-2"></a>

### Maintenance 2 — [Round 2](review-code.md#review-2)

**Round 2 M-PRIVATE-01**. The only remaining caller of `protectedIdentity` obtains metadata via `os.Stat(abs)`. A comment referring to an open handle no longer describes this call chain. Updated the comment to name the metadata comparison and credential locations. The executable code was identical before and after this wording change. The privatefile tests, full Go suite, vet and diff checks passed. [Round 3](review-code.md#review-3) verified the correction.

<a id="verification-3"></a>

### Verification 3 — [Round 3](review-code.md#review-3)

Independent primary and specialist reviewers verified the [metadata comment correction](#maintenance-2) and its affected documentation. The incremental review found no further maintenance or blocking items.

<a id="verification-4"></a>

### Final verification — [Round 4](review-code.md#review-4)

The complete review covered the final state independently. All 78 packages passed both ordinary and race tests. The build, vet, module and formatting checks, package-test script, credential and approval checks, source inventory, history filters and diagram checks passed. The complete review included [the two initial changes](#maintenance-1) and [the metadata clarification](#maintenance-2). No P0–P3 defects, refutations, open follow-ups, pending decisions, further maintenance or coverage gaps remain.

The reviewed feature worktree contains the local profile commit and uncommitted implementation and feature documents. The original checkout and the public release remain unchanged. Deployments built from either discontinued source command will need to stay on their prior revision if they still use it. No live service or model was needed for verification.
