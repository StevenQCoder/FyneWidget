package ui

import (
	"image/color"
	"log"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// C15 CyAlert 提示条（规格 §5 C15 / 附录 A C15）。
//
// 左侧图标 + 标题 + 富文本说明（{b}/{code}/\n）+ 右侧行动作；无关闭按钮。
// 颜色 + 图标 + 文字三重编码，告警文案可独立传达信息。

const (
	cyAlertRadius           float32 = 9
	cyAlertSummaryRadius    float32 = 10
	cyAlertPadVNormal       float32 = 9
	cyAlertPadHNormal       float32 = 12
	cyAlertPadVSummary      float32 = 10
	cyAlertPadHSummary      float32 = 13
	cyAlertIconSizeNormal   float32 = 20
	cyAlertIconSizeSummary  float32 = 24
	cyAlertTitleSizeNormal  float32 = 14
	cyAlertTitleSizeSummary float32 = 15
	cyAlertDescSizeNormal   float32 = 12.5
	cyAlertDescSizeSummary  float32 = 13.5
	cyAlertLineHeightFactor float32 = 1.65
	cyAlertIconTextGap      float32 = 10
	cyAlertSummaryGap       float32 = 8
	cyAlertTitleDescGap     float32 = 4
	cyAlertSummaryTitleGap  float32 = 2
	cyAlertActionGap        float32 = 12
	cyAlertActionSpacing    float32 = 8
	cyAlertActionHeight     float32 = 44
	cyAlertActionVisualH    float32 = 38
	cyAlertActionRadius     float32 = 7
	cyAlertActionFontSize   float32 = 13
	cyAlertActionPadH       float32 = 12
	cyAlertMinHeight        float32 = 52
	cyAlertDescMinWidthCap  float32 = 320
)

// 规格 §5 C15 声明的 summary 变体描边色（warn/ok 同色系微调）。
var (
	cyAlertSummaryWarnBorder = color.NRGBA{R: 0xf5, G: 0xdf, B: 0xae, A: 0xff}
	cyAlertSummaryOkBorder   = color.NRGBA{R: 0xb9, G: 0xe6, B: 0xc8, A: 0xff}
	cyAlertActionBg          = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xd9} // 白 85% 底
	cyAlertWhite             = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
)

// AlertAction 是提示条行动作（附录 A 冻结）。
type AlertAction struct {
	Label    string
	OnTapped func()
}

// AlertData 是 SetAlert 的入参（附录 A 冻结；Summary 为可选摘要文本，非空时启用 summary 紧凑样式）。
type AlertData struct {
	Type, Title, Description, Summary, Icon string
	Actions                                 []AlertAction
}

// CyAlertOptions 是 C15 CyAlert 的构造参数（使用说明 §5.1）。
type CyAlertOptions struct {
	Type        string
	Icon        string
	Title       string
	Description string
	Summary     bool
	Actions     []AlertAction
}

// CyAlert 是提示条组件。
type CyAlert struct {
	widget.BaseWidget

	typeName    string
	icon        string
	title       string
	description string
	summary     bool
	summaryText string
	actions     []AlertAction
	actionRev   uint64

	rend *cyAlertRenderer
}

// NewCyAlert 构造提示条。Type 缺省 "info"，非法值回退 info 并记日志；
// Icon 缺省按 Type 映射（warn/error→alert、ok→check、info→info），表外名称回退 info。
func NewCyAlert(o CyAlertOptions) *CyAlert {
	typ := cyAlertNormalizeType(o.Type)
	a := &CyAlert{
		typeName:    typ,
		icon:        cyAlertNormalizeIcon(o.Icon, typ),
		title:       o.Title,
		description: o.Description,
		summary:     o.Summary,
		actions:     append([]AlertAction(nil), o.Actions...),
		actionRev:   1,
	}
	a.ExtendBaseWidget(a)
	return a
}

// SetAlert 整体替换告警内容并重算布局与样式（无关闭按钮，条件解除由外层隐藏）。
func (a *CyAlert) SetAlert(data AlertData) {
	typ := cyAlertNormalizeType(data.Type)
	a.typeName = typ
	a.icon = cyAlertNormalizeIcon(data.Icon, typ)
	a.title = data.Title
	a.description = data.Description
	a.summary = data.Summary != ""
	a.summaryText = data.Summary
	a.actions = append([]AlertAction(nil), data.Actions...)
	a.actionRev++
	a.Refresh()
}

