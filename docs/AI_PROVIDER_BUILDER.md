# AI 供应商 YAML 生成教程

目标：依据项目当前代码与供应商官方 API 文档生成配置草稿，不编写供应商专用 Go 业务分支。

## 必读资料

- README.md、docs/ARCHITECTURE.md、docs/SECURITY.md
- docs/PROVIDER_FORMAT.md、docs/CAPABILITY_SYSTEM.md
- docs/TOOL_CONTRACT.md、docs/RESOURCE_LIFECYCLE.md
- docs/SUPPORTED_PROVIDERS.md
- internal/providerconfig、internal/providerhttp、internal/providerruntime、internal/catalog、internal/purchase 的实际实现与测试

若文档与代码不一致，以当前代码和测试为准，并将差异列入交付说明。

## 官方证据

只使用供应商官方 API 文档、OpenAPI 或官方示例。逐项确认认证、HTTP 方法、路径、参数、请求/响应结构、状态码、分页、异步行为、幂等能力和资源生命周期语义。不得猜测购买、续费、删除端点。

不要向 AI 提供真实 API Key、Secret、密码、Cookie 或私有客户数据。凭证只通过运行时支持的环境变量注入。

## 当前 Runtime 能力

- HTTPS API、显式主机白名单、超时、响应体大小限制。
- JSON / Form / XML 基础请求编码；JSON / XML 响应解码。
- Bearer、Basic、API Key（Header / Query / Form）环境变量认证。
- Path 参数、Query、Header、JSON/Form Body 的受限字段映射；请求体支持必填 `request_mapping` 与缺失即省略的 `optional_request_mapping`，并保留 JSON 原生类型。
- 响应字段映射、默认值、列表 collection/item 映射。
- read、write、destructive 操作语义和成功/确定拒绝状态码分类。
- purchase、resource_get、renew、release 等统一生命周期操作（具体供应商需声明对应 YAML operation）。

## 明确不支持/不预设

- 任意 Shell、Python、JavaScript、Go 脚本。
- CEL 表达式、Workflow DAG、循环或多步骤工作流。
- 通用分页 DSL、异步轮询引擎、Webhook worker。
- OAuth 自动换 Token、HMAC、自定义签名、AWS SigV4。
- 自动 Base64、任意模板、复杂数组变换或动态目标 URL。

若官方 API 必须依赖上述能力，先停止生成可执行配置，报告最小通用扩展需求。不得创建代码不认识的 YAML 字段。

## 生成规则

所有 YAML 放在 `config/`：

```text
config/
  capabilities/<capability-id>.yaml
  providers/<provider-id>/
    provider.yaml
    products.yaml
    README.md
```

- 使用当前配置加载器接受的字段，严格校验未知字段。
- API base URL 和 allowed_hosts 只包含必要官方主机。
- requirements 放商品筛选属性；parameters 放下单专属参数。供应商下单参数中，必填项使用 `request_mapping`，非必填项使用 `optional_request_mapping`；不要为可选参数设置虚假的默认空值。
- 不把缺失字段默认成 available、成功、零价格或可续费。
- 资源删除必须配置为 destructive effect；不能把 stop 映射成 release。
- 只把官方文档明确属于确定拒绝的 4xx 放入 definitive_failure_status。
- 写请求超时、连接中断或无法确定的响应必须保持 result_unknown，不自动重放。
- 若释放成功响应是 204 No Content，配置 success_status: [204]，适配器应将空响应视为确认。

## 验证与交付

运行：

```sh
go test ./...
go run ./cmd/buyer providers validate
go run ./cmd/buyer providers list
```

增加 httptest 覆盖请求映射、响应映射、成功、确定拒绝、未知结果和安全边界。结构校验通过不代表 API 可用；Mock 通过不代表真实账户已验证。

最终交付必须说明官方来源、配置文件、环境变量、示例请求、实际执行的测试命令、未覆盖能力，以及真实 API 是否经过受控端到端验证。
