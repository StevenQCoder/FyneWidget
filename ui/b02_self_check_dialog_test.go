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

// ---------------- B02 测试辅助 ----------------

type b02TestTheme struct {
	fyne.Theme
	bp Breakpoint
}

func (t b02TestTheme) Breakpoint() Breakpoint { return t.bp }
func (t b02TestTheme) Compact() bool          { return t.bp == BPCompact }

func b02TestApplyBreakpoint(t *testing.T, bp Breakpoint) {
	t.Helper()
	test.ApplyTheme(t, b02TestTheme{Theme: test.Theme(), bp: bp})
}

type b02TestScreen struct {
	name string
	bp   Breakpoint
	size fyne.Size
}

func b02TestScreens() []b02TestScreen {
	return []b02TestScreen{
		{"wide_1920x1080", BPWide, fyne.NewSize(1920, 1080)},
		{"compact_1366x768", BPCompact, fyne.NewSize(1366, 768)},
	}
}

func b02TestApprox(t *testing.T, name string, got, want float32) {
	t.Helper()
	if diff := got - want; diff > 0.6 || diff < -0.6 {
		t.Errorf("%s = %v, want %v (±0.6)", name, got, want)
	}
}

func b02TestBox(w, h float32) *canvas.Rectangle {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(w, h))
	return r
}

func b02TestItems(passed4 bool) []CheckItem {
	passed := []bool{true, true, true, passed4, true}
	notes := []string{
		"默认打印机 EPSON LQ-630KII · 驱动正常 · 在线",
		"当前纸张规格 三联二等分（针式打印机）",
		"SSE（默认）· 服务端事件推送；RabbitMQ / MQTT 为二期迭代且不可选",
		"任务地址有效 · 自动同步开启 · 接收模式「全量接收」· 状态推送接口有效",
		"CUPS / IPP · CUPS 服务正常",
	}
	items := make([]CheckItem, len(notes))
	for i := range notes {
		items[i] = CheckItem{Name: b02SelfCheckFixedNames[i], Passed: passed[i], Note: notes[i]}
	}
	return items
}

var b02SelfCheckFixedNames = []string{
	"打印机设置",
	"打印纸张设置",
	"任务接收协议",
	"任务接收有效性",
	"打印机打印协议",
}

func b02TestCfgBlock() *cfgBlock {
	return newCfgBlock(cfgBlockOptions{
		Protocol:      "sse",
		ReceiveMode:   "all",
		PushURL:       cfgBlockDefaultPushURL,
		PushValid:     true,
		PrintProtocol: "CUPS / IPP · ipp://localhost:631/printers/EPSON_LQ-630KII",
	})
}

func b02TestMount(t *testing.T, view *B02SelfCheckDialog, screen fyne.Size, maskClosable bool, onDismiss func()) (*CyOverlayHost, fyne.Window) {
	t.Helper()
	h := NewCyOverlayHost(CyOverlayHostOptions{})
	h.Show(OverlayLayer{
		ID:           "self-check",
		Z:            ZCheckDetail,
		Mask:         true,
		MaskClosable: maskClosable,
		Content:      view,
		OnDismiss:    onDismiss,
	})
	root := container.NewStack(h.viewObject())
	w := test.NewWindow(root)
	w.Resize(screen)
	t.Cleanup(func() { w.Close() })
	return h, w
}

func b02TestDialogRenderer(t *testing.T, d *CyDialog) *cyDialogRenderer {
	t.Helper()
	if d == nil {
		t.Fatal("dialog is nil")
	}
	r, ok := test.WidgetRenderer(d).(*cyDialogRenderer)
	if !ok || r == nil {
		t.Fatal("dialog renderer is not *cyDialogRenderer")
	}
	return r
}

func b02TestAlertTexts(a *CyAlert) []string {
	if a == nil {
		return nil
	}
	r, ok := test.WidgetRenderer(a).(*cyAlertRenderer)
	if !ok || r == nil {
		return nil
	}
	var out []string
	if r.title != nil && r.title.Text != "" {
		out = append(out, r.title.Text)
	}
	if r.summary != nil && r.summary.Text != "" {
		out = append(out, r.summary.Text)
	}
	for _, t := range r.desc {
		if t != nil && t.Text != "" {
			out = append(out, t.Text)
		}
	}
	return out
}

func b02TestContains(texts []string, want string) bool {
	for _, s := range texts {
		if s == want {
			return true
		}
	}
	return false
}

func b02TestHeaderText(t *testing.T, d *CyDialog) (title, subtitle string) {
	t.Helper()
	dr := b02TestDialogRenderer(t, d)
	if dr.header == nil || dr.header.rend == nil {
		t.Fatal("dialog header renderer not created")
	}
	title = dr.header.rend.title.Text
	if dr.header.rend.subtitle != nil {
		subtitle = dr.header.rend.subtitle.Text
	}
	return title, subtitle
}

