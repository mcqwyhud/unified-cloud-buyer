# 供应商配置格式

所有供应商 YAML 和请求体模板统一放在 `config/providers/<provider-id-or-localized-name>/`。目录名可使用中文展示名；`provider.id` 始终使用稳定的小写英文标识，凭证按该 ID 存放。一个供应商目录由基础信息和若干操作工作流组成；商品与套餐由 discover 工作流实时获取，不维护静态商品目录。

设计目标是**配置驱动接入**：供应商 API 的差异优先通过 YAML 映射和 JSON 请求体模板表达。新增供应商原则上不需要新增供应商专属 Go 代码。Runtime 只处理通用字段路径和 JSON 结构，不判断字段所代表的产品类型；类别字符串是调用方与配置之间的通用分类值。

## 目录结构

```text
config/providers/<provider-id>/
├── provider.yaml

└── workflows/
    ├── discover.yaml             # 支持发现时才创建
    ├── purchase.yaml             # 支持购买时才创建
    ├── resource_get.yaml         # 标准资源详情查询（可选）
    ├── list.yaml                 # 示例：任意命名的只读工作流（可选）
    ├── renew.yaml                # 支持续费时才创建
    ├── release.yaml              # 支持释放时才创建
    └── templates/
        └── purchase.json
```

**文件存在即表示配置了该操作；文件不存在即表示不支持该操作。** 不需要在 provider.yaml 中声明 supports_xxx，也不需要为空操作写配置。

## provider.yaml

只保存供应商身份、API 基础设置和认证信息：

```yaml
schema_version: "1"
provider:
  id: demo
  name: Demo
  categories: [compute.virtual-machine]
api:
  base_url: https://api.example.com/v1
  allowed_hosts: [api.example.com]
  timeout: 30s
auth_profiles:
  main:
    type: bearer
    credential_ref: main
```

认证类型支持 bearer、api_key（header/query/form）、basic、`headers`（从凭证文件注入多个自定义 HTTP 头），以及通用 `alibaba_rpc`（RPC HMAC-SHA1）。`headers` 凭证使用 `headers` 映射，例如 `Userid` 和 `Token`；这些值只允许存在于 `config/credentials.yaml`。`alibaba_rpc` 凭证字段为 `access_key_id` 和 `access_key_secret`，每个操作还必须配置 `rpc_action` 与 `rpc_version`；写操作使用 `request_format: form`。签名由 Runtime 统一完成，不在 YAML 中存储签名或密钥。credential_ref 指向 config/credentials.yaml 中该供应商的凭证名称。真实密钥只放在该凭证文件，不得放入 provider.yaml 或提交到 Git。base_url 必须为 HTTPS（仅 loopback 测试允许 HTTP），allowed_hosts 必须包含 base_url 主机。

凭证文件示例：

```yaml
schema_version: "1"
providers:
  demo:
    main:
      token: "your-token"
```

API Key 使用 api_key 类型及 api_key 字段；Basic 使用 username 和 password 字段；阿里云 RPC 使用 access_key_id 和 access_key_secret 字段。

## 操作工作流

每个工作流只描述一次 HTTP API 调用，不是 DAG 或多步骤编排：

```yaml
effect: write
method: POST
path: /instances
body_file: workflows/templates/purchase.json
response_mapping:
  id: data.id
success_status: [200, 201, 202]
definitive_failure_status: [400, 401, 403, 404, 422]
auth_profile: main
```

支持的字段以当前配置结构和校验器为准，包含 path_parameters、query_mapping、header_mapping、body_file、request_format、response_format、response_mapping、response_defaults、response_collection_path、response_collection_name、response_item_mapping、response_item_defaults、response_resources_path、response_resource_mapping、response_resource_defaults、enrichments（资源详情补充查询）、success_status、definitive_failure_status、success_response（JSON 业务成功条件）、auth_profile、timeout 和 max_response_bytes。只读操作支持 GET 或 POST；POST 只读请求可通过 body_file 提供 JSON 请求体。续费周期由供应商 API 和请求模板表达，Runtime 不内置产品周期规则。路径参数必须显式映射，拒绝路径穿越。

### 请求体模板

工作流通过 body_file 引用独立 JSON 文件。模板中的占位符使用统一输入对象路径：

```json
{
  "region": "{{request.requirements.region}}",
  "plan": "{{offer.product_id}}",
  "enable_ipv6": "{{request.parameters.enable_ipv6?}}",
  "user_data": "{{request.parameters.user_data?}}"
}
```

