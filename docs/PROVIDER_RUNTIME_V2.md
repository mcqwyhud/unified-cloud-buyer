# Provider Runtime V2 架构升级方案

> 状态：已评审方向，实施中。本文定义通用能力边界，不代表所有能力已经实现。实现状态以 DEVELOPMENT.md 和测试为准。

## 1. 目标与验收标准

统一云商的核心宗旨是：**新增供应商通常只增加 config/providers/<id>/ 下的 YAML，不增加供应商专用 Go 代码。**

供应商差异由受控声明描述；Go 代码只实现可复用的协议原语、执行引擎、领域语义和安全边界。若新供应商需要一种此前没有的通用协议原语，可以扩展 Runtime，但不得把供应商名称、商品类别或某个供应商的特殊流程写进核心分支。

验收不是“YAML 能通过解析”，而是：
1. 官方 API 的认证、请求、响应和错误语义均有证据。
2. YAML 能表达所需 API 交互，不需要供应商专用代码。
3. 配置校验、离线 fixture 测试和 HTTP mock 测试通过。
4. 写操作具备幂等/未知结果保护。
5. 真实账户或沙箱验证单独标记，不能用 mock 测试冒充。

## 2. 总体架构

```text
CLI / 外部协议适配器
        |
Protocol-neutral Tool Handler
        |
Application Services + Domain + SQLite
        |
Provider Contract Adapter
        |
Workflow Interpreter
        |
HTTP Transport + Auth + Codec
        |
Safe Data Transform (CEL + built-in functions)
        |
Provider APIs
```

- Application Service 仍然只理解统一 Offer、Order、Resource、Renewal 等领域对象。
- Provider Contract Adapter 将统一操作映射到供应商定义的 workflow。
- Workflow Interpreter 执行受限 DAG，不执行任意程序。
- HTTP Transport 统一负责 URL 白名单、TLS、超时、响应体限制、重定向策略和脱敏。
- Auth、Codec、Transform 都是可复用的通用模块，不按供应商分支。

## 3. 配置目录

所有 YAML 继续统一放在 config/：

```text
config/
  schemas/
    provider.schema.json
    workflow.schema.json
  providers/<provider-id>/
    provider.yaml
    products.yaml          # 动态目录可省略
    workflows/
      discover.yaml
      purchase.yaml
      order_get.yaml
      resource_get.yaml
      renew.yaml
```

每份配置有独立 schema_version。Schema 文件用于结构校验；运行时还必须执行语义、安全和静态控制流校验。

## 4. 通用 HTTP 能力

### 4.1 请求

统一支持常见 HTTP 方法：GET、POST、PUT、PATCH、DELETE、HEAD（HEAD 仅用于 read）。

Body 编码器首批支持：
- none
- application/json
- application/x-www-form-urlencoded
- multipart/form-data（仅在确有官方 API 需求后启用，限制文件/字段大小）
- text/xml / application/xml（请求体由安全模板生成，不执行脚本）

参数位置支持 path、query、headers、JSON body、form body。所有动态值只能引用已声明的 workflow input、前序步骤输出或受控 Secret 引用；不得让调用方任意指定目标 URL、Host 或认证头。

### 4.2 响应解码

统一支持 JSON 和 XML 解码为同一种受限数据树。响应 Content-Type 必须与配置的 decoder 匹配或符合显式 fallback 规则。XML 禁止外部实体、DTD 和网络访问，限制深度、节点数和文本长度。

原始响应不得默认进入领域对象或日志；只保留映射后的字段及脱敏诊断信息。

## 5. 认证 profile

认证由 Runtime 管理，workflow 只能引用 profile，不能读取 Secret 明文或覆盖受保护头。

分阶段支持：
1. env API Key：Header / Query / Form（优先 Header；Query 仅供应商强制要求时允许，并禁止记录完整 URL）。
2. Basic Auth、Bearer Token。
3. OAuth2 Client Credentials（Token 缓存、过期时间和刷新并发控制）。
4. HMAC / AWS Signature V4 等有明确标准的签名协议。

每种认证均需明确 canonical request、签名覆盖范围、时钟偏差、Secret 来源和脱敏规则。禁止通用“执行一段认证脚本”。

## 6. 数据映射与转换

简单字段路径不足以覆盖真实目录和订单响应。V2 使用受限表达式引擎（首选 CEL）完成：
- 嵌套字段读取与安全存在性判断。
- 字符串/数字/布尔转换。
- 数组 map/filter/exists。
- 字段组合、条件默认值。
- 标准 Offer / Order / Resource 输出对象构造。

