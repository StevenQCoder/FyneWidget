package ui

import (
	"image/color"
	"log"
	"math"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// C32 CyConfirmDialog 二次确认 / 通知弹窗（规格 §5 C32 / 附录 A C32）。
//
// 图标块 + 标题 + 富文本动作说明（Intro）+ 描述（Message）+ 键值清单（boxed Rows）
// + 提示条 + 双按钮（或通知态单按钮）。组件无内部状态、无 setter，不持有业务状态，
// 交互只通过 OnConfirm / OnCancel 回调向外抛出，不自行关闭弹层。

const (
	cyConfirmLogPrefix      = "[C32] "
	cyConfirmDefaultWidth   = float32(520)
	cyConfirmMinWidth       = float32(480)
	cyConfirmMaxWidth       = float32(640)
	cyConfirmDefaultPadding = float32(28)
	cyConfirmMinPadding     = float32(20)
	cyConfirmMaxPadding     = float32(32)
	cyConfirmRadius         = float32(16)

	cyConfirmIconBlockSize   = float32(58)
	cyConfirmIconBlockRadius = float32(15)
	cyConfirmIconSize        = float32(30)

	cyConfirmTitleSize = float32(22)

	cyConfirmIntroBaseSize  = float32(14)
	cyConfirmIntroBoldSize  = float32(15.5)
	cyConfirmIntroPadV      = float32(10)
	cyConfirmIntroPadH      = float32(12)
	cyConfirmIntroLineRatio = float32(1.6)

	cyConfirmMessageSize      = float32(15)
	cyConfirmMessageLineRatio = float32(1.75)

	cyConfirmTipSize      = float32(12.5)
	cyConfirmTipPadV      = float32(9)
	cyConfirmTipPadH      = float32(12)
	cyConfirmTipIconSize  = float32(16)
	cyConfirmTipIconGap   = float32(8)
	cyConfirmTipLineRatio = float32(1.6)

	cyConfirmRowsPadV     = float32(6)
	cyConfirmRowsPadH     = float32(12)
	cyConfirmRowsRadius   = float32(9)
	cyConfirmRowsGap      = float32(12)
	cyConfirmLabelSize    = float32(13)
	cyConfirmValueSize    = float32(13.5)
	cyConfirmValueLineGap = float32(3)

	cyConfirmIconGap        = float32(18)
	cyConfirmIconGapWide    = float32(16)
	cyConfirmDescGap        = float32(10)
	cyConfirmSectionGap     = float32(10)
	cyConfirmTipGap         = float32(9)
	cyConfirmActionsGap     = float32(26)
	cyConfirmActionsGapWide = float32(18)
	cyConfirmActionsGapBtn  = float32(12)
	cyConfirmButtonHeight   = float32(54)
	cyConfirmWidePadding    = float32(22)
)

// 组件私有色值，均来自规格 §5 C32 参数表。
var (
	cyConfirmTipInfoBorder = color.NRGBA{R: 0xc9, G: 0xdb, B: 0xfb, A: 0xff}
	cyConfirmTipWarnBorder = color.NRGBA{R: 0xf5, G: 0xdf, B: 0xae, A: 0xff}
	cyConfirmTipWarnText   = color.NRGBA{R: 0xa3, G: 0x65, B: 0x0b, A: 0xff}
)

// CyConfirmDialogOptions 是 CyConfirmDialog 的构造参数（字段与规格 §5 C32 参数表、附录 A 一致）。
type CyConfirmDialogOptions struct {
	Icon          string
	IconTone      string // danger / primary / success（只接受三值，不设 "err" 别名）
	Title         string
	Intro         string
	IntroTone     string // default / danger / success
	Message       string
	Rows          []KVRow
	Tip           string // 单 Tip；多条提示由控制器合并
	TipTone       string // info / warn
	ConfirmText   string
	ConfirmKind   string // primary / danger
	ShowConfirm   bool
	CancelText    string
	Width         float32
	Padding       float32
	MaxDescHeight float32
	MaskClosable  bool
	OnConfirm     func()
	OnCancel      func()
}

// CyConfirmDialog 二次确认 / 通知弹窗（无 setter，重建实例或 Refresh 更新）。
type CyConfirmDialog struct {
	widget.BaseWidget

	icon          string
	iconTone      string
	title         string
	intro         string
	introTone     string
	message       string
	rows          []KVRow
	tip           string
	tipTone       string
	confirmText   string
	confirmKind   string
	showConfirm   bool
	cancelText    string
	width         float32
	padding       float32
	maxDescHeight float32
	maskClosable  bool
	onConfirm     func()
	onCancel      func()

	content *cyConfirmBody
	surface *cyModalSurface
	rend    *cyConfirmDialogRenderer
}

// NewCyConfirmDialog 构造二次确认 / 通知弹窗；越界枚举回退默认值并记调试日志。
func NewCyConfirmDialog(o CyConfirmDialogOptions) *CyConfirmDialog {
	o = cyConfirmResolveOptions(o)
	d := &CyConfirmDialog{
		icon:          o.Icon,
		iconTone:      o.IconTone,
		title:         o.Title,
		intro:         o.Intro,
		introTone:     o.IntroTone,
		message:       o.Message,
		rows:          o.Rows,
		tip:           o.Tip,
		tipTone:       o.TipTone,
		confirmText:   o.ConfirmText,
		confirmKind:   o.ConfirmKind,
		showConfirm:   o.ShowConfirm,
		cancelText:    o.CancelText,
		width:         o.Width,
		padding:       o.Padding,
		maxDescHeight: o.MaxDescHeight,
		maskClosable:  o.MaskClosable,
		onConfirm:     o.OnConfirm,
		onCancel:      o.OnCancel,
	}
	d.content = newCyConfirmBody(d)
	d.ExtendBaseWidget(d)
	return d
}

func cyConfirmResolveOptions(o CyConfirmDialogOptions) CyConfirmDialogOptions {
	// Icon：默认 alert；未知图标按 C02 规则回退 info 并记日志。
	if o.Icon == "" {
		o.Icon = "alert"
	} else if !cyIsIconName(o.Icon) {
		log.Printf("%sunknown Icon %q, fallback to %q", cyConfirmLogPrefix, o.Icon, "info")
		o.Icon = "info"
	}

	// IconTone：只接受 danger / primary / success，越界回退 danger（不设 "err" 别名）。
	switch o.IconTone {
	case "":
		o.IconTone = "danger"
	case "danger", "primary", "success":
	default:
		log.Printf("%sunknown IconTone %q, fallback to %q", cyConfirmLogPrefix, o.IconTone, "danger")
		o.IconTone = "danger"
	}

	// IntroTone：default / danger / success，越界回退 default。
	switch o.IntroTone {
	case "":
		o.IntroTone = "default"
	case "default", "danger", "success":
	default:
		log.Printf("%sunknown IntroTone %q, fallback to %q", cyConfirmLogPrefix, o.IntroTone, "default")
		o.IntroTone = "default"
	}

	// TipTone：info / warn，越界回退 info。
	switch o.TipTone {
	case "":
		o.TipTone = "info"
	case "info", "warn":
	default:
		log.Printf("%sunknown TipTone %q, fallback to %q", cyConfirmLogPrefix, o.TipTone, "info")
		o.TipTone = "info"
	}

	// ConfirmKind：primary / danger，越界回退 primary。
	switch o.ConfirmKind {
	case "":
		o.ConfirmKind = "primary"
	case "primary", "danger":
	default:
		log.Printf("%sunknown ConfirmKind %q, fallback to %q", cyConfirmLogPrefix, o.ConfirmKind, "primary")
		o.ConfirmKind = "primary"
	}

	if o.ConfirmText == "" {
		o.ConfirmText = "确认"
	}
	if o.CancelText == "" {
		o.CancelText = "取消"
	}

	// Width：默认 520，钳制 480–640。
	switch {
	case o.Width == 0:
		o.Width = cyConfirmDefaultWidth
	case math.IsNaN(float64(o.Width)) || math.IsInf(float64(o.Width), 0):
		log.Printf("%sinvalid Width=%v, fallback to %.0f", cyConfirmLogPrefix, o.Width, cyConfirmDefaultWidth)
		o.Width = cyConfirmDefaultWidth
	case o.Width < cyConfirmMinWidth:
		log.Printf("%sWidth=%v below minimum %.0f, clamped", cyConfirmLogPrefix, o.Width, cyConfirmMinWidth)
		o.Width = cyConfirmMinWidth
	case o.Width > cyConfirmMaxWidth:
		log.Printf("%sWidth=%v above maximum %.0f, clamped", cyConfirmLogPrefix, o.Width, cyConfirmMaxWidth)
		o.Width = cyConfirmMaxWidth
	}

	// Padding：默认 28，钳制 20–32。
	switch {
	case o.Padding == 0:
		o.Padding = cyConfirmDefaultPadding
	case math.IsNaN(float64(o.Padding)) || math.IsInf(float64(o.Padding), 0):
		log.Printf("%sinvalid Padding=%v, fallback to %.0f", cyConfirmLogPrefix, o.Padding, cyConfirmDefaultPadding)
		o.Padding = cyConfirmDefaultPadding
	case o.Padding < cyConfirmMinPadding:
		log.Printf("%sPadding=%v below minimum %.0f, clamped", cyConfirmLogPrefix, o.Padding, cyConfirmMinPadding)
		o.Padding = cyConfirmMinPadding
	case o.Padding > cyConfirmMaxPadding:
		log.Printf("%sPadding=%v above maximum %.0f, clamped", cyConfirmLogPrefix, o.Padding, cyConfirmMaxPadding)
		o.Padding = cyConfirmMaxPadding
	}

	if math.IsNaN(float64(o.MaxDescHeight)) || o.MaxDescHeight < 0 {
		log.Printf("%sinvalid MaxDescHeight=%v, fallback to 0 (auto)", cyConfirmLogPrefix, o.MaxDescHeight)
		o.MaxDescHeight = 0
	}
	return o
}

func (d *CyConfirmDialog) CreateRenderer() fyne.WidgetRenderer {
	d.ExtendBaseWidget(d)
	if d.surface == nil {
		p := d.padding
		d.surface = newCyModalSurface(d.content, d.width, [4]float32{p, p, p, p})
	}
	r := &cyConfirmDialogRenderer{
		dialog:  d,
		surface: d.surface,
		objects: []fyne.CanvasObject{d.surface},
	}
	d.rend = r
	return r
}

type cyConfirmDialogRenderer struct {
	dialog  *CyConfirmDialog
	surface *cyModalSurface
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyConfirmDialogRenderer)(nil)

func (r *cyConfirmDialogRenderer) Layout(size fyne.Size) {
	r.surface.Move(fyne.NewPos(0, 0))
	r.surface.Resize(size)
}

func (r *cyConfirmDialogRenderer) MinSize() fyne.Size { return r.surface.MinSize() }

func (r *cyConfirmDialogRenderer) Refresh() { r.surface.Refresh() }

func (r *cyConfirmDialogRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyConfirmDialogRenderer) Destroy()                     {}

// ---------------- 主体内容（垂直堆叠 + 描述区滚动） ----------------

type cyConfirmBody struct {
	widget.BaseWidget

	width float32

	iconBlock *cyConfirmIconBlock
	title     *canvas.Text
	titleW    float32
	titleH    float32

	intro      *cyConfirmRichText
	introPanel *cyConfirmPanel
	message    *cyConfirmRichText
	rowsBox    *cyConfirmRows
	descBlock  *fyne.Container
	descScroll *container.Scroll
	descH      float32
	maxDescH   float32

	tipText  *cyConfirmRichText
	tipPanel *cyConfirmPanel
	tipH     float32

	actions *cyConfirmActions
	actionH float32

	iconH, iconGap, descGap, tipGap, actionsGap float32
	hasDesc, hasTip                             bool
	minSize                                     fyne.Size

	rend *cyConfirmBodyRenderer
}

func newCyConfirmBody(d *CyConfirmDialog) *cyConfirmBody {
	innerW := d.width - 2*d.padding
	if innerW < 0 {
		innerW = 0
	}
	b := &cyConfirmBody{
		width:      innerW,
		iconBlock:  newCyConfirmIconBlock(d.icon, d.iconTone),
		iconH:      cyConfirmIconBlockSize,
		iconGap:    cyConfirmIconGap,
		descGap:    cyConfirmDescGap,
		tipGap:     cyConfirmTipGap,
		actionsGap: cyConfirmActionsGap,
		maxDescH:   d.maxDescHeight,
		actionH:    cyConfirmButtonHeight,
	}
	if d.padding == cyConfirmWidePadding {
		b.iconGap = cyConfirmIconGapWide
		b.actionsGap = cyConfirmActionsGapWide
	}

	// 标题 22px 粗。
	titleText := canvas.NewText(d.title, TokenColor(Text))
	titleText.TextSize = cyConfirmTitleSize
	titleText.TextStyle = fyne.TextStyle{Bold: true}
	titleM := fyne.MeasureText(d.title, cyConfirmTitleSize, fyne.TextStyle{Bold: true})
	b.title = titleText
	b.titleW = titleM.Width
	b.titleH = titleM.Height

	// Intro：底 surface2、1px border、圆角 9、内边距 10×12、14px；粗体段 15.5px。
	if d.intro != "" {
		boldColor := TokenColor(Text)
		switch d.introTone {
		case "danger":
			boldColor = TokenColor(StatusBlocked)
		case "success":
			boldColor = TokenColor(StatusDone)
		}
		avail := innerW - 2*cyConfirmIntroPadH
		if avail < 0 {
			avail = 0
		}
		b.intro = newCyConfirmRichText(d.intro, false, cyConfirmIntroBaseSize, cyConfirmIntroBoldSize,
			TokenColor(Text2), boldColor, cyConfirmIntroBaseSize*cyConfirmIntroLineRatio, avail)
		b.introPanel = newCyConfirmPanel(cyConfirmPanelSpec{
			content:  b.intro,
			contentW: b.intro.width,
			contentH: b.intro.height,
			padV:     cyConfirmIntroPadV,
			padH:     cyConfirmIntroPadH,
			fill:     TokenColor(Surface2),
			border:   TokenColor(Border),
			radius:   9,
		})
	}

	// Message：15px text2 行高 1.75，支持 {b}/{br}。
	if d.message != "" {
		b.message = newCyConfirmRichText(d.message, false, cyConfirmMessageSize, cyConfirmMessageSize,
			TokenColor(Text2), TokenColor(Text2), cyConfirmMessageSize*cyConfirmMessageLineRatio, innerW)
	}

	// Rows：C13 boxed 风格清单。
	if len(d.rows) > 0 {
		b.rowsBox = newCyConfirmRows(d.rows, innerW)
	}

	// 描述区（Intro / Message / Rows 纵向堆叠）统一包入垂直 Scroll。
	var pieces []fyne.CanvasObject
	var descH float32
	appendPiece := func(o fyne.CanvasObject, h float32) {
		if len(pieces) > 0 {
			descH += cyConfirmSectionGap
		}
		pieces = append(pieces, o)
		descH += h
	}
	if b.introPanel != nil {
		appendPiece(b.introPanel, b.introPanel.minSize.Height)
	}
	if b.message != nil {
		appendPiece(b.message, b.message.height)
	}
	if b.rowsBox != nil {
		appendPiece(b.rowsBox, b.rowsBox.height)
	}
	if len(pieces) > 0 {
		b.hasDesc = true
		b.descH = descH
		b.descBlock = container.New(&cyConfirmVStack{gap: cyConfirmSectionGap}, pieces...)
		b.descScroll = container.NewVScroll(b.descBlock)
		b.descScroll.Direction = container.ScrollVerticalOnly
	}

	// Tip：内边距 9×12、圆角 9、12.5px，带 info/alert 图标。
	if d.tip != "" {
		fill, border, textColor, iconName := cyConfirmTipPalette(d.tipTone)
		iconSpace := cyConfirmTipIconSize + cyConfirmTipIconGap
		avail := innerW - 2*cyConfirmTipPadH - iconSpace
		if avail < 0 {
			avail = 0
		}
		b.tipText = newCyConfirmRichText(d.tip, false, cyConfirmTipSize, cyConfirmTipSize,
			textColor, textColor, cyConfirmTipSize*cyConfirmTipLineRatio, avail)
		b.tipPanel = newCyConfirmPanel(cyConfirmPanelSpec{
			content:   b.tipText,
			contentW:  b.tipText.width,
			contentH:  b.tipText.height,
			iconName:  iconName,
			iconSize:  cyConfirmTipIconSize,
			iconGap:   cyConfirmTipIconGap,
			iconColor: textColor,
			padV:      cyConfirmTipPadV,
			padH:      cyConfirmTipPadH,
			fill:      fill,
			border:    border,
			radius:    9,
		})
		b.hasTip = true
		b.tipH = b.tipPanel.minSize.Height
	}

	// 动作区：取消（ghost，通知态改 primary）在左、确认在右，等宽、间距 12、高 54。
	var buttons []*CyButton
	if d.showConfirm {
		cancelBtn := NewCyButton(CyButtonOptions{
			Text: d.cancelText, Kind: "ghost", Size: "lg", A11yLabel: d.cancelText, OnTapped: d.onCancel,
		})
		confirmBtn := NewCyButton(CyButtonOptions{
			Text: d.confirmText, Kind: d.confirmKind, Size: "lg", A11yLabel: d.confirmText, OnTapped: d.onConfirm,
		})
		buttons = append(buttons, cancelBtn, confirmBtn)
	} else {
		// 通知态：仅渲染取消按钮（「知道了」）并改用主按钮样式。
		cancelBtn := NewCyButton(CyButtonOptions{
			Text: d.cancelText, Kind: "primary", Size: "lg", A11yLabel: d.cancelText, OnTapped: d.onCancel,
		})
		buttons = append(buttons, cancelBtn)
	}
	b.actions = newCyConfirmActions(buttons, cyConfirmActionsGapBtn)
	b.actionH = cyConfirmButtonHeight

	// 主体最小高度（MaxDescHeight>0 时限制描述区上限）。
	descMinH := b.descH
	if b.maxDescH > 0 && descMinH > b.maxDescH {
		descMinH = b.maxDescH
	}
	totalH := b.iconH + b.iconGap + b.titleH
	if b.hasDesc {
		totalH += b.descGap + descMinH
	}
	if b.hasTip {
		totalH += b.tipGap + b.tipH
	}
	totalH += b.actionsGap + b.actionH
	b.minSize = fyne.NewSize(innerW, totalH)

	b.ExtendBaseWidget(b)
	return b
}

func (b *cyConfirmBody) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	r := &cyConfirmBodyRenderer{body: b}
	r.objects = []fyne.CanvasObject{b.iconBlock, b.title}
	if b.hasDesc {
		r.objects = append(r.objects, b.descScroll)
	}
	if b.hasTip {
		r.objects = append(r.objects, b.tipPanel)
	}
	r.objects = append(r.objects, b.actions)
	b.rend = r
	return r
}

