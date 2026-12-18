package ui

import (
	"bytes"
	"image/color"
	"log"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
)

// ---------------- 测试辅助 ----------------

func cyConfirmTestNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func cyConfirmTestAssertColor(t *testing.T, name string, got color.Color, want color.NRGBA) {
	t.Helper()
	if n := cyConfirmTestNRGBA(got); n != want {
		t.Errorf("%s = %+v, want %+v", name, n, want)
	}
}

func cyConfirmTestApprox(t *testing.T, name string, got, want float32) {
	t.Helper()
	if diff := got - want; diff > 0.01 || diff < -0.01 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func cyConfirmTestToken(tok Token) color.NRGBA {
	return cyConfirmTestNRGBA(TokenColor(tok))
}

func cyConfirmTestHost(t *testing.T, d *CyConfirmDialog, screen fyne.Size, closable bool, onDismiss func()) *CyOverlayHost {
	t.Helper()
	h := NewCyOverlayHost(CyOverlayHostOptions{})
	h.Show(OverlayLayer{
		ID: "confirm", Z: ZModalConfirm, Mask: true, MaskClosable: closable, Content: d, OnDismiss: onDismiss,
	})
	h.Resize(screen)
	return h
}

func cyConfirmTestButtons(d *CyConfirmDialog) []*CyButton {
	return d.content.actions.buttons
}

func cyConfirmTestButtonRenderer(t *testing.T, b *CyButton) *cyButtonRenderer {
	t.Helper()
	r, ok := test.WidgetRenderer(b).(*cyButtonRenderer)
	if !ok {
		t.Fatalf("button renderer type unexpected: %T", test.WidgetRenderer(b))
	}
	return r
}

func cyConfirmTestCounters() (confirm *int, cancel *int, onConfirm func(), onCancel func()) {
	c1, c2 := 0, 0
	return &c1, &c2, func() { c1++ }, func() { c2++ }
}

// TC-C32-01：拦截配置布局：图标块 58×58 圆角 15 底 #fdecec 图标 #dc2626 30px；标题 22px；
// 两枚按钮等宽高 54 间距 12，确认按钮 danger 红底。
func TestCyConfirmDialog_TC_C32_01(t *testing.T) {
	for _, tc := range []struct {
		name   string
		screen fyne.Size
	}{
		{"wide_1920x1080", fyne.NewSize(1920, 1080)},
		{"compact_1366x768", fyne.NewSize(1366, 768)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			_, _, onConfirm, onCancel := cyConfirmTestCounters()
			d := NewCyConfirmDialog(CyConfirmDialogOptions{
				Icon: "alert", IconTone: "danger",
				Title:       "确认拦截该打印任务？",
				Message:     "拦截后该任务将从打印队列移入「已拦截」记录并停止打印，可在随后提示条中撤销。",
				ConfirmText: "确认拦截", ConfirmKind: "danger",
				CancelText:   "取消",
				ShowConfirm:  true,
				Width:        520,
				Padding:      28,
				MaskClosable: true,
				OnConfirm:    onConfirm,
				OnCancel:     onCancel,
			})
			cyConfirmTestHost(t, d, tc.screen, true, nil)

			// 弹层尺寸：宽 520，不超过宿主高度上限。
			cyConfirmTestApprox(t, "dialog width", d.Size().Width, 520)
			if d.Size().Height > tc.screen.Height*0.94+0.01 {
				t.Errorf("dialog height = %v, exceeds host max %v", d.Size().Height, tc.screen.Height*0.94)
			}

			// 图标块 58×58 圆角 15、底 #fdecec、30px 图标 #dc2626。
			ib := d.content.iconBlock
			cyConfirmTestApprox(t, "icon block width", ib.Size().Width, 58)
			cyConfirmTestApprox(t, "icon block height", ib.Size().Height, 58)
			ir := test.WidgetRenderer(ib).(*cyConfirmIconBlockRenderer)
			cyConfirmTestApprox(t, "icon block radius", ir.bg.CornerRadius, 15)
			cyConfirmTestAssertColor(t, "icon block bg", ir.bg.FillColor, color.NRGBA{R: 0xfd, G: 0xec, B: 0xec, A: 0xff})
			cyConfirmTestAssertColor(t, "icon block fg", ir.icon.color, color.NRGBA{R: 0xdc, G: 0x26, B: 0x26, A: 0xff})
			if ir.icon.name != "alert" {
				t.Errorf("icon name = %q, want alert", ir.icon.name)
			}
			cyConfirmTestApprox(t, "icon size", ir.icon.size, 30)
			// 图标块下间距 18（非宽版）。
			cyConfirmTestApprox(t, "title y", d.content.title.Position().Y, 58+18)

			// 标题 22px 粗。
			if d.content.title.Text != "确认拦截该打印任务？" {
				t.Errorf("title = %q", d.content.title.Text)
			}
			cyConfirmTestApprox(t, "title size", d.content.title.TextSize, 22)
			if !d.content.title.TextStyle.Bold {
				t.Error("title should be bold")
			}
			cyConfirmTestAssertColor(t, "title color", d.content.title.Color, cyConfirmTestToken(Text))

			// 按钮两枚等宽高 54 间距 12，确认按钮红底（danger），取消 ghost。
			btns := cyConfirmTestButtons(d)
			if len(btns) != 2 {
				t.Fatalf("buttons = %d, want 2", len(btns))
			}
			cancel, confirm := btns[0], btns[1]
			if cancel.text != "取消" || confirm.text != "确认拦截" {
				t.Errorf("buttons text = %q/%q, want 取消/确认拦截", cancel.text, confirm.text)
			}
			if cancel.kind != "ghost" || confirm.kind != "danger" {
				t.Errorf("button kinds = %q/%q, want ghost/danger", cancel.kind, confirm.kind)
			}
			cyConfirmTestApprox(t, "cancel height", cancel.Size().Height, 54)
			cyConfirmTestApprox(t, "confirm height", confirm.Size().Height, 54)
			cyConfirmTestApprox(t, "cancel width", cancel.Size().Width, confirm.Size().Width)
			wantBtnW := (float32(520-2*28) - 12) / 2
			cyConfirmTestApprox(t, "button width", cancel.Size().Width, wantBtnW)
			cyConfirmTestApprox(t, "button gap", confirm.Position().X-(cancel.Position().X+cancel.Size().Width), 12)
			cyConfirmTestApprox(t, "confirm.x", confirm.Position().X, wantBtnW+12)

			cr := cyConfirmTestButtonRenderer(t, confirm)
			cyConfirmTestAssertColor(t, "confirm bg (danger red)", cr.inner.FillColor, cyConfirmTestNRGBA(cyButtonDanger))
			cyConfirmTestApprox(t, "confirm font size", cr.text.TextSize, 16)
			cancelR := cyConfirmTestButtonRenderer(t, cancel)
			cyConfirmTestAssertColor(t, "cancel bg", cancelR.inner.FillColor, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
		})
	}
}

// TC-C32-02：重打配置（Width:600, Padding:22, Rows 10 行 + Tip info）布局于 768 高宿主：
// 总高不超宿主可用高；清单区可滚动且 Tip 与动作区保持可见。
func TestCyConfirmDialog_TC_C32_02(t *testing.T) {
	for _, tc := range []struct {
		name   string
		screen fyne.Size
	}{
		{"wide_1920x1080", fyne.NewSize(1920, 1080)},
		{"compact_1366x768", fyne.NewSize(1366, 768)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := test.NewTempApp(t)
			a.Settings().SetTheme(NewCyTheme(CyThemeOptions{}))
			longValue := strings.Repeat("任务信息较长需换行展示", 8)
			labels := []string{
				"打印任务号", "发货单号", "客户名称", "创盈编码", "快递面单",
				"收件人 / 联系方式", "原状态", "打印时间", "打印份数", "当前纸张规格",
			}
			rows := make([]KVRow, 0, len(labels))
			for i, l := range labels {
				v := longValue
				if i == len(labels)-1 {
					v = "三联二等分 241×140mm"
				}
				rows = append(rows, KVRow{Label: l, Value: v})
			}
			d := NewCyConfirmDialog(CyConfirmDialogOptions{
				Icon: "reprint", IconTone: "primary",
				Title:       "确认该任务重新打印？",
				Rows:        rows,
				Tip:         "请确认以上任务信息有效、纸张规格匹配；确认后该任务将从「已完成 / 已拦截」移入「即将执行的打印队列」末尾。",
				TipTone:     "info",
				ConfirmText: "确认有效并重新打印", ConfirmKind: "primary",
				CancelText:  "取消",
				ShowConfirm: true,
				Width:       600,
				Padding:     22,
			})
			naturalH := d.MinSize().Height
			cyConfirmTestHost(t, d, tc.screen, true, nil)

			body := d.content
			if !body.hasDesc || body.descScroll == nil {
				t.Fatal("rows description region should be wrapped in scroll")
			}
			if body.rowsBox == nil {
				t.Fatal("rows box missing")
			}
			if naturalH > float32(0) {
				// 布局后描述区自然高度应大于滚动视口（内容溢出可滚动）。
				if body.descH <= body.descScroll.Size().Height {
					t.Errorf("descH = %v, scroll viewport = %v, want content overflow (scrollable)", body.descH, body.descScroll.Size().Height)
				}
			}
			maxH := tc.screen.Height * 0.94
			if d.Size().Height > maxH+0.01 {
				t.Errorf("dialog height = %v, want <= %v", d.Size().Height, maxH)
			}
			// 宽版（Padding 22）：图标块下间距 16、动作区上边距 18。
			cyConfirmTestApprox(t, "wide title y", body.title.Position().Y, 58+16)

			// Tip 与动作区保持可见且位于弹层内容范围内。
			if body.tipPanel == nil {
				t.Fatal("tip panel missing")
			}
			contentH := body.Size().Height
			tipTop := body.tipPanel.Position().Y
			tipBottom := tipTop + body.tipPanel.Size().Height
			actionsTop := body.actions.Position().Y
			actionsBottom := actionsTop + body.actions.Size().Height
			if tipTop < 0 || tipBottom > contentH+0.01 {
				t.Errorf("tip outside content: top=%v bottom=%v contentH=%v", tipTop, tipBottom, contentH)
			}
			if actionsTop < 0 || actionsBottom > contentH+0.01 {
				t.Errorf("actions outside content: top=%v bottom=%v contentH=%v", actionsTop, actionsBottom, contentH)
			}
			// 清单滚动区在 Tip 之上，Tip 与动作区间距 18（宽版）。
			scrollBottom := body.descScroll.Position().Y + body.descScroll.Size().Height
			cyConfirmTestApprox(t, "tip gap", tipTop-scrollBottom, 9)
			cyConfirmTestApprox(t, "actions gap", actionsTop-tipBottom, 18)
			// 动作区贴底锚定。
			cyConfirmTestApprox(t, "actions bottom", actionsBottom, contentH)
			// 滚动视口不吞掉 Tip 与按钮：视口高度 > 0 且小于描述区自然高。
			if body.descScroll.Size().Height <= 0 {
				t.Errorf("scroll viewport height = %v, want > 0", body.descScroll.Size().Height)
			}
		})
	}
}

