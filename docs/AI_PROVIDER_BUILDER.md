# AI 供应商配置生成规范

目标：AI 阅读供应商官方 API 文档或 OpenAPI，将其转换为本项目的 YAML 和 JSON 请求体模板。**新增供应商原则上只新增配置文件，不新增供应商专属 Go 代码。**

核心判断：先判断现有通用 Runtime 能否表达供应商 API，再生成配置。不要因为某个供应商的 API 形状不同，就直接写供应商专属代码；只有确实缺少可复用的通用能力时，才提出最小 Runtime 扩展。

## 必须先阅读

- docs/PROVIDER_FORMAT.md
- docs/TOOL_CONTRACT.md
- docs/RESOURCE_LIFECYCLE.md
- docs/SECURITY.md
- 相关 Go 配置加载器、模板渲染器、HTTP Runtime、响应解析器和测试

代码与文档冲突时，以实际代码和测试为准，并报告差异。不要假设文档列出的能力一定已在当前版本实现。

## 工作流程

### 1. 阅读官方 API

仅使用供应商官方 API 文档、官方 OpenAPI/Swagger 或官方示例。逐项确认 API Base URL、认证方式、请求头、HTTP 方法、路径/Query 参数、请求体字段及类型、成功/错误状态、资源 ID、生命周期、异步语义、幂等性、分页和目录发现规则。

不要只看 happy path。特别核实释放是否要求先停止资源、是否连带删除磁盘/快照，以及异步操作如何确认最终状态。

### 2. 对照当前 Runtime 能力

先检查当前实现是否支持所需认证、请求参数、模板占位符、响应映射和状态语义。

- 一次 HTTP 调用对应一个 workflow YAML。
- 只读 API 支持 GET 或 POST；POST 只读请求通过 body_file 配置请求体。
- 任意命名的只读工作流（如 list、balance、status）由统一 provider.call 按工作流名称执行。
- 通用调用输入放在 input 对象中；映射路径使用 input.*。
- 响应数组通过 response_collection_path 提取，并可用 response_collection_name 指定返回集合字段名。
- 请求体通过独立 JSON 模板 body_file 表达。
- API 字段与统一字段差异通过 mapping/defaults 表达。
- 可选请求字段使用可选占位符，缺失时省略对象字段。
- 不支持的供应商操作不创建对应 workflow 文件。

如果现有 Runtime 无法表达某个 API，先说明官方 API 要求、当前缺失能力及可复用范围；只提出最小通用 Runtime 扩展，不引入脚本引擎、表达式语言、DAG 或常驻服务。

### 3. 生成供应商目录

```text
config/providers/<provider-id-or-localized-name>/
├── provider.yaml
└── workflows/
    ├── discover.yaml
    ├── purchase.yaml
    ├── resource_get.yaml
    ├── renew.yaml
    ├── release.yaml
    └── templates/
        └── purchase.json
```

以上操作文件均为可选项。文件存在即表示配置了该操作；文件不存在即表示不支持。不要创建空文件或猜测端点。

目录可使用供应商中文名；provider.id 使用稳定的小写英文标识，并用于凭证映射。真实凭证统一放在 config/credentials.yaml，provider.yaml、workflow 和模板中禁止写入密钥。

当前 Runtime 支持 bearer、api_key、basic、headers 和通用 alibaba_rpc（RPC HMAC-SHA1）认证。headers 凭证值放在 credentials.yaml 的 headers 映射；阿里云 RPC 使用 access_key_id/access_key_secret，并在各操作配置 rpc_action/rpc_version。签名由 Runtime 完成。

每个 workflow 只描述一次 HTTP API 调用，不要把多个 API 步骤伪装成一个 workflow。

## 3.1 声明工作流输入 Schema

凡是需要调用方提供参数的工作流，必须在对应的 `workflows/<operation>.yaml` 中声明 `input_schema`。Schema 是工作流输入契约，不是供应商专属代码；UST、总控、MCP 或其他调用方都可以独立读取。

`input_schema` 描述传给 `provider.call` 的整个 `input` JSON 对象。Discover 模板使用 `request.parameters.*` 时，Schema 应在根对象的 `properties.parameters` 下声明这些参数；使用 `request.requirements.*` 时，则在 `properties.requirements` 下声明。不要把模板内部路径误写成 Schema 根字段。

示例：

```yaml
effect: read
method: POST
path: /offers
body_file: workflows/templates/discover.json
input_schema:
  type: object
  properties:
    parameters:
      type: object
      properties:
        region:
          type: string
          title: 地域
          description: 官方 API 要求的地域标识。
        days:
          type: integer
          title: 使用天数
          minimum: 1
          default: 30
      required: [region]
      additionalProperties: false
  required: [parameters]
  additionalProperties: false
```

