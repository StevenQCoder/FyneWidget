package ui

import (
	"image/color"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// C19 CyButton 文字按钮（规格 §5 C19 / 附录 A C19）。

type cyButtonSizeSpec struct {
	height  float32
	font    float32
	padH    float32
	icon    float32
	iconGap float32
	radius  float32
}

var cyButtonSizeSpecs = map[string]cyButtonSizeSpec{
	"xs":    {height: 40, font: 13, padH: 12, icon: 13, iconGap: 4, radius: 7},
	"sm":    {height: 38, font: 12, padH: 9, icon: 14, iconGap: 7, radius: 7},
	"md":    {height: 42, font: 13.5, padH: 14, icon: 16, iconGap: 7, radius: 8},
	"touch": {height: 44, font: 13.5, padH: 14, icon: 16, iconGap: 7, radius: 8},
	"lg":    {height: 54, font: 16, padH: 16, icon: 16, iconGap: 7, radius: 10},
}

type cyButtonPalette struct {
	bg, border, text                    color.Color
	pressedBg, pressedBorder, pressText color.Color
	hasBorder                           bool
}

var (
	cyButtonTransparent = color.NRGBA{}
	cyButtonWhite       = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	cyButtonText        = color.NRGBA{R: 0x1a, G: 0x24, B: 0x34, A: 0xff}
	cyButtonText2       = color.NRGBA{R: 0x5b, G: 0x68, B: 0x79, A: 0xff}
	cyButtonBorder      = color.NRGBA{R: 0xd6, G: 0xdc, B: 0xe6, A: 0xff}
	cyButtonSurface2    = color.NRGBA{R: 0xfa, G: 0xfb, B: 0xfd, A: 0xff}
	cyButtonPressedEdge = color.NRGBA{R: 0xb9, G: 0xc3, B: 0xd2, A: 0xff}
	cyButtonPrimary     = color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0xff}
	cyButtonPrimaryDark = color.NRGBA{R: 0x1d, G: 0x4e, B: 0xd8, A: 0xff}
	cyButtonDanger      = color.NRGBA{R: 0xdc, G: 0x26, B: 0x26, A: 0xff}
	cyButtonDangerDark  = color.NRGBA{R: 0xb9, G: 0x1c, B: 0x1c, A: 0xff}
	cyButtonDGhostBg    = color.NRGBA{R: 0xfe, G: 0xf5, B: 0xf5, A: 0xff}
	cyButtonDGhostEdge  = color.NRGBA{R: 0xf0, G: 0xb9, B: 0xb9, A: 0xff}
	cyButtonBlockEdge   = color.NRGBA{R: 0xf0, G: 0xc4, B: 0xc4, A: 0xff}
	cyButtonBlockBg     = color.NRGBA{R: 0xfd, G: 0xec, B: 0xec, A: 0xff}
	cyButtonBlockPress  = color.NRGBA{R: 0xe9, G: 0xa2, B: 0xa2, A: 0xff}
	cyButtonTopText     = color.NRGBA{R: 0xd9, G: 0x77, B: 0x06, A: 0xff}
	cyButtonTopEdge     = color.NRGBA{R: 0xf2, G: 0xd6, B: 0xa8, A: 0xff}
	cyButtonTopBg       = color.NRGBA{R: 0xff, G: 0xf4, B: 0xe4, A: 0xff}
	cyButtonTopPress    = color.NRGBA{R: 0xe9, G: 0xbf, B: 0x7d, A: 0xff}
	cyButtonReprintText = color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0xff}
	cyButtonReprintEdge = color.NRGBA{R: 0xc9, G: 0xd8, B: 0xf7, A: 0xff}
	cyButtonReprintBg   = color.NRGBA{R: 0xea, G: 0xf1, B: 0xff, A: 0xff}
	cyButtonReprintPrs  = color.NRGBA{R: 0xa9, G: 0xc3, B: 0xf5, A: 0xff}
)

