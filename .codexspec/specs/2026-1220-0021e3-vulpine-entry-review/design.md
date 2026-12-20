# Design for retiring remote services

[Specification](spec.md) · [Confirmed requirements](requirements.md) · 2026-12-20

## Context

The two commands share Feishu transport and task approval storage. Their assembly depends inward on the common runtime. Neither service supplies the released CLI or the public Go host.

## Architecture & Components

### A. Commands and transport
Covers: REQ-001, NFR-001

The remaining command packages are `cmd/vulpine`, `cmd/bench` and `cmd/tui-preview`. Drop `cmd/agentops`, `cmd/feishu`, their internal packages including logsearch, and the remote-only `internal/approval` package. A messenger in `internal/testsupport/mcpfixture` uses that store only for the retiring tests. Keep the fixture's generic MCP server and model. The module has no Lark SDK dependency. The Go tool reports absent entry packages directly.

### B. Runtime and permissions
Covers: REQ-001, REQ-002, NFR-001

Keep TUIInteractive, CLIExec, BenchmarkEval, ChildRun, AutodevPipeline and Embedded. Unregistered profiles fail normal resolution. Delete the service-specific log directory and parent profiles, remote approval policy and the cross-session capacity limiter, whose only nonzero settings belong to those two services. Retain session serialization, leases, recovery and child restrictions. The TUI and embedding host still use their own approval responders via the shared permission coordinator. No public interface changes.

### C. Stored records
Covers: REQ-002, REQ-003

The ordinary file store retains its source string, user and chat fields and existing filters. Historical `feishu` remains a data value. Session ID reads, rendering and latest CLI selection keep their existing paths. No startup conversion or file removal.

### D. Dependency checks and documentation
Covers: REQ-001, REQ-002, REQ-003, NFR-001

Check the live package graph and exact profile inventory in existing Go tests. Keep historical evidence, including the immutable dependency baseline, separate from current import rules. Current readmes, developer instructions, diagrams, embedding and MCP guides and package documentation reflect remaining callers.

## Key Design Decisions

### 1. Remove both adapters together
Covers: REQ-001, REQ-002, NFR-001

AgentOps imports the Feishu gateway. Dropping both consumers permits removing the transport, approval callbacks and SDK without a forwarding command or new adapter. Existing source deployments lose both build targets. Keeping dormant services would retain their maintenance burden.

### 2. Preserve data independently of runnable profiles
Covers: REQ-002, REQ-003

Both services wrote the same source value. Retaining generic storage semantics avoids guessing the originating service or changing CLI history. No remote session is reactivated. This leaves old delivery records unused on disk.

## Requirements Coverage

| Requirement | Design coverage |
|---|---|
| REQ-001 | A, B, D, decision 1 |
| REQ-002 | B, C, D, decisions 1–2 |
| REQ-003 | C, D, decision 2 |
| NFR-001 | A, B, D, decision 1 |

No open assumptions.
