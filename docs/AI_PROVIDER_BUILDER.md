# AI 供应商 YAML 生成教程

本文档的目标是让 AI 在不编写供应商专用 Go 代码的前提下，使用：

**统一云商项目文档 + 供应商官方 API 文档 = 新供应商 YAML 配置草稿**

AI 的工作是阅读现有架构和运行时能力，分析供应商 API，再生成符合当前版本的 `provider.yaml`、必要的 `products.yaml` 和 Capability YAML。不得为了让某个供应商“看起来能用”而虚构运行时不支持的 YAML 字段。

> 生成结果默认是草稿。必须经过当前程序配置校验、模拟测试、人工审查；真实采购还必须经过供应商沙箱或受控账户端到端验证。

## 1. 先查看当前供应商清单

开始前先阅读：

- [已提供供应商配置清单](SUPPORTED_PROVIDERS.md)
- [Vultr 配置](../config/providers/vultr/)
- [Example 示例配置](../config/providers/example/)

供应商清单说明哪些配置已经存在、支持哪些操作，以及哪些只是示例。不要重复生成已有供应商，也不要把 Example 的 `.invalid` 地址当成真实 API。

新增供应商后，必须更新 `docs/SUPPORTED_PROVIDERS.md` 和根目录 `README.md` 的供应商表格。

## 2. AI 必须读取的项目资料

生成前先读取当前仓库版本中的下列文件，不要只依赖本教程：

**必读文档**

1. `README.md`
2. `ARCHITECTURE.md`
3. `SECURITY.md`
4. `docs/PROVIDER_FORMAT.md`
5. `docs/CAPABILITY_SYSTEM.md`
6. `docs/TOOL_CONTRACT.md`
7. `docs/RESOURCE_LIFECYCLE.md)
8. `docs/SUPPORTED_PROVIDERS.md)
9. `docs/AI_PROVIDER_BUILDER.md)

**必读实现**

- `internal/providerconfig/`：当前 YAML 结构、严格校验和允许字段。
- `internal/providerhttp/`：请求输入、字段映射、Offer/Order/Resource 标准化。
- `internal/providerruntime/`：HTTP 方法、认证、请求体、响应体和错误语义。
- `internal/catalog/`：products.yaml 与 Capability 校验。
- `internal/purchase/`：采购、幂等、未知结果和资源生命周期。

如果文档与代码不一致，以当前实际代码和测试为准，并把文档不一致列入交付说明。不要把 `docs/WORKFLOW_DSL.md` 等提案当成已实现功能。

## 3. 用户需要提供什么

至少提供供应商官方 API 文档。优先级如下：

1. 官方 OpenAPI / Swagger 文件。
2. 官方 API Reference 页面。
3. 官方认证、商品目录、创建订单、查询资源、续费等接口说明。
4. 官方请求/响应示例及错误码说明。

同时告知 AI：

- 供应商名称和官方文档入口。
- 要接入的商品类别（例如 VPS、住宅 IP、对象存储）。
- 需要支持的操作（发现、购买、查询、续费、删除等）。
- API 环境（生产或沙箱）。
- 是否有测试账户和沙箱。
- 供应商 API 版本或文档版本。

**不要把 API Key、Secret、密码、Cookie、私钥或真实客户数据发给 AI，也不要写进 YAML。** 认证配置必须引用环境变量或当前运行时实际支持的 Secret 注入方式。

## 4. AI 分析 API 的步骤

要求 AI 先分析、后生成，不要拿到文档就直接输出 YAML。

### 第一步：确认认证方式

核实认证机制、签名算法、Token 获取/刷新流程、权限范围和凭证传递位置。

当前运行时只实现 `bearer_env`：从环境变量读取 Bearer Token。若供应商需要 AWS SigV4、OAuth 自动换 Token、HMAC 自定义签名、mTLS 或多步骤认证，必须先报告运行时缺口。不得把 API Key 随意塞进 Bearer Token 字段冒充兼容。

### 第二步：确认 API 交互

逐项找出官方接口：

- 商品/套餐发现及筛选。
- 商品可用性、地区和规格信息。
- 创建订单或资源。
- 订单/资源查询。
- 续费、取消、删除等生命周期操作（如果需要）。

记录每个接口的 HTTP 方法、路径、查询参数、请求体、响应结构、成功状态码、确定拒绝状态码、错误语义、分页方式、异步行为和幂等支持。

### 第三步：建立统一字段映射

把供应商数据映射到统一模型：

- Offer：`id`、`product_id`、`available`、`attributes`、可选 `price`。
- Order：`id`、`provider_order_id`、`status`、资源信息。
- Resource：`id`、`provider_id`、`category`、`status`、可选有效期、可续费标记和 attributes。
- Renewal：续费 ID、状态、资源和前后有效期。

把**参与商品筛选的属性**放在 `requirements` / Offer attributes；把**创建时才需要的供应商参数**放在 `parameters`。例如 OS ID、SSH Key、User Data、账户项目 ID 不应为了方便而伪装成 CPU/内存等能力属性。

### 第四步：判断当前 DSL 能否表达

当前可用能力以 `docs/PROVIDER_FORMAT.md` 和实际代码为准。大体包括：

- 单次 HTTP operation。
- 受限的相对 URL path。
- GET query mapping、JSON request mapping。
- response mapping、列表 response collection/item mapping。
- 显式声明的 response defaults / response item defaults。
- 环境变量 Bearer Token。
- 有限的 HTTP 状态码分类和超时/响应体限制。

当前**不应假设支持**：

- AWS SigV4 等签名认证。
- OAuth Token 自动获取/刷新、HMAC、自定义认证流程。
- XML 自动解析或任意内容类型转换。
- 动态 URL、动态路径参数替换。
- 数组遍历、复杂嵌套数组转换、CEL 表达式。
- 游标分页、循环分页、条件分支、多步骤工作流。
- 异步任务轮询、Webhook 等待和自动对账。
- 任意 Shell、脚本或代码执行。
- 自动 Base64、加密、压缩、复杂单位换算。

若供应商必需功能超出当前能力，停止生成“可直接运行”的配置，先输出缺口分析和最小通用运行时扩展建议。不要发明 `auth.type: aws_sigv4`、`xml_mapping`、`pagination` 等当前代码不认识的字段。

## 5. 生成 YAML 的规则

统一目录：

```text
config/
  capabilities/
    <capability-id>.yaml
  providers/
    <provider-id>/
      provider.yaml
      products.yaml        # 需要静态 SKU/Capability 映射时
      README.md            # 供应商配置使用说明
