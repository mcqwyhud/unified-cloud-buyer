# 开发进度

> 当前状态：购买/续费核心服务、SQLite 幂等、Provider HTTP Adapter、Capability/product 配置校验、Tool Handler 和 CLI 已实现。真实供应商及完整工作流引擎尚未完成。

## 已实现

- [x] 统一 Purchase Request、Offer、Order、Resource、RenewalRequest、Renewal。
- [x] 统一 Provider 接口，所有品类复用发现/购买流程。
- [x] 候选约束、best_match / lowest_price 与精确十进制比较。
- [x] Purchase Service 与 Resource Renewal Service。
- [x] 续费必须引用 provider_id + resource_id；先查询资源并验证身份、状态和 renewable 标记。
- [x] 购买与续费共用 SQLite 幂等仓储；续费幂等键在内部使用独立命名空间。
- [x] 同机多进程原子 claim、请求指纹冲突、reserved 租约及 submitting 不重放。
- [x] Provider YAML 严格加载、目录扫描、operation 安全校验。
- [x] 通用 HTTP Runtime：Bearer 环境变量认证、超时、目标主机白名单、响应大小限制、响应头白名单。
- [x] 明确区分供应商确定拒绝和写结果未知。
- [x] Provider HTTP Adapter：discover、purchase、resource_get、renew。
- [x] 声明式 request_mapping、response_mapping、response_collection_path / response_item_mapping；不执行任意代码。
- [x] Capability Registry：加载版本化能力 YAML，校验类型、必填字段、枚举。
- [x] products.yaml：加载商品并验证其能力引用和属性。
- [x] Tool Handler：purchase、resource.renew、purchase.get、resource.renew.get、resource.get。
- [x] CLI：providers list/validate、capabilities list、purchase、renew、tool。
- [x] CLI 默认使用持久化 SQLite；配置路径和数据库路径可通过环境变量覆盖。
- [x] Makefile / install.sh 安装二进制与完整 config/；升级不覆盖已存在配置，卸载不删除配置/数据库。
- [x] 示例配置仅使用 .invalid 保留域名。

## 尚未实现 / 不应误认为已完成

- [ ] 完整 Workflow DSL 解释器（条件分支、静态控制流分析、有限分页、异步轮询）。
- [ ] 通用商品搜索/目录 API 和对已交付资源的完整管理工具。
- [ ] purchase.get / resource.get 工具与跨进程状态查询入口。
- [ ] result_unknown 自动核实与恢复工作流；目前安全地保留未知状态，不自动重试。
- [ ] SQLite 订单/资源/供应商尝试历史的完整领域表；当前主要持久化幂等记录和结果 JSON。
- [ ] Capability 对调用方 Requirements 的强制绑定校验；当前已校验能力定义及 products.yaml 映射。
- [ ] 真实供应商接入、官方文档核对和沙箱采购测试。
- [ ] Sui MCP 跨仓库适配；需以 Sui MCP 当前接口为准。

## 并发与数据库约束

- CLI 默认数据库：`~/.local/state/unified-cloud-buyer/state.db`；可用 `BUYER_DB_PATH` 指定。
- 同一机器上的多个进程必须使用相同数据库文件。
- 不同机器不得各自使用独立 SQLite 文件承担同一业务的幂等协调。
- 写请求前持久化 submitting；崩溃后不自动重放。
- `result_unknown` 必须先核实供应商订单/资源状态；不能换新幂等键再次提交。

## 测试与验收

- `go test ./...`：CI 执行全量单元测试。
- Fake Provider / httptest 只证明通用适配层行为，不证明真实供应商 API 已可用。
- 示例供应商域名为 `.invalid`，不能用于真实采购。
