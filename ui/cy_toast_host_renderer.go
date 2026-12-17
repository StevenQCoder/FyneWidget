package ui

import (
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

type cyToastHostView struct {
	widget.BaseWidget

	host    *CyToastHost
	cards   []*cyToast
	objects []fyne.CanvasObject
	layout  cyTopRightLayout
	rend    *cyToastHostRenderer
}

func newCyToastHostView(h *CyToastHost, layout cyTopRightLayout) *cyToastHostView {
	v := &cyToastHostView{host: h, layout: layout}
	v.ExtendBaseWidget(v)
	return v
}

// setCards 由宿主在持有 h.mu 时调用，同步可见卡片列表。
func (v *cyToastHostView) setCards(cards []*cyToast) {
	v.cards = cards
	objs := make([]fyne.CanvasObject, 0, len(cards))
	for _, c := range cards {
		if c != nil {
			objs = append(objs, c)
		}
	}
	v.objects = objs
	if v.rend != nil {
		v.rend.cards = cards
		v.rend.objects = objs
		v.rend.Layout(v.Size())
	}
}

func (v *cyToastHostView) MinSize() fyne.Size {
	return v.layout.MinSize(v.objects)
}

func (v *cyToastHostView) CreateRenderer() fyne.WidgetRenderer {
	v.ExtendBaseWidget(v)
	r := &cyToastHostRenderer{
		view:    v,
		layout:  v.layout,
		cards:   v.cards,
		objects: v.objects,
	}
	v.rend = r
	r.Refresh()
	return r
}

// cyTopRightLayout 将卡片竖向堆叠并右上对齐：宽固定 Width、高随内容，
// 非卡片区域不参与命中（宿主本身不绘制底板、不实现 Tappable）。
type cyTopRightLayout struct {
	width float32
	top   float32
	right float32
	gap   float32
}

func (l cyTopRightLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	y := l.top
	for _, o := range objects {
		if o == nil {
			continue
		}
		m := o.MinSize()
		w := l.width
		if w <= 0 {
			w = m.Width
		}
		h := m.Height
		x := size.Width - l.right - w
		if x < 0 {
			x = 0
		}
		o.Resize(fyne.NewSize(w, h))
		o.Move(fyne.NewPos(x, y))
		y += h + l.gap
	}
}

func (l cyTopRightLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	total := float32(0)
	n := 0
	for _, o := range objects {
		if o == nil {
			continue
		}
		if n > 0 {
			total += l.gap
		}
		total += o.MinSize().Height
		n++
	}
	if n == 0 {
		return fyne.NewSize(0, 0)
	}
	w := l.width
	if w <= 0 {
		w = cyToastDefaultWidth
	}
	return fyne.NewSize(w+l.right, l.top+total)
}

type cyToastHostRenderer struct {
	view    *cyToastHostView
	layout  cyTopRightLayout
	cards   []*cyToast
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyToastHostRenderer)(nil)

func (r *cyToastHostRenderer) Layout(size fyne.Size) {
	r.layout.Layout(r.objects, size)
}

func (r *cyToastHostRenderer) MinSize() fyne.Size {
	return r.layout.MinSize(r.objects)
}

func (r *cyToastHostRenderer) Refresh() {
	for _, c := range r.cards {
		if c != nil {
			c.Refresh()
		}
	}
	if r.view != nil {
		r.Layout(r.view.Size())
	}
}

func (r *cyToastHostRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyToastHostRenderer) Destroy() {}

// ---------------- Toast 卡片 ----------------

type cyToast struct {
	widget.BaseWidget

	data     Toast
	width    float32
	onClose  func()
	onAction func()

	rend *cyToastRenderer
}

var _ fyne.Tappable = (*cyToast)(nil)

func newCyToast(data Toast, width float32) *cyToast {
	t := &cyToast{data: data, width: width}
	t.ExtendBaseWidget(t)
	return t
}

// Tapped 空实现：卡片主体吞掉点击，不穿透下层；关闭/操作按钮为更上层子控件。
func (t *cyToast) Tapped(*fyne.PointEvent) {}

func (t *cyToast) CreateRenderer() fyne.WidgetRenderer {
	t.ExtendBaseWidget(t)
	r := newCyToastRenderer(t)
	t.rend = r
	r.Refresh()
	return r
}

type cyToastRenderer struct {
	toast *cyToast

	bg        *canvas.Rectangle
	stripe    *canvas.Rectangle
	icon      *CyIcon
	titleText *canvas.Text

	descLines  [][]cyRichRun
	descTexts  []*canvas.Text
	descLayout []cyToastDescFragment // 与 descTexts 同序

	actionBtn *cyToastActionBtn
	closeBtn  *cyToastCloseBtn

	objects []fyne.CanvasObject

	width     float32
	textX     float32
	textMaxW  float32
	titleH    float32
	descLineH float32
	descH     float32
	naturalH  float32
}

type cyToastDescFragment struct {
	text  string
	bold  bool
	code  bool
	width float32
}

var _ fyne.WidgetRenderer = (*cyToastRenderer)(nil)

func newCyToastRenderer(t *cyToast) *cyToastRenderer {
	w := t.width
	if w <= 0 {
		w = cyToastDefaultWidth
	}
	closeX := w - cyToastCardPadH - cyToastCloseSize
	contentX := cyToastStripeWidth + cyToastCardPadH
	textX := contentX + cyToastIconSize + cyToastIconTextGap
	textMaxW := closeX - cyToastTextCloseGap - textX
	if textMaxW < 0 {
		textMaxW = 0
	}
	iconName, tone := cyToastTypeStyle(t.data.Type)
	r := &cyToastRenderer{
		toast:  t,
		bg:     canvas.NewRectangle(TokenColor(Surface)),
		stripe: canvas.NewRectangle(tone),
		icon:   NewCyIcon(iconName, cyToastIconSize, tone),
		titleText: func() *canvas.Text {
			txt := canvas.NewText("", TokenColor(Text))
			txt.TextSize = cyToastTitleSize
			txt.TextStyle = fyne.TextStyle{Bold: true}
			return txt
		}(),
		width:    w,
		textX:    textX,
		textMaxW: textMaxW,
	}
	r.bg.CornerRadius = cyToastCardRadius
	r.bg.StrokeWidth = 1
	r.bg.StrokeColor = TokenColor(Border)
	r.stripe.CornerRadius = 2
	r.closeBtn = newCyToastCloseBtn(func() {
		if t.onClose != nil {
			t.onClose()
		}
	})
	if t.data.Action != nil {
		r.actionBtn = newCyToastActionBtn(t.data.Action.Label, func() {
			if t.onAction != nil {
				t.onAction()
			}
		})
	}
	return r
}

func cyToastMeasureLineHeight(size float32, style fyne.TextStyle) float32 {
	return fyne.MeasureText("国Ag", size, style).Height
}

func cyToastTruncate(text string, size float32, style fyne.TextStyle, maxWidth float32) string {
	if text == "" {
		return ""
	}
	if maxWidth <= 0 {
		return ""
	}
	if fyne.MeasureText(text, size, style).Width <= maxWidth {
		return text
	}
	const ellipsis = "…"
	runes := []rune(text)
	for len(runes) > 0 {
		runes = runes[:len(runes)-1]
		cand := string(runes) + ellipsis
		if fyne.MeasureText(cand, size, style).Width <= maxWidth {
			return cand
		}
	}
	return ""
}

// cyToastWrapDesc 将 Desc 富文本（{b}/{code}/{br}）解析并按宽度折行。
func cyToastWrapDesc(desc string, fontSize float32, maxWidth float32) [][]cyRichRun {
	if desc == "" {
		return nil
	}
	logical := cyParseRichText(desc, true)
	out := make([][]cyRichRun, 0, len(logical))
	for _, line := range logical {
		if len(line) == 0 {
			out = append(out, nil)
			continue
		}
		out = append(out, cyToastWrapLine(line, fontSize, maxWidth)...)
	}
	return out
}

func cyToastRunStyle(run cyRichRun) fyne.TextStyle {
	return fyne.TextStyle{Bold: run.Bold, Monospace: run.Code}
}

func cyToastTokenize(text string) []string {
	units := make([]string, 0, len(text))
	var word strings.Builder
	flushWord := func() {
		if word.Len() > 0 {
			units = append(units, word.String())
			word.Reset()
		}
	}
	for _, r := range text {
		switch {
		case r == ' ':
			flushWord()
			units = append(units, " ")
		case r >= 0x2E80: // CJK / 全角标点：按字符断行
			flushWord()
			units = append(units, string(r))
		default:
			word.WriteRune(r)
		}
	}
	flushWord()
	return units
}

func cyToastAppendRun(line []cyRichRun, text string, bold, code bool) []cyRichRun {
	if text == "" {
		return line
	}
	if n := len(line); n > 0 && line[n-1].Bold == bold && line[n-1].Code == code {
		line[n-1].Text += text
		return line
	}
	return append(line, cyRichRun{Text: text, Bold: bold, Code: code})
}

func cyToastWrapLine(runs []cyRichRun, fontSize float32, maxWidth float32) [][]cyRichRun {
	if maxWidth <= 0 {
		return [][]cyRichRun{runs}
	}
	lines := make([][]cyRichRun, 0, 2)
	var cur []cyRichRun
	curW := float32(0)
	newLine := func() {
		lines = append(lines, cur)
		cur = nil
		curW = 0
	}
	appendUnit := func(text string, bold, code bool, width float32) {
		cur = cyToastAppendRun(cur, text, bold, code)
		curW += width
	}
	for _, run := range runs {
		style := cyToastRunStyle(run)
		for _, unit := range cyToastTokenize(run.Text) {
			unitW := fyne.MeasureText(unit, fontSize, style).Width
			if curW > 0 && curW+unitW > maxWidth+0.01 {
				newLine()
			}
			if unit == " " && curW == 0 {
				continue // 行首不保留折行产生的空格
			}
			if unitW > maxWidth+0.01 && len([]rune(unit)) > 1 {
				// 超长单词按字符拆分。
				for _, r := range unit {
					ch := string(r)
					chW := fyne.MeasureText(ch, fontSize, style).Width
					if curW > 0 && curW+chW > maxWidth+0.01 {
						newLine()
					}
					appendUnit(ch, run.Bold, run.Code, chW)
				}
				continue
			}
			appendUnit(unit, run.Bold, run.Code, unitW)
		}
	}
	if len(cur) > 0 || len(lines) == 0 {
		newLine()
	}
	return lines
}

func (r *cyToastRenderer) rebuildDesc() {
	t := r.toast
	r.descLines = nil
	r.descTexts = nil
	r.descLayout = nil

	if t.data.Desc != "" {
		r.descLines = cyToastWrapDesc(t.data.Desc, cyToastDescSize, r.textMaxW)
		descColor := TokenColor(Text2)
		for _, line := range r.descLines {
			for _, run := range line {
				if run.Text == "" {
					continue
				}
				txt := canvas.NewText(run.Text, descColor)
				txt.TextSize = cyToastDescSize
				txt.TextStyle = cyToastRunStyle(run)
				r.descTexts = append(r.descTexts, txt)
				r.descLayout = append(r.descLayout, cyToastDescFragment{
					text:  run.Text,
					bold:  run.Bold,
					code:  run.Code,
					width: fyne.MeasureText(run.Text, cyToastDescSize, cyToastRunStyle(run)).Width,
				})
			}
		}
	}

	// 计算自然高度
	titleH := float32(0)
	if t.data.Title != "" {
		titleH = cyToastMeasureLineHeight(cyToastTitleSize, fyne.TextStyle{Bold: true})
	}
	lineH := cyToastMeasureLineHeight(cyToastDescSize, fyne.TextStyle{})
	descH := float32(0)
	if t.data.Desc != "" {
		descH = float32(len(r.descLines)) * lineH
	}
	y := cyToastCardPadV
	y += titleH
	if t.data.Desc != "" {
		if titleH > 0 {
			y += cyToastDescTopGap
		}
		y += descH
	}
	if t.data.Action != nil {
		if titleH > 0 || t.data.Desc != "" {
			y += cyToastActionTopGap
		}
		y += cyToastActionHeight
	}
	y += cyToastCardPadV
	if y < cyToastCardPadV+cyToastIconSize+cyToastCardPadV {
		y = cyToastCardPadV + cyToastIconSize + cyToastCardPadV
	}

	r.titleH = titleH
	r.descLineH = lineH
	r.descH = descH
	r.naturalH = y
}

func (r *cyToastRenderer) rebuildObjects() {
	objs := make([]fyne.CanvasObject, 0, 6+len(r.descTexts))
	objs = append(objs, r.bg, r.stripe, r.icon, r.titleText)
	for _, d := range r.descTexts {
		objs = append(objs, d)
	}
	if r.actionBtn != nil {
		objs = append(objs, r.actionBtn)
	}
	objs = append(objs, r.closeBtn)
	r.objects = objs
}

func (r *cyToastRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.width, r.naturalH)
}

