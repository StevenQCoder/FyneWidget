package ui

import (
	"image/color"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
)

// ---------------- C34 测试辅助 ----------------

type cyCalTestTheme struct {
	fyne.Theme
	bp Breakpoint
}

func (t cyCalTestTheme) Breakpoint() Breakpoint { return t.bp }
func (t cyCalTestTheme) Compact() bool          { return t.bp == BPCompact }

func cyCalTestUseBP(t *testing.T, bp Breakpoint) {
	t.Helper()
	test.ApplyTheme(t, cyCalTestTheme{Theme: test.Theme(), bp: bp})
}

func cyCalTestNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func cyCalTestAssertColor(t *testing.T, name string, got color.Color, want color.NRGBA) {
	t.Helper()
	if n := cyCalTestNRGBA(got); n != want {
		t.Errorf("%s color = %+v, want %+v", name, n, want)
	}
}

func cyCalTestApprox(t *testing.T, name string, got, want float32) {
	t.Helper()
	if diff := got - want; diff > 0.01 || diff < -0.01 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func cyCalTestRenderer(t *testing.T, p *CyCalendarPicker) *cyCalendarPickerRenderer {
	t.Helper()
	wr := test.WidgetRenderer(p)
	r, ok := wr.(*cyCalendarPickerRenderer)
	if !ok {
		t.Fatalf("renderer = %T, want *cyCalendarPickerRenderer", wr)
	}
	return r
}

func cyCalTestLayout(t *testing.T, p *CyCalendarPicker) *cyCalendarPickerRenderer {
	t.Helper()
	r := cyCalTestRenderer(t, p)
	size := r.MinSize()
	p.Resize(size)
	r.Layout(size)
	return r
}

func cyCalTestCellRenderer(t *testing.T, cell *cyDayCell) *cyDayCellRenderer {
	t.Helper()
	wr := test.WidgetRenderer(cell)
	r, ok := wr.(*cyDayCellRenderer)
	if !ok {
		t.Fatalf("cell renderer = %T, want *cyDayCellRenderer", wr)
	}
	return r
}

func cyCalTestFindCell(r *cyCalendarPickerRenderer, date string) *cyDayCell {
	for _, c := range r.cells {
		if c.date == date {
			return c
		}
	}
	return nil
}

func cyCalTestFindCellByDay(r *cyCalendarPickerRenderer, day int, other bool) *cyDayCell {
	for _, c := range r.cells {
		if c.day == day && c.other == other {
			return c
		}
	}
	return nil
}

func cyCalTestNextMonthFirst(y int, m time.Month) string {
	first := time.Date(y, m, 1, 0, 0, 0, 0, time.Local)
	offset := (int(first.Weekday()) + 6) % 7
	return first.AddDate(0, 0, -offset).Format("2006-01-02")
}

// TC-C34-01：给定 Value/Today=2026-12-17，周一首列、42 格、首格补 2026-11-30，
// 「17」同时为选中（主色底白字）与今天（白色圆点）。
func TestCyCalendarPicker_TC_C34_01(t *testing.T) {
	for _, tc := range []struct {
		name    string
		bp      Breakpoint
		compact bool
	}{
		{"wide_1920x1080", BPWide, false},
		{"compact_1366x768", BPCompact, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyCalTestUseBP(t, tc.bp)

			p := NewCyCalendarPicker(CyCalendarOptions{Value: "2026-12-17", Today: "2026-12-17"})
			r := cyCalTestLayout(t, p)

			if p.title != "选择日期" {
				t.Errorf("default title = %q, want 选择日期", p.title)
			}
			if r.monthText.Text != "2026 年 12 月" {
				t.Errorf("month title = %q, want 2026 年 12 月", r.monthText.Text)
			}
			cyCalTestApprox(t, "monthText.TextSize", r.monthText.TextSize, 18)
			if !r.monthText.TextStyle.Bold {
				t.Error("month text should be bold")
			}

			// 星期头：周一为首列，六/日 blocked 红
			wantWeek := []string{"一", "二", "三", "四", "五", "六", "日"}
			for i, want := range wantWeek {
				if r.weekTexts[i].Text != want {
					t.Errorf("week[%d] = %q, want %q", i, r.weekTexts[i].Text, want)
				}
				cyCalTestApprox(t, "week font", r.weekTexts[i].TextSize, 12.5)
				if !r.weekTexts[i].TextStyle.Bold {
					t.Errorf("week[%d] should be bold", i)
				}
				if i >= 5 {
					cyCalTestAssertColor(t, "weekend", r.weekTexts[i].Color, cyCalTestNRGBA(TokenColor(StatusBlocked)))
				} else {
					cyCalTestAssertColor(t, "weekday", r.weekTexts[i].Color, cyCalTestNRGBA(TokenColor(Text3)))
				}
			}

			// 42 格；2026-12-01 为周二 → 首格补 2026-11-30（周一）
			if len(r.cells) != 42 {
				t.Fatalf("cells = %d, want 42", len(r.cells))
			}
			if r.cells[0].date != "2026-11-30" || !r.cells[0].other || r.cells[0].day != 30 {
				t.Errorf("cell[0] = %s other=%v day=%d, want 2026-11-30 other=true day=30",
					r.cells[0].date, r.cells[0].other, r.cells[0].day)
			}
			if r.cells[1].date != "2026-12-01" || r.cells[1].other {
				t.Errorf("cell[1] = %s other=%v, want 2026-12-01 other=false", r.cells[1].date, r.cells[1].other)
			}
			if r.cells[41].date != "2027-01-10" {
				t.Errorf("cell[41] = %s, want 2027-01-10", r.cells[41].date)
			}
			for i := 1; i < 42; i++ {
				prev, _ := time.ParseInLocation("2006-01-02", r.cells[i-1].date, time.Local)
				want := prev.AddDate(0, 0, 1).Format("2006-01-02")
				if r.cells[i].date != want {
					t.Fatalf("cell[%d].date = %s, want %s (sequential)", i, r.cells[i].date, want)
				}
			}

			// 跨月格：透明底、灰字（#c2cad6）、常规字重
			otherCell := r.cells[0]
			otherR := cyCalTestCellRenderer(t, otherCell)
			if a := cyCalTestNRGBA(otherR.bg.FillColor).A; a != 0 {
				t.Errorf("other cell bg alpha = %d, want 0 (transparent)", a)
			}
			cyCalTestAssertColor(t, "other text", otherR.label.Color, color.NRGBA{R: 0xc2, G: 0xca, B: 0xd6, A: 0xff})
			if otherR.label.TextStyle.Bold {
				t.Error("other cell should be regular weight")
			}
			if otherR.dot.Visible() {
				t.Error("non-today cell should not show dot")
			}

			// 普通格：surface2 底、text 色、粗体
			normal := cyCalTestFindCell(r, "2026-12-16")
			if normal == nil {
				t.Fatal("cell 2026-12-16 not found")
			}
			normalR := cyCalTestCellRenderer(t, normal)
			cyCalTestAssertColor(t, "normal bg", normalR.bg.FillColor, cyCalTestNRGBA(TokenColor(Surface2)))
			cyCalTestAssertColor(t, "normal text", normalR.label.Color, cyCalTestNRGBA(TokenColor(Text)))
			if !normalR.label.TextStyle.Bold || normalR.label.Text != "16" {
				t.Errorf("normal label = %q bold=%v, want 16 bold", normalR.label.Text, normalR.label.TextStyle.Bold)
			}
			cyCalTestApprox(t, "cell font", normalR.label.TextSize, 15)

			// 「17」：选中 + 今天 → primary 底、白字、白点、primary 边
			sel := cyCalTestFindCell(r, "2026-12-17")
			if sel == nil {
				t.Fatal("cell 2026-12-17 not found")
			}
			if !sel.selected || !sel.today {
				t.Fatalf("17 cell selected=%v today=%v, want both true", sel.selected, sel.today)
			}
			selR := cyCalTestCellRenderer(t, sel)
			cyCalTestAssertColor(t, "selected bg", selR.bg.FillColor, cyCalTestNRGBA(TokenColor(Primary)))
			cyCalTestAssertColor(t, "selected border", selR.bg.StrokeColor, cyCalTestNRGBA(TokenColor(Primary)))
			cyCalTestAssertColor(t, "selected text", selR.label.Color, cyCalWhite)
			if !selR.dot.Visible() {
				t.Fatal("today+selected dot should be visible")
			}
			cyCalTestAssertColor(t, "today+selected dot", selR.dot.FillColor, cyCalWhite)
			cyCalTestApprox(t, "dot size", selR.dot.Size().Width, 5)
			cyCalTestApprox(t, "dot size h", selR.dot.Size().Height, 5)
			// 圆点位于底部（bottom:5px）
			cyCalTestApprox(t, "dot bottom", selR.dot.Position().Y+selR.dot.Size().Height, sel.Size().Height-5)

			// 网格 7 列：列间距 6、格高 48（紧凑 44）
			cellH := float32(48)
			gap := float32(6)
			if tc.compact {
				cellH = 44
				gap = 5
			}
			cyCalTestApprox(t, "cell[0].Height", r.cells[0].Size().Height, cellH)
			cyCalTestApprox(t, "cell gap", r.cells[1].Position().X-(r.cells[0].Position().X+r.cells[0].Size().Width), gap)
			cyCalTestApprox(t, "row gap", r.cells[7].Position().Y-(r.cells[0].Position().Y+cellH), gap)
			for i := 0; i < 7; i++ {
				cyCalTestApprox(t, "row0 same Y", r.cells[i].Position().Y, r.cells[0].Position().Y)
			}
			cyCalTestApprox(t, "cell[7] row1", r.cells[7].Position().X, r.cells[0].Position().X)
		})
	}
}

