package ui

import (
	"image/color"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// C07 CyTopBar 全局顶栏（规格 §5 C07 / 附录 A C07）。

const (
	cyTopBarLogPrefix = "[C07] "

	cyTopBarHeight float32 = 76
	cyTopBarPadX   float32 = 14
	cyTopBarGap    float32 = 10

	cyTopBarSpacerMin float32 = 4

	cyTopBarWideButton    float32 = 48
	cyTopBarRefreshWide   float32 = 46
	cyTopBarCompactButton float32 = 44
	cyTopBarWideIcon      float32 = 21
	cyTopBarCompactIcon   float32 = 19

	cyTopBarActionGapWide    float32 = 8
	cyTopBarActionGapCompact float32 = 6
	// 紧凑档组内间距按 TC-C07-04 与 C20 布局约束（角标溢出 5px、相邻按钮 ≥6px）取 6。
	cyTopBarGroupGap float32 = 6

	cyTopBarCtrlPad      float32 = 4
	cyTopBarCtrlRadius   float32 = 13
	cyTopBarCtrlExtraGap float32 = 2

	cyTopBarSepHeight float32 = 18

	cyTopBarBrandLogoW      float32 = 120
	cyTopBarBrandLogoH      float32 = 42
	cyTopBarBrandLogoRadius float32 = 9
	cyTopBarBrandLogoPadH   float32 = 8
	cyTopBarBrandLogoPadV   float32 = 5
	cyTopBarBrandGap        float32 = 10
	cyTopBarBrandNameSize   float32 = 16
	cyTopBarBrandSubSize    float32 = 11
	cyTopBarBrandTextGap    float32 = 2
	cyTopBarLogoFallbackPx  float32 = 30

	cyTopBarMetaFont      float32 = 12
	cyTopBarMetaDotSize   float32 = 8
	cyTopBarMetaDotGap    float32 = 6
	cyTopBarMetaGap       float32 = 9
	cyTopBarMetaClockGap  float32 = 6
	cyTopBarMetaSepHeight float32 = 18
	cyTopBarClockIconSize float32 = 15

	cyTopBarDefaultSourceTone = "warn"
	cyTopBarDefaultClockText  = "--:--:--"
	cyTopBarDefaultActiveView = "tasks"

	cyTopBarIdxToggle   = 0
	cyTopBarIdxRefresh  = 1
	cyTopBarIdxTasks    = 2
	cyTopBarIdxDevice   = 3
	cyTopBarIdxLogs     = 4
	cyTopBarIdxSettings = 5
	cyTopBarIdxHelp     = 6
	cyTopBarButtonCount = 7

	cyTopBarActionToggle   = "toggle-auto"
	cyTopBarActionResync   = "resync"
	cyTopBarActionTasks    = "view:tasks"
	cyTopBarActionDevice   = "view:device"
	cyTopBarActionLogs     = "goto-logs"
	cyTopBarActionSettings = "view:settings"
	cyTopBarActionHelp     = "help-open"
	cyTopBarActionCheck    = "check-open"
)

var (
	cyTopBarBrandNameColor = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	cyTopBarBrandSubColor  = color.NRGBA{R: 0x7c, G: 0x8a, B: 0xa5, A: 0xff}
	// rgba(255,255,255,.045) 与 rgba(148,163,184,.34)，用于启停组外圈。
	cyTopBarCtrlBg     = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x0b}
	cyTopBarCtrlBorder = color.NRGBA{R: 0x94, G: 0xa3, B: 0xb8, A: 0x57}

	cyTopBarToneOk   = color.NRGBA{R: 0x22, G: 0xc5, B: 0x5e, A: 0xff}
	cyTopBarToneWarn = color.NRGBA{R: 0xf5, G: 0x9e, B: 0x0b, A: 0xff}
	cyTopBarToneErr  = color.NRGBA{R: 0xef, G: 0x44, B: 0x44, A: 0xff}
)

var cyTopBarKnownActions = map[string]struct{}{
	cyTopBarActionToggle:   {},
	cyTopBarActionResync:   {},
	cyTopBarActionTasks:    {},
	cyTopBarActionDevice:   {},
	cyTopBarActionLogs:     {},
	cyTopBarActionSettings: {},
	cyTopBarActionHelp:     {},
	cyTopBarActionCheck:    {},
}

