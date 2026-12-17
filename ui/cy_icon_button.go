package ui

import (
	"image/color"
	"log"
	"math"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// C20 CyIconButton 图标按钮（含角标、选中态，规格 §5 C20 / 附录 A C20）。

const (
	cyIconButtonDefaultSize  float32 = 48
	cyIconButtonMinSize      float32 = 36
	cyIconButtonMaxSize      float32 = 56
	cyIconButtonMinIconSize  float32 = 13
	cyIconButtonMaxIconSize  float32 = 32
	cyIconButtonAutoIconRate float32 = 0.43
	cyIconButtonDisabledFade float32 = 0.42

	cyIconButtonBadgeMinRadius float32 = 10
	cyIconButtonBadgePadding   float32 = 5
	cyIconButtonBadgeOffset    float32 = 5
	cyIconButtonBadgeFont      float32 = 11
	cyIconButtonBadgeRingWidth float32 = 2

	cyIconButtonPressDuration = 110 * time.Millisecond

	cyIconButtonLogPrefix = "[C20] "
)

var (
	cyIconButtonWhite       = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	cyIconButtonTransparent = color.NRGBA{}
	cyIconButtonBadgeBg     = color.NRGBA{R: 0xd9, G: 0x77, B: 0x06, A: 0xff}

	// Kind 配色（规格 §5 C20：底 / 1px 边 / 图标）与按下态（底色加深一档）。
	cyIconButtonBlueBg    = color.NRGBA{R: 0x1d, G: 0x4e, B: 0xd8, A: 0xff}
	cyIconButtonBlueBd    = color.NRGBA{R: 0x3b, G: 0x6a, B: 0xe0, A: 0xff}
	cyIconButtonBlueIcon  = color.NRGBA{R: 0xdb, G: 0xea, B: 0xfe, A: 0xff}
	cyIconButtonRedBg     = color.NRGBA{R: 0xb9, G: 0x1c, B: 0x1c, A: 0xff}
	cyIconButtonRedBd     = color.NRGBA{R: 0xdc, G: 0x26, B: 0x26, A: 0xff}
	cyIconButtonRedIcon   = color.NRGBA{R: 0xfe, G: 0xe2, B: 0xe2, A: 0xff}
	cyIconButtonGreenBg   = color.NRGBA{R: 0x15, G: 0x80, B: 0x3d, A: 0xff}
	cyIconButtonGreenBd   = color.NRGBA{R: 0x22, G: 0xc5, B: 0x5e, A: 0xff}
	cyIconButtonGreenIcon = color.NRGBA{R: 0xdc, G: 0xfc, B: 0xe7, A: 0xff}
	cyIconButtonTaskBg    = color.NRGBA{R: 0x17, G: 0x2e, B: 0x5c, A: 0xff}
	cyIconButtonTaskBd    = color.NRGBA{R: 0x2b, G: 0x4a, B: 0x8c, A: 0xff}
	cyIconButtonTaskIcon  = color.NRGBA{R: 0xbf, G: 0xd3, B: 0xff, A: 0xff}
	cyIconButtonHelpBg    = color.NRGBA{R: 0x0f, G: 0x3f, B: 0x4a, A: 0xff}
	cyIconButtonHelpBd    = color.NRGBA{R: 0x1c, G: 0x6b, B: 0x78, A: 0xff}
	cyIconButtonHelpIcon  = color.NRGBA{R: 0xa5, G: 0xe8, B: 0xef, A: 0xff}
	cyIconButtonReprintBg = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	cyIconButtonReprintBd = color.NRGBA{R: 0xc9, G: 0xd8, B: 0xf7, A: 0xff}
	cyIconButtonReprintIc = color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0xff}
	cyIconButtonLogoutBg  = color.NRGBA{R: 0xfd, G: 0xec, B: 0xec, A: 0xff}
	cyIconButtonLogoutBd  = color.NRGBA{R: 0xf3, G: 0xc4, B: 0xc4, A: 0xff}
	cyIconButtonLogoutIc  = color.NRGBA{R: 0xdc, G: 0x26, B: 0x26, A: 0xff}

	// 按下态（§5 状态变化：常态底色加深一档，如 plain → #223454）。
	cyIconButtonPlainPressBg = color.NRGBA{R: 0x22, G: 0x34, B: 0x54, A: 0xff}
	cyIconButtonPlainPressBd = color.NRGBA{R: 0x3a, G: 0x56, B: 0x80, A: 0xff}
	cyIconButtonBluePressBg  = color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0xff}
	cyIconButtonBluePressBd  = color.NRGBA{R: 0x5b, G: 0x84, B: 0xef, A: 0xff}
	cyIconButtonRedPressBg   = color.NRGBA{R: 0xdc, G: 0x26, B: 0x26, A: 0xff}
	cyIconButtonRedPressBd   = color.NRGBA{R: 0xef, G: 0x44, B: 0x44, A: 0xff}
	cyIconButtonGreenPressBg = color.NRGBA{R: 0x16, G: 0xa3, B: 0x4a, A: 0xff}
	cyIconButtonGreenPressBd = color.NRGBA{R: 0x4a, G: 0xde, B: 0x80, A: 0xff}
	cyIconButtonTaskPressBg  = color.NRGBA{R: 0x1e, G: 0x3f, B: 0x7d, A: 0xff}
	cyIconButtonTaskPressBd  = color.NRGBA{R: 0x3a, G: 0x64, B: 0xb0, A: 0xff}
	cyIconButtonHelpPressBg  = color.NRGBA{R: 0x15, G: 0x5e, B: 0x6b, A: 0xff}
	cyIconButtonHelpPressBd  = color.NRGBA{R: 0x2a, G: 0x8a, B: 0x99, A: 0xff}
	cyIconButtonReprintPBg   = color.NRGBA{R: 0xea, G: 0xf1, B: 0xff, A: 0xff}
	cyIconButtonReprintPBd   = color.NRGBA{R: 0xa9, G: 0xc3, B: 0xf5, A: 0xff}
	cyIconButtonLogoutPBg    = color.NRGBA{R: 0xfb, G: 0xdc, B: 0xdc, A: 0xff}

	// 选中态（覆盖任意 Kind）：主色渐变底 #1e40af→#2b55c9、描边 #3b6ae0、白图标。
	cyIconButtonSelectedBorder    = color.NRGBA{R: 0x3b, G: 0x6a, B: 0xe0, A: 0xff}
	cyIconButtonSelectedPressFrom = color.NRGBA{R: 0x1a, G: 0x38, B: 0x99, A: 0xff}
	cyIconButtonSelectedPressTo   = color.NRGBA{R: 0x24, G: 0x47, B: 0xad, A: 0xff}
)

