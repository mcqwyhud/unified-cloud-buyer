# 通用领域模型设计

> 状态：领域模型设计提案，尚未实现。本文是后续 Go 类型、JSON Schema、供应商映射和 SQLite 设计的基线。任何示例均为概念示例，不代表已发布 Schema。

## 1. 设计目标与范围

统一云商面向不断扩展的云资源和数字服务采购场景，而不是 VPS/IP 专用程序。未来可能接入计算、网络、存储、数据库、域名、证书、代理、软件授权、API 服务、托管服务、带宽流量及其他数字化商品。

核心原则：

1. **交易流程通用化：** 商品发现、报价、库存/可用性、采购意图、订单、交付、续费、变更和释放采用通用模型。
2. **产品能力可扩展：** 不把 CPU、内存、IP 地址等某一类别字段写成 Product 的固定字段。
3. **商品与交付物分离：** 商品是可购买的目录定义；资源/交付物是订单履约后获得的实例、订阅、配额、授权或服务关系。
4. **统一核心 + 类型扩展：** 常用跨品类字段强类型化；类别专属属性通过有版本、有 Schema 的能力定义表达。
5. **供应商隔离：** 供应商 SKU、原始状态和原始响应不直接成为统一领域 ID 或公共工具输出。
6. **未知优于猜测：** 不支持、未提供、未知和不适用必须区分。
7. **可演进：** 新类别优先增加分类/能力 Schema 和映射，不要求修改订单状态机或采购主流程。

## 2. 领域对象关系

```text
Provider
  └── ProviderOffer ───────┐
                           v
Product Definition ---> Offer / Sellable Item
                           |
                           v
                         Quote
                           |
                           v
                    Order / OrderLine
                           |
                           v
                    Fulfillment
                           |
                           v
                 Resource / Entitlement
                           |
                 Lifecycle Operations
```

- Product 是统一目录中的产品定义，描述“是什么”。
- ProviderOffer 是某供应商实际可销售的 SKU/套餐/报价入口，描述“谁以什么条件卖”。
- Quote 是某一时点、某一数量和地区条件下的价格及可用性快照。
- Order 是采购交易；OrderLine 是其中一项或一组购买明细。
- Fulfillment 表示供应商履约过程及其结果；可能异步、分批或部分成功。
- Resource 是履约后得到的可管理对象；不是每一种商品都会产生长期 Resource。
- Entitlement 表示使用权、订阅、许可、配额或访问权，可独立于传统服务器实例。
- UsageRecord 表示按使用量计费的消耗记录，不应伪装成预先购买的固定资源。

## 3. Provider（供应商）

Provider 是一个可连接的供应商/服务商身份及其能力集合。

建议核心字段：
- id：本地稳定 ID。
- name：展示名称。
- status：enabled、disabled、degraded 等本地状态。
- capabilities：支持的标准操作/能力 ID。
- config_version：供应商配置版本。
- metadata：有限的非敏感展示信息。

Provider 不等于供应商账号。若未来一个供应商配置多个账户/租户，应单独建 ProviderAccount / ConnectionProfile，并将 Secret 引用绑定到账户配置，不能把密钥塞入 Provider 元数据。

## 4. Product（统一商品定义）

Product 表示统一目录中的商品定义，不代表具体供应商 SKU。

建议核心字段：
- id：统一云商内部稳定 ID。
- name、description。
- category：层级化分类 ID，例如 compute.virtual-machine、storage.object-storage、network.proxy、identity.domain。
- product_kind：标准商品形态，如 physical_or_virtual_resource、subscription、usage_based_service、license、one_time_service、bundle。
- capability_refs：该产品实现的标准能力定义及版本。
- attributes：经过对应属性 Schema 校验的类型化属性。
- tags：用于检索的受控标签。
- status：active、deprecated、withdrawn。

Product 不应包含：
- 供应商 API 地址、认证信息。
- 供应商 SKU 作为唯一主键。
- 实时价格、库存或保证可用性。
- 某个品类专属的固定字段集合。

### 4.1 分类与能力模型

