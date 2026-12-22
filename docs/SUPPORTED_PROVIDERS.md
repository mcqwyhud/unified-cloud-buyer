# 已提供供应商配置清单

状态严格区分：配置存在、结构校验通过、Mock 测试通过、真实 API 端到端验证。前者不能代替后者。

## 供应商

| 供应商 | 类别 | 配置目录 | 已配置操作 | 认证 | 状态 |
|---|---|---|---|---|---|
| Vultr | VPS（`compute.virtual-machine`） | [config/providers/vultr](../config/providers/vultr/) | 套餐发现、创建、实例查询、实例删除 | `VULTR_API_KEY`（Bearer） | YAML 已提供；真实账户端到端验证待完成 |\n| UpCloud | VPS（`compute.virtual-machine`） | [config/providers/upcloud](../config/providers/upcloud/) | 套餐发现、创建、实例查询、实例删除 | `UPCLOUD_API_TOKEN`（Bearer） | 新增配置；CI 配置校验通过后标记，真实账户端到端验证待完成 |
| Example Provider | 格式示例 | [config/providers/example](../config/providers/example/) | 示例映射 | `EXAMPLE_PROVIDER_TOKEN` | 使用 `.invalid` 地址，不可用于真实采购 |

## Vultr 边界

- `discover`：读取 VPS plans，并映射套餐 ID、vCPU、内存、地区。
- `purchase`：创建一台 VPS，采购参数通过 `parameters` 映射。
- `resource_get`：读取实例详情并标准化资源身份、状态和属性。
- `release`：调用 DELETE 删除实例；成功响应为 HTTP 204。
- 释放不可逆，会删除实例及其数据。只允许调用方明确指定精确资源 ID；工具会先查询资源状态，不能把 stop/halt 当作 release。
- Vultr 按账户计费；当前没有独立续费 API，因此不配置 `renew`。
- 套餐发现当前依赖 API 默认分页；统一运行时尚无通用分页 DSL。
- 尚未使用真实 Vultr 账户完成端到端验证。

## UpCloud 边界\n\n- `discover`：`GET /1.3/plan`，映射套餐名、vCPU、内存和磁盘属性；套餐官方文档说明适用于所有 zone。\n- `purchase`：`POST /1.3/server`，通过 JSON 模板创建服务器并克隆系统盘。调用方提供 zone、登录用户名、SSH 公钥和模板存储 UUID。\n- `resource_get`：`GET /1.3/server/{uuid}`，资源 UUID 为字符串，可直接映射到统一资源 ID。\n- `release`：`DELETE /1.3/server/{uuid}`，仅停止状态的服务器可删除；HTTP 204 表示成功。\n- 删除服务器默认保留附属存储；当前配置不传 `storages=true`，也不删除备份。\n- 没有 `renew.yaml`，不声明续费能力。\n- 当前没有接入 UpCloud 独立价格 API；Offer 不包含价格。\n- 配置校验和模板映射测试不等于真实账户端到端验证。\n\n## 尚未接入

| 供应商/协议 | 原因 |
|---|---|
| AWS EC2 | 需要 AWS Signature V4、EC2 Query 表单请求及 XML 响应；当前不预先增加这些专用能力，待真实接入需求驱动。 |
| 其他 VPS、住宅 IP、代理、存储 | 需取得官方 API 文档，确认当前 Runtime 能否安全表达。 |

新增供应商前阅读 [AI 供应商 YAML 生成教程](AI_PROVIDER_BUILDER.md)。如果当前映射能力不足，先列出最小通用缺口，不伪造 YAML 字段。