func (r *cyToastRenderer) Layout(size fyne.Size) {
	t := r.toast
	w := size.Width
	if w <= 0 {
		w = r.width
	}
	h := size.Height
	if h <= 0 {
		h = r.naturalH
	}

	// 卡片底与左侧色条
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(fyne.NewSize(w, h))
	stripeH := h - 2
	if stripeH < 0 {
		stripeH = 0
	}
	r.stripe.Move(fyne.NewPos(0, 1))
	r.stripe.Resize(fyne.NewSize(cyToastStripeWidth, stripeH))

	// 图标（19px，顶部对齐）
	contentX := cyToastStripeWidth + cyToastCardPadH
	r.icon.Resize(fyne.NewSize(cyToastIconSize, cyToastIconSize))
	r.icon.Move(fyne.NewPos(contentX, cyToastCardPadV+cyToastIconTop))

	// 文本区
	y := cyToastCardPadV
	if t.data.Title != "" {
		r.titleText.Move(fyne.NewPos(r.textX, y))
		y += r.titleH
	}
	if t.data.Desc != "" {
		if r.titleH > 0 {
			y += cyToastDescTopGap
		}
		idx := 0
		for _, line := range r.descLines {
			x := r.textX
			for range line {
				if idx >= len(r.descTexts) {
					break
				}
				txt := r.descTexts[idx]
				X, Y := x, y
				txt.Move(fyne.NewPos(X, Y))
				x += r.descLayout[idx].width
				idx++
			}
			y += r.descLineH
		}
	}
	if r.actionBtn != nil {
		if r.titleH > 0 || t.data.Desc != "" {
			y += cyToastActionTopGap
		}
		aw := r.actionBtn.MinSize().Width
		if r.textMaxW > 0 && aw > r.textMaxW {
			aw = r.textMaxW
		}
		r.actionBtn.Move(fyne.NewPos(r.textX, y))
		r.actionBtn.Resize(fyne.NewSize(aw, cyToastActionHeight))
		y += cyToastActionHeight
	}

	// 关闭区（热区 32×32）
	closeX := w - cyToastCardPadH - cyToastCloseSize
	if closeX < 0 {
		closeX = 0
	}
	r.closeBtn.Move(fyne.NewPos(closeX, cyToastCardPadV))
	r.closeBtn.Resize(fyne.NewSize(cyToastCloseSize, cyToastCloseSize))
}

