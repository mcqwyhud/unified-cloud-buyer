# 设计决策

本文只记录当前仍有效的项目决策。已放弃的方案不继续保留为待办设计。

## 1. 项目形态

- Go SDK + CLI + 协议无关 Tool Handler。
- 按需执行，完成操作后退出；不提供对外 HTTP Server，不运行常驻 Worker。
- 不在本项目实现 MCP Client/Server，由外部适配器调用业务工具。
- SQLite 只保存采购幂等和必要资源状态。

## 2. 供应商接入

- 所有服务品类共用同一采购入口、业务层和 Provider HTTP Runtime。
- 供应商 API 差异优先通过 YAML workflow 和 JSON 请求模板表达。
- 每个 workflow 只描述一次 HTTP API 调用，不建设 DAG、脚本引擎或 CEL。
- 某项操作只有在对应 workflow 文件存在时才表示支持；不创建空文件，不虚构供应商能力。
- 新增供应商原则上只新增 config/providers/<provider-id>/ 下的配置文件；确有通用能力缺口时才扩展 Runtime。

## 3. 凭证

- API Token、API Key、Basic 用户名和密码统一放在 config/credentials.yaml。
- config/credentials.yaml 加入 .gitignore；仓库只提供 credentials.example.yaml。
- provider.yaml 只声明认证类型和 credential_ref，不保存真实密钥。
- 不从环境变量读取供应商 API 凭证。BUYER_CONFIG_DIR、BUYER_DB_PATH 等非密钥运行参数不受此限制。
- 缺少凭证时请求失败关闭，不允许回退到环境变量。

## 4. 采购与资源安全

- 调用 purchase 表示调用方授权本次自动采购，不增加默认人工确认步骤。
- 不建设财务、余额、预算或账单系统；价格不是采购核心流程的必需输入。
- 写请求发出前持久化本地意图；超时或连接中断导致结果不确定时记录 result_unknown，不自动重放。
- release 表示真正释放资源；停止、关机或暂停不等于释放。
- 不确定供应商 API 语义时不生成可执行配置，必须记录未验证项和生命周期限制。

## 5. 配置与验证

- 配置使用严格 YAML 解析；模板只支持受限路径占位符，不执行任意代码。
- 配置校验、单元测试、Mock 测试和真实账户端到端验证分别报告，不互相替代。
- AI 生成的供应商配置必须依据官方 API 文档，并通过本地校验与测试后才能启用。

## 6. 修改决策

只有在真实供应商 API 或实际调用场景证明现有能力不足时，才增加新的通用能力。优先修改配置，不为单个供应商增加专属业务代码，不保留没有当前用途的抽象。
