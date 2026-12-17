package ui

import (
	"fmt"
	"image/color"
	"log"
	"math"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// C25 CyInput 输入框（规格 §5 C25 / 附录 A C25）。
//
// 编辑内核使用 widget.Entry（保留光标、选区、复制粘贴、中文输入法），
// 外框由 cyInputDecor 自绘四态（常态 / 聚焦 / 错误 / 禁用）。

const (
	cyInputDefaultMinHeight float32 = 46
	cyInputMinHeight        float32 = 38
	cyInputMaxHeight        float32 = 54
	cyInputDefaultRadius    float32 = 8
	cyInputMinRadius        float32 = 6
	cyInputMaxRadius        float32 = 12

	cyInputLabelRowHeight float32 = 20
	cyInputLabelGap       float32 = 7
	cyInputHelpGap        float32 = 6
	cyInputErrorGap       float32 = 6

	cyInputPadLeft  float32 = 12
	cyInputPadRight float32 = 12
	cyInputIconSize float32 = 18
	cyInputIconGap  float32 = 8

	cyInputGlowMargin float32 = 3

	cyInputLabelSize float32 = 13
	cyInputHelpSize  float32 = 12
	cyInputErrorSize float32 = 12.5
)

// C25 私有色值均来自规格 §5 C25 / §1.3 令牌或规格明确的 rgba 值。
var (
	cyInputDisabledBg   = color.NRGBA{R: 0xf6, G: 0xf7, B: 0xf9, A: 0xff}
	cyInputDisabledText = color.NRGBA{R: 0xb6, G: 0xc0, B: 0xcc, A: 0xff}
	cyInputFocusGlow    = color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0x1c} // rgba(37,99,235,.11)
	cyInputErrorGlow    = color.NRGBA{R: 0xdc, G: 0x26, B: 0x26, A: 0x17} // rgba(220,38,38,.09)
)

// CyInputOptions 是 C25 CyInput 的构造参数（附录 A C25）。
type CyInputOptions struct {
	Key         string
	Label       string
	Required    bool
	Value       string
	Placeholder string
	Kind        string // "text" | "password" | "number"
	Min, Max    float64
	PrefixIcon  string
	Help        string
	Error       string
	Disabled    bool
	MinHeight   float32
	Radius      float32
	ValidateFn  func(value string) error
	OnChanged   func(value string)
	OnSubmitted func(value string)
}

// CyInput 是带外框装饰的输入框，实现 CyField / CyValueField。
type CyInput struct {
	widget.BaseWidget

	key         string
	label       string
	required    bool
	placeholder string
	kind        string
	minVal      float64
	maxVal      float64
	prefixIcon  string
	help        string
	errorMsg    string
	disabled    bool
	minHeight   float32
	radius      float32
	validateFn  func(value string) error
	onChanged   func(value string)
	onSubmitted func(value string)

	entry *cyInputEntry
	decor *cyInputDecor
	rend  *cyInputRenderer
}

// cyInputEntry 在 widget.Entry 之上补充焦点通知：Entry 原生仅在 FocusGained/
// FocusLost 内部刷新渲染，而 Canvas.Focused() 在 FocusLost 回调期间仍指向旧对象，
// 因此由扩展类型在焦点切换完成回调后显式通知 cyInputDecor 同步外框聚焦态。
type cyInputEntry struct {
	widget.Entry
	onFocusChanged func(bool)
}

func newCyInputEntry() *cyInputEntry {
	e := &cyInputEntry{Entry: widget.Entry{Wrapping: fyne.TextWrap(fyne.TextTruncateClip)}}
	e.ExtendBaseWidget(e)
	return e
}

func (e *cyInputEntry) FocusGained() {
	e.Entry.FocusGained()
	if e.onFocusChanged != nil {
		e.onFocusChanged(true)
	}
}

func (e *cyInputEntry) FocusLost() {
	e.Entry.FocusLost()
	if e.onFocusChanged != nil {
		e.onFocusChanged(false)
	}
}

var (
	_ CyField      = (*CyInput)(nil)
	_ CyValueField = (*CyInput)(nil)
)

