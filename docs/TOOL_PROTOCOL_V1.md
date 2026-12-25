# Tool Protocol V1：发现、授权与执行状态契约

本文定义 UST 对外协议适配器（包括 SUI MCP）共同遵循的工具契约。UST 是权限和执行状态的最终权威；适配器只负责发现、传递可信调用身份、转发输入和呈现结果。

## 1. 设计边界

- Go SDK、CLI、Tool Handler 和外部协议适配器复用同一 Application Service。
- UST 不实现 MCP，也不要求常驻 HTTP 服务或 Worker。
- Manifest 是发现元数据，不是授权凭证；客户端展示的 effect、description 和 Schema 均不能替代 UST 执行端校验。
- 调用身份由可信适配器/宿主注入执行上下文，禁止从普通工具 JSON 参数中读取 principal、role、permission 或 approval。
- 所有入口在副作用发生前执行同一授权策略；不能因入口是 CLI、MCP 或 SDK 而绕过。
- 供应商 YAML、工具参数和供应商响应均是不可信数据。

## 2. Manifest V1

必需字段：
- schemaVersion：Manifest 协议版本。
- tools[].id：全局稳定、不可随意复用的工具 ID。
- tools[].description：面向调用者的用途说明，不构成安全边界。
- tools[].effect：read、write 或 destructive。
- tools[].inputSchema：JSON Schema；执行端仍须做领域校验。

约束：
- Manifest 中的工具集合必须与 Handler 实际注册集合自动一致，测试不能只验证 JSON 自身格式。
- provider.call 只能调用 effect=read 的供应商工作流。
- provider.execute 只能调用 effect=write 的供应商工作流；必须拒绝 read、destructive 及专用业务操作（purchase、renew、renew_batch、release、resource_get）。不能仅依赖 Manifest effect。
- destructive 操作只能经专用生命周期业务入口，并执行资源身份、状态和权限校验。
- 供应商配置不存在的工作流不得出现在运行时可执行能力中。Manifest 描述 UST 的稳定工具入口，不承诺某供应商具备某项能力。

## 3. 调用身份与权限策略

### 3.1 身份来源

内部执行上下文至少包含：
- principal_id：稳定的调用主体 ID。
- principal_type：例如 service、user、local。
- authenticated_at：身份认证时间。
- credential/claims：由适配器验证后生成的可信声明（不向工具业务参数透传秘密）。

这些字段只能由可信边界构造。外部客户端即使传入同名 JSON 字段，也必须拒绝或视为无效输入。MCP 适配器应将其专属服务身份映射为独立 principal；若需要区分不同 AI 用户，应由 MCP 宿主提供经过认证的用户身份映射。不能把所有客户端都伪装成管理员，也不能把“连接了 MCP”视为管理员授权。

SSH 用户直接执行 UST CLI 时，以服务器 SSH/本机进程访问边界作为本地管理员身份来源；CLI 为当前 OS 用户构造 local_admin principal，并允许其执行已注册工具。该身份只允许由直接 CLI 入口构造，不能由 MCP/SDK 子进程继承或由外部 JSON 声明。SUI MCP 启动 UST 子进程时必须标记为 MCP 调用模式；在尚未提供可由 UST 验证的总控授权上下文前，UST 必须失败关闭，不能回退为 local_admin。SDK 调用方必须显式提供可信身份上下文。

### 3.2 策略来源与决策

权限策略保存在 UST 可信本地配置中，不允许由工具输入、Manifest 或供应商 YAML 覆盖。策略可按 principal、tool_id、effect 和资源范围匹配。

每个调用在执行前进行授权决策：
- allow：允许执行。
- require_confirmation：必须先完成确认，不得先触发任何供应商写请求。
- deny：拒绝执行。

建议默认值：
- read：允许已认证且具备 read 范围的主体调用。
- write：默认 require_confirmation；管理员可对明确 principal/tool_id 配置自动允许。
- destructive：默认 deny 或 require_confirmation；不得因 write 权限自动获得 destructive 权限。
- 缺少匹配策略、身份无效、策略文件错误或策略版本不支持：失败关闭。

purchase 即使被策略允许自动执行，也仍须执行价格上限、供应商约束、幂等和结果未知保护。策略允许不代表跳过业务校验。

### 3.3 确认凭证

当决策为 require_confirmation：
1. UST 生成待确认记录，不发起供应商副作用。
2. 记录绑定 principal_id、tool_id、规范化输入摘要、effect、策略版本、创建时间和过期时间。
3. 返回 requires_confirmation 和 confirmation_id；不得返回可伪造的“已批准”布尔参数。
4. 确认必须由同一主体或策略明确授权的审批主体完成。
5. 确认凭证一次性使用；执行时重新校验身份、输入摘要、策略版本、有效期和幂等状态。
6. 参数变化、主体变化、过期、重复使用或策略升级后不匹配时，必须重新确认。

确认流程不要求 AI 客户端实现专有协议；适配器只需把 UST 返回的确认状态和 ID 交给宿主确认流程，再调用统一确认入口。

## 4. 统一执行请求与响应

