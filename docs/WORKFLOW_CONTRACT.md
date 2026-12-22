# 工作流字段契约与静态校验规则（提案）

> **状态：设计提案，待评审，尚未实现。** 本文把 `WORKFLOW_DSL.md` 中的概念约定细化为字段级契约，供后续 JSON Schema、语义校验器和 Go 运行时实现使用。本文与 DSL 主规范冲突时，以评审后更新的主规范为准；在正式 Schema 发布前，所有 YAML 仍不可用于真实采购。

## 1. 范围与基本约定

本文定义：

- 工作流顶层结构和步骤公共字段。
- 第一版步骤类型的必填字段、可选字段和禁止字段。
- 跳转、可达性、终止路径和未知结果的静态检查。
- CEL 表达式的变量作用域与静态类型要求。
- HTTP 响应、传输错误和副作用结果未知的分类边界。
- 分页聚合输出和工作流终止结果结构。

字段名统一使用 snake_case。除明确允许的扩展元数据外，所有对象默认拒绝未知字段（`additionalProperties: false`）。同一语义只允许一个规范字段名，不提供隐式别名。

## 2. 顶层结构

工作流文件顶层只允许：

| 字段 | 必填 | 类型 | 规则 |
|---|---:|---|---|
| schema_version | 是 | string | 当前提案值为 `"0.1"` |
| workflow | 是 | object | 工作流定义 |

`workflow` 只允许：

| 字段 | 必填 | 类型 | 规则 |
|---|---:|---|---|
| id | 是 | string | 小写 kebab-case，供应商工作流内稳定唯一 |
| description | 否 | string | 仅用于说明，不参与执行 |
| inputs | 是 | object | JSON Schema 子集，声明调用输入 |
| output | 否 | object | JSON Schema 子集；若省略，调用方仍必须按工作流类型约定处理结果 |
| start | 是 | string | 必须引用一个步骤 ID |
| limits | 是 | object | 必须显式给出本工作流的资源上限 |
| steps | 是 | array | 至少一个步骤，步骤 ID 唯一 |

### 2.1 limits

第一版要求以下字段全部显式存在：

| 字段 | 类型 | 约束 |
|---|---|---|
| timeout | duration string | 大于 0，且不得超过运行时全局上限 |
| max_steps | integer | 大于 0，且不得超过运行时全局上限 |
| max_http_requests | integer | 大于 0，且不得超过运行时全局上限 |

请求/响应体大小、表达式成本、上下文大小等由运行时全局硬上限控制；供应商配置不得提高这些全局上限。后续若开放工作流级配置，也只能收紧上限。

## 3. 步骤公共字段

每个步骤对象只允许：

| 字段 | 必填 | 类型 | 规则 |
|---|---:|---|---|
| id | 是 | string | 同一工作流内唯一，建议小写 snake_case |
| type | 是 | enum | 仅允许第 4 节列出的步骤类型 |
| on_success | 条件必填 | string | 非终止步骤必须按类型规则声明 |
| on_failure | 条件必填 | string | 可失败步骤必须声明 |
| on_unknown | 条件必填 | string | 仅有副作用不确定结果的 HTTP 步骤允许，且必须声明 |

跳转目标只能是存在的步骤 ID，或明确终止标记 `end` / `error`。不得使用空字符串、null、数组或表达式作为跳转目标。终止步骤不得声明任何跳转字段。

每种步骤只允许自己的字段集合；把其他步骤类型的字段写入当前步骤属于静态校验错误。

## 4. 步骤类型字段契约

### 4.1 http_request

字段：

