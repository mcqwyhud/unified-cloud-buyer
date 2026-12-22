# 开发进度

> 当前状态：采购应用服务、首版 Provider YAML 加载器和受限 HTTP Runtime 已实现；持久化幂等与真实供应商接入仍未完成。
>
> 最后更新：2026-12-22

## 已确定方向

- [x] 多品类共用一个自动采购入口和一套业务流程。
- [x] 默认自动提交，不要求人工确认。
- [x] 价格是可选采购约束，不建立核心 Money/Quote 领域对象。
- [x] 供应商 API 通过统一受限 HTTP Runtime 执行。
- [x] CLI 按需运行，不提供对外 HTTP Server。
- [x] 未来 Sui MCP 适配器复用协议无关业务工具。
- [x] 保留幂等和 RESULT_UNKNOWN，避免重复购买。

## 已实现（最新代码已提交，CI 验证以 Actions 为准）

- [x] Go module、程序入口、version/help CLI。
- [x] Purchase Request、Constraints、Selection、Offer 和可选价格策略类型。
- [x] 候选约束过滤、best_match / lowest_price 选择及精确十进制比较。
- [x] 统一 Provider 接口和 Purchase Application Service。
- [x] 进程内幂等缓存：重复请求复用结果或原始错误；幂等键复用不同请求时拒绝。
- [x] Fake Provider 测试覆盖 compute、network、storage 和关键异常路径。
- [x] Provider YAML 首版加载器：严格字段、单文档、大小限制、schema_version、API 主机白名单、认证 profile、operation 校验。
- [x] 通用 HTTP Runtime 基础层：统一请求执行、Bearer 环境变量注入、超时、响应体上限、响应头白名单、禁止自动跟随重定向。
- [x] 写操作不确定结果保护：超时、传输错误、非明确拒绝状态、响应体读取/解析不确定均返回 RESULT_UNKNOWN。
- [x] Fake HTTP Server 测试覆盖正常请求、认证、超时、确定拒绝和未知结果。

## 尚未实现

- [ ] Capability Schema 和 Requirements 属性校验。
- [ ] products.yaml 商品映射和供应商字段映射。
- [ ] 完整 Workflow DSL 解释器、模板/表达式、分页和异步轮询。
- [ ] HTTP Runtime 接入 Provider 实现并打通自动采购流程。
- [ ] SQLite 持久化幂等、跨进程并发保护和 RESULT_UNKNOWN 对账。
- [ ] 崩溃恢复和订单状态恢复。
- [ ] CLI / Tool Handler 接入 Application Service。
- [ ] 真实供应商接入和沙箱验证。
- [ ] Sui MCP 跨仓库适配。

## 并发与幂等说明

当前 Service 的互斥锁和幂等缓存仅对单个进程有效。同一进程并发调用会串行化；两个独立进程可能重复提交。正式启用真实采购前，必须接入 SQLite 等持久化幂等仓储，以唯一键原子占用采购请求，并将 submitting / result_unknown 状态持久化。进程崩溃后不得自动重提不确定订单，必须先通过供应商查询接口核实。

## 下一步执行顺序

1. 实现持久化幂等仓储和跨进程原子占用。
2. 增加 Capability Schema 与 products.yaml 商品映射。
3. 实现 Workflow DSL 解释器，将 YAML operation 与统一 Provider 连接。
4. 加入订单查询、RESULT_UNKNOWN 核实和崩溃恢复。
5. 接入 CLI / Tool Handler，再基于官方文档接入真实供应商。

## 验收原则

进程内幂等不等于跨进程持久化；Fake Provider/HTTP Server 测试不代表真实供应商已接入。CI 通过只证明自动化测试通过。
