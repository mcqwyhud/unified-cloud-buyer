# Go 工程结构与模块边界

> 状态：工程设计提案，尚未创建 Go 源码。目录是初始建议，不应为了提前占位而创建空目录。实现时可根据真实代码调整，但必须保持本文定义的依赖方向和安全边界。

## 1. 设计目标

- 采用 Go 模块化单体，CLI 按需启动，不要求常驻服务。
- 领域规则与供应商差异隔离，避免 provider-specific 分支扩散。
- CLI、测试和未来外部适配器复用同一应用用例与业务工具处理器。
- 业务工具契约稳定、协议无关，不引入 MCP SDK。
- 核心包之间依赖方向清晰，避免循环依赖。
- 初期保持简单，不提前拆成多个 Go module 或微服务。

## 2. 推荐目录结构

```text
unified-cloud-buyer/
├── cmd/
│   └── buyer/
│       └── main.go
├── pkg/
│   └── toolapi/
│       ├── definition.go
│       ├── effect.go
│       ├── result.go
│       └── error.go
├── internal/
│   ├── bootstrap/
│   │   ├── app.go
│   │   └── dependencies.go
│   ├── cli/
│   │   ├── root.go
│   │   ├── provider.go
│   │   ├── product.go
│   │   ├── quote.go
│   │   ├── order.go
│   │   ├── resource.go
│   │   └── config.go
│   ├── domain/
│   │   ├── provider/
│   │   ├── product/
│   │   ├── quote/
│   │   ├── order/
│   │   ├── resource/
│   │   └── policy/
│   ├── application/
│   │   ├── provider/
│   │   ├── catalog/
│   │   ├── procurement/
│   │   └── resource/
│   ├── tools/
│   │   ├── registry/
│   │   ├── handlers/
│   │   ├── definitions/
│   │   └── validation/
│   ├── provider/
│   │   ├── config/
│   │   ├── workflow/
│   │   ├── runtime/
│   │   ├── auth/
│   │   ├── pagination/
│   │   └── transport/
│   └── infrastructure/
│       ├── persistence/
│       │   └── sqlite/
│       ├── secrets/
│       ├── logging/
│       └── clock/
├── schemas/
│   ├── provider/
│   ├── workflow/
│   └── tool/
├── providers/
│   └── demo-cloud/
│       ├── provider.yaml
│       ├── products.yaml
│       └── workflows/
├── migrations/
├── test/
│   ├── fixtures/
│   ├── integration/
│   └── contract/
├── docs/
├── go.mod
├── go.sum
├── Makefile
├── .golangci.yml
├── .gitignore
└── LICENSE
```

目录说明：
- `cmd/buyer`：唯一或主要可执行程序入口，只负责启动 bootstrap。
- `pkg/toolapi`：必要的、协议无关的公开工具契约类型。它不是完整 SDK，不暴露内部业务实现。
- `internal/bootstrap`：组装配置、仓储、供应商运行时、应用服务、工具注册表和 CLI。
- `internal/cli`：Cobra 命令、参数解析、终端输入输出和退出码。
- `internal/domain`：实体、值对象、领域规则和领域错误；不依赖具体数据库、HTTP、Cobra 或供应商。
- `internal/application`：业务用例编排，定义所需仓储/供应商端口并执行业务策略。
- `internal/tools`：工具定义、注册表、输入输出校验和工具处理器；处理器调用 application。
- `internal/provider`：供应商 YAML 加载、工作流解释器、认证、分页及 HTTP 适配。
- `internal/infrastructure`：端口的具体实现，例如 SQLite、Secret Resolver、日志和时钟。
- `schemas`：可版本化的 JSON Schema。Schema 是契约文件，不是 Go 包。
- `providers`：供应商数据配置，不放 Go 代码和真实密钥。
- `migrations`：SQLite schema 迁移。
- `test`：跨包集成、契约和 fixture 测试；简单单元测试优先放在对应包内。

