# Workflow Contract 历史草案（暂缓）

> 本文档不是当前实现契约。项目已收敛为轻量 SDK/CLI，不实现 DAG Workflow Interpreter、CEL 或多步骤执行引擎。

当前供应商调用由 `config/providers/<id>/provider.yaml` 中的单次 HTTP operation 和受限字段映射描述。真实 API 如果确实需要多步骤交互，应先报告最小通用能力缺口，不得把本文中的步骤、状态机或持久化执行模型当成已支持能力。

当前实际能力见：
- [Provider Format](PROVIDER_FORMAT.md)
- [Tool Contract](TOOL_CONTRACT.md)
- [Architecture](ARCHITECTURE.md)
