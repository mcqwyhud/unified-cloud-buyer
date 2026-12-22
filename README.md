# 统一云商（Unified Cloud Buyer）

一个以配置驱动的云资源采购 CLI，旨在通过供应商 YAML 定义接入不同服务商，统一采购和管理 VPS、住宅 IP 等云资源。

> **项目状态：** 当前仓库处于设计与文档基线阶段。运行时、供应商配置正式规范、工作流引擎和 JSON Schema 尚未实现。本文档中的配置片段仅用于说明设计意图，不代表已实现或稳定兼容的格式。

## 项目目标

- 通过统一 CLI 和供应商 YAML 接入多个供应商。
- 可选地作为 MCP Client 接入组织已有的 [Sui MCP](https://github.com/mcqwyhud/sui-mcp)，复用 Sui Master 已开放的业务工具。
- 将普通供应商 API 差异放在可版本管理的 YAML 中，避免在核心代码里堆积供应商专属分支。
- 按需启动和执行，不要求统一云商部署常驻后台进程。
- 通过预算、人工确认、幂等和订单状态核对机制降低误采购风险。
- 支持 AI 根据供应商官方文档起草 YAML，但必须经过校验和人工审核后才能使用。

## 第一阶段暂不做

- 微服务架构或强制依赖 Web 管理后台。
- 在供应商配置中执行任意代码。
- 在统一云商中另行实现 MCP Server。
- 重复实现 Sui MCP 已有的 Master 注册、OpenAPI 工具发现、管理员认证和凭证管理。
- 允许外部 MCP 工具绕过统一应用层和采购安全策略。
- 让 AI 生成的配置未经审核就直接执行真实采购。
- 为了追求统一而掩盖供应商 API 本身的能力差异。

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
| MCP | Go MCP Client，第一阶段 STDIO，具体 SDK 待选型 |

以上为初期架构选择，后续可通过 ADR（架构决策记录）调整。

## 设计原则

1. **CLI 优先、按需运行。** 每次命令启动时读取配置和本地状态，执行有边界的操作，保存结果后退出。
2. **模块化单体。** 清晰划分领域、应用层、供应商运行时和基础设施，不提前引入分布式服务。
3. **应用层可复用。** 未来增加其他入口时，应复用同一套应用服务，而不是重新实现业务逻辑。
4. **供应商接入声明式。** YAML 描述普通供应商接口、映射和工作流；核心代码只实现少量经过审查的通用能力。
5. **密钥与普通配置分离。** 供应商凭据通过环境变量或外部密钥引用注入；Sui Master 凭据由 Sui MCP 自身管理。
6. **安全处理失败。** 下单请求超时不代表订单失败；应先查询订单状态，不能盲目重试。

## 文档导航

- [项目总体规划](docs/PROJECT_PLAN.md)
- [系统架构](docs/ARCHITECTURE.md)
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
- [Sui MCP 接入设计提案](docs/MCP_INTEGRATION.md)

## 计划中的 CLI 命令

以下命令仅用于表达预期交互，具体名称以实际实现为准：

```text
buyer provider list
buyer product list
buyer product search --type vps
buyer quote --product <product-id>
buyer order create --product <product-id> --quantity 1
buyer order status <order-id>
buyer resource list
buyer config validate
```

对于可重复执行的操作，应尽可能保证重复运行不会产生额外副作用。任何可能产生费用的命令，都必须在提交前明确展示价格、币种、数量和确认策略。

## 供应商目录约定

```text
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
```

文件名使用小写 kebab-case，供应商 ID 必须稳定且唯一。具体结构见供应商定义格式文档。

## 开发状态与建议顺序

当前仓库定义的是设计约定，尚未包含可运行程序。建议按以下顺序逐步实现：

1. 评审并定稿工作流 DSL、认证、分页和订单状态规范。
2. 定义版本化 JSON Schema，并建立虚构供应商完整样例。
3. 实现配置加载与校验。
4. 实现带严格资源限制的工作流解释器及认证/分页运行时。
5. 增加供应商契约测试和模拟 HTTP 服务。
6. 实现统一商品、报价、订单和资源模型及 SQLite 持久化。
7. 实现 Sui MCP STDIO Client 和受控工具映射。
8. 建立可审核的 AI 辅助供应商配置编写流程。

## 开源协议

本项目采用 Apache License 2.0，详见 [LICENSE](LICENSE)。