第一阶段不需要创建 Web、daemon、server、mcp、grpc 或多 module 目录。

## 3. 依赖方向

推荐的编译期依赖方向：

```text
cmd/buyer
   |
internal/bootstrap
   |-----------------------------|
   v             v               v
internal/cli  internal/tools  internal/infrastructure
                  |                  |
                  v                  |
            internal/application <---|
                  |
                  v
             internal/domain

internal/application
   |                 |
   v                 v
domain ports     provider ports
                     ^
                     |
              internal/provider
```

约束：
1. domain 不依赖 application、tools、CLI、provider runtime 或 infrastructure。
2. application 可以依赖 domain，并定义自己需要的接口（例如订单仓储、商品目录、供应商能力端口）。
3. infrastructure 和 provider runtime 实现 application 定义的端口；具体实现由 bootstrap 注入。
4. tools 依赖 application 和公开 toolapi 类型；application 不得反向依赖 tools。
5. CLI 可以调用工具注册表或应用服务，但采购规则只能存在于 application/domain。
6. bootstrap 是依赖组装的入口；不要在业务包中使用全局单例或隐式初始化。
7. 禁止循环依赖；跨领域协作通过 application 用例和明确接口完成。

## 4. 公开契约与内部实现的边界

### 4.1 为什么需要 pkg/toolapi

Go 的 `internal` 目录有语言级导入限制。未来 Sui MCP 若以独立 Go 仓库方式嵌入统一云商，不能导入本仓库的 `internal/tools`。因此可将最小稳定契约放在 `pkg/toolapi`，例如：
- 工具 ID 和契约版本。
- Effect 枚举。
- Definition 元数据及 JSON Schema 原文。
- 标准化 Result、Warning 和 Error 类型。
- 与协议无关的调用上下文元数据类型（不得承载调用方可伪造的授权结论）。

### 4.2 不把内部实现全部公开

`pkg/toolapi` 不应暴露：
- domain 内部实体和数据库模型。
- SQLite 连接、仓储实现或文件路径。
- 供应商认证凭证、HTTP Client 和工作流解释器内部类型。
- Cobra 命令或终端 UI 类型。
- MCP SDK 类型或 MCP Session。

工具注册表和 handler 初期保留在 `internal/tools`。是否需要公开一个可嵌入的 runtime facade，等跨仓库集成方式确定后再评审，避免过早承诺 Go API。

### 4.3 传输方式保持未决

未来适配方式可能包括同进程 Go 依赖、受限子进程桥接、HTTP 或其他方式。当前不选择其中任何一种，也不因某种可能性提前实现 server/daemon。无论传输方式如何，边界上的工具 ID、版本、Schema、Effect、错误码和副作用语义必须一致。

## 5. 领域与应用服务划分

建议首批领域边界（详细模型见 [DOMAIN_MODEL.md](DOMAIN_MODEL.md)）：

| 领域包 | 负责内容 | 不负责 |
|---|---|---|
| provider | 供应商身份、能力和配置元数据 | HTTP 请求执行细节 |
| product | 统一商品规格、供应商商品映射 | 价格计算策略 |
| quote | 金额、币种、计费周期、报价时间 | 采购确认 |
| order | 采购意图、订单状态、幂等关联 | 终端交互 |
| resource | 已交付 VPS/IP 资源和生命周期 | 供应商认证 |
| policy | 预算、数量、白名单等纯业务规则 | 读取环境变量或数据库 |

建议应用用例：
- catalog：搜索商品、获取商品、检查库存、获取报价。
- procurement：生成预览、确认采购意图、提交订单、查询订单、有限等待和 unknown 对账。
- resource：列出、查询、续费和释放资源。
- provider：列出供应商和能力。

应用服务负责协调领域对象和端口，不应把 HTTP JSON 解析、CLI 输出或 YAML 文件读取塞入用例。

## 6. 供应商运行时边界