type cyConfirmBodyRenderer struct {
	body    *cyConfirmBody
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyConfirmBodyRenderer)(nil)

func (r *cyConfirmBodyRenderer) Layout(size fyne.Size) {
	r.body.layout(size)
}

func (r *cyConfirmBodyRenderer) MinSize() fyne.Size { return r.body.minSize }

func (r *cyConfirmBodyRenderer) Refresh() {
	r.body.iconBlock.Refresh()
	r.body.title.Refresh()
	if r.body.hasDesc {
		r.body.descScroll.Refresh()
	}
	if r.body.hasTip {
		r.body.tipPanel.Refresh()
	}
	r.body.actions.Refresh()
}

func (r *cyConfirmBodyRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyConfirmBodyRenderer) Destroy()                     {}

func (b *cyConfirmBody) layout(size fyne.Size) {
	w := size.Width
	if w <= 0 {
		w = b.width
	}
	h := size.Height

	// 顶部：图标块 + 标题（不滚动）。
	y := float32(0)
	b.iconBlock.Move(fyne.NewPos(0, 0))
	b.iconBlock.Resize(fyne.NewSize(b.iconH, b.iconH))
	y += b.iconH + b.iconGap
	b.title.Move(fyne.NewPos(0, y))
	b.title.Resize(fyne.NewSize(b.titleW, b.titleH))
	y += b.titleH

	// 底部固定：Tip（可选）+ 动作区。
	bottomFixed := b.actionsGap + b.actionH
	if b.hasTip {
		bottomFixed += b.tipGap + b.tipH
	}

	descTop := y + b.descGap
	var viewport float32
	if b.hasDesc {
		desired := b.descH
		if b.maxDescH > 0 && desired > b.maxDescH {
			desired = b.maxDescH
		}
		avail := h - descTop - bottomFixed
		viewport = desired
		if viewport > avail {
			viewport = avail
		}
		if viewport < 0 {
			viewport = 0
		}
		b.descScroll.Move(fyne.NewPos(0, descTop))
		b.descScroll.Resize(fyne.NewSize(w, viewport))
	}

	nextY := y
	if b.hasDesc {
		nextY = descTop + viewport
	}
	if b.hasTip {
		tipTop := nextY + b.tipGap
		b.tipPanel.Move(fyne.NewPos(0, tipTop))
		b.tipPanel.Resize(fyne.NewSize(w, b.tipH))
	}

	// 动作区贴底（内容超限时仍保持可见）。
	actionsTop := h - b.actionH
	if actionsTop < 0 {
		actionsTop = 0
	}
	b.actions.Move(fyne.NewPos(0, actionsTop))
	b.actions.Resize(fyne.NewSize(w, b.actionH))
}

