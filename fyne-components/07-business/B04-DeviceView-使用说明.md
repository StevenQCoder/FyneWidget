# B04 · DeviceView 设备状态页 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `B04` |
| 组件名称 | `DeviceView`（设备状态页） | 所属分层 | 07 业务复合（`07-business`） |
| 对应 Element Plus | Descriptions 页 | 实现文件 | `ui/b04_device_view.go` |
| 规格基线 | 规格书 v1.0 §6 装配（B 层） | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./B04-DeviceView-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

V2 设备状态页（`ActiveView=="device"`，唯一允许整页滚动的页面）：C04 两列网格（`1fr : 1.15fr`，`Rows:[auto, auto]` 内容驱动高度）——Row0 横幅卡「当前识别设备」跨两列；Row1 左列纵向三卡（设备状态摘要 / 设备身份信息 / CUPS 打印队列），右列「当前系统信息」卡（7 个分区：操作系统、实时内存、实时硬盘、CPU 详细信息、运行环境信息、其他关联系统信息）；系统信息每 5 秒采样刷新。

## 2. 适用场景

| 典型场景 | 说明 |
|---|---|
| V2 设备状态（整页可滚） | 唯一 `shell.PageScroll=true` 的页面：内容高于视口时整页纵向滚动，卡片内部不滚动（内容完整展开） |
| 每 5s 自动刷新 | 系统信息卡「HH:MM:SS 采集」时间与指标变化；其它卡片不变 |
| 模拟断开 / 恢复 | 横幅按钮文案与设备状态标签切换；断连时弹 O5（z240，`link-alert`），恢复连接后自动关闭 |

## 3. 基础用法

```go
device := ui.NewB04DeviceView(ui.B04DeviceOptions{
    BannerCard:   bannerCard,   // 当前识别设备（C05，Header 隐藏）
    SummaryCard:  summaryCard,  // 设备状态摘要（C05 + C13 kv）
    IdentityCard: identityCard, // 设备身份信息（C05 + C13 kv-mono）
    CupsCard:     cupsCard,     // CUPS 打印队列（C05 + C16）
    SysInfoCard:  sysInfoCard,  // 当前系统信息（C05，7 分区）
})
shell.SetContent(device) // ActiveView == "device"；shell.PageScroll = true
```

横幅卡使用 C05 隐藏 Header、Body 为横向布局（内边距 14/18、间距 18）：52×52 图标块（`primarySoft` 底、圆角 12、C02 `printer` 28px `primary`）+ 信息列（标签「当前识别设备」12px `text2`、设备名称 20px 粗、元信息 12.5px `text2` 等宽数字）+ 状态区（C09 `online/offline` + C09 `Tone:"plain"` 驱动名 + C19 模拟断开/恢复按钮）。系统信息采用「7 分区，每区 = 分区头 + 内容」；每 5s 仅重绘该卡内容（`SetSections`，见 §10），不重建卡片外壳。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| Row0 横幅卡（跨两列） | 设备名称「EPSON LQ-630KII」、元信息「EPSON · USB · 自 08:30 在线」；状态区：C09 `Status:"online"`「在线」（离线 `Status:"offline"`「离线」）+ C09 `Tone:"plain", Label:"CUPS 驱动"` + C19 `Size:"xs", Icon:"alert"\|"refresh", Text:"模拟断开"\|"模拟恢复"` → `simLink` |
| 左列 1 设备状态摘要 | C05 `Icon:"device", Title:"设备状态摘要", Subtitle:"设备模块信息 · 单屏总览", Footer=C19「参数配置」primary → goto-settings`；Body：C13 `Variant:"kv"` 6 行（识别设备 printer / 设备状态 activity ok\|err / 纸张规格 box / 任务数据源 link ok\|err\|warn / CUPS 作业 tasks / 运行模式 play ok\|warn）+「碳带余量」行（值「23% · 偏低」warn + C11 `Value:23, Tone:"warn", Height:6`） |
| 左列 2 设备身份信息 | C05 `Icon:"shield", Title:"设备身份信息", Subtitle:"唯一标识与驱动信息"`；Body：C13 `Variant:"kv-mono"` 8 行（设备厂商 / 设备型号 / 序列号 S/N / 固件版本 / 设备 URI / 连接端口 / 驱动程序 / 在线起始） |
| 左列 3 CUPS 打印队列 | C05 `Icon:"tasks", Title:"CUPS 打印队列", Subtitle:"系统打印服务作业列表", HeaderTools=C09「N 个作业」`；Body：C16 `Dense:false`，列：作业 ID（mono `cups-xx`）/ 作业名称 / 状态（C09）/ 大小（右对齐）/ 提交时间（右对齐）；5 行示例；空 → C14 |
| 右列 当前系统信息 | C05 `Icon:"activity", Title:"当前系统信息", Subtitle:"HH:MM:SS 采集 · 每 5 秒自动刷新", HeaderTools=C19「刷新」ghost + `refresh`，BodyScroll:false`；Body 7 分区：① 操作系统 C12 boxed compact 6 格 ② 实时内存 C12 4 格 + C11 ③ 实时硬盘 C12 6 格 + C11 ④ CPU 详细信息 C12 5 格 + C11 + 每核 C12 单格 ⑤ 运行环境信息 C12 6 格（Go 版本 / Fyne 版本 / CUPS 版本 / 图形显示服务 / GTK 版本 / 语言环境）⑥ 其他关联系统信息 C12 9 格（运行时长 / 进程数 / 负载 1·5·15 / 终端分辨率 / 采集间隔 / 网络地址 / 采集方式 / 静态来源 / 采集时间） |
| 采样与刷新 | `sysTick` 每 5s 采样并更新：仅当 `ActiveView=="device"` 时重绘该卡；点「刷新」立即采样并 toast info「系统信息已刷新」；「模拟断开」→ 设备离线 + O5 弹出 + 可用性变红；「模拟恢复」→ O5 自动关闭 |

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。B 层无规格 §5 参数表，5.1 为按 §6 装配蓝图的**建议构造参数**（【待确认】），其余口径以规格 §6 蓝图为准。

