# 统一云商（Unified Cloud Buyer）

一个配置驱动的云资源与数字服务采购系统。通过统一 HTTP 业务 API 提供跨品类采购能力，通过供应商 YAML 接入不同服务商；CLI、HTTP API 与未来业务工具适配器共用同一套应用服务和采购流程。

> **项目状态：** 已创建 Go CLI 与 HTTP 服务的最小启动骨架；统一采购业务、供应商运行时和持久化仍在开发中。设计文档不代表功能已经实现。

## 项目目标

- 提供**一套统一 HTTP 采购 API**，可采购不同类别的云资源与数字服务，不按 VPS、代理、存储等品类拆分接口。
- 面向计算/GPU、网络/IP/代理、存储、数据库、域名/证书、容器平台、软件授权、API 用量和托管服务等潜在品类。
- 通过统一 Product/Offer/Quote/Order 模型，以及分类、标准能力和版本化属性 Schema 扩展新类别。
- 所有供应商 API 调用由同一个受限 HTTP Runtime 执行；供应商差异尽可能放在声明式 YAML 中。
- CLI、统一 HTTP API 和协议无关业务工具层共用 Application Service / Tool Handler，不复制采购逻辑。
- 未来由 Sui MCP 适配器复用业务工具层；统一云商不实现 MCP Client/Server。
- 按需运行，不要求后台守护进程；HTTP API 以显式启动的服务进程提供，不依赖常驻任务调度器。
- 通过报价确认、幂等和订单结果核对避免误购与重复提交。

## 设计原则

1. **一个业务入口：** 所有品类共用同一套 HTTP 资源和业务动作，不创建品类专用采购 API。
2. **一个采购流程：** 报价、确认、下单、订单查询和履约跟踪由同一应用层实现。
3. **一个供应商 HTTP 引擎：** 所有供应商工作流共用 HTTP 客户端、认证、安全策略和 DSL 运行时。
4. **能力驱动扩展：** 类别专属属性通过版本化 Capability Schema 表达，不把单一品类字段写进核心实体。
5. **供应商隔离：** SKU、供应商原始状态和响应不直接成为统一领域契约。
6. **精确计费：** 金额不使用浮点数；数量带单位；报价包含计费模型和有效期。
7. **安全处理不确定性：** 下单超时不代表失败；先核对，不能盲目重试。
8. **最小核心：** 优先复用通用模型和 YAML；复杂性留在供应商适配边界，不提前建设通用脚本或定价引擎。

## 第一阶段暂不做

- 微服务、后台守护进程或 Web 管理后台。
- 任意代码执行。
- 未经审核的 AI 配置直接用于真实采购。
- 统一云商内部实现 MCP 协议或依赖 MCP SDK。
- 一次性支持所有品类和所有计费模式。

## 文档导航

- [系统架构](docs/ARCHITECTURE.md)
- [统一 HTTP API 契约 v1](docs/HTTP_API.md)
- [通用领域模型（提案）](docs/DOMAIN_MODEL.md)
- [分类与能力体系（提案）](docs/CAPABILITY_SYSTEM.md)
- [统一计费模型（提案）](docs/PRICING_MODEL.md)
- [Go 工程结构（提案）](docs/GO_PROJECT_STRUCTURE.md)
- [业务工具接口契约（提案）](docs/TOOL_CONTRACT.md)
- [供应商定义格式](docs/PROVIDER_FORMAT.md)
- [工作流 DSL](docs/WORKFLOW_DSL.md)
- [工作流字段契约](docs/WORKFLOW_CONTRACT.md)
- [认证、分页与异步订单](docs/AUTH_PAGINATION_ORDERS.md)
- [开发进度](docs/DEVELOPMENT.md)
- [项目路线图](docs/ROADMAP.md)
- [设计决策](docs/DESIGN_DECISIONS.md)
- [AI 开发协作规范](docs/AI_DEVELOPMENT.md)
- [安全设计](docs/SECURITY.md)

## 计划中的统一业务动作

具体 HTTP 路径、认证授权、请求/响应约定和错误语义以 [统一 HTTP API 契约 v1](docs/HTTP_API.md) 为准。

- 查询统一商品目录与供应商 Offer。
- 获取报价与可用性。
- 预览采购并确认订单。
- 创建订单、查询订单状态。
- 查询履约进度和交付结果。
- 查询 Resource / Entitlement，以及其明确声明支持的生命周期操作。

这些动作对所有品类保持一致；类别差异由 Product 的 Capability 属性和供应商映射承载。

## 本地运行

需要 Go 1.23 或更高版本：

```bash
go run ./cmd/buyer version
go run ./cmd/buyer serve
```

HTTP 服务默认只监听 `127.0.0.1:8080`，健康检查地址为 `/healthz`。统一采购 API 尚未实现。

## 供应商配置目录

    providers/<provider-id>/
      provider.yaml
      products.yaml
      workflows/

一个供应商配置可以映射多个类别的商品。所有供应商共用同一套 HTTP Runtime 和工作流步骤，不按品类创建独立执行器。详见 [供应商定义格式](docs/PROVIDER_FORMAT.md)。

## 开发状态

当前已具备最小 CLI（version、serve）和 HTTP 健康检查入口；下一步实现统一应用服务与领域类型，再逐步接入供应商运行时。复杂计价由供应商报价工作流处理，避免在核心实现通用定价引擎。

## 开源协议

Apache License 2.0，详见 LICENSE。
