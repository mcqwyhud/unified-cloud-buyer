# 工作流 DSL 规范提案

> **状态：设计提案，尚未定稿、尚未实现。** 本文用于确定工作流配置与运行时之间的契约。字段级必填规则、步骤字段集合、CEL 类型和静态校验清单见[工作流字段契约与静态校验规则](WORKFLOW_CONTRACT.md)。正式发布前，需要通过代表性供应商样例、JSON Schema 和测试用例验证。不得将本文中的示例当作当前可执行配置。

## 1. 设计目标

工作流 DSL 用于描述供应商 API 操作，同时保持执行能力有限、可静态校验、可测试和可演进。

设计目标：

- 新供应商的常见 API 差异尽量通过 YAML 表达，不修改核心业务代码。
- 配置只描述数据和有限步骤，不承载任意程序。
- 每个步骤具有稳定 ID、明确输入输出和控制流。
- 工作流可在执行前完成结构、引用、类型和安全策略校验。
- 运行时对总时长、步骤数、请求数和数据大小设置硬限制。
- 版本升级有明确兼容策略。

非目标：

- 将 YAML 设计成通用编程语言。
- 支持任意插件脚本、动态代码加载或任意网络访问。
- 第一版覆盖所有供应商的特殊 API 能力。
- 允许配置作者绕过采购策略或安全边界。

## 2. 文件与版本

每个工作流独立存放在供应商目录的 `workflows/` 下。建议使用小写 kebab-case 文件名。

顶层字段：

| 字段 | 类型 | 说明 |
|---|---|---|
| schema_version | string | 工作流格式版本，初期提案为 `0.1` |
| workflow.id | string | 工作流稳定标识 |
| workflow.description | string | 可选的人类可读说明 |
| workflow.inputs | object | 输入数据结构声明 |
| workflow.start | string | 起始步骤 ID |
| workflow.limits | object | 工作流执行上限 |
| workflow.steps | array | 有序步骤定义 |

版本字段必须显式存在。运行时遇到不支持的主版本必须拒绝执行，不得忽略未知字段后继续运行。正式版本发布后，Schema 与示例应按版本目录管理。

## 3. 控制流模型

采用**显式步骤 ID + 显式跳转**，不依赖数组顺序隐式执行。

- 每个步骤的 `id` 在同一工作流内唯一。
- `start` 必须引用一个存在的步骤。
- `on_success` 和 `on_failure` 只能引用存在的步骤 ID。
- 对 `operation: write|destructive` 的 HTTP 步骤，必须单独声明 `on_unknown`，用于处理请求可能已被供应商接收但客户端无法确认的结果。
- 条件步骤通过有序分支选择下一步骤。
- `return`、`fail` 和 `return_unknown` 是终止步骤。
- 不允许隐式 fall-through。
- 第一版禁止任意循环；静态校验必须检测循环并拒绝。后续如需轮询，使用具有独立次数和总时长上限的专用步骤，不开放无界跳转。

第一版不使用 `end` / `error` 这类隐式终止标记；所有路径必须显式到达 `return`、`fail` 或 `return_unknown` 终止步骤。每个可执行步骤必须明确成功和失败去向；终止步骤除外。工作流必须保证所有可达路径最终进入终止步骤。不可达步骤应作为校验错误或严格警告处理。

## 4. 数据作用域与步骤输出

运行时为每次执行创建隔离的数据上下文：

- `input`：调用方传入并通过输入契约校验的数据，只读。
- `steps`：已完成步骤的执行记录，按步骤 ID 索引，只读；成功步骤提供 `output`，失败步骤提供脱敏的 `error`。具体错误对象和路径可见性见[字段契约](WORKFLOW_CONTRACT.md)。
- `provider`：经过筛选的供应商公开元数据，只读。

成功步骤输出通过稳定路径引用，例如 `steps.fetch_products.output.items`；失败步骤的脱敏错误通过 `steps.fetch_products.error` 引用。只能引用当前执行中已完成且在当前控制流路径上确定存在的执行记录字段。不得引用未来步骤或其他工作流的运行时变量。

禁止把整个进程环境、文件系统、任意网络客户端或数据库句柄暴露给表达式。

## 5. 表达式

表达式采用 CEL，并由运行时提供受限变量环境。

表达式规则：

- 每个表达式必须在加载阶段进行语法解析和类型检查。
- 只开放项目明确登记的变量和纯函数。
- 禁止自定义函数执行网络、文件、进程、反射或动态代码加载。
- 对表达式输入大小、执行成本和结果大小设置限制。
- 不允许表达式访问 Secret 原文。
- 变量路径和函数集合属于 DSL 版本契约，不能由单个供应商任意扩展。

在 JSON/YAML 字段中，表达式应使用独立的 `*_expr` 字段，不采用字符串内隐式插值，避免普通文本与表达式语法混淆。

