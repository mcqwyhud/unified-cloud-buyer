# Provider Runtime 后续能力评估（历史方案）

> **状态：暂缓，不是当前开发路线。** 本项目已收敛为轻量配置驱动 SDK/CLI。本文早期设计中的 CEL、Workflow DAG、通用分页 DSL、异步轮询解释器、OAuth/HMAC/AWS SigV4 等均未实现，也不应作为当前接入供应商的默认前提。

## 当前采用的最小模型

```text
Go SDK / CLI / Tool Handler
            |
     Application Service
            |
       SQLite Store
            |
    Generic Provider Adapter
            |
     Restricted HTTP Runtime
            |
       Provider API
```

供应商差异优先通过 `config/providers/<id>/provider.yaml` 中的 operation、认证 profile 和简单字段映射表达。

## 当前已实现

- JSON / Form / XML 基础请求编码。
- JSON / XML 响应解码。
- Bearer、Basic、API Key 环境变量认证。
- 受限 Path / Query / Header / Body 字段映射。
- Response mapping、defaults、collection/item mapping。
- HTTPS、主机白名单、超时、响应体限制。
- SQLite 幂等与 result_unknown 保护。

具体字段以 `docs/PROVIDER_FORMAT.md` 和当前配置加载器为准。

## 暂不建设

- CEL 或其他任意表达式引擎。
- Workflow DAG / Interpreter。
- 通用分页与循环。
- 常驻 worker、异步轮询服务。
- 任意脚本、供应商插件或动态二进制。
- 未经真实供应商 API 用例证明必要的复杂认证协议。

如果真实供应商 API 无法由当前能力表达，先列出最小、可复用的缺口，再决定是否扩展。不得为单一供应商增加专用业务分支，也不得虚构 API。
