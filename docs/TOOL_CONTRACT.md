# 业务工具接口契约

> 当前实现了 purchase 与 resource.renew 两个协议无关写工具；其余查询工具仍在路线图中。未来 Sui MCP 只负责协议适配。

## 1. 核心工具

### purchase

- effect：write
- 作用：根据需求和策略发现 Offer、筛选、选择并提交购买。
- 输入：Purchase Request。
- 输出：Purchase Result / Order 状态。

### resource.renew

- effect：write
- 作用：延长已有资源的有效期。
- 输入：provider_id、resource_id、period.unit/count、idempotency_key。
- 输出：Renewal Result，包含供应商续费状态、资源和有效期信息。

续费必须定位已有资源实例，不接受仅有 product_id 的请求。每个资源的每次续费周期使用独立且稳定的幂等键。

## 2. CLI / Tool Handler

```sh
buyer purchase request.json
buyer renew renewal.json
buyer tool purchase request.json
buyer tool resource.renew renewal.json
```

Tool Handler 使用 JSON 输入，不依赖 MCP SDK。未来外部适配器调用相同 Handler。

## 3. 购买请求

```json
{
  "category": "compute.virtual-machine",
  "requirements": {"region": "US", "vcpu": 4},
  "quantity": 1,
  "idempotency_key": "stable-key-for-this-intent"
}
```

## 4. 续费请求

```json
{
  "provider_id": "provider-id",
  "resource_id": "provider-resource-id",
  "period": {"unit": "month", "count": 1},
  "idempotency_key": "resource-id-renewal-period"
}
```

period.unit 当前支持 day/month/year，count 为 1–120。真实供应商仍需按其 API 支持范围进一步校验。

## 5. 幂等和结果未知

- 购买和续费都必须使用 SQLite 持久化幂等仓储。
- 同一 key 不同请求指纹返回冲突。
- 续费内部 key 使用 `renew:` 命名空间，避免与 purchase 冲突。
- 外部写请求前持久化 submitting。
- 明确拒绝记录 rejected；超时、传输中断或响应不确定记录 result_unknown。
- result_unknown 不能通过换 key 自动重试；当前版本尚未提供自动核实工具。

## 6. 部署边界

同机多个进程必须共享相同 SQLite 文件；跨机器部署需中心化存储适配。统一云商本身不监听 HTTP 端口、不常驻执行定时任务。
