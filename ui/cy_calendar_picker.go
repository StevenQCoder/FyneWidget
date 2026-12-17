package ui

import (
	"image/color"
	"log"
	"math"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// C34 CyCalendarPicker 触摸日历弹层（规格 §5 C34 / 附录 A C34）。

const (
	cyCalLogPrefix = "[C34] "

	cyCalDefaultWidth float32 = 440
	cyCalMinWidth     float32 = 380
	cyCalMaxWidth     float32 = 480

	cyCalRadius    float32 = 16
	cyCalBorderW   float32 = 1
	cyCalWeekCount int     = 7
	cyCalCellCount int     = 42

	// 头部度量（开发文档 §6：内边距 15×18、下边距 13，标题 18、副标题 12）。
	cyCalHeaderPadTop  float32 = 15
	cyCalHeaderPadH    float32 = 18
	cyCalHeaderPadBot  float32 = 13
	cyCalTitleSize     float32 = 18
	cyCalSubtitleSize  float32 = 12
	cyCalSubtitleGap   float32 = 4
	cyCalCloseBtnSize  float32 = 44
	cyCalCloseIconSize float32 = 18

	// 导航区（开发文档 §5/§6：12×18，按钮 48 / 紧凑 44）。
	cyCalNavPadTop  float32 = 12
	cyCalNavPadBot  float32 = 6
	cyCalNavBtnWide float32 = 48
	cyCalNavBtnCmp  float32 = 44
	cyCalNavIcon    float32 = 21
	cyCalMonthSize  float32 = 18

	// 星期头（高 30，12.5px 粗 text3，周末 blocked）。
	cyCalWeekPadTop float32 = 6
	cyCalWeekHeight float32 = 30
	cyCalWeekPadBot float32 = 4
	cyCalWeekFont   float32 = 12.5

	// 日期网格（左右内边距 18，列间距 6 / 紧凑 5，格高 48 / 紧凑 44）。
	cyCalGridPadTop  float32 = 4
	cyCalGridPadBot  float32 = 14
	cyCalGridPadH    float32 = 18
	cyCalGridGapWide float32 = 6
	cyCalGridGapCmp  float32 = 5
	cyCalCellHWide   float32 = 48
	cyCalCellHCmp    float32 = 44
	cyCalCellRadius  float32 = 9
	cyCalCellFont    float32 = 15
	cyCalDotSize     float32 = 5
	cyCalDotBottom   float32 = 5

	// 底栏（surface2 底、上边框、内边距 12×18、按钮间距 10、高 48、字号 14.5）。
	cyCalFooterPadV   float32 = 12
	cyCalFooterPadH   float32 = 18
	cyCalFooterGap    float32 = 10
	cyCalFooterBtnH   float32 = 48
	cyCalFooterFont   float32 = 14.5
	cyCalFooterRadius float32 = 9
)

// 组件私有色值均来自规格 §5 C34（#c2cad6 跨月字、#f2f7ff 今天底、#dce9ff 按下底、#f5f9ff→#fff 头部渐变）。
var (
	cyCalOtherText     = color.NRGBA{R: 0xc2, G: 0xca, B: 0xd6, A: 0xff}
	cyCalTodayBg       = color.NRGBA{R: 0xf2, G: 0xf7, B: 0xff, A: 0xff}
	cyCalPressedBg     = color.NRGBA{R: 0xdc, G: 0xe9, B: 0xff, A: 0xff}
	cyCalWhite         = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	cyCalHeaderGradTop = color.NRGBA{R: 0xf5, G: 0xf9, B: 0xff, A: 0xff}
	cyCalHeaderGradEnd = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
)

// CyCalendarOptions 是 C34 构造参数（附录 A 冻结字段）。
type CyCalendarOptions struct {
	Title     string
	Subtitle  string
	Value     string
	Today     string
	Clearable bool
	Width     float32
	OnSelect  func(date string)
	OnClear   func()
	OnClose   func()
}

// CyCalendarPicker 是触摸日历弹层：月份导航 + 周一起始星期头 + 42 格日期网格 +
// 今天 / 清空 / 关闭底栏。
type CyCalendarPicker struct {
	widget.BaseWidget

	title     string
	subtitle  string
	value     string
	today     string
	clearable bool
	width     float32
	onSelect  func(date string)
	onClear   func()
	onClose   func()

	selected  string // 合法 Value（YYYY-MM-DD），空表示无选中
	viewYear  int
	viewMonth int // 0–11

	rend *cyCalendarPickerRenderer
}

// NewCyCalendarPicker 创建触摸日历弹层。
func NewCyCalendarPicker(o CyCalendarOptions) *CyCalendarPicker {
	p := &CyCalendarPicker{
		title:     o.Title,
		subtitle:  o.Subtitle,
		value:     o.Value,
		clearable: o.Clearable,
		width:     cyCalendarNormalizeWidth(o.Width),
		onSelect:  o.OnSelect,
		onClear:   o.OnClear,
		onClose:   o.OnClose,
	}
	if p.title == "" {
		p.title = cyTr("calendar.title")
	}

	// Today：空取运行日；非法记录日志并回退运行日。
	todayStr, todayTime, todayOK := cyCalendarResolveToday(o.Today)
	p.today = todayStr

	// Value：空无选中；合法决定初始展示月与选中格；非法回退 Today 且无选中。
	baseYear, baseMonth := todayTime.Year(), int(todayTime.Month())-1
	if o.Value != "" {
		if vt, ok := cyCalendarParseDate(o.Value); ok {
			p.selected = vt.Format("2006-01-02")
			baseYear, baseMonth = vt.Year(), int(vt.Month())-1
		} else {
			log.Printf("%sinvalid Value %q, fallback to Today (%s)", cyCalLogPrefix, o.Value, p.today)
			p.selected = ""
		}
	} else {
		p.selected = ""
	}
	_ = todayOK
	p.viewYear, p.viewMonth = cyCalendarNormalizeView(baseYear, baseMonth)

	p.ExtendBaseWidget(p)
	return p
}

// SetView 切换当前展示年月并重建 42 格；month 归一化到 0–11（year 随之进位/借位），
// 不改变选中值。
func (p *CyCalendarPicker) SetView(year, month int) {
	if p == nil {
		return
	}
	p.applyView(year, month)
	p.BaseWidget.Refresh()
}

// Refresh 以当前 Value / Today 重算并重绘 42 格（展示月保持不变）。
func (p *CyCalendarPicker) Refresh() {
	if p.rend != nil {
		p.rend.rebuildCells()
		p.rend.rebuildObjects()
	}
	p.BaseWidget.Refresh()
}

func (p *CyCalendarPicker) applyView(year, month int) {
	y, m := cyCalendarNormalizeView(year, month)
	p.viewYear, p.viewMonth = y, m
	if p.rend != nil {
		p.rend.rebuildCells()
		p.rend.rebuildObjects()
	}
}

func (p *CyCalendarPicker) stepMonth(delta int) {
	p.SetView(p.viewYear, p.viewMonth+delta)
}

// CreateRenderer 创建日历弹层渲染器。
func (p *CyCalendarPicker) CreateRenderer() fyne.WidgetRenderer {
	p.ExtendBaseWidget(p)
	r := newCyCalendarPickerRenderer(p)
	p.rend = r
	r.rebuildCells()
	r.rebuildObjects()
	r.Refresh()
	return r
}

func cyCalendarNormalizeWidth(w float32) float32 {
	if w == 0 || math.IsNaN(float64(w)) {
		return cyCalDefaultWidth
	}
	if w < cyCalMinWidth {
		log.Printf("%sWidth=%v < %.0f, clamp to %.0f", cyCalLogPrefix, w, cyCalMinWidth, cyCalMinWidth)
		return cyCalMinWidth
	}
	if w > cyCalMaxWidth {
		log.Printf("%sWidth=%v > %.0f, clamp to %.0f", cyCalLogPrefix, w, cyCalMaxWidth, cyCalMaxWidth)
		return cyCalMaxWidth
	}
	return w
}

func cyCalendarParseDate(s string) (time.Time, bool) {
	if len(s) != 10 {
		return time.Time{}, false
	}
	t, err := time.ParseInLocation("2006-01-02", s, time.Local)
	if err != nil || t.Format("2006-01-02") != s {
		return time.Time{}, false
	}
	return t, true
}

func cyCalendarResolveToday(raw string) (string, time.Time, bool) {
	if raw != "" {
		if t, ok := cyCalendarParseDate(raw); ok {
			return t.Format("2006-01-02"), t, true
		}
		log.Printf("%sinvalid Today %q, fallback to runtime date", cyCalLogPrefix, raw)
	}
	now := time.Now()
	t := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	return t.Format("2006-01-02"), t, false
}

// cyCalendarNormalizeView 将任意年月归一化为 month ∈ [0,11]，year 随之进位/借位。
func cyCalendarNormalizeView(year, month int) (int, int) {
	y, m := year, month
	if m < 0 || m > 11 {
		y += m / 12
		m = m % 12
		if m < 0 {
			m += 12
			y--
		}
	}
	return y, m
}

func cyCalendarTruncate(text string, size float32, style fyne.TextStyle, maxWidth float32) string {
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

// ---------------- 渲染器 ----------------
