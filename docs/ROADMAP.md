# 项目路线图

项目定位：**轻量、可嵌入、配置驱动的云服务采购 SDK/CLI**。不建设常驻平台、工作流引擎或低代码系统。

## 已完成的核心能力

- [x] 统一采购、报价、订单和资源生命周期领域模型。
- [x] Go SDK、CLI、协议无关 Tool Handler 共用同一业务层。
- [x] SQLite 持久化幂等、跨进程原子 claim、写请求前保存 submitting。
- [x] 未知写结果进入 result_unknown，不自动重放。
- [x] Provider YAML 严格加载与安全校验。
- [x] JSON / Form / XML 基础编解码及多种本地凭证文件认证。
- [x] 受限 Path / Query / Header / Body 字段映射和独立 JSON 请求体模板。
- [x] provider.call 通用只读工作流和受限 provider.execute 通用写工作流。
- [x] 购买响应按配置映射一对多 resources[]，产品特有字段进入动态 attributes。
- [x] 资源查询按配置执行只读 enrichments，并合并到统一 Resource。
- [x] 阿里云 RPC HMAC-SHA1 通用签名能力。
- [x] 价格金额无损解析；币种或计价周期不一致时拒绝不可比价格。
- [x] Vultr、UpCloud、阿里云 ECS、阿里云域名、OnesProxy 静态/动态住宅及 Rainproxy 的配置接入（各供应商操作范围以配置目录为准）。
- [x] CI 自动执行 Go 测试、Provider 配置校验、静态检查及多平台构建。

## 后续验证与改进

- [ ] 在获得明确授权后，逐家使用受控账户验证供应商 API；采购和释放测试必须评估真实费用及不可逆影响。
- [ ] 为返回异步任务编号的供应商补充官方任务查询 workflow，并由调用方按需查询；当前没有通用自动轮询引擎。
- [ ] 建立 result_unknown 的人工对账操作说明；在没有可靠供应商查询依据前不自动恢复或重放。
- [ ] 根据真实接入需求评估通用分页能力。
- [ ] 根据真实接入需求评估 OpenAPI 配置生成辅助工具。
- [ ] 按官方 API 文档逐家接入新供应商，并先判断现有 Runtime 是否能安全表达。

## 明确暂缓/不做

- 不做 CEL 表达式引擎、Workflow DAG / Interpreter 或任意脚本执行。
- 不做常驻 HTTP Server、worker、内置定时器。
- 不做供应商专用 Go 插件或产品类型分支。
- 不预先建设通用分页 DSL、异步轮询引擎、OAuth 自动换 Token 或 AWS SigV4；由真实供应商 API 需求驱动最小通用扩展。
- 不做财务、预算、余额管理或账单系统。
- API 凭证统一从 config/credentials.yaml 读取，不支持环境变量认证。

## 交付原则

优先保持代码与配置简单。新增通用能力必须由真实 API 用例驱动，并附测试和文档；配置校验、Mock 测试和真实 API 验证必须分别标注。