// TC-C32-03：通知态 ShowConfirm:false, CancelText:"知道了"：仅一个主按钮样式按钮；
// 点击调用 OnCancel 一次，OnConfirm 不调用。
func TestCyConfirmDialog_TC_C32_03(t *testing.T) {
	test.NewTempApp(t)
	confirmCalls, cancelCalls, onConfirm, onCancel := cyConfirmTestCounters()
	d := NewCyConfirmDialog(CyConfirmDialogOptions{
		Icon: "alert", IconTone: "danger", Title: "无法进入无人值守模式",
		ShowConfirm: false, ConfirmText: "", CancelText: "知道了",
		Width: 520, Padding: 28,
		OnConfirm: onConfirm, OnCancel: onCancel,
	})
	h := cyConfirmTestHost(t, d, fyne.NewSize(1920, 1080), true, nil)
	btns := cyConfirmTestButtons(d)
	if len(btns) != 1 {
		t.Fatalf("notification buttons = %d, want 1", len(btns))
	}
	btn := btns[0]
	if btn.text != "知道了" {
		t.Errorf("button text = %q, want 知道了", btn.text)
	}
	if btn.kind != "primary" {
		t.Errorf("notification button kind = %q, want primary", btn.kind)
	}
	cyConfirmTestApprox(t, "button height", btn.Size().Height, 54)
	cyConfirmTestApprox(t, "button width (full row)", btn.Size().Width, 520-2*28)
	br := cyConfirmTestButtonRenderer(t, btn)
	cyConfirmTestAssertColor(t, "notification button bg", br.inner.FillColor, cyConfirmTestNRGBA(cyButtonPrimary))
	test.Tap(btn)
	if *cancelCalls != 1 {
		t.Errorf("OnCancel calls = %d, want 1", *cancelCalls)
	}
	if *confirmCalls != 0 {
		t.Errorf("OnConfirm calls = %d, want 0", *confirmCalls)
	}
	if !h.IsOpen("confirm") {
		t.Error("dialog must not close itself")
	}
}