// TC-C34-02：Value 为空、Today=2026-12-17 → 展示 2026 年 12 月，无选中格；
// 「17」显示今天样式（蓝边、蓝字、浅蓝底、底部蓝点）。
func TestCyCalendarPicker_TC_C34_02(t *testing.T) {
	test.NewTempApp(t)
	cyCalTestUseBP(t, BPWide)

	p := NewCyCalendarPicker(CyCalendarOptions{Value: "", Today: "2026-12-17"})
	r := cyCalTestLayout(t, p)
	if r.monthText.Text != "2026 年 12 月" {
		t.Fatalf("month title = %q, want 2026 年 12 月", r.monthText.Text)
	}
	for _, c := range r.cells {
		if c.selected {
			t.Fatalf("cell %s should not be selected when Value empty", c.date)
		}
	}
	cell := cyCalTestFindCell(r, "2026-12-17")
	if cell == nil {
		t.Fatal("cell 2026-12-17 not found")
	}
	if !cell.today || cell.selected {
		t.Fatalf("17 today=%v selected=%v, want today=true selected=false", cell.today, cell.selected)
	}
	cr := cyCalTestCellRenderer(t, cell)
	cyCalTestAssertColor(t, "today bg", cr.bg.FillColor, cyCalTodayBg)
	cyCalTestAssertColor(t, "today border", cr.bg.StrokeColor, cyCalTestNRGBA(TokenColor(PrimaryBorder)))
	cyCalTestAssertColor(t, "today text", cr.label.Color, cyCalTestNRGBA(TokenColor(Primary)))
	if !cr.dot.Visible() {
		t.Fatal("today dot should be visible")
	}
	cyCalTestAssertColor(t, "today dot", cr.dot.FillColor, cyCalTestNRGBA(TokenColor(Primary)))
	if cr.label.Text != "17" {
		t.Errorf("today label = %q, want 17", cr.label.Text)
	}
	// 其他格没有圆点
	other := cyCalTestCellRenderer(t, cyCalTestFindCell(r, "2026-12-16"))
	if other.dot.Visible() {
		t.Error("non-today cell must not show dot")
	}
}

