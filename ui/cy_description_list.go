package ui

import (
	"image/color"
	"log"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// C13 CyDescriptionList 键值行列表（规格 §5 C13 / 附录 A C13 / 确认结论 CONF-C13-01）。
//
// 四种变体共用 KVRow：kv（透明底两行键值 + 行底分隔线）、boxed（圆角 9 外框 + surface2 底 +
// 行间 1px border）、summary（同 kv 但标签带图标、值支持语义色与右侧 Trailing 小条）、
// chip（32px 高 surface2 圆角 8 胶囊，图标主色 + 小标签 + 粗值，按等宽列横向排布）。
// 纯展示、只读、无事件；空 Value 渲染「—」。

const (
	cyDescListVariantKV      = "kv"
	cyDescListVariantBoxed   = "boxed"
	cyDescListVariantSummary = "summary"
	cyDescListVariantChip    = "chip"
	// cyDescListVariantKVMono 是规格 §6 B04 蓝图使用的 kv 全等宽别名（按 kv 渲染、值强制 Mono）。
	cyDescListVariantKVMono = "kv-mono"

	cyDescListEmptyValue = "—"

	cyDescListBoxedRadius float32 = 9
	cyDescListChipRadius  float32 = 8
	cyDescListChipHeight  float32 = 32
	cyDescListChipGap     float32 = 7
	cyDescListTrailingW   float32 = 110
	cyDescListTrailingGap float32 = 6
	cyDescListSummaryIcon float32 = 16
	cyDescListSummaryGap  float32 = 8
	cyDescListChipIcon    float32 = 15
	cyDescListChipIconGap float32 = 6
	cyDescListMaxRowPad   float32 = 16

	cyDescListKvValueSize      float32 = 12.5
	cyDescListKvLabelSize      float32 = 12.5
	cyDescListBoxedLabelSize   float32 = 13
	cyDescListBoxedValueSize   float32 = 13.5
	cyDescListSummaryValueSize float32 = 13.5
	cyDescListChipLabelSize    float32 = 10.5
	cyDescListChipValueSize    float32 = 12

	cyDescListPadVKVNorm      float32 = 8
	cyDescListPadVKVCompact   float32 = 7
	cyDescListPadVBoxed       float32 = 6
	cyDescListPadHBoxed       float32 = 12
	cyDescListPadHChipNorm    float32 = 10
	cyDescListPadHChipCompact float32 = 8

	cyDescListGapKV      float32 = 14
	cyDescListGapBoxed   float32 = 12
	cyDescListGapSummary float32 = 10
)

// cyDescListDividerColor 为规格 §5 C13 参数表声明的 kv/summary 行底分隔线色 #eef1f6。
var cyDescListDividerColor = color.NRGBA{R: 0xee, G: 0xf1, B: 0xf6, A: 0xff}

// CyDescriptionListOptions 是 C13 CyDescriptionList 的构造参数（使用说明 §5.1）。
//
// 关于 Dividers：规格默认值 true，但 Go 布尔零值为 false；与仓库内 C05 Scrollable、
// C31 Animate 的约定一致，Dividers 按字面值生效——调用方需显式传 Dividers:true 绘制行间分隔线。
type CyDescriptionListOptions struct {
	Rows       []KVRow
	Variant    string
	Dividers   bool
	RowPadding float32
	LabelWidth float32
}

// CyDescriptionList 是键值行列表组件。
type CyDescriptionList struct {
	widget.BaseWidget

	rows       []KVRow
	variant    string // kv / boxed / summary / chip
	monoAll    bool   // Variant "kv-mono"：kv 且全部值等宽
	dividers   bool
	rowPadding float32 // 0 = 按变体；[0,16]
	labelWidth float32 // 0 = 按内容；>0 固定标签列宽

	rend *cyDescListRenderer
}

// NewCyDescriptionList 创建键值行列表；未知 Variant/Tone 回退并记 [C13] 调试日志。
func NewCyDescriptionList(o CyDescriptionListOptions) *CyDescriptionList {
	variant, monoAll := cyDescListNormalizeVariant(o.Variant)
	l := &CyDescriptionList{
		rows:       append([]KVRow(nil), o.Rows...),
		variant:    variant,
		monoAll:    monoAll,
		dividers:   o.Dividers,
		rowPadding: cyDescListNormalizeRowPadding(o.RowPadding),
		labelWidth: cyDescListNormalizeLabelWidth(o.LabelWidth),
	}
	l.ExtendBaseWidget(l)
	return l
}

func cyDescListNormalizeVariant(v string) (variant string, monoAll bool) {
	switch v {
	case "", cyDescListVariantKV:
		return cyDescListVariantKV, false
	case cyDescListVariantKVMono:
		return cyDescListVariantKV, true
	case cyDescListVariantBoxed, cyDescListVariantSummary, cyDescListVariantChip:
		return v, false
	default:
		log.Printf("[C13] CyDescriptionList: unknown variant %q, fallback to %q", v, cyDescListVariantKV)
		return cyDescListVariantKV, false
	}
}

func cyDescListNormalizeRowPadding(v float32) float32 {
	if math.IsNaN(float64(v)) {
		return 0
	}
	if v < 0 {
		log.Printf("[C13] CyDescriptionList: RowPadding %v below 0, fallback to 0", v)
		return 0
	}
	if v > cyDescListMaxRowPad {
		log.Printf("[C13] CyDescriptionList: RowPadding %v above %.0f, clamped", v, cyDescListMaxRowPad)
		return cyDescListMaxRowPad
	}
	return v
}

func cyDescListNormalizeLabelWidth(v float32) float32 {
	if math.IsNaN(float64(v)) || v < 0 {
		log.Printf("[C13] CyDescriptionList: LabelWidth %v out of range, fallback to 0", v)
		return 0
	}
	return v
}

func cyDescListNormalizeTone(tone string) string {
	switch tone {
	case "", "ok", "warn", "err":
		return tone
	default:
		log.Printf("[C13] CyDescriptionList: unknown tone %q, fallback to default", tone)
		return ""
	}
}

// SetRows 替换全部行并重算高度（不重建 CyDescriptionList 对象）。
func (l *CyDescriptionList) SetRows(rows []KVRow) {
	l.rows = append([]KVRow(nil), rows...)
	if l.rend != nil {
		l.rend.rebuild()
	}
	l.Refresh()
}

// CreateRenderer 创建键值行列表渲染器。
func (l *CyDescriptionList) CreateRenderer() fyne.WidgetRenderer {
	l.ExtendBaseWidget(l)
	r := &cyDescListRenderer{list: l}
	r.frame = canvas.NewRectangle(TokenColor(Surface2))
	r.frame.StrokeColor = TokenColor(Border)
	r.frame.StrokeWidth = 1
	r.frame.CornerRadius = cyDescListBoxedRadius
	l.rend = r
	r.rebuild()
	r.Refresh()
	return r
}

// cyDescListRow 保存一行的自绘对象与最近一次布局信息。
type cyDescListRow struct {
	item KVRow // Value 已归一（空→「—」）、Tone 已归一

	bg         *canvas.Rectangle // 仅 chip 胶囊底
	divider    *canvas.Rectangle // 行底分隔线（kv/summary/boxed）
	icon       *CyIcon           // summary / chip
	label      *canvas.Text
	valueLines []*canvas.Text
	trailing   fyne.CanvasObject // 仅 summary 且外层提供时非 nil

	lineH      float32 // 值单行行高
	valueLineN int     // 最近一次布局的值行数

	rowX, rowY, rowW, rowH float32
	labelX, labelY         float32
	valueX, valueY         float32
	trailingX, trailingY   float32
	trailingW, trailingH   float32
}

type cyDescListRenderer struct {
	list    *CyDescriptionList
	frame   *canvas.Rectangle
	rows    []*cyDescListRow
	objects []fyne.CanvasObject
	width   float32
	height  float32
}

var _ fyne.WidgetRenderer = (*cyDescListRenderer)(nil)

// rebuild 按当前 Rows/Variant 重建行对象（保留渲染器与外框）。
func (r *cyDescListRenderer) rebuild() {
	l := r.list
	r.rows = make([]*cyDescListRow, 0, len(l.rows))
	objs := make([]fyne.CanvasObject, 0, len(l.rows)*4+1)
	if l.variant == cyDescListVariantBoxed {
		objs = append(objs, r.frame)
	}
	for _, raw := range l.rows {
		item := raw
		if item.Value == "" {
			item.Value = cyDescListEmptyValue
		}
		item.Tone = cyDescListNormalizeTone(raw.Tone)
		row := &cyDescListRow{item: item}
		row.label = canvas.NewText(item.Label, TokenColor(Text2))
		row.valueLines = []*canvas.Text{canvas.NewText("", TokenColor(Text))}
		if l.variant == cyDescListVariantChip {
			row.bg = canvas.NewRectangle(TokenColor(Surface2))
			row.bg.StrokeColor = TokenColor(Border)
			row.bg.StrokeWidth = 1
			row.bg.CornerRadius = cyDescListChipRadius
		}
		if l.variant != cyDescListVariantChip {
			row.divider = canvas.NewRectangle(cyDescListDividerColor)
		}
		// Icon 仅 summary / chip 使用。
		if (l.variant == cyDescListVariantSummary || l.variant == cyDescListVariantChip) && raw.Icon != "" {
			if l.variant == cyDescListVariantSummary {
				row.icon = NewCyIcon(raw.Icon, cyDescListSummaryIcon, TokenColor(Text3))
			} else {
				row.icon = NewCyIcon(raw.Icon, cyDescListChipIcon, TokenColor(Primary))
			}
		}
		// Trailing 仅 summary 使用。
		if l.variant == cyDescListVariantSummary && raw.Trailing != nil {
			row.trailing = raw.Trailing
		}

		if row.bg != nil {
			objs = append(objs, row.bg)
		}
		if row.divider != nil {
			objs = append(objs, row.divider)
		}
		if row.icon != nil {
			objs = append(objs, row.icon)
		}
		objs = append(objs, row.label)
		objs = append(objs, row.valueLines[0])
		if row.trailing != nil {
			objs = append(objs, row.trailing)
		}
		r.rows = append(r.rows, row)
	}
	r.objects = objs
	r.Layout(l.Size())
}

func (r *cyDescListRenderer) Refresh() {
	l := r.list
	if l.variant == cyDescListVariantBoxed {
		r.frame.FillColor = TokenColor(Surface2)
		r.frame.StrokeColor = TokenColor(Border)
		r.frame.StrokeWidth = 1
		r.frame.CornerRadius = cyDescListBoxedRadius
		r.frame.Refresh()
	}
	r.Layout(l.Size())
	canvas.Refresh(l)
}

func (r *cyDescListRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyDescListRenderer) Destroy() {}

// ---- 变体样式辅助 ----

func (r *cyDescListRenderer) padV(compact bool) float32 {
	l := r.list
	if l.variant == cyDescListVariantChip {
		return 0
	}
	if l.rowPadding > 0 {
		return l.rowPadding
	}
	switch l.variant {
	case cyDescListVariantBoxed:
		return cyDescListPadVBoxed
	default:
		if compact {
			return cyDescListPadVKVCompact
		}
		return cyDescListPadVKVNorm
	}
}

func (r *cyDescListRenderer) padH(compact bool) float32 {
	switch r.list.variant {
	case cyDescListVariantBoxed:
		return cyDescListPadHBoxed
	case cyDescListVariantChip:
		if compact {
			return cyDescListPadHChipCompact
		}
		return cyDescListPadHChipNorm
	default:
		return 0
	}
}

func (r *cyDescListRenderer) labelValueGap() float32 {
	switch r.list.variant {
	case cyDescListVariantBoxed:
		return cyDescListGapBoxed
	case cyDescListVariantSummary:
		return cyDescListGapSummary
	case cyDescListVariantChip:
		return cyDescListChipIconGap
	default:
		return cyDescListGapKV
	}
}

func (r *cyDescListRenderer) labelFont() (float32, fyne.TextStyle) {
	switch r.list.variant {
	case cyDescListVariantBoxed, cyDescListVariantSummary:
		return cyDescListBoxedLabelSize, fyne.TextStyle{}
	case cyDescListVariantChip:
		return cyDescListChipLabelSize, fyne.TextStyle{Bold: true}
	default:
		return cyDescListKvLabelSize, fyne.TextStyle{}
	}
}

// valueFont 返回值字号与字形：Mono 值使用主题等宽字体（常规，勿与 Bold 组合——C01 CyTheme
// 与测试主题均只注册常规等宽字形）；非 Mono 值为粗体。
func (r *cyDescListRenderer) valueFont(mono bool) (float32, fyne.TextStyle) {
	style := fyne.TextStyle{Bold: true}
	if mono || r.list.monoAll {
		style = fyne.TextStyle{Monospace: true}
	}
	switch r.list.variant {
	case cyDescListVariantBoxed, cyDescListVariantSummary:
		return cyDescListBoxedValueSize, style
	case cyDescListVariantChip:
		return cyDescListChipValueSize, style
	default:
		return cyDescListKvValueSize, style
	}
}

func (r *cyDescListRenderer) labelColor() color.Color {
	if r.list.variant == cyDescListVariantChip {
		return TokenColor(Text3)
	}
	return TokenColor(Text2)
}

func (r *cyDescListRenderer) valueColor(tone string) color.Color {
	switch tone {
	case "ok":
		return TokenColor(StatusDone)
	case "warn":
		return TokenColor(StatusPriority)
	case "err":
		return TokenColor(StatusBlocked)
	default:
		return TokenColor(Text)
	}
}

// cyDescListChipLabelVisible 返回 chip 小标签是否显示：仅 Wide（≥1501）显示，Compact/Medium 隐藏
// （规格 §1.4「Wide 宽：当前任务元信息显示文字标签」、DEMO .cur-meta-label min-width:1501px）。
func cyDescListChipLabelVisible() bool {
	app := fyne.CurrentApp()
	if app == nil {
		return true
	}
	settings := app.Settings()
	if settings == nil {
		return true
	}
	th := settings.Theme()
	if th == nil {
		return true
	}
	if b, ok := th.(interface{ Breakpoint() Breakpoint }); ok {
		return b.Breakpoint() == BPWide
	}
	if c, ok := th.(interface{ Compact() bool }); ok {
		return !c.Compact()
	}
	return true
}

// ---- 布局 ----

func (r *cyDescListRenderer) Layout(size fyne.Size) {
	l := r.list
	compact := cyIsCompact()
	if l.variant == cyDescListVariantChip {
		r.layoutChips(size, compact)
		return
	}
	w := fyne.Max(size.Width, 0)
	padV := r.padV(compact)
	padH := r.padH(compact)
	gap := r.labelValueGap()
	labelSize, labelStyle := r.labelFont()
	labelLineH := cyDescListLineHeight(labelSize, labelStyle)
	labelColor := r.labelColor()

	y := float32(0)
	for i, row := range r.rows {
		item := row.item
		innerW := fyne.Max(w-2*padH, 0)

		// 左侧标签簇（可选 16px 图标）。
		labelW := float32(0)
		if item.Label != "" {
			labelW = fyne.MeasureText(item.Label, labelSize, labelStyle).Width
		}
		iconW := float32(0)
		if row.icon != nil {
			iconW = cyDescListSummaryIcon + cyDescListSummaryGap
		}
		leftNatW := iconW + labelW
		leftColW := leftNatW
		if l.labelWidth > 0 {
			leftColW = l.labelWidth
		}
		maxLeft := fyne.Max(innerW-gap, 0)
		if leftColW > maxLeft {
			leftColW = maxLeft
		}
		valueColW := fyne.Max(innerW-leftColW-gap, 0)
		valueX := padH + leftColW + gap

		// 右侧值（按字符换行，右对齐）。
		valueSize, valueStyle := r.valueFont(item.Mono)
		lineH := cyDescListLineHeight(valueSize, valueStyle)
		valueColor := r.valueColor(item.Tone)
		lines := cyDescListWrapLines(item.Value, valueSize, valueStyle, valueColW)
		if len(lines) == 0 {
			lines = []string{""}
		}
		row.lineH = lineH
		row.valueLineN = len(lines)
		r.ensureRowValueLines(row, len(lines))
		valueBlockH := float32(len(lines)) * lineH

		// summary 的 Trailing（小进度条，宽 ≤110，右对齐置于值下方）。
		hasTrailing := false
		trailingW := float32(0)
		trailingH := float32(0)
		if row.trailing != nil {
			trailingW = fyne.Min(cyDescListTrailingW, valueColW)
			if trailingW > 0 {
				hasTrailing = true
				trailingH = row.trailing.MinSize().Height
				if trailingH <= 0 {
					trailingH = 6
				}
			}
		}
		rightH := valueBlockH
		if hasTrailing {
			rightH += cyDescListTrailingGap + trailingH
		}
		contentH := fyne.Max(labelLineH, rightH)
		hasDivider := l.dividers && i < len(r.rows)-1
		rowH := 2*padV + contentH
		if hasDivider {
			rowH++
		}

		row.rowX = 0
		row.rowY = y
		row.rowW = w
		row.rowH = rowH
		contentTop := y + padV

		// 标签（kv 顶对齐；boxed/summary 垂直居中）。
		labelY := contentTop
		if l.variant != cyDescListVariantKV {
			labelY = contentTop + (contentH-labelLineH)/2
		}
		row.labelY = labelY
		labelX := padH
		if row.icon != nil {
			row.icon.Move(fyne.NewPos(padH, labelY+(labelLineH-cyDescListSummaryIcon)/2))
			row.icon.Resize(fyne.NewSize(cyDescListSummaryIcon, cyDescListSummaryIcon))
			labelX = padH + cyDescListSummaryIcon + cyDescListSummaryGap
		}
		labelAvailW := fyne.Max(padH+leftColW-labelX, 0)
		if item.Label == "" {
			row.label.Hide()
			row.label.Move(fyne.NewPos(labelX, labelY))
			row.label.Resize(fyne.NewSize(0, 0))
		} else {
			row.label.Text = cyDescListEllipsis(item.Label, labelSize, labelStyle, labelAvailW)
			row.label.TextSize = labelSize
			row.label.TextStyle = labelStyle
			row.label.Color = labelColor
			row.label.Alignment = fyne.TextAlignLeading
			row.label.Move(fyne.NewPos(labelX, labelY))
			row.label.Resize(fyne.NewSize(labelAvailW, labelLineH))
			row.label.Show()
			row.label.Refresh()
		}
		row.labelX = labelX

		// 值文本行（右对齐）。
		row.valueX = valueX
		row.valueY = contentTop
		for k, line := range lines {
			t := row.valueLines[k]
			t.Text = line
			t.TextSize = valueSize
			t.TextStyle = valueStyle
			t.Color = valueColor
			t.Alignment = fyne.TextAlignTrailing
			t.Move(fyne.NewPos(valueX, contentTop+float32(k)*lineH))
			t.Resize(fyne.NewSize(valueColW, lineH))
			t.Show()
			t.Refresh()
		}
		for k := len(lines); k < len(row.valueLines); k++ {
			row.valueLines[k].Hide()
		}

		// Trailing 布局：右对齐于值列下方。
		if row.trailing != nil {
			if hasTrailing {
				row.trailingW = trailingW
				row.trailingH = trailingH
				row.trailingX = padH + innerW - trailingW
				row.trailingY = contentTop + valueBlockH + cyDescListTrailingGap
				row.trailing.Move(fyne.NewPos(row.trailingX, row.trailingY))
				row.trailing.Resize(fyne.NewSize(trailingW, trailingH))
				row.trailing.Show()
			} else {
				row.trailing.Hide()
			}
		}

		// 分隔线。
		if row.divider != nil {
			if hasDivider {
				var dividerColor color.Color = cyDescListDividerColor
				if l.variant == cyDescListVariantBoxed {
					dividerColor = TokenColor(Border)
				}
				row.divider.FillColor = dividerColor
				row.divider.Move(fyne.NewPos(0, y+rowH-1))
				row.divider.Resize(fyne.NewSize(w, 1))
				row.divider.Show()
				row.divider.Refresh()
			} else {
				row.divider.Hide()
			}
		}

		y += rowH
	}

	if l.variant == cyDescListVariantBoxed {
		r.frame.Move(fyne.NewPos(0, 0))
		r.frame.Resize(fyne.NewSize(w, y))
	}
	r.width = w
	r.height = y
}

func (r *cyDescListRenderer) ensureRowValueLines(row *cyDescListRow, n int) {
	for len(row.valueLines) < n {
		t := canvas.NewText("", TokenColor(Text))
		row.valueLines = append(row.valueLines, t)
		r.objects = append(r.objects, t)
	}
}

// layoutChips 将 chip 行按等宽列横向排布（每行一个 32px 高胶囊，列间距 7，规格 §5 C13）。
func (r *cyDescListRenderer) layoutChips(size fyne.Size, compact bool) {
	w := fyne.Max(size.Width, 0)
	n := len(r.rows)
	if n == 0 {
		r.width = 0
		r.height = 0
		return
	}
	gap := cyDescListChipGap
	chipW := (w - gap*float32(n-1)) / float32(n)
	if chipW < 0 {
		chipW = 0
	}
	padH := r.padH(compact)
	showLabel := cyDescListChipLabelVisible()
	labelSize, labelStyle := r.labelFont()
	labelLineH := cyDescListLineHeight(labelSize, labelStyle)
	labelColor := r.labelColor()

	for i, row := range r.rows {
		item := row.item
		x := float32(i) * (chipW + gap)
		h := cyDescListChipHeight
		row.rowX = x
		row.rowY = 0
		row.rowW = chipW
		row.rowH = h

		row.bg.FillColor = TokenColor(Surface2)
		row.bg.StrokeColor = TokenColor(Border)
		row.bg.StrokeWidth = 1
		row.bg.CornerRadius = cyDescListChipRadius
		row.bg.Move(fyne.NewPos(x, 0))
		row.bg.Resize(fyne.NewSize(chipW, h))
		row.bg.Refresh()

		cursorX := x + padH
		if row.icon != nil {
			row.icon.Move(fyne.NewPos(cursorX, (h-cyDescListChipIcon)/2))
			row.icon.Resize(fyne.NewSize(cyDescListChipIcon, cyDescListChipIcon))
			cursorX += cyDescListChipIcon + cyDescListChipIconGap
		}

		labelText := item.Label
		if !showLabel || labelText == "" {
			row.label.Hide()
			row.label.Move(fyne.NewPos(cursorX, (h-labelLineH)/2))
			row.label.Resize(fyne.NewSize(0, 0))
		} else {
			labelAvailW := fyne.Max(x+chipW-padH-cursorX, 0)
			labelW := fyne.MeasureText(labelText, labelSize, labelStyle).Width
			if labelW > labelAvailW {
				labelW = labelAvailW
				labelText = cyDescListEllipsis(labelText, labelSize, labelStyle, labelAvailW)
			}
			row.label.Text = labelText
			row.label.TextSize = labelSize
			row.label.TextStyle = labelStyle
			row.label.Color = labelColor
			row.label.Alignment = fyne.TextAlignLeading
			row.label.Move(fyne.NewPos(cursorX, (h-labelLineH)/2))
			row.label.Resize(fyne.NewSize(labelW, labelLineH))
			row.label.Show()
			row.label.Refresh()
			cursorX += labelW + cyDescListChipIconGap
		}
		row.labelX = cursorX

		valueSize, valueStyle := r.valueFont(item.Mono)
		valueLineH := cyDescListLineHeight(valueSize, valueStyle)
		availW := fyne.Max(x+chipW-padH-cursorX, 0)
		row.lineH = valueLineH
		row.valueLineN = 1
		row.valueX = cursorX
		row.valueY = (h - valueLineH) / 2
		if len(row.valueLines) == 0 {
			r.ensureRowValueLines(row, 1)
		}
		t := row.valueLines[0]
		t.Text = cyDescListEllipsis(item.Value, valueSize, valueStyle, availW)
		t.TextSize = valueSize
		t.TextStyle = valueStyle
		t.Color = r.valueColor(item.Tone)
		t.Alignment = fyne.TextAlignLeading
		t.Move(fyne.NewPos(cursorX, (h-valueLineH)/2))
		t.Resize(fyne.NewSize(availW, valueLineH))
		t.Show()
		t.Refresh()
		for k := 1; k < len(row.valueLines); k++ {
			row.valueLines[k].Hide()
		}
	}
	r.width = w
	r.height = cyDescListChipHeight
}

func (r *cyDescListRenderer) MinSize() fyne.Size {
	l := r.list
	if len(r.rows) == 0 {
		return fyne.NewSize(0, 0)
	}
	compact := cyIsCompact()
	padV := r.padV(compact)
	padH := r.padH(compact)
	gap := r.labelValueGap()
	labelSize, labelStyle := r.labelFont()
	labelLineH := cyDescListLineHeight(labelSize, labelStyle)

	if l.variant == cyDescListVariantChip {
		totalW := cyDescListChipGap * float32(len(r.rows)-1)
		for _, row := range r.rows {
			w := 2 * padH
			if row.icon != nil {
				w += cyDescListChipIcon + cyDescListChipIconGap
			}
			if row.item.Label != "" {
				w += fyne.MeasureText(row.item.Label, labelSize, labelStyle).Width + cyDescListChipIconGap
			}
			valueSize, valueStyle := r.valueFont(row.item.Mono)
			w += fyne.MeasureText(row.item.Value, valueSize, valueStyle).Width
			totalW += w
		}
		return fyne.NewSize(totalW, cyDescListChipHeight)
	}

	maxW := float32(0)
	totalH := float32(0)
	for i, row := range r.rows {
		item := row.item
		leftW := float32(0)
		if item.Label != "" {
			leftW = fyne.MeasureText(item.Label, labelSize, labelStyle).Width
		}
		if row.icon != nil {
			leftW += cyDescListSummaryIcon + cyDescListSummaryGap
		}
		if l.labelWidth > 0 {
			leftW = l.labelWidth
		}
		valueSize, valueStyle := r.valueFont(item.Mono)
		valueLineH := cyDescListLineHeight(valueSize, valueStyle)
		rightW := fyne.MeasureText(item.Value, valueSize, valueStyle).Width
		rightH := valueLineH
		if row.trailing != nil {
			if rightW < cyDescListTrailingW {
				rightW = cyDescListTrailingW
			}
			th := row.trailing.MinSize().Height
			if th <= 0 {
				th = 6
			}
			rightH += cyDescListTrailingGap + th
		}
		rowMinW := 2*padH + leftW + gap + rightW
		if rowMinW > maxW {
			maxW = rowMinW
		}
		contentH := fyne.Max(labelLineH, rightH)
		rowH := 2*padV + contentH
		if l.dividers && i < len(r.rows)-1 {
			rowH++
		}
		totalH += rowH
	}
	return fyne.NewSize(maxW, totalH)
}

// cyDescListLineHeight 返回单行行高（等宽取 "M"，其余取 "国"）。
func cyDescListLineHeight(size float32, style fyne.TextStyle) float32 {
	sample := "国"
	if style.Monospace {
		sample = "M"
	}
	return fyne.MeasureText(sample, size, style).Height
}

// cyDescListWrapLines 按可用宽度逐字符换行（等价 word-break: break-all），保留显式换行。
func cyDescListWrapLines(text string, size float32, style fyne.TextStyle, maxW float32) []string {
	if text == "" {
		return nil
	}
	if maxW <= 0 || fyne.MeasureText(text, size, style).Width <= maxW {
		return []string{text}
	}
	runes := []rune(text)
	var out []string
	start := 0
	for i := 1; i <= len(runes); i++ {
		if fyne.MeasureText(string(runes[start:i]), size, style).Width > maxW && i-1 > start {
			out = append(out, string(runes[start:i-1]))
			start = i - 1
		}
	}
	if start < len(runes) {
		out = append(out, string(runes[start:]))
	}
	return out
}

// cyDescListEllipsis 单行文本超宽时按字符截断并追加「…」（chip 超长值单行省略）。
func cyDescListEllipsis(text string, size float32, style fyne.TextStyle, maxW float32) string {
	if maxW <= 0 {
		return ""
	}
	if fyne.MeasureText(text, size, style).Width <= maxW {
		return text
	}
	const ellipsis = "…"
	ellipsisW := fyne.MeasureText(ellipsis, size, style).Width
	runes := []rune(text)
	n := len(runes)
	for n > 0 && fyne.MeasureText(string(runes[:n]), size, style).Width+ellipsisW > maxW {
		n--
	}
	if n <= 0 {
		return ellipsis
	}
	return string(runes[:n]) + ellipsis
}
