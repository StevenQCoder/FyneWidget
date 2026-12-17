package ui

import (
	"bytes"
	"image/color"
	"log"
	"math"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// ---------------- B05 测试辅助 ----------------

type b05TestTheme struct {
	fyne.Theme
	bp Breakpoint
}

func (t b05TestTheme) Breakpoint() Breakpoint { return t.bp }
func (t b05TestTheme) Compact() bool          { return t.bp == BPCompact }

func b05TestApplyBreakpoint(t *testing.T, bp Breakpoint) {
	t.Helper()
	test.ApplyTheme(t, b05TestTheme{Theme: test.Theme(), bp: bp})
}

func b05TestApprox(t *testing.T, name string, got, want float32) {
	t.Helper()
	if diff := got - want; diff > 0.6 || diff < -0.6 {
		t.Errorf("%s = %v, want %v (±0.6)", name, got, want)
	}
}

func b05TestBox(w, h float32) *canvas.Rectangle {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(w, h))
	return r
}

func b05TestCard(icon, title, subtitle string, bodyW, bodyH float32) *CyCard {
	return NewCyCard(CyCardOptions{
		Icon:       icon,
		Title:      title,
		Subtitle:   subtitle,
		Body:       b05TestBox(bodyW, bodyH),
		Scrollable: false,
	})
}

func b05TestFiveCards() (def, runtime, paper, user, form *CyCard) {
	def = b05TestCard("printer", "默认打印机设备", "当前已设置并启用的输出设备", 240, 150)
	runtime = b05TestCard("link", "运行与接收配置", "任务接收协议 · 接收模式 · 状态推送接口", 240, 200)
	paper = b05TestCard("printer", "打印机与纸张配置", "类型联动纸张设置 · 触摸选择即时生效", 240, 480)
	user = b05TestCard("user", "当前登录用户", "企业微信扫码认证 · 本次会话", 240, 100)
	form = b05TestCard("link", "打印任务数据获取接口", "打印任务页加载前校验任务地址，未设置或无效时显示提示", 240, 360)
	return
}

func b05TestLayout(view *B05SettingsView, w, h float32) {
	_ = test.WidgetRenderer(view)
	view.Resize(fyne.NewSize(w, h))
}

// b05TestHasScroll 递归检查对象子树中是否存在 container.Scroll。
func b05TestHasScroll(obj fyne.CanvasObject, depth int) bool {
	if obj == nil || depth > 24 {
		return false
	}
	if _, ok := obj.(*container.Scroll); ok {
		return true
	}
	var children []fyne.CanvasObject
	switch o := obj.(type) {
	case fyne.Widget:
		if r := test.WidgetRenderer(o); r != nil {
			children = r.Objects()
		}
	case fyne.WidgetRenderer:
		children = o.Objects()
	}
	for _, c := range children {
		if c == nil || c == obj {
			continue
		}
		if b05TestHasScroll(c, depth+1) {
			return true
		}
	}
	return false
}

func b05TestPaperFooter(dirty, saveVisible, restoreVisible bool) (footer *fyne.Container, dirtyLabel *canvas.Text, saveBtn, restoreBtn *CyButton) {
	dirtyLabel = canvas.NewText("有未保存的更改", TokenColor(Text2))
	dirtyLabel.TextSize = 12
	saveBtn = NewCyButton(CyButtonOptions{
		Text: "保存设置", Icon: "save", Kind: "primary", Size: "touch",
	})
	restoreBtn = NewCyButton(CyButtonOptions{
		Text: "恢复默认", Kind: "ghost", Size: "touch",
	})
	if !dirty {
		dirtyLabel.Hide()
	}
	if !saveVisible {
		saveBtn.Hide()
	}
	if !restoreVisible {
		restoreBtn.Hide()
	}
	footer = container.NewBorder(nil, nil, dirtyLabel, restoreBtn, container.NewCenter(saveBtn))
	return
}

func b05TestPaperCardWithFooter(footer fyne.CanvasObject) *CyCard {
	return NewCyCard(CyCardOptions{
		Icon:       "printer",
		Title:      "打印机与纸张配置",
		Subtitle:   "类型联动纸张设置 · 触摸选择即时生效",
		Body:       b05TestBox(240, 420),
		Scrollable: false,
		Footer:     footer,
	})
}

func b05TestCaptureLog() (*bytes.Buffer, func()) {
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	return &buf, func() { log.SetOutput(prev) }
}

type b05TestStructure struct {
	columns []float32
	rows    []CyGridRow
	gap     float32
	entries []struct {
		row, col, rowSpan, colSpan int
		content                    fyne.CanvasObject
	}
	objects []fyne.CanvasObject
}