// TC-C34-03：点击跨月灰格「30」（2026-11-30）→ OnSelect 调用一次且只回调，
// 展示月份不变、选中样式不迁移。
func TestCyCalendarPicker_TC_C34_03(t *testing.T) {
	test.NewTempApp(t)
	cyCalTestUseBP(t, BPWide)

	var got []string
	p := NewCyCalendarPicker(CyCalendarOptions{
		Value: "2026-12-17", Today: "2026-12-17",
		OnSelect: func(date string) { got = append(got, date) },
	})
	r := cyCalTestLayout(t, p)

	cell := cyCalTestFindCell(r, "2026-11-30")
	if cell == nil {
		t.Fatal("cross-month cell 2026-11-30 not found")
	}
	if !cell.other {
		t.Fatal("2026-11-30 should be other-month cell")
	}
	cell.Tapped(&fyne.PointEvent{})
	if len(got) != 1 || got[0] != "2026-11-30" {
		t.Fatalf("OnSelect calls = %v, want [2026-11-30]", got)
	}
	if r.monthText.Text != "2026 年 12 月" {
		t.Errorf("month title changed to %q, want 2026 年 12 月", r.monthText.Text)
	}
	if p.viewYear != 2026 || p.viewMonth != 11 {
		t.Errorf("viewMonth = %d/%d, want 2026/11", p.viewYear, p.viewMonth)
	}
	if p.selected != "2026-12-17" {
		t.Errorf("selected = %q, want 2026-12-17 (unchanged)", p.selected)
	}
	sel := cyCalTestFindCell(r, "2026-12-17")
	if sel == nil || !sel.selected {
		t.Fatal("17 cell should remain selected")
	}
	if cell.selected {
		t.Error("clicked cross-month cell must not become selected")
	}
	if cellR := cyCalTestCellRenderer(t, cell); cyCalTestNRGBA(cellR.bg.FillColor).A != 0 {
		t.Error("clicked cross-month cell should keep transparent bg")
	}
}

