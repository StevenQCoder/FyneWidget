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

func cyKioskTestWidePad() CyInsets {
	return CyInsets{Top: 12, Right: 14, Bottom: 14, Left: 14}
}

func cyKioskTestCompactPad() CyInsets {
	return CyInsets{Top: 9, Right: 10, Bottom: 10, Left: 10}
}

var cyKioskTestColor = color.NRGBA{R: 0x33, G: 0x44, B: 0x55, A: 0xff}

// cyKioskTestTappable 是带固定最小尺寸的可点测试桩。
type cyKioskTestTappable struct {
	widget.BaseWidget
	min  fyne.Size
	taps int
	last *fyne.PointEvent
}

func newCyKioskTestTappable(min fyne.Size) *cyKioskTestTappable {
	t := &cyKioskTestTappable{min: min}
	t.ExtendBaseWidget(t)
	return t
}

func (t *cyKioskTestTappable) Tapped(ev *fyne.PointEvent) {
	t.taps++
	t.last = ev
}

func (t *cyKioskTestTappable) CreateRenderer() fyne.WidgetRenderer {
	t.ExtendBaseWidget(t)
	rect := canvas.NewRectangle(cyKioskTestColor)
	rect.SetMinSize(t.min)
	return widget.NewSimpleRenderer(rect)
}

func cyKioskTestBox(min fyne.Size) *canvas.Rectangle {
	r := canvas.NewRectangle(cyKioskTestColor)
	r.SetMinSize(min)
	return r
}

func cyKioskTestMount(t *testing.T, shell *CyKioskShell, size fyne.Size) fyne.Window {
	t.Helper()
	w := test.NewWindow(shell)
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(size)
	return w
}

func cyKioskTestAssertPosSize(t *testing.T, label string, obj fyne.CanvasObject, wantPos fyne.Position, wantSize fyne.Size) {
	t.Helper()
	if got := obj.Position(); got != wantPos {
		t.Errorf("%s position = %v, want %v", label, got, wantPos)
	}
	if got := obj.Size(); got != wantSize {
		t.Errorf("%s size = %v, want %v", label, got, wantSize)
	}
}

func cyKioskTestAssertSize(t *testing.T, label string, got, want fyne.Size) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", label, got, want)
	}
}

func cyKioskTestContains(list []fyne.CanvasObject, target fyne.CanvasObject) bool {
	for _, o := range list {
		if o == target {
			return true
		}
	}
	return false
}

func cyKioskTestIndex(list []fyne.CanvasObject, target fyne.CanvasObject) int {
	for i, o := range list {
		if o == target {
			return i
		}
	}
	return -1
}

func cyKioskTestMountWithTopBar(t *testing.T, o CyKioskShellOptions, size fyne.Size) (*CyKioskShell, fyne.Window) {
	t.Helper()
	if o.TopBar == nil {
		o.TopBar = NewCyTopBar(CyTopBarOptions{})
	}
	shell := NewCyKioskShell(o)
	w := cyKioskTestMount(t, shell, size)
	return shell, w
}