// TC-C32-04：启停配置 Icon:"pause", IconTone:"danger", Intro, IntroTone:"danger"：
// 标题「确认暂停自动运行？」；Intro 框 {b} 段 15.5px 红色粗体；ConfirmKind danger。
func TestCyConfirmDialog_TC_C32_04(t *testing.T) {
	test.NewTempApp(t)
	d := NewCyConfirmDialog(CyConfirmDialogOptions{
		Icon: "pause", IconTone: "danger",
		Title:       "确认暂停自动运行？",
		Intro:       "即将执行：{b}暂停无人值守自动运行{/b}",
		IntroTone:   "danger",
		ConfirmText: "确认执行", ConfirmKind: "danger",
		CancelText: "取消", ShowConfirm: true,
		Width: 520, Padding: 28,
	})
	cyConfirmTestHost(t, d, fyne.NewSize(1920, 1080), true, nil)

	body := d.content
	if body.title.Text != "确认暂停自动运行？" {
		t.Errorf("title = %q, want 确认暂停自动运行？", body.title.Text)
	}
	if body.introPanel == nil || body.intro == nil {
		t.Fatal("intro panel missing")
	}
	pr := test.WidgetRenderer(body.introPanel).(*cyConfirmPanelRenderer)
	cyConfirmTestAssertColor(t, "intro fill", pr.bg.FillColor, cyConfirmTestToken(Surface2))
	cyConfirmTestAssertColor(t, "intro border", pr.bg.StrokeColor, cyConfirmTestToken(Border))
	cyConfirmTestApprox(t, "intro radius", pr.bg.CornerRadius, 9)
	cyConfirmTestApprox(t, "intro stroke width", pr.bg.StrokeWidth, 1)

	ir := test.WidgetRenderer(body.intro).(*cyConfirmRichTextRenderer)
	var boldFound bool
	for _, item := range ir.items {
		if item.Text == "暂停无人值守自动运行" {
			boldFound = true
			if !item.TextStyle.Bold {
				t.Errorf("intro bold run not bold: %+v", item.TextStyle)
			}
			cyConfirmTestApprox(t, "intro bold size", item.TextSize, 15.5)
			cyConfirmTestAssertColor(t, "intro bold color (danger red)", item.Color, color.NRGBA{R: 0xdc, G: 0x26, B: 0x26, A: 0xff})
		}
	}
	if !boldFound {
		t.Fatalf("intro bold segment not found in %d items", len(ir.items))
	}
	if strings.Contains(body.intro.plainText(), "{b}") {
		t.Error("intro plain text should not contain literal {b}")
	}
	// 普通段 14px text2。
	if len(ir.items) == 0 || ir.items[0].Text != "即将执行：" {
		t.Errorf("intro normal segment missing: %+v", ir.items)
	} else {
		cyConfirmTestApprox(t, "intro base size", ir.items[0].TextSize, 14)
		cyConfirmTestAssertColor(t, "intro base color", ir.items[0].Color, cyConfirmTestToken(Text2))
	}

	// 图标块：pause 图标 danger 色调。
	ibr := test.WidgetRenderer(body.iconBlock).(*cyConfirmIconBlockRenderer)
	if ibr.icon.name != "pause" {
		t.Errorf("icon name = %q, want pause", ibr.icon.name)
	}
	cyConfirmTestAssertColor(t, "icon block bg", ibr.bg.FillColor, color.NRGBA{R: 0xfd, G: 0xec, B: 0xec, A: 0xff})
	// ConfirmKind danger：确认按钮红底。
	btns := cyConfirmTestButtons(d)
	if len(btns) != 2 {
		t.Fatalf("buttons = %d, want 2", len(btns))
	}
	br := cyConfirmTestButtonRenderer(t, btns[1])
	cyConfirmTestAssertColor(t, "confirm bg", br.inner.FillColor, cyConfirmTestNRGBA(cyButtonDanger))
}

