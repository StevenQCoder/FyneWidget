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