// TC-C03-01：顶栏固定 76px、告警条紧随其后、Main 剩余高度与内边距符合规格。
func TestCyKioskShell_TC_C03_01(t *testing.T) {
	test.NewTempApp(t)

	cases := []struct {
		name    string
		size    fyne.Size
		padding CyInsets
		wantPad CyInsets
	}{
		{"1920x1080", fyne.NewSize(1920, 1080), CyInsets{}, cyKioskTestWidePad()},
		{"1366x768", fyne.NewSize(1366, 768), cyKioskTestCompactPad(), cyKioskTestCompactPad()},
		{"1366x768-default-padding-falls-back-wide", fyne.NewSize(1366, 768), CyInsets{}, cyKioskTestWidePad()},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			topBar := NewCyTopBar(CyTopBarOptions{})
			alert := cyKioskTestBox(fyne.NewSize(400, 44))
			content := cyKioskTestBox(fyne.NewSize(600, 500))
			overlay := NewCyOverlayHost(CyOverlayHostOptions{})
			shell := NewCyKioskShell(CyKioskShellOptions{
				TopBar:       topBar,
				AlertBar:     alert,
				AlertVisible: true,
				Content:      content,
				OverlayHost:  overlay,
				Padding:      tc.padding,
			})
			cyKioskTestMount(t, shell, tc.size)

			w := tc.size.Width
			h := tc.size.Height
			pad := tc.wantPad
			cyKioskTestAssertSize(t, "shell size", shell.Size(), tc.size)

			// MinSize = 顶栏 76 + 告警条(8+44+8) + Main(500+上下内边距)，不含登录层。
			wantMinW := topBar.MinSize().Width
			if w600 := float32(600) + pad.Left + pad.Right; w600 > wantMinW {
				wantMinW = w600
			}
			wantMinH := float32(76+8+44+8) + 500 + pad.Top + pad.Bottom
			cyKioskTestAssertSize(t, "shell MinSize", shell.MinSize(), fyne.NewSize(wantMinW, wantMinH))

			// 页面背景使用 bg 令牌 #f4f6fa。
			if shell.bg == nil {
				t.Fatal("background rectangle is nil")
			}
			if got := shell.bg.FillColor; got != TokenColor(Bg) {
				t.Errorf("background FillColor = %v, want TokenColor(Bg) = %v", got, TokenColor(Bg))
			}
			cyKioskTestAssertSize(t, "background size", shell.bg.Size(), tc.size)

			// 顶栏固定 76px，位于顶部。
			cyKioskTestAssertPosSize(t, "topBarSlot", shell.topBarSlot, fyne.NewPos(0, 0), fyne.NewSize(w, 76))
			cyKioskTestAssertPosSize(t, "TopBar", topBar, fyne.NewPos(0, 0), fyne.NewSize(w, 76))

			// 告警条紧随顶栏：行高 8+44+8=60，宽度为窗口宽减左右主区内边距，上下内边距 8。
			alertRowY := float32(76)
			alertRowH := float32(8 + 44 + 8)
			cyKioskTestAssertPosSize(t, "alertRow", shell.alertRow, fyne.NewPos(0, alertRowY), fyne.NewSize(w, alertRowH))
			cyKioskTestAssertPosSize(t, "alertHolder", shell.alertHolder,
				fyne.NewPos(pad.Left, 0), fyne.NewSize(w-pad.Left-pad.Right, alertRowH))
			cyKioskTestAssertPosSize(t, "AlertBar", alert,
				fyne.NewPos(0, 8), fyne.NewSize(w-pad.Left-pad.Right, 44))
			// 告警条绝对左边界 = 主区左右内边距（14/10）。
			absAlertLeft := shell.alertRow.Position().X + shell.alertHolder.Position().X + alert.Position().X
			if absAlertLeft != pad.Left {
				t.Errorf("alert absolute left = %v, want %v", absAlertLeft, pad.Left)
			}

			// Main 占剩余高度。
			mainY := float32(76) + alertRowH
			mainH := h - mainY
			cyKioskTestAssertPosSize(t, "Main", shell.main, fyne.NewPos(0, mainY), fyne.NewSize(w, mainH))

			// Content 位于 Main 内边距之内。
			innerW := w - pad.Left - pad.Right
			innerH := mainH - pad.Top - pad.Bottom
			cyKioskTestAssertSize(t, "Content MinSize", content.MinSize(), fyne.NewSize(600, 500))
			cyKioskTestAssertPosSize(t, "Content", content,
				fyne.NewPos(pad.Left, pad.Top), fyne.NewSize(innerW, innerH))

			// 左右内边距按传入 Padding（默认 Wide 为 14；Compact 显式传 10）。
			if got := content.Position().X; got != pad.Left {
				t.Errorf("content left padding = %v, want %v", got, pad.Left)
			}
			if got := w - content.Position().X - content.Size().Width; got != pad.Right {
				t.Errorf("content right padding = %v, want %v", got, pad.Right)
			}

			// C30 叠层宿主与窗口同尺寸，且不改变 Main 布局高度。
			if shell.Overlay() != overlay {
				t.Errorf("Overlay() = %p, want %p", shell.Overlay(), overlay)
			}
			cyKioskTestAssertSize(t, "OverlayHost size", overlay.Size(), tc.size)
			if idxCol, idxOverlay := cyKioskTestIndex(shell.root.Objects, shell.column), cyKioskTestIndex(shell.root.Objects, overlay.viewObject()); idxOverlay != idxCol+1 {
				t.Errorf("layer order: column=%d overlay=%d, want overlay directly above column", idxCol, idxOverlay)
			}
		})
	}
}