// TC-C34-04：展示 2026 年 12 月，点「下月」两次 → 2027 年 1 月、2027 年 2 月（跨年回绕）；不触发 OnSelect。
func TestCyCalendarPicker_TC_C34_04(t *testing.T) {
	test.NewTempApp(t)
	cyCalTestUseBP(t, BPWide)

	selCalls := 0
	p := NewCyCalendarPicker(CyCalendarOptions{
		Value: "2026-12-17", Today: "2026-12-17",
		OnSelect: func(string) { selCalls++ },
	})
	r := cyCalTestLayout(t, p)
	if r.monthText.Text != "2026 年 12 月" {
		t.Fatalf("initial month = %q", r.monthText.Text)
	}

	r.nextBtn.Tapped(&fyne.PointEvent{})
	if r.monthText.Text != "2027 年 1 月" {
		t.Fatalf("after 1 next: month = %q, want 2027 年 1 月", r.monthText.Text)
	}
	if len(r.cells) != 42 {
		t.Fatalf("cells after next = %d, want 42", len(r.cells))
	}
	wantFirstJan := cyCalTestNextMonthFirst(2027, time.January)
	if r.cells[0].date != wantFirstJan {
		t.Errorf("Jan 2027 first cell = %s, want %s", r.cells[0].date, wantFirstJan)
	}
	if p.viewYear != 2027 || p.viewMonth != 0 {
		t.Errorf("view = %d/%d, want 2027/0", p.viewYear, p.viewMonth)
	}

	r.nextBtn.Tapped(&fyne.PointEvent{})
	if r.monthText.Text != "2027 年 2 月" {
		t.Fatalf("after 2 next: month = %q, want 2027 年 2 月", r.monthText.Text)
	}
	if p.viewYear != 2027 || p.viewMonth != 1 {
		t.Errorf("view = %d/%d, want 2027/1", p.viewYear, p.viewMonth)
	}
	if r.cells[0].date != "2027-02-01" {
		t.Errorf("Feb 2027 first cell = %s, want 2027-02-01 (Mon)", r.cells[0].date)
	}
	if selCalls != 0 {
		t.Errorf("OnSelect calls = %d, want 0", selCalls)
	}
}