func b05TestSnapGrid(g *CyRatioGridLayout) b05TestStructure {
	s := b05TestStructure{
		columns: append([]float32(nil), g.columns...),
		rows:    append([]CyGridRow(nil), g.rows...),
		gap:     g.gap,
		objects: append([]fyne.CanvasObject(nil), g.objects...),
	}
	for _, e := range g.entries {
		s.entries = append(s.entries, struct {
			row, col, rowSpan, colSpan int
			content                    fyne.CanvasObject
		}{e.row, e.col, e.rowSpan, e.colSpan, e.content})
	}
	return s
}

func b05TestSameStructure(a, b b05TestStructure) bool {
	if len(a.columns) != len(b.columns) || len(a.rows) != len(b.rows) ||
		len(a.entries) != len(b.entries) || len(a.objects) != len(b.objects) {
		return false
	}
	if math.Abs(float64(a.gap-b.gap)) > 0.01 {
		return false
	}
	for i := range a.columns {
		if math.Abs(float64(a.columns[i]-b.columns[i])) > 0.001 {
			return false
		}
	}
	for i := range a.rows {
		if a.rows[i] != b.rows[i] {
			return false
		}
	}
	for i := range a.entries {
		if a.entries[i] != b.entries[i] {
			return false
		}
		if a.objects[i] != b.objects[i] {
			return false
		}
	}
	return true
}

// ---------------- TC-B05-01 ----------------