// CyTopBarState 是已冻结的顶栏聚合状态（confirmations C07 / 附录 A）。
type CyTopBarState struct {
	AutoRun     bool
	LastAutoAt  string
	SourceText  string
	SourceTone  string
	PrinterText string
	ActiveView  string
	NavBadge    map[string]int
}

// CyTopBarOptions 是 C07 构造参数（字段与 §5 参数表一致；NavBadge 为任务角标数）。
type CyTopBarOptions struct {
	BrandLogo   fyne.CanvasObject
	BrandName   string
	BrandSub    string
	AutoRun     bool
	LastAutoAt  string
	SourceText  string
	SourceTone  string
	PrinterText string
	ClockText   string
	ActiveView  string
	NavBadge    int
	ShowMeta    bool
	OnAction    func(key string)
}

type cyTopBarSnapshot struct {
	autoRun     bool
	lastAutoAt  string
	sourceText  string
	sourceTone  string
	printerText string
	activeView  string
	tasksBadge  int
}

// CyTopBar 是全局顶栏组件：纯受控，所有交互经 OnAction 抛出。
type CyTopBar struct {
	widget.BaseWidget

	brandLogo   fyne.CanvasObject
	brandName   string
	brandSub    string
	autoRun     bool
	lastAutoAt  string
	sourceText  string
	sourceTone  string
	printerText string
	clockText   string
	activeView  string
	tasksBadge  int
	showMeta    bool
	onAction    func(key string)

	pill    *CyAutoStatusPill
	buttons [cyTopBarButtonCount]*CyIconButton

	// stateRevision / clockRevision 仅用于同包测试验证分段更新与时钟不重建整栏。
	stateRevision uint64
	clockRevision uint64

	rend *cyTopBarRenderer
}

// NewCyTopBar 创建顶栏；零值 Options 回退规格默认值。
func NewCyTopBar(o CyTopBarOptions) *CyTopBar {
	brandName := o.BrandName
	if brandName == "" {
		brandName = cyTr("topbar.title")
	}
	brandSub := o.BrandSub
	if brandSub == "" {
		brandSub = cyTr("topbar.brandSub")
	}
	sourceText := cyTopBarNormalizeSourceText(o.SourceText)
	sourceTone := cyTopBarNormalizeSourceTone(o.SourceTone)
	clockText := o.ClockText
	if clockText == "" {
		clockText = cyTopBarDefaultClockText
	}
	activeView := cyTopBarNormalizeActiveView(o.ActiveView)
	tasksBadge := o.NavBadge
	if tasksBadge < 0 {
		log.Printf("%snegative NavBadge %d, clamped to 0", cyTopBarLogPrefix, tasksBadge)
		tasksBadge = 0
	}

	b := &CyTopBar{
		brandLogo:   o.BrandLogo,
		brandName:   brandName,
		brandSub:    brandSub,
		autoRun:     o.AutoRun,
		lastAutoAt:  o.LastAutoAt,
		sourceText:  sourceText,
		sourceTone:  sourceTone,
		printerText: o.PrinterText,
		clockText:   clockText,
		activeView:  activeView,
		tasksBadge:  tasksBadge,
		showMeta:    o.ShowMeta,
		onAction:    o.OnAction,
	}
	b.ExtendBaseWidget(b)

	b.pill = NewCyAutoStatusPill(CyAutoStatusPillOptions{
		Running:    b.autoRun,
		LastAutoAt: b.lastAutoAt,
		OnTapped: func() {
			b.dispatchAction(cyTopBarActionCheck)
		},
	})
	for i := range cyTopBarButtonCount {
		b.buttons[i] = b.newTopBarButton(i)
	}
	return b
}

func cyTopBarNormalizeSourceText(text string) string {
	if text == "" {
		return cyTr("topbar.unconfigured")
	}
	return text
}

func cyTopBarNormalizeSourceTone(tone string) string {
	switch tone {
	case "":
		return cyTopBarDefaultSourceTone
	case "ok", "warn", "err":
		return tone
	default:
		log.Printf("%sunknown SourceTone %q, fallback to %q", cyTopBarLogPrefix, tone, cyTopBarDefaultSourceTone)
		return cyTopBarDefaultSourceTone
	}
}

func cyTopBarNormalizeActiveView(view string) string {
	switch view {
	case "":
		return cyTopBarDefaultActiveView
	case "tasks", "device", "settings", "logs":
		return view
	default:
		log.Printf("%sunknown ActiveView %q, fallback to %q", cyTopBarLogPrefix, view, cyTopBarDefaultActiveView)
		return cyTopBarDefaultActiveView
	}
}

