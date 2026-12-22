# Vultr Provider

此目录提供 Vultr VPS 的声明式供应商配置。凭证通过环境变量注入，不写入 YAML：

```sh
export VULTR_API_KEY="your-vultr-api-key"
```

## 当前支持

- 从 `GET /v2/plans` 读取 VPS 套餐。
- 根据套餐的 vCPU、内存和可用地区匹配采购需求。
- 通过 `POST /v2/instances` 创建一台 VPS。
- 采购响应中的 Vultr instance ID 同时作为统一订单 ID 和 provider_order_id 返回。

## 采购请求

`category` 固定为 `compute.virtual-machine`，`quantity` 必须为 1。

```json
{
  "category": "compute.virtual-machine",
  "requirements": {
    "region": "lax",
    "vcpu": 1,
    "memory_mib": 2048
  },
  "parameters": {
    "os_id": 1743,
    "enable_ipv6": false,
    "ssh_key_ids": [],
    "user_data": "IyEvYmluL2Jhc2gK",
    "label": "sui-node-01",
    "tag": "sui-managed"
  },
  "quantity": 1,
  "idempotency_key": "sui-vultr-node-01"
}
```

说明：

- `region` 使用 Vultr 地区代码，例如 `lax`、`nrt`、`sgp`。
- `vcpu` 与 `memory_mib` 用于精确匹配套餐规格。
- `os_id` 必须是 Vultr OS ID，类型为数字。
- `user_data` 必须由调用方先进行 Base64 编码；统一云商不执行脚本、不做 Shell 模板替换。
- `ssh_key_ids` 必须是 Vultr SSH Key ID 数组。
- `label` 和 `tag` 是可选业务标识，但当前 YAML 映射要求传入；没有值时传空字符串。
- 所有 `parameters` 字段都需要传入，未使用的 `user_data`、SSH Key 等字段传空值。
- 当前一次请求最多创建一台 VPS；超过数量上限的请求会在发现阶段被拒绝。
- 套餐价格不参与选择；当前不做报价、预算或货币换算。

## 重要边界

- 套餐列表接口采用 Vultr API 默认分页；当前 DSL 尚未实现游标分页。
- 套餐的 `locations` 列表用于地区匹配。若 API 未提供该套餐的地区列表，则不会把它视为匹配项。
- 套餐出现在列表中不代表创建时一定有库存；最终仍以创建 API 响应为准。
- 当前仅配置发现和创建。实例详情查询、销毁以及续费尚未配置。
- Vultr VPS 按其账户计费规则自动持续计费；本配置没有虚构一个不存在的“续费下单”接口。
- 首次真实采购前，建议使用低成本套餐和可控账户做一次人工监督下的端到端验证。