func cyButtonPaletteFor(kind string, pressed, disabled bool) cyButtonPalette {
	var p cyButtonPalette
	switch kind {
	case "primary":
		p = cyButtonPalette{bg: cyButtonPrimary, border: cyButtonTransparent, text: cyButtonWhite,
			pressedBg: cyButtonPrimaryDark, pressedBorder: cyButtonTransparent, pressText: cyButtonWhite}
	case "ghost":
		p = cyButtonPalette{bg: cyButtonWhite, border: cyButtonBorder, text: cyButtonText2,
			pressedBg: cyButtonSurface2, pressedBorder: cyButtonPressedEdge, pressText: cyButtonText, hasBorder: true}
	case "danger":
		p = cyButtonPalette{bg: cyButtonDanger, border: cyButtonTransparent, text: cyButtonWhite,
			pressedBg: cyButtonDangerDark, pressedBorder: cyButtonTransparent, pressText: cyButtonWhite}
	case "dangerGhost":
		p = cyButtonPalette{bg: cyButtonWhite, border: cyButtonBorder, text: cyButtonText2,
			pressedBg: cyButtonDGhostBg, pressedBorder: cyButtonDGhostEdge, pressText: cyButtonDanger, hasBorder: true}
	case "block":
		p = cyButtonPalette{bg: cyButtonWhite, border: cyButtonBlockEdge, text: cyButtonDanger,
			pressedBg: cyButtonBlockBg, pressedBorder: cyButtonBlockPress, pressText: cyButtonDanger, hasBorder: true}
	case "top":
		p = cyButtonPalette{bg: cyButtonWhite, border: cyButtonTopEdge, text: cyButtonTopText,
			pressedBg: cyButtonTopBg, pressedBorder: cyButtonTopPress, pressText: cyButtonTopText, hasBorder: true}
	case "reprint":
		p = cyButtonPalette{bg: cyButtonWhite, border: cyButtonReprintEdge, text: cyButtonReprintText,
			pressedBg: cyButtonReprintBg, pressedBorder: cyButtonReprintPrs, pressText: cyButtonReprintText, hasBorder: true}
	default:
		p = cyButtonPalette{bg: cyButtonPrimary, border: cyButtonTransparent, text: cyButtonWhite,
			pressedBg: cyButtonPrimaryDark, pressedBorder: cyButtonTransparent, pressText: cyButtonWhite}
	}
	if pressed {
		p.bg, p.border, p.text = p.pressedBg, p.pressedBorder, p.pressText
	}
	if disabled {
		p.bg = cyButtonFade(p.bg, 0.42)
		p.border = cyButtonFade(p.border, 0.42)
		p.text = cyButtonFade(p.text, 0.42)
	}
	return p
}

func cyButtonFade(c color.Color, factor float32) color.Color {
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	n.A = uint8(float32(n.A) * factor)
	return n
}

func cyButtonNormalizeKind(kind string) string {
	switch kind {
	case "primary", "ghost", "danger", "dangerGhost", "block", "top", "reprint":
		return kind
	case "":
		return "primary"
	default:
		log.Printf("[C19] unknown Kind %q, fallback to primary", kind)
		return "primary"
	}
}

func cyButtonNormalizeSize(size string) string {
	if _, ok := cyButtonSizeSpecs[size]; ok {
		return size
	}
	if size != "" {
		log.Printf("[C19] unknown Size %q, fallback to md", size)
	}
	return "md"
}

func cyButtonNormalizeRadius(radius float32, spec cyButtonSizeSpec) float32 {
	if radius == 0 {
		return spec.radius
	}
	if radius < 4 {
		return 4
	}
	if radius > 14 {
		return 14
	}
	return radius
}

// CyButtonOptions 是 C19 构造参数。
type CyButtonOptions struct {
	Text      string
	Icon      string
	Kind      string
	Size      string
	Radius    float32
	Disabled  bool
	A11yLabel string
	OnTapped  func()
}

// CyButton 是文字按钮组件。
type CyButton struct {
	widget.BaseWidget

	text      string
	icon      string
	kind      string
	sizeName  string
	spec      cyButtonSizeSpec
	radius    float32
	disabled  bool
	a11yLabel string
	onTapped  func()

	rend *cyButtonRenderer
}

var _ fyne.Tappable = (*CyButton)(nil)

// NewCyButton 构造文字按钮。
func NewCyButton(o CyButtonOptions) *CyButton {
	sizeName := cyButtonNormalizeSize(o.Size)
	spec := cyButtonSizeSpecs[sizeName]
	icon := o.Icon
	if icon != "" && !cyIsIconName(icon) {
		log.Printf("[C19] unknown Icon %q, rendered as empty", icon)
		icon = ""
	}
	b := &CyButton{
		text:      o.Text,
		icon:      icon,
		kind:      cyButtonNormalizeKind(o.Kind),
		sizeName:  sizeName,
		spec:      spec,
		radius:    cyButtonNormalizeRadius(o.Radius, spec),
		disabled:  o.Disabled,
		a11yLabel: o.A11yLabel,
		onTapped:  o.OnTapped,
	}
	b.ExtendBaseWidget(b)
	return b
}

// SetText 更新按钮文字并重算 MinSize、刷新绘制。
func (b *CyButton) SetText(s string) {
	if b.text == s {
		return
	}
	b.text = s
	b.Refresh()
}