// TC-C03-02：告警条显隐切换重算主区高度，再次显示恢复占位。
func TestCyKioskShell_TC_C03_02(t *testing.T) {
	test.NewTempApp(t)

	cases := []struct {
		name    string
		size    fyne.Size
		padding CyInsets
		wantPad CyInsets
	}{
		{"1920x1080", fyne.NewSize(1920, 1080), CyInsets{}, cyKioskTestWidePad()},
		{"1366x768", fyne.NewSize(1366, 768), cyKioskTestCompactPad(), cyKioskTestCompactPad()},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			alert := cyKioskTestBox(fyne.NewSize(400, 44))
			content := cyKioskTestBox(fyne.NewSize(500, 300))
			shell, _ := cyKioskTestMountWithTopBar(t, CyKioskShellOptions{
				AlertBar:     alert,
				AlertVisible: true,
				Content:      content,
				Padding:      tc.padding,
			}, tc.size)

			w := tc.size.Width
			h := tc.size.Height
			pad := tc.wantPad
			innerW := w - pad.Left - pad.Right
			innerHWithAlert := h - (76 + 8 + 44 + 8) - pad.Top - pad.Bottom
			innerHWithoutAlert := h - 76 - pad.Top - pad.Bottom

			// 可见时占位。
			if len(shell.alertHolder.Objects) != 1 || shell.alertHolder.Objects[0] != alert {
				t.Fatalf("alertHolder objects = %v, want [AlertBar]", shell.alertHolder.Objects)
			}
			cyKioskTestAssertPosSize(t, "Main(visible)", shell.main,
				fyne.NewPos(0, 136), fyne.NewSize(w, h-136))
			cyKioskTestAssertPosSize(t, "Content(visible)", content,
				fyne.NewPos(pad.Left, pad.Top), fyne.NewSize(innerW, innerHWithAlert))

			// 隐藏：不占高度，Main 上移并扩展。
			shell.SetAlertVisible(false)
			if len(shell.alertHolder.Objects) != 0 {
				t.Fatalf("alertHolder objects after hide = %v, want empty", shell.alertHolder.Objects)
			}
			cyKioskTestAssertPosSize(t, "alertRow(hidden)", shell.alertRow,
				fyne.NewPos(0, 76), fyne.NewSize(w, 0))
			cyKioskTestAssertPosSize(t, "Main(hidden)", shell.main,
				fyne.NewPos(0, 76), fyne.NewSize(w, h-76))
			cyKioskTestAssertPosSize(t, "Content(hidden)", content,
				fyne.NewPos(pad.Left, pad.Top), fyne.NewSize(innerW, innerHWithoutAlert))
			if innerHWithoutAlert <= innerHWithAlert {
				t.Fatalf("test setup invalid: hidden content height %v should exceed visible height %v", innerHWithoutAlert, innerHWithAlert)
			}
			wantMinW := shell.topBar.MinSize().Width
			if w500 := float32(500) + pad.Left + pad.Right; w500 > wantMinW {
				wantMinW = w500
			}
			wantMinWithoutAlert := fyne.NewSize(wantMinW, 76+300+pad.Top+pad.Bottom)
			cyKioskTestAssertSize(t, "MinSize(hidden)", shell.MinSize(), wantMinWithoutAlert)

			// 再次显示：恢复占位。
			shell.SetAlertVisible(true)
			if len(shell.alertHolder.Objects) != 1 || shell.alertHolder.Objects[0] != alert {
				t.Fatalf("alertHolder objects after show = %v, want [AlertBar]", shell.alertHolder.Objects)
			}
			cyKioskTestAssertPosSize(t, "Main(restored)", shell.main,
				fyne.NewPos(0, 136), fyne.NewSize(w, h-136))
			cyKioskTestAssertPosSize(t, "Content(restored)", content,
				fyne.NewPos(pad.Left, pad.Top), fyne.NewSize(innerW, innerHWithAlert))

			// SetAlert(nil) 等价空态；再次注入后按当前 AlertVisible 恢复占位。
			shell.SetAlert(nil)
			if len(shell.alertHolder.Objects) != 0 {
				t.Fatalf("alertHolder objects after SetAlert(nil) = %v, want empty", shell.alertHolder.Objects)
			}
			cyKioskTestAssertPosSize(t, "Main(alert nil)", shell.main,
				fyne.NewPos(0, 76), fyne.NewSize(w, h-76))

			alert2 := cyKioskTestBox(fyne.NewSize(300, 30))
			shell.SetAlert(alert2)
			if len(shell.alertHolder.Objects) != 1 || shell.alertHolder.Objects[0] != alert2 {
				t.Fatalf("alertHolder objects after SetAlert(new) = %v, want [new alert]", shell.alertHolder.Objects)
			}
			cyKioskTestAssertPosSize(t, "new AlertBar", alert2,
				fyne.NewPos(0, 8), fyne.NewSize(w-pad.Left-pad.Right, 30))
			cyKioskTestAssertPosSize(t, "Main(new alert)", shell.main,
				fyne.NewPos(0, 76+8+30+8), fyne.NewSize(w, h-(76+8+30+8)))
		})
	}
}

