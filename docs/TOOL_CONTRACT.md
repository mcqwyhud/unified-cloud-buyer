# 业务工具接口契约

> 当前实现了 purchase、resource.renew、purchase.get、resource.renew.get、resource.get 五个协议无关工具。商品搜索、资源列表和完整对账仍在路线图中。未来 Sui MCP 只负责协议适配。

## 1. 核心写工具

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

## 2. 查询工具

- `purchase.get`：按幂等键读取采购状态和已保存结果。
- `resource.renew.get`：按续费幂等键读取续费状态和已保存结果。
- `resource.get`：按 provider_id + resource_id 查询供应商资源。

查询工具不触发写操作。`result_unknown` 只返回当前已知状态，不代表已自动核实。

## 3. CLI / Tool Handler

```sh
buyer purchase request.json
buyer renew renewal.json
buyer tool purchase.get purchase-status.json
buyer tool resource.get resource.json
```

Tool Handler 使用 JSON 输入，不依赖 MCP SDK。未来外部适配器调用相同 Handler。

## 4. 购买请求

```json
{
  "category": "compute.virtual-machine",
  "capability_id": "compute.virtualization",
  "capability_version": "1.0.0",
  "requirements": {
    "region": "us",
    "vcpu": 4,
    "memory_mib": 8192,
    "architecture": "x86_64"
  },
  "parameters": {
    "os_id": 1743,
    "enable_ipv6": false,
    "ssh_key_ids": [],
    "user_data": "",
    "label": "",
    "tag": ""
  },
  "quantity": 1,
  "idempotency_key": "stable-key-for-this-intent"
}
```

Capability ID/version 同时提供时，Tool Handler 使用 Registry 校验 Requirements。未提供时不执行 Capability Schema 校验。`parameters` 用于传递供应商采购所需、但不参与商品匹配的参数，例如 OS ID、SSH Key、启动脚本和标签；它们由 Provider YAML 映射到供应商 API，不应混入通用能力属性。

## 5. 续费请求

```json
{
  "provider_id": "provider-id",
  "resource_id": "provider-resource-id",
  "period": {"unit": "month", "count": 1},
  "idempotency_key": "resource-id-renewal-period"
}
```

period.unit 当前支持 day/month/year，count 为 1–120。真实供应商仍需按其 API 支持范围进一步校验。

## 6. 幂等和结果未知

- 购买和续费都使用 SQLite 持久化幂等仓储。
- 同一 key 不同请求指纹返回冲突。
- 续费内部 key 使用 `renew:` 命名空间，避免与 purchase 冲突。
- 外部写请求前持久化 submitting。
- 明确拒绝记录 rejected；超时、传输中断或响应不确定记录 result_unknown。
- result_unknown 不能通过换 key 自动重试；当前版本尚未提供自动核实工具。

## 7. 部署边界

同机多个进程必须共享相同 SQLite 文件；跨机器部署需中心化存储适配。统一云商本身不监听 HTTP 端口、不常驻执行定时任务。