// ---------------- TC-B02-01 ----------------

// TC-B02-01：Force=true 挂载（MaskClosable=false）：无 X；底部仅重新自检 + 完成自检，进入控制台；
// 标题/副标题/宽度/最大高比例正确；点遮罩不关闭。
func TestB02SelfCheckDialog_TC_B02_01_ForceState(t *testing.T) {
	for _, tc := range b02TestScreens() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			b02TestApplyBreakpoint(t, tc.bp)

			recheckCalls, completeCalls, closeCalls := 0, 0, 0
			view := NewB02SelfCheckDialog(B02SelfCheckOptions{
				Force:          true,
				Items:          b02TestItems(true),
				Summary:        "全部自检项已通过，可进入控制台",
				SummaryTone:    "success",
				ReceiverConfig: b02TestCfgBlock(),
				OnRecheck:      func() { recheckCalls++ },
				OnComplete:     func() { completeCalls++ },
				OnClose:        func() { closeCalls++ },
			})

			dlg := view.dialog
			if dlg == nil {
				t.Fatal("inner CyDialog is nil")
			}
			if dlg.title != b02TitleForce {
				t.Errorf("dialog title = %q, want %q", dlg.title, b02TitleForce)
			}
			if dlg.subtitle != b02SubtitleForce {
				t.Errorf("dialog subtitle = %q, want %q", dlg.subtitle, b02SubtitleForce)
			}
			wantWidth := float32(b02WidthWide)
			if tc.bp == BPCompact {
				wantWidth = b02WidthCompact
			}
			b02TestApprox(t, "dialog.width", dlg.width, wantWidth)
			b02TestApprox(t, "dialog.maxHeightRatio", dlg.maxHeightRatio, 0.94)
			if dlg.height != 0 {
				t.Errorf("dialog.height = %v, want 0 (auto)", dlg.height)
			}
			if !dlg.showHeader || !dlg.headerGradient || !dlg.bodyScroll {
				t.Errorf("flags showHeader=%v headerGradient=%v bodyScroll=%v, want all true",
					dlg.showHeader, dlg.headerGradient, dlg.bodyScroll)
			}
			if dlg.showClose || dlg.closeEnabled {
				t.Errorf("force state flags showClose=%v closeEnabled=%v, want both false", dlg.showClose, dlg.closeEnabled)
			}
			if dlg.footerAlign != "between" {
				t.Errorf("footerAlign = %q, want between", dlg.footerAlign)
			}
			if dlg.bodyPadding != [4]float32{12, 16, 14, 16} {
				t.Errorf("bodyPadding = %v, want [12 16 14 16]", dlg.bodyPadding)
			}

			// 底栏仅「重新自检」ghost + 主按钮「完成自检，进入控制台」lg。
			if view.recheck.text != b02RecheckText || view.recheck.kind != "ghost" {
				t.Errorf("recheck button = %q/%q, want %q/ghost", view.recheck.text, view.recheck.kind, b02RecheckText)
			}
			if view.primary.text != b02PrimaryForceTxt || view.primary.kind != "primary" {
				t.Errorf("primary button = %q/%q, want %q/primary", view.primary.text, view.primary.kind, b02PrimaryForceTxt)
			}
			if view.primary.MinSize().Height != 54 {
				t.Errorf("force primary height = %v, want 54 (lg)", view.primary.MinSize().Height)
			}
			if view.footer == nil {
				t.Fatal("footer is nil")
			}

			dismiss := 0
			host, win := b02TestMount(t, view, tc.size, false, func() { dismiss++ })

			dr := b02TestDialogRenderer(t, dlg)
			if dr.header == nil {
				t.Fatal("force state must render header")
			}
			if btn := dr.closeButton(); btn != nil {
				t.Error("force state must not render close X button")
			}
			title, subtitle := b02TestHeaderText(t, dlg)
			if title != b02TitleForce || subtitle != b02SubtitleForce {
				t.Errorf("header texts = %q / %q, want %q / %q", title, subtitle, b02TitleForce, b02SubtitleForce)
			}
			if dr.footer == nil {
				t.Fatal("force state must render footer")
			}
			b02TestApprox(t, "rendered dialog width", dlg.Size().Width, wantWidth)
			if maxH := tc.size.Height * 0.94; dlg.Size().Height > maxH+0.6 {
				t.Errorf("dialog height = %v, want <= %v (94%% screen)", dlg.Size().Height, maxH)
			}
			// 重新自检居左、主按钮居右。
			if view.primary.Position().X <= view.recheck.Position().X {
				t.Errorf("primary x=%v must be right of recheck x=%v (between footer)",
					view.primary.Position().X, view.recheck.Position().X)
			}
			if view.primary.Visible() != true || view.recheck.Visible() != true {
				t.Error("both footer buttons must be visible")
			}

			// 点遮罩不关闭：宿主 MaskClosable=false，弹层仍打开，OnDismiss 不触发。
			test.TapCanvas(win.Canvas(), fyne.NewPos(5, 5))
			if dismiss != 0 {
				t.Errorf("OnDismiss calls = %d, want 0 on forced mask tap", dismiss)
			}
			if !host.IsOpen("self-check") {
				t.Error("forced self-check layer must stay open after mask tap")
			}
			if completeCalls != 0 || closeCalls != 0 || recheckCalls != 0 {
				t.Errorf("unexpected callbacks after mask tap: recheck=%d complete=%d close=%d",
					recheckCalls, completeCalls, closeCalls)
			}
		})
	}
}