// TC-C32-05：OnConfirm/OnCancel 已设置，分别点击确认与取消：各调用一次对应回调；
// 组件不自行关闭弹层（需控制器 host.Remove）。
func TestCyConfirmDialog_TC_C32_05(t *testing.T) {
	test.NewTempApp(t)
	confirmCalls, cancelCalls, onConfirm, onCancel := cyConfirmTestCounters()
	d := NewCyConfirmDialog(CyConfirmDialogOptions{
		Icon: "logout", IconTone: "danger", Title: "确认退出登录？",
		Message:     "退出后将停止自动运行。",
		ConfirmText: "确认退出", ConfirmKind: "danger", CancelText: "取消", ShowConfirm: true,
		Width: 520, Padding: 28, OnConfirm: onConfirm, OnCancel: onCancel,
	})
	h := cyConfirmTestHost(t, d, fyne.NewSize(1920, 1080), true, nil)
	btns := cyConfirmTestButtons(d)
	cancel, confirm := btns[0], btns[1]
	test.Tap(cancel)
	if *cancelCalls != 1 || *confirmCalls != 0 {
		t.Errorf("after cancel: cancel=%d confirm=%d, want 1/0", *cancelCalls, *confirmCalls)
	}
	test.Tap(confirm)
	if *confirmCalls != 1 || *cancelCalls != 1 {
		t.Errorf("after confirm: cancel=%d confirm=%d, want 1/1", *cancelCalls, *confirmCalls)
	}
	if !h.IsOpen("confirm") {
		t.Error("component must not auto-remove layer; controller removes via host.Remove")
	}
	// 回调为 nil 时点击不 panic。
	d2 := NewCyConfirmDialog(CyConfirmDialogOptions{Title: "无回调", ShowConfirm: true, Width: 520, Padding: 28})
	cyConfirmTestHost(t, d2, fyne.NewSize(1920, 1080), true, nil)
	for _, b := range cyConfirmTestButtons(d2) {
		test.Tap(b)
	}
}

