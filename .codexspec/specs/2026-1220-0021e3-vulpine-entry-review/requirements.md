# Vulpine entry points and ownership

**Feature ID**: `2026-1220-0021e3`
**Status**: Confirmed
**Last Confirmed**: 2026-12-20 (Asia/Singapore)

## Authority

Only confirmed entries bind this delivery. The baseline is `e6f13eb`. Feishu means the built-in bot service. AgentOps means the separate incident analysis service that uses the same Feishu transport. Autodev means Vulpine's built-in backlog runner, distinct from the CodexSpec auto-dev skill.

## Needs

### NEED-001: Reduce long-term maintenance in the main repository

- **Status**: confirmed
- **Statement**: Keep the general coding assistant, embeddable core and extension mechanisms. Prioritize eliminating maintenance of specialized applications over reducing the number of command spellings.
- **User Evidence**: “主仓库的职责和长期维护成本。优先找出可以停止维护、移出或合并的场景能力”

### NEED-002: Retire both remote services and the built-in log search

- **Status**: confirmed
- **Statement**: Remove the Feishu and AgentOps source commands, remote message intake, deduplication, scheduling, replies, approval callbacks, incident workflow, built-in `log_search`, service-only runtime profiles and wiring, obsolete tests and exclusive SDK dependencies. Update current documentation and architecture checks. Remove both source entry points directly without a transition period or compatibility commands.
- **Rationale**: Remote execution of Vulpine is currently unnecessary. General tools already handle ordinary local log queries. No replacement for the restricted search or remote approval flow is required.
- **User Evidence**: “当前不需要远程使用 Vulpine，第一批一起移除，不做替代”

## Constraints

### CON-001: Preserve every remaining capability and its verification

- **Status**: confirmed
- **Statement**: Preserve terminal interaction, single-run execution and aliases, development and release commands, configuration, MCP, slash commands, skills, scenario packages, public Go interfaces, child delegation, Autodev in both interfaces, benchmarks, live preview and HTML export. Preserve their permissions, approvals and test coverage.
- **User Evidence**: “其余全部保留现状，第一批集中移除飞书、AgentOps 和 log_search”

### CON-002: Keep generic history access and CLI selection

- **Status**: confirmed
- **Statement**: Keep ordinary history reading and source filtering, including records whose source is `feishu` from either service. Continue selecting only CLI records for latest CLI continuation. Retain existing tests. Leave stored sessions, logs, delivery records and user settings untouched. Add no service-specific compatibility or migration logic.
- **User Evidence**: “只保留通用历史读取和 CLI 筛选，沿用已有测试，不新增飞书专用兼容逻辑”

## Decisions

### DEC-001: Separate future repository ownership from this removal

- **Status**: confirmed
- **Decision**: All three applications suit external repositories in the long term. Keep Autodev intact as the first candidate for a complete extraction from this repository. Feishu and AgentOps can later serve as examples of building extensions in new repositories from scratch.
- **Reason**: Autodev's per-item worktrees and publication workflow remain valuable. Creating and supporting external repositories would add work to this delivery.
- **User Evidence**: “autodev保留，方便下次拆分外部仓库的时候可以作为第一个试点”

## Out of scope

### OUT-001: No replacement or operational changes

- **Status**: confirmed
- **Statement**: No new repositories, extraction, migration, replacement tools, AskHuman integration, changes to `-p` or Autodev, deployment changes or release. Future pilots are direction only.
- **User Evidence**: “本次我不希望增加外部仓库的工作量”

## Decision history

The [architecture requirements](../2026-0808-17255q-agent-architecture-decoupling/requirements.md) froze behavior during reorganization. The [core library requirements](../2026-1129-1628vy-core-library-ecosystem/requirements.md) deferred extraction. NEED-002 explicitly retires two services, including their former obligations under [MCP](../2026-1004-0040vd-mcp-integration/requirements.md), [ChatGPT](../2026-1215-0226k2-chatgpt-subscription/requirements.md) and [model setup](../2026-1218-012745-tui-llm-onboarding/requirements.md). Those obligations continue for retained consumers. The [behavior preservation constraint](../../profile/constraints/C-2026-0808-17255q-1.md) applies to unchanged capabilities. The [dependency convention](../../profile/conventions/Con-2026-0808-17255q-1.md) couples package changes with documentation and checks.

## Open questions

None. No assumptions or deferred decisions block this delivery.

## Superseded entries

None within this feature.

## Confirmation log

### 2026-12-20 (Asia/Singapore)

- **Summary presented**: Remove both source services and log search immediately, preserve other interfaces, generic history reading and CLI filtering, retain Autodev for a future extraction, and exclude replacement and operational work.
- **User confirmation**: “确认，按上述范围自动推进”
- **Entries confirmed**: NEED-001, NEED-002, CON-001, CON-002, DEC-001, OUT-001.
