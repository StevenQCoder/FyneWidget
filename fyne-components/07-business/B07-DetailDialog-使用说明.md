# B07 · DetailDialog 单条数据详情弹层 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `B07` |
| 组件名称 | `DetailDialog`（单条数据详情弹层） | 所属分层 | 07 业务复合（`07-business`） |
| 对应 Element Plus | Descriptions in Dialog | 实现文件 | `ui/b07_detail_dialog.go` |
| 规格基线 | 规格书 v1.0 §6 装配（B 层） | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./B07-DetailDialog-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

O7 单条数据完整详情：以 C31 `CyDialog` 变体承载（`Width:900, MaxHeightRatio:0.9, ShowClose:true, BodyScroll:true`），标题随来源三选一、副标题为「发货单号 · 客户名称 · 创盈编码 xxxx」，主体 4 个分区（发货单信息 14 字段 / 收件信息 5 字段 / 打印执行信息 10 字段 / 产品明细 8 列表格），底部为按来源变化的动作组 +「关闭」；所有动作先关详情再进入对应流程。

## 2. 适用场景

| 典型场景 | 说明 |
|---|---|
| 打开（三种来源） | `ID:"detail:<src>:<id>"` / z230 / 点遮罩可关（同 `detailMask`）；每次打开按来源重建标题、副标题、4 分区与底栏动作 |
| 动作后关闭 | 「设为优先」直接执行并关闭；「拦截该任务」关闭详情后打开 O2；「重新打印」关闭详情后打开 O3；记录不存在 → toast warn「记录已变更」 |
| 滚动 | 主体 `BodyScroll:true`：4 分区超出可用高时主体滚动，头部与底栏固定 |

## 3. 基础用法

```go
detail := ui.NewB07DetailDialog(ui.B07DetailOptions{
    Src:      "history", // "shipments" | "queue" | "history"
    Title:    "已完成 / 已拦截 · 完整详细信息",
    Subtitle: "SF-20261216-0042 · 广州华辰物流 · 创盈编码 CY-88213",
    Body:     detailBody, // 4 分区：C12 键值网格 ×3 + C16 产品明细（Dense，8 列）
    Footer:   detailFoot, // 按 Src 变化：history → 「重新打印」reprint + 「关闭」ghost
    OnClose:  func() { ctrl.closeDetail() },
})

host.Show(ui.OverlayLayer{
    ID: "detail:" + src + ":" + id, Z: ui.ZCheckDetail, Mask: true, MaskClosable: true,
    Content: detail, OnDismiss: func() { ctrl.closeDetail() },
})
```

标题映射：`queue` →「打印任务 · 完整详细信息」；`history` →「已完成 / 已拦截 · 完整详细信息」；`shipments` →「已接收发货任务 · 完整详细信息」。底栏动作：`queue` → C19「设为优先」（首行 `Disabled:true`）+「拦截该任务」（`block` 红）；`history` → C19「重新打印」（`reprint`）；`shipments` → 仅「关闭」；所有来源均附 C19「关闭」ghost。动作按钮先关闭详情再进入对应流程（优先直接执行；拦截 → O2；重打 → O3）。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 标题与副标题 | 标题随 `Src` 三选一（见上）；副标题「发货单号 · 客户名称 · 创盈编码 xxxx」；`Width:900, MaxHeightRatio:0.9, BodyScroll:true, ShowClose:true` |
| 分区 ① 发货单信息 | C12 2 列 14 字段：发货单号 / 创盈编码 / 客户订单号 / 客户名称 / 客服代表 / 订单类型 / 快递方式 / 快递面单 / 优先级 / 执行状态 / 发货日期 / 接收时间 / 回签标识 / 备注 |
| 分区 ② 收件信息 | C12 5 字段：收件人 / 联系方式 / 省份 / 城市 / 完整地址 |
| 分区 ③ 打印执行信息 | C12 10 字段：打印任务 ID / 当前状态 / 打印份数 / 纸张规格 / 打印时间 / 打印机 / 拦截原因 / 操作人 / 报告要求 / 其他要求 |
| 分区 ④ 产品明细 | C16 `Dense:true`，8 列：序号 / 产品编码 / 产品名称 / 客户料号 / 库位 / 数量 / 单位 / 备注 |
| 底栏动作 | `queue`：「设为优先」（`Disabled:true` 表示首行已优先）+「拦截该任务」（`Kind:"block"`）+「关闭」ghost；`history`：「重新打印」（`Kind:"reprint"`）+「关闭」ghost；`shipments`：仅「关闭」ghost；动作先 `host.Remove` 关闭详情，再进入优先/拦截（O2）/重打（O3）流程；记录不存在时 toast warn「记录已变更」 |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。B 层无规格 §5 参数表，5.1 为按 §6 装配蓝图的**建议构造参数**（【待确认】），其余口径以规格 §6 蓝图为准。

