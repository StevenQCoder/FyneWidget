package ui

import (
	"image/color"
	"log"
	"math"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// C17 CyAvatar 文字头像（规格 §5 C17 / 附录 A C17）。
//
// 固定正方形圆角块：文本非空显示首 rune（大写）主色渐变/主色底白字；
// 文本为空时回退 user 图标（灰底）。无事件、无图片加载、不伸缩。

const (
	cyAvatarDefaultSize float32 = 56
	cyAvatarMinSize     float32 = 40
	cyAvatarMaxSize     float32 = 64
	cyAvatarFontRatio   float32 = 0.41
	cyAvatarIconRatio   float32 = 0.5
	cyAvatarRadiusRatio float32 = 0.25
)

// cyAvatarMutedBg 取规格 §5 C17 参数表声明的 muted 底色 #94a3b8。
var (
	cyAvatarMutedBg = color.NRGBA{R: 0x94, G: 0xa3, B: 0xb8, A: 0xff}
	cyAvatarWhite   = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
)

// CyAvatarOptions 是 C17 CyAvatar 的构造参数（使用说明 §5.1）。
type CyAvatarOptions struct {
	Text string
	Icon string
	Size float32
	Tone string
}

// CyAvatar 是文字头像组件。
type CyAvatar struct {
	widget.BaseWidget

	text string
	icon string
	size float32
	tone string

	rend *cyAvatarRenderer
}

// NewCyAvatar 构造文字头像。Size 缺省 56（范围 40–64，越界夹取并记日志）；
// Tone 缺省 primary（非法值回退 primary）；Icon 缺省 user。
func NewCyAvatar(o CyAvatarOptions) *CyAvatar {
	a := &CyAvatar{
		text: o.Text,
		icon: cyAvatarNormalizeIcon(o.Icon),
		size: cyAvatarNormalizeSize(o.Size),
		tone: cyAvatarNormalizeTone(o.Tone),
	}
	a.ExtendBaseWidget(a)
	return a
}

// SetUser 更新头像文字与色调并重绘；组件内部取 text 首个 rune 并转大写。
// text 为空时切换为图标态；tone 非法值回退 primary 并记日志。
func (a *CyAvatar) SetUser(text, tone string) {
	a.text = text
	a.tone = cyAvatarNormalizeTone(tone)
	a.Refresh()
}

func cyAvatarNormalizeIcon(icon string) string {
	if icon == "" {
		return "user"
	}
	if !cyIsIconName(icon) {
		log.Printf("[C17] unknown Icon %q, fallback to %q", icon, "info")
		return "info"
	}
	return icon
}

func cyAvatarNormalizeTone(tone string) string {
	switch tone {
	case "":
		return "primary"
	case "primary", "muted":
		return tone
	default:
		log.Printf("[C17] invalid Tone %q, fallback to %q", tone, "primary")
		return "primary"
	}
}

func cyAvatarNormalizeSize(size float32) float32 {
	if math.IsNaN(float64(size)) {
		log.Printf("[C17] invalid Size %v, fallback to %v", size, cyAvatarDefaultSize)
		return cyAvatarDefaultSize
	}
	if size == 0 {
		return cyAvatarDefaultSize
	}
	if size < cyAvatarMinSize {
		log.Printf("[C17] Size %v below minimum %v, clamped", size, cyAvatarMinSize)
		return cyAvatarMinSize
	}
	if size > cyAvatarMaxSize {
		log.Printf("[C17] Size %v above maximum %v, clamped", size, cyAvatarMaxSize)
		return cyAvatarMaxSize
	}
	return size
}

// cyAvatarInitial 取 text 首个 rune 并转大写；空文本返回 ""。
func cyAvatarInitial(text string) string {
	for _, r := range text {
		return string(unicode.ToUpper(r))
	}
	return ""
}

func cyAvatarRadius(size float32) float32 {
	return float32(math.Round(float64(size * cyAvatarRadiusRatio)))
}

func cyAvatarFontSize(size float32) float32 {
	return float32(math.Round(float64(size * cyAvatarFontRatio)))
}

func cyAvatarIconSize(size float32) float32 {
	return float32(math.Round(float64(size * cyAvatarIconRatio)))
}

// CreateRenderer 创建头像渲染器。
func (a *CyAvatar) CreateRenderer() fyne.WidgetRenderer {
	a.ExtendBaseWidget(a)
	r := &cyAvatarRenderer{
		avatar: a,
		bg:     canvas.NewRectangle(TokenColor(Primary)),
		label:  canvas.NewText("", cyAvatarWhite),
		icon:   NewCyIcon(a.icon, cyAvatarIconSize(a.size), cyAvatarWhite),
	}
	r.label.TextStyle = fyne.TextStyle{Bold: true}
	r.label.Alignment = fyne.TextAlignCenter
	r.objects = []fyne.CanvasObject{r.bg, r.label, r.icon}
	a.rend = r
	r.Refresh()
	return r
}

type cyAvatarRenderer struct {
	avatar *CyAvatar

	bg    *canvas.Rectangle
	label *canvas.Text
	icon  *CyIcon

	objects []fyne.CanvasObject
}

func (r *cyAvatarRenderer) Refresh() {
	a := r.avatar
	bgColor := TokenColor(Primary)
	if a.tone == "muted" {
		bgColor = cyAvatarMutedBg
	}
	if bgColor == nil {
		bgColor = TokenColor(Primary)
	}
	r.bg.FillColor = bgColor
	r.bg.StrokeWidth = 0
	r.bg.CornerRadius = cyAvatarRadius(a.size)

	initial := cyAvatarInitial(a.text)
	if initial != "" {
		r.label.Text = initial
		r.label.Color = cyAvatarWhite
		r.label.TextSize = cyAvatarFontSize(a.size)
		r.label.TextStyle = fyne.TextStyle{Bold: true}
		r.label.Alignment = fyne.TextAlignCenter
		r.label.Show()
		r.icon.Hide()
	} else {
		// 图标态清空字母，避免残留文字。
		r.label.Text = ""
		r.label.Hide()
		r.icon.SetName(a.icon)
		r.icon.SetColor(cyAvatarWhite)
		r.icon.SetSize(cyAvatarIconSize(a.size))
		r.icon.Show()
	}
	r.bg.Refresh()
	r.label.Refresh()
	r.icon.Refresh()
	r.Layout(fyne.NewSize(a.size, a.size))
}

func (r *cyAvatarRenderer) Layout(size fyne.Size) {
	a := r.avatar
	side := a.size
	if side <= 0 {
		side = cyAvatarDefaultSize
	}
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(fyne.NewSize(side, side))

	initial := cyAvatarInitial(a.text)
	if initial != "" {
		style := fyne.TextStyle{Bold: true}
		m := fyne.MeasureText(initial, cyAvatarFontSize(a.size), style)
		r.label.Move(fyne.NewPos((side-m.Width)/2, (side-m.Height)/2))
		r.label.Resize(m)
	} else {
		is := cyAvatarIconSize(a.size)
		r.icon.Resize(fyne.NewSize(is, is))
		r.icon.Move(fyne.NewPos((side-is)/2, (side-is)/2))
	}
}

func (r *cyAvatarRenderer) MinSize() fyne.Size {
	side := r.avatar.size
	if side <= 0 {
		side = cyAvatarDefaultSize
	}
	return fyne.NewSize(side, side)
}

func (r *cyAvatarRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyAvatarRenderer) Destroy()                     {}
