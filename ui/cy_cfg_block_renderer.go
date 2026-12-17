package ui

import (
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

type cfgSectionTitle struct {
	widget.BaseWidget

	title   string
	hint    string
	compact bool
	rend    *cfgSectionTitleRenderer
}

func newCfgSectionTitle(title, hint string, compact bool) *cfgSectionTitle {
	t := &cfgSectionTitle{title: title, hint: hint, compact: compact}
	t.ExtendBaseWidget(t)
	return t
}

func (t *cfgSectionTitle) fontSize() float32 {
	if t.compact {
		return cfgTitleFontCompact
	}
	return cfgTitleFontWide
}

func (t *cfgSectionTitle) hintSize() float32 {
	if t.compact {
		return cfgHintFontCompact
	}
	return cfgHintFontWide
}

func (t *cfgSectionTitle) CreateRenderer() fyne.WidgetRenderer {
	t.ExtendBaseWidget(t)
	r := &cfgSectionTitleRenderer{
		title: t,
		bar:   canvas.NewRectangle(TokenColor(Primary)),
		text:  canvas.NewText(t.title, TokenColor(Primary)),
		hint:  canvas.NewText(t.hint, TokenColor(Text3)),
	}
	r.bar.CornerRadius = cfgTitleBarWidth / 2
	r.text.TextStyle = fyne.TextStyle{Bold: true}
	r.objects = []fyne.CanvasObject{r.bar, r.text, r.hint}
	t.rend = r
	r.Refresh()
	return r
}

type cfgSectionTitleRenderer struct {
	title   *cfgSectionTitle
	bar     *canvas.Rectangle
	text    *canvas.Text
	hint    *canvas.Text
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cfgSectionTitleRenderer)(nil)

func (r *cfgSectionTitleRenderer) Layout(size fyne.Size) {
	t := r.title
	barColor := TokenColor(Primary)
	if barColor == nil {
		barColor = r.bar.FillColor
	}
	r.bar.FillColor = barColor
	r.bar.Refresh()

	titleSize := t.fontSize()
	titleStyle := fyne.TextStyle{Bold: true}
	titleM := fyne.MeasureText(t.title, titleSize, titleStyle)
	lineH := max32(titleM.Height, t.fontSize()*1.3)
	r.text.Text = t.title
	r.text.TextSize = titleSize
	r.text.Color = TokenColor(Primary)
	r.text.Move(fyne.NewPos(cfgTitleTextX, 0))
	r.text.Resize(fyne.NewSize(titleM.Width, lineH))
	r.text.Refresh()

	r.bar.Move(fyne.NewPos(0, 0))
	r.bar.Resize(fyne.NewSize(cfgTitleBarWidth, lineH))

	hintSize := t.hintSize()
	hintStyle := fyne.TextStyle{}
	hintM := fyne.MeasureText(t.hint, hintSize, hintStyle)
	hintX := cfgTitleTextX + titleM.Width + cfgTitleHintGap
	if t.hint == "" || hintX >= max32(size.Width, 0) {
		r.hint.Hide()
	} else {
		r.hint.Show()
		r.hint.Text = t.hint
		r.hint.TextSize = hintSize
		r.hint.Color = TokenColor(Text3)
		r.hint.Move(fyne.NewPos(hintX, (lineH-hintM.Height)/2))
		r.hint.Resize(fyne.NewSize(hintM.Width, hintM.Height))
		r.hint.Refresh()
	}
}

func (r *cfgSectionTitleRenderer) MinSize() fyne.Size {
	t := r.title
	titleM := fyne.MeasureText(t.title, t.fontSize(), fyne.TextStyle{Bold: true})
	w := cfgTitleTextX + titleM.Width
	h := max32(titleM.Height, t.fontSize()*1.3)
	if t.hint != "" {
		hintM := fyne.MeasureText(t.hint, t.hintSize(), fyne.TextStyle{})
		w += cfgTitleHintGap + hintM.Width
		if hintM.Height > h {
			h = hintM.Height
		}
	}
	return fyne.NewSize(w, h)
}

func (r *cfgSectionTitleRenderer) Refresh() {
	r.hint.Text = r.title.hint
	r.text.Text = r.title.title
	if sz := r.title.Size(); sz.Width > 0 || sz.Height > 0 {
		r.Layout(sz)
	} else {
		r.hint.Hide()
		r.bar.FillColor = TokenColor(Primary)
		r.bar.Refresh()
		r.text.Color = TokenColor(Primary)
		r.text.Refresh()
		r.hint.Color = TokenColor(Text3)
		r.hint.Refresh()
	}
}

func (r *cfgSectionTitleRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cfgSectionTitleRenderer) Destroy()                     {}

// ---------------- 状态推送面板 ----------------

type cfgPushPanel struct {
	widget.BaseWidget

	desc    string
	valid   bool
	compact bool
	input   *CyInput
	saveBtn *CyButton
	rend    *cfgPushPanelRenderer
}

func newCfgPushPanel(desc string, valid, compact bool, input *CyInput, saveBtn *CyButton) *cfgPushPanel {
	p := &cfgPushPanel{desc: desc, valid: valid, compact: compact, input: input, saveBtn: saveBtn}
	p.ExtendBaseWidget(p)
	return p
}

func (p *cfgPushPanel) metrics() (padV, padH, descSize, descGap, stateGap, stateFont float32) {
	if p.compact {
		return cfgPushPadVComp, cfgPushPadHComp, cfgPushDescComp, cfgPushDescGapComp, cfgPushStateGapC, cfgPushStateFontC
	}
	return cfgPushPadVWide, cfgPushPadHNWide, cfgPushDescWide, cfgPushDescGapWide, cfgPushStateGapW, cfgPushStateFontW
}

func (p *cfgPushPanel) descLineHeight() float32 {
	if p.compact {
		return cfgPushDescComp * cfgPushDescLHComp
	}
	return cfgPushDescWide * cfgPushDescLHWide
}

func (p *cfgPushPanel) stateLabel() string {
	if p.valid {
		return cyTr("cfg.pushStateOK")
	}
	return cyTr("cfg.pushStateBad")
}

// HeightForWidth 返回给定宽度下推送面板所需高度（说明文换行 + 输入行 + 状态行）。
func (p *cfgPushPanel) HeightForWidth(width float32) float32 {
	if p == nil {
		return 0
	}
	if width <= 0 {
		width = cfgBlockFallbackMinW
	}
	_, padH, descSize, descGap, stateGap, stateFont := p.metrics()
	innerW := max32(width-2*padH, 0)
	lines := cyOptionWrapText(p.desc, descSize, fyne.TextStyle{}, innerW)
	descH := float32(len(lines)) * p.descLineHeight()

	inputH := float32(0)
	if p.input != nil {
		inputH = p.input.MinSize().Height
	}
	saveH := float32(0)
	if p.saveBtn != nil {
		saveH = p.saveBtn.MinSize().Height
	}
	rowH := max32(inputH, saveH)
	stateH := fyne.MeasureText(p.stateLabel(), stateFont, fyne.TextStyle{Bold: true}).Height
	if cfgPushStateIcon > stateH {
		stateH = cfgPushStateIcon
	}
	padV, _, _, _, _, _ := p.metrics()
	return padV*2 + descH + descGap + rowH + stateGap + stateH
}

func (p *cfgPushPanel) MinSize() fyne.Size {
	return fyne.NewSize(0, p.HeightForWidth(cfgBlockFallbackMinW))
}

func (p *cfgPushPanel) CreateRenderer() fyne.WidgetRenderer {
	p.ExtendBaseWidget(p)
	r := &cfgPushPanelRenderer{
		panel: p,
		box:   canvas.NewRectangle(TokenColor(Surface2)),
	}
	r.box.CornerRadius = cfgPushBoxRadius
	r.box.StrokeWidth = 1
	r.objects = nil
	r.stateIcon = NewCyIcon("check", cfgPushStateIcon, TokenColor(StatusDone))
	r.stateText = canvas.NewText("", TokenColor(StatusDone))
	r.stateText.TextStyle = fyne.TextStyle{Bold: true}
	p.rend = r
	r.Refresh()
	return r
}

type cfgPushPanelRenderer struct {
	panel     *cfgPushPanel
	box       *canvas.Rectangle
	descTexts []*canvas.Text
	stateIcon *CyIcon
	stateText *canvas.Text
	objects   []fyne.CanvasObject
	descLines []string
}

var _ fyne.WidgetRenderer = (*cfgPushPanelRenderer)(nil)

func (r *cfgPushPanelRenderer) ensureDescTexts(n int) []*canvas.Text {
	for len(r.descTexts) < n {
		r.descTexts = append(r.descTexts, canvas.NewText("", TokenColor(Text2)))
	}
	if len(r.descTexts) > n {
		r.descTexts = r.descTexts[:n]
	}
	return r.descTexts
}

func (r *cfgPushPanelRenderer) rebuildObjects() {
	p := r.panel
	objs := make([]fyne.CanvasObject, 0, 5+len(r.descTexts))
	objs = append(objs, r.box)
	for _, t := range r.descTexts {
		objs = append(objs, t)
	}
	objs = append(objs, r.stateIcon, r.stateText)
	if p.input != nil {
		objs = append(objs, p.input)
	}
	if p.saveBtn != nil {
		objs = append(objs, p.saveBtn)
	}
	r.objects = objs
}

func (r *cfgPushPanelRenderer) styleState() {
	p := r.panel
	iconName := "alert"
	col := TokenColor(StatusBlocked)
	if p.valid {
		iconName = "check"
		col = TokenColor(StatusDone)
	}
	if col == nil {
		col = TokenColor(StatusBlocked)
	}
	_, _, _, _, _, stateFont := p.metrics()
	r.stateIcon.SetName(iconName)
	r.stateIcon.SetColor(col)
	r.stateIcon.SetSize(cfgPushStateIcon)
	r.stateText.Text = p.stateLabel()
	r.stateText.TextSize = stateFont
	r.stateText.Color = col
	r.stateText.TextStyle = fyne.TextStyle{Bold: true}
	r.stateText.Refresh()
}

func (r *cfgPushPanelRenderer) Layout(size fyne.Size) {
	p := r.panel
	w := max32(size.Width, 0)
	padV, padH, descSize, descGap, stateGap, stateFont := p.metrics()
	innerW := max32(w-2*padH, 0)
	r.styleState()

	// 外框
	r.box.FillColor = TokenColor(Surface2)
	r.box.StrokeColor = TokenColor(Border)
	r.box.StrokeWidth = 1
	r.box.CornerRadius = cfgPushBoxRadius
	r.box.Move(fyne.NewPos(0, 0))
	r.box.Resize(fyne.NewSize(w, max32(size.Height, 0)))
	r.box.Refresh()

	// 说明文（按宽度换行）
	lineH := p.descLineHeight()
	descLines := cyOptionWrapText(p.desc, descSize, fyne.TextStyle{}, innerW)
	r.descLines = descLines
	texts := r.ensureDescTexts(len(descLines))
	for i, t := range texts {
		t.Text = descLines[i]
		t.TextSize = descSize
		t.Color = TokenColor(Text2)
		t.TextStyle = fyne.TextStyle{}
		t.Move(fyne.NewPos(padH, padV+float32(i)*lineH))
		tw := fyne.MeasureText(descLines[i], descSize, fyne.TextStyle{}).Width
		t.Resize(fyne.NewSize(tw, lineH))
		t.Refresh()
	}

	y := padV + float32(len(descLines))*lineH + descGap

	// 输入框 + 保存接口
	if p.input != nil && p.saveBtn != nil {
		inputMin := p.input.MinSize()
		saveMin := p.saveBtn.MinSize()
		rowH := max32(inputMin.Height, saveMin.Height)
		inputW := max32(innerW-saveMin.Width-cfgBlockInputRowGap, 0)
		p.input.Move(fyne.NewPos(padH, y))
		p.input.Resize(fyne.NewSize(inputW, inputMin.Height))
		saveX := padH + innerW - saveMin.Width
		if saveX < padH {
			saveX = padH
		}
		saveY := y + (rowH-saveMin.Height)/2
		p.saveBtn.Move(fyne.NewPos(saveX, saveY))
		p.saveBtn.Resize(fyne.NewSize(saveMin.Width, saveMin.Height))
		y += rowH
	} else if p.input != nil {
		inputMin := p.input.MinSize()
		p.input.Move(fyne.NewPos(padH, y))
		p.input.Resize(fyne.NewSize(innerW, inputMin.Height))
		y += inputMin.Height
	} else if p.saveBtn != nil {
		saveMin := p.saveBtn.MinSize()
		p.saveBtn.Move(fyne.NewPos(padH, y))
		p.saveBtn.Resize(fyne.NewSize(saveMin.Width, saveMin.Height))
		y += saveMin.Height
	}

	y += stateGap

	// 校验状态行
	stateTextH := fyne.MeasureText(p.stateLabel(), stateFont, fyne.TextStyle{Bold: true}).Height
	stateH := max32(stateTextH, cfgPushStateIcon)
	r.stateIcon.Move(fyne.NewPos(padH, y+(stateH-cfgPushStateIcon)/2))
	r.stateIcon.Resize(fyne.NewSize(cfgPushStateIcon, cfgPushStateIcon))
	stateW := fyne.MeasureText(p.stateLabel(), stateFont, fyne.TextStyle{Bold: true}).Width
	r.stateText.Move(fyne.NewPos(padH+cfgPushStateIcon+cfgPushStateGap, y+(stateH-stateTextH)/2))
	r.stateText.Resize(fyne.NewSize(stateW, stateTextH))

	r.rebuildObjects()
}

func (r *cfgPushPanelRenderer) MinSize() fyne.Size {
	return r.panel.MinSize()
}

func (r *cfgPushPanelRenderer) Refresh() {
	p := r.panel
	if p.input != nil {
		p.input.Refresh()
	}
	if p.saveBtn != nil {
		p.saveBtn.Refresh()
	}
	r.styleState()
	if sz := p.Size(); sz.Width > 0 || sz.Height > 0 {
		r.Layout(sz)
	} else {
		// 尚未布局时也建立说明文行与对象列表，便于绘制/测试检查。
		_, padH, descSize, _, _, _ := p.metrics()
		lines := cyOptionWrapText(p.desc, descSize, fyne.TextStyle{}, max32(cfgBlockFallbackMinW-2*padH, 0))
		r.descLines = lines
		texts := r.ensureDescTexts(len(lines))
		for i, t := range texts {
			t.Text = lines[i]
			t.TextSize = descSize
			t.Color = TokenColor(Text2)
			t.Refresh()
		}
		r.box.FillColor = TokenColor(Surface2)
		r.box.StrokeColor = TokenColor(Border)
		r.box.StrokeWidth = 1
		r.box.CornerRadius = cfgPushBoxRadius
		r.box.Refresh()
		r.rebuildObjects()
	}
}

func (r *cfgPushPanelRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cfgPushPanelRenderer) Destroy()                     {}

// ---------------- 协议提示条 ----------------

type cfgNote struct {
	widget.BaseWidget

	text    string
	compact bool
	rend    *cfgNoteRenderer
}

func newCfgNote(text string, compact bool) *cfgNote {
	n := &cfgNote{text: text, compact: compact}
	n.ExtendBaseWidget(n)
	return n
}

func (n *cfgNote) metrics() (padV, padH, fontSize float32) {
	if n.compact {
		return cfgNotePadVCompact, cfgNotePadHCompact, cfgNoteFontCompact
	}
	return cfgNotePadVWide, cfgNotePadHWide, cfgNoteFontWide
}

func (n *cfgNote) lineHeight() float32 {
	if n.compact {
		return cfgNoteFontCompact * cfgNoteLHCompact
	}
	return cfgNoteFontWide * cfgNoteLHWide
}

// HeightForWidth 返回给定宽度下提示条高度（文本自动换行）。
func (n *cfgNote) HeightForWidth(width float32) float32 {
	if n == nil {
		return 0
	}
	if width <= 0 {
		width = cfgBlockFallbackMinW
	}
	padV, padH, fontSize := n.metrics()
	textW := max32(width-2*padH-cfgNoteIconSize-cfgNoteIconGap, 0)
	lines := cyOptionWrapText(n.text, fontSize, fyne.TextStyle{}, textW)
	textH := float32(len(lines)) * n.lineHeight()
	if cfgNoteIconSize > textH {
		textH = cfgNoteIconSize
	}
	return padV*2 + textH
}

func (n *cfgNote) MinSize() fyne.Size {
	return fyne.NewSize(0, n.HeightForWidth(cfgBlockFallbackMinW))
}

func (n *cfgNote) CreateRenderer() fyne.WidgetRenderer {
	n.ExtendBaseWidget(n)
	r := &cfgNoteRenderer{
		note: n,
		box:  canvas.NewRectangle(TokenColor(Surface2)),
		icon: NewCyIcon("info", cfgNoteIconSize, TokenColor(Primary)),
	}
	r.box.CornerRadius = cfgNoteBoxRadius
	r.note.rend = r
	r.Refresh()
	return r
}

type cfgNoteRenderer struct {
	note      *cfgNote
	box       *canvas.Rectangle
	icon      *CyIcon
	texts     []*canvas.Text
	objects   []fyne.CanvasObject
	textLines []string
}

var _ fyne.WidgetRenderer = (*cfgNoteRenderer)(nil)

func (r *cfgNoteRenderer) ensureTexts(n int) []*canvas.Text {
	for len(r.texts) < n {
		r.texts = append(r.texts, canvas.NewText("", TokenColor(Text2)))
	}
	if len(r.texts) > n {
		r.texts = r.texts[:n]
	}
	return r.texts
}

func (r *cfgNoteRenderer) rebuildObjects() {
	r.objects = r.objects[:0]
	r.objects = append(r.objects, r.box, r.icon)
	for _, t := range r.texts {
		r.objects = append(r.objects, t)
	}
}

func (r *cfgNoteRenderer) Layout(size fyne.Size) {
	n := r.note
	w := max32(size.Width, 0)
	padV, padH, fontSize := n.metrics()
	lineH := n.lineHeight()
	textX := padH + cfgNoteIconSize + cfgNoteIconGap
	textW := max32(w-padH-textX, 0)

	r.box.FillColor = TokenColor(Surface2)
	r.box.Move(fyne.NewPos(0, 0))
	r.box.Resize(fyne.NewSize(w, max32(size.Height, 0)))
	r.box.Refresh()

	r.icon.SetName("info")
	r.icon.SetColor(TokenColor(Primary))
	r.icon.SetSize(cfgNoteIconSize)
	iconY := padV
	r.icon.Move(fyne.NewPos(padH, iconY))
	r.icon.Resize(fyne.NewSize(cfgNoteIconSize, cfgNoteIconSize))

	lines := cyOptionWrapText(n.text, fontSize, fyne.TextStyle{}, textW)
	r.textLines = lines
	texts := r.ensureTexts(len(lines))
	for i, t := range texts {
		t.Text = lines[i]
		t.TextSize = fontSize
		t.Color = TokenColor(Text2)
		t.TextStyle = fyne.TextStyle{}
		t.Move(fyne.NewPos(textX, padV+float32(i)*lineH))
		lw := fyne.MeasureText(lines[i], fontSize, fyne.TextStyle{}).Width
		t.Resize(fyne.NewSize(lw, lineH))
		t.Refresh()
	}
	r.rebuildObjects()
}

func (r *cfgNoteRenderer) MinSize() fyne.Size {
	return r.note.MinSize()
}

func (r *cfgNoteRenderer) Refresh() {
	n := r.note
	r.box.FillColor = TokenColor(Surface2)
	r.box.CornerRadius = cfgNoteBoxRadius
	r.box.Refresh()
	r.icon.SetColor(TokenColor(Primary))
	if sz := n.Size(); sz.Width > 0 || sz.Height > 0 {
		r.Layout(sz)
		return
	}
	_, padH, fontSize := n.metrics()
	textW := max32(cfgBlockFallbackMinW-2*padH-cfgNoteIconSize-cfgNoteIconGap, 0)
	lines := cyOptionWrapText(n.text, fontSize, fyne.TextStyle{}, textW)
	r.textLines = lines
	texts := r.ensureTexts(len(lines))
	for i, t := range texts {
		t.Text = lines[i]
		t.TextSize = fontSize
		t.Color = TokenColor(Text2)
		t.Refresh()
	}
	r.rebuildObjects()
}

func (r *cfgNoteRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cfgNoteRenderer) Destroy()                     {}

// ---------------- 共享小工具 ----------------

// cfgObjectHeightForWidth 返回对象在给定宽度下的高度：优先 HeightForWidth，否则 MinSize。
func cfgObjectHeightForWidth(obj fyne.CanvasObject, width float32) float32 {
	if obj == nil {
		return 0
	}
	if h, ok := obj.(interface{ HeightForWidth(float32) float32 }); ok {
		return h.HeightForWidth(width)
	}
	return obj.MinSize().Height
}

func max32(a, b float32) float32 {
	if math.IsNaN(float64(a)) {
		return b
	}
	if a < b {
		return b
	}
	return a
}
