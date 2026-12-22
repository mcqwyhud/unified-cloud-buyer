# 统一 HTTP API 契约（v1 设计基线）

> 状态：第一版 API 设计基线，尚未实现。本文用于冻结首轮 Go 实现边界；实现中发现阻断性问题时，按设计决策流程修改并同步契约。所有示例均为虚构数据。

## 1. 目标与不可违反的约束

统一云商对外只提供一套跨品类 HTTP 业务 API。购买计算、网络、存储、数据库、域名、软件订阅或其他数字服务，使用相同的商品发现、报价、预览、下单、订单查询和交付查询接口。

- 不创建 `/vps`、`/proxy`、`/storage` 等品类专用采购端点。
- 不为不同品类创建独立订单模型、状态机、HTTP 客户端或采购流程。
- 商品差异通过 `category`、版本化 `capabilities`、`attributes` 和供应商 Offer 映射表达。
- 供应商差异只在 Provider Adapter/YAML 内部处理；公共 API 不暴露供应商原始请求、响应或凭据。
- HTTP Handler 只做协议处理、认证授权、输入校验和输出编码；所有业务规则进入 Application Service。
- CLI 和协议无关 Tool Handler 调用相同 Application Service，不通过 HTTP 自我调用。
- 第一版采用模块化单体；HTTP 服务通过显式命令启动，不要求后台常驻。

## 2. API 基础约定

- Base path：`/api/v1`。
- Content-Type：请求和响应均使用 `application/json; charset=utf-8`。
- 字段命名：`snake_case`。
- 时间：RFC 3339 UTC 时间戳。
- ID：不透明字符串，由服务端生成；客户端不得解析其内部结构。
- 金额：十进制字符串 + ISO 4217 `currency`，禁止 JSON 浮点数。
- 数量：数值字符串 `value` + 明确 `unit`；不允许跨单位直接比较。
- 未知值：省略字段或使用明确的 `status`/`known` 语义；不得用 `0`、`false` 或空字符串冒充未知。
- 未声明字段默认拒绝；各请求 Schema 明确是否允许扩展。
- API 版本只在路径中体现；同一 v1 内只做向后兼容增加，不静默改变字段含义。

## 3. 统一资源与端点

| 方法 | 路径 | 用途 | 访问类型 |
|---|---|---|---|
| GET | `/categories` | 列出分类 | read |
| GET | `/capabilities` | 列出标准能力及版本 | read |
| GET | `/providers` | 列出启用的供应商 | read |
| GET | `/products` | 搜索统一商品 | read |
| GET | `/products/{product_id}` | 商品详情 | read |
| GET | `/offers` | 查询可购买 Offer | read |
| GET | `/offers/{offer_id}` | Offer 详情 | read |
| POST | `/quotes` | 获取报价快照 | read（有外部查询成本时仍不创建采购） |
| GET | `/quotes/{quote_id}` | 查询报价快照 | read |
| POST | `/order-previews` | 生成采购预览、预算和策略检查 | read |
| POST | `/orders` | 提交采购 | write |
| GET | `/orders/{order_id}` | 查询订单 | read |
| GET | `/orders` | 查询当前授权范围内订单 | read |
| GET | `/fulfillments/{fulfillment_id}` | 查询履约 | read |
| GET | `/resources` | 查询已交付资源 | read |
| GET | `/resources/{resource_id}` | 查询资源详情 | read |
| GET | `/entitlements` | 查询订阅、授权和配额权益 | read |
| GET | `/entitlements/{entitlement_id}` | 查询权益详情 | read |
| POST | `/resources/{resource_id}/actions` | 执行资源能力声明的操作 | 按操作定义 |

所有端点均为通用端点。`/resources/{id}/actions` 的请求必须引用服务端已知 Capability Operation ID；不得传入任意 URL、HTTP method 或供应商 API 路径。第一版可先实现只读资源查询，操作端点在对应操作契约和确认机制完成后开放。

第一版不提供通用 CRUD、供应商透传代理、任意 workflow 执行端点、用户注册、账单系统、Webhook 或异步任务队列。

## 4. 通用响应封装

成功响应使用统一封装：

```json
{
  "data": {},
  "warnings": [],
  "request_id": "req_01J..."
}
```

集合响应的 `data` 结构：

```json
{
  "items": [],
  "next_cursor": null
}
```

分页参数：`limit`（默认 50，最大 100）和 `cursor`。排序顺序必须稳定；无下一页时 `next_cursor: null`。不提供 offset 分页，避免数据变化造成重复/漏项。

## 5. 商品与 Offer 查询

`GET /products` 支持有限且可索引的通用过滤参数：

- `q`：名称/描述关键词。
- `category`：分类 ID。
- `capability`：能力 ID，可重复。
- `provider_id`：供应商过滤。
- `status`：商品状态。
- `limit`、`cursor`。

