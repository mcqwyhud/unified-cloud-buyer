# 业务工具接口契约

> 状态：自动采购工具契约设计基线，尚未实现。统一云商提供协议无关的业务工具；未来 Sui MCP 负责协议适配。

## 1. 目标

调用方提交采购需求和可选策略，统一云商自动完成商品发现、筛选、选择、下单和结果归一化。所有品类共用同一个 purchase 工具、Application Service、订单模型和 Provider HTTP Runtime。

不提供 VPS/IP 专用采购工具，不要求调用方先查询报价、人工挑选商品或执行确认步骤。统一云商不实现 MCP Client/Server，也不提供对外 HTTP Server。续费通过统一 resource.renew 操作处理已有资源，不按品类拆分续费工具。

## 2. 核心工具

首版核心写工具：

- tool_id：purchase
- effect：write
- 描述：根据需求和策略自动选择符合条件的供应商 Offer，并提交购买。
- 输入：统一采购请求。
- 输出：统一订单状态、选中的 Offer 摘要、交付结果或待核实状态。

必要辅助工具：

| 工具 ID | 用途 | Effect |
|---|---|---|
| purchase | 自动匹配、决策并提交购买 | write |
| purchase.get | 查询采购任务/订单 | read |
| catalog.search | 查询可购买商品及能力 | read |
| provider.list | 列出已启用供应商 | read |
| resource.list | 查询已交付资源 | read |
| resource.get | 查询资源详情 | read |
| resource.action | 执行资源声明支持的其他生命周期操作 | 依操作定义 |\n| resource.renew | 续费已有资源实例 | write |

不把 quote.get、order.preview、order.confirm 设为自动采购必经工具。供应商确实要求先取价或预校验时，由内部 workflow 自动完成。

## 3. purchase 输入契约（v1 草案）

    {
      "category": "compute.virtual-machine",
      "requirements": {
        "region": "US",
        "cpu_cores": 4,
        "memory_gib": 8,
        "storage_gib": 100
      },
      "constraints": {
        "providers": ["provider_a", "provider_b"],
        "excluded_providers": [],
        "max_price": {
          "amount": "15",
          "currency": "USD",
          "period": "month"
        }
      },
      "selection": {
        "strategy": "lowest_price"
      },
      "quantity": 1,
      "idempotency_key": "caller-generated-stable-key"
    }

规则：

- category 是分类标识；requirements 是由对应 Capability Schema 校验的属性。
- constraints 全部可选；缺省不施加该限制。max_price 是可选安全约束，不是财务/预算系统。
- 价格只在供应商提供可靠、可比较的价格数据且调用方设置 max_price 或选择策略需要价格比较时参与决策。未知价格不得视为零，也不得通过猜测折算。
- providers/excluded_providers 用于供应商白名单/排除；同时出现时必须校验无冲突。
- selection.strategy 首版支持 best_match 和 lowest_price；lowest_price 仅在价格口径可比较时使用，否则跳过不可比较项或返回无合格候选。
- quantity 默认 1，必须是正整数；类别特定数量语义由能力/商品约束扩展。
- idempotency_key 由调用方提供或由适配器稳定生成；相同 key 和相同请求不得重复创建订单。相同 key 不同请求返回冲突。
- 不接受调用方传入供应商 URL、HTTP 方法、认证头、任意工作流步骤或 effect。

## 4. 自动执行流程

1. 校验输入、能力 Schema、授权上下文和幂等键。
2. 根据 category、requirements、constraints 查询候选 Offer。
3. 对候选项调用供应商声明支持的实时可用性/价格/资格检查工作流。
4. 过滤不满足硬性要求的候选项；unknown 不得当作 available。
5. 按 selection 策略确定唯一候选。没有候选或无法安全比较时，不下单并返回明确原因。
6. 在提交前执行必要的供应商侧最终校验；供应商有价格/库存变化时以其下单响应为准。
7. 持久化采购尝试和幂等状态，再调用供应商创建订单工作流。
8. 归一化订单与履约状态；如已同步交付则返回资源，否则返回处理中状态。
9. 对写请求超时、连接中断或响应无法解析的情况标记 RESULT_UNKNOWN，先按供应商订单查询/幂等能力核实，禁止盲目重放。