func cyTopBarToneColor(tone string) color.Color {
	switch tone {
	case "ok":
		return cyTopBarToneOk
	case "err":
		return cyTopBarToneErr
	default:
		return cyTopBarToneWarn
	}
}

func cyTopBarIsKnownAction(action string) bool {
	_, ok := cyTopBarKnownActions[action]
	return ok
}

// dispatchAction 是顶栏唯一动作出口：未知 key 忽略并记调试日志，不产生二次事件。
func (b *CyTopBar) dispatchAction(action string) {
	if !cyTopBarIsKnownAction(action) {
		log.Printf("%sunknown action %q ignored", cyTopBarLogPrefix, action)
		return
	}
	if b.onAction != nil {
		b.onAction(action)
	}
}

func (b *CyTopBar) compact() bool {
	return !b.showMeta
}

func (b *CyTopBar) buttonSize(index int) float32 {
	if b.compact() {
		return cyTopBarCompactButton
	}
	if index == cyTopBarIdxRefresh {
		return cyTopBarRefreshWide
	}
	return cyTopBarWideButton
}

func (b *CyTopBar) iconSize() float32 {
	if b.compact() {
		return cyTopBarCompactIcon
	}
	return cyTopBarWideIcon
}

func cyTopBarActionForIndex(index int) string {
	switch index {
	case cyTopBarIdxToggle:
		return cyTopBarActionToggle
	case cyTopBarIdxRefresh:
		return cyTopBarActionResync
	case cyTopBarIdxTasks:
		return cyTopBarActionTasks
	case cyTopBarIdxDevice:
		return cyTopBarActionDevice
	case cyTopBarIdxLogs:
		return cyTopBarActionLogs
	case cyTopBarIdxSettings:
		return cyTopBarActionSettings
	default:
		return cyTopBarActionHelp
	}
}

func cyTopBarTasksA11yLabel(selected bool, badge int) string {
	detail := ""
	if selected {
		detail = cyTr("topbar.currentPage")
	}
	if badge >= 0 {
		count := cyTr("topbar.pendingCount", badge)
		if detail != "" {
			detail += "，" + count
		} else {
			detail = count
		}
	}
	if detail == "" {
		return cyTr("topbar.tasks")
	}
	return cyTr("topbar.tasksOpen") + detail + "）"
}

func cyTopBarNavA11yLabel(base string, selected bool) string {
	if selected {
		return base + cyTr("topbar.currentPageSuffix")
	}
	return base
}

func (b *CyTopBar) newTopBarButton(index int) *CyIconButton {
	o := CyIconButtonOptions{
		Size:     b.buttonSize(index),
		IconSize: b.iconSize(),
		Badge:    -1,
		OnTapped: func() {
			b.dispatchAction(cyTopBarActionForIndex(index))
		},
	}
	switch index {
	case cyTopBarIdxToggle:
		if b.autoRun {
			o.Icon = "pause"
			o.Kind = "red"
			o.A11yLabel = cyTr("topbar.pause")
		} else {
			o.Icon = "play"
			o.Kind = "green"
			o.A11yLabel = cyTr("topbar.start")
		}
	case cyTopBarIdxRefresh:
		o.Icon = "refresh"
		o.Kind = "blue"
		o.A11yLabel = cyTr("topbar.refresh")
	case cyTopBarIdxTasks:
		selected := b.activeView == "tasks"
		o.Icon = "tasks"
		o.Kind = "task"
		o.Selected = selected
		o.Badge = b.tasksBadge
		o.A11yLabel = cyTopBarTasksA11yLabel(selected, b.tasksBadge)
	case cyTopBarIdxDevice:
		selected := b.activeView == "device"
		o.Icon = "device"
		o.Kind = "plain"
		o.Selected = selected
		o.A11yLabel = cyTopBarNavA11yLabel(cyTr("topbar.device"), selected)
	case cyTopBarIdxLogs:
		selected := b.activeView == "logs"
		o.Icon = "log"
		o.Kind = "plain"
		o.Selected = selected
		o.A11yLabel = cyTopBarNavA11yLabel(cyTr("topbar.logs"), selected)
	case cyTopBarIdxSettings:
		selected := b.activeView == "settings"
		o.Icon = "settings"
		o.Kind = "plain"
		o.Selected = selected
		o.A11yLabel = cyTopBarNavA11yLabel(cyTr("topbar.settings"), selected)
	default:
		o.Icon = "help"
		o.Kind = "help"
		o.A11yLabel = cyTr("topbar.help")
	}
	return NewCyIconButton(o)
}

