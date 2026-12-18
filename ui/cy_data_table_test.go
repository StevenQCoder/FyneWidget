package ui

import (
	"bytes"
	"image/color"
	"log"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func cyDataTableTestRenderer(t *testing.T, table *CyDataTable) *cyDataTableRenderer {
	t.Helper()
	wr := test.WidgetRenderer(table)
	r, ok := wr.(*cyDataTableRenderer)
	if !ok {
		t.Fatalf("renderer = %T, want *cyDataTableRenderer", wr)
	}
	return r
}

func cyDataTableTestNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

// cyDataTableTestButton 是可点击的测试单元格按钮（替代 C19 注入）。
type cyDataTableTestButton struct {
	widget.BaseWidget
	label  string
	taps   int
	width  float32
	height float32
}

var _ fyne.Tappable = (*cyDataTableTestButton)(nil)

func newCyDataTableTestButton(label string, w, h float32) *cyDataTableTestButton {
	b := &cyDataTableTestButton{label: label, width: w, height: h}
	b.ExtendBaseWidget(b)
	return b
}

func (b *cyDataTableTestButton) Tapped(*fyne.PointEvent) {
	b.taps++
}

func (b *cyDataTableTestButton) CreateRenderer() fyne.WidgetRenderer {
	r := &cyDataTableTestButtonRenderer{button: b, bg: canvas.NewRectangle(TokenColor(Primary)), text: canvas.NewText(b.label, color.White)}
	r.text.TextStyle = fyne.TextStyle{Bold: true}
	r.text.TextSize = 13
	r.objects = []fyne.CanvasObject{r.bg, r.text}
	return r
}

type cyDataTableTestButtonRenderer struct {
	button  *cyDataTableTestButton
	bg      *canvas.Rectangle
	text    *canvas.Text
	objects []fyne.CanvasObject
}

func (r *cyDataTableTestButtonRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	m := fyne.MeasureText(r.text.Text, r.text.TextSize, r.text.TextStyle)
	r.text.Move(fyne.NewPos((size.Width-m.Width)/2, (size.Height-m.Height)/2))
}
func (r *cyDataTableTestButtonRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.button.width, r.button.height)
}
func (r *cyDataTableTestButtonRenderer) Refresh() {}
func (r *cyDataTableTestButtonRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}
func (r *cyDataTableTestButtonRenderer) Destroy() {}

