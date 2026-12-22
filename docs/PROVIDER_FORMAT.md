# 供应商定义格式（提案）

> 已实现 provider.yaml 严格加载、products.yaml 能力映射校验、统一 HTTP Runtime、Provider Adapter、JSON/Form/XML 基础编解码，以及 Bearer/Basic/API Key 环境变量认证。完整控制流 Workflow DSL、动态 Path/Header 字段模板、CEL、分页和异步轮询尚未实现。示例配置不可用于真实采购。

## 1. 核心原则

供应商配置是**同一个 HTTP 执行引擎的声明式数据**，不是按商品类别编写的独立适配程序。

- 所有供应商共用同一套 HTTP 客户端、认证注入、安全校验、超时和响应限制；完整工作流解释器仍在开发计划中。
- 所有商品共用统一的 Offer、Order、Resource 等领域对象和采购流程。
- YAML 只描述供应商 API 差异，以及供应商 SKU 到统一商品/能力的映射。
- 一个供应商可以销售多个类别；一个类别也可以由多个供应商销售。
- 不允许出现 VPS 专用 HTTP 执行器、代理专用订单流程或存储专用采购入口。

新增供应商的目标是增加供应商目录和 YAML，不为其增加 Go 代码。只有供应商出现当前 DSL 无法安全表达、且具有普遍价值的新 API 交互语义时，才考虑扩展通用运行时。

## 2. 目录结构

所有 YAML 配置统一放在仓库根目录的 `config/` 下；安装时完整复制该目录。

```text
config/providers/<provider-id>/
  provider.yaml
  products.yaml
  workflows/
    catalog-search.yaml
    pricing-check.yaml
    availability.yaml
    order-create.yaml
    order-query.yaml
    fulfillment-query.yaml
    resource-query.yaml
```

这些工作流文件是同一组通用业务操作在该供应商 API 上的映射，不是不同品类的工作流集合。某供应商不支持的可选操作可以不配置；运行时应明确返回 UNSUPPORTED，不得伪造成功结果。

## 3. provider.yaml

描述供应商元信息、API 基础设置、允许访问的主机和认证 profile。不得写入真实凭证。

Provider 表示供应商及其 API 接入边界，不代表某个商品类别。一个 Provider 下可以包含多个不同 category/capability 的 Offer。


## 3.1 已实现的 provider.yaml 字段

当前加载器使用 `gopkg.in/yaml.v3`，启用严格字段检查，拒绝未知字段和多文档配置，并限制文件大小为 1 MiB。首版配置结构：

```yaml
schema_version: "1"
provider:
  id: demo-cloud
  name: Demo Cloud
  categories: [compute.virtual-machine]
  max_quantity: 1
api:
  base_url: https://api.example.test
  allowed_hosts:
    - api.example.test
  timeout: 15s
auth_profiles:
  main:
    type: bearer_env
    token_env: DEMO_CLOUD_TOKEN
operations:
  discover:
    effect: read
    method: GET
    path: /v1/products
    auth_profile: main
  purchase:
    effect: write
    method: POST
    path: /v1/orders
    auth_profile: main
    success_status: [200, 201, 202]
    definitive_failure_status: [400, 401, 403]
```

约束：

- `schema_version` 当前必须为字符串 `"1"`。
- `provider.id` 使用小写 slug。
- `provider.categories` 可选，用于声明该 Provider 接受的统一 category；未声明时不按类别预过滤。
- `provider.max_quantity` 可选，用于限制单次采购数量；未声明或为 0 时不在 Provider 层限制。
- `api.base_url` 必须为绝对 HTTPS URL；仅 loopback 测试地址允许 HTTP。
- `allowed_hosts` 必须显式包含 API 主机名；不允许 URL 中嵌入用户名/密码。
- timeout 使用 Go duration 字符串，API 总超时最多 2 分钟。
- 认证 Secret 只能从环境变量读取；当前支持 Bearer、Basic、API Key（Header / Query / Form）。YAML 不得存放密钥。Query API Key 仅用于供应商强制要求的场景，运行时会对传输错误脱敏。
- operation 的 effect 为 read/write/destructive；read 只允许 GET，write 只允许 POST/PUT/PATCH，destructive 只允许 DELETE/POST。
- path 必须是规范化的相对 API 路径，拒绝绝对 URL、路径穿越、反斜杠和 query/fragment。
- write/destructive 默认 2xx 为成功；只有显式列出的 4xx 才可认定为确定拒绝。其他非成功状态、传输错误、超时和响应解析不确定均归为 RESULT_UNKNOWN。
- 响应体默认上限 2 MiB，配置上限不超过 16 MiB；响应头只保留白名单字段。
- HTTP 重定向不会自动跟随；目标主机必须在白名单内。

该版本可直接驱动统一 Provider HTTP Adapter 的 discover、purchase、resource_get、renew 操作，但供应商必须通过映射输出统一 Offer / Order / Resource 结构。尚不支持完整分支控制流、动态分页和异步轮询。

### 3.2 请求与响应映射字段

Operation 可声明以下可选映射。请求源对象包含 `request`、`offer`、`resource` 等标准对象；采购请求中的供应商专用下单参数位于 `request.parameters`，不得与用于筛选商品的 `request.requirements` 混淆：

