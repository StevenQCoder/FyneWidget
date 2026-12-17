package ui

import (
	"image/color"
	"log"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// C28 CyDateTrigger 日期触发器（规格 §5 C28 / 附录 A C28）。

const (
	cyDateTriggerDefaultPlaceholder = "选择日期"
	cyDateTriggerSizeMD             = "md"
	cyDateTriggerSizeSM             = "sm"
	cyDateTriggerSizeXS             = "xs"

	cyDateTriggerMDHeight        = float32(46)
	cyDateTriggerMDHeightCompact = float32(44)
	cyDateTriggerSMHeight        = float32(44)
	cyDateTriggerSMHeightCompact = float32(42)
	cyDateTriggerXSHeight        = float32(36)
	cyDateTriggerXSHeightCompact = float32(34)

	cyDateTriggerMDFont = float32(14.5)
	cyDateTriggerSMFont = float32(14)
	cyDateTriggerXSFont = float32(12.5)

	cyDateTriggerPadH       = float32(11)
	cyDateTriggerPadHXS     = float32(9)
	cyDateTriggerCalIcon    = float32(18)
	cyDateTriggerCalIconXS  = float32(15)
	cyDateTriggerCaretIcon  = float32(16)
	cyDateTriggerCaretXS    = float32(14)
	cyDateTriggerGap        = float32(8)
	cyDateTriggerGapXS      = float32(6)
	cyDateTriggerMinValueW  = float32(88)
	cyDateTriggerMinValueXS = float32(72)

	cyDateTriggerRadiusMD   = float32(9)
	cyDateTriggerRadiusSM   = float32(9)
	cyDateTriggerRadiusXS   = float32(8)
	cyDateTriggerInnerInset = float32(2)
)

// 按下瞬时底色（常态白底加深一档；有值态用 primaryBorderSoft 加深）。
var cyDateTriggerPressedBg = color.NRGBA{R: 0xf0, G: 0xf4, B: 0xfb, A: 0xff}

// CyDateTriggerOptions 是 CyDateTrigger 的构造参数（与附录 A C28 冻结字段一致）。
type CyDateTriggerOptions struct {
	Value       string
	Placeholder string
	Size        string
	Width       float32
	OnTapped    func()
}

// CyDateTrigger 日期触发器：只读日期显示框 + 日历图标 + 下拉箭头，点击只发出 OnTapped。
type CyDateTrigger struct {
	widget.BaseWidget

	value       string
	placeholder string
	sizeName    string
	width       float32
	onTapped    func()

	rend *cyDateTriggerRenderer
}

var (
	_ fyne.Tappable   = (*CyDateTrigger)(nil)
	_ fyne.Accessible = (*CyDateTrigger)(nil)
)

type cyDateTriggerMetrics struct {
	height    float32
	font      float32
	padH      float32
	calIcon   float32
	caretIcon float32
	gap       float32
	minValueW float32
	radius    float32
}

func cyDateTriggerNormalizeSize(size string) string {
	switch size {
	case "", cyDateTriggerSizeMD:
		return cyDateTriggerSizeMD
	case cyDateTriggerSizeSM:
		return cyDateTriggerSizeSM
	case cyDateTriggerSizeXS:
		return cyDateTriggerSizeXS
	default:
		log.Printf("[C28] unknown Size %q, fallback to %q", size, cyDateTriggerSizeMD)
		return cyDateTriggerSizeMD
	}
}

func cyDateTriggerNormalizeWidth(w float32) float32 {
	if math.IsNaN(float64(w)) {
		log.Printf("[C28] invalid Width %v, fallback to 0", w)
		return 0
	}
	if w < 0 {
		log.Printf("[C28] Width %v < 0, treated as 0 (content min width)", w)
		return 0
	}
	return w
}

func (d *CyDateTrigger) metrics() cyDateTriggerMetrics {
	compact := cyIsCompact()
	switch d.sizeName {
	case cyDateTriggerSizeXS:
		h := cyDateTriggerXSHeight
		if compact {
			h = cyDateTriggerXSHeightCompact
		}
		return cyDateTriggerMetrics{
			height: h, font: cyDateTriggerXSFont, padH: cyDateTriggerPadHXS,
			calIcon: cyDateTriggerCalIconXS, caretIcon: cyDateTriggerCaretXS,
			gap: cyDateTriggerGapXS, minValueW: cyDateTriggerMinValueXS, radius: cyDateTriggerRadiusXS,
		}
	case cyDateTriggerSizeSM:
		h := cyDateTriggerSMHeight
		if compact {
			h = cyDateTriggerSMHeightCompact
		}
		return cyDateTriggerMetrics{
			height: h, font: cyDateTriggerSMFont, padH: cyDateTriggerPadH,
			calIcon: cyDateTriggerCalIcon, caretIcon: cyDateTriggerCaretIcon,
			gap: cyDateTriggerGap, minValueW: cyDateTriggerMinValueW, radius: cyDateTriggerRadiusSM,
		}
	default:
		h := cyDateTriggerMDHeight
		if compact {
			h = cyDateTriggerMDHeightCompact
		}
		return cyDateTriggerMetrics{
			height: h, font: cyDateTriggerMDFont, padH: cyDateTriggerPadH,
			calIcon: cyDateTriggerCalIcon, caretIcon: cyDateTriggerCaretIcon,
			gap: cyDateTriggerGap, minValueW: cyDateTriggerMinValueW, radius: cyDateTriggerRadiusMD,
		}
	}
}

// NewCyDateTrigger 构造日期触发器。
func NewCyDateTrigger(o CyDateTriggerOptions) *CyDateTrigger {
	placeholder := o.Placeholder
	if placeholder == "" {
		placeholder = cyDateTriggerDefaultPlaceholder
	}
	d := &CyDateTrigger{
		value:       o.Value,
		placeholder: placeholder,
		sizeName:    cyDateTriggerNormalizeSize(o.Size),
		width:       cyDateTriggerNormalizeWidth(o.Width),
		onTapped:    o.OnTapped,
	}
	d.ExtendBaseWidget(d)
	return d
}

// SetValue 更新显示值并重绘（YYYY-MM-DD 或空串）；不触发 OnTapped。
func (d *CyDateTrigger) SetValue(date string) {
	d.value = date
	d.Refresh()
}

// Tapped 在触发器热区内点击时同步调用 OnTapped；组件不改变自身状态。
func (d *CyDateTrigger) Tapped(*fyne.PointEvent) {
	if d.onTapped != nil {
		d.onTapped()
	}
}

// AccessibilityLabel 读屏语义 = Placeholder（字段名）+ 当前 Value（或「未选择」）。
func (d *CyDateTrigger) AccessibilityLabel() string {
	val := d.value
	if val == "" {
		val = "未选择"
	}
	return d.placeholder + "：" + val
}

// AccessibilityRole 声明为按钮语义。
func (d *CyDateTrigger) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleButton
}

