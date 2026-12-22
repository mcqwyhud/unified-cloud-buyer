# 认证、分页与异步订单设计提案

> **状态：设计提案，待评审，尚未实现。** 本文补充 `WORKFLOW_DSL.md`，定义供应商认证、分页和异步订单的统一边界。示例仅表达设计意图，不是可执行配置。

## 1. 总体原则

- 供应商配置声明认证类型、密钥引用、分页参数和状态映射。
- 核心运行时实现 Secret 解析、认证注入、Token 生命周期、分页循环和轮询调度。
- 工作流表达式不得读取 Secret、环境变量或 Token 缓存。
- 认证和分页属于受控运行时能力，不允许供应商 YAML 定义任意脚本。
- 所有循环都有明确的次数、时长和数据量上限。
- 采购副作用与只读查询使用不同的重试规则。

## 2. 认证模型

### 2.1 配置与执行职责分离

认证配置放在 `provider.yaml` 的 `authentication` 节点中；工作流只选择认证配置，不实现登录过程。

建议结构：

```yaml
authentication:
  default_profile: "api"
  profiles:
    api:
      type: "bearer"
      token_secret_ref: "env:EXAMPLE_API_TOKEN"
    catalog:
      type: "api_key_header"
      header_name: "X-API-Key"
      key_secret_ref: "env:EXAMPLE_CATALOG_KEY"
```

工作流 HTTP 请求统一通过 `request.auth_profile` 选择 profile；未声明时使用 `default_profile`。匿名请求使用 `request.auth: none`，且不得同时声明 `auth_profile`。只有在供应商定义允许匿名访问时，才接受 `request.auth: none`。

认证 profile ID 是供应商配置中的稳定标识。缺失 profile、引用不存在或认证类型不受支持时，配置校验必须失败。

### 2.2 第一版认证类型建议

| 类型 | 必需配置 | 说明 |
|---|---|---|
| bearer | token_secret_ref | 运行时注入 Authorization: Bearer |
| api_key_header | header_name、key_secret_ref | API Key 放入指定请求头 |
| basic | username_secret_ref、password_secret_ref | 仅允许 HTTPS |
| oauth2_client_credentials | token_url、client_id_secret_ref、client_secret_ref、scopes（可选） | 运行时获取和缓存短期 Access Token |

第一版暂不支持 OAuth Authorization Code、设备码、密码模式、Refresh Token 授权以及需要浏览器交互的登录流程。确有供应商需求时，应单独设计交互式凭据授权流程，不能把用户名密码或登录脚本塞入 YAML。

API Key 不允许通过 URL query 参数传递，因为 URL 容易进入代理日志、错误信息和诊断记录。若某供应商只能通过 query 参数认证，应先进行单独安全评估，不纳入默认支持。

### 2.3 Secret 引用

- 只允许显式 Secret Resolver 支持的引用 scheme，例如 `env:NAME`。
- 环境变量名称属于配置元数据；环境变量值只能由运行时 Secret Resolver 读取。
- Secret 值不能写入解析后的配置快照、步骤输出、CEL 上下文、日志或错误消息。
- 缺少 Secret 时，在发起网络请求前失败，并给出 Secret 引用名称，不回显值。
- Secret Resolver 应可替换，未来可扩展操作系统密钥库或外部 Secret Manager。
- 不允许表达式通过任意环境变量名称读取环境。

### 2.4 OAuth2 Client Credentials 生命周期

OAuth2 由运行时实现，不由工作流步骤拼接 Token 请求：

1. 在需要认证的请求前检查进程内 Token 缓存。
2. Token 不存在或剩余有效期低于提前刷新窗口时，获取新 Token。
3. Token Endpoint 必须是 HTTPS，并受 provider 允许主机列表和网络出口策略约束。
4. 仅接受明确支持的 Token 响应格式；必须校验 `access_token`、`token_type` 和 `expires_in`。
5. 只在内存中缓存 Access Token，设置最大缓存寿命；第一版不将 Token 或 Client Secret 写入 SQLite。
6. 同一 profile 并发获取 Token 时应合并刷新请求，避免并发风暴。
7. 不记录 Token Endpoint 的完整请求/响应体。
8. 遇到 invalid_client、invalid_scope 等确定性认证错误时不循环重试。

Token Endpoint 配置应使用独立字段，不允许在普通工作流中通过任意 URL 请求来模拟 Token 获取。

### 2.5 401 与自动重放

- 对只读请求，运行时可以在确认认证失败后刷新 Token 并最多重放一次。
- 对创建订单、付款、取消订单等有副作用请求，不自动重放。即使收到 401，也应遵循供应商接口语义和订单核对策略，不把认证刷新机制当作幂等保证。
- write/destructive 请求的非成功响应不能仅凭 HTTP 状态码类别认定为未生效。只有供应商契约明确保证副作用未发生、并在工作流中列入 `definitive_failure_status` 的状态才进入普通失败路径；默认 5xx 及其他未分类状态进入 `on_unknown`，先核对而不是重提请求。
- 不对 403 自动刷新 Token。
- 401 重放必须计入 HTTP 请求预算和工作流总时长。
- 自动重放次数固定且有上限，不可由供应商配置无限提高。

