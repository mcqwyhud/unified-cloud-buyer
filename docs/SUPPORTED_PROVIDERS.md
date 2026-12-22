# 已提供供应商配置清单

状态严格区分：配置存在、结构校验通过、Mock 测试通过、真实 API 端到端验证。前者不能代替后者。

## 供应商

| 供应商 | 类别 | 配置目录 | 已配置操作 | 认证 | 状态 |
|---|---|---|---|---|---|
| Vultr | VPS（`compute.virtual-machine`） | [config/providers/vultr](../config/providers/vultr/) | 套餐发现、创建、实例查询、实例删除 | 本地 credentials.yaml（Bearer） | YAML 已提供；真实账户端到端验证待完成 |
| UpCloud | VPS（`compute.virtual-machine`） | [config/providers/upcloud](../config/providers/upcloud/) | 套餐发现、创建、实例查询、实例删除 | 本地 credentials.yaml（Bearer） | YAML 已提供；真实账户端到端验证待完成 |
| OnesProxy 静态住宅 | 静态住宅代理（`proxy.residential.static`） | [config/providers/OnesProxy静态住宅](../config/providers/OnesProxy静态住宅/) | 套餐/地区发现、购买、资源查询、续费 | 本地 credentials.yaml（Userid + Token） | YAML 已提供、CI 校验通过；真实账户端到端验证待完成 |
| OnesProxy 动态住宅 | 动态住宅代理（`proxy.residential.dynamic`） | [config/providers/OnesProxy动态住宅](../config/providers/OnesProxy动态住宅/) | 流量套餐发现、购买、资源详情查询 | 本地 credentials.yaml（Userid + Token） | YAML 已提供、CI 校验通过；真实账户端到端验证待完成 |
| Example Provider | 格式示例 | [config/providers/example](../config/providers/example/) | 示例映射 | 示例凭证引用 | 使用 `.invalid` 地址，不可用于真实采购 |

## Vultr 边界

- `discover`：读取 VPS plans，并映射套餐 ID、vCPU、内存、地区。
- `purchase`：创建一台 VPS，采购参数通过 `parameters` 映射。
- `resource_get`：读取实例详情并标准化资源身份、状态和属性。
- `release`：调用 DELETE 删除实例；成功响应为 HTTP 204。
- 释放不可逆，会删除实例及其数据。只允许调用方明确指定精确资源 ID；工具会先查询资源状态，不能把 stop/halt 当作 release。
- Vultr 按账户计费；当前没有独立续费 API，因此不配置 `renew`。
- 套餐发现当前依赖 API 默认分页；统一运行时尚无通用分页 DSL。
- 尚未使用真实 Vultr 账户完成端到端验证。

## OnesProxy 边界

- 静态住宅仅配置原生 ISP / 广播 ISP 两种静态住宅产品，不配置机房代理。
- 动态住宅仅配置 `DynamicResidentialProxy` / `DynamicResidentialF`，不配置动态手机代理。
- 静态住宅支持按天续费，仅允许官方列出的 30、90、180、360 天周期；默认购买时关闭自动续费。
- 动态住宅购买接口按一个账户套餐下单，当前数量限制为 1；查询返回账户详情、流量与线路信息。
- 未配置释放；动态住宅续费未接入。动态代理连接串生成 API 暂未接入标准动作，详情查询会返回账号、密码和线路信息。
- OnesProxy 的 API 用 POST 执行只读查询，并通过 JSON `code` 返回业务结果；Runtime 已支持 POST 只读请求和业务成功码校验。
- 真实 API 端到端验证尚未完成；真实购买会产生费用，且官方说明已售代理不接受退款或更换。

## UpCloud 边界

- `discover`：`GET /1.3/plan`，映射套餐名、vCPU、内存和磁盘属性；套餐官方文档说明适用于所有 zone。
- `purchase`：`POST /1.3/server`，通过 JSON 模板创建服务器并克隆系统盘。调用方提供 zone、登录用户名、SSH 公钥和模板存储 UUID。
- `resource_get`：`GET /1.3/server/{uuid}`，资源 UUID 为字符串，可直接映射到统一资源 ID。
- `release`：`DELETE /1.3/server/{uuid}`，仅停止状态的服务器可删除；HTTP 204 表示成功。
- 删除服务器默认保留附属存储；当前配置不传 `storages=true`，也不删除备份。
- 没有 `renew.yaml`，不声明续费能力。
- 当前没有接入 UpCloud 独立价格 API；Offer 不包含价格。
- 配置校验和模板映射测试不等于真实账户端到端验证。

## 尚未接入

| 供应商/协议 | 原因 |
|---|---|
| AWS EC2 | 需要 AWS Signature V4、EC2 Query 表单请求及 XML 响应；当前不预先增加这些专用能力，待真实接入需求驱动。 |
| 其他 VPS、住宅 IP、代理、存储 | 需取得官方 API 文档，确认当前 Runtime 能否安全表达。 |

新增供应商前阅读 [AI 供应商 YAML 生成教程](AI_PROVIDER_BUILDER.md)。如果当前映射能力不足，先列出最小通用缺口，不伪造 YAML 字段。
