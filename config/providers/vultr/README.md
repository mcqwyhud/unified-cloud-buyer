# Vultr Provider

凭证通过环境变量注入，不写入 YAML：

```sh
export VULTR_API_KEY="your-vultr-api-key"
```

## 已配置操作

- `discover`：读取 VPS 套餐。
- `purchase`：创建一台 VPS。
- `resource_get`：读取实例详情。
- `release`：通过 DELETE 删除指定实例，成功状态为 HTTP 204。

## 采购请求

```json
{
  "category": "compute.virtual-machine",
  "requirements": {"region": "lax", "vcpu": 1, "memory_mib": 2048},
  "parameters": {
    "os_id": 1743,
    "snapshot_id": "optional-snapshot-id",
    "enable_ipv6": false,
    "ssh_key_ids": [],
    "user_data": "",
    "label": "buyer-managed-vm",
    "tag": "buyer-managed"
  },
  "quantity": 1,
  "idempotency_key": "vultr-vm-create-001"
}
```

`user_data` 由调用方自行 Base64 编码。`os_id`、`snapshot_id`、`enable_ipv6`、`ssh_key_ids`、`user_data`、`label`、`tag` 均为可选参数；未提供时不会发送对应字段。`os_id` 与 `snapshot_id` 等镜像来源参数应按 Vultr API 规则择一使用。套餐发现和创建尚未经过真实账户端到端验证。

## 释放请求

```json
{
  "provider_id": "vultr",
  "resource_id": "vultr-instance-id",
  "idempotency_key": "release-vultr-instance-id"
}
```

CLI 调用：

```sh
buyer tool resource.release release.json
```

释放会永久删除实例及其数据，操作不可逆。必须确认 resource_id 精确无误，并确保实例已备份；不要对生产实例试运行。统一云商先查询实例并核对身份/状态，再发出 DELETE。若请求结果未知，不会自动重试，应先到 Vultr 控制台或查询 API 核实实例是否仍存在。

Vultr 自动按账户计费；本配置没有实现独立续费 API。Stop 不是 Release，也不代表停止计费。