分类树、能力 ID、Schema 版本、命名空间、供应商映射和兼容策略的完整规范见 [CAPABILITY_SYSTEM.md](CAPABILITY_SYSTEM.md)。本文定义领域对象如何引用能力，不重复维护能力注册规范。

分类（category）用于目录浏览和检索；能力（capability）用于描述可执行/可比较的业务语义。二者不能混为一谈。

示例分类（只是初始候选，不是封闭枚举）：
- compute.virtual-machine、compute.bare-metal、compute.gpu
- storage.block、storage.object、storage.file、storage.backup
- network.ip、network.bandwidth、network.proxy、network.vpn、network.load-balancer
- database.relational、database.nosql、database.cache
- identity.domain、identity.certificate
- platform.container、platform.kubernetes、platform.serverless
- software.license、software.subscription
- api.usage、service.managed、service.hosting

标准能力应有稳定 ID 和版本，例如：
- compute.virtualization/v1
- storage.block-volume/v1
- network.ip-address/v1
- network.proxy-endpoint/v1
- database.managed-instance/v1
- identity.domain-registration/v1
- software.license-entitlement/v1

能力 Schema 定义该能力属性的字段、类型、单位、枚举、约束和可比较语义。新增产品类别可以增加新的能力 Schema；不能让供应商 YAML 自己发明可执行代码或任意 CEL 函数。

### 4.2 属性结构

属性必须是可校验的数据，不采用无约束的 `map[string]any` 作为持久化/跨工具契约。

推荐概念结构：
- capability_id
- capability_version
- attributes（由能力 Schema 定义）
- extensions（带命名空间、版本和 Schema 标识的扩展）

数值必须携带单位或明确采用能力 Schema 的单位约定。例：
- compute.cpu_cores = 4
- compute.memory = { value: 16, unit: "GiB" }
- storage.capacity = { value: 500, unit: "GiB" }
- network.ip_address.family = "ipv6"
- network.bandwidth.egress = { value: 10, unit: "TB/month" }

属性缺失不等于 0；未知不等于 false；不适用不等于空字符串。Schema 应明确 required、optional、nullable 和可扩展字段策略。

### 4.3 Product 与 ProviderOffer

同一 Product 可以对应多个供应商的多个 Offer。ProviderOffer 建议包含：
- id：本地稳定 ID。
- provider_id。
- product_id。
- provider_product_id：供应商原始 SKU/商品 ID。
- provider_variant_id：可选套餐/规格 ID。
- sellable_status：active、unavailable、retired、unknown。
- capability_mapping_version。
- provider_attributes：仅保留经过白名单和脱敏的供应商补充字段。
- constraints：地区、数量、账号资格、购买限制等。

不能因两个供应商的商品名称相同就自动认定为同一 Product。统一归类需要能力、规格、单位、计费模式和关键约束兼容。

## 5. Offer、Inventory 与 Quote

Offer 是可购买项；Inventory/Availability 表示可用性观测；Quote 表示价格条件快照。三者分别建模。

### 5.1 Availability

状态建议：
- available
- limited
- unavailable
- unknown
- not_applicable

附带 checked_at、source 和可选 quantity_hint。unknown 不能当作 available；not_applicable 适用于不采用库存概念的订阅/服务。

### 5.2 Quote

报价建议包含：
- id、provider_offer_id、product_id。
- quantity 和 quantity_unit。
- unit_price、line_total。
- currency。
- pricing_model。
- billing_period（可空）。
- setup_fee、taxes、discounts（按实际支持）。
- valid_from、expires_at、quoted_at。
- price_components：分项费用。
- terms/constraints：最小购买周期、预付要求、续费价格是否保证等。
- source_revision 或供应商报价引用。

报价是时间点快照，不保证下单时仍有效。采购提交前必须按供应商能力重新确认报价或检查有效期。

## 6. Money、Quantity 与计费

### 6.1 Money

金额禁止使用 float32/float64。跨边界金额建议使用十进制字符串 + ISO 4217 币种，例如：
`{"amount":"12.3400","currency":"USD"}`。