### 2.6 Header 冲突与脱敏

认证运行时拥有 Authorization 及 profile 指定认证头的写入权。工作流不得覆盖这些保留头；Schema/静态校验必须拒绝冲突。

默认脱敏字段至少包括 Authorization、Proxy-Authorization、Cookie、Set-Cookie、API Key 常见头和配置中声明的敏感字段。脱敏应在日志、错误、审计事件和调试输出的统一出口执行。

## 3. 分页模型

### 3.1 为什么分页由运行时执行

分页是对同一个只读查询的受限重复执行。若要求每个供应商在 DSL 中自行编写循环，会导致配置复杂、循环边界不一致，也难以统一防止无界请求。

因此建议将分页作为 `http_request` 的可选受控子配置，而不是开放通用循环步骤。每次分页仍使用同一认证 profile、URL 安全策略、请求预算和超时限制。

### 3.2 第一版分页策略

| 策略 | 典型接口 | 配置参数 |
|---|---|---|
| none | 不分页 | 无 |
| page_number | 页码 + 每页数量 | page_param、page_size_param、start_page、page_size |
| offset | 偏移量 + limit | offset_param、limit_param、start_offset、page_size |
| cursor | 游标/Continuation Token | cursor_param、next_cursor_expr、page_size_param（可选） |

第一版不自动跟随响应中的任意完整 URL 或 Link Header。此类 URL 可能改变主机或协议，若未来支持，必须只允许相对链接并重新执行 URL 和网络策略校验。

### 3.3 分页概念配置

```yaml
request:
  operation: "read"
  method: "GET"
  path: "/v1/products"
  query:
    status: "active"
  pagination:
    strategy: "page_number"
    page_param: "page"
    page_size_param: "per_page"
    start_page: 1
    page_size: 50
    items_expr: "response.body.items"
    has_more_expr: "response.body.has_more"
    max_pages: 20
    max_items: 1000
```

以上字段名是提案。正式格式需在 JSON Schema 中按策略做条件约束，禁止互相矛盾或无关字段混用。

### 3.4 分页执行语义

- `items_expr` 与 `has_more_expr` 在每页独立求值，使用只读临时变量 `response`，其结构固定为 `{status, body, headers}`；例如 `response.body.items`。`items_expr` 的结果必须是数组，`has_more_expr` 的结果必须是布尔值。
- page_number 和 offset 模式必须提供明确的终止判定，优先使用 `has_more_expr`；不允许仅凭“本页数量少于 page_size”推断结束，除非供应商官方文档明确保证该语义并在配置中声明。
- cursor 模式必须提供 `next_cursor_expr`，空值表示结束；游标必须是受大小限制的标量。
- 每次请求的页码、offset 或 cursor 由运行时维护，不暴露可变全局状态给 CEL。
- 普通步骤不得读取分页临时变量 `response`；分页完成后，HTTP 步骤的最终输出固定为 `{items, page_count, item_count, truncated}`，通过 `steps.<step_id>.output` 引用。
- 页请求顺序执行；第一版不并发拉取页面，以保持限流行为可预测。
- 同一 cursor 重复出现、页码/offset 不前进、返回结构错误时，分页失败并保留可诊断错误。
- `max_pages`、`max_items` 必须为正数且不能超过全局硬上限。
- 达到上限但供应商仍表示有下一页时，结果必须标记 `truncated: true`，不得伪装成完整列表。
- 总请求数和总执行时间计入工作流预算。
- 分页仅允许用于明确声明为只读的请求；有副作用的请求不得启用分页。

### 3.5 分页结果

建议标准输出：

```json
{
  "items": [],
  "pages_fetched": 1,
  "items_count": 0,
  "truncated": false
}
```

运行时不得静默去重，因为不同供应商可能允许同一资源出现在不同页。若业务需要去重，应由统一领域层基于有依据的稳定资源 ID 执行，并记录规则。

## 4. 异步订单与 CLI 生命周期

### 4.1 不把长轮询塞进一次性工作流

项目采用按需启动 CLI，不依赖常驻进程。创建订单工作流负责提交订单并返回供应商订单引用和初始状态；之后由独立的订单查询工作流读取状态。

建议流程：

1. 采购应用层先持久化本地采购意图和幂等关联 ID。
2. 执行创建订单工作流。
3. 如果供应商同步返回订单，保存供应商订单 ID 和状态。
4. 如果供应商返回处理中/已受理状态，保存为 pending。
5. CLI 退出；供应商继续处理订单。
6. 用户执行 `buyer order status` 查询一次，或 `buyer order wait` 在当前命令生命周期内进行有界轮询。
7. Cron/systemd timer 可定期调用 status 命令，不要求程序常驻。