func (d *CyDateTrigger) CreateRenderer() fyne.WidgetRenderer {
	d.ExtendBaseWidget(d)
	m := d.metrics()
	r := &cyDateTriggerRenderer{
		trigger:   d,
		bg:        canvas.NewRectangle(TokenColor(Surface)),
		inner:     canvas.NewRectangle(color.Transparent),
		calIcon:   NewCyIcon("calendar", m.calIcon, TokenColor(Primary)),
		caretIcon: NewCyIcon("caret", m.caretIcon, TokenColor(Text3)),
		valueText: canvas.NewText(d.placeholder, TokenColor(Text3)),
	}
	// caret.svg 原生即朝下（m6 9 6 6 6-6），无需旋转；保留此注以对应确认结论 C28。
	r.objects = []fyne.CanvasObject{r.bg, r.inner, r.calIcon, r.valueText, r.caretIcon}
	d.rend = r
	r.paint(d.Size())
	return r
}

type cyDateTriggerRenderer struct {
	trigger   *CyDateTrigger
	bg        *canvas.Rectangle
	inner     *canvas.Rectangle
	calIcon   *CyIcon
	caretIcon *CyIcon
	valueText *canvas.Text
	objects   []fyne.CanvasObject
	pressed   bool

	metrics     cyDateTriggerMetrics
	valueX      float32
	valueAreaW  float32
	valueTextW  float32
	minValueW   float32
	valueHeight float32
}

func (r *cyDateTriggerRenderer) effectiveSize() fyne.Size {
	return r.trigger.Size()
}