// TC-C16-01：4 列（含 1 个权重列）与 8 行，宽 600 布局 → 固定列宽按 Width、权重列占剩余宽度、
// 行高 ≥42；表头高 34 且不随滚动移动。
func TestCyDataTable_TC_C16_01(t *testing.T) {
	test.NewTempApp(t)
	cols := []TableColumn{
		{Key: "deliver", Title: "发货单号 / 客户名称", Weight: 1.6},
		{Key: "shipDate", Title: "发货日期", Width: 96},
		{Key: "priority", Title: "优先级", Width: 58},
		{Key: "recv", Title: "接收时间", Width: 92},
	}
	rows := make([]TableRow, 8)
	for i := 0; i < 8; i++ {
		rows[i] = TableRow{
			ID: "SF-" + string(rune('0'+i)),
			Cells: map[string]fyne.CanvasObject{
				"deliver":  cyCellLine("SF-8821-446"+string(rune('0'+i)), fyne.TextStyle{Bold: true}, "广州华辰物流"),
				"shipDate": cyCellLine("2026-12-16", fyne.TextStyle{Monospace: true}, ""),
				"priority": cyCellLine("优先", fyne.TextStyle{}, ""),
				"recv":     cyCellLine("15:08:0"+string(rune('0'+i)), fyne.TextStyle{Monospace: true}, ""),
			},
		}
	}
	table := NewCyDataTable(CyDataTableOptions{
		Columns:      cols,
		Rows:         rows,
		Dense:        true,
		HeaderHeight: 34,
		RowMinHeight: 42,
		ShowHeader:   true,
	})
	r := cyDataTableTestRenderer(t, table)
	r.Layout(fyne.NewSize(600, 500))

	widths := cyTableColumnWidths(table.columns, 600)
	want := []float32{354, 96, 58, 92}
	for i := range want {
		if diff := widths[i] - want[i]; diff > 0.01 || diff < -0.01 {
			t.Errorf("column %d width = %v, want %v", i, widths[i], want[i])
		}
	}
	// 固定列按 Width，权重列占剩余宽度。
	if got := widths[0] + widths[1] + widths[2] + widths[3]; diffAbs(got-600) > 0.01 {
		t.Errorf("sum widths = %v, want 600", got)
	}
	// 表头高 34，表头文字按列定位。
	if r.headerBg.Size().Height != 34 {
		t.Errorf("header height = %v, want 34", r.headerBg.Size().Height)
	}
	if r.headerBg.Position().Y != 0 || r.headerBg.Position().X != 0 {
		t.Errorf("header position = %v, want (0,0)", r.headerBg.Position())
	}
	if r.headerBorder.Position().Y != 33 || r.headerBorder.Size().Height != 1 {
		t.Errorf("header border y=%v h=%v, want y=33 h=1", r.headerBorder.Position().Y, r.headerBorder.Size().Height)
	}
	if len(r.headerTexts) != 4 || r.headerTexts[0].Text != "发货单号 / 客户名称" {
		t.Fatalf("header texts = %d", len(r.headerTexts))
	}
	if r.headerTexts[1].Position().X != 354+10 {
		t.Errorf("shipDate header x = %v, want %v", r.headerTexts[1].Position().X, 364)
	}
	if r.headerTexts[2].Position().X != 354+96+10 {
		t.Errorf("priority header x = %v, want %v", r.headerTexts[2].Position().X, 460)
	}
	if !r.headerTexts[0].TextStyle.Bold || r.headerTexts[0].TextSize != 12 {
		t.Errorf("header text bold=%v size=%v, want bold 12", r.headerTexts[0].TextStyle.Bold, r.headerTexts[0].TextSize)
	}
	if got := cyDataTableTestNRGBA(r.headerTexts[0].Color); got != cyDataTableTestNRGBA(TokenColor(Text3)) {
		t.Errorf("header text color = %+v, want text3", got)
	}
	// 行高 ≥42，8 行全部存在。
	if len(table.rowWidgets) != 8 {
		t.Fatalf("row widgets = %d, want 8", len(table.rowWidgets))
	}
	for i, rw := range table.rowWidgets {
		if h := rw.MinSize().Height; h < 42 {
			t.Errorf("row %d height = %v, want >= 42", i, h)
		}
	}
	if table.scroll.Position().Y != 34 || table.rowWidgets[0].Position().Y != 0 {
		t.Errorf("scroll y = %v row0 local y = %v, want 34 / 0", table.scroll.Position().Y, table.rowWidgets[0].Position().Y)
	}
	// 表头不随滚动移动，行区在 Scroll 内移动（缩小视口使内容可滚动）。
	r.Layout(fyne.NewSize(600, 200))
	table.scroll.Offset = fyne.NewPos(0, 120)
	table.scroll.Refresh()
	r.Layout(fyne.NewSize(600, 200))
	if r.headerBg.Position().Y != 0 || r.headerTexts[0].Position().Y < 0 {
		t.Errorf("header moved after scroll: bg.y=%v text.y=%v", r.headerBg.Position().Y, r.headerTexts[0].Position().Y)
	}
	if table.scroll.Offset.Y != 120 {
		t.Errorf("scroll offset y = %v, want 120", table.scroll.Offset.Y)
	}
	// 固定列总宽大于可用宽时按比例压缩且最小 32。
	compressed := cyTableColumnWidths(table.columns, 120)
	for _, i := range []int{1, 2, 3} {
		if compressed[i] < 32 {
			t.Errorf("compressed fixed column %d width = %v, want >= 32", i, compressed[i])
		}
	}
	if compressed[0] > 0 {
		t.Errorf("weight column should get 0 remaining when fixed columns exceed width, got %v", compressed[0])
	}
}