// NewCyInput 构造输入框。Kind/MinHeight/Radius 越界按规格回退并记录日志。
func NewCyInput(o CyInputOptions) *CyInput {
	kind := cyInputNormalizeKind(o.Kind)
	minHeight := cyInputNormalizeMinHeight(o.MinHeight)
	radius := cyInputNormalizeRadius(o.Radius)

	prefixIcon := o.PrefixIcon
	if prefixIcon != "" && !cyIsIconName(prefixIcon) {
		log.Printf("[C25] unknown PrefixIcon %q, fallback to %q", prefixIcon, "info")
		prefixIcon = "info"
	}

	input := &CyInput{
		key:         o.Key,
		label:       o.Label,
		required:    o.Required,
		placeholder: o.Placeholder,
		kind:        kind,
		minVal:      o.Min,
		maxVal:      o.Max,
		prefixIcon:  prefixIcon,
		help:        o.Help,
		errorMsg:    o.Error,
		disabled:    o.Disabled,
		minHeight:   minHeight,
		radius:      radius,
		validateFn:  o.ValidateFn,
		onChanged:   o.OnChanged,
		onSubmitted: o.OnSubmitted,
	}

	entry := newCyInputEntry()
	entry.Text = o.Value
	entry.PlaceHolder = o.Placeholder
	entry.Password = kind == "password"
	if o.Disabled {
		entry.Disable()
	}
	input.entry = entry

	decor := newCyInputDecor(entry, prefixIcon, minHeight, radius)
	decor.errorMsg = o.Error
	decor.disabled = o.Disabled
	input.decor = decor

	entry.OnChanged = input.handleEntryChanged
	entry.OnSubmitted = input.handleEntrySubmitted
	entry.OnCursorChanged = func() { decor.refreshFocus() }
	entry.onFocusChanged = func(focused bool) {
		if decor != nil {
			decor.SetFocused(focused)
		}
	}

	input.ExtendBaseWidget(input)
	return input
}

func cyInputNormalizeKind(kind string) string {
	switch kind {
	case "", "text":
		return "text"
	case "password", "number":
		return kind
	default:
		log.Printf("[C25] unknown Kind %q, fallback to %q", kind, "text")
		return "text"
	}
}

func cyInputNormalizeMinHeight(v float32) float32 {
	if math.IsNaN(float64(v)) || v == 0 {
		return cyInputDefaultMinHeight
	}
	if v < cyInputMinHeight {
		log.Printf("[C25] MinHeight %v below minimum %v, clamped", v, cyInputMinHeight)
		return cyInputMinHeight
	}
	if v > cyInputMaxHeight {
		log.Printf("[C25] MinHeight %v above maximum %v, clamped", v, cyInputMaxHeight)
		return cyInputMaxHeight
	}
	return v
}

func cyInputNormalizeRadius(v float32) float32 {
	if math.IsNaN(float64(v)) || v == 0 {
		return cyInputDefaultRadius
	}
	if v < cyInputMinRadius {
		log.Printf("[C25] Radius %v below minimum %v, clamped", v, cyInputMinRadius)
		return cyInputMinRadius
	}
	if v > cyInputMaxRadius {
		log.Printf("[C25] Radius %v above maximum %v, clamped", v, cyInputMaxRadius)
		return cyInputMaxRadius
	}
	return v
}

func (i *CyInput) handleEntryChanged(v string) {
	if i.errorMsg != "" {
		i.SetError("")
	}
	if i.onChanged != nil {
		i.onChanged(v)
	}
}

func (i *CyInput) handleEntrySubmitted(v string) {
	if i.onSubmitted != nil {
		i.onSubmitted(v)
	}
}

// FieldKey 返回表单字段键。
func (i *CyInput) FieldKey() string { return i.key }

// CanvasObject 返回自身作为表单字段控件对象。
func (i *CyInput) CanvasObject() fyne.CanvasObject { return i }

// Value 返回当前文本（password 也返回明文）。
func (i *CyInput) Value() string {
	if i.entry == nil {
		return ""
	}
	return i.entry.Text
}

// SetValue 静默写入文本并刷新，不触发 OnChanged，不重建 Entry。
func (i *CyInput) SetValue(v string) {
	if i.entry == nil || i.entry.Text == v {
		return
	}
	cb := i.entry.OnChanged
	i.entry.OnChanged = nil
	i.entry.SetText(v)
	i.entry.OnChanged = cb
}