func (r *cyDateTriggerRenderer) paint(size fyne.Size) {
	d := r.trigger
	m := d.metrics()
	r.metrics = m
	r.minValueW = m.minValueW
	active := d.value != ""

	if active {
		r.bg.FillColor = TokenColor(PrimarySoft)
		r.bg.StrokeColor = TokenColor(PrimaryBorder)
		r.bg.StrokeWidth = 1
		r.bg.CornerRadius = m.radius
		r.inner.Show()
		r.inner.FillColor = color.Transparent
		r.inner.StrokeColor = TokenColor(PrimaryBorderSoft)
		r.inner.StrokeWidth = 1
		r.inner.CornerRadius = m.radius - cyDateTriggerInnerInset
		r.inner.Move(fyne.NewPos(cyDateTriggerInnerInset, cyDateTriggerInnerInset))
		r.inner.Resize(fyne.NewSize(cyDateTriggerMaxFloat32(0, size.Width-2*cyDateTriggerInnerInset), cyDateTriggerMaxFloat32(0, size.Height-2*cyDateTriggerInnerInset)))
		r.inner.Refresh()
	} else {
		r.bg.FillColor = TokenColor(Surface)
		r.bg.StrokeColor = TokenColor(BorderStrong)
		r.bg.StrokeWidth = 1
		r.bg.CornerRadius = m.radius
		r.inner.Hide()
	}
	if r.pressed {
		if active {
			r.bg.FillColor = TokenColor(PrimaryBorderSoft)
		} else {
			r.bg.FillColor = cyDateTriggerPressedBg
		}
	}
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	r.bg.Refresh()

	r.calIcon.SetSize(m.calIcon)
	r.calIcon.SetColor(TokenColor(Primary))
	r.caretIcon.SetSize(m.caretIcon)
	r.caretIcon.SetColor(TokenColor(Text3))

	r.valueText.TextSize = m.font
	if active {
		r.valueText.Text = d.value
		r.valueText.Color = TokenColor(Text)
		r.valueText.TextStyle = fyne.TextStyle{Monospace: true, Bold: true}
	} else {
		r.valueText.Text = d.placeholder
		r.valueText.Color = TokenColor(Text3)
		r.valueText.TextStyle = fyne.TextStyle{}
	}
	r.valueText.Refresh()

	// 水平布局：padH | 日历图标 | gap | 值区（最小宽，左对齐） | gap | 箭头 | padH
	r.calIcon.Resize(fyne.NewSize(m.calIcon, m.calIcon))
	r.calIcon.Move(fyne.NewPos(m.padH, (size.Height-m.calIcon)/2))
	r.valueX = m.padH + m.calIcon + m.gap
	caretX := size.Width - m.padH - m.caretIcon
	if caretX < r.valueX {
		caretX = r.valueX
	}
	r.caretIcon.Resize(fyne.NewSize(m.caretIcon, m.caretIcon))
	r.caretIcon.Move(fyne.NewPos(caretX, (size.Height-m.caretIcon)/2))
	r.valueAreaW = caretX - m.gap - r.valueX
	if r.valueAreaW < 0 {
		r.valueAreaW = 0
	}
	vtm := fyne.MeasureText(r.valueText.Text, m.font, r.valueText.TextStyle)
	r.valueTextW = vtm.Width
	r.valueHeight = vtm.Height
	r.valueText.Move(fyne.NewPos(r.valueX, (size.Height-vtm.Height)/2))
}

func cyDateTriggerMaxFloat32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func (r *cyDateTriggerRenderer) valueContentWidth(text string, style fyne.TextStyle) float32 {
	d := r.trigger
	m := d.metrics()
	tw := fyne.MeasureText(text, m.font, style).Width
	if tw < m.minValueW {
		tw = m.minValueW
	}
	return tw
}

func (r *cyDateTriggerRenderer) Refresh() {
	r.paint(r.trigger.Size())
}

func (r *cyDateTriggerRenderer) MinSize() fyne.Size {
	d := r.trigger
	m := d.metrics()
	active := d.value != ""
	text := d.placeholder
	style := fyne.TextStyle{}
	if active {
		text = d.value
		style = fyne.TextStyle{Monospace: true, Bold: true}
	}
	valueW := r.valueContentWidth(text, style)
	contentW := m.padH*2 + m.calIcon + m.gap + valueW + m.gap + m.caretIcon
	w := contentW
	if d.width > 0 {
		w = d.width
	}
	return fyne.NewSize(w, m.height)
}

func (r *cyDateTriggerRenderer) Layout(size fyne.Size) {
	r.paint(size)
}

func (r *cyDateTriggerRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyDateTriggerRenderer) Destroy() {}