func (r *cyToastRenderer) Refresh() {
	t := r.toast
	typ := cyToastNormalizeType(t.data.Type)
	iconName, tone := cyToastTypeStyle(typ)

	r.bg.FillColor = TokenColor(Surface)
	r.bg.StrokeColor = TokenColor(Border)
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = cyToastCardRadius
	r.stripe.FillColor = tone
	r.stripe.CornerRadius = 2

	r.icon.SetName(iconName)
	r.icon.SetColor(tone)
	r.icon.SetSize(cyToastIconSize)

	titleStyle := fyne.TextStyle{Bold: true}
	r.titleText.Text = cyToastTruncate(t.data.Title, cyToastTitleSize, titleStyle, r.textMaxW)
	r.titleText.Color = TokenColor(Text)
	r.titleText.TextSize = cyToastTitleSize
	r.titleText.TextStyle = titleStyle

	r.rebuildDesc()
	r.rebuildObjects()

	if r.actionBtn != nil {
		r.actionBtn.Refresh()
	}
	r.closeBtn.Refresh()

	r.Layout(t.Size())

	r.bg.Refresh()
	r.stripe.Refresh()
	r.icon.Refresh()
	r.titleText.Refresh()
	for _, d := range r.descTexts {
		d.Refresh()
	}
}

