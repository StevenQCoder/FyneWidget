# B05 · SettingsView 系统设置页 — 使用说明

| 项 | 值 | 项 | 值 |
|---|---|---|---|
| 文档类型 | 使用说明（Usage） | 组件编号 | `B05` |
| 组件名称 | `SettingsView`（系统设置页） | 所属分层 | 07 业务复合（`07-business`） |
| 对应 Element Plus | Form 页 + Tabs | 实现文件 | `ui/b05_settings_view.go` |
| 规格基线 | 规格书 v1.0 §6 装配（B 层） | 文档版本 | v1.0（2026-12-17） |
| 关联文档 | [组件开发文档](./B05-SettingsView-开发文档.md) | 文档状态 | 开发基线（评审通过后冻结） |

> 规格基线：[FyneV2-组件需求规格说明书.md](../../FyneV2-组件需求规格说明书.md) v1.0。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。

## 1. 组件定位

V3 系统设置页（`ActiveView=="settings"`，整页不滚动）：C04 三列网格（`.8fr : 1.05fr : 1.05fr`，Compact `.75fr : 1.12fr : 1.05fr`，`Rows:[1fr]`，Gap 12）= 左列 2 卡（默认打印机设备、运行与接收配置）+ 中列 1 卡（打印机与纸张配置：C24 ×3、联动说明、Footer 脏标记/保存/恢复默认）+ 右列 2 卡（当前登录用户、打印任务数据获取接口：C15 + C29 表单 7 字段 + 动作栏）。

## 2. 适用场景

| 典型场景 | 说明 |
|---|---|
| V3 系统设置（三列 6 卡） | 左 2 / 中 1 / 右 2；页面不整页滚动，卡片内滚动或内容自然排布 |
| 纸张配置即时生效 | 「触摸选择即时生效」：每次 C24 切换由控制器立即 applyPaperChange 并 Toast；「保存设置」只在有未保存更改时出现 |
| 切页重算 | `switchView("settings")`：地址校验提示、默认打印机、运行与接收配置、纸张配置、表单回填、用户卡全部重渲染 |

## 3. 基础用法

```go
settingsView := ui.NewB05SettingsView(ui.B05SettingsOptions{
    DefaultPrinterCard: defPrinterCard, // 默认打印机设备（C05 + C12 boxed 2 列 6 格）
    RuntimeCard:        runtimeCard,    // 运行与接收配置（C05 + 配置块 CfgBlock）
    PaperCard:          paperCard,      // 打印机与纸张配置（C05 + C24 ×3 + 分隔线 + 汇总 + Footer）
    UserCard:           userCard,       // 当前登录用户（C05 + C17 + 退出 C20）
    FormCard:           formCard,       // 打印任务数据获取接口（C05 + C15 + C29 表单）
})
shell.SetContent(settingsView) // ActiveView == "settings"；shell.PageScroll = false
```

5 张卡片与卡内子组件由控制器按 §6.6 构造并持有引用；「运行与接收配置」卡内配置块与 B02 自检弹层右栏同构（规格 §6.6：复用 `CfgBlock`）。纸张配置联动（类型切普通打印机 → 联数/规格整组隐藏并显示 A4 说明；切回针式恢复记忆值；任一变化立即生效并 Toast、写操作日志）全部由控制器完成，B05 不处理。

## 4. 典型用法

