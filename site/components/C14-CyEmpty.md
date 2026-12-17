# C14 CyEmpty

> 04 数据展示 · 带图标、标题与描述的只读空状态占位。

## 定位

带图标、标题与描述的只读空状态占位。

## 基础用法

```go
ui.NewCyEmpty(ui.CyEmptyOptions{
	Icon: /* string */,
	Title: /* string */,
	Description: /* string */,
	})
```

## 构造签名

`ui.NewCyEmpty(ui.CyEmptyOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Icon | `string` | — |
| Title | `string` | — |
| Description | `string` | — |
| Compact | `bool` | — |

## 效果演示

![CyEmpty default](C14-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