| 字段 | 必填 | 类型 | 规则 |
|---|---:|---|---|
| request | 是 | object | HTTP 请求定义 |
| request.operation | 是 | enum | `read`、`write`、`destructive` |
| request.method | 是 | enum | 第一版允许 GET、POST、PUT、PATCH、DELETE；仍须与 operation 做语义校验 |
| request.path | 是 | string | 相对路径，禁止 scheme、host、userinfo、fragment |
| request.query | 否 | object | 值必须是标量或标量数组；禁止 Secret 和任意表达式插值 |
| request.headers | 否 | object | 仅允许非保留请求头；禁止覆盖认证头、Host、Content-Length 等运行时控制头 |
| request.body_expr | 条件必填 | CEL expression | POST/PUT/PATCH 等需要请求体的接口按供应商契约声明；表达式结果必须可序列化为 JSON |
| request.auth_profile | 否 | string | 必须引用 provider 中存在的认证 profile |
| request.auth | 否 | enum | 仅允许 `none`；不得与 auth_profile 同时出现 |
| request.pagination | 否 | object | 仅 operation=read 且 method=GET 时允许 |
| request.timeout | 是 | duration string | 大于 0，且不超过 workflow.limits.timeout 和全局上限 |
| request.success_status | 否 | integer array | 默认 200–299；每项必须是 100–599 的整数 |
| request.ambiguous_status | 否 | integer array | write/destructive 可选；声明收到该状态时供应商是否可能已执行副作用的歧义状态，默认将 5xx 视为歧义 |
| request.definitive_failure_status | 否 | integer array | write/destructive 可选；仅用于供应商契约明确保证副作用未发生的拒绝状态，默认空数组 |

HTTP 步骤公共跳转：

- 必须声明 `on_success` 和 `on_failure`。
- `operation: read` 不得声明 `on_unknown`。
- `operation: write|destructive` 必须声明 `on_unknown`。
- `on_unknown` 不得与 `on_failure` 指向同一目标。

静态校验：

- `operation: read` 只允许 GET；若确有安全只读 POST 查询需求，必须通过未来 DSL 版本增加明确能力，不得在首版放宽。
- `operation: write` 不得使用 DELETE；删除/取消/释放等破坏性操作必须标为 destructive。
- `operation: destructive` 允许 DELETE，也允许供应商契约明确属于破坏性的其他方法。
- pagination 仅允许 operation=read 且 method=GET。
- path 必须以单个 `/` 开始，不得以 `//` 开始；拒绝绝对 URL、反斜杠、片段标记、`.`/`..` 路径段和路径中用于绕过基路径的危险编码形式。运行时仍必须再次校验解析后的最终 URL。
- headers 不得与认证 profile 的保留头冲突。
- request.body_expr 的 CEL 静态类型必须为 JSON 可序列化类型。
- `success_status`、`ambiguous_status`、`definitive_failure_status` 三组状态不得重叠。对于 write/destructive，只有明确列入 `definitive_failure_status` 的非成功状态才能进入 `on_failure`；未列入任何集合的非成功状态默认进入 `on_unknown`。`definitive_failure_status` 必须有供应商接口契约依据，不得仅按 4xx/5xx 类别自动填充。

HTTP 结果分类：

1. 请求尚未发送，且运行时能够证明请求字节未离开客户端：进入 `on_failure`。
2. read 请求发生连接、TLS、超时或解码错误：进入 `on_failure`，保留原始错误类别。
3. write/destructive 请求在请求可能已发送后发生超时、连接中断、响应体截断或响应无法解析：进入 `on_unknown`。
4. write/destructive 收到 `ambiguous_status` 中的状态：进入 `on_unknown`。
5. 收到明确成功状态且响应符合预期：进入 `on_success`。
6. 收到 `definitive_failure_status` 中的供应商明确拒绝，且有接口契约证明副作用未发生：进入 `on_failure`。
7. 对 write/destructive，若非成功响应状态未列入 `definitive_failure_status`，必须按未知结果处理，不得仅凭 4xx/5xx 类别猜测。

默认将 5xx 视为歧义状态，其他未分类非成功状态同样进入 unknown。具体供应商如能提供明确且可引用的接口语义，可在评审后通过状态集合显式调整；不得通过通用状态码规则推断订单未创建。

### 4.2 transform

| 字段 | 必填 | 类型 | 规则 |
|---|---:|---|---|
| output_expr | 是 | CEL expression | 结果写入该步骤的 output |

- 必须声明 `on_success` 和 `on_failure`。
- 表达式只能读取当前可达且已完成步骤的 output、input、provider。
- 表达式静态类型必须与工作流后续使用要求兼容；若工作流声明 output Schema，则最终 return 必须通过该 Schema 校验。

### 4.3 condition

| 字段 | 必填 | 类型 | 规则 |
|---|---:|---|---|
| branches | 是 | array | 至少一项，按数组顺序匹配 |
| branches[].when_expr | 是 | CEL expression | 静态类型必须为 bool |
| branches[].next | 是 | string | 必须引用存在的步骤 |
| default | 是 | string | 必须引用存在的步骤 |

