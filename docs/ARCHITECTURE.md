# 系统架构

## 运行模型

统一云商是按需执行的 Go SDK / CLI。调用时从 ust.yaml 加载运行路径和供应商配置、执行一次业务操作、持久化必要状态后退出。不提供对外 HTTP Server，不监听端口，不运行常驻 Worker。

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

SDK、CLI 和协议无关 Tool Handler 复用同一业务服务。本项目不实现 MCP 协议。

## 配置驱动供应商

```text
config/
├── credentials.yaml             # 本地凭证，Git 忽略
├── credentials.example.yaml
└── providers/<provider-id>/
├── provider.yaml

└── workflows/
    ├── discover.yaml             # 可选
    ├── purchase.yaml             # 可选
    ├── resource_get.yaml         # 可选
    ├── renew.yaml                # 可选
    ├── release.yaml              # 可选
    └── templates/*.json
```

- provider.yaml：供应商身份、API 基础设置和凭证引用；真实凭证由 config/credentials.yaml 提供。
- 商品目录不静态配置；discover 工作流实时获取供应商当前商品与套餐。
- 每个 workflow YAML 描述一次 HTTP 操作。
- body_file 指向独立 JSON 请求体模板。
- 文件存在即声明能力；没有对应文件即不支持该操作。`config/capabilities/` 是可选的通用属性 Schema，不是商品目录。
- `provider.call` 按名称执行任意配置的只读工作流；调用方参数通过 `input` 传入。
- 写操作仍由采购、续费、释放等专用业务入口执行，不能通过通用入口绕过幂等和资源状态校验。

运行时只实现通用配置加载、模板渲染、HTTP、安全校验和响应映射。响应集合的输出字段名由 `response_collection_name` 配置，不在代码中绑定为 offers。模板仅支持安全路径占位符，不执行脚本或任意表达式。新增供应商原则上只新增配置。

## 生命周期与安全

Purchase、Renew、Release 等写操作使用 SQLite 幂等记录，并在发出外部请求前持久化 submitting。结果未知时进入 result_unknown，不自动重放。

HTTPS、主机白名单、超时、响应体上限、本地凭证文件供应商 API 认证、路径参数校验和 SQLite 文件权限是基础安全边界。释放必须显式指定精确资源 ID，不能将停止实例等同于释放。

## 扩展原则

优先通过供应商配置表达 API 差异。只有官方 API 的真实需求超出现有通用 Runtime 能力时，才增加可复用原语；不增加供应商专属 Go 分支，不建设 DAG、CEL 或通用低代码平台。
