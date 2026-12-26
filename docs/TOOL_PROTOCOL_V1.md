# Tool Protocol V1：工具发现与执行状态契约

本文定义 UST 对外协议适配器（包括 SUI MCP）共同遵循的工具契约。UST 是业务执行、参数校验、幂等和执行状态的最终权威；身份认证和用户权限由调用 UST 的外部入口负责。

## 1. 设计边界

- Go SDK、CLI、Tool Handler 和外部协议适配器复用同一 Application Service。
- UST 不实现 MCP，也不要求常驻 HTTP 服务或 Worker。
- Manifest 是工具发现和业务影响描述；客户端展示的 effect、description 和 Schema 均不能替代 UST 执行端校验。
- UST 不维护管理员、用户、角色、权限策略或认证会话，也不验证 JWT、principal、role、permission 或 approval。
- SSH 登录并能够执行 UST CLI 的用户即处于本机管理员信任边界；远程适配器（例如 SUI MCP）必须在调用 UST 前自行完成认证和授权。
- 所有入口在副作用发生前执行相同的参数、业务规则、资源状态、幂等和安全校验；这些执行校验不能被外部适配器替代。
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
- provider.schema 是只读元数据工具，返回指定供应商工作流的 input_schema；不访问供应商 API、不返回凭证。缺少 Schema 的旧工作流返回 schema_available=false 和 input_schema=null。
- provider.call 可调用 effect=read 的 discover 工作流以刷新目录；它不创建采购订单。purchase 仍是独立业务入口，resource_get 仍使用 resource.get 专用工具。
- provider.execute 只能调用 effect=write 的供应商工作流；必须拒绝 read、destructive 及专用业务操作（purchase、renew、renew_batch、release、resource_get）。不能仅依赖 Manifest effect。
- destructive 操作只能经专用生命周期业务入口，并执行资源身份和状态校验。
- 供应商配置不存在的工作流不得出现在运行时可执行能力中。Manifest 描述 UST 的稳定工具入口，不承诺某供应商具备某项能力。
- 工作流可声明 input_schema。UST 在 provider.call 发起外部请求前执行该 Schema 校验；Schema 仅支持文档定义的受限 JSON Schema 子集。外部适配器可以据此生成自身输入界面，但不能替代 UST 的最终校验。

## 3. 调用边界

UST 是独立工具执行引擎，不是管理员认证或权限管理系统。

- UST CLI 不要求额外管理员账号、密码、Token、OS 用户白名单或二次认证。能够通过 SSH 登录主机并执行 CLI 的用户，即按本机管理员处理。
- UST 不识别调用方身份，不维护 principal，不验证总控 JWT，也不接收调用方通过工具参数自报的角色或权限。
- SUI MCP 等远程入口必须在启动/调用 UST 之前完成自身需要的身份认证和权限检查。UST 不重复实现这些外部系统的授权机制。
- Manifest 中的 effect 用于描述工具的业务影响级别，供客户端展示、确认流程和风险判断；它不是 UST 管理员权限策略，也不是授权凭证。
- 外部入口可以要求用户确认高风险操作，但 UST 仍必须独立执行参数、资源身份、状态、幂等和供应商业务校验。

UST 不提供通用的“确认凭证”或“已批准”参数。调用方不得通过普通 JSON 字段绕过业务校验。

## 4. 统一执行请求与响应

适配器提交 tool_id、input、可选 request_id，以及写/破坏性请求必需的 idempotency_key。调用方身份和权限上下文不属于 UST 工具协议。

统一响应外层字段：
- schemaVersion：响应契约版本。
- requestId：请求关联 ID。
- executionId：UST 生成并持久化的执行标识。
- toolId：实际执行的工具 ID。
- status：统一执行状态。
- result：业务结果；无结果时省略。
- error：稳定错误对象，包含 code、message、retryable；不得泄漏凭据、路径或原始供应商响应。
- 工具执行结果只表达实际业务执行状态，不将外部入口的用户确认状态伪装成 UST 执行结果。

## 5. 执行状态机

