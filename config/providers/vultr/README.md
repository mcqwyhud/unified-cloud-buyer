# Vultr Provider

凭证保存在仓库根目录的 config/credentials.yaml，不写入 provider.yaml，也不提交真实密钥：

```yaml
schema_version: "1"
providers:
  vultr:
    main:
      token: "your-vultr-api-key"
```

config/credentials.yaml 已加入 .gitignore。程序不从环境变量读取 API 凭证。

## 配置文件

- provider.yaml：Vultr API 地址、主机白名单和认证。
- workflows/discover.yaml：读取 VPS 套餐；offer.product_id 和 attributes.plan 都映射为 Vultr plan ID，供调用方精确筛选套餐；同时映射月价 USD，供 max_price 和 lowest_price 使用。
- workflows/os_list.yaml：读取操作系统列表，供调用方按 osName 解析 os_id。
- workflows/list.yaml：列出实例资源。
- workflows/purchase.yaml + workflows/templates/purchase.json：创建 VPS；SSH Key 参数映射到 Vultr API 的 sshkey_id 字段。
- workflows/resource_get.yaml：读取实例详情。
- workflows/release.yaml：通过 DELETE 删除指定实例，成功状态为 HTTP 204。

Vultr 套餐 API 返回 monthly_cost 数值；UST 将其无损转换为十进制字符串后参与价格比较。价格周期为 month，币种为 USD。套餐目录没有保证实时结算报价，最终费用仍以供应商账户和下单结果为准。

没有 renew.yaml，因此当前配置明确表示 Vultr 不支持本工具中的续费操作。

## 采购请求

```json
{
  "category": "compute.virtual-machine",
  "requirements": {"region": "lax", "plan": "vc2-1c-1gb"},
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

user_data 由调用方自行 Base64 编码。os_id、snapshot_id、enable_ipv6、ssh_key_ids、user_data、label、tag 均为可选参数；未提供时不会发送对应字段。os_id 与 snapshot_id 等镜像来源参数应按 Vultr API 规则择一使用。套餐发现和创建尚未经过真实账户端到端验证。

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
ust tool resource.release release.json
```

释放会永久删除实例及其数据，操作不可逆。必须确认 resource_id 精确无误，并确保实例已备份；不要对生产实例试运行。统一云商先查询实例并核对身份/状态，再发出 DELETE。若请求结果未知，不会自动重试，应先到 Vultr 控制台或查询 API 核实实例是否仍存在。

Vultr 自动按账户计费；本配置没有实现独立续费 API。Stop 不是 Release，也不代表停止计费。
