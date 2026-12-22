# 资源生命周期与续费设计

> 状态：设计基线，尚未实现续费业务接口和供应商工作流。

## 1. 设计原则

首次购买与已有资源续费是两个不同的业务意图：

- `purchase`：根据商品需求匹配 Offer，创建新的资源/权益。
- `renew`：针对已存在的 Resource / Entitlement 延长有效期或续订服务。

续费不是重新购买商品，也不能仅凭 Product ID 执行。必须定位已有资源实例，并将资源 ID 与 Provider ID 绑定。

所有品类共用同一套生命周期工具契约；类别差异由资源属性、Capability Schema 和供应商 YAML 工作流表达，不为 VPS、住宅 IP、域名等增加专用续费工具。

## 2. 续费请求

建议统一契约：

```json
{
  "provider_id": "provider_a",
  "resource_id": "provider-resource-123",
  "period": {
    "unit": "month",
    "count": 1
  },
  "constraints": {
    "max_price": {
      "amount": "15",
      "currency": "USD",
      "period": "renewal"
    }
  },
  "idempotency_key": "renew-resource-123-2027-01"
}
```

字段约束：

- `provider_id` 与 `resource_id` 必填，资源标识在供应商范围内唯一。
- `period` 表示本次续订时长，不代表统一价格模型；具体单位和值由资源能力及供应商支持范围校验。
- `max_price` 可选。供应商无法提供可核验的续费价格时，不得将未知价格视为零，也不得通过价格上限。
- `idempotency_key` 必须稳定标识“这一个资源的这一次续费意图”。重试必须复用同一 key；不同续费周期应使用不同 key。
- 续费前应读取资源状态、到期时间和供应商续费规则；已取消、已删除、不可续费资源应拒绝。
- 供应商返回的续费成功不一定代表资源已延长，必须区分请求受理与有效期实际更新。

## 3. 续费结果

统一返回：

- resource_id、provider_id。
- renewal_id / provider_order_id（供应商提供时）。
- status：submitting、accepted、provisioning、fulfilled、rejected、result_unknown。
- previous_expiration_at、expiration_at（只有供应商提供可信值时返回）。
- renewed_period、warnings。

只有确认供应商已更新资源有效期，才将续费标记为 fulfilled。异步供应商先返回 accepted/provisioning，后续通过查询工作流核实。

## 4. 幂等与并发

- 每次续费是独立写操作，必须经过持久化幂等保护。
- 同一资源同一续费意图并发调用，只允许一个请求进入供应商写操作。
- 同一幂等键不同请求指纹必须冲突。
- 写请求超时、连接中断或响应不确定时标记 result_unknown，先查询续费订单/资源有效期；禁止生成新 key 盲目再次续费。
- 同一资源不同续费周期允许多次续费，但必须明确每次意图及对应幂等键。不得仅用 resource_id 作为永久幂等键，否则资源未来的合法续费会被错误拦截。

## 5. 自动续费与执行模型

统一云商是按需执行工具，不是常驻进程，因此不内置定时守护进程。

支持两种方式：

1. **供应商托管自动续费**：若供应商 API 支持，可通过生命周期操作启用/停用其自动续费。
2. **外部调度触发续费**：外部调度器在到期前调用统一云商的 `renew` 工具。调度器负责时间触发，统一云商负责核实资源、幂等保护和执行续费。

不在统一云商内部维护常驻 cron/worker。将来可由 Sui MCP 或其他自动化平台安排调用；调用方必须为每个资源续费周期生成稳定幂等键。

## 6. 与供应商配置的关系

供应商 YAML 声明其支持的资源操作及映射，例如：

- renew：续费/延长有效期。
- renew_status：查询续费任务状态。
- resource_get：查询资源当前状态和到期时间。
- auto_renew_enable / auto_renew_disable：供应商支持时配置其自动续费。

这些 operation 仍使用统一 Provider HTTP Runtime。供应商差异只体现在路径、参数映射、响应映射和工作流，不改变公共业务工具契约。

## 7. 当前实现状态

当前代码已具备 Resource 基础类型、通用 Provider HTTP operation 配置机制和持久化幂等基础；尚未实现资源查询/续费 Provider 接口、续费应用服务、续费状态表、供应商续费工作流及外部调度集成。设计支持续费不等于当前版本已经可以真实续费。