// ---------------- TC-B02-02 ----------------

// TC-B02-02：强制态点击「完成自检，进入控制台」→ OnComplete 调用一次；控制器移除层；
// 若仅切换为非强制态则标题变「登录自检 · 运行与接收配置」、主按钮「关闭」、X 出现。
func TestB02SelfCheckDialog_TC_B02_02_CompleteAndSwitch(t *testing.T) {
	for _, tc := range b02TestScreens() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			b02TestApplyBreakpoint(t, tc.bp)

			completeCalls, closeCalls, recheckCalls := 0, 0, 0
			items := b02TestItems(true)
			view := NewB02SelfCheckDialog(B02SelfCheckOptions{
				Force:          true,
				Items:          items,
				Summary:        "全部自检项已通过，可进入控制台",
				SummaryTone:    "success",
				ReceiverConfig: b02TestCfgBlock(),
				OnRecheck:      func() { recheckCalls++ },
				OnComplete:     func() { completeCalls++ },
				OnClose:        func() { closeCalls++ },
			})
			host, _ := b02TestMount(t, view, tc.size, false, nil)
			_ = b02TestDialogRenderer(t, view.dialog)

			test.Tap(view.primary)
			if completeCalls != 1 {
				t.Errorf("OnComplete calls = %d, want 1", completeCalls)
			}
			if closeCalls != 0 || recheckCalls != 0 {
				t.Errorf("unexpected callbacks: close=%d recheck=%d", closeCalls, recheckCalls)
			}
			// 组件不自行移除宿主层：由控制器负责 host.Remove。
			if !host.IsOpen("self-check") {
				t.Error("component must not remove its host layer itself")
			}

			// 控制器将同一实例切为非强制态（内部 setState + 重绘）。
			view.setState(false, items, "全部自检项已通过，可进入控制台", "success")
			_ = test.WidgetRenderer(view.dialog)
			if view.dialog.title != b02TitleNormal {
				t.Errorf("switched title = %q, want %q", view.dialog.title, b02TitleNormal)
			}
			if view.dialog.subtitle != b02SubtitleNormal {
				t.Errorf("switched subtitle = %q, want %q", view.dialog.subtitle, b02SubtitleNormal)
			}
			if view.dialog.showClose != true || view.dialog.closeEnabled != true {
				t.Errorf("switched flags showClose=%v closeEnabled=%v, want both true",
					view.dialog.showClose, view.dialog.closeEnabled)
			}
			if view.primary.text != b02PrimaryCloseTxt || view.primary.kind != "primary" {
				t.Errorf("switched primary = %q/%q, want %q/primary", view.primary.text, view.primary.kind, b02PrimaryCloseTxt)
			}
			if view.recheck.text != b02RecheckText {
				t.Errorf("switched recheck text = %q, want %q", view.recheck.text, b02RecheckText)
			}
			dr := b02TestDialogRenderer(t, view.dialog)
			if dr.closeButton() == nil {
				t.Error("switched non-force state must render close X button")
			}
			title, subtitle := b02TestHeaderText(t, view.dialog)
			if title != b02TitleNormal || subtitle != b02SubtitleNormal {
				t.Errorf("switched header texts = %q / %q, want %q / %q", title, subtitle, b02TitleNormal, b02SubtitleNormal)
			}

			// 再次点击主按钮（此时文案「关闭」）→ OnClose 一次，不再触发 OnComplete。
			test.Tap(view.primary)
			if closeCalls != 1 {
				t.Errorf("OnClose calls after switched primary tap = %d, want 1", closeCalls)
			}
			if completeCalls != 1 {
				t.Errorf("OnComplete calls = %d, want still 1", completeCalls)
			}
		})
	}
}

// ---------------- TC-B02-03 ----------------