- `request_format`：请求体编码格式，可选 `json`（默认）、`form`、`xml`。Form 将嵌套对象编码为点分隔字段，标量数组编码为重复字段；不支持对象数组。XML 使用受限对象结构和 `xml_root` 根节点，不支持任意 XML 模板或脚本。
- `response_format`：响应解码格式，可选 `json`（默认）或 `xml`。XML 会转换为统一 JSON 数据树；属性映射为 `@属性名`，混合文本映射为 `#text`，重复子元素映射为数组。DTD / Directive 被拒绝。
- `xml_root`：请求格式为 XML 时可选的根元素名。
- `query_mapping`：GET 查询参数名到输入点路径的映射，例如 `region: request.requirements.region`。
- `path_parameters`：Path 中 `{parameter}` 占位符到输入点路径的映射，例如 `instance_id: resource.id`。参数值会进行 Path Escape，并拒绝空值、路径分隔符和 `.` / `..`。
- `header_mapping`：受限请求 Header 名到输入点路径的映射；禁止覆盖 Host、Authorization、Content-Type、Accept、Cookie 等受保护 Header。
- `request_mapping`：JSON / Form / XML 请求体目标字段到输入点路径的映射，例如 `sku: offer.product_id`。
- `response_mapping`：统一输出字段到供应商响应点路径的映射。
- `response_collection_path` + `response_item_mapping`：从列表响应中提取 Offer 数组并逐项映射。
- `response_defaults` / `response_item_defaults`：仅在供应商响应未提供目标字段时补充明确声明的静态默认值。
- `query_parameter`：兼容简单 API，将整个映射输入 JSON 编码到一个 GET 查询参数中。

映射源路径仅支持安全点路径，不支持任意表达式、数组遍历、脚本或调用方任意指定 URL。Path 只能使用配置中显式声明的占位符，Header 只能使用配置中显式声明的映射名。缺失映射源字段会报错；只有显式声明的 defaults 才会补充静态字段，不会隐式猜值。

## 4. products.yaml

商品配置描述该供应商销售的 Offer，以及它们与统一 Product/Capability 的映射，不限定 VPS/IP/存储等具体类别。对于供应商实时返回、且 SKU 集合会动态变化的目录，允许不提供 products.yaml；此时由 provider.categories 限定可处理的 category，并通过 Offer attributes 与请求 requirements 匹配。若请求指定 capability_id，则仍必须有 products.yaml 和 Capability Registry。

必要概念：

- provider_product_id / provider_variant_id：供应商原始商品或变体标识。
- product_ref：统一商品 ID 或待审核的统一目录映射。
- category：受控分类 ID。
- capabilities：能力 ID、版本和属性映射。
- pricing：只有文档明确时才声明的计价信息。
- constraints：地区、数量、购买周期和资格限制。

类型属性必须通过对应 Capability Schema 校验。不得把未知字段直接并入核心模型，也不得根据商品名称推断 CPU、IP 类型、容量或计费方式。

同一个 products.yaml 可以包含多个类别的 Offer。不得按类别复制一套商品文件格式或在核心程序中加入品类分支。

## 5. Capability 映射

每个能力映射必须明确：

- capability_id 和 capability_version。
- 供应商源字段到标准属性的映射。
- 单位转换（如存在）和转换边界。
- 缺失字段语义（unknown / not_applicable / absent）。
- 无法映射的供应商扩展字段及命名空间。

当前已实现受限点路径映射，不执行 CEL 或任意代码。request_mapping / query_mapping 将统一输入字段映射到供应商请求；response_mapping 将供应商对象映射为统一对象；response_collection_path + response_item_mapping 将列表响应映射为 offers。路径只允许点分隔字段名。能力 Schema 由项目维护并版本化，供应商不能静默修改标准能力含义。

## 6. 价格与采购策略映射

价格不是采购必经步骤。若采购策略需要价格信息，供应商 workflow 可在内部调用 API 获取并映射最小可比较字段；复杂价格保留为不可比较，不创建独立 Quote 生命周期。不要在 YAML 中实现通用定价 DSL。

供应商的计费方式不改变统一 purchase 入口或订单流程。无法可靠比较的价格必须标记为 unknown/uncomparable，不能猜测或当作零。

## 7. 工作流文件

工作流负责调用该供应商 API、提取响应和执行受限转换。商品目录、能力 Schema 和业务采购规则不应塞入工作流。

当前每个 operation 是一个受限 HTTP 调用和字段映射，不执行 workflows/ 中的控制流文件。完整工作流解释器仍属后续工作；设计提案见 [WORKFLOW_DSL.md](WORKFLOW_DSL.md) 及 [WORKFLOW_CONTRACT.md](WORKFLOW_CONTRACT.md)。

## 8. 安全约束

- HTTP 请求使用相对路径并校验最终目标。
- Secret 通过 profile 注入，工作流不能读取 Secret 原文。
- 分页有硬上限，只读请求可分页。
- write/destructive 请求不自动重放；结果不确定进入 unknown。
- 禁止任意 Shell、JavaScript、Go 或动态二进制执行。
- 供应商原始响应必须筛选、校验和脱敏后才能进入领域对象。

## 9. Schema 与兼容

Provider、Product mapping、Workflow、Capability mapping 均应有 schema_version。加载时执行结构和语义校验。能力 Schema 的版本与供应商配置版本分开管理。正式 Schema 发布前，所有示例均属提案。

供应商映射必须引用明确的 capability_id、schema_version 和 mapping_version；单位转换、缺失值语义和扩展命名空间遵循 [CAPABILITY_SYSTEM.md](CAPABILITY_SYSTEM.md)。供应商配置不得自行定义或覆盖标准能力语义。

## 10. 参考文档

- [通用领域模型](DOMAIN_MODEL.md)
- [分类与能力体系](CAPABILITY_SYSTEM.md)
- [统一计费模型](PRICING_MODEL.md)
- [工作流 DSL](WORKFLOW_DSL.md)
- [工作流字段契约](WORKFLOW_CONTRACT.md)
- [认证、分页与异步订单](AUTH_PAGINATION_ORDERS.md)
- [安全设计](SECURITY.md)
