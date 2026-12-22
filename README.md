# 统一云商（Unified Cloud Buyer）

一个按需执行、可嵌入 Go SDK、配置驱动的通用云服务采购工具。VPS、住宅 IP、代理、存储等品类共用同一套采购与资源生命周期业务层。

> 当前实现：Go SDK、CLI、协议无关 Tool Handler 共用 Application Service；支持采购、资源查询、续费和显式释放。真实供应商能力以 [供应商清单](docs/SUPPORTED_PROVIDERS.md) 标注为准。

## 设计边界

- 按需执行，不监听 HTTP 端口、不运行常驻 worker。
- 不实现 MCP 客户端或服务端；外部适配器调用协议无关 Tool Handler。
- 所有 YAML 统一放在 `config/`。
- 不执行 YAML 中的 Shell、Python、JavaScript 或其他任意代码。
- 不建设 Workflow DAG、CEL 表达式引擎或通用低代码平台。
- 写请求先持久化 `submitting`；结果未知时进入 `result_unknown`，不自动重放。
- 释放是显式破坏性操作，必须精确指定 provider_id 和 resource_id。
- 价格是可选筛选信息，不建设财务系统。

## Go SDK

外部 Go 项目可直接导入模块根包：

```go
import (
    "context"
    "encoding/json"

    buyer "github.com/mcqwyhud/unified-cloud-buyer"
)

client, err := buyer.New(buyer.Options{
    ConfigDir: "./config",
    DatabasePath: "./buyer-state.db",
})
if err != nil { /* handle error */ }
defer client.Close()

result, err := client.Purchase(ctx, buyer.Request{
    Category: "compute.virtual-machine",
    Requirements: map[string]json.RawMessage{
        "region": json.RawMessage(`"lax"`),
    },
    Quantity: 1,
    IdempotencyKey: "stable-request-key",
})
```

SDK 也提供 `GetResource`、`Renew`、`Release`、状态查询和通用 `Call`。SDK 使用 SQLite 持久化幂等状态；多个进程应共享同一数据库文件。

## 安装

Linux / macOS（下载最新 GitHub Release）：

```sh
curl -fsSL https://raw.githubusercontent.com/mcqwyhud/unified-cloud-buyer/main/install.sh | sh
```

Windows PowerShell：

```powershell
irm https://raw.githubusercontent.com/mcqwyhud/unified-cloud-buyer/main/install.ps1 | iex
```

指定版本可在安装脚本中传入 `VERSION=vX.Y.Z`（Shell）或 `-Version vX.Y.Z`（PowerShell）。GitHub Actions 在推送 `v*` 标签时构建 Linux、macOS、Windows 的 amd64/arm64 发布包。

## CLI

```sh
buyer version
buyer providers list
buyer providers validate
buyer capabilities list
buyer purchase request.json
buyer renew renewal.json
buyer tool resource.get resource.json
buyer tool resource.release release.json
buyer tool resource.release.get release-status.json
```

工具输入为 JSON 文件，也可通过标准输入 `-` 传入。环境变量：`BUYER_CONFIG_DIR`、`BUYER_DB_PATH`。

## 配置目录

```text
config/
├── capabilities/
└── providers/
    └── <provider-id>/
        ├── provider.yaml
        └── products.yaml
```

## 供应商状态

| 供应商 | 已配置操作 | 状态 |
|---|---|---|
| [Vultr](config/providers/vultr/) | 套餐发现、创建、实例查询、实例释放 | YAML 已提供；真实账户端到端验证待完成 |
| Example | 格式演示 | 使用 `.invalid` 地址，不可用于真实采购 |

## 文档

- [系统架构](docs/ARCHITECTURE.md)
- [开发进度](docs/DEVELOPMENT.md)
- [路线图](docs/ROADMAP.md)
- [业务工具契约](docs/TOOL_CONTRACT.md)
- [资源生命周期](docs/RESOURCE_LIFECYCLE.md)
- [供应商配置格式](docs/PROVIDER_FORMAT.md)
- [AI 供应商 YAML 生成教程](docs/AI_PROVIDER_BUILDER.md)
- [AI 开发协作规范](docs/AI_DEVELOPMENT.md)
- [安全设计](docs/SECURITY.md)

## 开源协议

Apache License 2.0，详见 LICENSE。