// cyConfirmVStack 是带固定间距的纵向堆叠布局。
type cyConfirmVStack struct {
	gap float32
}

var _ fyne.Layout = (*cyConfirmVStack)(nil)

func (l *cyConfirmVStack) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	y := float32(0)
	for _, o := range objects {
		if o == nil {
			continue
		}
		h := o.MinSize().Height
		o.Move(fyne.NewPos(0, y))
		o.Resize(fyne.NewSize(size.Width, h))
		y += h + l.gap
	}
}

func (l *cyConfirmVStack) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var w, h float32
	first := true
	for _, o := range objects {
		if o == nil {
			continue
		}
		m := o.MinSize()
		if m.Width > w {
			w = m.Width
		}
		if !first {
			h += l.gap
		}
		h += m.Height
		first = false
	}
	return fyne.NewSize(w, h)
}

func cyConfirmTipPalette(tone string) (fill, border, textColor color.Color, iconName string) {
	if tone == "warn" {
		return TokenColor(AlertWarnBg), cyConfirmTipWarnBorder, cyConfirmTipWarnText, "alert"
	}
	return TokenColor(PrimarySoft), cyConfirmTipInfoBorder, TokenColor(Primary), "info"
}

// ---------------- 图标块 ----------------

type cyConfirmIconBlock struct {
	widget.BaseWidget
	iconName string
	tone     string
	icon     *CyIcon
	bgColor  color.Color
	fgColor  color.Color
	rend     *cyConfirmIconBlockRenderer
}

