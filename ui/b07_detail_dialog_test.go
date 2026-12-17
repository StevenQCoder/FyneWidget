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

// ---------------- B07 测试辅助 ----------------

type b07TestTheme struct {
	fyne.Theme
	bp Breakpoint
}

func (t b07TestTheme) Breakpoint() Breakpoint { return t.bp }
func (t b07TestTheme) Compact() bool          { return t.bp == BPCompact }

func b07TestUseBreakpoint(t *testing.T, bp Breakpoint) {
	t.Helper()
	test.ApplyTheme(t, b07TestTheme{Theme: test.Theme(), bp: bp})
}

func b07TestBox(w, h float32) *canvas.Rectangle {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(w, h))
	return r
}

func b07TestScreens() []struct {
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

func b07TestApprox(t *testing.T, name string, got, want float32) {
	t.Helper()
	if diff := got - want; diff > 0.05 || diff < -0.05 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

// b07TestFooter 按来源构造符合规格的底栏动作组（来源动作在前、「关闭」ghost 在后）。
func b07TestFooter(src string, closeTapped func()) (*fyne.Container, map[string]*CyButton) {
	btns := map[string]*CyButton{}
	var children []fyne.CanvasObject
	switch src {
	case b07SrcQueue:
		pri := NewCyButton(CyButtonOptions{Text: b07DetailActionPriority, Kind: "top", Disabled: true, Size: "touch"})
		blk := NewCyButton(CyButtonOptions{Text: b07DetailActionBlock, Kind: "block", Size: "touch"})
		btns[b07DetailActionPriority] = pri
		btns[b07DetailActionBlock] = blk
		children = append(children, pri, blk)
	case b07SrcHistory:
		rep := NewCyButton(CyButtonOptions{Text: b07DetailActionReprint, Kind: "reprint", Size: "touch"})
		btns[b07DetailActionReprint] = rep
		children = append(children, rep)
	}
	closeBtn := NewCyButton(CyButtonOptions{
		Text: b07DetailActionClose, Kind: "ghost", Size: "touch", OnTapped: closeTapped,
	})
	btns[b07DetailActionClose] = closeBtn
	children = append(children, closeBtn)
	return container.NewHBox(children...), btns
}

func b07TestHostWindow(t *testing.T, h *CyOverlayHost, screen fyne.Size) fyne.Window {
	t.Helper()
	root := container.NewStack(h.viewObject())
	w := test.NewWindow(root)
	w.Resize(screen)
	t.Cleanup(func() { w.Close() })
	return w
}

func b07TestMountDialog(t *testing.T, d *B07DetailDialog, id string, screen fyne.Size, onDismiss func()) (*CyOverlayHost, fyne.Window) {
	t.Helper()
	h := NewCyOverlayHost(CyOverlayHostOptions{})
	h.Show(OverlayLayer{
		ID: id, Z: ZCheckDetail, Mask: true, MaskClosable: true,
		Content: d, OnDismiss: onDismiss,
	})
	w := b07TestHostWindow(t, h, screen)
	return h, w
}

func b07TestDescGrid(labels []string) *CyDescriptionGrid {
	items := make([]DescItem, len(labels))
	for i, label := range labels {
		items[i] = DescItem{Label: label, Value: "示例值"}
	}
	return NewCyDescriptionGrid(CyDescriptionGridOptions{Columns: 2, Items: items})
}

func b07TestSectionTitle(text string) *canvas.Text {
	txt := canvas.NewText(text, TokenColor(Text))
	txt.TextSize = 13
	txt.TextStyle = fyne.TextStyle{Bold: true}
	return txt
}

// b07TestFourSectionBody 按规格 §6.8 O7 的 4 分区字段清单装配 Body：
// 发货单信息 14 字段 / 收件信息 5 字段 / 打印执行信息 10 字段 / 产品明细 8 列表格。
func b07TestFourSectionBody(t *testing.T) (fyne.CanvasObject, *CyDataTable) {
	t.Helper()
	section1 := b07TestDescGrid([]string{
		"发货单号", "创盈编码", "客户订单号", "客户名称", "客服代表", "订单类型", "快递方式",
		"快递面单", "优先级", "执行状态", "发货日期", "接收时间", "回签标识", "备注",
	})
	section2 := b07TestDescGrid([]string{"收件人", "联系方式", "省份", "城市", "完整地址"})
	section3 := b07TestDescGrid([]string{
		"打印任务 ID", "当前状态", "打印份数", "纸张规格", "打印时间",
		"打印机", "拦截原因", "操作人", "报告要求", "其他要求",
	})
	columns := []TableColumn{
		{Key: "seq", Title: "序号", Width: 56, Align: "center", HeaderAlign: "center"},
		{Key: "code", Title: "产品编码", Weight: 1},
		{Key: "name", Title: "产品名称", Weight: 1.4},
		{Key: "cust", Title: "客户料号", Weight: 1},
		{Key: "loc", Title: "库位", Weight: 0.8},
		{Key: "qty", Title: "数量", Width: 72, Align: "right", HeaderAlign: "right"},
		{Key: "unit", Title: "单位", Width: 64, Align: "center", HeaderAlign: "center"},
		{Key: "remark", Title: "备注", Weight: 1.2},
	}
	row := func(id string, cells map[string]string) TableRow {
		objs := make(map[string]fyne.CanvasObject, len(cells))
		for k, v := range cells {
			objs[k] = canvas.NewText(v, TokenColor(Text))
		}
		return TableRow{ID: id, Cells: objs}
	}
	rows := []TableRow{
		row("p1", map[string]string{
			"seq": "1", "code": "P-1001", "name": "热敏标签纸", "cust": "C-01", "loc": "A-01",
			"qty": "2", "unit": "箱", "remark": "加急",
		}),
		row("p2", map[string]string{
			"seq": "2", "code": "P-1002", "name": "碳带", "cust": "C-02", "loc": "A-02",
			"qty": "1", "unit": "卷", "remark": "",
		}),
	}
	table := NewCyDataTable(CyDataTableOptions{
		Columns: columns, Rows: rows, Dense: true, ShowHeader: true,
	})
	body := container.NewVBox(
		b07TestSectionTitle("发货单信息"), section1,
		b07TestSectionTitle("收件信息"), section2,
		b07TestSectionTitle("打印执行信息"), section3,
		b07TestSectionTitle("产品明细"), table,
	)
	return body, table
}

// ---------------- TC-B07-01 ----------------

// TC-B07-01：Src="queue"、Title 为空构造并挂载（两档分辨率）：
// 默认标题「打印任务 · 完整详细信息」；宽 900、最大高比例 0.9、X 可见；主体可滚动。
func TestB07DetailDialog_TC_B07_01(t *testing.T) {
	for _, tc := range b07TestScreens() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			b07TestUseBreakpoint(t, tc.bp)

			subtitle := "SF-20261216-0042 · 广州华辰物流 · 创盈编码 CY-88213"
			body := container.NewVBox(b07TestBox(700, 500))
			footer, _ := b07TestFooter(b07SrcQueue, nil)
			d := NewB07DetailDialog(B07DetailOptions{
				Src:      "queue",
				Subtitle: subtitle,
				Body:     body,
				Footer:   footer,
			})
			if d.src != b07SrcQueue {
				t.Errorf("src = %q, want queue", d.src)
			}
			dlg := d.dialog
			if dlg == nil {
				t.Fatal("inner CyDialog is nil")
			}
			// 标题/副标题与 C31 映射（900 / 0.9 / BodyScroll / ShowClose / 渐变 / 右对齐底栏 / 主体内边距 0）。
			if dlg.title != "打印任务 · 完整详细信息" {
				t.Errorf("default title = %q, want 打印任务 · 完整详细信息", dlg.title)
			}
			if dlg.subtitle != subtitle {
				t.Errorf("subtitle = %q, want %q", dlg.subtitle, subtitle)
			}
			b07TestApprox(t, "dialog.width", dlg.width, 900)
			b07TestApprox(t, "dialog.maxHeightRatio", dlg.maxHeightRatio, 0.9)
			b07TestApprox(t, "dialog.height", dlg.height, 0)
			if !dlg.showHeader || !dlg.showClose || !dlg.closeEnabled || !dlg.bodyScroll || !dlg.headerGradient {
				t.Errorf("dialog flags = showHeader:%v showClose:%v closeEnabled:%v bodyScroll:%v headerGradient:%v, want all true",
					dlg.showHeader, dlg.showClose, dlg.closeEnabled, dlg.bodyScroll, dlg.headerGradient)
			}
			if dlg.footerAlign != "end" {
				t.Errorf("footerAlign = %q, want end", dlg.footerAlign)
			}
			if dlg.bodyPadding != [4]float32{} {
				t.Errorf("bodyPadding = %v, want [0 0 0 0]", dlg.bodyPadding)
			}
			if dlg.body != body || dlg.footer != footer {
				t.Error("Body/Footer not mapped to inner dialog")
			}

			// 挂载到弹层宿主与测试窗口。
			b07TestMountDialog(t, d, "detail:queue:7", tc.size, nil)

			b07TestApprox(t, "rendered dialog width", dlg.Size().Width, 900)
			if maxH := tc.size.Height * 0.9; dlg.Size().Height > maxH+0.05 {
				t.Errorf("dialog height = %v, want <= %v (0.9×screen)", dlg.Size().Height, maxH)
			}
			if dlg.rend == nil {
				t.Fatal("dialog renderer not created")
			}
			if dlg.rend.header == nil || dlg.rend.footer == nil {
				t.Fatal("header/footer should be rendered")
			}
			// X 可见：44×44、读屏标签（无可见文字的图标按钮）。
			btn := dlg.rend.closeButton()
			if btn == nil {
				t.Fatal("close X button not rendered")
			}
			if !btn.Visible() {
				t.Error("close X button should be visible")
			}
			if m := btn.MinSize(); m.Width != 44 || m.Height != 44 {
				t.Errorf("close X MinSize = %v, want 44x44", m)
			}
			if got := btn.AccessibilityLabel(); got != cyDialogCloseA11yLabel {
				t.Errorf("close X a11y label = %q, want %q", got, cyDialogCloseA11yLabel)
			}
			// 头部标题/副标题文本。
			hr := dlg.rend.header.rend
			if hr == nil {
				t.Fatal("header renderer not created")
			}
			if hr.title.Text != "打印任务 · 完整详细信息" {
				t.Errorf("header title text = %q", hr.title.Text)
			}
			if hr.subtitle == nil || hr.subtitle.Text != subtitle {
				t.Errorf("header subtitle = %v, want %q", hr.subtitle, subtitle)
			}
			// 主体可滚动（BodyScroll=true 包入垂直 Scroll）。
			if dlg.rend.scroll == nil {
				t.Fatal("BodyScroll=true should wrap body in scroll")
			}
			if dlg.rend.scroll.Content != body {
				t.Error("scroll content is not the injected Body")
			}
			if dlg.rend.scroll.Direction != container.ScrollVerticalOnly {
				t.Errorf("scroll direction = %v, want vertical only", dlg.rend.scroll.Direction)
			}
		})
	}
}

