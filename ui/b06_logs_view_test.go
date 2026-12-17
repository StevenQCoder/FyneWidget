package ui

import (
	"bytes"
	"image/color"
	"log"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
)

// ---------------- B06 测试辅助 ----------------

type b06TestTheme struct {
	fyne.Theme
	bp Breakpoint
}

func (t b06TestTheme) Breakpoint() Breakpoint { return t.bp }
func (t b06TestTheme) Compact() bool          { return t.bp == BPCompact }

func b06TestUseBreakpoint(t *testing.T, bp Breakpoint) {
	t.Helper()
	test.ApplyTheme(t, b06TestTheme{Theme: test.Theme(), bp: bp})
}

func b06TestBox(w, h float32) *canvas.Rectangle {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(w, h))
	return r
}

func b06TestScreens() []struct {
	name string
	bp   Breakpoint
	size fyne.Size
} {
	return []struct {
		name string
		bp   Breakpoint
		size fyne.Size
	}{
		{"wide_1920x1080", BPWide, fyne.NewSize(1920, 1080)},
		{"compact_1366x768", BPCompact, fyne.NewSize(1366, 768)},
	}
}

func b06TestTabs(value string) *CySegmentedTabs {
	return NewCySegmentedTabs(CySegmentedTabsOptions{
		MinHeight: 40,
		Items: []TabItem{
			{Value: "receive", Label: "接收日志"},
			{Value: "print", Label: "打印日志"},
			{Value: "operation", Label: "操作日志"},
		},
		Value: value,
	})
}

func b06TestCard(tabs *CySegmentedTabs, body fyne.CanvasObject) *CyCard {
	return NewCyCard(CyCardOptions{
		Icon:        "log",
		Title:       "系统日志",
		Subtitle:    "接收 / 打印 / 操作全量记录 · 支持时间、模糊与扫码查询",
		HeaderTools: tabs,
		Body:        body,
		Scrollable:  true,
	})
}

func b06TestLayoutView(t *testing.T, v *B06LogsView, size fyne.Size) *b06LogsViewRenderer {
	t.Helper()
	r, ok := test.WidgetRenderer(v).(*b06LogsViewRenderer)
	if !ok {
		t.Fatalf("renderer type = %T, want *b06LogsViewRenderer", test.WidgetRenderer(v))
	}
	v.Resize(size)
	r.Layout(size)
	return r
}

func b06TestCardBody(card *CyCard) fyne.CanvasObject {
	if card == nil || card.rend == nil {
		return nil
	}
	if card.scrollable {
		if card.rend.scroll != nil {
			return card.rend.scroll.Content
		}
		return nil
	}
	return card.rend.body
}

func b06TestContainsObject(objs []fyne.CanvasObject, target fyne.CanvasObject) bool {
	for _, o := range objs {
		if o == target {
			return true
		}
	}
	return false
}

func b06TestEmptyTexts(e *CyEmpty) (title, desc string) {
	if e == nil {
		return "", ""
	}
	if e.rend == nil {
		test.WidgetRenderer(e)
	}
	if e.rend == nil {
		return "", ""
	}
	return e.rend.title.Text, strings.Join(e.rend.lines, "")
}

func b06TestAssertTabsInHeader(t *testing.T, card *CyCard, tabs *CySegmentedTabs) {
	t.Helper()
	if card.rend == nil {
		t.Fatal("card renderer not created")
	}
	if tabs.rend == nil {
		t.Fatal("tabs renderer not created")
	}
	if len(tabs.tabs) != 3 {
		t.Fatalf("tabs count = %d, want 3", len(tabs.tabs))
	}
	firstY := tabs.tabs[0].Position().Y
	lastRight := float32(0)
	for i, tab := range tabs.tabs {
		if tab.Position().Y != firstY {
			t.Errorf("tab %d Y = %v, want %v (tabs must stay in one row)", i, tab.Position().Y, firstY)
		}
		if tab.Position().X < 0 {
			t.Errorf("tab %d X = %v, want >= 0", i, tab.Position().X)
		}
		right := tab.Position().X + tab.Size().Width
		if right > tabs.Size().Width+0.01 {
			t.Errorf("tab %d right = %v, exceeds tabs width %v", i, right, tabs.Size().Width)
		}
		if right > lastRight {
			lastRight = right
		}
	}
	if tabs.Size().Width <= 0 || tabs.Size().Height <= 0 {
		t.Errorf("tabs size = %v, want positive", tabs.Size())
	}
	// Tab 位于卡头右侧，且不越出卡头区域。
	if tabs.Position().X <= card.Size().Width/2 {
		t.Errorf("tabs X = %v, want in right half of card width %v", tabs.Position().X, card.Size().Width)
	}
	if tabs.Position().X+tabs.Size().Width > card.Size().Width+0.01 {
		t.Errorf("tabs right = %v exceeds card width %v", tabs.Position().X+tabs.Size().Width, card.Size().Width)
	}
	if tabs.Position().Y < 0 || tabs.Position().Y+tabs.Size().Height > card.rend.headerBlockHeight+0.01 {
		t.Errorf("tabs Y range [%v,%v] exceeds header block height %v",
			tabs.Position().Y, tabs.Position().Y+tabs.Size().Height, card.rend.headerBlockHeight)
	}
}

