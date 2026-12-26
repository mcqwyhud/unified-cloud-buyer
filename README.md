# 统一服务工具（Unified Service Tool）

一个按需执行、可嵌入 Go SDK、配置驱动的通用云服务采购工具。虚拟机、住宅 IP、代理、域名、存储等品类共用同一套采购与资源生命周期业务层。

> Go SDK、CLI、协议无关 Tool Handler 共用同一业务服务；供应商具体能力由配置目录中的 workflow 文件决定。

## 设计边界

- 按需执行，不监听 HTTP 端口、不运行常驻 Worker。
- 不实现 MCP 客户端或服务端；外部适配器调用协议无关 Tool Handler。
- UST 不负责管理员身份认证或权限管理；能够通过 SSH 登录主机并执行 CLI 即处于本机管理员信任边界。远程适配器必须在调用 UST 前自行完成认证和授权。
- 所有 YAML 配置统一放在 config/。
- 一个供应商一个目录，一个 API 操作一个 workflow YAML；复杂请求体使用独立 JSON 模板。
- workflow 文件存在表示配置了该操作；没有文件就不支持该操作。
- discover 是可选操作；不支持目录发现的供应商仍可配置购买等工作流，由上层手工维护目录。
- 新增供应商原则上只新增 YAML/JSON 配置，不修改 Go 代码。
- 不执行配置中的 Shell、Python、JavaScript、CEL 或其他任意代码。
- 写请求结果未知时进入 result_unknown，不自动重放。
- 价格是可选筛选信息，不建设财务系统；不同币种或计价周期的价格不可直接比较。

## Go SDK

外部 Go 项目可直接导入模块根包：

```go
import (
    "context"
    "encoding/json"

    ust "github.com/mcqwyhud/unified-service-tool"
)

client, err := ust.New(ust.Options{
    ConfigDir: "./config",
    DatabasePath: "./ust-state.db",
})
if err != nil { /* handle error */ }
defer client.Close()

result, err := client.Purchase(ctx, ust.Request{
    Category: "compute.virtual-machine",
    Requirements: map[string]json.RawMessage{
        "region": json.RawMessage([]byte("\\"lax\\"")),
    },
    Quantity: 1,
    IdempotencyKey: "stable-request-key",
})
```

SDK 也提供 GetResource、Renew、RenewBatch、Release、状态查询和通用 Call。SQLite 用于持久化幂等状态；多个进程应共享同一数据库文件。

## 安装

Linux / macOS：

```sh
curl -fsSL https://raw.githubusercontent.com/mcqwyhud/unified-service-tool/main/install.sh | sh
```

Windows PowerShell：

```powershell
irm https://raw.githubusercontent.com/mcqwyhud/unified-service-tool/main/install.ps1 | iex
```

## CLI

```sh
ust version
ust tools list                 # 输出完整 JSON Manifest，供 MCP/其他适配器自动发现
ust providers list
ust providers validate
ust capabilities list
ust purchase request.json
ust renew renewal.json
ust tool resource.get resource.json
ust tool resource.renew.batch renew-batch.json
ust tool resource.release release.json
ust tool provider.call provider-list.json
```

工具输入为 JSON 文件，也可通过标准输入 `-` 传入。

### 运行配置

UST 使用安装目录/命令当前工作目录中的 `ust.yaml` 作为唯一运行配置文件；安装脚本默认在执行安装命令时的当前目录下创建 `ust/` 并安装到其中。切换到安装目录后，Linux/macOS 使用 `./ust <command>`，Windows 使用 `.\\ust.exe <command>`；也可将安装目录加入 PATH 后直接使用 `ust`。程序自动读取该目录中的 `ust.yaml`，也可使用 `--config <path>` 指定其他配置文件。相对路径以配置文件所在目录为基准。

```sh
ust init                         # 初始化 ust.yaml 和 config/ 目录
ust config show                  # 查看生效路径，不显示任何密钥
ust config show --json
ust config set paths.database data/state.db
ust info --json
ust doctor --json
```

配置示例见 [ust.example.yaml](ust.example.yaml)。`paths.provider_config_dir` 指向供应商配置目录（包含 providers/、capabilities/ 和 credentials.yaml）；`paths.database` 默认是相对配置文件目录的 `data/state.db`，因此数据库也位于 UST 安装目录中。Go SDK 可通过 `Options.ConfigPath` 使用同一配置文件，也可通过 `Options.ConfigDir` 和 `Options.DatabasePath` 显式注入路径。

不再读取 `UST_CONFIG_DIR`、`UST_DB_PATH` 等 UST 专用运行环境变量。供应商 API 凭证只从供应商配置目录中的 `credentials.yaml` 读取。

通用只读工作流调用示例：