// TC-C03-03：ShowLogin=true 时登录层全屏并吞掉对下层按钮的点击。
func TestCyKioskShell_TC_C03_03(t *testing.T) {
	test.NewTempApp(t)

	cases := []struct {
		name    string
		size    fyne.Size
		padding CyInsets
		wantPad CyInsets
	}{
		{"1920x1080", fyne.NewSize(1920, 1080), CyInsets{}, cyKioskTestWidePad()},
		{"1366x768", fyne.NewSize(1366, 768), cyKioskTestCompactPad(), cyKioskTestCompactPad()},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			lower := newCyKioskTestTappable(fyne.NewSize(300, 200))
			loginBtn := newCyKioskTestTappable(fyne.NewSize(120, 44))
			loginBtn.Move(fyne.NewPos(10, 10))
			loginBtn.Resize(fyne.NewSize(120, 44))
			loginLayer := container.NewWithoutLayout(loginBtn)
			loginBg := cyKioskTestBox(fyne.NewSize(200, 200))
			overlay := NewCyOverlayHost(CyOverlayHostOptions{})

			shell := NewCyKioskShell(CyKioskShellOptions{
				TopBar:      NewCyTopBar(CyTopBarOptions{}),
				Content:     lower,
				OverlayHost: overlay,
				LoginLayer:  container.NewStack(loginBg, loginLayer),
				ShowLogin:   true,
				Padding:     tc.padding,
			})
			w := cyKioskTestMount(t, shell, tc.size)
			c := w.Canvas()

			pad := tc.wantPad
			innerW := tc.size.Width - pad.Left - pad.Right
			innerH := tc.size.Height - 76 - pad.Top - pad.Bottom
			cyKioskTestAssertPosSize(t, "lower content", lower,
				fyne.NewPos(pad.Left, pad.Top), fyne.NewSize(innerW, innerH))

			// 登录层占满窗口且位于根 Stack 最上层。
			if idxLogin := cyKioskTestIndex(shell.root.Objects, shell.loginOverlay); idxLogin != len(shell.root.Objects)-1 {
				t.Fatalf("login overlay layer index = %d, want topmost %d", idxLogin, len(shell.root.Objects)-1)
			}
			cyKioskTestAssertSize(t, "loginOverlay size", shell.loginOverlay.Size(), tc.size)
			cyKioskTestAssertSize(t, "loginBlocker size", shell.loginBlocker.Size(), tc.size)
			cyKioskTestAssertSize(t, "loginLayer size", loginBg.Size(), tc.size)
			cyKioskTestAssertPosSize(t, "loginOverlay", shell.loginOverlay, fyne.NewPos(0, 0), tc.size)

			// 下层按钮中心位置连续点击 10 次，全部被登录层吞掉。
			lowerCenter := fyne.NewPos(
				pad.Left+innerW/2,
				76+pad.Top+innerH/2,
			)
			for i := 0; i < 10; i++ {
				test.TapCanvas(c, lowerCenter)
			}
			if lower.taps != 0 {
				t.Fatalf("lower button taps while ShowLogin=true = %d, want 0 (all 10 taps swallowed)", lower.taps)
			}

			// 登录层自己的可交互控件仍可点击（未被拦截层错误遮挡）。
			test.TapCanvas(c, fyne.NewPos(70, 32))
			if loginBtn.taps != 1 {
				t.Fatalf("login button taps = %d, want 1", loginBtn.taps)
			}

			// 关闭登录层后同坐标点击可命中下层按钮，证明坐标有效。
			shell.SetShowLogin(false)
			if cyKioskTestContains(shell.root.Objects, shell.loginOverlay) {
				t.Fatal("loginOverlay must not be in root layers when ShowLogin=false")
			}
			test.TapCanvas(c, lowerCenter)
			if lower.taps != 1 {
				t.Fatalf("lower button taps after ShowLogin=false = %d, want 1", lower.taps)
			}

			// 再次显示登录层后重新拦截。
			shell.SetShowLogin(true)
			cyKioskTestAssertSize(t, "loginOverlay size(again)", shell.loginOverlay.Size(), tc.size)
			cyKioskTestAssertSize(t, "loginBlocker size(again)", shell.loginBlocker.Size(), tc.size)
			for i := 0; i < 10; i++ {
				test.TapCanvas(c, lowerCenter)
			}
			if lower.taps != 1 {
				t.Fatalf("lower button taps after re-show login = %d, want 1", lower.taps)
			}
		})
	}

	t.Run("nil-login-layer-does-not-block", func(t *testing.T) {
		lower := newCyKioskTestTappable(fyne.NewSize(300, 200))
		shell := NewCyKioskShell(CyKioskShellOptions{
			TopBar:     NewCyTopBar(CyTopBarOptions{}),
			Content:    lower,
			ShowLogin:  true,
			LoginLayer: nil,
		})
		w := cyKioskTestMount(t, shell, fyne.NewSize(1366, 768))
		for _, o := range shell.root.Objects {
			if o == shell.loginOverlay {
				t.Fatal("loginOverlay must not be mounted when LoginLayer is nil")
			}
		}
		if shell.loginOverlay != nil {
			t.Fatal("loginOverlay should be nil when LoginLayer is nil")
		}
		pad := cyKioskTestWidePad()
		innerW := float32(1366) - pad.Left - pad.Right
		innerH := float32(768) - 76 - pad.Top - pad.Bottom
		test.TapCanvas(w.Canvas(), fyne.NewPos(pad.Left+innerW/2, 76+pad.Top+innerH/2))
		if lower.taps != 1 {
			t.Fatalf("lower taps with nil LoginLayer = %d, want 1", lower.taps)
		}
	})
}

