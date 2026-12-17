package ui

import (
	"image/color"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// C09 CyStatusTag 状态标签（规格 §5 C09 / 附录 A C09 / 确认结论 CONF-C09-01）。

const (
	cyStatusTagSizeNormal = "normal"
	cyStatusTagSizeMini   = "mini"

	cyStatusTagToneNeutral  = "neutral"
	cyStatusTagToneRunning  = "running"
	cyStatusTagTonePriority = "priority"
	cyStatusTagToneDone     = "done"
	cyStatusTagToneBlocked  = "blocked"
	cyStatusTagTonePlain    = "plain"
	cyStatusTagToneInfo     = "info"
	cyStatusTagToneWarn     = "warn"

	cyStatusTagFontNormal float32 = 12
	cyStatusTagFontMini   float32 = 11
	cyStatusTagPadVNormal float32 = 5
	cyStatusTagPadHNormal float32 = 10
	cyStatusTagPadVMini   float32 = 2
	cyStatusTagPadHMini   float32 = 7
	cyStatusTagDotNormal  float32 = 7
	cyStatusTagDotMini    float32 = 5
	cyStatusTagDotGapNorm float32 = 6
	cyStatusTagDotGapMini float32 = 4
	cyStatusTagRadiusNorm float32 = 7
	cyStatusTagRadiusMini float32 = 5
)

// cyStatusTagWarnBg 为开发文档 §6 声明的 warn 色系底色 #fff7e8（规格 §5 C09
// 参数表未列 warn，但开发文档样式段明确声明该配色，集中声明避免散落硬编码）。
var cyStatusTagWarnBg = color.NRGBA{R: 0xff, G: 0xf7, B: 0xe8, A: 0xff}

// cyStatusTagSpec 是状态键到默认文案键与色系的映射（规格 §3.3 / §5 C09）。
// labelKey 指向 cyI18nMessages 中的译文键，显示时经 cyTr 按当前语言解析。
type cyStatusTagSpec struct {
	labelKey string
	tone     string
}

var cyStatusTagSpecs = map[string]cyStatusTagSpec{
	"running":    {labelKey: "status.running", tone: cyStatusTagToneRunning},
	"queued":     {labelKey: "status.queued", tone: cyStatusTagToneNeutral},
	"priority":   {labelKey: "status.priority", tone: cyStatusTagTonePriority},
	"normal":     {labelKey: "status.normal", tone: cyStatusTagToneNeutral},
	"printed":    {labelKey: "status.printed", tone: cyStatusTagToneDone},
	"blocked":    {labelKey: "status.blocked", tone: cyStatusTagToneBlocked},
	"processing": {labelKey: "status.processing", tone: cyStatusTagToneRunning},
	"pending":    {labelKey: "status.pending", tone: cyStatusTagToneNeutral},
	"completed":  {labelKey: "status.completed", tone: cyStatusTagToneDone},
	"held":       {labelKey: "status.held", tone: cyStatusTagToneBlocked},
	"received":   {labelKey: "status.received", tone: cyStatusTagToneDone},
	"enabled":    {labelKey: "status.enabled", tone: cyStatusTagToneDone},
	"authed":     {labelKey: "status.authed", tone: cyStatusTagToneDone},
	"online":     {labelKey: "status.online", tone: cyStatusTagToneDone},
	"offline":    {labelKey: "status.offline", tone: cyStatusTagToneBlocked},
	"idle":       {labelKey: "status.idle", tone: cyStatusTagToneNeutral},
}

// CyStatusTag 是全应用统一的状态标签：状态键映射为「圆点 + 文案 + 语义色底」
// 的胶囊；无交互、无子组件。
type CyStatusTag struct {
	widget.BaseWidget

	// status 为空表示自定义模式（Label/Tone 生效）；非空时必为 16 个状态键之一。
	status string
	// label 为显示文案覆盖（空则取状态默认文案）。
	label string
	// tone 为自定义模式色系；status 非空时忽略（由状态决定色系）。
	tone string
	size string
}

// NewCyStatusTag 按状态键创建标签；未知非空状态回退 queued 并记 [C09] 日志。
// 传入空字符串进入自定义模式（随后用 SetLabel/SetTone/SetSize 覆盖）。
func NewCyStatusTag(status string) *CyStatusTag {
	t := &CyStatusTag{
		status: cyStatusTagNormalizeStatus(status),
		tone:   cyStatusTagToneNeutral,
		size:   cyStatusTagSizeNormal,
	}
	t.ExtendBaseWidget(t)
	return t
}

// cyStatusTagNormalizeStatus 校验状态键：空字符串为合法自定义模式；
// 未知非空状态回退 queued 并记调试日志。
func cyStatusTagNormalizeStatus(status string) string {
	if status == "" {
		return ""
	}
	if _, ok := cyStatusTagSpecs[status]; ok {
		return status
	}
	log.Printf("[C09] CyStatusTag: unknown status %q, fallback to %q", status, "queued")
	return "queued"
}

// cyStatusTagNormalizeTone 校验 Tone 枚举：空回退 neutral，越界回退 neutral 并记日志。
func cyStatusTagNormalizeTone(tone string) string {
	switch tone {
	case "":
		return cyStatusTagToneNeutral
	case cyStatusTagToneNeutral, cyStatusTagToneRunning, cyStatusTagTonePriority,
		cyStatusTagToneDone, cyStatusTagToneBlocked, cyStatusTagTonePlain,
		cyStatusTagToneInfo, cyStatusTagToneWarn:
		return tone
	default:
		log.Printf("[C09] CyStatusTag: unknown tone %q, fallback to %q", tone, cyStatusTagToneNeutral)
		return cyStatusTagToneNeutral
	}
}

// cyStatusTagNormalizeSize 校验 Size 枚举：空回退 normal，越界回退 normal 并记日志。
func cyStatusTagNormalizeSize(size string) string {
	switch size {
	case "", cyStatusTagSizeNormal:
		return cyStatusTagSizeNormal
	case cyStatusTagSizeMini:
		return cyStatusTagSizeMini
	default:
		log.Printf("[C09] CyStatusTag: unknown size %q, fallback to %q", size, cyStatusTagSizeNormal)
		return cyStatusTagSizeNormal
	}
}

// SetStatus 按状态键更新文案与配色；未知状态回退 queued 并记日志。
// 非空状态会清除 SetLabel 的文案覆盖，回到状态默认文案；空字符串进入自定义模式。
func (t *CyStatusTag) SetStatus(status string) {
	normalized := cyStatusTagNormalizeStatus(status)
	changed := t.status != normalized
	// 非空状态回到状态默认文案：清除 SetLabel 覆盖。
	if normalized != "" && t.label != "" {
		t.label = ""
		changed = true
	}
	if !changed {
		return
	}
	t.status = normalized
	t.Refresh()
}

// SetLabel 仅覆盖显示文案，不改状态色系；传空字符串恢复状态默认文案。
func (t *CyStatusTag) SetLabel(label string) {
	if t.label == label {
		return
	}
	t.label = label
	t.Refresh()
}

// SetTone 设置自定义模式的色系；status 非空时保存但被状态配色忽略。
func (t *CyStatusTag) SetTone(tone string) {
	normalized := cyStatusTagNormalizeTone(tone)
	if t.tone == normalized {
		return
	}
	t.tone = normalized
	t.Refresh()
}

// SetSize 切换 normal / mini 两档尺寸。
func (t *CyStatusTag) SetSize(size string) {
	normalized := cyStatusTagNormalizeSize(size)
	if t.size == normalized {
		return
	}
	t.size = normalized
	t.Refresh()
}

// effectiveLabel 返回最终显示文案：覆盖文案优先，其次状态默认文案。
func (t *CyStatusTag) effectiveLabel() string {
	if t.label != "" {
		return t.label
	}
	if t.status != "" {
		return cyTr(cyStatusTagSpecs[t.status].labelKey)
	}
	return ""
}

// effectiveTone 返回最终色系：状态键色系优先于自定义 Tone。
func (t *CyStatusTag) effectiveTone() string {
	if t.status != "" {
		return cyStatusTagSpecs[t.status].tone
	}
	return t.tone
}

// cyStatusTagPalette 将色系解析为文字色、底色与是否 plain（无圆点、带描边）。
func cyStatusTagPalette(tone string) (textColor, bgColor color.Color, plain bool) {
	switch tone {
	case cyStatusTagToneNeutral:
		return TokenColor(StatusQueued), TokenColor(StatusQueuedBg), false
	case cyStatusTagToneRunning, cyStatusTagToneInfo:
		return TokenColor(StatusRunning), TokenColor(StatusRunningBg), false
	case cyStatusTagTonePriority:
		return TokenColor(StatusPriority), TokenColor(StatusPriorityBg), false
	case cyStatusTagToneDone:
		return TokenColor(StatusDone), TokenColor(StatusDoneBg), false
	case cyStatusTagToneBlocked:
		return TokenColor(StatusBlocked), TokenColor(StatusBlockedBg), false
	case cyStatusTagToneWarn:
		return TokenColor(StatusPriority), cyStatusTagWarnBg, false
	case cyStatusTagTonePlain:
		return TokenColor(Text2), TokenColor(Surface2), true
	default:
		return TokenColor(StatusQueued), TokenColor(StatusQueuedBg), false
	}
}

type cyStatusTagMetrics struct {
	font   float32
	padV   float32
	padH   float32
	radius float32
	dot    float32
	dotGap float32
}

func cyStatusTagMetricsFor(size string) cyStatusTagMetrics {
	if size == cyStatusTagSizeMini {
		return cyStatusTagMetrics{
			font: cyStatusTagFontMini, padV: cyStatusTagPadVMini, padH: cyStatusTagPadHMini,
			radius: cyStatusTagRadiusMini, dot: cyStatusTagDotMini, dotGap: cyStatusTagDotGapMini,
		}
	}
	return cyStatusTagMetrics{
		font: cyStatusTagFontNormal, padV: cyStatusTagPadVNormal, padH: cyStatusTagPadHNormal,
		radius: cyStatusTagRadiusNorm, dot: cyStatusTagDotNormal, dotGap: cyStatusTagDotGapNorm,
	}
}

// CreateRenderer 创建标签渲染器（圆角底 + 可选圆点 + 粗体文本）。
func (t *CyStatusTag) CreateRenderer() fyne.WidgetRenderer {
	t.ExtendBaseWidget(t)
	r := &cyStatusTagRenderer{
		tag: t,
		bg:  canvas.NewRectangle(TokenColor(StatusQueuedBg)),
		dot: canvas.NewCircle(TokenColor(StatusQueued)),
	}
	r.text = canvas.NewText("", TokenColor(StatusQueued))
	r.text.TextStyle = fyne.TextStyle{Bold: true}
	r.objects = []fyne.CanvasObject{r.bg, r.dot, r.text}
	r.Refresh()
	return r
}

type cyStatusTagRenderer struct {
	tag     *CyStatusTag
	bg      *canvas.Rectangle
	dot     *canvas.Circle
	text    *canvas.Text
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyStatusTagRenderer)(nil)

func (r *cyStatusTagRenderer) Refresh() {
	t := r.tag
	label := t.effectiveLabel()
	textColor, bgColor, plain := cyStatusTagPalette(t.effectiveTone())
	m := cyStatusTagMetricsFor(t.size)

	r.text.Text = label
	r.text.TextSize = m.font
	r.text.TextStyle = fyne.TextStyle{Bold: true}
	r.text.Color = textColor

	r.bg.FillColor = bgColor
	r.bg.CornerRadius = m.radius
	if plain {
		r.bg.StrokeWidth = 1
		r.bg.StrokeColor = TokenColor(Border)
		r.dot.FillColor = textColor
		r.dot.Hide()
	} else {
		r.bg.StrokeWidth = 0
		r.bg.StrokeColor = color.Transparent
		r.dot.FillColor = textColor
		r.dot.Show()
	}
	r.bg.Refresh()
	r.dot.Refresh()
	r.text.Refresh()

	r.Layout(t.Size())
	canvas.Refresh(t)
}

func (r *cyStatusTagRenderer) Layout(size fyne.Size) {
	t := r.tag
	m := cyStatusTagMetricsFor(t.size)
	w := fyne.Max(size.Width, 0)
	h := fyne.Max(size.Height, 0)

	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(fyne.NewSize(w, h))

	startX := m.padH
	if !cyStatusTagIsPlain(t.effectiveTone()) {
		dotY := (h - m.dot) / 2
		r.dot.Resize(fyne.NewSize(m.dot, m.dot))
		r.dot.Move(fyne.NewPos(m.padH, dotY))
		startX += m.dot + m.dotGap
	}

	label := t.effectiveLabel()
	textH := cyStatusTagLineHeight(m.font)
	if label != "" {
		textH = fyne.MeasureText(label, m.font, fyne.TextStyle{Bold: true}).Height
	}
	textW := fyne.Max(w-startX-m.padH, 0)
	if label == "" {
		textW = 0
	}
	r.text.Move(fyne.NewPos(startX, (h-textH)/2))
	r.text.Resize(fyne.NewSize(textW, textH))
}

func cyStatusTagIsPlain(tone string) bool {
	return tone == cyStatusTagTonePlain
}

func cyStatusTagLineHeight(fontSize float32) float32 {
	return fyne.MeasureText("M", fontSize, fyne.TextStyle{Bold: true}).Height
}

func (r *cyStatusTagRenderer) MinSize() fyne.Size {
	t := r.tag
	m := cyStatusTagMetricsFor(t.size)
	label := t.effectiveLabel()
	style := fyne.TextStyle{Bold: true}
	textSize := fyne.MeasureText(label, m.font, style)
	if label == "" {
		textSize = fyne.MeasureText("M", m.font, style)
		textSize.Width = 0
	}
	contentW := textSize.Width
	contentH := textSize.Height
	if contentH <= 0 {
		contentH = cyStatusTagLineHeight(m.font)
	}
	if !cyStatusTagIsPlain(t.effectiveTone()) {
		contentW += m.dot + m.dotGap
		if m.dot > contentH {
			contentH = m.dot
		}
	}
	return fyne.NewSize(contentW+2*m.padH, contentH+2*m.padV)
}

func (r *cyStatusTagRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyStatusTagRenderer) Destroy() {}