func (b *CyTopBar) snapshot() cyTopBarSnapshot {
	return cyTopBarSnapshot{
		autoRun:     b.autoRun,
		lastAutoAt:  b.lastAutoAt,
		sourceText:  b.sourceText,
		sourceTone:  b.sourceTone,
		printerText: b.printerText,
		activeView:  b.activeView,
		tasksBadge:  b.tasksBadge,
	}
}

// SetState 一次刷新运行态、来源/打印机摘要、当前页与角标；先比较旧值，仅更新变化段。
func (b *CyTopBar) SetState(s CyTopBarState) {
	tasksBadge := 0
	if s.NavBadge != nil {
		tasksBadge = s.NavBadge["tasks"]
		if tasksBadge < 0 {
			log.Printf("%snegative NavBadge[tasks] %d, clamped to 0", cyTopBarLogPrefix, tasksBadge)
			tasksBadge = 0
		}
	}
	next := cyTopBarSnapshot{
		autoRun:     s.AutoRun,
		lastAutoAt:  s.LastAutoAt,
		sourceText:  cyTopBarNormalizeSourceText(s.SourceText),
		sourceTone:  cyTopBarNormalizeSourceTone(s.SourceTone),
		printerText: s.PrinterText,
		activeView:  cyTopBarNormalizeActiveView(s.ActiveView),
		tasksBadge:  tasksBadge,
	}
	prev := b.snapshot()
	if prev == next {
		return
	}

	b.autoRun = next.autoRun
	b.lastAutoAt = next.lastAutoAt
	b.sourceText = next.sourceText
	b.sourceTone = next.sourceTone
	b.printerText = next.printerText
	b.activeView = next.activeView
	b.tasksBadge = next.tasksBadge
	b.stateRevision++

	// 仅重建发生变化的按钮段（C20 无原地 setter，按确认口径由持有方重建实例）。
	if prev.autoRun != next.autoRun {
		b.buttons[cyTopBarIdxToggle] = b.newTopBarButton(cyTopBarIdxToggle)
	}
	if prev.activeView != next.activeView {
		for _, i := range []int{cyTopBarIdxTasks, cyTopBarIdxDevice, cyTopBarIdxLogs, cyTopBarIdxSettings} {
			b.buttons[i] = b.newTopBarButton(i)
		}
	}
	if prev.tasksBadge != next.tasksBadge {
		b.buttons[cyTopBarIdxTasks] = b.newTopBarButton(cyTopBarIdxTasks)
	}

	if prev.autoRun != next.autoRun || prev.lastAutoAt != next.lastAutoAt {
		b.pill.SetState(b.autoRun, b.lastAutoAt)
	}

	if r := b.rend; r != nil {
		r.rebuildObjects()
		b.Refresh()
	}
}

// SetClockText 仅更新时钟文本，不重建整栏。
func (b *CyTopBar) SetClockText(text string) {
	if text == "" {
		text = cyTopBarDefaultClockText
	}
	if b.clockText == text {
		return
	}
	b.clockText = text
	b.clockRevision++
	if r := b.rend; r != nil && r.clockText != nil {
		r.clockText.Text = text
		r.clockText.Refresh()
	}
}

func cyTopBarLogoUsable(o fyne.CanvasObject) bool {
	if o == nil {
		return false
	}
	if img, ok := o.(*canvas.Image); ok {
		if img.Resource == nil && img.Image == nil {
			return false
		}
	}
	return true
}

