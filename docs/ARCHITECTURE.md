# 系统架构

## 1. 运行模型

统一云商是按需执行工具。每次调用加载配置、校验输入、执行一次业务用例、持久化状态并退出。不提供对外 HTTP Server，不监听端口，不运行常驻 worker。

## 2. 逻辑分层

```text
CLI / 外部协议适配器
        |
   Tool Handler
        |
 Application Service
        |
 Domain / SQLite Store
        |
 Provider Port
        |
 Provider HTTP Adapter
        |
 Provider HTTP Runtime
        |
   Provider APIs
```

CLI 和未来 Sui MCP 适配器共用同一个协议无关 Tool Handler。供应商差异由 provider.yaml 的 operation 定义及受限 JSON 字段映射表达。

## 3. 购买

`purchase` 接受 category、requirements、constraints、selection、quantity 和稳定幂等键。Service 校验请求，向候选供应商发现 Offer，筛选并选择一个 Offer，先持久化 submitting，再提交供应商订单。任何写请求不确定结果均进入 result_unknown，禁止自动重试或更换供应商。

## 4. 续费与资源生命周期

`resource.renew` 不是新的商品购买。调用方必须指定 provider_id、resource_id、续订周期和幂等键。Service 先通过该 Provider 查询资源，核实资源身份、可续费标记和活动状态，再持久化 submitting 并提交续费。

供应商托管自动续费可由供应商 API 操作配置；平台侧自动续费由外部调度器按期调用 `resource.renew`。统一云商不提供定时守护进程。

## 5. 配置驱动

- `config/capabilities/`：标准能力定义。
- `config/providers/<id>/provider.yaml`：API、认证和操作定义。
- `config/providers/<id>/products.yaml`：供应商商品到标准能力的映射。
- `config/providers/<id>/workflows/`：预留给完整 Workflow DSL，当前尚未执行。

Provider HTTP Adapter 使用受限 request_mapping / response_mapping，将通用业务对象转换为供应商 JSON。字段映射只支持简单点路径，不支持任意表达式或代码。

## 6. 持久化与并发

SQLite 通过唯一幂等键和原子 claim 协调同机多进程。外部写请求前持久化 submitting；崩溃后的 submitting 不能自动重放。多机部署需要集中式存储实现。

## 7. 扩展原则

新增品类优先增加 Capability 和 products.yaml，不新增品类专用 Provider、Service 或 CLI 命令。只有真实供应商 API 证明当前通用映射无法表达时，才扩展 DSL。