// ---------------- TC-B07-02 ----------------

// TC-B07-02：Src="history" / "shipments" 构造：默认标题分别为
// 「已完成 / 已拦截 · 完整详细信息」/「已接收发货任务 · 完整详细信息」；
// 空 Src 回退 shipments；未知 Src 回退、记 [B07] 日志且保留显式 Title。
func TestB07DetailDialog_TC_B07_02(t *testing.T) {
	test.NewTempApp(t)

	dHistory := NewB07DetailDialog(B07DetailOptions{Src: "history"})
	if dHistory.dialog.title != "已完成 / 已拦截 · 完整详细信息" {
		t.Errorf("history default title = %q, want 已完成 / 已拦截 · 完整详细信息", dHistory.dialog.title)
	}
	if dHistory.src != b07SrcHistory {
		t.Errorf("history src = %q, want history", dHistory.src)
	}

	dShip := NewB07DetailDialog(B07DetailOptions{Src: "shipments"})
	if dShip.dialog.title != "已接收发货任务 · 完整详细信息" {
		t.Errorf("shipments default title = %q, want 已接收发货任务 · 完整详细信息", dShip.dialog.title)
	}

	dDefault := NewB07DetailDialog(B07DetailOptions{})
	if dDefault.src != b07SrcShipments {
		t.Errorf("empty src = %q, want shipments", dDefault.src)
	}
	if dDefault.dialog.title != "已接收发货任务 · 完整详细信息" {
		t.Errorf("empty src default title = %q", dDefault.dialog.title)
	}

	// 未知 Src：越界回退 shipments 并记调试日志；显式 Title 优先。
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(prev)
	dBad := NewB07DetailDialog(B07DetailOptions{Src: "unknown-src", Title: "自定义标题"})
	if dBad.src != b07SrcShipments {
		t.Errorf("invalid src fallback = %q, want shipments", dBad.src)
	}
	if dBad.dialog.title != "自定义标题" {
		t.Errorf("explicit Title = %q, want 自定义标题", dBad.dialog.title)
	}
	logs := buf.String()
	if !strings.Contains(logs, "[B07]") || !strings.Contains(logs, "unknown-src") {
		t.Errorf("expected [B07] invalid Src log, got %q", logs)
	}
}

