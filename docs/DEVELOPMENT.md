# 开发进度

> 当前处于 Provider Runtime V2 架构升级阶段。现有采购/续费核心可用，但供应商 HTTP DSL 仍是 V1 受限实现；不得宣称任意供应商仅靠 YAML 即可接入。

## 已实现（V1 基础）

- [x] 统一 Purchase Request、Offer、Order、Resource、RenewalRequest、Renewal。
- [x] 统一 Provider 接口、Purchase / Renewal Application Service。
- [x] 候选约束、best_match / lowest_price 与精确十进制比较。
- [x] SQLite 幂等、同机多进程原子 claim、写请求前持久化 submitting。
- [x] 写请求结果不确定时进入 result_unknown，不自动重放。
- [x] Provider YAML 严格加载、目录扫描和基础安全校验。
- [x] Provider HTTP Runtime V1：HTTPS、主机白名单、超时、响应体限制、Bearer 环境变量认证。
- [x] Provider HTTP Adapter：discover、purchase、resource_get、renew。
- [x] 受限 JSON request/response 点路径映射、列表映射和静态默认值。
- [x] Capability Registry、products.yaml 校验。
- [x] 协议无关 Tool Handler 与按需 CLI。
- [x] Makefile / install.sh 安装二进制和 config/。

## Runtime V2 实施进度

### 第一批：HTTP Codec、认证与参数映射（CI 已通过）

- [x] JSON / Form / XML 请求体编码器（Form 支持嵌套点路径与标量数组；XML 为受限结构化编码）。
- [x] JSON / XML 响应解码为统一 JSON 数据结构；XML 禁止 DTD / Directive，并限制深度和节点数量。
- [x] Bearer、Basic、API Key（Header / Query / Form）环境变量认证。
- [x] 请求体 2 MiB 硬限制；响应体沿用每操作上限。
- [x] API Key Query 认证的传输错误脱敏，避免错误信息泄漏完整 URL。

### 尚未实现的 V2 能力

设计文档：[PROVIDER_RUNTIME_V2.md](PROVIDER_RUNTIME_V2.md)。

- [x] 请求体编解码：JSON、Form、XML（基础结构化实现）。
- [x] 受限请求参数映射：Path 占位符、Query Mapping、Header Mapping、JSON/Form/XML Body 的 Request Mapping（点路径，不支持任意表达式）。
- [x] 基础认证：API Key（Header/Query/Form）、Basic、Bearer。
- [ ] OAuth2 Client Credentials、HMAC、AWS SigV4。
- [x] JSON/XML 统一解码和安全限制（XML DTD 禁用、深度/节点上限）。
- [ ] CEL 受限表达式、静态类型检查、数组映射/过滤、字段组合。
- [ ] Workflow DAG 校验器和解释器。
- [ ] Workflow 执行资源预算、步骤状态和脱敏审计。
- [ ] 有界分页、异步订单查询和未知结果核实工具。
- [ ] 现有 Vultr YAML 迁移/回归验证。
- [ ] 搬瓦工目录与 KiwiVM API 通用能力验收；不得把管理 API 误当作新购 API。
- [ ] AWS EC2 Query API 作为后续 Form/XML/SigV4 综合验收。

## 真实供应商状态

- Vultr：已提供首版 YAML（套餐发现、创建实例）；需要真实账户/沙箱端到端验收。
- 搬瓦工：尚未接入。先以其公开目录和 KiwiVM API 验证 Runtime V2；自动新购 API 尚未得到官方证据。
- AWS：尚未接入；现有 V1 Runtime 不具备 SigV4、Form 和 XML 能力。

## 测试与验收规则

- `go test ./...`：基础单元测试和 CI。
- YAML 结构校验不等于 API mock 测试。
- HTTP mock 测试不等于真实供应商沙箱验收。
- 每个供应商的支持状态必须分别标记配置完成、mock 验证、沙箱验证、生产验证。
- 不得把提案、规划或未实现字段写成当前支持能力。
