# 系统架构

## 运行模型

统一云商是按需执行的轻量采购 SDK/CLI。每次调用加载配置、校验输入、执行一次业务用例、持久化状态并退出。不提供对外 HTTP Server，不监听端口，不运行常驻 worker。

## 共享业务层

```text
Go SDK / CLI / 外部协议适配器
              |
       Tool Handler（可选）
              |
       Application Service
              |
       Domain + SQLite
              |
       Provider Port
              |
       HTTP Adapter + Runtime
              |
        Provider APIs
```

SDK 和 CLI 直接使用同一 Application Service；外部 MCP 等协议适配器可调用协议无关 Tool Handler。本项目不实现 MCP 协议。

## 生命周期

- `purchase`：发现 Offer、匹配需求、选择并创建资源。
- `resource.get`：按供应商和资源 ID 查询资源。
- `resource.renew`：查询并验证资源后续费。
- `resource.release`：查询并验证资源后执行破坏性释放。

所有写操作使用 SQLite 幂等记录，并在发出外部请求前持久化 `submitting`。结果未知时进入 `result_unknown`，不自动重放。

## 配置驱动

- `config/capabilities/`：品类标准能力。
- `config/providers/<id>/provider.yaml`：API、认证、操作和受限字段映射。
- `config/providers/<id>/products.yaml`：需要静态 SKU/Capability 映射时使用。

新增品类优先新增 Capability 与 YAML，不增加品类专用 Go 实现。字段映射只支持受限点路径，不执行任意表达式或脚本。

## 安全边界

HTTPS、主机白名单、超时、响应体上限、受限认证、路径参数校验和 SQLite 文件权限是基础边界。释放操作必须显式调用并指定精确资源 ID；不能将停止实例等同于释放。

## 扩展原则

只因真实供应商 API 的必要差异增加通用原语。当前不建设 CEL、Workflow DAG、通用分页 DSL、常驻 worker 或低代码执行引擎。
