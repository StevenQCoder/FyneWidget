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

// ---------------- 测试辅助 ----------------

type cyDialogTestTheme struct {
	fyne.Theme
	bp Breakpoint
}

func (t cyDialogTestTheme) Breakpoint() Breakpoint { return t.bp }
func (t cyDialogTestTheme) Compact() bool          { return t.bp == BPCompact }

func cyDialogTestUseBreakpoint(t *testing.T, bp Breakpoint) {
	t.Helper()
	test.ApplyTheme(t, cyDialogTestTheme{Theme: test.Theme(), bp: bp})
}

func cyDialogTestBox(w, h float32) *canvas.Rectangle {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(w, h))
	return r
}

func cyDialogTestNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func cyDialogTestAssertColor(t *testing.T, name string, got color.Color, want color.NRGBA) {
	t.Helper()
	if n := cyDialogTestNRGBA(got); n != want {
		t.Errorf("%s = %+v, want %+v", name, n, want)
	}
}

func cyDialogTestApprox(t *testing.T, name string, got, want float32) {
	t.Helper()
	if diff := got - want; diff > 0.01 || diff < -0.01 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func cyDialogTestNRGBAOfToken(tok Token) color.NRGBA {
	return cyDialogTestNRGBA(TokenColor(tok))
}

// cyDialogTestHost 把对话框挂载到 C30 宿主并布局到指定屏幕尺寸。
func cyDialogTestHost(t *testing.T, content fyne.CanvasObject, screen fyne.Size) *CyOverlayHost {
	t.Helper()
	h := NewCyOverlayHost(CyOverlayHostOptions{})
	h.Show(OverlayLayer{
		ID: "dlg", Z: ZCheckDetail, Mask: true, MaskClosable: false, Content: content,
	})
	h.Resize(screen)
	return h
}

func cyDialogTestScreens() []struct {
	name   string
	bp     Breakpoint
	screen fyne.Size
} {
	return []struct {
		name   string
		bp     Breakpoint
		screen fyne.Size
	}{
		{"wide_1920x1080", BPWide, fyne.NewSize(1920, 1080)},
		{"compact_1366x768", BPCompact, fyne.NewSize(1366, 768)},
	}
}

// TC-C31-01：Title/Subtitle/Width:980/Height:0/Body/Footer 布局于 1920×1080 与 1366×768：
// 宽 980；头部高随标题+副标题；主体填中间；底部贴底；总高 ≤0.94×屏高。
func TestCyDialog_TC_C31_01(t *testing.T) {
	for _, tc := range cyDialogTestScreens() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDialogTestUseBreakpoint(t, tc.bp)

			body := cyDialogTestBox(600, 500)
			footer := container.NewHBox(
				NewCyButton(CyButtonOptions{Text: "重新自检", Kind: "ghost", Size: "touch"}),
				NewCyButton(CyButtonOptions{Text: "完成自检，进入控制台", Kind: "primary", Size: "touch"}),
			)
			d := NewCyDialog(CyDialogOptions{
				Title:          "登录自检",
				Subtitle:       "创盈云枢 · 云印控制台 · 登录后必须执行的启动自检",
				Width:          980,
				Height:         0,
				MaxHeightRatio: 0.94,
				HeaderGradient: true,
				ShowHeader:     true,
				ShowClose:      true,
				CloseEnabled:   true,
				MaskClosable:   true,
				Body:           body,
				BodyScroll:     true,
				BodyPadding:    [4]float32{12, 16, 14, 16},
				Footer:         footer,
				FooterAlign:    "between",
			})
			cyDialogTestHost(t, d, tc.screen)

			if d.Size().Width != 980 {
				t.Fatalf("dialog width = %v, want 980", d.Size().Width)
			}
			maxH := tc.screen.Height * 0.94
			if d.Size().Height > maxH+0.01 {
				t.Errorf("dialog height = %v, want <= %v", d.Size().Height, maxH)
			}
			r := d.rend
			if r == nil || r.header == nil || r.footer == nil {
				t.Fatalf("renderer parts missing: %+v", r)
			}
			headerH := r.header.MinSize().Height
			footerH := r.footer.MinSize().Height
			wantTitleSize := float32(19)
			if tc.bp == BPCompact {
				wantTitleSize = 18
			}
			hr := r.header.rend
			if hr == nil {
				t.Fatal("header renderer not created")
			}
			if hr.title.TextSize != wantTitleSize {
				t.Errorf("title font size = %v, want %v", hr.title.TextSize, wantTitleSize)
			}
			if hr.title.Text != "登录自检" || hr.subtitle == nil || hr.subtitle.Text == "" {
				t.Errorf("header texts not rendered: title=%q subtitle=%v", hr.title.Text, hr.subtitle)
			}
			cyDialogTestAssertColor(t, "subtitle color", hr.subtitle.Color, cyDialogTestNRGBAOfToken(Text3))
			cyDialogTestAssertColor(t, "title color", hr.title.Color, cyDialogTestNRGBAOfToken(Text))

			// 头部置顶、底部贴底、主体填满中间。
			cyDialogTestApprox(t, "header.y", r.header.Position().Y, 0)
			cyDialogTestApprox(t, "header.height", r.header.Size().Height, headerH)
			cyDialogTestApprox(t, "footer.y", r.footer.Position().Y, d.Size().Height-footerH)
			cyDialogTestApprox(t, "footer.height", r.footer.Size().Height, footerH)
			cyDialogTestApprox(t, "body.y", r.body.Position().Y, headerH)
			cyDialogTestApprox(t, "body.height", r.body.Size().Height, d.Size().Height-headerH-footerH)
			if r.body.Position().Y+r.body.Size().Height > r.footer.Position().Y+0.01 {
				t.Errorf("body overlaps footer: body bottom=%v footer y=%v", r.body.Position().Y+r.body.Size().Height, r.footer.Position().Y)
			}
			// 头部高随标题 + 副标题：至少包含两段文本高度与上下内边距。
			textH := hr.header.titleH + cyDialogTitleSubtitleGap + hr.header.subtitleH
			minHeaderH := textH + 2*cyDialogHeaderPadV
			if headerH < minHeaderH-0.01 {
				t.Errorf("header height = %v, want >= %v (title + subtitle + padding)", headerH, minHeaderH)
			}
			// 底部最小高 44 + 上下内边距 12。
			if footerH < 44+2*12-0.01 {
				t.Errorf("footer height = %v, want >= %v", footerH, float32(44+2*12))
			}
		})
	}
}