// TC-C34-05：Clearable=true 点击「清空」仅调用 OnClear 一次；Clearable=false 不渲染「清空」按钮。
func TestCyCalendarPicker_TC_C34_05(t *testing.T) {
	test.NewTempApp(t)
	cyCalTestUseBP(t, BPWide)

	clearCalls, selectCalls := 0, 0
	p := NewCyCalendarPicker(CyCalendarOptions{
		Value: "2026-12-17", Today: "2026-12-17", Clearable: true,
		OnClear:  func() { clearCalls++ },
		OnSelect: func(string) { selectCalls++ },
	})
	r := cyCalTestLayout(t, p)
	if r.clearBtn == nil {
		t.Fatal("clearBtn should exist when Clearable=true")
	}
	if r.clearBtn.text != "清空" || r.clearBtn.kind != "ghost" || r.clearBtn.icon != "" {
		t.Errorf("clearBtn = text:%q kind:%q icon:%q, want 清空/ghost/no-icon",
			r.clearBtn.text, r.clearBtn.kind, r.clearBtn.icon)
	}
	if r.todayBtn.text != "今天" || r.todayBtn.kind != "ghost" || r.todayBtn.icon != "calendar" {
		t.Errorf("todayBtn = text:%q kind:%q icon:%q, want 今天/ghost/calendar",
			r.todayBtn.text, r.todayBtn.kind, r.todayBtn.icon)
	}
	if r.closeBtn.text != "关闭" || r.closeBtn.kind != "primary" || r.closeBtn.icon != "" {
		t.Errorf("closeBtn = text:%q kind:%q icon:%q, want 关闭/primary/no-icon",
			r.closeBtn.text, r.closeBtn.kind, r.closeBtn.icon)
	}

	// 按钮顺序：今天 → 清空 → 关闭；等宽等分、间距 10、高 48
	btns := []*CyButton{r.todayBtn, r.clearBtn, r.closeBtn}
	for i, b := range btns {
		cyCalTestApprox(t, "footer button height", b.Size().Height, 48)
		cyCalTestApprox(t, "footer font", b.spec.font, 14.5)
		if i > 0 {
			prev := btns[i-1]
			cyCalTestApprox(t, "footer gap", b.Position().X-(prev.Position().X+prev.Size().Width), 10)
			cyCalTestApprox(t, "footer equal width", b.Size().Width, btns[0].Size().Width)
			cyCalTestApprox(t, "footer same Y", b.Position().Y, btns[0].Position().Y)
		}
	}
	cyCalTestApprox(t, "footer left pad", btns[0].Position().X, 18)
	cyCalTestApprox(t, "footer right pad", r.metrics.width-(r.closeBtn.Position().X+r.closeBtn.Size().Width), 18)

	r.clearBtn.Tapped(&fyne.PointEvent{})
	if clearCalls != 1 {
		t.Errorf("OnClear calls = %d, want 1", clearCalls)
	}
	if selectCalls != 0 {
		t.Errorf("OnSelect calls = %d, want 0", selectCalls)
	}

	// Clearable=false：不渲染「清空」
	p2 := NewCyCalendarPicker(CyCalendarOptions{Value: "2026-12-17", Today: "2026-12-17", Clearable: false})
	r2 := cyCalTestLayout(t, p2)
	if r2.clearBtn != nil {
		t.Fatal("clearBtn should be nil when Clearable=false")
	}
	for _, o := range r2.Objects() {
		if o == r2.clearBtn {
			t.Error("clear button should not be in renderer objects")
		}
	}
	// 两个按钮等宽（今天 + 关闭）
	btnW := r2.todayBtn.Size().Width
	cyCalTestApprox(t, "2-btn today width", btnW, r2.closeBtn.Size().Width)
	cyCalTestApprox(t, "2-btn total", btnW*2+10, 440-36)
	cyCalTestApprox(t, "2-btn gap", r2.closeBtn.Position().X-(r2.todayBtn.Position().X+btnW), 10)
}

// TC-C34-06：点击底部「今天」→ OnSelect(Today) 调用一次，参数等于注入的 Today。
func TestCyCalendarPicker_TC_C34_06(t *testing.T) {
	test.NewTempApp(t)
	cyCalTestUseBP(t, BPWide)

	var got []string
	clearCalls, closeCalls := 0, 0
	p := NewCyCalendarPicker(CyCalendarOptions{
		Value: "2026-12-05", Today: "2026-12-17",
		OnSelect: func(date string) { got = append(got, date) },
		OnClear:  func() { clearCalls++ },
		OnClose:  func() { closeCalls++ },
	})
	r := cyCalTestLayout(t, p)
	r.todayBtn.Tapped(&fyne.PointEvent{})
	if len(got) != 1 || got[0] != "2026-12-17" {
		t.Fatalf("OnSelect calls = %v, want [2026-12-17]", got)
	}
	if clearCalls != 0 || closeCalls != 0 {
		t.Errorf("clear=%d close=%d, want 0/0", clearCalls, closeCalls)
	}
}

