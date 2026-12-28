# Run an installed channel service

A service is a foreground process for an installed Vulpine package. The host owns the agent sessions, model, permissions, worktrees, queue and local terminal. The package connects to a channel, identifies senders, translates cards and messages and delivers results. Use a trusted package and a dedicated OS account. Agent tools and package executables run with that account's privileges. Separate Git worktrees do not sandbox shell commands.

## Start a service

Install Git and a Vulpine build supporting service protocol 1. Configure the account's default model for unattended use, including credentials for that provider. Prepare one or more Git checkouts with a commit. Start from a directory whose [package selection](scenario-packages.md) you trust. A project installation overrides a user installation of the same name.

For a package whose manifest name is `feishu`, use the following commands. Change the distribution path to the directory containing the built executable and `vulpine-package.json`.

```sh
vulpine package install --scope user --path /absolute/path/to/dist
vulpine package list
umask 077
mkdir -p "$HOME/.vulpine/services/feishu"
```

Create `~/.vulpine/services/feishu/host.json` with the actual absolute project roots. Use short, distinct project names without whitespace or slashes. The host rejects whitespace anywhere in a name, including leading and trailing full-width spaces. Project names are case-sensitive. Define each name once. Repeated settings, including `root` and `Root` in the same project, prevent startup. Keep the service directory private to its owner (mode 0700 on Unix).

```json
{
  "projects": {
    "client": {
      "root": "/srv/code/client",
      "personalSkills": [],
      "personalMCP": [],
      "personalPackages": []
    },
    "server": {"root": "/srv/code/server"}
  },
  "concurrency": 4,
  "queueSeconds": 1800,
  "runSeconds": 1800,
  "waitSeconds": 1800,
  "maxTurns": 0
}
```

Use the package's own instructions for `channel.json` in the same directory and its required environment variables. The independent Feishu distribution includes `host.example.json`, `channel.example.json` and an operator checklist. Match its bindings to the configured project names. Grant access only to intended senders. Do not put app secrets in a manifest, prompt or command argument.

```sh
vulpine service start feishu
```

Installation and listing never start a service. The command holds one installed generation until exit. A second instance of the same package in the same home is refused. Stop with Ctrl+C or SIGTERM. Restart after changing settings or updating the package. Use OS supervision if required.

## Execution and recovery

- The host reads the account's model settings and the saved reasoning effort for the chosen protocol on startup. Remote and local tasks share this choice until restart. Each task checks the original saved login again when it starts. Removing it blocks further model requests, including queued jobs, without switching accounts. Local history stays available. The limits shown above are the defaults. Omitted or zero values select the defaults, including the local CLI's unlimited turn setting. Each session runs one task at a time in arrival order. Four sessions can run at once by default. Waiting for an answer holds a slot and pauses the active execution clock. Each question or approval gets its own wait limit.
- Project resources and instructions apply. Name individual personal skills, MCP servers or packages in the three grant lists before enabling them. Project package receipts still apply. If the project root is the account home, personal resources still require individual grants. Use ordinary files for service skills and commands. The service skips symbolic links and files with multiple hard links. During local and remote work the session keeps its transcript and compaction summaries without automatic cross-session memory.
- Service shell commands and skill hooks run under process supervision. Explicit background and detached shell forms are rejected before approval. The same checks apply to nested shell commands and input used as a script. A script whose command text cannot be determined may be refused. Run long-lived infrastructure separately. Use only trusted repositories and programs. A Git worktree provides separate files, and the process still has the operating system account's permissions.
- The host creates a branch named `vulpine/<id>` and a worktree at the project's committed HEAD for each new session. Archiving retains files, history and branch. Keep the original project checkout, its Git directory and the service directory. Vulpine checks the filesystem identities of both the project checkout and the session worktree, including their Git directories. Recreating either checkout at the same path can make earlier sessions unavailable, even on the same branch. An older record acquires this binding when the service first verifies it. Check its original project before restarting. Existing sessions look up project resources using their original canonical path and the current personal grants. Clean up manually only after saving the changes you want.
- Service state is private under `~/.vulpine/services/<package>/app-<digest>/`. The digest distinguishes channel application identities. Keep state, runtime transcripts and worktrees together. Before recovery stop the service, back up that directory and check `git worktree list` in the registered project. Restore missing state or directories to their original locations. A `creating-<id>` marker means session creation may have been interrupted. Inspect the branch and files before taking any action.
- Cancellation and timeout preserve completed effects. Local calls must return before continuation or takeover. After a cancelled MCP call returns, the external server may still be finishing work. The result flags this uncertainty. Check external state and the worktree before repeating an action. No unlock step is required. On restart unfinished tasks are reported as interrupted. The host remembers accepted delivery IDs for at least 24 hours. A failed final delivery is retried with the same notification ID after five seconds, doubling the interval up to five minutes. An unconfirmed final notification can be delivered again after restart. A delivery error does not rerun the task.

