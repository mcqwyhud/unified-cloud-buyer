# 开发进度

> 本文只记录仓库当前实际实现；真实供应商端到端验证单独标记。

## 核心能力

- [x] 统一 Purchase Request、Offer、Order、Resource、Renewal、Release 模型。
- [x] Go SDK、CLI、协议无关 Tool Handler 共用业务服务。
- [x] SQLite 持久化幂等、跨进程原子 claim、写请求前持久化 submitting。
- [x] 写请求不确定时保存 result_unknown，不自动重放。
- [x] Provider YAML 严格加载、主机白名单、请求超时、响应体限制。
- [x] JSON / Form / XML 基础编解码和本地 YAML 凭证文件认证。
- [x] 按供应商目录自动发现独立 workflow YAML；缺少操作文件即表示不支持。
- [x] 增加 provider.call 通用只读工作流入口；任意命名的只读操作无需新增 Go 分支。
- [x] 响应集合输出名称由 response_collection_name 配置，不再固定为 offers。
- [x] workflow 可引用独立 JSON 请求体模板。
- [x] 模板占位符支持必填、可选字段省略和 JSON 原生类型保留。
- [x] 保留旧版请求字段映射的兼容能力。
- [x] Vultr 配置拆分为 discover、purchase、list、resource_get、release。
- [x] Example 配置拆分为 discover、purchase、resource_get、renew。
- [x] UpCloud 新供应商通过 provider.yaml、4 个 workflow YAML 和 1 个 JSON 模板接入；没有新增供应商专属 Go Runtime 代码。
- [x] CI 同时执行 Go 单元测试和供应商配置校验。
- [x] AI 供应商配置生成规范改为官方 API 文档到 YAML/JSON 模板。
- [x] API Token、API Key、Basic、阿里云 RPC AccessKey 凭据统一从 config/credentials.yaml 读取；不支持环境变量认证。\n- [x] 支持供应商目录使用中文展示名，provider.id 与凭证键保持稳定英文标识。\n- [x] 新增通用阿里云 RPC HMAC-SHA1 签名器及 GET/POST 签名测试。\n- [x] 新增阿里云 ECS 的 discover、purchase、resource_get、release 配置；未配置 renew。

## 仍未验证/未实现

- [ ] Vultr、UpCloud、阿里云真实账户端到端验证；未使用真实凭据进行真实采购或删除。
- [ ] UpCloud 停止服务器的 workflow/工具入口；当前 release 仅对已停止服务器执行 DELETE。
- [ ] UpCloud 价格 API 与多 zone 报价关联；当前 Offer 不包含价格。
- [ ] OpenAPI 自动转换器（当前由 AI 按规范生成配置，不承诺全量 OpenAPI 兼容）。
- [ ] result_unknown 自动对账/恢复。
- [ ] 通用分页、异步任务轮询、OAuth 自动换 Token、AWS SigV4；当前 HMAC-SHA1 仅覆盖阿里云 RPC v1.0 签名方式。
- [ ] Workflow DAG、CEL、脚本扩展：明确不在当前轻量版本范围内。

## 本地验证

```sh
go test ./...
go build ./cmd/ust
ust providers validate
```

CI 状态以 GitHub Actions 对应提交的实际运行结果为准。