func diffAbs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// TC-C16-02：ops 列含可点按钮，点击按钮坐标 → 仅触发按钮 OnTapped，OnRowTapped 不触发。
func TestCyDataTable_TC_C16_02(t *testing.T) {
	test.NewTempApp(t)
	btn := newCyDataTableTestButton("拦截", 56, 38)
	rowTaps := []string{}
	cols := []TableColumn{
		{Key: "idx", Title: "顺序", Width: 44},
		{Key: "task", Title: "打印任务 / 客户名称", Weight: 1},
		{Key: "state", Title: "状态", Width: 64},
		{Key: "ops", Title: "操作", Width: 128, Align: "right", HeaderAlign: "right"},
	}
	rows := []TableRow{
		{
			ID: "T-1",
			Cells: map[string]fyne.CanvasObject{
				"idx":   cyIndexBadge(1, true),
				"task":  cyCellLine("发货面单 · SF-8821-4467", fyne.TextStyle{Bold: true}, "PT-2418 · 广州华辰物流"),
				"state": cyCellLine("待打印", fyne.TextStyle{}, ""),
				"ops":   cyActionRow(btn),
			},
		},
	}
	table := NewCyDataTable(CyDataTableOptions{
		Columns:     cols,
		Rows:        rows,
		Dense:       false,
		ShowHeader:  true,
		OnRowTapped: func(id string) { rowTaps = append(rowTaps, id) },
	})
	r := cyDataTableTestRenderer(t, table)
	w := test.NewWindow(table)
	w.Resize(fyne.NewSize(600, 300))
	r.Layout(fyne.NewSize(600, 300))

	btnAbs := fyne.CurrentApp().Driver().AbsolutePositionForObject(btn)
	center := btnAbs.Add(fyne.NewPos(btn.Size().Width/2, btn.Size().Height/2))
	test.TapCanvas(w.Canvas(), center)
	if btn.taps != 1 {
		t.Errorf("button taps = %d, want 1 (button at abs %v size %v)", btn.taps, btnAbs, btn.Size())
	}
	if len(rowTaps) != 0 {
		t.Errorf("OnRowTapped triggered %v when tapping button, want none", rowTaps)
	}
	// 直接 Tap 按钮同样只触发按钮。
	test.Tap(btn)
	if btn.taps != 2 || len(rowTaps) != 0 {
		t.Errorf("direct tap: btn=%d rows=%v, want 2/none", btn.taps, rowTaps)
	}
	// 按钮区域在 ops 列内：按钮宽度 56 > 44 热区、高 38。
	if btn.MinSize().Width < 38 || btn.MinSize().Height < 38 {
		t.Errorf("cell button size = %v, want >= 38x38", btn.MinSize())
	}
}

// TC-C16-03：点击某行非按钮区域 → OnRowTapped(id) 携带该行 ID 触发一次。
func TestCyDataTable_TC_C16_03(t *testing.T) {
	test.NewTempApp(t)
	var tapped []string
	cols := []TableColumn{
		{Key: "deliver", Title: "发货单号 / 客户名称", Weight: 1.6},
		{Key: "shipDate", Title: "发货日期", Width: 96},
		{Key: "priority", Title: "优先级", Width: 58},
		{Key: "recv", Title: "接收时间", Width: 92},
	}
	rows := []TableRow{
		{ID: "SF-8821-4467", Cells: map[string]fyne.CanvasObject{
			"deliver":  cyCellLine("SF-8821-4467", fyne.TextStyle{Bold: true}, "广州华辰物流"),
			"shipDate": cyCellLine("2026-12-16", fyne.TextStyle{Monospace: true}, ""),
			"priority": cyCellLine("优先", fyne.TextStyle{}, ""),
			"recv":     cyCellLine("15:08:00", fyne.TextStyle{Monospace: true}, ""),
		}},
		{ID: "SF-8821-4468", Cells: map[string]fyne.CanvasObject{
			"deliver":  cyCellLine("SF-8821-4468", fyne.TextStyle{Bold: true}, "上海美尔森"),
			"shipDate": cyCellLine("2026-12-16", fyne.TextStyle{Monospace: true}, ""),
			"priority": cyCellLine("普通", fyne.TextStyle{}, ""),
			"recv":     cyCellLine("15:09:00", fyne.TextStyle{Monospace: true}, ""),
		}},
	}
	table := NewCyDataTable(CyDataTableOptions{
		Columns:         cols,
		Rows:            rows,
		Dense:           true,
		HeaderHeight:    34,
		RowMinHeight:    42,
		ShowHeader:      true,
		HighlightTopRow: true,
		OnRowTapped:     func(id string) { tapped = append(tapped, id) },
	})
	r := cyDataTableTestRenderer(t, table)
	w := test.NewWindow(table)
	w.Resize(fyne.NewSize(600, 300))
	r.Layout(fyne.NewSize(600, 300))

	row0 := table.rowWidgets[0]
	rowAbs := fyne.CurrentApp().Driver().AbsolutePositionForObject(row0)
	// 点击行 0 左侧非交互区域（deliver 列内文本附近）。
	test.TapCanvas(w.Canvas(), rowAbs.Add(fyne.NewPos(20, row0.Size().Height/2)))
	if len(tapped) != 1 || tapped[0] != "SF-8821-4467" {
		t.Fatalf("OnRowTapped = %v, want [SF-8821-4467]", tapped)
	}
	// 点击第二行。
	rowAbs2 := fyne.CurrentApp().Driver().AbsolutePositionForObject(table.rowWidgets[1])
	test.TapCanvas(w.Canvas(), rowAbs2.Add(fyne.NewPos(25, table.rowWidgets[1].Size().Height/2)))
	if len(tapped) != 2 || tapped[1] != "SF-8821-4468" {
		t.Fatalf("OnRowTapped = %v, want second SF-8821-4468", tapped)
	}
	// 首行高亮（浅琥珀底）与按下态色值。
	if !row0.highlighted || table.rowWidgets[1].highlighted {
		t.Errorf("highlight flags = %v/%v, want true/false", row0.highlighted, table.rowWidgets[1].highlighted)
	}
	rr0 := row0.rend
	if got := cyDataTableTestNRGBA(rr0.bg.FillColor); got != cyTableRowHighlightBg {
		t.Errorf("highlight bg = %+v, want %+v", got, cyTableRowHighlightBg)
	}
	row0.pressed = true
	rr0.Refresh()
	if got := cyDataTableTestNRGBA(rr0.bg.FillColor); got != cyTableRowHighlightPressedBg {
		t.Errorf("highlight pressed bg = %+v, want %+v", got, cyTableRowHighlightPressedBg)
	}
	rr1 := table.rowWidgets[1].rend
	table.rowWidgets[1].pressed = true
	rr1.Refresh()
	if got := cyDataTableTestNRGBA(rr1.bg.FillColor); got != cyTableRowPressedBg {
		t.Errorf("normal pressed bg = %+v, want %+v", got, cyTableRowPressedBg)
	}
	// 行分隔：非末行显示，末行无。
	if !rr0.divider.Visible() {
		t.Error("first row divider should be visible")
	}
	if rr1.divider.Visible() {
		t.Error("last row divider should be hidden")
	}
	if got := cyDataTableTestNRGBA(rr0.divider.FillColor); got != cyTableRowDivider {
		t.Errorf("divider color = %+v, want %+v", got, cyTableRowDivider)
	}
	// OnRowTapped 为 nil 时不 panic。
	noCb := NewCyDataTable(CyDataTableOptions{Columns: cols, Rows: rows[:1], Dense: true, ShowHeader: true})
	_ = cyDataTableTestRenderer(t, noCb)
	noCb.rowWidgets[0].Tapped(&fyne.PointEvent{})
}

