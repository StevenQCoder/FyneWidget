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
	"fyne.io/fyne/v2/widget"
)

// ---------------- B01 测试辅助 ----------------

func b01TestNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func b01TestAssertColor(t *testing.T, name string, got color.Color, want color.Color) {
	t.Helper()
	if g, w := b01TestNRGBA(got), b01TestNRGBA(want); g != w {
		t.Errorf("%s color = %+v, want %+v", name, g, w)
	}
}

func b01TestApprox(t *testing.T, name string, got, want float32) {
	t.Helper()
	if diff := got - want; diff > 0.01 || diff < -0.01 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func b01TestScreens() []struct {
	name string
	size fyne.Size
} {
	return []struct {
		name string
		size fyne.Size
	}{
		{"1920x1080", fyne.NewSize(1920, 1080)},
		{"1366x768", fyne.NewSize(1366, 768)},
	}
}

func b01TestMount(t *testing.T, obj fyne.CanvasObject, size fyne.Size) fyne.Window {
	t.Helper()
	w := test.NewWindow(obj)
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(size)
	return w
}

func b01TestRootRenderer(t *testing.T, v *B01LoginView) *b01LoginRenderer {
	t.Helper()
	r, ok := test.WidgetRenderer(v).(*b01LoginRenderer)
	if !ok {
		t.Fatalf("B01 root renderer = %T, want *b01LoginRenderer", test.WidgetRenderer(v))
	}
	return r
}

func b01TestPanelRenderer(t *testing.T, p *b01LoginPanel) *b01LoginPanelRenderer {
	t.Helper()
	r, ok := test.WidgetRenderer(p).(*b01LoginPanelRenderer)
	if !ok {
		t.Fatalf("B01 panel renderer = %T, want *b01LoginPanelRenderer", test.WidgetRenderer(p))
	}
	return r
}

func b01TestBrandRenderer(t *testing.T, b *b01Brand) *b01BrandRenderer {
	t.Helper()
	r, ok := test.WidgetRenderer(b).(*b01BrandRenderer)
	if !ok {
		t.Fatalf("B01 brand renderer = %T, want *b01BrandRenderer", test.WidgetRenderer(b))
	}
	return r
}

func b01TestBodyRenderer(t *testing.T, b *b01Body) *b01BodyRenderer {
	t.Helper()
	r, ok := test.WidgetRenderer(b).(*b01BodyRenderer)
	if !ok {
		t.Fatalf("B01 body renderer = %T, want *b01BodyRenderer", test.WidgetRenderer(b))
	}
	return r
}

func b01TestQrFrameRenderer(t *testing.T, f *b01QrFrame) *b01QrFrameRenderer {
	t.Helper()
	r, ok := test.WidgetRenderer(f).(*b01QrFrameRenderer)
	if !ok {
		t.Fatalf("B01 qr frame renderer = %T, want *b01QrFrameRenderer", test.WidgetRenderer(f))
	}
	return r
}

func b01TestFooterRenderer(t *testing.T, f *b01Footer) *b01FooterRenderer {
	t.Helper()
	r, ok := test.WidgetRenderer(f).(*b01FooterRenderer)
	if !ok {
		t.Fatalf("B01 footer renderer = %T, want *b01FooterRenderer", test.WidgetRenderer(f))
	}
	return r
}

func b01TestMethodRenderer(t *testing.T, m *b01MethodRow) *b01MethodRowRenderer {
	t.Helper()
	r, ok := test.WidgetRenderer(m).(*b01MethodRowRenderer)
	if !ok {
		t.Fatalf("B01 method renderer = %T, want *b01MethodRowRenderer", test.WidgetRenderer(m))
	}
	return r
}

func b01TestTipRenderer(t *testing.T, p *b01TipRow) *b01TipRowRenderer {
	t.Helper()
	r, ok := test.WidgetRenderer(p).(*b01TipRowRenderer)
	if !ok {
		t.Fatalf("B01 tip renderer = %T, want *b01TipRowRenderer", test.WidgetRenderer(p))
	}
	return r
}

func b01TestDividerRowRenderer(t *testing.T, d *b01DividerRow) *b01DividerRowRenderer {
	t.Helper()
	r, ok := test.WidgetRenderer(d).(*b01DividerRowRenderer)
	if !ok {
		t.Fatalf("B01 divider row renderer = %T, want *b01DividerRowRenderer", test.WidgetRenderer(d))
	}
	return r
}

// b01TestWalk 递归遍历组件树（跳过已访问对象，防止共享/循环引用）。
func b01TestWalk(obj fyne.CanvasObject, seen map[fyne.CanvasObject]bool, depth int, visit func(fyne.CanvasObject)) {
	if obj == nil || seen[obj] || depth > 64 {
		return
	}
	seen[obj] = true
	visit(obj)
	w, ok := obj.(fyne.Widget)
	if !ok {
		return
	}
	r := test.WidgetRenderer(w)
	if r == nil {
		return
	}
	for _, child := range r.Objects() {
		b01TestWalk(child, seen, depth+1, visit)
	}
}

func b01TestCollectTextsAndInputs(root fyne.CanvasObject) (texts map[string]int, inputs []string) {
	texts = make(map[string]int)
	seen := make(map[fyne.CanvasObject]bool)
	b01TestWalk(root, seen, 0, func(o fyne.CanvasObject) {
		switch v := o.(type) {
		case *canvas.Text:
			if v.Text != "" {
				texts[v.Text]++
			}
		case *widget.Entry:
			inputs = append(inputs, "*widget.Entry")
		case *CyInput:
			inputs = append(inputs, "*CyInput")
		case *CyForm:
			inputs = append(inputs, "*CyForm")
		case *CySelect:
			inputs = append(inputs, "*CySelect")
		}
	})
	return
}

var b01TestFixedCopy = []string{
	"创盈云枢 · 云印控制台",
	`Ubuntu · 15.6" 触摸终端 · 企业微信身份认证`,
	"企业微信扫码登录",
	"唯一登录方式",
	"请打开企业微信「扫一扫」，扫描上方二维码完成身份认证",
	"本终端仅支持企业微信扫码登录，不提供账号密码等其他登录方式。",
	"DEMO 演示",
	"直接进入",
	"演示环境可跳过扫码，直接进入单屏控制台",
	"创盈云枢 · 打印管理终端 | 未登录状态下不可查看任务与设备数据",
}

func b01TestAssertFixedCopy(t *testing.T, v *B01LoginView) {
	t.Helper()
	texts, inputs := b01TestCollectTextsAndInputs(v)
	for _, want := range b01TestFixedCopy {
		if texts[want] == 0 {
			t.Errorf("missing fixed copy %q (got %v)", want, texts)
		}
	}
	if len(inputs) != 0 {
		t.Errorf("login view must not contain any input/form widgets, got %v", inputs)
	}
}

func b01TestCaptureLog(fn func()) string {
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(prev)
	fn()
	return buf.String()
}

func b01TestAssertYOrder(t *testing.T, items []struct {
	name string
	obj  fyne.CanvasObject
}) {
	t.Helper()
	for i, it := range items {
		if it.obj == nil {
			t.Fatalf("%s is nil", it.name)
		}
		if it.obj.Size().Height <= 0 {
			t.Errorf("%s height = %v, want > 0", it.name, it.obj.Size().Height)
		}
		if i == 0 {
			continue
		}
		prev := items[i-1].obj
		if it.obj.Position().Y < prev.Position().Y {
			t.Errorf("%s y=%v before %s y=%v", it.name, it.obj.Position().Y, items[i-1].name, prev.Position().Y)
		}
		if it.obj.Position().Y+it.obj.Size().Height <= prev.Position().Y {
			t.Errorf("%s (y=%v,h=%v) overlaps/above %s (y=%v)",
				it.name, it.obj.Position().Y, it.obj.Size().Height, items[i-1].name, prev.Position().Y)
		}
	}
}

// ---------------- TC-B01-01：结构与布局 ----------------

func TestB01LoginView_TC_B01_01_StructureAndLayout(t *testing.T) {
	for _, sc := range b01TestScreens() {
		t.Run(sc.name, func(t *testing.T) {
			test.NewTempApp(t)
			v := NewB01LoginView(B01LoginOptions{
				OnDemoLogin: func() {},
				OnQrTapped:  func() {},
			})
			b01TestMount(t, v, sc.size)

			rr := b01TestRootRenderer(t, v)
			pr := b01TestPanelRenderer(t, v.panel)

			// 事件背景 → 阴影 → 面板 的图层顺序（面板在最后，最上层）。
			if len(rr.objects) != 5 {
				t.Fatalf("root objects = %d, want 5", len(rr.objects))
			}
			if rr.objects[4] != v.panel {
				t.Errorf("topmost root object = %T, want *b01LoginPanel", rr.objects[4])
			}
			b01TestAssertColor(t, "root bgBase start", rr.bgBase.StartColor, color.NRGBA{R: 0x0c, G: 0x15, B: 0x26, A: 0xff})
			b01TestAssertColor(t, "root bgBase end", rr.bgBase.EndColor, color.NRGBA{R: 0x08, G: 0x0f, B: 0x1c, A: 0xff})
			b01TestAssertColor(t, "root bgGlow start", rr.bgGlow.StartColor, color.NRGBA{R: 0x1c, G: 0x30, B: 0x54, A: 0xff})

			// 面板：宽 430、高 ≤94vh、居中、圆角 18、surface 底。
			panel := v.panel
			if panel.Size().Width != 430 {
				t.Errorf("panel width = %v, want 430", panel.Size().Width)
			}
			maxH := sc.size.Height * 0.94
			if panel.Size().Height <= 0 || panel.Size().Height > maxH+0.01 {
				t.Errorf("panel height = %v, want in (0, %v]", panel.Size().Height, maxH)
			}
			b01TestApprox(t, "panel x", panel.Position().X, (sc.size.Width-430)/2)
			b01TestApprox(t, "panel y", panel.Position().Y, (sc.size.Height-panel.Size().Height)/2)
			if pr.bg.CornerRadius != 18 {
				t.Errorf("panel corner radius = %v, want 18", pr.bg.CornerRadius)
			}
			b01TestAssertColor(t, "panel bg", pr.bg.FillColor, TokenColor(Surface))

			// 三段：品牌区 / 主体（可滚动）/ 底栏。
			if len(pr.objects) != 4 {
				t.Fatalf("panel objects = %d, want 4 (bg+brand+scroll+footer)", len(pr.objects))
			}
			brand, scroll, footer := v.panel.brand, v.panel.scroll, v.panel.footer
			if brand.Position().Y != 0 || brand.Size().Height <= 0 {
				t.Errorf("brand pos=%v size=%v, want y=0 & h>0", brand.Position(), brand.Size())
			}
			b01TestApprox(t, "scroll y", scroll.Position().Y, brand.Size().Height)
			b01TestApprox(t, "scroll width", scroll.Size().Width, panel.Size().Width)
			b01TestApprox(t, "scroll height", scroll.Size().Height,
				panel.Size().Height-brand.Size().Height-footer.Size().Height)
			if footer.Size().Height <= 0 {
				t.Errorf("footer height = %v, want > 0", footer.Size().Height)
			}
			b01TestApprox(t, "footer y", footer.Position().Y, panel.Size().Height-footer.Size().Height)
			b01TestApprox(t, "footer bottom", footer.Position().Y+footer.Size().Height, panel.Size().Height)
			if !footer.Visible() {
				t.Error("footer should be visible")
			}
			if scroll.Content != v.panel.body {
				t.Error("body scroll content should be b01Body")
			}
			if scroll.Direction != container.ScrollVerticalOnly {
				t.Errorf("scroll direction = %v, want vertical only", scroll.Direction)
			}

			// 主体元素顺序：方式行 → 二维码 → 提示行 → 说明 → 分隔线 → 直接进入 → 演示说明。
			b := v.panel.body
			b01TestAssertYOrder(t, []struct {
				name string
				obj  fyne.CanvasObject
			}{
				{"方式行", b.method},
				{"二维码", b.qrFrame},
				{"提示行", b.tip},
				{"说明", b.note},
				{"分隔线", b.divider},
				{"直接进入", b.demoBtn},
				{"演示说明", b.demoTip},
			})

			// 品牌区标题/副标题位于主体之前，底栏位于主体之后。
			if !(brand.Position().Y+brand.Size().Height <= scroll.Position().Y) {
				t.Error("brand section must be above body scroll")
			}
			if !(scroll.Position().Y+scroll.Size().Height <= footer.Position().Y) {
				t.Error("body scroll must be above footer")
			}
			if !(b.method.Position().Y < b.qrFrame.Position().Y &&
				b.qrFrame.Position().Y < b.tip.Position().Y &&
				b.tip.Position().Y < b.note.Position().Y &&
				b.note.Position().Y < b.divider.Position().Y &&
				b.divider.Position().Y < b.demoBtn.Position().Y &&
				b.demoBtn.Position().Y < b.demoTip.Position().Y) {
				t.Error("body element Y order does not match A1 blueprint")
			}
		})
	}

	t.Run("shell_1920x1080", func(t *testing.T) {
		test.NewTempApp(t)
		size := fyne.NewSize(1920, 1080)
		v := NewB01LoginView(B01LoginOptions{})
		shell := NewCyKioskShell(CyKioskShellOptions{
			TopBar:     NewCyTopBar(CyTopBarOptions{}),
			LoginLayer: v,
			ShowLogin:  true,
		})
		b01TestMount(t, shell, size)

		if !shell.showLogin {
			t.Fatal("shell.ShowLogin should be true")
		}
		if v.panel.Size().Width != 430 {
			t.Errorf("panel width = %v, want 430", v.panel.Size().Width)
		}
		b01TestApprox(t, "panel x", v.panel.Position().X, (size.Width-430)/2)
		b01TestApprox(t, "panel y", v.panel.Position().Y, (size.Height-v.panel.Size().Height)/2)
		if v.panel.Size().Height > size.Height*0.94+0.01 {
			t.Errorf("panel height = %v, want <= 94vh", v.panel.Size().Height)
		}
		topmost := false
		for _, o := range shell.root.Objects {
			if o == shell.loginOverlay {
				topmost = true
			}
		}
		if !topmost {
			t.Error("login layer overlay should be mounted in shell root when ShowLogin=true")
		}
	})
}

// ---------------- TC-B01-02：固定文案逐字一致 + 无账号密码输入 ----------------

func TestB01LoginView_TC_B01_02_FixedCopy(t *testing.T) {
	for _, sc := range b01TestScreens() {
		t.Run(sc.name, func(t *testing.T) {
			test.NewTempApp(t)
			v := NewB01LoginView(B01LoginOptions{})
			b01TestMount(t, v, sc.size)
			b01TestAssertFixedCopy(t, v)

			// 逐项核对关键文本控件本身的内容与顺序字段。
			b := v.panel.body
			if v.panel.brand.title.Text != "创盈云枢 · 云印控制台" {
				t.Errorf("title = %q", v.panel.brand.title.Text)
			}
			if v.panel.brand.subtitle.Text != `Ubuntu · 15.6" 触摸终端 · 企业微信身份认证` {
				t.Errorf("subtitle = %q", v.panel.brand.subtitle.Text)
			}
			if b.method.text.Text != "企业微信扫码登录" || b.method.badgeText.Text != "唯一登录方式" {
				t.Errorf("method copy = %q / %q", b.method.text.Text, b.method.badgeText.Text)
			}
			if b.tip.text.Text != "请打开企业微信「扫一扫」，扫描上方二维码完成身份认证" {
				t.Errorf("tip = %q", b.tip.text.Text)
			}
			if b.note.Text != "本终端仅支持企业微信扫码登录，不提供账号密码等其他登录方式。" {
				t.Errorf("note = %q", b.note.Text)
			}
			if b.divider.text.Text != "DEMO 演示" {
				t.Errorf("divider copy = %q", b.divider.text.Text)
			}
			if b.demoBtn.text != "直接进入" {
				t.Errorf("button text = %q", b.demoBtn.text)
			}
			if b.demoTip.Text != "演示环境可跳过扫码，直接进入单屏控制台" {
				t.Errorf("demo tip = %q", b.demoTip.Text)
			}
			if v.panel.footer.text.Text != "创盈云枢 · 打印管理终端 | 未登录状态下不可查看任务与设备数据" {
				t.Errorf("footer = %q", v.panel.footer.text.Text)
			}
		})
	}
}

// ---------------- TC-B01-03：点击「直接进入」触发 OnDemoLogin 一次 ----------------

func TestB01LoginView_TC_B01_03_DemoButton(t *testing.T) {
	t.Run("callback_once", func(t *testing.T) {
		test.NewTempApp(t)
		demoCalls, qrCalls := 0, 0
		v := NewB01LoginView(B01LoginOptions{
			OnDemoLogin: func() { demoCalls++ },
			OnQrTapped:  func() { qrCalls++ },
		})
		b01TestMount(t, v, fyne.NewSize(1920, 1080))
		btn := v.panel.body.demoBtn
		if btn.kind != "primary" || btn.sizeName != "lg" || btn.icon != "play" {
			t.Errorf("button config = kind:%q size:%q icon:%q, want primary/lg/play", btn.kind, btn.sizeName, btn.icon)
		}
		test.Tap(btn)
		if demoCalls != 1 || qrCalls != 0 {
			t.Errorf("after tap: demo=%d qr=%d, want 1/0", demoCalls, qrCalls)
		}
		test.Tap(btn)
		if demoCalls != 2 {
			t.Errorf("demo calls = %d, want 2", demoCalls)
		}
	})

	t.Run("nil_callback_safe", func(t *testing.T) {
		test.NewTempApp(t)
		v := NewB01LoginView(B01LoginOptions{})
		b01TestMount(t, v, fyne.NewSize(1366, 768))
		test.Tap(v.panel.body.demoBtn) // 不应 panic
	})

	t.Run("shell_controller_closes_login", func(t *testing.T) {
		test.NewTempApp(t)
		calls := 0
		var shell *CyKioskShell
		v := NewB01LoginView(B01LoginOptions{
			OnDemoLogin: func() {
				calls++
				// 模拟控制器 doLogin("demo")：关闭登录层（后续 B02 自检由控制器负责）。
				shell.SetShowLogin(false)
			},
		})
		shell = NewCyKioskShell(CyKioskShellOptions{
			TopBar:     NewCyTopBar(CyTopBarOptions{}),
			LoginLayer: v,
			ShowLogin:  true,
		})
		b01TestMount(t, shell, fyne.NewSize(1920, 1080))
		test.Tap(v.panel.body.demoBtn)
		if calls != 1 {
			t.Fatalf("OnDemoLogin calls = %d, want 1", calls)
		}
		if shell.showLogin {
			t.Error("shell.ShowLogin should become false after controller executes doLogin")
		}
		for _, o := range shell.root.Objects {
			if o == shell.loginOverlay {
				t.Error("login layer should no longer be mounted after ShowLogin=false")
			}
		}
	})
}

// ---------------- TC-B01-04：点击二维码中心触发 OnQrTapped 一次，登录层不关闭 ----------------

func TestB01LoginView_TC_B01_04_QrTap(t *testing.T) {
	t.Run("qr_center_tap", func(t *testing.T) {
		test.NewTempApp(t)
		qrCalls, demoCalls := 0, 0
		v := NewB01LoginView(B01LoginOptions{
			OnDemoLogin: func() { demoCalls++ },
			OnQrTapped:  func() { qrCalls++ },
		})
		b01TestMount(t, v, fyne.NewSize(1920, 1080))
		frame := v.panel.body.qrFrame
		qr := frame.qr

		if qr.Size() != fyne.NewSize(190, 190) {
			t.Errorf("qr size = %v, want 190x190", qr.Size())
		}
		if frame.Size() != fyne.NewSize(210, 210) {
			t.Errorf("qr frame size = %v, want 210x210", frame.Size())
		}
		b01TestApprox(t, "qr x", qr.Position().X, 10)
		b01TestApprox(t, "qr y", qr.Position().Y, 10)
		if qr.Size().Width < 190 || qr.Size().Height < 190 {
			t.Errorf("qr touch area = %v, want >= 190x190", qr.Size())
		}

		test.Tap(qr)
		if qrCalls != 1 || demoCalls != 0 {
			t.Errorf("after tap QR center: qr=%d demo=%d, want 1/0", qrCalls, demoCalls)
		}
		// 白框内边距环也可点（整个 210x210 白框为二维码区域）。
		test.Tap(frame)
		if qrCalls != 2 || demoCalls != 0 {
			t.Errorf("after tap QR frame: qr=%d demo=%d, want 2/0", qrCalls, demoCalls)
		}
		if !v.Visible() || !v.panel.Visible() {
			t.Error("view/panel should remain visible after QR tap")
		}
	})

	t.Run("nil_callback_and_shell_not_closed", func(t *testing.T) {
		test.NewTempApp(t)
		v := NewB01LoginView(B01LoginOptions{})
		shell := NewCyKioskShell(CyKioskShellOptions{
			TopBar:     NewCyTopBar(CyTopBarOptions{}),
			LoginLayer: v,
			ShowLogin:  true,
		})
		b01TestMount(t, shell, fyne.NewSize(1366, 768))
		test.Tap(v.panel.body.qrFrame.qr) // nil 回调安全
		test.Tap(v.panel.body.qrFrame)
		if !shell.showLogin {
			t.Error("tapping QR must not close the login layer")
		}
		mounted := false
		for _, o := range shell.root.Objects {
			if o == shell.loginOverlay {
				mounted = true
			}
		}
		if !mounted {
			t.Error("login overlay should remain mounted after QR tap")
		}
	})
}

// ---------------- TC-B01-05：点击面板外/面板空白不关闭、无回调 ----------------

func TestB01LoginView_TC_B01_05_BackgroundTap(t *testing.T) {
	t.Run("standalone", func(t *testing.T) {
		test.NewTempApp(t)
		demoCalls, qrCalls := 0, 0
		v := NewB01LoginView(B01LoginOptions{
			OnDemoLogin: func() { demoCalls++ },
			OnQrTapped:  func() { qrCalls++ },
		})
		b01TestMount(t, v, fyne.NewSize(1920, 1080))

		// 点击面板外深色背景（根 Tappable 吞掉事件）。
		test.Tap(v)
		// 点击面板空白（面板 Tappable 吞掉事件）。
		test.Tap(v.panel)
		if demoCalls != 0 || qrCalls != 0 {
			t.Errorf("background/blank tap triggered callbacks: demo=%d qr=%d", demoCalls, qrCalls)
		}
		if !v.Visible() || !v.panel.Visible() {
			t.Error("login view should stay visible after background/blank tap")
		}
	})

	t.Run("shell_stays_open", func(t *testing.T) {
		test.NewTempApp(t)
		demoCalls, qrCalls := 0, 0
		v := NewB01LoginView(B01LoginOptions{
			OnDemoLogin: func() { demoCalls++ },
			OnQrTapped:  func() { qrCalls++ },
		})
		shell := NewCyKioskShell(CyKioskShellOptions{
			TopBar:     NewCyTopBar(CyTopBarOptions{}),
			LoginLayer: v,
			ShowLogin:  true,
		})
		b01TestMount(t, shell, fyne.NewSize(1920, 1080))
		test.Tap(v)
		test.Tap(v.panel)
		if demoCalls != 0 || qrCalls != 0 {
			t.Errorf("background tap within shell triggered callbacks: demo=%d qr=%d", demoCalls, qrCalls)
		}
		if !shell.showLogin {
			t.Error("shell.ShowLogin should remain true after background/blank tap")
		}
	})
}

// ---------------- TC-B01-06：1366×768 与受限高度下仅主体滚动、底栏固定 ----------------

func TestB01LoginView_TC_B01_06_ViewportAndScroll(t *testing.T) {
	for _, sc := range b01TestScreens() {
		t.Run(sc.name, func(t *testing.T) {
			test.NewTempApp(t)
			v := NewB01LoginView(B01LoginOptions{})
			b01TestMount(t, v, sc.size)

			panel := v.panel
			if panel.Size().Width > 430 || panel.Size().Width > sc.size.Width*0.94+0.01 {
				t.Errorf("panel width = %v, want <= min(430, 94vw)", panel.Size().Width)
			}
			if panel.Size().Height > sc.size.Height*0.94+0.01 {
				t.Errorf("panel height = %v, want <= 94vh (%v)", panel.Size().Height, sc.size.Height*0.94)
			}
			footer := v.panel.footer
			if !footer.Visible() || footer.Size().Height <= 0 {
				t.Error("footer must remain visible with positive height")
			}
			b01TestApprox(t, "footer bottom at panel bottom", footer.Position().Y+footer.Size().Height, panel.Size().Height)
			b01TestAssertFixedCopy(t, v)
		})
	}

	t.Run("forced_overflow_scrolls_body_only", func(t *testing.T) {
		test.NewTempApp(t)
		v := NewB01LoginView(B01LoginOptions{})
		const winW, winH float32 = 1366, 480
		b01TestMount(t, v, fyne.NewSize(winW, winH))

		panel := v.panel
		panelR := b01TestPanelRenderer(t, v.panel)
		brand, scroll, footer, body := v.panel.brand, v.panel.scroll, v.panel.footer, v.panel.body
		naturalH := panelR.MinSize().Height
		maxH := winH * 0.94
		if naturalH <= maxH {
			t.Fatalf("test precondition: natural panel height %v should exceed 94vh %v", naturalH, maxH)
		}
		b01TestApprox(t, "panel height capped at 94vh", panel.Size().Height, maxH)
		if panel.Size().Width != 430 {
			t.Errorf("panel width = %v, want 430", panel.Size().Width)
		}

		// 仅主体滚动：滚动视口小于主体自然高度；品牌区与底栏保持可见且底栏贴底。
		bodyNaturalH := body.MinSize().Height
		if scroll.Size().Height >= bodyNaturalH {
			t.Errorf("scroll viewport height = %v, want < body natural height %v", scroll.Size().Height, bodyNaturalH)
		}
		if scroll.Size().Height <= 0 {
			t.Errorf("scroll viewport height = %v, want > 0", scroll.Size().Height)
		}
		if !brand.Visible() || brand.Size().Height <= 0 || brand.Position().Y != 0 {
			t.Errorf("brand must remain visible at top: pos=%v size=%v", brand.Position(), brand.Size())
		}
		if !footer.Visible() || footer.Size().Height <= 0 {
			t.Error("footer must remain visible")
		}
		b01TestApprox(t, "footer y", footer.Position().Y, panel.Size().Height-footer.Size().Height)
		b01TestApprox(t, "footer bottom", footer.Position().Y+footer.Size().Height, panel.Size().Height)
		b01TestApprox(t, "scroll y", scroll.Position().Y, brand.Size().Height)
		b01TestApprox(t, "scroll height", scroll.Size().Height,
			panel.Size().Height-brand.Size().Height-footer.Size().Height)
		if scroll.Direction != container.ScrollVerticalOnly {
			t.Errorf("scroll direction = %v, want vertical only", scroll.Direction)
		}

		// 不出现「账号密码」输入控件。
		_, inputs := b01TestCollectTextsAndInputs(v)
		if len(inputs) != 0 {
			t.Errorf("input widgets found: %v", inputs)
		}
	})
}

// ---------------- TC-B01-07：Logo 为 nil/不可用时回退 C02 printer 30×30 primary ----------------

func TestB01LoginView_TC_B01_07_LogoFallback(t *testing.T) {
	t.Run("nil_logo_fallback", func(t *testing.T) {
		test.NewTempApp(t)
		var v *B01LoginView
		logs := b01TestCaptureLog(func() {
			v = NewB01LoginView(B01LoginOptions{Logo: nil})
		})
		if !strings.Contains(logs, "[B01]") || !strings.Contains(logs, "Logo") {
			t.Errorf("fallback should log with [B01] prefix, got %q", logs)
		}
		b01TestMount(t, v, fyne.NewSize(1920, 1080))

		brand := v.panel.brand
		if brand.useLogo || brand.logoImg != nil {
			t.Error("nil Logo must not create a logo image")
		}
		if brand.fallbackIcon == nil {
			t.Fatal("nil Logo must fall back to C02 printer icon")
		}
		icon := brand.fallbackIcon
		if icon.name != "printer" {
			t.Errorf("fallback icon name = %q, want printer", icon.name)
		}
		if icon.size != 30 {
			t.Errorf("fallback icon size = %v, want 30", icon.size)
		}
		b01TestAssertColor(t, "fallback icon color", icon.color, TokenColor(Primary))
		if !icon.Visible() {
			t.Error("fallback icon should be visible")
		}
		if icon.Size() != fyne.NewSize(30, 30) {
			t.Errorf("fallback icon rendered size = %v, want 30x30", icon.Size())
		}
		// Logo 区块高 44：回退图标垂直居中于 44 高区（y = 20 + (44-30)/2 = 27）。
		b01TestApprox(t, "fallback icon y", icon.Position().Y, 27)
		b01TestApprox(t, "fallback icon x", icon.Position().X, (brand.Size().Width-30)/2)

		// 品牌区仍保留 44px Logo 块高度，不出现空白塌陷。
		b01TestApprox(t, "title y", brand.title.Position().Y, 20+44+9)
		if brand.Size().Height <= 44 {
			t.Errorf("brand height = %v, want includes 44px logo block", brand.Size().Height)
		}
	})

	t.Run("valid_logo_resource", func(t *testing.T) {
		test.NewTempApp(t)
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24"><rect width="24" height="24" fill="#2563eb"/></svg>`
		logo := fyne.NewStaticResource("logo.svg", []byte(svg))
		var v *B01LoginView
		logs := b01TestCaptureLog(func() {
			v = NewB01LoginView(B01LoginOptions{Logo: logo})
		})
		if strings.Contains(logs, "[B01]") {
			t.Errorf("valid Logo should not log fallback: %q", logs)
		}
		b01TestMount(t, v, fyne.NewSize(1920, 1080))

		brand := v.panel.brand
		if !brand.useLogo {
			t.Fatal("valid SVG Logo should be used")
		}
		if brand.logoImg == nil {
			t.Fatal("logo image widget is nil")
		}
		if brand.fallbackIcon != nil {
			t.Error("fallback icon should not be created when Logo is valid")
		}
		if brand.logoImg.Resource != logo {
			t.Error("logo image should use the injected resource")
		}
		if brand.logoImg.FillMode != canvas.ImageFillContain {
			t.Errorf("logo FillMode = %v, want contain", brand.logoImg.FillMode)
		}
		if !brand.logoImg.Visible() {
			t.Error("logo image should be visible")
		}
		// 高 44、max-width 190、margin-bottom 9；标题 y = 20+44+9 = 73。
		b01TestApprox(t, "logo image height", brand.logoImg.Size().Height, 44)
		if brand.logoImg.Size().Width > 190 {
			t.Errorf("logo image width = %v, want <= 190", brand.logoImg.Size().Width)
		}
		b01TestApprox(t, "logo image y", brand.logoImg.Position().Y, 20)
		b01TestApprox(t, "title y", brand.title.Position().Y, 73)
	})

	t.Run("invalid_logo_fallback", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			res  fyne.Resource
		}{
			{"garbage_content", fyne.NewStaticResource("logo.svg", []byte("not an image"))},
			{"empty_content", fyne.NewStaticResource("logo.svg", nil)},
		} {
			t.Run(tc.name, func(t *testing.T) {
				test.NewTempApp(t)
				var v *B01LoginView
				logs := b01TestCaptureLog(func() {
					v = NewB01LoginView(B01LoginOptions{Logo: tc.res})
				})
				if !strings.Contains(logs, "[B01]") {
					t.Errorf("invalid Logo fallback should log [B01], got %q", logs)
				}
				if v.panel.brand.useLogo || v.panel.brand.logoImg != nil {
					t.Error("invalid Logo resource must not be rendered")
				}
				if v.panel.brand.fallbackIcon == nil || v.panel.brand.fallbackIcon.name != "printer" {
					t.Error("invalid Logo must fall back to printer icon")
				}
			})
		}
	})
}