// TC-C31-02：CloseEnabled:false, ShowClose:true 布局并调用 Close()：
// 不绘制 X；Close() 不调用 OnClose。
func TestCyDialog_TC_C31_02(t *testing.T) {
	test.NewTempApp(t)
	calls := 0
	d := NewCyDialog(CyDialogOptions{
		Title: "登录自检", Width: 520, ShowHeader: true, ShowClose: true, CloseEnabled: false,
		Body: cyDialogTestBox(200, 100), BodyScroll: true,
		OnClose: func() { calls++ },
	})
	cyDialogTestHost(t, d, fyne.NewSize(1920, 1080))
	if btn := d.rend.closeButton(); btn != nil {
		t.Fatal("close button should not be rendered when CloseEnabled=false")
	}
	// 头部其余内容仍渲染，但对象树中不应出现关闭按钮。
	if d.rend.header == nil {
		t.Fatal("header should still be rendered")
	}
	for _, o := range d.rend.header.rend.Objects() {
		if _, ok := o.(*cyDialogCloseButton); ok {
			t.Fatal("header objects contain close button when CloseEnabled=false")
		}
	}
	d.Close()
	if calls != 0 {
		t.Errorf("OnClose calls = %d, want 0", calls)
	}
}

// TC-C31-03：CloseEnabled:false 切换为 true 并重绘：X 出现；Close() 调用 OnClose 一次；
// 不自行从宿主移除。
func TestCyDialog_TC_C31_03(t *testing.T) {
	test.NewTempApp(t)
	calls := 0
	d := NewCyDialog(CyDialogOptions{
		Title: "登录自检", Width: 520, ShowHeader: true, ShowClose: true, CloseEnabled: false,
		Body: cyDialogTestBox(200, 100), BodyScroll: true,
		OnClose: func() { calls++ },
	})
	h := cyDialogTestHost(t, d, fyne.NewSize(1366, 768))
	if d.rend.closeButton() != nil {
		t.Fatal("close button should be hidden before enabling")
	}
	// 同一实例切换 CloseEnabled=true 并重绘（无公开 setter，同包直接改状态并 Refresh）。
	d.closeEnabled = true
	d.Refresh()
	if d.rend.closeButton() == nil {
		t.Fatal("close button should appear after CloseEnabled=true + Refresh")
	}
	d.Close()
	if calls != 1 {
		t.Errorf("OnClose calls = %d, want 1", calls)
	}
	if !h.IsOpen("dlg") {
		t.Error("dialog must not remove itself from host")
	}
}

