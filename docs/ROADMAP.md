# 项目路线图

本路线图描述目标与真实进度；实现状态以 DEVELOPMENT.md 为准。

## 阶段 0：产品与架构边界

- [x] 多品类共用一个自动采购工具。
- [x] 默认自动提交，不要求人工确认。
- [x] 价格作为可选策略数据，不建设 Money/Quote 核心模型或财务系统。
- [x] CLI 按需执行，不提供对外 HTTP Server。
- [x] 协议无关业务工具与未来 Sui MCP 适配边界。
- [x] 幂等与 RESULT_UNKNOWN 安全原则。

## 阶段 1：自动采购核心

- [x] PurchaseRequest / Policy / Offer 初始类型。
- [x] 通用候选约束过滤和 best_match / lowest_price 选择策略。
- [x] 统一 Provider Discover / Purchase 接口。
- [x] Purchase Application Service 和统一订单结果。
- [x] 进程内幂等与 RESULT_UNKNOWN 结果复用。
- [x] Fake Provider 覆盖 compute、network、storage 及关键异常路径。
- [ ] Capability Schema 驱动的需求校验。
- [ ] CLI / Tool Handler 接入应用服务。

## 阶段 2：安全与状态恢复

- [ ] 幂等键和采购尝试持久化。
- [ ] 跨进程并发去重。
- [ ] RESULT_UNKNOWN 状态和供应商订单核实。
- [ ] 异步履约状态恢复。

## 阶段 3：供应商配置与运行时

- [ ] 定稿 Provider YAML Schema。
- [ ] YAML 加载、版本识别和严格校验。
- [ ] 统一 HTTP transport、认证 profile 和 Secret Resolver。
- [ ] 受限工作流 DSL 执行器。
- [ ] 超时、响应体上限、目标主机限制、脱敏和有界重试。
- [ ] Fake HTTP server 契约测试。

## 阶段 4：持久化与业务工具

- [ ] SQLite schema、迁移和跨进程恢复。
- [ ] 统一工具注册表、输入输出契约与错误语义。
- [ ] 目录、订单、资源查询工具。
- [ ] CLI 与工具处理器共用同一 Application Service。

## 阶段 5：真实供应商和 MCP 协作

- [ ] 基于官方 API 文档接入首家真实供应商。
- [ ] 使用供应商沙箱验证真实工作流。
- [ ] 与 Sui MCP 仓库确认工具加载/调用契约。
- [ ] 实现 Sui MCP 适配，不把 MCP SDK 引入本仓库。

## 阶段 6：扩展品类

- [ ] 通过 Capability Schema 增加更多计算、网络、存储、数据库和数字服务类别。
- [ ] AI 辅助起草供应商 YAML，经过验证和审核后启用。
- [ ] 仅按真实需求增加生命周期能力。

## 排序原则

优先完成统一采购核心，再扩展供应商配置与通用 Runtime。新增品类优先增加 Capability Schema 和商品映射，不修改采购主流程。