func cyConfirmToneColors(tone string) (bg, fg color.Color) {
	switch tone {
	case "primary":
		return TokenColor(PrimarySoft), TokenColor(Primary)
	case "success":
		return TokenColor(StatusDoneBg), TokenColor(StatusDone)
	default:
		return TokenColor(StatusBlockedBg), TokenColor(StatusBlocked)
	}
}

func newCyConfirmIconBlock(iconName, tone string) *cyConfirmIconBlock {
	bg, fg := cyConfirmToneColors(tone)
	b := &cyConfirmIconBlock{
		iconName: iconName,
		tone:     tone,
		bgColor:  bg,
		fgColor:  fg,
		icon:     NewCyIcon(iconName, cyConfirmIconSize, fg),
	}
	b.ExtendBaseWidget(b)
	return b
}

func (b *cyConfirmIconBlock) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	r := &cyConfirmIconBlockRenderer{
		block:   b,
		bg:      canvas.NewRectangle(b.bgColor),
		icon:    b.icon,
		objects: []fyne.CanvasObject{},
	}
	r.bg.CornerRadius = cyConfirmIconBlockRadius
	r.objects = []fyne.CanvasObject{r.bg, r.icon}
	b.rend = r
	r.Refresh()
	return r
}

type cyConfirmIconBlockRenderer struct {
	block   *cyConfirmIconBlock
	bg      *canvas.Rectangle
	icon    *CyIcon
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyConfirmIconBlockRenderer)(nil)

