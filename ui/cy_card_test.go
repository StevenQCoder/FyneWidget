package ui

import (
	"image/color"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
)

// cyCardTestTheme 通过 Breakpoint() 模拟 Wide / Compact 断点（规格 §1.4）。
type cyCardTestTheme struct {
	fyne.Theme
	bp Breakpoint
}

func (t cyCardTestTheme) Breakpoint() Breakpoint { return t.bp }

func cyCardTestUseBreakpoint(t *testing.T, bp Breakpoint) {
	t.Helper()
	test.ApplyTheme(t, cyCardTestTheme{Theme: test.Theme(), bp: bp})
}

func cyCardTestBox(w, h float32) *canvas.Rectangle {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(w, h))
	return r
}

func cyCardTestLayout(card *CyCard, size fyne.Size) *cyCardRenderer {
	r := test.WidgetRenderer(card).(*cyCardRenderer)
	card.Resize(size)
	r.Layout(size)
	return r
}

func cyCardTestNRGBA(c color.Color) color.NRGBA {
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func cyCardTestAssertColor(t *testing.T, name string, got color.Color, want color.NRGBA) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s color is nil, want %+v", name, want)
	}
	if n := cyCardTestNRGBA(got); n != want {
		t.Errorf("%s color = %+v, want %+v", name, n, want)
	}
}

