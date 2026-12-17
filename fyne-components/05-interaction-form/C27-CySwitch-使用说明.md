# C27 · CySwitch 开关 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `C27` |
| 组件名称 | `CySwitch`（开关） | 所属分层 | 05 交互与表单（`05-interaction-form`） |
| 对应 Element Plus | `el-switch`（`v-model` / `active-text` / `inactive-text` / `active-color` / `inactive-color`） | 实现文件 | `ui/cy_switch.go` |
| 规格基线 | 规格书 v1.0 §5 C27 | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./C27-CySwitch-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

开关：Fyne 核心无 Switch，按 DEMO 自绘轨道 + 圆形滑块；用于任务数据获取接口表单的「自动同步」（标签文「启用后按间隔拉取」），整行（轨道 + 文字）可点，切换支持 180ms 滑块位移动画。

**与 Element Plus 的对应（规格 §5 推演依据）**：`el-switch`（`v-model`、`active-text`/`inactive-text`、`active-color`/`inactive-color`）；Fyne 核心无 Switch，自绘实现。

## 2. 适用场景

规格 §5 列明的适用场景：

- 任务数据获取接口表单「自动同步」（标签文「启用后按间隔拉取」）

## 3. 基础用法

```go
autoSync := ui.NewCySwitch(ui.CySwitchOptions{
    Key: "autoSync",
    Checked: true,
    Label: "启用后按间隔拉取",
    TrackWidth: 46,
    TrackHeight: 26,
    Animate: true,
    OnChanged: func(checked bool) { ctrl.setAutoSync(checked) },
})

// 表单加载配置时回填
autoSync.SetChecked(settings.autoSync)
```

整行（轨道 + 右侧说明文）为点击热区，最小高 46；轨道宽 46、高 26，滑块直径 = 高 − 6（默认 20）。`Animate:true` 时切换播放 180ms 位移（`fyne.NewAnimation`，主线程启动）；`Animate:false` 立即跳变。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 任务数据获取接口表单（C29 字段行） | `Key:"autoSync", Label:"启用后按间隔拉取"`；`Fields` 中 `Wide:false`，与「请求超时」同排；`OnChanged` 写 `settings.autoSync` 并由控制器决定是否重启定时拉取 |
| 表单回填 | 加载配置后调用 `SetChecked(settings.autoSync)` 回填，不触发 `OnChanged` |
| 保存读取 | 保存时控制器读取 `Checked`（或 `Value() string` 的 `"true"/"false"`）写入配置 |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。

### 5.1 属性（参数）

**参数**

| 参数 | 类型 | 默认值 | 可选值/范围 | 业务用途 |
|---|---|---|---|---|
| `Key` | `string` | `"autoSync"` | 任意 | 表单字段键（实现 `CyField`） |
| `Checked` | `bool` | `false` | — | 当前开关值 |
| `Label` | `string` | `""` | 任意 | 开关右侧说明文（13px `text2`；DEMO「启用后按间隔拉取」） |
| `TrackWidth` | `float32` | `46` | `40–60` | 轨道宽 |
| `TrackHeight` | `float32` | `26` | `22–32` | 轨道高（滑块直径 = 高−6 = 20） |
| `Animate` | `bool` | `true` | — | 切换时 180ms 滑块位移动画（`fyne.NewAnimation`；关闭则即时） |
| `Disabled` | `bool` | `false` | — | 禁用 |
| `OnChanged` | `func(checked bool)` | `nil` | — | 切换回调 |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| `OnChanged` | `func(checked bool)` | 点击整行后状态翻转并同步调用，参数为新 `Checked`；禁用时不调用；`SetChecked` 不触发。 |

### 5.3 插槽（组合位）

本组件为叶子组件，无子内容组合位（Fyne 无插槽机制；文本/图标均在组件内部绘制）。

### 5.4 方法

| 方法 | 说明 | 签名状态 |
|---|---|---|
| `SetChecked(checked bool)` | — | 已冻结（附录 A） |
| `FieldKey() string` | — | 已冻结（附录 A） |
| `CanvasObject() fyne.CanvasObject` | — | 已冻结（附录 A） |
| `Validate() error` | — | 已冻结（附录 A） |
| `SetError(msg string)` | — | 已冻结（附录 A） |
| `ClearError()` | — | 已冻结（附录 A） |
| `SetChecked(checked bool)` | 设置开关值并重绘（规格 §5 使用说明：`switch.SetChecked(settings.autoSync)`）；不触发 `OnChanged`；签名待冻结【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |
| `FieldKey() string` | 实现 `CyField`：返回 `Key`；签名待冻结【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |
| `CanvasObject() fyne.CanvasObject` | 实现 `CyField`：返回自身；签名待冻结【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |
| `Validate() error` | 实现 `CyField`：恒返回 nil；签名待冻结【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |
| `SetError(msg string)` | 实现 `CyField`：无操作（布尔字段无错误态）；签名待冻结【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |
| `ClearError()` | 实现 `CyField`：无操作；签名待冻结【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |
| `Value() string` / `SetValue(v string)` | `CyValueField` 建议扩展：`"true"`/`"false"` 读写；未在规格 §5 具名【待确认】 | 规格 §5 已列出；签名待冻结【待确认】 |

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 开关值 | `Checked` | 当前状态：`false` 关 / `true` 开 |
| 说明文 | `Label` | 轨道右侧 13px `text2` 说明文；为空时仅绘制轨道 |
| 轨道尺寸 | `TrackWidth`：`40–60`，默认 46；`TrackHeight`：`22–32`，默认 26 | 滑块直径 = `TrackHeight − 6`，滑块距轨道两端各 3px |
| 动画 | `Animate` | `true`（默认）切换时 180ms 滑块位移；`false` 立即跳变 |
| 禁用 | `Disabled` | 不响应点击、无回调 |

## 7. 注意事项

- `Key` 默认值为 `"autoSync"`（规格 §5 参数表默认值即业务字段名）；其他场景使用时请显式传入自己的 `Key`。
- `OnChanged` 只在用户点击导致状态变化时触发；`SetChecked` 为静默回填，不回调，避免控制器回写循环。
- 动画只在主线程启动（`fyne.NewAnimation(180*time.Millisecond, fn)`）；连续点击时以最新目标值重新启动，不叠加多个动画实例。
- 禁用态不要仅靠降低不透明度：应同时忽略点击且不允许键盘/编程方式误触发；`Validate()` 恒为 `nil`，布尔值本身不存在非法态。

## 8. 延伸阅读

- 组件开发文档：[C27-CySwitch-开发文档.md](./C27-CySwitch-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §5 C27；DEMO 锚点：`styles.css` `.switch` / `.switch-track` / `.switch-thumb`；`app.js` `renderSettingsForm` 中 `autoSync` 开关行
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
