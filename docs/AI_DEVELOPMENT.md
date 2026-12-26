# AI 开发协作规范

本文档供参与本仓库开发的 AI 编码助手阅读。

## 开始任务前

按任务需要阅读 README.md、docs/DEVELOPMENT.md、docs/DESIGN_DECISIONS.md、docs/ARCHITECTURE.md、docs/TOOL_CONTRACT.md，以及相关 Provider YAML、Workflow DSL 和 SECURITY 文档。涉及外部适配器时，只核对其公开工具契约；本项目不实现 MCP 协议。

## 基本原则

- 区分已设计、已实现、配置校验通过、Mock 测试通过和真实 API 验证。
- 优先沿用已采纳决策，不臆造供应商 API。
- 所有品类共用 purchase 入口、Application Service 和 Provider Runtime。
- 调用 purchase 代表调用方授权本次采购；不增加无意义的人工作业确认步骤。
- 不移除参数校验、业务约束、幂等和 RESULT_UNKNOWN 保护。
- 不将价格、报价或余额管理发展为核心财务系统。
- 不把 HTTP Server、常驻进程或 MCP SDK 引入本项目。

## 供应商配置规则

AI 生成或更新供应商配置前，必须阅读 `docs/AI_PROVIDER_BUILDER.md` 和 `docs/PROVIDER_FORMAT.md`；凡工作流需要调用方参数，必须在 workflow YAML 中声明 `input_schema`，不得只生成请求模板。

必须依据官方 API 文档或用户提供资料；区分事实、推断和未知。配置先通过 Schema、映射、模拟请求测试和审核，再用于真实调用。不得根据营销页面猜私有 API，不得将 AI 草稿直接用于真实采购。

## 安全要求

- API Token、API Key、Basic 用户名和密码只写入本地 config/credentials.yaml；该文件已被 Git 忽略。
- 不从环境变量读取供应商 API 凭据。
- 不在 provider.yaml、workflow、模板、日志或提交中写真实密钥。
- 不执行 YAML 中任意 Shell、JavaScript、Go 代码。
- HTTP 请求必须有超时、响应体上限、重定向和目标主机限制。
- 对请求数、分页、轮询和重试设置上限；当前没有通用自动轮询/分页引擎。
- 写请求超时不能直接重试；先核实供应商订单/资源状态。
- 未确认旧订单未生效前，不允许换供应商重新购买。
- 默认使用 Fake Provider 或供应商沙箱测试，不擅自触发真实付费订单。

## 交付规则

每次修改运行相关测试，报告实际命令和结果；同步更新工具契约、开发进度、路线图和决策记录。未经用户明确要求，不进行真实采购、部署或发布。