func cyAlertNormalizeType(typ string) string {
	switch typ {
	case "warn", "error", "ok", "info":
		return typ
	case "":
		return "info"
	default:
		log.Printf("[C15] invalid Type %q, fallback to %q", typ, "info")
		return "info"
	}
}

func cyAlertDefaultIcon(typ string) string {
	switch typ {
	case "warn", "error":
		return "alert"
	case "ok":
		return "check"
	default:
		return "info"
	}
}

func cyAlertNormalizeIcon(icon, typ string) string {
	if icon == "" {
		return cyAlertDefaultIcon(typ)
	}
	if !cyIsIconName(icon) {
		log.Printf("[C15] unknown Icon %q, fallback to %q", icon, "info")
		return "info"
	}
	return icon
}

type cyAlertPalette struct {
	bg, border, text color.Color
}

func cyAlertPaletteFor(typ string, summary bool) cyAlertPalette {
	var p cyAlertPalette
	switch typ {
	case "warn":
		p = cyAlertPalette{bg: TokenColor(AlertWarnBg), border: TokenColor(AlertWarnBorder), text: TokenColor(AlertWarnText)}
		if summary {
			p.border = cyAlertSummaryWarnBorder
		}
	case "error":
		p = cyAlertPalette{bg: TokenColor(AlertErrorBg), border: TokenColor(AlertErrorBorder), text: TokenColor(AlertErrorText)}
	case "ok":
		p = cyAlertPalette{bg: TokenColor(AlertOkBg), border: TokenColor(AlertOkBorder), text: TokenColor(AlertOkText)}
		if summary {
			p.border = cyAlertSummaryOkBorder
		}
	default:
		p = cyAlertPalette{bg: TokenColor(AlertInfoBg), border: TokenColor(AlertInfoBorder), text: TokenColor(AlertInfoText)}
	}
	if p.bg == nil {
		p.bg = cyAlertWhite
	}
	if p.border == nil {
		p.border = TokenColor(Border)
	}
	if p.text == nil {
		p.text = TokenColor(Text)
	}
	return p
}

// cyAlertRun 是解析后的富文本片段。
type cyAlertRun struct {
	Text string
	Bold bool
	Mono bool
}

type cyAlertLine []cyAlertRun

func (l *cyAlertLine) appendRun(text string, bold, mono bool) {
	if text == "" {
		return
	}
	n := len(*l)
	if n > 0 && (*l)[n-1].Bold == bold && (*l)[n-1].Mono == mono {
		(*l)[n-1].Text += text
		return
	}
	*l = append(*l, cyAlertRun{Text: text, Bold: bold, Mono: mono})
}

// cyAlertParseRichText 仅解析 {b}…{/b}、{code}…{/code} 与 \n；
// 其余标记（如 HTML/Markdown）按普通文本原样保留，不 panic。
func cyAlertParseRichText(text string) []cyAlertLine {
	if text == "" {
		return nil
	}
	var lines []cyAlertLine
	cur := cyAlertLine{}
	boldDepth, codeDepth := 0, 0
	var buf strings.Builder
	flush := func() {
		if buf.Len() > 0 {
			cur.appendRun(buf.String(), boldDepth > 0, codeDepth > 0)
			buf.Reset()
		}
	}
	for i := 0; i < len(text); {
		rest := text[i:]
		switch {
		case strings.HasPrefix(rest, "{b}"):
			flush()
			boldDepth++
			i += len("{b}")
		case strings.HasPrefix(rest, "{/b}"):
			flush()
			if boldDepth > 0 {
				boldDepth--
				i += len("{/b}")
			} else {
				buf.WriteString("{")
				i++
			}
		case strings.HasPrefix(rest, "{code}"):
			flush()
			codeDepth++
			i += len("{code}")
		case strings.HasPrefix(rest, "{/code}"):
			flush()
			if codeDepth > 0 {
				codeDepth--
				i += len("{/code}")
			} else {
				buf.WriteString("{")
				i++
			}
		case rest[0] == '\n':
			flush()
			lines = append(lines, cur)
			cur = cyAlertLine{}
			i++
		default:
			// 按字节推进但保留完整 UTF-8 字符。
			_, size := cyAlertDecodeRuneSize(rest)
			buf.WriteString(rest[:size])
			i += size
		}
	}
	flush()
	lines = append(lines, cur)
	return lines
}