```

规则：

- 所有运行时 YAML 放在仓库根目录 `config/` 下。
- `provider.id` 使用小写 slug。
- `base_url` 必须是官方 API 地址，并配置最小必要 `allowed_hosts`。
- 不写入任何真实凭证。
- 只使用当前加载器接受的字段；严格校验会拒绝未知字段。
- `products.yaml` 只在需要静态商品/Capability 映射时提供。实时 SKU 目录可在当前运行时允许的条件下直接映射 Offer，但指定 `capability_id` 时必须有商品和能力定义。
- Capability 使用现有标准能力；只有确实没有合适能力时才提出新增，不随意创造重复能力。
- 所有默认值必须有官方依据或明确业务理由，并使用当前支持的 defaults 字段显式声明。
- 不要把缺失字段默认为 available、成功、零价格或可续费。
- 写操作的超时、连接中断或不确定响应必须保持 `result_unknown` 语义；不得自动重放。
- 只把官方文档明确属于确定拒绝的状态码列入 `definitive_failure_status`。

## 6. 验证步骤

生成后在仓库根目录执行：

```sh
go test ./...
buyer providers validate
buyer providers list
```

若尚未构建 `buyer`，先用当前项目 Go 版本编译后再执行相应命令。

还应增加 Fake HTTP Server / httptest 测试，至少覆盖：

1. 商品发现响应和 Offer 字段映射。
2. 缺少关键字段、错误类型、未知 SKU。
3. 采购请求字段是否准确映射。
4. 2xx 成功、明确 4xx 拒绝、超时和不确定响应。
5. 查询/续费映射（若该供应商配置了这些操作）。
6. 主机白名单、认证缺失、超时和响应体大小限制。

配置校验通过不代表 API 可用；Mock 测试通过不代表真实 API 已验证。真实测试必须使用沙箱或经过明确授权的受控账户，不得在测试中意外创建付费资源。

## 7. AI 最终交付格式

AI 必须输出：

1. **供应商能力结论**：当前 DSL 是否足够，哪些功能能做、哪些不能做。
2. **官方证据表**：端点、方法、认证、关键字段和官方来源 URL。
3. **配置文件**：完整的 `provider.yaml`、必要的 `products.yaml`、必要的 Capability YAML。
4. **调用教程**：环境变量名称、采购 JSON 示例、查询/续费示例（仅限已实现操作）。
5. **测试结果**：实际执行了哪些命令、哪些通过、哪些未执行。
6. **限制说明**：分页、价格、异步、库存、续费等尚未支持的部分。
7. **供应商清单更新建议**：README 和 `docs/SUPPORTED_PROVIDERS.md` 应如何标记该供应商状态。

没有实际执行命令就不能写“测试通过”；没有真实 API 端到端验证就不能写“已验证可采购”。

## 8. 可直接复制给 AI 的任务提示词

将以下提示词与本仓库文档、供应商官方 API 文档一起交给 AI。将方括号内容替换为实际信息。

```text
你现在负责为 Unified Cloud Buyer 生成一个新的供应商 YAML 配置。

