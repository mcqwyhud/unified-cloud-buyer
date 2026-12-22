# 统一云商（Unified Cloud Buyer）

一个按需执行、配置驱动的通用自动采购工具。调用方提交品类、资源需求和可选采购策略，统一云商自动发现候选、选择商品、提交购买并返回统一结果。

> **项目状态：** 已实现 Go CLI 最小骨架、采购请求与候选选择逻辑、统一 Provider 接口、Purchase Application Service、Provider YAML 首版严格加载器、通用 HTTP Runtime 基础层，以及 SQLite 持久化幂等基础。完整工作流解释器、工具入口和真实供应商接入尚未实现。

## 项目目标

- 一套跨品类统一采购入口，不按 VPS、住宅 IP、GPU、存储、域名等拆分采购流程。
- 通过 Category、Capability Schema 和供应商 YAML 扩展商品与服务。
- 自动发现候选、执行必要的实时校验、按策略选择并提交购买。
- 供应商 API 差异由一个通用 Provider HTTP Runtime 处理。
- CLI 与未来外部工具适配器共用同一 Application Service / Tool Handler。
- 未来由 Sui MCP 适配器负责 MCP 暴露；本项目不实现 MCP Client/Server。
- 按需执行，不启动常驻服务，不监听对外 HTTP 端口。
- 使用共享 SQLite 数据库保护多个本机进程的幂等与采购状态。

## 核心流程

    purchase(category, requirements, optional_policy)
        -> validate
        -> discover offers
        -> check availability / required price / eligibility
        -> filter and select
        -> persist submitting state
        -> submit provider order
        -> persist result / reconcile unknown
        -> return order and delivered resources

## 设计原则

1. 一个采购工具、一套应用服务、一套订单语义。
2. 类别差异通过能力 Schema 表达，供应商差异通过 YAML 表达。
3. 价格是可选决策数据，不是采购流程的前置对象。
4. 默认自动提交；调用方发起 purchase 即授权该次购买副作用。
5. 供应商超时结果必须核实，不得盲目重试。
6. 供应商配置经过校验和审核后才能启用。
7. 标准库优先，最小核心，拒绝无需求的服务化和财务系统。

## 文档导航

- [系统架构](docs/ARCHITECTURE.md)\n- [资源生命周期与续费](docs/RESOURCE_LIFECYCLE.md)
- [通用领域模型（提案）](docs/DOMAIN_MODEL.md)
- [分类与能力体系（提案）](docs/CAPABILITY_SYSTEM.md)
- [价格信息与自动采购策略](docs/PRICING_MODEL.md)
- [Go 工程结构](docs/GO_PROJECT_STRUCTURE.md)
- [业务工具接口契约](docs/TOOL_CONTRACT.md)
- [供应商定义格式](docs/PROVIDER_FORMAT.md)
- [工作流 DSL](docs/WORKFLOW_DSL.md)
- [工作流字段契约](docs/WORKFLOW_CONTRACT.md)
- [开发进度](docs/DEVELOPMENT.md)
- [项目路线图](docs/ROADMAP.md)
- [设计决策](docs/DESIGN_DECISIONS.md)
- [AI 开发协作规范](docs/AI_DEVELOPMENT.md)
- [安全设计](docs/SECURITY.md)

## 本地运行

需要 Go 1.23 或更高版本：

    go run ./cmd/buyer version

程序按需执行命令并退出，不启动 HTTP 服务。

## 安装

在仓库根目录执行：

    make install

或：

    sh install.sh

安装过程会同时安装可执行文件和完整的 `config/` 目录：

- 可执行文件：`/usr/local/bin/buyer`
- 配置目录：`/usr/local/share/unified-cloud-buyer/config/`

可通过 `PREFIX`、`BINDIR`、`DATADIR` 调整安装位置。不要只复制二进制文件，否则供应商配置无法随安装部署。

## 统一配置目录

所有 YAML 配置统一放在仓库根目录的 `config/` 下：

    config/
      providers/
        <provider-id>/
          provider.yaml
          products.yaml
          workflows/
            *.yaml
      capabilities/
        *.yaml

示例配置位于 `config/providers/example/provider.yaml`，使用保留域名 `.invalid`，不可用于真实采购。

## 并发与数据库

正式采购必须使用 `purchase.OpenSQLiteStore` 打开共享数据库，并将该 Store 注入 `purchase.NewServiceWithStore`。同一台机器上的多个进程共享同一个 SQLite 文件即可进行原子幂等占用；数据库文件必须放在持久化目录，不能放在临时目录或随容器销毁的文件系统中。

SQLite 适用于共享同一可靠本地文件的多进程部署。跨机器部署必须替换为集中式数据库/协调层，不能让多台机器各自使用独立 SQLite 文件。当前 CLI 尚未接入采购 Service，因此真实采购闭环仍未开放。

## 开源协议

Apache License 2.0，详见 LICENSE。
