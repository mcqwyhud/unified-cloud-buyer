# 统一云商（Unified Cloud Buyer）

一个按需执行、配置驱动的通用自动采购工具。所有商品类别共用统一业务入口、Provider Runtime、订单与资源生命周期模型。

> **当前状态：** 通用采购核心、SQLite 幂等、购买/续费 Application Service、协议无关 Tool Handler、CLI、Capability Registry 和声明式 Provider HTTP Adapter 已实现。已提供 Vultr VPS 的首版供应商 YAML（套餐发现、创建）；尚未完成真实账户端到端采购验收。完整工作流控制流/分页、AWS SigV4/XML、订单自动对账和 Sui MCP 实际适配仍未完成。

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

购买请求示例：

```json
{
  "category": "compute.virtual-machine",
  "requirements": {"region": "us"},
  "quantity": 1,
  "idempotency_key": "purchase-vm-001"
}
```

续费请求示例：

```json
{
  "provider_id": "provider-id",
  "resource_id": "provider-resource-id",
  "period": {"unit": "month", "count": 1},
  "idempotency_key": "renew-resource-2027-01"
}
```

所有 JSON 输入最大 1 MiB。CLI 默认从当前目录的 `config/` 加载配置，也可通过 `BUYER_CONFIG_DIR` 指定；SQLite 默认写入 `~/.local/state/unified-cloud-buyer/state.db`，可通过 `BUYER_DB_PATH` 指定。

## 安装

```sh
make install
# 或
sh install.sh
```

默认安装二进制到 `/usr/local/bin/buyer`，配置目录到 `/usr/local/share/unified-cloud-buyer/config/`。升级不会覆盖已有配置文件；卸载只移除二进制，不删除配置和数据库。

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

`provider.yaml` 声明 API 主机、认证和 operation；`products.yaml` 声明商品与能力映射。当前 HTTP Adapter 支持受限字段映射，不执行任意代码。完整 Workflow DSL 尚未启用。示例供应商使用 `.invalid` 域名，不能用于真实采购。

## 已提供的供应商 YAML

| 供应商 | 类别 | 已配置操作 | 状态 |
|---|---|---|---|
| [Vultr](config/providers/vultr/) | VPS / `compute.virtual-machine` | 套餐发现、创建实例 | 已提供配置；需配置 `VULTR_API_KEY`，真实下单尚待沙箱/账户验证 |
| Example（`config/providers/example/`） | 示例 | 仅用于格式演示 | `.invalid` 假地址，不是真实供应商 |

供应商配置清单及能力边界见[已支持供应商](docs/SUPPORTED_PROVIDERS.md)。AI 根据“项目文档 + 供应商官方 API 文档”生成新供应商 YAML 的步骤见 [AI 供应商配置生成教程](docs/AI_PROVIDER_BUILDER.md)。

## 文档

- [系统架构](docs/ARCHITECTURE.md)
- [开发进度](docs/DEVELOPMENT.md)
- [路线图](docs/ROADMAP.md)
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