// TC-C32-06：Message:"A{b}B{br}C"：A 后「B」为粗体，随后换行显示「C」；不出现字面标记。
func TestCyConfirmDialog_TC_C32_06(t *testing.T) {
	test.NewTempApp(t)
	d := NewCyConfirmDialog(CyConfirmDialogOptions{
		Title: "富文本", Message: "A{b}B{br}C", ShowConfirm: true,
		Width: 520, Padding: 28, ConfirmText: "确认", CancelText: "取消",
	})
	cyConfirmTestHost(t, d, fyne.NewSize(1920, 1080), true, nil)
	msg := d.content.message
	if msg == nil {
		t.Fatal("message rich text missing")
	}
	ir := test.WidgetRenderer(msg).(*cyConfirmRichTextRenderer)
	if len(ir.items) != 3 {
		t.Fatalf("message text items = %d, want 3: %+v", len(ir.items), ir.items)
	}
	a, b, c := ir.items[0], ir.items[1], ir.items[2]
	if a.Text != "A" || b.Text != "B" || c.Text != "C" {
		t.Errorf("texts = %q/%q/%q, want A/B/C", a.Text, b.Text, c.Text)
	}
	if a.TextStyle.Bold {
		t.Error("A should not be bold")
	}
	if !b.TextStyle.Bold {
		t.Error("B should be bold")
	}
	if c.TextStyle.Bold {
		t.Error("C should not be bold")
	}
	cyConfirmTestApprox(t, "message base size", a.TextSize, 15)
	cyConfirmTestAssertColor(t, "message color", a.Color, cyConfirmTestToken(Text2))
	// B 与 A 同一行，C 换行在下一行（Y 更大）。
	cyConfirmTestApprox(t, "A/B same line y", b.Position().Y, a.Position().Y)
	if c.Position().Y <= b.Position().Y {
		t.Errorf("C y = %v, want > B y = %v (line break)", c.Position().Y, b.Position().Y)
	}
	cyConfirmTestApprox(t, "line height", c.Position().Y-a.Position().Y, 15*1.75)
	for _, item := range ir.items {
		if strings.Contains(item.Text, "{b}") || strings.Contains(item.Text, "{br}") || strings.Contains(item.Text, "{/b}") {
			t.Errorf("literal markup leaked: %q", item.Text)
		}
	}
	if got := msg.plainText(); got != "AB\nC" {
		t.Errorf("plain text = %q, want %q", got, "AB\nC")
	}
	// 未闭合标记按普通文本处理，不 panic。
	d2 := NewCyConfirmDialog(CyConfirmDialogOptions{Title: "x", Message: "A{b未闭合", ShowConfirm: true, Width: 520, Padding: 28})
	cyConfirmTestHost(t, d2, fyne.NewSize(1920, 1080), true, nil)
	if got := d2.content.message.plainText(); got != "A{b未闭合" {
		t.Errorf("unclosed markup plain text = %q, want %q", got, "A{b未闭合")
	}
}