condition 是控制流步骤，不产生业务数据 output；不得声明 on_success/on_failure。每个分支目标及 default 都参与可达性分析。分支按顺序求值，首个 true 分支生效。

### 4.4 validate

| 字段 | 必填 | 类型 | 规则 |
|---|---:|---|---|
| assertions | 是 | array | 至少一项 |
| assertions[].expr | 是 | CEL expression | 静态类型必须为 bool |
| assertions[].code | 是 | string | 稳定错误代码 |
| assertions[].message | 是 | string | 面向操作者的非敏感说明 |

- 必须声明 `on_success` 和 `on_failure`。
- 全部断言为 true 才走 on_success；任一断言为 false 或求值失败走 on_failure。
- 断言错误不得包含 Secret 或未经脱敏的完整供应商响应。

### 4.5 return

| 字段 | 必填 | 类型 | 规则 |
|---|---:|---|---|
| output_expr | 是 | CEL expression | 生成最终成功结果 |

- 终止步骤，不得声明跳转字段。
- 表达式结果必须符合 workflow.output（若有）。
- return 只表示当前工作流成功返回，不等于采购订单已成功开通；业务状态必须由领域输出明确表达。

### 4.6 fail

| 字段 | 必填 | 类型 | 规则 |
|---|---:|---|---|
| code | 是 | string | 稳定错误代码 |
| message | 是 | string | 非敏感、可供操作者理解的错误说明 |

- 终止步骤，不得声明跳转字段。
- 不允许用 fail 表示结果未知；结果未知必须使用 return_unknown。

### 4.7 return_unknown

| 字段 | 必填 | 类型 | 规则 |
|---|---:|---|---|
| code | 是 | string | 稳定未知结果代码 |
| message | 是 | string | 明确说明需要核对，不得声称失败 |
| correlation_id_expr | 否 | CEL expression | 返回可用于核对的本地/供应商关联标识 |

- 终止步骤，不得声明跳转字段。
- 最终结构固定为 `{status: "unknown", code, message, correlation_id}`；缺少关联标识时 correlation_id 为 null。
- unknown 结果不得被通用重试器重新提交；必须由应用层订单核对流程处理。

## 5. CEL 变量与类型作用域

### 5.1 全局变量

| 变量 | 可用位置 | 类型/含义 |
|---|---|---|
| input | 所有步骤表达式 | 调用方输入，只读，类型来自 workflow.inputs |
| provider | 所有步骤表达式 | 经过筛选的公开供应商元数据；不得含 Secret |
| steps | 所有步骤表达式 | 当前执行中已完成且控制流可达的步骤记录；成功步骤有 output，失败步骤有 error |
| response | 仅分页的 items_expr、has_more_expr、next_cursor_expr | 当前分页请求的临时响应对象 |
| response | 仅分页的 items_expr、has_more_expr、next_cursor_expr | 当前分页请求的临时响应对象 |

`response` 仅在分页运行时表达式字段中可见，其他字段引用它必须报静态错误。不得暴露环境变量、Secret、文件、数据库、HTTP 客户端或进程对象。

### 5.2 步骤输出与错误类型

每个步骤执行记录是以下二选一结构，不允许同时包含 output 和 error：

- 成功：`{output: <该步骤类型的输出>}`。
- 失败：`{error: {kind, code, message, http_status?, retryable, request_may_have_been_applied}}`。

`error.kind` 使用稳定枚举：`transport`、`http_status`、`decode`、`expression`、`validation`、`policy`、`result_unknown`。`message` 必须脱敏；不得把完整响应体、认证头或 Secret 放入 error。`http_status` 仅在收到 HTTP 响应时存在；`request_may_have_been_applied` 为布尔值。未知结果错误的 kind 必须为 `result_unknown`，且 `request_may_have_been_applied=true`。

失败步骤的错误记录可通过 `steps.<step_id>.error` 在该失败路径上读取；成功步骤可通过 `steps.<step_id>.output` 读取。静态校验必须确保当前路径上对应的分支状态已确定，禁止读取其他互斥分支产生的 output/error。

### 5.3 步骤输出类型

- http_request 非分页：`{status: int, body: JSON, headers: map<string,string>}`。
- http_request 分页：`{items: list<JSON>, page_count: int, item_count: int, truncated: bool}`。
- transform：由 output_expr 的静态推断类型决定。
- condition：无业务 output。
- validate：无业务 output。
- return/fail/return_unknown：终止工作流，不写入普通步骤 output。

