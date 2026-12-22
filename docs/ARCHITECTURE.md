# 系统架构

## 1. 运行模型

统一云商是按需执行工具。每次调用加载配置、校验输入、执行一次业务用例、持久化状态并退出。不提供对外 HTTP Server，不监听端口，不运行常驻 worker。

## 2. 逻辑分层

```text
CLI / 外部协议适配器
        |
协议无关 Tool Handler
        |
Application Service
        |
Domain / SQLite Store
        |
Provider Port
        |
Provider Contract Adapter
        |
Workflow Interpreter（V2，建设中）
        |
HTTP Runtime（Transport / Auth / Codec）
        |
Provider APIs
```

CLI 和未来 Sui MCP 适配器共用同一个协议无关 Tool Handler。业务服务只理解统一领域对象，不直接依赖供应商 API。

## 3. 购买

`purchase` 接受 category、requirements、constraints、selection、quantity 和稳定幂等键。Service 校验请求，向候选供应商发现 Offer，筛选并选择一个 Offer，先持久化 submitting，再提交供应商订单。任何写请求不确定结果均进入 result_unknown，禁止自动重试或更换供应商。

## 4. 续费与资源生命周期

`resource.renew` 不是新的商品购买。调用方必须指定 provider_id、resource_id、续订周期和幂等键。Service 先通过该 Provider 查询资源，核实资源身份、可续费标记和活动状态，再持久化 submitting 并提交续费。

供应商托管自动续费可由供应商 API 操作配置；平台侧自动续费由外部调度器按期调用 `resource.renew`。统一云商不提供定时守护进程。

## 5. 配置驱动与 V1/V2 边界

- `config/capabilities/`：标准能力定义。
- `config/providers/<id>/provider.yaml`：供应商 API、认证 profile 和操作定义。
- `config/providers/<id>/products.yaml`：供应商商品到标准能力的映射；动态目录允许省略。
- `config/providers/<id>/workflows/`：供应商业务操作的声明式工作流。

当前 V1 仅执行单次 HTTP operation，支持 Bearer 环境变量认证、JSON 请求/响应和受限点路径映射。工作流目录尚未执行，不能把提案字段当成已实现功能。

V2 目标是由通用 Workflow Interpreter 执行受限 DAG，并由统一 Runtime 处理 HTTP Transport、认证、请求/响应 Codec 和安全数据转换。详细边界、实施顺序和验收标准见 [Provider Runtime V2](PROVIDER_RUNTIME_V2.md)。

## 6. 持久化与并发

SQLite 通过唯一幂等键和原子 claim 协调同机多进程。外部写请求前持久化 submitting；崩溃后的 submitting 不能自动重放。多机部署需要集中式存储实现。

## 7. 扩展原则

新增品类优先增加 Capability 和 products.yaml，不新增品类专用 Provider、Service 或 CLI 命令。新增供应商原则上只增加 YAML。只有真实供应商 API 证明当前通用 Runtime 缺少具有普遍价值的协议原语时，才扩展通用 Runtime；不得增加供应商名称或商品类别专用分支。

不支持安全通用表达的特殊协议应明确标记 unsupported，不得通过任意脚本执行绕过安全边界。