func (r *cyConfirmIconBlockRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	r.icon.Resize(fyne.NewSize(cyConfirmIconSize, cyConfirmIconSize))
	r.icon.Move(fyne.NewPos((size.Width-cyConfirmIconSize)/2, (size.Height-cyConfirmIconSize)/2))
}

func (r *cyConfirmIconBlockRenderer) MinSize() fyne.Size {
	return fyne.NewSize(cyConfirmIconBlockSize, cyConfirmIconBlockSize)
}

func (r *cyConfirmIconBlockRenderer) Refresh() {
	r.bg.FillColor = r.block.bgColor
	r.bg.Refresh()
	r.icon.Refresh()
}

func (r *cyConfirmIconBlockRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyConfirmIconBlockRenderer) Destroy()                     {}

// ---------------- 富文本（{b}…{/b}、{br}） ----------------

type cyConfirmTextRun struct {
	Text   string
	Bold   bool
	Code   bool
	Size   float32
	Color  color.Color
	X, Y   float32
	Width  float32
	Height float32
	Line   int
}

type cyConfirmWrappedRun struct {
	Text  string
	Bold  bool
	Code  bool
	Size  float32
	Width float32
}

type cyConfirmWrappedLine struct {
	Runs  []cyConfirmWrappedRun
	Width float32
}

// cyConfirmRichText 按共享解析器 cyParseRichText（"{b}/{br}" 标记集）绘制富文本：
// 每个格式片段对应一个 canvas.Text，未闭合标记按普通文本处理。
type cyConfirmRichText struct {
	widget.BaseWidget
	text       string
	allowCode  bool
	baseSize   float32
	boldSize   float32
	baseColor  color.Color
	boldColor  color.Color
	lineHeight float32
	maxWidth   float32
	width      float32
	height     float32
	runs       []cyConfirmTextRun
	rend       *cyConfirmRichTextRenderer
}

func newCyConfirmRichText(text string, allowCode bool, baseSize, boldSize float32, baseColor, boldColor color.Color, lineHeight, maxWidth float32) *cyConfirmRichText {
	// 规格 TC-C32-06 约定 `A{b}B{br}C` 中 `B` 为粗体且不显示字面 `{b}`：
	// 对未在行内闭合的 `{b}` 在行尾（`{br}` 前）自动补 `{/b}`，其余未闭合/未知标记仍按
	// 共享解析器规则作为普通文本处理。
	normalized := cyConfirmAutoCloseBold(text)
	rt := &cyConfirmRichText{
		text:       normalized,
		allowCode:  allowCode,
		baseSize:   baseSize,
		boldSize:   boldSize,
		baseColor:  baseColor,
		boldColor:  boldColor,
		lineHeight: lineHeight,
		maxWidth:   maxWidth,
	}
	if maxWidth < 0 {
		maxWidth = 0
	}
	parsed := cyParseRichText(normalized, allowCode)
	var wrapped []cyConfirmWrappedLine
	for _, pl := range parsed {
		wrapped = append(wrapped, cyConfirmWrapRichLine(pl, baseSize, boldSize, maxWidth)...)
	}
	y := float32(0)
	maxLineW := float32(0)
	for li, wl := range wrapped {
		x := float32(0)
		for _, wr := range wl.Runs {
			style := fyne.TextStyle{Bold: wr.Bold, Monospace: wr.Code}
			m := fyne.MeasureText(wr.Text, wr.Size, style)
			col := baseColor
			if wr.Bold {
				col = boldColor
			}
			ry := y + (lineHeight-m.Height)/2
			if ry < y {
				ry = y
			}
			rt.runs = append(rt.runs, cyConfirmTextRun{
				Text: wr.Text, Bold: wr.Bold, Code: wr.Code, Size: wr.Size, Color: col,
				X: x, Y: ry, Width: m.Width, Height: m.Height, Line: li,
			})
			x += m.Width
		}
		if wl.Width > maxLineW {
			maxLineW = wl.Width
		}
		y += lineHeight
	}
	rt.width = maxLineW
	if rt.width > maxWidth {
		rt.width = maxWidth
	}
	rt.height = y
	rt.ExtendBaseWidget(rt)
	return rt
}

