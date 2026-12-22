# 项目路线图

实现状态以 DEVELOPMENT.md 为准。

## 阶段 0：产品与架构边界

- [x] 多品类共用一个自动采购工具。
- [x] 默认自动提交，不要求人工确认。
- [x] 价格作为可选策略数据，不建设财务系统。
- [x] CLI 按需执行，不提供对外 HTTP Server。
- [x] 协议无关业务工具与未来 Sui MCP 适配边界。
- [x] 所有 YAML 配置统一放在 config/，安装时随程序一起部署。

## 阶段 1：自动采购核心

- [x] PurchaseRequest / Policy / Offer 初始类型。
- [x] 通用候选约束过滤和选择策略。
- [x] 统一 Provider 接口和 Purchase Application Service。
- [x] 进程内幂等与 Fake Provider 测试。
- [ ] Capability Schema 驱动的需求校验。
- [ ] CLI / Tool Handler 接入应用服务。

## 阶段 2：供应商配置与 HTTP Runtime

- [x] Provider YAML 首版严格加载器。
- [x] API 主机白名单、认证 profile、操作方法/路径校验。
- [x] 统一 HTTP Runtime 基础层。
- [x] 超时、响应体限制、响应头白名单和写请求 RESULT_UNKNOWN 保护。
- [x] Fake HTTP Server 测试。
- [x] config/ 统一配置根目录及安装打包。
- [ ] products.yaml 和 Capability 字段映射。
- [ ] 完整 Workflow DSL 解释器、分页和异步轮询。
- [ ] Provider 实现调用统一 HTTP Runtime。

## 阶段 3：持久化与安全恢复

- [x] SQLite 持久化幂等键和采购状态。
- [x] 多进程原子占用与请求指纹冲突检查。
- [x] submitting 状态持久化，避免进程崩溃后自动重复提交。
- [ ] RESULT_UNKNOWN 订单核实和恢复工作流。
- [ ] 供应商订单标识、选中 Offer 和完整尝试历史持久化。
- [ ] 跨机器集中式数据库适配（仅在实际需要时）。

## 阶段 4：资源生命周期与业务工具\n\n- [ ] 统一 resource.renew 契约与续费应用服务。\n- [ ] 续费幂等记录、状态持久化和 RESULT_UNKNOWN 对账。\n- [ ] 资源查询、到期时间归一化及供应商续费工作流。\n- [ ] 供应商托管自动续费开关（仅供应商支持时）。\n- [ ] 外部调度器触发续费；统一云商本身不增加常驻 worker。\n

- [ ] 统一工具注册表、输入输出契约与错误语义。
- [ ] CLI 与工具处理器共用 Application Service。
- [ ] 订单和资源查询工具。

## 阶段 5：真实供应商和 MCP 协作

- [ ] 基于官方 API 文档接入首家真实供应商。
- [ ] 使用供应商沙箱验证真实工作流。
- [ ] 与 Sui MCP 仓库确认工具加载/调用契约。
- [ ] 实现 Sui MCP 适配，不把 MCP SDK 引入本仓库。

## 阶段 6：扩展品类

- [ ] 通过 Capability Schema 增加计算、网络、存储、数据库和数字服务。
- [ ] AI 辅助起草供应商 YAML，经过验证和审核后启用。
- [ ] 仅按真实需求增加生命周期能力。

## 排序原则

先确保跨进程幂等和状态恢复，再让真实供应商写操作进入生产。新增品类优先增加 Capability Schema 和商品映射，不修改采购主流程。