能力属性过滤第一版不提供任意 JSONPath/CEL 查询。需要属性过滤时，仅允许后续在明确的 Capability Schema 中声明可索引字段和标准操作符；未声明的过滤返回 `UNSUPPORTED_FILTER`。

`GET /offers` 支持 `product_id`、`provider_id`、`status`、`region`、`limit`、`cursor`。Offer 表示供应商实际可销售项；公共响应仅返回统一字段、标准能力属性、约束摘要和映射后的状态，不返回供应商原始响应。

## 6. 报价

请求 `POST /quotes`：

```json
{
  "offer_id": "off_...",
  "quantity": { "value": "1", "unit": "instance" },
  "parameters": {
    "region": "example-region",
    "capabilities": [
      {
        "id": "compute.virtualization/v1",
        "attributes": { "cpu_cores": 4, "memory": { "value": "8", "unit": "GiB" } }
      }
    ]
  }
}
```

`parameters` 是购买该 Offer 所需的通用约束与能力属性；必须按 Offer 声明的 Capability Schema 校验。不同商品可以有不同属性，但 API 请求结构保持一致。禁止把任意供应商字段直接放入 `parameters`。

报价响应中的 `Quote` 是不可变快照，至少包含 `id`、`offer_id`、`pricing`、`quantity`、`quoted_at`，可选 `expires_at`、`components`、`constraints` 和 `provider_quote_ref`（仅允许不敏感的审计引用）。`pricing.model` 为 `one_time`、`recurring`、`usage_based` 或 `custom_quote`。未知费用不得补零；`custom_quote` 不可自动比较，需明确后续人工确认条件。

## 7. 订单预览与下单

### 7.1 预览

`POST /order-previews`：

```json
{
  "quote_id": "quo_...",
  "quantity": { "value": "1", "unit": "instance" },
  "budget": { "max_amount": "20.00", "currency": "USD" },
  "metadata": { "purpose": "development" }
}
```

服务端重新验证报价有效性、Offer 状态、数量、币种、已知费用、预算、购买限制和调用者权限。响应包含 `preview_id`、`quote_id`、`decision`（`allowed`、`requires_confirmation`、`rejected`）、费用摘要、策略检查结果、`expires_at` 和 `confirmation_required`。预览不产生供应商采购副作用，也不保证供应商库存不会变化。

### 7.2 提交订单

`POST /orders` 必须携带 `Idempotency-Key` 请求头，并提交预览引用及明确确认：

```json
{
  "preview_id": "prv_...",
  "confirmation": {
    "confirmed": true,
    "preview_digest": "sha256:..."
  }
}
```

服务端必须重新检查预览有效期、digest、权限、预算与关键报价条件。客户端不能通过请求体指定/覆盖 `effect`、预算策略、供应商、确认等级或服务端风控结果。若预览要求确认而确认缺失或摘要不匹配，拒绝下单。

提交前先在本地事务中持久化采购意图和幂等记录，再调用供应商。供应商受理不等于履约完成。订单创建响应可为 `accepted`、`processing`、`unknown` 或明确失败；不确定结果返回 `202 Accepted`，订单状态为 `unknown`，并提供订单查询地址。禁止因超时自动重复提交。

相同身份范围内，相同 `Idempotency-Key` 与相同请求摘要返回同一订单/结果；同一 Key 配不同请求摘要返回 `409 IDEMPOTENCY_KEY_REUSED`。幂等记录保留期必须在部署配置中明确，不能短于本地订单核对窗口。

## 8. 订单与履约状态

Order 状态第一版：`pending_submission`、`submitted`、`processing`、`partially_fulfilled`、`fulfilled`、`failed`、`cancelled`、`unknown`。

Fulfillment 状态第一版：`pending`、`processing`、`partially_fulfilled`、`fulfilled`、`failed`、`unknown`。

- Order 表示交易/采购意图；Fulfillment 表示供应商交付过程。
- `fulfilled` 仅在交付结果经过校验后设置。
- 多个订单行或多个交付物允许部分成功；不得把部分成功压成整体成功。
- `unknown` 表示不能确认供应商是否已受理或操作是否生效，不等于失败。
- 第一版不承诺所有供应商都支持取消、退款或生命周期操作；不支持时返回 `UNSUPPORTED_OPERATION`。

## 9. 资源与权益

`Resource` 用于可查询/管理的已交付对象；`Entitlement` 用于订阅、许可、配额、访问权等交付结果。不是每个订单都会产生 Resource，也不是每个数字服务都必须被伪装成服务器实例。

资源属性按其 Capability Schema 输出。生命周期操作必须由能力声明且经过服务端权限、确认和幂等策略检查。第一版不允许调用方提供供应商资源 ID 直接调用供应商 API。

## 10. 认证与授权

第一版采用服务端 API Key，不实现用户密码、OAuth 授权服务器或完整组织 IAM。