type cyIconButtonPalette struct {
	bg, border, icon     color.Color
	pressBg, pressBorder color.Color
	pressIcon            color.Color
}

// CyIconButtonOptions 是 C20 构造参数（字段与 §5 参数表、附录 A 同名）。
type CyIconButtonOptions struct {
	Icon      string
	Kind      string // plain / blue / red / green / task / help / reprint / logout（8 值）
	Size      float32
	IconSize  float32
	Selected  bool
	Badge     int
	Disabled  bool
	A11yLabel string
	OnTapped  func()
}

// CyIconButton 是方形图标按钮组件（无 setter，重建实例或调用 Refresh()）。
type CyIconButton struct {
	widget.BaseWidget

	icon      string
	kind      string
	size      float32
	iconSize  float32
	selected  bool
	badge     int // <0 表示不显示；>=0 显示数字（含 0）
	disabled  bool
	a11yLabel string
	onTapped  func()

	rend *cyIconButtonRenderer
}

var _ fyne.Tappable = (*CyIconButton)(nil)

// NewCyIconButton 构造图标按钮。
func NewCyIconButton(o CyIconButtonOptions) *CyIconButton {
	icon := o.Icon
	if icon != "" && !cyIsIconName(icon) {
		log.Printf("%sunknown Icon %q, rendered as empty", cyIconButtonLogPrefix, icon)
		icon = ""
	}
	size := cyIconButtonNormalizeSize(o.Size)
	badge := o.Badge
	if badge < -1 {
		log.Printf("%sinvalid Badge %d, treated as hidden (-1)", cyIconButtonLogPrefix, badge)
		badge = -1
	}
	b := &CyIconButton{
		icon:      icon,
		kind:      cyIconButtonNormalizeKind(o.Kind),
		size:      size,
		iconSize:  cyIconButtonNormalizeIconSize(o.IconSize, size),
		selected:  o.Selected,
		badge:     badge,
		disabled:  o.Disabled,
		a11yLabel: o.A11yLabel,
		onTapped:  o.OnTapped,
	}
	b.ExtendBaseWidget(b)
	return b
}

