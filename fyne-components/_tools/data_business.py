# -*- coding: utf-8 -*-
"""07 业务复合层：B01–B08（B 层不在规格 §5，依据 §6 装配蓝图与 §4 清单）"""

DATA = [
    dict(
        id='B01', name='LoginView', layer='business', file='b01_login_view.go', zh='登录层',
        ep='Form 页 + Image（登录页参考）', priority='P0', interactive=True,
        pos='V0 登录层：未登录时覆盖全屏（z500，由 C03 `LoginLayer` + `ShowLogin` 承载）的深色背景登录面板——品牌区（logo/标题/副标题）+ 登录方式行 + 二维码（C18）+ 提示与说明 + 分隔线 + 「直接进入」主按钮（C19，通栏 `lg`）+ 演示说明 + 底栏；不提供账号密码登录。',
        base='''login := ui.NewB01LoginView(ui.B01LoginOptions{
    OnDemoLogin: func() { ctrl.doLogin("demo") },                         // 「直接进入」
    OnQrTapped:  func() { ctrl.toastInfo("请使用企业微信扫码登录") },     // 点二维码
})
shell.LoginLayer = login
shell.ShowLogin = true // 未登录（auth.loggedIn == false）时显示''',
        base_note='登录层由 C03 `CyKioskShell` 承载（`LoginLayer` + `ShowLogin`），不属于 C30 弹层宿主；`doLogin` 成功后控制器置 `ShowLogin=false` 并打开 B02 自检（强制态），自检完成后进入 `tasks`。DEMO 中 `doLogin` 会重置 `autoRun=false / runMode="manual" / checkDone=false`，退出登录（O6）同样回到本层并重置运行态。',
        typical=[
            ('首次进入 / 退出登录后（V0）', '`shell.ShowLogin=true`；面板三段：品牌区（logo.svg 高 44，加载失败回退 C02 `printer` 30×30 primary；标题「创盈云枢 · 云印控制台」19px 粗；副标题「Ubuntu · 15.6" 触摸终端 · 企业微信身份认证」12px `text3`）'),
            ('登录方式行', 'C02 `qr`（19px `primary`）+「企业微信扫码登录」15px 粗 + 小徽标「唯一登录方式」（11px `primary` / `primarySoft` / 边 `#c3d7fd` / 圆角 6）'),
            ('二维码与提示', 'C18 `CyQrCode`（`Size:190`, `Matrix`= app.js 固定演示矩阵；白底、1px `borderStrong`、圆角 12、内边距 9）；提示行 C02 `info` +「请打开企业微信「扫一扫」，扫描上方二维码完成身份认证」12.5px `text2`；说明「本终端仅支持企业微信扫码登录，不提供账号密码等其他登录方式。」11.5px `text3`'),
            ('演示入口', '分隔线：C06 ─「DEMO 演示」11.5px 粗 `text3` ─ C06；C19「直接进入」`Kind:"primary", Size:"lg", Icon:"play"` 通栏；说明「演示环境可跳过扫码，直接进入单屏控制台」11.5px `text3`'),
            ('底栏', '`surface2` 底、上边 1px `border`、内边距 10×20、居中：「创盈云枢 · 打印管理终端 | 未登录状态下不可查看任务与设备数据」11px `text3`'),
        ],
        typical_code='''// 登录成功后的控制器流程（规格 §6.3）
// doLogin("demo") → shell.ShowLogin = false
//                 → 显示 B02 自检（强制态）
//                 → 自检完成后进入 tasks
// 退出登录确认（O6）→ shell.ShowLogin = true，autoRun=false，runMode="manual"''',
        scenes=[
            ('V0 未登录', '全屏登录层覆盖一切页面内容；未登录状态下不可查看任务与设备数据'),
            ('登录成功', '`ShowLogin=false` → B02 自检强制态 → 完成后进入 `tasks`'),
            ('退出登录（O6 确认后）', '回到本层；`autoRun=false`、`runMode="manual"`、`checkDone=false`'),
        ],
        params_md='''> B 层无规格 §5 参数表；下表为按 §6.3 蓝图整理的**建议构造参数**（`B01LoginOptions`，【待确认】，评审后回填规格书与附录 A）。

| 参数 | 类型 | 默认值 | 说明（建议） |
|---|---|---|---|
| `OnDemoLogin` | `func()` | `nil` | 点击「直接进入」的回调（控制器执行 `doLogin("demo")`） |
| `OnQrTapped` | `func()` | `nil` | 点击二维码热区的回调（弹出 info Toast「请使用企业微信扫码登录」） |
| `Logo` | `fyne.Resource` | `nil` | logo.svg 资源；为 `nil` 或加载失败时回退 C02 `printer` 30×30 `primary` |
| `Compact` | `bool` | `false` | 断点紧凑态（面板宽 ≤94vw 自适应；文案不缩减） |''',
        events=[
            ('`OnDemoLogin`', '`func()`', '点击「直接进入」按钮（C19）时调用一次；控制器关闭登录层并进入自检流程。'),
            ('`OnQrTapped`', '`func()`', '点击二维码区域（C18）时调用一次；控制器弹 info Toast。'),
        ],
        slots=[
            ('—', '—', 'B 层整层复合视图：对外不暴露组合位；全部子元素（C02/C06/C18/C19 + 文本）按 §6.3 蓝图在内部固定装配。'),
        ],
        methods_extra=[],
        custom=[
            ('品牌资源', '`Logo`（建议）', '`logo.svg` 加载失败回退 C02 `printer` 30×30 `primary`，不得空白'),
            ('断点', '`Compact`（建议）', '面板宽 430 且 ≤94vw、高 ≤94vh；主体内容超出 94vh 时仅面板主体 `BodyScroll`，底栏固定'),
        ],
        notes=[
            '不显示任何「账号密码」输入框；登录方式行只呈现企业微信扫码 +「唯一登录方式」徽标。',
            '固定文案必须逐字一致（A1/A2 验收）：标题「创盈云枢 · 云印控制台」、副标题「Ubuntu · 15.6" 触摸终端 · 企业微信身份认证」、「企业微信扫码登录」「唯一登录方式」「请打开企业微信「扫一扫」，扫描上方二维码完成身份认证」「本终端仅支持企业微信扫码登录，不提供账号密码等其他登录方式。」「DEMO 演示」「直接进入」「演示环境可跳过扫码，直接进入单屏控制台」「创盈云枢 · 打印管理终端 | 未登录状态下不可查看任务与设备数据」。',
            '二维码热区 ≥190×190 满足触摸；点二维码只弹 Toast（`OnQrTapped`），点击面板外或面板空白不关闭登录层（登录层不是弹层，没有遮罩关闭语义）。',
            '「直接进入」为通栏主按钮高 ≥54（`lg`）；演示入口在正式环境是否隐藏属规格 Q6 待确认事项，本组件不内置隐藏逻辑。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌、C02、C03（挂载）、C06、C18、C19、C20 风格（不直接引用控制器）',
        deny='业务包；认证与状态重置（由 `OnDemoLogin` 回调交给控制器）；C30（登录层不进入弹层宿主）',
        boundary=[
            '不负责认证：不解析二维码、不请求企业微信、不校验登录态；`ShowLogin` 的切换由 C03 与控制器管理。',
            '不负责登录后自检流程：只通过 `OnDemoLogin` 通知控制器。',
        ],
        api_hand='''// 【待确认】B 层接口为按 §6.3 装配蓝图的建议签名，未在规格附录 A 冻结
type B01LoginOptions struct {
	OnDemoLogin func()            // 「直接进入」→ 控制器 doLogin("demo")
	OnQrTapped  func()            // 点二维码 → info Toast
	Logo        fyne.Resource     // logo.svg；nil/失败回退 C02 "printer"
	Compact     bool              // 断点 ≤1400
}

type B01LoginView struct{ widget.BaseWidget } // 内部：深色背景 + 居中面板（三段）
func NewB01LoginView(o B01LoginOptions) *B01LoginView''',
        api_note='B 层接口未冻结；本页签名为建议，子组件全部使用已冻结的 C 组件构造。',
        state=[
            '无业务状态：登录态（`loggedIn`）由控制器持有并驱动 `shell.ShowLogin`；本视图显示期间不可查看任务与设备数据（下层页面被全屏层覆盖）。',
            '内部布局：全屏 Stack（深色径向渐变背景 `#1c3054 → #0c1526 → #080f1c`）+ 居中面板（宽 430，≤94vw；高 ≤94vh；圆角 18；`surface` 底）。',
            '面板三段：品牌区（纵向渐变 `#f5f9ff→surface`、下边 1px `border`、内边距 20/26/15、居中）→ 主体（内边距 16/26/18、居中；纵向顺序：方式行 → 二维码（间距 14）→ 提示行（间距 11）→ 说明 → 分隔线 → 「直接进入」→ 演示说明）→ 底栏（固定）。',
            '面板总高超出 94vh 时仅主体可滚动，品牌区与底栏保持可见；二维码区域实现 `Tappable` 命中（≥190×190）。',
            '`OnDemoLogin` 由「直接进入」的 C19 `OnTapped` 直接转发；`OnQrTapped` 由二维码 C18 的 `OnTapped` 转发；二者 `nil` 时安全忽略。',
        ],
        style=[
            '背景：左上 `#1c3054` → `#0c1526` → `#080f1c` 径向深色渐变；面板 `surface` 底、圆角 18、外阴影。',
            '品牌区：渐变 `#f5f9ff→surface`、下边 1px `border`；标题 19px 粗、副标题 12px `text3`。',
            '主体：方式行 15px 粗 + 11px 徽标；提示 12.5px `text2`；说明 11.5px `text3`；二维码白底、1px `borderStrong`、圆角 12、内边距 9；底栏 `surface2` 底、上边 1px `border`、11px `text3`。',
        ],
        a11y=[
            '二维码热区 190×190、主按钮通栏高 ≥54，满足触摸目标基线；「直接进入」文字即动作语义。',
            '所有文字居中、对比度：浅色面板上 `text` / `text2` / `text3` 按 §1.3 令牌满足 ≥4.5:1（`text3` 用于辅助说明）。',
            '面板内纵向阅读顺序即视觉顺序（品牌 → 登录方式 → 二维码 → 提示 → 说明 → 演示入口）；二维码为可点对象，需有读屏标签（如「企业微信登录二维码」）。',
        ],
        tests=[
            ('功能', 'Given 空登录态 When `shell.LoginLayer = login; shell.ShowLogin = true` 布局于 1920×1080', '面板宽 430、圆角 18、居中；自上而下三段（品牌 / 主体 / 底栏）；A1 结构与元素顺序一致'),
            ('内容', 'Given 登录层可见 When 逐项核对文案', 'A2 的 7 处固定文案（标题、副标题、企业微信扫码登录、唯一登录方式、请打开企业微信…、本终端仅支持…、DEMO 演示、直接进入、演示环境…、底栏声明）逐字一致'),
            ('交互', 'Given 登录层可见 When 点击「直接进入」', '`OnDemoLogin` 调用一次；控制器执行后 `shell.ShowLogin` 变为 false 并打开 B02 强制态'),
            ('交互', 'Given 登录层可见 When 点击二维码中心', '`OnQrTapped` 调用一次（控制器弹 info Toast「请使用企业微信扫码登录」）；登录层不关闭'),
            ('交互', 'Given 登录层可见 When 点击面板外深色背景或面板空白', '登录层不关闭、无回调'),
            ('布局', 'Given 窗口 1366×768 When 显示登录层', '面板宽 430 且 ≤94vw，高 ≤94vh；超出时仅主体滚动，底栏始终可见；不出现「账号密码」输入'),
            ('状态', 'Given `Logo` 为 nil When 布局', '品牌区回退 C02 `printer` 图标（30×30 `primary`），不 panic、不留空白'),
        ],
        accept=[
            'A1 结构（面板三段、主体元素顺序）与 A2 内容（固定文案逐字）全部通过。',
            'A3 交互：点二维码出 info Toast；点「直接进入」关闭登录层并进入 B02 强制态（无 X）。',
            '不出现任何账号密码输入；二维码热区 ≥190×190；主按钮通栏高 ≥54。',
            '不依赖业务包；接口为建议签名（§10 待确认）。',
        ],
        tbd=[
            ('B01 对外接口（`B01LoginOptions` 字段名、`OnDemoLogin/OnQrTapped` 回调签名、`Logo` 资源注入方式）未冻结', '本文按 §6.3 给出建议签名；开发前评审并回填规格附录 A'),
            ('演示入口「直接进入」是否在正式环境隐藏（规格 Q6）', '当前按 DEMO 始终显示；Q6 结论为隐藏时由控制器/选项控制，不改变本视图结构'),
            ('二维码演示矩阵来源（`app.js` 固定演示矩阵）如何使用', '作为 C18 `Matrix` 传入，视图只负责摆放，不生成矩阵'),
        ],
        demo='`index.html` 48–66 行登录层；`app.js` `doLogin`；`styles.css` `.login-*` 段',
        complexity='中（全屏渐变背景 + 三段面板 + 子组件装配）',
        file_note='`LoginView`（B01）、`B01LoginOptions`、深色背景与面板三段布局、C02/C06/C18/C19 装配',
        extra_files=[('ui/b01_login_view_renderer.go', '可选拆分：渲染器与 panel/brand/body/method/qr/tip/footer 绘制（主文件过长拆分）')],
    ),

    dict(
        id='B02', name='SelfCheckDialog', layer='business', file='b02_self_check_dialog.go', zh='登录自检弹层',
        ep='Dialog + Descriptions', priority='P0', interactive=True,
        pos='O1 登录自检弹层：以 C31 `CyDialog` 变体承载（宽 980、≤1400 时 900，`MaxHeightRatio 0.94`），主体左右两栏——左栏 5 项自检（打印机设置 / 打印纸张设置 / 任务接收协议 / 任务接收有效性 / 打印机打印协议，每项带通过徽标与说明）+ 汇总提示（C15），右栏为「运行与接收配置」块（任务接收协议 C23、接收模式 C23、状态推送接口 C25 + C19 保存）；首次登录为强制态，完成后进入控制台。',
        base='''check := ui.NewB02SelfCheckDialog(ui.B02SelfCheckOptions{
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
})''',
        base_note='强制态：`CloseEnabled=false`、`ShowClose=false`，底部仅「重新自检」ghost 与主按钮「完成自检，进入控制台」，宿主层 `MaskClosable=false`；点主按钮完成自检后，控制器将同一实例切为非强制态（`CloseEnabled=true`、主按钮变「关闭」、X 出现、`MaskClosable=true`）。再次打开（非强制）标题为「登录自检 · 运行与接收配置」。',
        typical=[
            ('首次登录（强制态）', '`Title:"登录自检"`、`Subtitle:"创盈云枢 · 云印控制台 · 登录后必须执行的启动自检"`、`Width:980`（≤1400: 900）、`MaxHeightRatio:0.94`、`HeaderGradient:true`、`CloseEnabled:false`、`ShowClose:false`；Footer：「重新自检」ghost + 主按钮「完成自检，进入控制台」；点完成后按钮变「关闭」且 X 出现'),
            ('再次打开（非强制）', '`Title:"登录自检 · 运行与接收配置"`、主按钮「关闭」、`CloseEnabled:true`（X 显示）；可由设置页按钮或顶栏自检胶囊重新打开；关闭路径：X /「关闭」/ 遮罩'),
            ('左栏：5 项自检', '逐行：自检项名称 + C09 通过徽标 + 说明；顺序固定：打印机设置 → 打印纸张设置 → 任务接收协议 → 任务接收有效性 → 打印机打印协议；底部汇总 C15（全部通过 / 存在未通过项，文案由控制器按自检结果给出）'),
            ('右栏：运行与接收配置块', '任务接收协议 C23（SSE 可用且默认选中；RabbitMQ / MQTT `Disabled:true` + 徽标「二期迭代」）；任务接收有效性 / 接收模式 C23（全量接收（默认）/ 按账套角色）；状态推送接口 C25（`Kind:"text", Placeholder` 默认推送地址、`MinHeight:46`）+ C19「保存」；保存后写配置并刷新「任务接收有效性」「打印机打印协议」两项与可用性徽标，地址无效时出现校验错误'),
            ('联动', '修改推送地址并保存 → 任务接收有效性、可用性徽标、卡片头部状态同步变化（A25）；协议 / 模式切换写日志并 Toast，由控制器处理'),
        ],
        scenes=[
            ('O1 首次（强制）', '登录后立即弹出，层级 `self-check` / z230 / 不可遮罩关闭；唯一出口为「完成自检，进入控制台」'),
            ('O1 再次打开', '非强制：可随时关闭；标题带「运行与接收配置」，与设置页「运行与接收配置」卡同构'),
        ],
        params_md='''> B 层无规格 §5 参数表；下表为按 §6.8 O1 蓝图整理的**建议构造参数**（`B02SelfCheckOptions`，【待确认】）。

| 参数 | 类型 | 默认值 | 说明（建议） |
|---|---|---|---|
| `Force` | `bool` | `true` | 强制态：无 X、不可遮罩关闭、标题「登录自检」、主按钮「完成自检，进入控制台」；`false` 时为再次打开态 |
| `Items` | `[]CheckItem` | 必填 5 项 | 自检项 `{Name string; Passed bool; Note string}`；顺序固定为 5 项，`Note` 为说明文案 |
| `Summary` | `string` | `""` | 左栏底部 C15 汇总文案；空则不显示汇总条 |
| `SummaryTone` | `string` | `"success"` | 汇总条色调（全部通过 success / 存在未通过 warn 或 error） |
| `ReceiverConfig` | `fyne.CanvasObject` | `nil` | 右栏运行配置块（由控制器用 C23 ×2 + C25 + C19 装配并持有引用） |
| `OnRecheck` | `func()` | `nil` | 「重新自检」回调 |
| `OnComplete` | `func()` | `nil` | 强制态主按钮（完成自检）回调 |
| `OnClose` | `func()` | `nil` | 关闭回调（X / 非强制态主按钮「关闭」/ 遮罩） |''',
        events=[
            ('`OnRecheck`', '`func()`', '点击「重新自检」时调用；控制器重跑自检并更新 `Items/Summary` 与可用性。'),
            ('`OnComplete`', '`func()`', '强制态点击「完成自检，进入控制台」时调用；控制器关闭弹层、进入 `tasks`。'),
            ('`OnClose`', '`func()`', '非强制态点击 X /「关闭」时调用；强制态不触发（`CloseEnabled=false`）。'),
        ],
        slots=[
            ('`ReceiverConfig`', '`fyne.CanvasObject`', '右栏运行配置块内容；由控制器装配并传入，B02 负责左右两栏布局与卡片化容器。'),
            ('`Summary`', '`string`（C15 绘制）', '左栏底部汇总提示条；文案由自检结果决定。'),
        ],
        methods_extra=[],
        custom=[
            ('强制 / 非强制', '`Force`', '控制 C31 `CloseEnabled`、`ShowClose`、标题、主按钮文案与宿主层 `MaskClosable`；完成自检后由控制器切换为非强制并重绘同一实例'),
            ('自检项', '`Items`（建议）', '5 项顺序固定、不可增删；每项为「名称 + C09 通过徽标 + 说明」'),
            ('右栏内容', '`ReceiverConfig`（建议）', '协议 / 接收模式 / 推送接口 / 保存；与设置页第 2 卡同构复用'),
        ],
        notes=[
            '强制态不可通过点击遮罩、Esc 或空白处绕过：宿主层 `MaskClosable=false` 且 C31 `CloseEnabled=false`；唯一出口是主按钮（完成自检）。',
            '弹层本体不关闭自身：`OnComplete` / `OnClose` 由控制器负责 `host.Remove("self-check")` 与视图切换。',
            '左栏 5 项名称与顺序固定（A24）：打印机设置、打印纸张设置、任务接收协议、任务接收有效性、打印机打印协议；不得改写为简称或其他顺序。',
            'SSE 为唯一可选协议且默认选中；RabbitMQ / MQTT 置灰不可选并带「二期迭代」标识（A24），不得因配置变化变为可选。',
            '右栏保存推送地址后的联动（A25）由控制器完成：更新自检项 ④/⑤ 的通过态、汇总、卡片头部状态与可用性；B02 只负责渲染传入结果。',
            '源码组织上右栏配置块与 B05「运行与接收配置」卡共用（规格 §6.6：同构、复用 `CfgBlock`），避免两处样式漂移。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；已冻结 C 组件：C31、C09、C15、C23、C25、C19、C30',
        deny='业务包；自检项判定与配置读写（由控制器提供 `Items/Summary` 与 `ReceiverConfig` 的回调）；不直接创建配置模型',
        boundary=[
            '不执行自检判定、不保存配置：自检结果（`Items/Summary`）与右栏配置块的操作均由控制器驱动。',
            '不管理宿主层：`OverlayLayer` 的 `ID/Z/MaskClosable` 由控制器组装并 `Show/Remove`。',
        ],
        api_hand='''// 【待确认】B 层接口为按 §6.8 O1 的建议签名，未在附录 A 冻结
type CheckItem struct {
	Name   string // 5 项固定名称之一
	Passed bool
	Note   string // 说明文案
}

type B02SelfCheckOptions struct {
	Force          bool              // true=首次强制态
	Items          []CheckItem       // 固定 5 项
	Summary        string
	SummaryTone    string            // "success" | "warn" | "error"
	ReceiverConfig fyne.CanvasObject // 右栏运行配置块
	OnRecheck      func()
	OnComplete     func()
	OnClose        func()
}

type B02SelfCheckDialog struct{ widget.BaseWidget } // 内部持有 C31（c31 变体配置）
func NewB02SelfCheckDialog(o B02SelfCheckOptions) *B02SelfCheckDialog''',
        api_note='B 层接口未冻结；内部复用 C31 `CyDialog`（`Width:980`、`MaxHeightRatio:0.94`）与 C23/C25/C19 右栏，不新增 C 层能力。',
        state=[
            '内部状态：`Force` 模式决定关闭路径与文案；自检项通过态与汇总由外部 `Items/Summary` 注入，完成/重检时控制器重建或更新本视图。',
            '布局映射到 C31：`Title/Subtitle` 由 `Force` 决定（见 §6.8 O1）；`Body` = 左右两栏（左：5 项自检 + 汇总 C15；右：`ReceiverConfig`）；`Footer` = 「重新自检」ghost + 主按钮（`lg`）；`FooterAlign:"between"`；`BodyPadding` 12/16/14/16；强制态 `CloseEnabled=false`、`ShowClose=false`。',
            '宽度：Wide `Width:980`；Compact（≤1400）`Width:900` 并按 94vw 钳制；`Height:0` 随内容且受 `MaxHeightRatio:0.94` 约束，主体超限时 C31 `BodyScroll` 滚动。',
            '点击路径：主按钮 `OnTapped` → `Force ? OnComplete : OnClose`；「重新自检」→ `OnRecheck`；X → `OnClose`（仅非强制态渲染）；遮罩点击经宿主 `OnDismiss` 由控制器决定仅在非强制时关闭。',
            '完成自检后：控制器切换 `Force=false` → 视图切为「登录自检 · 运行与接收配置」标题、主按钮「关闭」、`CloseEnabled=true`、X 出现，并 `host` 层 `MaskClosable=true`（DEMO `renderCheckFoot` 行为）。',
        ],
        style=[
            '弹层外壳完全由 C31 绘制：白底圆角 16、头部浅蓝渐变 `#f5f9ff→#fff`、标题 19px 粗、副标题 12.5px `text3`、右上 44×44 关闭按钮；不另设 B 层私有配色。',
            '左栏：5 行自检项（名称 + C09 通过徽标 + 说明）+ 底部 C15 汇总；右栏：配置块（C23 卡片网格、C25 输入 + C19 保存）——间距、字号、圆角全部取各 C 组件自身规格。',
            '两栏等宽或按内容比例由 B02 内部布局决定（建议左栏略宽以容纳说明），整体不超出 C31 主体内边距 12/16/14/16。',
        ],
        a11y=[
            '弹层标题为读屏主入口；强制态唯一出口按钮文案明确「完成自检，进入控制台」，高 54（`lg`）。',
            '自检项通过态由 C09「徽标文字 + 颜色」双编码；5 项名称完整可读，不缩写。',
            '右栏字段与按钮沿用 C23/C25/C19 的触摸目标（≥44/46px）；两栏内容顺序即阅读顺序：先左栏自检结论、后右栏配置。',
        ],
        tests=[
            ('状态', 'Given `Force:true` When 以 `self-check` 层挂载（`MaskClosable:false`）', '无 X；底部仅「重新自检」+「完成自检，进入控制台」；标题「登录自检」、副标题「创盈云枢 · 云印控制台 · 登录后必须执行的启动自检」；点遮罩不关闭'),
            ('交互', 'Given 强制态 When 点击「完成自检，进入控制台」', '`OnComplete` 调用一次；控制器移除层并切换至 `tasks`；若仅切换为非强制态则标题变「登录自检 · 运行与接收配置」、主按钮「关闭」、X 出现'),
            ('功能', 'Given 左栏 5 项 When 布局', '名称与顺序为 打印机设置 → 打印纸张设置 → 任务接收协议 → 任务接收有效性 → 打印机打印协议；每项含通过徽标与说明；底部显示 C15 汇总（`Summary` 非空时）'),
            ('功能', 'Given 右栏 `ReceiverConfig` When 布局', '协议组 3 项：SSE 可选且选中，RabbitMQ/MQTT 置灰不可选并带「二期迭代」；接收模式 2 项：全量接收（默认）/ 按账套角色；推送接口 C25 + 「保存」按钮'),
            ('状态', 'Given 自检项 ④ 未通过、`SummaryTone:"error"` When 控制器更新 `Items/Summary` 并重绘', '对应行徽标变为未通过样式；汇总条显示错误文案与 error 色调；其余行不受影响'),
            ('布局', 'Given 1920×1080 与 1366×768 两档 When 显示', '宽度 980 / 900，总高 ≤94% 屏高；超出时主体滚动，头部与底部按钮区始终可见'),
            ('状态', 'Given 非强制态 When 点击 X 或遮罩', '`OnClose`（或经 `OnDismiss` 的控制器关闭）调用一次；组件不自行移除层'),
        ],
        accept=[
            'A23 状态：首次强制无 X、无遮罩关闭、仅「重新自检」+「完成自检，进入控制台」；完成后按钮变「关闭」且 X 出现。',
            'A24 内容：5 项名称/顺序一致；SSE 可选且默认，RabbitMQ/MQTT 置灰并带「二期迭代」。',
            'A25 交互：修改推送地址并保存后，任务接收有效性、可用性徽标、卡片头部状态同步变化；无效地址出现校验错误。',
            '弹层外壳、头部、底部与两栏布局符合 §6.8 O1 与 §6.9；强制态无法通过遮罩/空白绕过。',
        ],
        tbd=[
            ('B02 对外接口（`B02SelfCheckOptions` 字段、`CheckItem` 结构、`SummaryTone` 取值）未冻结', '按 §6.8 O1 给出建议签名；开发前评审并回填规格附录 A'),
            ('`CheckItem.Note` 的逐项说明文案与 `Summary` 的通过/未通过原文以 DEMO 为准，规格未逐字内联', '实现时由控制器从 DEMO 自检清单取原文传入；逐字核对纳入 A24 走查'),
            ('再次打开自检时底部「关闭」按钮的数量与位置（§6.8 O1 写「X /『关闭』/ 遮罩 / 底部『关闭』」）', '按「Footer = 重新自检 + 主按钮（文案变『关闭』）」实现，X 与遮罩走 `OnClose`；是否另加独立「关闭」按钮待确认'),
        ],
        demo='`app.js` `openSelfCheck` / `runSelfCheck` / `renderCheckFoot` / `finishSelfCheck`；`styles.css` `.dlg-check` / `.check-list` / `.check-item` 等',
        complexity='高（C31 变体 + 左右两栏 + 强制/非强制双态流转 + 右栏配置联动）',
        file_note='`SelfCheckDialog`（B02）、`B02SelfCheckOptions`、`CheckItem`、两栏布局、C31 配置映射（双态 Footer 切换）',
        extra_files=[('ui/b02_self_check_dialog_renderer.go', '可选拆分：渲染器与 body/left/list/checkrow 绘制（主文件过长拆分）')],
    ),

    dict(
        id='B03', name='TasksView', layer='business', file='b03_tasks_view.go', zh='打印任务页',
        ep='Dashboard', priority='P0', interactive=True,
        pos='V1 打印任务页（`ActiveView=="tasks"`，不进整页滚动）：以 C04 加权网格三列排布 5 张卡片——左列「当前正在执行」+「已接收发货任务」，中列「即将执行的打印队列」（唯一强调卡），右列「统计信息」+「已完成 / 已拦截」；页面只负责网格装配与断点参数，卡片内容与数据绑定由控制器写入。',
        base='''tasks := ui.NewB03TasksView(ui.B03TasksOptions{
    CurrentCard:  currentCard,  // A 当前正在执行（C05）
    ReceivedCard: receivedCard, // B 已接收发货任务（C05）
    QueueCard:    queueCard,    // C 即将执行的打印队列（C05，Emphasized:true）
    StatsCard:    statsCard,    // D 统计信息（C05）
    HistoryCard:  historyCard,  // E 已完成 / 已拦截（C05）
})
shell.SetContent(tasks) // ActiveView == "tasks"；shell.PageScroll = false''',
        base_note='5 张卡片及其内部所有子组件（C09/C10/C11/C12/C13/C14/C15/C16/C19/C20/C21/C28）由控制器按规格 §6.4 蓝图构造并持有引用；B03 只把它们摆进三列网格，不持有数据。断点参数：列宽 `.92fr : 1.5fr : .92fr`、`Gap` 12（Compact 9）、左/右列首行高 256（Medium/Compact 242）。',
        typical=[
            ('三列网格（Wide）', '`C04 Columns:[0.92, 1.5, 0.92], Rows:[1fr], Gap:12`；左列内嵌两行（Row0 Fixed 256 / Row1 Weight 1，Gap 12）；中列队列卡跨满整列高；右列内嵌两行（Row0 auto 按内容 / Row1 Weight 1，Gap 12）'),
            ('A 当前正在执行（左上）', 'C05 `Icon:"activity", Title:"当前正在执行", Subtitle:"设备实时处理 · 自动推进", BodyScroll:true`；HeaderTools：C09 mini（`打印服务可用/不可用`）+ C09 `Status:"running"`；Body：有任务=任务块 + 客户条 + 元信息条 + C11（`Value:progress, Tone:"auto", Animate:true`）+ 进度头「进度 64%」+ 动作行（C19「完成并取下一项」primary、「优先」top xs、「拦截」block xs）；无任务=C14「暂无正在执行的任务 / 等待自动推进或手动完成当前任务」'),
            ('B 已接收发货任务（左下）', 'C05 `Icon:"box", Title:"已接收发货任务", Subtitle:"接口拉取 · 自动生成打印任务"`；HeaderTools：C09 mini（数据源状态）+ C09 `Status:"neutral", Label:"N 单"` + 地址未通过校验时的「演示数据」标记；Body：C16 `Dense:true, HighlightTopRow:true`，列：发货单号/客户名称（权重 1.6，两行式）、发货日期（96）、优先级（58）、接收时间（92）；行点击 → O7 详情（`src="shipments"`）；空态 C14「暂无发货任务」'),
            ('C 即将执行的打印队列（中列）', 'C05 `Emphasized:true, Icon:"tasks", Title:"即将执行的打印队列", Subtitle:"触摸行内按钮即可「优先」或「拦截」", Footer=队列操作引导（Compact 隐藏）`；HeaderTools：C09 mini（打印服务状态）+ C09 `Status:"neutral", Label:"N 项待打印"`；Body：C16 `Dense:false`，列：顺序（44）、打印任务/客户名称（权重 1）、状态（64）、操作（128，右对齐）；操作列为 C19「优先」`Kind:"top", Size:"xs"`（首行 `Disabled:true`）与「拦截」`Kind:"block", Size:"xs"`；状态列为 C09（`queued/priority/running` 等）'),
            ('D 统计信息（右上）', 'C05 `Icon:"activity", Title:"统计信息", Subtitle:"发货 / 打印中 / 待打印 / 已打印", BodyScroll:false`；HeaderTools：C28 `Size:"md", Value:statDate, Clearable:false`；Body：2×2 C10（发货 slate/box、打印中 blue/printer、待打印 amber/tasks、已打印 green/check）；脚注行为统计口径说明（11px `text3`）'),
            ('E 已完成 / 已拦截（右下）', 'C05 `Icon:"clock", Title:"已完成 / 已拦截", Subtitle:"「重新打印」移回队列", BodyScroll:true`；HeaderTools：C21 `Variant:"chip", Size:"sm"`，选项 all/printed/blocked；Body：C16 `Dense:true`，列：发货单号（权重 1.3）、打印时间（96）、状态（84）、操作（52，右对齐）；操作列 C20 `Icon:"reprint", Kind:"reprint", Size:44`；行点击 → O7（`src="history"`）；空态 C14「暂无记录」'),
        ],
        typical_code='''// 断点（规格 §6.4 / §6.9）
//  ≤1500：左/右列首行高 242
//  ≤1400：网格 Gap 9；卡片头内边距 9×12、副标题隐藏；表格内边距 7×10；
//          btn-xs 高 38；历史筛选 chip 高 32；日期触发器高 44
// 数据驱动顺序（renderTasks，控制器）：
//  告警条 → 自动状态 → 统计 → 顶栏摘要 → 发货表 → 当前任务 → 队列 → 历史 → 设备摘要 → 刷新查询结果''',
        scenes=[
            ('V1 打印任务（默认视图）', '登录后自检完成进入此页；5 卡一屏可见，不整页滚动'),
            ('数据刷新', '控制器按 §6.4 数据驱动顺序调用各卡片子组件的 `Set*` 写入，不重建页面'),
            ('视图切入（`switchView("tasks")`）', '地址校验 → 告警条、自动状态胶囊、四张统计、顶栏摘要、发货/当前/队列/历史、设备摘要全部重渲染'),
        ],
        params_md='''> B 层无规格 §5 参数表；下表为按 §6.4 蓝图整理的**建议构造参数**（`B03TasksOptions`，【待确认】）。

| 参数 | 类型 | 默认值 | 说明（建议） |
|---|---|---|---|
| `CurrentCard` | `*CyCard` | 必填 | A 当前正在执行（C05，含 HeaderTools 与 Body） |
| `ReceivedCard` | `*CyCard` | 必填 | B 已接收发货任务（C05） |
| `QueueCard` | `*CyCard` | 必填 | C 即将执行的打印队列（C05，`Emphasized:true`） |
| `StatsCard` | `*CyCard` | 必填 | D 统计信息（C05） |
| `HistoryCard` | `*CyCard` | 必填 | E 已完成 / 已拦截（C05） |
| `Compact` | `bool` | `false` | 断点 ≤1400：Gap 9、首行高 242；`Medium`（≤1500）首行高 242 由 `Gap` 与行高参数体现 |''',
        events=[
            ('—', '—', '视图本身不抛事件：全部交互（行点击、行内按钮、筛选切换、日期触发、完成/优先/拦截）由各卡片内 C 组件的回调直接连到控制器。'),
        ],
        slots=[
            ('`CurrentCard` / `ReceivedCard` / `QueueCard` / `StatsCard` / `HistoryCard`', '`*CyCard`', '5 张卡片的组合位（构造注入）；视图只负责将其放入三列网格，不修改卡片内部。'),
        ],
        methods_extra=[],
        custom=[
            ('列宽比例', '内置（规格 §6.4）', '`.92fr : 1.5fr : .92fr`（Wide / Medium / Compact 同）'),
            ('行高', '`Compact`/`Medium`（建议）', '左/右列首行 256（Wide）；≤1500 时 242；右列行 0 `auto`、行 1 `Weight 1`'),
            ('断点间距', '`Gap`', '12（Wide/Medium）；Compact 9'),
        ],
        notes=[
            '5 张卡片的数量、归属列与相对位置固定（A7）：左 2 / 中 1 / 右 2；中列队列卡为唯一 `Emphasized` 卡；左列首卡与右列首卡顶对齐等高。',
            '队列卡行内「优先」「拦截」按钮必须常驻可见、不依赖滚动（每行高 ≥42）；首行「优先」`Disabled:true`。',
            '本页禁止整页滚动：`shell.PageScroll=false`，所有滚动发生在卡片内（C05 `BodyScroll` 或表格滚动）。',
            '不要在 B03 内缓存业务数据或直接读 `store`：5 张卡片由控制器构建并持有，数据写入通过子组件 `Set*` 完成。',
            '卡片标题 / 副标题与统计四格名称逐字固定（A8）：当前正在执行 / 已接收发货任务 / 即将执行的打印队列 / 统计信息 / 已完成 / 已拦截；统计四格 发货 / 打印中 / 待打印 / 已打印。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；已冻结 C 组件：C04、C05（及卡片内 C09–C16、C19–C21、C28）',
        deny='业务包；数据拉取与状态计算（由控制器与子组件处理）；C03（外壳由根装配持有）',
        boundary=[
            '不创建卡片内部子组件、不绑定数据：5 张 `*CyCard` 实例由控制器装配后传入。',
            '不执行视图切换：`shell.SetContent` 与 `ActiveView` 由控制器管理。',
        ],
        api_hand='''// 【待确认】B 层接口为按 §6.4 装配蓝图的建议签名，未在附录 A 冻结
type B03TasksOptions struct {
	CurrentCard  *CyCard // A 当前正在执行
	ReceivedCard *CyCard // B 已接收发货任务
	QueueCard    *CyCard // C 即将执行的打印队列（Emphasized）
	StatsCard    *CyCard // D 统计信息
	HistoryCard  *CyCard // E 已完成 / 已拦截
	Compact      bool    // ≤1400
}

type B03TasksView struct{ widget.BaseWidget } // 内部：C04 三列网格 + 左/右列嵌套两行
func NewB03TasksView(o B03TasksOptions) *B03TasksView''',
        api_note='B 层接口未冻结；网格布局复用已冻结的 C04 `CyRatioGridLayout`。',
        state=[
            '无业务状态：仅持有 5 个卡片引用并完成网格布局；数据刷新全部由控制器驱动子组件完成。',
            '网格计算（Wide）：根 C04 `Columns:[0.92, 1.5, 0.92], Rows:[1fr], Gap:12`；左列（in C04 两行）`Rows:[Fixed 256, Weight 1], Gap:12` 依次放 CurrentCard、ReceivedCard；中列直接放 QueueCard（跨满整列）；右列 `Rows:[auto, Weight 1], Gap:12` 依次放 StatsCard、HistoryCard。',
            'Medium（1401–1500）：左/右列首行高变 242，其余同 Wide；Compact（≤1400）：`Gap` 9、首行 242，卡片自身按各自规格进入紧凑态（副标题隐藏、内边距收紧等由 C05 及子组件负责）。',
            '本视图不监听任何事件；卡片内交互组件由控制器在构造卡片时已挂好回调。',
        ],
        style=[
            '背景 `bg`（由 C03 主区提供）；网格间距 12（Compact 9）；列宽比 `.92fr : 1.5fr : .92fr` 由 B03 内部 C04 参数决定。',
            '不新增任何视觉样式：卡片圆角/边框/标题样式取 C05，强调卡 `Emphasized` 由 C05 绘制；表格、标签、按钮样式取各自组件规格。',
        ],
        a11y=[
            '页面阅读顺序：左列（当前正在执行 → 已接收发货任务）→ 中列（队列）→ 右列（统计信息 → 已完成 / 已拦截）与视觉栅格一致；卡片标题即各区块语义标题。',
            '队列行内按钮高 38（`xs`，≤1400 时仍按规格 §6.4 为 38）位于行高 ≥42 的表格行内，热区不重叠（按钮间距由行内布局保证 ≥8）；其余卡片内控件按其组件规格 ≥44。',
            '状态信息（可用性、状态标签、进度百分比）均为「文字/数字 + 颜色」双编码，不单靠颜色。',
        ],
        tests=[
            ('布局', 'Given 5 张卡片、窗口 1920×1080 When 视图布局', '三列比例 `.92 : 1.5 : .92`、Gap 12；左列两行（首行 256）放 A/B，中列队列卡满高，右列（行 0 auto、行 1 1fr）放 D/E；A 与 D 顶对齐等高（A7）'),
            ('布局', 'Given 窗口 1366×768 When 视图布局', 'Gap 9、左/右列首行 242；页面无整页滚动条（`PageScroll=false`）；队列卡两按钮仍常驻可见'),
            ('边界', 'Given 任一卡片为 nil When 构造', '不 panic：对应网格单元留空，其余卡片照常排布，并记录调试日志'),
            ('状态', 'Given 控制器将队列首行设为已有任务 When 刷新', '首行「优先」`Disabled:true`、点击不触发；其余行「优先」「拦截」可点（此为子组件状态，经控制器写入）'),
            ('交互', 'Given 历史行 C20 重打按钮 When 点击', '由卡片内 C20 回调进入重打流程（O3）；B03 不拦截、不转发事件'),
            ('内容', 'Given 视图布局完成 When 核对 5 卡标题与统计四格', 'A8 标题逐字一致：当前正在执行 / 已接收发货任务 / 即将执行的打印队列 / 统计信息 / 已完成 / 已拦截；四格：发货 / 打印中 / 待打印 / 已打印'),
        ],
        accept=[
            'A7 结构：5 卡数量与相对位置（左 2 / 中 1 / 右 2，左 1 与右 1 顶对齐等高）；队列卡为唯一强调卡；队列两按钮常驻可见。',
            'A8 内容：5 卡标题/副标题与统计四格标题逐字一致。',
            '两档分辨率下无整页滚动；网格比例、Gap、首行高符合 §6.9 度量表。',
            'B03 不含业务逻辑、不读 `store`；接口为建议签名（§10 待确认）。',
        ],
        tbd=[
            ('B03 对外接口（`B03TasksOptions` 字段名与装配职责划分：视图接收 5 个 `*CyCard`）未冻结', '按 §6.4 给出建议签名；若评审更倾向「视图内建卡片 + 回调注入」，需重写本文 §4/§5 后回填附录 A'),
            ('QueueCard 的 Footer 引导文案与「演示数据」标记的具体承载（C15 轻量提示条或文本）以 DEMO 原文为准', '实现由控制器按 `#queueFoot` 原文传入；B03 只负责装配'),
            ('左列首行高 256 的来源（`--top-h`）与右列行 0 `auto` 混排时的高度归一化', '按规格 §6.4 数值实现：左列 `Fixed 256/242`、右列 `auto`；如两列首行不齐平需走查确认'),
        ],
        demo='`index.html` 117–153 行（V1 五卡）；`app.js` `renderTasks`；`styles.css` `.kgrid-tasks` / `.kgrid` / `--top-h`',
        complexity='中（三列加权网格 + 左右列嵌套行 + 断点参数）',
        file_note='`TasksView`（B03）、`B03TasksOptions`、三列网格装配（C04）、左/右列嵌套行、断点行高',
    ),

    dict(
        id='B04', name='DeviceView', layer='business', file='b04_device_view.go', zh='设备状态页',
        ep='Descriptions 页', priority='P1', interactive=True,
        pos='V2 设备状态页（`ActiveView=="device"`，唯一允许整页滚动的页面）：C04 两列网格（`1fr : 1.15fr`，`Rows:[auto, auto]` 内容驱动高度）——Row0 横幅卡「当前识别设备」跨两列；Row1 左列纵向三卡（设备状态摘要 / 设备身份信息 / CUPS 打印队列），右列「当前系统信息」卡（7 个分区：操作系统、实时内存、实时硬盘、CPU 详细信息、运行环境信息、其他关联系统信息）；系统信息每 5 秒采样刷新。',
        base='''device := ui.NewB04DeviceView(ui.B04DeviceOptions{
    BannerCard:   bannerCard,   // 当前识别设备（C05，Header 隐藏）
    SummaryCard:  summaryCard,  // 设备状态摘要（C05 + C13 kv）
    IdentityCard: identityCard, // 设备身份信息（C05 + C13 kv-mono）
    CupsCard:     cupsCard,     // CUPS 打印队列（C05 + C16）
    SysInfoCard:  sysInfoCard,  // 当前系统信息（C05，7 分区）
})
shell.SetContent(device) // ActiveView == "device"；shell.PageScroll = true''',
        base_note='横幅卡使用 C05 隐藏 Header、Body 为横向布局（内边距 14/18、间距 18）：52×52 图标块（`primarySoft` 底、圆角 12、C02 `printer` 28px `primary`）+ 信息列（标签「当前识别设备」12px `text2`、设备名称 20px 粗、元信息 12.5px `text2` 等宽数字）+ 状态区（C09 `online/offline` + C09 `Tone:"plain"` 驱动名 + C19 模拟断开/恢复按钮）。系统信息采用「7 分区，每区 = 分区头 + 内容」；每 5s 仅重绘该卡内容（`SetSections`，见 §10），不重建卡片外壳。',
        typical=[
            ('Row0 横幅卡（跨两列）', '设备名称「EPSON LQ-630KII」、元信息「EPSON · USB · 自 08:30 在线」；状态区：C09 `Status:"online"`「在线」（离线 `Status:"offline"`「离线」）+ C09 `Tone:"plain", Label:"CUPS 驱动"` + C19 `Size:"xs", Icon:"alert"|"refresh", Text:"模拟断开"|"模拟恢复"` → `simLink`'),
            ('左列 1 设备状态摘要', 'C05 `Icon:"device", Title:"设备状态摘要", Subtitle:"设备模块信息 · 单屏总览", Footer=C19「参数配置」primary → goto-settings`；Body：C13 `Variant:"kv"` 6 行（识别设备 printer / 设备状态 activity ok|err / 纸张规格 box / 任务数据源 link ok|err|warn / CUPS 作业 tasks / 运行模式 play ok|warn）+「碳带余量」行（值「23% · 偏低」warn + C11 `Value:23, Tone:"warn", Height:6`）'),
            ('左列 2 设备身份信息', 'C05 `Icon:"shield", Title:"设备身份信息", Subtitle:"唯一标识与驱动信息"`；Body：C13 `Variant:"kv-mono"` 8 行（设备厂商 / 设备型号 / 序列号 S/N / 固件版本 / 设备 URI / 连接端口 / 驱动程序 / 在线起始）'),
            ('左列 3 CUPS 打印队列', 'C05 `Icon:"tasks", Title:"CUPS 打印队列", Subtitle:"系统打印服务作业列表", HeaderTools=C09「N 个作业」`；Body：C16 `Dense:false`，列：作业 ID（mono `cups-xx`）/ 作业名称 / 状态（C09）/ 大小（右对齐）/ 提交时间（右对齐）；5 行示例；空 → C14'),
            ('右列 当前系统信息', 'C05 `Icon:"activity", Title:"当前系统信息", Subtitle:"HH:MM:SS 采集 · 每 5 秒自动刷新", HeaderTools=C19「刷新」ghost + `refresh`，BodyScroll:false`；Body 7 分区：① 操作系统 C12 boxed compact 6 格 ② 实时内存 C12 4 格 + C11 ③ 实时硬盘 C12 6 格 + C11 ④ CPU 详细信息 C12 5 格 + C11 + 每核 C12 单格 ⑤ 运行环境信息 C12 6 格（Go 版本 / Fyne 版本 / CUPS 版本 / 图形显示服务 / GTK 版本 / 语言环境）⑥ 其他关联系统信息 C12 9 格（运行时长 / 进程数 / 负载 1·5·15 / 终端分辨率 / 采集间隔 / 网络地址 / 采集方式 / 静态来源 / 采集时间）'),
            ('采样与刷新', '`sysTick` 每 5s 采样并更新：仅当 `ActiveView=="device"` 时重绘该卡；点「刷新」立即采样并 toast info「系统信息已刷新」；「模拟断开」→ 设备离线 + O5 弹出 + 可用性变红；「模拟恢复」→ O5 自动关闭'),
        ],
        scenes=[
            ('V2 设备状态（整页可滚）', '唯一 `shell.PageScroll=true` 的页面：内容高于视口时整页纵向滚动，卡片内部不滚动（内容完整展开）'),
            ('每 5s 自动刷新', '系统信息卡「HH:MM:SS 采集」时间与指标变化；其它卡片不变'),
            ('模拟断开 / 恢复', '横幅按钮文案与设备状态标签切换；断连时弹 O5（z240，`link-alert`），恢复连接后自动关闭'),
        ],
        params_md='''> B 层无规格 §5 参数表；下表为按 §6.5 蓝图整理的**建议构造参数**（`B04DeviceOptions`，【待确认】）。

| 参数 | 类型 | 默认值 | 说明（建议） |
|---|---|---|---|
| `BannerCard` | `*CyCard` | 必填 | 当前识别设备横幅卡（跨两列） |
| `SummaryCard` | `*CyCard` | 必填 | 设备状态摘要卡 |
| `IdentityCard` | `*CyCard` | 必填 | 设备身份信息卡 |
| `CupsCard` | `*CyCard` | 必填 | CUPS 打印队列卡 |
| `SysInfoCard` | `*CyCard` | 必填 | 当前系统信息卡（7 分区；需支持分区级刷新，见 §10） |''',
        events=[
            ('—', '—', '视图本身不抛事件：横幅「模拟断开/模拟恢复」、摘要卡「参数配置」、系统信息「刷新」均为卡片内 C 组件的回调，由控制器直接绑定。'),
        ],
        slots=[
            ('`BannerCard` / `SummaryCard` / `IdentityCard` / `CupsCard` / `SysInfoCard`', '`*CyCard`', '5 张卡片的组合位（构造注入）；视图只负责两列网格与跨列关系。'),
        ],
        methods_extra=[],
        custom=[
            ('列宽', '内置（§6.5）', '`1fr : 1.15fr`（三档断点同）'),
            ('行高', '内置（§6.5）', '`Rows:[auto, auto]`：整网随内容，页高自然增长由 `PageScroll` 承接'),
            ('卡片间距', '`Gap`', '12（Compact 9）'),
        ],
        notes=[
            '本页是唯一允许整页滚动的页面：必须由控制器置 `shell.PageScroll=true`，且卡片内部不使用滚动（`BodyScroll=false`）；离开本页时恢复 `false`。',
            '横幅卡固定跨两列且位于第一行；左列三卡顺序固定：设备状态摘要 → 设备身份信息 → CUPS 打印队列；右列为系统信息卡（A12）。',
            '系统信息卡 7 个分区的「分区头 + 内容」样式与 12.5px 收紧规则在 Compact 下由卡片/子组件自身承担；B04 不重写子组件样式。',
            '系统信息每 5s 只刷新内容、不重建卡片外壳（避免整页滚动位置跳动与闪烁）；采样间隔与数据由控制器负责。',
            '「参数配置」按钮常驻摘要卡底栏（Footer），不随滚动消失于卡片外；请勿把它移到页面级工具栏。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；已冻结 C 组件：C04、C05（及卡片内 C02、C09、C11、C12、C13、C14、C16、C19）',
        deny='业务包；系统采样（CPU/内存/硬盘/CUPS 采集由控制器完成并注入）；C03（外壳由根装配持有）',
        boundary=[
            '不采集系统指标、不维护 CUPS 作业：所有数值由控制器采样后写入各卡片子组件。',
            '不管理弹层（O5 断连提示由控制器向 C30 宿主 `Show/Remove`）。',
        ],
        api_hand='''// 【待确认】B 层接口为按 §6.5 装配蓝图的建议签名，未在附录 A 冻结
type B04DeviceOptions struct {
	BannerCard   *CyCard // Row0 跨两列
	SummaryCard  *CyCard // Row1 左列第 1 卡
	IdentityCard *CyCard // Row1 左列第 2 卡
	CupsCard     *CyCard // Row1 左列第 3 卡
	SysInfoCard  *CyCard // Row1 右列
}

type B04DeviceView struct{ widget.BaseWidget } // 内部：C04 两列网格（Rows:[auto, auto]）
func NewB04DeviceView(o B04DeviceOptions) *B04DeviceView''',
        api_note='B 层接口未冻结；内部使用 C04 `CyRatioGridLayout`（`Columns:[1, 1.15]`, `Rows:[Auto, Auto]`, `Gap:12`）。系统信息的分区级刷新能力见 §10（`CyCard` 是否提供 `SetSections` 未冻结）。',
        state=[
            '无业务状态：仅持有 5 张卡片引用与网格参数；采样数据、刷新节奏、连接状态都由控制器驱动子组件。',
            '网格：根 C04 `Columns:[1, 1.15], Rows:[auto, auto], Gap:12`；`BannerCard` 占 Row0 Col0 `ColSpan=2`；Row1 Col0 为纵向三卡容器（间距 12，内容高度各自自然）；Row1 Col1 为 `SysInfoCard`。',
            '布局高度：两行均为 `auto`，整网高度 = 内容高度之和；不使用 `1fr` 拉伸，保证卡片内容完整展开、页面滚动承接溢出。',
            '刷新约束：`sysTick` 每 5s 采样，仅 `ActiveView=="device"` 时更新 `SysInfoCard` 内容（不重建卡片外壳、不改变页面滚动位置）；手动「刷新」立即采样并提示。',
            '模拟断开/恢复由横幅内 C19 回调触发；B04 不切换文案，文案与状态由控制器写入 C09/C19。',
        ],
        style=[
            '页面样式完全来自 C03 主区背景与 5 张 C05 卡片；B04 只决定两列比例（`1fr : 1.15fr`）、跨列（横幅跨两列）与卡片间距 12（Compact 9）。',
            'Compact 断点下系统信息各格字号/内边距收紧（`sys-cell` 12.5px、`sys-cards` 间距 8、`sys-meter` 内边距 7×9）由 C12/C11/卡片内部负责，B04 不覆盖。',
        ],
        a11y=[
            '阅读顺序：横幅（设备身份 + 状态 + 模拟按钮）→ 左列三卡（摘要 → 身份 → CUPS）→ 右列系统信息 7 分区，与视觉从上到下、从左到右一致。',
            '整页可滚动，但所有主要操作（模拟断开/恢复、参数配置、刷新）位于卡片头部/底栏且各卡片完整展开，不藏在折叠区；触摸目标沿用各子组件规格。',
            '系统信息每个分区均有分区标题，数值与单位成对出现；颜色仅作辅助（如余量偏低同时有「偏低」文字）。',
        ],
        tests=[
            ('布局', 'Given 5 张卡片、窗口 1920×1080 When 视图布局', '横幅卡跨两列且在第一行；左列三卡顺序为摘要/身份/CUPS；右列为系统信息卡；列宽比 1:1.15（A12）'),
            ('布局', 'Given 内容高度 1400px、视口 768 高 When 显示', '整页可纵向滚动（`PageScroll=true`），卡片内部无滚动条；页面滚动到底可见系统信息卡全部分区'),
            ('状态', 'Given `ActiveView=="device"` When 控制器触发一次 5s 采样', '系统信息卡「HH:MM:SS 采集」时间文本更新、指标变化；其余 4 卡不重绘（无闪烁）、页面滚动位置不变'),
            ('状态', 'Given `ActiveView=="tasks"` When 5s 采样触发', '设备视图不更新（处于不可见状态）；切回 `device` 时立即采样一次'),
            ('交互', 'Given 横幅显示「模拟断开」 When 点击', '回调进入 `simLink`：设备状态标签变离线、系统/topbar 可用性变红、O5 弹层出现；按钮文案变「模拟恢复」'),
            ('交互', 'Given 系统信息卡 When 点击「刷新」', '立即采样一次并弹 info Toast「系统信息已刷新」；退出登录/切页后不残留定时器（控制器职责）'),
        ],
        accept=[
            'A12 结构：横幅跨两列 + 左列摘要/身份/CUPS + 右列系统信息 7 分区。',
            'A13 状态：每 5s「HH:MM:SS 采集」时间与指标变化；点「刷新」立即采样 + Toast。',
            'A14 交互：横幅「模拟断开」→ 设备离线 + O5 弹出 + 可用性变红；「模拟恢复」→ O5 自动关闭。',
            '三档断点下无卡片内滚动，整页滚动仅此页；卡片间距与列宽符合 §6.9；接口为建议签名（§10 待确认）。',
        ],
        tbd=[
            ('B04 对外接口（`B04DeviceOptions` 字段名）未冻结', '按 §6.5 给出建议签名；开发前评审并回填规格附录 A'),
            ('系统信息分区级刷新接口：规格 §6.5 写「重绘只调用 `sysInfoCard.SetSections(...)`，不重建卡片外壳」，但 C05 未冻结该方法', '需在 C05 或 C12 补充冻结 `SetSections(...)`（或在规格中改为重建该卡片实例并接受闪烁）；当前 B04 仅声明「刷新入口由控制器调用子组件实现」'),
            ('横幅卡「隐藏 Header」的 C05 参数名（规格 §6.5 写「Header 隐藏」，§5 C05 未列对应字段名）', '沿用 C05 的 Header 组合位为空即隐藏的约定（`Header` / `HeaderTools` 为 nil）；若 C05 有独立开关以 C05 规格为准'),
        ],
        demo='`index.html` V2 设备段；`app.js` `renderDevice` / `renderSysInfo` / `doSysRefresh` / `simLink`；`styles.css` `.kgrid-device` / `.sys-*` / `.ga-sysinfo`',
        complexity='中（两列跨列网格 + 5 卡装配 + 内容驱动高度）',
        file_note='`DeviceView`（B04）、`B04DeviceOptions`、两列跨列网格装配（C04）、左列三卡纵向容器',
    ),

    dict(
        id='B05', name='SettingsView', layer='business', file='b05_settings_view.go', zh='系统设置页',
        ep='Form 页 + Tabs', priority='P1', interactive=True,
        pos='V3 系统设置页（`ActiveView=="settings"`，整页不滚动）：C04 三列网格（`.8fr : 1.05fr : 1.05fr`，Compact `.75fr : 1.12fr : 1.05fr`，`Rows:[1fr]`，Gap 12）= 左列 2 卡（默认打印机设备、运行与接收配置）+ 中列 1 卡（打印机与纸张配置：C24 ×3、联动说明、Footer 脏标记/保存/恢复默认）+ 右列 2 卡（当前登录用户、打印任务数据获取接口：C15 + C29 表单 7 字段 + 动作栏）。',
        base='''settingsView := ui.NewB05SettingsView(ui.B05SettingsOptions{
    DefaultPrinterCard: defPrinterCard, // 默认打印机设备（C05 + C12 boxed 2 列 6 格）
    RuntimeCard:        runtimeCard,    // 运行与接收配置（C05 + 配置块 CfgBlock）
    PaperCard:          paperCard,      // 打印机与纸张配置（C05 + C24 ×3 + 分隔线 + 汇总 + Footer）
    UserCard:           userCard,       // 当前登录用户（C05 + C17 + 退出 C20）
    FormCard:           formCard,       // 打印任务数据获取接口（C05 + C15 + C29 表单）
})
shell.SetContent(settingsView) // ActiveView == "settings"；shell.PageScroll = false''',
        base_note='5 张卡片与卡内子组件由控制器按 §6.6 构造并持有引用；「运行与接收配置」卡内配置块与 B02 自检弹层右栏同构（规格 §6.6：复用 `CfgBlock`）。纸张配置联动（类型切普通打印机 → 联数/规格整组隐藏并显示 A4 说明；切回针式恢复记忆值；任一变化立即生效并 Toast、写操作日志）全部由控制器完成，B05 不处理。',
        typical=[
            ('左列 1 默认打印机设备', 'C05 `Icon:"printer", Title:"默认打印机设备", Subtitle:"当前已设置并启用的输出设备", HeaderTools=C09{Status:"enabled", Label:"已启用"}`；Body：C12 `Style:"boxed", Columns:2` 6 格（设备名称 / 设备型号 / 设备 URI / 连接端口 / 驱动程序 / 当前状态，值等宽）'),
            ('左列 2 运行与接收配置', 'C05 `Icon:"link", Title:"运行与接收配置", Subtitle:"任务接收协议 · 接收模式 · 状态推送接口", HeaderTools=C09{Status:"plain", Label:recvModeLabel()}`；Body：配置块 = 任务接收协议 C23（SSE 默认选中，RabbitMQ/MQTT 禁用 + 「二期迭代」）+ 任务接收有效性/接收模式 C23（全量接收（默认）/ 按账套角色）+ 状态推送接口 C25 + C19「保存」（保存后校验、Toast、按 `validateAddress` 判有效）'),
            ('中列 3 打印机与纸张配置', 'C05 `Icon:"printer", Title:"打印机与纸张配置", Subtitle:"类型联动纸张设置 · 触摸选择即时生效", HeaderTools=C09{Status:"plain", Label:paperSpec()}`；Body（纵向）：C24 打印机类型（`dotmatrix` 针式 / `normal` 普通，`Icon:"printer", ActiveIcon:"check"`）→ 针式参考型号说明行（C15 轻量 info「针式打印机参考型号：EPSON LQ-630KII」）→ C06 分隔线 → 联数类型 C24（二联–七联 6 项，按 3 列×2 行 `Columns:3, MinHeight:44`，见 §10）→ 规格 C24（一等/二等/三等，`Columns:3`）→ 汇总行「当前纸张规格」+ 粗体 `paperSpec()` → 联动规则说明块（Compact 隐藏）；普通打印机时联数/规格整组替换为「A4 · 普通打印机固定纸张规格」说明 + 不可配置提示 C15 info；Footer：左「有未保存的更改」（仅脏时可见）+ 中「保存设置」primary + 右「恢复默认」ghost（保存按钮仅脏时出现）'),
            ('右列 4 当前登录用户', 'C05 `Icon:"user", Title:"当前登录用户", Subtitle:"企业微信扫码认证 · 本次会话", HeaderTools=C20{Icon:"logout", Kind:"logout", Size:44}→O6`；Body：C17（头像 56×56 圆角 12）+ 姓名 + C09{Status:"authed"}《已认证》+ 部门行（C02 `dept` + 部门）+ 元信息「企微号 · 企业微信扫码认证 · 登录时间 HH:MM:SS」；未登录态为灰色 C17（`user` 图标）+「未登录」C09{`idle`}（正常流程被 B01 挡住不出现）'),
            ('右列 5 打印任务数据获取接口', 'C05 `Icon:"link", Title:"打印任务数据获取接口", Subtitle:"打印任务页加载前校验任务地址，未设置或无效时显示提示"`；Body 顶部：C15 地址校验结果（unset→warn「任务地址未配置」/ invalid→error「地址无效或无法连接」/ valid 不占位）；C29 表单 `Columns:2, ColumnGap:14, RowGap:14, ShowErrorSummary:true`：任务地址（`Wide:true, Required:true`）→ 请求方式（C26 GET/POST）→ 鉴权方式（C26 none/token/key）→ 凭据（C25 password）→ 轮询间隔（C25 number, 5–600, 默认 30）→ 请求超时（C25 number, 1–60, 默认 5）→ 自动同步（C27）；Actions：测试连接 ghost+link、清空地址 dangerGhost、nil、保存设置 primary+save'),
        ],
        typical_code='''// 联动与校验契约（控制器职责，规格 §6.6）
// 纸张：type 切普通打印机 → 联数/规格隐藏、paperSpec()="A4"；切回针式 → 恢复记忆值
//      任一选项变化 → applyPaperChange：重绘纸张卡 + 顶栏 PrinterText + 设备摘要
//                     + 当前任务卡 + toast success + 写操作日志 printer
//      保存按钮仅 paperConfig != paperSaved（脏态）时出现
// 表单：保存/测试连接先 checkAddress()；数字字段范围由 CyInput.Validate() 拦截（5–600、1–60）
// 清空地址：清空字段并立即进入 unset 告警态（A18）''',
        scenes=[
            ('V3 系统设置（三列 6 卡）', '左 2 / 中 1 / 右 2；页面不整页滚动，卡片内滚动或内容自然排布'),
            ('纸张配置即时生效', '「触摸选择即时生效」：每次 C24 切换由控制器立即 applyPaperChange 并 Toast；「保存设置」只在有未保存更改时出现'),
            ('切页重算', '`switchView("settings")`：地址校验提示、默认打印机、运行与接收配置、纸张配置、表单回填、用户卡全部重渲染'),
        ],
        params_md='''> B 层无规格 §5 参数表；下表为按 §6.6 蓝图整理的**建议构造参数**（`B05SettingsOptions`，【待确认】）。

| 参数 | 类型 | 默认值 | 说明（建议） |
|---|---|---|---|
| `DefaultPrinterCard` | `*CyCard` | 必填 | 左列 1：默认打印机设备 |
| `RuntimeCard` | `*CyCard` | 必填 | 左列 2：运行与接收配置 |
| `PaperCard` | `*CyCard` | 必填 | 中列 3：打印机与纸张配置 |
| `UserCard` | `*CyCard` | 必填 | 右列 4：当前登录用户 |
| `FormCard` | `*CyCard` | 必填 | 右列 5：打印任务数据获取接口 |
| `Compact` | `bool` | `false` | ≤1400：列宽比 `.75 : 1.12 : 1.05`；否则 `.8 : 1.05 : 1.05` |''',
        events=[
            ('—', '—', '视图本身不抛事件：所有交互（C24 切换、Footer 保存/恢复默认、C20 退出、C29 表单提交、测试连接/清空地址）由卡片内组件回调直连控制器。'),
        ],
        slots=[
            ('`DefaultPrinterCard` / `RuntimeCard` / `PaperCard` / `UserCard` / `FormCard`', '`*CyCard`', '5 张卡片的组合位（构造注入）；视图只负责三列网格。'),
        ],
        methods_extra=[],
        custom=[
            ('列宽比例', '内置（§6.6）', '`.8fr : 1.05fr : 1.05fr`；≤1400：`.75fr : 1.12fr : 1.05fr`'),
            ('右列卡片分配', '内置（§6.6）', '用户卡 `flex:none`（按内容高）/ 表单卡 `flex:1`'),
            ('卡片间距', '`Gap`', '12（Compact 9）'),
        ],
        notes=[
            '三列宽度比例与 5 卡归属固定（A15）：左 2（默认打印机设备、运行与接收配置）/ 中 1（打印机与纸张配置）/ 右 2（当前登录用户、打印任务数据获取接口）。',
            'B05 不实现任何联动与校验：纸张联动（A16）、地址校验（A17）、清空地址（A18）均由控制器在子组件回调内完成；B05 仅装配。',
            '「保存设置」按钮只在纸张配置脏（`paperConfig != paperSaved`）时出现在纸张卡 Footer，且与左「有未保存的更改」、右「恢复默认」构成三元素布局；不要把保存按钮放到页面级工具栏。',
            '「运行与接收配置」卡的配置块必须与 B02 自检弹层右栏同构复用，禁止复制两套实现。',
            '任务地址错误时，字段下方红色错误行与卡顶 C15 error 告警同时出现（A17）；B05 不合并、不隐藏任一提示。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；已冻结 C 组件：C04、C05（及卡片内 C02、C06、C09、C12、C15、C17、C19、C20、C23、C24、C25、C26、C27、C29）',
        deny='业务包；配置读写、纸张联动、地址校验、脏态判断（全部由控制器处理）；C03（外壳由根装配持有）',
        boundary=[
            '不保存配置、不校验地址、不计算 `paperSpec()`：仅呈现控制器传入/写入的卡片与子组件状态。',
            '不维护登录态与退出流程：用户卡退出按钮由控制器绑定到 O6 确认流程。',
        ],
        api_hand='''// 【待确认】B 层接口为按 §6.6 装配蓝图的建议签名，未在附录 A 冻结
type B05SettingsOptions struct {
	DefaultPrinterCard *CyCard // 左列 1
	RuntimeCard        *CyCard // 左列 2
	PaperCard          *CyCard // 中列 3
	UserCard           *CyCard // 右列 4
	FormCard           *CyCard // 右列 5
	Compact            bool    // ≤1400 列宽比
}

type B05SettingsView struct{ widget.BaseWidget } // 内部：C04 三列网格（Rows:[1fr]）
func NewB05SettingsView(o B05SettingsOptions) *B05SettingsView''',
        api_note='B 层接口未冻结；内部使用 C04 `CyRatioGridLayout`（三列、`Rows:[1]`、`Gap:12`）。右列两卡以纵向容器（间距 12）堆叠，`UserCard` 按内容高、`FormCard` 占余量，由布局权重体现。',
        state=[
            '无业务状态：仅 5 个卡片引用与三列网格参数；一切联动、校验、脏态、登录态由控制器驱动。',
            '网格：根 C04 `Columns:[0.8, 1.05, 1.05]`（Compact `[0.75, 1.12, 1.05]`）、`Rows:[1fr]`、`Gap:12`；左列纵向两卡等分（各 `flex:1`）；中列单卡满高；右列纵向两卡（`UserCard` 按内容高、`FormCard` 占据余量）。',
            '高度策略：`Rows:[1fr]` 占满主区高度（页面不整页滚动）；卡片内容超出自身区域时由卡片内 `BodyScroll` 滚动（如运行与接收配置、表单卡）。',
            '本视图不监听事件；表格/表单/按钮回调由控制器在构造卡片时挂接。',
        ],
        style=[
            '页面样式完全来自 C03 主区与 5 张 C05 卡片；B05 只决定列宽比、右列两卡高度分配（按内容高 + 占余量）与卡片间距 12（Compact 9）。',
            'Compact 断点下 `.75 : 1.12 : 1.05` 列宽比与各卡内收紧规则由控制器传入 `Compact` 与子组件自身规格实现。',
        ],
        a11y=[
            '页面阅读顺序：左列（默认打印机设备 → 运行与接收配置）→ 中列（打印机与纸张配置）→ 右列（当前登录用户 → 打印任务数据获取接口），与视觉栅格一致。',
            '所有可交互元素（C24 选项、Footer 按钮、退出图标按钮、表单字段与动作栏）均沿用各 C 组件的触摸热区（≥44px）；表单字段默认高 46；`C20` 退出按钮 44×44。',
            '脏态不能只靠「保存设置」按钮出现来表达：Footer 同时显示左「有未保存的更改」文字标记；纸张规格变化同时反映在卡头 C09 标签与顶栏 PrinterText 文本中。',
        ],
        tests=[
            ('布局', 'Given 5 张卡片、1920×1080 When 视图布局', '三列宽比 `.8 : 1.05 : 1.05`、Gap 12；左列两卡均分高度；中列单卡；右列用户卡按内容高、表单卡占余量；页面无整页滚动（A15）'),
            ('布局', 'Given 1366×768 When 视图布局', '列宽比 `.75 : 1.12 : 1.05`；左右列卡片内容不被裁剪；中列纸张卡 Footer 三元素仍在卡内可见'),
            ('边界', 'Given 任一卡片为 nil When 构造', '不 panic：对应列留空，其余卡片照常排布并记录调试日志'),
            ('交互', 'Given 纸张卡处于未脏状态 When 布局', 'Footer 仅有「恢复默认」；「保存设置」与「有未保存的更改」不显示；脏态时三者出现（由子组件状态决定，B05 不参与）'),
            ('交互', 'Given 用户卡 C20 退出按钮 When 点击', '进入 O6 确认流程（子组件回调直连控制器，B05 不转发）'),
            ('状态', 'Given 控制器重建 5 卡并重设 `shell.SetContent` 或直接更新子组件 When 脏态/地址状态变化', '页面结构不变；表单卡 C15 与字段错误行、纸张卡头 C09 标签随子组件刷新（A17）'),
        ],
        accept=[
            'A15 结构：三列 6 卡（左 2 / 中 1 / 右 2）；纸张卡 Footer 三元素仅在脏态出现保存按钮。',
            'A16 状态：切普通打印机 → 联数与规格整组隐藏并显示 A4 说明；切回针式恢复；规格标签与顶栏 PrinterText 即时更新（由子组件与控制器实现，B05 布局不遮挡）。',
            'A17/A18 交互：地址非法 → 字段下方红字 + 卡顶 C15 error + 顶栏「地址无效」；保存合法 → 告警条收起、顶栏「已连接」；清空地址 → unset 告警态。',
            '两档分辨率下页面不整页滚动；列宽比与 §6.9 度量一致；接口为建议签名（§10 待确认）。',
        ],
        tbd=[
            ('B05 对外接口（`B05SettingsOptions` 字段名）未冻结', '按 §6.6 给出建议签名；评审后回填规格附录 A'),
            ('纸张卡「联数类型」列数：§6.6 一处写 `Columns=6`、另一处写「联数 6 项，3 列×2 行」（§5 C24 使用说明为 `Columns:3`）', '组件 C24 支持 1–4 列：6 列无法由 `Columns` 表达（上限 4）。实现按 §5 C24 + §6.6 断点描述取 `Columns:3, MinHeight:44`（3 列×2 行）；若确需 6 列并排，须先扩展 C24 `Columns` 上限并更新规格'),
            ('「运行与接收配置」块与 B02 右栏「同构复用 `CfgBlock`」的共享单元归属', '建议抽为包内共享构造（如 `newCfgBlock(ctrl)`），由 B02 与 B05 的控制器装配处共同调用；文件归属待包路径确定后定'),
            ('默认打印机设备卡 C12 `Columns:2` 与「6 格」的排布（2 列 × 3 行）', '按 C12 `Columns:2` 自动换行 3 行实现；与 DEMO `def-grid` 视觉走查确认'),
        ],
        demo='`index.html` V3 设置段；`app.js` `renderSettings` / `renderPaperConfig` / `setPrinterType` / `renderSettingsForm` / `btnClear` / `btnTest`；`styles.css` `.kgrid-settings` / `.opt-grid` / `.form-grid` 等',
        complexity='高（三列 5 卡装配 + 右列高度分配 + 与 B02 共享配置块的组织）',
        file_note='`SettingsView`（B05）、`B05SettingsOptions`、三列网格装配（C04）、右列两卡纵向容器',
    ),

    dict(
        id='B06', name='LogsView', layer='business', file='b06_logs_view.go', zh='系统日志页',
        ep='Tabs + Table 查询页', priority='P1', interactive=True,
        pos='V4 系统日志页（`ActiveView=="logs"`）：单卡满屏（C04 `1fr` 单列）承载 1 张日志卡（C05），卡片头右侧为 C22 分段标签「接收日志 / 打印日志 / 操作日志」；`receive/print` 两个 Tab 的主体为查询区（时间维度、起止日期、快捷范围、搜索行）+ 结果表（C16）；`operation` Tab 的主体为操作日志工具栏（范围、起止日期、类型、计数）+ 结果表。',
        base='''logsView := ui.NewB06LogsView(ui.B06LogsOptions{LogsCard: logsCard})
shell.SetContent(logsView) // ActiveView == "logs"；shell.PageScroll = false

// logsCard 由控制器按当前 Tab 装配（规格 §6.7）：
// receive / print → C29 查询区（维度 C28 + 起止 C28 ×2 + 范围 C21 + 搜索 C25 + 按钮 C19）+ 结果 C16 / C14
// operation       → 操作日志工具栏（范围 C21 + 起止 C28 ×2 + 类型 C21 outline）+ 结果 C16 / C14''',
        base_note='日志卡 `HeaderTools` 为 C22（3 项：`receive` 接收日志 / `print` 打印日志 / `operation` 操作日志，`Value:store.logTab`）；切换 Tab 时控制器关闭时间字段弹层（O9）、重置 `query.range="all"`、`query.src/range` 与查询结果为全量，并重渲染卡片主体（规格 §6.7）。B06 仅做单卡满屏布局，不实现 Tab 切换逻辑。',
        typical=[
            ('卡片头与 Tab（C22）', 'C05 `Icon:"log", Title:"系统日志", Subtitle:"接收 / 打印 / 操作全量记录 · 支持时间、模糊与扫码查询", HeaderTools=C22`；C22 `MinHeight:40, Items: receive 接收日志 / print 打印日志 / operation 操作日志, Value:store.logTab` → `setLogTab`（3 个 Tab 均在卡头工具区、不换行）'),
            ('receive / print：查询区', '首行：标签「{接收日志|打印日志} · 时间维度筛选」+「时间字段」C28 触发器（文案=`QUERY_DIMS` 维度名）→ 打开 O9（C33）；「起始日期」「结束日期」C28 ×2（`Clearable:true`）→ 打开 O10；快捷范围 C21（`today` 今天 / `3d` 近 3 天 / `7d` 近 7 天 / `all` 全部时间）→ `applyRange`（today=0 天、3d=今日−2、7d=今日−6）；搜索行：C25（`Kind:"text", PrefixIcon:"search"`）+ C19「查询」primary+search + C19「模拟扫码」ghost+barcode + C19「重置条件」ghost'),
            ('receive / print：结果区', 'C16 `Dense:true`，行可点 → O7 详情；命中数量提示；无结果 C14 `Icon:"search", Title:"未找到匹配记录"`'),
            ('operation：工具栏', '标题「操作日志 · 时间范围与类型筛选」+ 范围 C21（今天/近 3 天/近 7 天/全部时间）→ `applyOpRange`（写 `opFrom/opTo`）+ 起止 C28 ×2（`Clearable:true`）+ 类型 C21（`all` 全部 / `auto` 自动 / `priority` 优先 / `block` 拦截 / `reprint` 重打 / `printer` 打印机设置 / `auth` 登录退出；`Variant:"outline"`, `Wrap:true`，按 4+4 两行布局）+ 计数「共 N 条记录 · {范围名}」'),
            ('operation：结果与空态', 'C16：操作时间（mono）/ 操作类型（C09 或 op-badge，按 `OP_TYPES.cls`）/ 操作内容（两行：主行描述 + 副行来源）/ 操作人 / 记录编号（mono）；空 C14 `Icon:"log", Title:"暂无操作记录", Description:"执行相关操作后会自动记录在此处。"`'),
            ('查询逻辑（控制器）', '`computeQuery(fromScan)`：扫码仅做四码精确匹配（四码字段清单以规格 §7.4 与 DEMO `computeQuery` 原文为准）；普通查询 = 四码精确 或 客户名称 / 收件人 / 联系方式模糊 + 时间字段区间；「模拟扫码」填入示例码并执行查询（A21）'),
        ],
        scenes=[
            ('V4 系统日志（单卡满屏）', '三 Tab 切换；`receive/print` 为查询表单 + 结果；`operation` 为工具栏 + 结果表'),
            ('切 Tab 重置', '进入 `logs` 与切换 Tab 时：`query.range="all"`、结果重置为全量、关闭 O9；`operation` Tab 不渲染查询表单'),
            ('维度与日期弹层', '点「时间字段」→ O9（C33）选择后触发器文案更新但不触发查询（A20）；点起/止日期 → O10（C34）选中即写字段'),
        ],
        params_md='''> B 层无规格 §5 参数表；下表为按 §6.7 蓝图整理的**建议构造参数**（`B06LogsOptions`，【待确认】）。

| 参数 | 类型 | 默认值 | 说明（建议） |
|---|---|---|---|
| `LogsCard` | `*CyCard` | 必填 | 系统日志卡（含 HeaderTools C22 与随 Tab 变化的 Body），由控制器装配并持有引用 |''',
        events=[
            ('—', '—', '视图本身不抛事件：Tab 切换（C22）、查询/扫码/重置按钮、维度与日期触发器、分页/行点击等均由卡片内 C 组件回调直连控制器。'),
        ],
        slots=[
            ('`LogsCard`', '`*CyCard`', '日志卡片组合位（构造注入）；单卡占满主区。'),
        ],
        methods_extra=[],
        custom=[
            ('列数', '内置（§6.7）', '`Columns:[1fr], Rows:[1fr]` 单列单卡满屏'),
            ('卡片间距', '不适用', '仅一张卡片，无网格间距'),
        ],
        notes=[
            '三个 Tab 必须位于卡片头工具区、同排且不换行（A19/A32 走查）；查询/操作日志的控件必须在卡片主体内一屏可达。',
            'Tab 切换后的状态重置由控制器完成：`tabs.SetValue`、关闭 O9、`query.range="all"`、结果重算并重渲染卡片 Body；B06 不缓存查询状态。',
            '`operation` Tab 渲染工具栏而非查询表单；`receive/print` 使用两套相同的查询区结构，仅文案与 `QUERY_DIMS` 不同。',
            '操作日志类型 C21 使用 `Variant:"outline"` 并在父容器按 4+4 两行布局（规格 §5 C21 使用说明），组件自身不自动换行。',
            '「模拟扫码」按钮由控制器填入示例码并执行精确查询；本视图不访问扫码硬件。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；已冻结 C 组件：C04、C05（及卡内 C09、C14、C15、C16、C19、C21、C22、C25、C28、C30/C33/C34 的打开由控制器）',
        deny='业务包；查询计算、日志数据、弹层打开（O9/O10/O7 由控制器）；C03（外壳由根装配持有）',
        boundary=[
            '不执行查询/过滤/分页计算，不保存 `query` 状态：全部由控制器完成。',
            '不装配查询区与结果表：`LogsCard` 的 Body 由控制器按当前 Tab 构造后放入卡片。',
        ],
        api_hand='''// 【待确认】B 层接口为按 §6.7 装配蓝图的建议签名，未在附录 A 冻结
type B06LogsOptions struct {
	LogsCard *CyCard // 系统日志卡（HeaderTools=C22，Body 随 Tab 变化）
}

type B06LogsView struct{ widget.BaseWidget } // 内部：C04 单列（Columns:[1], Rows:[1]）
func NewB06LogsView(o B06LogsOptions) *B06LogsView''',
        api_note='B 层接口未冻结；内部使用 C04 `CyRatioGridLayout`（`Columns:[1]`, `Rows:[1]`, `Gap:12`）。',
        state=[
            '无业务状态：仅持有日志卡引用并占满主区；Tab 值、查询条件、结果集均由控制器与子组件持有。',
            '网格：根 C04 `Columns:[1], Rows:[1], Gap:12`；唯一子项 `LogsCard` 填满主区（页面不整页滚动）；卡片 Body 内部滚动由 C05 `BodyScroll` / C16 表格滚动承担。',
            'B06 不监听任何事件；当控制器切换 Tab 并重渲染 Body 时，通过重建 `LogsCard`（或更新其 Body）后调用视图 `Refresh()` 生效。',
        ],
        style=[
            '页面样式完全来自 C03 主区与单张 C05 卡片；无 B 层私有样式。',
            'Pod 单列满屏：卡片圆角/边框取 C05；Tab、chip、表格、按钮取各自组件规格；Compact 下由各子组件按其紧凑规则渲染。',
        ],
        a11y=[
            '阅读顺序：卡片标题/副标题 → 卡头 Tab → 查询区（或操作日志工具栏）→ 结果表/空态；Tab 位于卡头右侧但语义上先于查询区。',
            'Tab 为 C22（胶囊选中态 + 文字反色）；查询区控件高沿用 C28（md/sm/xs）与 C25（44）、C19（按钮）；操作日志类型两行布局不重叠。',
            '空态与无结果均由 C14 文案 + 图标表达；表格状态列颜色 + 文字双编码。',
        ],
        tests=[
            ('布局', 'Given `LogsCard` 构造完成、1920×1080 When 视图布局', '单卡占满主区（列 1、行 1）；卡头右侧 3 个 Tab 同排显示；无整页滚动（A19）'),
            ('布局', 'Given 1366×768 When 切换至 `operation` Tab', '卡头 Tab 仍不换行；操作日志工具栏的 8 个类型按钮排为两行 4+4，不被截断；查询区不出现'),
            ('边界', 'Given `LogsCard` 为 nil When 构造', '视图为空容器不 panic；记录调试日志'),
            ('交互', 'Given `receive` Tab When 控制器调用 `setLogTab("operation")` 并替换卡片 Body', '`tabs.SetValue("operation")` 更新激活态；卡片主体变为操作日志工具栏 + 结果表；`query.range` 重置（由控制器断言）'),
            ('交互', 'Given 结果为空 When 渲染', 'receive/print 显示 C14「未找到匹配记录」；operation 显示 C14「暂无操作记录 / 执行相关操作后会自动记录在此处。」'),
            ('状态', 'Given 视图持有多张旧卡片引用 When 控制器切换 Tab 后重建卡片并再次 `shell.SetContent` 或替换 Body', '旧卡片不再显示；视图中只存在当前 Tab 的卡片实例'),
        ],
        accept=[
            'A19 结构：单卡；头部右侧 3 个 Tab；receive/print 为查询区 + 结果区，operation 为工具栏 + 结果表。',
            'A20 交互：点「时间字段」弹 O9，选择后触发器文案更新但不触发查询；点起/止日期弹 O10，选中即写入（由控制器与 C28/C33/C34 完成，B06 布局不阻挡）。',
            'A21 交互与 A22 状态：模拟扫码精确查询、普通关键字模糊、范围 chip 写日期；切 Tab 重置范围；操作日志类型/范围筛选与计数正确；空态文案一致。',
            '两档分辨率下卡片头 Tab 与主要查询控件一屏可达；接口为建议签名（§10 待确认）。',
        ],
        tbd=[
            ('B06 对外接口（`B06LogsOptions` 仅持 `*CyCard`）未冻结', '按 §6.7 给出建议签名；若评审希望视图内建 Tab 与查询区，需拆分设计后回填'),
            ('切换 Tab 时 `LogsCard` 的更新方式：`C05.SetBody` 未在附录 A 冻结（§5 C05 列有 `SetBody` 但未列入附录 A）', '实现前在 C05 附录 A 冻结 `SetBody`；当前按「控制器重建日志卡并替换视图内容」或 `SetBody` 两种路径之一落地，需评审确定'),
            ('`operation` 工具栏中 C21 类型「8 项」与选项命名（`all/auto/priority/block/reprint/printer/auth`）仅部分取自 §6.7 与 §5 C21 使用说明', '实现按 §5 C21 使用说明与 DEMO 选项常量核对；如名称不同以 DEMO 为准并回改规格'),
        ],
        demo='`index.html` V4 日志段；`app.js` `renderLogs` / `setLogTab` / `computeQuery` / `renderOpLogs` / `applyRange` / `applyOpRange`；`styles.css` `.kgrid-logs` / `.q-form` / `.q-result` / `.op-*`',
        complexity='中（单卡满屏 + 与控制器装配的日志卡协作）',
        file_note='`LogsView`（B06）、`B06LogsOptions`、单列网格装配（C04）',
    ),

    dict(
        id='B07', name='DetailDialog', layer='business', file='b07_detail_dialog.go', zh='单条数据详情弹层',
        ep='Descriptions in Dialog', priority='P0', interactive=True,
        pos='O7 单条数据完整详情：以 C31 `CyDialog` 变体承载（`Width:900, MaxHeightRatio:0.9, ShowClose:true, BodyScroll:true`），标题随来源三选一、副标题为「发货单号 · 客户名称 · 创盈编码 xxxx」，主体 4 个分区（发货单信息 14 字段 / 收件信息 5 字段 / 打印执行信息 10 字段 / 产品明细 8 列表格），底部为按来源变化的动作组 +「关闭」；所有动作先关详情再进入对应流程。',
        base='''detail := ui.NewB07DetailDialog(ui.B07DetailOptions{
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
})''',
        base_note='标题映射：`queue` →「打印任务 · 完整详细信息」；`history` →「已完成 / 已拦截 · 完整详细信息」；`shipments` →「已接收发货任务 · 完整详细信息」。底栏动作：`queue` → C19「设为优先」（首行 `Disabled:true`）+「拦截该任务」（`block` 红）；`history` → C19「重新打印」（`reprint`）；`shipments` → 仅「关闭」；所有来源均附 C19「关闭」ghost。动作按钮先关闭详情再进入对应流程（优先直接执行；拦截 → O2；重打 → O3）。',
        typical=[
            ('标题与副标题', '标题随 `Src` 三选一（见上）；副标题「发货单号 · 客户名称 · 创盈编码 xxxx」；`Width:900, MaxHeightRatio:0.9, BodyScroll:true, ShowClose:true`'),
            ('分区 ① 发货单信息', 'C12 2 列 14 字段：发货单号 / 创盈编码 / 客户订单号 / 客户名称 / 客服代表 / 订单类型 / 快递方式 / 快递面单 / 优先级 / 执行状态 / 发货日期 / 接收时间 / 回签标识 / 备注'),
            ('分区 ② 收件信息', 'C12 5 字段：收件人 / 联系方式 / 省份 / 城市 / 完整地址'),
            ('分区 ③ 打印执行信息', 'C12 10 字段：打印任务 ID / 当前状态 / 打印份数 / 纸张规格 / 打印时间 / 打印机 / 拦截原因 / 操作人 / 报告要求 / 其他要求'),
            ('分区 ④ 产品明细', 'C16 `Dense:true`，8 列：序号 / 产品编码 / 产品名称 / 客户料号 / 库位 / 数量 / 单位 / 备注'),
            ('底栏动作', '`queue`：「设为优先」（`Disabled:true` 表示首行已优先）+「拦截该任务」（`Kind:"block"`）+「关闭」ghost；`history`：「重新打印」（`Kind:"reprint"`）+「关闭」ghost；`shipments`：仅「关闭」ghost；动作先 `host.Remove` 关闭详情，再进入优先/拦截（O2）/重打（O3）流程；记录不存在时 toast warn「记录已变更」'),
        ],
        scenes=[
            ('打开（三种来源）', '`ID:"detail:<src>:<id>"` / z230 / 点遮罩可关（同 `detailMask`）；每次打开按来源重建标题、副标题、4 分区与底栏动作'),
            ('动作后关闭', '「设为优先」直接执行并关闭；「拦截该任务」关闭详情后打开 O2；「重新打印」关闭详情后打开 O3；记录不存在 → toast warn「记录已变更」'),
            ('滚动', '主体 `BodyScroll:true`：4 分区超出可用高时主体滚动，头部与底栏固定'),
        ],
        params_md='''> B 层无规格 §5 参数表；下表为按 §6.8 O7 蓝图整理的**建议构造参数**（`B07DetailOptions`，【待确认】）。

| 参数 | 类型 | 默认值 | 说明（建议） |
|---|---|---|---|
| `Src` | `string` | `"shipments"` | 数据来源：`shipments` / `queue` / `history`；仅用于决定默认标题与底栏动作组合（控制器亦可直接传 `Title`/`Footer` 覆盖） |
| `Title` | `string` | 按 `Src` 映射 | 弹层标题（三选一文案） |
| `Subtitle` | `string` | `""` | 副标题「发货单号 · 客户名称 · 创盈编码 xxxx」 |
| `Body` | `fyne.CanvasObject` | 必填 | 4 个分区内容（发货单信息 / 收件信息 / 打印执行信息 / 产品明细），由控制器用 C12 + C16 装配 |
| `Footer` | `fyne.CanvasObject` | `nil` | 底栏动作组（C19 按钮 +「关闭」） |
| `OnClose` | `func()` | `nil` | 关闭回调（X /「关闭」/ 遮罩） |''',
        events=[
            ('`OnClose`', '`func()`', '点击 X、「关闭」或遮罩（经宿主 `OnDismiss`）时调用；控制器负责 `host.Remove("detail:...")`。'),
            ('动作按钮回调', '`func()`（由控制器在构造 `Footer` 时绑定）', '「设为优先 / 拦截该任务 / 重新打印」点击：先关闭详情，再进入对应流程（优先直接执行；拦截打开 O2；重打打开 O3）。'),
        ],
        slots=[
            ('`Body`', '`fyne.CanvasObject`', '4 分区内容组合位（C12 键值网格 ×3 + C16 产品明细表）；由控制器装配。'),
            ('`Footer`', '`fyne.CanvasObject`', '底栏动作组（标题 + 按钮）组合位；由控制器按来源装配。'),
        ],
        methods_extra=[],
        custom=[
            ('标题', '`Title`（建议）', '按 `Src` 三选一；文案逐字见 §6.8 O7'),
            ('宽度 / 最大高', '内置（§6.8）', '`Width:900`、`MaxHeightRatio:0.9`、`ShowClose:true`、`BodyScroll:true`'),
            ('副标题', '`Subtitle`（建议）', '「发货单号 · 客户名称 · 创盈编码 xxxx」'),
        ],
        notes=[
            '4 个分区的字段数量与顺序固定（A30）：发货单信息 14 字段、收件信息 5 字段、打印执行信息 10 字段、产品明细 8 列表格；不得增删字段或改列顺序。',
            '标题随来源三选一，副标题格式固定；`queue` 底栏「设为优先」在首行任务时 `Disabled:true`。',
            '所有动作按钮必须先关闭详情再进入对应流程（优先直接执行；拦截 → O2；重打 → O3），与 DEMO 一致；不得在详情未关闭时叠加新弹层。',
            '记录不存在（数据变更/已被处理）时不显示详情，控制器弹 toast warn「记录已变更」。',
            '主体分区纵向排列并整体滚动；分区内键值网格列宽与换行取 C12 规格，产品明细取 C16 `Dense` 规格。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；已冻结 C 组件：C31（弹层外壳）、C12、C16、C19、C30（宿主）',
        deny='业务包；记录查找与数据组装（由控制器提供 `Title/Subtitle/Body/Footer`）；O2/O3 的打开逻辑（由动作回调交给控制器）',
        boundary=[
            '不查询记录、不判断记录是否存在：数据由控制器组装后传入。',
            '不实现优先/拦截/重打业务：动作按钮回调由控制器绑定；底栏按钮不自行跳转。',
        ],
        api_hand='''// 【待确认】B 层接口为按 §6.8 O7 装配蓝图的建议签名，未在附录 A 冻结
type B07DetailOptions struct {
	Src      string            // "shipments" | "queue" | "history"
	Title    string            // 空则按 Src 取默认标题
	Subtitle string
	Body     fyne.CanvasObject // 4 分区内容
	Footer   fyne.CanvasObject // 动作组 + 「关闭」
	OnClose  func()
}

type B07DetailDialog struct{ widget.BaseWidget } // 内部：C31（Width:900, MaxHeightRatio:0.9, BodyScroll:true）
func NewB07DetailDialog(o B07DetailOptions) *B07DetailDialog''',
        api_note='B 层接口未冻结；内部复用 C31 `CyDialog` 的 `Width/MaxHeightRatio/BodyScroll/Footer` 能力，不新增 C 层能力。',
        state=[
            '无业务状态：仅把 `Title/Subtitle/Body/Footer` 映射到内部 C31；记录数据由控制器决定，每次打开重建实例或替换组合位。',
            '内部 C31 参数映射：`Title`、`Subtitle`、`Width:900`、`Height:0`、`MaxHeightRatio:0.9`、`ShowClose:true`、`CloseEnabled:true`、`BodyScroll:true`、`Body:Body`、`Footer:Footer`、`FooterAlign:"end"`、`OnClose:OnClose`。',
            '`Src` 仅用于：① `Title` 为空时取默认标题（三选一）；② 校验 `Footer` 的动作组合是否符合该来源（调试期断言，不修改按钮）。',
            '点击路径：X → `OnClose`；「关闭」→ `OnClose`；遮罩 → 宿主层 `OnDismiss` → 控制器关闭（弹层自身不卸载）；动作按钮（在 `Footer` 内）由控制器绑定「先 `host.Remove` 再执行」的闭包。',
        ],
        style=[
            '外壳完全由 C31 绘制（白底圆角 16、头部浅蓝渐变、标题 19px 粗、副标题 12.5px `text3`、X 44×44）；B07 不新增样式。',
            '主体内边距 0（`BodyPadding:{0,0,0,0}`），分区内容由 C12（2 列键值网格）与 C16（`Dense` 表格）自绘；分区之间以间距/小标题区分（控制器在 `Body` 中装配）。',
            '底栏右对齐（`FooterAlign:"end"`），按钮为 C19（「设为优先」`top`、「拦截该任务」`block`、「重新打印」`reprint`、「关闭」`ghost`）。',
        ],
        a11y=[
            '读屏顺序：标题 → 副标题 → 4 分区（发货单信息 → 收件信息 → 打印执行信息 → 产品明细）→ 底栏按钮；每分区应有可读的分区标题（由控制器在 `Body` 中提供）。',
            '主体可滚动，底栏动作固定可见；按钮沿用 C19 触摸热区（≥44；`md/lg` 按控制器选用）。',
            '金额/数量/状态等关键信息以文字 + 标签颜色双编码；状态标签取 C09。',
        ],
        tests=[
            ('功能', 'Given `Src:"queue"`、`Title` 为空 When 构造并挂载', '默认标题「打印任务 · 完整详细信息」；宽 900、最大高比例 0.9、X 可见；主体可滚动'),
            ('功能', 'Given `Src:"history"` / `"shipments"` When 构造', '默认标题分别为「已完成 / 已拦截 · 完整详细信息」/「已接收发货任务 · 完整详细信息」'),
            ('交互', 'Given 详情已打开 When 点击 X 或「关闭」', '`OnClose` 调用一次；由控制器移除 `detail:...` 层；组件不自行关闭'),
            ('交互', 'Given `Footer` 含「重新打印」When 点击', '控制器闭包先 `host.Remove("detail:history:<id>")` 再打开 O3（重打确认）；不出现详情与 O3 同时叠加'),
            ('布局', 'Given 主体 4 分区总高 1800、屏幕高 1080 When 布局', '弹层高 ≤0.9×1080；主体滚动；标题、副标题与底栏固定可见'),
            ('布局', 'Given 窗口 1366×768 When 布局', '宽 900 且 ≤94% 屏宽（宿主钳制）；产品明细 8 列在 C16 内部横向/紧凑规则下完整可读'),
            ('状态', 'Given 记录不存在 When 控制器尝试打开详情', '不构造/显示详情；改为 toast warn「记录已变更」（控制器行为）'),
        ],
        accept=[
            'A30 结构：标题三选一；副标题「单号 · 客户 · 创盈编码」；4 分区（14 / 5 / 10 字段 + 8 列表格）；底栏按钮按来源（队列=设为优先（首行禁用）+ 拦截该任务、历史=重新打印、发货=仅关闭）；动作先关详情再执行。',
            '宽 900（紧凑钳制 ≤94vw）、`MaxHeightRatio 0.9`、主体滚动且头尾固定。',
            '底栏图标/语义色按钮（C19）文案与动作逐字一致；X /「关闭」/ 遮罩三条关闭路径均可用。',
            '不查询数据、不执行动作；接口为建议签名（§10 待确认）。',
        ],
        tbd=[
            ('B07 对外接口（`B07DetailOptions` 字段、`Src` 与默认标题/底栏动作的映射归属）未冻结', '按 §6.8 O7 给出建议签名；评审后回填规格附录 A'),
            ('4 分区在 `Body` 中的具体组件装配（分区标题用 C13 分组标题风格、键值用 C12、明细用 C16）由控制器完成，规格 §6.8 只给了字段清单', '实现时由控制器按 C12/C16 规格装配 `Body`；分区标题样式若需统一，抽为包内共享构造并记录'),
            ('`queue` 来源底栏是否也含「关闭」按钮（§6.8 O7 只列「设为优先」+「拦截该任务」，但 O7 矩阵又写 Footer=动作组 + C19「关闭」ghost）', '按矩阵统一：三种来源均附「关闭」ghost；动作顺序为 来源动作在前、「关闭」在后（右对齐）'),
        ],
        demo='`app.js` `openDetail` / `detailHTML` / `detailMask`；`styles.css` `.dlg-detail` / `.detail-*` 等',
        complexity='中（C31 变体配置 + 4 分区组合位注入 + 三来源标题/动作映射）',
        file_note='`DetailDialog`（B07）、`B07DetailOptions`、C31 配置映射（900 / 0.9 / BodyScroll）、来源到标题的默认映射',
    ),

    dict(
        id='B08', name='HelpDialog', layer='business', file='b08_help_dialog.go', zh='应用程序帮助弹层',
        ep='Tabs/Drawer 文档', priority='P0', interactive=True,
        pos='O8 应用程序完整说明文档：以 C31 `CyDialog` 变体承载（`Width:1120`、`Height:min(760, 0.88×屏高)`（≤1500 时 700、0.90×屏高）、`ShowHeader:true`），主体左右分栏——左目录（宽 210，≤1500 时 190；8 项：overview / login / tasks / device / settings / logs / toolbar / common，当前项高亮）+ 右正文（按页由 C14 空态 / C13 列表 / C15 提示组织）；底部为分页器：C19「上一页」ghost +「下一页」primary +「关闭」ghost + 页码「第 N / 8 页」，首末页翻页按钮禁用。',
        base='''help := ui.NewB08HelpDialog(ui.B08HelpOptions{
    Pages: helpPages, // 8 页：overview / login / tasks / device / settings / logs / toolbar / common
    Page:  0,
    OnPageChange: func(p int) { ctrl.setHelpPage(p) },
    OnClose:      func() { ctrl.closeHelp() },
})

host.Show(ui.OverlayLayer{
    ID: "help", Z: ui.ZHelp, Mask: true, MaskClosable: true,
    Content: help, OnDismiss: func() { ctrl.closeHelp() },
})''',
        base_note='左目录 8 项顺序固定：`overview`（概览）/ `login`（登录）/ `tasks`（打印任务）/ `device`（设备状态）/ `settings`（系统设置）/ `logs`（系统日志）/ `toolbar`（工具栏）/ `common`（其他）；点击目录项跳转到对应页，当前页目录项高亮。分页器「上一页」在第 1 页禁用、「下一页」在第 8 页禁用；「关闭」与 X / 遮罩关闭后不改变当前页记录（或按 DEMO 保持 `page`）。',
        typical=[
            ('弹层外形', 'C31 `Width:1120, Height:760`（≤1500: 700）、`MaxHeightRatio:0.88`（≤1500 用 0.90 且固定高 700/以 min 取最小值）、`ShowHeader:true, ShowClose:true, BodyScroll:false`（左右分栏由右正文区独立滚动）、`Footer` 为分页器'),
            ('左目录', '宽 210（≤1500: 190）；8 项固定顺序；当前项高亮（主色浅底 + 主色文字），其余 `text2`；目录项高 42（紧凑 42）；点击 → 跳转并高亮该页'),
            ('右正文', '按当前页由 `Pages[p].Content` 提供：`overview` 等页由 C14 空态 / C13 列表 / C15 提示等 C 组件组织；正文区独立滚动（`BodyScroll:false` 时由右栏 Scroll 承担）'),
            ('分页器（Footer）', 'C19「上一页」`ghost`（首页禁用）+ C19「下一页」`primary`（末页禁用）+ C19「关闭」`ghost` + 页码「第 N / 8 页」（等宽数字）；左右翻页、目录跳转均更新页码与按钮禁用态；首末页按钮禁用（A32）'),
            ('关闭', 'X /「关闭」/ 遮罩 → `OnClose` → 控制器 `host.Remove("help")`；关闭后不改变当前页记录或按 DEMO 保持 `page`'),
        ],
        scenes=[
            ('打开帮助（O8，z300）', '`ID:"help"` / `Z:ZHelp` / `MaskClosable:true`；始终位于所有弹层之上（300 最高）'),
            ('目录跳转与翻页', '目录点击 → 目标页；上一页/下一页 → 相邻页（越界禁用）；页码同步「第 N / 8 页」'),
            ('再次打开', '按 `Pages` 与上次 `Page`（或重置为第 1 页，按 DEMO `helpPage` 保持）渲染'),
        ],
        params_md='''> B 层无规格 §5 参数表；下表为按 §6.8 O8 蓝图整理的**建议构造参数**（`B08HelpOptions`，【待确认】）。

| 参数 | 类型 | 默认值 | 说明（建议） |
|---|---|---|---|
| `Pages` | `[]HelpPage` | 必填 8 项 | `{Key, Title string; Content fyne.CanvasObject}`；顺序固定：`overview / login / tasks / device / settings / logs / toolbar / common` |
| `Page` | `int` | `0` | 当前页索引（0–7），越界钳制 |
| `OnPageChange` | `func(page int)` | `nil` | 翻页 / 目录跳转后回调（供控制器记录或重渲染） |
| `OnClose` | `func()` | `nil` | 关闭回调（X /「关闭」/ 遮罩） |
| `Compact` | `bool` | `false` | ≤1500 紧凑态：目录宽 190、弹层高上限 700 或 0.90×屏高（取小） |''',
        events=[
            ('`OnPageChange`', '`func(page int)`', '点击目录项或「上一页 / 下一页」导致当前页变化时调用，参数为新页索引（0–7）。'),
            ('`OnClose`', '`func()`', '点击弹层 X 或底部「关闭」时调用；点遮罩经宿主 `OnDismiss` 转向控制器关闭逻辑。'),
        ],
        slots=[
            ('`Pages[p].Content`', '`fyne.CanvasObject`', '右正文内容（按页由控制器用 C14 / C13 / C15 等装配）；B08 负责右栏滚动与切换显示。'),
        ],
        methods_extra=[],
        custom=[
            ('页数与顺序', '`Pages`（建议）', '固定 8 页，目录顺序不可变；`Page` 越界钳制到 0–7'),
            ('尺寸', '内置（§6.8 / §6.9）', '`Width:1120`、`Height:760`（紧凑 700）、`MaxHeightRatio:0.88`（紧凑 0.90）；目录宽 210（紧凑 190）'),
            ('分页器', '内部', '上一页 ghost（首页禁用）、下一页 primary（末页禁用）、关闭 ghost、页码「第 N / 8 页」'),
        ],
        notes=[
            '左目录 + 右正文 + 底部分页器三部分必须同时存在（A31）：目录 8 项、页码「第 N / 8 页」、上一页/下一页/关闭三按钮。',
            '分页器按钮禁用态边界：第 1 页「上一页」禁用、第 8 页「下一页」禁用（A32），仍可点「关闭」与目录项。',
            '关闭后页记录：按 DEMO 保持 `page` 或由控制器决定是否重置；视图不擅自清零页码，`OnPageChange` 供控制器记录。',
            '固定高模式下头部（标题/副标题/渐变）与底部分页器固定，中间左右分栏伸缩；右正文区独立滚动，左目录不可滚（8 项固定）。',
            '帮助页内容（`Pages[].Content`）不由 B08 编写，由控制器按 `HELP_PAGES` 原文组织；B08 不复制文档正文。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；已冻结 C 组件：C31（弹层外壳）、C19（分页器按钮）、C14/C13/C15（正文内容，经 `Pages[].Content` 注入）',
        deny='业务包；帮助文档正文（由控制器提供 `Pages`）；C30（宿主由控制器调用）',
        boundary=[
            '不维护帮助文档内容与页码持久化：页码变化通过 `OnPageChange` 通知控制器，`Pages` 由控制器提供。',
            '不管理弹层挂载：`OverlayLayer{ID:"help", Z:ZHelp}` 由控制器 `Show/Remove`。',
        ],
        api_hand='''// 【待确认】B 层接口为按 §6.8 O8 装配蓝图的建议签名，未在附录 A 冻结
type HelpPage struct {
	Key     string            // overview|login|tasks|device|settings|logs|toolbar|common
	Title   string            // 目录显示名
	Content fyne.CanvasObject // 右正文内容
}

type B08HelpOptions struct {
	Pages        []HelpPage // 固定 8 项、顺序不变
	Page         int        // 当前页 0–7
	OnPageChange func(page int)
	OnClose      func()
	Compact      bool
}

type B08HelpDialog struct{ widget.BaseWidget } // 内部：C31（1120 / 760|700 / Body=目录+正文 / Footer=分页器）
func NewB08HelpDialog(o B08HelpOptions) *B08HelpDialog''',
        api_note='B 层接口未冻结；内部复用 C31 `CyDialog`（固定高、`BodyScroll:false`、`FooterAlign:"between"`）与 C19 按钮。',
        state=[
            '内部状态：当前页索引 `page`（0–7）；由构造参数 `Page` 初始化，目录点击或翻页按钮更新；`Pages` 为只读引用，缺页时该页正文显示为空并记调试日志。',
            '布局：C31 `Width:1120, Height:760`（Compact `Height:700` 且 `MaxHeightRatio:0.90` 取与 0.88 一致的宿主钳制策略）；头部固定；主体为横向两栏——左目录宽 210（Compact 190，项高 42、当前项高亮）+ 右正文 `Scroll` 独立滚动；底部 `Footer` 分页器固定。',
            '分页器：`Footer` 左侧/中部/右侧按「上一页 | 下一页 | 弹性 | 页码 | 关闭」排列（`FooterAlign:"between"` 或内部 HBox），按钮为 C19：上一页 `ghost`（`page==0` 时 `Disabled:true`）、下一页 `primary`（`page==len-1` 时 `Disabled:true`）、关闭 `ghost`；页码文本「第 N / 8 页」。',
            '点击路径：目录项 → `page = i` 并高亮该项、切换右正文、调用 `OnPageChange(i)`；上一页/下一页 → `page±1`（越界不动作）；关闭 → `OnClose()`；X 由 C31 转发 `OnClose`。',
            '`Page` 越界钳制到 `[0, len(Pages)-1]`；`Pages` 少于 8 项时不 panic（按实际项数显示「第 N / M 页」并记录调试日志）。',
        ],
        style=[
            '外壳完全由 C31 绘制（白底圆角 16、头部浅蓝渐变、标题 19px 粗）；B08 只约定内部栏宽与按钮组合。',
            '左目录：宽 210（Compact 190）、项高 42、当前项高亮（`primarySoft` 底 + `primary` 字、圆角 7–8），其余 `text2`；目录区右边界以细分隔线与正文区分。',
            '右正文：内边距与排版由注入的 `Content`（C14/C13/C15 等）决定；底部分页器：按钮为 C19（`md`），页码为等宽数字，右对齐「关闭」为 `ghost`。',
        ],
        a11y=[
            '读屏顺序：标题 → 左目录 8 项（当前项标出）→ 右正文 → 分页器（上一页 / 下一页 / 页码 / 关闭）。',
            '目录项高 42 接近 44：其所在列宽 210（紧凑 190）整行可点，实际热区按整行 42 高判定；分页按钮使用 C19 `md`（42）或 `touch`（44）以满足触摸目标（评审确认）。',
            '当前页由「浅蓝底 + 主色文字」双编码；页码为文字「第 N / 8 页」；按钮禁用态由透明度 + 不可点共同表达。',
        ],
        tests=[
            ('布局', 'Given `Pages` 8 项、`Page:0`、1920×1080 When 打开 `help` 层', '弹层宽 1120、高 760（或 88% 屏高取小）；左目录 8 项顺序为 overview→common、第 1 项高亮；右正文显示 overview；底部分页器含上一页（禁用）、下一页、关闭、页码「第 1 / 8 页」'),
            ('布局', 'Given 窗口 1366×768（紧凑）When 打开帮助', '目录宽 190、弹层高 700（或 90% 屏高取小）；右正文独立滚动；分页器固定可见'),
            ('交互', 'Given 第 1 页 When 点击「上一页」', '按钮禁用无响应，「第 1 / 8 页」不变；点击「下一页」→ 第 2 页、上一页启用'),
            ('交互', 'Given 第 8 页 When 布局', '「下一页」禁用；点击「上一页」→ 第 7 页'),
            ('交互', 'Given 当前第 2 页 When 点击目录第 6 项（logs）', '`OnPageChange(5)` 调用一次；高亮移至 logs；右正文切换为对应内容；页码「第 6 / 8 页」'),
            ('交互', 'Given 帮助已打开 When 点击「关闭」/ X / 遮罩', '`OnClose` 调用一次（遮罩经宿主 `OnDismiss`）；由控制器移除 `help` 层；关闭前页码由控制器保持或重置'),
            ('边界', 'Given `Page:99` / `-3` When 构造', '分别钳制为 7 / 0，不 panic'),
            ('边界', 'Given `Pages` 仅 3 项 When 构造', '目录显示 3 项、页码「第 N / 3 页」，第 3 页下一页禁用，不 panic'),
        ],
        accept=[
            'A31 结构：左目录 8 项 + 右正文 + 底部分页器（上一页 / 下一页 / 关闭 /「第 N / 8 页」）。',
            'A32 交互：左右翻页、目录跳转、首末页按钮禁用；关闭后当前页记录按 DEMO 保持或由控制器决定。',
            '尺寸：宽 1120、高 760（紧凑 700）、目录 210（紧凑 190）、目录项高 42；位于 z300 最上层。',
            '不编写帮助正文；接口为建议签名（§10 待确认）。',
        ],
        tbd=[
            ('B08 对外接口（`B08HelpOptions`、`HelpPage` 结构、`OnPageChange` 是否必需）未冻结', '按 §6.8 O8 给出建议签名；评审后回填规格附录 A'),
            ('8 页 `Key` 与目录显示名的对应（规格只列 `overview/login/tasks/device/settings/logs/toolbar/common` 8 个 key，未给中文目录名逐字原文）', '目录名由控制器按 `HELP_PAGES` 原文传入 `Pages[].Title`；B08 不硬编码目录中文'),
            ('关闭后页码策略：§6.8 写「关闭后不改变当前页记录或按 DEMO 保持 page」（A32 同）', '实现保持 `page` 不变并通过 `OnPageChange` 让控制器记录；若 DEMO 实际为重置第 1 页，由控制器在 `OnClose` 中重置，B08 不改'),
            ('「≤1500 时 700、0.90×屏高」与「0.88」的最大高比例取值组合', '实现按 `Compact` 时 `Height=700`、`MaxHeightRatio=0.90`（宿主钳制取更小值）；Wide 时 `Height=760`、`MaxHeightRatio=0.88`；确保 768 高屏幕下不溢出'),
        ],
        demo='`app.js` `HELP_PAGES` / `openHelp` / `renderHelp` / `help-prev` / `help-next`；`styles.css` `.dlg-help` / `.help-*` 段',
        complexity='中（C31 固定高变体 + 左右分栏 + 目录/分页状态）',
        file_note='`HelpDialog`（B08）、`B08HelpOptions`、`HelpPage`、两栏布局（目录 + 正文滚动）、分页器与页码、C31 配置映射',
    ),
]
