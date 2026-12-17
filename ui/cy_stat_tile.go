package ui

import (
	"image/color"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// C10 CyStatTile 统计卡片（规格 §5 C10 / 附录 A C10 / 确认结论 CONF-C10-01）。
//
// 统计信息卡内的指标块：语义色图标块 + 指标名 + 大号数值。
// 纯展示、只读、无事件、无子组件组合位。

const (
	cyStatTileToneSlate = "slate"
	cyStatTileToneBlue  = "blue"
	cyStatTileToneAmber = "amber"
	cyStatTileToneGreen = "green"

	cyStatTileIconBox   = "box"
	cyStatTileIconPrint = "printer"
	cyStatTileIconTasks = "tasks"
	cyStatTileIconCheck = "check"

	cyStatTileRadius       float32 = 10 // 卡片外框圆角
	cyStatTileIconRadius   float32 = 9  // 图标块圆角（规格 §5 C10 实现要点）
	cyStatTileIconSize     float32 = 18 // 图标字号/边长（规格参数表 36×36 内置 18px）
	cyStatTileIconBoxNorm  float32 = 36
	cyStatTileIconBoxSmall float32 = 32
	cyStatTilePadVNorm     float32 = 9
	cyStatTilePadHNorm     float32 = 11
	cyStatTilePadVCompact  float32 = 8
	cyStatTilePadHCompact  float32 = 9
	cyStatTileBlockGap     float32 = 8
	cyStatTileLabelGap     float32 = 2
	cyStatTileValueNorm    float32 = 21
	cyStatTileValueCompact float32 = 19
	cyStatTileLabelNorm    float32 = 12
	cyStatTileLabelCompact float32 = 11.5
)

// CyStatTileOptions 是 C10 CyStatTile 的构造参数（使用说明 §5.1）。
// 字段名、默认值与取值严格按规格 §5 C10 参数表：
//   - Label：指标名（必填，空则标签区宽度为 0，不 panic）
//   - Value：已格式化的数值字符串（确认结论：不接受数值类型，由调用方格式化）
//   - Tone：图标块语义色，slate(默认)/blue/amber/green
//   - Icon：图标名，box(默认)/printer/tasks/check
type CyStatTileOptions struct {
	Label string
	Value string
	Tone  string
	Icon  string
}

// CyStatTile 是统计指标块组件。
type CyStatTile struct {
	widget.BaseWidget

	label string
	value string
	tone  string
	icon  string
}

// NewCyStatTile 创建统计指标块；越界 Tone/Icon 回退默认值并记 [C10] 调试日志。
func NewCyStatTile(o CyStatTileOptions) *CyStatTile {
	t := &CyStatTile{
		label: o.Label,
		value: o.Value,
		tone:  cyStatTileNormalizeTone(o.Tone),
		icon:  cyStatTileNormalizeIcon(o.Icon),
	}
	t.ExtendBaseWidget(t)
	return t
}

// cyStatTileNormalizeTone 校验 Tone：空回退 slate，越界回退 slate 并记日志。
func cyStatTileNormalizeTone(tone string) string {
	switch tone {
	case "":
		return cyStatTileToneSlate
	case cyStatTileToneSlate, cyStatTileToneBlue, cyStatTileToneAmber, cyStatTileToneGreen:
		return tone
	default:
		log.Printf("[C10] CyStatTile: unknown tone %q, fallback to %q", tone, cyStatTileToneSlate)
		return cyStatTileToneSlate
	}
}

// cyStatTileNormalizeIcon 校验 Icon：空回退 box，越界回退 box 并记日志。
func cyStatTileNormalizeIcon(icon string) string {
	switch icon {
	case "":
		return cyStatTileIconBox
	case cyStatTileIconBox, cyStatTileIconPrint, cyStatTileIconTasks, cyStatTileIconCheck:
		return icon
	default:
		log.Printf("[C10] CyStatTile: unknown icon %q, fallback to %q", icon, cyStatTileIconBox)
		return cyStatTileIconBox
	}
}

// cyStatTileToneTokens 返回 Tone 对应的图标块底色与图标/语义令牌（规格 §1.3 状态色组）。
func cyStatTileToneTokens(tone string) (bg Token, fg Token) {
	switch tone {
	case cyStatTileToneBlue:
		return StatusRunningBg, StatusRunning
	case cyStatTileToneAmber:
		return StatusPriorityBg, StatusPriority
	case cyStatTileToneGreen:
		return StatusDoneBg, StatusDone
	default:
		return StatusQueuedBg, StatusQueued
	}
}

type cyStatTileMetrics struct {
	compact   bool
	padV      float32
	padH      float32
	iconBox   float32
	valueSize float32
	labelSize float32
}

func cyStatTileMetricsFor(compact bool) cyStatTileMetrics {
	if compact {
		return cyStatTileMetrics{
			compact: true, padV: cyStatTilePadVCompact, padH: cyStatTilePadHCompact,
			iconBox: cyStatTileIconBoxSmall, valueSize: cyStatTileValueCompact, labelSize: cyStatTileLabelCompact,
		}
	}
	return cyStatTileMetrics{
		compact: false, padV: cyStatTilePadVNorm, padH: cyStatTilePadHNorm,
		iconBox: cyStatTileIconBoxNorm, valueSize: cyStatTileValueNorm, labelSize: cyStatTileLabelNorm,
	}
}

// SetValue 更新数值文本并重绘；值未变化时不重绘。
func (t *CyStatTile) SetValue(v string) {
	if t.value == v {
		return
	}
	t.value = v
	t.Refresh()
}

// CreateRenderer 创建指标块渲染器：圆角底 + 图标块 + 图标 + 数值/标签两段文本。
func (t *CyStatTile) CreateRenderer() fyne.WidgetRenderer {
	t.ExtendBaseWidget(t)
	bgToken, fgToken := cyStatTileToneTokens(t.tone)
	r := &cyStatTileRenderer{
		tile:   t,
		bg:     canvas.NewRectangle(TokenColor(Surface2)),
		iconBg: canvas.NewRectangle(TokenColor(bgToken)),
		icon:   NewCyIcon(t.icon, cyStatTileIconSize, TokenColor(fgToken)),
		value:  canvas.NewText(t.value, TokenColor(Text)),
		label:  canvas.NewText(t.label, TokenColor(Text3)),
	}
	r.value.TextStyle = fyne.TextStyle{Bold: true}
	r.objects = []fyne.CanvasObject{r.bg, r.iconBg, r.icon, r.value, r.label}
	r.Refresh()
	return r
}

type cyStatTileRenderer struct {
	tile    *CyStatTile
	bg      *canvas.Rectangle
	iconBg  *canvas.Rectangle
	icon    *CyIcon
	value   *canvas.Text
	label   *canvas.Text
	compact bool
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyStatTileRenderer)(nil)

// Refresh 从当前主题令牌与布局档位更新配色/字号/文本，不重建子对象。
func (r *cyStatTileRenderer) Refresh() {
	t := r.tile
	m := cyStatTileMetricsFor(cyIsCompact())
	r.compact = m.compact
	bgToken, fgToken := cyStatTileToneTokens(t.tone)

	r.bg.FillColor = TokenColor(Surface2)
	r.bg.StrokeColor = TokenColor(Border)
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = cyStatTileRadius

	r.iconBg.FillColor = TokenColor(bgToken)
	r.iconBg.CornerRadius = cyStatTileIconRadius
	r.icon.SetName(t.icon)
	r.icon.SetColor(TokenColor(fgToken))
	r.icon.SetSize(cyStatTileIconSize)

	r.value.Text = t.value
	r.value.TextSize = m.valueSize
	r.value.TextStyle = fyne.TextStyle{Bold: true}
	r.value.Color = TokenColor(Text)

	r.label.Text = t.label
	r.label.TextSize = m.labelSize
	r.label.TextStyle = fyne.TextStyle{}
	r.label.Color = TokenColor(Text3)

	r.bg.Refresh()
	r.iconBg.Refresh()
	r.value.Refresh()
	r.label.Refresh()
	r.Layout(t.Size())
	canvas.Refresh(t)
}

func (r *cyStatTileRenderer) Layout(size fyne.Size) {
	t := r.tile
	m := cyStatTileMetricsFor(cyIsCompact())
	r.compact = m.compact
	w := fyne.Max(size.Width, 0)
	h := fyne.Max(size.Height, 0)

	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(fyne.NewSize(w, h))

	valueStyle := fyne.TextStyle{Bold: true}
	valueM := fyne.MeasureText(t.value, m.valueSize, valueStyle)
	labelH := float32(0)
	if t.label != "" {
		labelH = fyne.MeasureText(t.label, m.labelSize, fyne.TextStyle{}).Height
	}
	textBlockH := valueM.Height
	if t.label != "" {
		textBlockH += cyStatTileLabelGap + labelH
	}
	contentH := fyne.Max(m.iconBox, textBlockH)
	top := (h - contentH) / 2
	if top < 0 {
		top = 0
	}

	iconBgX := m.padH
	iconBgY := top + (contentH-m.iconBox)/2
	r.iconBg.Move(fyne.NewPos(iconBgX, iconBgY))
	r.iconBg.Resize(fyne.NewSize(m.iconBox, m.iconBox))

	iconInset := (m.iconBox - cyStatTileIconSize) / 2
	r.icon.Move(fyne.NewPos(iconBgX+iconInset, iconBgY+iconInset))
	r.icon.Resize(fyne.NewSize(cyStatTileIconSize, cyStatTileIconSize))

	textX := m.padH + m.iconBox + cyStatTileBlockGap
	textW := fyne.Max(w-textX-m.padH, 0)
	// 文本列在内容区内垂直居中（DEMO .stat-card align-items:center）。
	textTop := top + (contentH-textBlockH)/2
	r.value.Move(fyne.NewPos(textX, textTop))
	r.value.Resize(fyne.NewSize(textW, valueM.Height))

	if t.label == "" {
		r.label.Hide()
		r.label.Move(fyne.NewPos(textX, textTop+valueM.Height))
		r.label.Resize(fyne.NewSize(0, 0))
		return
	}
	r.label.Show()
	r.label.Move(fyne.NewPos(textX, textTop+valueM.Height+cyStatTileLabelGap))
	r.label.Resize(fyne.NewSize(textW, labelH))
}

func (r *cyStatTileRenderer) MinSize() fyne.Size {
	t := r.tile
	m := cyStatTileMetricsFor(cyIsCompact())
	valueM := fyne.MeasureText(t.value, m.valueSize, fyne.TextStyle{Bold: true})
	contentW := valueM.Width
	textBlockH := valueM.Height
	if t.label != "" {
		labelM := fyne.MeasureText(t.label, m.labelSize, fyne.TextStyle{})
		if labelM.Width > contentW {
			contentW = labelM.Width
		}
		textBlockH += cyStatTileLabelGap + labelM.Height
	}
	contentH := fyne.Max(m.iconBox, textBlockH)
	return fyne.NewSize(2*m.padH+m.iconBox+cyStatTileBlockGap+contentW, 2*m.padV+contentH)
}

func (r *cyStatTileRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyStatTileRenderer) Destroy() {}

// cyStatTileValueColor 供测试与同包查询使用：数值固定取 text 令牌（DEMO .stat-num 继承正文色）。
func cyStatTileValueColor() color.Color { return TokenColor(Text) }