func b06TestTabSnapshot(tabs *CySegmentedTabs) []fyne.Position {
	pos := make([]fyne.Position, len(tabs.tabs))
	for i, tab := range tabs.tabs {
		pos[i] = tab.Position()
	}
	return pos
}

// b06TestOperationBody 模拟控制器按 operation Tab 装配的操作日志工具栏 + 结果区：
// 标题 + 8 个类型按钮按 4+4 两行（两组 C21，每组 4 项）+ 结果占位。
func b06TestOperationBody(t *testing.T) (*fyne.Container, [2]*fyne.Container, [8]*CyChipGroup) {
	t.Helper()
	labels := []string{"全部", "自动", "优先", "拦截", "重打", "打印机设置", "登录退出", "其他"}
	var chips [8]*CyChipGroup
	selected := []string{"all", "auto", "priority", "block", "reprint", "printer", "auth", "other"}
	for i, label := range labels {
		chips[i] = NewCyChipGroup(CyChipGroupOptions{
			Options: []ChipOption{{Value: selected[i], Label: label}},
			Value:   "all",
			Variant: "outline",
			Wrap:    true,
		})
	}
	row1 := container.NewHBox(chips[0], chips[1], chips[2], chips[3])
	row2 := container.NewHBox(chips[4], chips[5], chips[6], chips[7])
	rows := [2]*fyne.Container{row1, row2}
	title := canvas.NewText("操作日志 · 时间范围与类型筛选", TokenColor(Text))
	body := container.NewVBox(title, row1, row2, b06TestBox(600, 220))
	return body, rows, chips
}

// ---------------- TC-B06-01 ----------------

// TC-B06-01：给定 LogsCard（C05 + C22 HeaderTools），布局于两档分辨率：
// 单卡占满主区（列 1、行 1）；卡头右侧 3 个 Tab 同排显示；无整页滚动。
func TestB06LogsView_TC_B06_01(t *testing.T) {
	for _, tc := range b06TestScreens() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			b06TestUseBreakpoint(t, tc.bp)

			tabs := b06TestTabs("receive")
			body := container.NewVBox(canvas.NewText("查询区", TokenColor(Text)), b06TestBox(600, 280))
			card := b06TestCard(tabs, body)
			view := NewB06LogsView(B06LogsOptions{LogsCard: card})

			r := b06TestLayoutView(t, view, tc.size)

			// 单列单行网格，唯一子项 LogsCard。
			if len(view.grid.columns) != 1 || view.grid.columns[0] != 1 {
				t.Errorf("grid columns = %v, want [1]", view.grid.columns)
			}
			if len(view.grid.rows) != 1 || view.grid.rows[0].Kind != "weight" || view.grid.rows[0].Value != 1 {
				t.Errorf("grid rows = %+v, want [weight 1]", view.grid.rows)
			}
			if view.grid.gap != b06LogsGridGap {
				t.Errorf("grid gap = %v, want %v", view.grid.gap, b06LogsGridGap)
			}
			if len(view.grid.objects) != 1 || view.grid.objects[0] != card {
				t.Errorf("grid objects = %v, want only LogsCard", view.grid.objects)
			}
			if len(r.Objects()) != 1 || r.Objects()[0] != view.grid {
				t.Errorf("view objects = %v, want only grid", r.Objects())
			}

			// 单卡填满主区。
			if card.Position().X != 0 || card.Position().Y != 0 {
				t.Errorf("card position = %v, want (0,0)", card.Position())
			}
			if card.Size().Width != tc.size.Width || card.Size().Height != tc.size.Height {
				t.Errorf("card size = %v, want %v", card.Size(), tc.size)
			}
			if view.Size().Width != tc.size.Width || view.Size().Height != tc.size.Height {
				t.Errorf("view size = %v, want %v", view.Size(), tc.size)
			}

			// 卡头右侧 3 Tab 同排。
			b06TestAssertTabsInHeader(t, card, tabs)

			// 无整页滚动：视图/网格层不出现 Scroll，滚动仅发生在卡内（C05 Scrollable）。
			if b06TestContainsObject(r.Objects(), nil) {
				t.Error("unexpected nil object in view objects")
			}
			if card.rend.scroll == nil {
				t.Error("logs card internal scroll should exist (Scrollable=true)")
			}
			if card.rend.bodyTop < 0 || card.rend.bodyTop+card.rend.bodyHeight > card.Size().Height+0.5 {
				t.Errorf("card body range [%v,%v] exceeds card height %v",
					card.rend.bodyTop, card.rend.bodyTop+card.rend.bodyHeight, card.Size().Height)
			}
		})
	}
}