// TC-B02-03：左栏 5 项名称与顺序、每项通过徽标 + 说明、底部汇总 C15（Summary 非空时）；Summary 空隐藏。
func TestB02SelfCheckDialog_TC_B02_03_LeftColumnItems(t *testing.T) {
	for _, tc := range b02TestScreens() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			b02TestApplyBreakpoint(t, tc.bp)

			summary := "全部自检项已通过，可进入控制台"
			items := b02TestItems(true)
			view := NewB02SelfCheckDialog(B02SelfCheckOptions{
				Force:          true,
				Items:          items,
				Summary:        summary,
				SummaryTone:    "success",
				ReceiverConfig: b02TestCfgBlock(),
			})
			b02TestMount(t, view, tc.size, false, nil)
			_ = test.WidgetRenderer(view)

			left := view.body.left
			if left == nil || left.list == nil {
				t.Fatal("left column / list not built")
			}
			rows := left.list.rows
			if len(rows) != 5 {
				t.Fatalf("check rows = %d, want 5", len(rows))
			}
			prevY := float32(-1)
			for i, row := range rows {
				if row.name != b02SelfCheckFixedNames[i] {
					t.Errorf("row %d name = %q, want %q", i, row.name, b02SelfCheckFixedNames[i])
				}
				if !row.passed {
					t.Errorf("row %d (%s) passed = false, want true", i, row.name)
				}
				if row.note == "" {
					t.Errorf("row %d (%s) note is empty", i, row.name)
				}
				if got := row.tag.effectiveLabel(); got != b02StatusPassedTxt {
					t.Errorf("row %d badge label = %q, want %q", i, got, b02StatusPassedTxt)
				}
				if got := row.tag.effectiveTone(); got != cyStatusTagToneDone {
					t.Errorf("row %d badge tone = %q, want %q", i, got, cyStatusTagToneDone)
				}
				rr := test.WidgetRenderer(row).(*b02CheckRowRenderer)
				if len(rr.noteTexts) == 0 || rr.noteTexts[0].Text == "" {
					t.Errorf("row %d note text not rendered", i)
				}
				if len(rr.objects) == 0 {
					t.Errorf("row %d has no rendered objects", i)
				}
				if i > 0 && row.Position().Y <= prevY {
					t.Errorf("row %d y=%v must be below previous row y=%v", i, row.Position().Y, prevY)
				}
				prevY = row.Position().Y
			}

			alert := left.summary
			if alert == nil {
				t.Fatal("summary C15 must be shown when Summary is non-empty")
			}
			if alert.typeName != "ok" {
				t.Errorf("summary alert type = %q, want ok", alert.typeName)
			}
			if alert.title != summary && alert.description != summary {
				t.Errorf("summary alert text = title %q / desc %q, want %q", alert.title, alert.description, summary)
			}
			texts := b02TestAlertTexts(alert)
			if !b02TestContains(texts, summary) {
				t.Errorf("summary alert rendered texts = %v, want %q", texts, summary)
			}
			if alert.Position().Y < left.list.Position().Y+left.list.Size().Height {
				t.Errorf("summary y=%v must be below list bottom=%v", alert.Position().Y, left.list.Position().Y+left.list.Size().Height)
			}
			if left.list.Size().Width <= 0 || alert.Size().Width <= 0 || alert.Size().Height <= 0 {
				t.Errorf("left column children not laid out: list=%v alert=%v", left.list.Size(), alert.Size())
			}

			// Summary 为空：不显示 C15 汇总条。
			noSummary := NewB02SelfCheckDialog(B02SelfCheckOptions{
				Force:          true,
				Items:          items,
				Summary:        "",
				ReceiverConfig: b02TestCfgBlock(),
			})
			b02TestMount(t, noSummary, tc.size, false, nil)
			if noSummary.body.left.summary != nil {
				t.Error("summary C15 must be hidden when Summary is empty")
			}
		})
	}
}

// ---------------- TC-B02-04 ----------------

