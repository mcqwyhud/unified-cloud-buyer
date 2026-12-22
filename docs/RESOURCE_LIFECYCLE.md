# 资源生命周期

## 统一操作

- `purchase`：创建新资源。
- `resource.get`：查询已有资源。
- `resource.renew`：延长已有资源的有效期。
- `resource.release`：终止/释放已有资源。

以上操作共用同一 Provider 和 Application Service，不按 VPS、住宅 IP、域名等品类拆分实现。

## 续费

请求包含 `provider_id`、`resource_id`、`period` 和 `idempotency_key`。Service 先读取资源并核实身份、活动状态和 `renewable` 标记，再执行写操作。周期单位支持 day/month/year，数量 1–120；供应商实际支持范围仍由供应商 API 决定。

## 释放

请求只接受精确的 `provider_id`、`resource_id` 和 `idempotency_key`。Service 在执行破坏性 API 前读取资源，核实 ID、Provider ID 和活动状态。资源已删除、终止、释放或取消时拒绝再次释放；无法读取状态时不执行删除。

释放不可逆。供应商 API 可能使用 DELETE、取消订阅或释放 IP 等不同语义，由 YAML 的 `release` operation 映射。不能把 stop/halt 当作释放，也不能因为调用超时就盲目重试。

HTTP 204 No Content 视为成功确认。未知结果进入 `result_unknown` 并保持不可自动重放。

## 自动续费与运行模型

统一云商不运行 cron 或 worker。供应商托管自动续费由供应商 API 管理；平台侧自动续费由外部调度器按期调用 `resource.renew`，并复用稳定幂等键。

## 当前供应商

Vultr 已配置实例查询与实例删除；Vultr 自动按账户计费，不存在本工具实现的独立续费接口。\n\n阿里云 ECS 已配置规格发现、按量付费购买、实例查询和释放：\n- `RunInstances` 是异步创建接口，返回实例 ID 仅表示请求受理，不能当作实例已运行。\n- 当前没有 stop workflow，因此释放操作只适用于已停止的实例；运行中实例需先在阿里云控制台或其他受控方式停止。\n- `DeleteInstance` 不会自动释放 EIP；手动快照仍可能产生费用，云盘是否随实例释放取决于磁盘的 `DeleteWithInstance` 设置。\n- 当前购买模板固定使用 `PostPaid`（按量付费），不配置订阅续费；续费 API 未接入。\n- 真实账户端到端验证仍需在受控账户中执行。