// TC-C31-04：CloseEnabled:true 点击 X：OnClose 调用一次；关闭按钮 44×44 且具备读屏标签。
func TestCyDialog_TC_C31_04(t *testing.T) {
	test.NewTempApp(t)
	calls := 0
	d := NewCyDialog(CyDialogOptions{
		Title: "打印任务 · 完整详细信息", Subtitle: "发货单号 · 客户名称", Width: 900, ShowHeader: true,
		ShowClose: true, CloseEnabled: true, Body: cyDialogTestBox(400, 200), BodyScroll: true,
		OnClose: func() { calls++ },
	})
	cyDialogTestHost(t, d, fyne.NewSize(1920, 1080))
	btn := d.rend.closeButton()
	if btn == nil {
		t.Fatal("close button not rendered")
	}
	if m := btn.MinSize(); m.Width != 44 || m.Height != 44 {
		t.Errorf("close button MinSize = %v, want 44x44", m)
	}
	if l := btn.AccessibilityLabel(); l == "" || l != cyDialogCloseA11yLabel {
		t.Errorf("close button a11y label = %q, want %q", l, cyDialogCloseA11yLabel)
	}
	if btn.AccessibilityRole() != fyne.AccessibleRoleButton {
		t.Errorf("close button a11y role = %v, want button", btn.AccessibilityRole())
	}
	test.Tap(btn)
	if calls != 1 {
		t.Errorf("OnClose calls = %d, want 1", calls)
	}

	// 关闭按钮视觉：44×44 surface2 底、1px border、圆角 9、X 图标 19 text2。
	cr := btn.rend
	if cr == nil {
		t.Fatal("close button renderer not created")
	}
	cyDialogTestApprox(t, "close icon size", cr.icon.size, 19)
	if cr.icon.name != "x" {
		t.Errorf("close icon name = %q, want x", cr.icon.name)
	}
	cyDialogTestAssertColor(t, "close icon color", cr.icon.color, cyDialogTestNRGBAOfToken(Text2))
	cyDialogTestAssertColor(t, "close bg", cr.bg.FillColor, cyDialogTestNRGBAOfToken(Surface2))
	cyDialogTestAssertColor(t, "close border", cr.bg.StrokeColor, cyDialogTestNRGBAOfToken(Border))
	cyDialogTestApprox(t, "close radius", cr.bg.CornerRadius, 9)
	cyDialogTestApprox(t, "close stroke width", cr.bg.StrokeWidth, 1)
}

