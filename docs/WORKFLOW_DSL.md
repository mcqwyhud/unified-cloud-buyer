# Workflow DSL 历史提案（暂缓）

> **本文件为早期设计草案，不是当前产品能力或实施计划。** 项目已决定优先保持轻量，不实现 Workflow DAG、Interpreter、CEL 或任意多步骤工作流。当前供应商操作使用 provider.yaml 中简单声明式 HTTP operation 和受限字段映射。

若未来真实 API 证明单次 HTTP operation 无法表达必要流程，应先评估最小可复用能力；不得直接按本文提案建设通用工作流平台。

当前能力请阅读：
- [Provider Format](PROVIDER_FORMAT.md)
- [Architecture](ARCHITECTURE.md)
- [Development Status](DEVELOPMENT.md)