表达式必须静态解析和类型检查，只开放纯函数白名单；禁止网络、文件、环境变量、时间以外的非确定性 I/O、反射访问和自定义函数注入。金额保持十进制字符串或精确 decimal，不使用浮点金额。

## 7. Workflow 执行模型

Workflow 是有向无环图（DAG），首版不允许循环；分页由专用、受限的 HTTP pagination 原语实现，而不是任意循环。

首批步骤类型：
- http_request：调用已声明 API operation。
- transform：纯表达式数据转换。
- condition：布尔条件分支。
- validate：断言和领域约束。
- return：返回成功结构。
- fail：确定失败。
- return_unknown：副作用可能已发生，必须进入未知结果。

每个 workflow 必须声明：
- inputs / output schema。
- start step 和步骤图。
- max_steps、max_http_requests、timeout、max_response_bytes 等资源上限。
- 每个写请求的 on_success、on_failure、on_unknown 路径。
- read/write/destructive effect。

静态校验必须检查字段引用、类型、可达性、终止路径、步骤/请求上界和 unknown 路径。任何 write 请求的超时、连接中断、无法确定的响应解析错误均不能走普通 fail 或自动重试。

## 8. 分页与异步订单

分页只允许用于 read 请求，首批实现 page/limit 和 cursor 两种模式；必须有最大页数、最大条数、总耗时和 HTTP 请求预算。达到上限仍有下一页时标记 truncated，采购决策默认拒绝使用不完整目录。

异步订单通过创建订单后保存供应商订单引用，再由独立的 order_get workflow 查询。CLI 可在单次调用内进行有界轮询，但不引入常驻 worker。未知写结果不得自动重新提交，优先查询原订单/幂等标识核实。

## 9. 安全与可靠性

- HTTPS 为默认要求；测试 HTTP 仅允许 loopback。
- 每个 Provider 显式声明 allowed_hosts；路径、重定向和分页下一页都必须重新校验。
- Secret 只能通过环境变量/受支持 Secret Provider 注入；不得写入 YAML、表达式上下文、错误、日志或数据库结果。
- 请求和响应均有限制；XML 禁用外部实体；禁止任意代码执行。
- 写请求不自动重放；结果不确定进入 result_unknown。
- 对有副作用的 workflow 必须声明幂等策略；仅在供应商 API 明确支持时映射供应商幂等键。
- 每次执行记录 workflow/config 版本、步骤状态和脱敏诊断，便于恢复与审计。

## 10. 实施顺序与验收案例

按通用原语逐层交付，不一次堆出无法验证的大 DSL：

### 阶段 A：请求/响应基础
- [x] Body codecs：JSON、Form、XML（基础结构化实现；XML 不支持任意模板/命名空间 DSL）。
- [x] API Key 注入（Header / Query / Form）、Basic、Bearer。
- [x] 受限 Path / Query / Header / Body 字段映射（点路径 + 显式 Path 占位符；不支持 CEL 表达式）。
- [x] JSON/XML 统一解码树与安全限制（XML DTD 禁用、深度/节点上限）。
- [x] Codec、认证、Path / Header 参数映射的单元 / httptest 测试已加入；前两批 CI 已通过。

### 阶段 B：表达式与映射
- CEL 受限环境、静态类型/字段校验。
- 数组映射、过滤、字段组合、条件默认值。
- Offer / Order / Resource 标准输出构造。

### 阶段 C：Workflow Interpreter
- DAG 校验和执行。
- 分支、断言、资源预算。
- 写操作 unknown 路径与步骤持久化。

### 阶段 D：认证和 API 生命周期
- OAuth2 Client Credentials。
- HMAC / AWS SigV4。
- 有界分页、异步订单查询和恢复工具。

### 验收供应商
- Vultr：保留现有 JSON/Bearer/REST 配置，验证向 V2 迁移不回退。
- 搬瓦工：公开 JSON 目录验证复杂商品映射；KiwiVM 用于验证 API Key 参数注入、Form 请求和错误结构。**KiwiVM 管理 API 不等于新购 API；未证实的购买接口不得伪造。**
- AWS EC2 Query API：仅在 Form/XML/SigV4 通用能力完成后作为额外验收，不为 AWS 写专用业务分支。

## 11. 明确不做

- 不执行任意 Shell、Python、JavaScript、Go 或供应商脚本。
- 不允许供应商配置自定义 Go 插件或动态二进制。
- 不为了某个供应商或品类添加专用 Service / CLI 命令 / HTTP Runtime。
- 不承诺支持所有非标准协议；无法安全通用表达的接口明确标记 unsupported，并说明缺少的通用原语。
- 不在没有官方 API 证据时声称支持自动下单、付款或开通。