func (r *cyToastRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyToastRenderer) Destroy() {}

// ---------------- 操作按钮 ----------------

type cyToastActionBtn struct {
	widget.BaseWidget
	label    string
	onTapped func()

	rend *cyToastActionBtnRenderer
}

var _ fyne.Tappable = (*cyToastActionBtn)(nil)

func newCyToastActionBtn(label string, onTapped func()) *cyToastActionBtn {
	b := &cyToastActionBtn{label: label, onTapped: onTapped}
	b.ExtendBaseWidget(b)
	return b
}

func (b *cyToastActionBtn) Tapped(*fyne.PointEvent) {
	if b.onTapped != nil {
		b.onTapped()
	}
}

func (b *cyToastActionBtn) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	r := &cyToastActionBtnRenderer{
		btn: b,
		bg:  canvas.NewRectangle(color.Transparent),
		txt: canvas.NewText(b.label, TokenColor(Primary)),
	}
	r.txt.TextSize = cyToastActionFont
	r.txt.TextStyle = fyne.TextStyle{Bold: true}
	r.objects = []fyne.CanvasObject{r.bg, r.txt}
	b.rend = r
	r.Refresh()
	return r
}

type cyToastActionBtnRenderer struct {
	btn     *cyToastActionBtn
	bg      *canvas.Rectangle
	txt     *canvas.Text
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyToastActionBtnRenderer)(nil)