func cyIconButtonNormalizeKind(kind string) string {
	switch kind {
	case "plain", "blue", "red", "green", "task", "help", "reprint", "logout":
		return kind
	case "":
		return "plain"
	default:
		log.Printf("%sunknown Kind %q, fallback to plain", cyIconButtonLogPrefix, kind)
		return "plain"
	}
}

func cyIconButtonNormalizeSize(size float32) float32 {
	if math.IsNaN(float64(size)) || size <= 0 {
		if size != 0 {
			log.Printf("%sinvalid Size %v, fallback to %.0f", cyIconButtonLogPrefix, size, cyIconButtonDefaultSize)
		}
		return cyIconButtonDefaultSize
	}
	if size < cyIconButtonMinSize {
		log.Printf("%sSize %v below minimum %.0f, clamped", cyIconButtonLogPrefix, size, cyIconButtonMinSize)
		return cyIconButtonMinSize
	}
	if size > cyIconButtonMaxSize {
		log.Printf("%sSize %v above maximum %.0f, clamped", cyIconButtonLogPrefix, size, cyIconButtonMaxSize)
		return cyIconButtonMaxSize
	}
	return size
}

func cyIconButtonNormalizeIconSize(iconSize, size float32) float32 {
	if math.IsNaN(float64(iconSize)) {
		log.Printf("%sinvalid IconSize NaN, fallback to auto", cyIconButtonLogPrefix)
		return size * cyIconButtonAutoIconRate
	}
	if iconSize == 0 {
		return size * cyIconButtonAutoIconRate
	}
	if iconSize < cyIconButtonMinIconSize {
		log.Printf("%sIconSize %v below minimum %.0f, clamped", cyIconButtonLogPrefix, iconSize, cyIconButtonMinIconSize)
		return cyIconButtonMinIconSize
	}
	if iconSize > cyIconButtonMaxIconSize {
		log.Printf("%sIconSize %v above maximum %.0f, clamped", cyIconButtonLogPrefix, iconSize, cyIconButtonMaxIconSize)
		return cyIconButtonMaxIconSize
	}
	return iconSize
}

func cyIconButtonNormalizeRadius(kind string, size float32) float32 {
	if kind == "reprint" {
		return 8
	}
	if size >= 48 {
		return 10
	}
	if size <= 44 {
		return 9
	}
	return 9 + (size-44)/4
}

