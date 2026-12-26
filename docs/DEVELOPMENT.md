# 开发进度

> 本文记录当前仓库代码与配置中可确认的能力。配置存在、自动化测试通过和真实供应商账户验证是不同层级，不能互相替代。

## 核心实现

- [x] 统一 Purchase Request、Offer、Order、Resource、Renewal、Release 领域模型。
- [x] Go SDK、CLI、协议无关 Tool Handler 共用同一 Application Service。
- [x] SQLite 持久化写操作幂等记录；写请求前保存 submitting，支持跨进程原子 claim。
- [x] 写请求结果不确定时保存 result_unknown，不自动重放。
- [x] Provider YAML 严格加载和校验；HTTP Runtime 提供主机白名单、超时、响应体限制及受限请求映射。
- [x] JSON、Form、XML 基础编解码；Bearer、Basic、API Key、多自定义请求头及通用阿里云 RPC HMAC-SHA1 认证。
- [x] 凭证统一从本地 config/credentials.yaml 读取；文件为人工可编辑明文 YAML，不做静态加密，不读取 API 凭证环境变量。
- [x] 自动发现供应商目录中的 workflow；文件存在表示配置该操作，文件不存在表示不支持。
- [x] provider.call 执行任意命名的只读工作流；provider.execute 仅用于受限通用写工作流，专用生命周期操作不可绕过。
- [x] JSON 请求体模板支持必填/可选占位符和 JSON 原生类型保留。
- [x] 购买响应可按配置映射多个 resources；资源查询支持只读 enrichments 并合并动态 attributes。
- [x] 价格金额无损解析；价格比较要求币种和计价周期一致，不可比较时失败关闭。
- [x] CI 工作流包含 Go 测试、Provider 配置校验、go vet，以及 Linux、Windows、macOS 多平台构建。

## 当前供应商配置

- [x] Vultr：discover、purchase、list、os_list、resource_get、release。
- [x] UpCloud：discover、purchase、resource_get、release；discover 通过 offer_enrichments 调用价格 API，按 zone 补充小时价格。
- [x] 阿里云 ECS：规格发现、按量购买、资源查询（含操作系统和磁盘补充查询）、释放。
- [x] 阿里云域名：域名注册 purchase 工作流；异步任务查询尚未配置。
- [x] OnesProxy 静态住宅：发现、购买、订单资源列表、资源查询、续费，以及余额/带宽/标签只读查询。
- [x] OnesProxy 动态住宅：套餐发现、购买、账户/资源查询、地区查询、连接生成、余额及子账户只读查询。
- [x] Rainproxy：静态 Dedicated ISP IP 发现和购买。
- [x] Example：仅用于配置格式示例，不可用于真实采购。

## 仍需完成的验证或能力

- [ ] 对各供应商使用受控真实账户完成端到端验证；目前不能将配置校验或 Mock 测试表述为真实 API 验证。
- [ ] 真实供应商未知结果的自动对账/恢复流程；当前保留 result_unknown，由调用方核实后决策。
- [ ] 对只返回异步任务编号的接口配置官方任务查询工作流；当前不提供通用自动轮询。阿里云域名注册尤其需要通过官方任务查询接口确认最终结果。
- [ ] 按真实供应商需求评估通用分页能力；当前没有通用分页 DSL。
- [ ] 评估 OpenAPI 自动转换器；当前 AI 按规范生成配置，不承诺完整 OpenAPI 兼容。
- [ ] AWS EC2 等需要 AWS SigV4 的供应商接入；当前未实现 SigV4。

## 明确不在当前范围

- 不做 Workflow DAG / Interpreter、CEL 或任意脚本执行。
- 不做常驻 HTTP Server、worker 或内置定时器。
- 不做供应商专属 Go 插件/业务分支。
- 不做 OAuth 自动换 Token，除非真实供应商接入证明有必要。
- 不做财务、余额、预算或账单系统；供应商余额查询仅作为普通只读工作流能力。
- 不做静态商品目录；支持发现的供应商由 discover 实时返回，不支持发现的由上层维护目录。

## 本地验证

```sh
go test ./...
go build ./cmd/ust
go run ./cmd/ust providers validate
go run ./cmd/ust providers list
```

CI 状态以 GitHub Actions 对应提交的实际运行结果为准。真实账户验证必须单独记录。


CI 在 Linux 和 Windows 上运行 Go 单元测试、供应商配置校验及静态分析，并对 Linux、macOS、Windows 的 amd64/arm64 目标执行交叉构建。

## 本地运行配置

开发时在仓库根目录执行 `go run ./cmd/ust init`，生成本地 `ust.yaml`（该文件不应提交）。运行参数只从该文件读取；需要使用其他配置时传入 `--config <path>`。不要通过 UST_CONFIG_DIR 或 UST_DB_PATH 环境变量配置运行路径。
