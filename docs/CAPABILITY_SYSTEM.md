# 分类与能力配置

能力配置用于校验采购需求和供应商 Offer 的标准属性。当前只实现轻量 YAML Schema，不是完整 JSON Schema 系统。

## 当前格式

能力文件统一放在 config/capabilities/，例如：

```yaml
schema_version: "1"
id: compute.virtualization
version: "1.0.0"
properties:
  vcpu:
    type: integer
    unit: count
  memory_mib:
    type: integer
    unit: MiB
  architecture:
    type: string
    enum: [x86_64, arm64]
  region:
    type: string
required: [vcpu, memory_mib, architecture, region]
```

当前支持的属性类型：string、integer、number、boolean、array、object。属性可声明 unit、enum；required 声明必填属性。

## 使用规则

- Capability ID 表示稳定的属性语义，例如 compute.virtualization。
- Capability Schema 是可选的通用属性约束，不绑定供应商或静态商品目录。
- Purchase Request 可选传入 capability_id 和 capability_version；调用时对 requirements 和供应商实时返回的 Offer attributes 执行相同校验。
- 未指定 Capability 时不执行 Schema 校验；指定后必须存在对应 Schema。缺少必填属性、类型不匹配或枚举值非法时，校验失败。
- 不根据分类名称推断属性，不用 0、false 或空数组代表未知值。
- 单位只作为声明信息；当前不执行单位换算或跨供应商价格/规格比较。

## 当前不支持

完整 JSON Schema、复杂组合约束、单位换算、跨字段规则、Capability 依赖图和自动比较规则均未实现。真实需求出现前不扩展成复杂的分类/能力平台。
