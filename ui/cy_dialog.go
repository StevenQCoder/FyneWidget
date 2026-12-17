package ui

import (
	"image/color"
	"log"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// C31 CyDialog 通用对话框（规格 §5 C31 / 附录 A C31）。
//
// 头（标题 + 副标题 + 关闭按钮）— 体（可滚动内容）— 脚（动作区）三段式自绘弹层。
// 组件不负责显示/隐藏（由 C30 CyOverlayHost 增删层控制），也不处理遮罩点击。

const (
	cyDialogLogPrefix          = "[C31] "
	cyDialogDefaultWidth       = float32(520)
	cyDialogMinWidth           = float32(360)
	cyDialogMaxWidth           = float32(1200)
	cyDialogDefaultRatio       = float32(0.94)
	cyDialogMinRatio           = float32(0.8)
	cyDialogMaxRatio           = float32(0.96)
	cyDialogRadius             = float32(16)
	cyDialogBorderWidth        = float32(1)
	cyDialogHeaderPadV         = float32(16)
	cyDialogHeaderPadH         = float32(20)
	cyDialogTitleSizeWide      = float32(19)
	cyDialogTitleSizeCompact   = float32(18)
	cyDialogSubtitleSize       = float32(12.5)
	cyDialogTitleSubtitleGap   = float32(4)
	cyDialogCloseSize          = float32(44)
	cyDialogCloseIconSize      = float32(19)
	cyDialogCloseRadius        = float32(9)
	cyDialogHeaderCloseGap     = float32(14)
	cyDialogFooterPadV         = float32(12)
	cyDialogFooterPadH         = float32(20)
	cyDialogFooterMinHeight    = float32(44)
	cyDialogBodyPaddingMax     = float32(24)
	cyDialogCloseA11yLabel     = "关闭弹窗"
	cyDialogFooterAlignEnd     = "end"
	cyDialogFooterAlignBetween = "between"
)

// 组件私有色值，来自规格 §5 C31（头部渐变 #f5f9ff→#fff）。
var (
	cyDialogGradientStart = color.NRGBA{R: 0xf5, G: 0xf9, B: 0xff, A: 0xff}
	cyDialogGradientEnd   = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
)

// CyDialogOptions 是 CyDialog 的构造参数（字段与规格 §5 C31 参数表、附录 A 一致）。
type CyDialogOptions struct {
	Title          string
	Subtitle       string
	Width          float32
	Height         float32
	MaxHeightRatio float32
	HeaderGradient bool
	ShowHeader     bool
	ShowClose      bool
	CloseEnabled   bool
	MaskClosable   bool
	Body           fyne.CanvasObject
	BodyScroll     bool
	BodyPadding    [4]float32 // 上/右/下/左
	Footer         fyne.CanvasObject
	FooterAlign    string // "end" | "between"
	OnClose        func()
}

// CyDialog 通用对话框。
//
// 说明：HeaderGradient/ShowHeader/ShowClose/CloseEnabled/MaskClosable/BodyScroll
// 在规格中默认 true，但 Go 布尔零值为 false；与仓库内 C05 的约定一致，
// 调用方需显式传入 true 以启用（false 始终按字面值生效，例如强制态 CloseEnabled:false）。
type CyDialog struct {
	widget.BaseWidget

	title          string
	subtitle       string
	width          float32
	height         float32
	maxHeightRatio float32
	headerGradient bool
	showHeader     bool
	showClose      bool
	closeEnabled   bool
	maskClosable   bool
	body           fyne.CanvasObject
	bodyScroll     bool
	bodyPadding    [4]float32
	footer         fyne.CanvasObject
	footerAlign    string
	onClose        func()

	rend *cyDialogRenderer
}

// NewCyDialog 构造通用对话框，越界数值按规格钳制并记录调试日志。
func NewCyDialog(o CyDialogOptions) *CyDialog {
	d := &CyDialog{
		title:          o.Title,
		subtitle:       o.Subtitle,
		width:          cyDialogNormalizeWidth(o.Width),
		height:         cyDialogNormalizeHeight(o.Height),
		maxHeightRatio: cyDialogNormalizeRatio(o.MaxHeightRatio),
		headerGradient: o.HeaderGradient,
		showHeader:     o.ShowHeader,
		showClose:      o.ShowClose,
		closeEnabled:   o.CloseEnabled,
		maskClosable:   o.MaskClosable,
		body:           o.Body,
		bodyScroll:     o.BodyScroll,
		bodyPadding:    cyDialogNormalizeBodyPadding(o.BodyPadding),
		footer:         o.Footer,
		footerAlign:    cyDialogNormalizeFooterAlign(o.FooterAlign),
		onClose:        o.OnClose,
	}
	d.ExtendBaseWidget(d)
	return d
}

func cyDialogNormalizeWidth(w float32) float32 {
	if w == 0 {
		return cyDialogDefaultWidth
	}
	if math.IsNaN(float64(w)) || math.IsInf(float64(w), 0) {
		log.Printf("%sinvalid Width=%v, fallback to %.0f", cyDialogLogPrefix, w, cyDialogDefaultWidth)
		return cyDialogDefaultWidth
	}
	if w < cyDialogMinWidth {
		log.Printf("%sWidth=%v below minimum %.0f, clamped", cyDialogLogPrefix, w, cyDialogMinWidth)
		return cyDialogMinWidth
	}
	if w > cyDialogMaxWidth {
		log.Printf("%sWidth=%v above maximum %.0f, clamped", cyDialogLogPrefix, w, cyDialogMaxWidth)
		return cyDialogMaxWidth
	}
	return w
}

func cyDialogNormalizeHeight(h float32) float32 {
	if h == 0 {
		return 0
	}
	if math.IsNaN(float64(h)) || math.IsInf(float64(h), 0) || h < 0 {
		log.Printf("%sinvalid Height=%v, fallback to 0 (auto)", cyDialogLogPrefix, h)
		return 0
	}
	return h
}

func cyDialogNormalizeRatio(r float32) float32 {
	if r == 0 {
		return cyDialogDefaultRatio
	}
	if math.IsNaN(float64(r)) || math.IsInf(float64(r), 0) {
		log.Printf("%sinvalid MaxHeightRatio=%v, fallback to %.2f", cyDialogLogPrefix, r, cyDialogDefaultRatio)
		return cyDialogDefaultRatio
	}
	if r < cyDialogMinRatio {
		log.Printf("%sMaxHeightRatio=%v below minimum %.2f, clamped", cyDialogLogPrefix, r, cyDialogMinRatio)
		return cyDialogMinRatio
	}
	if r > cyDialogMaxRatio {
		log.Printf("%sMaxHeightRatio=%v above maximum %.2f, clamped", cyDialogLogPrefix, r, cyDialogMaxRatio)
		return cyDialogMaxRatio
	}
	return r
}

func cyDialogNormalizeBodyPadding(p [4]float32) [4]float32 {
	for i, v := range p {
		if math.IsNaN(float64(v)) || v < 0 {
			log.Printf("%sBodyPadding[%d]=%v invalid, fallback to 0", cyDialogLogPrefix, i, v)
			p[i] = 0
			continue
		}
		if v > cyDialogBodyPaddingMax {
			log.Printf("%sBodyPadding[%d]=%v above maximum %.0f, clamped", cyDialogLogPrefix, i, v, cyDialogBodyPaddingMax)
			p[i] = cyDialogBodyPaddingMax
		}
	}
	return p
}

func cyDialogNormalizeFooterAlign(align string) string {
	switch align {
	case "", cyDialogFooterAlignEnd:
		return cyDialogFooterAlignEnd
	case cyDialogFooterAlignBetween:
		return cyDialogFooterAlignBetween
	default:
		log.Printf("%sunknown FooterAlign %q, fallback to %q", cyDialogLogPrefix, align, cyDialogFooterAlignEnd)
		return cyDialogFooterAlignEnd
	}
}

// SetTitle 更新头部标题并重绘；ShowHeader=false 时仍保留字段供后续显示。
func (d *CyDialog) SetTitle(title string) {
	if d.title == title {
		return
	}
	d.title = title
	d.Refresh()
}

// SetSubtitle 更新头部副标题并重绘。
func (d *CyDialog) SetSubtitle(subtitle string) {
	if d.subtitle == subtitle {
		return
	}
	d.subtitle = subtitle
	d.Refresh()
}

// SetBody 替换主体内容并重排（BodyScroll 包络保持）。
func (d *CyDialog) SetBody(body fyne.CanvasObject) {
	if d.body == body {
		return
	}
	d.body = body
	d.Refresh()
}

// SetFooter 替换底部动作区（nil 隐藏底部）。
func (d *CyDialog) SetFooter(footer fyne.CanvasObject) {
	if d.footer == footer {
		return
	}
	d.footer = footer
	d.Refresh()
}

// Close 触发关闭：CloseEnabled=true 时同步调用 OnClose 一次；
// CloseEnabled=false 时无操作；不自行从宿主卸载。
func (d *CyDialog) Close() {
	if !d.closeEnabled {
		return
	}
	if d.onClose != nil {
		d.onClose()
	}
}

func (d *CyDialog) CreateRenderer() fyne.WidgetRenderer {
	d.ExtendBaseWidget(d)
	r := &cyDialogRenderer{dialog: d}
	r.rebuild()
	d.rend = r
	return r
}

// ---------------- 渲染器 ----------------