// SetDisabled 切换禁用状态；禁用态忽略点击。
func (b *CyButton) SetDisabled(disabled bool) {
	if b.disabled == disabled {
		return
	}
	b.disabled = disabled
	b.Refresh()
}

// Tapped 在按钮热区内完成一次点击时同步触发回调一次；禁用或回调为 nil 时忽略。
func (b *CyButton) Tapped(*fyne.PointEvent) {
	if b.disabled {
		return
	}
	if b.onTapped != nil {
		b.onTapped()
	}
}

func (b *CyButton) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	r := &cyButtonRenderer{button: b}
	r.outer = canvas.NewRectangle(color.Transparent)
	r.inner = canvas.NewRectangle(color.Transparent)
	r.text = canvas.NewText(b.text, cyButtonWhite)
	r.text.TextStyle = fyne.TextStyle{Bold: true}
	if b.icon != "" {
		r.icon = NewCyIcon(b.icon, b.spec.icon, cyButtonWhite)
	}
	r.objects = make([]fyne.CanvasObject, 0, 4)
	r.objects = append(r.objects, r.outer, r.inner, r.text)
	if r.icon != nil {
		r.objects = append(r.objects, r.icon)
	}
	b.rend = r
	r.Refresh()
	return r
}

type cyButtonRenderer struct {
	button  *CyButton
	outer   *canvas.Rectangle
	inner   *canvas.Rectangle
	text    *canvas.Text
	icon    *CyIcon
	objects []fyne.CanvasObject
	pressed bool
}

func (r *cyButtonRenderer) applyState() {
	b := r.button
	pal := cyButtonPaletteFor(b.kind, r.pressed, b.disabled)
	borderW := float32(0)
	if pal.hasBorder {
		borderW = 1
	}
	r.outer.FillColor = pal.bg
	r.outer.StrokeColor = pal.border
	r.outer.StrokeWidth = borderW
	r.outer.CornerRadius = b.radius
	// inner 保持同色，使无描边时覆盖整块，有描边时形成 1px 外圈边。
	r.inner.FillColor = pal.bg
	r.inner.StrokeWidth = 0
	if r.text != nil {
		r.text.Text = b.text
		r.text.Color = pal.text
		r.text.TextSize = b.spec.font
		r.text.TextStyle = fyne.TextStyle{Bold: true}
	}
	if r.icon != nil {
		r.icon.SetColor(pal.text)
		r.icon.SetSize(b.spec.icon)
	}
}

func (r *cyButtonRenderer) Refresh() {
	r.applyState()
	r.outer.Refresh()
	r.inner.Refresh()
	if r.text != nil {
		r.text.Refresh()
	}
	if r.icon != nil {
		r.icon.Refresh()
	}
}

func (r *cyButtonRenderer) MinSize() fyne.Size {
	b := r.button
	textW := fyne.MeasureText(b.text, b.spec.font, fyne.TextStyle{Bold: true}).Width
	w := b.spec.padH*2 + textW
	if r.icon != nil {
		w += b.spec.icon + b.spec.iconGap
	}
	return fyne.NewSize(w, b.spec.height)
}

func (r *cyButtonRenderer) Layout(size fyne.Size) {
	b := r.button
	r.outer.Move(fyne.NewPos(0, 0))
	r.outer.Resize(size)
	borderW := float32(0)
	if cyButtonPaletteFor(b.kind, false, false).hasBorder {
		borderW = 1
	}
	if borderW > 0 && size.Width > 2 && size.Height > 2 {
		r.inner.Move(fyne.NewPos(borderW, borderW))
		r.inner.Resize(fyne.NewSize(size.Width-2*borderW, size.Height-2*borderW))
	} else {
		r.inner.Move(fyne.NewPos(0, 0))
		r.inner.Resize(size)
	}
	textSize := fyne.MeasureText(b.text, b.spec.font, fyne.TextStyle{Bold: true})
	contentW := textSize.Width
	iconW := float32(0)
	if r.icon != nil {
		iconW = b.spec.icon
		contentW += iconW + b.spec.iconGap
	}
	startX := (size.Width - contentW) / 2
	if startX < 0 {
		startX = 0
	}
	if r.icon != nil {
		r.icon.Resize(fyne.NewSize(iconW, iconW))
		r.icon.Move(fyne.NewPos(startX, (size.Height-iconW)/2))
		startX += iconW + b.spec.iconGap
	}
	if r.text != nil {
		r.text.Move(fyne.NewPos(startX, (size.Height-textSize.Height)/2))
	}
}

func (r *cyButtonRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyButtonRenderer) Destroy() {}
