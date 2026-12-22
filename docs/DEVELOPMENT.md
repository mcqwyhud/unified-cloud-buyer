# 开发进度

> 当前状态：采购应用服务、首版 Provider YAML 加载器、受限 HTTP Runtime 和 SQLite 持久化幂等基础已实现；真实供应商接入仍未完成。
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
- [x] 所有运行时 YAML 配置统一收敛到根目录 config/。

## 已实现

- [x] Go module、程序入口、version/help CLI。
- [x] Purchase Request、Constraints、Selection、Offer 和可选价格策略类型。
- [x] 候选约束过滤、best_match / lowest_price 选择及精确十进制比较。
- [x] 统一 Provider 接口和 Purchase Application Service。
- [x] 进程内内存 Store，供单元测试和临时开发使用。
- [x] SQLite 持久化幂等 Store：唯一键原子占用、请求指纹冲突检查、状态持久化、所有权令牌。
- [x] 采购 Service 通过 IdempotencyStore 抽象使用持久化状态；调用供应商写接口前先持久化 submitting。
- [x] 同机多个进程共享 SQLite 文件时防止同一幂等键重复提交；submitting 不自动重放。
- [x] SQLite 并发 claim、相同 key 不同请求冲突、submitting 状态保护测试。
- [x] Fake Provider 测试覆盖 compute、network、storage 和关键异常路径。
- [x] Provider YAML 首版加载器：严格字段、单文档、大小限制、schema_version、API 主机白名单、认证 profile、operation 校验。
- [x] 通用 HTTP Runtime 基础层：统一请求执行、Bearer 环境变量注入、超时、响应体上限、响应头白名单、禁止自动跟随重定向。
- [x] 写操作不确定结果保护：超时、传输错误、非明确拒绝状态、响应体读取/解析不确定均返回 RESULT_UNKNOWN。
- [x] Fake HTTP Server 测试覆盖正常请求、认证、超时、确定拒绝和未知结果。
- [x] 统一配置目录 config/，含示例 Provider YAML。
- [x] Makefile / install.sh 安装时同时复制可执行文件和完整 config/ 目录。

## 尚未实现

- [ ] Capability Schema 和 Requirements 属性校验。
- [ ] products.yaml 商品映射和供应商字段映射。
- [ ] 完整 Workflow DSL 解释器、模板/表达式、分页和异步轮询。
- [ ] HTTP Runtime 接入 Provider 实现并打通自动采购流程。
- [ ] 持久化选中 Offer、供应商订单查询和 RESULT_UNKNOWN 对账界面/工具。
- [ ] 崩溃恢复和订单状态恢复工作流。
- [ ] CLI / Tool Handler 接入 Application Service，并默认打开持久化 SQLite。
- [ ] 真实供应商接入和沙箱验证。
- [ ] 统一 resource.renew 续费接口、幂等与供应商工作流。\n- [ ] 资源状态、到期时间查询和续费结果核实。\n- [ ] 外部调度器调用续费；不增加常驻定时服务。\n- [ ] Sui MCP 跨仓库适配。

## 并发与数据库约束

- `NewService` 使用进程内内存 Store，仅用于测试和临时开发。
- 生产调用必须使用 `OpenSQLiteStore` + `NewServiceWithStore`，并让同机所有进程指向同一个持久化数据库文件。
- SQLite 通过主键唯一约束和原子 INSERT 占用幂等键；请求指纹不同则冲突。reserved 阶段采用 2 分钟租约，过期后可安全接管；旧 owner token 失效，只有当前 owner 能进入 submitting。
- 状态在外部写请求前持久化为 submitting。进程崩溃后遇到 submitting，其他进程只能报告正在处理/待核实，不会重新提交。
- 供应商写请求返回错误后保存 result_unknown；不能通过新幂等键自动重试。
- 多机器不共享本地 SQLite 文件时，必须换成集中式数据库/协调层。
- 当前 SQLite Store 还未实现供应商订单查询/自动对账；不确定状态需要后续补齐核实工具。

## 下一步执行顺序

1. 增加 Capability Schema 与 products.yaml 商品映射。\n2. 定义 Resource / Entitlement 的到期和续费能力 Schema。
2. 实现 Workflow DSL 解释器，将 YAML operation 与统一 Provider 连接。
3. 加入订单查询、RESULT_UNKNOWN 核实和崩溃恢复。
4. 接入 CLI / Tool Handler，并默认使用持久化 SQLite。
5. 基于官方 API 文档接入真实供应商。

## 验收原则

Fake Provider/HTTP Server/SQLite 测试不代表真实供应商已接入。CI 通过只证明自动化测试通过；未完成订单核实前不得自动重放未知写请求。