## 6. 第一版步骤类型范围

第一版先实现小而明确的步骤集合：

| 类型 | 职责 | 主要配置 | 输出 |
|---|---|---|---|
| http_request | 调用供应商相对路径 API | request.operation、method、path、query、headers、body_expr、auth_profile、pagination、timeout | `output.status`、`output.body`、`output.headers` |
| transform | 将已有数据转换为新结构 | output_expr | 标准化数据 |
| condition | 根据布尔表达式选择分支 | branches、default | 分支结果 |
| validate | 对数据执行声明式约束检查 | assertions | 校验结果或失败 |
| return | 返回工作流结果 | output_expr | 最终结果 |
| fail | 以类型化错误结束 | code、message | 失败结果 |
| return_unknown | 终止并返回无法确认的副作用结果 | code、message、correlation_id_expr（可选） | 固定结构的 unknown 结果，禁止自动重试 |

`http_request` 的成功输出固定为 `{status, body, headers}`，其中 `headers` 仅包含白名单响应头；分页启用时，`output` 改为 `{items, page_count, item_count, truncated}`。分页表达式在每页请求完成后使用临时只读变量 `response` 求值，其结构为 `{status, body, headers}`；普通后续步骤只能通过 `steps.<step_id>.output` 访问步骤最终输出。

`return_unknown` 是终止步骤，其最终结果结构固定为 `{status: "unknown", code, message, correlation_id}`；`correlation_id` 可为空。它不得被解释为普通失败或可重试结果。

第一版暂不开放通用 `loop`、任意 `retry` 和任意 `delay`。轮询和安全重试应在明确其次数、总时长、可重试错误与副作用语义后，通过专用受限能力加入。

未知步骤类型必须拒绝，不得静默跳过。

## 7. HTTP 请求步骤

HTTP 请求必须遵循以下约束：

- 只允许相对路径，不允许在步骤中指定完整 URL 或覆盖基础主机。
- method 使用明确的允许列表。
- 最终 URL 必须基于 provider 的 base URL 解析，并执行主机、端口、协议和 IP 地址策略校验。
- 默认只允许 HTTPS；本地模拟测试可通过显式测试模式使用本地 HTTP，不得将该例外带入生产执行。
- TLS 证书验证必须开启。
- 禁止自动跟随未经重新校验的重定向；每次重定向都必须重新执行网络访问策略。
- 每个请求必须有超时，且不能超过工作流和全局上限。`operation`、`auth_profile`、`pagination`、`timeout` 均属于 `request` 节点；`on_success`、`on_failure`、`on_unknown` 属于步骤节点。
- 请求体、响应体、响应头数量和单个头大小必须有限制。
- 只将明确允许的响应头放入步骤输出，不保留认证相关头。
- 错误响应也必须遵循响应体上限和脱敏规则。
- 默认不自动重试。只有被运行时明确认定为安全的只读操作，才可使用受限重试策略。
- 每个 HTTP 请求必须在 `request.operation` 声明 `read|write|destructive`。
- 只有 `operation: read` 可启用分页和认证失败后的有限重放。
- `write` 和 `destructive` 请求不得由通用 HTTP 步骤自动重试或重放。
- `write` 和 `destructive` 请求必须定义 `on_unknown`；传输中断、超时等无法证明请求未生效的情况必须走该路径。

字段级必填规则、状态码分类和静态校验清单见[工作流字段契约与静态校验规则](WORKFLOW_CONTRACT.md)。认证信息由运行时的认证配置注入，不允许在工作流表达式中读取 Secret。认证 profile、Token 生命周期和认证失败重放规则见[认证、分页与异步订单设计提案](AUTH_PAGINATION_ORDERS.md)。

## 7.1 认证与分页运行时能力（提案）

HTTP 请求的认证选择字段统一为 `request.auth_profile`，用于选择 provider 中的认证 profile；未声明时使用 provider 默认 profile。显式匿名请求使用 `request.auth: none`，不得同时声明 `auth_profile`。认证类型、Secret Resolver、OAuth Token 缓存和 401 处理规则以 [AUTH_PAGINATION_ORDERS.md](AUTH_PAGINATION_ORDERS.md) 为准。

HTTP 请求的分页配置统一放在 `request.pagination`。分页由运行时顺序执行，不开放通用循环；仅允许只读请求，并且必须设置 max_pages、max_items 和总时长/请求预算。分页输出为聚合结果，达到上限但仍有下一页时必须标记 `truncated: true`。具体策略和字段见 [AUTH_PAGINATION_ORDERS.md](AUTH_PAGINATION_ORDERS.md)。

上述字段仍是提案，正式 Schema 和运行时实现前不得用于可执行配置。

## 8. 执行限制

工作流必须声明限制，运行时还必须设置不可被供应商配置提高的全局硬上限。建议至少限制：

