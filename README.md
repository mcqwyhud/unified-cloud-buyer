# 统一云商（Unified Cloud Buyer）

一个配置驱动的云资源与数字服务采购 CLI。通过供应商 YAML 接入不同服务商，以统一的目录、报价、订单、履约和交付对象模型完成采购与管理。

> **项目状态：** 当前处于设计与文档基线阶段，尚无可运行程序。所有配置、接口和模型文档均为设计提案，不代表已实现或稳定兼容。

## 项目目标

- 面向多品类云资源和数字服务，不限定 VPS/IP。
- 统一计算/GPU、网络/IP/代理、存储、数据库、域名/证书、容器平台、软件授权、API 用量和托管服务等潜在品类。
- 通过分类、标准能力和版本化属性 Schema 扩展新类别。
- 将供应商差异尽可能放在声明式 YAML 中。
- 提供协议无关业务工具层，供 CLI 和未来 Sui MCP 适配器复用；统一云商不实现 MCP Client/Server。
- 按需运行，不要求常驻进程；通过预算、确认、幂等和订单核对保护采购安全。

## 设计原则

1. **交易模型通用化：** Product、ProviderOffer、Quote、Order、Fulfillment、Resource 分工明确。
2. **能力驱动扩展：** 类别专属属性通过版本化 Capability Schema 表达，不把单一品类字段写进核心实体。
3. **供应商隔离：** SKU、供应商原始状态和响应不直接成为统一领域契约。
4. **精确计费：** 金额不使用浮点数；数量带单位；报价包含计费模型和有效期。
5. **安全处理不确定性：** 下单超时不代表失败；先核对，不能盲目重试。
6. **模块化单体：** Go、Cobra、YAML、JSON Schema、CEL、net/http、SQLite、slog 为初期技术基线。

## 第一阶段暂不做

- 微服务、强制常驻后台或 Web 管理后台。
- 任意代码执行。
- 未经审核的 AI 配置直接用于真实采购。
- 统一云商内部实现 MCP 协议或依赖 MCP SDK。
- 一次性支持所有品类和所有计费模式。

## 文档导航

- [项目总体规划](docs/PROJECT_PLAN.md)
- [系统架构](docs/ARCHITECTURE.md)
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

## 计划中的 CLI 交互

以下仅表达意图，命令名称以实际实现为准：

    buyer catalog category list
    buyer product search --category compute.virtual-machine
    buyer offer list --product <product-id>
    buyer quote get --offer <offer-id>
    buyer order preview
    buyer order create
    buyer fulfillment get <fulfillment-id>
    buyer resource list
    buyer entitlement list
    buyer config validate

## 供应商配置目录

    providers/<provider-id>/
      provider.yaml
      products.yaml
      workflows/

商品映射和能力定义见 [供应商定义格式](docs/PROVIDER_FORMAT.md)。

## 开发状态

当前没有可运行程序。下一步先评审通用领域模型、分类/能力 Schema、Money/Quantity 和计费模型，再初始化 Go 工程并实现最小领域类型和测试。复杂计价由供应商报价工作流处理，避免在核心实现通用定价引擎。

## 开源协议

Apache License 2.0，详见 LICENSE。