func cyAlertDecodeRuneSize(s string) (rune, int) {
	for i := 1; i <= len(s); i++ {
		// UTF-8 续字节以 10 开头，遇到非续字节即为完整字符边界。
		if i == len(s) || (s[i]&0xc0) != 0x80 {
			return 0, i
		}
	}
	return 0, len(s)
}

func cyAlertRunStyle(run cyAlertRun) fyne.TextStyle {
	return fyne.TextStyle{Bold: run.Bold, Monospace: run.Mono}
}

// cyAlertWrapLines 在给定宽度内对富文本行做按字符换行；maxWidth <= 0 不自动换行。
func cyAlertWrapLines(lines []cyAlertLine, fontSize, maxWidth float32) []cyAlertLine {
	var out []cyAlertLine
	for _, line := range lines {
		if len(line) == 0 {
			out = append(out, cyAlertLine{})
			continue
		}
		if maxWidth <= 0 {
			out = append(out, append(cyAlertLine(nil), line...))
			continue
		}
		cur := cyAlertLine{}
		curW := float32(0)
		for _, run := range line {
			style := cyAlertRunStyle(run)
			for _, rn := range run.Text {
				part := string(rn)
				w := fyne.MeasureText(part, fontSize, style).Width
				if curW > 0 && curW+w > maxWidth+0.01 {
					out = append(out, cur)
					cur = cyAlertLine{}
					curW = 0
				}
				cur.appendRun(part, run.Bold, run.Mono)
				curW += w
			}
		}
		out = append(out, cur)
	}
	return out
}

func cyAlertPlainText(lines []cyAlertLine) string {
	var b strings.Builder
	for i, line := range lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		for _, run := range line {
			b.WriteString(run.Text)
		}
	}
	return b.String()
}

func cyAlertMaxLineWidth(lines []cyAlertLine, fontSize float32) float32 {
	var maxW float32
	for _, line := range lines {
		var w float32
		for _, run := range line {
			w += fyne.MeasureText(run.Text, fontSize, cyAlertRunStyle(run)).Width
		}
		if w > maxW {
			maxW = w
		}
	}
	return maxW
}

type cyAlertMetrics struct {
	padV, padH   float32
	iconSize     float32
	iconGap      float32
	titleSize    float32
	descSize     float32
	titleDescGap float32
	radius       float32
	minHeight    float32
}

func cyAlertMetricsFor(summary bool) cyAlertMetrics {
	if summary {
		return cyAlertMetrics{
			padV: cyAlertPadVSummary, padH: cyAlertPadHSummary,
			iconSize: cyAlertIconSizeSummary, iconGap: cyAlertSummaryGap,
			titleSize: cyAlertTitleSizeSummary, descSize: cyAlertDescSizeSummary,
			titleDescGap: cyAlertSummaryTitleGap, radius: cyAlertSummaryRadius,
			minHeight: 0,
		}
	}
	return cyAlertMetrics{
		padV: cyAlertPadVNormal, padH: cyAlertPadHNormal,
		iconSize: cyAlertIconSizeNormal, iconGap: cyAlertIconTextGap,
		titleSize: cyAlertTitleSizeNormal, descSize: cyAlertDescSizeNormal,
		titleDescGap: cyAlertTitleDescGap, radius: cyAlertRadius,
		minHeight: cyAlertMinHeight,
	}
}

// CreateRenderer 创建提示条渲染器。
func (a *CyAlert) CreateRenderer() fyne.WidgetRenderer {
	a.ExtendBaseWidget(a)
	r := &cyAlertRenderer{
		alert: a,
		bg:    canvas.NewRectangle(TokenColor(AlertInfoBg)),
		icon:  NewCyIcon(a.icon, cyAlertIconSizeNormal, TokenColor(AlertInfoText)),
		title: canvas.NewText(a.title, TokenColor(AlertInfoText)),
	}
	r.title.TextStyle = fyne.TextStyle{Bold: true}
	a.rend = r
	r.Refresh()
	return r
}

type cyAlertRenderer struct {
	alert *CyAlert

	bg      *canvas.Rectangle
	icon    *CyIcon
	title   *canvas.Text
	summary *canvas.Text
	desc    []*canvas.Text
	buttons []*cyAlertActionButton

	actionLabels []string
	actionRev    uint64
	descLines    []cyAlertLine
	objects      []fyne.CanvasObject
}

func (r *cyAlertRenderer) actionsEnabled() bool {
	return !r.alert.summary && len(r.alert.actions) > 0
}