// ---------------- TC-B06-02 ----------------

// TC-B06-02：1366×768 下切换至 operation Tab：卡头 Tab 仍不换行；
// 操作日志工具栏 8 个类型按钮排为两行 4+4 且不被截断；查询区不出现。
func TestB06LogsView_TC_B06_02(t *testing.T) {
	for _, tc := range b06TestScreens() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			b06TestUseBreakpoint(t, tc.bp)

			tabs := b06TestTabs("receive")
			queryBody := container.NewVBox(canvas.NewText("查询区", TokenColor(Text)), b06TestBox(600, 120))
			card := b06TestCard(tabs, queryBody)
			view := NewB06LogsView(B06LogsOptions{LogsCard: card})
			r := b06TestLayoutView(t, view, tc.size)
			tabPosBefore := b06TestTabSnapshot(tabs)

			// 控制器 setLogTab("operation")：更新 Tab 激活态并替换卡片 Body。
			tabs.SetValue("operation")
			opBody, rows, chips := b06TestOperationBody(t)
			card.SetBody(opBody)
			view.Refresh()
			r.Layout(tc.size)

			if got := tabs.selectedValue(); got != "operation" {
				t.Errorf("tabs selected = %q, want operation", got)
			}
			if tabs.selected != 2 || !tabs.tabs[2].selected {
				t.Errorf("operation tab not active: selected=%d flags=%v/%v/%v",
					tabs.selected, tabs.tabs[0].selected, tabs.tabs[1].selected, tabs.tabs[2].selected)
			}
			// 最首个 Tab 位置不变，三 Tab 仍同排。
			tabPosAfter := b06TestTabSnapshot(tabs)
			for i := range tabPosBefore {
				if tabPosBefore[i] != tabPosAfter[i] {
					t.Errorf("tab %d moved after switch: %v -> %v", i, tabPosBefore[i], tabPosAfter[i])
				}
			}
			b06TestAssertTabsInHeader(t, card, tabs)

			// 卡片主体替换为操作日志工具栏 + 结果区，查询区不再渲染。
			if got := b06TestCardBody(card); got != opBody {
				t.Errorf("card body = %p, want operation body %p", got, opBody)
			}
			if b06TestCardBody(card) == queryBody {
				t.Error("query area still rendered after switching to operation")
			}
			if b06TestContainsObject(card.rend.objects, queryBody) {
				t.Error("old query body still present in card renderer objects")
			}
			if !b06TestContainsObject(view.grid.objects, card) || len(view.grid.entries) != 1 {
				t.Errorf("view should hold only current card: objects=%v entries=%d", view.grid.objects, len(view.grid.entries))
			}

			// 8 个类型按钮：4+4 两行、不被截断。
			for ri, row := range rows {
				if len(row.Objects) != 4 {
					t.Errorf("type row %d has %d buttons, want 4", ri, len(row.Objects))
				}
				if row.Size().Width <= 0 || row.Size().Width > opBody.Size().Width+0.01 {
					t.Errorf("type row %d width = %v, opBody width = %v (truncated)", ri, row.Size().Width, opBody.Size().Width)
				}
			}
			if rows[1].Position().Y < rows[0].Position().Y+rows[0].Size().Height-0.01 {
				t.Errorf("type rows overlap: row0 bottom=%v row1 y=%v",
					rows[0].Position().Y+rows[0].Size().Height, rows[1].Position().Y)
			}
			for i, chip := range chips {
				if chip.MinSize().Width <= 0 {
					t.Errorf("chip %d has zero width", i)
				}
			}
		})
	}
}

// ---------------- TC-B06-03 ----------------