// ---------------- TC-B07-03 ----------------

// TC-B07-03：详情已打开，点击 X 或「关闭」：OnClose 调用一次；
// 控制器负责移除 detail:... 层；组件不自行关闭。遮罩点击走宿主 OnDismiss。
func TestB07DetailDialog_TC_B07_03(t *testing.T) {
	for _, tc := range b07TestScreens() {
		t.Run(tc.name+"/X", func(t *testing.T) {
			test.NewTempApp(t)
			b07TestUseBreakpoint(t, tc.bp)

			calls := 0
			body := container.NewVBox(b07TestBox(400, 200))
			footer, _ := b07TestFooter(b07SrcHistory, nil)
			id := "detail:history:11"
			d := NewB07DetailDialog(B07DetailOptions{
				Src: "history", Body: body, Footer: footer,
				OnClose: func() { calls++ },
			})
			h, _ := b07TestMountDialog(t, d, id, tc.size, nil)
			btn := d.dialog.rend.closeButton()
			if btn == nil {
				t.Fatal("X button not rendered")
			}
			test.Tap(btn)
			if calls != 1 {
				t.Errorf("OnClose calls = %d, want 1", calls)
			}
			if !h.IsOpen(id) {
				t.Error("dialog must not remove itself from host (controller owns host.Remove)")
			}
		})

		t.Run(tc.name+"/close_button", func(t *testing.T) {
			test.NewTempApp(t)
			b07TestUseBreakpoint(t, tc.bp)

			id := "detail:history:12"
			var host *CyOverlayHost
			calls := 0
			onClose := func() {
				calls++
				if host != nil {
					host.Remove(id)
				}
			}
			closeBtn := NewCyButton(CyButtonOptions{
				Text: b07DetailActionClose, Kind: "ghost", Size: "touch", OnTapped: onClose,
			})
			reprintBtn := NewCyButton(CyButtonOptions{Text: b07DetailActionReprint, Kind: "reprint", Size: "touch"})
			footer := container.NewHBox(reprintBtn, closeBtn)
			d := NewB07DetailDialog(B07DetailOptions{
				Src: "history", Body: container.NewVBox(b07TestBox(400, 200)),
				Footer: footer, OnClose: onClose,
			})
			host, _ = b07TestMountDialog(t, d, id, tc.size, nil)
			if !host.IsOpen(id) {
				t.Fatal("detail layer not opened")
			}
			test.Tap(closeBtn)
			if calls != 1 {
				t.Errorf("OnClose calls = %d, want 1", calls)
			}
			if host.IsOpen(id) {
				t.Error("controller OnClose should remove detail layer")
			}
		})

		t.Run(tc.name+"/mask", func(t *testing.T) {
			test.NewTempApp(t)
			b07TestUseBreakpoint(t, tc.bp)

			dismissed := 0
			d := NewB07DetailDialog(B07DetailOptions{
				Src: "shipments", Body: container.NewVBox(b07TestBox(400, 200)),
				Footer: func() fyne.CanvasObject { f, _ := b07TestFooter(b07SrcShipments, nil); return f }(),
			})
			id := "detail:shipments:13"
			h, w := b07TestMountDialog(t, d, id, tc.size, func() { dismissed++ })
			test.TapCanvas(w.Canvas(), fyne.NewPos(5, 5))
			if dismissed != 1 {
				t.Errorf("OnDismiss calls = %d, want 1 after tapping mask", dismissed)
			}
			if !h.IsOpen(id) {
				t.Error("host layer must remain until controller removes it")
			}
		})
	}
}

