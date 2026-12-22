# 统一云商（Unified Cloud Buyer）

一个按需执行、配置驱动的通用自动采购工具。所有商品类别共用统一业务入口、Provider Runtime、订单与资源生命周期模型。

> **当前状态：** 采购/续费核心、SQLite 幂等、协议无关 Tool Handler、CLI 已实现。Provider Runtime V2 第一批基础能力已加入代码：JSON / Form / XML 请求编码、JSON / XML 响应解码，以及 Bearer、Basic、API Key（Header / Query / Form）认证。Path / Query / Header / Body 的受限字段映射已具备；CEL 表达式和 Workflow DAG 尚未实现。请以 [开发进度](docs/DEVELOPMENT.md) 为准。

## 设计原则

- 不按 VPS、住宅 IP、GPU、存储、域名等拆分采购主流程。
- 首次购买使用 `purchase`；已有资源续费使用 `resource.renew`。
- 类别属性由 Capability Schema 描述，供应商 API 差异由 YAML 映射。
- 价格仅是可选策略数据，不建设财务系统。
- 默认自动提交；调用工具即授权本次副作用。
- 写请求结果不确定时持久化 `result_unknown`，绝不盲目重试。
- CLI 按需启动并退出，不提供对外 HTTP Server，不运行常驻 worker。
- 同机多进程共用 SQLite 文件；多机部署需中心化存储适配。

## 命令

```sh
buyer version
buyer providers list
buyer providers validate
buyer capabilities list
buyer purchase request.json
buyer renew renewal.json
buyer tool resource.renew renewal.json
buyer tool purchase.get purchase-status.json
buyer tool resource.renew.get renewal-status.json
buyer tool resource.get resource.json
cat request.json | buyer purchase -
```

## 安装

```sh
make install
# 或
sh install.sh
```

## 配置结构

```text
config/
├── capabilities/
└── providers/
    └── <provider-id>/
        ├── provider.yaml
        ├── products.yaml
        └── workflows/
```

所有 YAML 统一放在 `config/`。供应商配置不得包含真实 Secret，不执行任意脚本。V1 与 V2 实现状态以 [开发进度](docs/DEVELOPMENT.md) 为准。

## 已提供的供应商 YAML

| 供应商 | 类别 | 已配置操作 | 状态 |
|---|---|---|---|
| [Vultr](config/providers/vultr/) | VPS / `compute.virtual-machine` | 套餐发现、创建实例 | V1 配置；真实下单尚待沙箱/账户验证 |
| Example（`config/providers/example/`） | 示例 | 仅用于格式演示 | `.invalid` 假地址 |

供应商清单见[已支持供应商](docs/SUPPORTED_PROVIDERS.md)。AI 配置生成指南见 [AI 供应商配置生成教程](docs/AI_PROVIDER_BUILDER.md)。

## 文档

- [系统架构](docs/ARCHITECTURE.md)
- [开发进度](docs/DEVELOPMENT.md)
- [路线图](docs/ROADMAP.md)
- [Provider Runtime V2 架构方案](docs/PROVIDER_RUNTIME_V2.md)
- [业务工具契约](docs/TOOL_CONTRACT.md)
- [已提供供应商配置清单](docs/SUPPORTED_PROVIDERS.md)
- [AI 供应商 YAML 生成教程](docs/AI_PROVIDER_BUILDER.md)
- [供应商配置格式](docs/PROVIDER_FORMAT.md)
- [能力体系](docs/CAPABILITY_SYSTEM.md)
- [资源生命周期与续费](docs/RESOURCE_LIFECYCLE.md)
- [工作流 DSL 提案](docs/WORKFLOW_DSL.md)
- [安全设计](docs/SECURITY.md)
- [AI 开发协作规范](docs/AI_DEVELOPMENT.md)

## 开源协议

Apache License 2.0，详见 LICENSE。