func cyCardTestApprox(t *testing.T, name string, got, want float32) {
	t.Helper()
	if diff := got - want; diff > 0.01 || diff < -0.01 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func cyCardTestApproxSize(t *testing.T, name string, got, want fyne.Size) {
	t.Helper()
	cyCardTestApprox(t, name+".Width", got.Width, want.Width)
	cyCardTestApprox(t, name+".Height", got.Height, want.Height)
}

func cyCardTestContainsObject(objs []fyne.CanvasObject, target fyne.CanvasObject) bool {
	return slices.Contains(objs, target)
}

// TC-C05-01：给定 Title/Subtitle/Icon/HeaderTools/Body，布局后应渲染卡头与主体，
// MinSize 等于各段最小值之和；两档分辨率（Wide 1920×1080、Compact 1366×768）各验证一次。
func TestCyCard_TC_C05_01(t *testing.T) {
	cases := []struct {
		name    string
		bp      Breakpoint
		canvas  fyne.Size
		compact bool
	}{
		{"wide_1920x1080", BPWide, fyne.NewSize(1920, 1080), false},
		{"compact_1366x768", BPCompact, fyne.NewSize(1366, 768), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyCardTestUseBreakpoint(t, tc.bp)

			title := "统计信息"
			subtitle := "发货 / 打印中 / 待打印 / 已打印"
			body := cyCardTestBox(200, 120)
			tools := cyCardTestBox(90, 30)
			card := NewCyCard(CyCardOptions{
				Title:       title,
				Subtitle:    subtitle,
				Icon:        "activity",
				HeaderTools: tools,
				Body:        body,
				Scrollable:  false,
			})
			r := cyCardTestLayout(card, tc.canvas)

			wantPadV := float32(12)
			wantPadH := float32(14)
			wantTitleSize := float32(15)
			wantIconSize := float32(17)
			if tc.compact {
				wantPadV = 9
				wantPadH = 12
				wantTitleSize = 14
				wantIconSize = 15
			}
			titleStyle := fyne.TextStyle{Bold: true}
			titleM := fyne.MeasureText(title, wantTitleSize, titleStyle)
			subM := fyne.MeasureText(subtitle, cyCardSubtitleSize, fyne.TextStyle{})
			toolsM := tools.MinSize()

			leftTextH := titleM.Height
			if !tc.compact {
				leftTextH += cyCardTitleSubGap + subM.Height
			}
			contentH := leftTextH
			if wantIconSize > contentH {
				contentH = wantIconSize
			}
			if toolsM.Height > contentH {
				contentH = toolsM.Height
			}
			expectedHeaderH := contentH + 2*wantPadV
			expectedMinH := expectedHeaderH + cyCardBorderWidth + body.MinSize().Height

			maxTextW := titleM.Width
			if !tc.compact && subM.Width > maxTextW {
				maxTextW = subM.Width
			}
			expectedHeaderMinW := wantPadH*2 + wantIconSize + cyCardIconTextGap + maxTextW + cyCardLeftToolsGap + toolsM.Width
			expectedMinW := expectedHeaderMinW
			if body.MinSize().Width > expectedMinW {
				expectedMinW = body.MinSize().Width
			}

			min := card.MinSize()
			cyCardTestApprox(t, "MinSize.Height", min.Height, expectedMinH)
			cyCardTestApprox(t, "MinSize.Width", min.Width, expectedMinW)

			// 卡头整体
			if !card.cyCardHasHeader() {
				t.Fatal("card should have header")
			}
			cyCardTestApprox(t, "headerBlockHeight", r.headerBlockHeight, expectedHeaderH)
			if !r.headerLine.Visible() {
				t.Error("header divider should be visible")
			}
			cyCardTestAssertColor(t, "headerLine", r.headerLine.FillColor, color.NRGBA{R: 0xe5, G: 0xe9, B: 0xf0, A: 0xff})
			cyCardTestApprox(t, "headerLine.Y", r.headerLine.Position().Y, expectedHeaderH)

			// 图标：主色 + 尺寸，垂直居中于卡头内容区
			if r.icon == nil {
				t.Fatal("icon should be created for non-empty Icon")
			}
			if !r.icon.Visible() {
				t.Error("icon should be visible")
			}
			cyCardTestApproxSize(t, "icon.MinSize", r.icon.MinSize(), fyne.NewSize(wantIconSize, wantIconSize))
			cyCardTestApprox(t, "icon.X", r.icon.Position().X, wantPadH)
			cyCardTestApprox(t, "icon.Y", r.icon.Position().Y, wantPadV+(contentH-wantIconSize)/2)

			// 标题
			if !r.titleText.Visible() {
				t.Error("title should be visible")
			}
			if r.titleText.Text != title {
				t.Errorf("titleText.Text = %q, want %q", r.titleText.Text, title)
			}
			cyCardTestApprox(t, "titleText.TextSize", r.titleText.TextSize, wantTitleSize)
			if !r.titleText.TextStyle.Bold {
				t.Error("title should be bold")
			}
			cyCardTestAssertColor(t, "titleText", r.titleText.Color, color.NRGBA{R: 0x1a, G: 0x24, B: 0x34, A: 0xff})
			cyCardTestApprox(t, "titleText.X", r.titleText.Position().X, wantPadH+wantIconSize+cyCardIconTextGap)
			cyCardTestApprox(t, "titleText.Y", r.titleText.Position().Y, wantPadV+(contentH-leftTextH)/2)

			// 副标题：Wide 显示 12px text3；Compact 隐藏且不占高
			if tc.compact {
				if r.subtitleText.Visible() {
					t.Error("subtitle should be hidden in compact breakpoint")
				}
			} else {
				if !r.subtitleText.Visible() {
					t.Error("subtitle should be visible in wide breakpoint")
				}
				if r.subtitleText.Text != subtitle {
					t.Errorf("subtitleText.Text = %q, want %q", r.subtitleText.Text, subtitle)
				}
				cyCardTestApprox(t, "subtitleText.TextSize", r.subtitleText.TextSize, 12)
				cyCardTestAssertColor(t, "subtitleText", r.subtitleText.Color, color.NRGBA{R: 0x8d, G: 0x99, B: 0xaa, A: 0xff})
				cyCardTestApprox(t, "subtitleText.X", r.subtitleText.Position().X, wantPadH+wantIconSize+cyCardIconTextGap)
				cyCardTestApprox(t, "subtitleText.Y", r.subtitleText.Position().Y, wantPadV+(contentH-leftTextH)/2+titleM.Height+cyCardTitleSubGap)
			}

			// 工具区：优先保留 MinSize 宽，右侧垂直居中
			if !tools.Visible() {
				t.Error("header tools should be visible")
			}
			cyCardTestApprox(t, "tools.X", tools.Position().X, tc.canvas.Width-wantPadH-toolsM.Width)
			cyCardTestApprox(t, "tools.Y", tools.Position().Y, wantPadV+(contentH-toolsM.Height)/2)
			cyCardTestApproxSize(t, "tools.Size", tools.Size(), fyne.NewSize(toolsM.Width, toolsM.Height))

			// 主体：位于卡头分隔线之下，占满剩余区域
			cyCardTestApprox(t, "bodyTop", r.bodyTop, expectedHeaderH+cyCardBorderWidth)
			cyCardTestApprox(t, "body.Y", body.Position().Y, r.bodyTop)
			cyCardTestApprox(t, "body.X", body.Position().X, 0)
			cyCardTestApprox(t, "body.Width", body.Size().Width, tc.canvas.Width)
			cyCardTestApprox(t, "body.Height", body.Size().Height, tc.canvas.Height-r.bodyTop)

			// 底栏为空时不可见且不占高度
			if r.footerBg.Visible() || r.footerLine.Visible() {
				t.Error("footer should not be visible when Footer is nil")
			}
		})
	}
}

