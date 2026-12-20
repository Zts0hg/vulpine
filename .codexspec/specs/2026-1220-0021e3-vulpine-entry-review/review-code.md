# Code review record for remote service removal

## Current review status

- **Latest review**: Round 4, complete, PASS. Reviewed fingerprint `sha256:d5bd6fad5094ea10c08c00a76806b275818f13d0510d5c0775d3237b7b857d25`.
- **Implementation delivery**: [Implementation record](implementation.md)

## Review rounds

<a id="review-1"></a>

### Round 1 — complete

Source fingerprint `sha256:6ca7841c4990bd290452bc790d46c1b589ed5f6f8e9c35fe735255d96e461479`. [Treatment of the two maintenance suggestions](implementation.md#maintenance-1)

#### Verdict
**PASS** — 两个远程入口及其执行链已移除，保留入口的权限、历史选择和构建检查通过。另有两项维护建议。

#### Scope
- 仓库 `/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1220-0021e3-vulpine-entry-review`，分支 `2026-1220-0021e3-vulpine-entry-review`，显式特性 `.codexspec/specs/2026-1220-0021e3-vulpine-entry-review`。默认选择器 `default`，基线 `origin/main`。HEAD、基线和共同祖先均为 `e6f13eb312e5b5e11e0317648a48891284bf2417`，无单提交或父提交选择，无额外指定的检查项。
- 已提交 0、暂存 0、未暂存 101、未跟踪 11，共 112 项。审查 110 项。按 `codexspec-process-records-v1` 仅隔离 `.codexspec/specs/2026-1220-0021e3-vulpine-entry-review/implementation.md` 与 `.codexspec/specs/2026-1220-0021e3-vulpine-entry-review/review-code.md`，交付时单独核验。
- 完整审查，决策模式 `reviewer`。独立主审与独立 `authorization/trust` 专项均完成。指纹 `sha256:6ca7841c4990bd290452bc790d46c1b589ed5f6f8e9c35fe735255d96e461479`。证据目录 `/Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-6ca7841c4990bd290452bc790d46c1b589ed5f6f8e9c35fe735255d96e461479`。
- 主审覆盖服务清理、保留运行链、构建依赖、文档和特性材料。专项覆盖服务授权、登录、委派、会话与清理。八项合约及对应分区均完成。
- COMMON、CHANGE 及 LOG、BUS 核对配置解析、历史筛选和 CLI、Go 兼容。SEC 核对授权、密钥、网络、文件与进程边界。CON、ROB 核对并发、异步提取、取消、持久化及错误释放。PER 核对保留配置此前无全局限流。MAI 核对辅助函数和入口说明。LANG-GO 核对方法、通道和失败路径，LANG-SHELL 核对脚本与参数。依赖检查覆盖构建和 SDK，其他语言与框架无相关改动。各适用检查已完成。

#### Findings
None.

##### Maintenance Suggestions
- [M-001] internal/privatefile/protection.go:54 — `ProtectedHandle` 唯一生产调用位于已删除的 `internal/agentops/logsearch/tool.go:193`。当前只余声明和专用注释。建议一并删除，减少凭据检测入口。保留 `ProtectedAt`、`protectedIdentity`、`sameStore`、`ReadFile` 和现有公开接口。
- [M-002] CLAUDE.md:62 — 更新后的评测示例仍缺少必填的 `-case`。原示例也存在此问题。`cmd/bench/main.go:103–106` 和参数测试证实缺少用例时返回 2。建议改用 `go run ./cmd/bench -case benchmarks/cases/counter_race.yaml`，让开发者直接选用已有用例，CLI 行为不变。

#### Requirements Coverage
完整覆盖（complete）。NEED-001/002、CON-001/002、DEC-001、OUT-001 和 REQ-001–003、NFR-001 均已核对。两个旧名称解析失败，交互和宿主审批仍生效，历史来源仍可读，CLI 仅续接 CLI。未新增仓库、迁移或替代工具。

#### Verification Summary
- 两份独立 Git 副本在 Go 1.26.0 darwin/arm64 下离线验证，包解析位于各自副本。检查前后 Git 状态和内容一致。主审在 `work/primary` 运行以下检查。最后结果除两个旧包查询分别以预期的目录不存在退出 1 外均为 0。普通和竞态各 78 包通过，格式列表为空，架构图各三页，引用和标签正确。
- `go list -deps -test -f '{{.ImportPath}}|{{.Dir}}' ./...`
- `go build ./...`
- `go vet ./...`
- `go test ./...`
- `go test -race ./...`
- `go test -count=1 ./cmd/vulpine ./internal/session ./internal/runtime ./internal/childruntime ./internal/architecturetest ./internal/automemory ./internal/provider`
- `go test -race -count=1 ./internal/runtime ./internal/session ./internal/childruntime ./internal/automemory ./internal/provider ./internal/permission ./internal/agenthost ./cmd/vulpine -run 'Test(Profiles|RunSpec|TaskTimeout|Child|RuntimeHarness|AgentSession|DistinctAgentSessions|RunStorageFailures|FileStoreOpenAndLatest|FileStoreList|PerRunHooks|CLIExecTargetSession|TUIMCP|Embedded|Runner|Delegation|Cancelled|InactiveLogin|LoginBoundaries|CLIExecTargetToolRun)'`
- `go test -count=1 ./cmd/bench -run '^TestEVBEN001RequiredCasePathFailsBeforeReport$'`
- `sh scripts/check-package-tests.sh`
- `gofmt -l cmd internal benchmarks`
- `git diff --check HEAD`
- `go list ./cmd/...`
- `go list ./cmd/feishu`
- `go list ./cmd/agentops`
- `Python XML and document checks`
- 首次两套测试因临时路径含 `..` 导致字符串比较失败。使用同一目录的规范路径后，普通测试在并发跑竞态检查时出现一项预览超时。全仓竞态、随后单独运行的全仓普通测试以及七包重跑均通过。提供方在筛选的竞态测试中无匹配名称，已由全量竞态和重跑覆盖。
- 专项在 `work/specialist` 运行以下检查，均退出 0。依赖扫描初次过滤表达式错误，换用 Python 校验了全部 605 项，未检出已移除的包和 SDK。检查了失效登录、子进程取消、权限拒绝及会话清理。
- `go test -race -count=1 -run '^Test(Profiles|ProfileSnapshot|RunSpec|EmbeddedProfile|EmbeddedChild|ExternalChild|TaskTimeout|SessionSelection|ChildRunner|ChildRunAdmission|RuntimeHarness|AgentSession|DistinctAgentSessions|PartialServiceFailure|DelegationPolicy|RunnerInheritsParentMemoryPolicy|ChildStartFailure|Coordinator|RegistryDecorator|CancelledReview|PerRunHooks|RunExtraction|FileStoreListFiltersBySource|EmbeddedSource|PrivateTransportErrors|CredentialRecovery|OnlyAuthorizedRuntimeClients|WindowsProcessTree|IACHD006)' ./internal/{runtime,childruntime,permission,automemory,session,provider,architecturetest}`
- `go test -count=1 -run '^Test(AdmissionAfterLogout|ScenarioLoginRecovery|InactiveLogin|LoginAccountStatus|UnattendedSelection|CLIExecTargetSessionSelection|CLIExecRunnerExecutesWithoutPermissionCoordinator|RunnerPreservesExplicitEmptyParentTools|BashProcessSupervisorCancellation|SupervisedBashRejectsBackground|ReadOnlyBashNeverFallsBack)' ./cmd/vulpine ./internal/{tools,tui,childruntime}`
- `go list -deps -test ./...`

#### Coverage Gaps
None.

<a id="review-2"></a>

### Round 2 — incremental

Source fingerprint `sha256:931ec5a573d586a1fadfebc8d5c7b053b4a02683f79f24d9db255bfe71902f6a`. [Verification of the metadata explanation](implementation.md#maintenance-2)

#### Verdict
**PASS** — 增量范围内无阻断缺陷。凭据保护和评测示例已核对，专项审查另有一项注释维护建议。

#### Scope
- 默认目标 `default`，显式特性 `.codexspec/specs/2026-1220-0021e3-vulpine-entry-review`。仓库 `/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1220-0021e3-vulpine-entry-review`，分支 `2026-1220-0021e3-vulpine-entry-review`。HEAD `b178f8c152b414fa2a5a9579f29f9e9b95b2218d`，基线 `origin/main` 和共同祖先均为 `e6f13eb312e5b5e11e0317648a48891284bf2417`。无单提交、父提交或额外焦点。
- 114 项中已提交 1、暂存 0、未暂存 102、未跟踪 11。按 `codexspec-process-records-v1` 仅隔离 `.codexspec/specs/2026-1220-0021e3-vulpine-entry-review/implementation.md` 与 `.codexspec/specs/2026-1220-0021e3-vulpine-entry-review/review-code.md` 交由实现方单独核验。
- 决策模式 `reviewer`。主审及 `authorization/trust` 专项分别在独立副本完成。完整目标指纹 `sha256:931ec5a573d586a1fadfebc8d5c7b053b4a02683f79f24d9db255bfe71902f6a`。证据目录 `/Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-931ec5a573d586a1fadfebc8d5c7b053b4a02683f79f24d9db255bfe71902f6a`。
- 增量起点 `sha256:6ca7841c4990bd290452bc790d46c1b589ed5f6f8e9c35fe735255d96e461479`。本轮审查 22 项，沿用 90 项。三项差异涉及开发指南、架构测试经验记录和私有文件检查。主审覆盖文档和凭据保护，专项覆盖凭据及示例命令。三项合约与三个分区均完成。
- COMMON、CHANGE、LOG、BUS 核对入口、参数解析、历史筛选和依赖。SEC、CON、ROB 追踪文件身份、凭据、拒绝和生命周期，MAI 检查入口说明。LANG-GO、LANG-SHELL 覆盖错误、命令和执行边界。各适用项已核验。未改变保留路径的资源预算或热点，PER 不适用。增量不涉及新网络或模型行为。

#### Findings
None.

##### Maintenance Suggestions
- [M-PRIVATE-01] internal/privatefile/protection.go:53 — 删除日志读取方后，仅有的调用方在第 46–50 行使用 `os.Stat(abs)`。现有注释仍称检查已打开的对象。建议说明函数将传入的文件元数据与进程、指定和各级父目录下的凭据文件进行身份比较，避免读者误以为调用方已经验证了打开的文件句柄。只改注释，保持实现和 API 不变。

#### Requirements Coverage
完整覆盖（complete）。合并核对全部六项确认记录、REQ-001–003 和 NFR-001。保留的 27 个直接导入方与公开包无改动，评测示例引用的用例和相对工作目录可解析。架构基线 68 条边保持不变，当前违规为零。

#### Verification Summary
- 独立离线副本 `work/primary` 和 `work/specialist` 的包解析和前后 Git 状态、文件指纹核对通过。主审全量测试 78 包、16 项定向检查和 7 项竞态检查通过。两个旧命令的查询各以预期的目录不存在退出 1，其他检查退出 0。未发起实际模型评测。
- `go test ./...`
- `go build ./...`
- `go vet ./...`
- `git diff --check e6f13eb312e5b5e11e0317648a48891284bf2417`
- `gofmt -l internal/privatefile/protection.go`
- `go test -count=1 (16 focused credential, file, benchmark, fixture and import checks)`
- `go test -race -count=1 (7 profile, session and continuation checks)`
- `go list ./cmd/...`
- `go list ./cmd/feishu`
- `go list ./cmd/agentops`
- `XML, links, dependency ledger, CLI example, fixture and byte comparison`
- 专项在副本中执行 `go test -count=1 -timeout=90s -v -run '^(TestPrivatePaths|TestPlanStoreBoundary|TestPlanSealedStore|TestMissingLinkRead|TestPlanGuardFileTools|TestPlanHostAliases|TestPlanStoreOutput|TestPlanUnclippedPublicFiles|TestPlanWrittenStore|TestPrivateStoreRejectsHardLinks|TestPlanAuxiliaryReview|TestProtectedKeys|TestPlanCommandOutput|TestEVBEN001.*|TestDVBEN005RelativeFixtureResolvesFromCaseDirectory)$' ./internal/privatefile ./internal/tools ./internal/chatgpt ./internal/permission ./internal/llmresolve ./internal/benchmark ./cmd/bench`，17 项通过。按完整导入路径复核，已排除架构分类字符串造成的误匹配。

#### Coverage Gaps
None.

<a id="review-3"></a>

### Round 3 — incremental

The final round reviewed the same code state. The separate incremental evidence is preserved in `incremental-round-3/` under the result directory.

Source fingerprint `sha256:d5bd6fad5094ea10c08c00a76806b275818f13d0510d5c0775d3237b7b857d25`. [Incremental verification](implementation.md#verification-3)

#### Verdict
**PASS** — 增量审查确认注释与文件身份比较的实现一致。保留的凭据检查和评测参数验证通过。

#### Scope
- 默认目标 `default`，显式特性 `.codexspec/specs/2026-1220-0021e3-vulpine-entry-review`。仓库 `/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1220-0021e3-vulpine-entry-review`，分支 `2026-1220-0021e3-vulpine-entry-review`。HEAD `b178f8c152b414fa2a5a9579f29f9e9b95b2218d`，基线 `origin/main` 和共同祖先均为 `e6f13eb312e5b5e11e0317648a48891284bf2417`。无单提交、父提交或额外焦点。
- 114 项中已提交 1、暂存 0、未暂存 102、未跟踪 11。按 `codexspec-process-records-v1` 仅隔离 `.codexspec/specs/2026-1220-0021e3-vulpine-entry-review/implementation.md` 与 `.codexspec/specs/2026-1220-0021e3-vulpine-entry-review/review-code.md` 交由实现方单独核验。
- 决策模式 `reviewer`。主审及 `authorization/trust` 专项分别在独立副本完成。完整目标指纹 `sha256:d5bd6fad5094ea10c08c00a76806b275818f13d0510d5c0775d3237b7b857d25`。证据目录 `/Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-d5bd6fad5094ea10c08c00a76806b275818f13d0510d5c0775d3237b7b857d25`。
- 增量起点 `sha256:931ec5a573d586a1fadfebc8d5c7b053b4a02683f79f24d9db255bfe71902f6a`。本轮审查 6 项，沿用 106 项。主审核对文件保护，专项复核凭据边界、四份 README 和开发命令。两项合约及分区完成。
- COMMON、CHANGE、LOG、BUS、SEC、ROB、CON、MAI、LANG-GO、LANG-SHELL 均已核对，覆盖文件路径、元数据来源、拒绝结果、凭据、读取时机、错误传播和命令参数。保留路径无新增运行开销，PER 不适用。

#### Findings
None.

##### Maintenance Suggestions
None.

#### Requirements Coverage
完整覆盖（complete）。CON-001、REQ-002 的凭据和命令契约与保留实现一致。新版注释说明了元数据比较。已移除的日志扫描器曾是句柄辅助函数的唯一调用方。其余确认事项按增量规则合并核对。

#### Verification Summary
- `work/primary` 离线解析全部本地包，`go test ./...` 通过 78 包。`go test -count=1 -v -run` 定向 14 项、`go list ./cmd/...`、`git diff --check e6f13eb312e5b5e11e0317648a48891284bf2417`、`gofmt -l internal/privatefile/protection.go`、文档和保留代码比对均退出 0。
- `work/specialist` 的 6 包 18 项定向测试、`git diff --check`、命令与相对用例目录核对均通过。两副本 Git 状态与内容指纹稳定。未运行实际模型评测。

#### Coverage Gaps
None.

<a id="review-4"></a>

### Round 4 — complete

Source fingerprint `sha256:d5bd6fad5094ea10c08c00a76806b275818f13d0510d5c0775d3237b7b857d25`. [Final verification and delivery](implementation.md#verification-4)

#### Verdict
**PASS** — 完整复审确认两个远程服务及其专用能力已移除，保留入口、审批和历史读取的行为与确认范围一致。

#### Scope
- 默认目标 `default`，显式特性 `.codexspec/specs/2026-1220-0021e3-vulpine-entry-review`。仓库 `/Users/xiaoming/code/foxharness-go-codexspec-worktrees/2026-1220-0021e3-vulpine-entry-review`，分支 `2026-1220-0021e3-vulpine-entry-review`。HEAD `b178f8c152b414fa2a5a9579f29f9e9b95b2218d`，基线 `origin/main` 和共同祖先均为 `e6f13eb312e5b5e11e0317648a48891284bf2417`。无单提交、父提交或额外焦点。
- 114 项中已提交 1、暂存 0、未暂存 102、未跟踪 11。按 `codexspec-process-records-v1` 仅隔离 `.codexspec/specs/2026-1220-0021e3-vulpine-entry-review/implementation.md` 与 `.codexspec/specs/2026-1220-0021e3-vulpine-entry-review/review-code.md` 交由实现方单独核验。
- 决策模式 `reviewer`。主审及 `authorization/trust` 专项分别在独立副本完成。完整目标指纹 `sha256:d5bd6fad5094ea10c08c00a76806b275818f13d0510d5c0775d3237b7b857d25`。证据目录 `/Users/xiaoming/.cache/codexspec/review/7cf2ba78ebeceb6f627359f10a087f6aba71f80cf4a1ded9b2b3b0a483c6f962/results/sha256-d5bd6fad5094ea10c08c00a76806b275818f13d0510d5c0775d3237b7b857d25`。
- 完整审查 112 项，含 67 项删除、35 项修改和 10 项新增。无沿用分区。主审完成服务清理、配置与委派、会话与记忆、凭据与模型、依赖、文档六个分区。专项核对服务授权、保留入口审批和凭据与会话三个分区。九项合约均完成。
- COMMON、CHANGE、LOG、BUS 检查配置解析、入口和存储语义。SEC 和 LANG-SHELL 检查授权、密钥、文件、命令与子进程。CON、ROB、PER 和 LANG-GO 核对网络、登录、并发准入、取消清理与资源预算。MAI 检查现行依赖、辅助函数和文档。公开接口、构建及其他适用风险均有调用链和验证证据，未涉及其他语言框架。

#### Findings
None.

##### Maintenance Suggestions
None.

#### Requirements Coverage
完整覆盖（complete）。六个已确认事项均落实到 REQ-001–003、NFR-001 或明确的范围边界。两个旧配置名解析失败。CLI 只按 CLI 来源续接，历史记录可用通用方式读取。仅已删除的配置设置过跨会话并发限制。三个保留的记忆提取调用方均由运行方跟踪。TUI 和宿主的权限派生、拒绝和取消仍有效。架构检查覆盖 11 个运行时导入方，历史上限保持 68 条边，当前违规为零。未引入替代工具、外仓或部署变更。

#### Verification Summary
- 主审在独立副本 `work/primary` 使用 Go 1.26.0 darwin/arm64 离线验证。普通和竞态各通过 78 包。两条旧包查询按预期因目录不存在退出 1，以下其他检查均退出 0。605 项依赖中没有旧服务或 Lark SDK。两个三页架构图的文本、节点和连线核对通过。
- `go list -f '{{.Dir}}' ./...`
- `go test ./...`
- `go test -race ./...`
- `go build ./...`
- `go vet ./...`
- `go mod tidy -diff`
- `git diff --check e6f13eb312e5b5e11e0317648a48891284bf2417`
- `test -z "$(gofmt -l cmd internal benchmarks)"`
- `sh scripts/check-package-tests.sh`
- `go list ./cmd/...`
- `go list ./cmd/feishu`
- `go list ./cmd/agentops`
- `go list -deps -test ./...`
- `go test -race -count=1 -run 'Test(CLIExecTargetSessionSelection|FileStoreOpenAndLatest|FileStoreListFiltersBySource|EmbeddedSource|ProfilesResolve|RunSpec|AgentSessionSerializes|DistinctAgentSessions|RunStorageFailures|ChildRunnerFailsClosed|ChildRunnerPropagates|EmbeddedChildRequires|DelegationPolicy|PerRunHooksFireTrackedContext|ProductionImportsMatchArchitecture|OnlyAuthorizedRuntimeClients)' ./cmd/vulpine ./internal/{session,runtime,childruntime,automemory,architecturetest}`
- `Python XML, label, active guide, module and baseline checks`
- 专项在 `work/specialist` 通过 `go list -deps -test` 检查 56 个项目包目录，八包定向竞态检查退出 0。两个副本检查前后的 HEAD、索引、工作区差异和新增文件指纹保持一致。
- `go test -race -count=1 -run '^Test(Profiles|RunSpec|TaskTimeout|SessionSelection|AgentSessionSerializes|DistinctAgentSessions|RunStorageFailures|Child|MCPChild|Embedded|Runner|CLIExec|Delegation|PerRunHooks|RunExtraction|PublicApproval|CancelledApproval|CompositionMountsHostTools|PublicScenarioRejects|Coordinator|FrozenCoordinator|RegistryDecorator|CancelledReview|BuildChildEvidence|PrivatePaths|MissingLink|PlanStore|PlanGuard|PlanSealed|PlanHostAliases|ReadOnlyBash|BashProcessSupervisor|NewProvider|NewProbeProvider)' ./internal/{childruntime,runtime,privatefile,automemory,tools,agenthost,permission,provider}`

#### Coverage Gaps
None.