金额运算使用明确精度和舍入规则；不能简单假设所有币种均为两位小数。存储层可采用十进制定点表示或整数最小货币单位，但必须保留币种精度规则，禁止隐式浮点转换。

### 6.2 Quantity

数量是数值与单位的组合，例如 1 instance、100 GB、5000 requests、2 licenses。数量单位由受控单位目录或能力 Schema 定义，不允许在不同商品间无语义比较。

### 6.3 PricingModel

建议支持逐步扩展的模型：
- one_time：一次性费用。
- recurring：按周期固定收费。
- usage_based：按实际使用量收费。
- tiered：按阶梯/区间计价。
- volume：按数量区间计价。
- package：套餐固定价，内部可含多个计费项。
- custom_quote：需供应商单独报价。

PriceComponent 需说明计价维度、单价、单位、周期、最低消费、免费额度、阶梯规则和是否预估。第一版可只实现 one_time、recurring、usage_based 的基础子集；未实现的模型必须显式标记 UNSUPPORTED，不得用固定月价近似。

计费周期使用明确结构（单位 + 数量），避免只用字符串 "monthly"；可提供 day/week/month/year 等标准周期，特殊周期使用版本化扩展。

## 7. Order 与 OrderLine

Order 是一次采购交易，可包含多个 OrderLine。每条 OrderLine 引用 ProviderOffer、购买数量、报价快照和采购时的关键属性快照。

建议 Order 字段：
- id：本地订单 ID。
- provider_id / provider_account_id。
- status。
- lines。
- currency_summary 或各行独立币种；多币种订单不得伪造单一总额。
- total_amount（仅在币种一致且费用可确定时）。
- idempotency_key / operation_id。
- confirmation_reference。
- created_at、updated_at。
- provider_order_id（可空）。
- error / reconciliation metadata（脱敏）。

订单状态与履约状态分开：
- Order：draft、awaiting_confirmation、submitting、submitted、partially_accepted、rejected、unknown、closed。
- Fulfillment：pending、accepted、provisioning、partially_fulfilled、fulfilled、failed、cancelled、unknown。

供应商返回“已受理”只能说明 Order/履约进入对应状态，不能直接认定 Resource 已可用。多行订单可以部分履约；不能把整单简单压成一个布尔值。

## 8. Fulfillment、Resource 与 Entitlement

### 8.1 Fulfillment

描述订单行如何被交付，可有多个 fulfillment。记录供应商履约 ID、状态、时间、错误和关联资源 ID。异步履约通过后续查询恢复；CLI 退出不影响供应商继续处理。

### 8.2 Resource

Resource 表示可独立查询、管理或释放的已交付对象。它可以是：
- compute instance / bare-metal server
- IP address / proxy endpoint
- storage volume / bucket
- database instance
- domain / certificate
- container cluster / managed service
- 其他具备生命周期的数字资源

建议核心字段：
- id、provider_id、provider_resource_id。
- product_id、provider_offer_id（可选关联）。
- resource_type：由能力/资源 Schema 确定，不使用固定 VPS/IP enum。
- status：provisioning、active、suspended、expiring、expired、deleting、deleted、failed、unknown 等通用状态；状态映射必须保留供应商原始状态。
- capabilities：资源当前支持的能力及版本。
- attributes：按能力 Schema 校验的属性。
- created_at、expires_at、observed_at。
- parent_resource_id / relationships：用于关联 IP、卷、实例、集群等对象。
- provider_metadata：白名单、脱敏后的扩展元数据。

Resource 不保证每种商品都会生成一个 Resource。纯用量 API、一次性服务或只产生授权的产品，可能只生成 UsageAccount、Fulfillment 或 Entitlement。

### 8.3 Entitlement

Entitlement 表示客户获得的权利或许可，例如软件授权、订阅资格、API 配额、域名管理权。建议有 subject、scope、valid_from、expires_at、status、limits 和关联订单/资源。它不应强行伪装成服务器实例。

### 8.4 UsageRecord

对按量服务，记录 usage dimension、quantity、unit、period、source 和采集时间。实际用量、预估费用和已结算费用必须区分；用量数据需要幂等来源 ID，避免重复计费统计。