// TC-C31-05：Height:760, BodyScroll:false 布局于 1366×768：固定高（宿主钳制则按 MaxHeightRatio）；
// 头部与底部固定、主体伸缩且不包滚动。
func TestCyDialog_TC_C31_05(t *testing.T) {
	for _, tc := range []struct {
		name   string
		screen fyne.Size
	}{
		{"wide_1920x1080", fyne.NewSize(1920, 1080)},
		{"compact_1366x768", fyne.NewSize(1366, 768)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			if tc.screen.Width <= 1366 {
				cyDialogTestUseBreakpoint(t, BPCompact)
			}
			d := NewCyDialog(CyDialogOptions{
				Title: "应用程序完整说明文档", Width: 1120, Height: 760, MaxHeightRatio: 0.88,
				ShowHeader: true, ShowClose: true, CloseEnabled: true, HeaderGradient: true,
				Body: cyDialogTestBox(500, 300), BodyScroll: false,
				Footer: container.NewHBox(NewCyButton(CyButtonOptions{Text: "关闭", Kind: "ghost", Size: "touch"})),
			})
			// MinSize：Height>0 时高恒为 760，宽为 Width。
			if ms := d.MinSize(); ms.Width != 1120 || ms.Height != 760 {
				t.Errorf("MinSize = %v, want 1120x760", ms)
			}
			cyDialogTestHost(t, d, tc.screen)

			wantH := float32(760)
			hostMax := tc.screen.Height * 0.94
			clamped := false
			if wantH > hostMax {
				wantH = hostMax
				clamped = true
			}
			cyDialogTestApprox(t, "dialog height", d.Size().Height, wantH)
			cyDialogTestApprox(t, "dialog width", d.Size().Width, 1120)
			r := d.rend
			if r.scroll != nil {
				t.Error("BodyScroll=false should not wrap body in scroll")
			}
			if r.header == nil || r.footer == nil {
				t.Fatal("header/footer should be rendered")
			}
			headerH := r.header.MinSize().Height
			footerH := r.footer.MinSize().Height
			cyDialogTestApprox(t, "header.y", r.header.Position().Y, 0)
			cyDialogTestApprox(t, "header.height", r.header.Size().Height, headerH)
			cyDialogTestApprox(t, "footer.y", r.footer.Position().Y, wantH-footerH)
			cyDialogTestApprox(t, "footer.height", r.footer.Size().Height, footerH)
			// 主体伸缩：填满头部与底部之间剩余空间，且非滚动。
			cyDialogTestApprox(t, "body.y", r.body.Position().Y, headerH)
			cyDialogTestApprox(t, "body.height", r.body.Size().Height, wantH-headerH-footerH)
			_ = clamped
		})
	}
}

// TC-C31-06：BodyScroll:true, Height:0 且主体最小高 2000 布局于 1080/768 高屏幕：
// 弹层总高被钳至 0.94×屏高；主体出现垂直滚动，头部与底部始终可见。
func TestCyDialog_TC_C31_06(t *testing.T) {
	for _, tc := range []struct {
		name   string
		screen fyne.Size
		bp     Breakpoint
	}{
		{"wide_1920x1080", fyne.NewSize(1920, 1080), BPWide},
		{"compact_1366x768", fyne.NewSize(1366, 768), BPCompact},
	} {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDialogTestUseBreakpoint(t, tc.bp)
			body := cyDialogTestBox(400, 2000)
			d := NewCyDialog(CyDialogOptions{
				Title: "打印任务 · 完整详细信息", Subtitle: "发货单号 · 客户名称", Width: 900,
				ShowHeader: true, ShowClose: true, CloseEnabled: true, HeaderGradient: true,
				Body: body, BodyScroll: true, BodyPadding: [4]float32{0, 0, 0, 0},
				Footer: container.NewHBox(NewCyButton(CyButtonOptions{Text: "关闭", Kind: "ghost", Size: "touch"})),
			})
			if ms := d.MinSize(); ms.Height < 2000 {
				t.Fatalf("natural MinSize height = %v, want >= 2000", ms.Height)
			}
			cyDialogTestHost(t, d, tc.screen)

			wantH := tc.screen.Height * 0.94
			cyDialogTestApprox(t, "dialog height", d.Size().Height, wantH)
			cyDialogTestApprox(t, "dialog width", d.Size().Width, 900)
			r := d.rend
			if r.scroll == nil {
				t.Fatal("BodyScroll=true should wrap body in vertical scroll")
			}
			if r.scroll.Direction != container.ScrollVerticalOnly {
				t.Errorf("scroll direction = %v, want vertical only", r.scroll.Direction)
			}
			// 滚动视口小于主体内容高度 → 可滚动。
			if r.scroll.Size().Height >= 2000 {
				t.Errorf("scroll viewport height = %v, want < 2000", r.scroll.Size().Height)
			}
			if body.Size().Height != 2000 {
				t.Errorf("body content height = %v, want 2000", body.Size().Height)
			}
			// 头部固定顶部、底部固定贴底，两者始终可见（位于弹层范围内）。
			if r.header.Position().Y != 0 {
				t.Errorf("header y = %v, want 0", r.header.Position().Y)
			}
			headerH := r.header.MinSize().Height
			footerH := r.footer.MinSize().Height
			cyDialogTestApprox(t, "header.height", r.header.Size().Height, headerH)
			cyDialogTestApprox(t, "footer.y", r.footer.Position().Y, wantH-footerH)
			if r.footer.Position().Y+r.footer.Size().Height > wantH+0.01 {
				t.Errorf("footer bottom %v exceeds dialog height %v", r.footer.Position().Y+r.footer.Size().Height, wantH)
			}
			// 滚动区高度 = 弹层高 - 头部 - 底部。
			cyDialogTestApprox(t, "body.height", r.body.Size().Height, wantH-headerH-footerH)
		})
	}
}

