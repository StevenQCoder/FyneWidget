# TriwinFyneWidget MCP 服务器

为 AI 编辑器 / 代理提供组件库文档的**实时、精确查询**能力。通过 stdio 收发 JSON-RPC 2.0 消息（MCP 协议 `2024-11-05`）。

## 功能

| 工具 | 说明 |
|---|---|
| `list_components` | 列出全部 43 个组件（编号 / 名称 / 分层 / 描述） |
| `search_components` | 按中英文名称或关键词模糊搜索组件 |
| `get_component` | 按编号（`C25`）或名称（`CyInput`）查询完整 API：构造器、Options 字段、类型与枚举取值 |

## 构建

```bash
cd ai/mcp
go build -o triwin-fyne-widget-mcp .
```

> 仅依赖 Go 标准库，无第三方依赖；数据经 `//go:embed data/components.json` 内嵌为单一可执行文件。

## 接入 AI 编辑器

### Cursor / Claude Desktop / 其他支持 MCP 的编辑器

在 MCP 配置中登记本服务器（以 Cursor 的 `.cursor/mcp.json` 为例）：

```json
{
  "mcpServers": {
    "triwin-fyne-widget": {
      "command": "/绝对路径/triwin-fyne-widget-mcp"
    }
  }
}
```

Claude Desktop 编辑 `claude_desktop_config.json` 的 `mcpServers` 同结构；也可用 `npx`/`go run` 方式：

```json
{ "mcpServers": { "triwin-fyne-widget": { "command": "go", "args": ["run", "."], "cwd": "/path/to/TriwinFyneWidget/ai/mcp" } } }
```

## 使用示例

在 AI 编辑器中直接提问：

- “TriwinFyneWidget 有哪些表单组件？”
- “CyButton 组件有哪些属性？”
- “如何使用 CyInput 做必填校验？”
- “检查这段代码是否正确使用了 CyForm 组件。”

AI 会自动调用 MCP 服务获取最新组件元数据。

## 数据来源

`data/components.json` 由 `data/build-data.mjs` 从组件库源码生成（读取 Skills 的 `references/api/model.json` + 组件描述表）。组件库更新后重跑：

```bash
cd ai/mcp
node data/build-data.mjs   # 重新生成 components.json
go build -o triwin-fyne-widget-mcp .
```

## 结合 llms.txt 与 Skills 使用

为获得最佳 AI 辅助开发体验，三者配合：

- **llms.txt**（仓库根）——为 AI 提供组件库完整上下文与文档导航。
- **MCP**（本目录）——提供实时、精确的 API 查询能力。
- **Skills**（`../skills/triwin-fyne-widget/`）——提供标准化的代码生成与用法校验能力。

## 手动测试

```bash
# 依次输入以下行（每行一条 JSON），观察 stdio 输出：
printf '%s\n' \
  '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}' \
  '{"jsonrpc":"2.0","method":"notifications/initialized"}' \
  '{"jsonrpc":"2.0","id":2,"method":"tools/list"}' \
  '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"get_component","arguments":{"id":"C25"}}}' \
  | go run .
```