// TC-C05-02：Scrollable=true 且 Body 高 800、卡体可用高 300 时，主体位于垂直滚动容器内，
// 卡高不随内容增长，可滚动查看余下高度；Scrollable=false 时按内容报 MinSize。
func TestCyCard_TC_C05_02(t *testing.T) {
	cases := []struct {
		name    string
		bp      Breakpoint
		compact bool
	}{
		{"wide_1920x1080", BPWide, false},
		{"compact_1366x768", BPCompact, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyCardTestUseBreakpoint(t, tc.bp)

			body := cyCardTestBox(220, 800)
			card := NewCyCard(CyCardOptions{
				Title:      "即将执行的打印队列",
				Body:       body,
				Scrollable: true,
			})
			r := cyCardTestLayout(card, fyne.NewSize(400, 300))

			if r.scroll == nil {
				t.Fatal("Scrollable=true should wrap body in a scroll container")
			}
			if r.scroll.Content != body {
				t.Error("scroll.Content should be the injected body")
			}
			if r.scroll.Direction != fyne.ScrollVerticalOnly {
				t.Errorf("scroll.Direction = %v, want vertical only", r.scroll.Direction)
			}
			if !cyCardTestContainsObject(r.Objects(), r.scroll) {
				t.Error("renderer Objects should contain the scroll container")
			}
			if cyCardTestContainsObject(r.Objects(), body) {
				t.Error("body should be wrapped by scroll, not a top-level object")
			}

			// 卡高不随内容高度增长：800 高与 100 高的主体得到相同的 MinSize 高度。
			smallCard := NewCyCard(CyCardOptions{
				Title:      "即将执行的打印队列",
				Body:       cyCardTestBox(220, 100),
				Scrollable: true,
			})
			_ = test.WidgetRenderer(smallCard).(*cyCardRenderer)
			if card.MinSize().Height != smallCard.MinSize().Height {
				t.Errorf("scrollable MinSize.Height depends on content height: %v vs %v", card.MinSize().Height, smallCard.MinSize().Height)
			}
			if card.MinSize().Height >= 300 {
				t.Errorf("scrollable card MinSize.Height = %v, should not grow to content height 800", card.MinSize().Height)
			}

			// 布局到 300 高后，滚动区与主体区都不超过 300。
			if r.bodyTop < 0 || r.bodyTop+r.bodyHeight > 300.01 {
				t.Errorf("body area [%v, %v] exceeds available height 300", r.bodyTop, r.bodyTop+r.bodyHeight)
			}
			if r.scroll.Size().Height <= 0 || r.scroll.Size().Height > 300 {
				t.Errorf("scroll height = %v, want 0 < h <= 300", r.scroll.Size().Height)
			}
			if body.Size().Height < 800 {
				t.Errorf("scroll content height = %v, want >= 800 (content keeps full height)", body.Size().Height)
			}

			// 可滚动查看余下高度：内容高 800 - 视口高 > 0，偏移可达该值。
			remaining := body.Size().Height - r.scroll.Size().Height
			if remaining <= 0 {
				t.Fatalf("remaining scrollable distance = %v, want > 0", remaining)
			}
			r.scroll.ScrollToOffset(fyne.NewPos(0, remaining))
			if r.scroll.Offset.Y != remaining {
				t.Errorf("scroll offset = %v, want Y=%v", r.scroll.Offset, remaining)
			}

			// Scrollable=false 时主体按原尺寸展开，MinSize 反映内容高度。
			fixedBody := cyCardTestBox(220, 800)
			fixedCard := NewCyCard(CyCardOptions{
				Title:      "统计信息",
				Body:       fixedBody,
				Scrollable: false,
			})
			rf := cyCardTestLayout(fixedCard, fyne.NewSize(400, 900))
			if rf.scroll != nil {
				t.Error("Scrollable=false should not create a scroll container")
			}
			if !cyCardTestContainsObject(rf.Objects(), fixedBody) {
				t.Error("Scrollable=false body should be a top-level renderer object")
			}
			if fixedCard.MinSize().Height < 800 {
				t.Errorf("non-scrollable MinSize.Height = %v, want >= 800", fixedCard.MinSize().Height)
			}
			cyCardTestApprox(t, "fixed body height", fixedBody.Size().Height, 900-rf.bodyTop)
		})
	}
}