func cyIconButtonPaletteFor(kind string) cyIconButtonPalette {
	switch kind {
	case "blue":
		return cyIconButtonPalette{
			bg: cyIconButtonBlueBg, border: cyIconButtonBlueBd, icon: cyIconButtonBlueIcon,
			pressBg: cyIconButtonBluePressBg, pressBorder: cyIconButtonBluePressBd, pressIcon: cyIconButtonWhite,
		}
	case "red":
		return cyIconButtonPalette{
			bg: cyIconButtonRedBg, border: cyIconButtonRedBd, icon: cyIconButtonRedIcon,
			pressBg: cyIconButtonRedPressBg, pressBorder: cyIconButtonRedPressBd, pressIcon: cyIconButtonWhite,
		}
	case "green":
		return cyIconButtonPalette{
			bg: cyIconButtonGreenBg, border: cyIconButtonGreenBd, icon: cyIconButtonGreenIcon,
			pressBg: cyIconButtonGreenPressBg, pressBorder: cyIconButtonGreenPressBd, pressIcon: cyIconButtonWhite,
		}
	case "task":
		return cyIconButtonPalette{
			bg: cyIconButtonTaskBg, border: cyIconButtonTaskBd, icon: cyIconButtonTaskIcon,
			pressBg: cyIconButtonTaskPressBg, pressBorder: cyIconButtonTaskPressBd, pressIcon: cyIconButtonWhite,
		}
	case "help":
		return cyIconButtonPalette{
			bg: cyIconButtonHelpBg, border: cyIconButtonHelpBd, icon: cyIconButtonHelpIcon,
			pressBg: cyIconButtonHelpPressBg, pressBorder: cyIconButtonHelpPressBd, pressIcon: cyIconButtonWhite,
		}
	case "reprint":
		return cyIconButtonPalette{
			bg: cyIconButtonReprintBg, border: cyIconButtonReprintBd, icon: cyIconButtonReprintIc,
			pressBg: cyIconButtonReprintPBg, pressBorder: cyIconButtonReprintPBd, pressIcon: cyIconButtonReprintIc,
		}
	case "logout":
		return cyIconButtonPalette{
			bg: cyIconButtonLogoutBg, border: cyIconButtonLogoutBd, icon: cyIconButtonLogoutIc,
			pressBg: cyIconButtonLogoutPBg, pressBorder: cyIconButtonLogoutBd, pressIcon: cyIconButtonLogoutIc,
		}
	default: // plain
		return cyIconButtonPalette{
			bg: TokenColor(Bar2), border: TokenColor(BarLine), icon: TokenColor(BarText),
			pressBg: cyIconButtonPlainPressBg, pressBorder: cyIconButtonPlainPressBd, pressIcon: cyIconButtonWhite,
		}
	}
}

func cyIconButtonFade(c color.Color, factor float32) color.Color {
	if c == nil {
		return color.Transparent
	}
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	n.A = uint8(float32(n.A) * factor)
	return n
}

func cyIconButtonOpaque(c color.Color) color.NRGBA {
	if c == nil {
		return cyIconButtonTransparent
	}
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	n.A = 0xff
	return n
}

func cyIconButtonMix(fg, bg color.Color, factor float32) color.NRGBA {
	f := cyIconButtonOpaque(fg)
	b := cyIconButtonOpaque(bg)
	return color.NRGBA{
		R: uint8(float32(f.R)*factor + float32(b.R)*(1-factor)),
		G: uint8(float32(f.G)*factor + float32(b.G)*(1-factor)),
		B: uint8(float32(f.B)*factor + float32(b.B)*(1-factor)),
		A: 0xff,
	}
}

// Tapped 在按钮热点内完成一次点击时同步触发 OnTapped 一次；禁用时不触发。
func (b *CyIconButton) Tapped(*fyne.PointEvent) {
	if b.disabled {
		return
	}
	if b.rend != nil {
		b.rend.setPressed(true)
	}
	if b.onTapped != nil {
		b.onTapped()
	}
	if b.rend != nil {
		b.rend.releasePressed()
	}
}

