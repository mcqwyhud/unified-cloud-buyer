# AI 供应商配置生成指南

本文档供 AI 助手根据供应商官方资料生成统一云商配置。AI 生成内容一律视为草稿，必须通过配置校验、模拟测试和维护者审核后才能用于真实采购。

## 1. 必读资料

1. README.md、ARCHITECTURE.md、SECURITY.md。
2. PROVIDER_FORMAT.md、CAPABILITY_SYSTEM.md、TOOL_CONTRACT.md。
3. 当前运行时实现：internal/providerconfig、internal/providerhttp、internal/providerruntime、internal/catalog。
4. 供应商官方 API 文档和官方 OpenAPI 文件。

WORKFLOW_DSL.md 是后续完整工作流的设计提案，不代表当前运行时支持其中全部步骤、CEL 或控制流。只生成当前代码实际支持的 provider.yaml / products.yaml 字段。

## 2. 证据规则

只记录官方资料明确支持的事实：
- API 基础地址、环境、认证方式及权限。
- 商品列表、商品 ID、变体 ID、可用性和资源属性。
- 创建订单、查询订单、查询资源、续费接口。
- 请求参数、响应字段、状态含义、错误语义。
- 价格和续费周期的计费口径。
- 限流、超时和幂等支持情况。

记录官方来源 URL、文档版本和查阅日期。未知字段保持未知，不根据营销名称猜测规格，不编造接口、SKU、认证参数或状态含义。

## 3. 统一目录

所有运行时 YAML 必须放在仓库根目录 config/：

```text
config/
  capabilities/
    <capability>.yaml
  providers/
    <provider-id>/
      provider.yaml
      products.yaml
      workflows/   # 当前预留，运行时不执行
```

不得在仓库根目录创建 providers/，也不得按 VPS、住宅 IP 等类别创建独立执行器或配置根目录。

## 4. 当前支持的 provider.yaml

顶层使用 schema_version: "1"、provider、api、auth_profiles、operations。

每个 operation 只能是一个受限 HTTP 请求：
- effect：read/write/destructive。
- method/path：由配置定义，调用方不能覆盖。
- auth_profile：引用环境变量 Bearer Token。
- query_mapping：GET 查询参数名映射到输入点路径。
- request_mapping：请求 JSON 目标字段映射到输入点路径。
- response_mapping：统一输出字段映射到供应商响应点路径。
- response_collection_path + response_item_mapping：映射商品列表为 offers。
- success_status / definitive_failure_status：必须有供应商文档依据。

点路径仅支持普通对象字段，不支持 CEL、数组遍历、动态 URL、任意脚本或 Shell。缺少映射字段时应报错，不得猜默认值。写请求未被明确拒绝时必须按 result_unknown 处理。

当前 Provider Adapter 使用统一 JSON 结构：
- discover：返回 `{"offers":[...]}`，或通过 response_collection_path 映射。
- purchase：返回统一 Order 字段。
- resource_get：返回统一 Resource 字段。
- renew：返回统一 Renewal 字段。

若供应商响应需要多步骤认证、分页、异步轮询、复杂条件分支或其他当前不支持的行为，停止生成可执行配置，列出能力缺口；不得自行扩展 YAML 语法。

## 5. products.yaml 与 Capability

products.yaml 使用 schema_version: "1" 和 products 列表。每个商品至少声明：
- id：供应商商品/变体 ID，必须与 discover 返回的 product_id 一致。
- category：标准分类 ID。
- name：人类可读名称。
- capabilities：能力 ID、版本及 attributes。

能力文件放在 config/capabilities/，当前 v1 支持属性类型、required 和 string enum。它不是完整 JSON Schema；不支持复杂跨字段规则或单位转换。商品属性必须通过 Registry 校验。

供应商商品映射不能把未证实字段填入标准能力。不要将供应商营销标签直接当成标准属性。

## 6. 校验与测试

在仓库根目录运行：

```sh
go test ./...
buyer providers validate
buyer providers list
```

providers validate 会加载所有 provider.yaml、Capability Registry 和 products.yaml。它不发起真实供应商请求，也不代表 API 集成已验证。

使用 httptest/Fake Provider 编写模拟测试，覆盖商品列表和响应映射、未知商品 ID、缺失字段和错误类型、订单创建成功/明确拒绝/结果未知、资源查询/续费/有效期映射、主机白名单/超时/响应体限制/认证失败。

不得在测试中创建真实付费订单，除非用户单独明确授权并提供沙箱。

## 7. 交付要求

AI 应交付：
1. 官方来源与查阅日期。
2. 已核实 API 端点和字段映射。
3. config/providers/<id>/provider.yaml。
4. config/providers/<id>/products.yaml。
5. 如有新标准能力，提交 config/capabilities/<id>.yaml。
6. 模拟测试及实际执行结果。
7. 当前运行时不支持的接口行为和未解决问题。

没有实际运行测试时不得声称通过；没有官方依据和受控沙箱验收时不得声称生产可用。