// TC-C32-07：IconTone:"err"、TipTone:"unknown"、ConfirmKind:"x" 构造：
// 回退为 danger / info / primary，记调试日志，不 panic。
func TestCyConfirmDialog_TC_C32_07(t *testing.T) {
	test.NewTempApp(t)
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(prev)

	d := NewCyConfirmDialog(CyConfirmDialogOptions{
		Title: "边界", IconTone: "err", Tip: "提示", TipTone: "unknown",
		ConfirmKind: "x", ShowConfirm: true, Width: 520, Padding: 28,
	})
	if d.iconTone != "danger" {
		t.Errorf("IconTone err -> %q, want danger", d.iconTone)
	}
	if d.tipTone != "info" {
		t.Errorf("TipTone unknown -> %q, want info", d.tipTone)
	}
	if d.confirmKind != "primary" {
		t.Errorf("ConfirmKind x -> %q, want primary", d.confirmKind)
	}
	// 默认值回退。
	if d.icon != "alert" || d.introTone != "default" || d.confirmText != "确认" || d.cancelText != "取消" {
		t.Errorf("defaults = icon %q introTone %q confirm %q cancel %q", d.icon, d.introTone, d.confirmText, d.cancelText)
	}
	cyConfirmTestHost(t, d, fyne.NewSize(1920, 1080), true, nil)
	if d.content.tipPanel == nil {
		t.Fatal("tip panel should still render with fallback info tone")
	}
	logs := buf.String()
	for _, want := range []string{"[C32]", `IconTone "err"`, `TipTone "unknown"`, `ConfirmKind "x"`} {
		if !strings.Contains(logs, want) {
			t.Errorf("log missing %q; got %q", want, logs)
		}
	}
}

// TC-C32-08：Width:300/900、Padding:10/50 构造：Width 钳制 480/640；Padding 钳制 20/32。
func TestCyConfirmDialog_TC_C32_08(t *testing.T) {
	test.NewTempApp(t)
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(prev)

	dSmall := NewCyConfirmDialog(CyConfirmDialogOptions{Title: "小", Width: 300, Padding: 10, ShowConfirm: true})
	if dSmall.width != 480 || dSmall.padding != 20 {
		t.Errorf("clamp low = width %v padding %v, want 480/20", dSmall.width, dSmall.padding)
	}
	cyConfirmTestApprox(t, "small MinSize width", dSmall.MinSize().Width, 480)
	dBig := NewCyConfirmDialog(CyConfirmDialogOptions{Title: "大", Width: 900, Padding: 50, ShowConfirm: true})
	if dBig.width != 640 || dBig.padding != 32 {
		t.Errorf("clamp high = width %v padding %v, want 640/32", dBig.width, dBig.padding)
	}
	cyConfirmTestApprox(t, "big MinSize width", dBig.MinSize().Width, 640)
	dDef := NewCyConfirmDialog(CyConfirmDialogOptions{Title: "默认", ShowConfirm: true})
	if dDef.width != 520 || dDef.padding != 28 {
		t.Errorf("defaults = width %v padding %v, want 520/28", dDef.width, dDef.padding)
	}
	logs := buf.String()
	if !strings.Contains(logs, "[C32]") || !strings.Contains(logs, "Width=300") || !strings.Contains(logs, "Padding=50") {
		t.Errorf("expected clamp logs, got %q", logs)
	}
}