// ---------------- HideDemoEntry（默认 false 显示；true 隐藏，不改变结构） ----------------

func TestB01LoginView_HideDemoEntry(t *testing.T) {
	t.Run("default_shows_demo_entry", func(t *testing.T) {
		test.NewTempApp(t)
		v := NewB01LoginView(B01LoginOptions{})
		b01TestMount(t, v, fyne.NewSize(1920, 1080))
		b := v.panel.body
		if v.hideDemoEntry || b.hideDemo {
			t.Error("HideDemoEntry default should be false")
		}
		for name, o := range map[string]fyne.CanvasObject{
			"divider": b.divider, "demo button": b.demoBtn, "demo tip": b.demoTip,
		} {
			if !o.Visible() {
				t.Errorf("%s should be visible by default", name)
			}
		}
		bodyR := b01TestBodyRenderer(t, b)
		if len(bodyR.objects) != 7 {
			t.Errorf("body objects = %d, want 7", len(bodyR.objects))
		}
	})

	t.Run("hidden_demo_entry_keeps_structure", func(t *testing.T) {
		test.NewTempApp(t)
		qrCalls := 0
		vShow := NewB01LoginView(B01LoginOptions{})
		b01TestMount(t, vShow, fyne.NewSize(1920, 1080))
		showH := vShow.panel.MinSize().Height

		v := NewB01LoginView(B01LoginOptions{
			HideDemoEntry: true,
			OnQrTapped:    func() { qrCalls++ },
		})
		b01TestMount(t, v, fyne.NewSize(1920, 1080))
		b := v.panel.body

		if !v.hideDemoEntry || !b.hideDemo {
			t.Error("HideDemoEntry should be recorded as true")
		}
		for name, o := range map[string]fyne.CanvasObject{
			"divider": b.divider, "demo button": b.demoBtn, "demo tip": b.demoTip,
		} {
			if o.Visible() {
				t.Errorf("%s should be hidden when HideDemoEntry=true", name)
			}
		}
		// 结构不变：对象仍在对象列表中。
		bodyR := b01TestBodyRenderer(t, b)
		if len(bodyR.objects) != 7 {
			t.Fatalf("body objects = %d, want structure unchanged (7)", len(bodyR.objects))
		}
		wantObjs := map[fyne.CanvasObject]bool{
			b.divider: true, b.demoBtn: true, b.demoTip: true,
		}
		for _, o := range bodyR.objects {
			delete(wantObjs, o)
		}
		if len(wantObjs) != 0 {
			t.Error("hidden demo objects should remain in renderer object list")
		}
		for name, o := range map[string]fyne.CanvasObject{
			"method": b.method, "qr": b.qrFrame, "tip": b.tip,
		} {
			if !o.Visible() {
				t.Errorf("%s should stay visible when demo entry hidden", name)
			}
		}
		// 非演示区固定文案仍完整存在（可见/可达）。
		texts, _ := b01TestCollectTextsAndInputs(v)
		for _, want := range []string{
			"创盈云枢 · 云印控制台",
			"企业微信扫码登录",
			"唯一登录方式",
			"请打开企业微信「扫一扫」，扫描上方二维码完成身份认证",
			"本终端仅支持企业微信扫码登录，不提供账号密码等其他登录方式。",
		} {
			if texts[want] == 0 {
				t.Errorf("missing fixed copy %q with HideDemoEntry=true", want)
			}
		}
		// 隐藏后主体最小高度应减少（扣除 divider+button+demoTip 及其间距）。
		hiddenH := v.panel.MinSize().Height
		if hiddenH >= showH {
			t.Errorf("panel natural height with hidden demo entry = %v, want < %v", hiddenH, showH)
		}

		// 二维码交互不受影响；底部仍完整可见。
		test.Tap(b.qrFrame.qr)
		if qrCalls != 1 {
			t.Errorf("qr callback calls = %d, want 1", qrCalls)
		}
		footer := v.panel.footer
		b01TestApprox(t, "footer bottom", footer.Position().Y+footer.Size().Height, v.panel.Size().Height)
	})

	t.Run("zero_options_safe", func(t *testing.T) {
		test.NewTempApp(t)
		v := NewB01LoginView(B01LoginOptions{})
		b01TestMount(t, v, fyne.NewSize(1366, 768))
		b01TestAssertFixedCopy(t, v)
		test.Tap(v.panel.body.demoBtn) // nil 回调
		test.Tap(v.panel.body.qrFrame.qr)
	})
}