func (r *cyAlertRenderer) syncButtons(textColor color.Color) {
	a := r.alert
	if !r.actionsEnabled() {
		r.buttons = nil
		r.actionLabels = nil
		r.rebuildObjects()
		return
	}
	changed := r.actionRev != a.actionRev
	if !changed {
		changed = len(r.actionLabels) != len(a.actions)
	}
	if !changed {
		for i, act := range a.actions {
			if r.actionLabels[i] != act.Label {
				changed = true
				break
			}
		}
	}
	if changed {
		r.actionRev = a.actionRev
		r.buttons = make([]*cyAlertActionButton, len(a.actions))
		r.actionLabels = make([]string, len(a.actions))
		for i, act := range a.actions {
			r.actionLabels[i] = act.Label
			r.buttons[i] = newCyAlertActionButton(act.Label, act.OnTapped, textColor)
		}
		r.rebuildObjects()
		return
	}
	for _, b := range r.buttons {
		b.SetColor(textColor)
	}
}

func (r *cyAlertRenderer) ensureDesc(lines []cyAlertLine, fontSize float32, textColor color.Color) {
	same := len(lines) == len(r.descLines)
	if same {
		for i := range lines {
			if cyAlertPlainText([]cyAlertLine{lines[i]}) != cyAlertPlainText([]cyAlertLine{r.descLines[i]}) {
				same = false
				break
			}
		}
	}
	runCount := 0
	for _, line := range lines {
		runCount += len(line)
	}
	if same && len(r.desc) == runCount {
		r.descLines = lines
		r.applyDescStyles(fontSize, textColor)
		return
	}
	r.descLines = lines
	r.desc = make([]*canvas.Text, 0, runCount)
	for _, line := range lines {
		for _, run := range line {
			t := canvas.NewText(run.Text, textColor)
			t.TextSize = fontSize
			t.TextStyle = cyAlertRunStyle(run)
			r.desc = append(r.desc, t)
		}
	}
	r.applyDescStyles(fontSize, textColor)
	r.rebuildObjects()
}

func (r *cyAlertRenderer) applyDescStyles(fontSize float32, textColor color.Color) {
	idx := 0
	for _, line := range r.descLines {
		for _, run := range line {
			if idx >= len(r.desc) {
				return
			}
			t := r.desc[idx]
			t.Text = run.Text
			t.Color = textColor
			t.TextSize = fontSize
			t.TextStyle = cyAlertRunStyle(run)
			idx++
		}
	}
}

func (r *cyAlertRenderer) rebuildObjects() {
	objs := make([]fyne.CanvasObject, 0, 4+len(r.desc)+len(r.buttons))
	objs = append(objs, r.bg, r.icon, r.title)
	if r.summary != nil {
		objs = append(objs, r.summary)
	}
	for _, t := range r.desc {
		objs = append(objs, t)
	}
	for _, b := range r.buttons {
		objs = append(objs, b)
	}
	r.objects = objs
	_ = r.alert
}

func (r *cyAlertRenderer) Refresh() {
	a := r.alert
	m := cyAlertMetricsFor(a.summary)
	pal := cyAlertPaletteFor(a.typeName, a.summary)

	r.bg.FillColor = pal.bg
	r.bg.StrokeColor = pal.border
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = m.radius

	r.icon.SetName(a.icon)
	r.icon.SetColor(pal.text)
	r.icon.SetSize(m.iconSize)

	r.title.Text = a.title
	r.title.Color = pal.text
	r.title.TextSize = m.titleSize
	r.title.TextStyle = fyne.TextStyle{Bold: true}

	if a.summaryText != "" {
		if r.summary == nil {
			r.summary = canvas.NewText(a.summaryText, pal.text)
			r.summary.TextSize = m.descSize
		}
		r.summary.Text = a.summaryText
		r.summary.Color = pal.text
		r.summary.TextSize = m.descSize
	} else if r.summary != nil {
		r.summary = nil
	}

	r.syncButtons(pal.text)

	width := a.Size().Width
	maxWidth := float32(0)
	if width > 0 {
		actionPart := r.actionsPartWidth()
		maxWidth = width - 2*m.padH - m.iconSize - m.iconGap - actionPart
		if maxWidth < 0 {
			maxWidth = 0
		}
	}
	parsed := cyAlertParseRichText(a.description)
	lines := cyAlertWrapLines(parsed, m.descSize, maxWidth)
	r.ensureDesc(lines, m.descSize, pal.text)

	r.bg.Refresh()
	r.icon.Refresh()
	r.title.Refresh()
	if r.summary != nil {
		r.summary.Refresh()
	}
	for _, t := range r.desc {
		t.Refresh()
	}
	for _, b := range r.buttons {
		b.Refresh()
	}
	r.rebuildObjects()
	if width > 0 || a.Size().Height > 0 {
		r.Layout(a.Size())
	}
}