- 完整占位符保留原生 JSON 类型：字符串、数字、布尔、数组、对象和 null。模板文件本身必须是合法 JSON，因此占位符在文件中写成字符串形式，渲染后会恢复原生类型。
- 普通占位符是必填值，缺失时执行前报错。
- 末尾带 `?` 的占位符是可选值；缺失时从所在对象中省略整个字段。
- 购买所需的产品选项、规格、周期、数量等参数，全部通过 `request.parameters` 中的供应商自定义参数表达；模板引用普通占位符即表示该参数必填，引用可选占位符即表示可选。Runtime 不预设或解释这些参数的名称和含义；调用方输入规则由工作流 input_schema 显式声明。
- 如果供应商要求调用方从若干选项中选择，参数名和值按官方 API 文档原样通过配置模板表达。模板占位符校验负责必填值是否存在及 JSON 原生类型保留；工作流 input_schema 可以显式声明 enum、类型和范围，由 UST 统一校验。不要从模板内容推断供应商专属规则，也不要为此添加产品专属代码。
- 可选占位符暂不允许用于数组元素。
- 字符串内可嵌入占位符；最终 JSON 由编码器安全转义。
- 只支持路径引用，不执行脚本、函数、表达式或动态 URL。

旧版 request_mapping / optional_request_mapping 仍为兼容保留；新供应商配置应优先使用 body_file 模板。

## 工作流输入 Schema

工作流可在 YAML 根级声明 `input_schema`，描述调用方通过 `provider.call` 传入的完整 `input` 对象。该字段采用受限 JSON Schema 子集，由 UST 在配置加载时检查结构，并在执行工作流前检查输入值。

Discover 请求模板常用 `request.parameters.*` 或 `request.requirements.*`，因此 Schema 应在根对象中声明对应的 `parameters` 或 `requirements` 属性。例如：

```yaml
input_schema:
  type: object
  properties:
    parameters:
      type: object
      properties:
        plan_code:
          type: string
          title: 套餐
          description: 官方 API 文档中的套餐编码。
        duration:
          type: integer
          title: 使用天数
          minimum: 1
          default: 30
      required: [plan_code]
      additionalProperties: false
  required: [parameters]
  additionalProperties: false
```

支持的关键字为：`type`、`title`、`description`、`default`、`enum`、`properties`、`required`、布尔型 `additionalProperties`、`minimum`、`maximum`、`minLength`、`maxLength`、`minItems`、`maxItems`、`items` 和布尔型 `advanced`。不支持的关键字会导致配置校验失败，避免调用方和 UST 对同一 Schema 产生不同解释。

Schema 缺省时保持旧配置兼容：工作流仍可按原方式调用，`provider.schema` 返回 `schema_available: false` 和 `input_schema: null`。Schema 中的 `default` 只供调用方展示，不由 UST 自动填入请求。v1 不提供动态选项查询、`$ref`、`oneOf` 或任意表达式能力。

通过协议无关工具 `provider.schema` 查询 Schema，输入为 `provider_id` 和 `operation`；执行仍通过原有 `provider.call` 完成。Schema 查询不访问供应商 API，也不返回凭证。

## 操作发现与生命周期

运行时自动读取 workflows 目录中的 YAML。标准名称为 discover、purchase、resource_get、renew、release；此外，任意合法工作流名称均可通过 `provider.call` 执行只读操作，例如 `list`、`balance`、`status`。调用输入统一放在 `input` 对象中，映射路径使用 `input.*`。`provider.call` 只执行 `effect: read` 的工作流。

对于供应商提供的辅助写操作（例如子账户管理 API），可通过 `provider.execute` 执行配置为 `effect: write` 的工作流。调用方必须提供 `provider_id`、`operation`、`idempotency_key` 和 `input`；UST 会按供应商、操作和幂等键持久化请求摘要及结果。同一幂等键重复提交相同请求会返回已保存结果；使用相同键提交不同请求会被拒绝。请求进入外部写调用前先持久化 submitting 状态；传输失败、响应不确定或结果映射失败均记录为 `result_unknown`，不会自动重放。只有明确列入 `definitive_failure_status` 的 HTTP 状态才作为确定拒绝。

`provider.execute` 仅允许 `effect: write`，拒绝 `effect: read` 和 `effect: destructive`；purchase、renew、release、resource_get 等已有专用业务入口仍不可通过通用入口绕过。破坏性操作继续走专用生命周期工具，保留资源身份校验。写工作流文件不存在即表示不支持该操作，不需要在 provider.yaml 中重复声明能力。

调用示例：

```json
{
  "provider_id": "onesproxy-dynamic",
  "operation": "subaccount_create",
  "idempotency_key": "create-subaccount-for-order-123",
  "input": {
    "parameters": {
      "customer_ref": "customer-123"
    }
  }
}
```

以上仅展示 UST 通用调用结构；具体参数必须由对应供应商工作流模板和官方 API 文档定义。

- 不要猜测 API 端点或状态值。
- 不要把 stop/halt/power_off 映射成 release。
- 如果释放要求先停止资源，而当前没有 stop 操作能力，必须明确记录这一限制；不能宣称资源可在任意状态下释放。
- 如果删除服务器不会删除附属磁盘、快照或备份，必须明确区分资源释放与附属数据清理。
- 异步 API 返回“已受理”不代表资源已就绪；状态映射必须符合供应商文档。
- 不支持的操作不创建 workflow 文件，避免产生虚假的能力声明。

