# 业务工具接口契约

> 状态：架构设计提案，尚未实现。本文定义统一云商自身的业务工具层，供 CLI 调用，并为未来 Sui MCP 适配器提供稳定的 Go 接口。本文不定义 MCP 协议实现。

## 1. 目标与边界

统一云商将商品、报价、库存、订单和资源等业务用例封装为独立工具（Tool）。工具是应用层稳定入口，不是 CLI 命令的简单包装，也不是 MCP Tool 的协议实现。

目标：
- 每个业务用例只有一份实现。
- CLI、测试和未来外部适配器调用同一份工具实现。
- 工具具有稳定 ID、版本、输入/输出契约和错误语义。
- 工具元数据可被未来 Sui MCP 适配器读取并映射。
- 工具执行始终经过统一应用层、领域规则和安全策略。

明确不做：
- 统一云商不实现 MCP Client 或 MCP Server。
- 统一云商不依赖 MCP SDK、MCP transport 或 MCP session。
- 工具层不负责协议握手、工具发现网络协议或 MCP JSON-RPC。
- 不允许未来适配器绕过统一云商业务校验直接调用供应商工作流。

## 2. 分层关系

    CLI ───────────────────┐
    测试 / 内部调用 ────────┼──> 业务工具注册表与处理器
    未来 Sui MCP 适配器 ───┘               |
                                          v
                                      应用服务层
                                          |
                                    领域模型与策略
                                          |
                              YAML Provider / HTTP
                                          |
                                      供应商 API

工具层是应用层的入口门面（Application Facade）。工具处理器可以调用应用服务；不得把业务规则放在 CLI 命令或未来 MCP 适配器里。

未来 Sui MCP 项目可以依据本契约，为每个工具注册协议侧定义，并将请求转换为统一云商工具输入、将工具结果转换为 MCP 返回内容。该适配工作属于 Sui MCP 或独立适配项目，不属于统一云商核心。

## 3. Go 接口设计原则

工具层使用纯 Go 类型和标准 context.Context，不引入 MCP SDK 类型。建议的概念接口如下，最终签名以实现评审为准：

    type Tool interface {
        Definition() Definition
        Execute(ctx context.Context, input json.RawMessage) (Result, error)
    }

    type Definition struct {
        ID           string
        Version      string
        Description  string
        InputSchema  json.RawMessage
        OutputSchema json.RawMessage
        Effect       Effect
    }

    type Result struct {
        Data      json.RawMessage
        Warnings  []Warning
        RequestID string
    }

接口约束：
- ID 使用稳定的小写命名，例如 product.search、order.create。
- Version 独立于程序版本；只有输入/输出不兼容变更才提升主版本。
- InputSchema 和 OutputSchema 使用 JSON Schema，初期固定明确的草案版本。
- Execute 接受调用上下文，必须遵守 context cancellation 和统一超时策略。
- 输入先做 JSON 解码、结构校验和语义校验；禁止忽略未知字段，除非契约明确允许扩展字段。
- 输出必须符合 OutputSchema；不得直接返回供应商原始响应。
- 工具实现不直接读终端、不解析 CLI flags、不调用 MCP SDK。
- Definition 返回的元数据应确定且不包含 Secret、动态凭证或用户私有数据。

工具注册表应在启动时构建并冻结。重复 ID、无效版本、无效 Schema、缺少处理器均应启动失败；不得在运行时静默覆盖工具。

## 4. 工具定义契约

每个工具定义至少包括：

| 字段 | 含义 |
|---|---|
| id | 稳定唯一标识，例如 product.search |
| version | 工具契约版本 |
| title | 面向用户的短名称 |
| description | 用途、边界和重要副作用 |
| input_schema | 输入 JSON Schema |
| output_schema | 输出 JSON Schema |
| effect | read、write 或 destructive |
| requires_confirmation | 是否需要明确用户确认 |
| timeout | 工具最大执行时间 |
| tags | 用于分类和适配筛选的稳定标签 |

effect 和 requires_confirmation 是业务安全元数据，不能由外部调用者在请求参数中覆盖。工具定义也不能仅依赖 description 中的自然语言表达安全要求。

## 5. 输入、输出与错误

### 输入
- 使用 JSON 对象作为跨边界数据格式。
- 字段名使用 snake_case。
- 必须字段、默认值、枚举、范围、长度和格式在 Schema 中明确声明。
- 金额使用明确币种和精度的结构，不使用浮点数表达金额。
- 时间使用 RFC 3339 / ISO 8601，明确时区。
- 分页参数必须有上限；不得接受无限制的 page size。
- 供应商原始 ID 与统一云商内部 ID 应明确区分。

### 输出

建议成功结果统一为：

    {
      "data": {},
      "warnings": [],
      "request_id": "req_..."
    }

data 的具体结构由每个工具的 OutputSchema 定义。不得把所有工具的领域结果压成无类型字符串。

错误不作为普通成功数据返回。内部使用稳定结构化错误，外部协议适配器再映射为其协议错误：
- code：稳定机器码。
- message：安全、可读的说明。
- retryable：是否允许调用方在满足条件时重试。
- request_id：关联 ID。
- details：可选、脱敏且不含敏感凭证的结构化上下文。

建议首批错误码：