// CreateRenderer 创建顶栏渲染器。
func (b *CyTopBar) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	r := &cyTopBarRenderer{bar: b}
	r.bg = canvas.NewLinearGradient(TokenColor(Bar2), TokenColor(Bar), 180)
	r.bottomLine = canvas.NewRectangle(TokenColor(BarLine))

	r.logoSlot = canvas.NewRectangle(TokenColor(Surface))
	r.logoSlot.CornerRadius = cyTopBarBrandLogoRadius
	if cyTopBarLogoUsable(b.brandLogo) {
		r.logoObj = b.brandLogo
	} else {
		r.logoObj = NewCyIcon("printer", cyTopBarLogoFallbackPx, TokenColor(Primary))
	}

	r.brandName = canvas.NewText(b.brandName, cyTopBarBrandNameColor)
	r.brandName.TextSize = cyTopBarBrandNameSize
	r.brandName.TextStyle = fyne.TextStyle{Bold: true}
	r.brandSub = canvas.NewText(b.brandSub, cyTopBarBrandSubColor)
	r.brandSub.TextSize = cyTopBarBrandSubSize

	r.sourceDot = canvas.NewCircle(cyTopBarToneColor(b.sourceTone))
	r.sourceText = canvas.NewText(b.sourceText, TokenColor(BarText))
	r.sourceText.TextSize = cyTopBarMetaFont
	r.metaSep1 = canvas.NewRectangle(TokenColor(BarLine))
	r.printerText = canvas.NewText(b.printerText, TokenColor(BarText))
	r.printerText.TextSize = cyTopBarMetaFont
	r.metaSep2 = canvas.NewRectangle(TokenColor(BarLine))
	r.clockIcon = NewCyIcon("clock", cyTopBarClockIconSize, TokenColor(BarClock))
	r.clockText = canvas.NewText(b.clockText, TokenColor(BarClock))
	r.clockText.TextSize = cyTopBarMetaFont
	r.clockText.TextStyle = fyne.TextStyle{Monospace: true}

	r.ctrlFrame = canvas.NewRectangle(cyTopBarCtrlBg)
	r.ctrlFrame.StrokeColor = cyTopBarCtrlBorder
	r.ctrlFrame.StrokeWidth = 1
	r.ctrlFrame.CornerRadius = cyTopBarCtrlRadius
	for i := range r.groupSeps {
		r.groupSeps[i] = canvas.NewRectangle(TokenColor(BarLine))
	}

	r.rebuildObjects()
	r.applyStyle()
	b.rend = r
	return r
}

type cyTopBarRenderer struct {
	bar      *CyTopBar
	lastSize fyne.Size

	bg         *canvas.LinearGradient
	bottomLine *canvas.Rectangle

	logoSlot  *canvas.Rectangle
	logoObj   fyne.CanvasObject
	brandName *canvas.Text
	brandSub  *canvas.Text

	sourceDot   *canvas.Circle
	sourceText  *canvas.Text
	metaSep1    *canvas.Rectangle
	printerText *canvas.Text
	metaSep2    *canvas.Rectangle
	clockIcon   *CyIcon
	clockText   *canvas.Text

	ctrlFrame *canvas.Rectangle
	groupSeps [3]*canvas.Rectangle

	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyTopBarRenderer)(nil)

func (r *cyTopBarRenderer) rebuildObjects() {
	b := r.bar
	objs := make([]fyne.CanvasObject, 0, 25)
	objs = append(objs, r.bg, r.bottomLine, r.logoSlot)
	if r.logoObj != nil {
		objs = append(objs, r.logoObj)
	}
	objs = append(objs, r.brandName, r.brandSub)
	if b.pill != nil {
		objs = append(objs, b.pill)
	}
	objs = append(objs, r.sourceDot, r.sourceText, r.metaSep1, r.printerText, r.metaSep2, r.clockIcon, r.clockText)
	objs = append(objs, r.ctrlFrame)
	for _, btn := range b.buttons {
		if btn != nil {
			objs = append(objs, btn)
		}
	}
	for _, sep := range r.groupSeps {
		if sep != nil {
			objs = append(objs, sep)
		}
	}
	r.objects = objs
}

func (r *cyTopBarRenderer) applyStyle() {
	b := r.bar
	r.bg.StartColor = TokenColor(Bar2)
	r.bg.EndColor = TokenColor(Bar)
	r.bg.Angle = 180
	r.bottomLine.FillColor = TokenColor(BarLine)

	r.logoSlot.FillColor = TokenColor(Surface)
	r.logoSlot.CornerRadius = cyTopBarBrandLogoRadius

	r.brandName.Text = b.brandName
	r.brandName.Color = cyTopBarBrandNameColor
	r.brandName.TextSize = cyTopBarBrandNameSize
	r.brandName.TextStyle = fyne.TextStyle{Bold: true}
	r.brandSub.Text = b.brandSub
	r.brandSub.Color = cyTopBarBrandSubColor
	r.brandSub.TextSize = cyTopBarBrandSubSize

	r.sourceDot.FillColor = cyTopBarToneColor(b.sourceTone)
	r.sourceText.Text = b.sourceText
	r.sourceText.Color = TokenColor(BarText)
	r.sourceText.TextSize = cyTopBarMetaFont
	r.metaSep1.FillColor = TokenColor(BarLine)
	r.printerText.Text = b.printerText
	r.printerText.Color = TokenColor(BarText)
	r.printerText.TextSize = cyTopBarMetaFont
	r.metaSep2.FillColor = TokenColor(BarLine)
	r.clockIcon.SetColor(TokenColor(BarClock))
	r.clockIcon.SetSize(cyTopBarClockIconSize)
	r.clockText.Text = b.clockText
	r.clockText.Color = TokenColor(BarClock)
	r.clockText.TextSize = cyTopBarMetaFont
	r.clockText.TextStyle = fyne.TextStyle{Monospace: true}

	r.ctrlFrame.FillColor = cyTopBarCtrlBg
	r.ctrlFrame.StrokeColor = cyTopBarCtrlBorder
	r.ctrlFrame.StrokeWidth = 1
	r.ctrlFrame.CornerRadius = cyTopBarCtrlRadius
	for _, sep := range r.groupSeps {
		if sep != nil {
			sep.FillColor = TokenColor(BarLine)
		}
	}
	r.applyVisibility()
}

