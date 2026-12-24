# Feishu as an installable Vulpine service

**Feature ID**: `2026-1223-00121v`
**Status**: Confirmed
**Last Confirmed**: 2026-12-23 (Asia/Singapore)

## Authority

Only confirmed entries bind downstream work. Open questions require decisions. Keep superseded entries with their replacements. A project is a configured codebase on the host running Vulpine. A chat is a Feishu group or direct conversation. A session is a Vulpine conversation with its own execution history. A chat may contain multiple sessions.

## Needs

### NEED-001: Start an installed service from the command line

- **Status**: confirmed
- **Statement**: After installing the Feishu extension, the operator starts it through a Vulpine command that keeps receiving messages without a terminal chat interface or a user-written launcher. It must run on any computer or server meeting the prerequisites.
- **User Evidence**: “装好扩展就能用 Vulpine 命令启动，用户不用写程序。”

### NEED-002: Route messages to projects

- **Status**: confirmed
- **Statement**: One self-built Feishu app serves several projects in one deployment. Receive events via a persistent connection. Accept text directly in private chats and only explicit mentions of this bot in groups. Remove the bot mention from the task text and reply to the originating chat. Each bound group selects exactly one configured project. Apply CON-002 before execution.
- **User Evidence**: “每个群绑定一个项目，未绑定的群不执行。部署一次就能服务多个群。”

### NEED-003: Select a project in a private chat

- **Status**: confirmed
- **Statement**: Show only authorized projects. Automatically select the sole available project on first use. With multiple choices, prompt for a selection and ask the sender to resubmit the initial task after choosing. Support both a `/project` selection card and `/project <name>` using a configured project name. Remember the sender's selection across restarts, recheck access on use and require a new selection if access is lost. Never accept an arbitrary path.
- **Continuity**: Switching affects future private messages only. Preserve each project's history. Outstanding tasks, approvals and results stay with their original project and identify it. Group bindings remain unchanged.
- **User Evidence**: “支持 /project 选择卡和 /project 项目名。”

### NEED-004: Run several sessions within a project

- **Status**: confirmed
- **Statement**: In private and group chats, users can create multiple independent sessions for one project, work in parallel on different features and receive each session's messages even while using another. Keep private conversations and distinct groups separate. Choosing or naming a session in one chat must not expose another chat's context.
- **User Evidence**: “我也希望能够接收两个特性分支会话的消息并且隔离两个会话。”

### NEED-005: Take over a Feishu session locally and return it

- **Status**: confirmed
- **Statement**: A local operator can explicitly take over the same Feishu-created session after the current task ends. Show the takeover in Feishu. While the terminal owns that session, inform senders that it is paused and do not accept or silently queue new tasks for it. Other sessions continue. Never allow two writers.
- **Return**: Support explicit return during use and a choice to return on normal exit. Confirm the original destination and warn that subsequent answers may draw on local context. Require the operator's consent, no outstanding work or approvals, saved history and service acknowledgement of resumed availability. Resolve any uncertainty about ownership before accepting more work. Declining to return or an abnormal exit leaves Feishu paused and allows local recovery.
- **Visibility**: On successful return, report availability in the original chat and continue from the same context. Do not automatically forward the local exchange to Feishu.
- **User Evidence**: “显式交还，或者在正常退出时提示是否交还。用户选择交还且服务确认后才恢复，异常退出继续暂停。”

### NEED-006: Select and share sessions in a chat

- **Status**: confirmed
- **Statement**: Support `/new <name>`, `/session` with a selector and `/session <name>`. In a group, require the bot mention for commands and follow-ups too. All authorized group members can contribute to the same session or separate work into different ones. Identify the sender of each task. Private sessions belong to the corresponding user alone.
- **Routing**: A reply or topic selects its associated session for that turn only. Notify users of results from each session even if another is selected. Apply DEC-003 to unqualified messages.
- **User Evidence**: “需要隔离就各开一段，需要配合就回复同一段。私聊仅本人可用。”

### NEED-007: Separate working directories and retain archived sessions