// TC-C34-07：展示 2026 年 12 月，SetView(2026, 0) → 标题「2026 年 1 月」并重建 42 格；选中值不变。
func TestCyCalendarPicker_TC_C34_07(t *testing.T) {
	test.NewTempApp(t)
	cyCalTestUseBP(t, BPWide)

	p := NewCyCalendarPicker(CyCalendarOptions{Value: "2026-12-17", Today: "2026-12-17"})
	r := cyCalTestLayout(t, p)
	oldFirst := r.cells[0]
	if r.monthText.Text != "2026 年 12 月" {
		t.Fatalf("initial month = %q", r.monthText.Text)
	}

	p.SetView(2026, 0)
	if r.monthText.Text != "2026 年 1 月" {
		t.Fatalf("after SetView(2026,0) month = %q, want 2026 年 1 月", r.monthText.Text)
	}
	if len(r.cells) != 42 {
		t.Fatalf("cells = %d, want 42", len(r.cells))
	}
	if r.cells[0] == oldFirst {
		t.Error("cells should be rebuilt after SetView")
	}
	if r.cells[0].date != cyCalTestNextMonthFirst(2026, time.January) {
		t.Errorf("Jan 2026 first cell = %s, want %s", r.cells[0].date, cyCalTestNextMonthFirst(2026, time.January))
	}
	if p.selected != "2026-12-17" {
		t.Errorf("selected = %q, want 2026-12-17 (unchanged)", p.selected)
	}
	for _, c := range r.cells {
		if c.selected {
			t.Errorf("no cell should be selected in Jan 2026 view, got %s", c.date)
		}
	}
	if p.viewYear != 2026 || p.viewMonth != 0 {
		t.Errorf("view = %d/%d, want 2026/0", p.viewYear, p.viewMonth)
	}

	// 切回 2026-12：原选中值仍在 17 日生效
	p.SetView(2026, 11)
	if r.monthText.Text != "2026 年 12 月" {
		t.Fatalf("back to 2026-12 month = %q", r.monthText.Text)
	}
	sel := cyCalTestFindCell(r, "2026-12-17")
	if sel == nil || !sel.selected {
		t.Error("2026-12-17 should be selected again after returning to Dec 2026")
	}
}

// TC-C34-08：SetView(2026,-1) / SetView(2026,12) 归一化到 0–11（year 进位/借位）且不 panic。
// 注：规格 §5 规定 viewMonth 0–11 且 month 归一化到 0–11（year 随之进位/借位），
// 因此 -1 → 2025 年 12 月、12 → 2027 年 1 月（开发文档该用例文字「2025 年 11 月 / 2026 年 12 月」与 0 基月份矛盾，按规格原文实现）。
func TestCyCalendarPicker_TC_C34_08(t *testing.T) {
	test.NewTempApp(t)
	cyCalTestUseBP(t, BPWide)

	p := NewCyCalendarPicker(CyCalendarOptions{Value: "2026-12-17", Today: "2026-12-17"})
	r := cyCalTestLayout(t, p)

	p.SetView(2026, -1)
	if p.viewYear != 2025 || p.viewMonth != 11 {
		t.Errorf("SetView(2026,-1) => %d/%d, want 2025/11", p.viewYear, p.viewMonth)
	}
	if r.monthText.Text != "2025 年 12 月" {
		t.Errorf("month title = %q, want 2025 年 12 月", r.monthText.Text)
	}
	if len(r.cells) != 42 {
		t.Errorf("cells = %d, want 42", len(r.cells))
	}

	p.SetView(2026, 12)
	if p.viewYear != 2027 || p.viewMonth != 0 {
		t.Errorf("SetView(2026,12) => %d/%d, want 2027/0", p.viewYear, p.viewMonth)
	}
	if r.monthText.Text != "2027 年 1 月" {
		t.Errorf("month title = %q, want 2027 年 1 月", r.monthText.Text)
	}

	// 额外越界：-13 → 2024 年 12 月；25 → 2028 年 2 月；不 panic
	p.SetView(2026, -13)
	if p.viewYear != 2024 || p.viewMonth != 11 {
		t.Errorf("SetView(2026,-13) => %d/%d, want 2024/11", p.viewYear, p.viewMonth)
	}
	p.SetView(2026, 25)
	if p.viewYear != 2028 || p.viewMonth != 1 {
		t.Errorf("SetView(2026,25) => %d/%d, want 2028/1", p.viewYear, p.viewMonth)
	}
}

