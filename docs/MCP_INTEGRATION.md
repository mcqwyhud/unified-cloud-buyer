# MCP 相关说明（历史文档更正）

本文件曾将统一云商的需求误解为实现 MCP Client 并连接 Sui MCP。该设计已被撤销，不应作为实现依据。

## 正确方向

统一云商只建设自己的、协议无关的业务工具层，提供稳定的 Go 工具定义和处理器。CLI 调用这些工具；未来由组织现有的 [Sui MCP](https://github.com/mcqwyhud/sui-mcp) 项目适配这些工具并将其暴露为 MCP Tools。

统一云商本身：
- 不实现 MCP Client。
- 不实现 MCP Server。
- 不依赖 MCP SDK 或 MCP transport。
- 不负责 MCP 握手、会话、工具发现或 JSON-RPC。
- 不为 MCP 单独重复实现业务逻辑。

业务工具契约详见 [TOOL_CONTRACT.md](TOOL_CONTRACT.md)。未来 Sui MCP 如何加载和调用工具，应在工具契约稳定后结合 Sui MCP 当时的架构另行协商，不能提前假设采用 Go module、子进程或 HTTP。

## 历史状态

此前关于 STDIO 子进程、Master 凭证、Sui MCP 工具发现和统一云商 MCP Client 的章节均已废止。保留本文件仅为避免历史链接失效；新设计和开发应以工具接口契约及系统架构为准。
