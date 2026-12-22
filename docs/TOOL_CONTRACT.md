# 业务工具接口契约

> 状态：架构设计提案，尚未实现。工具层是协议无关的业务入口；未来 Sui MCP 负责适配和 MCP 暴露。

## 1. 目标与边界

工具封装稳定业务用例，供 CLI、测试和未来外部适配器复用。统一云商不实现 MCP Client/Server，不依赖 MCP SDK。适配器不得绕过应用层、采购策略、授权、确认、幂等和订单核对。

工具应以通用交易与目录语义为基础，不能把 VPS/IP 固定为唯一资源类型。Product、Offer、Quote、Order、Fulfillment、Resource、Entitlement 和能力扩展见 [DOMAIN_MODEL.md](DOMAIN_MODEL.md)。

能力 Schema 是领域属性契约，业务工具 Schema 是应用用例契约，二者分别版本化。工具可引用能力 ID、Schema 版本和操作 ID，但不得允许调用方覆盖 effect、确认、权限或幂等策略。分类/能力注册与兼容规则见 [CAPABILITY_SYSTEM.md](CAPABILITY_SYSTEM.md)。

## 2. Go 接口原则

使用纯 Go 类型和 context.Context，不引入 MCP 类型。建议概念接口：

    type Tool interface {
        Definition() Definition
        Execute(ctx context.Context, input json.RawMessage) (Result, error)
    }

Definition 至少包含稳定 ID、契约版本、描述、InputSchema、OutputSchema、Effect、确认要求、超时和 tags。注册表显式注册并冻结；禁止自动暴露任意函数。

## 3. 输入输出

- JSON 对象、snake_case 字段。
- 所有字段有 Schema；拒绝未声明字段，除非明确允许。
- 金额使用精确十进制字符串和币种，不使用浮点数。
- 数量包含单位；时间使用 RFC 3339。
- Product ID、ProviderOffer ID、Provider SKU、Resource ID、Provider Resource ID 必须区分。
- 类别属性通过 Capability Schema 校验；不得透传无约束供应商 JSON。
- 输出统一封装 data、warnings、request_id；data 使用领域契约结构。
- 错误使用稳定 code/message/retryable/request_id/details；RESULT_UNKNOWN 不能当普通失败自动重试。

## 4. 首批工具目录（提案）

| 工具 ID | 用途 | Effect |
|---|---|---|
| provider.list | 列出供应商 | read |
| catalog.category.list | 列出分类 | read |
| catalog.capability.list | 列出标准能力及版本 | read |
| product.search | 按分类、能力、规格搜索统一商品 | read |
| product.get | 获取统一商品详情 | read |
| offer.list | 列出商品的供应商销售项 | read |
| offer.get | 获取供应商销售项详情 | read |
| quote.get | 获取报价快照 | read |
| availability.check | 检查可用性 | read |
| order.preview | 生成采购预览和策略检查 | read |
| order.create | 提交已确认采购意图 | write |
| order.get | 查询订单 | read |
| fulfillment.get | 查询履约状态 | read |
| resource.list | 列出已交付资源 | read |
| resource.get | 获取资源详情 | read |
| entitlement.list | 列出授权/订阅权益 | read |
| usage.query | 查询按量用量 | read |
| resource.action | 执行某能力声明的生命周期操作 | 按操作定义 |

resource.action 必须引用明确 capability operation，不能接受任意供应商 API 路径或方法。write/destructive 的确认策略由服务端决定。

## 5. 副作用与安全

read、write、destructive 等级不可由调用方参数覆盖。写操作必须经过授权、预算、确认、幂等和持久化。可能已生效但结果不明时返回 RESULT_UNKNOWN 并保留对账信息。适配器不得把工具调用成功等同于履约成功。

## 6. 未来 Sui MCP 适配

Sui MCP 只暴露经过显式白名单允许的工具，按工具契约版本映射参数、结果和错误。具体加载/调用方式待跨仓库评估；本仓库不预设 Go module、子进程或 HTTP 方案。

## 7. 测试

工具需覆盖输入/输出 Schema、错误、取消、超时、Effect、授权、幂等和 unknown。测试至少使用多种不同类别商品验证，不可只用 VPS/IP 样例。