// cyConfirmAutoCloseBold 在每行末尾补齐未闭合的 {b} 标记（仅处理 {b}/{/b}，不影响 {br} 分行）。
func cyConfirmAutoCloseBold(text string) string {
	if !strings.Contains(text, "{b}") {
		return text
	}
	parts := strings.Split(text, "{br}")
	for i, part := range parts {
		opens := strings.Count(part, "{b}")
		closes := strings.Count(part, "{/b}")
		if opens > closes {
			parts[i] = part + strings.Repeat("{/b}", opens-closes)
		}
	}
	return strings.Join(parts, "{br}")
}

func cyConfirmWrapRichLine(src cyRichLine, baseSize, boldSize, maxWidth float32) []cyConfirmWrappedLine {
	var out []cyConfirmWrappedLine
	cur := cyConfirmWrappedLine{}
	flush := func() {
		out = append(out, cur)
		cur = cyConfirmWrappedLine{}
	}
	for _, run := range src {
		size := baseSize
		if run.Bold {
			size = boldSize
		}
		style := fyne.TextStyle{Bold: run.Bold, Monospace: run.Code}
		for _, r := range run.Text {
			s := string(r)
			rw := fyne.MeasureText(s, size, style).Width
			if cur.Width+rw > maxWidth && cur.Width > 0 {
				flush()
				if r == ' ' {
					continue
				}
			}
			n := len(cur.Runs)
			if n > 0 {
				last := &cur.Runs[n-1]
				if last.Bold == run.Bold && last.Code == run.Code && last.Size == size {
					last.Text += s
					last.Width += rw
					cur.Width += rw
					continue
				}
			}
			cur.Runs = append(cur.Runs, cyConfirmWrappedRun{Text: s, Bold: run.Bold, Code: run.Code, Size: size, Width: rw})
			cur.Width += rw
		}
	}
	flush()
	return out
}

func (rt *cyConfirmRichText) CreateRenderer() fyne.WidgetRenderer {
	rt.ExtendBaseWidget(rt)
	r := &cyConfirmRichTextRenderer{rich: rt}
	for _, run := range rt.runs {
		t := canvas.NewText(run.Text, run.Color)
		t.TextSize = run.Size
		t.TextStyle = fyne.TextStyle{Bold: run.Bold, Monospace: run.Code}
		r.items = append(r.items, t)
		r.objects = append(r.objects, t)
	}
	rt.rend = r
	r.Refresh()
	return r
}

type cyConfirmRichTextRenderer struct {
	rich    *cyConfirmRichText
	items   []*canvas.Text
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyConfirmRichTextRenderer)(nil)

func (r *cyConfirmRichTextRenderer) Layout(size fyne.Size) {
	for i, t := range r.items {
		run := r.rich.runs[i]
		t.Move(fyne.NewPos(run.X, run.Y))
	}
}

func (r *cyConfirmRichTextRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.rich.width, r.rich.height)
}

func (r *cyConfirmRichTextRenderer) Refresh() {
	for i, t := range r.items {
		run := r.rich.runs[i]
		t.Text = run.Text
		t.Color = run.Color
		t.TextSize = run.Size
		t.Refresh()
	}
}

func (r *cyConfirmRichTextRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyConfirmRichTextRenderer) Destroy()                     {}

// textItems 返回当前渲染出的文本片段（按行、按片段顺序），供同包测试断言。
func (rt *cyConfirmRichText) textItems() []*canvas.Text {
	if rt.rend == nil {
		rt.CreateRenderer()
	}
	return rt.rend.items
}

// plainText 返回去掉格式标记后的纯文本（保留换行），用于测试核对无字面标记。
func (rt *cyConfirmRichText) plainText() string {
	return cyRichPlainText(rt.text, rt.allowCode)
}

// ---------------- 面板（Intro / Tip） ----------------

type cyConfirmPanelSpec struct {
	content   fyne.CanvasObject
	contentW  float32
	contentH  float32
	iconName  string
	iconSize  float32
	iconGap   float32
	iconColor color.Color
	padV      float32
	padH      float32
	fill      color.Color
	border    color.Color
	radius    float32
}

type cyConfirmPanel struct {
	widget.BaseWidget
	content    fyne.CanvasObject
	icon       *CyIcon
	iconSpace  float32
	padV, padH float32
	fill       color.Color
	border     color.Color
	radius     float32
	minSize    fyne.Size
	rend       *cyConfirmPanelRenderer
}

func newCyConfirmPanel(spec cyConfirmPanelSpec) *cyConfirmPanel {
	p := &cyConfirmPanel{
		content: spec.content,
		padV:    spec.padV,
		padH:    spec.padH,
		fill:    spec.fill,
		border:  spec.border,
		radius:  spec.radius,
	}
	if spec.iconName != "" {
		p.icon = NewCyIcon(spec.iconName, spec.iconSize, spec.iconColor)
		p.iconSpace = spec.iconSize + spec.iconGap
	}
	contentH := spec.contentH
	if p.icon != nil && spec.iconSize > contentH {
		contentH = spec.iconSize
	}
	p.minSize = fyne.NewSize(spec.contentW+2*spec.padH+p.iconSpace, contentH+2*spec.padV)
	p.ExtendBaseWidget(p)
	return p
}