### 4.2 订单状态与供应商状态映射

建议统一订单状态至少包括：

- `submitting`：已持久化采购意图，正在提交。
- `pending`：供应商已受理，仍在处理。
- `succeeded`：供应商确认成功。
- `failed`：供应商明确确认失败。
- `unknown`：提交结果无法确定，必须核对。
- `cancel_pending`：取消请求已提交，等待确认。
- `cancelled`：供应商确认取消。

供应商状态映射必须显式配置。未知状态不能默认映射为成功或失败，应保留原始状态并映射到 `pending` 或 `unknown` 的安全分支，具体规则须根据接口语义审核。

### 4.3 有界 wait

`order wait` 是应用层命令，不是供应商 YAML 的任意循环：

- 必须设置最大等待时长和最大查询次数。
- 每次查询通过独立的 order-query 工作流执行。
- 查询间隔采用运行时策略，支持有限退避和随机抖动。
- 用户中断命令时，已保存的订单状态不得丢失。
- 到达等待上限时返回当前状态，不将 pending 误报为失败。
- 后续再次运行命令可以从 SQLite 中恢复订单引用并继续查询。
- 供应商查询接口不可用时，保留最后一次已知状态和查询错误。

### 4.4 结果未知恢复

创建订单请求超时后：

- 本地订单进入 `unknown`，保存操作关联 ID、请求指纹（不得包含 Secret）和已知的供应商引用。
- 优先使用供应商支持的幂等键、客户端引用 ID 或订单查询接口核对。
- 无法核实时要求人工介入或等待下一次核对。
- 不得因再次运行 CLI 就自动重新提交创建订单请求。

字段级必填规则、步骤错误对象、状态码分类和完整静态校验清单见[工作流字段契约与静态校验规则](WORKFLOW_CONTRACT.md)。

## 5. 工作流 DSL 对应调整建议

建议对 `WORKFLOW_DSL.md` 作如下补充：

- `http_request.request.auth_profile`：选择 provider 中的认证 profile。
- `http_request.request.pagination`：声明受限分页策略。
- 非分页 HTTP 请求输出统一为 `{status, body, headers}`；启用分页时输出 `{items, page_count, item_count, truncated}`。分页表达式只在每页执行期间使用临时只读变量 `response`。
- HTTP 请求必须声明或由运行时安全策略判定其操作类别；只有只读请求允许分页和认证失败后的有限重放。
- 订单等待属于应用层用例，不开放供应商 YAML 自定义无限轮询步骤。

这些字段只有在正式 Schema 和运行时实现完成后才可使用。

## 6. 必须补充的测试场景

### 认证

- 缺少 Secret、空 Secret 和错误引用。
- Bearer、API Key Header、Basic 的请求注入和日志脱敏。
- OAuth Token 获取、过期、提前刷新和并发刷新。
- Token Endpoint 主机不在白名单、非 HTTPS、恶意重定向。
- 401 只读请求最多重放一次；403 不刷新。
- 有副作用请求绝不自动重放。
- 工作流不得覆盖认证保留头。

### 分页

- page_number、offset、cursor 正常结束。
- 空页、缺字段、错误数据类型和畸形响应。
- cursor 重复、offset 不前进和 has_more 不终止。
- 达到 max_pages/max_items 时正确标记 truncated。
- 跨页请求总数受全局预算约束。
- 分页只允许用于只读请求。

### 订单

- 同步成功、异步 pending、明确失败。
- 创建请求超时进入 unknown。
- CLI 中断后能恢复本地订单并继续查询。
- wait 达到时间/次数上限后保留 pending。
- 未知供应商状态不映射为成功。
- 重新执行命令不会重复创建订单。

## 7. 建议的第一版范围

为控制首版复杂度，建议采用以下基线：

- 认证先实现 Bearer、API Key Header 和 Basic；OAuth2 Client Credentials 保留为第二阶段能力，除非首个真实供应商明确需要。
- Secret Resolver 首版只支持环境变量引用，但接口设计为可替换实现。
- 每个 HTTP 请求必须声明 `operation: read|write|destructive`，分页和认证失败重放只允许 read。
- page_number 和 offset 必须有明确的 `has_more_expr`；cursor 以空游标终止。首版不根据页大小猜测是否结束。
- 分页达到上限时标记 truncated；默认禁止将 truncated 商品/报价结果用于采购决策，除非调用方显式支持并展示不完整状态。
- 对 write/destructive 请求，传输结果不确定时必须走独立 `on_unknown` 分支，最终保存为 unknown；不允许通用重放。

## 8. 尚待评审的问题

1. 是否接受上述第一版范围作为正式基线。
2. 首个真实供应商是否确实需要 OAuth2 Client Credentials。
3. 是否存在无法使用 HTTP Header 认证、必须 query 参数认证的目标供应商（如有需单独安全评估）。

在这些问题评审通过前，相关能力保持提案状态。