| 场景（DEMO 出处） | 关键配置 / 说明 |
|---|---|
| 左列 1 默认打印机设备 | C05 `Icon:"printer", Title:"默认打印机设备", Subtitle:"当前已设置并启用的输出设备", HeaderTools=C09{Status:"enabled", Label:"已启用"}`；Body：C12 `Style:"boxed", Columns:2` 6 格（设备名称 / 设备型号 / 设备 URI / 连接端口 / 驱动程序 / 当前状态，值等宽） |
| 左列 2 运行与接收配置 | C05 `Icon:"link", Title:"运行与接收配置", Subtitle:"任务接收协议 · 接收模式 · 状态推送接口", HeaderTools=C09{Status:"plain", Label:recvModeLabel()}`；Body：配置块 = 任务接收协议 C23（SSE 默认选中，RabbitMQ/MQTT 禁用 + 「二期迭代」）+ 任务接收有效性/接收模式 C23（全量接收（默认）/ 按账套角色）+ 状态推送接口 C25 + C19「保存」（保存后校验、Toast、按 `validateAddress` 判有效） |
| 中列 3 打印机与纸张配置 | C05 `Icon:"printer", Title:"打印机与纸张配置", Subtitle:"类型联动纸张设置 · 触摸选择即时生效", HeaderTools=C09{Status:"plain", Label:paperSpec()}`；Body（纵向）：C24 打印机类型（`dotmatrix` 针式 / `normal` 普通，`Icon:"printer", ActiveIcon:"check"`）→ 针式参考型号说明行（C15 轻量 info「针式打印机参考型号：EPSON LQ-630KII」）→ C06 分隔线 → 联数类型 C24（二联–七联 6 项，按 3 列×2 行 `Columns:3, MinHeight:44`，见 §10）→ 规格 C24（一等/二等/三等，`Columns:3`）→ 汇总行「当前纸张规格」+ 粗体 `paperSpec()` → 联动规则说明块（Compact 隐藏）；普通打印机时联数/规格整组替换为「A4 · 普通打印机固定纸张规格」说明 + 不可配置提示 C15 info；Footer：左「有未保存的更改」（仅脏时可见）+ 中「保存设置」primary + 右「恢复默认」ghost（保存按钮仅脏时出现） |
| 右列 4 当前登录用户 | C05 `Icon:"user", Title:"当前登录用户", Subtitle:"企业微信扫码认证 · 本次会话", HeaderTools=C20{Icon:"logout", Kind:"logout", Size:44}→O6`；Body：C17（头像 56×56 圆角 12）+ 姓名 + C09{Status:"authed"}《已认证》+ 部门行（C02 `dept` + 部门）+ 元信息「企微号 · 企业微信扫码认证 · 登录时间 HH:MM:SS」；未登录态为灰色 C17（`user` 图标）+「未登录」C09{`idle`}（正常流程被 B01 挡住不出现） |
| 右列 5 打印任务数据获取接口 | C05 `Icon:"link", Title:"打印任务数据获取接口", Subtitle:"打印任务页加载前校验任务地址，未设置或无效时显示提示"`；Body 顶部：C15 地址校验结果（unset→warn「任务地址未配置」/ invalid→error「地址无效或无法连接」/ valid 不占位）；C29 表单 `Columns:2, ColumnGap:14, RowGap:14, ShowErrorSummary:true`：任务地址（`Wide:true, Required:true`）→ 请求方式（C26 GET/POST）→ 鉴权方式（C26 none/token/key）→ 凭据（C25 password）→ 轮询间隔（C25 number, 5–600, 默认 30）→ 请求超时（C25 number, 1–60, 默认 5）→ 自动同步（C27）；Actions：测试连接 ghost+link、清空地址 dangerGhost、nil、保存设置 primary+save |

```go
// 联动与校验契约（控制器职责，规格 §6.6）
// 纸张：type 切普通打印机 → 联数/规格隐藏、paperSpec()="A4"；切回针式 → 恢复记忆值
//      任一选项变化 → applyPaperChange：重绘纸张卡 + 顶栏 PrinterText + 设备摘要
//                     + 当前任务卡 + toast success + 写操作日志 printer
//      保存按钮仅 paperConfig != paperSaved（脏态）时出现
// 表单：保存/测试连接先 checkAddress()；数字字段范围由 CyInput.Validate() 拦截（5–600、1–60）
// 清空地址：清空字段并立即进入 unset 告警态（A18）
```