// ---------------- TC-B07-04 ----------------

// TC-B07-04：Footer 含「重新打印」点击：控制器闭包先 host.Remove("detail:history:<id>")
// 再打开 O3（重打确认）；不出现详情与 O3 同时叠加。
func TestB07DetailDialog_TC_B07_04(t *testing.T) {
	for _, tc := range b07TestScreens() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			b07TestUseBreakpoint(t, tc.bp)

			id := "detail:history:21"
			host := NewCyOverlayHost(CyOverlayHostOptions{})
			reprintCalls := 0
			reprintBtn := NewCyButton(CyButtonOptions{
				Text: b07DetailActionReprint, Kind: "reprint", Size: "touch",
				OnTapped: func() {
					reprintCalls++
					host.Remove(id)
					host.Show(OverlayLayer{
						ID: "reprint-modal", Z: ZModalConfirm, Mask: true, MaskClosable: true,
						Content: b07TestBox(200, 120),
					})
				},
			})
			closeBtn := NewCyButton(CyButtonOptions{Text: b07DetailActionClose, Kind: "ghost", Size: "touch"})
			footer := container.NewHBox(reprintBtn, closeBtn)
			d := NewB07DetailDialog(B07DetailOptions{
				Src: "history", Subtitle: "SF-1 · 客户 · 创盈编码 CY-1",
				Body: container.NewVBox(b07TestBox(400, 200)), Footer: footer,
			})
			host.Show(OverlayLayer{
				ID: id, Z: ZCheckDetail, Mask: true, MaskClosable: true, Content: d,
			})
			b07TestHostWindow(t, host, tc.size)

			if !host.IsOpen(id) {
				t.Fatal("detail layer not opened")
			}
			test.Tap(reprintBtn)
			if reprintCalls != 1 {
				t.Errorf("reprint callback calls = %d, want 1", reprintCalls)
			}
			if host.IsOpen(id) {
				t.Error("detail layer should be removed before opening O3")
			}
			if !host.IsOpen("reprint-modal") {
				t.Error("O3 layer should be opened after closing detail")
			}
			if host.Count() != 1 {
				t.Errorf("host layer count = %d, want 1 (detail and O3 must not overlap)", host.Count())
			}
		})
	}
}

