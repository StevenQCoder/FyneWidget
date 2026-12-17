# B02 · SelfCheckDialog 登录自检弹层 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `B02` |
| 组件名称 | `SelfCheckDialog`（登录自检弹层） | 所属分层 | 07 业务复合（`07-business`） |
| 对应 Element Plus | Dialog + Descriptions | 实现文件 | `ui/b02_self_check_dialog.go` |
| 规格基线 | 规格书 v1.0 §6 装配（B 层） | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./B02-SelfCheckDialog-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

O1 登录自检弹层：以 C31 `CyDialog` 变体承载（宽 980、≤1400 时 900，`MaxHeightRatio 0.94`），主体左右两栏——左栏 5 项自检（打印机设置 / 打印纸张设置 / 任务接收协议 / 任务接收有效性 / 打印机打印协议，每项带通过徽标与说明）+ 汇总提示（C15），右栏为「运行与接收配置」块（任务接收协议 C23、接收模式 C23、状态推送接口 C25 + C19 保存）；首次登录为强制态，完成后进入控制台。

## 2. 适用场景

| 典型场景 | 说明 |
|---|---|
| O1 首次（强制） | 登录后立即弹出，层级 `self-check` / z230 / 不可遮罩关闭；唯一出口为「完成自检，进入控制台」 |
| O1 再次打开 | 非强制：可随时关闭；标题带「运行与接收配置」，与设置页「运行与接收配置」卡同构 |

## 3. 基础用法

```go
check := ui.NewB02SelfCheckDialog(ui.B02SelfCheckOptions{
    Force: true, // 首次登录强制态：无 X、不可遮罩关闭
    Items: []ui.CheckItem{
        {Name: "打印机设置", Passed: true},
        {Name: "打印纸张设置", Passed: true},
        {Name: "任务接收协议", Passed: true},
        {Name: "任务接收有效性", Passed: true},
        {Name: "打印机打印协议", Passed: true},
    },
    Summary:        "全部自检项已通过，可进入控制台", // 汇总 C15 文案（DEMO 原文由控制器提供）
    ReceiverConfig: cfgBlock,                    // 右栏运行配置块（C23 ×2 + C25 + C19）
    OnRecheck:      func() { ctrl.runSelfCheck() },
    OnComplete:     func() { ctrl.finishSelfCheck() },
    OnClose:        func() { ctrl.closeCheck() },
})

host.Show(ui.OverlayLayer{
    ID: "self-check", Z: ui.ZCheckDetail, Mask: true,
    MaskClosable:   !check.Force,
    Content:        check,
    OnDismiss:      func() { ctrl.closeCheck() },
})
```

强制态：`CloseEnabled=false`、`ShowClose=false`，底部仅「重新自检」ghost 与主按钮「完成自检，进入控制台」，宿主层 `MaskClosable=false`；点主按钮完成自检后，控制器将同一实例切为非强制态（`CloseEnabled=true`、主按钮变「关闭」、X 出现、`MaskClosable=true`）。再次打开（非强制）标题为「登录自检 · 运行与接收配置」。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 首次登录（强制态） | `Title:"登录自检"`、`Subtitle:"创盈云枢 · 云印控制台 · 登录后必须执行的启动自检"`、`Width:980`（≤1400: 900）、`MaxHeightRatio:0.94`、`HeaderGradient:true`、`CloseEnabled:false`、`ShowClose:false`；Footer：「重新自检」ghost + 主按钮「完成自检，进入控制台」；点完成后按钮变「关闭」且 X 出现 |
| 再次打开（非强制） | `Title:"登录自检 · 运行与接收配置"`、主按钮「关闭」、`CloseEnabled:true`（X 显示）；可由设置页按钮或顶栏自检胶囊重新打开；关闭路径：X /「关闭」/ 遮罩 |
| 左栏：5 项自检 | 逐行：自检项名称 + C09 通过徽标 + 说明；顺序固定：打印机设置 → 打印纸张设置 → 任务接收协议 → 任务接收有效性 → 打印机打印协议；底部汇总 C15（全部通过 / 存在未通过项，文案由控制器按自检结果给出） |
| 右栏：运行与接收配置块 | 任务接收协议 C23（SSE 可用且默认选中；RabbitMQ / MQTT `Disabled:true` + 徽标「二期迭代」）；任务接收有效性 / 接收模式 C23（全量接收（默认）/ 按账套角色）；状态推送接口 C25（`Kind:"text", Placeholder` 默认推送地址、`MinHeight:46`）+ C19「保存」；保存后写配置并刷新「任务接收有效性」「打印机打印协议」两项与可用性徽标，地址无效时出现校验错误 |
| 联动 | 修改推送地址并保存 → 任务接收有效性、可用性徽标、卡片头部状态同步变化（A25）；协议 / 模式切换写日志并 Toast，由控制器处理 |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。B 层无规格 §5 参数表，5.1 为按 §6 装配蓝图的**建议构造参数**（【待确认】），其余口径以规格 §6 蓝图为准。

