# 统一服务工具（Unified Service Tool）

一个按需执行、可嵌入 Go SDK、配置驱动的通用云服务采购工具。VPS、住宅 IP、代理、存储等品类共用同一套采购与资源生命周期业务层。

> Go SDK、CLI、协议无关 Tool Handler 共用同一业务服务；供应商具体能力由配置目录中的工作流文件决定。

## 设计边界

- 按需执行，不监听 HTTP 端口、不运行常驻 Worker。
- 不实现 MCP 客户端或服务端；外部适配器调用协议无关 Tool Handler。
- UST 不负责管理员身份认证或权限管理；SSH 用户能够执行本机 CLI 即视为管理员，远程适配器必须在调用 UST 前自行完成认证和授权。
- 所有 YAML 统一放在 config/。
- 一个供应商一个目录，一个 API 操作一个 workflow YAML，一个请求体一个 JSON 模板文件；商品与套餐由 discover 实时获取，不维护静态商品目录。
- 工作流文件存在即代表支持该操作；没有文件就不支持。
- discover 是可选操作；不支持目录发现的供应商仍可配置购买等工作流，由上层业务系统手工维护目录。发现结果中的价格属于供应商采购报价，不代表上层销售价格。
- 新增供应商原则上只新增 YAML/JSON 配置，不修改 Go 代码。
- 不执行配置中的 Shell、Python、JavaScript、CEL 或其他任意代码。
- 写请求结果未知时进入 result_unknown，不自动重放。
- 多资源续费使用专用 `resource.renew.batch`，先验证资源身份和可续费状态，再执行幂等批量工作流；通用 `provider.execute` 不可调用续费工作流。
- 价格是可选筛选信息，不建设财务系统。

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
        "region": json.RawMessage([]byte("\\\"lax\\\"")),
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
ust providers list
ust providers validate
ust capabilities list
ust purchase request.json
ust renew renewal.json
ust tool resource.get resource.json
ust tool resource.renew.batch renew-batch.json
ust tool resource.release release.json
ust tool provider.call provider-list.json  # 调用供应商只读工作流（包括可选 discover）
```

工具输入为 JSON 文件，也可通过标准输入 - 传入。环境变量：UST_CONFIG_DIR、UST_DB_PATH。
管理员目录同步可通过 `ust tool provider.call -` 执行只读 `discover`，标准输入示例：

```json
{
  "provider_id": "onesproxy-static",
  "operation": "discover",
  "input": { "parameters": { "proxy_format": "StaticNativeISPIP", "days": 30 } }
}
```

UST 只返回规范化供应商目录/采购报价，不计算 SUI 售价；没有 discover 工作流的供应商应由上层手工维护目录。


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
            ├── list.yaml
            ├── renew.yaml
            ├── release.yaml
            └── templates/*.json
```

以上操作文件均按供应商实际支持情况选择创建，不要求全部存在。目录可使用供应商中文名；provider.id 保持稳定的小写英文标识，凭证仍按 provider.id 归档。

首次使用请复制 config/credentials.example.yaml 为 config/credentials.yaml，填写供应商密钥，并将文件权限设为仅当前用户可读写（Linux/macOS 可执行 chmod 600 config/credentials.yaml）。API 凭证只从该文件读取，不读取环境变量。

## 当前供应商配置

| 供应商 | 已配置操作 | 说明 |
|---|---|---|
| [Vultr](config/providers/vultr/) | 发现、购买、列表、查询、释放 | YAML 配置；真实账户端到端验证待完成 |
| [UpCloud](config/providers/upcloud/) | 发现、购买、查询、释放 | 仅新增配置文件；真实账户端到端验证待完成 |
| [阿里云](config/providers/%E9%98%BF%E9%87%8C%E4%BA%91/) | ECS 规格发现、购买、查询、释放 | 通用 RPC HMAC-SHA1 签名；真实账户端到端验证待完成 |
| [OnesProxy 静态住宅](config/providers/OnesProxy静态住宅/) | 发现、购买、列表、查询、续费、余额、带宽查询、业务标签查询 | 原生 ISP、广播 ISP；资源通过订单号查询列表解析 |
| [OnesProxy 动态住宅](config/providers/OnesProxy动态住宅/) | 发现、购买、查询、账户详情、地区查询、连接生成、余额、子账户列表/详情 | 动态住宅流量套餐；子账户需先在供应商后台创建/分配 |
| Example | 发现、购买、查询、续费 | .invalid 地址，仅作格式示例 |

## 文档

- [系统架构](docs/ARCHITECTURE.md)
- [开发进度](docs/DEVELOPMENT.md)
- [路线图](docs/ROADMAP.md)
- [业务工具契约](docs/TOOL_CONTRACT.md)
- [资源生命周期](docs/RESOURCE_LIFECYCLE.md)
- [供应商配置格式](docs/PROVIDER_FORMAT.md)
- [OnesProxy 住宅代理接入说明](docs/ONESPROXY.md)
- [AI 供应商配置生成规范](docs/AI_PROVIDER_BUILDER.md)
- [AI 开发协作规范](docs/AI_DEVELOPMENT.md)
- [安全设计](docs/SECURITY.md)

## 开源协议

Apache License 2.0，详见 LICENSE。