func (r *cyToastActionBtnRenderer) MinSize() fyne.Size {
	w := fyne.MeasureText(r.btn.label, cyToastActionFont, fyne.TextStyle{Bold: true}).Width
	if w < 44 {
		w = 44
	}
	return fyne.NewSize(w, cyToastActionHeight)
}

func (r *cyToastActionBtnRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	m := fyne.MeasureText(r.btn.label, cyToastActionFont, fyne.TextStyle{Bold: true})
	r.txt.Move(fyne.NewPos(0, (size.Height-m.Height)/2))
}

func (r *cyToastActionBtnRenderer) Refresh() {
	r.txt.Text = r.btn.label
	r.txt.TextSize = cyToastActionFont
	r.txt.TextStyle = fyne.TextStyle{Bold: true}
	r.txt.Color = TokenColor(Primary)
	r.bg.FillColor = color.Transparent
	r.bg.Refresh()
	r.txt.Refresh()
	r.Layout(r.btn.Size())
}

func (r *cyToastActionBtnRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyToastActionBtnRenderer) Destroy() {}

// ---------------- 关闭按钮 ----------------

type cyToastCloseBtn struct {
	widget.BaseWidget
	onTapped func()

	rend *cyToastCloseBtnRenderer
}

var _ fyne.Tappable = (*cyToastCloseBtn)(nil)

func newCyToastCloseBtn(onTapped func()) *cyToastCloseBtn {
	b := &cyToastCloseBtn{onTapped: onTapped}
	b.ExtendBaseWidget(b)
	return b
}

func (b *cyToastCloseBtn) Tapped(*fyne.PointEvent) {
	if b.onTapped != nil {
		b.onTapped()
	}
}

func (b *cyToastCloseBtn) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	r := &cyToastCloseBtnRenderer{
		btn:  b,
		icon: NewCyIcon("x", cyToastCloseIcon, TokenColor(Text3)),
	}
	r.objects = []fyne.CanvasObject{r.icon}
	b.rend = r
	r.Refresh()
	return r
}

type cyToastCloseBtnRenderer struct {
	btn     *cyToastCloseBtn
	icon    *CyIcon
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyToastCloseBtnRenderer)(nil)

func (r *cyToastCloseBtnRenderer) MinSize() fyne.Size {
	return fyne.NewSize(cyToastCloseSize, cyToastCloseSize)
}

func (r *cyToastCloseBtnRenderer) Layout(size fyne.Size) {
	r.icon.Resize(fyne.NewSize(cyToastCloseIcon, cyToastCloseIcon))
	r.icon.Move(fyne.NewPos((size.Width-cyToastCloseIcon)/2, (size.Height-cyToastCloseIcon)/2))
}

func (r *cyToastCloseBtnRenderer) Refresh() {
	r.icon.SetColor(TokenColor(Text3))
	r.icon.SetSize(cyToastCloseIcon)
	r.icon.Refresh()
	r.Layout(r.btn.Size())
}

func (r *cyToastCloseBtnRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyToastCloseBtnRenderer) Destroy() {}