```json
{
  "provider_id": "onesproxy-static",
  "operation": "discover",
  "input": { "parameters": { "proxy_format": "StaticNativeISPIP", "days": 30 } }
}
```

UST 返回规范化供应商目录/采购报价，不计算 SUI 售价；没有 discover 工作流的供应商由上层手工维护目录。

## 配置目录

```text
config/
├── credentials.example.yaml
├── credentials.yaml              # 本地凭证文件，Git 忽略
├── capabilities/                 # 可选的通用属性 Schema
└── providers/
    └── <provider-id-or-localized-name>/
        ├── provider.yaml
        └── workflows/
            ├── discover.yaml
            ├── purchase.yaml
            ├── resource_get.yaml
            ├── renew.yaml
            ├── release.yaml
            └── templates/*.json
```

以上操作文件按供应商实际支持情况选择创建，不要求全部存在。目录可使用供应商中文名；provider.id 保持稳定的小写英文标识，凭证按 provider.id 归档。

首次使用请复制 config/credentials.example.yaml 为 config/credentials.yaml，填写供应商密钥，并将文件权限设为仅当前用户可读写（Linux/macOS 可执行 chmod 600 config/credentials.yaml）。凭证文件为便于人工编辑的明文 YAML，已加入 .gitignore，不得提交到 Git。

也可以通过 AI 客户端的 MCP 对话配置供应商：先调用 `ust_list_providers` 查看供应商 ID、认证类型和字段，再调用 `ust_configure_provider`。普通配置流程只收集认证凭据；供应商官方 API 地址已预置在各自的 `provider.yaml` 中，用户无需填写。凭据由 MCP 客户端的 elicitation 输入表单直接收集，提交后写入本地 `credentials.yaml`；密钥不会作为普通工具参数传给模型，工具结果也不会回显密钥。该操作要求总控授予 `ust:admin` 权限。需要代理或私有兼容地址时，再使用 MCP 的高级 API 地址配置工具；该地址仍必须符合 `provider.yaml` 中 `api.allowed_hosts` 主机白名单。

命令行也可通过标准输入配置，不要把密钥放在命令行参数或 shell 命令历史中：

```sh
ust providers configure vultr main -
```

随后将 JSON 对象写入标准输入并结束输入。上例仅适用于 bearer Token 类型；其他认证类型请按 `ust_list_providers` 返回的字段名传入。脚本化配置应从权限受限的文件读取输入。

## 当前供应商配置

| 供应商 | 已配置操作概览 | 说明 |
|---|---|---|
| [Vultr](config/providers/vultr/) | 发现、购买、实例列表/查询、释放 | 无独立续费 workflow |
| [UpCloud](config/providers/upcloud/) | 发现（按 zone 补充小时价格）、购买、查询、释放 | 释放前服务器必须停止；默认保留附属存储 |
| [阿里云 ECS](config/providers/阿里云/) | 规格发现、按量购买、查询（含磁盘/系统信息）、释放 | 异步创建；释放有供应商前置条件 |
| [阿里云域名](config/providers/阿里云域名/) | 域名注册购买 | TaskNo 仅表示任务受理，未配置任务查询 |
| [OnesProxy 静态住宅](config/providers/OnesProxy静态住宅/) | 发现、购买、订单资源列表、查询、续费及只读辅助查询 | 未配置释放 |
| [OnesProxy 动态住宅](config/providers/OnesProxy动态住宅/) | 发现、购买、账户/资源查询、地区、连接及子账户只读查询 | 未配置释放和独立续费 |
| [Rainproxy](config/providers/Rainproxy/) | 静态 Dedicated ISP IP 发现、购买 | 未配置资源查询、续费和释放 |
| [Example](config/providers/example/) | 格式示例 | .invalid 地址，不可用于真实采购 |

配置存在或 CI 校验通过不代表真实账户端到端验证。详细操作、限制和验证状态见[供应商清单](docs/SUPPORTED_PROVIDERS.md)。

## 文档

- [系统架构](docs/ARCHITECTURE.md)
- [开发进度](docs/DEVELOPMENT.md)
- [路线图](docs/ROADMAP.md)
- [业务工具契约](docs/TOOL_CONTRACT.md)
- [工具协议 V1](docs/TOOL_PROTOCOL_V1.md)
- [资源生命周期](docs/RESOURCE_LIFECYCLE.md)
- [供应商配置格式](docs/PROVIDER_FORMAT.md)
- [供应商清单](docs/SUPPORTED_PROVIDERS.md)
- [OnesProxy 住宅代理接入说明](docs/ONESPROXY.md)
- [AI 供应商配置生成规范](docs/AI_PROVIDER_BUILDER.md)
- [AI 开发协作规范](docs/AI_DEVELOPMENT.md)
- [安全设计](docs/SECURITY.md)

## 开源协议

Apache License 2.0，详见 LICENSE。