func (r *cyTopBarRenderer) applyVisibility() {
	if r.bar.showMeta {
		r.brandSub.Show()
		r.sourceDot.Show()
		r.sourceText.Show()
		r.metaSep1.Show()
		r.printerText.Show()
		r.metaSep2.Show()
		r.clockIcon.Show()
		r.clockText.Show()
	} else {
		r.brandSub.Hide()
		r.sourceDot.Hide()
		r.sourceText.Hide()
		r.metaSep1.Hide()
		r.printerText.Hide()
		r.metaSep2.Hide()
		r.clockIcon.Hide()
		r.clockText.Hide()
	}
}

func (r *cyTopBarRenderer) Refresh() {
	r.applyStyle()
	r.bg.Refresh()
	r.bottomLine.Refresh()
	r.logoSlot.Refresh()
	if r.logoObj != nil {
		r.logoObj.Refresh()
	}
	r.brandName.Refresh()
	r.brandSub.Refresh()
	r.sourceDot.Refresh()
	r.sourceText.Refresh()
	r.metaSep1.Refresh()
	r.printerText.Refresh()
	r.metaSep2.Refresh()
	r.clockIcon.Refresh()
	r.clockText.Refresh()
	r.ctrlFrame.Refresh()
	for _, sep := range r.groupSeps {
		if sep != nil {
			sep.Refresh()
		}
	}
	if r.bar.pill != nil {
		r.bar.pill.Refresh()
	}
	for _, btn := range r.bar.buttons {
		if btn != nil {
			btn.Refresh()
		}
	}
	if r.lastSize.Width > 0 || r.lastSize.Height > 0 {
		r.Layout(r.lastSize)
	}
}

func (r *cyTopBarRenderer) brandWidth() float32 {
	b := r.bar
	nameW := fyne.MeasureText(b.brandName, cyTopBarBrandNameSize, fyne.TextStyle{Bold: true}).Width
	textW := nameW
	if b.showMeta {
		subW := fyne.MeasureText(b.brandSub, cyTopBarBrandSubSize, fyne.TextStyle{}).Width
		if subW > textW {
			textW = subW
		}
	}
	return cyTopBarBrandLogoW + cyTopBarBrandGap + textW
}

func (r *cyTopBarRenderer) metaWidth() float32 {
	b := r.bar
	sw := fyne.MeasureText(b.sourceText, cyTopBarMetaFont, fyne.TextStyle{}).Width
	pw := fyne.MeasureText(b.printerText, cyTopBarMetaFont, fyne.TextStyle{}).Width
	cw := fyne.MeasureText(b.clockText, cyTopBarMetaFont, fyne.TextStyle{Monospace: true}).Width
	return cyTopBarMetaDotSize + cyTopBarMetaDotGap + sw +
		cyTopBarMetaGap + 1 + cyTopBarMetaGap + pw +
		cyTopBarMetaGap + 1 + cyTopBarMetaGap +
		cyTopBarClockIconSize + cyTopBarMetaClockGap + cw
}

func (r *cyTopBarRenderer) actionGap() float32 {
	if r.bar.compact() {
		return cyTopBarActionGapCompact
	}
	return cyTopBarActionGapWide
}