// SetDisabled 切换禁用态并刷新外框（不重建 Entry）。
func (i *CyInput) SetDisabled(b bool) {
	if i.disabled == b {
		return
	}
	i.disabled = b
	if b {
		i.entry.Disable()
	} else {
		i.entry.Enable()
	}
	if i.decor != nil {
		i.decor.SetDisabled(b)
	}
	i.Refresh()
}

// SetError 设置字段错误文案并刷新四态；空串等价 ClearError。
func (i *CyInput) SetError(msg string) {
	if i.errorMsg == msg {
		return
	}
	i.errorMsg = msg
	if i.decor != nil {
		i.decor.SetError(msg)
	}
	i.Refresh()
}

// ClearError 清除字段错误文案并刷新。
func (i *CyInput) ClearError() { i.SetError("") }

// Validate 按规格顺序校验：必填 → number 解析/范围 → ValidateFn。
func (i *CyInput) Validate() error {
	v := i.Value()
	if i.required && strings.TrimSpace(v) == "" {
		return fmt.Errorf("%s", cyTr("input.required", i.label))
	}
	if i.kind == "number" {
		trimmed := strings.TrimSpace(v)
		if trimmed == "" {
			// 空值且非必填的 number 字段视为使用默认值，不报错。
			return nil
		}
		num, err := strconv.ParseFloat(trimmed, 64)
		if err != nil || math.IsNaN(num) || math.IsInf(num, 0) {
			return fmt.Errorf("%s", cyTr("input.invalidNumber"))
		}
		if i.minVal > 0 && num < i.minVal {
			return fmt.Errorf("%s", cyTr("input.min", cyInputFormatNumber(i.minVal)))
		}
		if i.maxVal > 0 && num > i.maxVal {
			return fmt.Errorf("%s", cyTr("input.max", cyInputFormatNumber(i.maxVal)))
		}
	}
	if i.validateFn != nil {
		return i.validateFn(v)
	}
	return nil
}

func cyInputFormatNumber(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}

// CreateRenderer 创建 CyInput 渲染器（不重建 Entry）。
func (i *CyInput) CreateRenderer() fyne.WidgetRenderer {
	i.ExtendBaseWidget(i)
	r := newCyInputRenderer(i)
	i.rend = r
	r.Refresh()
	return r
}

// ---------------- cyInputDecor（外框自绘 + 内部布局） ----------------

type cyInputVisualState int

const (
	cyInputStateNormal cyInputVisualState = iota
	cyInputStateFocused
	cyInputStateError
	cyInputStateDisabled
)

// cyInputDecor 是输入框装饰容器：绘制外框四态并承载 Entry 与前缀图标。
// 其内部布局委托给 cyInputDecorLayout（实现 fyne.Layout；Fyne 的 Widget
// 已自带 MinSize()，无法同时满足 fyne.Layout 的同名方法签名）。
type cyInputDecor struct {
	widget.BaseWidget

	entry     *cyInputEntry
	icon      *CyIcon
	iconName  string
	minHeight float32
	radius    float32
	focused   bool
	disabled  bool
	errorMsg  string

	layout *cyInputDecorLayout
	rend   *cyInputDecorRenderer
}

// cyInputDecorLayout 实现 fyne.Layout：按规格左内边距 12 → [图标区 18+间距 8] → Entry → 右内边距 12。
type cyInputDecorLayout struct {
	decor *cyInputDecor
}

var _ fyne.Layout = (*cyInputDecorLayout)(nil)

func (l *cyInputDecorLayout) Layout(_ []fyne.CanvasObject, size fyne.Size) {
	l.decor.layoutChildren(size)
}

func (l *cyInputDecorLayout) MinSize(_ []fyne.CanvasObject) fyne.Size {
	return l.decor.computeMinSize()
}

func newCyInputDecor(entry *cyInputEntry, iconName string, minHeight, radius float32) *cyInputDecor {
	d := &cyInputDecor{
		entry:     entry,
		iconName:  iconName,
		minHeight: minHeight,
		radius:    radius,
	}
	if iconName != "" {
		d.icon = NewCyIcon(iconName, cyInputIconSize, TokenColor(Text3))
	}
	d.layout = &cyInputDecorLayout{decor: d}
	d.ExtendBaseWidget(d)
	return d
}

func (d *cyInputDecor) state() cyInputVisualState {
	switch {
	case d.errorMsg != "":
		return cyInputStateError
	case d.disabled:
		return cyInputStateDisabled
	case d.focused:
		return cyInputStateFocused
	default:
		return cyInputStateNormal
	}
}