// TC-C34-09：布局断言（1920×1080：Width 440、格高 48、间距 6；1366×768：Width 400、格高 44、间距 5），
// 7 列等分、整卡不出现滚动容器。
func TestCyCalendarPicker_TC_C34_09(t *testing.T) {
	cases := []struct {
		name    string
		bp      Breakpoint
		width   float32
		cellH   float32
		gap     float32
		btnSize float32
	}{
		{"wide_1920x1080", BPWide, 440, 48, 6, 48},
		{"compact_1366x768", BPCompact, 400, 44, 5, 44},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyCalTestUseBP(t, tc.bp)

			p := NewCyCalendarPicker(CyCalendarOptions{Value: "2026-12-17", Today: "2026-12-17", Width: tc.width})
			r := cyCalTestLayout(t, p)

			if p.width != tc.width {
				t.Errorf("width = %v, want %v", p.width, tc.width)
			}
			min := p.MinSize()
			cyCalTestApprox(t, "MinSize.Width", min.Width, tc.width)
			if min.Height < 400 {
				t.Errorf("MinSize.Height = %v, want plausible card height", min.Height)
			}
			cyCalTestApprox(t, "metrics.width", r.metrics.width, tc.width)
			cyCalTestApprox(t, "metrics.cellH", r.metrics.cellH, tc.cellH)
			cyCalTestApprox(t, "metrics.gap", r.metrics.gap, tc.gap)
			cyCalTestApprox(t, "metrics.btnSize", r.metrics.btnSize, tc.btnSize)

			// 导航按钮尺寸
			cyCalTestApprox(t, "prevBtn size", r.prevBtn.Size().Width, tc.btnSize)
			cyCalTestApprox(t, "prevBtn height", r.prevBtn.Size().Height, tc.btnSize)
			cyCalTestApprox(t, "nextBtn size", r.nextBtn.Size().Width, tc.btnSize)

			// 7 等分：列宽 = (Width - 2*18 - 6*gap) / 7
			wantColW := (tc.width - 36 - 6*tc.gap) / 7
			cyCalTestApprox(t, "colW", r.metrics.colW, wantColW)
			cyCalTestApprox(t, "cell0 X", r.cells[0].Position().X, 18)
			cyCalTestApprox(t, "cell0 width", r.cells[0].Size().Width, wantColW)
			cyCalTestApprox(t, "cell0 height", r.cells[0].Size().Height, tc.cellH)
			for i := 1; i < 7; i++ {
				prev := r.cells[i-1]
				cur := r.cells[i]
				cyCalTestApprox(t, "column gap", cur.Position().X-(prev.Position().X+prev.Size().Width), tc.gap)
				cyCalTestApprox(t, "column width", cur.Size().Width, wantColW)
				cyCalTestApprox(t, "column same Y", cur.Position().Y, r.cells[0].Position().Y)
			}
			lastCol := r.cells[6]
			cyCalTestApprox(t, "grid right pad", tc.width-(lastCol.Position().X+lastCol.Size().Width), 18)
			for row := 1; row < 6; row++ {
				above := r.cells[(row-1)*7]
				cur := r.cells[row*7]
				cyCalTestApprox(t, "row gap", cur.Position().Y-(above.Position().Y+above.Size().Height), tc.gap)
			}
			// 42 格全部位于卡片边界内
			for i, c := range r.cells {
				pos := c.Position()
				sz := c.Size()
				if pos.X < 0 || pos.Y < 0 || pos.X+sz.Width > tc.width+0.01 {
					t.Fatalf("cell[%d] outside card: pos=%v size=%v width=%v", i, pos, sz, tc.width)
				}
			}

			// 不出现滚动容器
			for _, o := range r.Objects() {
				if _, ok := o.(*container.Scroll); ok {
					t.Error("calendar card must not contain a scroll container")
				}
			}
		})
	}
}

