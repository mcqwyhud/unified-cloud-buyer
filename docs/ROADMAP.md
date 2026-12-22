# 项目路线图

本路线图是阶段性规划，不代表功能已经实现。具体状态以 [DEVELOPMENT.md](DEVELOPMENT.md) 为准。

## 设计文档索引

- [通用领域模型](DOMAIN_MODEL.md)：交易对象、报价、订单、履约与交付模型。
- [分类与能力体系](CAPABILITY_SYSTEM.md)：分类树、能力 Schema、版本兼容、供应商映射和比较规则。
- [统一计费模型](PRICING_MODEL.md)：轻量计费模型、报价快照、可比性和复杂报价处理。

## 阶段 0：设计与规范

**目标：** 固化通用交易模型、扩展机制和可验证配置格式。

- [x] 明确项目面向多种云资源与数字服务，不限定 VPS/IP。
- [x] 形成通用领域模型提案：Product、ProviderOffer、Quote、Order、Fulfillment、Resource、Entitlement、UsageRecord。
- [x] 形成 Category / Capability / 版本化属性 Schema 扩展机制提案。
- [x] 形成 Go 工程目录、包职责、依赖方向和测试布局提案。
- [x] 明确协议无关业务工具层与未来 Sui MCP 适配边界。
- [ ] 评审并定稿领域模型、分类目录和能力 Schema 版本策略。
- [x] 形成轻量计费模型提案：三种基础模型，复杂价格由供应商报价工作流计算。
- [ ] 定稿 Money、Quantity、Quote 和多币种订单规则。
- [ ] 定稿工作流 DSL、认证、分页、异步订单规范。
- [ ] 定稿供应商与工具 JSON Schema。

## 阶段 1：配置基础设施

- [ ] 初始化 Go module 和 CLI 工程。
- [ ] 实现供应商配置加载、版本识别和 Schema 校验。
- [ ] 实现分类/能力 Schema 加载和属性校验。
- [ ] 实现配置诊断和虚构供应商样例。
- [ ] 用 compute、network、storage 至少三类样例验证配置结构。

## 阶段 2：工作流运行时

- [ ] 定义工作流执行模型和步骤接口。
- [ ] 实现 Secret Resolver、认证 profile 和受限分页。
- [ ] 实现 HTTP、转换、条件、验证等基础步骤。
- [ ] 实现超时、响应体上限、重试上限和网络访问限制。
- [ ] 使用模拟 HTTP 服务进行契约测试。

## 阶段 3：通用目录、报价与采购

- [ ] 实现 Provider、ProviderOffer、Product、Category 和 Capability。
- [ ] 实现 Money、Quantity、Availability 和基础 Quote。
- [ ] 实现跨供应商规格/单位/计费兼容性判断。
- [ ] 实现 Order、OrderLine、预算检查和人工确认。
- [ ] 实现幂等、订单状态机和 RESULT_UNKNOWN 对账。
- [ ] 实现 Fulfillment 异步及部分履约状态。

## 阶段 4：交付对象与持久化

- [ ] 建立 SQLite schema 和迁移机制。
- [ ] 实现 Resource、Entitlement 的基础模型和查询。
- [ ] 评估 UsageRecord 与按量计费持久化。
- [ ] 支持资源关联关系和能力化生命周期操作。
- [ ] 增加跨命令恢复、集成和端到端测试。

## 阶段 5：业务工具层

- [ ] 定稿工具 Go 接口、注册表和契约版本规则。
- [ ] 实现通用目录、报价、订单、履约和资源工具。
- [ ] 以能力 Schema 驱动类别专属过滤和操作。
- [ ] 实现输入/输出校验、错误语义和副作用策略。
- [ ] 建立工具契约测试，覆盖多种品类。

## 阶段 6：Sui MCP 适配协作

- [ ] 与 Sui MCP 仓库确认加载/调用方式和版本策略。
- [ ] 在 Sui MCP 一侧实现工具映射与 MCP 暴露。
- [ ] 验证 Schema、错误、副作用和 unknown 语义不丢失。

## 阶段 7：扩展品类与 AI 辅助接入

- [ ] 通过新增能力 Schema 扩展更多计算、网络、存储、数据库和数字服务类别。
- [ ] 建立 AI 辅助供应商配置起草、验证和人工审核流程。
- [ ] 根据真实需求评估 HTTP API、Web UI 和集中式部署。

## 排序原则

先保证通用交易语义和安全边界，再扩大品类。新增类别优先新增分类/能力 Schema 和映射；只有出现跨品类稳定共性时才提升为核心字段。不得为了覆盖单一供应商而污染通用模型。