func (d *cyInputDecor) SetError(msg string) {
	if d.errorMsg == msg {
		return
	}
	d.errorMsg = msg
	d.Refresh()
}

func (d *cyInputDecor) SetDisabled(b bool) {
	if d.disabled == b {
		return
	}
	d.disabled = b
	d.Refresh()
}

// SetFocused 由控制器/焦点链路显式切换聚焦态视觉。
func (d *cyInputDecor) SetFocused(b bool) {
	if d.focused == b {
		return
	}
	d.focused = b
	d.Refresh()
}

// refreshFocus 通过 canvas.Focused() == entry 查询当前焦点并刷新视觉。
func (d *cyInputDecor) refreshFocus() {
	c := cyInputSafeCanvas(d)
	if c == nil {
		return
	}
	f := c.Focused() == fyne.Focusable(d.entry)
	if f == d.focused {
		return
	}
	d.focused = f
	d.Refresh()
}

// cyInputSafeCanvas 查询对象所在画布；无窗口（如部分测试驱动）时返回 nil 而不 panic。
func cyInputSafeCanvas(o fyne.CanvasObject) (c fyne.Canvas) {
	defer func() {
		if recover() != nil {
			c = nil
		}
	}()
	app := fyne.CurrentApp()
	if app == nil {
		return nil
	}
	drv := app.Driver()
	if drv == nil {
		return nil
	}
	return drv.CanvasForObject(o)
}

func (d *cyInputDecor) computeMinSize() fyne.Size {
	entryMin := float32(0)
	if d.entry != nil {
		entryMin = d.entry.MinSize().Width
	}
	left := cyInputPadLeft
	if d.icon != nil {
		left += cyInputIconSize + cyInputIconGap
	}
	return fyne.NewSize(left+entryMin+cyInputPadRight, d.minHeight)
}

func (d *cyInputDecor) layoutChildren(size fyne.Size) {
	w := fyne.Max(size.Width, 0)
	h := fyne.Max(size.Height, 0)
	if r := d.rend; r != nil {
		r.glow.Move(fyne.NewPos(-cyInputGlowMargin, -cyInputGlowMargin))
		r.glow.Resize(fyne.NewSize(w+2*cyInputGlowMargin, h+2*cyInputGlowMargin))
		r.frame.Move(fyne.NewPos(0, 0))
		r.frame.Resize(fyne.NewSize(w, h))
	}

	left := cyInputPadLeft
	if d.icon != nil {
		iy := (d.minHeight - cyInputIconSize) / 2
		if h > 0 {
			iy = (h - cyInputIconSize) / 2
		}
		d.icon.Move(fyne.NewPos(cyInputPadLeft, iy))
		d.icon.Resize(fyne.NewSize(cyInputIconSize, cyInputIconSize))
		left = cyInputPadLeft + cyInputIconSize + cyInputIconGap
	}
	if d.entry != nil {
		ew := fyne.Max(w-left-cyInputPadRight, 0)
		eh := d.minHeight
		if eh <= 0 {
			eh = h
		}
		d.entry.Move(fyne.NewPos(left, 0))
		d.entry.Resize(fyne.NewSize(ew, eh))
	}
}

// MinSize 透传内部布局结果。
func (d *cyInputDecor) MinSize() fyne.Size {
	d.ExtendBaseWidget(d)
	return d.layout.MinSize(nil)
}

func (d *cyInputDecor) CreateRenderer() fyne.WidgetRenderer {
	d.ExtendBaseWidget(d)
	r := &cyInputDecorRenderer{
		decor: d,
		glow:  canvas.NewRectangle(color.Transparent),
		frame: canvas.NewRectangle(TokenColor(Surface)),
	}
	r.frame.StrokeWidth = 1
	objects := []fyne.CanvasObject{r.glow, r.frame}
	if d.icon != nil {
		objects = append(objects, d.icon)
	}
	if d.entry != nil {
		objects = append(objects, d.entry)
	}
	r.objects = objects
	d.rend = r
	r.Refresh()
	return r
}

type cyInputDecorRenderer struct {
	decor *cyInputDecor
	glow  *canvas.Rectangle
	frame *canvas.Rectangle

	objects []fyne.CanvasObject
	state   cyInputVisualState
}