| 错误码 | 含义 |
|---|---|
| INVALID_ARGUMENT | 输入结构或参数不合法 |
| NOT_FOUND | 目标商品、订单或资源不存在 |
| UNSUPPORTED | 当前供应商/资源不支持该能力 |
| POLICY_DENIED | 预算、白名单或业务策略拒绝 |
| CONFIRMATION_REQUIRED | 尚未完成必要确认 |
| CONFLICT | 状态冲突或幂等键冲突 |
| RATE_LIMITED | 供应商或本地限流 |
| UPSTREAM_ERROR | 上游供应商明确返回失败 |
| RESULT_UNKNOWN | 请求可能生效但结果无法确认 |
| INTERNAL_ERROR | 未预期的内部错误 |

不得把 RESULT_UNKNOWN 映射为普通失败后自动重试。

## 6. 副作用、确认与幂等

每个工具必须声明副作用等级：
- read：只读，不改变远端业务状态。
- write：创建或修改业务对象，例如创建订单、续费、开通资源。
- destructive：删除、取消、释放或其他不可逆/高风险操作。

执行规则：
1. read 工具可在有界超时与明确幂等条件下重试。
2. write / destructive 工具必须走统一应用服务的授权、预算和确认策略。
3. 是否需要确认由服务端策略决定，不能相信调用方传入 confirmed: true。
4. 需要确认时，应先生成可审阅的采购意图/确认摘要；确认凭证应绑定具体操作、商品、数量、价格、币种和有效期。
5. 写操作必须尽可能使用本地 operation ID 和供应商支持的幂等键。
6. 可能已发送后发生超时/断连时，返回 RESULT_UNKNOWN 并持久化核对信息；禁止盲目重放。
7. 适配器不得把工具调用成功等同于订单交付成功。

## 7. 首批工具目录（提案）

| 工具 ID | 用途 | Effect | 备注 |
|---|---|---|---|
| provider.list | 列出已配置供应商 | read | 不泄露认证信息 |
| product.search | 按资源类型、区域、规格搜索商品 | read | 返回统一商品模型 |
| product.get | 获取商品详情 | read | 区分统一 ID 和供应商 ID |
| quote.get | 获取指定商品报价 | read | 返回币种、计费周期和采集时间 |
| inventory.check | 查询库存/可用性 | read | 不把未知当作有货 |
| order.preview | 生成采购预览与策略检查 | read | 不提交订单；返回确认摘要 |
| order.create | 提交已授权采购意图 | write | 需要确认/幂等/unknown 处理 |
| order.get | 查询订单状态 | read | 支持本地订单 ID |
| resource.list | 列出已购资源 | read | 支持过滤和分页 |
| resource.get | 获取资源详情 | read | 敏感字段按权限筛选 |
| resource.renew | 续费资源 | write | 需要费用展示、确认和幂等 |
| resource.release | 释放资源 | destructive | 默认强确认；供应商支持时先预览 |

工具名是稳定 API，不应因为 CLI 命令名称调整而随意更改。CLI 命令可以调用一个或多个工具，但工具不是 CLI 的子进程。

## 8. 未来 Sui MCP 适配要求

未来适配时建议遵循：
1. Sui MCP 读取统一云商导出的工具定义（ID、版本、描述、InputSchema、OutputSchema、副作用元数据）。
2. Sui MCP 为每个允许暴露的工具建立明确映射，不自动暴露所有内部函数。
3. 调用时将 MCP 参数按 Schema 校验后转换为工具输入。
4. 调用统一云商工具处理器，并把结构化结果映射为 MCP 内容。
5. 将统一云商错误码映射为适当的 MCP 错误响应；RESULT_UNKNOWN 必须保留其语义。
6. 不把凭证、内部文件路径、环境变量、SQLite 位置或供应商原始敏感响应暴露给 MCP Host。
7. 适配器版本必须声明支持的工具契约版本；不兼容时拒绝注册，而不是猜测字段。
8. 有副作用工具必须保留确认、授权、幂等和未知结果处理语义，不得由适配器绕过。

未来 Sui MCP 具体如何加载/调用统一云商工具（Go module 依赖、子进程、HTTP 或其他方式），需要结合 Sui MCP 当时的架构另行设计。本项目当前只定义协议无关工具契约，不预设两仓库的部署耦合方式。

## 9. 测试与验收

- 每个工具均有输入 Schema 正向/反向测试。
- 每个工具均有输出 Schema 测试。
- 错误码、超时、取消和 request_id 行为有测试。
- 只读、写入和破坏性工具的策略测试互相隔离。
- order.create 覆盖重复调用、幂等冲突、超时 unknown 和对账恢复。
- 工具注册表覆盖重复 ID、无效 Schema、版本冲突和确定性输出。
- 使用契约测试验证未来适配器能消费定义和调用处理器；不得依赖 MCP SDK 才能测试工具本身。
- 测试默认使用模拟供应商，不触发真实付费采购。

## 10. 待评审事项

- Go Tool 接口最终采用 JSON RawMessage 还是强类型泛型处理器。
- JSON Schema 采用的草案版本及验证库。
- 工具契约版本规则和兼容性窗口。
- 工具定义是由代码静态注册，还是由代码定义后导出 JSON 清单。
- 未来 Sui MCP 通过何种集成方式消费工具；这属于跨仓库后续设计，不影响当前工具层先行实现。