## 9. 生命周期操作与能力声明

续费、重启、扩容、快照、备份、换 IP、修改 DNS、释放等操作不是所有资源共有的方法。

通过标准化能力声明操作：
- capability_id + version。
- operation_id。
- input_schema / output_schema。
- effect（read/write/destructive）。
- confirmation policy。
- idempotency support。
- asynchronous result semantics。

工具目录应以通用能力为主，并允许按能力注册操作。不能把每个供应商特有 API 都变成全局工具；不具备统一语义的能力可通过受限扩展工具暴露，并明确供应商范围。

## 10. 扩展机制与兼容规则

扩展分三层：
1. **标准核心字段：** 跨大多数品类通用，变更谨慎。
2. **标准能力 Schema：** 具有明确业务语义、单位和版本，可跨供应商复用。
3. **供应商命名空间扩展：** 仅在标准能力无法表达时使用，例如 `vendor.example.feature_x`；必须声明 Schema/version，默认不参与跨供应商筛选和比较。

禁止：
- 将任意供应商原始 JSON 直接合并到统一 Product/Resource。
- 用名称、描述或标签猜测能力。
- 无 Schema 的任意动态字段参与采购策略或价格比较。
- 在核心代码中针对某个 provider ID 写字段解析分支。

Schema 变更规则：
- 新增可选字段通常可向后兼容。
- 删除/改名字段、改变单位/含义、收紧必填约束属于破坏性变更。
- 能力 Schema 和工具契约分别版本化。
- 旧资源记录必须保留其创建时的 schema/version，迁移需显式执行。

## 11. 搜索与跨供应商比较

搜索条件应支持 category、capability、region、provider、price range、availability、tags 和经过 Schema 定义的属性过滤。

跨供应商比较前必须确认：
- 能力 ID 和版本兼容。
- 数值单位一致或可安全换算。
- 计费模型和周期可比。
- 报价有效期、税费、带宽/流量口径、超额费等约束已知。
- 缺失字段不能当成零成本或无限资源。

不满足比较条件时，返回不可比较原因，而不是生成误导性排名。

## 12. Go 包建议

在既有工程结构下，建议：
- `internal/domain/catalog`：Product、Category、Capability、ProviderOffer。
- `internal/domain/pricing`：Money、Quantity、PricingModel、Quote。
- `internal/domain/procurement`：Order、OrderLine、Confirmation、Idempotency。
- `internal/domain/fulfillment`：Fulfillment、Delivery status。
- `internal/domain/resource`：Resource、Entitlement、UsageRecord、Relationship。
- `internal/domain/provider`：Provider、ProviderAccount、Capability support。
- `internal/domain/policy`：预算、允许类别、风险等级和采购约束。

不要把所有类型堆进一个 domain/common 包。包拆分按依赖和领域边界，而不是为了目录数量。

## 13. 第一版实现建议

第一版优先保证模型正确，不追求一次实现所有计价和资源能力：
1. 通用 Provider、Product、ProviderOffer。
2. Category、Capability 引用与 Schema 校验机制。
3. Money、Quantity、基础 Quote（一次性和固定周期）。
4. Order、OrderLine、Confirmation、Idempotency 和 unknown 状态。
5. Fulfillment 的异步状态。
6. Resource 的通用身份、状态、能力和属性。
7. 预留 Entitlement 和 UsageRecord 的模型边界；可以暂缓完整用例。
8. 先用 compute.virtual-machine、network.ip-address、storage.object-storage 三类虚构商品验证模型，避免只用 VPS 样例自证。

## 14. 待评审事项

- 分类目录由项目维护还是允许组织自定义扩展。
- Capability Schema 的发布/分发方式和版本兼容窗口。
- Money 的 Go 实现和 SQLite 定点存储方案。
- 多币种订单是否允许同单，及汇率快照策略。
- 第一版明确支持的 PricingModel 子集。
- Resource、Entitlement 和 UsageRecord 的持久化优先级。
- 供应商 SKU 与统一 Product 的人工审核/自动匹配流程。
- 多账户、多租户供应商连接模型。