// TC-C05-03：调用 SetBody(newBody) 后，旧主体不再布局/绘制，新主体显示且滚动偏移归零；
// 同时验证非滚动模式下的主体替换与卡片对象不被重建。
func TestCyCard_TC_C05_03(t *testing.T) {
	cases := []struct {
		name string
		bp   Breakpoint
	}{
		{"wide_1920x1080", BPWide},
		{"compact_1366x768", BPCompact},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyCardTestUseBreakpoint(t, tc.bp)

			oldBody := cyCardTestBox(200, 600)
			card := NewCyCard(CyCardOptions{
				Title:      "主体替换",
				Body:       oldBody,
				Scrollable: true,
			})
			r := cyCardTestLayout(card, fyne.NewSize(400, 300))
			if r.scroll == nil || r.scroll.Content != oldBody {
				t.Fatal("initial scroll should wrap oldBody")
			}
			r.scroll.ScrollToOffset(fyne.NewPos(0, 150))
			if r.scroll.Offset.Y != 150 {
				t.Fatalf("setup scroll offset = %v, want 150", r.scroll.Offset.Y)
			}
			oldSize := oldBody.Size()

			newBody := cyCardTestBox(200, 500)
			card.SetBody(newBody)

			if card.body != newBody {
				t.Error("SetBody should update card body field")
			}
			if r.scroll == nil {
				t.Fatal("scroll container should still exist")
			}
			if r.scroll.Content != newBody {
				t.Error("new scroll.Content should be newBody")
			}
			if r.scroll.Offset != (fyne.Position{}) {
				t.Errorf("scroll offset after SetBody = %v, want (0,0)", r.scroll.Offset)
			}
			if cyCardTestContainsObject(r.Objects(), oldBody) {
				t.Error("old body should not remain in renderer Objects")
			}
			if cyCardTestContainsObject(r.Objects(), newBody) {
				t.Error("scrollable body should be wrapped, not a top-level object")
			}

			// 重新布局后：新主体被布局；旧主体尺寸不再变化（不参与布局）。
			r.Layout(fyne.NewSize(420, 340))
			if newBody.Size().Width <= 0 || newBody.Size().Height <= 0 {
				t.Errorf("new body not laid out: %v", newBody.Size())
			}
			if oldBody.Size() != oldSize {
				t.Errorf("old body was still laid out: size %v -> %v", oldSize, oldBody.Size())
			}

			// 非滚动模式：旧主体直接移出顶层对象，新主体进入顶层对象。
			oldDirect := cyCardTestBox(200, 100)
			cardDirect := NewCyCard(CyCardOptions{
				Title:      "直接主体",
				Body:       oldDirect,
				Scrollable: false,
			})
			rd := cyCardTestLayout(cardDirect, fyne.NewSize(300, 200))
			if !cyCardTestContainsObject(rd.Objects(), oldDirect) {
				t.Fatal("setup: oldDirect should be a top-level object")
			}
			newDirect := cyCardTestBox(200, 120)
			cardDirect.SetBody(newDirect)
			if cyCardTestContainsObject(rd.Objects(), oldDirect) {
				t.Error("old direct body should be removed from renderer Objects")
			}
			if !cyCardTestContainsObject(rd.Objects(), newDirect) {
				t.Error("new direct body should be present in renderer Objects")
			}
			if rd.body != newDirect || cardDirect.body != newDirect {
				t.Error("direct body replacement should update renderer and card")
			}
		})
	}
}

// TC-C05-04：Title/Subtitle/Icon 为空且 HeaderTools 为 nil 时不绘制卡头，主体占满整卡；
// CyCard 为只读容器，不实现 Tappable/Draggable。
func TestCyCard_TC_C05_04(t *testing.T) {
	cases := []struct {
		name   string
		bp     Breakpoint
		canvas fyne.Size
	}{
		{"wide_1920x1080", BPWide, fyne.NewSize(1920, 1080)},
		{"compact_1366x768", BPCompact, fyne.NewSize(1366, 768)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyCardTestUseBreakpoint(t, tc.bp)

			body := cyCardTestBox(200, 150)
			card := NewCyCard(CyCardOptions{Body: body})
			layoutSize := fyne.NewSize(600, 400)
			r := cyCardTestLayout(card, layoutSize)

			if card.cyCardHasHeader() {
				t.Fatal("card with empty header fields should not report header")
			}
			if r.headerBlockHeight != 0 || r.headerDividerH != 0 {
				t.Errorf("header should occupy no height: block=%v divider=%v", r.headerBlockHeight, r.headerDividerH)
			}
			if r.titleText.Visible() || r.subtitleText.Visible() {
				t.Error("title/subtitle should be hidden when no header")
			}
			if r.headerBg.Visible() || r.headerGrad.Visible() || r.headerLine.Visible() {
				t.Error("header background/divider should be hidden when no header")
			}
			if r.icon != nil {
				t.Error("icon object should not be created for empty Icon")
			}
			if r.headerTools != nil {
				t.Error("header tools should be nil")
			}
			if r.footerBg.Visible() || r.footerLine.Visible() {
				t.Error("footer should be hidden when Footer is nil")
			}

			// 主体占满整卡
			if r.bodyTop != 0 {
				t.Errorf("bodyTop = %v, want 0", r.bodyTop)
			}
			if body.Position() != (fyne.Position{}) {
				t.Errorf("body position = %v, want (0,0)", body.Position())
			}
			cyCardTestApproxSize(t, "body.Size", body.Size(), layoutSize)
			cyCardTestApproxSize(t, "MinSize", card.MinSize(), fyne.NewSize(200, 150))

			// 只读组件：不实现触摸交互接口
			if _, ok := any(card).(fyne.Tappable); ok {
				t.Error("CyCard must not implement fyne.Tappable")
			}
			if _, ok := any(card).(fyne.Draggable); ok {
				t.Error("CyCard must not implement fyne.Draggable")
			}

			// 空卡（无 body、无 header）不 panic
			empty := NewCyCard(CyCardOptions{})
			re := cyCardTestLayout(empty, fyne.NewSize(100, 60))
			if empty.MinSize().Height != 0 || empty.MinSize().Width != 0 {
				t.Errorf("empty card MinSize = %v, want zero", empty.MinSize())
			}
			if re.bodyTop != 0 {
				t.Errorf("empty card bodyTop = %v, want 0", re.bodyTop)
			}
		})
	}
}