// TC-B06-03：LogsCard 为 nil 构造：视图为空容器不 panic，并记录 [B06] 调试日志。
func TestB06LogsView_TC_B06_03(t *testing.T) {
	test.NewTempApp(t)
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(prev)

	view := NewB06LogsView(B06LogsOptions{})
	if view == nil {
		t.Fatal("NewB06LogsView returned nil")
	}
	if view.grid != nil {
		t.Error("nil card should not create grid")
	}
	r, ok := test.WidgetRenderer(view).(*b06LogsViewRenderer)
	if !ok {
		t.Fatalf("renderer type = %T", test.WidgetRenderer(view))
	}
	if len(r.Objects()) != 0 {
		t.Errorf("empty view objects = %v, want none", r.Objects())
	}
	view.Resize(fyne.NewSize(1366, 768))
	r.Layout(fyne.NewSize(1366, 768))
	view.Refresh()
	if ms := view.MinSize(); ms.Width != 0 || ms.Height != 0 {
		t.Errorf("empty view MinSize = %v, want 0x0", ms)
	}
	logs := buf.String()
	if !strings.Contains(logs, "[B06]") || !strings.Contains(logs, "LogsCard") {
		t.Errorf("expected [B06] nil LogsCard log, got %q", logs)
	}
}

// ---------------- TC-B06-04 ----------------

// TC-B06-04：receive Tab 下控制器调用 setLogTab("operation") 并替换卡片 Body：
// tabs.SetValue("operation") 更新激活态；卡片主体变为操作日志工具栏 + 结果表。
func TestB06LogsView_TC_B06_04(t *testing.T) {
	for _, tc := range b06TestScreens() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			b06TestUseBreakpoint(t, tc.bp)

			tabs := b06TestTabs("receive")
			queryBody := container.NewVBox(canvas.NewText("查询区", TokenColor(Text)), b06TestBox(500, 100))
			card := b06TestCard(tabs, queryBody)
			view := NewB06LogsView(B06LogsOptions{LogsCard: card})
			r := b06TestLayoutView(t, view, tc.size)

			if tabs.selectedValue() != "receive" {
				t.Fatalf("initial tab = %q, want receive", tabs.selectedValue())
			}

			tabs.SetValue("operation")
			opBody, _, _ := b06TestOperationBody(t)
			card.SetBody(opBody)
			view.Refresh()
			r.Layout(tc.size)

			if tabs.selectedValue() != "operation" || tabs.tabs[2].selected != true {
				t.Errorf("tabs.SetValue did not activate operation: value=%q selected=%v", tabs.selectedValue(), tabs.tabs[2].selected)
			}
			if tabs.tabs[0].selected || tabs.tabs[1].selected {
				t.Errorf("inactive tabs still marked selected: %v/%v", tabs.tabs[0].selected, tabs.tabs[1].selected)
			}
			// 选中 Tab 为胶囊选中态（primary 底 + 反色文字）。
			if sr := tabs.tabs[2].rend; sr == nil {
				t.Error("selected tab renderer not created")
			} else if sr.bg.FillColor != TokenColor(Primary) || sr.text.Color != TokenColor(Surface) {
				t.Errorf("selected tab colors = bg %v text %v, want primary/surface", sr.bg.FillColor, sr.text.Color)
			}
			if got := b06TestCardBody(card); got != opBody {
				t.Errorf("card body = %p, want operation body %p", got, opBody)
			}
			if b06TestCardBody(card) == queryBody {
				t.Error("receive query body still displayed")
			}
			if len(view.grid.entries) != 1 || view.grid.entries[0].content != card {
				t.Errorf("view holds extra/old cards: entries=%d", len(view.grid.entries))
			}
		})
	}
}

// ---------------- TC-B06-05 ----------------

