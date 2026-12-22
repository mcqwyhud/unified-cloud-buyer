# 通用采购领域模型

> 状态：自动采购方向的领域基线，尚未实现。旧版 Money、Quantity、Quote 设计已由 DEC-020 取代。

## 1. 目标

统一云商以自动采购为中心。调用方表达“需要什么”，系统负责发现、选择、购买和返回交付结果。VPS、住宅 IP、GPU、存储、域名等类别共用同一采购流程。

## 2. 核心对象

- **Provider**：供应商身份、启用状态、账户/Secret 引用及支持的操作。
- **Product**：跨供应商归一化的商品定义，包含 category、capability_refs 和经过 Schema 校验的 attributes。
- **ProviderOffer**：某供应商实际可售的 SKU/套餐，关联 Provider 和 Product，包含供应商原始商品标识、可售状态及购买约束。
- **PurchaseRequest**：调用方的采购意图，包含 category、requirements、quantity、可选 constraints、selection 和 idempotency_key。
- **PurchasePolicy**：采购约束和选择策略，例如供应商白名单、排除列表、最高价格及 best_match/lowest_price。策略不得覆盖授权、幂等和 unknown 保护。
- **Order**：一次供应商购买尝试及其统一状态、幂等标识和供应商订单引用。
- **Fulfillment**：订单被供应商处理和交付的过程，允许异步、部分完成或失败。
- **Resource / Entitlement**：购买后交付的资源实例、订阅、许可、配额或访问权。

## 3. 统一关系

    Provider -> ProviderOffer -> Product
                     ^
                     |
    PurchaseRequest -> Match / Select -> Order
                                           |
                                      Fulfillment
                                           |
                                  Resource / Entitlement

Product 描述“是什么”，ProviderOffer 描述“哪个供应商以什么条件卖”，PurchaseRequest 描述“调用方要什么”。不将供应商 SKU 或原始响应直接暴露为公共领域契约。

## 4. 分类与能力

Category 用于目录组织；Capability 描述可校验的业务语义。类别属性由版本化 Capability Schema 定义，数值单位和必填规则由 Schema 决定。缺失、未知、不适用必须区分。

新增类别优先新增 Schema 和映射，不增加新的采购入口或品类专属执行器。详见 [CAPABILITY_SYSTEM.md](CAPABILITY_SYSTEM.md)。

## 5. 自动采购策略

策略分为两类：

- **硬约束**：必须满足，否则候选淘汰，例如地区、配置、供应商白名单、价格上限。
- **选择策略**：在合格候选中选择，例如 best_match 或 lowest_price。

未知值不能当作满足约束。价格是可选数据；只有调用方设置 max_price 或选择策略明确依赖价格时才要求可验证价格。不同币种、周期、数量或计价口径不可直接比较，不自动换汇或推算未知费用。

没有合格候选时返回明确结果，不擅自放宽约束。供应商创建订单失败后，不得未经核实就换供应商重试。

## 6. 订单状态与不确定结果

建议订单状态：

- submitting
- accepted
- provisioning
- fulfilled
- rejected
- result_unknown

下单前先持久化采购尝试与幂等键。相同幂等键和相同请求不得重复创建订单；相同键不同请求返回冲突。

网络超时、连接中断或响应无法解析时，若不能证明供应商未创建订单，必须标记 result_unknown。后续先通过供应商订单查询或幂等能力核实，禁止盲目重放。订单受理不代表资源已交付，Order 与 Fulfillment 状态分开。

## 7. 价格边界

不建立 Money、Quantity、Quote 核心值对象，不维护余额、账单、预算、税务、汇率或资金流水。供应商价格可作为可选策略数据或诊断信息；复杂询价由供应商 workflow 内部处理。详见 [PRICING_MODEL.md](PRICING_MODEL.md)。

## 8. Go 包建议

按实际实现需要逐步建立：

- internal/domain/catalog：Provider、Product、ProviderOffer、Category、Capability。
- internal/domain/purchase：PurchaseRequest、PurchasePolicy、候选匹配和选择策略。
- internal/domain/order：Order、幂等状态和统一订单状态。
- internal/domain/fulfillment：Fulfillment。
- internal/domain/resource：Resource、Entitlement。

避免为了未来可能用到的抽象提前创建大量空包。
