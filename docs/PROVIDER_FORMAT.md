# 供应商定义格式（提案）

> 本文描述计划采用的格式，并非正式 Schema。所有配置示例仅供设计说明，不可用于真实采购。

## 1. 核心原则

供应商配置是**同一个 HTTP 执行引擎的声明式数据**，不是按商品类别编写的独立适配程序。

- 所有供应商共用同一套 HTTP 客户端、认证注入、安全校验、超时、响应限制和工作流解释器。
- 所有商品共用统一的 Product、ProviderOffer、Quote、Order、Fulfillment 等领域对象和采购流程。
- YAML 只描述供应商 API 差异，以及供应商 SKU 到统一商品/能力的映射。
- 一个供应商可以销售多个类别；一个类别也可以由多个供应商销售。
- 不允许出现 VPS 专用 HTTP 执行器、代理专用订单流程或存储专用采购入口。

新增供应商的目标是增加供应商目录和 YAML，不为其增加 Go 代码。只有供应商出现当前 DSL 无法安全表达、且具有普遍价值的新 API 交互语义时，才考虑扩展通用运行时。

## 2. 目录结构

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

这些工作流文件是同一组通用业务操作在该供应商 API 上的映射，不是不同品类的工作流集合。某供应商不支持的可选操作可以不配置；运行时应明确返回 UNSUPPORTED，不得伪造成功结果。

## 3. provider.yaml

描述供应商元信息、API 基础设置、允许访问的主机和认证 profile。不得写入真实凭证。

Provider 表示供应商及其 API 接入边界，不代表某个商品类别。一个 Provider 下可以包含多个不同 category/capability 的 Offer。

## 4. products.yaml

商品配置描述该供应商销售的 Offer，以及它们与统一 Product/Capability 的映射，不限定 VPS/IP/存储等具体类别。

必要概念：

- provider_product_id / provider_variant_id：供应商原始商品或变体标识。
- product_ref：统一商品 ID 或待审核的统一目录映射。
- category：受控分类 ID。
- capabilities：能力 ID、版本和属性映射。
- pricing：只有文档明确时才声明的计价信息。
- constraints：地区、数量、购买周期和资格限制。

类型属性必须通过对应 Capability Schema 校验。不得把未知字段直接并入核心模型，也不得根据商品名称推断 CPU、IP 类型、容量或计费方式。

同一个 products.yaml 可以包含多个类别的 Offer。不得按类别复制一套商品文件格式或在核心程序中加入品类分支。

## 5. Capability 映射

每个能力映射必须明确：

- capability_id 和 capability_version。
- 供应商源字段到标准属性的映射。
- 单位转换（如存在）和转换边界。
- 缺失字段语义（unknown / not_applicable / absent）。
- 无法映射的供应商扩展字段及命名空间。

映射不允许任意代码；表达式只能使用受限 CEL 能力。能力 Schema 由项目维护并版本化，供应商不能静默修改标准能力含义。

## 6. 报价与计费映射

固定价格可在商品配置中声明最小 pricing 结构；动态价格和复杂计价必须由 quote workflow 调用供应商接口并输出统一 Quote。不要在 YAML 中实现阶梯价公式或通用定价 DSL。字段与处理规则见 [PRICING_MODEL.md](PRICING_MODEL.md)。

计费模型属于 Offer/Quote 数据，不决定 HTTP API 路径或订单流程。不同计费方式仍通过同一个报价和订单业务接口表达；无法可靠计算的价格应明确标记为 custom_quote 或不可自动比较。

## 7. 工作流文件

工作流负责调用该供应商 API、提取响应和执行受限转换。商品目录、能力 Schema 和业务采购规则不应塞入工作流。

所有工作流使用同一 DSL 和步骤类型。商品类别不能自定义步骤类型，也不能绕过统一 HTTP Runtime。步骤和控制流以 [WORKFLOW_DSL.md](WORKFLOW_DSL.md) 及 [WORKFLOW_CONTRACT.md](WORKFLOW_CONTRACT.md) 为准。

## 8. 安全约束

- HTTP 请求使用相对路径并校验最终目标。
- Secret 通过 profile 注入，工作流不能读取 Secret 原文。
- 分页有硬上限，只读请求可分页。
- write/destructive 请求不自动重放；结果不确定进入 unknown。
- 禁止任意 Shell、JavaScript、Go 或动态二进制执行。
- 供应商原始响应必须筛选、校验和脱敏后才能进入领域对象。

## 9. Schema 与兼容

Provider、Product mapping、Workflow、Capability mapping 均应有 schema_version。加载时执行结构和语义校验。能力 Schema 的版本与供应商配置版本分开管理。正式 Schema 发布前，所有示例均属提案。

供应商映射必须引用明确的 capability_id、schema_version 和 mapping_version；单位转换、缺失值语义和扩展命名空间遵循 [CAPABILITY_SYSTEM.md](CAPABILITY_SYSTEM.md)。供应商配置不得自行定义或覆盖标准能力语义。

## 10. 参考文档

- [通用领域模型](DOMAIN_MODEL.md)
- [分类与能力体系](CAPABILITY_SYSTEM.md)
- [统一计费模型](PRICING_MODEL.md)
- [工作流 DSL](WORKFLOW_DSL.md)
- [工作流字段契约](WORKFLOW_CONTRACT.md)
- [认证、分页与异步订单](AUTH_PAGINATION_ORDERS.md)
- [安全设计](SECURITY.md)
