# 供应商配置格式（当前版本）

本文档描述当前加载器与 HTTP Adapter 实际支持的 provider.yaml 格式。所有 YAML 必须放在 `config/` 目录中。未知字段会被拒绝。

## Provider 示例

```yaml
schema_version: "1"
provider:
  id: demo
  name: Demo
  categories: [compute.virtual-machine]
  max_quantity: 1
api:
  base_url: https://api.example.com/v1
  allowed_hosts: [api.example.com]
  timeout: 30s
auth_profiles:
  main:
    type: bearer_env
    token_env: DEMO_API_TOKEN
operations:
  discover:
    effect: read
    method: GET
    path: /plans
    auth_profile: main
  purchase:
    effect: write
    method: POST
    path: /instances
    auth_profile: main
    success_status: [200, 201, 202]
    definitive_failure_status: [400, 401, 403, 404, 409, 422]
```

## 全局约束

- schema_version 当前为字符串 `"1"`。
- Provider ID 为小写 slug；API base_url 必须为绝对 HTTPS URL。HTTP 仅允许 loopback 测试。
- allowed_hosts 必须显式包含 base_url 主机；请求重定向不自动跟随。
- API timeout 必须大于 0 且不超过 2 分钟；响应体默认最多 2 MiB，配置值不超过 16 MiB。
- 认证 Secret 只能通过环境变量注入，不能写入 YAML。
- 认证类型：`bearer_env`、`basic_env`、`api_key_env`。API Key 位置支持 header/query/form。
- Operation effect：`read`、`write`、`destructive`。read 仅 GET；write 支持 POST/PUT/PATCH；destructive 支持 DELETE/POST。
- write/destructive 默认 2xx 成功；仅显式列出的 4xx 视为确定拒绝。传输错误、超时及其他不确定响应进入 result_unknown。
- Path 必须是相对路径；拒绝路径穿越。Path 占位符必须通过 path_parameters 显式映射。

## Operation 字段

| 字段 | 用途 |
|---|---|
| effect / method / path | 操作副作用、HTTP 方法和相对路径 |
| path_parameters | URL 路径占位符到输入点路径的映射 |
| query_mapping | GET 查询参数到输入点路径的映射 |
| header_mapping | 请求 Header 到输入点路径的映射；受保护 Header 不可覆盖 |
| request_format | json（默认）、form、xml |
| response_format | json（默认）、xml |
| xml_root | XML 请求根元素 |
| request_mapping | 必填请求体字段映射；源路径缺失时报错 |
| optional_request_mapping | 可选请求体字段映射；源路径缺失时跳过该字段 |
| response_mapping | 统一输出字段到供应商响应字段的映射 |
| response_defaults | 响应缺失字段时补充的静态默认值 |
| response_collection_path | 从列表响应提取集合的点路径 |
| response_item_mapping | 集合每个元素的字段映射 |
| response_item_defaults | 列表元素缺失字段时的静态默认值 |
| success_status | 写操作成功状态码 |
| definitive_failure_status | 明确拒绝的 4xx 状态码 |
| auth_profile | 引用认证配置 |
| timeout / max_response_bytes | 操作级超时和响应体上限 |

字段映射只支持安全点路径，不支持 CEL、数组遍历、条件表达式、脚本或任意 URL。请求体映射保留 JSON 原生类型（字符串、数字、布尔、数组、对象和 null）；可选字段应放入 `optional_request_mapping`，缺失时直接省略，不会自动填入空字符串或 null。必填与可选映射不能使用相同目标字段。Form 不支持对象数组；XML 是基础对象编解码，不是任意 XML 模板系统。

## 统一操作名称

Adapter 识别以下操作名：

- `discover`：读取并映射 Offer 集合。
- `purchase`：提交新购。
- `resource_get`：读取单个 Resource。
- `renew`：续费已有 Resource。
- `release`：破坏性释放已有 Resource，必须使用 `effect: destructive`。

供应商可不声明不支持的操作。Vultr 的 `release` 使用 DELETE 并以 HTTP 204 确认成功；不要将 stop/halt 映射为 release。

## 不属于当前能力的设计

当前不执行 Workflow DAG、CEL、通用分页 DSL、异步轮询工作流、OAuth 自动换 Token、HMAC 或 AWS SigV4。只有真实 API 接入需求证明必要时，才评估最小通用扩展。