### 5.1 属性（参数）

> B 层无规格 §5 参数表；下表为按 §6.5 蓝图整理的**建议构造参数**（`B04DeviceOptions`，【待确认】）。

| 参数 | 类型 | 默认值 | 说明（建议） |
|---|---|---|---|
| `BannerCard` | `*CyCard` | 必填 | 当前识别设备横幅卡（跨两列） |
| `SummaryCard` | `*CyCard` | 必填 | 设备状态摘要卡 |
| `IdentityCard` | `*CyCard` | 必填 | 设备身份信息卡 |
| `CupsCard` | `*CyCard` | 必填 | CUPS 打印队列卡 |
| `SysInfoCard` | `*CyCard` | 必填 | 当前系统信息卡（7 分区；需支持分区级刷新，见 §10） |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| — | — | 视图本身不抛事件：横幅「模拟断开/模拟恢复」、摘要卡「参数配置」、系统信息「刷新」均为卡片内 C 组件的回调，由控制器直接绑定。 |

### 5.3 插槽（组合位）

| 组合位（等价插槽） | 类型 | 说明 |
|---|---|---|
| `BannerCard` / `SummaryCard` / `IdentityCard` / `CupsCard` / `SysInfoCard` | `*CyCard` | 5 张卡片的组合位（构造注入）；视图只负责两列网格与跨列关系。 |

### 5.4 方法

B 层复合视图：无对外方法；通过构造参数注入数据与回调（见 5.1 与开发文档 §4）。

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 列宽 | 内置（§6.5） | `1fr : 1.15fr`（三档断点同） |
| 行高 | 内置（§6.5） | `Rows:[auto, auto]`：整网随内容，页高自然增长由 `PageScroll` 承接 |
| 卡片间距 | `Gap` | 12（Compact 9） |

## 7. 注意事项

- 本页是唯一允许整页滚动的页面：必须由控制器置 `shell.PageScroll=true`，且卡片内部不使用滚动（`BodyScroll=false`）；离开本页时恢复 `false`。
- 横幅卡固定跨两列且位于第一行；左列三卡顺序固定：设备状态摘要 → 设备身份信息 → CUPS 打印队列；右列为系统信息卡（A12）。
- 系统信息卡 7 个分区的「分区头 + 内容」样式与 12.5px 收紧规则在 Compact 下由卡片/子组件自身承担；B04 不重写子组件样式。
- 系统信息每 5s 只刷新内容、不重建卡片外壳（避免整页滚动位置跳动与闪烁）；采样间隔与数据由控制器负责。
- 「参数配置」按钮常驻摘要卡底栏（Footer），不随滚动消失于卡片外；请勿把它移到页面级工具栏。

## 8. 延伸阅读

- 组件开发文档：[B04-DeviceView-开发文档.md](./B04-DeviceView-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §6 装配蓝图与 §3.2 动作表；DEMO 锚点：`index.html` V2 设备段；`app.js` `renderDevice` / `renderSysInfo` / `doSysRefresh` / `simLink`；`styles.css` `.kgrid-device` / `.sys-*` / `.ga-sysinfo`
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
