# 供应商定义格式（提案）

> 本文描述计划采用的格式，并非正式 Schema。所有配置示例仅供设计说明，不可用于真实采购。

## 1. 目录结构

```text
providers/<provider-id>/
  provider.yaml
  products.yaml
  workflows/
    catalog-search.yaml
    quote.yaml
    availability.yaml
    order-create.yaml
    order-query.yaml
    fulfillment-query.yaml
    resource-query.yaml
```

供应商身份、可销售商品映射、能力映射和工作流执行定义彼此分离。

## 2. provider.yaml

描述供应商元信息、API 基础设置、认证引用和能力支持。不得写入真实凭证。

## 3. products.yaml

商品配置不限定 VPS/IP。它应描述供应商 Offer 与统一 Product/Capability 的映射：
- provider_product_id / provider_variant_id：供应商原始标识。
- product_ref：统一商品 ID 或待审核的统一目录映射。
- category：受控分类 ID。
- capabilities：能力 ID、版本和属性映射。
- pricing hints：只有文档明确时才声明计价模型。
- constraints：地区、数量、购买周期和资格限制。

类型属性必须通过对应 Capability Schema 校验。不得把未知字段直接并入核心模型，也不得根据商品名称推断 CPU、IP 类型或计费方式。

## 4. Capability 映射

每个能力映射必须明确：
- capability_id 和 capability_version。
- 供应商源字段到标准属性的映射。
- 单位转换（如存在）和转换边界。
- 缺失字段语义（unknown / not_applicable / absent）。
- 无法映射的供应商扩展字段及命名空间。

映射不允许任意代码；表达式只能使用受限 CEL 能力。能力 Schema 由项目维护并版本化，供应商不能静默修改标准能力含义。

## 5. 报价与计费映射

固定价格可在商品配置中声明最小 pricing 结构；动态价格和复杂计价必须由 quote workflow 调用供应商接口并输出统一 Quote。不要在 YAML 中实现阶梯价公式或通用定价 DSL。字段与处理规则见 [PRICING_MODEL.md](PRICING_MODEL.md)。

## 6. 工作流文件

工作流负责 API 调用、响应提取和受限转换。商品目录、能力 Schema 和业务采购规则不应塞入工作流。步骤和控制流以 [WORKFLOW_DSL.md](WORKFLOW_DSL.md) 及 [WORKFLOW_CONTRACT.md](WORKFLOW_CONTRACT.md) 为准。

## 7. 安全约束

- HTTP 请求使用相对路径并校验最终目标。
- Secret 通过 profile 注入，工作流不能读取 Secret 原文。
- 分页有硬上限，只读请求可分页。
- write/destructive 请求不自动重放；结果不确定进入 unknown。
- 禁止任意 Shell、JavaScript、Go 或动态二进制执行。
- 供应商原始响应必须筛选、校验和脱敏后才能进入领域对象。

## 8. Schema 与兼容

Provider、Product mapping、Workflow、Capability mapping 均应有 schema_version。加载时执行结构和语义校验。能力 Schema 的版本与供应商配置版本分开管理。正式 Schema 发布前，所有示例均属提案。

供应商映射必须引用明确的 capability_id、schema_version 和 mapping_version；单位转换、缺失值语义和扩展命名空间遵循 [CAPABILITY_SYSTEM.md](CAPABILITY_SYSTEM.md)。供应商配置不得自行定义或覆盖标准能力语义。

## 9. 参考文档

- [通用领域模型](DOMAIN_MODEL.md)
- [分类与能力体系](CAPABILITY_SYSTEM.md)
- [统一计费模型](PRICING_MODEL.md)
- [工作流 DSL](WORKFLOW_DSL.md)
- [工作流字段契约](WORKFLOW_CONTRACT.md)
- [认证、分页与异步订单](AUTH_PAGINATION_ORDERS.md)
- [安全设计](SECURITY.md)