// ---------------- Compact 与样式令牌 / 可访问性 ----------------

func TestB01LoginView_CompactAndTokens(t *testing.T) {
	t.Run("compact_keeps_width_and_copy", func(t *testing.T) {
		test.NewTempApp(t)
		vNormal := NewB01LoginView(B01LoginOptions{Compact: false})
		b01TestMount(t, vNormal, fyne.NewSize(1366, 768))
		vCompact := NewB01LoginView(B01LoginOptions{Compact: true})
		b01TestMount(t, vCompact, fyne.NewSize(1366, 768))
		if !vCompact.compact {
			t.Error("Compact flag should be stored")
		}
		if vCompact.panel.Size().Width != 430 {
			t.Errorf("compact panel width = %v, want 430", vCompact.panel.Size().Width)
		}
		if vCompact.panel.Size().Width > 1366*0.94+0.01 {
			t.Errorf("compact panel width = %v, want <= 94vw", vCompact.panel.Size().Width)
		}
		b01TestAssertFixedCopy(t, vCompact)
		// 文案不缩减：字号与普通态一致。
		if vCompact.panel.brand.title.TextSize != 19 || vCompact.panel.body.note.TextSize != 11.5 {
			t.Error("compact must not shrink copy/font sizes")
		}
		b01TestApprox(t, "compact panel height", vCompact.panel.Size().Height, vNormal.panel.Size().Height)
	})

	t.Run("tokens_and_a11y", func(t *testing.T) {
		test.NewTempApp(t)
		v := NewB01LoginView(B01LoginOptions{})
		const winW, winH float32 = 1920, 1080
		b01TestMount(t, v, fyne.NewSize(winW, winH))

		// 背景：纵向 #0c1526→#080f1c 底层 + 左上 22%/18% 径向 #1c3054 高亮。
		rr := b01TestRootRenderer(t, v)
		b01TestAssertColor(t, "bgBase start", rr.bgBase.StartColor, color.NRGBA{R: 0x0c, G: 0x15, B: 0x26, A: 0xff})
		b01TestAssertColor(t, "bgBase end", rr.bgBase.EndColor, color.NRGBA{R: 0x08, G: 0x0f, B: 0x1c, A: 0xff})
		b01TestAssertColor(t, "bgGlow start", rr.bgGlow.StartColor, color.NRGBA{R: 0x1c, G: 0x30, B: 0x54, A: 0xff})
		if rr.bgGlow.EndColor == nil {
			t.Fatal("bgGlow end color nil")
		}
		if a := b01TestNRGBA(rr.bgGlow.EndColor).A; a != 0 {
			t.Errorf("bgGlow end alpha = %d, want 0 (approximating 3-stop radial over base)", a)
		}
		b01TestApprox(t, "bgGlow CenterOffsetX", float32(rr.bgGlow.CenterOffsetX), -0.28)
		b01TestApprox(t, "bgGlow CenterOffsetY", float32(rr.bgGlow.CenterOffsetY), -0.32)
		if rr.bgBase.Size() != fyne.NewSize(winW, winH) || rr.bgGlow.Size() != fyne.NewSize(winW, winH) {
			t.Errorf("background size = %v/%v, want %vx%v", rr.bgBase.Size(), rr.bgGlow.Size(), winW, winH)
		}
		if b01TestNRGBA(rr.shadowNear.FillColor).A == 0 || b01TestNRGBA(rr.shadowFar.FillColor).A == 0 {
			t.Error("panel shadow layers should have non-zero alpha")
		}

		// 面板。
		pr := b01TestPanelRenderer(t, v.panel)
		b01TestAssertColor(t, "panel bg", pr.bg.FillColor, TokenColor(Surface))
		if pr.bg.CornerRadius != 18 || pr.bg.StrokeWidth != 0 {
			t.Errorf("panel radius=%v strokeW=%v, want 18/0", pr.bg.CornerRadius, pr.bg.StrokeWidth)
		}

		// 品牌区：#f5f9ff→surface 渐变、下边 1px border；标题 19 粗 text、副标题 12 text3。
		brand := v.panel.brand
		br := b01TestBrandRenderer(t, brand)
		b01TestAssertColor(t, "brand grad start", br.grad.StartColor, color.NRGBA{R: 0xf5, G: 0xf9, B: 0xff, A: 0xff})
		b01TestAssertColor(t, "brand grad end", br.grad.EndColor, TokenColor(Surface))
		b01TestAssertColor(t, "brand border", br.border.FillColor, TokenColor(Border))
		b01TestApprox(t, "brand border height", br.border.Size().Height, 1)
		b01TestApprox(t, "brand border y", br.border.Position().Y, brand.Size().Height-1)
		b01TestApprox(t, "brand border width", br.border.Size().Width, brand.Size().Width)
		if brand.title.TextSize != 19 || !brand.title.TextStyle.Bold {
			t.Errorf("title style = size:%v bold:%v, want 19 bold", brand.title.TextSize, brand.title.TextStyle.Bold)
		}
		b01TestAssertColor(t, "title color", brand.title.Color, TokenColor(Text))
		if brand.subtitle.TextSize != 12 || brand.subtitle.TextStyle.Bold {
			t.Errorf("subtitle style = size:%v bold:%v, want 12 normal", brand.subtitle.TextSize, brand.subtitle.TextStyle.Bold)
		}
		b01TestAssertColor(t, "subtitle color", brand.subtitle.Color, TokenColor(Text3))
		b01TestApprox(t, "subtitle y", brand.subtitle.Position().Y,
			brand.title.Position().Y+brand.title.Size().Height+5)

		// 登录方式行：qr 19 primary + 15 粗 + 徽标 11 粗 primary / primarySoft / 边 #c3d7fd / 圆角 6。
		b := v.panel.body
		mr := b01TestMethodRenderer(t, b.method)
		if b.method.icon.name != "qr" || b.method.icon.size != 19 {
			t.Errorf("method icon = %q/%v, want qr/19", b.method.icon.name, b.method.icon.size)
		}
		b01TestAssertColor(t, "method icon color", b.method.icon.color, TokenColor(Primary))
		if b.method.text.TextSize != 15 || !b.method.text.TextStyle.Bold {
			t.Errorf("method text style = %v/%v, want 15 bold", b.method.text.TextSize, b.method.text.TextStyle.Bold)
		}
		b01TestAssertColor(t, "method text color", b.method.text.Color, TokenColor(Text))
		if b.method.badgeText.TextSize != 11 || !b.method.badgeText.TextStyle.Bold {
			t.Errorf("badge text style = %v/%v, want 11 bold", b.method.badgeText.TextSize, b.method.badgeText.TextStyle.Bold)
		}
		b01TestAssertColor(t, "badge text color", b.method.badgeText.Color, TokenColor(Primary))
		b01TestAssertColor(t, "badge bg", mr.row.badgeBg.FillColor, TokenColor(PrimarySoft))
		b01TestAssertColor(t, "badge border", mr.row.badgeBg.StrokeColor, color.NRGBA{R: 0xc3, G: 0xd7, B: 0xfd, A: 0xff})
		if mr.row.badgeBg.StrokeWidth != 1 || mr.row.badgeBg.CornerRadius != 6 {
			t.Errorf("badge stroke=%v radius=%v, want 1/6", mr.row.badgeBg.StrokeWidth, mr.row.badgeBg.CornerRadius)
		}
		if b.method.Size().Height < 22 {
			t.Errorf("method row height = %v, want badge height >= ~22", b.method.Size().Height)
		}

		// 二维码白框：白底、1px borderStrong、圆角 12、内边距 9、热区 190×190。
		frame := b.qrFrame
		fr := b01TestQrFrameRenderer(t, frame)
		b01TestAssertColor(t, "qr frame bg", fr.bg.FillColor, TokenColor(Surface))
		b01TestAssertColor(t, "qr frame border", fr.bg.StrokeColor, TokenColor(BorderStrong))
		if fr.bg.StrokeWidth != 1 || fr.bg.CornerRadius != 12 {
			t.Errorf("qr frame stroke=%v radius=%v, want 1/12", fr.bg.StrokeWidth, fr.bg.CornerRadius)
		}
		if frame.Size() != fyne.NewSize(210, 210) {
			t.Errorf("qr frame size = %v, want 210x210 (190+2*(9+1))", frame.Size())
		}
		if frame.qr.Size() != fyne.NewSize(190, 190) || frame.qr.size != 190 {
			t.Errorf("qr size = %v (config %v), want 190x190", frame.qr.Size(), frame.qr.size)
		}
		b01TestApprox(t, "qr inset x", frame.qr.Position().X, 10)
		b01TestApprox(t, "qr inset y", frame.qr.Position().Y, 10)
		if len(frame.qr.matrix) == 0 {
			t.Error("C18 should provide its demo matrix (view only places it)")
		}
		if b.qrFrame.Position().Y <= b.method.Position().Y {
			t.Error("QR frame should be below method row")
		}

		// 提示行：info 15 primary + 12.5 text2。
		tr := b01TestTipRenderer(t, b.tip)
		if b.tip.icon.name != "info" || b.tip.icon.size != 15 {
			t.Errorf("tip icon = %q/%v, want info/15", b.tip.icon.name, b.tip.icon.size)
		}
		b01TestAssertColor(t, "tip icon color", b.tip.icon.color, TokenColor(Primary))
		if b.tip.text.TextSize != 12.5 || b.tip.text.TextStyle.Bold {
			t.Errorf("tip text style = %v/%v, want 12.5 normal", b.tip.text.TextSize, b.tip.text.TextStyle.Bold)
		}
		b01TestAssertColor(t, "tip text color", b.tip.text.Color, TokenColor(Text2))
		_ = tr

		// 说明：11.5 text3。
		if b.note.TextSize != 11.5 {
			t.Errorf("note size = %v, want 11.5", b.note.TextSize)
		}
		b01TestAssertColor(t, "note color", b.note.Color, TokenColor(Text3))

		// 分隔线：左右 C06 + 「DEMO 演示」11.5 粗 text3。
		dr := b01TestDividerRowRenderer(t, b.divider)
		if b.divider.left == nil || b.divider.right == nil {
			t.Fatal("divider row must use left/right C06 CyDivider")
		}
		if b.divider.text.TextSize != 11.5 || !b.divider.text.TextStyle.Bold {
			t.Errorf("divider text style = %v/%v, want 11.5 bold", b.divider.text.TextSize, b.divider.text.TextStyle.Bold)
		}
		b01TestAssertColor(t, "divider text color", b.divider.text.Color, TokenColor(Text3))
		if b.divider.left.Size().Width <= 0 || b.divider.right.Size().Width <= 0 {
			t.Errorf("divider lines width = %v/%v, want > 0", b.divider.left.Size().Width, b.divider.right.Size().Width)
		}
		b01TestApprox(t, "divider lines equal", b.divider.left.Size().Width, b.divider.right.Size().Width)
		b01TestApprox(t, "divider line height", b.divider.left.Size().Height, 1)
		_ = dr

		// 「直接进入」：C19 primary lg play 通栏，高 54，宽 = 430-52 = 378。
		btn := b.demoBtn
		if btn.text != "直接进入" || btn.kind != "primary" || btn.sizeName != "lg" || btn.icon != "play" {
			t.Errorf("demo button config = %q/%q/%q/%q, want 直接进入/primary/lg/play", btn.text, btn.kind, btn.sizeName, btn.icon)
		}
		if btn.Size() != fyne.NewSize(378, 54) {
			t.Errorf("demo button size = %v, want 378x54 (full width, lg >= 54)", btn.Size())
		}
		b01TestApprox(t, "demo button x", btn.Position().X, 26)
		btnR, ok := test.WidgetRenderer(btn).(*cyButtonRenderer)
		if !ok {
			t.Fatalf("CyButton renderer = %T", test.WidgetRenderer(btn))
		}
		b01TestAssertColor(t, "demo button bg", btnR.outer.FillColor, TokenColor(Primary))
		if btn.Size().Height < 54 {
			t.Errorf("demo button height = %v, want >= 54", btn.Size().Height)
		}

		// 演示说明：11.5 text3。
		if b.demoTip.TextSize != 11.5 {
			t.Errorf("demo tip size = %v, want 11.5", b.demoTip.TextSize)
		}
		b01TestAssertColor(t, "demo tip color", b.demoTip.Color, TokenColor(Text3))

		// 底栏：surface2 底、上边 1px border、11 text3。
		footer := v.panel.footer
		fr2 := b01TestFooterRenderer(t, footer)
		b01TestAssertColor(t, "footer bg", fr2.bg.FillColor, TokenColor(Surface2))
		b01TestAssertColor(t, "footer top border", fr2.border.FillColor, TokenColor(Border))
		b01TestApprox(t, "footer border height", fr2.border.Size().Height, 1)
		b01TestApprox(t, "footer border width", fr2.border.Size().Width, footer.Size().Width)
		if footer.text.TextSize != 11 {
			t.Errorf("footer text size = %v, want 11", footer.text.TextSize)
		}
		b01TestAssertColor(t, "footer text color", footer.text.Color, TokenColor(Text3))
		b01TestApprox(t, "footer text centered x",
			footer.text.Position().X, (footer.Size().Width-footer.text.Size().Width)/2)

		// 可访问性：可点二维码区域提供读屏标签与按钮角色。
		var acc fyne.Accessible = frame
		if got := acc.AccessibilityLabel(); got != "企业微信登录二维码" {
			t.Errorf("QR AccessibilityLabel = %q, want 企业微信登录二维码", got)
		}
		if got := acc.AccessibilityRole(); got != fyne.AccessibleRoleButton {
			t.Errorf("QR AccessibilityRole = %v, want Button", got)
		}
	})
}
