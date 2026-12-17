package ui

import (
	"log"
	"math"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// C29 CyForm 表单容器（规格 §5 C29 / 附录 A C29）。
//
// 仅依赖 CyField 接口编排字段：跨列网格布局（Wide 跨全行）、校验编排、
// Submit 入口与底部动作栏。不持有业务数据、不引用具体字段组件类型。

const (
	cyFormDefaultColumns int     = 2 // 规格默认值；零值越界按 TC-C29-09 钳制为 1
	cyFormMinColumns     int     = 1
	cyFormMaxColumns     int     = 3
	cyFormDefaultGap     float32 = 14
	cyFormMinGap         float32 = 8
	cyFormMaxGap         float32 = 20

	cyFormActionMarginTop float32 = 16
	cyFormActionPadV      float32 = 14
	cyFormActionPadH      float32 = 16
	cyFormActionGap       float32 = 10
	cyFormActionBorder    float32 = 1

	cyFormSummarySize float32 = 12.5
	cyFormSummaryGap  float32 = 8
)

// FormField 是表单字段条目：Field 为 CyField 实现，Wide=true 跨全行。
type FormField struct {
	Field CyField
	Wide  bool
}

// CyFormOptions 是 C29 CyForm 的构造参数（附录 A C29）。
type CyFormOptions struct {
	Fields           []FormField
	Columns          int
	ColumnGap        float32
	RowGap           float32
	Actions          []fyne.CanvasObject
	ActionsAlign     string // "start" | "end" | "between"
	Padding          [4]float32
	ShowErrorSummary bool
	OnSubmit         func()
}

type cyFormErrorEntry struct {
	key string
	msg string
}

// CyForm 是表单容器组件。
type CyForm struct {
	widget.BaseWidget

	fields           []FormField
	columns          int
	columnGap        float32
	rowGap           float32
	actions          []fyne.CanvasObject
	actionsAlign     string
	padding          [4]float32
	showErrorSummary bool
	onSubmit         func()

	errors        []cyFormErrorEntry
	firstErrorKey string
	firstErrorMsg string

	rend *cyFormRenderer
}

func cyFormNormalizeColumns(v int) int {
	if v < cyFormMinColumns {
		log.Printf("[C29] Columns %d below minimum %d, clamped", v, cyFormMinColumns)
		return cyFormMinColumns
	}
	if v > cyFormMaxColumns {
		log.Printf("[C29] Columns %d above maximum %d, clamped", v, cyFormMaxColumns)
		return cyFormMaxColumns
	}
	return v
}

func cyFormNormalizeGap(v float32, name string) float32 {
	if math.IsNaN(float64(v)) || v == 0 {
		return cyFormDefaultGap
	}
	if v < cyFormMinGap {
		log.Printf("[C29] %s %v below minimum %v, clamped", name, v, cyFormMinGap)
		return cyFormMinGap
	}
	if v > cyFormMaxGap {
		log.Printf("[C29] %s %v above maximum %v, clamped", name, v, cyFormMaxGap)
		return cyFormMaxGap
	}
	return v
}

func cyFormNormalizePadding(p [4]float32) [4]float32 {
	if p == ([4]float32{}) {
		return [4]float32{0, 4, 0, 0}
	}
	out := p
	for i, v := range out {
		if math.IsNaN(float64(v)) || v < 0 {
			if !math.IsNaN(float64(v)) {
				log.Printf("[C29] Padding[%d] %v below minimum 0, clamped", i, v)
			}
			out[i] = 0
			continue
		}
		if v > 20 {
			log.Printf("[C29] Padding[%d] %v above maximum 20, clamped", i, v)
			out[i] = 20
		}
	}
	return out
}

func cyFormNormalizeActionsAlign(align string) string {
	switch align {
	case "", "end":
		return "end"
	case "start", "between":
		return align
	default:
		log.Printf("[C29] unknown ActionsAlign %q, fallback to %q", align, "end")
		return "end"
	}
}

// NewCyForm 构造表单容器。
func NewCyForm(o CyFormOptions) *CyForm {
	fields := append([]FormField(nil), o.Fields...)
	actions := append([]fyne.CanvasObject(nil), o.Actions...)
	f := &CyForm{
		fields:           fields,
		columns:          cyFormNormalizeColumns(o.Columns),
		columnGap:        cyFormNormalizeGap(o.ColumnGap, "ColumnGap"),
		rowGap:           cyFormNormalizeGap(o.RowGap, "RowGap"),
		actions:          actions,
		actionsAlign:     cyFormNormalizeActionsAlign(o.ActionsAlign),
		padding:          cyFormNormalizePadding(o.Padding),
		showErrorSummary: o.ShowErrorSummary,
		onSubmit:         o.OnSubmit,
	}
	f.ExtendBaseWidget(f)
	return f
}

// AddField 追加字段到网格末尾（wide=true 独占一行）；既有字段引用与值不变。
func (f *CyForm) AddField(field CyField, wide bool) {
	if field == nil {
		log.Printf("[C29] AddField: nil field ignored")
		return
	}
	f.fields = append(f.fields, FormField{Field: field, Wide: wide})
	if f.rend != nil {
		f.rend.syncFields()
		f.Refresh()
	}
}

// Validate 编排全部字段校验：先全量清除 → 逐字段 Validate 并对全部失败字段
// SetError（记录首个失败字段）→ 返回是否全部通过。
func (f *CyForm) Validate() bool {
	for _, ff := range f.fields {
		if ff.Field != nil {
			ff.Field.ClearError()
		}
	}
	f.errors = nil
	f.firstErrorKey = ""
	f.firstErrorMsg = ""

	var errs []cyFormErrorEntry
	for _, ff := range f.fields {
		if ff.Field == nil {
			continue
		}
		if err := ff.Field.Validate(); err != nil {
			msg := err.Error()
			ff.Field.SetError(msg)
			errs = append(errs, cyFormErrorEntry{key: ff.Field.FieldKey(), msg: msg})
		}
	}
	f.errors = errs
	if len(errs) > 0 {
		f.firstErrorKey = errs[0].key
		f.firstErrorMsg = errs[0].msg
	}
	if f.rend != nil {
		f.Refresh()
	}
	return len(errs) == 0
}

// Submit 仅在 Validate 全部通过时调用 OnSubmit。
func (f *CyForm) Submit() {
	if !f.Validate() {
		return
	}
	if f.onSubmit != nil {
		f.onSubmit()
	}
}

// ClearErrors 清除全部字段错误态、错误记录与错误汇总。
func (f *CyForm) ClearErrors() {
	for _, ff := range f.fields {
		if ff.Field != nil {
			ff.Field.ClearError()
		}
	}
	f.errors = nil
	f.firstErrorKey = ""
	f.firstErrorMsg = ""
	if f.rend != nil {
		f.Refresh()
	}
}

// SetFieldError 按字段 Key 设置单字段错误（msg 为空串清除）；未匹配记日志。
func (f *CyForm) SetFieldError(key, msg string) {
	found := false
	for _, ff := range f.fields {
		if ff.Field == nil {
			continue
		}
		if ff.Field.FieldKey() == key {
			found = true
			if msg == "" {
				ff.Field.ClearError()
			} else {
				ff.Field.SetError(msg)
			}
			break
		}
	}
	if !found {
		log.Printf("[C29] SetFieldError: unknown field key %q", key)
		return
	}

	filtered := make([]cyFormErrorEntry, 0, len(f.errors)+1)
	for _, e := range f.errors {
		if e.key != key {
			filtered = append(filtered, e)
		}
	}
	if msg != "" {
		filtered = append(filtered, cyFormErrorEntry{key: key, msg: msg})
	}
	f.errors = filtered
	if msg == "" {
		if f.firstErrorKey == key {
			if len(f.errors) > 0 {
				f.firstErrorKey = f.errors[0].key
				f.firstErrorMsg = f.errors[0].msg
			} else {
				f.firstErrorKey = ""
				f.firstErrorMsg = ""
			}
		}
	} else if f.firstErrorKey == "" {
		f.firstErrorKey = key
		f.firstErrorMsg = msg
	}
	if f.rend != nil {
		f.Refresh()
	}
}

// CreateRenderer 创建表单渲染器。
func (f *CyForm) CreateRenderer() fyne.WidgetRenderer {
	f.ExtendBaseWidget(f)
	r := newCyFormRenderer(f)
	f.rend = r
	r.Refresh()
	return r
}

// ---------------- cyFormRenderer ----------------

type cyFormRenderer struct {
	form *CyForm

	grid      *cySpanGridLayout
	fieldObjs []fyne.CanvasObject

	summaryText *canvas.Text
	actionLine  *canvas.Rectangle
	objects     []fyne.CanvasObject

	// 最近一次布局度量（供同包测试断言）。
	gridWidth      float32
	gridHeight     float32
	summaryVisible bool
	summaryTop     float32
	summaryHeight  float32
	actionTop      float32
	actionHeight   float32
	actionContentY float32
	totalHeight    float32
}

func newCyFormRenderer(f *CyForm) *cyFormRenderer {
	r := &cyFormRenderer{
		form:        f,
		grid:        newCySpanGridLayout(f.columns, f.columnGap, f.rowGap, nil),
		summaryText: canvas.NewText("", TokenColor(StatusBlocked)),
		actionLine:  canvas.NewRectangle(TokenColor(Border)),
	}
	r.summaryText.TextSize = cyFormSummarySize
	r.summaryText.Color = TokenColor(StatusBlocked)
	r.syncFields()
	return r
}

func (r *cyFormRenderer) syncFields() {
	f := r.form
	cells := make([]cySpanCell, 0, len(f.fields))
	objs := make([]fyne.CanvasObject, 0, len(f.fields))
	for _, ff := range f.fields {
		if ff.Field == nil {
			log.Printf("[C29] nil field skipped")
			continue
		}
		obj := ff.Field.CanvasObject()
		if obj == nil {
			log.Printf("[C29] field %q CanvasObject is nil, skipped", ff.Field.FieldKey())
			continue
		}
		cells = append(cells, cySpanCell{Object: obj, Span: 1, Wide: ff.Wide})
		objs = append(objs, obj)
	}
	r.grid.SetColumns(f.columns)
	r.grid.SetGaps(f.columnGap, f.rowGap)
	r.grid.SetCells(cells)
	r.fieldObjs = objs
	r.rebuildObjects()
}

func (r *cyFormRenderer) rebuildObjects() {
	objs := make([]fyne.CanvasObject, 0, len(r.fieldObjs)+2+len(r.form.actions))
	objs = append(objs, r.fieldObjs...)
	objs = append(objs, r.summaryText, r.actionLine)
	for _, a := range r.form.actions {
		if a != nil {
			objs = append(objs, a)
		}
	}
	r.objects = objs
}

func (r *cyFormRenderer) summaryString() string {
	msgs := make([]string, 0, len(r.form.errors))
	for _, e := range r.form.errors {
		if e.msg != "" {
			msgs = append(msgs, e.msg)
		}
	}
	return strings.Join(msgs, "；")
}

func (r *cyFormRenderer) Refresh() {
	f := r.form
	r.summaryText.Color = TokenColor(StatusBlocked)
	r.summaryText.TextSize = cyFormSummarySize
	r.actionLine.FillColor = TokenColor(Border)
	r.Layout(f.Size())
}

func (r *cyFormRenderer) Layout(size fyne.Size) {
	f := r.form
	w := fyne.Max(size.Width, 0)
	pad := f.padding
	innerW := fyne.Max(w-pad[3]-pad[1], 0)

	// 字段网格：按列等权 + 跨列布局，置于 Padding 字段区内。
	r.grid.place(fyne.NewSize(innerW, 0))
	for _, p := range r.grid.placements {
		if p.Index < 0 || p.Index >= len(r.fieldObjs) {
			continue
		}
		obj := r.fieldObjs[p.Index]
		obj.Move(fyne.NewPos(pad[3]+p.X, pad[0]+p.Y))
		obj.Resize(fyne.NewSize(p.W, p.H))
	}
	r.gridWidth = innerW
	r.gridHeight = r.grid.totalH

	curY := pad[0] + r.gridHeight + pad[2]

	// 错误汇总（ShowErrorSummary=true 时显示在动作栏上方）。
	r.summaryVisible = false
	r.summaryTop = 0
	r.summaryHeight = 0
	summaryText := ""
	if f.showErrorSummary {
		summaryText = r.summaryString()
	}
	if f.showErrorSummary && summaryText != "" {
		r.summaryText.Text = summaryText
		r.summaryText.TextSize = cyFormSummarySize
		r.summaryText.Color = TokenColor(StatusBlocked)
		m := fyne.MeasureText(summaryText, cyFormSummarySize, fyne.TextStyle{})
		y := curY
		if r.gridHeight > 0 {
			y += cyFormSummaryGap
		}
		r.summaryTop = y
		r.summaryHeight = m.Height
		r.summaryText.Move(fyne.NewPos(pad[3], y))
		r.summaryText.Resize(fyne.NewSize(fyne.Max(innerW, m.Width), m.Height))
		r.summaryText.Show()
		r.summaryVisible = true
		curY = y + m.Height
	} else {
		r.summaryText.Text = ""
		r.summaryText.Hide()
	}

	// 动作栏：上边框 1px border、上外边距 16、内边距 14×16。
	r.actionTop = 0
	r.actionHeight = 0
	r.actionContentY = 0
	if len(f.actions) > 0 {
		maxH := float32(0)
		for _, a := range f.actions {
			if a == nil {
				continue
			}
			if mh := a.MinSize().Height; mh > maxH {
				maxH = mh
			}
		}
		r.actionTop = curY + cyFormActionMarginTop
		r.actionHeight = cyFormActionBorder + 2*cyFormActionPadV + maxH
		r.actionContentY = r.actionTop + cyFormActionBorder + cyFormActionPadV

		r.actionLine.FillColor = TokenColor(Border)
		r.actionLine.Move(fyne.NewPos(0, r.actionTop))
		r.actionLine.Resize(fyne.NewSize(w, cyFormActionBorder))
		r.actionLine.Show()
		r.layoutActions(w, maxH)
		curY = r.actionTop + r.actionHeight
	} else {
		r.actionLine.Hide()
	}
	r.totalHeight = curY
}

func (r *cyFormRenderer) layoutActions(formWidth, maxH float32) {
	f := r.form
	innerW := fyne.Max(formWidth-2*cyFormActionPadH, 0)
	left := cyFormActionPadH

	n := len(f.actions)
	sizes := make([]fyne.Size, n)
	totalW := float32(0)
	nilCount := 0
	nonNil := 0
	for i, a := range f.actions {
		if a == nil {
			nilCount++
			continue
		}
		m := a.MinSize()
		sizes[i] = m
		totalW += m.Width
		nonNil++
	}

	place := func(i int, x float32) fyne.CanvasObject {
		a := f.actions[i]
		if a == nil {
			return nil
		}
		m := sizes[i]
		y := r.actionContentY + (maxH-m.Height)/2
		a.Move(fyne.NewPos(x, y))
		a.Resize(m)
		return a
	}

	switch f.actionsAlign {
	case "start":
		x := left
		for i, a := range f.actions {
			if a == nil {
				continue
			}
			place(i, x)
			x += sizes[i].Width + cyFormActionGap
		}
	case "between":
		if nilCount > 0 {
			totalGaps := float32(n-1) * cyFormActionGap
			flexTotal := innerW - totalW - totalGaps
			if flexTotal < 0 {
				flexTotal = 0
			}
			spacerW := flexTotal / float32(nilCount)
			x := left
			for i, a := range f.actions {
				if a == nil {
					x += spacerW + cyFormActionGap
					continue
				}
				place(i, x)
				x += sizes[i].Width + cyFormActionGap
			}
		} else if nonNil > 1 {
			gap := (innerW - totalW) / float32(nonNil-1)
			if gap < 0 {
				gap = 0
			}
			x := left
			for i, a := range f.actions {
				if a == nil {
					continue
				}
				place(i, x)
				x += sizes[i].Width + gap
			}
		} else {
			for i, a := range f.actions {
				if a != nil {
					place(i, left)
				}
			}
		}
	default: // "end"
		gapTotal := float32(0)
		if nonNil > 1 {
			gapTotal = float32(nonNil-1) * cyFormActionGap
		}
		x := left + innerW - totalW - gapTotal
		if x < left {
			x = left
		}
		for i, a := range f.actions {
			if a == nil {
				continue
			}
			place(i, x)
			x += sizes[i].Width + cyFormActionGap
		}
	}
}

func (r *cyFormRenderer) MinSize() fyne.Size {
	f := r.form
	pad := f.padding

	gridMin := r.grid.MinSize(nil)
	gridW := fyne.Max(gridMin.Width, 0)
	r.grid.place(fyne.NewSize(gridW, 0))
	gridH := r.grid.totalH

	width := pad[3] + gridW + pad[1]
	height := pad[0] + gridH + pad[2]

	summaryText := ""
	if f.showErrorSummary {
		summaryText = r.summaryString()
	}
	if summaryText != "" {
		m := fyne.MeasureText(summaryText, cyFormSummarySize, fyne.TextStyle{})
		if gridH > 0 {
			height += cyFormSummaryGap
		}
		height += m.Height
		if w := pad[3] + m.Width + pad[1]; w > width {
			width = w
		}
	}

	if len(f.actions) > 0 {
		maxH := float32(0)
		totalW := float32(0)
		nonNil := 0
		for _, a := range f.actions {
			if a == nil {
				continue
			}
			m := a.MinSize()
			if m.Height > maxH {
				maxH = m.Height
			}
			totalW += m.Width
			nonNil++
		}
		height += cyFormActionMarginTop + cyFormActionBorder + 2*cyFormActionPadV + maxH
		actionW := totalW + 2*cyFormActionPadH
		if nonNil > 1 {
			actionW += float32(nonNil-1) * cyFormActionGap
		}
		if actionW > width {
			width = actionW
		}
	}
	return fyne.NewSize(width, height)
}

func (r *cyFormRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyFormRenderer) Destroy() {}