`internal/provider` 负责把通用应用端口转换为供应商 YAML 工作流执行：
- config：发现、解析和校验 provider/product/workflow 配置。
- workflow：工作流模型、静态校验和解释器。
- runtime：步骤执行、执行上下文、资源预算和终止结果。
- auth：认证 profile、Secret Resolver 调用和认证注入。
- pagination：有界分页策略。
- transport：受主机白名单、TLS、重定向、DNS/IP 策略约束的 HTTP 传输。

供应商运行时不得自行决定预算、用户确认和订单状态策略；这些属于领域/应用层。供应商原始响应必须先校验、映射和脱敏，不能直接成为工具输出。

## 7. 工具注册和启动流程

建议启动顺序：
1. 解析 CLI 全局参数和配置目录位置。
2. 加载静态应用配置及供应商定义。
3. 校验配置 Schema 和语义约束。
4. 构建基础设施实现（SQLite、Secret Resolver、HTTP transport、clock、logger）。
5. 构建 provider runtime 和 application services。
6. 创建工具 handlers 并显式注册到 registry。
7. Registry 校验重复 ID、版本、Schema、元数据完整性，然后冻结。
8. 将只读 registry 和依赖注入 CLI 命令。
9. 执行命令，关闭资源并退出。

注册表不得扫描任意 Go 函数并自动暴露；新增工具必须显式注册、声明副作用并有契约测试。配置校验命令可在不执行供应商 API 的情况下运行。

## 8. 测试布局

- domain：纯单元测试，不访问网络和 SQLite。
- application：使用 fake repository/provider port 测试业务策略。
- provider：工作流解释器、HTTP transport、认证和分页的单元/模拟服务测试。
- tools：注册冲突、Schema 校验、错误映射、Effect 元数据和 handler 行为测试。
- integration：通过 SQLite 临时数据库和 httptest.Server 验证真实组装。
- contract：验证工具 Definition、InputSchema、OutputSchema、错误码和兼容性。
- end-to-end：以虚构供应商和模拟 HTTP 服务验证 CLI 全链路。

真实付费供应商 API 不作为普通 CI 测试依赖。

## 9. 工程规范建议

- Go 版本在初始化时选择当前稳定且受支持的版本，并写入 go.mod；不要在文档中永久写死未来版本号。
- 采用标准 Go 格式化与静态检查；CI 至少执行 gofmt 检查、go vet 和 go test ./...。
- 包名简短、单数、全小写；避免 utils、common、misc 等无边界大包。
- 构造函数显式注入依赖；避免 package-level 可变状态。
- 所有 I/O 函数接收 context.Context；网络和数据库操作必须有超时/取消语义。
- 错误使用稳定分类并保留原因链；对用户显示前脱敏。
- 配置、工具 Schema 和数据库迁移均版本化；禁止静默改变既有契约。
- 不为了目录完整而创建空包；按实现顺序逐步引入。

## 10. 建议实施顺序

1. 建立 go.mod、cmd/buyer 和最小 bootstrap。
2. 建立 domain 中最小值对象与错误类型。
3. 建立 application 端口和一个只读用例。
4. 建立 pkg/toolapi 最小契约类型与 internal/tools registry。
5. 建立 fake adapter 和契约测试，验证工具可独立调用。
6. 接入 Cobra，使 CLI 命令调用工具/应用用例。
7. 接入配置加载、provider runtime 和 SQLite。
8. 先实现只读供应商流程，再逐步实现订单写操作。
9. 等工具接口稳定后，再与 Sui MCP 仓库确定适配方式。

## 11. 本阶段明确不做

- 不拆分多个 Go module。
- 不引入微服务、消息队列或必须常驻的后台进程。
- 不实现 MCP Client、MCP Server 或 MCP transport。
- 不提前公开完整内部业务 API。
- 不为未来未知适配方式提前实现 HTTP Server、JSON-RPC 或子进程协议。
- 不将供应商专属业务规则写入 CLI 或 MCP 适配层。
