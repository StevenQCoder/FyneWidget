package ui

import (
	"image/color"
	"log"
	"math"

	"fyne.io/fyne/v2"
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
		o.ConfirmText = cyTr("common.confirm")
	}
	if o.CancelText == "" {
		o.CancelText = cyTr("common.cancel")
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
		d.surface.radius = cyConfirmRadius
	}
	r := &cyConfirmDialogRenderer{
		dialog:  d,
		surface: d.surface,
		objects: []fyne.CanvasObject{d.surface},
	}
	d.rend = r
	return r
}
