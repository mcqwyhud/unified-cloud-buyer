# 统一云商（Unified Cloud Buyer）

一个以配置驱动的云资源采购 CLI，旨在通过供应商 YAML 定义接入不同服务商，统一采购和管理 VPS、住宅 IP 等云资源。

> **项目状态：** 当前仓库处于设计与文档基线阶段。运行时、供应商配置正式规范、工作流引擎、业务工具层和 JSON Schema 尚未实现。本文档中的配置片段仅用于说明设计意图，不代表已实现或稳定兼容的格式。

## 项目目标

- 通过统一 CLI 和供应商 YAML 接入多个供应商。
- 将商品、报价、库存、订单和资源能力封装为协议无关的业务工具，供 CLI 和未来外部适配器复用。
- 为未来组织现有 [Sui MCP](https://github.com/mcqwyhud/sui-mcp) 适配这些工具预留稳定接口；统一云商本身不实现 MCP Client 或 MCP Server。
- 将普通供应商 API 差异放在可版本管理的 YAML 中，避免在核心代码里堆积供应商专属分支。
- 按需启动和执行，不要求统一云商部署常驻后台进程。
- 通过预算、人工确认、幂等和订单状态核对机制降低误采购风险。
- 支持 AI 根据供应商官方文档起草 YAML，但必须经过校验和人工审核后才能使用。

## 第一阶段暂不做

- 微服务架构或强制依赖 Web 管理后台。
- 在供应商配置中执行任意代码。
- 在统一云商中实现 MCP Client、MCP Server 或 MCP 协议传输。
- 为未来 Sui MCP 适配而提前引入 MCP SDK 或部署耦合。
- 允许外部适配器绕过统一应用层和采购安全策略。
- 让 AI 生成的配置未经审核就直接执行真实采购。

## 拟采用技术

| 领域 | 方案 |
|---|---|
| 核心语言 | Go |
| CLI 框架 | Cobra |
| 配置 | YAML + JSON Schema |
| 表达式 | CEL，使用受限执行环境 |
| HTTP | net/http |
| 本地状态 | SQLite |
| 日志 | slog |
| 业务工具接口 | 纯 Go 接口 + JSON Schema；不依赖 MCP SDK |

以上为初期架构选择，后续可通过 ADR（架构决策记录）调整。

## 设计原则

1. **CLI 优先、按需运行。** 每次命令启动时读取配置和本地状态，执行有边界的操作，保存结果后退出。
2. **模块化单体。** 清晰划分领域、应用层、供应商运行时和基础设施，不提前引入分布式服务。
3. **应用层可复用。** CLI 和未来适配器复用同一工具处理器与应用服务，不重复实现业务逻辑。
4. **供应商接入声明式。** YAML 描述普通供应商接口、映射和工作流；核心代码只实现少量经过审查的通用能力。
5. **密钥与普通配置分离。** 供应商凭据通过环境变量或外部密钥引用注入。
6. **安全处理失败。** 下单请求超时不代表订单失败；应先查询订单状态，不能盲目重试。

## 文档导航

- [项目总体规划](docs/PROJECT_PLAN.md)
- [系统架构](docs/ARCHITECTURE.md)
- [Go 工程结构与模块边界（提案）](docs/GO_PROJECT_STRUCTURE.md)
- [设计决策记录](docs/DESIGN_DECISIONS.md)
- [开发进度](docs/DEVELOPMENT.md)
- [项目路线图](docs/ROADMAP.md)
- [AI 开发协作规范](docs/AI_DEVELOPMENT.md)
- [供应商定义格式](docs/PROVIDER_FORMAT.md)
- [工作流 DSL 规范提案](docs/WORKFLOW_DSL.md)
- [工作流字段契约与静态校验规则（提案）](docs/WORKFLOW_CONTRACT.md)
- [认证、分页与异步订单设计提案](docs/AUTH_PAGINATION_ORDERS.md)
- [虚构供应商端到端验证场景](docs/EXAMPLE_PROVIDER_WALKTHROUGH.md)
- [AI 供应商配置生成指南](docs/AI_PROVIDER_BUILDER.md)
- [安全设计](docs/SECURITY.md)
- [业务工具接口契约（提案）](docs/TOOL_CONTRACT.md)

## 计划中的 CLI 命令

以下命令仅用于表达预期交互，具体名称以实际实现为准：

    buyer provider list
    buyer product list
    buyer product search --type vps
    buyer quote --product <product-id>
    buyer order create --product <product-id> --quantity 1
    buyer order status <order-id>
    buyer resource list
    buyer config validate

CLI 命令可以直接调用一个或多个业务工具；CLI 负责参数解析和展示，不重复实现业务规则。

## 供应商目录约定

    providers/
      <provider-id>/
        provider.yaml
        products.yaml
        workflows/
          product-list.yaml
          stock-check.yaml
          create-order.yaml
          order-query.yaml
          resource-query.yaml

文件名使用小写 kebab-case，供应商 ID 必须稳定且唯一。具体结构见供应商定义格式文档。

## 开发状态与建议顺序

当前仓库定义的是设计约定，尚未包含可运行程序。建议按以下顺序逐步实现：

1. 评审并定稿工作流 DSL、认证、分页和订单状态规范。
2. 定义版本化 JSON Schema，并建立虚构供应商完整样例。
3. 实现配置加载与校验。
4. 实现带严格资源限制的工作流解释器及认证/分页运行时。
5. 增加供应商契约测试和模拟 HTTP 服务。
6. 实现统一商品、报价、订单和资源模型及 SQLite 持久化。
7. 实现协议无关的业务工具注册表、契约和处理器。
8. 在工具契约稳定后，再与 Sui MCP 项目讨论适配方式。
9. 建立可审核的 AI 辅助供应商配置编写流程。

## 开源协议

本项目采用 Apache License 2.0，详见 LICENSE。
