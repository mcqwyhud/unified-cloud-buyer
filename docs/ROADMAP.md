# 项目路线图

实现状态以 [DEVELOPMENT.md](DEVELOPMENT.md) 为准。Runtime V2 设计见 [PROVIDER_RUNTIME_V2.md](PROVIDER_RUNTIME_V2.md)。

## 阶段 0：统一业务边界

- [x] 多品类统一采购入口。
- [x] 按需 CLI，不提供对外 HTTP Server。
- [x] YAML 全部统一放在 config/。
- [x] MCP 协议由外部适配器负责。
- [x] Purchase / Offer / Order / Resource / Renewal 统一领域模型。

## 阶段 1：采购与续费应用服务

- [x] Purchase / Renewal Application Service。
- [x] 候选筛选与精确金额比较。
- [x] SQLite 幂等和同机多进程原子 claim。
- [x] 写请求未知结果保护，不自动重放。

## 阶段 2：Provider Runtime V1（基础版，已完成）

- [x] Provider YAML 严格加载。
- [x] HTTPS、主机白名单、超时和响应大小限制。
- [x] Bearer 环境变量认证。
- [x] JSON HTTP Adapter 和受限字段映射。
- [x] Vultr 首版 YAML。

> V1 不是完整的通用供应商接入引擎。不能仅凭 V1 宣称新供应商均可 YAML 接入。

## 阶段 3：Provider Runtime V2（当前重点）

### 3A 请求与响应通用原语
- [ ] JSON / Form / XML Body codec。
- [ ] Path / Query / Header / Body 参数模板。
- [ ] API Key / Basic 等通用认证 profile。
- [ ] JSON/XML 统一数据树和安全解析。
- [ ] 通用错误响应映射。

### 3B 数据表达式
- [ ] CEL 安全环境和静态类型检查。
- [ ] 字段组合、类型转换、默认值。
- [ ] 数组映射、过滤和存在性判断。
- [ ] Offer / Order / Resource 标准输出构造。

### 3C Workflow
- [ ] Workflow DAG Schema 与语义校验。
- [ ] 受限步骤解释器、条件分支和断言。
- [ ] 步骤/请求/响应/执行时间预算。
- [ ] 写操作 unknown 路径、步骤状态持久化。
- [ ] 有界分页与异步订单查询。

### 3D 标准认证与恢复
- [ ] OAuth2 Client Credentials。
- [ ] HMAC / AWS SigV4。
- [ ] result_unknown 供应商核实与恢复工具。

## 阶段 4：供应商验收

- [ ] Vultr V2 配置迁移及回归测试。
- [ ] 搬瓦工公开目录 + KiwiVM API 通用能力测试。
- [ ] AWS EC2 Query API 综合测试（Form + XML + SigV4）。
- [ ] 至少一个供应商完成受控账户/沙箱端到端采购验证。

## 阶段 5：外部集成与发布

- [ ] Sui MCP 适配，依据 Sui MCP 当前接口契约实现。
- [ ] 自动构建、多平台发布和一键安装完善。
- [ ] 发布前安全审查、配置兼容性和迁移说明。

## 排序原则

先实现通用原语，再用不同协议风格的供应商做验收。只有真实 API 需求证明某个通用原语缺失时才扩展 Runtime；不接受按供应商/商品类别增加专用业务代码。不能安全通用表达的接口明确标记 unsupported，不伪造能力。