// CreateRenderer 创建图标按钮渲染器。
func (b *CyIconButton) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	pal := cyIconButtonPaletteFor(b.kind)
	r := &cyIconButtonRenderer{
		button:    b,
		radius:    cyIconButtonNormalizeRadius(b.kind, b.size),
		bg:        canvas.NewRectangle(pal.bg),
		gradient:  canvas.NewLinearGradient(TokenColor(BarActiveFrom), TokenColor(BarActiveTo), 135),
		border:    canvas.NewRectangle(color.Transparent),
		badgeText: canvas.NewText("", cyIconButtonWhite),
	}
	r.bg.CornerRadius = r.radius
	r.border.CornerRadius = r.radius
	r.border.StrokeWidth = 1
	if b.icon != "" {
		r.icon = NewCyIcon(b.icon, b.iconSize, pal.icon)
	}
	if b.badge >= 0 {
		r.badgeRing = canvas.NewCircle(TokenColor(Bar))
		r.badgeCircle = canvas.NewCircle(cyIconButtonBadgeBg)
		r.badgeText.Text = strconv.Itoa(b.badge)
		r.badgeText.TextSize = cyIconButtonBadgeFont
		r.badgeText.TextStyle = fyne.TextStyle{Bold: true}
		r.badgeText.Color = cyIconButtonWhite
	}
	r.rebuildObjects()
	b.rend = r
	r.refreshVisuals()
	return r
}

type cyIconButtonRenderer struct {
	button   *CyIconButton
	radius   float32
	pressed  bool
	lastSize fyne.Size

	bg       *canvas.Rectangle
	gradient *canvas.LinearGradient
	border   *canvas.Rectangle
	icon     *CyIcon

	badgeRing   *canvas.Circle
	badgeCircle *canvas.Circle
	badgeText   *canvas.Text

	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyIconButtonRenderer)(nil)

func (r *cyIconButtonRenderer) badgeVisible() bool {
	return r.button.badge >= 0 && r.badgeRing != nil && r.badgeCircle != nil && r.badgeText != nil
}

func (r *cyIconButtonRenderer) rebuildObjects() {
	objs := make([]fyne.CanvasObject, 0, 7)
	objs = append(objs, r.bg, r.gradient, r.border)
	if r.icon != nil {
		objs = append(objs, r.icon)
	}
	if r.badgeVisible() {
		objs = append(objs, r.badgeRing, r.badgeCircle, r.badgeText)
	}
	r.objects = objs
}

func (r *cyIconButtonRenderer) applyState() {
	b := r.button
	pal := cyIconButtonPaletteFor(b.kind)

	bg := pal.bg
	border := pal.border
	icon := pal.icon
	gradFrom := TokenColor(BarActiveFrom)
	gradTo := TokenColor(BarActiveTo)

	if r.pressed {
		if b.selected {
			gradFrom = cyIconButtonSelectedPressFrom
			gradTo = cyIconButtonSelectedPressTo
		} else {
			bg = pal.pressBg
			border = pal.pressBorder
			icon = pal.pressIcon
		}
	}
	if b.selected {
		bg = TokenColor(BarActiveFrom)
		border = cyIconButtonSelectedBorder
		icon = cyIconButtonWhite
	}
	if b.disabled {
		baseBg := cyIconButtonOpaque(bg)
		bg = cyIconButtonFade(bg, cyIconButtonDisabledFade)
		border = cyIconButtonFade(border, cyIconButtonDisabledFade)
		gradFrom = cyIconButtonFade(gradFrom, cyIconButtonDisabledFade)
		gradTo = cyIconButtonFade(gradTo, cyIconButtonDisabledFade)
		icon = cyIconButtonMix(icon, baseBg, cyIconButtonDisabledFade)
	}

	r.bg.FillColor = bg
	r.bg.StrokeWidth = 0
	r.bg.CornerRadius = r.radius
	r.border.FillColor = color.Transparent
	r.border.StrokeColor = border
	r.border.StrokeWidth = 1
	r.border.CornerRadius = r.radius
	r.gradient.StartColor = gradFrom
	r.gradient.EndColor = gradTo
	r.gradient.Angle = 135

	if b.selected {
		r.bg.Hide()
		r.gradient.Show()
	} else {
		r.bg.Show()
		r.gradient.Hide()
	}

	if r.icon != nil {
		r.icon.SetColor(icon)
		r.icon.SetSize(b.iconSize)
	}
	if r.badgeVisible() {
		r.badgeRing.FillColor = TokenColor(Bar)
		r.badgeCircle.FillColor = cyIconButtonBadgeBg
		r.badgeText.Color = cyIconButtonWhite
	}
}