### 5.1 属性（参数）

> B 层无规格 §5 参数表；下表为按 §6.8 O7 蓝图整理的**建议构造参数**（`B07DetailOptions`，【待确认】）。

| 参数 | 类型 | 默认值 | 说明（建议） |
|---|---|---|---|
| `Src` | `string` | `"shipments"` | 数据来源：`shipments` / `queue` / `history`；仅用于决定默认标题与底栏动作组合（控制器亦可直接传 `Title`/`Footer` 覆盖） |
| `Title` | `string` | 按 `Src` 映射 | 弹层标题（三选一文案） |
| `Subtitle` | `string` | `""` | 副标题「发货单号 · 客户名称 · 创盈编码 xxxx」 |
| `Body` | `fyne.CanvasObject` | 必填 | 4 个分区内容（发货单信息 / 收件信息 / 打印执行信息 / 产品明细），由控制器用 C12 + C16 装配 |
| `Footer` | `fyne.CanvasObject` | `nil` | 底栏动作组（C19 按钮 +「关闭」） |
| `OnClose` | `func()` | `nil` | 关闭回调（X /「关闭」/ 遮罩） |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| `OnClose` | `func()` | 点击 X、「关闭」或遮罩（经宿主 `OnDismiss`）时调用；控制器负责 `host.Remove("detail:...")`。 |
| 动作按钮回调 | `func()`（由控制器在构造 `Footer` 时绑定） | 「设为优先 / 拦截该任务 / 重新打印」点击：先关闭详情，再进入对应流程（优先直接执行；拦截打开 O2；重打打开 O3）。 |

### 5.3 插槽（组合位）

| 组合位（等价插槽） | 类型 | 说明 |
|---|---|---|
| `Body` | `fyne.CanvasObject` | 4 分区内容组合位（C12 键值网格 ×3 + C16 产品明细表）；由控制器装配。 |
| `Footer` | `fyne.CanvasObject` | 底栏动作组（标题 + 按钮）组合位；由控制器按来源装配。 |

### 5.4 方法

B 层复合视图：无对外方法；通过构造参数注入数据与回调（见 5.1 与开发文档 §4）。

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 标题 | `Title`（建议） | 按 `Src` 三选一；文案逐字见 §6.8 O7 |
| 宽度 / 最大高 | 内置（§6.8） | `Width:900`、`MaxHeightRatio:0.9`、`ShowClose:true`、`BodyScroll:true` |
| 副标题 | `Subtitle`（建议） | 「发货单号 · 客户名称 · 创盈编码 xxxx」 |

## 7. 注意事项

- 4 个分区的字段数量与顺序固定（A30）：发货单信息 14 字段、收件信息 5 字段、打印执行信息 10 字段、产品明细 8 列表格；不得增删字段或改列顺序。
- 标题随来源三选一，副标题格式固定；`queue` 底栏「设为优先」在首行任务时 `Disabled:true`。
- 所有动作按钮必须先关闭详情再进入对应流程（优先直接执行；拦截 → O2；重打 → O3），与 DEMO 一致；不得在详情未关闭时叠加新弹层。
- 记录不存在（数据变更/已被处理）时不显示详情，控制器弹 toast warn「记录已变更」。
- 主体分区纵向排列并整体滚动；分区内键值网格列宽与换行取 C12 规格，产品明细取 C16 `Dense` 规格。

## 8. 延伸阅读

- 组件开发文档：[B07-DetailDialog-开发文档.md](./B07-DetailDialog-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §6 装配蓝图与 §3.2 动作表；DEMO 锚点：`app.js` `openDetail` / `detailHTML` / `detailMask`；`styles.css` `.dlg-detail` / `.detail-*` 等
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