// TC-B02-04：右栏 ReceiverConfig 布局：协议组 3 项（SSE 可选且选中，RabbitMQ/MQTT 置灰带二期迭代）；
// 接收模式 2 项（全量接收默认 / 按账套角色）；推送接口 C25 + 保存按钮。
func TestB02SelfCheckDialog_TC_B02_04_ReceiverConfig(t *testing.T) {
	for _, tc := range b02TestScreens() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			b02TestApplyBreakpoint(t, tc.bp)

			cfg := b02TestCfgBlock()
			view := NewB02SelfCheckDialog(B02SelfCheckOptions{
				Force:          true,
				Items:          b02TestItems(true),
				Summary:        "全部自检项已通过，可进入控制台",
				SummaryTone:    "success",
				ReceiverConfig: cfg,
			})
			b02TestMount(t, view, tc.size, false, nil)
			_ = test.WidgetRenderer(view)

			if view.body.right != cfg {
				t.Fatal("right column must hold the injected ReceiverConfig object")
			}
			if cfg.protocolGroup == nil || cfg.modeGroup == nil || cfg.pushInput == nil || cfg.saveBtn == nil || cfg.pushPanel == nil {
				t.Fatal("cfg block must expose protocol/mode/push input/save button/push panel")
			}
			if cfg.protocol != "sse" {
				t.Errorf("protocol = %q, want sse", cfg.protocol)
			}
			if len(cfg.protocolGroup.items) != 3 {
				t.Fatalf("protocol items = %d, want 3", len(cfg.protocolGroup.items))
			}
			wantProto := []struct {
				value, label string
				disabled     bool
			}{
				{"sse", "SSE", false},
				{"rabbitmq", "RabbitMQ", true},
				{"mqtt", "MQTT", true},
			}
			for i, want := range wantProto {
				it := cfg.protocolGroup.items[i]
				if it.Value != want.value || it.Label != want.label || it.Disabled != want.disabled {
					t.Errorf("protocol item %d = %+v, want value=%q label=%q disabled=%v", i, it, want.value, want.label, want.disabled)
				}
				if want.disabled && it.DisabledBadge != "二期迭代" {
					t.Errorf("protocol item %d DisabledBadge = %q, want 二期迭代", i, it.DisabledBadge)
				}
			}
			if got := cfg.protocolGroup.selectedValue(); got != "sse" {
				t.Errorf("selected protocol = %q, want sse (default)", got)
			}
			// 禁用项点击不切换选中值。
			cfg.protocolGroup.handleCardTap(1)
			if got := cfg.protocolGroup.selectedValue(); got != "sse" {
				t.Errorf("selected protocol after tapping disabled RabbitMQ = %q, want sse", got)
			}

			if len(cfg.modeGroup.items) != 2 {
				t.Fatalf("receive mode items = %d, want 2", len(cfg.modeGroup.items))
			}
			if cfg.modeGroup.items[0].Label != "全量接收" || cfg.modeGroup.items[1].Label != "按账套角色" {
				t.Errorf("receive mode labels = %q / %q, want 全量接收 / 按账套角色",
					cfg.modeGroup.items[0].Label, cfg.modeGroup.items[1].Label)
			}
			if got := cfg.modeGroup.selectedValue(); got != "all" {
				t.Errorf("selected receive mode = %q, want all (default)", got)
			}

			if cfg.pushInput.kind != "text" || cfg.pushInput.minHeight != 46 {
				t.Errorf("push input kind/minHeight = %q/%v, want text/46", cfg.pushInput.kind, cfg.pushInput.minHeight)
			}
			if cfg.pushInput.placeholder != cfgBlockDefaultPushURL {
				t.Errorf("push input placeholder = %q, want %q", cfg.pushInput.placeholder, cfgBlockDefaultPushURL)
			}
			if cfg.pushInput.Value() != cfgBlockDefaultPushURL {
				t.Errorf("push input value = %q, want %q", cfg.pushInput.Value(), cfgBlockDefaultPushURL)
			}
			if cfg.saveBtn.text != cfgBlockSaveButtonText || cfg.saveBtn.kind != "primary" {
				t.Errorf("save button = %q/%q, want %q/primary", cfg.saveBtn.text, cfg.saveBtn.kind, cfgBlockSaveButtonText)
			}
			if cfg.protoNote == nil || !strings.Contains(cfg.protoNote.text, cfgBlockProtoPrefix) {
				t.Errorf("proto note missing or malformed: %+v", cfg.protoNote)
			}
			if cfg.Size().Width <= 0 || cfg.Size().Height <= 0 {
				t.Errorf("right cfg block not laid out: %v", cfg.Size())
			}
			// 右栏配置内容位于左栏右侧，并有一像素分隔 + 16px 左内边距。
			leftRight := view.body.left.Position().X + view.body.left.Size().Width
			if cfg.Position().X <= leftRight {
				t.Errorf("right cfg x=%v must be right of left column right=%v", cfg.Position().X, leftRight)
			}
			b02TestApprox(t, "right cfg x", cfg.Position().X, leftRight+b02ColumnGap+b02RightBorderWidth+b02RightPadLeft)

			// 推送接口校验状态行：有效 → 校验通过；无效 → 未配置或无效。
			pp := test.WidgetRenderer(cfg.pushPanel).(*cfgPushPanelRenderer)
			if pp.stateText.Text != cfgBlockPushStateOK {
				t.Errorf("push state text (valid) = %q, want %q", pp.stateText.Text, cfgBlockPushStateOK)
			}

			bad := newCfgBlock(cfgBlockOptions{Protocol: "sse", ReceiveMode: "all", PushValid: false})
			_ = bad
			badView := NewB02SelfCheckDialog(B02SelfCheckOptions{
				Force: true, Items: b02TestItems(true), ReceiverConfig: bad,
			})
			b02TestMount(t, badView, tc.size, false, nil)
			badPP := test.WidgetRenderer(bad.pushPanel).(*cfgPushPanelRenderer)
			if badPP.stateText.Text != cfgBlockPushStateBad {
				t.Errorf("push state text (invalid) = %q, want %q", badPP.stateText.Text, cfgBlockPushStateBad)
			}
		})
	}
}

