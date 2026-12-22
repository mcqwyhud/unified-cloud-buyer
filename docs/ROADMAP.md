# 项目路线图

项目定位：**轻量、可嵌入、配置驱动的云服务采购 SDK/CLI**。不建设常驻平台、工作流引擎或低代码系统。

## 已完成的核心能力

- [x] 统一采购领域模型与 Application Service。
- [x] 统一资源查询、续费与释放接口。
- [x] Go SDK、CLI、协议无关 Tool Handler 共用同一业务层。
- [x] SQLite 持久化幂等；写操作前保存 submitting。
- [x] 未知写结果进入 result_unknown，不自动重放。
- [x] Provider YAML 严格加载和安全校验。
- [x] JSON / Form / XML 基础编解码。
- [x] Bearer、Basic、API Key、多自定义请求头本地 YAML 凭证文件认证。
- [x] 受限 Path / Query / Header / Body 字段映射。
- [x] 购买响应按配置映射一对多 resources[]，产品特有字段进入动态 attributes。
- [x] 资源查询按配置执行只读补充查询，并合并到统一 Resource 的动态 attributes。
- [x] POST JSON 只读 API、JSON 业务成功条件。
- [x] Vultr 套餐发现、创建、实例查询和实例释放 YAML。
- [x] CI 执行 go test ./...。

## 仍需完成的验证

- [ ] 使用 Vultr 受控账户验证套餐发现、创建、查询和删除；删除测试必须使用专门测试实例。
- [ ] 使用 OnesProxy 受控账户验证静态/动态住宅套餐查询、购买及资源查询；购买会产生费用，必须经明确授权后执行。
- [ ] 确认供应商返回结构与当前映射长期一致。
- [ ] 为只返回异步任务编号的供应商补充官方任务查询 workflow；当前不提供自动轮询。
- [ ] 为通用查询模板补充安全的查询参数值转换能力，以覆盖 JSON 数组参数等 API 输入（例如阿里云 DescribeInstances 的 InstanceIds），再补齐操作系统名称等信息。
- [ ] 真实供应商未知结果对账流程；当前只提供状态查询，不自动恢复。
- [x] OnesProxy 静态住宅和动态住宅配置接入；未配置释放，动态住宅续费暂不接入。
- [ ] 更多供应商按官方 API 逐家接入，并验证其 API 是否能由现有受限映射表达。

## 明确暂缓/不做

- 不做 CEL 表达式引擎。
- 不做 Workflow DAG / Interpreter。
- 不做常驻 HTTP Server、worker、内置定时器。
- 不做供应商专用 Go 插件或任意脚本执行。
- 不预先建设通用分页 DSL、异步轮询引擎、OAuth；只有真实供应商接入证明必要时，才增加最小可复用实现。阿里云 RPC 签名已按真实接入需求实现。
- 不做财务、余额或账单系统。
- API 凭证统一从 config/credentials.yaml 读取，不支持环境变量认证。

## 交付原则

优先保持代码与配置简单。新增通用能力必须由真实 API 用例驱动，并附测试和文档；配置结构校验、Mock 测试、真实 API 验证必须分别标注。