// TC-B05-01：5 张卡片、1920×1080 布局：三列宽比 .8:1.05:1.05、Gap 12；
// 左列两卡均分高度；中列单卡满高；右列用户卡按内容高、表单卡占余量；无整页/视图滚动。
func TestB05SettingsView_TC_B05_01_LayoutWide1920(t *testing.T) {
	test.NewTempApp(t)
	b05TestApplyBreakpoint(t, BPWide)

	def, runtime, paper, user, form := b05TestFiveCards()
	view := NewB05SettingsView(B05SettingsOptions{
		DefaultPrinterCard: def,
		RuntimeCard:        runtime,
		PaperCard:          paper,
		UserCard:           user,
		FormCard:           form,
	})
	const w, h = float32(1920), float32(1080)
	b05TestLayout(view, w, h)

	if view.root == nil || view.leftCol == nil || view.rightCol == nil {
		t.Fatal("view internal grids must be initialized")
	}
	if view.defaultPrinterCard != def || view.runtimeCard != runtime || view.paperCard != paper ||
		view.userCard != user || view.formCard != form {
		t.Fatal("view must retain the 5 injected card pointers")
	}

	goal := float32(12)
	if view.root.gap != goal || view.leftCol.gap != goal || view.rightCol.gap != goal {
		t.Errorf("gaps root/left/right = %v/%v/%v, want %v", view.root.gap, view.leftCol.gap, view.rightCol.gap, goal)
	}
	wantCols := []float32{b05ColWeightLeftWide, b05ColWeightCenterWide, b05ColWeightRightWide}
	if len(view.root.columns) != 3 {
		t.Fatalf("root columns = %d, want 3", len(view.root.columns))
	}
	for i, want := range wantCols {
		if math.Abs(float64(view.root.columns[i]-want)) > 0.001 {
			t.Errorf("root.columns[%d] = %v, want %v", i, view.root.columns[i], want)
		}
	}
	if len(view.root.rows) != 1 || view.root.rows[0].Kind != "weight" || view.root.rows[0].Value != 1 {
		t.Errorf("root rows = %+v, want single weight 1 row", view.root.rows)
	}
	if len(view.root.entries) != 3 ||
		view.root.entries[0].content != view.leftCol ||
		view.root.entries[1].content != paper ||
		view.root.entries[2].content != view.rightCol {
		t.Errorf("root cells order = %+v, want [leftCol, paper, rightCol]", view.root.entries)
	}
	if len(view.leftCol.entries) != 2 || view.leftCol.entries[0].content != def || view.leftCol.entries[1].content != runtime {
		t.Errorf("left column cells = %+v, want [defaultPrinter, runtime]", view.leftCol.entries)
	}
	if len(view.leftCol.rows) != 2 || view.leftCol.rows[0].Kind != "weight" || view.leftCol.rows[0].Value != 1 ||
		view.leftCol.rows[1].Kind != "weight" || view.leftCol.rows[1].Value != 1 {
		t.Errorf("left column rows = %+v, want two weight rows of 1", view.leftCol.rows)
	}
	if len(view.rightCol.entries) != 2 || view.rightCol.entries[0].content != user || view.rightCol.entries[1].content != form {
		t.Errorf("right column cells = %+v, want [user, form]", view.rightCol.entries)
	}
	if len(view.rightCol.rows) != 2 || view.rightCol.rows[0].Kind != "fixed" || view.rightCol.rows[0].Value != 0 ||
		view.rightCol.rows[1].Kind != "weight" || view.rightCol.rows[1].Value != 1 {
		t.Errorf("right column rows = %+v, want [fixed 0 auto, weight 1]", view.rightCol.rows)
	}
	if len(view.root.objects) != 3 || view.root.objects[0] != view.leftCol ||
		view.root.objects[1] != paper || view.root.objects[2] != view.rightCol {
		t.Error("root reading order must be left column -> paper card -> right column")
	}

	availW := w - 2*goal
	totalWeight := float32(0.8 + 1.05 + 1.05)
	wantLeftW := availW * 0.8 / totalWeight
	wantMidW := availW * 1.05 / totalWeight
	wantRightW := availW * 1.05 / totalWeight

	b05TestApprox(t, "left col width", view.leftCol.Size().Width, wantLeftW)
	b05TestApprox(t, "paper card width", paper.Size().Width, wantMidW)
	b05TestApprox(t, "right col width", view.rightCol.Size().Width, wantRightW)
	b05TestApprox(t, "left col x", view.leftCol.Position().X, 0)
	b05TestApprox(t, "paper x", paper.Position().X, wantLeftW+goal)
	b05TestApprox(t, "right col x", view.rightCol.Position().X, wantLeftW+goal+wantMidW+goal)
	b05TestApprox(t, "left col height", view.leftCol.Size().Height, h)
	b05TestApprox(t, "paper height", paper.Size().Height, h)
	b05TestApprox(t, "right col height", view.rightCol.Size().Height, h)

	// 左列两卡均分高度（flex:1 各一行）。
	wantLeftCardH := (h - goal) / 2
	b05TestApprox(t, "default printer y", def.Position().Y, 0)
	b05TestApprox(t, "default printer width", def.Size().Width, wantLeftW)
	b05TestApprox(t, "default printer height", def.Size().Height, wantLeftCardH)
	b05TestApprox(t, "runtime y", runtime.Position().Y, wantLeftCardH+goal)
	b05TestApprox(t, "runtime width", runtime.Size().Width, wantLeftW)
	b05TestApprox(t, "runtime height", runtime.Size().Height, wantLeftCardH)

	// 右列：用户卡按内容高、表单卡占余量。
	userMinH := user.MinSize().Height
	b05TestApprox(t, "user y", user.Position().Y, 0)
	b05TestApprox(t, "user width", user.Size().Width, wantRightW)
	b05TestApprox(t, "user height", user.Size().Height, userMinH)
	b05TestApprox(t, "form y", form.Position().Y, userMinH+goal)
	b05TestApprox(t, "form width", form.Size().Width, wantRightW)
	b05TestApprox(t, "form height", form.Size().Height, h-userMinH-goal)
	if form.Size().Height <= 0 {
		t.Fatalf("form card height = %v, want > 0", form.Size().Height)
	}

	// 页面不整页滚动：B05 视图内不创建 Scroll（卡片内滚动由各卡 Scrollable 状态决定，本用例全部关闭）。
	if b05TestHasScroll(view, 0) {
		t.Error("B05 must not introduce page/internal scroll containers")
	}
	for name, c := range map[string]*CyCard{"default": def, "runtime": runtime, "paper": paper, "user": user, "form": form} {
		if !c.Visible() || c.Size().Width <= 0 || c.Size().Height <= 0 {
			t.Errorf("%s card not laid out/visible: visible=%v size=%v", name, c.Visible(), c.Size())
		}
	}
}

// ---------------- TC-B05-02 ----------------

