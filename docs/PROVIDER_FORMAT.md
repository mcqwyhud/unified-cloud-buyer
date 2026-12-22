# 供应商定义格式（提案）

> 本文描述的是计划采用的格式，并非已经定稿或实现的 Schema。不要将下方示例视为可直接用于生产的配置。在供应商配置包稳定之前，必须先对 JSON Schema 和解释器契约进行版本化。

## 1. 目录结构

```text
providers/<provider-id>/
  provider.yaml
  products.yaml
  workflows/
    authentication.yaml
    product-list.yaml
    stock-check.yaml
    create-order.yaml
    order-query.yaml
    resource-query.yaml
```

供应商身份信息、商品目录映射和可执行工作流描述应彼此分离。

## 2. provider.yaml

用于描述供应商元信息和通用 API 设置：

```yaml
schema_version: "0.1"
provider:
  id: "example-vps"
  name: "示例 VPS 供应商"
  website: "https://provider.example"
api:
  base_url: "https://api.provider.example"
  allowed_hosts:
    - "api.provider.example"
  default_timeout: "15s"
authentication:
  workflow: "workflows/authentication.yaml"
  secret_refs:
    api_token: "env:EXAMPLE_VPS_API_TOKEN"
workflows:
  product_list: "workflows/product-list.yaml"
  stock_check: "workflows/stock-check.yaml"
  create_order: "workflows/create-order.yaml"
  order_query: "workflows/order-query.yaml"
  resource_query: "workflows/resource-query.yaml"
```

示例域名仅用于文档说明。实际接入时，必须替换为经核实的供应商官方 API 地址。

## 3. products.yaml

将供应商商品 ID 映射到统一商品目录。此文件不负责描述 API 调用步骤。

```yaml
schema_version: "0.1"
products:
  - id: "example-basic-us"
    type: "vps"
    name: "示例美国基础型"
    provider_product_id: "sku-123"
    attributes:
      region: "us-west"
      cpu_cores: 2
      memory_mib: 2048
      storage_gib: 40
      bandwidth_gib: 1000
    pricing:
      currency: "USD"
      billing_period: "monthly"
```

属性名称必须明确单位。不能从商品名称推断币种、计费周期或资源类型。

## 4. 工作流文件

工作流使用稳定的步骤 ID 和显式跳转关系。详细的控制流、数据作用域、表达式、步骤类型和安全限制见[工作流 DSL 规范提案](WORKFLOW_DSL.md)。该提案尚未定稿，下面仅保留简化的概念示例：

```yaml
schema_version: "0.1"
workflow:
  id: "product-list"
  inputs:
    type: "object"
  start: "request_products"
  steps:
    - id: "request_products"
      type: "http_request"
      request:
        method: "GET"
        path: "/v1/products"
      timeout: "10s"
      on_success: "map_products"
      on_failure: "request_failed"

    - id: "map_products"
      type: "transform"
      # 映射语法尚未标准化。
      on_success: "return_products"

    - id: "request_failed"
      type: "return_error"

    - id: "return_products"
      type: "return"
```

该片段仅用于说明设计意图。准确字段名、表达式语法、跳转语义和步骤属性，必须以未来发布的 JSON Schema 和运行时实现为准。

## 5. 稳定标识规则

- 同一工作流内的步骤 ID 必须唯一。
- ID 面向机器，使用小写 snake_case 或 kebab-case，并且不应随展示名称变化。
- 所有跳转都必须引用步骤 ID。
- 不允许跳转到不存在的步骤。
- 起始步骤必须存在。
- 校验器应报告不可达步骤。
- 循环必须声明有限的最大迭代次数。

## 6. 计划支持的步骤类型

| 类型 | 用途 | 必须具备的安全限制 |
|---|---|---|
| http_request | 请求供应商 API | 主机白名单、超时、请求体限制 |
| condition | 根据已校验数据分支 | 受限 CEL |
| transform | 数据标准化 | 输入/输出类型约束 |
| poll | 重复查询状态 | 最大次数和总时长 |
| delay | 等待 | 最大等待时间 |
| retry | 重试安全操作 | 可重试错误白名单 |
| loop | 遍历集合 | 最大迭代次数 |
| validate | 校验数据 | 校验失败时拒绝继续 |
| return | 返回标准化结果 | 输出契约 |
| return_error | 返回类型化错误 | 密钥脱敏 |

第一版可以只实现其中一部分。遇到不支持的步骤类型时必须校验失败，不能静默忽略。

## 7. HTTP 与表达式规则

- 必须显式声明 HTTP 方法和路径。
- 将路径与配置的 base URL 解析后，必须再次执行主机白名单校验。
- 必须保持 TLS 证书验证开启。
- 重定向只能指向允许访问的主机。
- 禁止访问任意文件、本地网络、云厂商元数据服务或 Unix Socket。
- CEL 变量和函数必须有文档，并进行类型检查。
- 表达式不允许动态执行代码、调用 Shell、访问文件系统或发起任意网络请求。

## 8. 认证与密钥

使用环境变量引用等密钥引用方式。真实 Token、密码、Cookie、私钥或账户凭据不得写入供应商 YAML。日志和执行记录必须对认证头及敏感字段进行脱敏。

## 9. 校验与兼容性

加载供应商配置前，至少执行：

1. 校验 YAML 语法并拒绝重复键。
2. 根据 Schema 版本执行 JSON Schema 校验。
3. 检查引用、标识符、跳转关系和表达式类型。
4. 执行 URL 与主机访问策略校验。
5. 执行超时、重试、轮询、循环和载荷大小限制校验。
6. 使用脱敏样例或模拟服务执行供应商契约测试。

未来应在版本化目录中发布 Schema，并明确兼容性规则。在正式实现之前，供应商配置均属于实验性格式。


## 10. 工作流规范状态

工作流 DSL 的独立规范提案见 [WORKFLOW_DSL.md](WORKFLOW_DSL.md)。在该提案通过代表性供应商场景验证、正式 JSON Schema 发布且运行时实现之前，所有工作流 YAML 均为设计样例，不可用于真实采购。不得自行扩展步骤类型或表达式能力。