对外状态固定为：
- succeeded：操作已完成且结果已持久化。
- failed：操作明确失败，且已确认没有未知副作用。
- pending：操作已受理或仍在执行；不代表资源已经就绪。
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
- 同一工具/幂等键及相同请求：返回已有执行记录或当前状态。
- 相同幂等键但请求摘要不同：返回冲突。
- 并发重复提交：只有一个执行者能够取得执行权。
- 写请求越过外部副作用边界前，必须持久化 submitting。
- result_unknown 记录必须保留用于后续对账，不能自动清理后重新执行。

executionId 用于查询执行记录；idempotency_key 用于防止重复副作用。两者不能混为一谈。

## 7. 错误码建议

INVALID_ARGUMENT、IDEMPOTENCY_CONFLICT、EXECUTION_IN_PROGRESS、RESULT_UNKNOWN、PROVIDER_UNAVAILABLE、INTERNAL。

错误消息必须脱敏；不得泄漏凭据、路径或原始供应商响应。

## 8. 安全要求

- 所有工具输入必须经过严格 JSON 解码和领域参数校验；拒绝未知字段和尾随 JSON。
- 供应商工作流 effect 由可信配置加载并在运行时验证；调用方不能指定或覆盖 effect。
- provider.execute 必须拒绝专用生命周期操作，即使供应商 YAML 声明了同名工作流。
- destructive 操作不能降级为普通 write；必须使用专用业务入口和资源状态校验。
- 不允许通用自动重试写请求；read 重试也必须有界。
- 日志记录工具 ID、执行 ID、时间和脱敏关联字段，不记录密钥、完整请求体或完整供应商响应。
- 供应商 YAML、工具参数、供应商响应均是不可信数据，不得作为系统指令执行。
- 供应商 API 凭据由独立配置文件管理，允许运维人员直接编辑明文配置；不得引入静态加密、解密或密钥托管层。密钥不得进入日志、错误消息或普通工具响应。

## 9. 兼容与演进

- Manifest schemaVersion 与执行响应 schemaVersion 独立演进。
- 工具 ID 一经发布不得改变含义；废弃工具先标记 deprecated 并保留迁移窗口。
- 新增工具必须同时增加 Handler 注册、Manifest Schema、参数校验测试、执行状态测试和适配器契约测试。
- 新增供应商工作流不应要求修改 MCP；只有新增稳定业务工具时才需要扩展 Manifest。
- 协议变更必须提供 JSON Schema 和契约测试样例。

## 10. V1 实施验收

1. Manifest 与 Handler 工具集合自动一致；任何一方遗漏均使测试失败。
2. provider.call 不能执行任何 write/destructive 工作流。
3. provider.execute 只能执行允许的通用 write 工作流，不能绕过 purchase/renew/release 等专用业务服务。
4. UST 不维护外部管理员身份或权限；CLI 在 SSH 主机信任边界内直接执行。
5. 工具 effect 元数据准确描述 read/write/destructive 业务影响，但不被误用为身份授权。
6. 参数校验、资源状态校验和幂等检查均在供应商副作用前完成。
7. 重复请求、并发请求、崩溃恢复和 result_unknown 均不会自动产生第二次副作用。
8. 各协议适配器使用同一 Handler/Application Service，业务校验和幂等测试共用。
9. 在不改变 MCP 代码的情况下，MCP 能发现并调用新增的普通工具。


## 11. CLI Manifest 发现入口

`ust tools list` 将当前内嵌 Manifest 原样输出为 JSON，供 MCP 等外部协议适配器发现工具。

- 此命令不加载供应商凭据、不初始化采购服务或数据库，也不执行任何工具。
- 输出必须与 Go SDK 的 `Manifest()` 完全一致；不得在 CLI 中维护第二份工具清单。
- 外部适配器应校验 `schemaVersion`、工具 ID 唯一性、effect 和 inputSchema；无法安全表达的 Schema 必须拒绝注册，不得放宽约束。
- Manifest 发现不是授权。每次执行仍由外部适配器完成自己的身份认证和授权检查。