- 工作流总执行时长。
- 最大执行步骤数。
- 最大 HTTP 请求数。
- 单次请求超时。
- 请求体和响应体大小。
- 表达式执行成本。
- 单个输出和总上下文大小。

有效限制取工作流声明值与运行时全局上限中的更严格值。缺失必要限制时应使用安全默认值或拒绝执行，不得解释为无限制。

## 9. 错误语义

错误至少区分：

- 配置错误：格式、引用或类型不合法，执行前拒绝。
- 策略拒绝：网络、资源限制或采购策略不允许。
- 供应商错误：供应商返回明确失败响应。
- 传输错误：连接、TLS 或超时问题。
- 解码错误：响应格式不符合预期。
- 结果未知：副作用请求可能已被供应商接收，但客户端无法确认结果。

`on_failure` 只负责将可处理的步骤错误路由到后续步骤，不得抹除原始错误类别。结果未知必须作为独立状态传递，不能被普通失败分支转换为可安全重试。副作用请求的 `on_unknown` 不能与 `on_failure` 指向同一路径，且必须最终进入 `return_unknown`。`on_unknown` 仅用于无法判定副作用是否生效的传输/客户端不确定情形；只有列入 `request.definitive_failure_status` 且有供应商契约证明副作用未发生的拒绝状态，才属于 `on_failure`；其他无法证明未生效的非成功状态进入 `on_unknown`。

## 10. 工作流输入输出契约

- 输入必须声明类型，并在执行前校验。
- 返回值必须符合调用方声明的输出契约。
- 不能把未经验证的供应商响应直接当作统一领域对象。
- 字段映射失败时应返回可定位错误，不得静默填充可能影响采购决策的默认值。
- 金额必须保留币种和计费周期；缺失或不明确时不得用于真实采购。

## 11. 概念示例

以下示例展示控制流形状，不代表正式 Schema，也不保证当前运行时可执行：

```yaml
schema_version: "0.1"

workflow:
  id: "product-list"
  description: "查询供应商商品"
  inputs:
    type: "object"
    properties: {}
    additionalProperties: false
  start: "fetch_products"
  limits:
    timeout: "20s"
    max_steps: 8
    max_http_requests: 2

  steps:
    - id: "fetch_products"
      type: "http_request"
      request:
        operation: "read"
        method: "GET"
        path: "/v1/products"
        timeout: "10s"
      on_success: "normalize_products"
      on_failure: "request_failed"

    - id: "normalize_products"
      type: "transform"
      output_expr: "steps.fetch_products.output.body.items"
      on_success: "return_products"
      on_failure: "mapping_failed"

    - id: "return_products"
      type: "return"
      output_expr: "steps.normalize_products.output"

    - id: "request_failed"
      type: "fail"
      code: "PROVIDER_REQUEST_FAILED"
      message: "供应商商品查询失败"

    - id: "mapping_failed"
      type: "fail"
      code: "PROVIDER_RESPONSE_MAPPING_FAILED"
      message: "供应商商品响应映射失败"
```

示例中的输入契约、表达式环境和 HTTP 输出字段仍需通过正式 Schema 与运行时接口进一步精确定义。

## 12. 定稿前必须验证的场景

- 简单 GET 商品列表和分页。
- Token/Bearer 等认证注入，不向表达式暴露密钥。
- 商品响应映射到统一模型。
- 缺字段、错误类型和畸形 JSON 的处理。
- 供应商 4xx、5xx、限流和超时。
- 条件分支、失败分支和不可达步骤检测。
- 恶意 URL、重定向、私网地址和 DNS 变化防护。
- 下单请求超时后产生结果未知，且不会自动重复提交。
- 工作流超过步骤、请求、时长或载荷上限时被中止。

## 13. 异步订单与工作流边界

创建订单工作流只负责提交订单并返回供应商订单引用及初始状态，不应在单次工作流中进行无界等待。订单查询使用独立工作流；跨命令状态保存在 SQLite。有限等待由应用层 `order wait` 用例驱动，并受最大等待时长和查询次数限制。创建订单超时必须进入结果未知处理，不得自动重放。详见 [AUTH_PAGINATION_ORDERS.md](AUTH_PAGINATION_ORDERS.md)。

## 14. 后续扩展原则

新增步骤类型前必须回答：

1. 是否有至少两个真实场景需要该能力，或有充分理由作为通用原语？
2. 是否可以由现有步骤组合实现？
3. 输入、输出、错误和副作用语义是否明确？
4. 是否可以静态校验？
5. 是否具有硬性资源上限？
6. 是否有单元测试、模拟测试和安全测试？
7. 是否需要升级 DSL 主/次版本？

新增能力必须由核心运行时实现并经过代码审查。供应商 YAML 不能自行定义新的可执行步骤类型。
