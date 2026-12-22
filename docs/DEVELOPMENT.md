# 开发进度

> 当前状态：已创建 Go CLI 与 HTTP 服务最小骨架；采购业务能力尚未实现。统一 HTTP API、领域模型、工具层和供应商运行时仍以设计文档为准。

> 最后更新：2026-12-22

## 状态定义

- **已设计：** 有文档提案，不代表代码存在。
- **已实现：** 已有代码。
- **已验证：** 对应测试或验收已实际通过。

## 已形成的设计文档

- [x] 项目定位为配置驱动的多品类云资源与数字服务采购系统。
- [x] 统一 HTTP 采购 API 的架构方向：所有品类共用业务接口和应用服务，不拆分品类专用采购 API。
- [x] 所有供应商 HTTP API 调用共用一个受限 Provider Runtime。
- [x] 模块化单体、按需启动、应用层与入口适配器解耦。
- [x] 供应商 YAML、受限工作流、认证、分页和异步订单提案。
- [x] 业务工具层与未来 Sui MCP 适配边界。
- [x] Go 工程目录、包职责、依赖方向和测试布局。
- [x] 通用领域模型提案：Provider、Product、ProviderOffer、Quote、Order、Fulfillment、Resource、Entitlement、UsageRecord。
- [x] Category、Capability 和版本化属性 Schema 扩展机制提案。
- [x] 分类与能力体系独立设计：命名空间、Schema 兼容、映射、单位和比较规则（见 [CAPABILITY_SYSTEM.md](CAPABILITY_SYSTEM.md)）。
- [x] Money、Quantity、Availability、PricingModel 和跨供应商可比性原则。
- [x] 轻量计费模型提案：一次性、周期固定、按量；复杂价格由供应商报价工作流计算（见 [PRICING_MODEL.md](PRICING_MODEL.md)）。
- [x] 统一 HTTP API v1 契约设计基线：统一端点、请求/响应、认证授权、错误、分页、报价、预览、幂等下单和 unknown 语义（见 [HTTP_API.md](HTTP_API.md)）。

## 尚未实现

- [x] Go module、程序入口、version/help/serve CLI 命令。
- [x] HTTP Server 最小启动骨架和 `GET /healthz` 健康检查。
- [x] CLI 与 HTTP 健康检查单元测试及 GitHub Actions 测试工作流（CI 结果待首次运行确认）。
- [ ] 按 [HTTP_API.md](HTTP_API.md) 实现统一 HTTP API Handler、请求/响应校验和认证授权（当前仅有 /healthz）。
- [ ] CLI 与 HTTP Handler 共用的 Application Service。
- [ ] 领域模型 Go 类型和值对象。
- [ ] 分类目录、能力 Schema 和属性校验器。
- [ ] Money/Quantity 精确运算和定点持久化。
- [ ] Provider/Product/Offer/Quote/Order/Fulfillment/Resource 仓储。
- [ ] 供应商 YAML 正式 JSON Schema 和加载器。
- [ ] 通用 Provider HTTP Runtime、CEL 环境和安全 HTTP transport。
- [ ] SQLite schema 与迁移。
- [ ] 报价确认、幂等、订单 unknown 对账。
- [ ] 业务工具接口、注册表和处理器。
- [ ] 工具契约 JSON Schema 和自动化测试。
- [ ] 供应商模拟服务和多品类端到端测试。
- [ ] Sui MCP 跨仓库适配协作。
- [ ] AI 配置生成后的校验和人工审核流程。

## 建议下一步

1. 冻结 HTTP API v1 设计基线；实现中只处理阻断性问题，不再反复扩展设计范围。
2. 评审 [DOMAIN_MODEL.md](DOMAIN_MODEL.md)、[CAPABILITY_SYSTEM.md](CAPABILITY_SYSTEM.md) 与 [PRICING_MODEL.md](PRICING_MODEL.md)，确定核心交易模型、能力发布规则和第一版计费子集。
3. 将 compute.virtual-machine、network.ip-address、storage.object-storage 三类虚构商品放进同一目录/报价/订单契约中验证；它们是测试数据，不是三套系统。
4. 定稿工作流 DSL、Provider YAML Schema 和统一 HTTP Runtime 的最小步骤集。
5. 从最小领域对象与应用服务开始，逐步打通统一 HTTP API、fake provider、通用供应商 HTTP Runtime 和测试。

## 待评审风险

- 统一 HTTP API 的资源路径、版本兼容、认证授权和权限模型。
- 分类目录是项目维护还是允许组织级扩展。
- Capability Schema 的命名空间、版本、兼容窗口和分发方式。
- 多币种订单及汇率快照策略。
- 第一版支持哪些计费模型；按量计费如何采集和核对。
- 部分履约、多交付物和退款/取消如何表达。
- Resource、Entitlement、UsageRecord 的持久化优先级。
- 供应商 SKU 与统一 Product 的匹配审核流程。
- 多供应商账号/租户如何安全隔离。

## 更新规则

只有代码存在且相关测试通过，才能分别标记为已实现和已验证。设计文档完成不代表功能完成；每次实现任务必须报告实际执行的测试和结果。