响应 headers 只包含运行时白名单字段，名称小写化；不得包含认证、Cookie 或 Set-Cookie 等敏感头。

### 5.4 类型检查与引用检查

- 引用的字段必须存在于静态类型中；动态 JSON 字段必须通过显式存在性检查或安全访问方式处理。
- 不允许把 nullable 值直接用于要求非空的字段。
- condition/validate 表达式必须为 bool，不接受字符串或数字的隐式真值转换。
- 数量、页码、偏移量和上限必须为整数且在允许范围内。
- 金额必须使用十进制字符串/精确 decimal 表示，不得将浮点数作为采购金额。
- CEL 仅开放纯函数白名单；不支持宏、函数或扩展时必须在 Schema/DSL 版本中明确，不得供应商自定义。

## 6. 控制流静态校验

校验器至少执行以下检查：

1. 所有步骤 ID 唯一，start 和全部跳转目标存在。
2. 终止步骤不含跳转字段；非终止步骤具有本类型要求的跳转字段。
3. 只允许合法步骤字段组合；拒绝未知步骤类型和未知字段。
4. 所有从 start 可达的路径都能到达合法终止步骤。
5. 检测所有可达环；第一版拒绝任何环，包括条件分支形成的环。
6. 检测不可达步骤并报错（首版不降级为警告）。
7. write/destructive 的 on_unknown 路径必须最终到达 return_unknown；不得到达 return 或 fail。
8. on_unknown 与 on_failure 不得指向同一节点，且两条路径不得在到达各自终止语义前合流。
9. read 请求不得声明 on_unknown；write/destructive 必须声明 on_unknown。
10. condition 的所有分支和 default 均必须可达，且每条路径都满足终止要求。
11. 每个表达式只能引用当前控制流支配关系下已完成步骤；禁止引用只在其他分支中产生、当前路径不保证存在的 output/error。
12. 每条路径的步骤数和 HTTP 请求数上界不得超过 workflow.limits；分页请求按 max_pages 计入请求上界，401 只读重放也计入请求预算。

## 7. 分页契约引用

分页对象的具体字段和策略沿用 [AUTH_PAGINATION_ORDERS.md](AUTH_PAGINATION_ORDERS.md)。表达式作用域遵循第 5 节：每页使用临时 response；分页结束后仅暴露聚合 output。分页仅用于 read GET；必须限制 max_pages、max_items、总时长和 HTTP 请求预算；触达任一上限且仍有后续数据时 truncated=true。

如果分页结果 truncated，调用方必须显式检查该标记。采购决策默认拒绝使用 truncated 商品/报价数据。

## 8. 需要在 Schema 与实现中分别完成的验证

JSON Schema 负责：

- 顶层、workflow、步骤对象的结构和类型。
- 必填字段、枚举、数组长度、字符串格式和 additionalProperties。
- 各步骤类型的字段互斥与条件必填（使用 oneOf/if-then 等）。

语义校验器负责：

- 步骤 ID 与跳转引用。
- 图可达性、环检测、终止路径和 unknown 路径约束。
- CEL 解析、变量可见性、字段引用和类型检查。
- HTTP operation/method/pagination/auth 组合约束。
- 资源上限、请求预算和供应商 profile 引用。
- 采购金额、分页截断等领域安全规则。

JSON Schema 通过不代表工作流可安全执行；运行前必须同时通过结构校验和语义校验。

## 9. 待评审事项

1. 是否接受首版只允许 `operation: read` 搭配 GET；是否存在确实需要安全只读 POST 的首发供应商。
2. 是否接受 write/destructive 默认将 5xx 归入 unknown，并要求供应商明确契约才能把特定状态归入 failure。
3. 是否接受首版拒绝所有控制流环和不可达步骤。
4. 是否接受每条路径都必须静态计算步骤数与 HTTP 请求数上界。
5. 是否接受失败步骤通过 `steps.<id>.error` 暴露脱敏错误对象，成功步骤通过 `steps.<id>.output` 暴露结果。
5. 是否接受 condition 只负责分支、不产生 output，validate 只负责断言、不产生 output。

在上述事项评审通过前，不发布正式 JSON Schema，不把示例标记为可执行配置。