// TC-C03-04：PageScroll=false 时内容最小高超过窗口，外壳不产生页面级滚动。
func TestCyKioskShell_TC_C03_04(t *testing.T) {
	test.NewTempApp(t)

	cases := []struct {
		name    string
		size    fyne.Size
		padding CyInsets
		wantPad CyInsets
	}{
		{"1920x1080", fyne.NewSize(1920, 1080), CyInsets{}, cyKioskTestWidePad()},
		{"1366x768", fyne.NewSize(1366, 768), cyKioskTestCompactPad(), cyKioskTestCompactPad()},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			content := cyKioskTestBox(fyne.NewSize(800, 1400))
			shell, w := cyKioskTestMountWithTopBar(t, CyKioskShellOptions{
				Content:    content,
				PageScroll: false,
				Padding:    tc.padding,
			}, tc.size)

			pad := tc.wantPad
			innerW := tc.size.Width - pad.Left - pad.Right
			innerH := tc.size.Height - 76 - pad.Top - pad.Bottom

			if content.MinSize().Height <= innerH {
				t.Fatalf("test setup invalid: content MinSize height %v should exceed available %v", content.MinSize().Height, innerH)
			}
			// 无页面级 Scroll。
			if len(shell.main.Objects) != 1 || shell.main.Objects[0] != content {
				t.Fatalf("main objects = %v, want direct [Content]", shell.main.Objects)
			}
			if _, isScroll := shell.main.Objects[0].(*container.Scroll); isScroll {
				t.Fatal("PageScroll=false must not mount a page-level Scroll")
			}
			if shell.scroll != nil {
				t.Fatal("PageScroll=false must not have created a scroll wrapper")
			}
			// 外壳不随内容 MinSize 撑高或滚动，内容被约束在主区可用高度内。
			cyKioskTestAssertSize(t, "shell size", shell.Size(), tc.size)
			cyKioskTestAssertPosSize(t, "Main", shell.main,
				fyne.NewPos(0, 76), fyne.NewSize(tc.size.Width, tc.size.Height-76))
			cyKioskTestAssertPosSize(t, "Content", content,
				fyne.NewPos(pad.Left, pad.Top), fyne.NewSize(innerW, innerH))
			if content.Size().Height < innerH {
				t.Fatalf("content height = %v, want constrained height %v", content.Size().Height, innerH)
			}

			// 在外壳上触发滚动事件不会移动内容（溢出由子卡片自身滚动承接）。
			center := fyne.NewPos(pad.Left+innerW/2, 76+pad.Top+innerH/2)
			test.Scroll(w.Canvas(), center, 0, -200)
			cyKioskTestAssertPosSize(t, "Content after scroll event", content,
				fyne.NewPos(pad.Left, pad.Top), fyne.NewSize(innerW, innerH))
			if shell.scroll != nil {
				t.Fatal("scroll event must not create a page-level Scroll")
			}
		})
	}
}