// TC-B05-02：1366×768（Compact）：列宽比 .75:1.12:1.05、Gap 9；卡片内容不被裁剪；
// 中列纸张卡 Footer 三元素仍在卡内可见。
func TestB05SettingsView_TC_B05_02_LayoutCompact1366(t *testing.T) {
	test.NewTempApp(t)
	b05TestApplyBreakpoint(t, BPCompact)

	def, runtime, _, user, form := b05TestFiveCards()
	footer, dirty, saveBtn, restoreBtn := b05TestPaperFooter(true, true, true)
	paper := b05TestPaperCardWithFooter(footer)

	view := NewB05SettingsView(B05SettingsOptions{
		DefaultPrinterCard: def,
		RuntimeCard:        runtime,
		PaperCard:          paper,
		UserCard:           user,
		FormCard:           form,
		Compact:            true,
	})
	const w, h = float32(1366), float32(768)
	b05TestLayout(view, w, h)

	if view.root.gap != b05GapCompact || view.leftCol.gap != b05GapCompact || view.rightCol.gap != b05GapCompact {
		t.Errorf("compact gaps = %v/%v/%v, want %v", view.root.gap, view.leftCol.gap, view.rightCol.gap, b05GapCompact)
	}
	wantCols := []float32{b05ColWeightLeftCompact, b05ColWeightCenterCompact, b05ColWeightRightCompact}
	for i, want := range wantCols {
		if math.Abs(float64(view.root.columns[i]-want)) > 0.001 {
			t.Errorf("compact root.columns[%d] = %v, want %v", i, view.root.columns[i], want)
		}
	}
	goal := float32(9)
	availW := w - 2*goal
	totalWeight := float32(0.75 + 1.12 + 1.05)
	wantLeftW := availW * 0.75 / totalWeight
	wantMidW := availW * 1.12 / totalWeight
	wantRightW := availW * 1.05 / totalWeight
	b05TestApprox(t, "compact left col width", view.leftCol.Size().Width, wantLeftW)
	b05TestApprox(t, "compact paper width", paper.Size().Width, wantMidW)
	b05TestApprox(t, "compact right col width", view.rightCol.Size().Width, wantRightW)

	// 卡片分配给各列时宽高不小于其内容最小尺寸（不裁剪）。
	cards := []struct {
		name string
		card *CyCard
	}{
		{"default", def}, {"runtime", runtime}, {"paper", paper}, {"user", user}, {"form", form},
	}
	for _, c := range cards {
		m := c.card.MinSize()
		if c.card.Size().Width+0.6 < m.Width {
			t.Errorf("%s width %v < MinSize width %v (clipped)", c.name, c.card.Size().Width, m.Width)
		}
		if c.card.Size().Height+0.6 < m.Height {
			t.Errorf("%s height %v < MinSize height %v (clipped)", c.name, c.card.Size().Height, m.Height)
		}
		if c.card.Size().Height <= 0 || c.card.Size().Width <= 0 {
			t.Errorf("%s has non-positive size %v", c.name, c.card.Size())
		}
	}

	// 中列纸张卡 Footer 三元素可见并保持在卡内。
	_ = test.WidgetRenderer(paper)
	paperRend := paper.rend
	if paperRend == nil {
		t.Fatal("paper card renderer not created")
	}
	if paperRend.footer == nil {
		t.Fatal("paper card footer not rendered")
	}
	cardFooter := paperRend.footer
	if !cardFooter.Visible() || cardFooter.Size().Height <= 0 {
		t.Errorf("paper footer not visible/laid out: visible=%v size=%v", cardFooter.Visible(), cardFooter.Size())
	}
	if bottom := cardFooter.Position().Y + cardFooter.Size().Height; bottom > paper.Size().Height+0.6 {
		t.Errorf("paper footer bottom %v exceeds card height %v", bottom, paper.Size().Height)
	}
	// Footer 容器内三元素。
	if footer == nil || len(footer.Objects) < 3 {
		t.Fatalf("paper footer fixture = %+v, want 3 elements", footer)
	}
	if !dirty.Visible() || !saveBtn.Visible() || !restoreBtn.Visible() {
		t.Errorf("paper footer visibility dirty=%v save=%v restore=%v, want all true",
			dirty.Visible(), saveBtn.Visible(), restoreBtn.Visible())
	}
	if dirty.Size().Width <= 0 || saveBtn.Size().Height <= 0 || restoreBtn.Size().Height <= 0 {
		t.Errorf("paper footer elements not laid out: dirty=%v save=%v restore=%v",
			dirty.Size(), saveBtn.Size(), restoreBtn.Size())
	}
	// 三元素宽度/位置位于纸张卡内。
	footerX, footerY := cardFooter.Position().X, cardFooter.Position().Y
	for name, obj := range map[string]fyne.CanvasObject{"dirty": dirty, "save": saveBtn, "restore": restoreBtn} {
		// Save button 位于 Center 容器中，位置相对其父容器；仅校验其自身尺寸有效。
		if obj.Size().Height <= 0 {
			t.Errorf("footer element %s has zero height", name)
		}
	}
	if footerX < 0 || footerY < 0 {
		t.Errorf("paper footer position = (%v,%v), want non-negative", footerX, footerY)
	}
}

// ---------------- TC-B05-03 ----------------

