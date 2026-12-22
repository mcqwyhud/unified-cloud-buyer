# 已提供供应商配置清单

本文档是统一云商仓库中**供应商 YAML 配置的索引**。它区分“仓库已有配置”“配置经过结构校验”和“真实 API 已端到端验证”，三者不能混为一谈。

## 状态定义

- **配置已提供**：仓库中已有该供应商目录和 YAML。
- **结构校验通过**：当前版本的配置加载器能够加载该配置；这不代表远端 API 一定可用。
- **模拟测试通过**：使用 Mock/httptest 覆盖了请求和响应映射；不代表供应商真实账户已下单。
- **真实 API 已验证**：使用供应商沙箱或经明确授权的真实账户完成了受控端到端测试。

## 供应商清单

| 供应商 | 类别 | 配置目录 | 已配置操作 | 认证 | 当前状态 |
|---|---|---|---|---|---|
| Vultr | VPS（`compute.virtual-machine`） | [config/providers/vultr](../config/providers/vultr/) | 套餐发现、创建实例 | `VULTR_API_KEY`（Bearer Token） | 配置已提供；真实 API 端到端验证待完成 |
| Example Provider | 格式示例 | [config/providers/example](../config/providers/example/) | 发现、创建、资源查询、续费的示意映射 | `EXAMPLE_PROVIDER_TOKEN` | 仅示例，API 域名为 `.invalid`，不可用于真实采购 |

## Vultr 当前能力边界

- 套餐发现：读取 Vultr VPS plans，并将套餐 ID、vCPU、内存和 locations 映射为统一 Offer。
- 实例创建：调用 Vultr 创建实例 API；一次最多创建一台。
- 请求参数：地区和套餐规格放在 `requirements`；OS ID、IPv6、SSH Key、User Data、label、tag 放在 `parameters`。
- User Data：调用方自行生成并 Base64 编码；统一云商不执行 Shell 模板、不持有 GitHub 私有仓库 Token。
- 尚未配置：实例详情查询、删除、Vultr 账户账单查询，以及独立续费操作。Vultr 资源按供应商计费规则持续计费，不能把自动计费误称为工具已实现续费 API。
- 套餐发现当前使用 API 默认分页；统一云商尚无通用分页 DSL。套餐可见不保证创建时仍有库存。

使用说明：[Vultr Provider README](../config/providers/vultr/README.md)。

## 尚未提供的供应商

| 供应商/协议 | 状态 | 原因或后续工作 |
|---|---|---|
| AWS EC2 | 尚未提供可执行 YAML | 需要通用 AWS Signature V4 请求签名、EC2 Query API 表单编码和 XML 响应解析/标准化；当前 Bearer-only 认证无法满足 AWS 签名认证 |
| 其他 VPS、住宅 IP、代理、存储等 | 尚未提供 | 需取得官方 API 文档，逐家评估当前 DSL 是否足够表达；不得根据产品页面猜接口 |

## 新增供应商

请按 [AI 供应商配置生成教程](AI_PROVIDER_BUILDER.md) 操作。生成前先检查当前运行时能力；若 API 需要当前不支持的认证、分页、异步轮询或多步骤工作流，应先报告缺口，不要伪造 YAML 字段或声称配置可运行。

新增配置后，必须同步更新本清单和 README 中的供应商表格。