// ---------------- TC-B07-05 ----------------

// TC-B07-05：主体 4 分区总高 1800、屏幕 1080（及 1366×768）布局：
// 弹层高 ≤0.9×屏高；主体滚动；标题、副标题与底栏固定可见。
func TestB07DetailDialog_TC_B07_05(t *testing.T) {
	for _, tc := range b07TestScreens() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			b07TestUseBreakpoint(t, tc.bp)

			body := container.NewVBox(b07TestBox(600, 1800))
			footer, _ := b07TestFooter(b07SrcHistory, nil)
			subtitle := "SF-20261216-0042 · 广州华辰物流 · 创盈编码 CY-88213"
			d := NewB07DetailDialog(B07DetailOptions{
				Src: "history", Subtitle: subtitle, Body: body, Footer: footer,
			})
			b07TestMountDialog(t, d, "detail:history:99", tc.size, nil)

			dlg := d.dialog
			maxH := tc.size.Height * 0.9
			if dlg.Size().Height > maxH+0.05 {
				t.Errorf("dialog height = %v, want <= %v (0.9×screen height)", dlg.Size().Height, maxH)
			}
			if d.Size().Height > maxH+0.05 {
				t.Errorf("detail wrapper height = %v, want <= %v", d.Size().Height, maxH)
			}
			r := dlg.rend
			if r == nil || r.header == nil || r.footer == nil || r.scroll == nil {
				t.Fatalf("dialog parts missing: %+v", r)
			}
			// 主体滚动：滚动视口小于 1800 内容高。
			if r.scroll.Size().Height >= 1800 {
				t.Errorf("scroll viewport height = %v, want < 1800 (body should scroll)", r.scroll.Size().Height)
			}
			if body.Size().Height < 1800-0.5 {
				t.Errorf("body content height = %v, want >= 1800", body.Size().Height)
			}
			// 标题/副标题与底栏固定可见。
			hr := r.header.rend
			if hr == nil || hr.title.Text != "已完成 / 已拦截 · 完整详细信息" {
				t.Errorf("header title = %v", hr)
			}
			if hr == nil || hr.subtitle == nil || hr.subtitle.Text != subtitle {
				t.Errorf("header subtitle missing/wrong: %+v", hr)
			}
			if !r.header.Visible() || !r.footer.Visible() {
				t.Error("header and footer must stay visible while body scrolls")
			}
			if r.header.Position().Y != 0 {
				t.Errorf("header y = %v, want 0", r.header.Position().Y)
			}
			if bottom := r.footer.Position().Y + r.footer.Size().Height; bottom > dlg.Size().Height+0.01 {
				t.Errorf("footer bottom = %v exceeds dialog height %v", bottom, dlg.Size().Height)
			}
			if r.scroll.Position().Y+r.scroll.Size().Height > r.footer.Position().Y+0.01 {
				t.Errorf("scroll overlaps footer: scroll bottom=%v footer y=%v",
					r.scroll.Position().Y+r.scroll.Size().Height, r.footer.Position().Y)
			}
		})
	}
}

// ---------------- TC-B07-06 ----------------

