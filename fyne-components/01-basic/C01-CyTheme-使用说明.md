# C01 · CyTheme 主题（设计令牌） — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C01` |
| 组件名称 | `CyTheme`（主题） | 所属分层 | 01 基础（`01-basic`） |
| 对应 Element Plus | `el-config-provider`（ConfigProvider） | 实现文件 | `ui/cy_theme.go` |
| 规格基线 | 规格书 v1.0 §5 C01 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C01-CyTheme-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

全局主题对象：把 §1.3 的颜色 / 字体 / 字号 / 断点令牌封装为 `fyne.Theme` 实现，供全部 Cy 组件统一取色、取字与判定档位；是唯一允许集中声明原始色值的地方。

**与 Element Plus 的对应（规格 §5 推演依据）**：对应 `el-config-provider` + Element Plus CSS 变量体系（`--el-color-primary` 等设计令牌），Fyne 无 CSS 变量，改为 `fyne.Theme` 接口实现 + `Palette` 注册表。

## 2. 适用场景

规格 §5 列明的适用场景：

- 全局唯一主题实例，集中提供颜色、字体、尺寸与断点状态
- 所有 `Cy*` 自定义组件通过它取色，Fyne 原生控件通过其 `fyne.Theme` 实现取色

## 3. 基础用法

```go
// 启动时设置一次（main 或 app 初始化阶段）
pal := ui.DefaultCyPalette()
theme := ui.NewCyTheme(ui.CyThemeOptions{
    Palette:     pal,
    FontRegular: fonts.NotoSansSCRegular, // go:embed，务必含中文字形
    FontBold:    fonts.NotoSansSCBold,
    FontMono:    fonts.MonoRegular,
    BaseScale:   14,
    Compact:     false,
    Breakpoint:  ui.BPWide,
})
a.Settings().SetTheme(theme)
```

`NewCyTheme` 只构造主题对象；必须再交给 `a.Settings().SetTheme(theme)` 才生效，且要在创建任何 Cy 组件之前完成。之后组件内部通过 `theme.Color(...)` / `theme.Font(...)` / `theme.Size(...)` 取值，示例里需要显式颜色时直接用调色板字段（如 `pal.Primary`）。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 全局默认（1920×1080） | `Palette: DefaultCyPalette()`，`BaseScale: 14`，`Compact: false`，`Breakpoint: BPWide`；顶栏 `ShowMeta=true`（§1.4） |
| 1366×768 工控机 | `Compact: true`，`Breakpoint: BPCompact`，`BaseScale: 13.5`；卡片头更紧凑、顶栏图标 44px |
| 1401–1500 中间档 | `Compact: false`，`Breakpoint: BPMedium`，`BaseScale: 14`；仅隐藏 `ShowMeta` 等 Medium 规则 |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Palette` | `map[Token]color.Color` | §1.3 全量令牌 | 允许覆盖任意令牌 | 统一取色源；未提供令牌回退内置表 |
| `FontRegular` / `FontBold` / `FontMono` | `fyne.Resource` | `go:embed` Noto Sans SC Regular/Bold、DejaVu Sans Mono | 任意合法 ttf/otf 资源 | 中文正文/粗体/等宽编号；资源为空回退 Fyne 默认字体并输出启动告警 |
| `BaseScale` | `float32` | `1.0` | `0.9–1.3` | 全局字号/间距缩放（分辨率适配兜底，默认不启用） |
| `Compact` | `bool`（运行态） | `false` | `false/true` | 是否应用 §1.4 紧凑令牌（由断点回调设置，非构造入参） |
| `Breakpoint` | `Breakpoint`（运行态） | `Wide` | `Compact/Medium/Wide` | 当前窗口断点 |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| — | — | 主题对象不抛出事件；窗口宽度跨 1400/1500 时由 C04 `OnBreakpoint` 通知控制器，再切换主题档位并重绘。 |

### 5.3 插槽（组合位）

本组件为叶子组件，无子内容组合位（Fyne 无插槽机制；文本/图标均在组件内部绘制）。

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| `Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color` | — | 已冻结（附录 A） |
| `Font(s fyne.TextStyle) fyne.Resource` | — | 已冻结（附录 A） |
| `Icon(n fyne.ThemeIconName) fyne.Resource` | — | 已冻结（附录 A） |
| `Size(n fyne.ThemeSizeName) float32` | — | 已冻结（附录 A） |
| `Breakpoint() Breakpoint` | — | 已冻结（附录 A） |
| `SetCompact(compact bool)` | 由控制器在 C04.OnBreakpoint 回调中调用 | 已冻结（附录 A） |
| `Breakpoint()` | 返回当前断点 `Compact / Medium / Wide`（附录 A 已冻结） | 规格 §5 已列出；签名待冻结【待确认】 |
| `SetCompact(compact bool)` | 切换紧凑档并联动字号基调（规格 §5 状态变化提到；签名待冻结） | 规格 §5 已列出；签名待冻结【待确认】 |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 颜色 | `CyThemeOptions.Palette` | 整套 §1.3 令牌（21 个颜色项）；组件不得各自改色 |
| 字体 | `FontRegular / FontBold / FontMono` | 三套 `go:embed` 资源；分别用于常规、粗体、等宽数字/编号 |
| 字号基调 | `BaseScale` | 13.5 / 14 / 15 三档；各组件字号令牌随其缩放 |
| 档位 | `Compact` + `Breakpoint` | 决定 C07 `ShowMeta`、C04 行高 256/242、紧凑间距等；判定依据是窗口宽度不是 DPI |

## 7. 注意事项

- 先 `SetTheme` 后建组件：主题替换不会回溯已创建组件的私有颜色副本，运行时热切换未在规格中定义（见 §10）。
- 字体必须含中文字形：Fyne 默认字体无 CJK，缺字会显示豆腐块；子集范围与 OFL 合规见规格 §7.2 R4 / Q2。
- 组件内禁止直接写十六进制色值：所有颜色经 `CyTheme` 取用；确需组件私有色时必须来自规格 §5 参数表并声明为包内常量。
- 断点判定以窗口宽度 1400 / 1500 为界（§1.4），不要读取系统缩放系数推断。

## 8. 延伸阅读

- 组件开发文档：[C01-CyTheme-开发文档.md](./C01-CyTheme-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C01；DEMO 锚点：`styles.css :root` 1–16 行、断点 270/274/687/705/856/892 行
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
