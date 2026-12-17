# B08 HelpDialog

> 07 业务 · 两栏帮助弹窗：左侧目录、右侧正文滚动、底部分页器。

## 定位

两栏帮助弹窗：左侧目录、右侧正文滚动、底部分页器。

## 基础用法

```go
ui.NewHelpDialog(ui.B08HelpOptions{
	Pages: /* []HelpPage */,
	Page: /* int */,
	OnPageChange: /* func(page int) */,
	})
```

## 构造签名

`ui.NewHelpDialog(ui.B08HelpOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Pages | `[]HelpPage` | — |
| Page | `int` | — |
| OnPageChange | `func(page int)` | — |
| OnClose | `func()` | — |
| Compact | `bool` | — |

## 效果演示

![HelpDialog default](B08-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