// TC-C31-07：Footer:nil 布局：不绘制底部动作区；主体占满至底部内边距。
func TestCyDialog_TC_C31_07(t *testing.T) {
	test.NewTempApp(t)
	d := NewCyDialog(CyDialogOptions{
		Title: "详情", Width: 900, ShowHeader: true, ShowClose: true, CloseEnabled: true,
		Body: cyDialogTestBox(400, 260), BodyScroll: true, BodyPadding: [4]float32{0, 0, 12, 0},
		Footer: nil,
	})
	cyDialogTestHost(t, d, fyne.NewSize(1920, 1080))
	r := d.rend
	if r.footer != nil {
		t.Fatal("footer should not be rendered when Footer=nil")
	}
	if r.header == nil {
		t.Fatal("header should be rendered")
	}
	headerH := r.header.MinSize().Height
	cyDialogTestApprox(t, "body.y", r.body.Position().Y, headerH)
	// 主体占满至弹层底部（含底部内边距 12）。
	cyDialogTestApprox(t, "body.bottom", r.body.Position().Y+r.body.Size().Height, d.Size().Height)
	if r.scroll == nil {
		t.Fatal("scroll missing")
	}
	cyDialogTestApprox(t, "scroll.height", r.scroll.Size().Height, d.Size().Height-headerH-12)
}

// TC-C31-08：ShowHeader:false 布局：不绘制头部（含标题/副标题/关闭按钮）；主体自顶部开始。
func TestCyDialog_TC_C31_08(t *testing.T) {
	test.NewTempApp(t)
	d := NewCyDialog(CyDialogOptions{
		Title: "自定义内容", Subtitle: "不应出现", Width: 520, ShowHeader: false,
		ShowClose: true, CloseEnabled: true, Body: cyDialogTestBox(300, 180), BodyScroll: true,
	})
	cyDialogTestHost(t, d, fyne.NewSize(1920, 1080))
	r := d.rend
	if r.header != nil || r.closeButton() != nil {
		t.Fatal("header (incl. title/subtitle/close) should not be rendered when ShowHeader=false")
	}
	cyDialogTestApprox(t, "body.y", r.body.Position().Y, 0)
	cyDialogTestApprox(t, "body.height", r.body.Size().Height, d.Size().Height)
}