## Continue in a terminal

From another terminal on the same host as the service account, choose a session by list or unique ID.

```sh
vulpine service sessions
vulpine service takeover SESSION_ID
```

While takeover waits for accepted tasks, new channel work for this session pauses. Enter `/withdraw` to cancel the request. After confirmation the client enters the worktree, displays saved history and sends terminal tasks to the same host. Answer single-choice questions with a choice number or text. For a multi-select question, enter all chosen labels together in one answer. Use `allow` once or `deny` with optional feedback for approval requests.

Use `/handoff` to return control or `/exit` to leave. Check the displayed destination before confirming with `yes`. Future replies may draw on the local conversation. The service does not automatically post that conversation to the channel. Without consent, or after a terminal disconnect, the session remains paused until the account takes it over again. If the acknowledgement is lost, check the current state with `vulpine service sessions` before continuing. When a disconnected terminal interrupted an external MCP call, check the warning in the restored local session before continuing or handing back control. The host keeps that warning local.

Back up the entire service directory with the host stopped. Restore the application directory, its sibling `app-<digest>.published` marker and the channel's state files together. Missing published `state.json` blocks startup to preserve deduplication. Losing both the data and every indication of prior use can look like a first installation.

The service records the runtime identity before publishing even an unused worktree. Restore the matching session files together, including `messages.jsonl` and its `history.json` checkpoint. A missing runtime, a different session identity or a changed saved log prevents history display, further tasks and handoff. Restore an intact copy before continuing.

## Service package contract

A service-only manifest can declare a protocol version, a literal argument vector with a package-relative executable and environment names to pass to that executable.

```json
{
  "manifestVersion": 1,
  "name": "channel",
  "version": "1.0.0",
  "hostApi": {"minInclusive": "1.0.0", "maxExclusive": "2.0.0"},
  "service": {"version": 1, "command": ["./bot"], "env": ["CHANNEL_APP_ID", "CHANNEL_APP_SECRET"]}
}
```

The host sends one JSON object per line on standard input. Write only protocol objects to standard output. The initial `init` includes the version, package, channel configuration path and project names. Reply with `ready`, version 1 and a stable non-secret `app` identifier after connecting. Reject invalid settings with a redacted error. After the handshake, omit the version or supply the number 1 once. Read full host results before dividing them into platform messages. A single result may exceed 8 MiB. See [message fields and operations](../internal/service/protocol.go) and [the installed package test](../cmd/vulpine/service_launch_test.go).

The adapter authorizes every input and supplies stable delivery, chat and user identifiers and the allowed projects. When a private input is rejected locally after checking membership, send an `access` frame containing only its own `id`, the private `chat`, the `user` and the current `allowed` project IDs. An empty or omitted list means no grants. Wait for the corresponding `ack`. This can clear an obsolete project choice. It cannot select a project, authorize an operation or start a task. Exclude identity lookups and group notices. Preserve the original chat, project, task, session and request on actions. Include the originating `project` for private session selector actions. A different current selection invalidates those actions. When a question lists multiple possible selections in the prompt and omits `options`, collect a single text response with all chosen labels. For a time-limited human callback, include `expiresAt` as an absolute Unix timestamp in milliseconds. Expired callbacks cannot grant permission. The host acknowledges persisted inputs and emits progress, decisions and results independently.

A channel that needs to restore routing after a lost response can mark an ordinary input with `state: "track"`. The host stores the session ID with the admission under the application, chat and delivery ID. A tracked input or its duplicate gets an `ack` with the original ID, chat and `state: "resolved"`. The project and session are present only for an associated session. Before accepting new messages after a restart, query a pending source with a `resolve` frame containing only its `id` and `chat`. The response has the same acknowledgement format. No task, card or permission is replayed. Recheck access before using any recovered link.

Return a `receipt` with the event ID after delivery, including a safe error description on failure. Keep model credentials out of the channel, and reserve adapter-specific credentials for the child.
