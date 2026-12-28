# Feature specification · Feishu service extension

**Feature** `2026-1223-00121v-feishu-extension` · **2026-12-23** · [Confirmed requirements](requirements.md)

## Context and goals

Operators need one installed bot to serve multiple local projects without compiling a bot into Vulpine. Teams need to develop features concurrently and continue selected conversations on the service computer. Ordinary installed scenarios already support terminal and programmatic invocation. A persistent service must additionally receive external events independent of a foreground conversation. Keep runtime execution in Vulpine and platform behavior in the extension.

A project identifies a configured local codebase. A chat is one group or one private conversation. A session groups its history, working memory and independent Git worktree within a project and chat. A task is one sender's request in a session. Taking over changes the sole writer of that same session.

## User scenarios and testing

The [interaction checklist](requirements.md#interaction-checklist) supplies concrete inputs and expected outcomes. Each story must pass independently.

| Story | Independent acceptance |
|---|---|
| Operator deploys the bot | A1–A6. Install without connecting, validate settings, connect explicitly and identify senders without granting access. |
| User chooses the right project | B1–B6. Use two groups and two private users with overlapping access. Switch while a task is pending and verify attribution after restart. |
| Team works in parallel | C1–C8. Have two people share one feature and work separately on another. Inspect histories, Git changes, selection and archival state. |
| Initiator controls work | D1–D6. Exercise both chat types. Refuse a colleague's decision, accept one valid response, cancel queued and running tasks, and reconstruct a long answer. |
| Developer switches devices | E1–E6. Drain pending work, take over by list or ID, preserve files and history, then test return, decline, crash and recovery. |
| Operator handles interruptions | F1–F4. Drive the three clocks independently, delay cancellation, reconnect, restart, redeliver and stop. |

## Functional requirements

### REQ-001 · Install without starting

Sources: NEED-001, CON-001, NEED-015, NEED-016, DEC-001, OUT-001

A built service package must install with `vulpine package install --scope user --path ./vulpine-feishu/dist`. Only `vulpine service start feishu` explicitly starts the foreground bot. A supported computer or server needs no user-written launcher, open terminal chat, inbound callback server or background manager. Report connection and project count on successful startup. Reconnect after network loss. On Ctrl+C or termination stop intake and release resources safely, preserving history and files.

Acceptance: A1–A2, F4.

### REQ-002 · Validate operator settings

Sources: NEED-012, NEED-016, DEC-001, CON-001

Supply working local examples. Vulpine must resolve local model settings, registered project names and directories, and execution options. The separate package must read bindings and per-project user lists plus environment credentials. Report a missing credential by variable name and identify invalid configuration before accepting work. Never echo secrets. Private `/whoami` returns the caller's ID and mentioned group `/whoami` the current group ID, including before enrollment. Neither may run a task, expose projects or grant access.

Acceptance: A2–A5.

### REQ-003 · Admit and route text

Sources: NEED-002, CON-002, NEED-016, OUT-004

A self-built app must use a persistent connection for one deployment serving multiple projects. Admit private text directly and group text or commands only on an actual mention of this bot. Strip that mention and preserve the task. Ignore other group discussion entirely. Fix each bound group to one project. Reject attempted group switches, unbound groups, and unauthorized senders without creating sessions. Require a positive project user match in private and in groups. Empty or absent lists grant nothing. Return replies to the original chat.

Acceptance: A5–A6, B1, B6.

### REQ-004 · Select a private project

Sources: NEED-003, CON-002, NEED-016

Automatically use a sole authorized project on first use. For multiple unselected projects offer only permitted choices and request a fresh task after selection. Support `/project` with a selection card and `/project <name>`. Reject arbitrary paths. Persist individual choices through restart, recheck on use and require reselection on revocation. Switch future messages only. Earlier histories, in-flight tasks, approvals, results and group bindings must keep their original attribution.

Acceptance: B2–B5.

### REQ-005 · Choose a conversation

Sources: NEED-004, NEED-006, NEED-016, DEC-003, CON-002

Scope sessions to project and chat. Keep distinct private users and groups separate, even with identical names or supplied IDs. In the same group all authorized members may continue shared work. Attribute tasks to the actual sender. `/new <name>` creates and selects a session. `/session` offers selection and `/session <name>` selects directly. A reply or topic addresses the linked session for one turn only. With no target, create the first session or use the sole one. With several, use only the sender's explicit selection in that chat and project, otherwise ask them to choose and resend. Automatic use, other senders and completions never set a personal default.

Acceptance: C1–C7.

### REQ-006 · Separate features and archive

Sources: NEED-004, NEED-007, NEED-016, OUT-004

Each new session must start on a distinct Git branch and worktree at the project's current commit, excluding uncommitted edits. Support parallel tasks without changing another session's files. If a worktree cannot be established, report failure without running in the main checkout. Offer archive and restore through `/session`. Archive only idle, service-controlled sessions. Hide them by default and retain history, branch and directory, including on restore. Leave cleanup to the operator.

Acceptance: C2, C7–C8.

### REQ-007 · Run with the right resources

Sources: NEED-008, DEC-004, CON-003, OUT-003

Use local development capabilities for files, shell, task lists and single-level delegation. Include authorized project skills, MCP services and extension tools. User-level resources require separate project-specific authorization. Enforce core permissions throughout. Load project instructions and the session's own history, working memory and compaction summaries. Disable automatic cross-session memory reads and writes, including during local control.

Acceptance: C5–C7, D1, E4.

### REQ-008 · Ask and approve

Sources: NEED-008, NEED-016, DEC-001, CON-002

In the originating group or private chat send an independent card for each question or approval. Accept choices or text for questions. Show the assessed operation, risk and reason for approvals. Only the task initiator may answer, allow once or deny with optional feedback. Return feedback to the correct task. No persistent grants or overrides of hard denials. A missing, failed, repeated, unauthorized, expired or mismatched response must never authorize work.

Acceptance: D2–D4, F1.

### REQ-009 · Track, cancel and deliver

Sources: NEED-009, NEED-014, NEED-016, NEED-004

Maintain one progress card per task with project, session, initiating person, queue or execution status, tool summaries and a cancel action. Only the initiator may remove their queued task or cancel their running task. Preserve existing changes. Keep cards distinct from decisions. Update terminal status and separately deliver the full result, splitting long answers into ordered numbered parts. Identify the original conversation even if the sender has since switched.

Acceptance: B5, C7, D1, D5–D6.

### REQ-010 · Schedule and expire work

Sources: NEED-011, CON-004, NEED-016

Run same-session tasks in arrival order, with four concurrent tasks globally by default. Inherit local turn limits. Allow operator overrides. Time queueing, cumulative execution excluding waits, and each individual human wait separately, each defaulting to 30 minutes. Expire a queued task without executing. Cancel running work and children on execution timeout. Expire unanswered cards and end the task without performing unapproved operations. Report progress, preserved changes and uncertainty. Do not automatically roll back or retry. Suspend only the affected session until local operations have returned. A cancelled or timed-out external MCP call may return locally before server cleanup finishes. Report unconfirmed external effects to the controller before allowing the next task or takeover. No remote acknowledgement or manual unlock is required.

Acceptance: D1, F1–F2.

### REQ-011 · Acquire exclusive local control

Sources: NEED-005, NEED-010, NEED-014, NEED-016, DEC-002, OUT-002

For the service's OS user, `vulpine service sessions` lists projects, chats, names, IDs, control states and worktrees. Support list takeover and `vulpine service takeover <session-id>`. Show names and short IDs in Feishu. On request, stop new admissions for that session and drain accepted tasks in order, allowing cancellation and withdrawal of the takeover. On withdrawal resume admissions. Enter the same local history and directory only after service confirmation. Show the pause in Feishu, reject new tasks without queueing and leave other sessions usable.

Acceptance: E1–E4.

### REQ-012 · Return control deliberately

Sources: NEED-005, NEED-016, DEC-002, CON-003

Support local `/handoff` and a choice on normal exit. Confirm the original destination and warn that later replies may draw on local context. Require consent, no pending work or approvals, saved history and service acknowledgement before reporting success and restoring service control. Notify the original chat of availability without forwarding the local exchange. Declined return or abnormal exit leaves service admission paused with local recovery available. Reconcile uncertain ownership before further work. Never allow two writers.

Acceptance: E4–E6.

### REQ-013 · Recover and deduplicate

Sources: NEED-013, NEED-015, NEED-016, NEED-003, NEED-005

Reconnect on network loss. Across service restart restore ownership, private selections, worktrees and saved history. Mark unfinished service tasks interrupted, including queued work and human waits. Invalidate old cards. Notify the originating chat after connection. Retain message ID deduplication across restart for at least 24 hours. Do not automatically execute unfinished tasks again.

Acceptance: F3–F4.

## Nonfunctional requirements

### NFR-001 · Independent delivery and compatibility

Sources: CON-001, DEC-001, NEED-001, OUT-001

Deliver the installable integration in the independent local repository `/Users/xiaoming/code/vulpine-feishu`. The path must not be a runtime dependency. Vulpine owns configuration of models, session execution, scheduling and approval waits. Keep Feishu SDK, identities, message mapping and presentation in the package. Preserve the interactive and public programmatic ways of invoking ordinary scenarios.

Acceptance: A1–A2.

### NFR-002 · Offline acceptance

Sources: CON-005, NEED-016, OUT-004

Test both repositories automatically. Install the actual package, run Vulpine with local platform and model substitutes and temporary Git projects, and exercise groups, private messages, parallel feature work, approvals and takeover. Supply real configuration examples and a manual acceptance guide without using a live tenant or creating a remote repository. All 36 examples are acceptance cases. Match operations and effects, allowing context-specific reply wording.

Acceptance: A1–F4.

## Edge cases and success criteria

- A group request without a valid bot mention must produce zero task admissions. Missing authorization and unknown projects cannot pick a fallback workspace. A rejected request cannot create history.
- With two live sessions, a temporary reply changes zero personal defaults. Switching projects or archiving cannot reassign an outstanding card. An action on a stale card has no effect on execution.
- When four unrelated tasks are running under default settings, a fifth waits. After ten minutes in queue, twelve executing and twenty-five waiting for a person, an approved task has eighteen minutes of execution left.
- During local control, the originating chat sees availability changes and no automatic local transcript. An interrupted transfer cannot permit concurrent writers. At restart no interrupted request is replayed.
- Measure success against every checklist case and all verified exclusions. Distinguish offline results from manual tenant verification.

## Out of scope

- **OUT-001**. No built-in bot, in-conversation launcher, public Webhook alternative, remote repository creation or cross-machine execution routing. The OS may supervise the foreground command.
- **OUT-002**. No attachment to ordinary locally originated sessions.
- **OUT-003**. No formal plan mode, rewind or other terminal-specific controls in Feishu.
- **OUT-004**. Limit input to text tasks and the specified cards. Exclude old bot session migration, AgentOps, specialized log search, automatic commits or pushes of task branches, live Feishu connections and external messages during delivery.

## Open questions and assumptions

None. OPEN-001 through OPEN-004 are resolved. User-visible examples bind behavior and entry points, with illustrative response text.

## Requirements traceability

| Confirmed entry | Coverage |
|---|---|
| NEED-001 | REQ-001, NFR-001 |
| NEED-002 | REQ-003 |
| NEED-003 | REQ-004, REQ-013 |
| NEED-004 | REQ-005, REQ-006, REQ-009 |
| NEED-005 | REQ-011, REQ-012, REQ-013 |
| NEED-006 | REQ-005 |
| NEED-007 | REQ-006 |
| NEED-008 | REQ-007, REQ-008 |
| NEED-009 | REQ-009 |
| NEED-010 | REQ-011 |
| NEED-011 | REQ-010 |
| NEED-012 | REQ-002 |
| NEED-013 | REQ-013 |
| NEED-014 | REQ-009, REQ-011 |
| NEED-015 | REQ-001, REQ-013 |
| NEED-016 | REQ-001, REQ-002, REQ-003, REQ-004, REQ-005, REQ-006, REQ-008, REQ-009, REQ-010, REQ-011, REQ-012, REQ-013, NFR-002 |
| CON-001 | REQ-001, REQ-002, NFR-001 |
| CON-002 | REQ-003, REQ-004, REQ-005, REQ-008 |
| CON-003 | REQ-007, REQ-012 |
| CON-004 | REQ-010 |
| CON-005 | NFR-002 |
| DEC-001 | REQ-001, REQ-002, REQ-008, NFR-001 |
| DEC-002 | REQ-011, REQ-012 |
| DEC-003 | REQ-005 |
| DEC-004 | REQ-007 |
| OUT-001 | REQ-001, NFR-001, Out of scope |
| OUT-002 | REQ-011, Out of scope |
| OUT-003 | REQ-007, Out of scope |
| OUT-004 | REQ-003, REQ-006, NFR-002, Out of scope |