// TC-C31-09：Width:100/5000、MaxHeightRatio:0.5/0.99 构造：钳制 360/1200、0.8/0.96，记日志不 panic。
func TestCyDialog_TC_C31_09(t *testing.T) {
	test.NewTempApp(t)
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(prev)

	dLow := NewCyDialog(CyDialogOptions{Title: "a", Width: 100, MaxHeightRatio: 0.5, Body: cyDialogTestBox(10, 10)})
	if dLow.width != 360 {
		t.Errorf("Width 100 -> %v, want 360", dLow.width)
	}
	if dLow.maxHeightRatio != 0.8 {
		t.Errorf("MaxHeightRatio 0.5 -> %v, want 0.8", dLow.maxHeightRatio)
	}
	dHigh := NewCyDialog(CyDialogOptions{Title: "b", Width: 5000, MaxHeightRatio: 0.99, Body: cyDialogTestBox(10, 10)})
	if dHigh.width != 1200 {
		t.Errorf("Width 5000 -> %v, want 1200", dHigh.width)
	}
	if dHigh.maxHeightRatio != 0.96 {
		t.Errorf("MaxHeightRatio 0.99 -> %v, want 0.96", dHigh.maxHeightRatio)
	}
	if ms := dLow.MinSize(); ms.Width != 360 {
		t.Errorf("MinSize width = %v, want 360", ms.Width)
	}
	if ms := dHigh.MinSize(); ms.Width != 1200 {
		t.Errorf("MinSize width = %v, want 1200", ms.Width)
	}
	// 默认值：Width 520、MaxHeightRatio 0.94、FooterAlign end。
	dDef := NewCyDialog(CyDialogOptions{Title: "c", Body: cyDialogTestBox(10, 10)})
	if dDef.width != 520 || dDef.maxHeightRatio != 0.94 || dDef.footerAlign != "end" {
		t.Errorf("defaults = width %v ratio %v align %q, want 520/0.94/end", dDef.width, dDef.maxHeightRatio, dDef.footerAlign)
	}
	// 未知 FooterAlign 回退 end 并记日志；BodyPadding 钳制 0–24。
	dBad := NewCyDialog(CyDialogOptions{
		Title: "d", FooterAlign: "left", BodyPadding: [4]float32{30, -5, 24, 100}, Body: cyDialogTestBox(10, 10),
	})
	if dBad.footerAlign != "end" {
		t.Errorf("unknown FooterAlign -> %q, want end", dBad.footerAlign)
	}
	if dBad.bodyPadding != [4]float32{24, 0, 24, 24} {
		t.Errorf("BodyPadding clamp = %v, want {24,0,24,24}", dBad.bodyPadding)
	}
	logs := buf.String()
	if !strings.Contains(logs, "[C31]") {
		t.Errorf("expected [C31] debug logs, got %q", logs)
	}
	if !strings.Contains(logs, "Width=100") || !strings.Contains(logs, "MaxHeightRatio=0.99") {
		t.Errorf("expected clamp logs for Width/MaxHeightRatio, got %q", logs)
	}
}

// TC-C31-10：弹层挂载于 C30，点击弹窗内空白：底板吞点击，不触发宿主遮罩 OnDismiss。
func TestCyDialog_TC_C31_10(t *testing.T) {
	test.NewTempApp(t)
	dismissed := 0
	d := NewCyDialog(CyDialogOptions{
		Title: "确认", Width: 520, ShowHeader: true, ShowClose: true, CloseEnabled: true,
		HeaderGradient: true, Body: cyDialogTestBox(200, 120), BodyScroll: true,
	})
	h := NewCyOverlayHost(CyOverlayHostOptions{})
	h.Show(OverlayLayer{
		ID: "dlg", Z: ZDialog, Mask: true, MaskClosable: true, Content: d,
		OnDismiss: func() { dismissed++ },
	})
	root := container.NewStack(h.viewObject())
	w := test.NewWindow(root)
	defer w.Close()
	w.Resize(fyne.NewSize(1000, 800))
	// 弹窗居中：点击窗口中心（弹窗内空白）不得触发遮罩关闭。
	test.TapCanvas(w.Canvas(), fyne.NewPos(500, 400))
	if dismissed != 0 {
		t.Errorf("OnDismiss calls = %d, want 0 when tapping dialog blank area", dismissed)
	}
	if _, ok := fyne.CanvasObject(d.rend.surface).(fyne.Tappable); !ok {
		t.Error("cyDialogSurface must implement fyne.Tappable")
	}
	// 点击弹窗外遮罩应触发 OnDismiss。
	test.TapCanvas(w.Canvas(), fyne.NewPos(5, 5))
	if dismissed != 1 {
		t.Errorf("OnDismiss calls after mask tap = %d, want 1", dismissed)
	}
}

