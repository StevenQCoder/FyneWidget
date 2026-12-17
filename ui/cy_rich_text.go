package ui

import "strings"

// cyRichRun 是富文本解析后的同格式片段。
type cyRichRun struct {
	Text string
	Bold bool
	Code bool
}

// cyRichLine 是一行内的连续片段（{br} 分行）。
type cyRichLine []cyRichRun

// cyParseRichText 解析规格 §5 C32/C35 的轻量富文本标记：
// {b}...{/b} 粗体、{br} 换行；allowCode=true 时额外支持 {code}...{/code} 等宽片段。
// 未闭合或未知标记按普通文本原样保留，不 panic。
func cyParseRichText(text string, allowCode bool) []cyRichLine {
	lines := []cyRichLine{{}}
	line := 0
	appendText := func(s string, bold, code bool) {
		if s == "" {
			return
		}
		l := lines[line]
		if n := len(l); n > 0 && l[n-1].Bold == bold && l[n-1].Code == code {
			l[n-1].Text += s
			return
		}
		lines[line] = append(l, cyRichRun{Text: s, Bold: bold, Code: code})
	}
	var parseSegment func(s string, bold, code bool) string
	parseSegment = func(s string, bold, code bool) string {
		for len(s) > 0 {
			idx := strings.IndexByte(s, '{')
			if idx < 0 {
				appendText(s, bold, code)
				break
			}
			if idx > 0 {
				appendText(s[:idx], bold, code)
				s = s[idx:]
			}
			// 当前 s 以 '{' 开头。
			if strings.HasPrefix(s, "{br}") {
				lines = append(lines, cyRichLine{})
				line++
				s = s[len("{br}"):]
				continue
			}
			openB := strings.HasPrefix(s, "{b}")
			openC := allowCode && strings.HasPrefix(s, "{code}")
			if openB || openC {
				var tag, closeTag string
				if openB {
					tag, closeTag = "{b}", "{/b}"
				} else {
					tag, closeTag = "{code}", "{/code}"
				}
				rest := s[len(tag):]
				end := strings.Index(rest, closeTag)
				if end < 0 {
					appendText(tag, bold, code)
					s = rest
					continue
				}
				inner := rest[:end]
				s = rest[end+len(closeTag):]
				if openB {
					parseSegment(inner, true, code)
				} else {
					parseSegment(inner, bold, true)
				}
				continue
			}
			appendText("{", bold, code)
			s = s[1:]
		}
		return s
	}
	parseSegment(text, false, false)
	return lines
}

// cyRichPlainText 返回不含格式标记的纯文本（保留换行）。
func cyRichPlainText(text string, allowCode bool) string {
	lines := cyParseRichText(text, allowCode)
	parts := make([]string, len(lines))
	for i, line := range lines {
		var b strings.Builder
		for _, run := range line {
			b.WriteString(run.Text)
		}
		parts[i] = b.String()
	}
	return strings.Join(parts, "\n")
}