// TC-B05-03：任一卡片为 nil 构造：不 panic，对应列留空，其余卡片照常排布并记录 [B05] 调试日志。
func TestB05SettingsView_TC_B05_03_NilCards(t *testing.T) {
	test.NewTempApp(t)
	b05TestApplyBreakpoint(t, BPWide)

	type nilCase struct {
		name      string
		fieldLog  string
		apply     func(o *B05SettingsOptions)
		card      func(o B05SettingsOptions) *CyCard
		wantRoot  int
		wantLeft  int
		wantRight int
	}
	cases := []nilCase{
		{"DefaultPrinterCard", "DefaultPrinterCard", func(o *B05SettingsOptions) { o.DefaultPrinterCard = nil }, func(o B05SettingsOptions) *CyCard { return o.RuntimeCard }, 3, 1, 2},
		{"RuntimeCard", "RuntimeCard", func(o *B05SettingsOptions) { o.RuntimeCard = nil }, func(o B05SettingsOptions) *CyCard { return o.DefaultPrinterCard }, 3, 1, 2},
		{"PaperCard", "PaperCard", func(o *B05SettingsOptions) { o.PaperCard = nil }, func(o B05SettingsOptions) *CyCard { return o.FormCard }, 2, 2, 2},
		{"UserCard", "UserCard", func(o *B05SettingsOptions) { o.UserCard = nil }, func(o B05SettingsOptions) *CyCard { return o.FormCard }, 3, 2, 1},
		{"FormCard", "FormCard", func(o *B05SettingsOptions) { o.FormCard = nil }, func(o B05SettingsOptions) *CyCard { return o.UserCard }, 3, 2, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			def, runtime, paper, user, form := b05TestFiveCards()
			o := B05SettingsOptions{
				DefaultPrinterCard: def,
				RuntimeCard:        runtime,
				PaperCard:          paper,
				UserCard:           user,
				FormCard:           form,
			}
			tc.apply(&o)
			other := tc.card(o)

			buf, restore := b05TestCaptureLog()
			var view *B05SettingsView
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Fatalf("NewB05SettingsView panicked for nil %s: %v", tc.name, r)
					}
				}()
				view = NewB05SettingsView(o)
			}()
			logs := buf.String()
			restore()

			if !strings.Contains(logs, "[B05]") || !strings.Contains(logs, tc.fieldLog) {
				t.Errorf("expected [B05] log for nil %s, got %q", tc.name, logs)
			}
			if len(view.root.entries) != tc.wantRoot {
				t.Errorf("root cells = %d, want %d", len(view.root.entries), tc.wantRoot)
			}
			if len(view.leftCol.entries) != tc.wantLeft {
				t.Errorf("left column cells = %d, want %d", len(view.leftCol.entries), tc.wantLeft)
			}
			if len(view.rightCol.entries) != tc.wantRight {
				t.Errorf("right column cells = %d, want %d", len(view.rightCol.entries), tc.wantRight)
			}
			b05TestLayout(view, 1892, 900)
			if other == nil {
				t.Fatal("fixture card must be non-nil")
			}
			if other.Size().Width <= 0 || other.Size().Height <= 0 {
				t.Errorf("remaining card not laid out: size=%v", other.Size())
			}
			// 其余 4 张非 nil 卡片全部照常排布。
			for name, c := range map[string]*CyCard{"def": o.DefaultPrinterCard, "runtime": o.RuntimeCard, "paper": o.PaperCard, "user": o.UserCard, "form": o.FormCard} {
				if c == nil {
					continue
				}
				if c.Size().Width <= 0 || c.Size().Height <= 0 {
					t.Errorf("card %s not laid out when %s nil: size=%v", name, tc.name, c.Size())
				}
			}
		})
	}

	t.Run("all_nil", func(t *testing.T) {
		buf, restore := b05TestCaptureLog()
		view := NewB05SettingsView(B05SettingsOptions{})
		logs := buf.String()
		restore()
		if len(view.root.entries) != 0 {
			t.Errorf("all-nil root cells = %d, want 0", len(view.root.entries))
		}
		if !strings.Contains(logs, "[B05]") {
			t.Errorf("expected [B05] logs, got %q", logs)
		}
		b05TestLayout(view, 1892, 900)
	})
}

// ---------------- TC-B05-04 ----------------