- 认证头：`Authorization: Bearer <api_key>`。
- API Key 仅在创建时显示一次；持久化只保存带服务端 pepper 的安全哈希，不保存明文。
- Key 绑定 `principal_id`、`tenant_id`、状态、创建/过期时间和 scopes。
- 最小 scopes：`catalog:read`、`quote:read`、`order:preview`、`order:create`、`order:read`、`resource:read`、`resource:action`、`admin:keys`。
- 每个请求按 tenant 隔离数据；客户端不能通过 query/body 指定 tenant_id。
- 缺失/无效凭证返回 `401`；已认证但 scope 不足返回 `403`。
- 本地单用户 CLI 不需要 API Key；CLI 和 HTTP 共用应用服务，但身份上下文由各入口分别构造。
- HTTP 服务默认只绑定 loopback。绑定非 loopback 地址必须显式配置，并要求 TLS（或部署在可信 TLS 终止代理后，且明确代理信任边界）。不得信任任意 `X-Forwarded-*` 头。
- 管理 Key 的创建/撤销只通过本地受控管理命令完成；第一版不开放公共 Key 管理 HTTP 端点。

## 11. 错误格式与状态码

错误响应：

```json
{
  "error": {
    "code": "QUOTE_EXPIRED",
    "message": "The quote has expired.",
    "retryable": false,
    "details": {}
  },
  "request_id": "req_01J..."
}
```

`message` 为安全、可展示的说明；不得包含 Secret、内部路径或未经脱敏的供应商响应。`details` 只包含契约允许公开的字段。稳定错误码：

- `INVALID_ARGUMENT`：请求结构或字段无效。
- `UNAUTHENTICATED`、`PERMISSION_DENIED`。
- `NOT_FOUND`。
- `CONFLICT`、`IDEMPOTENCY_KEY_REUSED`。
- `UNSUPPORTED_OPERATION`、`UNSUPPORTED_FILTER`。
- `OFFER_UNAVAILABLE`、`QUOTE_EXPIRED`、`QUOTE_MISMATCH`。
- `BUDGET_EXCEEDED`、`CONFIRMATION_REQUIRED`、`POLICY_REJECTED`。
- `PROVIDER_ERROR`：供应商明确返回可判定失败。
- `RESULT_UNKNOWN`：写请求可能已生效但结果无法确认；必须包含可查询的本地订单引用（若已创建）。
- `RATE_LIMITED`、`INTERNAL_ERROR`。

HTTP 映射：400 参数错误；401 未认证；403 权限不足；404 不存在；409 冲突/幂等冲突；422 业务策略拒绝或不支持；429 限流；500 内部错误；502 明确上游错误；202 写请求结果未知或供应商异步受理。`RESULT_UNKNOWN` 不得映射为普通可重试失败。

## 12. 限流、超时与运行保护

第一版按 API Key/principal 做简单有界限流；请求体大小、并发、供应商请求超时、响应体大小和分页上限均由服务端配置控制。客户端超时不取消已经可能发出的供应商写操作；服务端必须持久化 unknown 并允许后续查询核对。

不提供通用批量采购接口。需要多个订单时由调用方逐笔提交，各自使用独立 Idempotency-Key，降低部分成功和重复扣费歧义。

## 13. 第一版实现范围与验收

必须实现：
1. 版本化 HTTP Server、统一 JSON 编解码、request_id 和错误映射。
2. API Key 认证、scope 授权和 tenant 数据隔离的最小实现。
3. 分类/能力/供应商/商品/Offer 只读查询。
4. 报价创建与查询（先接 fake provider）。
5. 订单预览、预算与确认检查。
6. 幂等订单提交、订单查询和 unknown 持久化/核对接口。
7. SQLite 持久化和迁移。
8. 至少三种不同 Capability 的虚构商品，通过同一 `/quotes`、`/order-previews`、`/orders` 完成契约测试。

可以后续实现：资源操作、Entitlement 管理、Webhook、批量订单、OAuth、外部 IAM、自动汇率、复杂过滤和后台任务调度。

验收标准：同一组端点、同一组应用服务、同一订单状态机和同一个 Provider HTTP Runtime 能处理不同品类；新增一个普通供应商不需要新增 Go 品类分支。

## 14. 与其他契约的关系

- 领域对象和状态不变量以 [DOMAIN_MODEL.md](DOMAIN_MODEL.md) 为准。
- Capability 属性结构以 [CAPABILITY_SYSTEM.md](CAPABILITY_SYSTEM.md) 为准。
- 价格模型以 [PRICING_MODEL.md](PRICING_MODEL.md) 为准。
- 供应商工作流和 HTTP 安全边界以 [PROVIDER_FORMAT.md](PROVIDER_FORMAT.md)、[WORKFLOW_DSL.md](WORKFLOW_DSL.md)、[SECURITY.md](SECURITY.md) 为准。
- 协议无关业务工具契约见 [TOOL_CONTRACT.md](TOOL_CONTRACT.md)；工具处理器与 HTTP Handler 复用 Application Service，不互相依赖。