func (r *cyTopBarRenderer) actionsWidth() float32 {
	b := r.bar
	gap := r.actionGap()
	ctrl := b.buttonSize(cyTopBarIdxToggle) + 2*cyTopBarCtrlPad
	w := ctrl + cyTopBarCtrlExtraGap + gap
	w += 1 + gap
	w += b.buttonSize(cyTopBarIdxRefresh) + cyTopBarGroupGap + b.buttonSize(cyTopBarIdxTasks) + gap
	w += 1 + gap
	w += b.buttonSize(cyTopBarIdxDevice) + cyTopBarGroupGap + b.buttonSize(cyTopBarIdxLogs) + gap
	w += 1 + gap
	w += b.buttonSize(cyTopBarIdxSettings) + cyTopBarGroupGap + b.buttonSize(cyTopBarIdxHelp)
	return w
}

func (r *cyTopBarRenderer) MinSize() fyne.Size {
	b := r.bar
	brandW := r.brandWidth()
	pillW := float32(0)
	if b.pill != nil {
		pillW = b.pill.MinSize().Width
	}
	w := 2*cyTopBarPadX + brandW + cyTopBarGap + pillW + cyTopBarGap + cyTopBarSpacerMin + cyTopBarGap + r.actionsWidth()
	if b.showMeta {
		w += r.metaWidth() + cyTopBarGap
	}
	return fyne.NewSize(w, cyTopBarHeight)
}

func cyTopBarPlaceButton(btn *CyIconButton, x, y, size float32) {
	if btn == nil {
		return
	}
	btn.Move(fyne.NewPos(x, y))
	btn.Resize(fyne.NewSize(size, size))
}

func cyTopBarPlaceVerticalSep(sep *canvas.Rectangle, x, height float32) {
	if sep == nil {
		return
	}
	sep.Move(fyne.NewPos(x, (height-cyTopBarSepHeight)/2))
	sep.Resize(fyne.NewSize(1, cyTopBarSepHeight))
}

