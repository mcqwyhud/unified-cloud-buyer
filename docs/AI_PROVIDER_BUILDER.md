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

仅使用供应商官方 API 文档、官方 OpenAPI/Swagger 或官方示例。逐项确认：

- API Base URL、认证方式和必要请求头
- API 主机名及允许访问的主机
- HTTP 方法、路径、路径参数、Query 参数
- 请求体结构、字段类型、必填条件和可选字段
- 成功状态码、错误状态码和响应 JSON 路径
- 资源 ID 的类型及其创建、查询、续费、释放生命周期
- 异步创建/删除语义、状态查询方式、幂等性和前置条件
- 分页、区域、商品目录等影响 discover 的规则

不要只看 API 的 happy path。特别核实释放是否要求先停止资源、是否会连带删除磁盘/快照，以及异步操作如何确认最终状态。

### 2. 对照当前 Runtime 能力

先检查当前实现是否支持所需的认证、请求参数、模板占位符、响应映射和状态语义。

可配置的内容优先写配置：

- 一次 HTTP 调用：一个 workflow YAML；只读 API 可以使用 GET 或 POST，POST 只读请求通过 body_file 配置请求体
- 任意命名的只读工作流（如 list、balance、status）由统一 `provider.call` 工具按工作流名称执行，不为每种只读操作增加 Go 分支
- 通用调用输入放在 `input` 对象中；query_mapping、path_parameters、header_mapping 和 body_file 占位符使用 `input.*` 路径
- 响应数组通过 response_collection_path 提取，并用 response_collection_name 指定返回 JSON 的集合字段名
- 请求体：独立的 JSON 模板文件，通过 body_file 引用
- API 字段与统一输入/输出字段的差异：通过 mapping 和 defaults 表达
- 可选请求字段：使用可选占位符，缺失时省略字段
- 未提供某项能力的供应商操作：不创建对应 workflow 文件

**禁止为了某个供应商增加专属 Go 分支、硬编码供应商名称或专属请求结构。**

如果现有 Runtime 无法表达某个 API：
1. 先确认这不是配置映射或模板即可解决的问题。
2. 写明官方 API 的具体要求、当前缺失能力和受影响操作。
3. 判断该能力是否能被其他供应商复用。
4. 只提出最小、通用的 Runtime 扩展，不引入脚本引擎、表达式语言、DAG 或常驻服务。
5. 在通用能力实现并测试前，不要生成看似可执行但语义不正确的配置。

### 3. 生成供应商目录

目标目录：

```text
config/providers/<provider-id-or-localized-name>/
├── provider.yaml
├── products.yaml                 # 确有静态商品数据时才创建
└── workflows/
    ├── discover.yaml
    ├── purchase.yaml
    ├── resource_get.yaml
    ├── renew.yaml
    ├── release.yaml
    └── templates/
        └── purchase.json
```

以上操作文件均为可选项。**文件存在即表示配置了该操作；文件不存在即表示不支持该操作。** 不要创建空文件，也不要猜测端点。

目录可使用供应商中文名；provider.id 仍使用稳定的小写英文标识，并用于凭证映射。provider.yaml 只保存供应商身份、API 基础设置、允许访问的主机和凭证引用。真实凭证统一放在 config/credentials.yaml，provider.yaml、workflow 和模板中禁止写入密钥。HTTP 方法、路径、请求/响应映射放在对应 workflow 中。复杂请求体放在 templates 目录中。

每个 workflow 只描述一次 HTTP API 调用，不要把多个 API 步骤伪装成一个 workflow。

当前 Runtime 支持通用 `headers` 认证：在 `config/credentials.yaml` 的凭证条目中配置 `headers` 映射，工作流引用 `type: headers` 的认证配置即可注入多项自定义请求头；不得将凭证值放入 YAML 工作流。还支持可配置的 `success_response.path` / `equals` 检查 JSON 业务成功码，避免 HTTP 200 被误判为业务成功。当前 Runtime 额外支持通用 `alibaba_rpc` 认证：通过 `access_key_id` / `access_key_secret` 凭证和每个操作的 `rpc_action` / `rpc_version` 配置完成 HMAC-SHA1 签名。阿里云 ECS 可作为 RPC 签名配置示例；不得把签名实现写成供应商专属业务分支。

## 4. 模板规则