// 补充：SetTitle/SetSubtitle/SetBody/SetFooter 更新并重排；HeaderGradient 头部使用浅蓝渐变 + 底边框。
func TestCyDialog_SettersAndGradient(t *testing.T) {
	test.NewTempApp(t)
	body1 := cyDialogTestBox(200, 100)
	body2 := cyDialogTestBox(200, 150)
	footer := container.NewHBox(NewCyButton(CyButtonOptions{Text: "__footer__", Kind: "ghost", Size: "touch"}))
	d := NewCyDialog(CyDialogOptions{
		Title: "旧标题", Subtitle: "旧副标题", Width: 520, HeaderGradient: true, ShowHeader: true,
		ShowClose: true, CloseEnabled: true, Body: body1, BodyScroll: true, FooterAlign: "end",
	})
	cyDialogTestHost(t, d, fyne.NewSize(1920, 1080))
	hdr := d.rend.header.rend
	if _, ok := hdr.bg.(*canvas.LinearGradient); !ok {
		t.Errorf("HeaderGradient=true bg type = %T, want *canvas.LinearGradient", hdr.bg)
	}
	grad, _ := hdr.bg.(*canvas.LinearGradient)
	if grad != nil {
		cyDialogTestAssertColor(t, "gradient start", grad.StartColor, color.NRGBA{R: 0xf5, G: 0xf9, B: 0xff, A: 0xff})
		cyDialogTestAssertColor(t, "gradient end", grad.EndColor, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
	}

	d.SetTitle("新标题")
	if got := d.rend.header.title; got != "新标题" {
		t.Errorf("title after SetTitle = %q, want 新标题", got)
	}
	d.SetSubtitle("新副标题")
	if got := d.rend.header.subtitle; got != "新副标题" {
		t.Errorf("subtitle after SetSubtitle = %q, want 新副标题", got)
	}
	beforeMin := d.MinSize().Height
	d.SetBody(body2)
	if d.rend.body == nil {
		t.Fatal("body missing after SetBody")
	}
	if afterMin := d.MinSize().Height; afterMin <= beforeMin {
		t.Errorf("natural MinSize height after larger SetBody = %v, want > %v", afterMin, beforeMin)
	}
	if d.rend.footer != nil {
		t.Errorf("footer = %v, want nil before SetFooter", d.rend.footer)
	}
	d.SetFooter(footer)
	if d.rend.footer == nil {
		t.Fatal("footer should appear after SetFooter(non-nil)")
	}
	// FooterAlign "end" 时 footer 内容右对齐。
	test.WidgetRenderer(d.rend.footer)
	fr := d.rend.footer.rend
	if fr == nil {
		t.Fatal("footer renderer missing")
	}
	contentW := d.rend.footer.contentW
	if x := d.rend.footer.content.Position().X; x < d.Size().Width-20-contentW-0.01 {
		t.Errorf("footer content x = %v, want right aligned (>= %v)", x, d.Size().Width-20-contentW)
	}
	// Footer=nil 再隐藏。
	d.SetFooter(nil)
	if d.rend.footer != nil {
		t.Error("footer should hide after SetFooter(nil)")
	}
	// Close 回调为 nil 时安全忽略。
	d2 := NewCyDialog(CyDialogOptions{Title: "x", CloseEnabled: true, ShowHeader: true, ShowClose: true, Body: cyDialogTestBox(10, 10)})
	d2.Close()
	// ShowClose=false 不绘制 X。
	d3 := NewCyDialog(CyDialogOptions{Title: "x", ShowHeader: true, ShowClose: false, CloseEnabled: true, Body: cyDialogTestBox(10, 10)})
	test.WidgetRenderer(d3)
	if d3.rend.closeButton() != nil {
		t.Error("close button should not render when ShowClose=false")
	}
}