func (p *cyConfirmPanel) CreateRenderer() fyne.WidgetRenderer {
	p.ExtendBaseWidget(p)
	r := &cyConfirmPanelRenderer{panel: p}
	r.bg = canvas.NewRectangle(p.fill)
	r.bg.StrokeColor = p.border
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = p.radius
	r.objects = []fyne.CanvasObject{r.bg}
	if p.icon != nil {
		r.objects = append(r.objects, p.icon)
	}
	r.objects = append(r.objects, p.content)
	p.rend = r
	r.Refresh()
	return r
}

type cyConfirmPanelRenderer struct {
	panel   *cyConfirmPanel
	bg      *canvas.Rectangle
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyConfirmPanelRenderer)(nil)

func (r *cyConfirmPanelRenderer) Layout(size fyne.Size) {
	p := r.panel
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	x := p.padH
	if p.icon != nil {
		iconSize := p.icon.size
		p.icon.Resize(fyne.NewSize(iconSize, iconSize))
		p.icon.Move(fyne.NewPos(p.padH, p.padV+1))
		x += p.iconSpace
	}
	w := size.Width - p.padH - x
	if w < 0 {
		w = 0
	}
	h := size.Height - 2*p.padV
	if h < 0 {
		h = 0
	}
	p.content.Move(fyne.NewPos(x, p.padV))
	p.content.Resize(fyne.NewSize(w, h))
}

func (r *cyConfirmPanelRenderer) MinSize() fyne.Size { return r.panel.minSize }

func (r *cyConfirmPanelRenderer) Refresh() {
	p := r.panel
	r.bg.FillColor = p.fill
	r.bg.StrokeColor = p.border
	r.bg.Refresh()
	if p.icon != nil {
		p.icon.Refresh()
	}
	p.content.Refresh()
}

func (r *cyConfirmPanelRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyConfirmPanelRenderer) Destroy()                     {}

// ---------------- boxed 键值清单（C13 风格） ----------------

type cyConfirmRows struct {
	widget.BaseWidget
	rows        []KVRow
	width       float32
	rowHeights  []float32
	labelWidths []float32
	valueLines  [][]string
	valueWidths [][]float32
	labelTextH  float32
	valueTextH  float32
	valueLineH  float32
	height      float32
	rend        *cyConfirmRowsRenderer
}

func newCyConfirmRows(rows []KVRow, width float32) *cyConfirmRows {
	r := &cyConfirmRows{
		rows:       append([]KVRow(nil), rows...),
		width:      width,
		labelTextH: fyne.MeasureText("Ag", cyConfirmLabelSize, fyne.TextStyle{}).Height,
		valueTextH: fyne.MeasureText("Ag", cyConfirmValueSize, fyne.TextStyle{Bold: true}).Height,
	}
	r.valueLineH = r.valueTextH + cyConfirmValueLineGap
	inner := width - 2 - 2*cyConfirmRowsPadH
	if inner < 0 {
		inner = 0
	}
	totalH := float32(2) // 上下 1px 边框
	for i, row := range r.rows {
		labelStyle := fyne.TextStyle{}
		labelW := fyne.MeasureText(row.Label, cyConfirmLabelSize, labelStyle).Width
		r.labelWidths = append(r.labelWidths, labelW)
		valueText := row.Value
		if valueText == "" {
			valueText = "—"
		}
		valueStyle := fyne.TextStyle{Bold: true, Monospace: row.Mono}
		avail := inner - labelW - cyConfirmRowsGap
		if avail < 60 {
			avail = 60
		}
		lines := cyConfirmWrapPlain(valueText, cyConfirmValueSize, valueStyle, avail)
		r.valueLines = append(r.valueLines, lines)
		widths := make([]float32, len(lines))
		for j, line := range lines {
			widths[j] = fyne.MeasureText(line, cyConfirmValueSize, valueStyle).Width
		}
		r.valueWidths = append(r.valueWidths, widths)
		contentH := float32(len(lines)) * r.valueLineH
		if r.labelTextH > contentH {
			contentH = r.labelTextH
		}
		rowH := contentH + 2*cyConfirmRowsPadV
		r.rowHeights = append(r.rowHeights, rowH)
		totalH += rowH
		if i > 0 {
			totalH += 1
		}
	}
	r.height = totalH
	r.ExtendBaseWidget(r)
	return r
}

func cyConfirmWrapPlain(text string, size float32, style fyne.TextStyle, maxWidth float32) []string {
	if text == "" {
		return []string{""}
	}
	var out []string
	var cur []rune
	curW := float32(0)
	flush := func() {
		out = append(out, string(cur))
		cur = cur[:0]
		curW = 0
	}
	for _, r := range text {
		if r == '\n' {
			flush()
			continue
		}
		rw := fyne.MeasureText(string(r), size, style).Width
		if curW+rw > maxWidth && len(cur) > 0 {
			flush()
			if r == ' ' {
				continue
			}
		}
		cur = append(cur, r)
		curW += rw
	}
	flush()
	if len(out) == 0 {
		out = []string{""}
	}
	return out
}