// TC-C05-05：Emphasized=true 的描边为 #c9dbfb、底色仍为 surface，并叠加 primarySoft 顶线
// 与低透明度偏移圆角矩形阴影；普通卡 1px #e5e9f0 描边且无阴影/顶线；两者其余几何一致。
func TestCyCard_TC_C05_05(t *testing.T) {
	surface := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	border := color.NRGBA{R: 0xe5, G: 0xe9, B: 0xf0, A: 0xff}
	emphBorder := color.NRGBA{R: 0xc9, G: 0xdb, B: 0xfb, A: 0xff}
	primarySoft := color.NRGBA{R: 0xea, G: 0xf1, B: 0xff, A: 0xff}

	for _, tc := range []struct {
		name string
		bp   Breakpoint
	}{
		{"wide_1920x1080", BPWide},
		{"compact_1366x768", BPCompact},
	} {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyCardTestUseBreakpoint(t, tc.bp)

			size := fyne.NewSize(420, 300)
			normal := NewCyCard(CyCardOptions{
				Title:      "普通卡",
				Subtitle:   "说明",
				Icon:       "activity",
				Body:       cyCardTestBox(200, 100),
				Scrollable: false,
			})
			emphasized := NewCyCard(CyCardOptions{
				Title:      "普通卡",
				Subtitle:   "说明",
				Icon:       "activity",
				Body:       cyCardTestBox(200, 100),
				Scrollable: false,
				Emphasized: true,
			})
			rn := cyCardTestLayout(normal, size)
			re := cyCardTestLayout(emphasized, size)

			// 普通卡外框
			cyCardTestApprox(t, "normal.CornerRadius", rn.frame.CornerRadius, 12)
			cyCardTestApprox(t, "normal.StrokeWidth", rn.frame.StrokeWidth, 1)
			cyCardTestAssertColor(t, "normal.FillColor", rn.frame.FillColor, surface)
			cyCardTestAssertColor(t, "normal.StrokeColor", rn.frame.StrokeColor, border)
			if rn.shadowNear.Visible() || rn.shadowFar.Visible() || rn.topAccent.Visible() {
				t.Error("normal card should not draw emphasis shadow/top line")
			}

			// 强调卡外框：底色仍为 surface，描边 #c9dbfb 1px，圆角 12
			cyCardTestApprox(t, "emphasized.CornerRadius", re.frame.CornerRadius, 12)
			cyCardTestApprox(t, "emphasized.StrokeWidth", re.frame.StrokeWidth, 1)
			cyCardTestAssertColor(t, "emphasized.FillColor", re.frame.FillColor, surface)
			cyCardTestAssertColor(t, "emphasized.StrokeColor", re.frame.StrokeColor, emphBorder)

			// 强调卡附加 primarySoft 顶线与低透明度偏移圆角阴影
			if !re.topAccent.Visible() {
				t.Error("emphasized card top line should be visible")
			}
			cyCardTestAssertColor(t, "topAccent.FillColor", re.topAccent.FillColor, primarySoft)
			if re.topAccent.CornerRadius <= 0 {
				t.Error("emphasized top line should be rounded")
			}
			if !re.shadowNear.Visible() || !re.shadowFar.Visible() {
				t.Error("emphasized card shadows should be visible")
			}
			for _, sh := range []*canvas.Rectangle{re.shadowNear, re.shadowFar} {
				cyCardTestApprox(t, "shadow.CornerRadius", sh.CornerRadius, 12)
				a := cyCardTestNRGBA(sh.FillColor).A
				if a == 0 || a == 0xff {
					t.Errorf("shadow alpha = %d, want low transparency (0<a<255)", a)
				}
				if sh.Position().X <= 0 || sh.Position().Y <= 0 {
					t.Errorf("shadow should be offset, got %v", sh.Position())
				}
			}

			// 与普通卡仅上述视觉差异：几何与文本排布一致
			cyCardTestApprox(t, "headerBlockHeight", re.headerBlockHeight, rn.headerBlockHeight)
			cyCardTestApprox(t, "headerDividerH", re.headerDividerH, rn.headerDividerH)
			cyCardTestApprox(t, "bodyTop", re.bodyTop, rn.bodyTop)
			cyCardTestApprox(t, "bodyHeight", re.bodyHeight, rn.bodyHeight)
			cyCardTestApproxSize(t, "MinSize", emphasized.MinSize(), normal.MinSize())
			if re.titleText.Text != rn.titleText.Text || re.titleText.Position() != rn.titleText.Position() {
				t.Errorf("title layout differs: %q@%v vs %q@%v", re.titleText.Text, re.titleText.Position(), rn.titleText.Text, rn.titleText.Position())
			}
			if re.subtitleText.Text != rn.subtitleText.Text || re.subtitleText.Position() != rn.subtitleText.Position() {
				t.Errorf("subtitle layout differs: %q@%v vs %q@%v", re.subtitleText.Text, re.subtitleText.Position(), rn.subtitleText.Text, rn.subtitleText.Position())
			}
		})
	}
}