## 5. 自动化与安全边界

- purchase 默认自动提交，不要求人工确认；调用方发起 purchase 即代表授权该次采购副作用。
- 只有明确配置为禁止自动购买、供应商未审核/未启用、候选不满足约束、价格超过 max_price、关键价格未知且策略要求价格、或请求存在歧义时才停止。
- 供应商 YAML 必须经过 Schema 校验、模拟测试和审核后才能启用；AI 生成配置不得直接用于真实采购。
- 工具 effect、供应商主机白名单、Secret、最大请求数、超时、响应体上限和重试规则由程序/配置控制，调用方不能覆盖。
- 写操作的授权、幂等和 RESULT_UNKNOWN 保护不可关闭。
- 不做供应商余额同步；余额不足由供应商在下单时拒绝并返回规范化错误。
- 不擅自对失败订单更换供应商重试。只有确认原请求未生效，且采购策略明确允许 fallback 时，才可尝试下一候选，避免双重购买。

## 6. 统一结果

成功或处理中结果至少包含：

- request_id、purchase_id、status。
- selected_offer：provider_id、product_id、provider_offer_id。
- provider_order_id（供应商已返回时）。
- resources / entitlements（已交付时）。
- warnings、created_at、updated_at。

统一状态建议：submitting、accepted、provisioning、fulfilled、rejected、result_unknown。供应商原始状态只作为脱敏诊断元数据保留。

错误使用稳定 code/message/retryable/request_id/details。RESULT_UNKNOWN 不是普通失败，调用方不得据此创建新幂等键重新购买。

## 7. 并发与幂等部署约束

- CLI 是短生命周期进程；多个 CLI 实例可以同时运行，不能依赖进程内 mutex 作为全局互斥。
- 生产采购必须使用共享的持久化幂等仓储（首选本机 SQLite 数据库文件），通过唯一约束/事务原子占用 `idempotency_key`。
- 每个幂等记录至少保存请求指纹、状态、选中供应商/Offer、供应商订单标识、结果和更新时间。
- 状态至少区分 reserved/submitting/accepted/fulfilled/rejected/result_unknown；其他进程遇到已占用 key 时读取状态，不得再次提交。
- 相同 key 不同请求指纹必须返回冲突；不同 key 是不同采购授权，不能自动合并。
- 进程崩溃后，遗留 submitting 必须先核实供应商订单；核实前保持未知状态，不得自动换供应商或重新提交。
- SQLite 数据库应放在所有调用实例可访问的同一持久化路径。若程序运行在不同机器/容器且不共享同一可靠数据库，则必须改用集中式数据库/锁服务；本项目不通过 HTTP 常驻服务解决这一问题。

## 8. 本地数据库与配置安装

- 同一台机器上的多个采购进程必须共享同一个 SQLite 数据库文件；不得各自创建独立数据库。
- 正式采购通过 `OpenSQLiteStore` 和 `NewServiceWithStore` 注入持久化 Store；仅测试可使用 `NewService` 的内存 Store。
- SQLite 使用主键唯一约束占用幂等键，并在调用供应商写接口前提交 submitting 状态。
- 其他进程遇到 reserved/submitting 记录时不得再次下单；submitting 在核实供应商状态前不可自动重放。
- SQLite 文件必须位于持久化、受控访问的本地目录。跨机器部署必须使用共享的集中式数据库/协调服务。
- 所有 YAML 配置统一位于仓库根目录 `config/`；安装必须将整个目录复制到 `share/unified-cloud-buyer/config/`，不能只安装二进制。

## 9. Go 接口与测试

工具使用纯 Go 类型和 context.Context，不引入 MCP 类型。CLI 与外部适配器复用同一 Tool Handler/Application Service。

测试至少覆盖：多品类能力匹配、供应商筛选、价格上限、价格未知、不可比较报价、无候选、幂等重复、幂等冲突、供应商拒绝、超时 unknown、订单核实和异步履约。默认使用 Fake Provider，不触发真实付费订单。
