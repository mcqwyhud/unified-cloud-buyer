# 项目路线图

实现状态以 [DEVELOPMENT.md](DEVELOPMENT.md) 为准。

## 阶段 0：架构边界

- [x] 多品类统一采购入口。
- [x] 按需 CLI，不提供对外 HTTP Server。
- [x] YAML 全部统一放在 config/，安装时随程序部署。
- [x] MCP 协议由外部适配器负责。

## 阶段 1：购买与续费应用服务

- [x] Purchase Request、Offer、Order 和统一 Provider 接口。
- [x] 候选筛选、best_match / lowest_price。
- [x] Purchase Application Service。
- [x] Resource、RenewalRequest、Renewal 和续费应用服务。
- [x] 购买与续费均使用持久化幂等仓储。
- [x] 续费先读取资源并校验供应商、资源身份、状态和可续费标记。
- [x] 写请求未知结果不自动重放。

## 阶段 2：配置驱动供应商接入

- [x] Provider YAML 严格加载和目录扫描。
- [x] 统一受限 HTTP Runtime。
- [x] Bearer 环境变量认证、主机白名单、超时、响应体上限。
- [x] 受限 request/response 字段映射。
- [x] Provider HTTP Adapter 连接购买与续费 Service。
- [x] products.yaml 加载及 Capability 引用/属性校验。
- [ ] 完整 Workflow DSL（分支、有限分页、异步轮询）。
- [ ] 真实供应商官方 API 对接和沙箱验证。

## 阶段 3：工具入口与运行

- [x] 协议无关 Tool Handler：purchase、resource.renew。
- [x] CLI：providers list/validate、capabilities list、purchase、renew、tool。
- [x] CLI 默认打开持久化 SQLite。
- [x] config 目录自动发现和安装携带。
- [x] purchase.get / resource.get / resource.renew.get 状态查询工具。
- [ ] result_unknown 自动核实与恢复工作流。
- [ ] 订单和资源状态历史的完整持久化模型。

## 阶段 4：生产可靠性

- [x] SQLite 同机多进程原子幂等占用。
- [x] 购买与续费写请求前持久化 submitting。
- [ ] 供应商订单查询、result_unknown 对账和人工/外部核实恢复。
- [ ] 跨机器集中式数据库适配（确有多机部署需求时）。

## 阶段 5：外部集成

- [ ] Sui MCP 适配，依据其真实工具加载/调用契约实现。
- [ ] 外部调度器触发自动续费；统一云商本身不运行常驻定时服务。

## 排序原则

先打通一个有官方 API 文档和沙箱的真实供应商，再验证映射 DSL 是否覆盖真实差异。未接入真实供应商前，不宣称可直接自动购买任意供应商商品。