// TC-B07-06：窗口 1366×768 布局：宽 900 且 ≤94% 屏宽（宿主钳制）；
// 产品明细 8 列在 C16 内部规则下完整可读。
func TestB07DetailDialog_TC_B07_06(t *testing.T) {
	screen := fyne.NewSize(1366, 768)
	test.NewTempApp(t)
	b07TestUseBreakpoint(t, BPCompact)

	body, table := b07TestFourSectionBody(t)
	footer, _ := b07TestFooter(b07SrcHistory, nil)
	d := NewB07DetailDialog(B07DetailOptions{
		Src:      "history",
		Subtitle: "SF-20261216-0042 · 广州华辰物流 · 创盈编码 CY-88213",
		Body:     body,
		Footer:   footer,
	})
	b07TestMountDialog(t, d, "detail:history:42", screen, nil)

	dlg := d.dialog
	maxW := screen.Width * 0.94
	b07TestApprox(t, "dialog width", dlg.Size().Width, 900)
	if d.Size().Width > maxW+0.05 || dlg.Size().Width > maxW+0.05 {
		t.Errorf("width exceeds 94%% screen: wrapper=%v dialog=%v max=%v", d.Size().Width, dlg.Size().Width, maxW)
	}
	if dlg.Size().Height > screen.Height*0.9+0.05 {
		t.Errorf("dialog height = %v, want <= %v", dlg.Size().Height, screen.Height*0.9)
	}
	if dlg.rend == nil || dlg.rend.scroll == nil {
		t.Fatal("detail body scroll missing")
	}
	// 4 分区 Body 位于滚动区内。
	if dlg.rend.scroll.Content != body {
		t.Error("scroll content is not the 4-section body")
	}
	if table.rend == nil {
		test.WidgetRenderer(table)
	}
	if len(table.columns) != 8 {
		t.Fatalf("product table columns = %d, want 8", len(table.columns))
	}
	if !table.dense {
		t.Error("product table should be Dense=true")
	}
	if table.rend == nil || len(table.rend.headerTexts) != 8 {
		t.Fatalf("table header texts not rendered: %+v", table.rend)
	}
	if table.Size().Width <= 0 || table.Size().Width > dlg.Size().Width+0.5 {
		t.Errorf("table width = %v, dialog width = %v (table should fit body width)", table.Size().Width, dlg.Size().Width)
	}
	for i, ht := range table.rend.headerTexts {
		if !ht.Visible() {
			t.Errorf("product column header %d (%q) not visible", i, ht.Text)
		}
		if ht.Position().X < -0.01 || ht.Position().X+ht.Size().Width > table.Size().Width+0.5 {
			t.Errorf("product column header %d out of table bounds: x=%v w=%v tableW=%v",
				i, ht.Position().X, ht.Size().Width, table.Size().Width)
		}
	}
}

// 补充：Footer 动作组合校验仅记 [B07] 日志、不修改按钮；Footer 为 nil 也不 panic。
func TestB07DetailDialog_FooterValidationAndNilFooter(t *testing.T) {
	test.NewTempApp(t)

	// Footer nil：无底栏渲染，其余正常。
	dNil := NewB07DetailDialog(B07DetailOptions{
		Src: "shipments", Body: container.NewVBox(b07TestBox(300, 180)),
	})
	b07TestMountDialog(t, dNil, "detail:shipments:1", fyne.NewSize(1366, 768), nil)
	if dNil.dialog.rend == nil || dNil.dialog.rend.footer != nil {
		t.Errorf("Footer=nil should not render footer")
	}

	// 来源不匹配（queue 错配 history 动作）：记录 [B07] 日志且按钮原样保留。
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(prev)
	rep := NewCyButton(CyButtonOptions{Text: b07DetailActionReprint, Kind: "reprint", Size: "touch"})
	closeBtn := NewCyButton(CyButtonOptions{Text: b07DetailActionClose, Kind: "ghost", Size: "touch"})
	footer := container.NewHBox(rep, closeBtn)
	dBad := NewB07DetailDialog(B07DetailOptions{Src: "queue", Body: b07TestBox(100, 100), Footer: footer})
	if dBad.dialog.footer != footer {
		t.Error("Footer must be passed through unchanged")
	}
	if rep.text != b07DetailActionReprint || rep.kind != "reprint" {
		t.Error("validation must not modify footer buttons")
	}
	logs := buf.String()
	if !strings.Contains(logs, "[B07]") {
		t.Errorf("expected [B07] footer validation log, got %q", logs)
	}
	if !strings.Contains(logs, "queue") {
		t.Errorf("expected src in footer validation log, got %q", logs)
	}
}
