# 业务工具接口契约

Go SDK、CLI 和外部协议适配器共用同一 Application Service。Tool Handler 使用 JSON 输入，不依赖 MCP SDK。

## 工具列表

| Tool ID | 类型 | 输入 | 说明 |
|---|---|---|---|
| `purchase` | 写 | Purchase Request | 发现、筛选并提交采购 |
| `purchase.get` | 读 | `idempotency_key` | 查询采购状态 |
| `resource.get` | 读 | `provider_id`, `resource_id` | 查询资源 |
| `resource.renew` | 写 | Renewal Request | 续费单个已有资源 |
| `resource.renew.batch` | 写 | BatchRenewalRequest | 对已校验的多个资源执行幂等批量续费 |
| `resource.renew.get` | 读 | `idempotency_key` | 查询单资源续费状态 |
| `resource.release` | 破坏性写 | Release Request | 释放/删除已有资源 |
| `resource.release.get` | 读 | `idempotency_key` | 查询释放状态 |
| `provider.call` | 读 | `provider_id`, `operation`, `input` | 调用供应商配置的任意只读工作流 |
| `provider.schema` | 读 | `provider_id`, `operation` | 查询指定工作流声明的输入 Schema，不访问供应商 API |
| `provider.execute` | 写 | `provider_id`, `operation`, `input`, `idempotency_key` | 调用供应商配置的通用写工作流（受专用操作限制） |

## 通用只读工作流

`provider.call` 用于执行供应商目录中任意名称的只读工作流，不需要为 `list`、`balance`、`status` 等操作增加 Go 工具分支。工作流必须在对应供应商的 `workflows/<operation>.yaml` 中声明，且 `effect` 必须为 `read`。`discover` 是只读目录发现工作流，可通过 `provider.call` 执行，以支持调用方手动刷新商品/套餐目录；该入口只执行只读 HTTP 工作流，不会创建采购订单。采购流程内部仍由专用 `purchase` 业务工具执行发现、筛选和提交。`resource_get` 保留专用业务工具，不能通过通用入口绕过资源身份及生命周期校验。批量续费同样是专用资源生命周期操作，不能通过 `provider.execute` 直接调用 `renew_batch` 工作流。

```json
{
  "provider_id": "vultr",
  "operation": "list",
  "input": {}
}
```

工作流中的请求映射和模板从 `input.*` 读取调用参数。响应按 YAML 中的映射规则返回；集合输出名称由 `response_collection_name` 决定，未设置时默认 `offers`。CLI 示例：`ust tool provider.call request.json`。

`provider.schema` 读取工作流 YAML 中的 `input_schema`，返回统一的 `schema_version`、`schema_available` 和 `input_schema`。它不执行工作流，也不访问供应商 API。调用方可以通过 `ust tool provider.schema request.json` 获取参数定义，再使用原有 `provider.call` 提交参数。`input_schema` 缺省时返回 `schema_available: false`，保持旧供应商配置兼容。UST 在 `provider.call` 发起 HTTP 请求前校验已声明的 Schema。

通用只读入口仅执行 `effect: read` 工作流。通用写入口 `provider.execute` 仅执行 `effect: write` 工作流，并使用独立持久化幂等记录；它必须拒绝 `effect: read`、`effect: destructive`，以及 `purchase`、`renew`、`renew_batch`、`release`、`resource_get` 等专用业务操作。采购、续费、批量续费、资源查询和释放继续使用专用工具，以保留资源校验、幂等记录和结果未知保护。供应商配置声明的 effect 必须由运行时读取并验证，不能由调用方输入覆盖。

## 批量续费请求

```json
{
  "provider_id": "onesproxy-static",
  "resource_ids": ["ST-RESOURCE-1", "ST-RESOURCE-2"],
  "period": { "unit": "day", "count": 30 },
  "idempotency_key": "renew-static-order-123"
}
```

批量续费最多接受 20 个不重复资源 ID。Service 会先逐个读取资源并确认 Provider 身份及 renewable 标记，再调用供应商已配置的批量续费工作流。写操作使用独立的持久化幂等记录；同一 key 和请求重放只返回原结果。部分成功会原样返回逐资源结果，由业务层进入人工对账，不会自动再次扣款。

`renew_batch` 只允许通过 `resource.renew.batch` 专用入口调用；通用 `provider.execute` 不允许执行它。

## 释放请求

```json
{
  "provider_id": "vultr",
  "resource_id": "vultr-instance-id",
  "idempotency_key": "release-vultr-instance-id"
}
```

释放操作不可逆。调用方必须明确发起，并提供精确资源 ID。Service 在写请求前查询资源、校验返回身份和活动状态；不把 stop/halt 当作 release。成功的 HTTP 204 是有效确认，不要求响应 JSON。

## 幂等和未知结果

- 所有写操作使用 SQLite 持久化幂等记录。
- 同一 key 对应不同请求内容会冲突。
- 写请求前先保存 `submitting`。
- 明确拒绝保存为 `rejected`；网络中断、超时或响应无法确认保存为 `result_unknown`。
- `result_unknown` 不会自动重放；调用方应先查询供应商侧状态再决定后续操作。
- 释放使用独立的 `release:` 幂等键命名空间，和采购/续费互不冲突。

## CLI 调用

```sh
ust purchase request.json
ust renew renewal.json
ust tool resource.get resource.json
ust tool resource.renew.batch renew-batch.json
ust tool resource.release release.json
ust tool resource.release.get release-status.json
ust tool provider.call provider-list.json
ust tool provider.schema provider-schema.json
```

请求文件也可使用标准输入 `-`。CLI 不启动 HTTP 服务或后台任务。