// 卡头渐变、底栏 10×14 内边距、surface2 底与 1px 上边框。
func TestCyCard_HeaderGradientAndFooter(t *testing.T) {
	test.NewTempApp(t)
	cyCardTestUseBreakpoint(t, BPWide)

	body := cyCardTestBox(200, 150)
	footer := cyCardTestBox(120, 40)
	card := NewCyCard(CyCardOptions{
		Title:          "纸张配置",
		HeaderGradient: true,
		Body:           body,
		Scrollable:     false,
		Footer:         footer,
	})
	layoutSize := fyne.NewSize(500, 450)
	r := cyCardTestLayout(card, layoutSize)

	// 卡头渐变 #f5f9ff → #fff（纵向）
	if !r.headerGrad.Visible() {
		t.Error("header gradient should be visible")
	}
	if r.headerBg.Visible() {
		t.Error("plain header background should be hidden when HeaderGradient=true")
	}
	cyCardTestAssertColor(t, "gradient.StartColor", r.headerGrad.StartColor, color.NRGBA{R: 0xf5, G: 0xf9, B: 0xff, A: 0xff})
	cyCardTestAssertColor(t, "gradient.EndColor", r.headerGrad.EndColor, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
	cyCardTestApprox(t, "gradient.X", r.headerGrad.Position().X, 1)
	cyCardTestApprox(t, "gradient.Y", r.headerGrad.Position().Y, 1)
	cyCardTestApprox(t, "gradient.Width", r.headerGrad.Size().Width, layoutSize.Width-2)
	cyCardTestApprox(t, "gradient.Height", r.headerGrad.Size().Height, r.headerBlockHeight-1)

	// 普通卡头背景（无渐变）为 surface
	plainCard := NewCyCard(CyCardOptions{Title: "普通", Body: cyCardTestBox(100, 50)})
	rp := cyCardTestLayout(plainCard, fyne.NewSize(300, 200))
	if !rp.headerBg.Visible() || rp.headerGrad.Visible() {
		t.Error("plain header should show solid background and hide gradient")
	}
	cyCardTestAssertColor(t, "headerBg.FillColor", rp.headerBg.FillColor, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})

	// 底栏：60 高（内容 40 + 上/下 10），内边距 10×14，surface2 底 + 1px border 上边框
	const footerBlockH = 40 + 10 + 10
	cyCardTestApprox(t, "footerBlockHeight", r.footerBlockHeight, footerBlockH)
	cyCardTestApprox(t, "footerTop", r.footerTop, layoutSize.Height-footerBlockH)
	if !r.footerBg.Visible() || !r.footerLine.Visible() {
		t.Error("footer background/divider should be visible")
	}
	cyCardTestAssertColor(t, "footerBg.FillColor", r.footerBg.FillColor, color.NRGBA{R: 0xfa, G: 0xfb, B: 0xfd, A: 0xff})
	cyCardTestAssertColor(t, "footerLine.FillColor", r.footerLine.FillColor, color.NRGBA{R: 0xe5, G: 0xe9, B: 0xf0, A: 0xff})
	cyCardTestApprox(t, "footerLine.Y", r.footerLine.Position().Y, r.footerTop-1)
	cyCardTestApprox(t, "footerLine.Height", r.footerLine.Size().Height, 1)
	cyCardTestApprox(t, "footerBg.X", r.footerBg.Position().X, 1)
	cyCardTestApprox(t, "footerBg.Y", r.footerBg.Position().Y, r.footerTop)
	cyCardTestApprox(t, "footerBg.Width", r.footerBg.Size().Width, layoutSize.Width-2)
	cyCardTestApprox(t, "footerBg.Height", r.footerBg.Size().Height, footerBlockH)
	cyCardTestApprox(t, "footer.X", footer.Position().X, 14)
	cyCardTestApprox(t, "footer.Y", footer.Position().Y, r.footerTop+10)
	cyCardTestApproxSize(t, "footer.Size", footer.Size(), fyne.NewSize(layoutSize.Width-28, 40))
	cyCardTestApprox(t, "body bottom", r.bodyTop+r.bodyHeight, r.footerTop-1)

	// 底栏参与 MinSize（+ 底栏高 60 + 1px 分隔线）
	minWithFooter := card.MinSize().Height
	minPlain := rp.MinSize().Height
	if minWithFooter <= minPlain {
		t.Errorf("footer should contribute to MinSize: with footer=%v, without=%v", minWithFooter, minPlain)
	}

	// SetFooter(nil)：移除底栏并回收高度；外部指针仍有效
	card.SetFooter(nil)
	if r.footerBg.Visible() || r.footerLine.Visible() {
		t.Error("footer should hide after SetFooter(nil)")
	}
	if cyCardTestContainsObject(r.Objects(), footer) {
		t.Error("footer should be removed from Objects after SetFooter(nil)")
	}
	if r.footerBlockHeight != 0 {
		t.Errorf("footerBlockHeight after SetFooter(nil) = %v, want 0", r.footerBlockHeight)
	}
	cyCardTestApprox(t, "body bottom after footer removal", r.bodyTop+r.bodyHeight, layoutSize.Height)
	minWithoutFooter := card.MinSize().Height
	if diff := minWithFooter - minWithoutFooter; diff < footerBlockH {
		t.Errorf("MinSize should shrink by at least footer height after SetFooter(nil): before=%v after=%v", minWithFooter, minWithoutFooter)
	}
}