// ---------------- TC-B02-05 ----------------

// TC-B02-05：自检项 ④ 未通过、SummaryTone=error，控制器更新 Items/Summary 并重绘：
// 第 4 行徽标变未通过样式，汇总条显示错误文案与 error 色调，其余行不受影响。
func TestB02SelfCheckDialog_TC_B02_05_StateUpdate(t *testing.T) {
	for _, tc := range b02TestScreens() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			b02TestApplyBreakpoint(t, tc.bp)

			items := b02TestItems(true)
			view := NewB02SelfCheckDialog(B02SelfCheckOptions{
				Force:          false,
				Items:          items,
				Summary:        "全部自检项已通过，可进入控制台",
				SummaryTone:    "success",
				ReceiverConfig: b02TestCfgBlock(),
			})
			b02TestMount(t, view, tc.size, true, nil)

			// 控制器更新：④ 未通过、SummaryTone=error。
			items2 := b02TestItems(false)
			newSummary := "登录自检存在异常项：已通过 4 / 5 项"
			view.setState(false, items2, newSummary, "error")
			_ = test.WidgetRenderer(view)
			_ = b02TestDialogRenderer(t, view.dialog)

			rows := view.body.left.list.rows
			if len(rows) != 5 {
				t.Fatalf("rows after update = %d, want 5", len(rows))
			}
			for i, row := range rows {
				wantLabel, wantTone := b02StatusPassedTxt, cyStatusTagToneDone
				if i == 3 {
					wantLabel, wantTone = b02StatusFailedTxt, cyStatusTagToneBlocked
				}
				if got := row.tag.effectiveLabel(); got != wantLabel {
					t.Errorf("row %d badge label after update = %q, want %q", i, got, wantLabel)
				}
				if got := row.tag.effectiveTone(); got != wantTone {
					t.Errorf("row %d badge tone after update = %q, want %q", i, got, wantTone)
				}
				rr := test.WidgetRenderer(row).(*b02CheckRowRenderer)
				if i == 3 {
					if !b02TestSameColor(rr.iconBox.FillColor, TokenColor(StatusBlockedBg)) {
						t.Errorf("failed row icon background = %v, want %v", rr.iconBox.FillColor, TokenColor(StatusBlockedBg))
					}
				} else if !b02TestSameColor(rr.iconBox.FillColor, TokenColor(StatusDoneBg)) {
					t.Errorf("passed row %d icon background = %v, want %v", i, rr.iconBox.FillColor, TokenColor(StatusDoneBg))
				}
			}
			if len(view.body.left.list.rows[3].rend.noteTexts) == 0 {
				t.Error("failed row note must be rendered")
			}

			alert := view.body.left.summary
			if alert == nil {
				t.Fatal("summary alert missing after update")
			}
			if alert.typeName != "error" {
				t.Errorf("summary alert type = %q, want error", alert.typeName)
			}
			texts := b02TestAlertTexts(alert)
			if !b02TestContains(texts, newSummary) {
				t.Errorf("summary alert texts = %v, want %q", texts, newSummary)
			}
			if b02TestContains(texts, "全部自检项已通过，可进入控制台") {
				t.Error("old summary text must be replaced")
			}
			ar := test.WidgetRenderer(alert).(*cyAlertRenderer)
			wantPal := cyAlertPaletteFor("error", true)
			if !b02TestSameColor(ar.bg.FillColor, wantPal.bg) || !b02TestSameColor(ar.title.Color, wantPal.text) {
				t.Errorf("summary alert colors bg=%v text=%v, want bg=%v text=%v", ar.bg.FillColor, ar.title.Color, wantPal.bg, wantPal.text)
			}

			// 再次更新 Summary 为空：汇总条隐藏。
			view.setState(false, items2, "", "success")
			if view.body.left.summary != nil {
				t.Error("summary alert should hide after Summary cleared")
			}
		})
	}
}

func b02TestSameColor(got, want color.Color) bool {
	if got == nil || want == nil {
		return got == want
	}
	gr, gg, gb, ga := got.RGBA()
	wr, wg, wb, wa := want.RGBA()
	return gr == wr && gg == wg && gb == wb && ga == wa
}

