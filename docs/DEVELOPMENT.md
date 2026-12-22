# 开发进度

> 当前状态：Go CLI 最小骨架已实现；自动采购业务和供应商运行时尚未实现。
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

## 已实现并验证

- [x] Go module、程序入口、version/help CLI。
- [x] CLI 单元测试和 GitHub Actions CI。

## 未实现

- [x] PurchaseRequest、PurchasePolicy、Offer 和可选 Price 策略数据初始类型。
- [ ] 统一 purchase Tool Handler / Application Service。
- [ ] Category / Capability Schema 和属性校验。
- [ ] 供应商 YAML 加载、版本识别和 Schema 校验。
- [ ] Fake Provider 和模拟供应商 HTTP 服务。
- [ ] 通用 Provider HTTP Runtime、Secret Resolver 和安全 transport。
- [x] 候选约束过滤和自动选择（纯函数切片，尚未连接 Provider）。\n- [ ] 候选发现和自动下单。
- [ ] 幂等存储、RESULT_UNKNOWN 对账和异步履约恢复。
- [ ] 统一结果输出和跨品类契约测试。
- [ ] Sui MCP 跨仓库适配。

## 下一步执行顺序

1. 实现 PurchaseRequest / PurchasePolicy 和统一 purchase 应用服务接口。
2. 实现内存 Fake Provider：至少覆盖 compute、network、storage 三类商品。
3. 跑通需求匹配、策略过滤、自动选择、下单和统一结果。
4. 加入幂等与 unknown 保护测试。
5. 再实现供应商 YAML 加载和通用 HTTP Runtime。
6. 最后接入真实供应商；真实采购必须由用户明确触发。

## 验收原则

每完成一个纵向切片，必须补测试并更新本文件。设计完成不能标记为功能实现；CI 通过也只证明自动化测试通过，不代表已接入真实供应商。