// TC-B05-04：纸张卡非脏态 Footer 仅「恢复默认」；「保存设置」与「有未保存的更改」不显示；
// 脏态时三者出现（由子组件状态决定，B05 不参与）。
func TestB05SettingsView_TC_B05_04_PaperFooterDirtyState(t *testing.T) {
	test.NewTempApp(t)
	b05TestApplyBreakpoint(t, BPWide)

	// 非脏态。
	footer, dirty, saveBtn, restoreBtn := b05TestPaperFooter(false, false, true)
	paper := b05TestPaperCardWithFooter(footer)
	def, runtime, user, form := b05TestCard("printer", "默认打印机设备", "说明", 240, 150),
		b05TestCard("link", "运行与接收配置", "说明", 240, 150),
		b05TestCard("user", "当前登录用户", "说明", 240, 100),
		b05TestCard("link", "打印任务数据获取接口", "说明", 240, 300)
	view := NewB05SettingsView(B05SettingsOptions{
		DefaultPrinterCard: def, RuntimeCard: runtime, PaperCard: paper, UserCard: user, FormCard: form,
	})
	b05TestLayout(view, 1892, 900)

	if dirty.Visible() {
		t.Error("non-dirty: 有未保存的更改 must be hidden")
	}
	if saveBtn.Visible() {
		t.Error("non-dirty: 保存设置 must be hidden")
	}
	if !restoreBtn.Visible() {
		t.Error("non-dirty: 恢复默认 must remain visible")
	}
	_ = test.WidgetRenderer(paper)
	if paper.rend.footer == nil || !paper.rend.footer.Visible() {
		t.Error("non-dirty: paper card footer container must still be rendered for 恢复默认")
	}

	// 脏态：控制器更新子组件可见性并刷新视图，B05 不隐藏任何 Footer 元素。
	dirty.Show()
	saveBtn.Show()
	paper.Refresh()
	view.Refresh()
	if !dirty.Visible() || !saveBtn.Visible() || !restoreBtn.Visible() {
		t.Errorf("dirty: footer visibility dirty=%v save=%v restore=%v, want all true",
			dirty.Visible(), saveBtn.Visible(), restoreBtn.Visible())
	}
	if paper.rend.footer == nil || paper.rend.footer.Size().Height <= 0 {
		t.Error("dirty: paper card footer must be laid out")
	}
	if bottom := paper.rend.footer.Position().Y + paper.rend.footer.Size().Height; bottom > paper.Size().Height+0.6 {
		t.Errorf("dirty: footer bottom %v exceeds card height %v", bottom, paper.Size().Height)
	}
}

// ---------------- TC-B05-05 ----------------

// TC-B05-05：用户卡 C20 退出按钮点击进入 O6 确认流程（子组件回调直连控制器，B05 不转发）。
func TestB05SettingsView_TC_B05_05_UserCardLogoutButton(t *testing.T) {
	test.NewTempApp(t)
	b05TestApplyBreakpoint(t, BPWide)

	logoutCalls := 0
	logoutBtn := NewCyIconButton(CyIconButtonOptions{
		Icon:      "logout",
		Kind:      "logout",
		Size:      44,
		A11yLabel: "退出登录",
		OnTapped:  func() { logoutCalls++ },
	})
	user := NewCyCard(CyCardOptions{
		Icon:        "user",
		Title:       "当前登录用户",
		Subtitle:    "企业微信扫码认证 · 本次会话",
		HeaderTools: logoutBtn,
		Body:        b05TestBox(240, 100),
		Scrollable:  false,
	})
	def := b05TestCard("printer", "默认打印机设备", "说明", 240, 150)
	runtime := b05TestCard("link", "运行与接收配置", "说明", 240, 150)
	paper := b05TestCard("printer", "打印机与纸张配置", "说明", 240, 400)
	form := b05TestCard("link", "打印任务数据获取接口", "说明", 240, 300)
	view := NewB05SettingsView(B05SettingsOptions{
		DefaultPrinterCard: def, RuntimeCard: runtime, PaperCard: paper, UserCard: user, FormCard: form,
	})
	b05TestLayout(view, 1892, 900)

	_ = test.WidgetRenderer(user)
	if user.rend.headerTools != logoutBtn {
		t.Errorf("user card header tools not retained: got %v, want logout button", user.rend.headerTools)
	}
	if !logoutBtn.Visible() || logoutBtn.Size().Width < 44 || logoutBtn.Size().Height < 44 {
		t.Errorf("logout button not laid out as 44x44: visible=%v size=%v", logoutBtn.Visible(), logoutBtn.Size())
	}
	if logoutBtn.a11yLabel != "退出登录" {
		t.Errorf("logout button a11y label = %q, want 退出登录", logoutBtn.a11yLabel)
	}
	test.Tap(logoutBtn)
	if logoutCalls != 1 {
		t.Errorf("logout callback calls = %d, want 1 (direct controller callback)", logoutCalls)
	}
	// 卡片本身仍保持原尺寸/位置，B05 不拦截事件。
	if user.Size().Width <= 0 || user.Size().Height <= 0 {
		t.Error("user card must remain laid out after logout tap")
	}
}