// ---------------- TC-B02-06 ----------------

// TC-B02-06：1920×1080 与 1366×768 两档：宽度 980/900，总高 ≤94% 屏高；
// 超出时主体滚动，头部与底部按钮区始终可见。
func TestB02SelfCheckDialog_TC_B02_06_LayoutBothResolutions(t *testing.T) {
	for _, tc := range b02TestScreens() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			b02TestApplyBreakpoint(t, tc.bp)

			wantWidth := float32(b02WidthWide)
			if tc.bp == BPCompact {
				wantWidth = b02WidthCompact
			}
			maxH := tc.size.Height * 0.94

			// 高内容：右栏 1200px 高，强制主体超出 94% 屏高触发滚动。
			tall := b02TestBox(220, 1200)
			view := NewB02SelfCheckDialog(B02SelfCheckOptions{
				Force:          true,
				Items:          b02TestItems(true),
				Summary:        "全部自检项已通过，可进入控制台",
				SummaryTone:    "success",
				ReceiverConfig: tall,
			})
			host, _ := b02TestMount(t, view, tc.size, false, nil)
			_ = host
			dlg := view.dialog
			dr := b02TestDialogRenderer(t, dlg)

			b02TestApprox(t, "dialog width", dlg.Size().Width, wantWidth)
			if dlg.Size().Height > maxH+0.6 {
				t.Errorf("dialog height = %v, want <= %v (94%% screen)", dlg.Size().Height, maxH)
			}
			if dlg.Size().Height < maxH*0.8 {
				t.Errorf("overflowing dialog height = %v, want fill the clamped area near %v", dlg.Size().Height, maxH)
			}

			// 主体可滚动且内容超出时仍保持头/脚固定。
			if dr.scroll == nil {
				t.Fatal("BodyScroll=true must wrap body in scroll")
			}
			if dr.header == nil || dr.footer == nil {
				t.Fatal("header and footer must be rendered")
			}
			headerH := dr.header.Size().Height
			footerH := dr.footer.Size().Height
			if headerH <= 0 || footerH <= 0 {
				t.Fatalf("header/footer height = %v/%v, want > 0", headerH, footerH)
			}
			b02TestApprox(t, "header y", dr.header.Position().Y, 0)
			b02TestApprox(t, "header height", headerH, dr.header.MinSize().Height)
			b02TestApprox(t, "footer bottom", dr.footer.Position().Y+footerH, dlg.Size().Height)
			b02TestApprox(t, "footer height", footerH, dr.footer.MinSize().Height)
			if dr.scroll.Size().Height <= 0 {
				t.Errorf("scroll viewport height = %v, want > 0", dr.scroll.Size().Height)
			}
			if dr.scroll.Size().Width <= 0 {
				t.Errorf("scroll viewport width = %v, want > 0", dr.scroll.Size().Width)
			}
			// 主体自然高度超过可用视口：可见滚动区域高度 < 主体内容高度 + 内边距。
			bodyNatural := view.body.HeightForWidth(wantWidth-b02BodyPadLeft-b02BodyPadRight) + b02BodyPadTop + b02BodyPadBottom
			if bodyNatural <= maxH-headerH-footerH {
				t.Errorf("fixture body natural height %v should exceed available body area %v", bodyNatural, maxH-headerH-footerH)
			}

			// 非溢出内容：按自然高度展示，仍不超 94% 屏高。
			short := NewB02SelfCheckDialog(B02SelfCheckOptions{
				Force:          true,
				Items:          b02TestItems(true),
				Summary:        "全部自检项已通过，可进入控制台",
				ReceiverConfig: b02TestBox(220, 40),
			})
			b02TestMount(t, short, tc.size, false, nil)
			shortDr := b02TestDialogRenderer(t, short.dialog)
			b02TestApprox(t, "short dialog width", short.dialog.Size().Width, wantWidth)
			if short.dialog.Size().Height > maxH+0.6 {
				t.Errorf("short dialog height = %v, want <= %v", short.dialog.Size().Height, maxH)
			}
			if shortDr.header == nil || shortDr.footer == nil {
				t.Error("short dialog must show header and footer")
			}
			if short.dialog.Size().Height <= 0 {
				t.Error("short dialog height must be > 0")
			}
		})
	}
}

// ---------------- TC-B02-07 ----------------

