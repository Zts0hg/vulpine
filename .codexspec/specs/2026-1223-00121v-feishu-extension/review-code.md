# Code review record · Feishu service

## Current review status

- **Latest review**: Round 32 · complete · PASS
- **Latest scope / code state**: sha256:381494c78cf6145421997b1b2cbd54d710df56e75e13be653d17969c257c26d4
- **Final complete review**: Round 32 · complete · PASS
- **Implementation delivery**: [Implementation](implementation.md)
- **Archive validation**: complete. The formal reports below are in chronological order. [Latest review](#round-32) · [Delivery checks](implementation.md#final-verification)

<a id="round-1"></a>

## Round 1 · complete · FAIL

Source round `f2e1a162a3783c4b1c3bed1286f4e5e1`. [Implementation response](implementation.md#repair-1).

### Verdict
**FAIL** — 22 actionable defects remain across the selected change. P0 0, P1 7, P2 14, P3 1.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 141 entries (66 committed, 0 staged, 24 unstaged, 51 untracked), 139 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:d058a279dc31603cdf4aad1be9f8846c1cfd9d527f4005d9f83a292bfbf4ed1e. The complete review with fresh coverage used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. The default base includes the local CodexSpec upgrade preceding the service work.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Compared the committed command pairs, templates and installation inventory with both Python copies and exercised the compatibility tests.
- Activation (primary) — Traced main, packageconfig, packageloader and extensionproc. Checked neutral process and launch fixtures.
- Resources (specialist:authorization/trust) — Followed model resolution, profile, MCP reconnection, child delegation, tool selection and private storage through agenthost and runtime.
- Routing (specialist:persistence/state) — Traced actual sender and mention parsing, linked sessions, user preferences, new branch creation and Git environment through the external channel and host.
- Tasks (specialist:authorization/trust) — Compared queued and active transitions, interaction clocks, provider callbacks and parent versus supervised child process cleanup.
- Ownership (specialist:persistence/state) — Checked loopback verification, leases, directory switches, history, recovery flags and handoff receipts in the client, host and runtime.
- Recovery (primary) — Traced result splitting, negative receipts, retry identity, pending work conversion, app scoping and installed offline exercise.
- Documentation (primary) — Checked prior retirement and library decisions, confirmed checklist, formal review artifacts, dependency tests, host example and external operator materials.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P2] .codexspec/scripts/review-context.sh:504 — Literal path classification. A text path named - is passed to grep as stdin. The inventory reports binary content. R-001. Ordinary paths work. --version and -file can be options.
- [F-002][P2] .codexspec/scripts/commit-staged-helper.py:809 — Exclusive lock fallback removed. A writable POSIX volume rejects links. Distillation cannot reserve its index. R-002. Both bundled helpers call link without the exclusive-create fallback. Windows uses rename and existing locks must still be respected.
- [F-003][P2] .codexspec/scripts/commit-staged-helper.py:845 — Cleanup after a transient read. One ownership read fails after index publication. The helper returns with index.lock still present. R-003. Both copies treat a transient I/O error as a negative ownership check. The normal release and a competing writer are controls.
- [F-004][P2] cmd/vulpine/service.go:57 — Configured checkout identity. An existing directory is empty, an unborn repository or a subdirectory of another repository. Startup advertises an unusable project or selects the full parent checkout. R-004. The stat check rejects missing paths. Git resolution in workspace.go walks up to the parent.
- [F-005][P2] cmd/vulpine/service_control.go:241 — Withdrawal availability. Work is admitted between List and Takeover. A draining request can lack the waiting prompt and withdrawal path. R-005. Already-busy requests send a waiting frame. Both terminal entry points use the same snapshot.
- [F-006][P2] cmd/vulpine/service_control_client.go:225 — Withdrawal input loop. A blank line or another line precedes /withdraw. The terminal stops listening for withdrawal and may submit it as work. R-006. The first-line command and EOF cases are handled. The buffered branch only waits for grant.
- [F-007][P2] internal/service/ownership.go:102 — Local task budgets. A local prompt runs while the configured capacity is occupied. It bypasses global concurrency and all three clocks. R-007. Both orders of local and remote starts and two local sessions bypass schedule. Empty input is a history read.
- [F-008][P1] internal/service/ownership.go:117 — Runtime readiness on return. A local transcript or final run write fails while state.json remains writable. The channel is announced available but the next run requires recovery. R-008. runtime_harness.go logs the write failure. run_scope.go retains the recovery flag until recovery. Both confirmation paths call Release.
- [F-009][P3] internal/service/protocol.go:42 — Post-handshake version mismatch. An input or receipt explicitly supplies version 2 after the v1 handshake. An incompatible frame can start work or delete an outstanding notification. R-009. Only init and ready check the protocol version. Ordinary data frames omit it.
- [F-010][P1] internal/service/coordinator.go:276 — Execution clock blocked by admission. Worktree creation or validation holds the global lock past another task deadline. The running task can still produce effects until the timer acquires the lock. R-010. Expiry is rechecked for queue and interaction decisions. A late result check cannot cancel already running tools on time.
- [F-011][P1] internal/service/coordinator.go:64 — Notification backlog at restart. More outstanding results exist than the adapter and host pipes can buffer. Bulk recovery cancels the service before receipts can drain and may repeat at startup. R-011. service.go cancels when 256 slots fill. The adapter queue holds 128 events. Single-result retries are covered separately.
- [F-012][P2] internal/service/routing_test.go:19 — Git fixture environment. The caller supplies an absolute GIT_INDEX_FILE or GIT_DIR. A test can modify the caller’s repository. R-012. The temporary fixture changes only Dir. Package installation fixtures supply a clean environment.
- [F-013][P1] cmd/vulpine/service_runtime.go:53 — Inherited Git selection. The host starts with another checkout selected by Git environment variables. Tool subprocesses can read or update that checkout from different sessions. R-013. Worktree creation clears these variables. Shell, MCP, workers and writable child processes inherit them in both control modes.
- [F-014][P1] cmd/vulpine/service_runtime.go:34 — Stored key provenance. The runtime recreates a model definition from stored credentials. Loss of APIKeySource drops the provider’s stored-key destination binding. R-014. OpenAI and Claude check stored provenance. Direct keys and ordinary CLI setup supply controls.
- [F-015][P2] cmd/vulpine/service_runtime.go:34 — Image input policy. The chosen connection explicitly disables or enables image input. Model reconstruction resets it to auto, potentially sending a disabled image. R-014. modelinvoke reads ImageInput. Parent, child and terminal runs use the same reconstructed definition.
- [F-016][P2] cmd/vulpine/service.go:112 — Model configuration readiness. A nonempty invalid model endpoint or missing ChatGPT registration is selected. The service can connect and accept work before rejecting its model. R-016. validateCLILLM covers required fields. The stricter host and connection checks occur later or in other commands.
- [F-017][P1] internal/service/workspace.go:24 — Descendant lifetime in Git operations. A post-checkout hook retains the output pipe beyond the Git deadline. A direct-process timeout can still block output collection and shutdown. R-017. CommandContext kills Git alone. The installed package process already has bounded tree cleanup.
- [F-018][P2] internal/service/ownership.go:30 — Archived sessions in the default list. An operator opens the local picker after archiving. An unavailable archived choice appears and fails on selection. R-018. The channel selector filters archived entries. The terminal trusts List.
- [F-019][P2] internal/service/ownership.go:37 — Lost control notices. The adapter fails to deliver a pause or resumption notice. The original chat can remain unaware of the current controller. R-019. Only result receipts reach the durable retry path. Takeover, withdrawal and handoff bypass it.
- [F-020][P2] internal/service/ownership.go:75 — Worktree identity on transfer. A branch changes during drain or terminal use. Control can be granted or returned for a checkout that subsequent runs reject. R-020. The initial validity check is before drain. The next Local or task invocation checks again after the transfer.
- [F-021][P2] cmd/vulpine/service_control.go:302 — Unbounded history in a single frame. Visible history exceeds the 16 MiB scanner limit. Every reattachment disconnects before the operator can return control. R-021. Ordinary histories fit. service_runtime.go joins all records and the terminal always requests history.
- [F-022][P1] cmd/vulpine/service_runtime.go:55 — Background shell lifetime. A service shell exits while its background process continues writing. A task can be considered stopped while changes continue across the next run or handoff. R-022. shellcmd/runner.go releases descendants on direct success. Supervised child calls and CLI lifetime tests show separate ownership policies.

#### Maintenance Suggestions
- [M-001] internal/service/store.go:118 — The restart test calls a separate admission implementation. Exercise Coordinator.Input and remove the parallel helper. Recovery checks cover the production writer and queue. routing_test.go bypasses actual scheduling and error handling. Keep the wire protocol and stored format unchanged. internal/service/store.go, internal/service/routing_test.go
- [M-002] cmd/vulpine/service.go:28 — The service entry point duplicates only part of the package name rules. Reuse the manifest name validation. Avoid inconsistent treatment of reserved and overlong names. The CLI regular expression accepts more names than packageconfig. Preserve existing valid package names and manifest semantics. cmd/vulpine/service.go, internal/packageconfig/manifest.go

### Requirements Coverage
Complete. Covered REQ-001–013, NFR-001–002, constraints, decisions, exclusions and all A1–F4 examples across T001–015. The approved offline boundary excludes tenant permission and rendering validation.

### Verification Summary
- Host checks used the feature checkout with external Go caches and pre/post content checks. The first long temporary path exceeded a benchmark fixture file-name limit. The interrupted run was repeated using native temporary directories.
- Host go test -p 3 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files all exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration and runtime with service, control, scope and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 1. Literal file names and a volume without hard links reproduced F-001 and F-002. Static cleanup analysis also identified F-003.

### Coverage Gaps
Each finding requires re-establishing its affected behavior and regression coverage in the next round. No pending scenario decisions or unresolved evidence gaps.

[Treatment and verification](implementation.md#repair-1) · [Next review](#round-2)

<a id="round-2"></a>

## Round 2 · incremental · FAIL

Source round `a77af0b97eeb79b43cc7ae696f77d58b`. [Implementation response](implementation.md#repair-2).

### Verdict
**FAIL** — 8 actionable defect(s) remain across the selected change. P0 0, P1 4, P2 3, P3 1.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 149 entries (66 committed, 0 staged, 32 unstaged, 54 untracked), 147 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:6de0cd52752bbb47cccb5307900c6f1e4c18ea6ba46f8044c86916dec4b159e0. The incremental review since sha256:d058a279dc31603cdf4aad1be9f8846c1cfd9d527f4005d9f83a292bfbf4ed1e used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. The 39 changed entries reach all eight partitions through shared launch, scheduling, validation, tooling and documentation. No carry-forward.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Compared literal paths, managed command pairs, the tool installation baseline and both index-helper implementations. Checked the compatibility tests and cleanup ownership paths.
- Activation (primary) — Traced main, packageconfig, packageloader and extensionproc. Checked neutral process and launch fixtures.
- Resources (specialist:authorization/trust) — Followed model resolution, profile, MCP reconnection, child delegation, tool selection and private storage through agenthost and runtime.
- Routing (specialist:persistence/state) — Checked authorized selections and scoped replies, soft archive, canonical Git roots, test and production process environments and supervised checkout cleanup.
- Tasks (specialist:authorization/trust) — Traced both controllers through admission, budgets, interaction callbacks and process supervision, including stale decisions and Git contention.
- Ownership (specialist:persistence/state) — Traced local endpoint verification, drain notifications, input lifetime, terminal frame sizes, worktree validation, runtime save and acknowledgement.
- Recovery (primary) — Checked queue capacity, result splitting, delivery receipts, durable transitions, restart and the installed offline exercise.
- Documentation (primary) — Checked prior retirement and library decisions, confirmed checklist, formal review artifacts, dependency tests, host example and external operator materials.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration. The primary and specialists verified both prior maintenance items. routing_test.go uses a production admission snapshot and the package name checks share ValidatePackageName.

### Findings
- [F-001][P1] cmd/vulpine/service_runtime.go:111 — Stored login reused after logout. A stored OpenAI or Claude key is removed after launch. The next task runs with the startup copy. The new request can still spend the revoked credential. R-001. Traced new, reused, queued and local runs through agenthost/config.go and provider dispatch. Historical onboarding CON-002 requires local checking of the original login. Redirect policy, environment and inline credentials, running requests and history are controls.
- [F-002][P1] internal/mcpconfig/config.go:159 — Personal resources attributed to project. An operator uses a home-rooted repository or links project MCP or skill files to personal definitions. The service can load personal resources without a project grant. R-002. Checked both passes in mcpconfig, startup and reconnect, slash/service.go:42, discovery of linked skills and commands, distinct roots and the separate package scopes.
- [F-003][P1] internal/agenthost/tools.go:44 — Skill descendants outlive the service task. A permitted skill script spawns a redirected writer and exits, followed by cancellation or a transfer. The old process can still modify the new controller’s checkout. R-003. Traced inline and forked skills through slash/executor.go, hooks.go and shell.go to Release. Direct managed Bash, live pipe cancellation and ordinary CLI semantics are controls.
- [F-004][P1] internal/service/store.go:90 — Crash releases ownership while commands can survive. A Unix host exits abruptly during a foreground shell write and the service restarts. New work can overlap the old writer after pending tasks become interrupted. R-004. Checked Unix ownership anchor EOF, service lock lifetime and in-memory cleanup, local work without a pending entry, graceful stop and queued work without a process.
- [F-005][P2] internal/tools/bash.go:129 — Prohibited execution reaches approval. Explicit background Bash reaches the permission coordinator before the execution ceiling rejects it. A person can approve an impossible action or exhaust the wait budget unnecessarily. R-005. Checked managed, supervised and read-only ceilings, internal/tools/permission.go, both controllers, normal foreground approvals and absent tools.
- [F-006][P2] internal/service/coordinator.go:170 — Slow worktree operations block unrelated actions. An unrelated checkout hook lasts three seconds while an active task awaits an approval with a 1.6-second response window. The decision can expire and user cancellation can be delayed while effects continue. R-006. Checked synchronous service input dispatch, admission mutex, checkout creation and validation on takeover and release. The independent clock can cancel even while admission is blocked.
- [F-007][P2] cmd/vulpine/service.go:176 — A large durable result breaks every reconnect. The model streams an 8 MiB answer. The single JSON result exceeds the independent reader’s scanner limit before presentation splitting. Failure before receipt leaves the same undeliverable record for every restart. R-007. Checked incremental SSE, session history capacity, service serialization, adapter protocol.go:142 and presentation.go, durable replay and local terminal chunking.
- [F-008][P3] internal/service/protocol.go:43 — Explicit zero or null protocol version accepted. After a valid handshake an input or receipt supplies zero or null. The JSON decoder maps both to absence. Invalid input can schedule work or clear an outstanding delivery. R-008. Checked input, error and receipt frames against omitted versions, explicit v1, negative and v2, and mandatory handshake versions.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. Covered REQ-001–013, NFR-001–002, constraints, decisions, exclusions and all A1–F4 examples across T001–015. The approved offline boundary excludes tenant permission and rendering validation.

- O1-001 verified — review-context.sh terminates options before file paths.
- O1-002 verified — Both index helpers check exclusive acquisition and fallback.
- O1-003 verified — Both helpers retry transient reads and recheck ownership.
- O1-004 verified — projectIdentity checks the root, prefix and HEAD on creation and reuse.
- O1-005 verified — TakeoverWithProgress reports the locked queue count.
- O1-006 verified — The client reads withdrawal through draining and routes later controls separately.
- O1-007 verified — Local work uses shared queue capacity and timers.
- O1-008 verified — CheckServiceHandoff checks saved identity, history and compaction.
- O1-009 unresolved — An explicit zero or null still passes decoding.
- O1-010 unresolved — The independent active clock cancels while admission is blocked. User actions still share the blocked path.
- O1-011 verified — Receipt-driven pumpRecovery drains a backlog of 300 in windows of 16.
- O1-012 verified — The Git test helper excludes caller selectors.
- O1-013 verified — Service environment clearing precedes Git and tool launch.
- O1-014 unresolved — Source metadata and redirect policy survive composition. Revocation is still unchecked at execution.
- O1-015 verified — The resolved image-input policy reaches parent and child providers.
- O1-016 verified — Startup checks the endpoint and required login.
- O1-017 verified — Git commands bound output and waiting and supervise descendants.
- O1-018 verified — Default session views omit archives until restored.
- O1-019 verified — Durable control updates supersede stale ownership and retry on failure.
- O1-020 verified — Takeover, drain and release recheck checkout identity.
- O1-021 verified — sendResult chunks terminal history at UTF-8 boundaries and readResult reconstructs it.
- O1-022 unresolved — Direct Bash is supervised, but skill children and abrupt process loss still leave writers.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 3 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration and runtime with service, control, scope and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
Each finding requires re-establishing its affected behavior and regression coverage in the next round. No pending scenario decisions or unresolved evidence gaps.

[Previous review](#round-1) · [Treatment and verification](implementation.md#repair-2) · [Next review](#round-3)

<a id="round-3"></a>

## Round 3 · incremental · FAIL

Source round `df7101ba1e41b246ce5e8a955348a8e6`. [Implementation response](implementation.md#repair-3).

### Verdict
**FAIL** — 7 actionable defects remain across the selected change. P0 0, P1 3, P2 4, P3 0.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 173 entries (66 committed, 0 staged, 48 unstaged, 62 untracked), 171 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:10a089f7d01e379dac6418028fca998e5ec189964145500025ff106520774093. The incremental review since sha256:6de0cd52752bbb47cccb5307900c6f1e4c18ea6ba46f8044c86916dec4b159e0 used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. The 44 changed host entries and updated external adapter required fresh review of activation, resources, routing, tasks, ownership, recovery and documentation. Only the 64 independent tooling entries retain prior coverage. Their contents, callers, standards and baseline are unchanged.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Compared literal paths, managed command pairs, the tool installation baseline and both index-helper implementations. Checked the compatibility tests and cleanup ownership paths.
- Activation (primary) — Traced main, packageconfig, packageloader and extensionproc. Checked neutral process and launch fixtures.
- Resources (specialist:authorization/trust) — Traced original-login checks, source and destination policy, alias handling, personal grants, MCP reconnect, child delegation and private runtime storage.
- Routing (specialist:persistence/state) — Checked authorized selections and scoped replies, soft archive, canonical Git roots, test and production process environments and supervised checkout cleanup.
- Tasks (specialist:authorization/trust) — Checked ordinary admission order and responsiveness of urgent actions, deadlines, permission ceilings and descendant cleanup in service skills and shells.
- Ownership (specialist:persistence/state) — Traced local endpoint verification, drain notifications, input lifetime, terminal frame sizes, worktree validation, runtime save and acknowledgement.
- Recovery (primary) — Traced process loss, lock ownership, restart, delivery receipts, large result replay, parent pipe and platform splitting, using the independent adapter as a dependency.
- Documentation (primary) — Checked prior retirement and library decisions, confirmed checklist, formal review artifacts, dependency tests, host example and external operator materials.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration. The standalone service package was inspected on both real and offline transport paths. This result describes the selected requirements and code at review time.

### Findings
- [F-001][P1] internal/service/coordinator.go:249 — Paused input can survive until release. An unrelated checkout stalls ordinary dispatch. A message for a paused session sits in the admission queue until the local client returns control or withdraws. The message can run automatically despite E3 requiring rejection. R-001. Traced linked replies, explicit IDs and sole or selected sessions through routing.go. Current-state rechecks protect only the reverse transition. Actions use separate dispatch.
- [F-002][P1] internal/toolpolicy/shell.go:173 — Process-group-changing wrappers pass managed policy. An approved GNU timeout or gtimeout invocation runs a build under its own process group on Unix. Task cancellation or host loss can release the original group while the build keeps writing. R-002. Examined toolpolicy's existing synchronous classification, wrappers and absolute paths, supervised shell, embedded commands and both hook phases. Ordinary foreground commands, child ceilings and Windows jobs are controls.
- [F-003][P1] internal/agenthost/composition.go:169 — Remote cancellation can precede handler completion. Cancel an active package or MCP call. The local client stops waiting and the handler can still be cleaning up. The current service can release the session before those effects finish without consistently explaining the uncertainty. R-003. Traced coordinator.go:501, mcpintegration/host.go, packageloader/tools.go and extension/peer.go, client.go and serve.go. Includes local disconnect, timeout, parent and child calls. Normal completed calls and cancellation before dispatch are controls.
- [F-004][P2] internal/tools/permission.go:23 — Protected file accesses enter review. A model requests a file under a reserved personal credential path or a known alias outside the checkout. The operation is ultimately blocked, but a misleading approval can be issued or time out. R-004. Compared read, write and edit tools, parent and child, direct and aliased file targets and the ordinary reviewable external file case.
- [F-005][P2] cmd/vulpine/service.go:269 — Serial adapter acknowledgements delay time-critical input. The installed adapter waits as long as 1.8 seconds for the preceding checkout to be acknowledged before reading a decision with a shorter remaining deadline. An on-time response can expire and cancellation waits behind unrelated activity. R-005. Traced channel.go and protocol.go through connection.go:159 and fixture.go:67 in the external package. Direct host messages and the independent timer work. Socket and fixture readers must also remain responsive.
- [F-006][P2] internal/toolpolicy/shell.go:158 — An option argument hides a nested shell command. The managed shell encounters the option argument in bash -o pipefail before the command string. A disallowed explicit background form can reach human review and execution. R-006. Checked the managed plan of Bash and inline and forked skills, direct and simple nested background forms and ordinary nested development commands.
- [F-007][P2] internal/session/session.go:175 — A written service record can exceed its reader limit. An 11 MiB response or a 2 MiB ampersand-heavy answer expands past the 10 MiB scanner limit in message_log.go. Another append, history, handoff or restart can fail although presentation and receipts succeeded. R-007. Traced provider responses, runtime append and sequence initialization, service history and handoff. Checked normal records and independent transport chunking.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. Covered REQ-001–013, NFR-001–002, constraints, decisions, exclusions and all A1–F4 examples across T001–015. The approved offline boundary excludes tenant permission and rendering validation.

- O2-001 verified — New and resumed tasks check the selected login before invoking the provider. History remains local.
- O2-002 verified — Root and open-file identity checks separate project and granted personal content across reconnects.
- O2-003 unresolved — Shell supervision covers normal skill effects but separately grouped descendants can outlive the task.
- O2-004 unresolved — Owner death closes the ordinary group. A different process group can survive.
- O2-005 unresolved — Hard-denial classification works after detection but misses launchers and certain nested shell arguments.
- O2-006 unresolved — Host dispatch bypasses ordinary admissions but the installed reader still blocks.
- O2-007 verified — Large parent results reach the adapter and can be split and replayed. The separate history limit is a new finding.
- O2-008 verified — Both decoders distinguish omission from explicit invalid values and repeat fields.
- O1-009 verified — Omitted metadata and explicit v1 remain accepted after handshake. Both pipe directions reject invalid versions.
- O1-010 unresolved — Host clocks and actions bypass checkout locks. Channel cancellation can still wait at the adapter.
- O1-014 verified — Original credential sources and destination controls reach both providers, with per-task revocation checks.
- O1-022 unresolved — Same-group cleanup works. Separate process groups and in-flight worker cancellation need further verification.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 3 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration and runtime with service, control, scope and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
Each finding requires re-establishing its affected behavior and regression coverage in the next round. No pending scenario decisions or unresolved evidence gaps.

[Previous review](#round-2) · [Treatment and verification](implementation.md#repair-3) · [Next review](#round-4)

<a id="round-4"></a>

## Round 4 · incremental · FAIL

Source round `cdd835d7efcc21540ffb05536ccdb017`. [Implementation response](implementation.md#repair-4).

### Verdict
**FAIL** — 5 actionable defects remain across the selected change. P0 0, P1 0, P2 5, P3 0.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 184 entries (66 committed, 0 staged, 58 unstaged, 63 untracked), 182 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:a8accc16b87d58dadca6643d086db15fd3c508d1e0c0fc4b024774b697c875e8. The incremental review since sha256:10a089f7d01e379dac6418028fca998e5ec189964145500025ff106520774093 used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. The 30 changed entries and external adapter required new review of all seven product partitions. The 64 tooling-only entries have unchanged sources, context and standards and retain prior coverage.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Compared literal paths, managed command pairs, the tool installation baseline and both index-helper implementations. Checked the compatibility tests and cleanup ownership paths.
- Activation (primary) — Traced main, packageconfig, packageloader and extensionproc. Checked neutral process and launch fixtures.
- Resources (specialist:authorization/trust) — Traced original-login checks, source and destination policy, alias handling, personal grants, MCP reconnect, child delegation and private runtime storage.
- Routing (specialist:persistence/state) — Checked authorized selections and scoped replies, soft archive, canonical Git roots, test and production process environments and supervised checkout cleanup.
- Tasks (specialist:authorization/trust) — Checked arrival-time pause, ordering, urgent actions through the adapter, deadlines and unconditional denials. Traced local process lifetime, package cancellation, external MCP uncertainty and subsequent scheduling.
- Ownership (specialist:persistence/state) — Traced local endpoint verification, intake and withdrawal during drain, persisted history sizes, frame chunking, worktree validation, runtime save and return receipt.
- Recovery (primary) — Traced loss of ownership, restarts, service log readback, durable replies, replay, channel acknowledgements and worker shutdown with independent adapter evidence.
- Documentation (primary) — Checked prior retirement and library decisions, confirmed checklist, formal review artifacts, dependency tests, host example and external operator materials.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration. Test outcomes apply to the reviewed target and the independent adapter at inspection time.

### Findings
- [F-001][P2] cmd/vulpine/service.go:269 — Direct platform replies delay unrelated decisions. An identity, authorization or validation notice uses a slow IM reply without writing to the host. The adapter cannot read a valid approval or cancellation until that reply finishes. An on-time answer can expire. R-001. Traced external channel.go:171, protocol.go:141 and connection.go:188. Identity lookup, unbound chats, denied users, empty commands and unmatched replies all share the path. A submitted host message releases the reader earlier.
- [F-002][P2] internal/service/ownership.go:172 — A disconnect loses a local MCP warning. A terminal disconnects during a local MCP call and the call then returns with an uncertain outcome. The next local controller can continue or hand off without seeing the warning required by F2. R-002. Traced service_control.go cancellation, coordinator.go:455,520, ownership.go:172 and history readback. Remote results are durable and connected terminals can see completed warnings. A disconnected terminal cannot.
- [F-003][P2] internal/toolpolicy/shell.go:150 — Data arguments are classified as launchers. A foreground xargs invocation searches for the word timeout or an archive includes a file named script. The managed policy prohibits legitimate work instead of allowing ordinary permission assessment. R-003. Examined generic wrappers, actual timeout executables, direct grep, nice and find, nested commands and the shared skill policy. The parser tests every positional argument of some wrappers as a potential program.
- [F-004][P2] internal/service/coordinator.go:204 — Failed terminal card patches are lost on retry. During interrupted-task recovery the adapter successfully sends the result but fails to update an old decision or progress card. Redelivery can report success without repairing the stale card. The visible running or pending status may remain indefinitely. R-004. Traced external presentation.go:295–406 through durable receipt retry. A failed patch loses its identifier before the network result is known. Authority is revoked. Progress only, decision only, both and delivered result parts are distinct cases.
- [F-005][P2] internal/runtime/session_lifecycle.go:317 — Record comparison rejects a split UTF-8 preview. A tool preview ends in the middle of a multibyte character, for instance 2048 bytes of Chinese text from a large read. Local history and handoff can fail until the in-memory session is reloaded, although the stored JSON is intact. R-005. Traced toolresult/persist.go:178, session/message_log.go:116, runtime context caching and samePersistedValue. JSON encodes invalid bytes as replacement escapes and re-encodes decoded replacements differently. Ordinary valid strings and reloaded records agree.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. Covered REQ-001–013, NFR-001–002, constraints, decisions, exclusions and all A1–F4 examples across T001–015. The approved offline boundary excludes tenant permission and rendering validation.

- O3-001 verified — TestPauseAtDispatch covers slow Git work, linked and implicit routes, selection order, release and withdrawal. The route retains the original pause and rechecks current control.
- O3-002 verified — Recognized timeout and gtimeout launchers, standard wrappers and explicit job-control options enter the managed denial path before permission review. Foreground commands still work.
- O3-003 unresolved — Service worker cancellation and live external MCP return semantics are correct. A disconnected local terminal can lose the only warning.
- O3-004 verified — Read, write and edit match execution paths and test private file identities before approval. Ordinary external files remain reviewable.
- O3-005 unresolved — Host admissions and durable acknowledgements are asynchronous. A direct platform reply still blocks the reader.
- O3-006 verified — Shell parsing accounts for option arguments before a command string. The same policy applies to the service skill plan and child tools.
- O3-007 unresolved — Large encoded records are readable. Comparison with an in-memory tool preview can still reject a restored record.
- O2-003 verified — Supervised execution covers hooks and embedded commands in the service scenario and skill paths, including child calls. Process cleanup tests verify late writers.
- O2-004 verified — The Unix owner retains the lock through cleanup on parent loss. Windows ownership uses a job. Checked the crash test, group-changing launcher classification and ordinary commands.
- O2-005 unresolved — Direct and forwarded launchers are recognized, but foreground data arguments can be rejected before normal permission review.
- O2-006 verified — Admission preserves FIFO routing while host actions and receipts bypass blocked checkout work. Adapter tests verify the same ordering and responsiveness.
- O1-010 verified — Cancellation travels independently from queued work. Host dispatch and adapter intake no longer wait for unrelated Git or takeover completion before applying a valid cancellation.
- O1-022 verified — Local process and worker completion precede further work. The explicitly confirmed remote MCP boundary is local return plus warning. Non-service callers retain the original immediate cancellation and shell semantics.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 3 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration and runtime with service, control, scope and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
Each finding requires re-establishing its affected behavior and regression coverage in the next round. No pending scenario decisions or unresolved evidence gaps.

[Previous review](#round-3) · [Treatment and verification](implementation.md#repair-4) · [Next review](#round-5)

<a id="round-5"></a>

## Round 5 · incremental · FAIL

Source round `37af4959021bff74f256adc0c56b08e3`. [Implementation response](implementation.md#repair-5).

### Verdict
**FAIL** — 4 actionable defects remain across the selected change. P0 0, P1 0, P2 3, P3 1.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 186 entries (66 committed, 0 staged, 59 unstaged, 64 untracked), 184 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:83a0bef201fe3b4227247106204ed91711706566017e1f5268cd9aa93440103b. The incremental review since sha256:a8accc16b87d58dadca6643d086db15fd3c508d1e0c0fc4b024774b697c875e8 used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. The twelve changed host entries and external adapter required a fresh examination of seven product partitions. Prior coverage of 64 independent tooling-only entries remains applicable because their contents, standards, callers and baseline have not changed.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Compared literal paths, managed command pairs, the tool installation baseline and both index-helper implementations. Checked the compatibility tests and cleanup ownership paths.
- Activation (primary) — Traced main, packageconfig, packageloader and extensionproc. Checked neutral process and launch fixtures.
- Resources (specialist:authorization/trust) — Traced original-login checks, source and destination policy, alias handling, personal grants, MCP reconnect, child delegation and private runtime storage.
- Routing (specialist:persistence/state) — Checked authorized selections and scoped replies, soft archive, canonical Git roots, test and production process environments and supervised checkout cleanup.
- Tasks (specialist:authorization/trust) — Traced intake order, urgent callbacks during slow Git or direct channel replies, deadlines and tool restrictions including foreground operands. Checked process supervision and cancellation of package and external MCP calls.
- Ownership (specialist:persistence/state) — Traced endpoint checks, withdrawal, loss of a local result, restored history and uncertainty notices, frame chunking, saved JSON comparison, checkout checks and consent.
- Recovery (primary) — Checked service crashes, deduplication, interrupted work, terminal card updates and result retries including partial delivery, record persistence and adapter reload.
- Documentation (primary) — Checked prior retirement and library decisions, confirmed checklist, formal review artifacts, dependency tests, host example and external operator materials.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P2] internal/service/routing.go:94 — Revoked private project selection survives a reselection request. The selected project is no longer allowed. The sender receives a picker, does not select a replacement, and access is later restored. A fresh private task can run in the previously selected project after restart without the required new choice. R-001. The route clears only the incoming field. Checked persisted preferences, renewed and continuous revocation, first use with one project, explicit replacement and one-turn references.
- [F-002][P2] internal/service/coordinator.go:169 — A pending result can lose its delivery receipts. A terminal card update or later part has failed for more than 24 hours. Another successful result removes the older part records before the pending retry. The independent adapter submits already delivered text again to the send boundary. The task itself is not repeated. R-002. Host retries use one result ID. External presentation.go:261,298,399–425 evicts all old records. Examined pending updates, partial multipart results, restart, short retries and completed results. Live platform deduplication is outside this offline observation.
- [F-003][P2] cmd/vulpine/service_control_client.go:255 — The terminal consumes consent after a failed prompt write. After a successful history display the output stream fails while a pipe already contains an answer or confirmation. The local client can return a session or approve work without displaying the required context. R-003. Traced the destination and privacy warning on both exit and handoff, selection lists, tool details, question choices and showEvent at lines 365–378. History and warning writes propagate errors.
- [F-004][P3] internal/toolpolicy/shell.go:150 — Shell conditionals can be rejected as dynamic programs. A service command or hook tests for go.mod with the literal bracket builtin before running its foreground build. The managed check refuses an ordinary development operation before its permission assessment. R-004. An isolated opening bracket matches the glob heuristic. A standalone double-bracket test lacks a call expression. Traced equivalent test commands, quoted literals, managed skill hooks and nested shells, and separate child restrictions.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. Covered REQ-001–013, NFR-001–002, constraints, decisions, exclusions and all A1–F4 examples across T001–015. The approved offline boundary excludes tenant permission and rendering validation.

- O4-001 verified — Routing completes before direct notice delivery while platform replies retain their real result. TestLocalNoticeIntake covers identity, unbound, unauthorized, invalid command and unmatched reply paths.
- O4-002 verified — The terminal session persists only a local uncertainty bit. TestLocalMCPWarningRecovery and TestControlFailedWarningDisplay check restart, lost output, repeated disconnect and connected controls before continuation or return.
- O4-003 unresolved — Wrapper data and executable options are distinguished. Common shell conditional forms are still falsely denied.
- O4-004 unresolved — Short card retries succeed. Pending part records can expire during a longer outage.
- O4-005 verified — Typed JSON round trip on a replacement escape preserves equality for a split preview. Real file reads, persisted edits, compact state and large integers are checked.
- O3-003 verified — Local worker responses and cleanup gate reuse. External MCP outcomes carry warnings on cancellation or timeout, including during local reconnection. The successful and pre-dispatch controls do not falsely report uncertainty.
- O3-005 verified — The adapter releases input after routing or a host write and holds only the corresponding receipt until delivery completes. Delayed intake and independent actions are exercised on both builds.
- O3-007 verified — Service history reads escaped large records and comparison tolerates JSON-visible UTF-8 replacement while preserving real corruption detection. Ordinary session limits remain unchanged.
- O2-005 unresolved — The policy rejects forbidden commands before approval. It also misidentifies the bracket test builtin.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 3 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration and runtime with service, control, scope and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
Each finding requires re-establishing its affected behavior and regression coverage in the next round. No pending scenario decisions or unresolved evidence gaps.

[Previous review](#round-4) · [Treatment and verification](implementation.md#repair-5) · [Next review](#round-6)

<a id="round-6"></a>

## Round 6 · incremental · FAIL

Source round `7f7f4ed4d01a1b523d42e046f0aae3d9`. [Implementation response](implementation.md#repair-6).

### Verdict
**FAIL** — 1 actionable defects remain across the selected change. P0 0, P1 0, P2 1, P3 0.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 186 entries (66 committed, 0 staged, 59 unstaged, 64 untracked), 184 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:91a768731a000faee60d8a564ce709f386d345f1c42d6681d64dd76e0505aa42. The incremental review since sha256:83a0bef201fe3b4227247106204ed91711706566017e1f5268cd9aa93440103b used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. Six host entries changed directly in resources, routing, execution, ownership and recovery. The independent adapter also changed. Activation, documentation and integration were examined again along with those direct changes. Only 64 independent tooling entries retain coverage from the unchanged baseline.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Compared literal paths, managed command pairs, the tool installation baseline and both index-helper implementations. Checked the compatibility tests and cleanup ownership paths.
- Activation (primary) — Traced main, packageconfig, packageloader and extensionproc. Checked neutral process and launch fixtures.
- Resources (specialist:authorization/trust) — Traced original-login checks, source and destination policy, alias handling, personal grants, MCP reconnect, child delegation and private runtime storage.
- Routing (specialist:persistence/state) — Checked group authorization, private preference revocation and restoration, one-turn references, archive, worktree identity, Git environment and checkout cleanup.
- Tasks (specialist:authorization/trust) — Traced ordinary order and urgent actions, deadlines, foreground command operands and conditionals, permission ceilings, process supervision and cancellation of local workers and external MCP.
- Ownership (specialist:persistence/state) — Checked local endpoint identity, lease and drain, failed output and consent, disconnect, restored warning, history chunking, JSON comparison, worktree and acknowledgement.
- Recovery (primary) — Checked abnormal exit, application recovery, deduplication, card updates and result retries including long pending deliveries, per-part receipts, restart and retirement.
- Documentation (primary) — Checked prior retirement and library decisions, confirmed checklist, formal review artifacts, dependency tests, host example and external operator materials.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P2] internal/service/routing.go:79 — Private denials can hide revoked access from the host. Select A, remove all permissions and send a private task. Restore A and B after the denial and restart the service. An unqualified task can execute in A without the new selection required by B4. R-001. Inspected channel.go:175–182,216–218,230–232,250–258 in the independent package. Local refusal of an empty authorization, revoked project argument or linked task bypasses the host. A task with another authorized project does reach the host. Direct nil-grant tests skip the adapter.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. Covered REQ-001–013, NFR-001–002, constraints, decisions, exclusions and all A1–F4 examples across T001–015. The approved offline boundary excludes tenant permission and rendering validation.

- O5-001 unresolved — The host clears obsolete preferences after receiving an updated list. Adapter-local private denials suppress this information entirely.
- O5-002 verified — PendingParts exempts sent segments from aging until all sends and patches succeed. TestPendingResultRetention simulates a longer outage, an unrelated result, reload, repeated delivery and eventual cleanup.
- O5-003 verified — All terminal choices and prompts go through checked writes. TestControlFailedPromptDisplay and TestControlShortProgressDisplay cover prefilled answers and interrupted output.
- O5-004 verified — Managed parsing recognizes the literal bracket builtin and traverses double-bracket conditions. Tests preserve rejection of prohibited branches, substitutions, dynamic programs and child restrictions.
- O4-003 verified — Shell tests, foreground wrapper operands and explicit executable options now have separate cases. Search terms and archive members keep ordinary review.
- O4-004 verified — Immediate revocation of buttons, independent patch updates and retained receipts cover partial delivery, storage failures, prolonged outage and recovery.
- O2-005 verified — Permission assessment invokes the managed lifetime classifier before authorization. The paired tests exercise allowed conditions and wrapped foreground commands as well as prohibited launchers.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 3 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration and runtime with service, control, scope and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
Each finding requires re-establishing its affected behavior and regression coverage in the next round. No pending scenario decisions or unresolved evidence gaps.

[Previous review](#round-5) · [Treatment and verification](implementation.md#repair-6) · [Next review](#round-7)

<a id="round-7"></a>

## Round 7 · incremental · FAIL

Source round `409b788980bb32a95af516ba4d89489f`. [Implementation response](implementation.md#repair-7).

### Verdict
**FAIL** — 2 actionable defects remain across the selected change. P0 0, P1 0, P2 1, P3 1.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 187 entries (66 committed, 0 staged, 59 unstaged, 65 untracked), 185 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:ae967850f159acc74d84b2a42f7d1c59b372f72c6f334ddbf5a5e15fd76bbbcc. The incremental review since sha256:91a768731a000faee60d8a564ce709f386d345f1c42d6681d64dd76e0505aa42 used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. Seven host entries and the independent adapter changed. All seven product partitions were examined again including lifecycle, protocol and documentation. Coverage of the 64 independent tooling-only entries is retained from the unchanged code, callers, standards and baseline.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Compared literal paths, managed command pairs, the tool installation baseline and both index-helper implementations. Checked the compatibility tests and cleanup ownership paths.
- Activation (primary) — Traced main, packageconfig, packageloader and extensionproc. Checked neutral process and launch fixtures.
- Resources (specialist:authorization/trust) — Traced original-login checks, source and destination policy, alias handling, personal grants, MCP reconnect, child delegation and private runtime storage.
- Routing (specialist:persistence/state) — Checked access updates after locally refused input, reauthorization, saved preferences, group scope, linked tasks, archive, Git identity and cleanup.
- Tasks (specialist:authorization/trust) — Traced ordinary order and urgent actions, deadlines, foreground command operands and conditionals, permission ceilings, process supervision and cancellation of local workers and external MCP.
- Ownership (specialist:persistence/state) — Checked local endpoint identity, lease and drain, failed output and consent, disconnect, restored warning, history chunking, JSON comparison, worktree and acknowledgement.
- Recovery (primary) — Checked abnormal exit, application recovery, deduplication, card updates and result retries including long pending deliveries, per-part receipts, restart and retirement.
- Documentation (primary) — Checked prior retirement and library decisions, confirmed checklist, formal review artifacts, dependency tests, host example and external operator materials.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P3] internal/service/routing.go:151 — Ordinary text can open the archive picker. A user without a default sends archived when multiple sessions are active, or tries to create a session whose existing name is archived. The selector hides the active choices and may have no usable options. R-001. Checked raw task text, duplicate names, ordinary /session, explicit archive view and the independent renderer in presentation.go:155–175. The host tests the text alone.
- [F-002][P2] internal/service/routing.go:209 — Failed first delivery loses the topic association. A first queued update for a topic fails at the adapter and the next status or result succeeds. A colleague with another selection follows up using only the topic ID. The colleague's default can receive the task instead of the conversation being continued. R-002. External presentation.go:233–249,258–260,421–453 discards pending context even on failure. Traced channel.go:273–282, host coordinator.go:345–352, topic-only events, restart, known parent IDs, an existing mapping and successful first delivery.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. Covered REQ-001–013, NFR-001–002, constraints, decisions, exclusions and all A1–F4 examples across T001–015. The approved offline boundary excludes tenant permission and rendering validation.

- O6-001 verified — A private refusal carries only access metadata, never the refused command. Access updates and selection are ordered and acknowledgements follow persistence. TestPrivateRefusalAccess, TestAccessUpdateOrder and the installed offline restart exercise cover both repositories.
- O5-001 verified — The host distinguishes a cleared preference from first use and applies updated grants to normal input, private actions, duplicates and adapter refusals. Reopening the service after access is restored requires a new selection and resend.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 3 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration and runtime with service, control, scope and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
Each finding requires re-establishing its affected behavior and regression coverage in the next round. No pending scenario decisions or unresolved evidence gaps.

[Previous review](#round-6) · [Treatment and verification](implementation.md#repair-7) · [Next review](#round-8)

<a id="round-8"></a>

## Round 8 · incremental · FAIL

Source round `3453a7f6bdd3579faa4d3e7f1171628d`. [Implementation response](implementation.md#repair-8).

### Verdict
**FAIL** — 5 actionable defects remain across the selected change. P0 0, P1 0, P2 3, P3 2.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 187 entries (66 committed, 0 staged, 59 unstaged, 65 untracked), 185 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:ed74498cd051f94be8118bd89f36d634e5fc05c4e81ad70a7fb37112af88d421. The incremental review since sha256:ae967850f159acc74d84b2a42f7d1c59b372f72c6f334ddbf5a5e15fd76bbbcc used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. The routing implementation and its test changed, along with the independent adapter. All seven product partitions including caller, documentation and activation checks were reviewed afresh. Only 64 independent tooling entries retain coverage against the same content, callers and standards.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Compared literal paths, managed command pairs, the tool installation baseline and both index-helper implementations. Checked the compatibility tests and cleanup ownership paths.
- Activation (primary) — Traced main, packageconfig, packageloader and extensionproc. Checked neutral process and launch fixtures.
- Resources (specialist:authorization/trust) — Traced original-login checks, source and destination policy, alias handling, personal grants, MCP reconnect, child delegation and private runtime storage.
- Routing (specialist:persistence/state) — Checked private preference loss and restoration, group scope, ordinary and archive selectors, topic binding before platform delivery, Git root identity, worktree creation and recovery.
- Tasks (specialist:authorization/trust) — Traced ordinary order and urgent actions, deadlines, foreground command operands and conditionals, permission ceilings, process supervision and cancellation of local workers and external MCP.
- Ownership (specialist:persistence/state) — Checked local endpoint identity, lease and drain, failed output and consent, disconnect, restored warning, history chunking, JSON comparison, worktree and acknowledgement.
- Recovery (primary) — Checked abnormal exit, application recovery, deduplication, card updates and result retries including long pending deliveries, per-part receipts, restart and retirement.
- Documentation (primary) — Checked prior retirement and library decisions, confirmed checklist, formal review artifacts, dependency tests, host example and external operator materials.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P2] internal/service/routing.go:209 — A pending topic can fall through to another personal selection. An acknowledged group topic for A has its output queued behind another IM send. A second user with default B follows by thread ID alone before the adapter binds A. Work intended for A executes in B. R-001. External channel.go:294-303 ignores durable pending identifiers until presentation.go:442 processes the event. A pending interruption on restart has the same gap. Parent or root IDs already refuse unresolved links, and delivery failure after binding retains A.
- [F-002][P3] internal/service/routing.go:105 — A private session selector can switch its project. After opening the session list for A, choose project B and use the original archive-view action. The adapter checks A but omits the origin from its private callback and the router substitutes B. The outstanding card displays B's sessions instead of retaining its attribution or expiring. R-002. External presentation.go:173-175,343-351 and channel.go:316-332 retain the card on either kind of project switch. Actions specifying A session IDs fall back to B's picker. Fixed groups and linked tasks keep their attribution.
- [F-003][P2] cmd/vulpine/service_runtime.go:203 — Multi-select questions silently become single choices. The interactive tool offers multiSelect and option descriptions but the service copies only labels. The first button consumes the entire answer. A task can resume with an incomplete choice before the user knows that multiple options are allowed. R-003. internal/tools/ask_user_question.go:162-164 declares the mode. External presentation.go:138-144 and channel.go:323-343 submit once. Local takeover also maps one number. Plain single choices and free text still work.
- [F-004][P2] internal/extensionproc/service.go:47 — The documented Windows build has no launchable command. Both adapter builds output extensionless bot with a matching manifest. Windows Go command resolution searches for suffixed executable names. Installation can pass while explicit service start fails on Windows. R-004. The adapter Makefile:4-10 and README.md:15 use the extensionless target. internal/packageconfig/resources.go:113-124 checks exactly that file. Go os/exec findExecutable skips the unsuffixed file under default PATHEXT for both Windows release architectures. Unix resolves it directly. Static Windows check only.
- [F-005][P3] cmd/vulpine/service.go:50 — Duration validation breaks 32-bit builds. The maximum duration in seconds is converted to an int constant larger than a 32-bit int. All CLI commands fail to build from source on 32-bit systems. R-005. GOOS=linux GOARCH=386 CGO_ENABLED=0 go build ./cmd/vulpine succeeds on the original checkout and fails on the selected checkout with constant 9223372036 overflows int. All three timeout fields share this check. Native arm64 succeeds.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. Covered REQ-001–013, NFR-001–002, constraints, decisions, exclusions and all A1–F4 examples across T001–015. The approved offline boundary excludes tenant permission and rendering validation.

- O7-001 verified — TestSessionPickerArchiveView checks task text, duplicate session names, normal selection and an explicit archive request. Only the last filters the active list.
- O7-002 verified — The adapter saves only topic identifiers before submitting work, binds the session before platform delivery and uses stored references on recovery. TestTopicOnFailedFirstDelivery covers an initial failure, restart before or after it, colleague follow-ups and cross-chat isolation.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration and runtime with service, control, scope and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.
- Additional offline Linux/386 CLI build to /dev/null failed on the selected checkout at service.go:50 and succeeded on the original checkout. Windows lookup reviewed against the local Go runtime sources without a Windows execution host.

### Coverage Gaps
Each finding requires re-establishing its affected behavior and regression coverage in the next round. No pending scenario decisions or unresolved evidence gaps.

[Previous review](#round-7) · [Treatment and verification](implementation.md#repair-8) · [Next review](#round-9)

<a id="round-9"></a>

## Round 9 · incremental · FAIL

Source round `bad16ddf00ac569d4278872c2dfcf2a8`. [Implementation response](implementation.md#repair-9).

### Verdict
**FAIL** — 3 actionable defects remain across the selected change. P0 0, P1 0, P2 2, P3 1.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 187 entries (66 committed, 0 staged, 59 unstaged, 65 untracked), 185 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:4a8f15d6c22587b0a11f78c3fc4b1c42a580e56820cac6bcb361a5c149629aba. The incremental review since sha256:ed74498cd051f94be8118bd89f36d634e5fc05c4e81ad70a7fb37112af88d421 used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. Seven changed host entries and the independent adapter required fresh inspection of the seven product partitions. Only the 64 isolated tooling entries retain coverage against the same callers, contents and standards.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Compared literal paths, managed command pairs, the tool installation baseline and both index-helper implementations. Checked the compatibility tests and cleanup ownership paths.
- Activation (primary) — Traced main, packageconfig, packageloader and extensionproc. Checked CLI duration widths, launch fixtures, target-specific executable names and manifest production.
- Resources (specialist:authorization/trust) — Traced original-login checks, source and destination policy, alias handling, personal grants, MCP reconnect, child delegation and private runtime storage.
- Routing (specialist:persistence/state) — Checked authorization changes, private selector expiration, archive actions, pending and resolved topic inputs, worktree creation and recovery.
- Tasks (specialist:authorization/trust) — Traced FIFO and urgent actions, deadlines, single and multiple question choices, permission ceilings, foreground commands, process supervision and external MCP cancellation.
- Ownership (specialist:persistence/state) — Checked local endpoint identity, lease and drain, failed output and consent, disconnect, restored warning, history chunking, JSON comparison, worktree and acknowledgement.
- Recovery (primary) — Checked abnormal exit, application recovery, deduplication, card updates and result retries including long pending deliveries, per-part receipts, restart and retirement.
- Documentation (primary) — Checked prior retirement and library decisions, confirmed checklist, formal review artifacts, dependency tests, host example and external operator materials.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P2] internal/service/coordinator.go:233 — An acknowledged duplicate can leave a topic permanently blocked. A session picker resolves without a link. Redelivery restores the source but the host only sends an acknowledgement. The adapter waits for a decision that will never arrive. Fresh tasks in the topic are refused indefinitely, even after selection or restart. R-001. External channel.go:274-312 and presentation.go:234-256 rely on a later decision. Project pickers and unresolved tasks share the duplicate path. A crash after a new or select command commits but before its response is read also loses the association. Bound duplicates, independent topics and accepted task recovery remain valid.
- [F-002][P2] cmd/vulpine/service_runtime.go:127 — Service user runs drop the persisted model effort. A protocol has a saved non-auto preference. Service dispatch bypasses ordinary effort resolution and passes only the turn budget. The provider receives the automatic setting for local and remote runs despite the selected profile. R-002. main.go:70-75,122-124 and internal/agenthost/config.go:152 show the divergence. OpenAI, Claude and Responses and their inherited user-run settings are affected. Unconfigured, auto and auxiliary requests should still omit an explicit value.
- [F-003][P3] cmd/vulpine/service_control.go:219 — A failed history write can corrupt the final control frame. The targeted host race check failed in TestControlLargeHistoryAndResult with invalid JSON. A partial write followed by an error makes sendResult return. The server sends a second JSON document on the incomplete line. The terminal receives malformed output instead of a clean end to the interrupted transfer. R-003. send:115-120 resets the deadline on each write. serveControl:339 returns the error and startServiceControl:219 appends the error document. Long escaped text, event writes and history use the same connection. An undisturbed retry passed. The broken-stream branch remains reachable even with a successful retry.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. Covered REQ-001–013, NFR-001–002, constraints, decisions, exclusions and all A1–F4 examples across T001–015. The approved offline boundary excludes tenant permission and rendering validation.

- O8-001 unresolved — TestPendingTopicFollowup covers pending intake, restored state, original redelivery, independent topics and a second sender. TestBufferedTopicRoute proves the resolved session is used even while IM output is queued. The first failed-send and recovery cases still pass. An acknowledged duplicate with no further event or a command interrupted after admission still has no way to resolve the stored source. This obligation remains open.
- O8-002 verified — Both project switch paths use the same host selection. TestPrivateSelectorProject checks the four originating callbacks. TestPrivateSelectorAfterSwitch verifies that each stale action expires without changing the current project and that the new selector still works.
- O8-003 verified — The shared serviceQuestions path shows descriptions, leaves single-choice labels intact and requests a complete multi-select response in one field. The channel form and control terminal submit it as text. TestServiceQuestionChoices checks the original prompt key and full response.
- O8-004 verified — The Windows production, fixture and offline builder outputs were checked for bot.exe, a matching command and correct PE machine for amd64 and arm64. Native macOS retained bot and the original manifest. The operator guide covers both Make and native PowerShell builds. No Windows execution host was used.
- O8-005 verified — The CLI now widens the operand before comparison and rejects negative values and values above the int64 duration bound. The Linux/386 cross-build and native suite pass.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration and runtime with service, control, scope and deadline test filters exited 1 on the first run at TestControlLargeHistoryAndResult with a JSON decode failure. The exact same 15 commands were repeated without edits and passed, including this command. See F-003.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.
- Supplemental CLI cross-builds succeeded for Linux/386 and Windows amd64 and arm64 with CGO disabled.

### Coverage Gaps
Each finding requires re-establishing its affected behavior and regression coverage in the next round. No pending scenario decisions or unresolved evidence gaps.

[Previous review](#round-8) · [Treatment and verification](implementation.md#repair-9) · [Next review](#round-10)

<a id="round-10"></a>

## Round 10 · incremental · FAIL

Source round `e841b600784e8bc884def0dab610b27c`. [Implementation response](implementation.md#repair-10).

### Verdict
**FAIL** — 3 actionable defects remain across the selected change. P0 0, P1 0, P2 3, P3 0.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 187 entries (66 committed, 0 staged, 59 unstaged, 65 untracked), 185 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:56f36a2e36c4764a5db693f98d44d9783e82157b8a8f6f3f796095f337fedc2e. The incremental review since sha256:4a8f15d6c22587b0a11f78c3fc4b1c42a580e56820cac6bcb361a5c149629aba used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. The 12 changed host entries, independent adapter changes and their callers required fresh inspection of all seven product partitions. Only 64 isolated tooling entries retain coverage with identical evidence and standards.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Compared literal paths, managed command pairs, the tool installation baseline and both index-helper implementations. Checked the compatibility tests and cleanup ownership paths.
- Activation (primary) — Traced main, packageconfig, packageloader and extensionproc. Checked CLI duration widths, launch fixtures, target-specific executable names and manifest production.
- Resources (specialist:authorization/trust) — Traced selected protocol effort, provider defaults, original-login checks, destination policy, personal grants, MCP reconnect, child delegation and private runtime data.
- Routing (specialist:persistence/state) — Checked authorization changes, private selector expiration, archive actions, pending and resolved topic inputs, worktree creation and recovery.
- Tasks (specialist:authorization/trust) — Traced FIFO and urgent actions, deadlines, single and multiple question choices, permission ceilings, foreground commands, process supervision and external MCP cancellation.
- Ownership (specialist:persistence/state) — Checked IPC identity, control transitions, partial writes, lost warning, disconnect, large history, worktree and acknowledgement.
- Recovery (primary) — Checked admission before acknowledgement, recovery lookups, interrupted tasks, deduplicated outcomes, result and card retries and retention.
- Documentation (primary) — Checked prior retirement and library decisions, confirmed checklist, formal review artifacts, dependency tests, host example and external operator materials.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P2] internal/service/routing.go:207 — A pending direct reply can use a weaker link. A command creates payment in a topic already linked to login. A colleague replies directly to the command before its route is known. The adapter supplies login through an older root or topic association. The reply can execute in the wrong worktree even after the host processes the command first. R-001. External live.go:125 and protocol.go:183-188 retain simultaneous references while allowing ordered intake. channel.go:295-313 uses the first available link before checking pending references. A pending root has the same problem with a known topic. A resolved direct parent wins, and plain topic messages retain the original binding.
- [F-002][P2] internal/service/coordinator.go:359 — Sources outside a topic lose a committed command association. A new or select command outside a topic commits before its notification fails or the adapter exits. Only topic sources requested durable tracking. A reply to the original command can lose its target permanently or use an older root. R-002. External channel.go:274-280 opts in only with a Thread. presentation.go:264-275,319-327 requires successful delivery for ordinary links. Both private and group commands are affected. Tracked commands recover and successful ordinary deliveries link normally.
- [F-003][P2] internal/service/coordinator.go:281 — Recovery order can decide a new topic's worktree. Two session commands enter a new topic before either confirmation is saved locally. Each committed host route survives. Recovery requests iterate over the adapter's unordered sources. The second selection can permanently capture the topic despite the normal first binding. R-003. External protocol.go:293-305 and presentation.go:252-254 choose the first returned association. Two distinct selections or creations can compete. A single source, identical targets, direct links and pre-existing topic associations do not have this ambiguity.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. Covered REQ-001–013, NFR-001–002, constraints, decisions, exclusions and all A1–F4 examples across T001–015. The approved offline boundary excludes tenant permission and rendering validation.

- O9-001 unresolved — TestServiceRouteRecovery checks a duplicate picker, a missing session, session creation, selection, cross-chat lookup and restart. TestTopicDuplicateAck and the installed adapter exercise cover the pending-source recovery, no replay and the next authorized task. The non-thread command and reordered recovery variants remain open.
- O9-002 verified — The service preflight uses the same per-protocol preference and validation as the CLI. TestServiceRunnerRoutesCurrentController observes the provider across both controllers and a restart. TestServiceRejectsInvalidEffort verifies validation and redaction. The user-run option retains normal auxiliary defaults.
- O9-003 verified — TestControlInterruptedWrite forces partial writes with and without an error. The stream is closed without appending a second frame and the controller detaches without handoff. TestControlLargeHistoryAndResult retains its escaped and multi-frame assertions.
- O8-001 unresolved — Persistent source tracking plus an acknowledgement on duplicate delivery and a read-only startup lookup cover the gap without discarding the earlier pending guard. The original redelivery, separate threads, buffered output, first send failure and restart tests remain green. These tests concern a single pending source. A pending direct parent can still lose priority to an older known link.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration and runtime with service, control, scope and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
Each finding requires re-establishing its affected behavior and regression coverage in the next round. No pending scenario decisions or unresolved evidence gaps.

[Previous review](#round-9) · [Treatment and verification](implementation.md#repair-10) · [Next review](#round-11)

<a id="round-11"></a>

## Round 11 · incremental · FAIL

Source round `29309d446193b7d907fcba7d57fff0f9`. [Implementation response](implementation.md#repair-11).

### Verdict
**FAIL** — 1 actionable defects remain across the selected change. P0 0, P1 0, P2 1, P3 0.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 187 entries (66 committed, 0 staged, 59 unstaged, 65 untracked), 185 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:56f36a2e36c4764a5db693f98d44d9783e82157b8a8f6f3f796095f337fedc2e. The incremental review since sha256:56f36a2e36c4764a5db693f98d44d9783e82157b8a8f6f3f796095f337fedc2e used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. Host contents are unchanged. The independent adapter has a new evidence digest. Fresh coverage includes all seven product partitions and the dependency's callers. The 64 isolated tooling entries retain coverage against unchanged content and standards.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Compared literal paths, managed command pairs, the tool installation baseline and both index-helper implementations. Checked the compatibility tests and cleanup ownership paths.
- Activation (primary) — Traced main, packageconfig, packageloader and extensionproc. Checked CLI duration widths, launch fixtures, target-specific executable names and manifest production.
- Resources (specialist:authorization/trust) — Traced selected protocol effort, provider defaults, original-login checks, destination policy, personal grants, MCP reconnect, child delegation and private runtime data.
- Routing (specialist:persistence/state) — Checked authorization changes, private selector expiration, reference priority, ordinary and threaded sources, worktree creation and recovery.
- Tasks (specialist:authorization/trust) — Traced FIFO and urgent actions, deadlines, single and multiple question choices, permission ceilings, foreground commands, process supervision and external MCP cancellation.
- Ownership (specialist:persistence/state) — Checked IPC identity, control transitions, partial writes, lost warning, disconnect, large history, worktree and acknowledgement.
- Recovery (primary) — Checked admission, duplicate decisions, reordered source recovery, interrupted tasks, result and card retries and retention.
- Documentation (primary) — Checked prior retirement and library decisions, confirmed checklist, formal review artifacts, dependency tests, host example and external operator materials.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P2] internal/service/coordinator.go:281 — A failed first source write can block a topic or lose redelivery recovery. External channel.go:299-300 leaves a newly inserted source in the map when saving fails. The host never received that input. Redelivery hits the in-memory shortcut and skips the required durable write. An unrelated later command can be stuck behind the unsent source. A retried command can commit at the host without a recoverable source ID at the adapter. R-001. channel.go:276-279,290-291,312-324, presentation.go:270-289 and protocol.go:293-305 were traced through same and different IDs, ordinary and threaded commands, private and group input. Successful initial writes, interrupted binding after that point and normal duplicate handling retain the source.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. Covered REQ-001–013, NFR-001–002, constraints, decisions, exclusions and all A1–F4 examples across T001–015. The approved offline boundary excludes tenant permission and rendering validation.

- O10-001 verified — TestSourcePrecedence checks an unresolved parent ahead of a known root and an unresolved root ahead of a bound topic. Once resolved, the specific reference wins without changing the topic.
- O10-002 unresolved — The adapter opts ordinary messages into durable source tracking. TestSourcePrecedence covers ordinary private and group references before and after a failed notice and restart with no synthetic thread. The installation test restores a non-threaded creation response and replies to it after redelivery. Recovery from a failed initial source write remains open under F-001.
- O10-003 verified — TestTopicSourceOrder replays confirmations in reverse across restarts, including a repeated first delivery and a sessionless first outcome. The earliest eligible input wins. The later direct reference works immediately.
- O9-001 unresolved — TestServiceRouteRecovery, TestTopicDuplicateAck and offline_test.py verify a sessionless selector, acknowledged duplicates, lost topic and ordinary command responses, access boundaries and resumption without replay. The adapter preserves pending order independently of host response order. Recovery from a failed initial source write remains open under F-001.
- O8-001 unresolved — TestPendingTopicFollowup and TestBufferedTopicRoute still protect unresolved topics and honor buffered decisions. TestSourcePrecedence and TestTopicSourceOrder extend these checks to mixed references and simultaneous inputs. Recovery from a failed initial source write remains open under F-001.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration and runtime with service, control, scope and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
Each finding requires re-establishing its affected behavior and regression coverage in the next round. No pending scenario decisions or unresolved evidence gaps.

[Previous review](#round-10) · [Treatment and verification](implementation.md#repair-11) · [Next review](#round-12)

<a id="round-12"></a>

## Round 12 · incremental · FAIL

Source round `20ae45bfdb767e87866d27c790b4056a`. [Implementation response](implementation.md#repair-12).

### Verdict
**FAIL** — 2 actionable defects remain across the selected change. P0 0, P1 0, P2 1, P3 1.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 187 entries (66 committed, 0 staged, 59 unstaged, 65 untracked), 185 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:56f36a2e36c4764a5db693f98d44d9783e82157b8a8f6f3f796095f337fedc2e. The incremental review since sha256:56f36a2e36c4764a5db693f98d44d9783e82157b8a8f6f3f796095f337fedc2e used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. The selected host contents are unchanged. Source persistence in the independent adapter changed, including tests. All seven product partitions and their dependencies were reviewed anew. Coverage was retained only for the same 64 independent tooling entries.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Compared literal paths, managed command pairs, the tool installation baseline and both index-helper implementations. Checked the compatibility tests and cleanup ownership paths.
- Activation (primary) — Traced main, packageconfig, packageloader and extensionproc. Checked CLI duration widths, launch fixtures, target-specific executable names and manifest production.
- Resources (specialist:authorization/trust) — Traced selected protocol effort, provider defaults, original-login checks, destination policy, personal grants, MCP reconnect, child delegation and private runtime data.
- Routing (specialist:persistence/state) — Checked authorization changes, private selector expiration, reference priority, ordinary and threaded sources, worktree creation and recovery.
- Tasks (specialist:authorization/trust) — Traced FIFO and urgent actions, deadlines, single and multiple question choices, permission ceilings, foreground commands, process supervision and external MCP cancellation.
- Ownership (specialist:persistence/state) — Checked IPC identity, control transitions, partial writes, lost warning, disconnect, large history, worktree and acknowledgement.
- Recovery (primary) — Checked rollback before submission, response persistence, original and duplicate inputs, reordered source recovery, interrupted tasks, result and card retries and retention.
- Documentation (primary) — Checked prior retirement and library decisions, confirmed checklist, formal review artifacts, dependency tests, host example and external operator materials.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P3] internal/service/coordinator.go:237 — An overlapping sessionless duplicate can register a source with no submission. The adapter clears the pending source on a sessionless acknowledgement. Another copy of an already seen selector arrives before the previous waiter is removed and persists a new source. Its submit returns early on the existing waiter. Later tasks in the same topic can be refused until restart or a further delivery. R-001. External channel.go:287-300 and protocol.go:140,179-182,257-268 allow this ordering. The host acknowledges duplicates without a further presentation. An earlier copy shares the pending entry, a later submission gets another acknowledgement and an established session link prevents recreation.
- [F-002][P2] cmd/vulpine/service_runtime.go:120 — New input can execute after stored history no longer matches the cached session. After a successful turn the persisted log is truncated or replaced. History display or handoff validation can detect the mismatch, but the next non-empty prompt skips that check. The agent can act with hidden cached history and append new turns to divergent storage, including during local control. R-002. service_control.go:364-368 returns history errors as results. internal/runtime/session_lifecycle.go:309 and session/message_log.go:67,100-123 permit a syntactically valid but divergent file to remain usable for appends. Remote turns use the same runner. Reading history and handing it back already invoke validation.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. Covered REQ-001–013, NFR-001–002, constraints, decisions, exclusions and all A1–F4 examples across T001–015. The approved offline boundary excludes tenant permission and rendering validation.

- O11-001 verified — TestSourcePersistenceFailure forces two failed saves without host input, verifies a fresh command is unblocked, then confirms a successful retry persists before submission. The saved source survives a failed association write and another restart.
- O10-002 verified — TestSourcePrecedence and TestSourcePersistenceFailure cover both private and group commands outside a topic, failed platform delivery and storage, correct unthreaded linkage and restart. The installed exercise recovers the original ID and retries the input.
- O9-001 unresolved — Failed source writes now leave no pending entry. TestServiceRouteRecovery, TestTopicDuplicateAck and the installed exercise verify lookup, duplicates without a session, lost command responses and no replay. A new input is not blocked by an unsent ID. The overlap between an acknowledgement and removal of its waiter can still leave a fresh source without any submission.
- O8-001 verified — The pending guard and prioritized lookup cover unresolved and buffered routing. TestSourcePersistenceFailure, TestPendingTopicFollowup, TestSourcePrecedence and TestTopicSourceOrder verify the original delivery, failed persistence, ordered restoration and normal later targets.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration and runtime with service, control, scope and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
Each finding requires re-establishing its affected behavior and regression coverage in the next round. No pending scenario decisions or unresolved evidence gaps.

[Previous review](#round-11) · [Treatment and verification](implementation.md#repair-12) · [Next review](#round-13)

<a id="round-13"></a>

## Round 13 · incremental · FAIL

Source round `d32184acbfd11230e3c1d0b104a6fdf2`. [Implementation response](implementation.md#repair-13).

### Verdict
**FAIL** — 2 actionable defects remain across the selected change. P0 0, P1 0, P2 2, P3 0.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 187 entries (66 committed, 0 staged, 59 unstaged, 65 untracked), 185 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:fb4e25a2c8b6100bc46c9bbb1efcc69f6143ba36ea41790059e25dd264fb4a8c. The incremental review since sha256:56f36a2e36c4764a5db693f98d44d9783e82157b8a8f6f3f796095f337fedc2e used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. The updated service runner, its regression tests and the independent adapter required fresh checks for all seven product partitions. Only the same 64 isolated tooling entries retained coverage with unchanged content and standards.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Compared literal paths, managed command pairs, the tool installation baseline and both index-helper implementations. Checked the compatibility tests and cleanup ownership paths.
- Activation (primary) — Traced main, packageconfig, packageloader and extensionproc. Checked CLI duration widths, launch fixtures, target-specific executable names and manifest production.
- Resources (specialist:authorization/trust) — Traced selected protocol effort, provider defaults, original-login checks, destination policy, personal grants, MCP reconnect, child delegation and private runtime data.
- Routing (specialist:persistence/state) — Checked authorization changes, private selector expiration, reference priority, ordinary and threaded sources, worktree creation and recovery.
- Tasks (specialist:authorization/trust) — Traced FIFO and urgent actions, deadlines, single and multiple question choices, permission ceilings, foreground commands, process supervision and external MCP cancellation.
- Ownership (specialist:persistence/state) — Checked IPC identity, control transitions, partial writes, lost warning, disconnect, saved versus cached history on execution and handoff, worktree and acknowledgement.
- Recovery (primary) — Checked persistence rollback, concurrent duplicate acknowledgements, reordered source recovery, interrupted tasks, notification retries and retention.
- Documentation (primary) — Checked prior retirement and library decisions, confirmed checklist, formal review artifacts, dependency tests, host example and external operator materials.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P2] internal/runtime/session_lifecycle.go:298 — A restored summary may cover the next command. A restart loads a shorter valid history alongside a nonempty summary whose coverage extends beyond it. The service checks row sequence but accepts the out-of-range summary. The next user message can be omitted from the provider input even though its turn starts. R-001. internal/runtime/context_controller.go:412-419,719-731 excludes covered records. New compaction proposals have a range check at 536-544. Both controllers share the recovery path. A valid summary and a fresh uncompacted session remain usable.
- [F-002][P2] internal/session/message_log.go:201 — A readable last record can be unsafe to append to. Restore a service JSONL file missing only its final line feed. The scanner accepts the final complete object and the decoded record comparison still passes. Appending the next object corrupts the line. The model can run before a later append or handoff fails. R-002. The existing append at message_log.go:110-128 adds no leading separator. The newly selected service readiness check affects cached and cold starts and both controllers. Empty logs and terminated LF or CRLF lines remain appendable. Malformed JSON is already rejected.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. Covered REQ-001–013, NFR-001–002, constraints, decisions, exclusions and all A1–F4 examples across T001–015. The approved offline boundary excludes tenant permission and rendering validation.

- O12-001 verified — TestOverlappingSourceAck holds the retired submitter across acknowledgement, redelivery and subsequent cleanup. The new submission receives the correct acknowledgement and leaves no pending source.
- O12-002 unresolved — TestServiceRunnerRequiresSavedHistory checks a live service cache against both a truncated log and changed valid content. Affected local and remote turns return without tool or model calls or further history writes. Restoring the log enables the next turn and handoff. The cold-start compact range and unterminated last line still require independent checks.
- O9-001 verified — The adapter retires each waiter before publishing the source decision and conditionally removes only its own slot. TestOverlappingSourceAck joins TestTopicDuplicateAck, TestServiceRouteRecovery and the installation exercise in covering overlapping and ordinary duplicate recovery without replay.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration and runtime with service, control, scope and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
Each finding requires re-establishing its affected behavior and regression coverage in the next round. No pending scenario decisions or unresolved evidence gaps.

[Previous review](#round-12) · [Treatment and verification](implementation.md#repair-13) · [Next review](#round-14)

<a id="round-14"></a>

## Round 14 · incremental · FAIL

Source round `d338d0a8cfc15a62aac0c9bc10dcc568`. [Implementation response](implementation.md#repair-14).

### Verdict
**FAIL** — 2 actionable defects remain across the selected change. P0 0, P1 0, P2 2, P3 0.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 188 entries (66 committed, 0 staged, 60 unstaged, 65 untracked), 186 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:09c9291dc9ddcdcc6f68282998057c95d1b62380f60b269d56078bd2437f8d85. The incremental review since sha256:fb4e25a2c8b6100bc46c9bbb1efcc69f6143ba36ea41790059e25dd264fb4a8c used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. Four host entries changed. All seven product partitions and the independent adapter were rechecked. Only the 64 tooling entries retained coverage with unchanged content, callers and standards.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Compared literal paths, managed command pairs, the tool installation baseline and both index-helper implementations. Checked the compatibility tests and cleanup ownership paths.
- Activation (primary) — Traced main, packageconfig, packageloader and extensionproc. Checked CLI duration widths, launch fixtures, target-specific executable names and manifest production.
- Resources (specialist:authorization/trust) — Traced selected protocol effort, provider defaults, original-login checks, destination policy, personal grants, MCP reconnect, child delegation and private runtime data.
- Routing (specialist:persistence/state) — Checked authorization changes, private selector expiration, reference priority, ordinary and threaded sources, worktree creation and recovery.
- Tasks (specialist:authorization/trust) — Traced FIFO and urgent actions, deadlines, single and multiple question choices, permission ceilings, foreground commands, process supervision and external MCP cancellation.
- Ownership (specialist:persistence/state) — Checked IPC identity, control transitions, partial writes, lost warning, disconnect, stored and cached history, summary coverage and log delimiters on execution and handoff.
- Recovery (primary) — Checked persistence rollback, concurrent duplicate acknowledgements, reordered source recovery, interrupted tasks, notification retries and retention.
- Documentation (primary) — Checked prior retirement and library decisions, confirmed checklist, formal review artifacts, dependency tests, host example and external operator materials.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P2] internal/runtime/session_lifecycle.go:317 — Interrupted tool calls can prevent subsequent service turns. The assistant request is stored before a tool waits. If a cancellation, disconnect or crash leaves the tool without a result, the service accepts the saved record and sends a new prompt directly after the assistant call. A provider requiring paired tool outputs can reject every subsequent turn, including after takeover or restart. R-001. The engine appends the assistant at target.go:464 and the results at 588. ContextController.RequestChanges refuses a cancelled context. The stored projection at context_controller.go:725 and the OpenAI, Claude and Responses conversions do not close incomplete calls. Checked single and batch calls, completed tools, ordinary denials and cancellation before model dispatch.
- [F-002][P2] cmd/vulpine/service.go:246 — The foreground host can miss the channel process exiting. After readiness, an idle adapter exits with a descendant retaining the stdout pipe. The host waits only for transport, scheduler or context events. The service still reports an active connection and holds the single-instance lock and package lease, preventing a supervised restart. R-002. Service.Wait observes process termination at internal/extensionproc/service.go:71–84. The pipe reader alone cannot detect that termination. An exit with no descriptor holder produces EOF. Startup has a handshake deadline. The independent Feishu package does not require such a descendant.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. Covered REQ-001–013, NFR-001–002, constraints, decisions, exclusions and all A1–F4 examples across T001–015. The approved offline boundary excludes tenant permission and rendering validation.

- O13-001 verified — TestServiceRestoredSummary rejects out-of-range or negative summary coverage before display, handoff and model execution, including an empty history. Restoring a valid range sends both the summary and the current instruction.
- O13-002 verified — TestServiceHistoryLineEndings covers new and cached handles, rejects an unterminated record without writing, accepts empty, LF and CRLF logs and retains the ordinary CLI reader. TestServiceRunnerRequiresSavedHistory checks both controllers.
- O12-002 verified — TestServiceRunnerRequiresSavedHistory checks both controllers against changed, truncated and unterminated history before any further model or tool activity. TestServiceRestoredSummary verifies restart, range checks and a successful next turn with restored storage.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration and runtime with service, control, scope and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
Each finding requires re-establishing its affected behavior and regression coverage in the next round. No pending scenario decisions or unresolved evidence gaps.

[Previous review](#round-13) · [Treatment and verification](implementation.md#repair-14) · [Next review](#round-15)

<a id="round-15"></a>

## Round 15 · incremental · FAIL

Source round `bfe040ecfe926e42d8ce656561650afe`. [Implementation response](implementation.md#repair-15).

### Verdict
**FAIL** — 2 actionable defects remain across the selected change. P0 0, P1 0, P2 1, P3 1.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 188 entries (66 committed, 0 staged, 60 unstaged, 65 untracked), 186 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:c5aa7b833ac477ffb349863caa9b9cb236c301f615609fb3899527a2dd1061c5. The incremental review since sha256:09c9291dc9ddcdcc6f68282998057c95d1b62380f60b269d56078bd2437f8d85 used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. Five host entries changed. Rechecked all seven product partitions, callers and the independent adapter. The 64 tooling entries retain coverage for unchanged files, dependencies and standards.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Compared literal paths, managed command pairs, the tool installation baseline and both index-helper implementations. Checked the compatibility tests and cleanup ownership paths.
- Activation (primary) — Traced main, packageconfig, packageloader and extensionproc. Checked startup checks, handshake and diagnostic frames, process exit with inherited pipes, leases, duration widths and platform packaging.
- Resources (specialist:authorization/trust) — Traced selected protocol effort, provider defaults, original-login checks, destination policy, personal grants, MCP reconnect, child delegation and private runtime data.
- Routing (specialist:persistence/state) — Checked authorization changes, private selector expiration, reference priority, ordinary and threaded sources, worktree creation and recovery.
- Tasks (specialist:authorization/trust) — Traced FIFO and urgent actions, deadlines, single and multiple question choices, permission ceilings, foreground commands, process supervision and external MCP cancellation.
- Ownership (specialist:persistence/state) — Checked IPC identity, transfers, partial writes, lost warning, disconnect, stored and cached history, summary coverage, append delimiters and provider projections after interruption.
- Recovery (primary) — Checked persistence rollback, concurrent duplicate acknowledgements, reordered source recovery, interrupted tasks, notification retries and retention.
- Documentation (primary) — Checked prior retirement and library decisions, confirmed checklist, formal review artifacts, dependency tests, host example and external operator materials.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P2] internal/runtime/context_controller.go:746 — A result without a call ID can cause a second result to be duplicated. An assistant requests a tool without an ID and then a question with an ID in the same batch. Both results are saved in order. The projection stops reading at the first result and inserts a false interruption for the question. Resumed model input can contain both a failure and the genuine answer for the same ID. The local display also labels the first tool output as user text. R-001. OpenAI streaming accepts named calls without IDs at internal/provider/openai.go:358–366. The engine writes results in call order. Compare permission/provenance_test.go and automemory/extraction.go with the filter in internal/agenthost/service.go:163. Checked identified calls, partial batches, compacted records and ordinary CLI.
- [F-002][P3] cmd/vulpine/service.go:174 — A generic transport failure can overtake the channel diagnostic. A ready child sends a final diagnostic and exits while the host is restoring state. A slow restore outlasts the process grace interval or a pending notification fails to write before the foreground reader resumes. The transport can return a generic disconnect or pipe error even when the scanner has already read the specific cause. R-002. The unbuffered send at service.go:190 can block behind service.Open and control startup. Process exit and write failure use a separate channel. The select at service.go:262 can take either. Normal EOF is ordered and the existing final diagnostic test starts with empty state.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. Covered REQ-001–013, NFR-001–002, constraints, decisions, exclusions and all A1–F4 examples across T001–015. The approved offline boundary excludes tenant permission and rendering validation.

- O14-001 unresolved — TestServiceInterruptedQuestion exercises a cancelled question, a strict provider, local continuation and a restarted channel turn. TestServiceInterruptedBatch checks partial answers, a completed denial, repeated identifiers, compaction and unchanged ordinary CLI projection. In those controls, no interrupted call is repeated or assigned a successful outcome. A mixed batch containing a call without an ID remains unverified.
- O14-002 unresolved — TestInstalledServiceLaunch checks helpers retaining stdout before and after readiness, foreground cancellation, invalid version and final diagnostics. The host observes process exit independently and cleans up the coordinator, endpoint, process tree and lease. The instance lock is reusable. The specific final diagnostic can still be lost during a slow startup or pending replay.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0. The first full test invocation exited 1 on the local deadlines of TestTransientInputs and TestBuildDirectoryActivity in the unchanged TUI preview package. An unchanged repeat of the 15 commands passed.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration and runtime with service, control, scope and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
Each finding requires re-establishing its affected behavior and regression coverage in the next round. No pending scenario decisions or unresolved evidence gaps.

[Previous review](#round-14) · [Treatment and verification](implementation.md#repair-15) · [Next review](#round-16)

<a id="round-16"></a>

## Round 16 · incremental · FAIL

Source round `0ed7a4c91346c7de6c0bc3918ec45df7`. [Implementation response](implementation.md#repair-16).

### Verdict
**FAIL** — 1 actionable defects remain across the selected change. P0 0, P1 0, P2 1, P3 0.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 188 entries (66 committed, 0 staged, 60 unstaged, 65 untracked), 186 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:49ef46e19769a5fe64789406eba018faf205aa1a1aab5c074d874382e5712aa2. The incremental review since sha256:c5aa7b833ac477ffb349863caa9b9cb236c301f615609fb3899527a2dd1061c5 used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. Seven host entries changed. Rechecked all seven product partitions and the independent adapter. The 64 tooling entries retain coverage for unchanged files, dependencies and standards.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Compared literal paths, managed command pairs, the tool installation baseline and both index-helper implementations. Checked the compatibility tests and cleanup ownership paths.
- Activation (primary) — Traced startup, process lifetime, diagnostic priority, broken replay writes, inherited pipes, leases, duration widths and platform packaging.
- Resources (specialist:authorization/trust) — Traced selected protocol effort, provider defaults, original-login checks, destination policy, personal grants, MCP reconnect, child delegation and private runtime data.
- Routing (specialist:persistence/state) — Checked authorization changes, private selector expiration, reference priority, ordinary and threaded sources, worktree creation and recovery.
- Tasks (specialist:authorization/trust) — Traced FIFO and urgent actions, deadlines, single and multiple question choices, permission ceilings, foreground commands, process supervision and external MCP cancellation.
- Ownership (specialist:persistence/state) — Checked IPC identity, transfers, partial writes, lost warning, disconnect, saved and cached history, summary coverage, log delimiters, missing results and calls without identifiers.
- Recovery (primary) — Checked persistence rollback, concurrent duplicate acknowledgements, reordered source recovery, interrupted tasks, notification retries and retention.
- Documentation (primary) — Checked prior retirement and library decisions, confirmed checklist, formal review artifacts, dependency tests, host example and external operator materials.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P2] internal/runtime/context_controller.go:745 — Unidentified service results lose their tool role at model and compaction boundaries. An assistant requests a tool without a call ID followed by a named call. Positional recovery retains their order but the saved or synthesized first result has no ID. Provider encoders serialize it as user text. A compaction split can stop inside the batch. Tool output or interruption text can be attributed to the user. A strict provider can reject a continuation with unmatched results. R-001. OpenAI streaming accepts a named call with no ID at internal/provider/openai.go:325–367. Its request conversion at 183–214, Claude at 251 and Responses at 144 all need a result ID. With 12 interrupted calls, only the first lacking an ID, the 12-message keep window can discard the assistant and leave 11 identified results. Checked automatic and forced compaction at internal/compaction/compactor.go:401–451 and the durable split at internal/runtimecompaction/adapter.go:175. Identified calls and terminal display remain correct.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. Covered REQ-001–013, NFR-001–002, constraints, decisions, exclusions and all A1–F4 examples across T001–015. The approved offline boundary excludes tenant permission and rendering validation.

- O15-001 unresolved — TestServiceMixedToolResults verifies each saved prefix of a mixed batch, including the empty result, before a new run. TestServiceHistoryMixedResults checks both hidden tool output and the visible next instruction. Both paths use ordered results, the run and matching call IDs. Provider encoding and compaction still require a nonempty correlation ID.
- O15-002 verified — TestServiceTransportDiagnostic controls already scanned, delayed and silent channels during a broken replay write. The first two preserve the adapter diagnostic and the silent channel reports the failure within the bound. TestInstalledServiceLaunch checks direct exit and inherited pipes.
- O14-001 unresolved — TestServiceInterruptedQuestion verifies provider pairing during local takeover and restarted remote continuation. TestServiceInterruptedBatch and TestServiceMixedToolResults verify partial batches, valid answers, one warning per missing outcome, no replay and ordinary CLI compatibility. The tests do not establish that a provider recognizes an unidentified result as a tool response.
- O14-002 verified — The independent process wait and bounded scanner grace cover a retained stdout handle both before and after readiness. Tests verify invalid versions, explicit diagnostics, foreground cancellation, endpoint removal and reacquisition of the instance lock. The process cleanup still precedes lease release.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration and runtime with service, control, scope and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
Each finding requires re-establishing its affected behavior and regression coverage in the next round. No pending scenario decisions or unresolved evidence gaps.

[Previous review](#round-15) · [Treatment and verification](implementation.md#repair-16) · [Next review](#round-17)

<a id="round-17"></a>

## Round 17 · incremental · FAIL

Source round `84ecb3c9cf2bdca657363640454a9d90`. [Implementation response](implementation.md#repair-17).

### Verdict
**FAIL** — 2 actionable defects remain across the selected change. P0 0, P1 0, P2 2, P3 0.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 188 entries (66 committed, 0 staged, 60 unstaged, 65 untracked), 186 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:9d81644ecd7a10350a8b1bd9aa69ceab8d954dbf01ba5a86778e1cdfb5a745d4. The incremental review since sha256:49ef46e19769a5fe64789406eba018faf205aa1a1aab5c074d874382e5712aa2 used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. Three host entries changed. Reviewed all seven product partitions, affected callers and the independent adapter. Only 64 tooling entries retained coverage for unchanged content, dependencies and standards.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Compared literal paths, managed command pairs, the tool installation baseline and both index-helper implementations. Checked the compatibility tests and cleanup ownership paths.
- Activation (primary) — Traced startup, process lifetime, diagnostic priority, broken replay writes, inherited pipes, leases, duration widths and platform packaging.
- Resources (specialist:authorization/trust) — Traced selected protocol effort, provider defaults, original-login checks, destination policy, personal grants, MCP reconnect, child delegation and private runtime data.
- Routing (specialist:persistence/state) — Checked authorization changes, private selector expiration, reference priority, ordinary and threaded sources, worktree creation and recovery.
- Tasks (specialist:authorization/trust) — Traced FIFO and urgent actions, deadlines, single and multiple question choices, permission ceilings, foreground commands, process supervision and external MCP cancellation.
- Ownership (specialist:persistence/state) — Checked IPC identity, transfers, disconnect, saved history, summary coverage, log delimiters, anonymous calls, missing results, provider encoding and compaction boundaries.
- Recovery (primary) — Checked persistence rollback, concurrent duplicate acknowledgements, reordered source recovery, interrupted tasks, notification retries and retention.
- Documentation (primary) — Checked prior retirement and library decisions, confirmed checklist, formal review artifacts, dependency tests, host example and external operator materials.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P2] internal/runtime/context_controller.go:318 — Service child calls without identifiers still lose their tool role. The main service projects missing IDs only for a service-sourced session. Delegation and fork skills create ChildRun sessions with the subagent source. A named child tool lacking an ID can therefore reach the next provider request as user text. The model can misattribute tool output to a user, reject continuation or receive results separated by a compaction cut. R-001. Service delegation and skill forks at internal/agenthost/tools.go:38–48 use internal/childruntime/runner.go:215,262 and internal/runtime/child_runner.go:259. OpenAI at 136–147 preserves the empty ID on the non-streamed response and 183–189 chooses a user message. Main service calls and identified child calls are controls.
- [F-002][P2] internal/runtime/context_controller.go:658 — Anonymous service outputs can share one full-text file. Two large text results from calls with no ID get distinct projected identifiers but reach the tool executor with empty IDs. The existing fallback storage path is shared. The second preview can refer to the first tool's full output. This can persist across turns and restart. R-002. The executor at internal/toolruntime/executor.go:125–137 stores results through internal/toolresult/persist.go:85–91,162–167 before context projection. Checked multiple batches, the explicit fallback name and ordinary identified, short and different-format results. Attribution is limited to the new service path.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. Covered REQ-001–013, NFR-001–002, constraints, decisions, exclusions and all A1–F4 examples across T001–015. The approved offline boundary excludes tenant permission and rendering validation.

- O16-001 unresolved — TestServiceProviderToolPairs checks actual live and restarted provider requests, including a cancelled question. TestServiceToolPairProjection verifies stable nonempty IDs in both compaction inputs, same-batch collisions and intact raw records. Temporary Go overlays checked both actual split functions at cut points within the 12-call batch. These checks cover the main service projection. Child calls and original output files require further verification.
- O15-001 verified — TestServiceMixedToolResults and TestServiceHistoryMixedResults exercise positional recovery and display before and after partial batches. TestServiceProviderToolPairs checks that both answers reach the provider once in their original tool role. The next prompt is preserved.
- O14-001 verified — TestServiceInterruptedQuestion, TestServiceInterruptedBatch and TestServiceProviderToolPairs cover identified and mixed interrupted calls, resumed local and remote turns, missing results, completed answers, no replay and ordinary CLI compatibility.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration and runtime with service, control, scope and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
Each finding requires re-establishing its affected behavior and regression coverage in the next round. No pending scenario decisions or unresolved evidence gaps.

[Previous review](#round-16) · [Treatment and verification](implementation.md#repair-17) · [Next review](#round-18)

<a id="round-18"></a>

## Round 18 · incremental · FAIL

Source round `ddbd6f26d33ac2668f68464d92633c02`. [Implementation response](implementation.md#repair-18).

### Verdict
**FAIL** — 3 actionable defects remain across the selected change. P0 0, P1 0, P2 1, P3 2.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 190 entries (66 committed, 0 staged, 62 unstaged, 65 untracked), 188 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:528415983d942ea82b66168764d1f341b3bd23a5c2737fd98bd1c88da8a13126. The incremental review since sha256:9d81644ecd7a10350a8b1bd9aa69ceab8d954dbf01ba5a86778e1cdfb5a745d4 used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. Six host entries changed. Reviewed all seven product partitions including the model invoker, affected callers and the independent adapter. The 64 tooling entries retained coverage with unchanged content, dependencies and standards.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Compared literal paths, managed command pairs, the tool installation baseline and both index-helper implementations. Checked the compatibility tests and cleanup ownership paths.
- Activation (primary) — Traced startup, process lifetime, diagnostic priority, broken replay writes, inherited pipes, leases, duration widths and platform packaging.
- Resources (specialist:authorization/trust) — Traced provider selection, saved login, effort, endpoint and image policy, project and personal resources, delegated and forked tools, model invocation and per-session storage.
- Routing (specialist:persistence/state) — Checked authorization changes, private selector expiration, reference priority, ordinary and threaded sources, worktree creation and recovery.
- Tasks (specialist:authorization/trust) — Traced FIFO and urgent actions, deadlines, single and multiple question choices, permission ceilings, foreground commands, process supervision and external MCP cancellation.
- Ownership (specialist:persistence/state) — Checked control transfer, disconnect, IPC writes, logs, interrupted calls, missing ID assignment, large results, provider serialization, compaction and ordinary CLI controls.
- Recovery (primary) — Checked persistence rollback, concurrent duplicate acknowledgements, reordered source recovery, interrupted tasks, notification retries and retention.
- Documentation (primary) — Checked prior retirement and library decisions, confirmed checklist, formal review artifacts, dependency tests, host example and external operator materials.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P2] internal/runtime/session_lifecycle.go:294 — A cold restart can accept an emptied log for a used service session. A previously successful conversation with no summary loses its messages before the next process opens the session. The remaining regular file is empty and there is no live baseline. History and handoff can succeed without the saved conversation. The next task can start with sequence zero against the original worktree. R-001. ServiceID at internal/session/session.go:205 checks file availability. The runtime only compares lengths with a live cache. The existing test at cmd/vulpine/service_runtime_test.go:252 reads the original history first. Checked live truncation, invalid summaries, valid recovery and a fresh unused conversation.
- [F-002][P3] internal/slash/skilltool/tool.go:70 — An explicitly prohibited skill can request approval. A model calls a skill disabled for model use or an inline skill with an allowed-tools restriction. The service classifies the setup failure as a human decision. The controller can approve a call that can never run, or the task can time out waiting for an inapplicable response. R-002. The service registers the tool in internal/agenthost/tools.go:48–49. The resolution errors at tool.go:190–194 precede the managed command check. Inspected aliases, project and personal sources, explicit scenario entry, restricted forks and the ordinary interactive fallback. Execution remains denied.
- [F-003][P3] internal/mcpintegration/tools.go:117 — An ineligible linked resource can prompt the controller. A service requests a link after the MCP session has been recreated or its origin is outside the active capabilities. The reader asks for approval before checking the origin. The service can report approval or wait for a response to a request that cannot be executed. The actual read remains blocked. R-003. The service composition at internal/agenthost/composition.go:112 creates a fresh host. Links are cleared at internal/mcpintegration/host.go:144 and checked at 391–400. Checked unknown links, wrong servers, narrowed child capability and valid origin.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. Covered REQ-001–013, NFR-001–002, constraints, decisions, exclusions and all A1–F4 examples across T001–015. The approved offline boundary excludes tenant permission and rendering validation.

- O17-001 verified — TestServiceChildToolPairs covers a service delegate and a forked skill with mixed identifiers. Both non-streamed child requests retain the supplied ID and show the anonymous read as a matching tool response. TestServiceMissingToolCallIDs verifies the opt-in boundary.
- O17-002 verified — TestServiceFullToolOutputs follows the paths in actual provider previews across two batches and a further restart. All four distinct 60,000-byte outputs match their source files, including the explicitly named unknown call.
- O16-001 verified — TestServiceProviderToolPairs, TestServiceChildToolPairs and TestServiceFullToolOutputs cover parent and child request serialization and full-output identity. TestServiceToolPairProjection checks resumed mixed snapshots before durable and transient compaction, unchanged raw history and the ordinary CLI.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration, runtime, modelinvoke and childruntime with service, control, scope and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
Each finding requires re-establishing its affected behavior and regression coverage in the next round. No pending scenario decisions or unresolved evidence gaps.

[Previous review](#round-17) · [Treatment and verification](implementation.md#repair-18) · [Next review](#round-19)

<a id="round-19"></a>

## Round 19 · incremental · FAIL

Source round `41f9b3b12eac4c269c18c087dc7c5908`. [Implementation response](implementation.md#repair-19).

### Verdict
**FAIL** — 2 actionable defects remain across the selected change. P0 0, P1 1, P2 1, P3 0.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 193 entries (66 committed, 0 staged, 64 unstaged, 66 untracked), 191 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:0d362a24f2b0d9e423c70cacc6aeb35b356f2f54e07b485eb6588fbe032ec59d. The incremental review since sha256:528415983d942ea82b66168764d1f341b3bd23a5c2737fd98bd1c88da8a13126 used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. Sixteen host entries changed. The reviewers checked all seven product partitions and the independent adapter. Only 64 tooling entries retained coverage with unchanged content, callers and standards.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Compared literal paths, managed command pairs, the tool installation baseline and both index-helper implementations. Checked the compatibility tests and cleanup ownership paths.
- Activation (primary) — Traced startup, process lifetime, diagnostic priority, broken replay writes, inherited pipes, leases, duration widths and platform packaging.
- Resources (specialist:authorization/trust) — Checked the selected login, effort, image and endpoint policy, grants, invocation aliases, restricted forks, linked resource origins, reconnect, parent and child tools and memory.
- Routing (specialist:persistence/state) — Checked authorization changes, private selector expiration, reference priority, ordinary and threaded sources, worktree creation and recovery.
- Tasks (specialist:authorization/trust) — Traced FIFO and urgent actions, deadlines, single and multiple question choices, permission ceilings, foreground commands, process supervision and external MCP cancellation.
- Ownership (specialist:persistence/state) — Checked control transfer, disconnect, IPC, cold and live history validation, the saved prefix, summary coverage, interrupted tool pairs, compaction and CLI isolation.
- Recovery (primary) — Checked persistence rollback, concurrent duplicate acknowledgements, reordered source recovery, interrupted tasks, notification retries and retention.
- Documentation (primary) — Checked prior retirement and library decisions, confirmed checklist, formal review artifacts, dependency tests, host example and external operator materials.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P2] internal/session/session.go:188 — Loss of the entire runtime directory creates a fresh history for a used session. After a partial restore, service metadata and the worktree remain but runtime/<id>/sessions or a parent directory is absent. A new runtime identity can replace the old conversation. Takeover, remote execution and handoff validate the new empty log. R-001. ServiceID accepts a missing base as unused. OpenServiceSession calls host.open with an empty ID. The coordinator has no previous runtime ID to compare. Checked empty directories, missing single files, the live identity check, newly created sessions and an intact restart.
- [F-002][P1] internal/service/store.go:64 — Missing service state can discard delivery deduplication. A restore preserves a used application and its worktrees but omits state.json. A group task without a thread reference is delivered a second time within the retention window. A task can execute twice in separate worktrees after its first successful run. R-001. openStore returns empty maps. The adapter keeps source links but submits an unthreaded duplicate for host deduplication. Checked intact Seen data, malformed JSON, first installation and a checkout interrupted before publication.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. Covered REQ-001–013, NFR-001–002, constraints, decisions, exclusions and all A1–F4 examples across T001–015. The approved offline boundary excludes tenant permission and rendering validation.

- O18-001 unresolved — TestServiceRunnerRequiresSavedHistory exercises both controllers before and after a restart without summaries. Empty, shortened, unterminated and substituted logs block the affected operations. Restoring the log permits the next provider request. TestServiceHistoryCheckpoint covers an unused conversation, a missing or invalid checkpoint, a complete tail after interruption and truncation through the store. The separate case of a missing parent directory still leaves no identity for comparison. See F-001.
- O18-002 verified — TestServiceSkillInvocationBeforeApproval checks disabled and inline restricted skills by name and alias, an unknown skill and a valid restricted fork. Only the fork asks. The normal skill constructor retains the interactive fallback and execution still validates the requested skill.
- O18-003 verified — TestServiceMCPResourceEligibilityBeforeApproval checks server generation, unknown origins, narrowed capabilities, busy connections, authorized reads and ordinary behavior. Reconnecting during an approved read also blocks execution against the old connection.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration, runtime, modelinvoke, childruntime and session with service, control, scope and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
Each finding requires re-establishing its affected behavior and regression coverage in the next round. No pending scenario decisions or unresolved evidence gaps.

[Previous review](#round-18) · [Treatment and verification](implementation.md#repair-19) · [Next review](#round-20)

<a id="round-20"></a>

## Round 20 · incremental · FAIL

Source round `796f88225bf6a53d62706170993b8cfd`. [Implementation response](implementation.md#repair-20).

### Verdict
**FAIL** — 1 actionable defects remain across the selected change. P0 0, P1 0, P2 1, P3 0.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 193 entries (66 committed, 0 staged, 64 unstaged, 66 untracked), 191 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:2aa6203d3922050be17f6c8a3193a5035da2e02e988529255402d57da2286c93. The incremental review since sha256:0d362a24f2b0d9e423c70cacc6aeb35b356f2f54e07b485eb6588fbe032ec59d used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. Ten host entries and the external adapter changed. The review covered all seven product partitions and the adapter. Only 64 isolated tooling entries retained coverage with unchanged content, callers and standards.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Compared literal paths, managed command pairs, the tool installation baseline and both index-helper implementations. Checked the compatibility tests and cleanup ownership paths.
- Activation (primary) — Traced startup, process lifetime, diagnostic priority, broken replay writes, inherited pipes, leases, duration widths and platform packaging.
- Resources (specialist:authorization/trust) — Checked the selected login, effort, image and endpoint policy, grants, invocation aliases, restricted forks, linked resource origins, reconnect, parent and child tools and memory.
- Routing (specialist:persistence/state) — Checked authorization changes, private selector expiration, reference priority, ordinary and threaded sources, worktree creation and recovery.
- Tasks (specialist:authorization/trust) — Traced FIFO and urgent actions, deadlines, single and multiple question choices, permission ceilings, foreground commands, process supervision and external MCP cancellation.
- Ownership (specialist:persistence/state) — Checked handoff, IPC and disconnect, persisted runtime IDs, missing folders, log and checkpoint integrity, summaries, interrupted tools, compaction and ordinary CLI isolation.
- Recovery (primary) — Checked publication before acknowledgement, missing host and channel state, first checkout interruption, retry deduplication, topic precedence, stalled delivery and retention.
- Documentation (primary) — Checked prior retirement and library decisions, confirmed checklist, formal review artifacts, dependency tests, host example and external operator materials.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P2] internal/service/store.go:159 — A failed handoff can restore remote control after restart. While the terminal owns a session, the publication marker becomes a directory or stops accepting writes but the application directory is still writable. The operator confirms handoff. The command reports failure and the live owner returns to local. The replacement state file already grants remote control and contains the corresponding notice. Recovery can enforce a transfer reported as unsuccessful. R-001. save can return a marker error after the rename. Release rolls back only its live value at ownership.go:239–243. Traced takeover, consent, announcements, recovery and admissions. A normal marker succeeds and pre-rename failures preserve the previous state. This differs from a successful transfer with a lost acknowledgement.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. Covered REQ-001–013, NFR-001–002, constraints, decisions, exclusions and all A1–F4 examples across T001–015. The approved offline boundary excludes tenant permission and rendering validation.

- O19-001 verified — TestServicePublishedHistory shows preparation before publication, retention of the ID without a first task and rejection of a failed setup. TestServiceRunnerRequiresSavedHistory verifies both controllers with unknown or absent IDs and with each parent removed. No replacement directory appears. Once restored the same session continues.
- O19-002 verified — TestMissingPublishedState and TestMissingApplicationDirectory retain duplicate rejection for selectors and completed work after restoration. TestAdmissionPublication keeps a prepublication checkout recoverable. Unmarked surviving checkouts and missing previously saved topic data are checked separately by TestMissingStateWithSurvivingData and TestMissingChannelStateAfterTopicSelection.
- O18-001 verified — TestServiceHistoryCheckpoint and the cold and live TestServiceRunnerRequiresSavedHistory cases verify first use, complete records after interruption, substitutions, truncation and recovery. The saved worktree binding prevents treating an entirely missing log directory as an unused conversation before display, handoff or a new task.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration, runtime, modelinvoke, childruntime and session with service, control, scope, recovery and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
Each finding requires re-establishing its affected behavior and regression coverage in the next round. No pending scenario decisions or unresolved evidence gaps.

[Previous review](#round-19) · [Treatment and verification](implementation.md#repair-20) · [Next review](#round-21)

<a id="round-21"></a>

## Round 21 · incremental · FAIL

Source round `f0d28cdebdcc0e94281d277ea8ed3873`. [Implementation response](implementation.md#repair-21).

### Verdict
**FAIL** — 1 actionable defects remain across the selected change. P0 0, P1 0, P2 1, P3 0.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 193 entries (66 committed, 0 staged, 64 unstaged, 66 untracked), 191 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:2805dec396b3dd7f5aaaf6065171df2f21f6592d18ecb64623b2466215d5a76c. The incremental review since sha256:2aa6203d3922050be17f6c8a3193a5035da2e02e988529255402d57da2286c93 used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. Four host entries changed. The review followed all seven product partitions through the corresponding callers and checked the independent adapter. Only 64 isolated tooling entries retained coverage with unchanged content, callers and standards. A tool usage limit interrupted the initial isolated set after partial checks. The replacement reviewers used the unchanged selection and neutral inputs. The coordinator independently traced the additional recovery finding.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Compared literal paths, managed command pairs, the tool installation baseline and both index-helper implementations. Checked the compatibility tests and cleanup ownership paths.
- Activation (primary) — Traced startup, process lifetime, diagnostic priority, broken replay writes, inherited pipes, leases, duration widths and platform packaging.
- Resources (specialist:authorization/trust) — Checked the selected login, effort, image and endpoint policy, grants, invocation aliases, restricted forks, linked resource origins, reconnect, parent and child tools and memory.
- Routing (specialist:persistence/state) — Checked authorization changes, private selector expiration, reference priority, ordinary and threaded sources, worktree creation and recovery.
- Tasks (specialist:authorization/trust) — Traced FIFO and urgent actions, deadlines, single and multiple question choices, permission ceilings, foreground commands, process supervision and external MCP cancellation.
- Ownership (specialist:persistence/state) — Checked handoff, IPC and disconnect, persisted runtime IDs, missing folders, log and checkpoint integrity, summaries, interrupted tools, compaction and ordinary CLI isolation.
- Recovery (primary) — Traced the empty initial snapshot, ownership and admission writes, marker failure before replacement, restart deduplication, missing state, interrupted checkout, adapter intake, retries and topic retention.
- Documentation (primary) — Checked prior retirement and library decisions, confirmed checklist, formal review artifacts, dependency tests, host example and external operator materials.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P2] internal/service/coordinator.go:603 — A restart can lose a known remote MCP warning. An external call times out locally. The task continues into another model turn or a human wait and the service process exits before the task returns. The recovered notification says only that the task was interrupted. The sender can continue without learning that the external effects were explicitly unconfirmed. R-001. The MCP observer reports a failed dispatched call, but the remote task stores that fact only on its job until completion. openStore at internal/service/store.go:135–145 rebuilds interruptions from Pending. Checked resource reads, tool calls, normal return, shutdown, queued work and disconnected local terminals. The local flag already survives.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. Covered REQ-001–013, NFR-001–002, constraints, decisions, exclusions and all A1–F4 examples across T001–015. The approved offline boundary excludes tenant permission and rendering validation.

- O20-001 verified — TestServiceOwnershipPublicationFailure injects a bad marker during first admission, final takeover and handoff. The command fails without changing snapshot bytes or notices. After restart the same controller is in force, or no first admission exists. The initial snapshot and marker checks precede each update. The rename ends fallible publication. TestConcurrentAcceptanceAndLocalRecovery, TestAdmissionPublication and the installed takeover exercise verify successful paths.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration, runtime, modelinvoke, childruntime and session with service, control, scope, recovery and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
Each finding requires re-establishing its affected behavior and regression coverage in the next round. No pending scenario decisions or unresolved evidence gaps.

[Previous review](#round-20) · [Treatment and verification](implementation.md#repair-21) · [Next review](#round-22)

<a id="round-22"></a>

## Round 22 · complete · FAIL

Source round `987387f9a6a7495ee830585267e55f8e`. [Implementation response](implementation.md#repair-22).

### Verdict
**FAIL** — 3 actionable defect(s) require correction. P0 0, P1 0, P2 2, P3 1.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 193 entries (66 committed, 0 staged, 64 unstaged, 66 untracked), 191 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:78d37307a87d514b215338acc783150bcae9f7c67e072740a11835fe5f21fc64. The complete review with fresh coverage used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. The coordinator requested an incremental review against round 21. The earlier file digest procedure was unavailable after a session restart. All product and tooling entries received a fresh complete review with no carried coverage.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Checked literal path resolution and both copies of the Git index helper against the installed commands, compatibility tests and review lifetime rules.
- Activation (primary) — Traced service manifest selection and explicit activation through trust checks, configuration, the startup handshake, generation leases, diagnostic delivery and shutdown.
- Resources (specialist:authorization/trust) — Checked model login and request policy, local turn limits, project and per-user grants, tool registration by both parent and child, skill planning and MCP resource authorization.
- Routing (specialist:persistence/state) — Checked private and group authorization, topic and reply priority, project changes, source recovery, session selection, archive and independent committed worktrees.
- Tasks (specialist:authorization/trust) — Traced admission order, queue capacity, separate timers, human decisions, cancellation, process cleanup and external MCP uncertainty on both controllers.
- Ownership (specialist:persistence/state) — Checked authenticated local IPC, draining and withdrawal, saved runtime identity, cold history checks, interrupted tools, compaction and explicit return of control.
- Recovery (primary) — Traced a failed external call into the pending remote task and its interrupted result. Checked queued siblings, local warnings, persisted ownership, deduplication and delivery retries.
- Documentation (primary) — Compared the confirmed examples and the host service contract with the independent operator checklist, configuration samples, module boundaries and installation exercise.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P2] cmd/vulpine/service_control_client.go:68 — Untrusted control characters can obscure the handoff destination. A remote name, history entry or tool decision contains terminal control characters. The controller writes these bytes to a terminal during takeover or disclosure. Terminal interpretation can obscure the actual project, chat or consent warning. R-001. The name check at internal/service/routing.go:177 permits control characters. Traced the listing, attachment, both confirmation paths, history parts, model output and decision options. IPC authentication and short write checks do not establish display safety.
- [F-002][P2] internal/toolpolicy/shell.go:166 — Service shell assessment treats commands handled by builtins as data. A shell builtin interprets a command string containing an explicit background or detached operation. The outer parse sees only an ordinary string operand. The service can request approval for an operation that cannot be supervised through cancellation. R-002. Reviewed eval and trap, static and dynamic operands, nested shell options, forwarders, ordinary text and child policy. Shell and skill execution share the managed check. The cleanup group has no control over a detached process.
- [F-003][P3] internal/service/routing.go:234 — Archiving can leave an obsolete availability notice pending. A handoff notification temporarily fails. A user archives the idle session before the retry. A retry or restart can tell users the archived session is available even though replies are refused. R-003. Archive removes choices but does not supersede the notice. Checked control transitions, receipts, scheduled retries, restart, archive refusal and unrelated task results.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. REQ-001–013, NFR-001–002, constraints, decisions, exclusions, T001–015 and examples A1–F4 were checked. Offline acceptance excludes live tenant delivery, tenant permissions and card rendering.
- O21-001 verified — TestServiceMCPWarningAfterRestart takes a snapshot after two uncertainty reports and before a decision returns. The recovered result warns the original sender once. The queued task carries no warning, and redelivery does not admit either task again. TestLocalMCPWarningRecovery and TestServiceMCPCompletionBoundary cover terminal-only recovery, ordinary completion, continuation and takeover.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration, runtime, modelinvoke, childruntime and session with service, control, scope, recovery and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
- G-001 · incremental baseline · Non-blocking. The saved per-entry digests could not be compared reliably after restart. All 191 non-record entries were checked again in a complete review.

[Previous review](#round-21) · [Treatment and verification](implementation.md#repair-22) · [Next review](#round-23)

<a id="round-23"></a>

## Round 23 · incremental · FAIL

Source round `8e8df86607b08dcc3dd1adaba7d73bd4`. [Implementation response](implementation.md#repair-23).

### Verdict
**FAIL** — 3 actionable defect(s) require correction. P0 0, P1 0, P2 3, P3 0.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 193 entries (66 committed, 0 staged, 64 unstaged, 66 untracked), 191 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:cfcf7b9201537b7565eccc093b7f15c29c063b5bb671d530e8a392e33988bf57. The incremental review since sha256:78d37307a87d514b215338acc783150bcae9f7c67e072740a11835fe5f21fc64 used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. Ten host entries changed. All seven product partitions and the independent adapter were rechecked. Only the 64 unchanged isolated tooling entries retain coverage after comparison of standards, scope, dependencies and callers.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Checked literal path resolution and both copies of the Git index helper against the installed commands, compatibility tests and review lifetime rules.
- Activation (primary) — Traced service manifest selection and explicit activation through trust checks, configuration, the startup handshake, generation leases, diagnostic delivery and shutdown.
- Resources (specialist:authorization/trust) — Checked model login and request policy, local turn limits, project and per-user grants, tool registration by both parent and child, skill planning and MCP resource authorization.
- Routing (specialist:persistence/state) — Checked private and group authorization, topic and reply priority, project changes, source recovery, session selection, archive and independent committed worktrees.
- Tasks (specialist:authorization/trust) — Traced admission, deadlines, human responses, shell and skill policy at request and execution time, foreground cleanup and the external MCP warning boundary.
- Ownership (specialist:persistence/state) — Verified authenticated IPC, draining, display of untrusted terminal data, the original response value, interrupted tools and explicit return or pause including acknowledgement failure.
- Recovery (primary) — Checked archive by name and ID, pending ownership notices, failed receipts, task results, state recovery and cancellation uncertainty delivered only to the intended controller.
- Documentation (primary) — Compared the confirmed examples and the host service contract with the independent operator checklist, configuration samples, module boundaries and installation exercise.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P2] internal/toolpolicy/shell.go:272 — Completion words can contain executable substitutions. A completion word list carries a command substitution inside an outer literal. Bash expands the list a second time. An explicit background operation can reach approval and execution. R-001. Checked Bash completion argument handling against the system manual and verified a harmless printf substitution. Checked separate and joined arguments, callbacks, ordinary lists, shell entry points, skill hooks and the second check when executing.
- [F-002][P2] internal/agenthost/tools.go:38 — Writable delegated service tools do not inherit the parent shell restrictions. A writable service child invokes jobs with a forwarded program or compgen with a callback. The supervised child assessment treats the builtin as an ordinary program. A service task can ask for permission through its child for a command the parent must reject. R-002. Traced delegation and forked runs through internal/childruntime/runner.go:343, internal/tools/bash.go:122 and internal/toolpolicy/shell.go:638. Checked stricter child-only restrictions, read-only children and the managed parent policy. Human approval is still required.
- [F-003][P2] internal/toolpolicy/shell.go:585 — Escaped quotes change the detected command name in nested scripts. An outer double-quoted script uses escapes around the name of a command. The policy retains backslashes Bash removes before parsing the inner script. An explicit detached launcher in the nested command can pass the managed check. R-003. Compared nested shell arguments with eval and trap. Traced shell options, the command wrappers at line 501, file tool value parsing at lines 330–353, runtimeStaticText and staticShellWord. Both approval and execution depend on this parsing.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. REQ-001–013, NFR-001–002, constraints, decisions, exclusions, T001–015 and examples A1–F4 were checked. Offline acceptance excludes live tenant delivery, tenant permissions and card rendering.
- O22-001 verified — Both release commands pass TestControlTerminalEscapesDisplay over authenticated loopback IPC. Listing, attached header and confirmation show the same single-line destination, history preserves line breaks, and approval, progress, choices and output keep control sequences inert. The answer matches the original option. TestControlTerminalInvalidPath checks raw local filename bytes. Short-write and lost-acknowledgement cases retain the consent boundary.
- O22-002 unresolved — Direct eval and trap, callback flags and jobs forwarding now have managed checks. The review also found a second Bash expansion in completion words, a gap in writable delegation and inconsistent quoting for nested scripts. Those paths still reach ordinary permission assessment.
- O22-003 verified — TestArchiveSupersedesControlNotice checks retry and restart after archiving the resolved target. TestRecoveryDropsArchivedControlNotice covers earlier snapshots. TestControllerNoticesAndArchive checks refusal, retained results, other sessions, late receipts and controller transitions. The coordinator retires the matching control timer and saves the archive with that notice removed.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration, runtime, modelinvoke, childruntime, session and toolpolicy with service, control, scope, recovery, archive, managed shell and deadline test filters exited 0. The initial run exceeded the two-second TestControlsDuringOwnershipChecks/return deadline without a race report. Five focused race runs and a repeat of all 15 commands passed on unchanged inputs and limits.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
None.

[Previous review](#round-22) · [Treatment and verification](implementation.md#repair-23) · [Next review](#round-24)

<a id="round-24"></a>

## Round 24 · incremental · FAIL

Source round `0043959d04fcf24693bf66b80d6ef91a`. [Implementation response](implementation.md#repair-24).

### Verdict
**FAIL** — 5 actionable defect(s) require correction. P0 0, P1 0, P2 4, P3 1.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 195 entries (66 committed, 0 staged, 66 unstaged, 66 untracked), 193 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:68d869db9def12affc2f4ae7b9fd6b7403b21de4bc0995ff4099a83a9b690b93. The incremental review since sha256:cfcf7b9201537b7565eccc093b7f15c29c063b5bb671d530e8a392e33988bf57 used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. Eight host entries changed. Seven product partitions and the independent adapter received fresh checks. Only 64 unchanged tooling entries retain earlier coverage after the selection, dependencies and standards were compared. The first persistence specialist was interrupted before completion. A fresh isolated replacement completed that review on the same selection.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Checked literal path resolution and both copies of the Git index helper against the installed commands, compatibility tests and review lifetime rules.
- Activation (primary) — Traced service manifest selection and explicit activation through trust checks, configuration, the startup handshake, generation leases, diagnostic delivery and shutdown.
- Resources (specialist:authorization/trust) — Traced model settings, project and personal grants, resource loading, child tools, skill callbacks, MCP eligibility and permission checks before invocation.
- Routing (specialist:persistence/state) — Checked private and group authorization, topic and reply priority, project changes, source recovery, session selection, archive and independent committed worktrees.
- Tasks (specialist:authorization/trust) — Checked FIFO and deadline transitions, decision handling, cancellation, explicit background restrictions, builtin expansion, nested script quoting, combined delegated policy and cleanup through local return.
- Ownership (specialist:persistence/state) — Verified authenticated IPC, draining, display of untrusted terminal data, the original response value, interrupted tools and explicit return or pause including acknowledgement failure.
- Recovery (primary) — Checked archive by name and ID, pending ownership notices, failed receipts, task results, state recovery and cancellation uncertainty delivered only to the intended controller.
- Documentation (primary) — Compared the confirmed examples and the host service contract with the independent operator checklist, configuration samples, module boundaries and installation exercise.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P2] internal/tools/bash.go:132 — Forwarded service child commands lose child-only restrictions. A writable delegated or forked task uses a forwarding builtin or a wrapper to launch a child-restricted program. The managed walk checks the inner program under parent rules. The independent child walk only checks the outer name or screens a partial list of argument names. A command refused directly in this child can reach permission review and execution. R-001. Reproduced with the selected policy in an isolated copy. Traced jobs forwarding, completion callbacks and substitutions, nice and find execution, through assessment and invocation. Checked direct Git and nested interpreter refusal, read-only children, ordinary foreground commands and parent behavior.
- [F-002][P2] internal/toolpolicy/shell.go:632 — An explicit standard input script is treated as inert data. An interpreter reads a literal here-document or here-string as its script. Only its argument vector is inspected. An explicit background command in that script can be approved as a synchronous service operation. R-002. Verified a harmless foreground standard input script with local shells and checked the policy separately on quoted and forwarded forms. Compared direct command strings, ordinary data readers and shell and skill paths.
- [F-003][P2] internal/toolpolicy/shell.go:496 — A command wrapper that invokes a shell is checked as direct argument forwarding. The default mode of procps watch runs a shell command assembled from arguments. The service treats the full first string as a program name. Explicit asynchronous syntax can enter the permission path. R-003. Verified the [watch manual](https://man7.org/linux/man-pages/man1/watch.1.html) and the behavior of the selected classifier in an isolated copy. Compared direct execution mode and ordinary foreground searches. The Linux executable was not available on the macOS host.
- [F-004][P2] internal/toolpolicy/shell.go:172 — Shell recognition omits installed C shell command modes. The parent service passes a script to csh or tcsh using a command flag, including combined options. The managed path handles both names as ordinary programs. Explicit background work can be approved despite the service lifetime rule. R-004. Confirmed the foreground command mode on both installed shells and the classification difference in an isolated policy test. Checked typical direct and forwarded shell entry points, child-only restrictions and ordinary data.
- [F-005][P3] internal/service/workspace.go:154 — Equivalent project root spellings can prevent resuming a session. A session is saved under a Git root and the operator adds a trailing directory separator or a final dot component to that configured root before restarting. The root passes Git validation but raw string comparison fails. Work in the same checkout can no longer be continued or transferred. R-005. Traced service startup in cmd/vulpine/service.go, session creation and validation, archive restoration, ownership and the second comparison in cmd/vulpine/service_runtime.go:65. Checked unrelated checkout, branch and subdirectory controls against the canonical root requirement.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. REQ-001–013, NFR-001–002, constraints, decisions, exclusions, T001–015 and examples A1–F4 were checked. Offline acceptance excludes live tenant delivery, tenant permissions and card rendering.
- O23-001 unresolved — TestManagedShellCompletionWords covers literal lists, separate and joined flags, command substitutions, a leading hash, backticks, forwarded calls and a runtime-supplied word list. The new expansion check inspects the command nodes, keeps candidate strings as data, and denies uncertain executable text. These checks recognize the parent restrictions. In a service child the word expansion still lacks child-only checks.
- O23-002 unresolved — Direct service inheritance works in both delegation and fork, including denial at execution. The child-specific restriction is lost when a permitted forwarder runs a restricted child program. Verified separately with a policy probe on the selected source.
- O23-003 unresolved — The shell, archive and command wrappers covered by TestManagedShellQuotedScripts correctly remove one level of quoting and inspect separate and joined script arguments. Other explicit script consumers still treat command strings as ordinary arguments.
- O22-002 unresolved — The parent restriction on explicit background commands now reaches direct and delegated builtins before permission and execution. The obligation also calls for stricter child behavior. Forwarding an otherwise synchronous command refused only in the child remains unverified until the separate child policy finding is resolved.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration, runtime, modelinvoke, childruntime, session, tools and toolpolicy with service, control, scope, recovery, archive, parent and child shell and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
None.

[Previous review](#round-23) · [Treatment and verification](implementation.md#repair-24) · [Next review](#round-25)

<a id="round-25"></a>

## Round 25 · incremental · FAIL

Source round `2426d359a6645b910ac240d5ef7389fc`. [Implementation response](implementation.md#repair-25).

### Verdict
**FAIL** — 2 actionable defect(s) require correction. P0 0, P1 0, P2 2, P3 0.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 197 entries (66 committed, 0 staged, 66 unstaged, 68 untracked), 195 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:322595f7a09adb0cf7c73aed63d8becaca144607d3ab899770d7cf29ebd414ab. The incremental review since sha256:68d869db9def12affc2f4ae7b9fd6b7403b21de4bc0995ff4099a83a9b690b93 used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. Thirteen host entries changed. All seven product partitions and the independent adapter received fresh checks. Only the 64 unchanged isolated tooling entries retain earlier coverage after checking the selection, file digests, standards and dependencies.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Checked literal path resolution and both copies of the Git index helper against the installed commands, compatibility tests and review lifetime rules.
- Activation (primary) — Traced service manifest selection and explicit activation through trust checks, configuration, the startup handshake, generation leases, diagnostic delivery and shutdown.
- Resources (specialist:authorization/trust) — Traced model settings, project and personal grants, resource loading, child tools, skill callbacks, MCP eligibility and permission checks before invocation.
- Routing (specialist:persistence/state) — Followed private and group authorization, replies, user selection, archive and restore. Compared canonical project roots, legacy paths, different Git worktrees and branch and repository checks.
- Tasks (specialist:authorization/trust) — Checked FIFO scheduling and deadlines, approval and invocation in the parent and delegated child, command forwarding, script input, shell modes, cancellation and cleanup.
- Ownership (specialist:persistence/state) — Verified authenticated IPC, draining, display of untrusted terminal data, the original response value, interrupted tools and explicit return or pause including acknowledgement failure.
- Recovery (primary) — Checked archive by name and ID, pending ownership notices, failed receipts, task results, state recovery and cancellation uncertainty delivered only to the intended controller.
- Documentation (primary) — Compared the confirmed examples and the host service contract with the independent operator checklist, configuration samples, module boundaries and installation exercise.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P2] internal/service/workspace.go:110 — Case variations of a single checkout can prevent session reuse. On a case-insensitive filesystem the operator adjusts only the capitalization of a directory component in the project setting and restarts. Resolving symlinks can preserve this difference in the path string. The unchanged checkout passes startup but existing sessions fail continuation, restoration or control transfer. R-001. Verified on this macOS volume that two capitalization variants of the same directory have the same filesystem identity. Traced the host configuration, stored root, routing, transfer, engine and runtime checks. Different worktrees, subdirectories and changed branches still require rejection.
- [F-002][P2] internal/service/workspace.go:109 — Re-resolving a stored root can silently select another linked checkout. The original linked project checkout moves while stopped. Its old pathname now points to a second worktree of the same repository. Both the saved and configured names resolve to the replacement. The service can continue an old session under the other checkout's project configuration. R-002. Traced canonical storage, project resolution and the common Git directory check. A moved source checkout and a different checkout can share that directory. Compared a normal alias, explicitly distinct roots and changed task branch cases.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. REQ-001–013, NFR-001–002, constraints, decisions, exclusions, T001–015 and examples A1–F4 were checked. Offline acceptance excludes live tenant delivery, tenant permissions and card rendering.
- O24-001 verified — TestServiceChildBashChecksBothPolicies checks permission and direct invocation for command forwarding, Git, nested interpreters, find and completion expressions. TestChildBashPolicyBeforeApproval follows a real writable delegation and a fork to the denial before any approver is called. Ordinary foreground forwarding and non-service behavior remain covered.
- O24-002 verified — TestManagedShellInterpreterInput follows here-documents, here-strings, pipelines and inherited standard input through ordinary and grouped calls. Data readers and scripts that take input as data are distinct from interpreters reading code. Known synchronous scripts pass, unknown executable input and explicit background commands fail.
- O24-003 verified — TestWatchOperands and TestManagedShellWatch check short and long options, attached values, separators, joined script text and direct execution. Forwarded searches keep data operands. Explicit asynchronous scripts are refused. The procps executable is not installed on this host.
- O24-004 verified — TestManagedShellCommandModes and TestManagedShellInterpreterInput cover csh, tcsh, forwarded and combined options, command strings and stdin. A foreground command remains permitted and a background program is refused.
- O24-005 unresolved — CanonicalProjectRoot and MatchesRoot resolve the actual path before comparing it. TestServiceProjectRootRestart, TestServiceProjectRootIdentity, TestServiceRunnerRestoresProjectRoot and TestServiceStartupSettings cover a trailing separator, dot component, historical saved path, symlink with parent traversal and a different worktree in the same repository. The existing branch, checkout and common-directory checks still apply. Two directory identity cases remain open on filesystems with aliases and when a linked checkout moves.
- O23-001 verified — The second expansion of a completion word list now keeps the service child restrictions as well as checking for background commands. Tests cover nested command substitutions, plain candidates, unknown command content, separate and combined options and a child-restricted foreground command.
- O23-002 verified — Both restrictions now reach the actual program inside forwarded and nested commands. Permission and execution tests cover the child-only limits and the parent service ceiling, including service forks. Read-only and ordinary children still use their original checks.
- O23-003 verified — The outer shell removes its quoting before re-parsing scripts. Script-bearing input, C shell commands and watch command text now have explicit handling alongside archive tools, command wrappers and known shell options. Data and foreground controls remain tested.
- O22-002 verified — TestManagedShellBuiltinCommands, TestManagedShellBuiltinOperands and the completion, service skill and delegation regressions cover command strings, callbacks, forwarding, nested expansions and ordinary arguments. Child-only limits are retained at inner command positions before permission and invocation.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration, runtime, modelinvoke, childruntime, session, tools and toolpolicy with service, control, scope, recovery, archive, parent and child shell and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
None.

[Previous review](#round-24) · [Treatment and verification](implementation.md#repair-25) · [Next review](#round-26)

<a id="round-26"></a>

## Round 26 · incremental · FAIL

Source round `e4384029a2812c2f49f2cefb671200f7`. [Implementation response](implementation.md#repair-26).

### Verdict
**FAIL** — 3 actionable defect(s) require correction. P0 0, P1 0, P2 3, P3 0.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 197 entries (66 committed, 0 staged, 66 unstaged, 68 untracked), 195 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:d01f559a4a7092b44e69edd5993bb86559a16fa89e59f52bcc0176ee35771a20. The incremental review since sha256:322595f7a09adb0cf7c73aed63d8becaca144607d3ab899770d7cf29ebd414ab used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. Four host entries changed. All seven product partitions and the independent adapter received fresh checks. Coverage was retained only for the 64 isolated tooling entries with unchanged digests, standards, dependencies and scope.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Checked literal path resolution and both copies of the Git index helper against the installed commands, compatibility tests and review lifetime rules.
- Activation (primary) — Traced service manifest selection and explicit activation through trust checks, configuration, the startup handshake, generation leases, diagnostic delivery and shutdown.
- Resources (specialist:authorization/trust) — Traced model settings, project and personal grants, resource loading, child tools, skill callbacks, MCP eligibility and permission checks before invocation.
- Routing (specialist:persistence/state) — Traced sender and chat routing, reply priority, selection, restore, path aliases and the separate checks for source checkout, task branch and common Git directory.
- Tasks (specialist:authorization/trust) — Checked FIFO scheduling and deadlines, approval and invocation in the parent and delegated child, command forwarding, script input, shell modes, cancellation and cleanup.
- Ownership (specialist:persistence/state) — Verified authenticated IPC, draining, display of untrusted terminal data, the original response value, interrupted tools and explicit return or pause including acknowledgement failure.
- Recovery (primary) — Checked archive by name and ID, pending ownership notices, failed receipts, task results, state recovery and cancellation uncertainty delivered only to the intended controller.
- Documentation (primary) — Compared the confirmed examples and the host service contract with the independent operator checklist, configuration samples, module boundaries and installation exercise.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P2] internal/service/workspace.go:209 — A replacement checkout can reuse the recorded administrative path. The original linked project is removed. Git creates another linked checkout of the same repository with the same basename. The old location points to this replacement or is reused in place. The root and Git directory paths can pass comparison even though the checkout providing project resources has changed. R-001. A temporary repository confirmed that Git reuses the removed administrative pathname for a new directory. Both current paths compared equal while the original directory identity differed. Checked the existing worktree move test, absent roots, project and task identities and controller checks.
- [F-002][P2] internal/service/workspace.go:209 — An older record never acquires the source checkout binding. An older record without the checkout directory field is successfully recovered and saved. After the service stops the original source is moved and replaced with a different linked checkout. Subsequent opens still use the weaker historical checks and can load the replacement's resources. R-002. Traced openStore, save, creation, route, task admission and both control paths. A newly created record retains its source directory. An older one still lacks the binding even after verified reuse.
- [F-003][P2] cmd/vulpine/service_runtime.go:111 — A directory alias can change a restored session's project resource lookup. A valid session with a project package installed under its original root is reopened under another case spelling of the same directory. The runtime replaces the stored root with the configuration spelling. A receipt bound to the original project path no longer matches and a previously authorized project tool can disappear. R-003. Checked the path-specific receipt in internal/packageconfig/store_receipts.go, root resolution in stores.go, package selection, MCP scope and startup in the service runtime. Prior path-specific authorization remains binding. Existing case controls tested the session and its history, not installed resources.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. REQ-001–013, NFR-001–002, constraints, decisions, exclusions, T001–015 and examples A1–F4 were checked. Offline acceptance excludes live tenant delivery, tenant permissions and card rendering.
- O25-001 unresolved — TestServiceProjectRootCase reopens persisted state and verifies real continuation on the case-insensitive host. TestServiceRunnerProjectRootCase exercises the same identity at history and handoff. The filesystem decides identity, with no case folding. Tests for an unrelated checkout and a nested directory remain in place. Continuing a session can still lose its project package receipt if the runtime adopts the other spelling.
- O25-002 unresolved — TestServiceProjectRootRedirection moves the project checkout and redirects its old path to a different linked checkout sharing the same Git repository. The recorded source Git directory differs. The service refuses both validation and task admission before the runner can use replacement resources. A normal source and old records using the original root remain covered. Reused administrative paths and the missing binding on a subsequent reopening of a legacy record remain unresolved.
- O24-005 unresolved — TestServiceProjectRootIdentity, TestServiceProjectRootRestart and TestServiceRunnerRestoresProjectRoot check canonical roots, parent components, historical spellings, different worktrees and the runtime. Directory identity checks and a separate source Git directory now also cover the two cases raised on re-review. Existing missing worktree and branch controls remain enforced. These checks do not distinguish all cases of a replacement reusing both paths.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration, runtime, modelinvoke, childruntime, session, tools and toolpolicy with service, control, scope, recovery, archive, parent and child shell and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
None.

[Previous review](#round-25) · [Treatment and verification](implementation.md#repair-26) · [Next review](#round-27)

<a id="round-27"></a>

## Round 27 · incremental · FAIL

Source round `dac51a201b97b0f9ab7f6288f1dcc744`. [Implementation response](implementation.md#repair-27).

### Verdict
**FAIL** — 1 actionable defect(s) require correction. P0 0, P1 0, P2 1, P3 0.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 203 entries (66 committed, 0 staged, 66 unstaged, 74 untracked), 201 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:6be2370cff7b075e5476da56ed3df6177b1e4da5c748f7e2982e20c0bf6c1086. The incremental review since sha256:d01f559a4a7092b44e69edd5993bb86559a16fa89e59f52bcc0176ee35771a20 used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. Twelve host entries changed. All seven product partitions and the independent adapter were rechecked. Only the 64 isolated tooling entries retained coverage with unchanged digests, standards, scope and callers.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Checked literal path resolution and both copies of the Git index helper against the installed commands, compatibility tests and review lifetime rules.
- Activation (primary) — Traced service manifest selection and explicit activation through trust checks, configuration, the startup handshake, generation leases, diagnostic delivery and shutdown.
- Resources (specialist:authorization/trust) — Checked project receipt identity against canonical roots, project and personal grants, model configuration, resource loading, MCP scope, callbacks and delegated tools.
- Routing (specialist:persistence/state) — Traced sender, chat and reply routing, selection, persisted source and Git directory identities, legacy upgrade, task branch checks and continuation under aliases.
- Tasks (specialist:authorization/trust) — Checked FIFO scheduling and deadlines, approval and invocation in the parent and delegated child, command forwarding, script input, shell modes, cancellation and cleanup.
- Ownership (specialist:persistence/state) — Verified authenticated IPC, draining, display of untrusted terminal data, the original response value, interrupted tools and explicit return or pause including acknowledgement failure.
- Recovery (primary) — Checked startup verification and durable recovery, archive and ownership transitions, result receipts, restart interruption and cancellation uncertainty for the correct controller.
- Documentation (primary) — Compared the confirmed examples and the host service contract with the independent operator checklist, configuration samples, module boundaries and installation exercise.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P2] internal/service/workspace.go:244 — The same session can continue in a replacement task worktree. An operator moves a task worktree with uncommitted changes, detaches its HEAD and checks out the original branch again at the saved path. The branch name and common repository still match. The original history can now drive edits in another checkout without the retained changes. R-001. Creation stores only the source binding. inspectWorkspace computes the task identity and discards it. The history check compares the path. Traced restore, admission, queued execution, local history, takeover and handoff. A missing directory, final symlink, changed branch, foreign repository or replaced project is separately refused. NEED-007 and the Workspaces design require the original worktree.

#### Maintenance Suggestions
- [M-001] docs/package-dependencies.md:243 — Keep the production profile paths consistent with the active runtime catalog. The table claims to cover the complete catalog but omits Service. Document the service coordinator and runner path to agenthost and the runtime. Remove the duplicate count. Maintainers can trace the active scheduling and permission path without mistaking it for the retired built-in service. internal/runtime/profile.go lists Service in profileOrder. The ProfileNames test covers seven profiles. internal/agenthost/composition.go selects Service for the host callback. Affected path docs/package-dependencies.md. Keep the migration history and runtime and public interfaces unchanged.

### Requirements Coverage
Complete. REQ-001–013, NFR-001–002, constraints, decisions, exclusions, T001–015 and examples A1–F4 were checked. Offline acceptance excludes live tenant delivery, tenant permissions and card rendering.
- O26-001 verified — TestServiceCheckoutReplacement verifies both a new checkout created in place and a redirected root with a reused Git directory name. The recorded directory identities differ even when both paths match on the test volume. Normal aliases keep their binding. Changed branches and repositories are still checked independently.
- O26-002 verified — An unchanged legacy record reopens, acquires the verified source identities in the durable store and rejects later substitution. The legacy variant of TestServiceCheckoutReplacement and TestServiceProjectRootRestart cover the upgrade. Recovery does not replace a nonempty identity or bind a missing workspace.
- O26-003 verified — TestServiceRunnerProjectReceipt checks the actual tool list at the provider. A package installed for the saved canonical path stays available with an equivalent configured spelling. A different canonical name or unrelated home has no such grant. The current personal grants still come from the validated configuration.
- O25-001 verified — TestServiceProjectRootCase and TestServiceRunnerProjectRootCase cover restart, task continuation, history and control. Filesystem comparisons preserve aliases on the local case-insensitive volume. Distinct directories are evaluated by identity, with no case folding. The case-sensitive alternative was inspected but could not run on that volume.
- O25-002 verified — TestServiceProjectRootRedirection refuses a different live checkout sharing a repository. TestServiceCheckoutReplacement covers reused administrative names and a later redirection after migration. Equivalent roots with unchanged checkout identities remain usable.
- O24-005 verified — TestServiceProjectRootIdentity, TestServiceProjectRootRestart and TestServiceRunnerRestoresProjectRoot cover canonicalization, legacy spellings, checkout roots and runtime scope. inspectWorkspace checks the task branch and common directory, plus source identity in valid. The runner checks the saved checkout before resolving project receipts.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration, runtime, modelinvoke, childruntime, session, tools and toolpolicy with service, control, scope, recovery, archive, parent and child shell and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
None.

[Previous review](#round-26) · [Treatment and verification](implementation.md#repair-27) · [Next review](#round-28)

<a id="round-28"></a>

## Round 28 · incremental · PASS

Source round `72c800b5749f697af30051c93e03e567`. [Implementation response](implementation.md#repair-28).

### Verdict
**PASS** — No admitted defect or unresolved obligation remains. P0 0, P1 0, P2 0, P3 0.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 203 entries (66 committed, 0 staged, 66 unstaged, 74 untracked), 201 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:ad00243751865e513d8999b894125232deb0a89b8d1d3c571cbf068681f8cbcf. The incremental review since sha256:6be2370cff7b075e5476da56ed3df6177b1e4da5c748f7e2982e20c0bf6c1086 used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. Six host entries changed. All seven product partitions and the independent adapter were rechecked. Only the 64 isolated tooling entries retained coverage with unchanged digests, standards, scope and callers. The separate round 27 maintenance obligation M-001 was verified against the seven production profile paths, the Service callback and the unchanged migration history.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Checked literal path resolution and both copies of the Git index helper against the installed commands, compatibility tests and review lifetime rules.
- Activation (primary) — Traced service manifest selection and explicit activation through trust checks, configuration, the startup handshake, generation leases, diagnostic delivery and shutdown.
- Resources (specialist:authorization/trust) — Checked project receipt identity against canonical roots, project and personal grants, model configuration, resource loading, MCP scope, callbacks and delegated tools.
- Routing (specialist:persistence/state) — Traced personal and group selection through admission, archive and restoration. Both configured and task checkouts now retain separate directory and Git identities, including across migration.
- Tasks (specialist:authorization/trust) — Checked FIFO scheduling and deadlines, approval and invocation in the parent and delegated child, command forwarding, script input, shell modes, cancellation and cleanup.
- Ownership (specialist:persistence/state) — Checked IPC authentication, draining, transfer and terminal prompts. The coordinator rechecks the task checkout before local history, execution and transfer in either direction.
- Recovery (primary) — Checked startup verification and durable recovery, archive and ownership transitions, result receipts, restart interruption and cancellation uncertainty for the correct controller.
- Documentation (primary) — Compared the production profile table with runtime.profileOrder and agenthost composition, the service guide with both checkouts, and the adapter examples with the acceptance list.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
None.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. REQ-001–013, NFR-001–002, constraints, decisions, exclusions, T001–015 and examples A1–F4 were checked. Offline acceptance excludes live tenant delivery, tenant permissions and card rendering.
- O27-001 verified — TestServiceTaskCheckoutReplacement covers a moved worktree with retained edits, original branch reused at the old path, live validation, archive, restart and legacy migration. TestServiceControlRejectsReplacedTaskCheckout checks both ownership states and legitimate use before replacement. The routing, local and queued execution paths all use valid. Original edits stay usable and the source binding, common repository and task branch are checked separately.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0. The first run encountered filesystem exhaustion during host race tests. The offline exercise timed out awaiting a session list after the host failed to acknowledge the input. All 15 commands passed in an unchanged rerun with space available.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration, runtime, modelinvoke, childruntime, session, tools and toolpolicy with service, control, scope, recovery, archive, parent and child shell and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
None.

[Previous review](#round-27) · [Treatment and verification](implementation.md#repair-28) · [Next review](#round-29)

<a id="round-29"></a>

## Round 29 · complete · FAIL

Source round `10d40d6cd195721e28782ca36d6df3b6`. [Implementation response](implementation.md#repair-29).

### Verdict
**FAIL** — 1 actionable defect(s) require correction. P0 0, P1 0, P2 0, P3 1.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 203 entries (66 committed, 0 staged, 66 unstaged, 74 untracked), 201 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:ad00243751865e513d8999b894125232deb0a89b8d1d3c571cbf068681f8cbcf. The complete review with fresh coverage used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. All eight partitions and the independent adapter were examined without carrying earlier coverage.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Compared the resolved script and Git helper changes with compatibility fixtures, index reservation lifetime, cleanup boundaries and command documentation, including changes cancelled by later edits.
- Activation (primary) — Traced service manifest selection and explicit activation through trust checks, configuration, the startup handshake, generation leases, diagnostic delivery and shutdown.
- Resources (specialist:authorization/trust) — Checked project receipt identity against canonical roots, project and personal grants, model configuration, resource loading, MCP scope, callbacks and delegated tools.
- Routing (specialist:persistence/state) — Traced configured IDs, eligibility, personal selections and stale references through replies, commands, cards, routing and independent task and project checkout validation.
- Tasks (specialist:authorization/trust) — Checked per-session scheduling and global capacity, queue and wait budgets, approvals, denial, expiration, child policy, process supervision and cancellation.
- Ownership (specialist:persistence/state) — Checked IPC authentication, draining, transfer and terminal prompts. The coordinator rechecks the task checkout before local history, execution and transfer in either direction.
- Recovery (primary) — Checked ownership recovery, durable admission, interrupted notices, result receipts and retry, loss of a return acknowledgement and the MCP warning on restart.
- Documentation (primary) — Compared the service guide, seven profiles and module boundaries with the actual paths, adapter setup, 36 operator examples, fixture and production coverage.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P3] cmd/vulpine/service.go:58 — Whitespace in a configured project name can change a private selection. A project ID ends with an ideographic space. The host accepts the name, the card returns it exactly and the router trims it before matching allowed projects. The user cannot select that project, or, if also allowed its trimmed counterpart, unintentionally saves a different project for later tasks. R-001. The configuration excludes only some whitespace. Checked the group binding, command parser, project card and authorization of both IDs. The text command also trims whitespace. Group IDs are matched directly and session names are trimmed when created.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. REQ-001–013, NFR-001–002, constraints, decisions, exclusions, T001–015 and examples A1–F4 were checked. Offline acceptance excludes live tenant delivery, tenant permissions and card rendering.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration, runtime, modelinvoke, childruntime, session, tools and toolpolicy with service, control, scope, recovery, archive, parent and child shell and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
None.

[Previous review](#round-28) · [Treatment and verification](implementation.md#repair-29) · [Next review](#round-30)

<a id="round-30"></a>

## Round 30 · incremental · FAIL

Source round `f5a932fb7cc7078f6e848ecd4b6cfe17`. [Implementation response](implementation.md#repair-30).

### Verdict
**FAIL** — 2 actionable defect(s) require correction. P0 0, P1 0, P2 2, P3 0.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 203 entries (66 committed, 0 staged, 66 unstaged, 74 untracked), 201 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:289878b987ca9546e9114f2b3a7ef8bdd6d86814e7e9df0e3067c65e0d669e12. The incremental review since sha256:ad00243751865e513d8999b894125232deb0a89b8d1d3c571cbf068681f8cbcf used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. Three host entries changed. All seven product partitions and the independent adapter were rechecked. Only 64 isolated tooling entries retained coverage with unchanged digests, standards, callers and scope.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Compared the resolved script and Git helper changes with compatibility fixtures, index reservation lifetime, cleanup boundaries and command documentation, including changes cancelled by later edits.
- Activation (primary) — Traced service manifest selection and explicit activation through trust checks, configuration, the startup handshake, generation leases, diagnostic delivery and shutdown.
- Resources (specialist:authorization/trust) — Checked project receipt identity against canonical roots, project and personal grants, model configuration, resource loading, MCP scope, callbacks and delegated tools.
- Routing (specialist:persistence/state) — Traced configured IDs, eligibility, personal selections and stale references through replies, commands, cards, routing and independent task and project checkout validation.
- Tasks (specialist:authorization/trust) — Checked per-session scheduling and global capacity, queue and wait budgets, approvals, denial, expiration, child policy, process supervision and cancellation.
- Ownership (specialist:persistence/state) — Checked IPC authentication, draining, transfer and terminal prompts. The coordinator rechecks the task checkout before local history, execution and transfer in either direction.
- Recovery (primary) — Checked ownership recovery, durable admission, interrupted notices, result receipts and retry, loss of a return acknowledgement and the MCP warning on restart.
- Documentation (primary) — Compared the service guide, seven profiles and module boundaries with the actual paths, adapter setup, 36 operator examples, fixture and production coverage.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
- [F-001][P2] internal/service/routing_test.go:28 — Temporary service repositories inherit user signing configuration. The fixture initializes a repository with gitEnv and commits while the account has mandatory commit signing and an unavailable signing program. The repository setup fails before routing or workspace assertions. A user signing program can also be invoked during an automated test. R-001. The repository-local Git variables are removed, but HOME and XDG_CONFIG_HOME remain. A clean temporary home passed TestRepoIsolatesCallerIndex and a temporary account configured to require signing failed at commit. Checked testState, direct repo callers, CLI Git setup, offline deployment and explicit local hooks.
- [F-002][P2] cmd/vulpine/service.go:43 — A duplicate project definition can silently redirect newly authorized work. A deployment copies the client entry, changes its root and leaves the same project ID in both definitions. The channel still grants access to client. Decoding the object collapses the two entries before validation. New work can use the second repository and its resource grants under the first name. R-002. Checked direct and escaped duplicate IDs, repeated top-level and project fields with case variants, config validation, channel lookup and session creation. The independent channel validates its own file only. Existing checkout checks cannot protect first use. Distinct project IDs that differ only in case are separate map keys.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. REQ-001–013, NFR-001–002, constraints, decisions, exclusions, T001–015 and examples A1–F4 were checked. Offline acceptance excludes live tenant delivery, tenant permissions and card rendering.
- O29-001 verified — TestServiceProjectNames exercises two IDs differing by a full-width space, other leading and internal Unicode spaces, a carriage return, both slashes and preserved Chinese names. readServiceConfig rejects whitespace before channel startup. Private button values, trimmed commands and authorized exact group IDs now use the same configured names. The group and personal selection tests and installed exercise passed.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration, runtime, modelinvoke, childruntime, session, tools and toolpolicy with service, control, scope, recovery, archive, parent and child shell and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
None.

[Previous review](#round-29) · [Treatment and verification](implementation.md#repair-30) · [Next review](#round-31)

<a id="round-31"></a>

## Round 31 · incremental · PASS

Source round `a84ffc5c1497d765e3cd3f44d56b7cee`. [Implementation response](implementation.md#repair-31).

### Verdict
**PASS** — No admitted defect or unresolved obligation remains. P0 0, P1 0, P2 0, P3 0.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 203 entries (66 committed, 0 staged, 66 unstaged, 74 untracked), 201 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:381494c78cf6145421997b1b2cbd54d710df56e75e13be653d17969c257c26d4. The incremental review since sha256:289878b987ca9546e9114f2b3a7ef8bdd6d86814e7e9df0e3067c65e0d669e12 used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. Five host entries changed. All seven product partitions and the independent adapter were rechecked. Only the 64 isolated tooling entries retained coverage with unchanged digests, standards, scope and callers.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Compared the resolved script and Git helper changes with compatibility fixtures, index reservation lifetime, cleanup boundaries and command documentation, including changes cancelled by later edits.
- Activation (primary) — Traced selection through duplicate-key and settings validation before child start, then credentials, the handshake, lease lifetime and shutdown.
- Resources (specialist:authorization/trust) — Checked project receipt identity against canonical roots, project and personal grants, model configuration, resource loading, MCP scope, callbacks and delegated tools.
- Routing (specialist:persistence/state) — Rechecked host and adapter ID matching, stale selections, replies, archiving and both checkout identities. Reviewed fixture Git isolation with alternate indexes, user signing policy and local hooks.
- Tasks (specialist:authorization/trust) — Checked per-session scheduling and global capacity, queue and wait budgets, approvals, denial, expiration, child policy, process supervision and cancellation.
- Ownership (specialist:persistence/state) — Checked IPC authentication, draining, transfer and terminal prompts. The coordinator rechecks the task checkout before local history, execution and transfer in either direction.
- Recovery (primary) — Checked ownership recovery, durable admission, interrupted notices, result receipts and retry, loss of a return acknowledgement and the MCP warning on restart.
- Documentation (primary) — Compared the service guide, seven profiles and module boundaries with the actual paths, adapter setup, 36 operator examples, fixture and production coverage.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
None.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. REQ-001–013, NFR-001–002, constraints, decisions, exclusions, T001–015 and examples A1–F4 were checked. Offline acceptance excludes live tenant delivery, tenant permissions and card rendering.
- O30-001 verified — TestRepoIsolatesCallerGitConfig covers signing under both HOME and XDG_CONFIG_HOME. The fixture uses its own configuration for setup commands after removing inherited Git variables. Caller index and repository snapshot tests pass, including a separate temporary account with signing required. Production Git and explicit test hooks retain their own settings.
- O30-002 verified — TestServiceHostConfigDuplicates rejects repeated and escaped IDs, overlapping top-level fields, root and grant aliases and repeated scheduler values. Struct fields use case-insensitive comparison on the same JSON bytes, while Client and client resolve to distinct roots. The host checks configuration before channel activation. Existing grants and personal and group selection remain intact.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration, runtime, modelinvoke, childruntime, session, tools and toolpolicy with service, control, scope, recovery, archive, parent and child shell and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
None.

[Previous review](#round-30) · [Treatment and verification](implementation.md#repair-31) · [Next review](#round-32)

<a id="round-32"></a>

## Round 32 · complete · PASS

Source round `2c712ce9425d77a13c3f6c2340f54228`. [Implementation response](implementation.md#repair-32).

### Verdict
**PASS** — No admitted defect or unresolved obligation remains. P0 0, P1 0, P2 0, P3 0.

### Scope
Default selection in /Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1223-00121v-feishu-extension on 2026-1223-00121v-feishu-extension at 3eff0c7384e165dd3ee4a195b2a36614608a9f5a. Base origin/main at 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca, merge base 62d6956e2ed280cc3d4f01ea47922f89cf69a9ca. No single-commit selector, parent or extra focus. The explicit feature is .codexspec/specs/2026-1223-00121v-feishu-extension.
Of 203 entries (66 committed, 0 staged, 66 unstaged, 74 untracked), 201 were reviewed. The codexspec-process-records-v1 projection withholds .codexspec/specs/2026-1223-00121v-feishu-extension/implementation.md and .codexspec/specs/2026-1223-00121v-feishu-extension/review-code.md for separate archive validation.
Fingerprint sha256:381494c78cf6145421997b1b2cbd54d710df56e75e13be653d17969c257c26d4. The complete review with fresh coverage used reviewer decision mode, an isolated primary and separate isolated authorization/trust and persistence/state specialists. Fresh coverage of the complete host selection and independent adapter. No prior coverage or review conclusions were carried forward.
Risks covered include authorization and trust for package selection and actions, command execution and filesystem paths for Git and tools, input parsing, settings and credential propagation, persistence and concurrent ownership, provider and transport behavior, CLI compatibility and build dependencies. The independent adapter was examined as an external dependency.
- Tooling (primary) — Checked both command variants, literal review paths and Git index handling against the final diff. Traced configuration, locking, ownership, active references and cleanup recovery.
- Activation (primary) — Traced selection through duplicate-key and settings validation before child start, then credentials, the handshake, lease lifetime and shutdown.
- Resources (specialist:authorization/trust) — Traced effective grants, model selection, credentials, project receipts, service history, MCP reconnection and the boundary for delegated tools and personal resources.
- Routing (specialist:persistence/state) — Rechecked host and adapter ID matching, stale selections, replies, archiving and both checkout identities. Reviewed fixture Git isolation with alternate indexes, user signing policy and local hooks.
- Tasks (specialist:authorization/trust) — Followed the scheduler through decisions and delivery. Checked all three clocks, capacity, denial, late or duplicate actions, tool and process lifetimes and cancellation.
- Ownership (specialist:persistence/state) — Checked terminal authentication, draining and withdrawal, worktree and transcript validation, local-only work, consent to return, lost acknowledgement and recovery.
- Recovery (primary) — Traced persistence and shutdown through interrupted notices, unresolved external effects, deduplication and per-part delivery retry in the independent channel.
- Documentation (primary) — Compared the service guide, seven profiles and module boundaries with the actual paths, adapter setup, 36 operator examples, fixture and production coverage.
All applicable dimensions were examined. LOG — Project selection, version checks and state transitions. BUS — Ownership, archive, attribution and turn budgets. SEC — Credential handling, sender and endpoint authorization. CON — Admission locks, cancellation and control leases. ROB — Git failure, transport errors and recovery. PER — Bounded queues, card pages and long history. MAI — Shared validation and production test paths. LANG-GO — Go context, goroutines, process ownership and storage. LANG-SHELL — Review path handling and shell fixtures. LANG-PYTHON — Index reservations, compatibility checks and offline integration.

### Findings
None.

#### Maintenance Suggestions
None.

### Requirements Coverage
Complete. REQ-001–013, NFR-001–002, constraints, decisions, exclusions, T001–015 and examples A1–F4 were checked. Offline acceptance excludes live tenant delivery, tenant permissions and card rendering.

### Verification Summary
- Host commands used the selected checkout with external Go caches and content checks before and after every invocation. go test -p 1 -timeout 30m ./..., go vet -p 3 ./..., git diff --check against the merge base and gofmt -l on selected Go files exited 0.
- Host go test -race -p 2 on internal/service, cmd/vulpine, extensionproc, packageconfig, packageloader, agenthost, mcpintegration, runtime, modelinvoke, childruntime, session, tools and toolpolicy with service, control, scope, recovery, archive, parent and child shell and deadline test filters exited 0.
- Host bash -n for review-context.sh and Python AST checks of the cleanup and index helpers exited 0.
- In the independent adapter, go test ./..., go test -race ./... and go vet ./... with and without -tags fixture exited 0. Python -B offline_test.py with the selected host and an isolated adapter copy exited 0.
- Host python3.13 -B scripts/test_codexspec_compat.py exited 0.

### Coverage Gaps
None.

[Previous review](#round-31) · [Treatment and verification](implementation.md#repair-32) · [Final verification](implementation.md#final-verification)