## 5. 属性 / 事件 / 插槽 / 方法

> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。B 层无规格 §5 参数表，5.1 为按 §6 装配蓝图的**建议构造参数**（【待确认】），其余口径以规格 §6 蓝图为准。

### 5.1 属性（参数）

> B 层无规格 §5 参数表；下表为按 §6.6 蓝图整理的**建议构造参数**（`B05SettingsOptions`，【待确认】）。

| 参数 | 类型 | 默认值 | 说明（建议） |
|---|---|---|---|
| `DefaultPrinterCard` | `*CyCard` | 必填 | 左列 1：默认打印机设备 |
| `RuntimeCard` | `*CyCard` | 必填 | 左列 2：运行与接收配置 |
| `PaperCard` | `*CyCard` | 必填 | 中列 3：打印机与纸张配置 |
| `UserCard` | `*CyCard` | 必填 | 右列 4：当前登录用户 |
| `FormCard` | `*CyCard` | 必填 | 右列 5：打印任务数据获取接口 |
| `Compact` | `bool` | `false` | ≤1400：列宽比 `.75 : 1.12 : 1.05`；否则 `.8 : 1.05 : 1.05` |

### 5.2 事件

| 事件（回调字段） | 类型 | 触发时机与行为 |
|---|---|---|
| — | — | 视图本身不抛事件：所有交互（C24 切换、Footer 保存/恢复默认、C20 退出、C29 表单提交、测试连接/清空地址）由卡片内组件回调直连控制器。 |

### 5.3 插槽（组合位）

| 组合位（等价插槽） | 类型 | 说明 |
|---|---|---|
| `DefaultPrinterCard` / `RuntimeCard` / `PaperCard` / `UserCard` / `FormCard` | `*CyCard` | 5 张卡片的组合位（构造注入）；视图只负责三列网格。 |

### 5.4 方法

B 层复合视图：无对外方法；通过构造参数注入数据与回调（见 5.1 与开发文档 §4）。

## 6. 定制项

| 定制维度 | 入口 | 效果 / 约束 |
|---|---|---|
| 列宽比例 | 内置（§6.6） | `.8fr : 1.05fr : 1.05fr`；≤1400：`.75fr : 1.12fr : 1.05fr` |
| 右列卡片分配 | 内置（§6.6） | 用户卡 `flex:none`（按内容高）/ 表单卡 `flex:1` |
| 卡片间距 | `Gap` | 12（Compact 9） |

## 7. 注意事项

- 三列宽度比例与 5 卡归属固定（A15）：左 2（默认打印机设备、运行与接收配置）/ 中 1（打印机与纸张配置）/ 右 2（当前登录用户、打印任务数据获取接口）。
- B05 不实现任何联动与校验：纸张联动（A16）、地址校验（A17）、清空地址（A18）均由控制器在子组件回调内完成；B05 仅装配。
- 「保存设置」按钮只在纸张配置脏（`paperConfig != paperSaved`）时出现在纸张卡 Footer，且与左「有未保存的更改」、右「恢复默认」构成三元素布局；不要把保存按钮放到页面级工具栏。
- 「运行与接收配置」卡的配置块必须与 B02 自检弹层右栏同构复用，禁止复制两套实现。
- 任务地址错误时，字段下方红色错误行与卡顶 C15 error 告警同时出现（A17）；B05 不合并、不隐藏任一提示。

## 8. 延伸阅读

- 组件开发文档：[B05-SettingsView-开发文档.md](./B05-SettingsView-开发文档.md)
- 规格依据：`FyneV2-组件需求规格说明书.md` §6 装配蓝图与 §3.2 动作表；DEMO 锚点：`index.html` V3 设置段；`app.js` `renderSettings` / `renderPaperConfig` / `setPrinterType` / `renderSettingsForm` / `btnClear` / `btnTest`；`styles.css` `.kgrid-settings` / `.opt-grid` / `.form-grid` 等
- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)
