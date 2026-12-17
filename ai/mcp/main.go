// Command triwin-fyne-widget-mcp 是 TriwinFyneWidget 组件库的 MCP（Model Context
// Protocol）服务器，通过 stdio 为 AI 编辑器/代理提供组件文档的实时精确查询能力。
//
// 支持的工具：
//   - list_components    列出全部 43 个组件（编号 / 名称 / 分层 / 描述）
//   - search_components  按中英文名称或关键词模糊搜索组件
//   - get_component      按编号或名称查询单个组件的完整 API（构造器 + 字段 + 枚举取值）
//
// 运行：直接执行二进制（stdin/stdout 收发 newline-delimited JSON-RPC 2.0 消息）。
package main

import (
	"bufio"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

//go:embed data/components.json
var componentsData []byte

const (
	serverName    = "triwin-fyne-widget-mcp"
	serverVersion = "1.0.0"
	protoVersion  = "2024-11-05"
)

// Field 描述组件的单个 Options 字段。
type Field struct {
	Name string   `json:"name"`
	Type string   `json:"type"`
	Enum []string `json:"enum,omitempty"`
}

// Component 是组件元数据（由 data/build-data.mjs 从组件库源码生成）。
type Component struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Ctor        string  `json:"ctor"`
	OptionsType string  `json:"optionsType,omitempty"`
	Signature   string  `json:"signature,omitempty"`
	Layer       string  `json:"layer"`
	Description string  `json:"description"`
	Fields      []Field `json:"fields"`
}

type catalog struct {
	Version    string      `json:"version"`
	Count      int         `json:"count"`
	Components []Component `json:"components"`
}

// ---------- JSON-RPC 2.0 ----------

type rpcMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type toolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

func stringSchema(required ...string) map[string]any {
	props := map[string]any{}
	req := []string{}
	for _, r := range required {
		props[r] = map[string]any{"type": "string"}
		req = append(req, r)
	}
	schema := map[string]any{"type": "object", "properties": props}
	if len(req) > 0 {
		schema["required"] = req
	}
	return schema
}

func tools() []toolDef {
	return []toolDef{
		{
			Name:        "list_components",
			Description: "列出 TriwinFyneWidget 组件库全部 43 个组件（编号、名称、分层、描述）。",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		},
		{
			Name:        "search_components",
			Description: "按中英文名称或关键词模糊搜索组件（匹配编号/名称/描述），返回匹配组件概要。",
			InputSchema: stringSchema("query"),
		},
		{
			Name:        "get_component",
			Description: "按编号（如 C25）或名称（如 CyInput）查询单个组件的完整 API：构造器、Options 字段、类型与枚举取值。",
			InputSchema: stringSchema("id"),
		},
	}
}

// ---------- 工具实现 ----------

func listComponents(cat *catalog) string {
	var b strings.Builder
	fmt.Fprintf(&b, "TriwinFyneWidget 组件库共 %d 个组件：\n\n", len(cat.Components))
	for _, c := range cat.Components {
		fmt.Fprintf(&b, "- %s %s（%s）：%s\n", c.ID, c.Name, c.Layer, c.Description)
	}
	return b.String()
}

func searchComponents(cat *catalog, query string) string {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return "请提供非空 query。"
	}
	var hits []Component
	for _, c := range cat.Components {
		hay := strings.ToLower(c.ID + " " + c.Name + " " + c.Layer + " " + c.Description)
		if strings.Contains(hay, q) {
			hits = append(hits, c)
		}
	}
	if len(hits) == 0 {
		return fmt.Sprintf("未找到与 %q 匹配的组件。", query)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "匹配 %q 的组件 %d 个：\n\n", query, len(hits))
	for _, c := range hits {
		fmt.Fprintf(&b, "- %s %s（%s）：%s\n", c.ID, c.Name, c.Layer, c.Description)
	}
	return b.String()
}

