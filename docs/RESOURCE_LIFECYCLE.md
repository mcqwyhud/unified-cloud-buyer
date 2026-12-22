# 资源生命周期与续费

> 状态：统一续费领域契约、Application Service、Provider Port 和 HTTP Adapter 已实现；真实供应商续费尚未验证。

## 1. 购买与续费分离

- `purchase` 创建新的资源/权益。
- `resource.renew` 延长已有 Resource / Entitlement 的有效期。
- 续费必须引用 provider_id + resource_id，不能仅用 product_id。
- 所有品类共用同一生命周期服务，不按 VPS、住宅 IP、域名等拆分实现。

## 2. 续费请求

```json
{
  "provider_id": "provider_a",
  "resource_id": "provider-resource-123",
  "period": {"unit": "month", "count": 1},
  "idempotency_key": "renew-resource-123-2027-01"
}
```

period.unit 当前支持 day/month/year，count 为 1–120。实际供应商支持的周期必须由其配置/接口契约进一步限制。

## 3. 执行与安全

1. 按 provider_id 找到支持 ResourceLifecycleProvider 的供应商。
2. 通过供应商查询资源。
3. 核对返回资源 ID、Provider ID、状态及 renewable 标记。
4. 以独立幂等键原子占用记录。
5. 写入 submitting 后调用供应商续费。
6. 保存 accepted/provisioning/fulfilled/rejected/result_unknown 状态和结果。

如果资源查询失败或资源不可续费，不会发起写请求。供应商拒绝会保存 rejected；写请求结果不确定会保存 result_unknown，不能自动重试。

## 4. 自动续费

统一云商不是常驻服务，不内置 cron/worker：

- 供应商支持时，可通过供应商 API 启用其托管自动续费。
- 平台侧自动续费由外部调度器在到期前调用 `resource.renew`。
- 每个续费周期生成稳定幂等键；调度器重试必须复用原 key。

## 5. 供应商配置

provider.yaml operation 约定：
- `resource_get`：读取资源，read。
- `renew`：提交续费，write。
- 供应商响应通过 response_mapping 转成统一 Resource / Renewal JSON。

当前没有完整的异步续费状态轮询 DSL；供应商先返回 accepted/provisioning 时，结果会保留该状态，但需后续查询工具完成核实。