// TC-C32-09：弹窗挂载于 C30，点击弹窗内空白：底板吞点击，不触发宿主遮罩 OnDismiss。
func TestCyConfirmDialog_TC_C32_09(t *testing.T) {
	test.NewTempApp(t)
	dismissed := 0
	d := NewCyConfirmDialog(CyConfirmDialogOptions{
		Icon: "alert", IconTone: "danger", Title: "确认拦截该打印任务？",
		Message: "拦截后该任务将移入「已拦截」记录。", ConfirmText: "确认拦截", ConfirmKind: "danger",
		CancelText: "取消", ShowConfirm: true, Width: 520, Padding: 28,
	})
	h := NewCyOverlayHost(CyOverlayHostOptions{})
	h.Show(OverlayLayer{
		ID: "confirm", Z: ZModalConfirm, Mask: true, MaskClosable: true, Content: d,
		OnDismiss: func() { dismissed++ },
	})
	root := container.NewStack(h.viewObject())
	w := test.NewWindow(root)
	defer w.Close()
	w.Resize(fyne.NewSize(1000, 800))
	// 点击居中弹窗内空白区域 → 不触发遮罩关闭。
	test.TapCanvas(w.Canvas(), fyne.NewPos(500, 400))
	if dismissed != 0 {
		t.Errorf("OnDismiss calls = %d, want 0 when tapping dialog blank area", dismissed)
	}
	if _, ok := fyne.CanvasObject(d.surface).(fyne.Tappable); !ok {
		t.Fatal("cyModalSurface must implement fyne.Tappable")
	}
	// 点击弹窗外遮罩 → 触发 OnDismiss。
	test.TapCanvas(w.Canvas(), fyne.NewPos(5, 5))
	if dismissed != 1 {
		t.Errorf("OnDismiss calls after mask tap = %d, want 1", dismissed)
	}
}

// TC-C32-10：ShowConfirm:false 且 Rows/Message 为空：不 panic；仅图标块 + 标题 + 单按钮，
// 间距按规则收紧无重叠。
func TestCyConfirmDialog_TC_C32_10(t *testing.T) {
	for _, tc := range []struct {
		name   string
		screen fyne.Size
	}{
		{"wide_1920x1080", fyne.NewSize(1920, 1080)},
		{"compact_1366x768", fyne.NewSize(1366, 768)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			d := NewCyConfirmDialog(CyConfirmDialogOptions{
				Icon: "alert", IconTone: "danger", Title: "无法进入无人值守模式",
				ShowConfirm: false, CancelText: "知道了", Width: 520, Padding: 28,
			})
			cyConfirmTestHost(t, d, tc.screen, true, nil)
			body := d.content
			if body.hasDesc || body.descScroll != nil || body.introPanel != nil || body.message != nil || body.rowsBox != nil {
				t.Error("desc sections should be omitted when Intro/Message/Rows are empty")
			}
			if body.hasTip || body.tipPanel != nil {
				t.Error("tip section should be omitted when Tip empty")
			}
			if len(body.actions.buttons) != 1 {
				t.Fatalf("buttons = %d, want 1", len(body.actions.buttons))
			}
			// 图标块 0..58，标题 76..76+titleH，按钮贴底，间距 26 无重叠。
			cyConfirmTestApprox(t, "icon y", body.iconBlock.Position().Y, 0)
			iconBottom := body.iconBlock.Position().Y + body.iconBlock.Size().Height
			cyConfirmTestApprox(t, "icon bottom", iconBottom, 58)
			titleTop := body.title.Position().Y
			cyConfirmTestApprox(t, "title top", titleTop, 76)
			if titleTop < iconBottom {
				t.Errorf("title overlaps icon block: title y=%v icon bottom=%v", titleTop, iconBottom)
			}
			titleBottom := titleTop + body.title.Size().Height
			actionsTop := body.actions.Position().Y
			if actionsTop < titleBottom {
				t.Errorf("actions overlap title: actions y=%v title bottom=%v", actionsTop, titleBottom)
			}
			cyConfirmTestApprox(t, "actions gap", actionsTop-titleBottom, 26)
			cyConfirmTestApprox(t, "actions bottom", actionsTop+body.actions.Size().Height, body.Size().Height)
			// 弹层高度 = 内容高 + 上下内边距；内容高 = 58 + 18 + 标题 + 26 + 54。
			wantContentH := 58 + 18 + body.titleH + 26 + 54
			cyConfirmTestApprox(t, "content height", body.Size().Height, wantContentH)
			cyConfirmTestApprox(t, "dialog height", d.Size().Height, wantContentH+2*28)
			// 唯一按钮通栏。
			btn := body.actions.buttons[0]
			cyConfirmTestApprox(t, "button width", btn.Size().Width, 520-2*28)
		})
	}
}