func getComponent(cat *catalog, id string) string {
	id = strings.TrimSpace(id)
	var c *Component
	for i := range cat.Components {
		if strings.EqualFold(cat.Components[i].ID, id) || strings.EqualFold(cat.Components[i].Name, id) {
			c = &cat.Components[i]
			break
		}
	}
	if c == nil {
		return fmt.Sprintf("未找到组件 %q。可用编号 C01–C35、B01–B08。", id)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "## %s %s\n\n", c.ID, c.Name)
	fmt.Fprintf(&b, "- 分层：%s\n- 描述：%s\n", c.Layer, c.Description)
	if c.Signature != "" {
		fmt.Fprintf(&b, "- 构造：`func %s`\n", c.Signature)
	} else {
		fmt.Fprintf(&b, "- 构造：`ui.%s(ui.%s{...})`\n", c.Ctor, c.OptionsType)
	}
	if len(c.Fields) > 0 {
		fmt.Fprintf(&b, "\n### %s 字段\n\n| 字段 | 类型 | 取值 |\n|---|---|---|\n", c.OptionsType)
		for _, f := range c.Fields {
			enum := ""
			if len(f.Enum) > 0 {
				enum = strings.Join(f.Enum, " | ")
			}
			fmt.Fprintf(&b, "| %s | `%s` | %s |\n", f.Name, f.Type, enum)
		}
	}
	return b.String()
}

// ---------- 服务主循环 ----------

type server struct {
	cat     *catalog
	out     *bufio.Writer
	scanner *bufio.Scanner
}

func (s *server) write(v any) {
	data, err := json.Marshal(v)
	if err != nil {
		fmt.Fprintf(os.Stderr, "marshal error: %v\n", err)
		return
	}
	s.out.Write(data)
	s.out.WriteByte('\n')
	s.out.Flush()
}

func (s *server) respond(id json.RawMessage, result any) {
	s.write(rpcMessage{JSONRPC: "2.0", ID: id, Result: mustJSON(result)})
}

func (s *server) respondErr(id json.RawMessage, code int, msg string) {
	s.write(rpcMessage{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: code, Message: msg}})
}

func (s *server) textResult(text string) map[string]any {
	return map[string]any{
		"content": []map[string]any{{"type": "text", "text": text}},
		"isError": false,
	}
}

func (s *server) handle(msg rpcMessage) {
	switch msg.Method {
	case "initialize":
		s.respond(msg.ID, map[string]any{
			"protocolVersion": protoVersion,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": serverName, "version": serverVersion},
		})
	case "tools/list":
		s.respond(msg.ID, map[string]any{"tools": tools()})
	case "tools/call":
		var p struct {
			Name      string            `json:"name"`
			Arguments map[string]string `json:"arguments"`
		}
		if err := json.Unmarshal(msg.Params, &p); err != nil {
			s.respondErr(msg.ID, -32602, "invalid params")
			return
		}
		var text string
		switch p.Name {
		case "list_components":
			text = listComponents(s.cat)
		case "search_components":
			text = searchComponents(s.cat, p.Arguments["query"])
		case "get_component":
			text = getComponent(s.cat, p.Arguments["id"])
		default:
			s.respondErr(msg.ID, -32601, "unknown tool: "+p.Name)
			return
		}
		s.respond(msg.ID, s.textResult(text))
	case "ping":
		s.respond(msg.ID, map[string]any{})
	// 通知类（无 id）不响应；其余未知方法返回错误。
	default:
		if len(msg.ID) > 0 {
			s.respondErr(msg.ID, -32601, "method not found: "+msg.Method)
		}
	}
}

func mustJSON(v any) json.RawMessage {
	data, err := json.Marshal(v)
	if err != nil {
		return json.RawMessage("null")
	}
	return data
}

func main() {
	var cat catalog
	if err := json.Unmarshal(componentsData, &cat); err != nil {
		fmt.Fprintf(os.Stderr, "load components.json: %v\n", err)
		os.Exit(1)
	}

	s := &server{
		cat:     &cat,
		out:     bufio.NewWriter(os.Stdout),
		scanner: bufio.NewScanner(os.Stdin),
	}
	s.scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)

	for s.scanner.Scan() {
		line := strings.TrimSpace(s.scanner.Text())
		if line == "" {
			continue
		}
		var msg rpcMessage
		if err := json.Unmarshal([]byte(line), &msg); err != nil {
			s.write(rpcMessage{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{Code: -32700, Message: "parse error"}})
			continue
		}
		s.handle(msg)
	}
	if err := s.scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "scan error: %v\n", err)
		os.Exit(1)
	}
}