供应商：[供应商名称]
官方 API 文档：[官方文档 URL / OpenAPI 文件]
商品类别：[例如 compute.virtual-machine]
需要的操作：[discover、purchase、resource_get、renew 等]
API 环境：[production / sandbox]

请严格按以下顺序工作：

1. 阅读仓库 README.md、ARCHITECTURE.md、SECURITY.md、
   docs/PROVIDER_FORMAT.md、docs/CAPABILITY_SYSTEM.md、
   docs/TOOL_CONTRACT.md、docs/RESOURCE_LIFECYCLE.md、
   docs/SUPPORTED_PROVIDERS.md、docs/AI_PROVIDER_BUILDER.md，
   并检查 internal/providerconfig、internal/providerhttp、
   internal/providerruntime、internal/catalog、internal/purchase 的当前实现。
2. 阅读供应商官方 API 文档。只使用官方证据，不猜测接口、字段、
   状态码、SKU、认证方式或默认值。
3. 先输出 API 能力分析和“当前运行时是否足够”的结论。
   特别检查认证、请求编码、响应格式、动态路径、分页、
   数组转换、异步轮询和幂等能力。
4. 如果有任何必需功能超出当前运行时能力，先停止生成可执行 YAML，
   列出最小必要的通用运行时扩展；不要创造当前代码不支持的 YAML 字段，
   不要编写该供应商专用 Go 业务分支。
5. 如果当前运行时足够，再生成完整配置：
   config/providers/<provider-id>/provider.yaml
   必要时生成 products.yaml、Capability YAML 和该供应商 README.md。
6. 区分 requirements（商品匹配属性）和 parameters（下单参数）。
   Secret 只能通过运行时支持的环境变量注入，绝不能写入文件。
7. 为配置编写 Fake HTTP Server/httptest 测试，覆盖发现、映射、
   采购成功、明确拒绝、结果未知及配置安全边界。
8. 运行 go test ./...、buyer providers validate、
   buyer providers list。准确报告实际执行结果，不得伪造测试结果。
9. 给出可复制的采购 JSON 示例和环境变量说明。
10. 最后更新 README.md 和 docs/SUPPORTED_PROVIDERS.md 的供应商清单，
    但不得把“配置已生成”标记成“真实 API 已验证”。

不要修改 Sui MCP 或其他调用方仓库。除非用户明确授权，
不要创建真实付费资源，不要调用生产环境写接口。
```

## 9. 维护原则

- 优先 YAML，不按供应商增加独立采购主流程。
- 优先扩展具有普遍价值的通用 Runtime 能力，而不是为单个供应商硬编码。
- 新的 YAML 字段必须先实现、测试、更新格式文档，再被供应商配置使用。
- 供应商官方 API 变更时，重新核实文档版本和字段，不假设旧配置仍有效。
- 新增供应商配置后同步更新供应商清单。