// TC-C03-05：切到设备页 SetPageScroll(true) 后 Main 整体垂直滚动；切回任务页后不可整页滚动。
func TestCyKioskShell_TC_C03_05(t *testing.T) {
	test.NewTempApp(t)

	cases := []struct {
		name    string
		size    fyne.Size
		padding CyInsets
		wantPad CyInsets
	}{
		{"1920x1080", fyne.NewSize(1920, 1080), CyInsets{}, cyKioskTestWidePad()},
		{"1366x768", fyne.NewSize(1366, 768), cyKioskTestCompactPad(), cyKioskTestCompactPad()},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			tasks := cyKioskTestBox(fyne.NewSize(500, 300))
			device := cyKioskTestBox(fyne.NewSize(700, 1400))
			shell, w := cyKioskTestMountWithTopBar(t, CyKioskShellOptions{
				Content:    tasks,
				PageScroll: false,
				Padding:    tc.padding,
			}, tc.size)

			pad := tc.wantPad
			innerW := tc.size.Width - pad.Left - pad.Right
			innerH := tc.size.Height - 76 - pad.Top - pad.Bottom

			// 初始任务页：不滚动。
			if len(shell.main.Objects) != 1 || shell.main.Objects[0] != tasks {
				t.Fatalf("initial main objects = %v, want direct [tasks]", shell.main.Objects)
			}
			cyKioskTestAssertPosSize(t, "tasks initial", tasks,
				fyne.NewPos(pad.Left, pad.Top), fyne.NewSize(innerW, innerH))

			// 控制器先 SetContent(device)，此时仍 PageScroll=false。
			shell.SetContent(device)
			if len(shell.main.Objects) != 1 || shell.main.Objects[0] != device {
				t.Fatalf("main objects after SetContent(device) = %v, want direct [device]", shell.main.Objects)
			}
			cyKioskTestAssertPosSize(t, "device before scroll", device,
				fyne.NewPos(pad.Left, pad.Top), fyne.NewSize(innerW, innerH))

			// 再 SetPageScroll(true)：Main 内包垂直 Scroll，内容自适应最小高度展开。
			shell.SetPageScroll(true)
			if len(shell.main.Objects) != 1 {
				t.Fatalf("main objects after SetPageScroll(true) len = %d, want 1", len(shell.main.Objects))
			}
			sc, ok := shell.main.Objects[0].(*container.Scroll)
			if !ok {
				t.Fatalf("main object after SetPageScroll(true) = %T, want *container.Scroll", shell.main.Objects[0])
			}
			if sc.Direction != container.ScrollVerticalOnly {
				t.Errorf("scroll direction = %v, want container.ScrollVerticalOnly (%v)", sc.Direction, container.ScrollVerticalOnly)
			}
			if sc.Content != device {
				t.Fatalf("scroll content = %p, want device %p", sc.Content, device)
			}
			cyKioskTestAssertPosSize(t, "Scroll", sc,
				fyne.NewPos(pad.Left, pad.Top), fyne.NewSize(innerW, innerH))
			if device.Size().Height < device.MinSize().Height {
				t.Fatalf("device content height = %v, want >= MinSize %v (self-adaptive expansion)", device.Size().Height, device.MinSize().Height)
			}
			if device.Size().Height <= innerH {
				t.Fatalf("device content height = %v, want > viewport %v", device.Size().Height, innerH)
			}

			// 垂直滚动生效。
			scrollCenter := fyne.NewPos(pad.Left+innerW/2, 76+pad.Top+innerH/2)
			test.Scroll(w.Canvas(), scrollCenter, 0, -120)
			if sc.Offset.Y <= 0 {
				t.Fatalf("scroll offset Y after scrolling = %v, want > 0", sc.Offset.Y)
			}
			// 外壳未重建：root/column/main 指针稳定。
			if shell.root == nil || shell.column == nil || shell.main == nil {
				t.Fatal("shell internals must stay allocated after scroll toggle")
			}

			// 切回任务页：SetContent(tasks) → SetPageScroll(false)。
			shell.SetContent(tasks)
			if sc.Content != tasks {
				t.Fatalf("scroll content after SetContent(tasks) = %p, want tasks %p", sc.Content, tasks)
			}
			shell.SetPageScroll(false)
			if len(shell.main.Objects) != 1 {
				t.Fatalf("main objects after SetPageScroll(false) len = %d, want 1", len(shell.main.Objects))
			}
			if _, isScroll := shell.main.Objects[0].(*container.Scroll); isScroll {
				t.Fatal("PageScroll=false must remove page-level Scroll")
			}
			if shell.main.Objects[0] != tasks {
				t.Fatalf("main object after SetPageScroll(false) = %T, want tasks", shell.main.Objects[0])
			}
			cyKioskTestAssertPosSize(t, "tasks restored", tasks,
				fyne.NewPos(pad.Left, pad.Top), fyne.NewSize(innerW, innerH))

			// 切回后滚动事件不再生效。
			test.Scroll(w.Canvas(), scrollCenter, 0, -120)
			cyKioskTestAssertPosSize(t, "tasks after scroll event", tasks,
				fyne.NewPos(pad.Left, pad.Top), fyne.NewSize(innerW, innerH))
		})
	}
}

