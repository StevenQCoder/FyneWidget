# C17 CyAvatar

> 04 数据展示 · 文本首字或图标头像，支持尺寸与主/弱色调。

## 定位

文本首字或图标头像，支持尺寸与主/弱色调。

## 基础用法

```go
ui.NewCyAvatar(ui.CyAvatarOptions{
	Text: /* string */,
	Icon: /* string */,
	Size: /* float32 */,
	})
```

## 构造签名

`ui.NewCyAvatar(ui.CyAvatarOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Text | `string` | — |
| Icon | `string` | — |
| Size | `float32` | — |
| Tone | `string` | — |

## 效果演示

![CyAvatar default](C17-default.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