// ---------------- TC-B05-06 ----------------

// TC-B05-06：控制器更新子组件（表单卡 C15/字段、纸张卡 C09）或重建 5 卡重设视图：
// 页面结构不变；卡片位置与网格参数保持，子组件状态随刷新更新。
func TestB05SettingsView_TC_B05_06_StateRefreshKeepsStructure(t *testing.T) {
	test.NewTempApp(t)
	b05TestApplyBreakpoint(t, BPWide)

	// 表单卡：C15 告警 + 字段错误行载体。
	alert := NewCyAlert(CyAlertOptions{Type: "info", Title: "任务地址未配置", Description: "请先填写任务地址"})
	input := NewCyInput(CyInputOptions{
		Key: "taskUrl", Label: "任务地址", Value: "http://192.168.1.100:8080/api/print/tasks",
		MinHeight: 46,
	})
	formBody := container.NewVBox(alert, input, b05TestBox(240, 120))
	form := NewCyCard(CyCardOptions{
		Icon: "link", Title: "打印任务数据获取接口",
		Subtitle: "打印任务页加载前校验任务地址，未设置或无效时显示提示",
		Body:     formBody, Scrollable: false,
	})
	paperTag := NewCyStatusTag("")
	paperTag.SetLabel("三联二等分")
	paper := NewCyCard(CyCardOptions{
		Icon: "printer", Title: "打印机与纸张配置", Subtitle: "说明",
		HeaderTools: paperTag, Body: b05TestBox(240, 420), Scrollable: false,
	})
	def := b05TestCard("printer", "默认打印机设备", "说明", 240, 150)
	runtime := b05TestCard("link", "运行与接收配置", "说明", 240, 200)
	user := b05TestCard("user", "当前登录用户", "说明", 240, 100)

	view := NewB05SettingsView(B05SettingsOptions{
		DefaultPrinterCard: def, RuntimeCard: runtime, PaperCard: paper, UserCard: user, FormCard: form,
	})
	const w, h = float32(1892), float32(1000)
	b05TestLayout(view, w, h)

	rootSnap := b05TestSnapGrid(view.root)
	leftSnap := b05TestSnapGrid(view.leftCol)
	rightSnap := b05TestSnapGrid(view.rightCol)
	type geom struct {
		pos  fyne.Position
		size fyne.Size
	}
	cardGeom := func() map[string]geom {
		return map[string]geom{
			"def":     {def.Position(), def.Size()},
			"runtime": {runtime.Position(), runtime.Size()},
			"paper":   {paper.Position(), paper.Size()},
			"user":    {user.Position(), user.Size()},
			"form":    {form.Position(), form.Size()},
		}
	}
	before := cardGeom()

	// 控制器更新子组件：地址非法 → 字段错误行 + 卡片 C15 error；纸张规格标签更新。
	input.SetError("地址无效或无法连接")
	alert.SetAlert(AlertData{Type: "error", Title: "地址无效", Description: "请检查任务地址与网络连接"})
	paperTag.SetLabel("二等一分")
	view.Refresh()
	view.root.Refresh()

	if input.errorMsg != "地址无效或无法连接" {
		t.Errorf("input errorMsg = %q, want 地址无效或无法连接", input.errorMsg)
	}
	ir := test.WidgetRenderer(input).(*cyInputRenderer)
	ir.Layout(input.Size())
	if !ir.errorText.Visible() || ir.errorText.Text != "地址无效或无法连接" {
		t.Errorf("input error line visible=%v text=%q, want visible 地址无效或无法连接",
			ir.errorText.Visible(), ir.errorText.Text)
	}
	if alert.typeName != "error" {
		t.Errorf("alert type after SetAlert = %q, want error", alert.typeName)
	}
	alert.Refresh()
	_ = test.WidgetRenderer(alert)
	if alert.rend == nil || alert.rend.title == nil || alert.rend.title.Text != "地址无效" {
		t.Errorf("alert rendered title not refreshed: %+v", alert.rend)
	}
	if got := paperTag.effectiveLabel(); got != "二等一分" {
		t.Errorf("paper header tag label = %q, want 二等一分", got)
	}
	if !b05TestSameStructure(rootSnap, b05TestSnapGrid(view.root)) ||
		!b05TestSameStructure(leftSnap, b05TestSnapGrid(view.leftCol)) ||
		!b05TestSameStructure(rightSnap, b05TestSnapGrid(view.rightCol)) {
		t.Error("grid structure must remain unchanged after child component update")
	}
	after := cardGeom()
	for name, g := range before {
		if after[name] != g {
			t.Errorf("card %s geometry changed after child update: before=%+v after=%+v", name, g, after[name])
		}
	}

	// 控制器重建 5 卡并重设视图内容：页面结构（列宽比/行规则/间距/卡位）不变。
	newDef := b05TestCard("printer", "默认打印机设备", "说明", 240, 150)
	newRuntime := b05TestCard("link", "运行与接收配置", "说明", 240, 200)
	newPaper := b05TestCard("printer", "打印机与纸张配置", "说明", 240, 420)
	newUser := b05TestCard("user", "当前登录用户", "说明", 240, 100)
	newForm := b05TestCard("link", "打印任务数据获取接口", "说明", 240, 360)
	rebuilt := NewB05SettingsView(B05SettingsOptions{
		DefaultPrinterCard: newDef, RuntimeCard: newRuntime, PaperCard: newPaper, UserCard: newUser, FormCard: newForm,
	})
	b05TestLayout(rebuilt, w, h)
	// 基于相同度量比较根结构（格子内容指针不同，其余字段一致）。
	newSnap := b05TestSnapGrid(rebuilt.root)
	if len(newSnap.columns) != len(rootSnap.columns) || newSnap.gap != rootSnap.gap ||
		len(newSnap.rows) != len(rootSnap.rows) || len(newSnap.entries) != len(rootSnap.entries) ||
		len(newSnap.objects) != len(rootSnap.objects) {
		t.Errorf("rebuilt view root structure differs: new=%+v old=%+v", newSnap, rootSnap)
	} else {
		for i := range rootSnap.columns {
			if newSnap.columns[i] != rootSnap.columns[i] {
				t.Errorf("rebuilt column[%d] = %v, want %v", i, newSnap.columns[i], rootSnap.columns[i])
			}
		}
		for i := range rootSnap.entries {
			if newSnap.entries[i].row != rootSnap.entries[i].row || newSnap.entries[i].col != rootSnap.entries[i].col ||
				newSnap.entries[i].rowSpan != rootSnap.entries[i].rowSpan || newSnap.entries[i].colSpan != rootSnap.entries[i].colSpan {
				t.Errorf("rebuilt cell %d geometry differs: %+v vs %+v", i, newSnap.entries[i], rootSnap.entries[i])
			}
		}
	}
	// 重建后卡片几何与之前一致。
	if newPaper.Position() != paper.Position() || newPaper.Size() != paper.Size() {
		t.Errorf("rebuilt paper geometry = %v/%v, want %v/%v", newPaper.Position(), newPaper.Size(), paper.Position(), paper.Size())
	}
	if newDef.Size() != def.Size() || newRuntime.Size() != runtime.Size() ||
		newUser.Size() != user.Size() || newForm.Size() != form.Size() {
		t.Error("rebuilt cards geometry must match previous layout for identical card content sizes")
	}
}