// TC-C16-04：Rows 为空且提供 EmptyView → EmptyView 整体替代（连表头一起不渲染，规格 §5 C16）。
func TestCyDataTable_TC_C16_04(t *testing.T) {
	test.NewTempApp(t)
	cols := []TableColumn{
		{Key: "deliver", Title: "发货单号 / 客户名称", Weight: 1},
		{Key: "shipDate", Title: "发货日期", Width: 96},
	}
	empty := NewCyEmpty(CyEmptyOptions{Icon: "box", Title: "暂无发货任务", Description: "配置任务地址后将自动拉取"})

	table := NewCyDataTable(CyDataTableOptions{Columns: cols, Rows: nil, ShowHeader: true, Dense: true, EmptyView: empty})
	r := cyDataTableTestRenderer(t, table)
	r.Layout(fyne.NewSize(600, 300))
	if r.headerBg.Visible() || r.headerBorder.Visible() || r.headerTexts[0].Visible() {
		t.Error("header should be hidden when empty (EmptyView replaces the whole table)")
	}
	if !empty.Visible() {
		t.Error("EmptyView should be visible when rows empty")
	}
	if empty.Position().X != 0 || empty.Position().Y != 0 {
		t.Errorf("EmptyView pos = %v, want (0,0)", empty.Position())
	}
	if empty.Size().Width != 600 || empty.Size().Height != 300 {
		t.Errorf("EmptyView size = %v, want 600x300", empty.Size())
	}
	if r.scroll.Visible() {
		t.Error("scroll should be hidden when empty")
	}
	if len(table.rowWidgets) != 0 {
		t.Errorf("row widgets = %d, want 0", len(table.rowWidgets))
	}
	// MinSize 空态不计表头高度。
	if h := r.MinSize().Height; h != empty.MinSize().Height {
		t.Errorf("empty MinSize height = %v, want EmptyView height %v", h, empty.MinSize().Height)
	}

	// ShowHeader=false 空态行为一致：EmptyView 占满。
	table2 := NewCyDataTable(CyDataTableOptions{Columns: cols, Rows: nil, ShowHeader: false, Dense: true, EmptyView: empty})
	r2 := cyDataTableTestRenderer(t, table2)
	r2.Layout(fyne.NewSize(600, 300))
	if r2.headerBg.Visible() {
		t.Error("header should be hidden when ShowHeader=false")
	}
	if empty.Position().Y != 0 || empty.Size().Height != 300 {
		t.Errorf("EmptyView with hidden header: pos=%v size=%v, want y=0 h=300", empty.Position(), empty.Size())
	}
	// SetRows 重新注入数据后表头恢复、EmptyView 隐藏。
	table.SetRows([]TableRow{{ID: "R-1", Cells: map[string]fyne.CanvasObject{
		"deliver":  cyCellLine("SF-8821-4467", fyne.TextStyle{Bold: true}, "广州华辰物流"),
		"shipDate": cyCellLine("2026-12-16", fyne.TextStyle{Monospace: true}, ""),
	}}})
	r.Layout(fyne.NewSize(600, 300))
	if !r.headerBg.Visible() || r.headerBg.Size().Height != 34 {
		t.Errorf("header should be restored after SetRows, visible=%v size=%v", r.headerBg.Visible(), r.headerBg.Size())
	}
	if empty.Visible() {
		t.Error("EmptyView should be hidden after rows are injected")
	}
	if !r.scroll.Visible() {
		t.Error("scroll should be visible after rows are injected")
	}
	// 恢复空态：整体替代。
	table.SetRows(nil)
	r.Layout(fyne.NewSize(600, 300))
	if !empty.Visible() || r.headerBg.Visible() {
		t.Error("empty state should replace header again after SetRows(nil)")
	}
	// Default EmptyView：nil 时回退 C14。
	def := NewCyDataTable(CyDataTableOptions{Columns: cols, ShowHeader: true, Dense: true})
	if _, ok := def.emptyView.(*CyEmpty); !ok {
		t.Errorf("default EmptyView = %T, want *CyEmpty", def.emptyView)
	}
}