func (r *cyAlertRenderer) actionsPartWidth() float32 {
	if !r.actionsEnabled() {
		return 0
	}
	var w float32
	for i, b := range r.buttons {
		if i > 0 {
			w += cyAlertActionSpacing
		}
		w += b.MinSize().Width
	}
	if w > 0 {
		w += cyAlertActionGap
	}
	return w
}

func (r *cyAlertRenderer) Layout(size fyne.Size) {
	a := r.alert
	m := cyAlertMetricsFor(a.summary)
	pal := cyAlertPaletteFor(a.typeName, a.summary)

	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)

	actionsW := r.actionsPartWidth()
	actionTotalW := actionsW
	if actionsW > 0 {
		actionTotalW -= cyAlertActionGap
	}
	textX := m.padH + m.iconSize + m.iconGap
	textWidth := size.Width - m.padH - textX - actionsW
	if textWidth < 0 {
		textWidth = 0
	}

	// 图标顶部对齐。
	r.icon.Resize(fyne.NewSize(m.iconSize, m.iconSize))
	r.icon.Move(fyne.NewPos(m.padH, m.padV))

	// 动作区不收缩、居右垂直居中。
	if len(r.buttons) > 0 && r.actionsEnabled() {
		ax := size.Width - m.padH - actionTotalW
		if ax < textX+textWidth {
			ax = textX + textWidth
		}
		ay := (size.Height - cyAlertActionHeight) / 2
		if ay < 0 {
			ay = 0
		}
		for _, b := range r.buttons {
			bw := b.MinSize().Width
			b.Resize(fyne.NewSize(bw, cyAlertActionHeight))
			b.Move(fyne.NewPos(ax, ay))
			ax += bw + cyAlertActionSpacing
		}
	}

	y := m.padV
	if r.summary != nil {
		sm := fyne.MeasureText(r.summary.Text, m.descSize, fyne.TextStyle{})
		r.summary.Move(fyne.NewPos(textX, y))
		r.summary.Resize(sm)
		y += sm.Height + m.titleDescGap
	}
	titleM := fyne.MeasureText(a.title, m.titleSize, fyne.TextStyle{Bold: true})
	r.title.Move(fyne.NewPos(textX, y))
	r.title.Resize(titleM)
	y += titleM.Height

	parsed := cyAlertParseRichText(a.description)
	lines := cyAlertWrapLines(parsed, m.descSize, textWidth)
	r.ensureDesc(lines, m.descSize, pal.text)
	if len(lines) > 0 {
		y += m.titleDescGap
		lineH := cyAlertLineHeight(m.descSize)
		idx := 0
		for li, line := range lines {
			x := textX
			for _, run := range line {
				if idx >= len(r.desc) {
					break
				}
				t := r.desc[idx]
				tw := fyne.MeasureText(run.Text, m.descSize, cyAlertRunStyle(run)).Width
				t.Move(fyne.NewPos(x, y+float32(li)*lineH))
				t.Resize(fyne.NewSize(tw, lineH))
				x += tw
				idx++
			}
		}
	}
}

func cyAlertLineHeight(fontSize float32) float32 {
	return fontSize * cyAlertLineHeightFactor
}

func (r *cyAlertRenderer) MinSize() fyne.Size {
	a := r.alert
	m := cyAlertMetricsFor(a.summary)
	actionsW := r.actionsPartWidth()

	titleM := fyne.MeasureText(a.title, m.titleSize, fyne.TextStyle{Bold: true})
	parsed := cyAlertParseRichText(a.description)
	descW := cyAlertMaxLineWidth(parsed, m.descSize)
	textMinW := titleM.Width
	if descW > cyAlertDescMinWidthCap {
		descW = cyAlertDescMinWidthCap
	}
	if descW > textMinW {
		textMinW = descW
	}
	if a.summaryText != "" {
		sw := fyne.MeasureText(a.summaryText, m.descSize, fyne.TextStyle{}).Width
		if sw > textMinW {
			textMinW = sw
		}
	}
	if textMinW < 0 {
		textMinW = 0
	}
	totalW := 2*m.padH + m.iconSize + m.iconGap + textMinW + actionsW

	lines := cyAlertWrapLines(parsed, m.descSize, textMinW)
	textH := titleM.Height
	if a.summaryText != "" {
		textH += fyne.MeasureText(a.summaryText, m.descSize, fyne.TextStyle{}).Height + m.titleDescGap
	}
	if len(lines) > 0 {
		textH += m.titleDescGap + float32(len(lines))*cyAlertLineHeight(m.descSize)
	}
	contentH := textH
	if m.iconSize > contentH {
		contentH = m.iconSize
	}
	if r.actionsEnabled() && cyAlertActionHeight > contentH {
		contentH = cyAlertActionHeight
	}
	totalH := contentH + 2*m.padV
	if m.minHeight > 0 && totalH < m.minHeight {
		totalH = m.minHeight
	}
	return fyne.NewSize(totalW, totalH)
}