// 卡头 Update 方法与工具区优先保留/标题截断行为。
func TestCyCard_SetMethodsAndTruncation(t *testing.T) {
	test.NewTempApp(t)
	cyCardTestUseBreakpoint(t, BPWide)

	card := NewCyCard(CyCardOptions{
		Title:    "短标题",
		Subtitle: "副标题",
		Body:     cyCardTestBox(100, 80),
	})
	r := cyCardTestLayout(card, fyne.NewSize(400, 300))
	if r.titleText.Text != "短标题" || r.subtitleText.Text != "副标题" {
		t.Fatalf("unexpected initial texts: %q / %q", r.titleText.Text, r.subtitleText.Text)
	}

	card.SetTitle("新标题")
	if r.titleText.Text != "新标题" {
		t.Errorf("title after SetTitle = %q, want 新标题", r.titleText.Text)
	}
	card.SetSubtitle("新副标题")
	if r.subtitleText.Text != "新副标题" {
		t.Errorf("subtitle after SetSubtitle = %q, want 新副标题", r.subtitleText.Text)
	}
	// 清空标题与副标题后卡头隐藏（无图标/工具），主体上移。
	card.SetTitle("")
	card.SetSubtitle("")
	if card.cyCardHasHeader() {
		t.Error("card should have no header after clearing title/subtitle")
	}
	if r.headerBlockHeight != 0 {
		t.Errorf("headerBlockHeight after clear = %v, want 0", r.headerBlockHeight)
	}
	cyCardTestApprox(t, "bodyTop after clear", r.bodyTop, 0)

	// 工具区替换：传 nil 隐藏；替换后旧工具移出 Objects。
	tools1 := cyCardTestBox(80, 28)
	card.SetHeaderTools(tools1)
	if !card.cyCardHasHeader() || r.headerBlockHeight <= 0 {
		t.Fatal("setting header tools should show header")
	}
	if !cyCardTestContainsObject(r.Objects(), tools1) {
		t.Error("new tools should be in Objects")
	}
	tools2 := cyCardTestBox(60, 28)
	card.SetHeaderTools(tools2)
	if cyCardTestContainsObject(r.Objects(), tools1) || !cyCardTestContainsObject(r.Objects(), tools2) {
		t.Error("SetHeaderTools should swap old tools for new tools")
	}
	card.SetHeaderTools(nil)
	if cyCardTestContainsObject(r.Objects(), tools2) {
		t.Error("SetHeaderTools(nil) should remove tools from Objects")
	}
	if card.cyCardHasHeader() {
		t.Error("card should have no header after clearing tools")
	}

	// 标题过长 + 工具区较宽：工具区保留 MinSize 宽度，标题省略截断。
	longTitle := strings.Repeat("超长标题文本", 12)
	wideTools := cyCardTestBox(180, 40)
	card.SetTitle(longTitle)
	card.SetHeaderTools(wideTools)
	r.Layout(fyne.NewSize(420, 200))
	cyCardTestApprox(t, "tools.X", wideTools.Position().X, 420-14-180)
	cyCardTestApprox(t, "tools.Width", wideTools.Size().Width, 180)
	if !strings.HasSuffix(r.titleText.Text, "…") {
		t.Errorf("long title should be truncated with ellipsis, got %q", r.titleText.Text)
	}
	if strings.HasPrefix(r.titleText.Text, longTitle) {
		t.Error("truncated title should be shorter than the original")
	}
	// 截断后的标题宽度不超过可用文本区
	avail := r.titleText.Size().Width
	measured := fyne.MeasureText(r.titleText.Text, r.titleText.TextSize, r.titleText.TextStyle).Width
	if avail > 0 && measured > avail+0.01 {
		t.Errorf("truncated title width %v exceeds available %v", measured, avail)
	}
}