var _ fyne.WidgetRenderer = (*cyInputDecorRenderer)(nil)

func (r *cyInputDecorRenderer) Layout(size fyne.Size) {
	r.decor.layoutChildren(size)
}

func (r *cyInputDecorRenderer) MinSize() fyne.Size {
	return r.decor.computeMinSize()
}

func (r *cyInputDecorRenderer) Refresh() {
	d := r.decor
	state := d.state()
	r.state = state

	r.frame.FillColor = TokenColor(Surface)
	r.frame.StrokeWidth = 1
	r.frame.StrokeColor = TokenColor(BorderStrong)
	r.frame.CornerRadius = d.radius

	r.glow.FillColor = color.Transparent
	r.glow.CornerRadius = d.radius + cyInputGlowMargin

	switch state {
	case cyInputStateError:
		r.frame.StrokeColor = TokenColor(StatusBlocked)
		r.glow.FillColor = cyInputErrorGlow
		r.glow.Show()
	case cyInputStateDisabled:
		r.frame.FillColor = cyInputDisabledBg
		r.glow.Hide()
	case cyInputStateFocused:
		r.frame.StrokeColor = TokenColor(Primary)
		r.glow.FillColor = cyInputFocusGlow
		r.glow.Show()
	default:
		r.glow.Hide()
	}
	r.frame.Refresh()
	r.glow.Refresh()

	if d.icon != nil {
		if state == cyInputStateDisabled {
			d.icon.SetColor(cyInputDisabledText)
		} else {
			d.icon.SetColor(TokenColor(Text3))
		}
	}
	r.Layout(d.Size())
}

func (r *cyInputDecorRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyInputDecorRenderer) Destroy() {}

// ---------------- CyInput 字段级渲染器（标签 / 帮助 / 错误 / 装饰框） ----------------

type cyInputRenderer struct {
	input *CyInput

	labelText    *canvas.Text
	requiredText *canvas.Text
	helpText     *canvas.Text
	errorText    *canvas.Text

	objects []fyne.CanvasObject

	// 最近一次布局度量（供同包测试断言）。
	labelHeight float32
	frameX      float32
	frameTop    float32
	frameW      float32
	frameH      float32
	helpTop     float32
	helpHeight  float32
	errorTop    float32
	errorHeight float32
	totalHeight float32
}

func newCyInputRenderer(i *CyInput) *cyInputRenderer {
	label := canvas.NewText(i.label, TokenColor(Text))
	label.TextSize = cyInputLabelSize
	label.TextStyle = fyne.TextStyle{Bold: true}
	star := canvas.NewText("*", TokenColor(StatusBlocked))
	star.TextSize = cyInputLabelSize
	star.TextStyle = fyne.TextStyle{Bold: true}
	help := canvas.NewText(i.help, TokenColor(Text3))
	help.TextSize = cyInputHelpSize
	errText := canvas.NewText(i.errorMsg, TokenColor(StatusBlocked))
	errText.TextSize = cyInputErrorSize

	r := &cyInputRenderer{
		input:        i,
		labelText:    label,
		requiredText: star,
		helpText:     help,
		errorText:    errText,
	}
	r.objects = []fyne.CanvasObject{i.decor, label, star, help, errText}
	return r
}

func (r *cyInputRenderer) syncVisibility() {
	i := r.input
	hasLabel := i.label != ""
	cyInputSetVisible(r.labelText, hasLabel)
	cyInputSetVisible(r.requiredText, hasLabel && i.required)
	cyInputSetVisible(r.helpText, i.help != "")
	cyInputSetVisible(r.errorText, i.errorMsg != "")
}

func cyInputSetVisible(o fyne.CanvasObject, visible bool) {
	if o == nil {
		return
	}
	if visible {
		o.Show()
	} else {
		o.Hide()
	}
}

func (r *cyInputRenderer) Refresh() {
	i := r.input
	r.labelText.Text = i.label
	r.labelText.TextSize = cyInputLabelSize
	r.labelText.TextStyle = fyne.TextStyle{Bold: true}
	r.labelText.Color = TokenColor(Text)

	r.requiredText.Color = TokenColor(StatusBlocked)
	r.helpText.Text = i.help
	r.helpText.TextSize = cyInputHelpSize
	r.helpText.Color = TokenColor(Text3)
	r.errorText.Text = i.errorMsg
	r.errorText.TextSize = cyInputErrorSize
	r.errorText.Color = TokenColor(StatusBlocked)

	r.syncVisibility()
	r.Layout(i.Size())
}