- `{{request.requirements.region}}`：必填路径，缺失时报错。
- `{{request.parameters.user_data?}}`：可选路径，缺失时省略所在 JSON 对象字段。
- 供应商购买接口要求选择的任何产品选项或规格，都必须作为供应商自定义请求参数放在 `request.parameters`，再由模板占位符引用；不得在 Go 代码中增加产品类型、计费方式、独享/共享、带宽或其他业务字段分支。
- 必填参数使用普通占位符（不带 `?`），可选参数使用带 `?` 的占位符。参数名称、API 字段名和值均以供应商官方文档为准；不要把某个供应商的参数提升为全局固定字段。
- 当前校验只保证必填占位符存在并按原生 JSON 类型渲染，不会自动校验供应商自定义枚举值。只有在现有通用配置能力已支持时才配置额外约束；否则如实记录 API 约束，不新增供应商专属校验代码。
- 完整占位符保留原生 JSON 类型，包括字符串、数字、布尔、数组、对象和 null。
- 可选占位符暂不允许用于数组元素。
- 模板文件必须保持合法 JSON，因此完整占位符在文件中写作 JSON 字符串（例如 `"days": "{{request.parameters.days}}"`）；渲染器会保留占位符对应值的原生 JSON 类型，最终发送数字而不是字符串。
- 不写脚本、表达式、函数、动态 URL 或运行时代码。
- 不要把 API Key、Secret、Cookie 或真实用户数据写进配置。
- 不要在模板中虚构空值、默认成功或可续费状态。

### 5. 生命周期和安全语义

- discover 只返回官方 API 能确认的商品/规格信息，不得虚构价格、库存或可用性。
- purchase 的成功状态必须依据官方 HTTP 状态码和响应语义；异步受理不等于资源已就绪。
- resource_get 应使用供应商真实资源 ID，并准确映射状态。
- renew 只有在官方 API 确实支持续费时才创建。
- release 必须表示真正释放/删除资源；停止、关机、暂停不等于释放。
- 如果删除要求资源先停止，而当前工具没有 stop 操作，不得把 release 配置成一个必然失败的请求；应在交付说明中指出限制，并等待通用生命周期能力决策。
- 如果释放默认保留磁盘、快照或备份，必须明确说明；不要擅自删除用户未要求删除的数据。
- 仅把官方明确说明为确定拒绝的 4xx 状态放入 definitive_failure_status。
- 写请求超时、连接中断或响应不确定时必须保留未知结果语义，不得自动重放。
- 仅按官方文档配置必要的 allowed_hosts。

### 6. 生成后验证

执行：

```sh
go test ./...
go run ./cmd/ust providers validate
go run ./cmd/ust providers list
```

如果某个命令在当前版本不存在，先检查 CLI 实际命令，不要伪造验证结果。配置验证通过只证明配置可被当前程序加载，不代表 API 真实可用。

如有真实测试账户和授权，再单独执行真实 API 测试；没有凭据时不得声称完成端到端验证。真实测试应避免误购、误删和产生费用。

## 已验证的配置驱动案例：UpCloud

UpCloud 和阿里云 ECS 已作为配置驱动接入案例。其供应商目录通过 provider.yaml、discover/purchase/resource_get/release workflow 和 purchase JSON 模板描述 API；新增该供应商没有增加生产 Go Runtime 代码。

该案例也验证了边界必须如实记录：
- UpCloud 删除服务器要求服务器先处于 stopped 状态；当前没有独立 stop workflow，因此不能把“任意状态均可释放”当作已支持。
- 删除服务器默认不会一并删除附属存储；服务器释放不等于磁盘/备份清理。
- 未接入价格 API 时，不得声称 discover 返回价格。
- 未确认官方请求字段时，不得擅自把 user_data 塞进请求体。
- 配置校验和单元测试不等于使用真实账户完成购买与释放。

UpCloud 配置可作为结构参考，但新供应商必须重新核对其自己的官方文档，不得直接复制端点、字段或生命周期假设。

## 交付说明

交付时必须列出：

1. 官方文档来源（链接）及核对过的 API。
2. 新增/修改的配置文件。
3. 所需凭证文件字段和认证方式（不得要求 API 密钥环境变量）。
4. 已配置的操作，以及未配置的操作和原因。
5. 重要生命周期前置条件、异步语义和数据保留行为。
6. 当前 Runtime 未覆盖的 API 能力。
7. 实际执行过的测试及结果。
8. 是否使用真实账户完成端到端验证；没有则明确写“未验证”。

**最终原则：先配置，后扩展；先通用能力，后供应商接入。新增供应商不应默认意味着修改 Go 代码。**


## 购买响应资源映射（必须遵守）

- 如果响应包含一个或多个资源对象，使用 `response_resources_path` 指向资源数组，并通过 `response_resource_mapping` 映射通用 Resource 字段。
- 产品专属字段一律映射到 `attributes.<任意配置字段名>`，不得增加 Go 结构字段或产品类型判断。
- 只映射官方响应中确实存在的字段；采用显式白名单，不要把完整原始响应无差别放入 attributes。
- 如果购买接口只返回任务编号，订单状态应按官方语义设为 accepted/provisioning；不能声称资源已交付。若有官方任务/资源查询 API，再单独配置查询 workflow。当前不支持自动轮询。
- 可映射多个资源；不得假设一笔订单只对应一个资源。
- 配置校验、Mock 响应映射测试和真实账户端到端测试必须分别说明。
