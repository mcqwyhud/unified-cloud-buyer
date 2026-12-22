# 业务工具接口契约

Go SDK、CLI 和外部协议适配器共用同一 Application Service。Tool Handler 使用 JSON 输入，不依赖 MCP SDK。

## 工具列表

| Tool ID | 类型 | 输入 | 说明 |
|---|---|---|---|
| `purchase` | 写 | Purchase Request | 发现、筛选并提交采购 |
| `purchase.get` | 读 | `idempotency_key` | 查询采购状态 |
| `resource.get` | 读 | `provider_id`, `resource_id` | 查询资源 |
| `resource.renew` | 写 | Renewal Request | 续费已有资源 |
| `resource.renew.get` | 读 | `idempotency_key` | 查询续费状态 |
| `resource.release` | 破坏性写 | Release Request | 释放/删除已有资源 |
| `resource.release.get` | 读 | `idempotency_key` | 查询释放状态 |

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
buyer purchase request.json
buyer renew renewal.json
buyer tool resource.get resource.json
buyer tool resource.release release.json
buyer tool resource.release.get release-status.json
```

请求文件也可使用标准输入 `-`。CLI 不启动 HTTP 服务或后台任务。