// TC-B06-05：结果为空时：receive/print 显示 C14「未找到匹配记录」；
// operation 显示 C14「暂无操作记录 / 执行相关操作后会自动记录在此处。」。
func TestB06LogsView_TC_B06_05(t *testing.T) {
	for _, tc := range b06TestScreens() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			b06TestUseBreakpoint(t, tc.bp)

			tabs := b06TestTabs("receive")
			receiveEmpty := NewCyEmpty(CyEmptyOptions{Icon: "search", Title: "未找到匹配记录"})
			card := b06TestCard(tabs, receiveEmpty)
			view := NewB06LogsView(B06LogsOptions{LogsCard: card})
			r := b06TestLayoutView(t, view, tc.size)

			assertEmpty := func(wantTitle, wantDesc string) {
				t.Helper()
				e, ok := b06TestCardBody(card).(*CyEmpty)
				if !ok {
					t.Fatalf("current body type = %T, want *CyEmpty", b06TestCardBody(card))
				}
				title, desc := b06TestEmptyTexts(e)
				if title != wantTitle {
					t.Errorf("empty title = %q, want %q", title, wantTitle)
				}
				if desc != wantDesc {
					t.Errorf("empty description = %q, want %q", desc, wantDesc)
				}
			}

			assertEmpty("未找到匹配记录", "")

			// print Tab 同样为空态。
			tabs.SetValue("print")
			printEmpty := NewCyEmpty(CyEmptyOptions{Icon: "search", Title: "未找到匹配记录"})
			card.SetBody(printEmpty)
			view.Refresh()
			r.Layout(tc.size)
			assertEmpty("未找到匹配记录", "")

			// operation Tab 空态文案。
			tabs.SetValue("operation")
			opEmpty := NewCyEmpty(CyEmptyOptions{
				Icon:        "log",
				Title:       "暂无操作记录",
				Description: "执行相关操作后会自动记录在此处。",
			})
			card.SetBody(opEmpty)
			view.Refresh()
			r.Layout(tc.size)
			assertEmpty("暂无操作记录", "执行相关操作后会自动记录在此处。")
		})
	}
}

// ---------------- TC-B06-06 ----------------

// TC-B06-06：切换 Tab 后重建卡片并 shell.SetContent，或替换卡片 Body：
// 旧卡片/旧主体不再显示；视图中只存在当前 Tab 的卡片实例。
func TestB06LogsView_TC_B06_06(t *testing.T) {
	for _, tc := range b06TestScreens() {
		t.Run(tc.name+"/replace_body", func(t *testing.T) {
			test.NewTempApp(t)
			b06TestUseBreakpoint(t, tc.bp)

			tabs := b06TestTabs("receive")
			oldBody := container.NewVBox(canvas.NewText("旧查询区", TokenColor(Text)), b06TestBox(400, 100))
			card := b06TestCard(tabs, oldBody)
			view := NewB06LogsView(B06LogsOptions{LogsCard: card})
			r := b06TestLayoutView(t, view, tc.size)
			if b06TestCardBody(card) != oldBody {
				t.Fatalf("initial card body not mounted")
			}

			newBody, _, _ := b06TestOperationBody(t)
			card.SetBody(newBody)
			view.Refresh()
			r.Layout(tc.size)

			if got := b06TestCardBody(card); got != newBody {
				t.Errorf("card body after replace = %p, want new body %p", got, newBody)
			}
			if b06TestCardBody(card) == oldBody {
				t.Error("old body still displayed after replacement")
			}
			if card.rend.scroll != nil && card.rend.scroll.Content == oldBody {
				t.Error("internal scroll still holds old body")
			}
			if len(view.grid.entries) != 1 || view.grid.entries[0].content != card {
				t.Errorf("view entries = %d, want only current card", len(view.grid.entries))
			}
		})

		t.Run(tc.name+"/rebuild_card", func(t *testing.T) {
			test.NewTempApp(t)
			b06TestUseBreakpoint(t, tc.bp)

			tabs1 := b06TestTabs("receive")
			body1 := container.NewVBox(canvas.NewText("旧卡片主体", TokenColor(Text)), b06TestBox(400, 100))
			card1 := b06TestCard(tabs1, body1)
			view1 := NewB06LogsView(B06LogsOptions{LogsCard: card1})

			root := container.NewStack(view1)
			w := test.NewWindow(root)
			defer w.Close()
			w.Resize(tc.size)

			tabs2 := b06TestTabs("operation")
			body2, _, _ := b06TestOperationBody(t)
			card2 := b06TestCard(tabs2, body2)
			view2 := NewB06LogsView(B06LogsOptions{LogsCard: card2})
			w.SetContent(view2)
			w.Resize(tc.size)

			if w.Content() != view2 {
				t.Errorf("canvas content not replaced by new view")
			}
			if len(view2.grid.entries) != 1 || view2.grid.entries[0].content != card2 {
				t.Errorf("new view entries = %d, want only new card", len(view2.grid.entries))
			}
			if b06TestContainsObject(view2.grid.objects, card1) {
				t.Error("old card still present in new view")
			}
			if len(view2.grid.objects) != 1 || view2.grid.objects[0] != card2 {
				t.Errorf("new view objects = %v, want only new card", view2.grid.objects)
			}
			if len(view1.grid.objects) != 1 || view1.grid.objects[0] != card1 {
				t.Errorf("old view objects changed unexpectedly: %v", view1.grid.objects)
			}
		})
	}
}