- **Status**: confirmed
- **Statement**: For every new session, automatically create an independent Git branch and worktree from the project's current commit without copying uncommitted changes. Preserve the same working directory and changes across local takeover and return.
- **Archive**: Support archiving idle sessions under service control and restoring them. Hide archived sessions by default. Retain their history, branches and worktrees. Leave cleanup to the local operator.
- **User Evidence**: “新建会话时自动从项目当前提交创建独立 Git 分支和 worktree。”

### NEED-008: Run development tasks and obtain human decisions

- **Status**: confirmed
- **Statement**: Use the same development capabilities as local Vulpine, including file operations, shell commands, task lists, one level of delegation and the resources allowed by DEC-004. The host enforces tool permissions. A prohibited action cannot be approved.
- **Interaction**: Send distinct approval and clarification cards in the originating group or private chat. Only the task initiator can act on them. Support single-use approval or denial with optional feedback, and choices or free text for agent questions. Correlate each response to its original request. Missing, failed, duplicate, late or unauthorized responses cannot grant permission.
- **User Evidence**: “群聊发原群卡片，私聊发本人卡片，别人点击无效。”

### NEED-009: Show progress and separate final results

- **Status**: confirmed
- **Statement**: Update one progress card per task with project, session, initiator, queue or execution state and tool summaries. Keep decision cards separate. Send the full final result as a new delivery, splitting long text in order. Preserve attribution across parallel sessions.

### NEED-010: Find and open a session on the host

- **Status**: confirmed
- **Statement**: The same operating system account on the service device can list sessions with project, chat, session name, control state and worktree, then choose one or use its unique ID directly. Enter the right worktree automatically only after the service confirms takeover. Identify sessions in Feishu with a name and short ID.

### NEED-011: Bound task lifetime and handle timeouts

- **Status**: confirmed
- **Statement**: Apply CON-004 separately to queueing, execution and human responses. Remove an expired queued task without starting it. Cancel running work and children on execution timeout. Expire the relevant card and terminate the task on human response timeout. Never perform an unapproved operation.
- **Outcome**: Report the affected project, session, known progress and uncertainties in the original chat. Preserve saved history and file changes. Do not automatically retry or roll back. Block further work while a locally controlled operation has not returned. For cancelled or timed-out external MCP calls, wait for the local call to return, explicitly report that external effects remain unconfirmed, then allow the next task and takeover. Do not require a remote stop acknowledgement or manual unlock. Other sessions continue.

### NEED-012: Configure a deployment locally

- **Status**: confirmed
- **Statement**: Provide local configuration files, examples and startup validation. Vulpine owns project names, directories and run settings and uses the local model configuration. The Feishu package owns group bindings, authorized users and app credentials supplied via environment variables. Let a sender discover their own user ID and the current group's ID without revealing projects or granting access.

### NEED-013: Recover without replaying tasks

- **Status**: confirmed
- **Statement**: On service restart, recover ownership, worktrees and saved conversation history. Mark unfinished service tasks, including queued, running and waiting tasks, interrupted. Invalidate stale cards and notify the original chat when connected. Retain message ID deduplication for at least 24 hours across restarts. Never automatically replay those tasks.

### NEED-014: Drain a session for takeover and support cancellation

- **Status**: confirmed
- **Statement**: Stop admitting new tasks to the selected session as soon as takeover is requested. Finish accepted tasks in order before transferring control. Let each initiator cancel their own queued or running task on its progress card. Let the local requester withdraw a pending takeover and restore admissions.

### NEED-015: Run in the foreground

- **Status**: confirmed
- **Statement**: Run the installed service through an explicit foreground command. Installation alone must not connect. Reconnect on a temporary outage without duplicating work. Stop intake and shut down safely on Ctrl+C or a termination signal. Leave supervision to the operating system.

### NEED-016: Support the interaction examples

