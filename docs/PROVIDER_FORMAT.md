# 供应商定义格式（提案）

> 本文描述的是计划采用的格式，并非已经定稿或实现的 Schema。不要将下方示例视为可直接用于生产的配置。在供应商配置包稳定之前，必须先对 JSON Schema 和解释器契约进行版本化。

## 1. 目录结构

```text
providers/<provider-id>/
  provider.yaml
  products.yaml
  workflows/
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
  default_profile: "api"
  profiles:
    api:
      type: "bearer"
      token_secret_ref: "env:EXAMPLE_VPS_API_TOKEN"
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

工作流使用稳定的步骤 ID 和显式跳转关系。详细的控制流、数据作用域、表达式、步骤类型和安全限制见[工作流 DSL 规范提案](WORKFLOW_DSL.md)；字段级必填规则与静态校验见[工作流字段契约](WORKFLOW_CONTRACT.md)。该提案尚未定稿，下面仅保留简化的概念示例：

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
        operation: "read"
        method: "GET"
        path: "/v1/products"
        timeout: "10s"
      on_success: "map_products"
      on_failure: "request_failed"

    - id: "map_products"
      type: "transform"
      output_expr: "steps.request_products.output.body.data"
      on_success: "return_products"
      on_failure: "mapping_failed"

    - id: "mapping_failed"
      type: "fail"
      code: "PROVIDER_RESPONSE_MAPPING_FAILED"
      message: "供应商商品响应映射失败"

    - id: "request_failed"
      type: "fail"
      code: "PROVIDER_REQUEST_FAILED"
      message: "供应商商品查询失败"

    - id: "return_products"
      type: "return"
      output_expr: "steps.map_products.output"
```

该片段仅用于说明设计意图。准确字段名、表达式语法、跳转语义和步骤属性，必须以未来发布的 JSON Schema 和运行时实现为准。

## 5. 工作流控制流与步骤类型

步骤 ID、显式跳转、可达性检查和第一版允许的步骤类型，以 [WORKFLOW_DSL.md](WORKFLOW_DSL.md) 为准。不得使用 DSL 提案未支持的步骤类型。循环、轮询和重试不能通过普通 YAML 跳转自行拼装。

## 6. HTTP、认证与分页

HTTP 请求必须使用相对路径，并由运行时校验最终目标地址。认证通过 provider 中的 profile 声明，工作流引用 profile；Secret 不得进入表达式或步骤输出。分页由 HTTP 请求的受限分页能力执行，只允许只读请求并设置硬上限。

认证 profile、Secret 引用、OAuth Token 生命周期、分页策略及异步订单恢复语义详见 [AUTH_PAGINATION_ORDERS.md](AUTH_PAGINATION_ORDERS.md)。

## 7. 供应商配置安全约束

- 不允许在工作流中声明任意完整 URL。
- 不允许 YAML 覆盖运行时保留的认证请求头。
- 不允许把 API Key 放在 URL query 中。
- 不允许工作流访问 Secret 原文或任意环境变量。
- 每个 HTTP 请求必须声明 operation；分页仅用于 read，且必须设置页数、条目数和总请求预算。write/destructive 必须配置独立的 on_unknown 结果路径。
- 不允许对创建订单等有副作用请求自动重放。

## 8. 校验与兼容性

加载供应商配置前，至少执行：

1. 校验 YAML 语法并拒绝重复键。
2. 根据 Schema 版本执行 JSON Schema 校验。
3. 检查引用、标识符、跳转关系和表达式类型。
4. 执行 URL 与主机访问策略校验。
5. 执行超时、重试、轮询、循环和载荷大小限制校验。
6. 使用脱敏样例或模拟服务执行供应商契约测试。

未来应在版本化目录中发布 Schema，并明确兼容性规则。在正式实现之前，供应商配置均属于实验性格式。


## 9. MCP 适配器

MCP Server 连接配置不混入供应商 `provider.yaml`。外部 MCP Server 的连接、工具白名单、权限和能力映射见 [MCP_INTEGRATION.md](MCP_INTEGRATION.md)。MCP tools 不是工作流步骤，不能直接写入 `workflows/*.yaml`；只有经过显式契约映射并满足统一能力模型的工具，才能作为供应商适配能力使用。

## 10. 工作流规范状态

工作流 DSL 的独立规范提案见 [WORKFLOW_DSL.md](WORKFLOW_DSL.md)。在该提案通过代表性供应商场景验证、正式 JSON Schema 发布且运行时实现之前，所有工作流 YAML 均为设计样例，不可用于真实采购。不得自行扩展步骤类型或表达式能力。