func (r *cyConfirmRows) CreateRenderer() fyne.WidgetRenderer {
	r.ExtendBaseWidget(r)
	rend := &cyConfirmRowsRenderer{rows: r}
	rend.bg = canvas.NewRectangle(TokenColor(Surface2))
	rend.bg.StrokeColor = TokenColor(Border)
	rend.bg.StrokeWidth = 1
	rend.bg.CornerRadius = cyConfirmRowsRadius
	rend.objects = append(rend.objects, rend.bg)
	labelColor := TokenColor(Text2)
	valueColor := TokenColor(Text)
	for i, row := range r.rows {
		label := canvas.NewText(row.Label, labelColor)
		label.TextSize = cyConfirmLabelSize
		rend.labels = append(rend.labels, label)
		rend.objects = append(rend.objects, label)
		valueStyle := fyne.TextStyle{Bold: true, Monospace: row.Mono}
		valueTexts := make([]*canvas.Text, 0, len(r.valueLines[i]))
		for _, line := range r.valueLines[i] {
			vt := canvas.NewText(line, valueColor)
			vt.TextSize = cyConfirmValueSize
			vt.TextStyle = valueStyle
			valueTexts = append(valueTexts, vt)
			rend.objects = append(rend.objects, vt)
		}
		rend.values = append(rend.values, valueTexts)
		if i < len(r.rows)-1 {
			sep := canvas.NewRectangle(TokenColor(Border))
			rend.separators = append(rend.separators, sep)
			rend.objects = append(rend.objects, sep)
		}
	}
	r.rend = rend
	rend.Refresh()
	return rend
}

type cyConfirmRowsRenderer struct {
	rows       *cyConfirmRows
	bg         *canvas.Rectangle
	labels     []*canvas.Text
	values     [][]*canvas.Text
	separators []*canvas.Rectangle
	objects    []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyConfirmRowsRenderer)(nil)

func (r *cyConfirmRowsRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	rows := r.rows
	y := float32(1)
	left := float32(1 + cyConfirmRowsPadH)
	right := size.Width - 1 - cyConfirmRowsPadH
	sepIdx := 0
	for i := range rows.rows {
		rowH := rows.rowHeights[i]
		label := r.labels[i]
		labelY := y + (rowH-rows.labelTextH)/2
		label.Move(fyne.NewPos(left, labelY))
		lines := r.values[i]
		blockH := float32(len(lines)) * rows.valueLineH
		startY := y + (rowH-blockH)/2
		for j, vt := range lines {
			lw := rows.valueWidths[i][j]
			vt.Move(fyne.NewPos(right-lw, startY+float32(j)*rows.valueLineH))
			vt.Resize(fyne.NewSize(lw, rows.valueTextH))
		}
		y += rowH
		if i < len(rows.rows)-1 {
			sep := r.separators[sepIdx]
			sepIdx++
			sep.Move(fyne.NewPos(1, y))
			sep.Resize(fyne.NewSize(size.Width-2, 1))
			y += 1
		}
	}
}

func (r *cyConfirmRowsRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.rows.width, r.rows.height)
}

func (r *cyConfirmRowsRenderer) Refresh() {
	r.bg.FillColor = TokenColor(Surface2)
	r.bg.StrokeColor = TokenColor(Border)
	r.bg.Refresh()
	for _, l := range r.labels {
		l.Color = TokenColor(Text2)
		l.Refresh()
	}
	for _, vs := range r.values {
		for _, v := range vs {
			v.Color = TokenColor(Text)
			v.Refresh()
		}
	}
	for _, s := range r.separators {
		s.FillColor = TokenColor(Border)
		s.Refresh()
	}
}

func (r *cyConfirmRowsRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyConfirmRowsRenderer) Destroy()                     {}

// ---------------- 动作区 ----------------

type cyConfirmActions struct {
	widget.BaseWidget
	buttons []*CyButton
	gap     float32
	minSize fyne.Size
	rend    *cyConfirmActionsRenderer
}

func newCyConfirmActions(buttons []*CyButton, gap float32) *cyConfirmActions {
	a := &cyConfirmActions{buttons: buttons, gap: gap}
	var minW float32
	for i, b := range buttons {
		mw := b.MinSize().Width
		minW += mw
		if i > 0 {
			minW += gap
		}
	}
	a.minSize = fyne.NewSize(minW, cyConfirmButtonHeight)
	a.ExtendBaseWidget(a)
	return a
}

func (a *cyConfirmActions) CreateRenderer() fyne.WidgetRenderer {
	a.ExtendBaseWidget(a)
	r := &cyConfirmActionsRenderer{actions: a, objects: make([]fyne.CanvasObject, 0, len(a.buttons))}
	for _, b := range a.buttons {
		r.objects = append(r.objects, b)
	}
	a.rend = r
	return r
}

type cyConfirmActionsRenderer struct {
	actions *cyConfirmActions
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyConfirmActionsRenderer)(nil)

func (r *cyConfirmActionsRenderer) Layout(size fyne.Size) {
	n := len(r.actions.buttons)
	if n == 0 {
		return
	}
	h := cyConfirmButtonHeight
	if n == 1 {
		b := r.actions.buttons[0]
		b.Move(fyne.NewPos(0, 0))
		b.Resize(fyne.NewSize(size.Width, h))
		return
	}
	gap := r.actions.gap
	w := (size.Width - gap*float32(n-1)) / float32(n)
	if w < 0 {
		w = 0
	}
	for i, b := range r.actions.buttons {
		x := float32(i) * (w + gap)
		b.Move(fyne.NewPos(x, 0))
		b.Resize(fyne.NewSize(w, h))
	}
}

func (r *cyConfirmActionsRenderer) MinSize() fyne.Size { return r.actions.minSize }

func (r *cyConfirmActionsRenderer) Refresh() {
	for _, b := range r.actions.buttons {
		b.Refresh()
	}
}

func (r *cyConfirmActionsRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyConfirmActionsRenderer) Destroy()                     {}
