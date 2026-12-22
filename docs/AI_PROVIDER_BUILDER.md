# AI 供应商配置生成规范

目标：AI 阅读供应商官方 API 文档或 OpenAPI，将其转换为本项目的 YAML 和 JSON 请求体模板。**新增供应商原则上只新增配置文件，不新增供应商专属 Go 代码。**

## 必须先阅读

- docs/PROVIDER_FORMAT.md
- docs/TOOL_CONTRACT.md
- docs/RESOURCE_LIFECYCLE.md
- docs/SECURITY.md
- 相关 Go 配置加载器、HTTP Runtime 和测试

代码与文档冲突时，以实际代码和测试为准，并报告差异。

## 转换步骤

1. 仅使用供应商官方 API 文档、官方 OpenAPI/Swagger 或官方示例。
2. 确认认证、Base URL、主机、HTTP 方法、路径、参数、请求体、响应结构和状态码。
3. 对每个真实支持的操作创建一个独立 YAML：discover.yaml、purchase.yaml、resource_get.yaml、renew.yaml、release.yaml。
4. 请求体较复杂或存在参数时，放入 workflows/templates/*.json，由 workflow 的 body_file 引用。
5. 不支持的操作不创建文件。不得为了目录完整而生成空文件或猜测端点。
6. 生成配置后执行格式校验和测试。

## 目标目录

\`\`\`text
config/providers/<provider-id>/
├── provider.yaml
├── products.yaml
└── workflows/
    ├── <operation>.yaml
    └── templates/
        └── <operation>.json
\`\`\`

provider.yaml 只写供应商信息、API 设置和认证。操作 HTTP 定义放入各自的 workflow YAML。请求体模板通过占位符引用统一输入对象。

## 模板规则

- {{request.requirements.region}}：必填路径，缺失报错。
- {{request.parameters.user_data?}}：可选路径，缺失时省略所在 JSON 对象字段。
- 完整占位符保留原生 JSON 类型，不要给占位符手工指定字符串类型。
- 不写脚本、表达式、函数或运行时代码。
- 不要把 API Key、Secret、Cookie 或真实用户数据写进配置。
- 不要在模板中虚构空值、默认成功或可续费状态。

## 安全和语义

- 仅按官方文档配置必要的 allowed_hosts。
- 资源删除必须明确是不可逆释放；停止、关机、暂停不等于释放。
- 只把官方明确说明为确定拒绝的 4xx 状态放入 definitive_failure_status。
- 写请求超时、连接中断或响应不确定时必须保留未知结果语义，不得自动重放。
- 不得猜测续费、释放、异步状态查询或幂等行为。
- 如果 API 需要当前 Runtime 不支持的认证/签名/分页/多步骤能力，停止生成可执行配置，先报告所需的最小通用 Runtime 扩展；不写供应商专属代码绕过限制。

## 验证与交付

\`\`\`sh
go test ./...
go run ./cmd/buyer providers validate
go run ./cmd/buyer providers list
\`\`\`

交付说明必须列出官方文档来源、生成文件、所需环境变量、支持和不支持的操作、未覆盖的 API 能力、执行过的测试，以及是否经过真实账户端到端验证。配置校验通过不等于真实 API 已验证。