func (r *cyAlertRenderer) Objects() []fyne.CanvasObject {
	if r.objects == nil {
		r.rebuildObjects()
	}
	return r.objects
}

func (r *cyAlertRenderer) Destroy() {}

// ---------------- 行动作按钮 ----------------

type cyAlertActionButton struct {
	widget.BaseWidget
	label     string
	textColor color.Color
	onTapped  func()
	rend      *cyAlertActionButtonRenderer
}

var _ fyne.Tappable = (*cyAlertActionButton)(nil)

func newCyAlertActionButton(label string, fn func(), textColor color.Color) *cyAlertActionButton {
	b := &cyAlertActionButton{label: label, onTapped: fn, textColor: textColor}
	b.ExtendBaseWidget(b)
	return b
}

func (b *cyAlertActionButton) SetColor(c color.Color) {
	if c == nil {
		return
	}
	b.textColor = c
	if b.rend != nil {
		b.rend.Refresh()
	}
}

func (b *cyAlertActionButton) Tapped(*fyne.PointEvent) {
	if b.onTapped != nil {
		b.onTapped()
	}
}

func (b *cyAlertActionButton) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	r := &cyAlertActionButtonRenderer{
		button: b,
		bg:     canvas.NewRectangle(cyAlertActionBg),
		text:   canvas.NewText(b.label, b.textColor),
	}
	r.text.TextSize = cyAlertActionFontSize
	r.text.TextStyle = fyne.TextStyle{Bold: true}
	r.text.Alignment = fyne.TextAlignCenter
	r.objects = []fyne.CanvasObject{r.bg, r.text}
	b.rend = r
	r.Refresh()
	return r
}

type cyAlertActionButtonRenderer struct {
	button  *cyAlertActionButton
	bg      *canvas.Rectangle
	text    *canvas.Text
	objects []fyne.CanvasObject
}

func (r *cyAlertActionButtonRenderer) Refresh() {
	b := r.button
	r.bg.FillColor = cyAlertActionBg
	r.bg.StrokeColor = b.textColor
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = cyAlertActionRadius
	r.text.Text = b.label
	r.text.Color = b.textColor
	r.text.TextSize = cyAlertActionFontSize
	r.text.TextStyle = fyne.TextStyle{Bold: true}
	r.text.Alignment = fyne.TextAlignCenter
	r.bg.Refresh()
	r.text.Refresh()
}

func (r *cyAlertActionButtonRenderer) Layout(size fyne.Size) {
	b := r.button
	visualH := cyAlertActionVisualH
	if size.Height < visualH {
		visualH = size.Height
	}
	y := (size.Height - visualH) / 2
	r.bg.Move(fyne.NewPos(0, y))
	r.bg.Resize(fyne.NewSize(size.Width, visualH))
	w := fyne.MeasureText(b.label, cyAlertActionFontSize, fyne.TextStyle{Bold: true})
	ty := y + (visualH-w.Height)/2
	r.text.Move(fyne.NewPos((size.Width-w.Width)/2, ty))
	r.text.Resize(w)
}

func (r *cyAlertActionButtonRenderer) MinSize() fyne.Size {
	b := r.button
	tw := fyne.MeasureText(b.label, cyAlertActionFontSize, fyne.TextStyle{Bold: true}).Width
	w := tw + 2*cyAlertActionPadH
	if w < cyAlertActionHeight {
		w = cyAlertActionHeight
	}
	return fyne.NewSize(w, cyAlertActionHeight)
}

func (r *cyAlertActionButtonRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyAlertActionButtonRenderer) Destroy()                     {}