func (r *cyIconButtonRenderer) refreshVisuals() {
	r.applyState()
	r.bg.Refresh()
	r.gradient.Refresh()
	r.border.Refresh()
	if r.icon != nil {
		r.icon.Refresh()
	}
	if r.badgeVisible() {
		r.badgeRing.Refresh()
		r.badgeCircle.Refresh()
		r.badgeText.Refresh()
	}
}

// Refresh 按当前 Kind/Selected/Disabled 重算配色；Badge 无 setter，仅重建角标对象。
func (r *cyIconButtonRenderer) Refresh() {
	r.refreshVisuals()
}

func (r *cyIconButtonRenderer) setPressed(pressed bool) {
	if r.pressed == pressed {
		return
	}
	r.pressed = pressed
	r.refreshVisuals()
}

func (r *cyIconButtonRenderer) releasePressed() {
	app := fyne.CurrentApp()
	if app == nil || app.Settings() == nil || !app.Settings().ShowAnimations() {
		r.setPressed(false)
		return
	}
	anim := fyne.NewAnimation(cyIconButtonPressDuration, func(t float32) {
		if t >= 1 {
			r.setPressed(false)
		}
	})
	anim.Start()
}

func (r *cyIconButtonRenderer) badgeRadius() float32 {
	if r.badgeText == nil {
		return cyIconButtonBadgeMinRadius
	}
	tw := fyne.MeasureText(r.badgeText.Text, cyIconButtonBadgeFont, fyne.TextStyle{Bold: true}).Width
	radius := tw/2 + cyIconButtonBadgePadding
	if radius < cyIconButtonBadgeMinRadius {
		radius = cyIconButtonBadgeMinRadius
	}
	return radius
}

func (r *cyIconButtonRenderer) Layout(size fyne.Size) {
	r.lastSize = size
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	r.gradient.Move(fyne.NewPos(0, 0))
	r.gradient.Resize(size)
	r.border.Move(fyne.NewPos(0, 0))
	r.border.Resize(size)

	if r.icon != nil {
		iconSize := r.button.iconSize
		r.icon.Resize(fyne.NewSize(iconSize, iconSize))
		r.icon.Move(fyne.NewPos((size.Width-iconSize)/2, (size.Height-iconSize)/2))
	}

	if r.badgeVisible() {
		radius := r.badgeRadius()
		// 角标外框（含 2px bar 色外描边）右上角相对按钮右上角偏移（+5, -5），
		// 因此右侧溢出恒为 5px，两位数字也不会遮挡相邻按钮。
		cx := size.Width + cyIconButtonBadgeOffset - radius
		cy := -cyIconButtonBadgeOffset + radius

		r.badgeRing.Move(fyne.NewPos(cx-radius, cy-radius))
		r.badgeRing.Resize(fyne.NewSize(2*radius, 2*radius))

		innerRadius := radius - cyIconButtonBadgeRingWidth
		if innerRadius < 0 {
			innerRadius = 0
		}
		r.badgeCircle.Move(fyne.NewPos(cx-innerRadius, cy-innerRadius))
		r.badgeCircle.Resize(fyne.NewSize(2*innerRadius, 2*innerRadius))

		textSize := fyne.MeasureText(r.badgeText.Text, cyIconButtonBadgeFont, fyne.TextStyle{Bold: true})
		r.badgeText.Move(fyne.NewPos(cx-textSize.Width/2, cy-textSize.Height/2))
		r.badgeText.Resize(textSize)
	}
}

func (r *cyIconButtonRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.button.size, r.button.size)
}

func (r *cyIconButtonRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *cyIconButtonRenderer) Destroy() {}