func (r *cyTopBarRenderer) Layout(size fyne.Size) {
	r.lastSize = size
	b := r.bar
	w := size.Width
	h := size.Height
	if w < 0 {
		w = 0
	}
	if h <= 0 {
		h = cyTopBarHeight
	}

	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(fyne.NewSize(w, h))
	r.bottomLine.Move(fyne.NewPos(0, h-1))
	r.bottomLine.Resize(fyne.NewSize(w, 1))

	// 品牌区：logo 120×42 白底圆角，右侧品牌名 16px 粗白 + 副标题 11px。
	logoX := cyTopBarPadX
	logoY := (h - cyTopBarBrandLogoH) / 2
	r.logoSlot.Move(fyne.NewPos(logoX, logoY))
	r.logoSlot.Resize(fyne.NewSize(cyTopBarBrandLogoW, cyTopBarBrandLogoH))
	if r.logoObj != nil {
		innerW := cyTopBarBrandLogoW - 2*cyTopBarBrandLogoPadH
		innerH := cyTopBarBrandLogoH - 2*cyTopBarBrandLogoPadV
		m := r.logoObj.MinSize()
		lw, lh := m.Width, m.Height
		if lw <= 0 || lh <= 0 {
			lw, lh = innerW, innerH
		}
		if lw > innerW {
			lw = innerW
		}
		if lh > innerH {
			lh = innerH
		}
		if lw < 0 {
			lw = 0
		}
		if lh < 0 {
			lh = 0
		}
		r.logoObj.Resize(fyne.NewSize(lw, lh))
		r.logoObj.Move(fyne.NewPos(logoX+(cyTopBarBrandLogoW-lw)/2, logoY+(cyTopBarBrandLogoH-lh)/2))
	}
	nameSize := fyne.MeasureText(b.brandName, cyTopBarBrandNameSize, fyne.TextStyle{Bold: true})
	subSize := fyne.MeasureText(b.brandSub, cyTopBarBrandSubSize, fyne.TextStyle{})
	textX := logoX + cyTopBarBrandLogoW + cyTopBarBrandGap
	blockH := nameSize.Height
	if b.showMeta {
		blockH += cyTopBarBrandTextGap + subSize.Height
	}
	textY := (h - blockH) / 2
	r.brandName.Move(fyne.NewPos(textX, textY))
	r.brandName.Resize(nameSize)
	r.brandSub.Move(fyne.NewPos(textX, textY+nameSize.Height+cyTopBarBrandTextGap))
	r.brandSub.Resize(subSize)
	brandW := r.brandWidth()

	// 状态胶囊：与品牌区间距 10px，固定内容宽，不可压缩。
	if b.pill != nil {
		pillSize := b.pill.MinSize()
		pillX := cyTopBarPadX + brandW + cyTopBarGap
		b.pill.Move(fyne.NewPos(pillX, (h-pillSize.Height)/2))
		b.pill.Resize(pillSize)
	}

	// 操作区：右对齐 + 四组布局。
	gap := r.actionGap()
	actionsW := r.actionsWidth()
	actionsX := w - cyTopBarPadX - actionsW
	x := actionsX

	s0 := b.buttonSize(cyTopBarIdxToggle)
	frameW := s0 + 2*cyTopBarCtrlPad
	r.ctrlFrame.Move(fyne.NewPos(x, (h-frameW)/2))
	r.ctrlFrame.Resize(fyne.NewSize(frameW, frameW))
	cyTopBarPlaceButton(b.buttons[cyTopBarIdxToggle], x+cyTopBarCtrlPad, (h-s0)/2, s0)
	x += frameW + cyTopBarCtrlExtraGap + gap

	cyTopBarPlaceVerticalSep(r.groupSeps[0], x, h)
	x += 1 + gap
	x = cyTopBarPlaceActionGroup(b, []int{cyTopBarIdxRefresh, cyTopBarIdxTasks}, x, h)
	x += gap
	cyTopBarPlaceVerticalSep(r.groupSeps[1], x, h)
	x += 1 + gap
	x = cyTopBarPlaceActionGroup(b, []int{cyTopBarIdxDevice, cyTopBarIdxLogs}, x, h)
	x += gap
	cyTopBarPlaceVerticalSep(r.groupSeps[2], x, h)
	x += 1 + gap
	cyTopBarPlaceActionGroup(b, []int{cyTopBarIdxSettings, cyTopBarIdxHelp}, x, h)

	// 元信息区（仅 Wide）：数据源状态点+文字、打印机与纸张、时钟。
	if b.showMeta {
		metaW := r.metaWidth()
		metaX := actionsX - cyTopBarGap - metaW
		if metaX < 0 {
			metaX = 0
		}
		mx := metaX
		r.sourceDot.Move(fyne.NewPos(mx, (h-cyTopBarMetaDotSize)/2))
		r.sourceDot.Resize(fyne.NewSize(cyTopBarMetaDotSize, cyTopBarMetaDotSize))
		mx += cyTopBarMetaDotSize + cyTopBarMetaDotGap
		sw := fyne.MeasureText(b.sourceText, cyTopBarMetaFont, fyne.TextStyle{})
		r.sourceText.Move(fyne.NewPos(mx, (h-sw.Height)/2))
		r.sourceText.Resize(sw)
		mx += sw.Width + cyTopBarMetaGap
		cyTopBarPlaceMetaSep(r.metaSep1, mx, h)
		mx += 1 + cyTopBarMetaGap
		pw := fyne.MeasureText(b.printerText, cyTopBarMetaFont, fyne.TextStyle{})
		r.printerText.Move(fyne.NewPos(mx, (h-pw.Height)/2))
		r.printerText.Resize(pw)
		mx += pw.Width + cyTopBarMetaGap
		cyTopBarPlaceMetaSep(r.metaSep2, mx, h)
		mx += 1 + cyTopBarMetaGap
		r.clockIcon.Resize(fyne.NewSize(cyTopBarClockIconSize, cyTopBarClockIconSize))
		r.clockIcon.Move(fyne.NewPos(mx, (h-cyTopBarClockIconSize)/2))
		mx += cyTopBarClockIconSize + cyTopBarMetaClockGap
		cw := fyne.MeasureText(b.clockText, cyTopBarMetaFont, fyne.TextStyle{Monospace: true})
		r.clockText.Move(fyne.NewPos(mx, (h-cw.Height)/2))
		r.clockText.Resize(cw)
	}
}

func cyTopBarPlaceMetaSep(sep *canvas.Rectangle, x, height float32) {
	if sep == nil {
		return
	}
	sep.Move(fyne.NewPos(x, (height-cyTopBarMetaSepHeight)/2))
	sep.Resize(fyne.NewSize(1, cyTopBarMetaSepHeight))
}

func cyTopBarPlaceActionGroup(b *CyTopBar, indices []int, x, h float32) float32 {
	for j, idx := range indices {
		s := b.buttonSize(idx)
		cyTopBarPlaceButton(b.buttons[idx], x, (h-s)/2, s)
		x += s
		if j < len(indices)-1 {
			x += cyTopBarGroupGap
		}
	}
	return x
}

func (r *cyTopBarRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *cyTopBarRenderer) Destroy() {}