- **Status**: confirmed
- **Statement**: Provide the commands, actions and outcomes in the [interaction checklist](#interaction-checklist). Example names, identifiers, task contents and exact response wording are illustrative. Preserve what the user can do, when, and what the response communicates.

## Constraints

### CON-001: Deliver and verify two independently maintained components

- **Status**: confirmed
- **Statement**: Keep generic extension support in the Vulpine repository. Create the separate local repository `/Users/xiaoming/code/vulpine-feishu` for the installable Feishu integration and verify both components together. This location is a development destination only. Existing interactive and programmatic scenario invocations must continue working.
- **User Evidence**: “和主仓库的通用能力一起交付并联调。暂不创建远端。”

### CON-002: Authorize senders per project

- **Status**: confirmed
- **Statement**: Require a project-specific allowlist for both group and private use. Reject unlisted senders. Missing or empty lists grant no access. Never run a task from an unbound group.
- **User Evidence**: “每个项目配置获准用户。小王须在名单里才能在绑定群 @ 机器人或私聊使用该项目。没有名单就不开放。”

### CON-003: Keep memory within the session

- **Status**: confirmed
- **Statement**: Read project instructions and retain this session's history, working memory and automatic compaction summaries. Never automatically read or write cross-session memory for Feishu-originated sessions, including during local takeover.
- **User Evidence**: “飞书会话及其本地接管期间均不自动读写跨会话记忆。”

### CON-004: Separate queue, execution and human wait limits

- **Status**: confirmed
- **Statement**: Use FIFO execution per session and a default global limit of four concurrent tasks. Default to 30 minutes of queue time, 30 minutes of cumulative execution excluding human waits, and 30 minutes per individual approval or answer. Inherit the local turn limit. Allow operators to configure the limits.

### CON-005: Verify both repositories offline

- **Status**: confirmed
- **Statement**: Run automated tests and an offline end-to-end exercise installing and starting the independent package through Vulpine, using local substitutes for Feishu and model services and temporary Git projects. Include group and private use, concurrent features, approvals and local transfer. Deliver real configuration examples and a manual acceptance guide. No live Feishu connection, external messages or remote repository creation during delivery.

## Decisions

### DEC-001: Vulpine owns common execution services

- **Status**: confirmed
- **Decision**: The installed Vulpine host owns model configuration, session management, scheduling, execution and waiting for correlated approvals. The package owns Feishu integration, platform identity, mapping chats to projects and conversations, and presenting interactions. Keep platform types and SDK dependencies outside the main repository.
- **Reason**: Centralize maintenance of common behavior and core upgrades across channels. A separate bot embedding its own copy of the Go runtime would require each channel to manage its execution lifecycle and redistribute core updates.
- **User Evidence**: “采用 B。Vulpine 负责通用执行能力，飞书包负责平台接入和交互规则。”

### DEC-002: Transfer exclusive control of one session

- **Status**: confirmed
- **Decision**: Preserve one continuous history through an explicit local takeover and return under NEED-005. A detached copy would lose continuity when moving between phone and computer. Neither side can implicitly reclaim the session on a disconnect.

### DEC-003: Keep explicit session selection personal

- **Status**: confirmed
- **Decision**: For an ordinary incoming task, create the first session if none exists or use the sole session if only one exists. With multiple sessions, use the sender's explicit selection within the chat and project, otherwise prompt for one. Previous automatic use of the sole session does not count as a selection. Replies, topic messages, other users' choices and task completion do not change that selection.

### DEC-004: Share development capability without automatically sharing personal resources

- **Status**: confirmed
- **Decision**: Use the project's authorized skills, MCP services and extension tools by default. Include personal resources of the operating system user only when the operator explicitly authorizes them for that project. Access to a codebase does not imply access to all tools of the account operating the service.
- **User Evidence**: “默认使用项目已授权的技能、MCP 和扩展工具，设备用户的个人资源由部署者按项目额外开放。”

## Out of scope

### OUT-001: No embedded bot, terminal chat launcher or Webhook deployment

- **Status**: confirmed
- **Statement**: Do not restore a built-in Feishu application, add a bot launcher inside the Vulpine conversation UI, require a public callback address, support an HTTP Webhook alternative, create a remote repository or route work across different machines.

### OUT-002: No attachment to locally originated sessions

- **Status**: confirmed
- **Statement**: Do not attach to or relay ordinary local terminal sessions. Only Feishu-originated sessions support the explicit transfer in NEED-005.

### OUT-003: Keep specialized terminal interactions local

- **Status**: confirmed
- **Statement**: Exclude formal plan mode, rewind and other terminal-specific actions from the Feishu interface. Requests for clarification and single-use tool approvals remain available through NEED-008.

### OUT-004: Limit message types, legacy compatibility and publication

- **Status**: confirmed
- **Statement**: Support text tasks and the specified cards. Exclude migration of the retired service's sessions, AgentOps, specialized log search, and automatic commits or pushes of users' task branches. Observe the offline delivery boundary in CON-005.

## Interaction checklist

The bot is Vulpine. Wang can access both the client and server projects. Li has access to the client project. Each group is bound to its namesake project. A group mention denotes a real mention of this bot. Brackets denote actions. The examples use the intended Chinese chat messages. Apply the mention rule to group actions throughout. The examples can be exercised independently.

### A. Installation and access

| ID | User intent | Input or action | Expected response or effect |
|---|---|---|---|
| A1 | Install a built package | `vulpine package install --scope user --path ./vulpine-feishu/dist` | “已安装 feishu” without connecting. |
| A2 | Start the bot | `vulpine service start feishu` | “飞书已连接，已加载 2 个项目”. If credentials are missing, “请设置 FEISHU_APP_SECRET 后重试”. Never display a secret. |
| A3 | Find a user ID for enrollment | Private `/whoami` | “你的用户 ID 为 ou_wang”. Available before authorization. |
| A4 | Find a group ID for binding | `@Vulpine /whoami` | “当前群 ID 为 oc_client”. No task, project disclosure or grant. |
| A5 | Attempt an unauthorized task | `@Vulpine 看一下这个项目` | “当前群未绑定项目” or “你无权使用该项目”. No session creation. |
| A6 | Discuss without invoking the bot | `登录有问题` or mention someone else | No bot reply or session input. |

### B. Project selection

| ID | User intent | Input or action | Expected response or effect |
|---|---|---|---|
| B1 | Ask about different projects | `@Vulpine 这个项目如何启动？` in each group | Client and server instructions go to their respective groups. |
| B2 | Start privately with one project | Li sends `找一下登录入口` | Run immediately with “客户端” in the receipt. |
| B3 | Select among several projects | Wang privately sends `跑测试` and picks [客户端] | “请先选择项目 [客户端] [服务端]” then “已选客户端，请重新发送任务”. No automatic execution of the first message. |
| B4 | Inspect or switch projects | `/project` then [服务端], or `/project server` | “已切换到服务端”. Remember across restarts, recheck permission and reselect if revoked. |
| B5 | Follow an earlier task after switching | A client test finishes after the switch | “客户端 · 登录｜测试通过”. Do not append to server history. |
| B6 | Try switching a group | `@Vulpine /project server` in the client group | “本群已绑定客户端，请到对应群或私聊切换”. |

### C. Parallel and collaborative development

| ID | User intent | Input or action | Expected response or effect |
|---|---|---|---|
| C1 | Ask without setup | `@Vulpine 登录为什么失败？` | Create the first session automatically. Use the sole available session for the next ordinary message. |
| C2 | Work on two features | `@Vulpine /new 登录` then `@Vulpine /new 支付` | “已创建并选中 登录 #L1”, then “已创建并选中 支付 #P2”. Independent branches and worktrees. |
| C3 | Choose a personal default | `@Vulpine /session` then [登录 #L1], or `@Vulpine /session 登录` | “你在本群已选中登录”. Li's choice is unchanged. Omit the mention in private. |
| C4 | Address multiple sessions with no explicit selection | Li sends `@Vulpine 跑测试` | “请选择会话 [登录] [支付]”. Prompt to resend after selection even if a sole session was used previously. |
| C5 | Continue a colleague's work | Li replies to a login message or sends `@Vulpine 按刚才的方案修一下` in its topic | “客户端 · 登录 #L1｜小李｜已接收”. Preserve shared context and initiator. |
| C6 | Follow up once without switching | Having selected login, reply to payment with `@Vulpine 哪个用例失败了？` then send `@Vulpine 跑测试` separately | Payment gets the first question, login gets the second. Same rule in private. |
| C7 | Track both features | Reply with separate mentioned tasks in the two sessions | Cards for “登录 #L1” and “支付 #P2” update independently. Receive both results. |
| C8 | Archive and resume | `/session` then [登录] [归档], later [已归档] [恢复] | “已归档，保留分支和文件” or “会话使用中，暂不能归档”. Restore history and directory. |

### D. Decisions and task feedback

All cards and results go to the original chat. Only the initiator may answer, approve, deny or cancel the task.

| ID | User intent | Input or action | Expected response or effect |
|---|---|---|---|
| D1 | Watch progress | `@Vulpine 修复登录失败并跑测试` | One card shows “客户端 · 登录 #L1｜小王｜排队中 → 执行中 → 正在运行测试” and [取消任务]. |
| D2 | Clarify a requirement | On “验证码发到哪里？” choose [短信] or enter “只给新设备发短信” | The task resumes with that answer. No substitute respondent. |
| D3 | Authorize one operation | Review action, reason and risk, then [仅允许本次] | “小王已批准本次操作”. No grant for subsequent operations. |
| D4 | Deny with feedback | [拒绝] and “不要安装依赖，先检查现有版本” | Do not execute. Return the reason to this task. Other users see “仅任务发起人可操作”. |
| D5 | Cancel | Initiator clicks [取消任务] on the task card | “已移出队列” or “已取消，已产生的改动保留”. Ignore stale actions. |
| D6 | Receive the full result | No action | Card shows “已完成”. Separately send “客户端 · 登录 #L1｜已修复……” in order with “1/3、2/3、3/3” for a three-part answer. |

### E. Local takeover and return

| ID | User intent | Input or action | Expected response or effect |
|---|---|---|---|
| E1 | Find a session locally | `vulpine service sessions` | Show project, originating chat, name, unique ID, state and worktree. |
| E2 | Take over | Choose [接管] or run `vulpine service takeover <session-id>` | “已暂停接收新任务，等待现有 2 项结束 [撤回接管]”. Enter the correct directory after confirmation. |
| E3 | Send a task during takeover | Reply to login with `@Vulpine 继续` | “登录已由本地接管，暂不接收任务”. Do not queue. Payment stays available. |
| E4 | Continue on the computer | Locally enter `接着修刚才失败的用例` | Local access to earlier history and files. No automatic relay. |
| E5 | Return to Feishu | `/handoff` locally or [交还] on normal exit | “交还到客户端群 · 登录？后续回答可能引用本地讨论。” After consent and service acknowledgement send “登录已恢复，可继续” to the group. |
| E6 | Defer or recover | Choose [保持暂停] or reopen from the list after a crash | Keep Feishu paused. Recover locally and return later. |

### F. Failure and shutdown

| ID | User intent | Trigger | Expected response or effect |
|---|---|---|---|
| F1 | Distinguish timeouts | Each separate clock reaches its default 30 minutes | “排队超时，未执行”, “执行超时，保留已有改动” or “等待超时，卡片已失效”. No automatic retry. |
| F2 | Check whether it is safe to proceed | Cancellation has not yet stopped an operation conclusively | “仍在确认任务是否停止，当前会话已暂停”. Other sessions continue. After a cancelled external MCP call returns locally, report “外部 MCP 操作效果未确认，请检查后再继续” and permit continuation and takeover without manual unlock. |
| F3 | Recover from disruption | Connectivity returns or service restarts | Reconnect automatically. After restart report “上次任务中断，请检查后继续” for unfinished work. Invalidate old cards and deduplicate for at least 24 hours. |
| F4 | Stop the service | Ctrl+C in the launching terminal | Stop admissions, shut down safely and keep history and worktrees. |

## Decision history

The [extension requirements](../2026-1129-1628vy-core-library-ecosystem/requirements.md) distinguish interactive and programmatic scenario invocation (NEED-006) from embedding the core (NEED-008). Neither provides a command for starting an installed service. The [entry review](../2026-1220-0021e3-vulpine-entry-review/requirements.md) retired the built-in services and left independent extensions for future work. This feature implements that direction for Feishu. The [old service catalog](../2026-0808-17255q-agent-architecture-decoupling/requirements.md) documents prior behavior without making every old detail a requirement. [Runtime ownership](../../profile/decisions/D-2026-0808-17255q-2.md) distinguishes live state from saved records, which matters when transferring control.

## Open questions

OPEN-001 through OPEN-003 are resolved by NEED-006 through NEED-010, CON-003 and DEC-003 through DEC-004. NEED-011 through NEED-013 and CON-004 resolve the limits, configuration and recovery aspects of OPEN-004.

OPEN-004 is resolved by NEED-014 through NEED-016, CON-005 and OUT-004. No open questions, unconfirmed assumptions or deferred decisions block specification or downstream work.

## Superseded entries

### NEED-011 · Earlier termination criterion

- **Status**: superseded in part by [NEED-011](#need-011-bound-task-lifetime-and-handle-timeouts).
- **Earlier wording**: Block further work in that session if termination is uncertain.
- **Reason**: The original rule did not distinguish a local operation still running from an external MCP call that returned without proof of remote termination. Keep the local waiting rule and clarify the external boundary.

## Confirmation log

### 2026-12-23 02:05 (Asia/Singapore) — Scope and session ownership

- **Summary presented**: Install and launch a host-managed service, deliver a separate local Feishu package, route authorized text to multiple projects over a persistent connection, support concurrent sessions and allow explicit exclusive transfer of Feishu sessions to and from the local terminal.
- **User confirmation**: “确认，记录以上决定并继续。”
- **Entries confirmed**: NEED-001 through NEED-005, CON-001, CON-002, DEC-001, DEC-002, OUT-001, OUT-002.

### 2026-12-23 02:38 (Asia/Singapore) — Multi-session development and operation

- **Summary presented**: Session routing and participation, worktree creation and archiving, memory and resource boundaries, permission and question cards, progress and results, local selection, timeouts, configuration and restart behavior.
- **User confirmation**: “确认，记录后继续核对剩余边界。”
- **Entries confirmed**: NEED-006 through NEED-013, CON-003, CON-004, DEC-003, DEC-004 and OUT-003.

### 2026-12-23 02:49 (Asia/Singapore) — Interaction checklist

- **Summary presented**: The A1–F4 checklist pairs each intent with the actual message, command or control and its observable result. It includes takeover queue handling, cancellation and foreground service lifecycle.
- **User confirmation**: “确认交互入口和行为，回复文案可按实际上下文调整。把清单纳入需求。”
- **Entries confirmed**: NEED-014 through NEED-016 and all 36 interaction examples.

### 2026-12-23 02:51 (Asia/Singapore) — Final confirmation

- **Summary presented**: Full service scope, two local repositories, offline automated integration, real deployment instructions, interaction checklist, exclusions and closure of all questions.
- **User confirmation**: “最终确认，按项目配置自动推进。”
- **Entries confirmed**: NEED-001 through NEED-016, CON-001 through CON-005, DEC-001 through DEC-004 and OUT-001 through OUT-004. OPEN-001 through OPEN-004 are resolved.

### 2026-12-23 · Cancellation of an external MCP call

- **Summary presented**: Direct tools remain busy until the local operation returns. An MCP server can finish cleanup later even after receiving cancellation. Independent local experiments reproduced a second task writing before earlier MCP cleanup finished.
- **User confirmation**: “按 Pi 的边界处理。等本地工具调用返回，明确提示外部效果未确认，然后允许下一任务和接管。不增加人工解锁。”
- **Entries confirmed**: NEED-011 and example F2 in NEED-016. The external uncertainty warning accompanies the result. No manual unlocking step is added.
