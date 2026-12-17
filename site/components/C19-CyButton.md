# C19 CyButton

> 05 交互表单 · primary/ghost/danger 等七种按钮形态。

## 定位

primary/ghost/danger 等七种按钮形态。

## 基础用法

```go
ui.NewCyButton(ui.CyButtonOptions{
	Text: /* string */,
	Icon: /* string */,
	Kind: /* string */,
	})
```

## 构造签名

`ui.NewCyButton(ui.CyButtonOptions{...})`

## 参数

| 字段 | 类型 | 可选值 |
|---|---|---|
| Text | `string` | — |
| Icon | `string` | — |
| Kind | `string` | — |
| Size | `string` | — |
| Radius | `float32` | — |
| Disabled | `bool` | — |
| A11yLabel | `string` | — |
| OnTapped | `func()` | — |

## 效果演示

![CyButton kind primary](C19-kind-primary.svg)

![CyButton kind ghost](C19-kind-ghost.svg)

![CyButton kind danger](C19-kind-danger.svg)

![CyButton kind success](C19-kind-success.svg)

![CyButton kind warn](C19-kind-warn.svg)

![CyButton kind block](C19-kind-block.svg)

![CyButton kind top](C19-kind-top.svg)

> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。