func (r *cyInputRenderer) Layout(size fyne.Size) {
	i := r.input
	r.syncVisibility()

	w := fyne.Max(size.Width, 0)
	r.labelHeight = 0
	r.frameX = cyInputGlowMargin
	r.frameW = fyne.Max(w-2*cyInputGlowMargin, 0)
	r.frameH = i.minHeight

	frameTop := cyInputGlowMargin
	if i.label != "" {
		r.labelHeight = cyInputLabelRowHeight
		labelY := float32(0)
		labelW := fyne.MeasureText(i.label, cyInputLabelSize, fyne.TextStyle{Bold: true}).Width
		r.labelText.Move(fyne.NewPos(r.frameX, labelY))
		r.labelText.Resize(fyne.NewSize(labelW, r.labelHeight))
		starX := r.frameX + labelW + 2
		starW := fyne.MeasureText("*", cyInputLabelSize, fyne.TextStyle{Bold: true}).Width
		r.requiredText.Move(fyne.NewPos(starX, labelY))
		r.requiredText.Resize(fyne.NewSize(starW, r.labelHeight))
		frameTop = r.labelHeight + cyInputLabelGap
	}
	r.frameTop = frameTop

	i.decor.Move(fyne.NewPos(r.frameX, r.frameTop))
	i.decor.Resize(fyne.NewSize(r.frameW, r.frameH))

	cur := r.frameTop + r.frameH
	r.helpTop = 0
	r.helpHeight = 0
	if i.help != "" {
		m := fyne.MeasureText(i.help, cyInputHelpSize, fyne.TextStyle{})
		r.helpTop = cur + cyInputHelpGap
		r.helpHeight = m.Height
		r.helpText.Move(fyne.NewPos(r.frameX, r.helpTop))
		r.helpText.Resize(fyne.NewSize(fyne.Max(w-2*r.frameX, 0), m.Height))
		cur = r.helpTop + m.Height
	}
	r.errorTop = 0
	r.errorHeight = 0
	if i.errorMsg != "" {
		m := fyne.MeasureText(i.errorMsg, cyInputErrorSize, fyne.TextStyle{})
		r.errorTop = cur + cyInputErrorGap
		r.errorHeight = m.Height
		r.errorText.Move(fyne.NewPos(r.frameX, r.errorTop))
		r.errorText.Resize(fyne.NewSize(fyne.Max(w-2*r.frameX, 0), m.Height))
		cur = r.errorTop + m.Height
	}
	if i.help == "" && i.errorMsg == "" {
		cur += cyInputGlowMargin
	}
	r.totalHeight = cur
}

func (r *cyInputRenderer) MinSize() fyne.Size {
	i := r.input
	width := r.input.decor.MinSize().Width + 2*cyInputGlowMargin
	height := cyInputGlowMargin
	if i.label != "" {
		lw := fyne.MeasureText(i.label, cyInputLabelSize, fyne.TextStyle{Bold: true}).Width
		if i.required {
			lw += 2 + fyne.MeasureText("*", cyInputLabelSize, fyne.TextStyle{Bold: true}).Width
		}
		if w := r.frameX + lw + cyInputGlowMargin; w > width {
			width = w
		}
		height = cyInputLabelRowHeight + cyInputLabelGap
	}
	height += i.minHeight
	if i.help != "" {
		hw := fyne.MeasureText(i.help, cyInputHelpSize, fyne.TextStyle{}).Width
		if w := 2*r.frameX + hw; w > width {
			width = w
		}
		height += cyInputHelpGap + fyne.MeasureText(i.help, cyInputHelpSize, fyne.TextStyle{}).Height
	}
	if i.errorMsg != "" {
		ew := fyne.MeasureText(i.errorMsg, cyInputErrorSize, fyne.TextStyle{}).Width
		if w := 2*r.frameX + ew; w > width {
			width = w
		}
		height += cyInputErrorGap + fyne.MeasureText(i.errorMsg, cyInputErrorSize, fyne.TextStyle{}).Height
	}
	if i.help == "" && i.errorMsg == "" {
		height += cyInputGlowMargin
	}
	return fyne.NewSize(width, height)
}

func (r *cyInputRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyInputRenderer) Destroy() {}