// 补充：窄列下标题优先——工具区在「标题最小宽」之外收缩，标题至少保留最小可读宽度。
func TestCyCard_TitlePriorityOnNarrow(t *testing.T) {
	test.NewTempApp(t)
	cyCardTestUseBreakpoint(t, BPWide)

	title := "已完成 / 已拦截"
	wideTools := cyCardTestBox(260, 40)
	card := NewCyCard(CyCardOptions{
		Title:       title,
		Icon:        "log",
		HeaderTools: wideTools,
		Body:        cyCardTestBox(100, 50),
	})
	r := cyCardTestLayout(card, fyne.NewSize(330, 200))

	// 标题文本区至少保留最小可读宽度。
	if got := r.titleText.Size().Width; got < cyCardMinTitleWidth-0.01 {
		t.Errorf("title text width = %v, want >= %v (title priority)", got, cyCardMinTitleWidth)
	}
	// 工具区被收缩到小于其 MinSize（260 → 剩余空间）。
	if got := wideTools.Size().Width; got >= 260-0.01 {
		t.Errorf("tools width = %v, want < 260 (shrunk on narrow card)", got)
	}
	// 工具区右缘仍贴合卡头右边距。
	cyCardTestApprox(t, "tools right edge", wideTools.Position().X+wideTools.Size().Width, 330-14)
	// 标题仍按需省略。
	if !strings.HasSuffix(r.titleText.Text, "…") {
		t.Errorf("title should truncate with ellipsis when still insufficient, got %q", r.titleText.Text)
	}
}

// 紧凑断点动态切换：副标题隐藏、内边距/字号/图标收紧，切回 Wide 恢复。
func TestCyCard_CompactBreakpointDynamic(t *testing.T) {
	test.NewTempApp(t)
	cyCardTestUseBreakpoint(t, BPWide)

	card := NewCyCard(CyCardOptions{
		Title:    "设备状态摘要",
		Subtitle: "设备模块信息 · 单屏总览",
		Icon:     "device",
		Body:     cyCardTestBox(150, 100),
	})
	r := cyCardTestLayout(card, fyne.NewSize(600, 400))
	wideHeaderH := r.headerBlockHeight
	if !r.subtitleText.Visible() {
		t.Fatal("subtitle should be visible at Wide")
	}
	cyCardTestApprox(t, "wide title size", r.titleText.TextSize, 15)
	cyCardTestApproxSize(t, "wide icon", r.icon.MinSize(), fyne.NewSize(17, 17))

	// 切换到 Compact（1366×768 档），不重建卡片
	cyCardTestUseBreakpoint(t, BPCompact)
	card.Refresh()
	if r.subtitleText.Visible() {
		t.Error("subtitle should be hidden in Compact")
	}
	cyCardTestApprox(t, "compact title size", r.titleText.TextSize, 14)
	cyCardTestApproxSize(t, "compact icon", r.icon.MinSize(), fyne.NewSize(15, 15))
	if r.headerBlockHeight >= wideHeaderH {
		t.Errorf("compact header height = %v, want < wide %v", r.headerBlockHeight, wideHeaderH)
	}
	// 紧凑内边距 9×12：图标 X=12
	cyCardTestApprox(t, "compact icon.X", r.icon.Position().X, 12)

	// 切回 Wide 恢复副标题与尺寸
	cyCardTestUseBreakpoint(t, BPWide)
	card.Refresh()
	if !r.subtitleText.Visible() {
		t.Error("subtitle should be visible again at Wide")
	}
	cyCardTestApprox(t, "restored title size", r.titleText.TextSize, 15)
	cyCardTestApprox(t, "restored header height", r.headerBlockHeight, wideHeaderH)
}

// 边界输入：BodyMinHeight<0 归 0、空主体 + Scrollable、无 body 卡不 panic。
func TestCyCard_EdgeCases(t *testing.T) {
	test.NewTempApp(t)
	cyCardTestUseBreakpoint(t, BPWide)

	card := NewCyCard(CyCardOptions{Title: "边界", BodyMinHeight: -50})
	if card.bodyMinHeight != 0 {
		t.Errorf("negative BodyMinHeight = %v, want 0", card.bodyMinHeight)
	}
	r := cyCardTestLayout(card, fyne.NewSize(300, 200))
	if r.bodyHeight <= 0 {
		t.Errorf("bodyHeight = %v, want > 0", r.bodyHeight)
	}

	// BodyMinHeight 占位（无 Body 时）
	emptyWithMin := NewCyCard(CyCardOptions{Title: "空态", BodyMinHeight: 90})
	_ = test.WidgetRenderer(emptyWithMin).(*cyCardRenderer)
	if emptyWithMin.MinSize().Height < 90 {
		t.Errorf("MinSize.Height = %v, want >= 90 (BodyMinHeight)", emptyWithMin.MinSize().Height)
	}

	// Scrollable=true 且 Body=nil 不 panic，空内容放入 Scroll
	scrollEmpty := NewCyCard(CyCardOptions{Title: "空滚动", Scrollable: true, BodyMinHeight: 120})
	rs := cyCardTestLayout(scrollEmpty, fyne.NewSize(300, 250))
	if rs.scroll == nil {
		t.Fatal("scroll should exist for Scrollable=true even when Body=nil")
	}
	if rs.scroll.Content == nil {
		t.Error("scroll content should be a non-nil empty placeholder")
	}
	if rs.scroll.MinSize().Height < 120 {
		t.Errorf("scroll min height = %v, want >= 120", rs.scroll.MinSize().Height)
	}
	if scrollEmpty.MinSize().Height < 120 {
		t.Errorf("card MinSize.Height = %v, want >= 120", scrollEmpty.MinSize().Height)
	}
}