### 5.1 属性（参数）

> B 层无规格 §5 参数表；下表为按 §6.8 O1 蓝图整理的**建议构造参数**（`B02SelfCheckOptions`，【待确认】）。

| 参数 | 类型 | 默认值 | 说明（建议） |
|---|---|---|---|
| `Force` | `bool` | `true` | 强制态：无 X、不可遮罩关闭、标题「登录自检」、主按钮「完成自检，进入控制台」；`false` 时为再次打开态 |
| `Items` | `[]CheckItem` | 必填 5 项 | 自检项 `{Name string; Passed bool; Note string}`；顺序固定为 5 项，`Note` 为说明文案 |
| `Summary` | `string` | `""` | 左栏底部 C15 汇总文案；空则不显示汇总条 |
| `SummaryTone` | `string` | `"success"` | 汇总条色调（全部通过 success / 存在未通过 warn 或 error） |
| `ReceiverConfig` | `fyne.CanvasObject` | `nil` | 右栏运行配置块（由控制器用 C23 ×2 + C25 + C19 装配并持有引用） |
| `OnRecheck` | `func()` | `nil` | 「重新自检」回调 |
| `OnComplete` | `func()` | `nil` | 强制态主按钮（完成自检）回调 |
| `OnClose` | `func()` | `nil` | 关闭回调（X / 非强制态主按钮「关闭」/ 遮罩） |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| `OnRecheck` | `func()` | 点击「重新自检」时调用；控制器重跑自检并更新 `Items/Summary` 与可用性。 |
| `OnComplete` | `func()` | 强制态点击「完成自检，进入控制台」时调用；控制器关闭弹层、进入 `tasks`。 |
| `OnClose` | `func()` | 非强制态点击 X /「关闭」时调用；强制态不触发（`CloseEnabled=false`）。 |

### 5.3 插槽（组合位）

| 组合位（等价插槽） | 类型 | 说明 |
|---|---|---|
| `ReceiverConfig` | `fyne.CanvasObject` | 右栏运行配置块内容；由控制器装配并传入，B02 负责左右两栏布局与卡片化容器。 |
| `Summary` | `string`（C15 绘制） | 左栏底部汇总提示条；文案由自检结果决定。 |

### 5.4 方法

B 层复合视图：无对外方法；通过构造参数注入数据与回调（见 5.1 与开发文档 §4）。

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 强制 / 非强制 | `Force` | 控制 C31 `CloseEnabled`、`ShowClose`、标题、主按钮文案与宿主层 `MaskClosable`；完成自检后由控制器切换为非强制并重绘同一实例 |
| 自检项 | `Items`（建议） | 5 项顺序固定、不可增删；每项为「名称 + C09 通过徽标 + 说明」 |
| 右栏内容 | `ReceiverConfig`（建议） | 协议 / 接收模式 / 推送接口 / 保存；与设置页第 2 卡同构复用 |

## 7. 注意事项

- 强制态不可通过点击遮罩、Esc 或空白处绕过：宿主层 `MaskClosable=false` 且 C31 `CloseEnabled=false`；唯一出口是主按钮（完成自检）。
- 弹层本体不关闭自身：`OnComplete` / `OnClose` 由控制器负责 `host.Remove("self-check")` 与视图切换。
- 左栏 5 项名称与顺序固定（A24）：打印机设置、打印纸张设置、任务接收协议、任务接收有效性、打印机打印协议；不得改写为简称或其他顺序。
- SSE 为唯一可选协议且默认选中；RabbitMQ / MQTT 置灰不可选并带「二期迭代」标识（A24），不得因配置变化变为可选。
- 右栏保存推送地址后的联动（A25）由控制器完成：更新自检项 ④/⑤ 的通过态、汇总、卡片头部状态与可用性；B02 只负责渲染传入结果。
- 源码组织上右栏配置块与 B05「运行与接收配置」卡共用（规格 §6.6：同构、复用 `CfgBlock`），避免两处样式漂移。

## 8. 延伸阅读

- 组件开发文档：[B02-SelfCheckDialog-开发文档.md](./B02-SelfCheckDialog-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §6 装配蓝图与 §3.2 动作表；DEMO 锚点：`app.js` `openSelfCheck` / `runSelfCheck` / `renderCheckFoot` / `finishSelfCheck`；`styles.css` `.dlg-check` / `.check-list` / `.check-item` 等
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