// TC-C34-10：Value 非法（"not-a-date"）→ 回退 Today 所在月份展示，不 panic、无选中。
func TestCyCalendarPicker_TC_C34_10(t *testing.T) {
	test.NewTempApp(t)
	cyCalTestUseBP(t, BPWide)

	p := NewCyCalendarPicker(CyCalendarOptions{Value: "not-a-date", Today: "2026-12-17"})
	r := cyCalTestLayout(t, p)
	if r.monthText.Text != "2026 年 12 月" {
		t.Fatalf("month title = %q, want 2026 年 12 月", r.monthText.Text)
	}
	if p.selected != "" {
		t.Errorf("selected = %q, want empty for invalid Value", p.selected)
	}
	for _, c := range r.cells {
		if c.selected {
			t.Errorf("no cell should be selected for invalid Value, got %s", c.date)
		}
	}
	cell := cyCalTestFindCell(r, "2026-12-17")
	if cell == nil || !cell.today {
		t.Fatal("2026-12-17 should be today after fallback")
	}
}

// 补充：关闭回调、Width 钳制、默认值、按下态优先级与上月跨年回绕。
func TestCyCalendarPicker_Extra_CloseRefreshAndPressed(t *testing.T) {
	test.NewTempApp(t)
	cyCalTestUseBP(t, BPWide)

	closeCalls := 0
	p := NewCyCalendarPicker(CyCalendarOptions{
		Value: "2026-12-17", Today: "2026-12-17",
		OnClose: func() { closeCalls++ },
	})
	r := cyCalTestLayout(t, p)
	r.closeX.Tapped(&fyne.PointEvent{})
	r.closeBtn.Tapped(&fyne.PointEvent{})
	if closeCalls != 2 {
		t.Errorf("OnClose calls = %d, want 2", closeCalls)
	}
	cyCalTestApprox(t, "closeX size", r.closeX.Size().Width, 44)
	cyCalTestApprox(t, "closeX height", r.closeX.Size().Height, 44)
	if r.titleText.Text != "选择日期" {
		t.Errorf("titleText = %q, want 选择日期", r.titleText.Text)
	}

	// 按下态优先级最高：选中格、今天格、跨月格按底色 #dce9ff
	pressedBg := color.NRGBA{R: 0xdc, G: 0xe9, B: 0xff, A: 0xff}
	for _, date := range []string{"2026-12-17", "2026-11-30", "2026-12-16"} {
		cell := cyCalTestFindCell(r, date)
		if cell == nil {
			t.Fatalf("cell %s not found", date)
		}
		cell.pressed = true
		cell.Refresh()
		cr := cyCalTestCellRenderer(t, cell)
		cyCalTestAssertColor(t, "pressed "+date, cr.bg.FillColor, pressedBg)
		cell.pressed = false
		cell.Refresh()
	}

	// 上月跨年回绕：2026-01 → 2025-12
	p2 := NewCyCalendarPicker(CyCalendarOptions{Value: "2026-01-15", Today: "2026-01-15"})
	r2 := cyCalTestLayout(t, p2)
	r2.prevBtn.Tapped(&fyne.PointEvent{})
	if r2.monthText.Text != "2025 年 12 月" {
		t.Errorf("prev from Jan = %q, want 2025 年 12 月", r2.monthText.Text)
	}
	p2.Refresh()
	if len(r2.cells) != 42 || r2.monthText.Text != "2025 年 12 月" {
		t.Errorf("Refresh should keep 42 cells and view month, got %d / %q", len(r2.cells), r2.monthText.Text)
	}

	// Width 钳制 380–480，0 → 默认 440
	if got := cyCalendarNormalizeWidth(0); got != 440 {
		t.Errorf("Width 0 => %v, want 440", got)
	}
	if got := cyCalendarNormalizeWidth(100); got != 380 {
		t.Errorf("Width 100 => %v, want 380", got)
	}
	if got := cyCalendarNormalizeWidth(900); got != 480 {
		t.Errorf("Width 900 => %v, want 480", got)
	}
	if got := cyCalendarNormalizeWidth(420); got != 420 {
		t.Errorf("Width 420 => %v, want 420", got)
	}
}