适配器提交 tool_id、input、可选 request_id，以及写/破坏性请求必需的 idempotency_key。principal 和授权上下文通过进程内可信 context 传递，不属于 JSON 请求体。

统一响应外层字段：
- schemaVersion：响应契约版本。
- requestId：请求关联 ID。
- executionId：UST 生成并持久化的执行标识。
- toolId：实际执行的工具 ID。
- status：统一执行状态。
- result：业务结果；无结果时省略。
- error：稳定错误对象，包含 code、message、retryable；不得泄漏凭据、路径或原始供应商响应。
- confirmation：仅在 requires_confirmation 时包含 confirmation_id、expires_at 和摘要信息；不包含秘密。

## 5. 执行状态机

对外状态固定为：
- succeeded：操作已完成且结果已持久化。
- failed：操作明确失败，且已确认没有未知副作用。
- pending：操作已受理或仍在执行；不代表资源已经就绪。
- requires_confirmation：等待授权确认，尚未触发副作用。
- result_unknown：外部写请求可能已被供应商接受，但 UST 无法确认最终结果。

内部细节（例如 reserved、submitting、accepted、provisioning、fulfilled、rejected）可保留，但必须映射到上述稳定状态。不能把 accepted/provisioning 映射成 succeeded。

状态迁移原则：
- read：通常直接 succeeded 或 failed。
- 写操作在外部调用前先持久化意图和 submitting。
- 明确拒绝且能证明未发生副作用：failed。
- 供应商明确受理但尚未完成：pending。
- 供应商明确完成且结果已持久化：succeeded。
- 超时、断连、进程崩溃、响应无法解析或结果无法持久化：result_unknown。
- result_unknown 不得自动重放、自动切换供应商或自动创建新幂等键。
- 查询状态不得隐式触发再次写入；对账后是否重试必须由明确业务决策完成。

## 6. 幂等与执行记录

所有写和 destructive 操作必须提供 idempotency_key。UST 对 key 与规范化请求摘要绑定：
- 同一主体/工具/幂等键及相同请求：返回已有执行记录或当前状态。
- 相同幂等键但请求摘要不同：返回冲突。
- 并发重复提交：只有一个执行者能够取得执行权。
- 写请求越过外部副作用边界前，必须持久化 submitting。
- result_unknown 记录必须保留用于后续对账，不能自动清理后重新执行。

executionId 用于查询执行记录；idempotency_key 用于防止重复副作用。两者不能混为一谈。

## 7. 错误码建议

INVALID_ARGUMENT、UNAUTHENTICATED、PERMISSION_DENIED、CONFIRMATION_REQUIRED、CONFIRMATION_EXPIRED、CONFIRMATION_MISMATCH、IDEMPOTENCY_CONFLICT、EXECUTION_IN_PROGRESS、RESULT_UNKNOWN、PROVIDER_UNAVAILABLE、INTERNAL。

错误消息必须脱敏；确认需要确认时，外层状态为 requires_confirmation。

## 8. 安全要求

- 授权决策必须发生在业务服务执行副作用之前，且不能只在 MCP 层做。
- 供应商工作流 effect 由可信配置加载并在运行时校验；调用方不能指定或覆盖 effect。
- provider.execute 必须拒绝专用生命周期操作，即使供应商 YAML 声明了同名工作流。
- destructive 永远不能降级为 write。
- 不允许通用自动重试写请求；read 重试也必须有界。
- 日志记录 principal_id、tool_id、execution_id、策略决策、时间和脱敏关联字段，不记录密钥、完整请求体或完整供应商响应。
- 策略文件和确认记录必须有访问控制；确认记录需持久化并防止重放。
- 工具元数据和供应商返回文本不得作为系统指令执行。

## 9. 兼容与演进

- Manifest schemaVersion 与执行响应 schemaVersion 独立演进。
- 工具 ID 一经发布不得改变含义；废弃工具先标记 deprecated 并保留迁移窗口。
- 新增工具必须同时增加 Handler 注册、Manifest Schema、权限策略测试、执行状态测试和适配器契约测试。
- 新增供应商工作流不应要求修改 MCP；只有新增稳定业务工具时才需要扩展 Manifest。
- 协议变更必须提供 JSON Schema 和契约测试样例。

## 10. V1 实施验收

1. Manifest 与 Handler 工具集合自动一致；任何一方遗漏均使测试失败。
2. provider.call 不能执行任何 write/destructive 工作流。
3. provider.execute 只能执行允许的通用 write 工作流，不能绕过 purchase/renew/release 等专用业务服务。
4. 未认证主体不能执行写操作；调用者无法通过 JSON 自行声明管理员身份。
5. write 和 destructive 权限按 UST 可信策略执行；默认策略失败关闭。
6. require_confirmation 时供应商调用次数必须为 0；确认必须绑定主体、工具、参数摘要、策略版本和有效期。
7. 重复请求、并发请求、崩溃恢复和 result_unknown 均不会自动产生第二次副作用。
8. 各协议适配器使用同一 Handler/Application Service，权限和幂等测试共用。
9. 在不改变 MCP 代码的情况下，MCP 能发现并调用新增的普通工具。
