# 系统架构

## 1. 运行模型

统一云商是按需执行的工具，不是常驻网络服务。每次调用加载配置、校验请求和供应商定义，执行一个采购用例，持久化必要状态，输出结果后退出。当前不提供对外 HTTP Server，不监听端口。

## 2. 逻辑分层

    CLI / 未来业务工具适配器
                 |
          Tool Handler
                 |
          Application Service
                 |
       Domain: requirements / policy / order
                 |
          Provider Port
                 |
       通用 Provider HTTP Runtime
                 |
          Provider APIs

- CLI 负责命令解析和结果展示。
- Tool Handler 是协议无关业务入口。
- Application Service 编排自动采购流程。
- Domain 定义需求、约束、选择策略、订单状态和不变量。
- Provider Port 隔离供应商能力；所有供应商 HTTP 调用共用同一个 Runtime。
- SQLite 在需要跨进程恢复时保存幂等记录、采购任务和订单状态。

## 3. 自动采购主流程

核心写工具包括 purchase 与 resource.renew：purchase 创建新资源，resource.renew 针对已有资源延长服务期限。两者共用统一 Provider Runtime、幂等保护和订单状态，但不能混为同一个请求。调用方提供 category、requirements 和可选 constraints/selection。应用层校验后发现候选 Offer，执行供应商声明支持的可用性、资格及必要价格检查，过滤硬性约束，按策略选择候选，持久化幂等状态，再调用供应商创建订单工作流，最后核实并返回订单/资源。

采购不要求先创建 Quote、预览或人工确认。供应商确实需要询价时，由内部工作流处理。价格仅作为可选约束和选择数据，不构成独立核心领域服务。

## 4. 自动化安全边界

- purchase 是 write 工具；调用方调用它代表授权本次采购。
- 供应商配置须通过 Schema 校验、模拟测试和审核后启用。
- 采购策略可以限制供应商、地区、规格、价格和选择方式。
- 未知价格不能当作零；max_price 存在时，无法核验价格的候选不得通过限制。
- 没有合格候选时明确失败，不擅自放宽条件。
- 幂等键、持久化采购尝试和 RESULT_UNKNOWN 核实不可绕过。
- 未确认原订单未生效前，不允许切换供应商重新购买。

## 5. 资源生命周期\n\n续费必须引用已有的 provider_id + resource_id，并为每个续费周期提供稳定幂等键。统一云商不运行常驻定时任务；供应商托管自动续费由供应商 API 配置，平台自动续费由外部调度器按期调用 resource.renew。详见 [RESOURCE_LIFECYCLE.md](RESOURCE_LIFECYCLE.md)。\n\n## 7. 通用模型

核心关注 Provider、Product、ProviderOffer、PurchaseRequest、PurchasePolicy、Order、Fulfillment、Resource 和 Entitlement。类别属性通过版本化 Capability Schema 承载；供应商 API 差异通过 YAML 工作流承载。

## 6. Provider Runtime

所有供应商 HTTP 请求统一经过同一受限 Runtime。Runtime 负责目标主机限制、认证与 Secret 注入、超时、响应体上限、请求预算、脱敏、受限重试和工作流步骤执行。YAML 不允许执行任意代码。

## 7. 未来 Sui MCP 适配

统一云商不实现 MCP Client/Server，不依赖 MCP SDK。未来适配器直接复用 Tool Handler/Application Service；具体跨仓库调用方式根据 Sui MCP 实际接口确定。
