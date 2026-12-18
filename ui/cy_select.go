package ui

import (
	"log"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// C26 CySelect 下拉选择（规格 §5 C26 / 附录 A C26）。
//
// 包装原生 widget.Select：显示文与业务值分离；实现 CyField 契约。

const (
	cySelectDefaultMinHeight float32 = 46
	cySelectMinHeight        float32 = 40
	cySelectMaxHeight        float32 = 52
	cySelectRadius           float32 = 8

	cySelectLabelRowHeight float32 = 20
	cySelectLabelGap       float32 = 7
	cySelectErrorGap       float32 = 6
	cySelectLabelSize      float32 = 13
	cySelectErrorSize      float32 = 12.5
)

// SelectOption 为下拉选项：Value 为业务值，Label 为显示文。
type SelectOption struct{ Value, Label string }

// CySelectOptions 是 C26 CySelect 的构造参数（附录 A C26）。
type CySelectOptions struct {
	Key         string
	Label       string
	Options     []SelectOption
	Value       string
	Placeholder string
	Disabled    bool
	MinHeight   float32
	OnChanged   func(value string)
}

// CySelect 是下拉选择组件，实现 CyField。
type CySelect struct {
	widget.BaseWidget

	key         string
	label       string
	options     []SelectOption
	placeholder string
	value       string
	disabled    bool
	minHeight   float32
	onChanged   func(value string)
	errorMsg    string

	selectedIndex  int
	currentDisplay string

	selectWidget *widget.Select
	frame        *cySelectFrame
	rend         *cySelectRenderer
}

var (
	_ CyField       = (*CySelect)(nil)
	_ fyne.Tappable = (*CySelect)(nil)
)

func cySelectNormalizeMinHeight(v float32) float32 {
	if math.IsNaN(float64(v)) || v == 0 {
		return cySelectDefaultMinHeight
	}
	if v < cySelectMinHeight {
		log.Printf("[C26] MinHeight %v below minimum %v, clamped", v, cySelectMinHeight)
		return cySelectMinHeight
	}
	if v > cySelectMaxHeight {
		log.Printf("[C26] MinHeight %v above maximum %v, clamped", v, cySelectMaxHeight)
		return cySelectMaxHeight
	}
	return v
}

// NewCySelect 构造下拉选择；Options 为空时安全降级（无选中项、Validate 恒 nil）。
func NewCySelect(o CySelectOptions) *CySelect {
	minHeight := cySelectNormalizeMinHeight(o.MinHeight)
	opts := append([]SelectOption(nil), o.Options...)
	labels := make([]string, len(opts))
	for i, opt := range opts {
		labels[i] = opt.Label
	}

	selWidget := widget.NewSelect(labels, nil)
	placeholder := o.Placeholder
	if placeholder == "" {
		// 空占位回退组件库翻译，避免 Fyne 原生 Select 回退到未翻译的 "(Select one)"。
		placeholder = cyTr("select.placeholder")
	}
	selWidget.PlaceHolder = placeholder
	selWidget.Alignment = fyne.TextAlignLeading

	selectedIndex := -1
	if len(opts) > 0 {
		if o.Value == "" {
			selectedIndex = 0
		} else {
			for i, opt := range opts {
				if opt.Value == o.Value {
					selectedIndex = i
					break
				}
			}
			if selectedIndex < 0 {
				log.Printf("[C26] unknown Value %q, fallback to first option", o.Value)
				selectedIndex = 0
			}
		}
	} else if o.Value != "" {
		log.Printf("[C26] Value %q ignored because Options is empty", o.Value)
	}

	value := ""
	display := ""
	if selectedIndex >= 0 {
		value = opts[selectedIndex].Value
		display = opts[selectedIndex].Label
		selWidget.Selected = display
	}

	sel := &CySelect{
		key:            o.Key,
		label:          o.Label,
		options:        opts,
		placeholder:    placeholder,
		value:          value,
		disabled:       o.Disabled,
		minHeight:      minHeight,
		onChanged:      o.OnChanged,
		selectedIndex:  selectedIndex,
		currentDisplay: display,
		selectWidget:   selWidget,
	}
	sel.frame = newCySelectFrame(selWidget, minHeight)
	if o.Disabled {
		selWidget.Disable()
		sel.frame.disabled = true
	}
	selWidget.OnChanged = sel.handleSelectChanged
	sel.ExtendBaseWidget(sel)
	return sel
}

// resolveDisplay 将显示文反查为选项索引与业务值；重复 Label 取首个匹配并记日志。
func (s *CySelect) resolveDisplay(display string) (int, SelectOption, bool) {
	idx := -1
	matches := 0
	for i, opt := range s.options {
		if opt.Label == display {
			if idx < 0 {
				idx = i
			}
			matches++
		}
	}
	if idx < 0 {
		return -1, SelectOption{}, false
	}
	if matches > 1 {
		log.Printf("[C26] duplicate option Label %q, reverse lookup uses first match (Value=%q)", display, s.options[idx].Value)
		return idx, s.options[idx], true
	}
	return idx, s.options[idx], false
}

func (s *CySelect) handleSelectChanged(display string) {
	idx, opt, _ := s.resolveDisplay(display)
	if idx < 0 {
		log.Printf("[C26] unknown option Label %q ignored", display)
		return
	}
	if idx == s.selectedIndex && display == s.currentDisplay {
		return
	}
	s.selectedIndex = idx
	s.currentDisplay = display
	s.value = opt.Value
	if s.onChanged != nil {
		s.onChanged(opt.Value)
	}
}

// FieldKey 返回表单字段键。
func (s *CySelect) FieldKey() string { return s.key }

// CanvasObject 返回自身作为表单字段控件对象。
func (s *CySelect) CanvasObject() fyne.CanvasObject { return s }

// Validate 恒返回 nil（下拉始终有合法选中值，不承担业务校验）。
func (s *CySelect) Validate() error { return nil }

// SetError 设置错误文案：下方显示红色错误行并重绘外框描边。
func (s *CySelect) SetError(msg string) {
	if s.errorMsg == msg {
		return
	}
	s.errorMsg = msg
	if s.frame != nil {
		s.frame.SetError(msg)
	}
	s.Refresh()
}

// ClearError 清除错误行与外框错误描边。
func (s *CySelect) ClearError() { s.SetError("") }

// Tapped 转发控件区域内的点击到原生 Select（禁用时无响应）。
func (s *CySelect) Tapped(ev *fyne.PointEvent) {
	if s.disabled || s.selectWidget == nil {
		return
	}
	if s.frame != nil {
		fh := s.frame.Size().Height
		fy := s.frame.Position().Y
		if fh > 0 && ev != nil && (ev.Position.Y < fy || ev.Position.Y > fy+fh) {
			return
		}
	}
	s.selectWidget.Tapped(ev)
}

// CreateRenderer 创建 CySelect 渲染器。
func (s *CySelect) CreateRenderer() fyne.WidgetRenderer {
	s.ExtendBaseWidget(s)
	r := newCySelectRenderer(s)
	s.rend = r
	r.Refresh()
	return r
}

// ---------------- cySelectFrame（圆角底 + 1px 边 + 内嵌 Select） ----------------

type cySelectFrame struct {
	widget.BaseWidget

	selectWidget *widget.Select
	minHeight    float32
	errorMsg     string
	disabled     bool
	rend         *cySelectFrameRenderer
}

func newCySelectFrame(sel *widget.Select, minHeight float32) *cySelectFrame {
	f := &cySelectFrame{selectWidget: sel, minHeight: minHeight}
	f.ExtendBaseWidget(f)
	return f
}

func (f *cySelectFrame) SetError(msg string) {
	if f.errorMsg == msg {
		return
	}
	f.errorMsg = msg
	f.Refresh()
}

func (f *cySelectFrame) MinSize() fyne.Size {
	f.ExtendBaseWidget(f)
	w := float32(0)
	if f.selectWidget != nil {
		w = f.selectWidget.MinSize().Width
	}
	return fyne.NewSize(w, f.minHeight)
}

func (f *cySelectFrame) layoutChildren(size fyne.Size) {
	sel := f.selectWidget
	if sel == nil {
		return
	}
	w := fyne.Max(size.Width-2, 0)
	h := fyne.Max(size.Height-2, 0)
	sel.Move(fyne.NewPos(1, 1))
	sel.Resize(fyne.NewSize(w, h))
}

func (f *cySelectFrame) CreateRenderer() fyne.WidgetRenderer {
	f.ExtendBaseWidget(f)
	r := &cySelectFrameRenderer{
		frame: f,
		bg:    canvas.NewRectangle(TokenColor(Surface)),
	}
	if f.selectWidget != nil {
		r.objects = []fyne.CanvasObject{r.bg, f.selectWidget}
	} else {
		r.objects = []fyne.CanvasObject{r.bg}
	}
	f.rend = r
	r.Refresh()
	return r
}

type cySelectFrameRenderer struct {
	frame   *cySelectFrame
	bg      *canvas.Rectangle
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cySelectFrameRenderer)(nil)

func (r *cySelectFrameRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	r.frame.layoutChildren(size)
}

func (r *cySelectFrameRenderer) MinSize() fyne.Size { return r.frame.MinSize() }

func (r *cySelectFrameRenderer) Refresh() {
	f := r.frame
	r.bg.FillColor = TokenColor(Surface)
	r.bg.StrokeWidth = 1
	r.bg.StrokeColor = TokenColor(BorderStrong)
	if f.errorMsg != "" {
		r.bg.StrokeColor = TokenColor(StatusBlocked)
	}
	r.bg.CornerRadius = cySelectRadius
	r.bg.Refresh()
	r.frame.layoutChildren(f.Size())
}

func (r *cySelectFrameRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cySelectFrameRenderer) Destroy() {}

// ---------------- CySelect 字段级渲染器 ----------------

type cySelectRenderer struct {
	selectEl *CySelect

	labelText *canvas.Text
	errorText *canvas.Text
	objects   []fyne.CanvasObject

	// 最近一次布局度量（供同包测试断言）。
	frameTop    float32
	frameH      float32
	errorTop    float32
	errorHeight float32
	totalHeight float32
}

func newCySelectRenderer(s *CySelect) *cySelectRenderer {
	label := canvas.NewText(s.label, TokenColor(Text))
	label.TextSize = cySelectLabelSize
	label.TextStyle = fyne.TextStyle{Bold: true}
	errText := canvas.NewText(s.errorMsg, TokenColor(StatusBlocked))
	errText.TextSize = cySelectErrorSize

	r := &cySelectRenderer{
		selectEl:  s,
		labelText: label,
		errorText: errText,
	}
	r.objects = []fyne.CanvasObject{s.frame, label, errText}
	return r
}

func (r *cySelectRenderer) syncVisibility() {
	s := r.selectEl
	cySelectSetVisible(r.labelText, s.label != "")
	cySelectSetVisible(r.errorText, s.errorMsg != "")
}

func cySelectSetVisible(o fyne.CanvasObject, visible bool) {
	if o == nil {
		return
	}
	if visible {
		o.Show()
	} else {
		o.Hide()
	}
}

func (r *cySelectRenderer) Refresh() {
	s := r.selectEl
	r.labelText.Text = s.label
	r.labelText.TextSize = cySelectLabelSize
	r.labelText.TextStyle = fyne.TextStyle{Bold: true}
	r.labelText.Color = TokenColor(Text)
	r.errorText.Text = s.errorMsg
	r.errorText.TextSize = cySelectErrorSize
	r.errorText.Color = TokenColor(StatusBlocked)
	r.syncVisibility()
	r.Layout(s.Size())
}

func (r *cySelectRenderer) Layout(size fyne.Size) {
	s := r.selectEl
	r.syncVisibility()
	w := fyne.Max(size.Width, 0)
	frameTop := float32(0)
	if s.label != "" {
		lw := fyne.MeasureText(s.label, cySelectLabelSize, fyne.TextStyle{Bold: true}).Width
		r.labelText.Move(fyne.NewPos(0, 0))
		r.labelText.Resize(fyne.NewSize(lw, cySelectLabelRowHeight))
		frameTop = cySelectLabelRowHeight + cySelectLabelGap
	}
	r.frameTop = frameTop
	r.frameH = s.minHeight
	s.frame.Move(fyne.NewPos(0, r.frameTop))
	s.frame.Resize(fyne.NewSize(w, r.frameH))

	r.errorTop = 0
	r.errorHeight = 0
	total := r.frameTop + r.frameH
	if s.errorMsg != "" {
		m := fyne.MeasureText(s.errorMsg, cySelectErrorSize, fyne.TextStyle{})
		r.errorTop = total + cySelectErrorGap
		r.errorHeight = m.Height
		r.errorText.Move(fyne.NewPos(0, r.errorTop))
		r.errorText.Resize(fyne.NewSize(w, m.Height))
		total = r.errorTop + m.Height
	}
	r.totalHeight = total
}

func (r *cySelectRenderer) MinSize() fyne.Size {
	s := r.selectEl
	width := s.frame.MinSize().Width
	if s.label != "" {
		lw := fyne.MeasureText(s.label, cySelectLabelSize, fyne.TextStyle{Bold: true}).Width
		if lw > width {
			width = lw
		}
	}
	height := s.minHeight
	if s.label != "" {
		height += cySelectLabelRowHeight + cySelectLabelGap
	}
	if s.errorMsg != "" {
		em := fyne.MeasureText(s.errorMsg, cySelectErrorSize, fyne.TextStyle{})
		if em.Width > width {
			width = em.Width
		}
		height += cySelectErrorGap + em.Height
	}
	return fyne.NewSize(width, height)
}

func (r *cySelectRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cySelectRenderer) Destroy() {}