UST 当前支持的 Schema 关键字：`type`（object、array、string、integer、number、boolean）、`title`、`description`、`default`、`enum`、`properties`、`required`、`additionalProperties`（布尔值）、`minimum`、`maximum`、`minLength`、`maxLength`、`minItems`、`maxItems`、`items` 和扩展展示标记 `advanced`（布尔值）。

- 只根据官方文档声明参数类型、必填项、默认值、枚举和范围；文档没有说明时不得猜测。
- `default` 是调用方可展示的默认建议，UST 不会擅自把它注入实际请求。
- `advanced: true` 仅是调用方可选使用的展示提示，不改变执行语义。
- 若字段类型或取值不明确，先不声明该字段的强类型约束，并在交付说明中标记待确认；不得用猜测的 enum 或类型误导调用方。
- v1 不支持 `$ref`、`oneOf`、`anyOf`、脚本表达式或动态选项查询。需要动态选项时先报告需求，不得伪造静态选项。
- 已有工作流可以暂时不声明 Schema；这种旧配置仍可执行，但调用方会收到 `schema_available: false`，不能把缺少 Schema 当成空参数契约。

查询方式：

```json
{
  "provider_id": "example",
  "operation": "discover"
}
```

将上述 JSON 作为 `ust tool provider.schema request.json` 的输入。返回值包含 `provider_id`、`operation`、`schema_version`、`schema_available` 和 `input_schema`。Schema 缺失时 `input_schema` 为 null。实际执行仍使用 `provider.call`；UST 会在发起 HTTP 请求前按声明的 Schema 校验输入。

## 4. 模板规则

- {{request.requirements.region}}：必填路径，缺失时报错。
- {{request.parameters.user_data?}}：可选路径，缺失时省略所在 JSON 对象字段。
- 供应商购买接口要求的产品选项、规格等作为 request.parameters 中的供应商自定义参数，由模板引用。
- 普通占位符必填；带 ? 的占位符可选。
- 模板占位符校验保证必填路径存在并保留 JSON 原生类型；只有在 input_schema 中显式声明的 enum、类型和范围才会由 UST 校验，UST 不会从模板或字段名称推断供应商专属规则。
- 可选占位符暂不允许用于数组元素。
- 模板必须是合法 JSON；不执行脚本、表达式、函数或动态 URL。
- 不要把 API Key、Secret、Cookie 或真实用户数据写进配置。

## 5. 生命周期和安全语义

- discover 只返回官方 API 能确认的商品/规格信息，不得虚构价格、库存或可用性。
- purchase 的成功状态必须依据官方 HTTP 状态码和响应语义；异步受理不等于资源已就绪。
- resource_get 应使用真实资源 ID，并准确映射状态。
- renew 只有在官方 API 确实支持续费时才创建。
- release 必须表示真正释放/删除资源；停止、关机、暂停不等于释放。
- 如果删除要求资源先停止，而当前工具没有 stop 操作，不得声称可在任意状态下释放。
- 如果释放默认保留磁盘、快照或备份，必须明确说明。
- 仅把官方明确说明为确定拒绝的状态放入 definitive_failure_status。
- 写请求超时、连接中断或响应不确定时保留未知结果语义，不自动重放。
- 仅按官方文档配置必要的 allowed_hosts。

## 6. 生成后验证

```sh
go test ./...
go run ./cmd/ust providers validate
go run ./cmd/ust providers list
```

配置验证通过只证明配置可被当前程序加载，不代表 API 真实可用。真实测试需有明确授权，避免误购、误删和产生费用。

## 已配置驱动案例

当前仓库包含 Vultr、UpCloud、阿里云 ECS、OnesProxy、Rainproxy 等配置驱动案例。UpCloud discover 已通过 offer_enrichments 调用官方价格 API，按调用方提供的 zone 补充小时价格；因此不要沿用旧文档中“UpCloud Offer 不包含价格”的描述。UpCloud 删除服务器要求先停止，且默认保留附属存储。阿里云 ECS 通过通用 alibaba_rpc 认证及 enrichments 查询实例、操作系统和磁盘信息。

这些配置案例不代表已完成真实账户端到端验证。新供应商必须重新核对自己的官方文档，不得直接复制端点、字段或生命周期假设。

## 交付说明

交付时列出官方文档来源、修改的配置文件、凭证字段、已配置/未配置操作、生命周期限制、Runtime 未覆盖能力、实际测试结果，以及是否完成真实账户端到端验证。未完成时明确写“未验证”。

**最终原则：先配置，后扩展；先通用能力，后供应商接入。**