// TC-B02-07：非强制态点击 X 或遮罩：OnClose（或宿主 OnDismiss 的控制器关闭）调用一次；
// 组件不自行移除层。
func TestB02SelfCheckDialog_TC_B02_07_NonForceClosePaths(t *testing.T) {
	for _, tc := range b02TestScreens() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			b02TestApplyBreakpoint(t, tc.bp)

			closeCalls, completeCalls := 0, 0
			view := NewB02SelfCheckDialog(B02SelfCheckOptions{
				Force:          false,
				Items:          b02TestItems(true),
				Summary:        "全部自检项已通过，可进入控制台",
				ReceiverConfig: b02TestCfgBlock(),
				OnComplete:     func() { completeCalls++ },
				OnClose:        func() { closeCalls++ },
			})
			if view.dialog.title != b02TitleNormal {
				t.Errorf("non-force title = %q, want %q", view.dialog.title, b02TitleNormal)
			}
			if view.dialog.subtitle != b02SubtitleNormal {
				t.Errorf("non-force subtitle = %q, want %q", view.dialog.subtitle, b02SubtitleNormal)
			}
			if view.primary.text != b02PrimaryCloseTxt {
				t.Errorf("non-force primary text = %q, want %q", view.primary.text, b02PrimaryCloseTxt)
			}
			if !view.dialog.showClose || !view.dialog.closeEnabled {
				t.Errorf("non-force showClose=%v closeEnabled=%v, want both true", view.dialog.showClose, view.dialog.closeEnabled)
			}

			dismissCalls := 0
			host, win := b02TestMount(t, view, tc.size, true, func() { dismissCalls++ })
			dr := b02TestDialogRenderer(t, view.dialog)
			btn := dr.closeButton()
			if btn == nil {
				t.Fatal("non-force state must render close X button")
			}
			if !btn.Visible() {
				t.Error("close X must be visible")
			}
			if m := btn.MinSize(); m.Width < 44 || m.Height < 44 {
				t.Errorf("close X size = %v, want >= 44x44", m)
			}
			if got := btn.AccessibilityLabel(); got != cyDialogCloseA11yLabel {
				t.Errorf("close X a11y label = %q, want %q", got, cyDialogCloseA11yLabel)
			}

			// 点击 X → OnClose 一次；组件不自行移除层。
			test.Tap(btn)
			if closeCalls != 1 {
				t.Errorf("OnClose calls after X tap = %d, want 1", closeCalls)
			}
			if completeCalls != 0 {
				t.Errorf("OnComplete calls after X tap = %d, want 0", completeCalls)
			}
			if !host.IsOpen("self-check") {
				t.Error("component must not remove host layer after X tap")
			}

			// 点击主按钮「关闭」→ OnClose 再调用一次。
			test.Tap(view.primary)
			if closeCalls != 2 {
				t.Errorf("OnClose calls after primary close tap = %d, want 2", closeCalls)
			}
			if !host.IsOpen("self-check") {
				t.Error("component must not remove host layer after primary close tap")
			}

			// 点击遮罩：宿主 MaskClosable=true → OnDismiss 回调一次；组件自身不卸载层。
			test.TapCanvas(win.Canvas(), fyne.NewPos(5, 5))
			if dismissCalls != 1 {
				t.Errorf("OnDismiss calls after mask tap = %d, want 1", dismissCalls)
			}
			if !host.IsOpen("self-check") {
				t.Error("host layer remains until controller handles OnDismiss")
			}
		})
	}
}

// ---------------- 边界 ----------------

// 越界 SummaryTone 回退 success 并记 [B02]；nil 回调安全；空 Items 不 panic。
func TestB02SelfCheckDialog_Boundary(t *testing.T) {
	test.NewTempApp(t)

	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(prev)

	view := NewB02SelfCheckDialog(B02SelfCheckOptions{
		Force:       true,
		Items:       nil,
		SummaryTone: "unknown-tone",
	})
	if view.summaryTone != b02ToneSuccess {
		t.Errorf("SummaryTone fallback = %q, want %q", view.summaryTone, b02ToneSuccess)
	}
	if view.dialog == nil {
		t.Fatal("dialog must be built even with empty items")
	}
	if len(view.body.left.list.rows) != 0 {
		t.Errorf("empty items rows = %d, want 0", len(view.body.left.list.rows))
	}
	_ = test.WidgetRenderer(view)
	// nil 回调全部安全。
	test.Tap(view.recheck)
	test.Tap(view.primary)
	view.dialog.Close()
	logs := buf.String()
	if !strings.Contains(logs, "[B02]") {
		t.Errorf("expected [B02] boundary logs, got %q", logs)
	}
	if !strings.Contains(logs, "unknown-tone") {
		t.Errorf("expected invalid SummaryTone log, got %q", logs)
	}
	if !strings.Contains(logs, "Items is empty") {
		t.Errorf("expected empty Items log, got %q", logs)
	}

	// 非强制态无 OnClose 时 Close() 不 panic。
	normal := NewB02SelfCheckDialog(B02SelfCheckOptions{Force: false})
	_ = test.WidgetRenderer(normal)
	normal.dialog.Close()
}