// 边界：Compact=false 但宽度 ≤1400 时布局仍切换到 Compact 列宽比与 Gap 9；
// 越界输入不 panic。
func TestB05SettingsView_BreakpointByWidth(t *testing.T) {
	test.NewTempApp(t)
	b05TestApplyBreakpoint(t, BPWide)
	def, runtime, paper, user, form := b05TestFiveCards()
	view := NewB05SettingsView(B05SettingsOptions{
		DefaultPrinterCard: def, RuntimeCard: runtime, PaperCard: paper, UserCard: user, FormCard: form,
	})
	b05TestLayout(view, 1366, 768)
	if view.root.gap != b05GapCompact {
		t.Errorf("gap at width 1366 = %v, want %v (compact by width)", view.root.gap, b05GapCompact)
	}
	if math.Abs(float64(view.root.columns[0]-b05ColWeightLeftCompact)) > 0.001 {
		t.Errorf("columns at width 1366 = %v, want compact weights", view.root.columns)
	}
	// 宽度 >1400 时恢复 Wide 列宽比与 Gap 12。
	b05TestLayout(view, 1600, 900)
	if view.root.gap != b05GapWide || math.Abs(float64(view.root.columns[0]-b05ColWeightLeftWide)) > 0.001 {
		t.Errorf("wide layout restore failed: gap=%v columns=%v", view.root.gap, view.root.columns)
	}
	// Mock 保证 widget import 使用。
	var _ fyne.Widget = widget.NewLabel("")
}
