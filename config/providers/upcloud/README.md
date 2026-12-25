# UpCloud Provider

官方 API 文档：

- [UpCloud API - Server](https://developers.upcloud.com/api/1.3/server)
- [UpCloud API - Plan](https://developers.upcloud.com/api/1.3/plan)
- [UpCloud API Token 认证指南](https://upcloud.com/docs/guides/getting-started-upcloud-api/)

## 认证

在 UpCloud 控制台创建 API Token，并写入 config/credentials.yaml：

```yaml
schema_version: "1"
providers:
  upcloud:
    main:
      token: "ucat_..."
```

使用 Bearer Token。真实 Token 只保存在本地 credentials.yaml，该文件已被 Git 忽略；程序不从环境变量读取 API 凭据。

## 当前配置的操作

- `discover`：`GET /1.3/plan`，读取套餐目录并映射 vCPU、内存和磁盘信息。
- `purchase`：`POST /1.3/server`，使用独立 JSON 模板构造服务器和系统盘。
- `resource_get`：`GET /1.3/server/{uuid}`，按 UUID 查询服务器。
- `release`：`DELETE /1.3/server/{uuid}`，成功状态为 HTTP 204。
- 没有 `renew.yaml`：当前不声明独立续费能力。

## 采购输入示例

```json
{
  "category": "compute.virtual-machine",
  "requirements": {
    "vcpu": 1,
    "memory_mib": 1024
  },
  "parameters": {
    "zone": "fi-hel1",
    "title": "buyer-managed-node",
    "login_username": "upclouduser",
    "ssh_keys": ["ssh-ed25519 AAAA..."],
    "template_storage_uuid": "01000000-0000-4000-8000-000020080100",
    "storage_size": 25,
    "storage_tier": "maxiops",
    "storage_title": "buyer-managed-node-disk"
  },
  "quantity": 1,
  "idempotency_key": "upcloud-create-001"
}
```

说明：

- `requirements.vcpu` 和 `requirements.memory_mib` 用于从官方套餐目录筛选套餐。
- UpCloud 官方文档说明所有套餐均可用于所有 zone，但价格可能因 zone 而异；zone 由调用方通过 `parameters.zone` 指定。
- `template_storage_uuid` 必须是账户可访问、可用于克隆的存储模板 UUID。
- `storage_size` 使用 API 所需的数值类型；模板会保留数字类型。
- `ssh_keys` 是 SSH 公钥字符串数组。
- `metadata: yes` 按官方创建示例启用 metadata 服务；本配置没有虚构 user_data 字段。
- UpCloud 官方提供 `GET /1.3/price`，可通过重复的 `zone` 查询参数筛选地区；返回 `prices.currency` 和按 zone 分组的资源价格。套餐固定价格以 `server_plan_<套餐名称>` 形式出现在对应 zone 的价格对象中，价格单位按官方计价规则为小时。价格币种来自调用账户，而不是固定 USD。详见 [UpCloud Pricing API](https://developers.upcloud.com/api/1.3/price) 与 [官方计价说明](https://developers.upcloud.com/1.3/4-pricing/)。
- 当前 UST 的 `discover` 仍只请求 `/1.3/plan`，尚未请求 `/1.3/price`，也没有按 `parameters.zone` 将 `server_plan_<套餐名称>` 与套餐 Offer 合并。因此当前 Offer 不包含 `price`：`best_match` 可以正常使用；`max_price` 会排除这些无价格 Offer；`lowest_price` 不能据此比较 UpCloud 套餐。不要把价格 API 的存在误认为当前采购选择已经使用价格。

## 释放注意事项

UpCloud 官方 API 要求服务器处于 stopped 状态才能删除。统一云商会先查询服务器；如果它仍处于 started 状态，删除请求会被 UpCloud 拒绝（HTTP 409），本配置不会擅自把 stop 当成 release。

该 DELETE API 默认不删除附属 storage；因此释放服务器不等于删除所有磁盘/备份。需要单独核对存储和备份的保留策略。当前 Runtime 不支持静态 query 参数，本配置不擅自添加 `storages=true` 或备份删除参数。

本配置来自官方 API 文档的静态映射，已通过本项目配置加载与模板结构验证；尚未使用真实 UpCloud 账户进行端到端采购/释放。
