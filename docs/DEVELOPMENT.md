# 开发进度

> 当前状态：统一采购核心应用服务已初步实现并配套单元测试；真实供应商、配置加载和持久化尚未实现。
>
> 最后更新：2026-12-22

## 状态定义

- **已设计：** 有文档提案，不代表代码存在。
- **已实现：** 已有代码。
- **已验证：** 对应测试或验收实际通过。

## 已确定方向

- [x] 多品类共用一个自动采购入口和一套业务流程。
- [x] 默认自动提交，不要求人工确认。
- [x] 价格是可选采购约束，不建立核心 Money/Quote 领域对象。
- [x] 供应商 API 通过统一受限 HTTP Runtime 执行。
- [x] CLI 按需运行，不提供对外 HTTP Server。
- [x] 未来 Sui MCP 适配器复用协议无关业务工具。
- [x] 保留幂等和 RESULT_UNKNOWN，避免重复购买。

## 已实现（待 CI 验证）

- [x] Go module、程序入口、version/help CLI。
- [x] Purchase Request、Constraints、Selection、Offer 和可选价格策略类型。
- [x] 候选约束过滤、best_match / lowest_price 选择及精确十进制比较。
- [x] 统一 Provider 接口：Discover + Purchase，不按商品类别拆分接口。
- [x] 统一 Purchase Application Service：Provider 发现、候选汇总、选择、下单和结果封装。
- [x] 进程内幂等缓存：重复请求复用结果或原始错误，幂等键对应不同请求时拒绝；不因供应商错误盲目重提。
- [x] RESULT_UNKNOWN 结果缓存，避免同一进程内重复提交。
- [x] Fake Provider 测试覆盖 compute、network、storage、白名单、部分发现失败、下单失败不切换供应商、幂等与取消上下文。

## 未实现

- [ ] Capability Schema 和 Requirements 属性校验。
- [ ] 供应商 YAML 加载、版本识别和 Schema 校验。
- [ ] 通用 Provider HTTP Runtime、认证、Secret Resolver 和安全 transport。
- [ ] 持久化幂等、跨进程并发保护和 RESULT_UNKNOWN 对账。
- [ ] 异步履约状态恢复。
- [ ] CLI / Tool Handler 接入 Application Service。
- [ ] 统一工具注册表和跨品类契约测试。
- [ ] Sui MCP 跨仓库适配。
- [ ] 真实供应商接入和沙箱验证。

## 下一步执行顺序

1. 增加 Capability Schema 和需求属性校验。
2. 实现供应商 YAML 加载与严格 Schema 校验。
3. 实现通用 Provider HTTP Runtime 和 Fake HTTP Server。
4. 加入持久化幂等、订单核实与恢复。
5. 接入 CLI / Tool Handler，再基于官方文档接入真实供应商。

## 验收原则

每完成一个纵向切片，必须补测试并更新本文件。进程内幂等不等于跨进程持久化；Fake Provider 测试不代表真实供应商已接入。CI 通过只证明自动化测试通过。
