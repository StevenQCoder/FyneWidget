# -*- coding: utf-8 -*-
"""06 反馈与弹层：C30–C35"""

DATA = [
    dict(
        id='C30', name='CyOverlayHost', layer='feedback', file='cy_overlay_host.go',
        ep='`el-dialog` 的 `modal` / `append-to-body` / `close-on-click-modal` 与 `z-index` 管理机制', priority='P0', interactive=True,
        pos='弹层宿主：承载全应用所有页面内弹层与 Toast 的叠放（`Z` 升序 Stack），按层绘制全屏遮罩与居中内容、转发遮罩点击给 `OnDismiss`；是「模态、Toast、日历、帮助、断连提示」共存与层序管理的唯一入口（登录层 z500 由 C03 单独承载，不入本宿主）。',
        base='''host := ui.NewCyOverlayHost()

// 打开订单拦截确认（z200，遮罩可点关闭）
host.Show(ui.OverlayLayer{
    ID:           "block-modal",
    Z:            ui.ZModalConfirm, // 200
    Mask:         true,
    MaskClosable: true,
    Content:      confirmDlg,       // C32
    OnDismiss:    func() { ctrl.closeBlock() },
})

// 关闭与查询
if host.IsOpen("block-modal") {
    host.Remove("block-modal")
}
// 登录态切换：先清空全部层再显示登录层
host.Clear()''',
        base_note='同 `ID` 再次 `Show` 覆盖旧层；`Show` 新层高于旧层时自动置顶；全部关闭后宿主透明且不拦截触摸。遮罩点击只调用该层的 `OnDismiss()`，**不自动移除**该层（关闭与否由控制器决定）。Toast 层（`ID:"toasts", Z:150, Mask:false`）由根装配常驻 `Show` 一次。',
        typical=[
            ('模态弹层（O2/O3/O4/O6/O9，z200）', '`Mask:true, MaskClosable` 由控制器按弹窗 `MaskClosable` 与业务决定；`Content` 为 C32/C33；`OnDismiss` 指向取消/关闭函数'),
            ('自检与详情（O1/O7，z230）', '`ID:"self-check"` / `"detail:<src>:<id>"`；`Z:ZCheckDetail`；`MaskClosable` 在自检强制态为 false，完成自检后 true'),
            ('断连提示（O5，z240）', '`ID:"link-alert"`；`Z:ZLinkAlert`；内容为 C32 断连形态；由连接监测触发与恢复自动 `Remove`'),
            ('日历（O10，z260）与帮助（O8，z300）', '`ID:"calendar:<target>"`（如 `calendar:statDate`）与 `ID:"help"`；`Z:ZCalendar` / `ZHelp`；日历按 target 多实例共存，故关闭时可用 `RemovePrefix("calendar:")`'),
            ('Toast（O11，z150，无遮罩）', '`ID:"toasts", Z:ZToast, Mask:false`，根装配仅 `Show` 一次；卡片增删由 C35 自己在层内完成，宿主不感知每条 Toast'),
        ],
        events=[
            ('`OverlayLayer.OnDismiss`', '`func()`', '仅在层 `MaskClosable=true` 且点击落在内容区之外（遮罩）时调用；宿主不自动移除该层。'),
        ],
        methods_extra=[
            ('`Refresh()`', '重排层集合：按 `Z` 升序重建 Stack 子对象并刷新（同名继承 `widget.BaseWidget`，覆写以生效）'),
        ],
        custom=[
            ('层字段', '`OverlayLayer{ID, Z, Mask, MaskColor, MaskClosable, Content, OnDismiss}`', '每层参数；`ID` 唯一（同 ID 覆盖）；`MaskColor` 为空时用 `DefaultMaskColor`'),
            ('遮罩色', '`DefaultMaskColor` = `color.NRGBA{R:9, G:15, B:28, A:148}`', '58% 深蓝黑；单层可经 `MaskColor` 覆盖'),
            ('层序常量', '`ZToast 150 / ZModalConfirm 200 / ZDialog 210 / ZCheckDetail 230 / ZLinkAlert 240 / ZCalendar 260 / ZHelp 300`', '数值大者在上；与 DEMO `z-index` 一致；`ZDialog 210` 为通用保留'),
            ('最大占屏比', '`MaxWidthRatio` / `MaxHeightRatio` = `0.94` / `0.94`（`0.8–1.0`）', '居中容器对内容的宽 / 高钳制上限；规格 §5 参数表列出，但附录 A 构造 `NewCyOverlayHost()` 无入参，见 §10'),
        ],
        notes=[
            '弹层内容底板（`cyDialogSurface` / `cyModalSurface`）必须实现 `Tappable` 空实现并吞掉点击，否则点击弹窗内空白会穿透到遮罩触发 `OnDismiss`。',
            '`MaskClosable` 以两层共同决定：宿主层 `OverlayLayer.MaskClosable` 与弹窗自身 `MaskClosable` 取交集；自检强制态两层都为 false。',
            '遮罩点击不会自动移除层：控制器若在 `OnDismiss` 中决定关闭，必须显式 `Remove(id)`（或 `Clear()`）。',
            '层序规则（规格 §6.8）：Toast（150）位于模态遮罩之下属预期；当 O1/O7/O10 等高层打开期间发生 O5 断连，控制器应延后到高层关闭后再 `Show` 断连层，避免提示被覆盖。',
            '`Clear()` 只清本宿主层（O 系列），不影响 `C03` 的登录层；登录态切换时控制器先 `Clear()` 再显示登录层。',
            '`Refresh()`/`Show/Remove` 必须在主线程调用；不得在 goroutine 中直接操作层集合。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌、C31/C32/C33/C34/C35（作为层内容）',
        deny='业务包；登录层（由 C03 单独承载）；页面内容与路由（由 C03 与控制器处理）',
        api_note='附录 A 冻结：`NewCyOverlayHost() *CyOverlayHost`、`OverlayLayer` 结构、`OverlayZ*` 常量、`DefaultMaskColor`，以及 `Show/Remove/RemovePrefix/IsOpen/Clear/Count` 方法签名。注意：§5 参数表列出的 `MaxWidthRatio/MaxHeightRatio` 在附录 A 的构造签名中无对应入参，见 §10。',
        state=[
            '内部状态：`layers` 有序集合（按 `Z` 升序；同 `Z` 后加入者在上）；`Show` 同 ID 先移除旧层再按新 `Z` 插入；`Remove`/`RemovePrefix`/`Clear` 删除后重建 Stack 子对象。',
            '每层渲染结构：`Stack[cyMask(全屏), cyCenter(content)]`；无 `Mask` 的层仅 `cyCenter`，且宿主非内容区域不拦截触摸（`cyCenter` 不满屏可点）。',
            '`cyMask`：自绘 `canvas.Rectangle{FillColor: MaskColor}`，实现 `fyne.Tappable`；`Tapped` 时若所在层 `MaskClosable=true` 则调用 `OnDismiss()`，自身无视觉变化；`MaskClosable=false` 时吞掉点击不穿透下层。',
            '`cyCenter`：内容按 `MinSize` 居中，宽不超过 `MaxWidthRatio × 宿主宽`、高不超过 `MaxHeightRatio × 宿主高`；超出最大高度时由弹层内部自身滚动（如 C31 主体 `Scroll`、C32 描述区 `Scroll`），宿主不滚动。',
            '命中顺序：Fyne 取最上层可点击对象；弹层底板（`cyDialogSurface`/`cyModalSurface`）实现了 `Tappable`，因此在内容区域内点击不会落到遮罩的 `Tapped`。',
            '`Count()` 返回当前层数（含 Toast 常驻层）；`IsOpen(id)` 判断指定层是否存在；`RemovePrefix` 删除所有以 prefix 开头的层（如 `"detail:"`、`"calendar:"`）。',
        ],
        style=[
            '遮罩：`DefaultMaskColor` `rgba(9,15,28,.58)` 全屏纯色矩形；无圆角、无动画（打开/关闭即时）。',
            '内容：仅作为 `cyCenter` 的子对象居中摆放，宿主不自带底色、边框、圆角（由具体弹层 C31/C32/C33/C34 自绘）；宿主本身透明。',
            '层序完全由 `Z` 常量决定，不通过视觉（阴影等）区分层级。',
        ],
        a11y=[
            '弹层打开时上层遮罩拦截下层输入（`cyMask` 吞点击；模态时下层不可交互），焦点保持在弹层内（弹层内容不使用下层控件）。',
            '无可见文字的遮罩不承担读屏语义；关闭与确认动作均由弹层内按钮的文案表达。',
            '非模态 Toast 层 `Mask:false`，仅卡片区域拦截点击，不阻挡页面其他区域操作。',
        ],
        tests=[
            ('功能', 'Given 空宿主 When `Show` 三层 `Z` 依次为 300、150、230', 'Stack 子对象顺序按 Z 升序（150→230→300）；`Count()` 返回 3；`Refresh()` 后顺序不变'),
            ('状态', 'Given 已显示 `ID:"block-modal"` When 再次 `Show` 同 ID、`Z` 由 200 改为 230', '旧层被覆盖，仅保留一层且位置按新 Z 排列；`Count()` 不增加'),
            ('交互', 'Given 某层 `Mask:true, MaskClosable:true, OnDismiss:fn` When 点击内容区之外的遮罩', '`fn` 调用一次；层仍存在（未自动移除），`IsOpen` 为 true'),
            ('交互', 'Given 某层 `MaskClosable:false` When 点击遮罩', '`OnDismiss` 不调用；点击被吞掉，不穿透到下层控件'),
            ('交互', 'Given 内容底板实现 `Tappable` When 点击弹层内部空白', '不触发遮罩 `OnDismiss`'),
            ('状态', 'Given 日历层 `calendar:statDate` 与 `calendar:qFrom` When `RemovePrefix("calendar:")`', '两层均被移除，其它层保留'),
            ('状态', 'Given 多层 When `Clear()`', '层数归零；宿主不绘制、不拦截触摸；`IsOpen` 全部 false'),
            ('布局', 'Given 宿主 1920×1080、内容 `MinSize` 1500×1200 When `Show`', '内容被钳制在 0.94×宽与 0.94×高以内并居中，不溢出屏幕'),
            ('边界', 'Given `Shadow` 无关参数 When 空宿主 `Refresh()` / `Count()`', '`Count()` 返回 0；不 panic'),
        ],
        accept=[
            '层序严格按 `ZToast 150 < ZModalConfirm 200 < ZDialog 210 < ZCheckDetail 230 < ZLinkAlert 240 < ZCalendar 260 < ZHelp 300` 升序渲染。',
            '遮罩色 `rgba(9,15,28,.58)`；`MaskClosable=true` 时点击遮罩调用 `OnDismiss` 且不自动移除；`MaskClosable=false` 吞点击不穿透。',
            '内容区点击不触发遮罩关闭（底板吞点击）；内容最大占屏 94% 且有内部滚动承接溢出。',
            '同 ID 覆盖、`RemovePrefix`、`Clear`、`IsOpen`、`Count` 行为正确；`MaxWidthRatio/MaxHeightRatio` 可配方式已在 §10 标注待确认。',
        ],
        tbd=[
            ('`MaxWidthRatio` / `MaxHeightRatio`（默认 0.94/0.94）在 §5 参数表列出，但附录 A 构造 `NewCyOverlayHost()` 无入参，也未提供 `Options` 或 setter', '实现以 0.94 作为包内常量默认；是否增加 `CyOverlayHostOptions` 或 `SetMaxRatio(w, h float32)` 须先补录附录 A 后再编码'),
            ('`Refresh()` 在 §5 方法中列出，附录 A 未单列（继承自 `widget.BaseWidget`）', '按 BaseWidget 约定覆写并保持签名 `Refresh()`；无需额外冻结'),
            ('`OverlayZToast(150)` 等常量写法与附录 A `ZToast = 150` 命名不一致（§6.1 装配步骤写法）', '以附录 A `Z*` 常量为准；装配示例中的 `OverlayZToast(150)` 视为同一常量的旧写法'),
        ],
        demo='`app.js` `showModal` / `closeModal` / `toast` 的 `z-index` 管理；`styles.css` `.modal-mask` / `.modal` / `.toast-stack`',
        complexity='高（Stack 叠层管理 + 遮罩命中 + 居中钳制）',
        file_note='`CyOverlayHost`、`OverlayLayer`、`Z*` 常量、`DefaultMaskColor`、`cyMask`（遮罩绘制 + Tappable）、`cyCenter`（最大占屏比布局）',
    ),

    dict(
        id='C31', name='CyDialog', layer='feedback', file='cy_dialog.go',
        ep='`el-dialog`（`title` / `width` / `show-close` / `close-on-click-modal` / `destroy-on-close`）+ `header` / `footer` 插槽', priority='P0', interactive=True,
        pos='通用对话框：头（标题 + 副标题 + 关闭按钮）— 体（可滚动内容）— 脚（动作区）三段式自绘弹层；用于登录自检弹层（宽 980）、单条数据完整详情（宽 900）、应用程序完整说明文档（1120×760），自定义弹层也可复用其 `cyDialogFrame` 内部骨架。',
        base='''checkDlg := ui.NewCyDialog(ui.CyDialogOptions{
    Title:          "登录自检",
    Subtitle:       "创盈云枢 · 云印控制台 · 登录后必须执行的启动自检",
    Width:          980,
    MaxHeightRatio: 0.94,
    BodyPadding:    [4]float32{12, 16, 14, 16}, // 上/右/下/左
    Body:           checkBody,                  // 左自检清单 + 右运行配置块
    Footer:         checkFoot,                  // 「重新自检」ghost + 主按钮
    FooterAlign:    "between",
    CloseEnabled:   false,                      // 强制态：无 X，Close() 无效
    OnClose:        func() { ctrl.closeCheck() },
})

// 打开（由 C30 宿主承载，层 ID "self-check"，Z 230）
host.Show(ui.OverlayLayer{ID: "self-check", Z: ui.ZCheckDetail, Mask: true, MaskClosable: false, Content: checkDlg})''',
        base_note='显示/隐藏由 C30 的 `Show/Remove` 控制，本组件不自行打开或关闭。`CloseEnabled=false` 时隐藏右上 X 且 `Close()` 无效（登录自检强制态）；非强制态切换为 `CloseEnabled=true` 并重绘同一实例即可。`MaskClosable` 与宿主层 `OverlayLayer.MaskClosable` 取交集（由控制器组装层时决定）。',
        typical=[
            ('登录自检（O1，B02）', '`Title:"登录自检"`、`Subtitle:"创盈云枢 · 云印控制台 · 登录后必须执行的启动自检"`、`Width:980`（Compact 900）、`MaxHeightRatio:0.94`、`BodyPadding:{12,16,14,16}`、`FooterAlign:"between"`、强制态 `CloseEnabled:false`'),
            ('单条数据完整详情（O7，B07）', '`Title:"打印任务 · 完整详细信息"` / `"已完成 / 已拦截 · 完整详细信息"` / `"已接收发货任务 · 完整详细信息"`；`Subtitle:"发货单号 · 客户名称 · 创盈编码 xxxx"`；`Width:900, MaxHeightRatio:0.9, BodyPadding:{0,0,0,0}, BodyScroll:true`；`Footer` 按来源变化的动作组 +「关闭」'),
            ('应用程序完整说明文档（O8，B08）', '`Width:1120`、`Height:760`（Medium ≤1500 时 700）、`MaxHeightRatio:0.88`（或固定高）、`ShowHeader:true`；`Body` 为左目录 + 右正文；`FooterAlign:"between"`；`BodyScroll:false` 由内部左右分栏自行滚动'),
            ('再次打开自检（非强制态）', '同一实例切换为 `Title:"登录自检 · 运行与接收配置"`、主按钮「关闭」、`CloseEnabled:true`、`ShowClose:true`；由控制器 `SetTitle/SetSubtitle/SetFooter`（见 §10）或重建实例切换'),
        ],
        events=[
            ('`OnClose`', '`func()`', '点击右上关闭按钮（X）时同步调用；`CloseEnabled=false` 时不显示 X 且 `Close()` 不触发。点击遮罩经由宿主层 `OnDismiss` 转向控制器的关闭函数，不直接进入本回调。'),
        ],
        methods_extra=[
            ('`SetTitle(title string)`', '更新头部标题并重绘；签名待冻结【待确认】'),
            ('`SetSubtitle(subtitle string)`', '更新头部副标题并重绘；签名待冻结【待确认】'),
            ('`SetBody(o fyne.CanvasObject)`', '替换主体内容并重排（`BodyScroll` 包络保持）；签名待冻结【待确认】'),
            ('`SetFooter(o fyne.CanvasObject)`', '替换底部动作区；签名待冻结【待确认】'),
            ('`Close()`', '触发关闭：`CloseEnabled=true` 时调用 `OnClose`；`CloseEnabled=false` 时无操作；签名待冻结【待确认】'),
        ],
        custom=[
            ('头', '`Title` / `Subtitle` / `ShowHeader` / `HeaderGradient`', '标题 19px 粗（紧凑 18）；副标题 12.5px `text3` 距标题 4px；`HeaderGradient:true` 头部浅蓝渐变 `#f5f9ff→#fff` + 底边框；`ShowHeader:false` 时内容占满'),
            ('关闭控制', '`ShowClose` / `CloseEnabled`', '`ShowClose:false` 隐藏 X；`CloseEnabled:false` 隐藏 X 且 `Close()` 无效（强制态）'),
            ('尺寸', '`Width` 360–1200 默认 520；`Height` 0 或 >0；`MaxHeightRatio` 0.8–0.96 默认 0.94', '`Width` 为弹层宽；`Height=0` 自适应内容且 ≤ `MaxHeightRatio`×屏高；`Height>0` 固定高'),
            ('主体', '`Body` / `BodyScroll` / `BodyPadding`', '`BodyScroll:true` 主体包入垂直滚动；`BodyPadding` 为 `[4]float32{上,右,下,左}`（0–24）'),
            ('脚', '`Footer` / `FooterAlign`', '`Footer=nil` 隐藏；`FooterAlign`：`end`（默认）/ `between`'),
            ('遮罩可关', '`MaskClosable`（默认 true）', '与宿主层 `MaskClosable` 取交集；点击遮罩经层 `OnDismiss` 调用控制器关闭函数'),
        ],
        notes=[
            '弹层本体不负责显示/隐藏：必须由 C30 `Show`/`Remove` 挂载与卸载（宿主层 `ID` 按 §6.8 约定，如 `self-check`、`detail:<src>:<id>`、`help`）。',
            '强制态（登录自检首轮）必须 `CloseEnabled:false` 且宿主层 `MaskClosable:false`，同时不提供越过自检的「关闭/取消/完成」以外按钮。',
            '主体超出最大高度时由 `BodyScroll` 滚动（自定义 9px 滚动条）；固定高帮助（`Height>0`）时头部、底部固定、主体伸缩；不要让头部或底部随内容滚动。',
            '自检/详情/帮助的标题、副标题、按钮文案必须逐字取规格 §5 配置与 §6.8 矩阵，不在组件内做业务文案拼接。',
            '圆角 16、白底、`MaxWidthRatio/MaxHeightRatio` 钳制由宿主与底板共同保证：本组件 `MinSize` 不应超过宿主可用空间。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌、C02 图标、C20（关闭按钮同款绘制）、C30（宿主）',
        deny='业务包；C35（Toast）；C32/C33/C34 的业务状态（本组件不含确认/选择逻辑）',
        api_note='附录 A 冻结构造函数 `NewCyDialog(o CyDialogOptions) *CyDialog`；`CyDialogOptions` 字段按 §5 参数表（`Title/Subtitle/Width/Height/MaxHeightRatio/HeaderGradient/ShowHeader/ShowClose/CloseEnabled/MaskClosable/Body/BodyScroll/BodyPadding/Footer/FooterAlign/OnClose`），附录 A 未展开结构体。`SetTitle/SetSubtitle/SetBody/SetFooter/Close` 见 §5 事件行，签名未列入附录 A。',
        state=[
            '无业务状态：显示完全由挂载与否决定；`CloseEnabled` 决定关闭路径可用性；`BodyScroll` 决定主体是否包入 `Scroll`。',
            '尺寸计算：`MinSize` 宽 = `Width`（钳制 360–1200）；`Height>0` 时高 = `Height`；否则高 = 头部最小高 + 主体最小高 + 底部最小高，最终由宿主 `cyCenter` 按 `MaxHeightRatio` 钳制。',
            '`cyDialogFrame` 布局：头部置顶（固定高）→ 底部贴底（`Footer!=nil` 时固定高）→ 主体填满中间；`Footer=nil` 时主体占满剩余；`ShowHeader=false` 时头部高度为 0。',
            '命中：底板（`cyDialogSurface`）实现 `Tappable` 吞点击，点击内容区不会穿透到遮罩；关闭按钮同款 44×44 热区，由 X 图标触发 `OnClose`。',
            '`Close()`：`CloseEnabled=false` → 直接返回；`true` → 调用 `OnClose()`（不自行卸载，由控制器 `host.Remove`）。`OnClose` 为 `nil` 时安全忽略。',
            '`MaskClosable` 不在本组件内直接处理：由控制器组装 `OverlayLayer` 时取 `dialog.MaskClosable && layer.MaskClosable`，经 `OnDismiss` 调 `Close()` 或控制器关闭函数。',
        ],
        style=[
            '底板：白底、圆角 16、1px 边框近似（规格实现要点：`cyDialogSurface` 圆角白底 + 1px 边框近似）；头部内边距 16×20、底部 12×20、主体内边距由 `BodyPadding` 给定。',
            '头部：`HeaderGradient:true` 时为 `#f5f9ff→#fff` 纵向浅蓝渐变 + 底部 1px 边框；标题 19px 粗（紧凑 18），副标题 12.5px `text3` 距标题 4px。',
            '关闭按钮：44×44、`surface2` 底、1px `border`、圆角 9、X 图标 19px `text2`；`ShowClose:false` 或 `CloseEnabled:false` 时不绘制。',
            '主体滚动条宽 9px；底部按钮最小高 44（`Footer` 内容自定，自检/详情/帮助用 C19）。',
        ],
        a11y=[
            '标题为弹层主语义（读屏先读标题再读副标题 → 主体 → 底部按钮）；关闭按钮无文字，必须带读屏标签（如「关闭弹窗」）。',
            '弹层打开期间由宿主遮罩拦截下层输入（模态语义）；`CloseEnabled:false` 时关闭路径仅剩底部明确按钮。',
            '滚动条 9px 仅视觉；主体滚动可由触摸拖动或滚轮完成；正文对比度 ≥4.5:1（白底 `text` / `text2` / `text3` 取 §1.3 令牌）。',
        ],
        tests=[
            ('功能', 'Given `Title/Subtitle/Width:980/Height:0/Body/Footer` When 布局于 1920×1080 宿主', '宽 980；头部高随标题+副标题；主体填中间；底部贴底；总高 ≤0.94×1080'),
            ('状态', 'Given `CloseEnabled:false, ShowClose:true` When 布局并调用 `Close()`', '不绘制 X；`Close()` 不调用 `OnClose`'),
            ('状态', 'Given `CloseEnabled:false` When 切换为 `CloseEnabled:true` 并重绘', 'X 出现；`Close()` 调用 `OnClose` 一次；不自行从宿主移除'),
            ('交互', 'Given `CloseEnabled:true` When 点击 X', '`OnClose` 调用一次'),
            ('功能', 'Given `Height:760, BodyScroll:false`（帮助）When 布局于 1366×768', '高 760（若宿主钳制则按 MaxHeightRatio）；头部与底部固定、主体伸缩且不随主体滚动'),
            ('功能', 'Given `BodyScroll:true, Height:0` 且主体最小高 2000 When 布局于 1080 高屏幕', '弹层总高被钳至 0.94×屏高；主体出现垂直滚动，头部与底部始终可见'),
            ('状态', 'Given `Footer:nil` When 布局', '不绘制底部动作区；主体占满至底部内边距'),
            ('状态', 'Given `ShowHeader:false` When 布局', '不绘制头部（含标题/副标题/关闭按钮）；主体自顶部开始'),
            ('边界', 'Given `Width:100` / `Width:5000`、`MaxHeightRatio:0.5` / `0.99` When 构造', '`Width` 钳制 360 / 1200；`MaxHeightRatio` 钳制 0.8 / 0.96，不 panic'),
            ('交互', 'Given 弹层挂载于 C30 When 点击弹窗内空白', '底板吞点击，不触发宿主遮罩 `OnDismiss`'),
        ],
        accept=[
            '头部（标题/副标题/渐变）、主体（滚动/内边距）、底部（对齐）三段尺寸与配色逐值符合 §5 C31；固定高帮助时头尾固定。',
            '`CloseEnabled`、`ShowClose`、`ShowHeader`、`Footer`、`BodyScroll` 各开关组合表现正确；强制态无 X 且 `Close()` 无效。',
            '作为 O1/O7/O8 容器时宽 980/900/1120（紧凑 900）与 §6.9 度量一致；内容溢出时仅主体滚动。',
            '不负责显示隐藏与遮罩逻辑；`SetTitle/SetSubtitle/SetBody/SetFooter/Close` 已标注待确认。',
        ],
        tbd=[
            ('`SetTitle/SetSubtitle/SetBody/SetFooter/Close` 见 §5 事件行，签名未列入附录 A', '按 `SetTitle(string)/SetSubtitle(string)/SetBody(fyne.CanvasObject)/SetFooter(fyne.CanvasObject)/Close()` 预留；开发前冻结到附录 A'),
            ('`CyDialogOptions` 未在附录 A 展开；`BodyPadding` 类型为 `[4]float32`', '字段按 §5 参数表逐字；四元数组顺序为上 / 右 / 下 / 左（§5 参数表 `Padding` 同口径），实现前在附录 A 固化类型'),
            ('`MaskClosable` 的「取交集」执行位置未明确（组件内或控制器组装层时）', '按 §5 状态变化口径由控制器组装 `OverlayLayer` 时取交集；组件自身只持字段，不直接监听遮罩'),
            ('`cyDialogSurface` 的 1px 边框为「近似」（§5 实现要点）', '按圆角白底 + 最外层 1px 描边叠放实现；像素级以视觉走查为准，属 §1.5 允许近似'),
        ],
        demo='`styles.css` `.dlg` / `.dlg-head` / `.dlg-body` / `.dlg-foot` / `.dlg-check` / `.dlg-help` / `.dlg-close`；`index.html` 自检、详情、帮助弹层容器',
        complexity='高（三段式框架布局 + 固定/自适应高度 + 强制关闭态）',
        file_note='`CyDialog`、`CyDialogOptions`、`cyDialogFrame`（三段布局）、`cyDialogSurface`（吞点击底板）、头部渐变与关闭按钮、`CloseEnabled` 控制',
        extra_files=[('ui/cy_dialog_renderer.go', '可选拆分：渲染器、frame/surface/header/footer 与关闭按钮（主文件过长拆分）')],
    ),

    dict(
        id='C32', name='CyConfirmDialog', layer='feedback', file='cy_confirm_dialog.go',
        ep='`el-message-box`（`type` / `title` / `message` / `confirmButtonText` / `cancelButtonText` / `showCancelButton`）+ `el-dialog` 内容插槽', priority='P0', interactive=True,
        pos='二次确认 / 通知弹窗：图标块 + 标题 + 富文本动作说明（`Intro`）+ 描述（`Message`）+ 键值清单（C13 `boxed` 行）+ 提示条 + 双按钮（或通知态单按钮）；覆盖订单拦截、重新打印有效性、自动运行启停（含无法进入通知态）、退出登录与打印机连接断开提示五类高影响操作。',
        base='''// 订单拦截确认（danger）
blockDlg := ui.NewCyConfirmDialog(ui.CyConfirmOptions{
    Icon: "alert", IconTone: "danger",
    Title: "确认拦截该打印任务？",
    Message: "拦截后该任务将从打印队列移入「已拦截」记录并停止打印，可在随后提示条中撤销。",
    ConfirmText: "确认拦截", ConfirmKind: "danger",
    CancelText:  "取消",
    Width: 520, Padding: 28,
    MaskClosable: true,
    OnConfirm: func() { ctrl.doBlock() },
    OnCancel:  func() { ctrl.closeBlock() },
})

// 通知态（无法进入无人值守）：仅「知道了」
notice := ui.NewCyConfirmDialog(ui.CyConfirmOptions{
    Icon: "alert", IconTone: "danger",
    Title: "无法进入无人值守模式",
    ShowConfirm: false, ConfirmText: "", CancelText: "知道了",
    Width: 520, Padding: 28,
    OnCancel: func() { ctrl.closeAutoNotice() },
})''',
        base_note='组件按配置渲染不同形态，不自行关闭弹层或执行业务：`OnConfirm` / `OnCancel` 只回调，关闭（`host.Remove`）与后续（写日志、Toast、撤销）由控制器完成。`ShowConfirm=false` 时为通知态：隐藏确认按钮，取消按钮自动改用主按钮样式（「知道了」）。`Rows` 清单复用 C13 的 `boxed` 列表样式；`Tip`/`Intro`/`Message` 支持 `{b}`、`{br}` 富文本标记。',
        typical=[
            ('订单拦截（O2）', '`Icon:"alert", IconTone:"danger", Title:"确认拦截该打印任务？", ConfirmText:"确认拦截", ConfirmKind:"danger", CancelText:"取消", Width:520, Padding:28`；描述含任务名/单号/客户/份数（`{b}` 加粗）与拦截后果；成功后 Toast 带「撤销拦截」操作（6s）'),
            ('重新打印（O3，宽版）', '`Icon:"reprint", IconTone:"primary", Title:"确认该任务重新打印？", Width:600, Padding:22`；`Rows` 10 行（任务号/发货单号/客户名称/创盈编码/快递面单/收件人联系方式/原状态/打印时间/打印份数/纸张规格；已拦截追加拦截原因）；`Tip` info「请确认以上任务信息有效、纸张规格匹配…」；`ConfirmText:"确认有效并重新打印", ConfirmKind:"primary"`；长清单由 `MaxDescHeight` 约束滚动'),
            ('自动运行启停（O4）', '`AutoRun=false`：`Icon:"play", IconTone:"success", Title:"确认启动无人值守？", Intro:"即将执行：{b}启动自动 / 无人值守模式{/b}", IntroTone:"success", ConfirmKind:"primary"`；`AutoRun=true`：`Icon:"pause", IconTone:"danger", Title:"确认暂停自动运行？", Intro:"即将执行：{b}暂停无人值守自动运行{/b}", IntroTone:"danger", ConfirmKind:"danger"`；`Rows` 5 行：当前状态 / 任务数据源 / 打印服务 / 当前执行任务 / 待打印队列；`Tip` 视主提示 info 或 warn'),
            ('无法进入无人值守（O4 通知态）', '`ShowConfirm:false, ConfirmText:"", CancelText:"知道了", Icon:"alert", IconTone:"danger", Title:"无法进入无人值守模式"`；`Intro:"可用性检查：{b}任务数据源与打印服务全部不可用{/b}", IntroTone:"danger"`；`Rows` 3 行；`Tip` warn'),
            ('退出登录（O6）', '`Icon:"logout", IconTone:"danger", Title:"确认退出登录？", ConfirmText:"确认退出", ConfirmKind:"danger", CancelText:"取消"`；`Rows` 5 行（当前登录用户 / 登录时间 / 自动运行状态 / 当前执行任务 / 待打印队列）；`Tip` warn'),
            ('打印机连接断开（O5）', '`Icon:"alert", IconTone:"danger", Title:"打印机连接已断开", Width:540, Padding:28`；`CancelText:"手动关闭", ConfirmText:"模拟恢复连接", ConfirmKind:"primary"`；`Rows` 4 行（当前识别设备 / 连接端口与协议 / 断开时间 / 当前运行模式）；`Tip` warn；恢复连接后由控制器自动关闭'),
        ],
        events=[
            ('`OnConfirm`', '`func()`', '点击确认按钮时同步调用；`ShowConfirm=false` 时不渲染确认按钮，不会调用。'),
            ('`OnCancel`', '`func()`', '点击取消按钮（通知态为「知道了」）时同步调用；点遮罩时由控制器经宿主 `OnDismiss` 转向等价取消逻辑（若 `MaskClosable=true`）。'),
        ],
        custom=[
            ('图标块', '`Icon` / `IconTone`：`danger / primary / success`', '`Icon` 为 C02 图标名（顶部 58×58 图标块内 30px）；`IconTone` 决定肤色：`danger` 底 `#fdecec` 字 `#dc2626`、`primary` 底 `#eaf1ff` 字 `#2563eb`、`success` 底 `#e8f7ed` 字 `#16a34a`'),
            ('标题', '`Title`', '22px 粗（弹窗主语义）'),
            ('说明框', '`Intro` / `IntroTone`：`default / danger / success`', '顶部动作说明框（底 `surface2`、1px `border`、圆角 9、内边距 10×12、14px；`{b}` 段 15.5px）；`IntroTone` 决定粗体字色'),
            ('描述', '`Message`', '15px `text2`，行高 1.75，距标题 10px；支持 `{b}`、`{br}` 换行'),
            ('清单', '`Rows []KVRow{Label, Value, Mono}`', 'C13 `boxed` 列表样式；用于拦截 / 重打 / 启停 / 退出 / 断连摘要'),
            ('提示条', '`Tip` / `TipTone`：`info / warn`', '底部 `.rc-tip` 风格：`info` 底 `primarySoft`、边 `#c9dbfb`、字 `primary`；`warn` 底 `#fff7e8`、边 `#f5dfae`、字 `#a3650b`；`{b}` 富文本'),
            ('按钮', '`ConfirmText` / `ConfirmKind` / `ShowConfirm` / `CancelText`', '确认按钮语义 `primary / danger`；`ShowConfirm=false` 隐藏确认，取消按钮变主按钮样式；按钮高 54、等宽、间距 12、字号 16'),
            ('尺寸', '`Width` 480–640 默认 520；`Padding` 20–32 默认 28；`MaxDescHeight`', '重打 600/22、断连 540/28；`MaxDescHeight>0` 时描述清单区按上限滚动（默认自适应并由宿主高度钳制）'),
            ('遮罩可关', '`MaskClosable`（默认 true）', '点遮罩等同取消（经宿主层 `OnDismiss` 由控制器处理）'),
        ],
        notes=[
            '规格 §5 C32 的「配置映射（业务弹窗参数表）」是五类弹窗文案与参数的逐字基线；控制器传参时必须按该表取文案（含 `{b}` 标记），不得在组件内硬编码业务文案。',
            '`IconTone` 以 §5 参数表 `danger / primary / success` 为准；§6.8 装配矩阵中出现的 `"err"` 为旧写法，实现按 `danger` 取值，传入未知值时回退 `danger` 并记调试日志。',
            '启停确认在「存在不可用项」时需要主提示 + 追加警告提示两条提示：当前参数表只有单个 `Tip`/`TipTone`。规格 §5 说明提到「可扩展为 `Tips []TipBlock`」，但未进入参数表/附录 A —— 见 §10，默认按单 `Tip` 实现，控制器可把两条语义合并进主 `Tip` 或先补录规格。',
            '`Tip`/`Intro` 富文本标记仅 `{b}`（加粗）与 `{br}`（换行，见 `Message`）；不要写入 HTML 标签（如 `<b>`、`<br>`）或未定义的 `{code}` 标记。',
            '确认按钮不直接执行 `doBlock/doReprint/toggleAuto/doLogout` 等业务，只调用 `OnConfirm`；关闭弹层与 Undo Toast 由控制器在回调内编排。',
            '`ShowConfirm=false` 时不要再传 `ConfirmText`；`CancelText` 为唯一按钮文案（「知道了」）。通知态点击遮罩是否等同知道了，由宿主层 `MaskClosable` 与控制器决定（O4 通知态在 §6.8 中按可关闭处理）。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌、C02 图标、C13（`boxed` 清单样式）、C19（按钮）、C30（宿主）',
        deny='业务包；弹窗文案与状态判定（由控制器按 §5 配置映射表传入）；C35 的撤销逻辑（由控制器处理）',
        api_note='附录 A 冻结构造函数 `NewCyConfirmDialog(o CyConfirmOptions) *CyConfirmDialog`（注意选项类型名为 `CyConfirmOptions`，非 `CyConfirmDialogOptions`）；`CyConfirmOptions` 字段按 §5 参数表。§5 说明提到的 `Tips []TipBlock` 扩展未进入参数表。',
        state=[
            '无内部状态机：形态完全由构造参数决定（图标/色调/标题/说明/清单/提示/按钮），无 setter（规格未列出）。',
            '渲染顺序（纵向堆叠，`cyModalSurface`）：图标块 58×58（圆角 15，下间距 18；宽版内边距 22 时 16）→ 标题 22px → `Intro`（若有，下间距 10）→ `Message`（距标题 10）→ `Rows` 清单（`boxed`）→ `Tip`（上边距 9）→ 动作区（上边距 26；宽版 18）。',
            '命中：内容底板实现 `Tappable` 吞点击；按钮区为 C19（`lg`），确认按钮样式由 `ConfirmKind` 决定（`danger` 红底、`primary` 主色底）；`ShowConfirm=false` 时仅渲染取消按钮且用主按钮样式。',
            '高度约束：内容总高超出宿主可用高度时，仅描述/清单区滚动（`MaxDescHeight` 为 0 时上限由可用高度自动约束；>0 时取该值）；图标块、标题与动作区不滚动。',
            '`Width` 钳制 480–640，`Padding` 钳制 20–32；`IconTone` / `IntroTone` / `TipTone` / `ConfirmKind` 越界时回退默认值（`danger` / `default` / `info` / `primary`）。',
            '富文本解析：`{b}…{/b}` → 粗体段（`widget.RichText` 或分段 `canvas.Text`）；`{br}` → 换行；未闭合标记按普通文本处理，不 panic。',
        ],
        style=[
            '底板：白底、圆角 16、内边距 `Padding`（20–32，默认 28）；底板 `cyModalSurface` 吞点击。',
            '图标块：58×58、圆角 15；`danger` 底 `#fdecec` 字 `#dc2626`，`primary` 底 `#eaf1ff` 字 `#2563eb`，`success` 底 `#e8f7ed` 字 `#16a34a`；块内图标 30px。',
            '`Intro`：底 `surface2`、1px `border`、圆角 9、内边距 10×12、14px；粗体段 15.5px（颜色随 `IntroTone`：`default` 深色、`danger` 红、`success` 绿）。',
            '`Message`：15px `text2` 行高 1.75；`Tip`：内边距 9×12、圆角 9、12.5px（`info` / `warn` 配色见上）；`Rows`：C13 `boxed` 风格。',
            '按钮：高 54、字号 16、等宽两列、间距 12；动作区上边距 26（宽版 18）；整体宽不超过屏宽 90%（与 `cyCenter` 共同保证）。',
        ],
        a11y=[
            '标题为弹窗语义主入口；`Intro`/`Message`/`Rows`/`Tip` 依次可读；确认与取消按钮带可见文字，读屏顺序为 标题 → 描述 → 清单 → 提示 → 取消 → 确认。',
            '破坏性操作同时由 `ConfirmKind:"danger"` 红色底 + 文案「确认拦截 / 确认退出」双编码；图标 `Icon` 为装饰性第二编码，不单独承载语义。',
            '按钮高 54（≥52 关键确认）满足触摸基线；两按钮间距 12；点遮罩关闭属高风险误触，`MaskClosable` 默认 true 与规格一致，强制/通知关键场景由控制器传 false。',
            '`Tip` 与 `Intro` 的文字对比度：`warn` 字 `#a3650b` on `#fff7e8`、`info` 字 `primary` on `primarySoft`、`danger` 红字 on `surface2` 均满足 ≥4.5:1。',
        ],
        tests=[
            ('功能', 'Given 拦截配置（`Width:520, Padding:28, Icon:"alert", IconTone:"danger", ConfirmKind:"danger"`）When 布局', '图标块 58×58 圆角 15、底 `#fdecec`、图标 `#dc2626`；标题 22px；按钮两枚等宽高 54 间距 12，确认按钮红底'),
            ('功能', 'Given 重打配置（`Width:600, Padding:22, Rows` 10 行 + `Tip` info）When 布局于 768 高宿主', '总高不超宿主可用高；清单区可滚动且 `Tip` 与动作区保持可见'),
            ('功能', 'Given 通知态 `ShowConfirm:false, CancelText:"知道了"` When 布局并点击唯一按钮', '仅一个主按钮样式按钮「知道了」；点击调用 `OnCancel` 一次，`OnConfirm` 不调用'),
            ('状态', 'Given 启停配置 `Icon:"pause", IconTone:"danger", Intro, IntroTone:"danger"` When 布局', '标题「确认暂停自动运行？」；`Intro` 框显示 `{b}` 段 15.5px 红色粗体；`ConfirmKind:"danger"`'),
            ('交互', 'Given `OnConfirm/OnCancel` 已设置 When 分别点击确认与取消', '各调用一次对应回调；组件不自行关闭弹层（需控制器 `host.Remove`）'),
            ('功能', 'Given `Message:"A{b}B{br}C"` When 布局', 'A 后「B」为粗体，随后换行显示「C」；不出现字面 `{b}`/`{br}` 标记'),
            ('边界', 'Given `IconTone:"err"`、`TipTone:"unknown"`、`ConfirmKind:"x"` When 构造', '回退为 `danger` / `info` / `primary`，记调试日志，不 panic'),
            ('边界', 'Given `Width:300` / `900`、`Padding:10` / `50` When 构造', '`Width` 钳制 480 / 640；`Padding` 钳制 20 / 32'),
            ('交互', 'Given 弹窗挂载于 C30 When 点击弹窗内空白', '底板吞点击，不触发宿主遮罩 `OnDismiss`'),
            ('布局', 'Given `ShowConfirm:false` 且 `Rows` 为空、`Message` 为空 When 布局', '不 panic；仅图标块 + 标题 + 单按钮，间距按规则收紧无重叠'),
        ],
        accept=[
            '五类业务弹窗（拦截 / 重打 / 启停与通知 / 退出 / 断连）的参数与文案可按 §5 配置映射表逐项复现；组件内无硬编码业务文案。',
            '图标块、`Intro`、`Message`、`Rows`（`boxed`）、`Tip`、按钮的尺寸/配色/间距与 §5 C32 一致；通知态仅单主按钮。',
            '回调仅触发 `OnConfirm` / `OnCancel`；不自动关闭、不执行撤销；`IconTone:"err"` 归并 `danger` 已在 §10 记录。',
            '`Tips` 多条提示未实现（待确认），当前单 `Tip` 覆盖规格映射表全部场景。',
        ],
        tbd=[
            ('选项类型名：附录 A 为 `CyConfirmOptions`，不符合 `Cy<Name>Options` 统一规则（其余组件均为 `CyConfirmDialogOptions` 形态）', '实现按附录 A `CyConfirmOptions` 冻结名；是否更名为 `CyConfirmDialogOptions` 交评审，二者仅能保留一个'),
            ('`Tips []TipBlock` 多条提示在 §5 说明中提及为可选扩展，但未进入参数表、未在附录 A 定义', '当前按单 `Tip`/`TipTone` 实现；启停「存在不可用项」需两条提示时，由控制器合并进主 `Tip`，或先补录参数表与附录 A 后扩展'),
            ('`IconTone` 取值：§5 参数表为 `danger / primary / success`，§6.8 装配矩阵写作 `"err"`', '以 §5 参数表为准，`"err"` 作为 `danger` 别名容错；同步修正 §6.8 文案'),
            ('`Rows` 元素类型 `KVRow` 未在附录 A 定义；`TipBlock` 未定义', '`KVRow{Label, Value string; Mono bool}`（与 C13 行结构同源）；`TipBlock` 若引入再定义，当前不实现'),
            ('启停确认的 `Tip` 文案含 `{icon alert?}` 占位（§5 配置映射表「暂停」行）', '按 `warn` 提示条自带 info/alert 图标规则确定：暂停提示用 alert 图标（warn 语义），不把 `{icon}` 作为富文本标记解析'),
        ],
        demo='`styles.css` `.modal` / `.modal-icon` / `.auto-op` / `.rc-list` / `.rc-tip` / `.modal-actions`；`app.js` `openBlockModal` / `openReprintModal` / `openAutoConfirm` / `forcePause` / `openLogoutModal` / `showLinkAlert`',
        complexity='高（多形态配置 + 富文本 + 清单 + 滚动约束）',
        file_note='`CyConfirmDialog`、`CyConfirmOptions`、`cyModalSurface`（宽度/内边距/堆叠布局/描述区滚动）、图标块/Intro/Message/Rows/Tip 绘制、富文本解析、按钮编排',
        extra_files=[('ui/cy_confirm_dialog_renderer.go', '可选拆分：渲染器与 body/icon/vstack/panel/rows/actions 绘制（主文件过长拆分）')],
    ),

    dict(
        id='C33', name='CyChoiceDialog', layer='feedback', file='cy_choice_dialog.go',
        ep='`el-radio-group`（纵向）+ `el-dialog` 组合（替代触摸端过小的 `el-select` 下拉）', priority='P0', interactive=True,
        pos='选项选择弹窗：图标块 + 标题 + 说明 + 大号纵向选项列表（当前项高亮并带「当前选中」徽标）+ 底部「关闭」；用于日志查询的「时间字段」弹窗（接收日志 / 打印日志的时间维度单选：按接收时间 / 按打印时间 / 按发货日期）。',
        base='''dimDlg := ui.NewCyChoiceDialog(ui.CyChoiceOptions{
    Title:       "接收日志 · 选择时间字段",
    Description: "选择用于筛选日志的时间维度",
    Icon:        "calendar",
    Options: []ui.ChoiceOption{
        {Value: "recv", Label: "按接收时间"},
        {Value: "print", Label: "按打印时间"},
    },
    Value: "recv",
    Width: 460, Padding: 24,
    OnPick:  func(v string) { ctrl.applyDim(v) },  // 控制器关闭弹层并应用
    OnClose: func() { ctrl.closeDimPicker() },
})''',
        base_note='组件不自动关闭：`OnPick` 只回传被点选项的 `Value`，关闭弹层（`host.Remove("dim-picker")`）并写回维度、更新触发器的逻辑在控制器。点击当前选中项同样回调 `OnPick`（与 DEMO 一致：点击任意项都会关闭并应用）。',
        typical=[
            ('时间字段选择（O9，B06）', '`ID:"dim-picker", Z:200`；`Options` 来自 `QUERY_DIMS[query.src]`（接收日志：按接收时间 / 按发货日期；打印日志：按打印时间 / 按发货日期，以规格 §2.4 为准）；`Value` 为当前维度；`Title` 如「接收日志 · 选择时间字段」'),
            ('选择后行为', '`OnPick(v)` → 控制器 `applyDim(v)`：写回查询维度、更新维度触发器文案、关闭弹层；**不触发查询**（由用户再点「查询」）'),
            ('关闭路径', '底部「关闭」按钮、右上 X、遮罩（`MaskClosable`）均走 `OnClose` → `host.Remove("dim-picker")`'),
        ],
        events=[
            ('`OnPick`', '`func(value string)`', '点击任意选项（含当前选中项）时同步调用，参数为该选项 `Value`；组件不自动关闭。'),
            ('`OnClose`', '`func()`', '点击底部「关闭」按钮或 X 时调用；点遮罩由宿主层 `OnDismiss` 转向控制器关闭逻辑。'),
        ],
        custom=[
            ('标题与说明', '`Title` / `Description`', '标题必填；说明 13px、行高 1.65（可空）'),
            ('图标块', '`Icon`（默认 `"calendar"`）', '58×58 圆角 15 蓝色底（同 C32 `primary` 色调）'),
            ('选项', '`Options []ChoiceOption{Value, Label}`，1–5 项', '纵向列表，项间距 10；未选 `surface2` 底 + `borderStrong` 边 + 圆角 10 + 高 54（紧凑 48）+ 15px 粗 `text`；选中 `primarySoft` 底 + `#a9c3f5` 边 + `primary` 字 + `check` 图标 + 「当前选中」徽标'),
            ('当前值', '`Value`', '必须是某 `Option.Value`；对应行高亮并显示「当前选中」'),
            ('尺寸', '`Width` 380–600 默认 460；`Padding` 20–28 默认 24', '弹层宽与内边距；紧凑同宽不缩放，按宿主比例钳制'),
            ('按钮', '底部「关闭」', 'C19 `ghost` + `lg`，通栏；仅一个按钮，不设确认/取消'),
        ],
        notes=[
            '选项最多 5 项、内容不滚动（规格 §5 布局约束：内容不滚动，最多 5 项）；超过 5 项应改用其他交互或补规格，不得依赖滚动。',
            '选中项点击同样回调 `OnPick`：不要在组件内对当前项做「忽略点击」的判断，否则与 DEMO「点击当前项也关闭并应用」不一致。',
            '徽标文案固定为「当前选中」（11.5px 粗 `primary`、底 `#eaf1ff`、圆角 99、内边距 3×9）；不要改成「默认」或图标。',
            '本弹窗只负责单选不写入配置：`applyDim` 内的日志、Toast（如有）与查询触发与否由控制器决定，组件不触发查询。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`；C01 令牌、C02 图标、C19（底部关闭按钮）、C30（宿主）',
        deny='业务包；查询维度字典 `QUERY_DIMS` 与查询逻辑（由控制器提供选项与处理回调）',
        api_note='附录 A 冻结构造函数 `NewCyChoiceDialog(o CyChoiceOptions) *CyChoiceDialog`；`CyChoiceOptions` 字段按 §5 参数表（`Title/Description/Icon/Options/Value/Width/Padding/OnPick/OnClose`），附录 A 未展开结构体。规格 §5 未具名 setter。',
        state=[
            '无持久状态：选中项由 `Value` 初始化并静态高亮；点击任意选项仅回调 `OnPick(value)`，组件内选中态不变（弹层随后由控制器关闭；若未关闭，仍显示原 `Value` 高亮）。',
            '命中：每个选项行整块为热区（宽撑满、高 54/紧凑 48），实现 `fyne.Tappable`；当前行与未选行都可点、都回调。',
            '渲染顺序：图标块 → 标题 → 说明 → 选项列表（距说明 16）→ 底部按钮区（距列表 26，「关闭」通栏）；内容不滚动。',
            '`Options` 为空时不 panic（列表为空）；超过 5 项仍全部渲染但不承诺单屏可见（调用方保证 1–5 项）。`Width` 钳制 380–600，`Padding` 钳制 20–28。',
            '底板 `cyModalSurface` 实现 `Tappable` 吞点击；选项行点击不穿透至遮罩。',
        ],
        style=[
            '底板白底、圆角 16、内边距 `Padding`（默认 24）；图标块 58×58、圆角 15、底 `#eaf1ff`、图标主色；图标块下边距 18。',
            '选项未选：底 `surface2`、1px `borderStrong`、圆角 10、高 54（紧凑 48）、文字 15px 粗 `text`、左侧图标 20px `text3`；选中：底 `primarySoft`、边 `#a9c3f5`、字 `primary`、图标 `check` 主色、右侧徽标「当前选中」（11.5px 粗 `primary`、底 `#eaf1ff`、圆角 99、内边距 3×9）。',
            '选项间距 10；按下瞬时底色加深一档；底部按钮区上边距 26、按钮通栏高 54（`lg`）。',
            '标题字号与 C32 标题一致（22px 粗）；说明 13px 行高 1.65。',
        ],
        a11y=[
            '选项即语义：文字 + 选中态由「浅蓝底 + 主色文字 + 勾选图标 +『当前选中』徽标」多重编码，不单靠颜色。',
            '选项高 54（紧凑 48）≥44、间距 10，满足触摸目标与间距基线；整行可点，不要求精确点中文字。',
            '标题与说明构成弹窗读屏顺序的前两项；底部「关闭」为唯一按钮，文字即语义。',
        ],
        tests=[
            ('功能', 'Given 3 项 `Value:"recv"` When 布局', '「按接收时间」行为 `primarySoft` 底 + `#a9c3f5` 边 + `primary` 字 + `check` 图标 +「当前选中」徽标；其余行为 `surface2` 底 + `borderStrong` 边；项间距 10'),
            ('交互', 'Given 当前 `recv` When 点击「按打印时间」', '`OnPick("print")` 调用一次；组件不自行关闭、原「接收时间」行仍为高亮'),
            ('交互', 'Given 当前 `recv` When 点击已选中的「按接收时间」', '同样调用 `OnPick("recv")` 一次（与 DEMO 点击当前项也关闭一致）'),
            ('交互', 'Given `OnClose` 已设置 When 点击底部「关闭」', '`OnClose` 调用一次；`OnPick` 不调用；底部按钮为通栏 `lg`（高 54）'),
            ('布局', 'Given `Width:460, Padding:24, Options` 5 项 When 布局于 768 高屏幕', '总高 < 屏高；不出现滚动条；按钮与最后一项间距 26'),
            ('边界', 'Given `Options` 为空 When 构造并布局', '不 panic；仅图标块、标题、说明与「关闭」按钮'),
            ('边界', 'Given `Width:300` / `800`、`Padding:10` / `40` When 构造', '`Width` 钳制 380 / 600；`Padding` 钳制 20 / 28'),
            ('状态', 'Given `Description:""` When 布局', '说明区域不占位；选项列表与标题间距按规则收紧无重叠'),
        ],
        accept=[
            '图标块、标题、说明、选项行（未选 / 当前选中 / 按下）、底部关闭按钮的尺寸与配色逐值符合 §5 C33。',
            '点击任意项（含当前项）调用 `OnPick(value)`；点击「关闭」调用 `OnClose`；组件不自动关闭。',
            '选项 1–5 项不滚动完整显示于两档分辨率；内容超出时不出现组件内滚动条（依赖调用方约束项数）。',
            '不负责查询与维度字典；与 C32 共用 `cyModalSurface`；构造与类型已标注待确认。',
        ],
        tbd=[
            ('构造函数 `NewCyChoiceDialog` 与 `CyChoiceOptions` 未列入附录 A', '按命名规则预留 `NewCyChoiceDialog(o CyChoiceOptions) *CyChoiceDialog`；开发前补录附录 A'),
            ('`ChoiceOption` 未在附录 A 定义', '字段按 §5 参数表：`Value string`、`Label string`'),
            ('无 setter：`Value/Options` 更新方式未冻结', '默认每次打开由控制器重建弹窗实例；如需原地更新，先在附录 A 冻结 `SetValue/SetOptions`'),
            ('`IconTone` 固定为蓝色（primary）为 §5 文字推导，无独立参数', '实现为固定 `primary` 色调常量，不新增参数'),
        ],
        demo='`styles.css` `.dim-modal` / `.dim-opt` / `.dim-opt.active` / `.dim-opt-badge`；`app.js` `openDimPicker` / `applyDim`',
        complexity='中（弹层框复用 + 可点选项行自绘 + 徽标）',
        file_note='`CyChoiceDialog`、`CyChoiceOptions`、`ChoiceOption`、`cyModalSurface` 复用、`cyChoiceRow` 行绘制、`Tappable`',
    ),

    dict(
        id='C34', name='CyCalendarPicker', layer='feedback', file='cy_calendar_picker.go',
        ep='`el-date-picker`（`type="date"` / `value-format="YYYY-MM-DD"` / `clearable`），无原生控件、按 DEMO 42 格触摸日历自绘', priority='P0', interactive=True,
        pos='触摸日历弹层：月份导航 + 星期头（周一起始）+ 42 格日期网格（含跨月灰格可点）+ 今天蓝点 / 选中蓝底 + 底部「今天 / 清空 / 关闭」；用于统计日期（不可清空）、日志查询起止日期（可清空）与操作日志起止日期（可清空）；通过 C28 触发器打开，选定后由控制器写回。',
        base='''cal := ui.NewCyCalendarPicker(ui.CyCalendarOptions{
    Title:    "选择日期",
    Subtitle: "统计信息按所选日期重新计算 · 点击日期即生效",
    Value:    "2026-12-17", // 空串则按 Today 所在月份展示
    Today:    "2026-12-17",
    Clearable: false,       // 统计日期不可清空；查询/操作日志日期为 true
    Width:    440,
    OnSelect: func(date string) { ctrl.applyStatDate(date) },
    OnClear:  func() { ctrl.clearStatDate() },
    OnClose:  func() { ctrl.closeCalendar() },
})''',
        base_note='初始展示月份：`Value` 非空取其年月，否则取 `Today` 的年月；`viewYear/viewMonth` 仅随上/下月按钮切换（跨年回绕），不因点击日期而改写。`Today` 可注入（测试用），默认取运行日。组件不自行关闭：`OnSelect` / `OnClear` 回调后由控制器写字段并 `host.Remove("calendar:<target>")`。',
        typical=[
            ('统计日期（O10，B03 统计信息卡头）', '`Title:"选择日期"`、`Subtitle:"统计信息按所选日期重新计算 · 点击日期即生效"`、`Clearable:false`、`Value:store.statDate`、`Width:440`（Compact 400）；`OnSelect` 写入 `statDate` 并重算统计与 Toast；不显示「清空」'),
            ('日志查询起止日期（B06 查询区）', '`Clearable:true`、`Value` 为 `qFrom` / `qTo`、`Title`/`Subtitle` 按 §2.4.10 目标配置表；选中仅写对应日期字段并同步 C28 触发器，不自动查询；「清空」写入空串'),
            ('操作日志起止日期（B06 操作日志工具栏）', '`Clearable:true`、`Value` 为 `opFrom` / `opTo`；行为同上'),
            ('状态回写', '控制器打开前按目标字段构造/重建；`OnSelect(date)` → 写字段、`trigger.SetValue(date)`、关闭层；`OnClear()` → 写空串、`trigger.SetValue("")`、关闭层；`OnClose()` 仅关闭'),
        ],
        events=[
            ('`OnSelect`', '`func(date string)`', '点击任意日期格（含跨月灰格，按其真实日期）或底部「今天」时同步调用，参数为 `YYYY-MM-DD`；组件不自动关闭。'),
            ('`OnClear`', '`func()`', '`Clearable=true` 时点击底部「清空」调用；组件不自动关闭。'),
            ('`OnClose`', '`func()`', '点击「关闭」、右上 X 时调用；点遮罩由宿主层 `OnDismiss` 转向控制器关闭逻辑。'),
        ],
        methods_extra=[
            ('`SetView(year, month int)`', '切换当前展示年月并重建 42 格（`month` 0–11，跨年回绕）；不改变选中值；签名待冻结【待确认】'),
            ('`Refresh()`', '重算并重绘 42 格（测试与控制器重开时用）；签名随 `widget.BaseWidget`'),
        ],
        custom=[
            ('头部', '`Title` / `Subtitle`', '标题默认「选择日期」18px 粗；副标题 12px `text3`（可空）；头部内边距 15×18、下边距 13、渐变底'),
            ('当前值', '`Value`', '`YYYY-MM-DD` 或空；决定初始展示月份与选中格'),
            ('今日', '`Today`', '`YYYY-MM-DD`，默认运行日；高亮「今天」（`#a9c3f5` 边、`primary` 字、`#f2f7ff` 底、底部 5px 主色圆点）'),
            ('可清空', '`Clearable`', '`true` 时底部显示「清空」按钮；统计日期为 `false`'),
            ('宽度', '`Width`：`380–480`，默认 440', 'Compact 400；由宿主 `cyCenter` 按比例再钳制'),
            ('底部按钮', '`OnSelect` / `OnClear` / `OnClose`', '「今天」ghost（带 `calendar` 图标）、「清空」ghost（仅 `Clearable`）、「关闭」primary；等宽等分、高 48、字号 14.5'),
        ],
        notes=[
            '周首固定为周一：首日偏移 `offset = (Weekday(first) + 6) % 7`，前补上月尾、后补下月头凑满 42 格；星期头顺序「一 二 三 四 五 六 日」，「六」「日」为 `blocked` 红色。',
            '跨月灰格仍可点：点击返回其真实日期（上月/下月）并回调 `OnSelect`，不得禁用或忽略。',
            '选中样式优先于今天样式：选中格为 `primary` 底白字；若选中格恰为今天，则底部圆点改白色。',
            '组件不解析外部业务规则（范围限制、最大可选日期等均无参数）；`OnSelect` 只是回传日期，范围/合法性由控制器判断。',
            '不要在组件内自动关闭弹层；`OnSelect`/`OnClear`/`OnClose` 后由控制器 `host.Remove("calendar:"+target)`。',
            '测试必须注入 `Today`（避免真实日期导致断言随运行日漂移）。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`、`time`；C01 令牌、C02 图标、C19（底部按钮）；只读 `time.Weekday`/`time.Date` 计算',
        deny='业务包；日期格式化/解析的业务语义（统计计算、查询过滤由控制器处理）；C30（宿主）；C28（触发器由控制器协调）',
        api_note='附录 A 冻结构造函数 `NewCyCalendarPicker(o CyCalendarOptions) *CyCalendarPicker`；`CyCalendarOptions` 字段按 §5 参数表（`Title/Subtitle/Value/Today/Clearable/Width/OnSelect/OnClear/OnClose`），附录 A 未展开结构体。`SetView(year, month)` 与 `Refresh()` 见 §5 事件行，签名未列入附录 A。',
        state=[
            '内部视图状态：`viewYear`、`viewMonth`（0–11），由 `Value`（空则 `Today`）解析初始化；上/下月按钮切换并跨年回绕（1 月再上 → 上年 12 月；12 月再下 → 次年 1 月），仅重算 42 格，不改变 `Value`。',
            '42 格计算：取当月 1 日星期（周一=0），`offset=(int(first.Weekday())+6)%7`；格序列 = 上月最后 `offset` 天 + 当月 `daysInMonth` 天 + 下月开头补足至 42 天。',
            '格子状态优先级：按下（底 `#dce9ff`）＞ 选中（`primary` 底 + 白字，覆盖今天）＞ 今天（边 `#a9c3f5`、字 `primary`、底 `#f2f7ff`、底部 5px 圆点，选中时圆点白色）＞ 跨月（底透明、字 `#c2cad6`、常规字重，可点）＞ 普通（`surface2` 底、透明 1px 边、圆角 9、15px 粗）。',
            '命中：每个日期格 `cyDayCell` 实现 `Tappable`，点击回调 `OnSelect(cell.date)`（含跨月）；上/下月按钮 `cyNavBtn` 48×48（Compact 44）；底部按钮为 C19。',
            '渲染顺序：头部（标题/副标题/X）→ 导航区（上/下月按钮 + 居中「YYYY 年 M 月」18px 粗等宽）→ 星期头（高 30）→ 42 格网格（`layout.NewGridLayoutWithColumns(7)`，列间距 6）→ 底栏（`surface2` 底、上边框、内边距 12×18、按钮等分间距 10）。',
            '初始 `MinSize` 约 440×500（宽度 `Width`；高 = 头部 46 + 导航 40 + 星期 52 + 6×(48+6) ≈ 500；Compact：格高 44、导航 44、间距 5 相应收紧）。',
            '`SetView(year, month)`：`month` 归一化到 0–11（`year` 随之进位/借位）并重建 42 格；`Refresh()` 以当前 `Value/Today` 重算后重绘。`Width` 钳制 380–480。',
        ],
        style=[
            '头部：内边距 15×18、下边距 13、渐变底（同 dialog 头 `#f5f9ff→#fff`）；标题 18px 粗，副标题 12px `text3`；X 关闭按钮 44×44 风格。',
            '星期头 12.5px 粗 `text3`、高 30，「六」「日」`blocked` 红；日期格：普通 `surface2` 底、圆角 9、高 48（Compact 44）、15px 粗；跨月透明底 `#c2cad6`；今天 `#a9c3f5` 边 + `primary` 字 + `#f2f7ff` 底 + 底部 5px 主色圆点；选中 `primary` 底白字；按下 `#dce9ff`。',
            '底栏：`surface2` 底、上边框 1px `border`、内边距 12×18、按钮间距 10、等分宽、高 48、字号 14.5；「关闭」为 `primary`。',
            '网格：左右内边距 18、列间距 6、7 等分；整卡不滚动。',
        ],
        a11y=[
            '日期格文字为数字日期本身；今天与选中同时由「边框/底色 + 圆点 + 字色」多重编码，不只靠颜色（今天带圆点与蓝色边，选中为实心主色底白字）。',
            '日期格 48（Compact 44）≥44，导航按钮 48×48（Compact 44）；底部按钮高 48、间距 10，满足触摸目标与间距基线。',
            '月份标题「YYYY 年 M 月」等宽数字 18px 粗，切换后更新；读屏顺序：标题 → 月份 → 上/下月 → 星期头 → 日期格 → 底部按钮。',
            '跨月格用灰色文字 + 常规字重区分于当月（粗体），仍可点，不隐藏、不禁用。',
        ],
        tests=[
            ('功能', 'Given `Value:"2026-12-17", Today:"2026-12-17"`（2026-12-01 为周二）When 布局', '月份标题「2026 年 12 月」；周首「一」；首行 1 格补 11 月 30 日（周一）各 1 天再 12 月 1 日；总 42 格；「17」为选中（主色底白字）且同时今天（白色圆点）'),
            ('功能', 'Given `Value:""`、`Today:"2026-12-17"` When 构造', '初始展示 2026 年 12 月；无选中格；「17」显示今天样式（蓝边、蓝字、底部蓝点）'),
            ('交互', 'Given 展示 2026-12 With `OnSelect` 设置 When 点击跨月灰格「30」（2026-11-30）', '`OnSelect("2026-11-30")` 调用一次；展示月份不变、选中样式不迁移'),
            ('交互', 'Given 展示 2026 年 12 月 When 点击「下月」再点「下月」', '月份依次为 2027 年 1 月、2027 年 2 月（跨年回绕）；`OnSelect` 不调用'),
            ('交互', 'Given `Clearable:true` When 点击「清空」', '`OnClear` 调用一次；`OnSelect` 不调用；`Clearable:false` 时不渲染「清空」按钮'),
            ('交互', 'Given 任意 When 点击底部「今天」', '`OnSelect(Today)` 调用一次，参数等于注入的 `Today`（`"2026-12-17"`）'),
            ('状态', 'Given 展示 2026 年 12 月 When `SetView(2026, 0)`', '月份标题变「2026 年 1 月」并重建 42 格；选中值不变'),
            ('边界', 'Given `SetView(2026, -1)` / `SetView(2026, 12)`', '分别归一化为 2025 年 11 月 / 2026 年 12 月，不 panic'),
            ('布局', 'Given `Width:440` 于 1920×1080；`Width:400` 于 1366×768', '宽 440 / 400；格高 48 / 44；7 列等分、列间距 6 / 5；整卡不出现滚动条'),
            ('边界', 'Given `Value:"not-a-date"` When 构造', '回退为 `Today` 所在月份展示，不 panic'),
        ],
        accept=[
            '周一首列、42 格含跨月灰格可点；今天 / 选中 / 跨月 / 当天圆点规则与 §5 C34 逐条一致；`Today` 注入可测。',
            '月份切换与跨年回绕正确；`SetView` / `Refresh` 生效（签名待确认）。',
            '统计日期（`Clearable:false`）、查询与操作日志日期（`Clearable:true`）两种底部按钮组合正确；按钮高 48 等分。',
            '组件不自动关闭、不修改业务字段；`OnSelect` 只回传 `YYYY-MM-DD`。',
        ],
        tbd=[
            ('`CyCalendarOptions` 未在附录 A 展开；`SetView(year, month)` / `Refresh()` 签名未列入附录 A', '字段按 §5 参数表逐字：`Title/Subtitle/Value/Today/Clearable/Width/OnSelect/OnClear/OnClose`；方法按 `SetView(year, month int)` 预留；开发前补录附录 A'),
            ('`Title` / `Subtitle` 的按 target 配置表（§2.4.10）未在 §5 内联', '组件只接收传入的 `Title/Subtitle`；具体文案由控制器按 §2.4.10 目标配置表提供'),
            ('底部「今天」按钮带 `calendar` 图标、`清空`/`关闭` 无图标，图标名与顺序依据 §5 底部描述', '实现按「今天（ghost + calendar）、清空（ghost，仅 Clearable）、关闭（primary）」固定顺序；如与 DEMO 像素走查不一致，回改规格 §5 描述'),
            ('跨月格选中的视觉保持：§5 未写「点击跨月格后展示月是否跳转」', '按「只回调、不跳月、不改选中」实现（`viewYear/viewMonth` 仅在 `Value` 或 `SetView` 时变化）；如需跳月，评审后补规格'),
        ],
        demo='`styles.css` `.dp` / `.dp-head` / `.dp-nav` / `.dp-week` / `.dp-grid` / `.dp-day` / `.dp-day.today` / `.dp-day.sel` / `.dp-day.other` / `.dp-day.today.sel`；`app.js` `openDatePicker` / `renderCalendar` / `dpPrev` / `dpNext` / `pickDay`',
        complexity='高（42 格日历计算 + 多态格子绘制 + 月份导航 + 三按钮底栏）',
        file_note='`CyCalendarPicker`、`CyCalendarOptions`、`cyCalendar` 容器、`cyDayCell`（多态自绘 + Tappable）、`cyNavBtn`、42 格计算与月份导航、`SetView/Refresh`',
        extra_files=[('ui/cy_calendar_picker_renderer.go', '可选拆分：渲染器、cyDayCell/cyNavBtn/cyCalCloseBtn 绘制（主文件过长拆分）')],
    ),

    dict(
        id='C35', name='CyToastHost', layer='feedback', file='cy_toast_host.go',
        ep='`ElNotification`（`title` / `message` / `type` / `duration` / `position: top-right` / `showClose`）+ 操作按钮插槽（业务扩展）', priority='P0', interactive=True,
        pos='Toast 提示宿主：右上角自上而下堆叠卡片式通知（左侧 4px 状态色条 + 图标 + 标题 + 富文本描述 + 可选操作按钮 + 关闭），承载全应用操作反馈（成功 / 错误 / 警告 / 信息）与「撤销拦截」等可操作提示；对应 DEMO `toast(type,title,desc,action)`。',
        base='''// 根装配时常驻挂载到 C30（仅 Show 一次）
host.Show(ui.OverlayLayer{
    ID: "toasts", Z: ui.ZToast, Mask: false,
    Content: ui.NewCyToastHost(ui.CyToastHostOptions{
        Width: 340, Top: 88, Right: 18, Gap: 10,
        DefaultDuration: 3800, ActionDuration: 6000, MaxVisible: 5,
    }),
})

// 成功提示
toastHost.Show(ui.Toast{
    Type: "success", Title: "设置已保存",
    Desc: "任务数据获取接口参数已更新",
})
// 带操作的提示（撤销拦截）
toastHost.Show(ui.Toast{
    Type: "success", Title: "订单已拦截", Desc: "…",
    Action: &ui.ToastAction{Label: "撤销拦截", OnTapped: func() { ctrl.undoBlock() }},
})''',
        base_note='`Type` 决定图标（`success`→`check`、`error`→`alert`、`warn`→`alert`、`info`→`info`）、图标色与左侧色条（`done` / `blocked` / `priority` / `primary`）。无操作按钮按 `DefaultDuration`（默认 3800ms）自动消失；带操作按钮按 `ActionDuration`（默认 6000ms）；`Toast.Duration>0` 时覆盖。',
        typical=[
            ('普通反馈（3.8s 自动消失）', '`Show(Toast{Type:"success", Title:"…", Desc:"…"})`；可用于保存设置、测试连接、刷新系统信息、重置条件等操作结果（文案见规格 §3.2 与 DEMO `toast()` 调用点）'),
            ('可操作提示（6s）', '`Action:&ToastAction{Label:"撤销拦截", OnTapped: undo}`；点击操作按钮时**先移除卡片再调用** `OnTapped`（确保撤销逻辑执行时提示已消失）'),
            ('手动关闭', '点击卡片右上关闭区 → 立即 `Dismiss(id)`；`Clear()` 清空全部（如退出登录重置时）'),
            ('数量与叠放', '宿主锚定右上角：卡片宽 `Width`、间距 `Gap`、同时可见上限 `MaxVisible`（默认 5）；超出时移除最早一条；`Count()` 返回当前可见条数'),
            ('与模态的层序', 'Toast 层 `Z:150` 位于模态遮罩（z200+）之下：模态打开时 Toast 被遮罩盖住属预期（规格 §6.8 层序规则），不作「必须浮于模态之上」的要求'),
        ],
        events=[
            ('`ToastAction.OnTapped`', '`func()`', '点击 Toast 的操作按钮时触发：先移除该卡片，再同步调用 `OnTapped()`。'),
        ],
        methods_extra=[
            ('`ToastAction{Label string, OnTapped func()}`（类型）', '操作按钮数据：`Label` 为主色文字 13px 粗，`OnTapped` 点击回调；附录 A 注释行给出，未给 `func` 签名实现'),
        ],
        custom=[
            ('宿主参数', '`Width` 300–400 默认 340；`Top` 88；`Right` 18；`Gap` 6–14 默认 10', '卡片宽、右上定位（顶栏 76 + 12）、卡片间距；均 `≥0`（`Top/Right`）'),
            ('时长', '`DefaultDuration` 3800（1500–10000）；`ActionDuration` 6000（3000–15000）', '无操作按钮 / 带操作按钮的自动消失毫秒数'),
            ('可见上限', '`MaxVisible`：`1–8`，默认 5', '超出时移除最早一条（防止溢出屏幕）'),
            ('Toast 单条', '`Toast{Type, Title, Desc, Action, Duration, ID}`', '`Type`：`success / error / warn / info`；`Desc` 支持 `{b}` / `{code}` / `{br}`；`Duration>0` 覆盖默认；`ID` 自动生成或显式指定'),
        ],
        notes=[
            '定时器回调必须 `fyne.CurrentApp().Driver().RunOnMain` 后再增删卡片（`time.AfterFunc` 在独立 goroutine 触发）；过期移除前先确认卡片仍存在（已被手动关闭则跳过）。',
            '操作按钮点击顺序固定为「先移除卡片 → 再 `OnTapped`」，与 DEMO 先 `close` 后 `fn` 一致，不得反过来。',
            '`MaxVisible` 溢出时移除最早一条（FIFO）；被移除的最早条目的定时器到期回调安全忽略。',
            '`Desc` 富文本只支持 `{b}`、`{code}`、`{br}`（与 C32 的 `{b}`/`{br}` 不同，多出等宽片段 `{code}`）；不得写入 HTML 标签。',
            '无默认进场/退场动画（规格明确「无默认动画，不承诺淡出」）；不要在实现中擅自加入位移动画作为验收项。',
            'Toast 卡片文案必须与规格 §3.2 / DEMO 调用点逐字一致（标题、描述、按钮文案）；组件不拼接业务文案。',
        ],
        allow='`fyne.io/fyne/v2`、`canvas`、`layout`、`theme`、`image/color`、`time`；C01 令牌、C02 图标；`fyne.CurrentApp().Driver().RunOnMain`',
        deny='业务包；撤销/保存等业务逻辑（由 `OnTapped` 与控制器处理）；C30 的层序管理（仅作为 `toasts` 层内容）',
        api_note='附录 A 冻结构造函数 `NewCyToastHost(o CyToastHostOptions) *CyToastHost`；`Show(Toast)`、`Dismiss(id string)`、`Clear()`、`Count() int` 仅在附录 A 注释行与 §5「方法」列出，未给 `func` 签名实现；`CyToastHostOptions` 字段按 §5 参数表。`Toast` / `ToastAction` 在附录 A 注释行定义。',
        state=[
            '内部状态：可见卡片有序列表（按加入顺序自上而下）；每条含 `Toast` 数据、生成 `ID`、到期 `time.Timer`/`AfterFunc`。',
            '`Show(t)`：`ID` 为空时自动生成唯一 ID；追加卡片并布局；启动 `AfterFunc(duration)`，`duration = t.Duration>0 ? t.Duration : (t.Action!=nil ? ActionDuration : DefaultDuration)`；若可见数 > `MaxVisible` 移除最早一条（并停止其定时器）。',
            '到期回调：`RunOnMain(func(){ 若卡片仍存在则移除并刷新 })`；若卡片已被 `Dismiss` 或 `Clear` 移除则忽略；`Dismiss`/`Clear` 同时停止对应定时器。',
            '操作按钮点击：定位卡片 → 先从列表移除并刷新 → 再调用 `Action.OnTapped()`（`nil` 安全）；不等待定时器。',
            '布局：宿主锚定右上角（`cyTopRightLayout`：宽 `Width`、高随内容、右上对齐）；卡片纵向排列、间距 `Gap`；宿主非卡片区域不拦截点击（不吞掉卡片之外的触摸）。',
            '`Count()` 返回当前可见卡片数；`Clear()` 移除全部并停止全部定时器；`Width` 钳制 300–400，`Gap` 6–14，`MaxVisible` 1–8，`DefaultDuration` 1500–10000，`ActionDuration` 3000–15000；`Top/Right` 负值按 0。',
        ],
        style=[
            '卡片：白底、1px `border`、圆角 10、内边距 13×14、左侧 4px 状态色条（内嵌高占比圆角色块）；图标 19px 顶部对齐；正文区弹性；关闭区点击热区 ≥32×32（视觉图标 16px、`text3`）。',
            '`Type` 映射：`success` 图标 `check` / 色条与图标 `done`（绿）；`error` 图标 `alert` / `blocked`（红）；`warn` 图标 `alert` / `priority`（琥珀）；`info` 图标 `info` / `primary`（蓝）。',
            '标题 14px 粗 `text`；描述 12.5px `text2`（可含主色、粗体、等宽片段）；操作按钮主色文字 13px 粗、高 32，位于描述下方；卡片宽固定 `Width`、高随内容，描述按词/字符换行。',
            '卡片间距 `Gap`（默认 10）；无阴影、无进出场动画；整栈锚定距顶 `Top`（默认 88）、距右 `Right`（默认 18）。',
        ],
        a11y=[
            '每条 Toast 的读屏语义为「标题 + 描述 + 操作按钮 + 关闭」；图标与色条仅为辅助编码，类型信息由标题/描述文字表达（不得只靠颜色区分成功与错误）。',
            '操作按钮高 32 小于 44：其所在卡片行需提供足够内边距使实际可点热区 ≥44 高，或与关闭区一并保持间距 ≥8；关闭热区 ≥32×32 并按触摸容错外扩，不得与操作按钮重叠。',
            '卡片文字对比度：`text` / `text2` on 白底、主色操作文字 on 白底均 ≥4.5:1；色条仅装饰。',
            '无操作按钮的 Toast 3.8s 自动消失；涉及撤销等关键操作的 Toast 必须带操作按钮（6s）且文案明确（如「撤销拦截」）。',
        ],
        tests=[
            ('功能', 'Given 宿主默认参数 When `Show(Toast{Type:"success", Title:"设置已保存"})`', '`Count()` 返回 1；卡片右上角、宽 340、圆角 10、左侧 4px 绿色条、`check` 图标、标题 14px 粗'),
            ('状态', 'Given `DefaultDuration:3800` When 显示普通 Toast 并推进 3800ms', '卡片被移除，`Count()` 归零；推进 3000ms 时仍存在'),
            ('状态', 'Given 带 `Action` 的 Toast When 推进 3800ms 与 6000ms', '3800ms 时仍存在；6000ms 时移除'),
            ('状态', 'Given 带 `Action` 的 Toast When 点击操作按钮', '卡片立即移除（`Count()` 减 1），随后 `OnTapped` 调用一次；到期后不再有重复回调'),
            ('交互', 'Given 多条 Toast When 点击某条关闭区', '仅该条立即移除，其余保留；其定时器到期后无副作用'),
            ('状态', 'Given `MaxVisible:3` When 连续 `Show` 5 条', '仅保留最新 3 条，最早 2 条被移除；`Count()` 为 3；未被移除条目的顺序自上而下为加入顺序'),
            ('功能', 'Given `Toast.Duration:1500` When 显示', '1500ms 后移除（覆盖默认 3800/6000）'),
            ('功能', 'Given `Toast.Desc:"共 {b}3{/b} 项，单号 {code}PT-2421{/code}{br}已拦截"` When 显示', '「3」粗体、`PT-2421` 等宽、换行显示「已拦截」；不出现字面标记'),
            ('布局', 'Given 5 条 Toast 于 1920×1080；宿主 `Top:88, Right:18, Gap:10`', '卡片纵向堆叠、宽 340、间距 10、右边距 18、顶部起于 88；点击卡片之外区域不拦截下层操作'),
            ('状态', 'Given 有 2 条 Toast When `Clear()`', '两条立即移除；`Count()` 为 0；定时器到期无异常'),
            ('边界', 'Given `Width:200` / `Gap:50` / `MaxVisible:0` When 构造', '`Width` 钳制为 300、`Gap` 钳制为 14、`MaxVisible` 钳制为 1，不 panic'),
        ],
        accept=[
            '卡片结构（白底、圆角 10、1px `border`、内边距 13×14、左侧 4px 色条、图标 19、标题 14px、描述 12.5px、关闭热区 ≥32×32、操作按钮 13px 粗高 32）与 §5 C35 一致。',
            '普通 3800ms / 带操作 6000ms / `Duration` 覆盖、`MaxVisible` FIFO 溢出、`Clear`、`Count` 均正确。',
            '操作按钮「先移除再回调」；过期回调经 `RunOnMain`；手动关闭/清空后定时器无副作用（`-race` 通过）。',
            '右上锚定、宽 340、Top 88、Right 18、Gap 10 与 §6.9 度量一致；无默认动画。',
        ],
        tbd=[
            ('`Show/Dismiss/Clear/Count` 仅在附录 A 注释行与 §5「方法」列出，未给 `func` 签名实现', '按 `Show(Toast)`、`Dismiss(id string)`、`Clear()`、`Count() int` 预留；开发前在附录 A 冻结'),
            ('`CyToastHostOptions` 未在附录 A 展开；`Toast`/`ToastAction` 字段以注释行给出', '`CyToastHostOptions` 字段按 §5 参数表：`Width/Top/Right/Gap/DefaultDuration/ActionDuration/MaxVisible`；`Toast{Type, Title, Desc string; Action *ToastAction; Duration int; ID string}`、`ToastAction{Label string; OnTapped func()}`'),
            ('`Toast{,ID}`「自动生成」规则未写（格式、是否可重复）', '实现以进程内自增 ID（如 `toast-<n>`）生成；`Dismiss(id)` 按精确匹配；重复 ID 视为新卡片加入'),
            ('`Toast.Desc` 支持 `{b}/{code}/{br}`，而 C32 仅 `{b}/{br}`：是否统一富文本解析器未定', '本组件按 §5 C35 支持三种标记；如需与 C32 共用解析器，须先统一规格两处的标记集'),
            ('带操作 Toast 的 `ID` 是否可被调用方用于撤销后主动 `Dismiss`（DEMO 撤销后提示已先移除）', '支持：操作按钮点击已先移除；控制器若需主动关闭可保存 `Show` 前传入的显式 `ID` 后调用 `Dismiss(id)`'),
        ],
        demo='`styles.css` `.toast` / `.toast-stack` / `.toast-title` / `.toast-desc` / `.toast-action` / `.toast-close` / `.toast-success|error|warn|info`；`app.js` `toast()` 与各业务调用点',
        complexity='高（宿主锚定布局 + 多卡片增删 + 定时器主线程回投 + 富文本）',
        file_note='`CyToastHost`、`CyToastHostOptions`、`Toast`、`ToastAction`、`cyToast` 卡片绘制（色条/图标/富文本/操作/关闭）、`cyTopRightLayout`、定时器与 `RunOnMain` 增删',
        extra_files=[('cy_toast_render.go', '可选拆分：`Toast.Desc` 富文本 `{b}/{code}/{br}` 解析与绘制'),
                     ('ui/cy_toast_host_renderer.go', '可选拆分：渲染器与 Toast 卡片/关闭按钮绘制（主文件过长拆分）')],
    ),
]