## 安全和失败语义

HTTPS、主机白名单、超时、响应体上限和本地凭证文件认证是基础安全边界。

写操作遇到传输错误、超时或未明确分类的响应时，结果保持未知，不自动重放。只有官方明确说明为确定拒绝的状态码才可列入 definitive_failure_status。

当前不支持任意代码、CEL、Workflow DAG、通用分页 DSL、OAuth 自动换 Token 或 AWS SigV4。若供应商 API 必须依赖当前 Runtime 不支持的能力，应先报告缺少的**最小通用扩展**，不要写供应商专属 Go 代码绕过限制。

## 配置驱动接入验证

Vultr、UpCloud 和阿里云 ECS 是当前配置驱动接入案例：provider.yaml、操作 workflow YAML 和 JSON 请求体模板足以描述其已覆盖的 API 操作，没有新增供应商专属生产 Go 代码。

该案例同时说明配置不能掩盖 API 约束：UpCloud 删除服务器要求服务器先停止，且默认保留附属存储；当前工具没有 stop 操作，因此配置与交付说明不能暗示可直接释放运行中的服务器，也不能暗示附属磁盘会被删除。

新增供应商时，按以下顺序验证：

```sh
go test ./...
go run ./cmd/ust providers validate
go run ./cmd/ust providers list
```

配置校验通过只表示当前 Runtime 能加载配置，不代表供应商 API 已通过真实账户端到端测试。没有真实凭据时必须明确标注未做真实 API 验证。


## 购买结果与动态资源映射

购买工作流可通过配置将供应商响应中的资源数组转换为统一订单的 `resources[]`。Runtime 不定义任何产品字段，也不根据 category 分支；产品特有信息必须显式映射到资源的动态 `attributes`。

```yaml
response_mapping:
  id: order.id
  provider_order_id: order.number
  status: order.state
response_resources_path: data.instances
response_resource_mapping:
  id: instance_id
  status: state
  attributes.address: network.ip
  attributes.port: network.port
  attributes.credentials.username: auth.user
  attributes.credentials.password: auth.pass
response_resource_defaults:
  renewable: false
```

- `response_resources_path` 指向供应商响应中的数组；仅用于写操作（通常是 purchase）。
- `response_resource_mapping` 将每个数组元素映射为通用 Resource 字段，必须映射 `id`。目标路径支持点号嵌套，`attributes.*` 下的字段完全由配置决定。
- `response_resource_defaults` 只在对应字段没有被映射时补默认值。
- `response_mapping` 和 `response_defaults` 仍用于订单自身字段；二者可与资源映射同时使用。
- 映射采用显式白名单，不会把供应商原始响应整体复制到 attributes。敏感字段只有在明确映射时才会返回；调用方应保护结果，日志不得输出凭证或完整资源响应。
- 数组可以为空，表示本次响应尚未提供资源。异步受理状态应按供应商语义映射为 `accepted` 或 `provisioning`，不能伪装成 `fulfilled`。

如果购买接口只返回任务编号而没有资源数组，先映射订单 ID/状态。后续资源信息需要调用方在合适时机使用已配置的 `resource_get` 工作流查询；当前 Runtime 不内置轮询、等待或后台任务。只有供应商真实支持查询 API 时才创建相应工作流。

## 资源详情补充查询（enrichments）

资源查询主 API 返回基础信息后，可在 `resource_get` 中声明 `enrichments`，按顺序执行额外只读 API，并将各自映射的集合合并到同一个 Resource。它不是任意工作流引擎：只允许在资源查询中使用，只执行显式声明的只读请求，不支持循环、条件、脚本或写操作。

```yaml
enrichments:
  - method: GET
    path: /
    rpc_action: DescribeDisks
    rpc_version: "2014-05-26"
    query_mapping:
      RegionId: resource.attributes.region
      InstanceId: resource_id
    response_collection_path: Disks.Disk
    response_item_mapping:
      id: DiskId
      status: Status
      attributes.size_gib: Size
    target_path: attributes.disks
```

- `method`、`path`、`query_mapping` 描述额外只读 API 请求；认证默认继承主 `resource_get`，也可单独指定 `auth_profile`。
- `rpc_action` / `rpc_version` 仅在所用认证为 `alibaba_rpc` 时使用。
- 查询映射的来源路径可读取 `resource_id` 和主查询映射后的 `resource.*` 字段。`query_templates` 可用同样的只读路径占位符生成查询参数字符串，适用于供应商要求 JSON 数组等序列化参数的场景；它不执行表达式或代码。
- 响应必须通过 `response_collection_path` 指定数组，并通过 `response_item_mapping` 显式白名单映射；每个集合项必须映射通用 `id`。
- `target_path` 指定合并到资源对象的位置，例如 `attributes.disks`。不同补充查询应使用不同目标路径。
- 补充查询失败时，整个资源查询返回错误，不会静默返回缺少部分信息的结果。
- 所有补充查询受同一 API 主机白名单、超时、响应大小限制和凭证保护约束。
