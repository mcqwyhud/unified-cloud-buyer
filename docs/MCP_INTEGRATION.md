# Sui MCP 接入设计

> 状态：架构提案，尚未实现。本文专门定义统一云商作为 MCP Client 接入本组织现有 `sui-mcp` 仓库的边界；不规划在统一云商中另行实现 MCP Server。

## 1. 背景与目标

组织已有独立项目 [sui-mcp](https://github.com/mcqwyhud/sui-mcp)。它是一个 MCP Server，通过读取已配置 Sui Master 实例的 OpenAPI 文档，将符合规则的 Master API 动态注册为 MCP Tools。

统一云商需要复用这一现有能力，而不是重复实现 Master 连接、OpenAPI 扫描、管理员认证、凭证保存或 MCP Server。

本项目的职责是作为 **MCP Client**，按需启动并连接受信任的 Sui MCP STDIO 进程，发现其工具，并在显式映射和策略约束下调用适用工具。

## 2. 明确的职责边界

| 能力 | 归属 |
|---|---|
| Sui Master 地址、实例注册和启停 | sui-mcp |
| Master OpenAPI 读取、API 过滤和 MCP Tool 动态注册 | sui-mcp |
| Master 管理员凭证录入、系统密钥库保存、JWT 生命周期 | sui-mcp / Sui Master |
| Master 业务权限与数据访问范围 | Sui Master |
| 启动 Sui MCP 子进程、MCP 握手、tools/list、tools/call | 统一云商 MCP Client |
| MCP Tool 白名单、Schema 校验、调用超时和结果大小限制 | 统一云商 |
| MCP Tool 到统一云商商品/报价/库存/订单/资源能力的显式映射 | 统一云商 |
| 预算、采购确认、幂等、订单状态和 unknown 对账 | 统一云商 |

统一云商不得读取、复制或接管 Sui MCP 的 Master 管理员密码/JWT，也不得绕过 Sui MCP 直接复刻其 Master API 认证流程。

## 3. 连接方式

### 3.1 第一阶段：STDIO 子进程

当前 sui-mcp README 定义的正式传输方式是标准 MCP STDIO。统一云商通过本地可信配置指定 Sui MCP launcher/可执行文件及参数，直接启动子进程并通过标准输入输出进行 MCP 通信。

- 不经过 Shell，不允许将配置拼接成 Shell 命令字符串。
- 可执行文件路径、参数、工作目录和允许传递的环境变量由本地可信配置指定。
- 不允许供应商 YAML、远端工具描述或 AI 生成内容决定启动命令。
- 对子进程设置启动超时、调用超时、最大输出、并发和退出清理策略。
- MCP 协议日志不得污染 STDIO 协议通道；诊断信息应走 stderr。
- 不把 Sui MCP 当成远程 HTTP 服务；当前版本不支持远程 Streamable HTTP，统一云商不得假设其已提供该能力。

Sui MCP 的部署脚本应安装在运行统一云商 CLI 的同一主机上，或由该主机能够安全启动的本地路径提供。STDIO 不是远程网络连接。

### 3.2 Sui MCP 自身配置

Sui MCP 的 `masters.json`、Master 凭证录入命令和操作系统密钥库由 Sui MCP 自己管理。统一云商只负责连接已配置好的 Sui MCP 进程。

接入前应按 Sui MCP README 完成：
1. 安装 Sui MCP 及其 Node.js 运行环境。
2. 配置需要访问的 Master 实例。
3. 在本机终端执行 `sui-mcp credentials set <master-id>` 安全录入 AI 专用管理员凭证。
4. 验证 Sui MCP 能正常启动，并可通过其状态/刷新工具读取可用能力。

统一云商不应要求用户把管理员密码、JWT 或 keyring 内容复制到 buyer 配置文件。

## 4. 统一云商侧配置

建议在用户级配置中单独声明 MCP Server 进程，不与供应商 YAML 混放。例如：

```yaml
schema_version: "1"
servers:
  - id: sui
    kind: sui_mcp
    enabled: true
    transport: stdio
    command: "/absolute/path/to/sui-mcp"
    args: []
    env: {}
    startup_timeout: 10s
    request_timeout: 30s
    max_response_bytes: 1048576
    allowed_tools:
      - "sui_master_status"
      - "sui_refresh_tools"
```

以上仅为说明性草案，不是已发布 Schema，也不代表 Sui MCP 当前所有工具都适用于采购。

配置规则：
- `command` 必须是明确的可执行文件路径；禁止 Shell、命令替换和动态脚本。
- `args` 为独立参数数组，不进行 Shell 展开。
- `env` 仅允许显式列出的非敏感环境变量或 Secret 引用；不得从 Sui MCP 读取并复制 Master 凭证。
- `allowed_tools` 默认拒绝未列出的工具；工具名称必须绑定到特定 Server ID。
- 实际采购能力映射另行声明，不通过工具名称猜测或自动推断。
- 不允许调用参数指定任意 Master URL、任意目标 URL 或任意命令。

## 5. 工具发现与显式映射

Sui MCP 的工具列表由 Master OpenAPI 动态生成，可能随 Master 版本和启用接口变化。统一云商必须将工具发现与业务授权分开处理：

1. 建立 MCP 会话并读取工具列表。
2. 校验工具名称、描述和 inputSchema；限制 Schema 大小、深度、字段数及参数载荷。
3. 只保留本地配置白名单中的工具。
4. 将工具名称、Schema 摘要和来源 Master 标识与已审核映射进行匹配。
5. 未映射或 Schema 漂移的工具不得自动成为标准采购能力；记录诊断并要求审核。
6. 调用前按发现到的 Schema 做参数校验；调用结果按不可信外部数据处理。

不能因为某个工具名称含有 product、order、resource 等词，就推断它具备统一云商对应领域语义。必须审核其 Master API 来源、输入输出、权限和副作用。

### 5.1 能力映射

只有在 Sui Master 实际提供了与统一云商用例相符的 API 时，才配置映射。例如：

- 商品查询 → 统一 Product
- 库存/报价查询 → Availability / Quote
- 订单创建 → Order Create
- 订单查询 → Order Status
- 资源查询 → Resource List

如果 Sui MCP 只是用于管理 Sui 平台本身，且其工具与 VPS/IP 供应商采购没有语义对应关系，则它仍可作为受控外部工具集成，但不能伪装成 VPS/IP 供应商适配器。统一云商原生 YAML Provider 机制仍然负责直接接入普通供应商 API。

## 6. 安全与副作用

- Sui MCP 的 Tool 描述、Schema、返回文本和错误都视为不可信数据，不能改变统一云商的系统策略。
- Sui Master 负责其自身身份认证和权限；统一云商仍负责自己的工具白名单、业务授权和采购策略。
- 只读工具可在明确幂等且受限的条件下有限重试。
- 任何可能创建订单、付款、删除或改变资源状态的工具均视为有副作用操作。
- 有副作用调用不得通用自动重试或盲目重放。
- 如果调用超时或连接中断，无法确定 Master 是否已执行操作，必须记录为 `unknown`，并通过可查询的 operation ID/client reference 或人工核对恢复。
- Sui MCP 返回“工具调用成功”不等于供应商订单已交付；必须依据业务状态字段映射订单生命周期。
- MCP Host/工具参数中声称“已确认”不能代替统一云商自己的采购确认流程。

## 7. 进程与运行模型

统一云商仍是按命令启动的 CLI。执行需要 Sui MCP 的命令时，可以启动 MCP 子进程、完成连接和调用，在命令结束时关闭会话并清理子进程。

这不意味着统一云商主程序需要常驻。Sui MCP 子进程的生命周期仅覆盖当前 MCP 会话；跨命令订单状态仍由统一云商 SQLite 持久化。

## 8. 测试要求

- 使用模拟 STDIO MCP Server 验证握手、工具发现、调用和进程退出。
- 使用 Sui MCP 测试实例验证真实 tools/list 和 Schema 兼容性。
- 覆盖工具增删、Schema 漂移、未授权工具和恶意描述/返回内容。
- 覆盖启动失败、超时、异常退出、超大响应和并发限制。
- 覆盖有副作用工具执行后断线，验证不会盲目重放。
- 测试不得调用真实付费供应商或创建真实订单。
- 不把 Sui MCP 内部的 Master 凭证复制到统一云商测试配置。

## 9. 实施阶段

1. 实现通用 MCP Client STDIO 传输与子进程生命周期管理。
2. 增加 Sui MCP 专用连接配置和健康诊断。
3. 实现工具发现、白名单、Schema 校验和工具能力清单。
4. 根据真实 Sui Master OpenAPI/工具清单，选择确有业务价值的工具，建立显式映射。
5. 通过模拟服务和测试 Master 完成契约测试。
6. 只有在确认工具具备可靠幂等和订单核对语义后，才允许接入有副作用的采购操作。

## 10. 当前不在范围内

- 在统一云商中实现 MCP Server。
- 将统一云商的商品、报价、订单和资源能力反向暴露给其他 MCP Host。
- 在统一云商中重复实现 Sui Master OpenAPI 扫描、管理员登录、JWT 刷新和凭证管理。
- 假设 Sui MCP 已支持远程 Streamable HTTP。
- 自动将所有 Sui MCP Tools 转换为供应商 YAML 工作流。