// 边界补充：全 nil 输入、负 Padding、Overlay() 与日志不 panic。
func TestCyKioskShell_EdgeNilAndInvalidInput(t *testing.T) {
	test.NewTempApp(t)

	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(prev) })

	shell := NewCyKioskShell(CyKioskShellOptions{
		Padding: CyInsets{Top: -1, Right: -2, Bottom: -3, Left: -4},
	})
	if shell.Overlay() != nil {
		t.Error("Overlay() should be nil when not provided")
	}
	if !strings.Contains(buf.String(), "[C03]") {
		t.Errorf("clamped padding should log with [C03] prefix, got %q", buf.String())
	}
	w := cyKioskTestMount(t, shell, fyne.NewSize(1366, 768))
	// 负值钳制为 0；最小尺寸 = 顶栏 76 + 0（无内容）。
	cyKioskTestAssertSize(t, "nil shell MinSize", shell.MinSize(), fyne.NewSize(0, 76))
	cyKioskTestAssertSize(t, "nil shell size", shell.Size(), fyne.NewSize(1366, 768))

	// nil 内容下的各种 setter 均不 panic。
	shell.SetAlert(nil)
	shell.SetAlertVisible(true)
	shell.SetAlertVisible(false)
	shell.SetContent(nil)
	shell.SetPageScroll(true)
	shell.SetPageScroll(false)
	shell.SetShowLogin(true)
	shell.SetShowLogin(false)
	shell.Refresh()
	_ = w
}
