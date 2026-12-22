# Go 工程结构

> 本文只约定当前采用的目录和依赖边界。不要为了预想中的功能提前创建空目录或抽象。

## 当前目录

```text
cmd/buyer/          程序入口
internal/cli/       CLI 命令
internal/httpapi/   HTTP 协议入口
```

后续按实际实现逐步增加目录，例如：

- `internal/domain`：稳定的领域类型和值对象。
- `internal/application`：被 CLI、HTTP 和业务工具共同调用的用例。
- `internal/provider`：供应商 YAML 加载和通用 HTTP Runtime。
- `internal/store`：SQLite 等持久化实现。

这些目录只有在对应代码出现时才创建，不提前铺设完整目录树。

## 依赖规则

1. `cmd/buyer` 只负责启动程序和处理中断信号。
2. CLI 与 HTTP Handler 只负责输入输出、身份上下文和协议转换，不实现采购业务规则。
3. Application Service 是业务用例的唯一实现；不同入口复用它。
4. Domain 不依赖 HTTP、CLI、数据库或供应商实现。
5. Provider Runtime 只负责按受限配置调用供应商 API，不决定统一订单规则。
6. 基础设施实现应用层需要的接口，不反向污染领域模型。

## 实现约束

- 一个 Go module、一个可执行程序、模块化单体。
- 优先使用 Go 标准库；只有真实需求能明显降低复杂度时才引入依赖。
- 不为了接口数量、目录整齐或理论扩展性创建抽象。
- 不按商品类别建立独立包、HTTP 客户端或采购流程。
- 业务工具层需要时再实现；不引入 MCP SDK。
- 不提前创建 Web UI、daemon、微服务、消息队列或插件系统。
- 每个新增包必须有明确职责和实际调用方。