// TC-C16-05：Rows 含 120 行 → 全部渲染并记录一次超 100 行告警日志；不崩溃、不截断。
func TestCyDataTable_TC_C16_05(t *testing.T) {
	test.NewTempApp(t)
	cols := []TableColumn{
		{Key: "id", Title: "编号", Width: 80},
		{Key: "name", Title: "名称", Weight: 1},
	}
	makeRows := func(n int) []TableRow {
		rows := make([]TableRow, n)
		for i := 0; i < n; i++ {
			rows[i] = TableRow{ID: "R-" + itoa(i), Cells: map[string]fyne.CanvasObject{
				"id":   cyCellLine(itoa(i), fyne.TextStyle{Monospace: true}, ""),
				"name": cyCellLine("任务 "+itoa(i), fyne.TextStyle{}, ""),
			}}
		}
		return rows
	}
	table := NewCyDataTable(CyDataTableOptions{Columns: cols, Rows: makeRows(2), Dense: true, ShowHeader: true})
	r := cyDataTableTestRenderer(t, table)
	r.Layout(fyne.NewSize(500, 400))
	table.scroll.Offset = fyne.NewPos(0, 50)

	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	table.SetRows(makeRows(120))
	log.SetOutput(prev)

	logs := buf.String()
	if !strings.Contains(logs, "[C16]") {
		t.Errorf("log = %q, want [C16] warning", logs)
	}
	if c := strings.Count(logs, "exceed"); c != 1 {
		t.Errorf("row overflow warnings = %d, want 1; logs=%q", c, logs)
	}
	if len(table.rowWidgets) != 120 {
		t.Fatalf("row widgets = %d, want 120 (no truncation)", len(table.rowWidgets))
	}
	if table.scroll.Offset.Y != 0 {
		t.Errorf("scroll offset after SetRows = %v, want 0 (reset to top)", table.scroll.Offset.Y)
	}
	bodyObjList := test.WidgetRenderer(table.body).Objects()
	if len(bodyObjList) != 120 {
		t.Errorf("body objects = %d, want 120", len(bodyObjList))
	}
	if h := table.body.MinSize().Height; diffAbs(h-120*42) > 0.01 {
		t.Errorf("body content height = %v, want %v", h, 120*42)
	}
	// 恰好 100 行不告警。
	buf.Reset()
	log.SetOutput(&buf)
	table.SetRows(makeRows(100))
	log.SetOutput(prev)
	if strings.Contains(buf.String(), "[C16]") {
		t.Errorf("100 rows should not log warning: %q", buf.String())
	}
	if len(table.rowWidgets) != 100 {
		t.Errorf("100 row widgets = %d, want 100", len(table.rowWidgets))
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// 辅助函数：cyCellLine / cyIndexBadge / cyActionRow 的尺寸、样式与右对齐。
func TestCyDataTable_CellHelpers(t *testing.T) {
	test.NewTempApp(t)
	line := cyCellLine("SF-8821-4467", fyne.TextStyle{Bold: true}, "广州华辰物流")
	lw, ok := line.(*cyTableCellLine)
	if !ok {
		t.Fatalf("cyCellLine type = %T, want *cyTableCellLine", line)
	}
	wr := test.WidgetRenderer(lw).(*cyTableCellLineRenderer)
	wr.Layout(wr.MinSize())
	if !lw.primaryStyle.Bold {
		t.Errorf("primary style = %+v, want bold", lw.primaryStyle)
	}
	if wr.primary == nil || wr.secondary == nil {
		t.Fatal("both primary and secondary should render")
	}
	if wr.primary.TextSize != 13.5 || wr.secondary.TextSize != 12 {
		t.Errorf("cell line sizes = %v/%v, want 13.5/12", wr.primary.TextSize, wr.secondary.TextSize)
	}
	if got := cyDataTableTestNRGBA(wr.primary.Color); got != cyDataTableTestNRGBA(TokenColor(Text)) {
		t.Errorf("primary color = %+v, want text", got)
	}
	if got := cyDataTableTestNRGBA(wr.secondary.Color); got != cyDataTableTestNRGBA(TokenColor(Text3)) {
		t.Errorf("secondary color = %+v, want text3", got)
	}
	if wr.primary.Position().Y >= wr.secondary.Position().Y {
		t.Errorf("secondary should be below primary")
	}
	// 副文可省略。
	onlyPrimary := cyCellLine("仅主文", fyne.TextStyle{}, "").(*cyTableCellLine)
	if len(test.WidgetRenderer(onlyPrimary).Objects()) != 1 {
		t.Errorf("empty secondary should be omitted")
	}

	badge := cyIndexBadge(1, true).(*cyIndexBadgeWidget)
	br := test.WidgetRenderer(badge).(*cyIndexBadgeRenderer)
	if br.MinSize().Width != 30 || br.MinSize().Height != 28 {
		t.Errorf("badge MinSize = %v, want 30x28", br.MinSize())
	}
	if br.bg.CornerRadius != 7 {
		t.Errorf("badge radius = %v, want 7", br.bg.CornerRadius)
	}
	if got := cyDataTableTestNRGBA(br.bg.FillColor); got != cyDataTableTestNRGBA(TokenColor(StatusPriorityBg)) {
		t.Errorf("first badge bg = %+v, want StatusPriorityBg", got)
	}
	if got := cyDataTableTestNRGBA(br.text.Color); got != cyDataTableTestNRGBA(TokenColor(StatusPriority)) {
		t.Errorf("first badge text = %+v, want StatusPriority", got)
	}
	badge2 := cyIndexBadge(2, false).(*cyIndexBadgeWidget)
	br2 := test.WidgetRenderer(badge2).(*cyIndexBadgeRenderer)
	if got := cyDataTableTestNRGBA(br2.bg.FillColor); got != cyDataTableTestNRGBA(TokenColor(StatusQueuedBg)) {
		t.Errorf("other badge bg = %+v, want StatusQueuedBg", got)
	}
	if br2.text.Text != "2" {
		t.Errorf("badge text = %q, want 2", br2.text.Text)
	}

	b1 := newCyDataTableTestButton("优先", 60, 38)
	b2 := newCyDataTableTestButton("拦截", 60, 38)
	rowObj := cyActionRow(b1, b2)
	if got := rowObj.MinSize().Width; diffAbs(got-(60+8+60)) > 0.01 {
		t.Errorf("action row min width = %v, want 128", got)
	}
	if got := rowObj.MinSize().Height; got != 38 {
		t.Errorf("action row min height = %v, want 38", got)
	}
	rowObj.Resize(fyne.NewSize(200, 40))
	b1.Move(fyne.NewPos(0, 0))
	b2.Move(fyne.NewPos(0, 0))
	// 触发 layout 验证右对齐。
	if c, ok := rowObj.(*fyne.Container); ok {
		c.Layout.Layout(c.Objects, fyne.NewSize(200, 40))
	}
	if b2.Position().X+60 > 200+0.01 {
		t.Errorf("action row should keep buttons inside width: b2.x=%v", b2.Position().X)
	}
	if b1.Position().X <= 0 {
		t.Errorf("action row buttons should be right aligned, b1.x=%v", b1.Position().X)
	}
}

// 补充：行 hover 态（对齐 DEMO .row-click:hover）——MouseIn 显示 hover 底、MouseOut 恢复，
// 填充优先级 pressed > hovered > highlighted > surface。
func TestCyDataTable_RowHover(t *testing.T) {
	test.NewTempApp(t)
	cols := []TableColumn{
		{Key: "a", Title: "列A", Weight: 1},
	}
	rows := []TableRow{
		{ID: "R-1", Cells: map[string]fyne.CanvasObject{"a": cyCellLine("A1", fyne.TextStyle{}, "")}},
		{ID: "R-2", Cells: map[string]fyne.CanvasObject{"a": cyCellLine("A2", fyne.TextStyle{}, "")}},
	}
	table := NewCyDataTable(CyDataTableOptions{
		Columns:         cols,
		Rows:            rows,
		Dense:           true,
		ShowHeader:      true,
		HighlightTopRow: true,
	})
	_ = cyDataTableTestRenderer(t, table)

	// 编译期断言：行实现 desktop.Hoverable。
	var _ desktop.Hoverable = table.rowWidgets[0]

	// cyTableRowFill 优先级。
	if got := cyDataTableTestNRGBA(cyTableRowFill(false, false, false)); got != cyDataTableTestNRGBA(TokenColor(Surface)) {
		t.Errorf("normal fill = %+v, want surface", got)
	}
	if got := cyDataTableTestNRGBA(cyTableRowFill(true, false, false)); got != cyDataTableTestNRGBA(cyTableRowHighlightBg) {
		t.Errorf("highlight fill = %+v, want highlight", got)
	}
	if got := cyDataTableTestNRGBA(cyTableRowFill(false, false, true)); got != cyDataTableTestNRGBA(cyTableRowHoverBg) {
		t.Errorf("hover fill = %+v, want hover", got)
	}
	if got := cyDataTableTestNRGBA(cyTableRowFill(true, false, true)); got != cyDataTableTestNRGBA(cyTableRowHoverBg) {
		t.Errorf("hover-on-highlight fill = %+v, want hover", got)
	}
	if got := cyDataTableTestNRGBA(cyTableRowFill(false, true, true)); got != cyDataTableTestNRGBA(cyTableRowPressedBg) {
		t.Errorf("pressed fill = %+v, want pressed (pressed wins over hover)", got)
	}
	if got := cyDataTableTestNRGBA(cyTableRowFill(true, true, true)); got != cyDataTableTestNRGBA(cyTableRowHighlightPressedBg) {
		t.Errorf("highlight pressed fill = %+v, want highlight pressed", got)
	}

	// MouseIn/MouseOut 切换渲染背景（首行高亮态下 hover 也覆盖为 hover 蓝）。
	row0 := table.rowWidgets[0]
	rr0 := row0.rend
	row0.MouseIn(&desktop.MouseEvent{})
	if got := cyDataTableTestNRGBA(rr0.bg.FillColor); got != cyDataTableTestNRGBA(cyTableRowHoverBg) {
		t.Errorf("MouseIn bg = %+v, want hover (hover overrides highlight)", got)
	}
	row0.MouseOut()
	if got := cyDataTableTestNRGBA(rr0.bg.FillColor); got != cyDataTableTestNRGBA(cyTableRowHighlightBg) {
		t.Errorf("MouseOut bg = %+v, want highlight restored", got)
	}

	// 非高亮行 hover 后恢复 surface。
	row1 := table.rowWidgets[1]
	rr1 := row1.rend
	row1.MouseIn(&desktop.MouseEvent{})
	if got := cyDataTableTestNRGBA(rr1.bg.FillColor); got != cyDataTableTestNRGBA(cyTableRowHoverBg) {
		t.Errorf("normal row MouseIn bg = %+v, want hover", got)
	}
	row1.MouseOut()
	if got := cyDataTableTestNRGBA(rr1.bg.FillColor); got != cyDataTableTestNRGBA(TokenColor(Surface)) {
		t.Errorf("normal row MouseOut bg = %+v, want surface", got)
	}
}

// 补充：单元格长文本约束到列宽并按需省略号截断，避免溢出到相邻列（对齐 DEMO .ellipsis）。
func TestCyDataTable_CellTextEllipsis(t *testing.T) {
	test.NewTempApp(t)
	cols := []TableColumn{
		{Key: "a", Title: "列A", Weight: 1},
		{Key: "b", Title: "列B", Width: 120},
	}
	longText := "这是一段非常长的客户名称与订单信息，用于验证单元格文本不会被相邻列覆盖"
	rows := []TableRow{
		{ID: "R-1", Cells: map[string]fyne.CanvasObject{
			"a": canvas.NewText(longText, TokenColor(Text)),
			"b": canvas.NewText("短文本", TokenColor(Text)),
		}},
	}
	table := NewCyDataTable(CyDataTableOptions{Columns: cols, Rows: rows, Dense: true, ShowHeader: true})
	r := cyDataTableTestRenderer(t, table)
	r.Layout(fyne.NewSize(220, 100))

	padH, _ := table.cellPadding()
	contentW := (220 - 120) - 2*padH
	cellA := table.rowWidgets[0].cells[0].(*cyTableCellText)
	cellB := table.rowWidgets[0].cells[1].(*cyTableCellText)
	ra := test.WidgetRenderer(cellA).(*cyTableCellTextRenderer)
	rb := test.WidgetRenderer(cellB).(*cyTableCellTextRenderer)
	if got := fyne.MeasureText(ra.text.Text, ra.text.TextSize, ra.text.TextStyle).Width; got > contentW+0.01 {
		t.Errorf("cell A text width = %v, want <= %v (truncated)", got, contentW)
	}
	if !strings.HasSuffix(ra.text.Text, "…") {
		t.Errorf("cell A text = %q, want trailing ellipsis", ra.text.Text)
	}
	if got := cellA.Position().X + cellA.Size().Width; got > cellB.Position().X {
		t.Errorf("cell A right %v overlaps cell B left %v", got, cellB.Position().X)
	}
	if rb.text.Text != "短文本" {
		t.Errorf("cell B text = %q, want unchanged 短文本", rb.text.Text)
	}
	// 可逆：加宽后文本恢复原文。
	r.Layout(fyne.NewSize(2000, 100))
	if ra.text.Text != longText {
		t.Errorf("cell A text after widening = %q, want full original", ra.text.Text)
	}

	// cyTableCellLine 两行式单元格同样按列宽截断。
	lineRow := []TableRow{
		{ID: "R-2", Cells: map[string]fyne.CanvasObject{
			"a": cyCellLine(longText, fyne.TextStyle{Bold: true}, longText),
			"b": cyCellLine("短", fyne.TextStyle{}, ""),
		}},
	}
	tbl2 := NewCyDataTable(CyDataTableOptions{Columns: cols, Rows: lineRow, Dense: true, ShowHeader: true})
	r2 := cyDataTableTestRenderer(t, tbl2)
	r2.Layout(fyne.NewSize(220, 100))
	line := tbl2.rowWidgets[0].cells[0].(*cyTableCellLine)
	lr := test.WidgetRenderer(line).(*cyTableCellLineRenderer)
	if !strings.HasSuffix(lr.primary.Text, "…") {
		t.Errorf("line primary = %q, want trailing ellipsis", lr.primary.Text)
	}
	if got := fyne.MeasureText(lr.primary.Text, lr.primary.TextSize, lr.primary.TextStyle).Width; got > contentW+0.01 {
		t.Errorf("line primary width = %v, want <= %v", got, contentW)
	}
}

// 边界：非法对齐/列高参数回退并记日志；列对齐生效。
func TestCyDataTable_InvalidColumns(t *testing.T) {
	test.NewTempApp(t)
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(prev)
	cols := []TableColumn{
		{Key: "a", Title: "A", Width: 64, Align: "bogus", HeaderAlign: "weird"},
		{Key: "b", Title: "B", Weight: -2},
	}
	tbl := NewCyDataTable(CyDataTableOptions{Columns: cols, HeaderHeight: 10, RowMinHeight: 100, Dense: true, ShowHeader: true})
	if tbl.headerHeight != 34 {
		t.Errorf("invalid HeaderHeight fallback = %v, want 34", tbl.headerHeight)
	}
	if tbl.rowMinHeight != 64 {
		t.Errorf("RowMinHeight clamp = %v, want 64", tbl.rowMinHeight)
	}
	logs := buf.String()
	if !strings.Contains(logs, "[C16]") {
		t.Errorf("logs = %q, want [C16] warnings", logs)
	}
	for _, c := range tbl.columns {
		if c.Align != "left" || c.HeaderAlign != "left" {
			t.Errorf("column %q align=%q headerAlign=%q, want left/left", c.Key, c.Align, c.HeaderAlign)
		}
		if c.Key == "b" && c.Weight != 1 {
			t.Errorf("negative Weight fallback = %v, want 1", c.Weight)
		}
	}
	// HeaderAlign 缺省跟随 Align。
	cols2 := []TableColumn{{Key: "ops", Title: "操作", Width: 128, Align: "right"}}
	tbl2 := NewCyDataTable(CyDataTableOptions{Columns: cols2, Dense: true, ShowHeader: true})
	if tbl2.columns[0].HeaderAlign != "right" {
		t.Errorf("HeaderAlign default = %q, want right", tbl2.columns[0].HeaderAlign)
	}
	// a11y label 保留。
	tbl3 := NewCyDataTable(CyDataTableOptions{Columns: cols2, Dense: true, ShowHeader: true, A11yLabel: "已接收发货任务，共 8 条"})
	if tbl3.a11yLabel != "已接收发货任务，共 8 条" {
		t.Errorf("a11yLabel = %q", tbl3.a11yLabel)
	}
}
