# Implementation record · Feishu service

## Current status

- **Delivery status**: complete
- **Implementation**: T001–T015 complete in the feature worktree and independent Feishu repository.
- **Latest code review**: Round 32 · complete · PASS
- **Final complete review**: Round 32 · complete · PASS
- **Verification**: 99 findings and 3 maintenance suggestions addressed and rechecked. [Final verification](#final-verification)
- **Record checks**: Complete. Reviewed original reports, responses, follow-up decisions, evidence and links.
- **Authority**: [Requirements](requirements.md), [tasks](tasks.md)
- **Review history**: [Review record](review-code.md)

## Initial implementation

<a id="implementation-1"></a>

### Implementation 1 — Service contract

T001. The package parser rejected the new service field and the channel test could not build before the protocol type existed. Added the versioned frame contract and tested valid handshake, input and output alongside unsupported versions and unknown control actions. `go test ./internal/service` passed for the protocol. The independent package has its own local Git repository per CON-001.

<a id="implementation-2"></a>

### Implementation 2 — Installed services and application state

T001–T007. Added explicit package activation, a generation lease, child and credential lifetime handling, application-scoped persistence, project and session selection, per-session Git worktrees, a FIFO scheduler, sender-bound responses and exclusive control transitions. The channel is active only after explicit startup. Session and process tests used temporary homes, real Git checkouts and isolated child executables. The service tests cover duplicate delivery, invalid authorization, separate group selections, a retained archive, missing worktrees, draining and restart. The package tests exercised idle install and list, scope rejection, credential separation, shutdown and lease release.

<a id="implementation-3"></a>

### Implementation 3 — Runtime, adapter and command

T008–T013. Added a service host with session-only memory, project resource scope and explicit personal grants. Local and remote control use the same worktree and history. The independent repository owns the Feishu connection, authorization, event and card handling, delivery and receipt records. The CLI starts the installed package with the configured model and issues authenticated terminal control requests. Tests of service resources, child contexts, approval handling and lost control passed. The neutral installed package fixture covers normal startup, incompatible handshake and disconnect. The POSIX fixture is skipped on Windows.

## Repairs and significant events

<a id="event-1"></a>

### Event 1 — Integration failures

The service runner test showed a missing question tool. The callback now reaches the current controller in parent and child runs. A separate service profile was needed on the explicit scenario path as well. The offline command test exposed ChatGPT-only validation of a local API model. Launch now uses the ordinary CLI's provider-aware check before starting the child. The installed-package test and the separate package's offline test passed with local endpoints.

<a id="event-2"></a>

### Event 2 — Recovery and feedback

Tests exposed a partially saved first delivery, a missing background write failure signal and an approval without visible confirmation. Publish the new session, deduplication entry and pending task in one replacement, signal the foreground on persistence failure, and confirm successful decisions separately from transport receipt. Recovery tests passed. The adapter records successful delivery by part to reduce duplicate notifications after a lost acknowledgement. Its recovery tests and a second installation exercise passed. The timeout test required the last known tool and an explicit indication of uncertain effects while holding the session until stop confirmation.

<a id="event-3"></a>

### Event 3 — Build and test timing

The first parallel host suite timed out in the CLI, benchmark, package loader and preview tests under concurrent compilation. A repeat with bounded package parallelism and an extended package timeout passed without changing test assertions. A separate verification run exceeded a benchmark fixture filename limit in a long temporary path. The native temporary directory resolved that failure. The adapter passed normal and fixture-tagged Go tests, race checks, vet and both distribution builds. The deployment boundary stays offline per [CON-005](requirements.md#con-005-verify-both-repositories-offline).

<a id="event-4"></a>

### Event 4 — Concurrent decisions and delivery

The developer interoperability check led to regression tests for delayed approvals, selection ambiguity and interrupted outbound results. The tests reproduced approval after the human wait deadline and after the adapter response window. The host now checks both deadlines when applying a decision, checks elapsed queue and execution budgets on transitions and withholds unrelated progress while a question is open. Only a failed final notification is retried with its original identity. The adapter deduplicates delivered parts, pages large selectors and keeps each page usable. Two ordinary inputs under load exceeded the adapter's acknowledgement window in an offline run. Both completed without repeated work.

T014 and T015 exercised real installation, separate local models and channel transport, approvals, questions, takeover and restart through `python3 -B offline_test.py <host-checkout>`. The channel tests, fixture and production builds, host race checks and the lost-return-receipt test passed. Checked the operator guide's JSON against the example and matched all 36 acceptance IDs. A manual tenant run remains outside the approved verification scope.

<a id="repair-1"></a>

### Response to [round 1](review-code.md#round-1)

The primary and two specialists independently examined the host, the installed command pairs and the Feishu adapter as an external dependency. Merging repeated observations produced 22 findings and two maintenance suggestions. The fixes below retain all original IDs. No finding was waived.

- **F-001–003.** Compared the committed upgrade with the earlier repository-specific fixes in `49222d7`. Both tests in `scripts/test_codexspec_compat.py` failed before treatment. The operator explicitly authorized restoring the two compatibility changes in the feature checkout. Restored literal path handling and both index helpers, including ownership rechecking on cleanup. Compared all three files byte-for-byte with the earlier fixes. The 0.7.36 installation record identifies the original upstream files and remains intact, as it did with the repository's original compatibility patch. Both Python tests passed, including the transient read and competing-writer cases.
- **F-004, F-012, F-013, F-017.** A directory alone did not establish the intended Git checkout. A subdirectory inherited the parent, a test used a caller-selected index and a checkout hook held a pipe after its parent exited. Validate the root and HEAD at startup, creation and reuse. Remove inherited Git overrides before starting tools. Isolate test fixtures, supervise Git descendants and limit output and wait times. Updated the dependency contract and architecture checks. Root, environment, occupied-directory, hook, output limit and caller-preservation tests passed.
- **F-005–008, F-018–021.** Reproduced missed waiting notices, a second-line withdrawal lost to ordinary input, oversized history, local work exceeding capacity, invalid checkout transfers and a failed runtime save followed by release. Report pending work at the ownership transition. Keep reading withdrawals, chunk terminal results, drop obsolete answers, schedule local work through the shared queue and suppress its channel output. Recheck worktree and saved runtime state before release. The default list omits archives. Persist the current ownership notice, supersede stale transitions and replace a draining status after interrupted takeover. Checked withdrawal, lost acknowledgements, large Unicode history, local waits, restart and failure paths. Recovery now retains a result and its separate control update. The test distinguishes these two durable records.
- **F-009–011.** Explicit incompatible versions could change state after a valid handshake. An execution deadline could also wait on a busy admission lock and bulk recovery could exceed pipe capacity. Validate every supplied version, cancel under an independent clock lock and drive a limited recovery window by receipts. The tests rejected incompatible input and receipts, cancelled with the admission lock held and drained 300 results. Preserved the original startup diagnostic after the installed-package test detected a wording regression.
- **F-014–016, F-022.** Reconstructing a model from public fields discarded credential provenance and image-input settings. The local redirect fixture reproduced cross-origin forwarding with both affected providers. Pass the resolved settings through the internal service composition and validate the endpoint and registration before launch. The parent shell now uses a supervisor. The original detached-write probe reproduced a late write and the managed run prevented it. Ordinary CLI behavior is unchanged.
- **M-001, M-002.** Removed the parallel test-only admission method. A snapshot of a real blocked run drives restart verification through the production entry. Shared package-name validation now checks length and reserved names at the CLI boundary as well as the manifest.

The installed offline exercise passed again, including actual tool decisions, local history and return, continuation after restart and duplicate suppression. The next review separately checked these fixes.

[Re-review](review-code.md#round-2) · [Next response](#repair-2)

<a id="repair-2"></a>

### Response to [round 2](review-code.md#round-2)

The [first review](review-code.md#round-1) repairs passed the full host suite, vet, targeted race checks, helper compatibility tests and installed-package exercise. The independent reviewers verified both maintenance suggestions and 18 of the 22 follow-up checks. Four needed further checks of version presence, cancellation, original credentials and process lifetime. All eight second-round findings were taken into the next repair set.

- **F-001.** The earlier service composition retained the resolved model and destination restrictions, but startup validation alone missed deletion of that login by another process. Both local redirect fixtures recorded fresh requests from existing and new sessions after logout. Each nonempty task now checks the original login at dispatch without selecting a replacement, as required by the prior onboarding decision. The same fixtures now observe zero further model requests and local history remains available.
- **F-002.** A project at the account home or a linked resource could bypass a personal grant. Scope tests first loaded personal MCP configuration, variables and skills through project aliases. Check MCP file identity before parsing. Use rooted directory access and single-link checks for service skills and commands. Covered same-root, linked, explicitly granted and independent project files, MCP reconnect and the existing separate package authorities. Ordinary discovery remains unchanged.
- **F-003, F-005.** The earlier shell supervision covered direct service tools. The same ownership rule also applies to hooks and embedded commands, including the explicit service scenario and granted skills. Delayed writes reproduced across 18 combinations of source, execution mode and command placement. Use the service supervisor during skill execution. A separate test reproduced approval before a tool's unconditional execution restriction. Classify hard denials before human or automatic approval and keep execution guards. Verified the delayed writers, forbidden commands and permitted foreground controls.
- **F-004.** This loss of ownership occurs on host death, independently of a tool returning normally. A subprocess exited without cleanup and a command wrote after another instance obtained the lock. On Unix, ownership anchors now hold the foreground service lock and terminate their own group on loss of the parent pipe. Only the anchors inherit the lock. Ordinary commands outside a service retain their existing release behavior. Windows continues to use Job Objects. The Unix crash probe and process tree tests passed.
- **F-006.** The independent timeout timer from round 1 worked, but the input loop still serialized valid user decisions behind unrelated Git activity. A blocked checkout and control-transfer probes reproduced the delay. Ordinary admissions now keep FIFO order and defer acknowledgement until persistence. Git runs outside the admission mutex. Receipts and time-sensitive actions have a separate dispatch path. Rechecked cancellation and approval during a real checkout hook, ownership checks and shutdown with an uncommitted admission.
- **F-007.** The service wrote a whole result, but the adapter applied its inbound network limit before splitting that result for Feishu. A replay larger than 8 MiB failed with a scanner error. The adapter reads one complete parent-provided JSON line, retaining network bounds. Reconstruction and the following acknowledgement passed. The two distributions were rebuilt and tested with both build configurations.
- **F-008.** The previous version check rejected unsupported nonzero numbers, but decoding still collapsed explicit zero and null into omission. Checked both sides of the pipe. Invalid versions failed before dispatch, including duplicate fields. Omitted ordinary metadata and explicit version 1 remained compatible.

[Previous response](#repair-1) · [Re-review](review-code.md#round-3) · [Next response](#repair-3)

<a id="repair-3"></a>

### Response to [round 3](review-code.md#round-3)

The [second review](review-code.md#round-2) repairs passed the host, adapter, race, compatibility and installation checks. Two runs under heavy build contention had failed on timing in the package probe or embedded shell. Repeating with serial package execution succeeded without weakening those assertions. Round 3 verified the login, personal-resource, version and large-result corrections. Six pending checks concerned the remaining variants of execution lifetime, policy and urgent input.

- **F-001.** A queued submission for a paused session could start after handoff or withdrawal. A second project's blocked checkout reproduced it. Capture the pause state on arrival, enforce it on explicit targets and apply it to implicit routes after resolving preceding selections in FIFO order. Keep the current-state check as well. Checked linked, selected and sole sessions, a different destination and an explicit resend after resumption.
- **F-002, F-006.** A standard timeout launcher could create another process group even with the supervisor active. A shell option that takes a value also hid the real argument to `-c`. Reject known group-changing launchers and parse nested shell options before permission review. Verified wrappers, absolute paths, nested shells, skill execution and ordinary foreground controls. These checks cover recognizable launch syntax. Untrusted third-party executables still require an appropriate operating system boundary.
- **F-003, local tools.** A cancelled worker request could lose its correlation before the handler cleaned up. Cooperative and stalled handlers reproduced this independently of process-group supervision. Service runs now wait for a final reply within the existing cleanup interval, then close and reap an unresponsive worker. Preserve a failed cleanup for the session's next safety check. Verified both handler modes, failure during cleanup and unchanged cancellation behavior for ordinary callers.
- **F-003, external MCP.** A real stdio server received cancellation and could still finish a write after the local client returned. Comparing Pi 1.4.0 ordinary handler cancellation and its [MCP client](https://github.com/earendil-works/pi/blob/v1.4.0/packages/mcp/src/client.ts#L522-L539) confirmed the different completion boundaries. The user clarified [NEED-011 and F2](requirements.md). Wait for the local call and include an explicit warning about unconfirmed remote effects in the terminal result before allowing subsequent work and transfer. No manual unlock or replay. An isolated service with a loopback model, a Git checkout and a real MCP child exercised cancellation, timeout, successful completion and delayed runner return. Warnings accompanied the interrupted cases only. Remote work could outlast local cancellation. That overlap is accepted for external MCP.
- **F-004.** Protected user files could reach permission review before the execution check. Classify protected paths first, considering the effective working directory, account home and file identity. Keep the execution check. Verified direct paths, aliases and ordinary external file approvals across read, write and edit.
- **F-005.** The host processed urgent actions independently, but a synchronous wait for an ordinary acknowledgement still blocked each adapter reader. A delayed intake reproduced the missed deadline. Bound ordinary and urgent requests separately, keep host writes ordered and wait for persistence before acknowledging delivery to the platform. Checked the real WebSocket reader and fixture reader under delay, capacity and ordering.
- **F-007.** The service history reader imposed a separate 10 MiB limit after JSON escaping. Restart, append and takeover failed with an 11 MiB message or a 2 MiB string of ampersands. Grow the service reader as needed and identify service history on local reads. Confirmed readback, append, handoff, malformed-record failure and the unchanged ordinary-session limit. Memory use grows with the encoded service record. The protocol description also makes the separate inbound and parent-result limits explicit.

[Previous response](#repair-2) · [Re-review](review-code.md#round-4) · [Next response](#repair-4)

<a id="repair-4"></a>

### Response to [round 4](review-code.md#round-4)

The [third review](review-code.md#round-3) repairs passed all 15 checks, including both adapter builds and the installed-package exercise. The production binary matched a new build from the same sources. Independent review verified nine of the thirteen checks. Four remained open across direct channel replies, warning delivery after disconnect, foreground operands and history comparison. Round 4 added the failed card update case.

- **F-001.** The earlier slow acknowledgement fix released the reader after a host write. A local adapter notice has no such write. Blocking its direct reply prevented an approval from reaching the host for identity, denial, unbound group, invalid command and unmatched reply inputs. Signal that routing has finished before starting the local IM request. Each event still waits for its own delivery outcome. Repeated race checks passed for all five notices, valid actions and failed delivery on both build configurations.
- **F-002.** A cancelled local MCP call was observed, but the warning disappeared with the terminal response on disconnect. Store only an uncertainty flag for that local session. Show it on attachment with saved history, preserve it across disconnects and service restarts and clear it after a new instruction or confirmed return. A failed terminal write now ends the client before it can read a handoff instruction. Checked disconnect, failed display, repeated attachment, restart, connected completion, successful calls and pre-dispatch cancellation. Local results stay off the channel.
- **F-003.** Earlier checks found missing launchers. Here, the same name used as data caused a false denial. Both the grep pattern in a foreground xargs pipeline and an archive member called script reproduced it. Parse executable positions, options with values and explicit command options for the affected wrappers. Paired tests distinguish ordinary foreground arguments from actual launchers, including archive options, option clusters and command strings.
- **F-004.** Independent of the receipt timer, the adapter deleted the card ID before learning whether the platform had accepted a visible update. Failed progress and decision updates were lost while result text was already recorded. Revoke action tokens immediately, retire each display target after a successful update and persist it even when all text parts were skipped. Prevent a new decision from replacing a failed update. A related test reproduced an incorrect success after a failed receipt save. Verified individual and combined patch failures, storage failure and recovery over two reloads without repeated successful text.
- **F-005.** The history reader accepted a saved message, but bytewise comparison still rejected it when a 2,048-byte preview split a UTF-8 character. A real file read of 60,000 bytes of Chinese text reproduced the failure twice. Compare the common encoding directly. For mismatches involving replacement escapes, repeat the storage round trip using the exact record type. Tests cover transfer, visible history, compaction, genuine edits, literal escapes and large integer differences.

[Previous response](#repair-3) · [Re-review](review-code.md#round-5) · [Next response](#repair-5)

<a id="repair-5"></a>

### Response to [round 5](review-code.md#round-5)

The [fourth review](review-code.md#round-4) repairs passed the host suite and all fifteen independent verification commands. The fifth review verified six follow-up checks and kept three open for delayed receipts and normal Shell behavior. Four defects required correction.

- **F-001.** The project picker rejected the current message but left an obsolete default in storage. Restored authorization then reactivated it without a choice. Distinguish an unseen preference from an invalidated one when the host checks a private selection. Require a new explicit choice after observed revocation, including after a restart. Verified a remaining project, no grants at host routing, linked replies and group and user isolation. A denial handled entirely inside a channel does not provide the host with a new authorization snapshot.
- **F-002.** Successful patch processing from round 4 still relied on expiring evidence for delivered text. A simulated 25-hour delay, a different result and a restart caused a second submission of all delivered parts when a patch failed, or the first delivered part when an intermediate send failed. Mark the part receipts as pending until text and cards have all succeeded. Start the retention period on completion. Retried after two reloads, checked each part was submitted once and confirmed old completed entries still expire. This verifies the adapter's send calls. Actual platform duplicate suppression was outside the offline scope.
- **F-003.** Terminal results propagated output failures after round 4, but other prompts ignored them. Piped input still approved or returned a session when selection, operation or privacy information failed to display. Route each write through one checked path before consuming input. An error or short write closes the client, preserving the local pause on an attached session. Eleven buffered-input cases and a short progress write first failed and then passed. The control race tests passed.
- **F-004.** The wrapper fix addressed arguments. Here the command itself was a literal `[` misclassified as a glob, or a `[[ … ]]` test without a call expression. Five foreground checks failed before the fix. Recognize the literal builtin and the Bash conditional node without skipping its children. Confirmed ordinary permission review, denial of forbidden branches and substitutions and the unchanged child profile.

[Previous response](#repair-4) · [Re-review](review-code.md#round-6) · [Next response](#repair-6)

<a id="repair-6"></a>

### Response to [round 6](review-code.md#round-6)

The [fifth review](review-code.md#round-5) repairs passed the full suite, both adapter builds and all fifteen review commands. Six obligations closed. The host now invalidated a revoked preference when it received the current project list, but the independent channel did not send an update on some private refusals.

- **F-001.** The installed-package test with the earlier adapter reproduced the problem twice. A private user selected a project, lost all grants and received a denial. After restart with both projects restored, the next unqualified task was queued in the old project. The prior host test supplied a list that this path never sent. A private refusal after membership checks now conveys only an access update. It carries no rejected task content, can only invalidate an obsolete choice and requires acknowledgement after persistence. Identity queries and group notices remain independent. Rechecked empty grants, refused selections, links, stale actions, ordering, repeated input and failed saves. The same installed test now shows the picker after restoring both grants. The model received no call before explicit selection and resubmission and exactly one call afterward.

[Previous response](#repair-5) · [Re-review](review-code.md#round-7) · [Next response](#repair-7)

<a id="repair-7"></a>

### Response to [round 7](review-code.md#round-7)

The [sixth review](review-code.md#round-6) repairs passed the 15 verification commands. Independent review verified both remaining preference obligations, including the cross-component refusal and restart. It also identified two separate selection issues.

- **F-001.** A task consisting of the word `archived` and an attempted duplicate session name both opened an archive-only selector. Only the explicit sessions operation may request this view. The two failures and ordinary and archived picker controls passed, together with default selection, linked reply and archive restoration tests.
- **F-002.** A failed first progress send discarded the incoming topic before the adapter linked the host-selected session. Following up on that topic could then resolve to a colleague's unrelated default. The adapter now keeps the originating chat and topic IDs without the prompt and records the association before calling the platform. Verified a failed send, restart after failure and restart before any progress event. The interrupted result and follow-ups by topic, original ID and generated ID kept the expected session, and a different chat could not reuse the topic.

The parallel full-suite run hit deadlines in the independent Git installation probe, the forked TUI worker probe and the directory-activity preview. A serial full-suite run passed all three without changing their assertions or timeouts. Vet, the compatibility tests, both adapter configurations and the installed-channel exercise also passed.

[Previous response](#repair-6) · [Re-review](review-code.md#round-8) · [Next response](#repair-8)

<a id="repair-8"></a>

### Response to [round 8](review-code.md#round-8)

Both round 7 obligations passed. These five defects had separate causes.

- **F-001.** A second sender could enter the wrong session before the first route was processed, including after restart. Reproduced both unresolved inputs and an already buffered decision. The adapter now uses a known host decision as soon as it reads the frame. While the first message is unresolved it asks a different delivery to retry or reply to the target rather than using that sender's default. Checked original redelivery, unrelated topics, buffered progress and repeated follow-ups after binding.
- **F-002.** Private archive-view, select, archive and restore actions omitted the originating project. All four returned the new project's selector after a switch. The adapter carries the project and the host reports an expired card if it differs from the current selection. Verified the switch, continued use of the new preference and its valid archive view.
- **F-003.** The service lost descriptions and offered one-click responses for multi-select questions. Both controllers now receive the choices and their descriptions in the prompt and collect all selected labels as one text response. Single-choice buttons and the original question key remain intact. Checked both modes, free-text delivery and late control loss.
- **F-004.** Reproduced the Windows build mismatch by checking the production and test package contents for the executable expected by Go process lookup. Match the file to the target and write the packaged manifest with that exact command. Temporary production, fixture and offline builder outputs all passed for Windows amd64 and arm64 and native macOS arm64. The Windows checks covered PE architecture and manifest agreement. No Windows process or PowerShell session was run. The full restart exercise uses POSIX signals.
- **F-005.** A Linux/386 CLI build failed on the selected checkout while the original built successfully. Compare the configured seconds as an int64 to avoid narrowing the constant. The identical cross-build then succeeded.

The serial host suite, vet, both compatibility tests, both adapter builds with race checks, and the isolated installation exercise passed. All 54 task scenarios map to 110 distinct named checks, and all 36 acceptance examples match.

[Previous response](#repair-7) · [Re-review](review-code.md#round-9) · [Next response](#repair-9)

<a id="repair-9"></a>

### Response to [round 9](review-code.md#round-9)

The review verified the picker project, multiple-choice, Windows packaging and integer-width corrections. It kept O8-001 open for duplicate and recovery paths that lack a later routing event. The CLI also cross-compiled for Linux/386 and Windows amd64 and arm64. No guest OS was used.

- **F-001.** The earlier delay test always supplied a later host event. A real duplicate only received an acknowledgement, so a second selector delivery could leave a pending topic indefinitely. A command saved just before disconnect could also lose its routing response. Tests first reproduced an empty duplicate acknowledgement, an unavailable recovery lookup and blocked follow-ups. For a tracked source the host now persists the chat and delivery ID to session association with the admission. Original and duplicate acknowledgements report whether a session was chosen. A read-only lookup resolves unfinished sources before further intake. It carries no prompt or permission. The installed adapter exercise redelivered a selector and simulated losing the first creation response across restart. Both subsequent tasks reached the intended session without replay. Checked an unrelated chat, missing association and malformed lookups.
- **F-002.** The local provider saw no reasoning effort on four requests, and preflight accepted an unsupported protocol value. Reuse CLI preference loading and validation before activation and carry the chosen value with the resolved model through local and channel turns. Checked the selected value, changes during service life, restart with automatic selection, missing values, independent Claude settings and redaction on invalid input.
- **F-003.** The first race run failed with invalid JSON during a large takeover transfer. An unchanged repeat of all 15 commands passed. A controlled partial write reproduced an error frame appended to a broken result or interaction, and a short write without an error went undetected. The connection now closes on the first failed frame, preserves that error and rejects a truncated line. Smaller 64 KiB text chunks bound the size of an escaped write. Verified all three interrupted writes leave control paused and retained the original large-history test, timeout and assertions.

The full serial host suite, vet, both compatibility tests, the two adapter builds with race checks and the isolated installation exercise passed. The coverage map includes 114 checks for the 54 scenarios.

[Previous response](#repair-8) · [Re-review](review-code.md#round-10) · [Next response](#repair-10)

<a id="repair-10"></a>

### Response to [round 10](review-code.md#round-10)

The effort and interrupted-write checks passed. Two routing checks remained open for different triggers. The earlier fixes still protect an unbound topic from an unrelated personal default and allow a single duplicate to resolve. These cases concern competing references, missing coverage of ordinary source IDs and the order of multiple recovered decisions. All three corrections are in the independent adapter.

- **F-001.** Reproduced a direct reply to a pending command resolving through an older root and a pending root resolving through a known topic. Check pending state at each reference before trying the weaker one. Verified that the resolved direct link wins without changing the established topic.
- **F-002.** The non-threaded command lacked a durable link after a failed notice. Track every ordinary input, retaining only identifiers. Preserve reply mode without creating an empty topic. Verified private and group messages, original and retried inputs and a failed delivery across restarts. The installed package test also dropped the ordinary creation response and recovered its target before a colleague's reply.
- **F-003.** Delivering the second acknowledgement first reproduced the incorrect permanent binding. Preserve original source order across redelivery and restart. A later decision can supply a direct link while the earliest unresolved input still blocks a topic decision. Reversed the acknowledgements across restarts and checked both an earlier valid choice and an earlier outcome with no session.

Both independent builds passed unit, race and vet checks. The serial host suite, compatibility tests and installed-package run passed with 116 distinct checks across 54 task scenarios and all 36 example IDs matched.

[Previous response](#repair-9) · [Re-review](review-code.md#round-11) · [Next response](#repair-11)

<a id="repair-11"></a>

### Response to [round 11](review-code.md#round-11)

The direct-reference priority and out-of-order confirmations passed re-review. A separate failure occurred before any host input. When the first metadata write failed, the adapter retained an uncommitted source in memory. A second copy skipped the write, and a different input could be blocked behind a decision that would never arrive. TestSourcePersistenceFailure reproduced both outcomes. The adapter now removes just the new source on failure while it still holds the lock. Two failed writes submit nothing. After the directory becomes writable, the same delivery can be saved and submitted once, or a different command can establish the topic immediately. Checked ordinary and threaded inputs in private and group chats and a later failed association write followed by recovery.

The full serial suite, both compatibility checks, both adapter configurations with race detection, vet and the installed-package exercise passed. All 54 scenarios map to 117 named checks.

[Previous response](#repair-10) · [Re-review](review-code.md#round-12) · [Next response](#repair-12)

<a id="repair-12"></a>

### Response to [round 12](review-code.md#round-12)

The save-failure correction passed. The review verified ordinary and threaded recovery, including concurrent selections. The unresolved duplicate check involved a narrower scheduling window that the sequential confirmation test did not exercise.

- **F-001.** Paused the submitter after its acknowledgement was consumed but before deferred cleanup. A redelivery recorded a fresh source, then failed with a duplicate waiter before writing to the host. Now the receiver removes the exact waiter before it clears the source. Delayed cleanup only deletes its own entry. TestOverlappingSourceAck verifies a new submission receives its own acknowledgement and leaves the topic usable.
- **F-002.** With a live cached conversation and a damaged log, both controllers made an unexpected second model request. Apply the stored-session check before every user turn, as for history and handoff. TestServiceRunnerRequiresSavedHistory truncates a log or changes a valid message, asserts no new provider request, tool interaction or file change, then restores the original log and verifies a successful turn and handoff check.

Both adapter builds passed their suites, vet and race checks. The serial host suite, compatibility tests and offline installed exercise passed. The 54 scenarios now reference 119 distinct named checks.

[Previous response](#repair-11) · [Re-review](review-code.md#round-13) · [Next response](#repair-13)

<a id="repair-13"></a>

### Response to [round 13](review-code.md#round-13)

The earlier overlapping duplicate and live-history checks passed. Recovery after a restart still had two failure modes.

- **F-001.** TestServiceRestoredSummary reproduced a restored summary claiming sequence zero in an empty log. History display and handoff accepted the session and the next model request omitted its new user message. The service now checks the range of a nonempty summary against the log before caching it. Empty history with claimed coverage, coverage beyond the available records and negative indices all block display, handoff and execution. Once restored, the same runner sends both the valid summary and the new instruction.
- **F-002.** A valid final JSON object without a newline joined directly to the next object on append. TestServiceHistoryLineEndings reproduced this with a new handle and a reused sequence. The service checks the delimiter on read and before append, leaving the damaged file intact. Empty files, LF and CRLF are accepted, and ordinary CLI reading keeps its existing behavior. TestServiceRunnerRequiresSavedHistory covers the missing delimiter for both controllers.

One unchanged TUI preview build test exceeded its three-second limit. The serial rerun passed without changes to the code or assertions, along with vet, compatibility checks and the offline package exercise. The 54 scenarios reference 121 distinct checks.

[Previous response](#repair-12) · [Re-review](review-code.md#round-14) · [Next response](#repair-14)

<a id="repair-14"></a>

### Response to [round 14](review-code.md#round-14)

The restored summary, append delimiter and live-history obligations all passed. Two other interruptions affected continuation.

- **F-001.** TestServiceInterruptedQuestion cancelled an actual question through the service controller. A local provider requiring paired tool results rejected the next instruction on takeover. The service now adds an untrusted error for each missing answer in the model projection, indicating that the outcome is unknown. It leaves stored history intact. The same question was asked just once and the subsequent local and restarted remote turns both succeeded. TestServiceInterruptedBatch verifies a saved result, an unanswered call, a later denial reusing the ID, summary coverage and ordinary CLI compatibility. Neither projection executes a tool.
- **F-002.** An installed fixture left a helper holding the channel output pipe. The host waited for the parent's deadline before readiness and returned as if stopped normally after readiness. It now observes process exit separately and allows up to 250 ms for a final diagnostic before signalling a disconnect. TestInstalledServiceLaunch covers both cases, a final error frame, unsupported version, normal foreground cancellation, endpoint removal and reacquiring the instance lock.

The serial host suite, vet, both compatibility checks and offline installed exercise passed. The 54 scenarios now reference 123 distinct named checks.

[Previous response](#repair-13) · [Re-review](review-code.md#round-15) · [Next response](#repair-15)

<a id="repair-15"></a>

### Response to [round 15](review-code.md#round-15)

The first host command in this review reached deadlines in two unchanged TUI preview fixtures. An unchanged repeat of all 15 commands passed. The ordinary interruption and direct-exit tests passed. The remaining cases involved result identification and competing terminal signals.

- **F-001.** With a mixed batch the first tool output appeared as user input on takeover. A later answer appeared twice in the model context, once as a false interruption. TestServiceMixedToolResults and TestServiceHistoryMixedResults reproduced both failures. The shared reader now matches the saved prefix by run, role, call order and supplied identifiers. It stops at a new run, preserving its prompt even if the previous call had no ID. Tested zero through three saved results, including an empty result, and kept the original transcript unchanged.
- **F-002.** A broken replay write could replace a specific diagnostic with a pipe error, and late input could reach the reader. TestServiceTransportDiagnostic reproduced both failures with a controlled clock. A single terminal report now gives the scanner a bounded opportunity to deliver the final error while ordinary intake stops. Verified a diagnostic read before failure, one arriving during cleanup and a silent open pipe. Reran the installed fixture covering inherited pipes, final diagnostics and lock recovery.

The transport tests passed 100 consecutive repetitions. During full verification a separate installed worker probe exceeded its deadline. An unmodified repeat of the serial host suite, vet, both compatibility tests and offline installation exercise passed. All 54 scenarios map to 126 distinct checks and the 36 examples match.

[Previous response](#repair-14) · [Re-review](review-code.md#round-16) · [Next response](#repair-16)

<a id="repair-16"></a>

### Response to [round 16](review-code.md#round-16)

The shutdown and diagnostic obligations passed. Within the runtime, positional recovery also distinguished saved answers from interruptions. The remaining defect concerned the next consumer. The provider encoder and both compaction paths interpret an empty call ID as an ordinary message.

- **F-001.** TestServiceProviderToolPairs reproduced a user-role result on a live call and on resuming completed and interrupted batches. TestServiceToolPairProjection found missing IDs in the input for both compaction paths. The service now gives anonymous calls and their corresponding results the same deterministic ID on detached copies. It preserves supplied IDs, avoids collisions within the batch, keeps generated associations untrusted and resets them on a new run. Raw history and the ordinary CLI are unchanged. The local provider observed each tool response once, with no replay, and the next prompt once on restart. A separate temporary test fed the 12-call snapshots into the actual message and record split functions. Zero, one and twelve saved results kept the projected batch together for retained windows of two through thirteen messages. Each durable cut within saved results moved back to the request.

The first full check after repair encountered package probe deadlines and a worker build that ran out of disk space. With space available again, the unchanged serial suite, vet, two compatibility checks and offline package exercise passed. The 54 scenarios now reference 128 checks. All 36 acceptance examples match.

[Previous response](#repair-15) · [Re-review](review-code.md#round-17) · [Next response](#repair-17)

<a id="repair-17"></a>

### Response to [round 17](review-code.md#round-17)

The previous correction protected the parent model input, with actual calls and saved prefixes paired correctly. Two consumers still saw the original empty identifier. The child profile uses its own non-streaming model invoker, and the full-output writer runs before the model projection. Both require an identity before execution.

- **F-001.** TestServiceChildToolPairs observed a first result with role user and an empty identifier in both delegation and a forked skill. Service parent and child model adapters now opt into assigning absent identifiers when normalizing a provider response. Both child paths send the two results in order with their matching IDs. TestServiceMissingToolCallIDs checks isolation of provider-owned data, preservation of an explicit identifier and unchanged behavior with the option off. The earlier projection remains available for saved service history with missing IDs.
- **F-002.** TestServiceFullToolOutputs used four distinct 60,000-byte text files over two batches. Three anonymous calls and one explicit `unknown` could refer to the same file. With identifiers assigned before storage, all previews referenced the intended full text, including after a further restart. The loopback provider, transfer, approval, mixed-call and compaction input checks passed again.

One TUI preview directory-activity check reached its internal deadline. The unmodified serial host rerun, vet, both compatibility tests and isolated installation exercise passed. The 54 scenarios map to 131 named checks. All 36 examples match.

[Previous response](#repair-16) · [Re-review](review-code.md#round-18) · [Next response](#repair-18)

<a id="repair-18"></a>

### Response to [round 18](review-code.md#round-18)

The previous provider pairing and full-output obligations were verified for the parent, both types of child and stored results.

- **F-001.** TestServiceRunnerRequiresSavedHistory reproduced a successful local history read and a second remote provider request after removing the contents of a completed conversation before restart. The live comparison had no baseline on disk. Service storage now syncs the log and atomically records the session ID, length and SHA-256 of the acknowledged prefix. Both controllers refuse empty, shortened, unterminated or substituted history after use and can continue after restoration. TestServiceHistoryCheckpoint covers first use, a missing or corrupt checkpoint, a complete tail after interruption and a store-authorized rewind. Ordinary session files keep their original format.
- **F-002.** TestServiceSkillInvocationBeforeApproval observed six approval requests for one eligible fork and five ineligible calls. Only the eligible fork still prompts. The service skill constructor refuses invalid resolution or planning before approval, including aliases. Ordinary skills retain their human review fallback.
- **F-003.** TestServiceMCPResourceEligibilityBeforeApproval observed a prompt in each of nine ineligible cases. Service readers now check the current server, link origins and caller capabilities during assessment. A known eligible read still requires approval. A reconnect while approval is pending prevents the old call from running. Assessment does not wait for the server queue. The permission layer uses the tools package's read-only capability check to preserve the documented dependency boundary.

The serial suite, vet, both compatibility tests and isolated installation exercise passed. All 54 scenarios map to 134 named checks and all 36 examples match.

[Previous response](#repair-17) · [Re-review](review-code.md#round-19) · [Next response](#repair-19)

<a id="repair-19"></a>

### Response to [round 19](review-code.md#round-19)

Both approval fixes passed review. The saved prefix check protected an existing runtime. It could not detect the loss of an entire directory, so the original recovery obligation remained open.

- **F-001.** TestServiceRunnerRequiresSavedHistory reproduced a blank local display and a second remote invocation after omitting the sessions directory. The host now prepares empty history when it creates the checkout and persists that runtime ID with the chat before admitting work. Only a matching session can reopen. A first implementation cached the supplied ID even on a failed open, preventing recovery. Comparing against the opened session fixed that regression. The tests now reject missing parents at every level, empty and substituted identities, and damaged logs on both controllers. Restoring the files allows continuation. TestServicePublishedHistory covers unused worktrees and preparation failure.
- **F-002.** TestMissingPublishedState demonstrated duplicate admission after removal of state.json, both with a completed checkout and after a selector request alone. Moving the entire application directory reproduced the loss even with an internal marker. The host now records publication beside the directory before acknowledging admission, checks for surviving worktrees and runtime data, and permits an interrupted first checkout with its creation marker. TestMissingApplicationDirectory also checks a distinct new app and restoration of deduplication.
- **Related channel recovery.** Removing the adapter state could send a known topic to the current selection. TestMissingChannelStateAfterTopicSelection and TestChannelStateInitialization cover the independent adapter's publication marker, missing mapping file and valid first use. Restore the whole service directory together. Loss of both data and all independent indications of prior use is indistinguishable from a fresh installation.

Both package builds, normal and fixture tests, race checks and vet passed. The full serial host suite, compatibility tests and isolated install exercise passed. All 54 scenarios map to 140 checks and all 36 examples match.

[Previous response](#repair-18) · [Re-review](review-code.md#round-20) · [Next response](#repair-20)

<a id="repair-20"></a>

### Response to [round 20](review-code.md#round-20)

Independent review confirmed runtime identity, retained history and missing-state detection. A separate error concerned the order of two writes.

- **F-001.** TestServiceOwnershipPublicationFailure replaced the marker with a directory during takeover, handoff and first admission. All three operations reported failure after writing new state. A restart recovered the wrong controller in both directions and retained the failed admission. The store now creates a recoverable empty snapshot at first use, checks or creates the marker before each publication and ends the fallible update with the state rename. After each injected failure the retained snapshot and notices match their previous bytes. Restart recovers the original owner or an empty store. The access failure test now moves aside the initial empty snapshot before injecting its write fault.

The targeted race run passed for ownership, missing state, cancellation warning recovery, first use and failed writes. The serial full suite, vet, both compatibility tests and installed-channel exercise passed. The 54 scenarios map to 141 named checks and all 36 examples match.

[Previous response](#repair-19) · [Re-review](review-code.md#round-21) · [Next response](#repair-21)

<a id="repair-21"></a>

### Response to [round 21](review-code.md#round-21)

The first set of reviewers stopped when a usage limit interrupted their work. Replacement reviewers completed the checks on the unchanged selection and verified the publication fix. The persistence review had also identified an interruption window, which was traced and reproduced independently.

- **F-001.** In TestServiceMCPWarningAfterRestart the test runner reported external uncertainty twice and entered an approval wait. The recovery notice from a snapshot taken before shutdown retained only the generic interruption text. The service now persists the uncertainty on the corresponding pending remote task as soon as it is reported. Recovery includes one warning with the original attribution, leaves the next queued task unaffected and does not rerun either task. The interrupted-task test, normal completion, local disconnect, cancellation and ownership checks passed under the race detector. The separate local flag keeps terminal-only information out of the chat.

A coordinator restart interrupted collection of the full suite result. A fresh serial host run, vet, both compatibility tests, 142 checks across 54 scenarios and the 36-example comparison passed. A build from a copy without Git metadata failed a byte comparison. The original repository includes the Go VCS stamp. Rebuilding from that repository into a temporary output matched the production package byte for byte. The isolated-copy installed-channel exercise also passed.

[Previous response](#repair-20) · [Re-review](review-code.md#round-22) · [Next response](#repair-22)

<a id="repair-22"></a>

### Response to [round 22](review-code.md#round-22)

The restart left earlier reviews and their checksums intact. The previous procedure for computing individual file digests could not be reliably reconstructed. A fresh review of every partition therefore replaced incremental reuse. The reviewers verified the interrupted remote MCP warning in round 21.

- **F-001.** Both release commands in TestControlTerminalEscapesDisplay exposed terminal controls in the session list, header, destination, history, progress, approval, question, choices and final output. Control and direction characters now display as escape sequences. Fields stay on one line. The regression also checks multiline Chinese, combined emoji, explicit consent and the original option received by the service. TestControlTerminalInvalidPath then exposed a raw non-UTF-8 byte in a local filename. Quoting invalid fields fixed it. Both tests and the control and service suites passed.
- **F-002.** The outer shell parse skipped command strings consumed by builtins. TestManagedShellBuiltinCommands and TestManagedShellBuiltinOperands exposed 82 accepted cases across direct, nested and forwarded calls. The managed policy now joins eval operands, inspects trap actions, checks callbacks and key bindings, and follows jobs command arguments. Unknown commands are rejected before approval. The policy tests, foreground and ordinary data controls, child restrictions, service skill, development tool and termination checks passed.
- **F-003.** TestArchiveSupersedesControlNotice, TestRecoveryDropsArchivedControlNotice and TestControllerNoticesAndArchive reproduced stale availability notices after successful archive. Archiving now retires the matching ownership notice and timer before saving. Recovery discards older archived control notices. Rejected archives, task results, unrelated sessions and late receipts are covered. The three regressions passed twice and 16 focused service tests passed normally and with race detection.

The serial host suite, vet, compatibility tests, 149 named tests across 54 scenarios, all 36 example IDs, distribution comparison and installed offline exercise passed.

[Previous response](#repair-21) · [Re-review](review-code.md#round-23) · [Next response](#repair-23)

<a id="repair-23"></a>

### Response to [round 23](review-code.md#round-23)

The reviewers verified terminal display and archive recovery. O22-002 remained open because the builtin check still missed a second evaluation in completion word lists. The other two findings concerned service delegation and quote removal in forwarded script arguments. A first race run exceeded the two-second deadline in TestControlsDuringOwnershipChecks/return. The transfer releases the coordinator lock during the external check. No data race was reported. With the same code and limits, five focused race runs passed in both directions, followed by all 15 verification commands. The exact cause of the single delay was not established.

- **F-001.** A local Bash probe with printf demonstrated that a completion list supplied through a quoted variable still executes substitutions. The earlier test treated that input as inert. TestManagedShellCompletionWords reproduced 44 accepted cases including quoted, attached, forwarded and nested forms. The policy now parses list expansions and checks their command nodes. Unknown executable content is rejected. Tests retain plain lists, foreground substitutions and variable data on an ordinary prefix option.
- **F-002.** TestChildBashPolicyBeforeApproval reproduced one permission prompt through each of delegate_task and a skill fork. TestServiceChildBashChecksBothPolicies also reached a stub runner with the forbidden builtin forms. A service-only check alone admitted child-restricted Git and nested shell calls. Writable service children now require both policies in the shared pre-approval and execution check. The regression covers the original child restrictions, the service ceiling, malformed input, unchanged read-only and non-service behavior, and foreground work.
- **F-003.** TestManagedShellQuotedScripts first showed 52 misclassified scripts, then three unknown option values and twelve additional cases with combined options or a positional user. The shell classifier now removes one layer of quoting consistently, recognizes attached and separate script operands, and rejects uncertain command text. Tests cover shell options, archive programs and command wrappers. The same restrictions were verified through a service skill before any approval or side effect. Focused policy and service tool tests passed normally and with race detection.

The full host test suite and vet, both compatibility tests, 154 named checks across 54 scenarios, all 36 example IDs, the production distribution comparison and the installed offline exercise passed.

[Previous response](#repair-22) · [Re-review](review-code.md#round-24) · [Next response](#repair-24)

<a id="repair-24"></a>

### Response to [round 24](review-code.md#round-24)

An interrupted persistence review was replaced by a fresh review of the unchanged selection. The original explicit background operation inside a builtin is now denied. The remaining child case has a different trigger. It involves a foreground program allowed in the parent and forbidden only in the child. The earlier fix added the parent's check to the outer child tool. The missing step was preserving the child's own rules while descending into another command. The other script findings concern how the interpreter receives its input, independently of the earlier fixes for option values and quote removal.

- **F-001.** Both a delegation and a fork unexpectedly asked for permission. Eight forwarded or nested child commands also passed direct execution into a stub. The managed check now carries the child policy through each forwarded argument vector, callback, completion substitution and script. TestChildBashPolicyBeforeApproval and TestServiceChildBashChecksBothPolicies passed with the new denial cases and ordinary foreground controls. Non-service and read-only paths retain their previous policy.
- **F-002.** TestManagedShellInterpreterInput reproduced missing checks of literal standard input, including a compound command, pipeline, forwarding and nested script. The checker follows statement redirection and input sources when a shell reads its program there. An ordinary reader or a script with separate input data does not reinterpret those bytes. Literal synchronous scripts, text searches and data containing shell punctuation passed. Unknown piped script content is refused for an interpreter reading its program from that pipe.
- **F-003.** Nine cases in TestManagedShellWatch showed the default command and option parsing mismatch. The checker now distinguishes the joined script from direct argument execution. The integration test and TestWatchOperands passed. The [procps manual](https://man7.org/linux/man-pages/man1/watch.1.html) establishes those modes. The executable was unavailable locally, so this verification used policy tests.
- **F-004.** Foreground probes confirmed command mode on both installed C shells. The policy originally accepted explicit background commands. TestManagedShellCommandModes now covers combined and forwarded command flags, related interpreter spellings and foreground controls.
- **F-005.** TestServiceProjectRootRestart reproduced rejection after adding a trailing separator or dot and on opening a legacy path. TestServiceRunnerRestoresProjectRoot independently failed the runtime check. Both now resolve the actual absolute path, including symlink traversal before a parent component. TestServiceStartupSettings and TestServiceProjectRootIdentity verify canonical storage and rejection of another worktree in the same repository. The seven-package targeted run also retained branch, missing worktree, resource isolation and ownership checks.

The full host suite, vet, compatibility, 161 named checks across 54 scenarios, all 36 example IDs, a byte-for-byte comparison with the production distribution and the installed offline exercise passed.

[Previous response](#repair-23) · [Re-review](review-code.md#round-25) · [Next response](#repair-25)

<a id="repair-25"></a>

### Response to [round 25](review-code.md#round-25)

The reviewers verified the earlier shell and delegation changes. The trailing separator and dot cases passed, but the project comparison still relied on path text after resolving symlinks. Checking only the resolved root could also accept a replacement that shares the same repository.

- **F-001.** TestServiceProjectRootCase reproduced a refused continuation after restarting with a different capitalization of the same project's path. TestServiceRunnerProjectRootCase independently failed both history and handoff. Directory comparisons now use filesystem identity, including the common Git directory. Both tests passed on the case-insensitive macOS volume. Their control for two simultaneously existing directories differing only in capitalization requires a case-sensitive volume and was not exercised locally. Separate directories, linked checkouts, subdirectories and branch changes remain covered by other tests.
- **F-002.** TestServiceProjectRootRedirection moved a linked checkout, pointed its former name at another checkout in the same repository, reopened the saved state and reproduced admission into the wrong project context. The creation check now records the source checkout's own Git directory along with the project root. Reuse checks it separately from the repository's common Git directory and the task's branch. The redirected checkout was refused on retry. Existing records without the additional field still use the original root, repository and branch evidence. Those records cannot prove a past checkout identity that was never saved.

During verification the system disk ran out of temporary-file space. Expiring 1,810 MiB of old Go compiler archives identified by the feature worktree and module restored space. No project files or review evidence were removed.

The full host tests, vet, compatibility checks, 164 named checks across 54 scenarios, 36 matching example IDs, distribution comparison and installed offline exercise passed.

[Previous response](#repair-24) · [Re-review](review-code.md#round-26) · [Next response](#repair-26)

<a id="repair-26"></a>

### Response to [round 26](review-code.md#round-26)

The same checkout rule as round 25 F-002 failed after a different sequence of Git operations. The previous check caught redirection to a second live checkout. Removal frees the administrative pathname, so both pathnames could point to replacements. The other failures were in the recovery write and the runtime's choice of resource lookup path.

- **F-001.** A temporary repository demonstrated Git reusing the administrative directory name. TestServiceCheckoutReplacement reproduced admission after recreating the project in place and after redirecting it to a fresh checkout of the same basename. A session now binds the filesystem identities of the source checkout and its private Git directory. Creation and recovery share the checks for Git roots, the common repository and the task branch. The service rechecks the saved binding before use. Creation time supplements the native directory identifiers on macOS, Windows and Linux where available. Filesystems providing only device and inode cannot distinguish reuse of those same identifiers.
- **F-002.** The legacy case also failed after a successful restart, a move and replacement. Recovery now records missing identity information during the existing durable save only after checking all original evidence. A failed check leaves the session unavailable. A recorded identity is never replaced. The first successful migration cannot reconstruct evidence absent from the original record.
- **F-003.** TestServiceRunnerProjectReceipt observed the installed fixture tool disappearing from the model request with an equivalent configuration spelling. The inverse case could expose a receipt under a different canonical name. The runtime now resolves the session's saved root for resource lookup and separately checks it against the configured directory. The test covers both directions, an unrelated home and legacy path components. The filesystem can normalize both spellings to the same canonical name. Existing grant and receipt rules remain in effect.

The replacement, migration, case, control and real package tests passed after the changes. The service test binary also compiled for Linux amd64, arm64 and 386, Windows amd64 and arm64 and macOS amd64. Execution was on macOS arm64. The host tests, vet, compatibility tests, 166 named checks across 54 scenarios, 36 example IDs, production binary comparison and installed offline exercise passed.

[Previous response](#repair-25) · [Re-review](review-code.md#round-27) · [Next response](#repair-27)

<a id="repair-27"></a>

### Response to [round 27](review-code.md#round-27)

The reviewers verified all six open checks for source checkouts and resource authorization. A separate issue involved the session worktree. The configured project and its receipts could stay unchanged while the execution directory changed. The failing operation discarded the task identity during the common repository check. The earlier fixes for source path aliasing and replacement continued to pass.

- **F-001.** In a temporary repository a worktree move and detached checkout left the local draft in the moved tree. Adding the same branch at the original path preserved the branch and common Git directory but lost the draft in that path. TestServiceTaskCheckoutReplacement failed on active, archived and older sessions. New sessions now establish the task directory and private Git directory identities before publication. Recovery fills missing bindings only after verifying both checkouts and never overwrites recorded identities. The common validation path checks both at restore, admission, execution, local history and control transfer. Replacing the task tree was refused in all three cases. Ordinary edits in the original worktree were accepted. TestServiceControlRejectsReplacedTaskCheckout additionally checked both controllers, including preserved ownership after refusal, and passed under the race detector.
- **M-001.** The production paths table listed six entries for seven runtime profiles. The current Service row now traces the coordinator and runner callback through the host to the runtime. Removed the redundant total. A direct table comparison failed before the edit and now matches profileOrder in order. The migration history remains byte-identical to HEAD. Profile snapshot and service policy tests passed. No public interface changed.

Full host tests, vet, compatibility checks, 168 named checks across 54 scenarios, 36 example IDs, production distribution comparison and the isolated install exercise passed. The service tests compiled for the same six additional targets as in round 26.

[Previous response](#repair-26) · [Re-review](review-code.md#round-28) · [Next response](#repair-28)

<a id="repair-28"></a>

### Response to [round 28](review-code.md#round-28)

The new review verified the retained task worktree across restart, archive, both control states and normal edits. It also checked the Service profile documentation against the running code. All six changed paths and affected callers were covered. The previous source and receipt controls held.

The first race check failed to create temporary test files on a full system disk. The installation exercise also timed out waiting for a session list after an unacknowledged input. Expiring another 1,759 MiB of compiler archives identified by the feature path, module and content digest restored space. Only generated archives older than three hours were removed. All 15 commands then passed on unchanged inputs. The incremental verdict led to a separate complete review.

[Previous response](#repair-27) · [Re-review](review-code.md#round-29) · [Next response](#repair-29)

<a id="repair-29"></a>

### Response to [round 29](review-code.md#round-29)

**F-001.** The complete review found a project selection mismatch independent of workspace recovery. The host accepted a name with a trailing full-width space. The adapter kept the ID on the project button and checked it against the sender's grants. The router then trimmed the button text and could persist the other allowed project with the shorter name. The command parser also trims whitespace. Group bindings compare the original ID. The existing operator guide already excludes spaces and slashes from names.

TestServiceProjectNames failed for a trailing ideographic space, leading nonbreaking space, internal em space and trailing carriage return. Startup now rejects Unicode whitespace throughout a project name before exposing it to a channel. The test checks two otherwise identical names, slash and space variants and unchanged Chinese names with a numeric suffix. The configuration, routing and installed action tests passed. Host tests, vet, compatibility checks, the 54 scenarios with 169 named checks, 36 example IDs, production binary comparison and offline package exercise passed.

When disk space fell to 33 MiB again, a further 779 MiB of generated Go compiler archives more than an hour old were expired using the same module, worktree and content checks. The distribution and evidence were retained.

[Previous response](#repair-28) · [Re-review](review-code.md#round-30) · [Next response](#repair-30)

<a id="repair-30"></a>

### Response to [round 30](review-code.md#round-30)

The reviewers verified the whitespace and ordinary Unicode project names. Two different failures arose before runtime authorization or task execution.

- **F-001.** Developer signing configuration reached fixture commits through HOME and XDG_CONFIG_HOME. The previous caller index isolation addressed repository variables only. TestRepoIsolatesCallerIndex passed under a clean temporary account and failed with mandatory signing and an unavailable signer. TestRepoIsolatesCallerGitConfig reproduced the failure separately with each configuration directory. Only the fixture's setup commands now receive an isolated configuration. Both account controls, the two new cases, alternate index and caller snapshot tests passed. Local hooks and production settings are unchanged.
- **F-002.** The typed JSON decoder could overwrite a project before the host checked the mapping. With two valid Git repositories TestServiceHostConfigDuplicates reproduced acceptance of all six ambiguous inputs, including escaped key equality, mixed-case struct fields, conflicting roots and resource grants. Startup checks the same JSON bytes for duplicate fields before using any configuration. Field matching follows the decoder, while project IDs remain case-sensitive. The test now rejects all ambiguous inputs and preserves two independently authorized, case-distinct projects.

The system disk filled again during compilation. Expiring a further 400 MiB of generated archives tied to the worktree allowed focused verification. Full compilation subsequently failed to create temporary files. With explicit approval a private temporary directory on the Elements volume held build and test scratch files. A cold external build was stopped during a prolonged benchmark link. The existing Go dependency cache with external temporary storage allowed the full suite to complete. Host tests, vet, compatibility, 171 named checks across 54 scenarios, 36 example IDs, distribution comparison and an isolated installation passed.

[Previous response](#repair-29) · [Re-review](review-code.md#round-31) · [Next response](#repair-31)

<a id="repair-31"></a>

### Response to [round 31](review-code.md#round-31)

This incremental review verified configuration rejection, case-sensitive IDs and Git test isolation. All 15 commands passed. A separate full review followed on identical content.

[Previous response](#repair-30) · [Re-review](review-code.md#round-32) · [Next response](#repair-32)

<a id="repair-32"></a>

### Response to [round 32](review-code.md#round-32)

The complete review independently covered the eight partitions and both components. The full suite, targeted race checks and isolated installation passed. There were no findings, maintenance items or coverage gaps.

[Previous response](#repair-31) · [Final verification](#final-verification)

## Final verification

[Round 32](review-code.md#round-32) passed the complete review of 201 entries plus the independent adapter. It follows the [incremental pass](review-code.md#round-31) on the same content. The two process records were checked separately. The 32 original reports, 99 findings, three maintenance suggestions, verification attempts and subsequent reviews were matched to their sources. No finding, scenario decision or maintenance obligation is outstanding. Earlier failed verdicts remain part of the record.

- Host fingerprint `sha256:381494c78cf6145421997b1b2cbd54d710df56e75e13be653d17969c257c26d4`
- Independent adapter digest `sha256:99db1db1c79f81d8342012f2bf7e9b30da7e2494d06b321ba336d3939d1a6c8c`

### Evidence and handover

The selected host branch is `2026-1223-00121v-feishu-extension`. The feature code remains local and unstaged. The review compared the checkout at `3eff0c73` and its working changes with `origin/main` at `62d6956e`. Remote refresh was unreliable, so the recorded base does not certify the latest upstream state. The two approved CodexSpec compatibility restorations are confined to this checkout. No feature changes were applied to the original main checkout.

- [Host operation and recovery](../../../docs/services.md) explains the foreground command, project scope, worktree retention and transfer. The independent repository at `/Users/xiaoming/code/vulpine-feishu` contains the adapter, production package in `dist/`, `README.md`, `host.example.json`, `channel.example.json` and `ACCEPTANCE.md`. It has no remote. Neither delivery component was published.
- [Tasks](tasks.md) contains 54 scenarios across 15 completed items. The scenario check located 171 named checks across both repositories. The 36 IDs in the [interaction checklist](requirements.md#interaction-checklist) match the operator acceptance guide. The installed exercise used a temporary home and project repositories, the built host, the test-only transport and a loopback model. It covered routing, denials, concurrent worktrees, decisions, takeover, handoff, interruption, duplicate suppression and restart. Separate tests used the production REST and WebSocket code against local substitutes. Rebuilding the production bot with `-trimpath` matched the supplied binary and the packaged manifest matched the source.
- The final verification ran all host tests with serial package execution and a 30-minute package timeout, host vet, targeted race checks in 13 packages, Go formatting and diff checks, script validation and the compatibility suite. The adapter passed tests, race checks and vet in both production and fixture configurations. The installed exercise passed. All 15 commands were checked against the selected host and adapter content before and after execution.

### Operating limits

- Execution was on macOS arm64. The other six service test builds were compile checks. A separate case-sensitive volume, Windows operation and live tenant credentials, delivery, network access and card rendering were outside the completed runtime checks. No live message was sent. See [CON-005](requirements.md#con-005-verify-both-repositories-offline).
- Preserve the project, session worktree, Git metadata, service records and publication markers together. An older record acquires missing directory bindings at its first successful check. Identifiers can change during a filesystem restore. On systems without creation time, reused device and inode pairs may be indistinguishable. Losing every state file and marker can look like a first start.
- [F2](requirements.md#f-failure-and-shutdown) permits continuation and takeover after local completion with an explicit warning about unconfirmed external effects. Verify those effects before repeating an operation. There is no manual unlock.

The temporary directory on Elements was removed after verification. The two delivery records retain the evidence without relying on temporary files or a review cache.
