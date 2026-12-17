package ui

import (
	"image/color"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

type cyOptCardTestTheme struct {
	fyne.Theme
	bp Breakpoint
}

func (t cyOptCardTestTheme) Breakpoint() Breakpoint { return t.bp }

func cyOptCardTestUseBreakpoint(t *testing.T, bp Breakpoint) {
	t.Helper()
	test.NewTempApp(t)
	test.ApplyTheme(t, cyOptCardTestTheme{Theme: test.Theme(), bp: bp})
}

func cyOptCardTestNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func cyOptCardTestAssertColorExact(t *testing.T, name string, got color.Color, want color.NRGBA) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s color is nil, want %+v", name, want)
	}
	if n := cyOptCardTestNRGBA(got); n != want {
		t.Errorf("%s color = %+v, want %+v", name, n, want)
	}
}

func cyOptCardTestAssertColorFaded(t *testing.T, name string, got color.Color, base color.NRGBA, opacity float32) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s color is nil", name)
	}
	n := cyOptCardTestNRGBA(got)
	wantA := uint8(float32(base.A)*opacity + 0.5)
	if n.R != base.R || n.G != base.G || n.B != base.B || n.A != wantA {
		t.Errorf("%s color = %+v, want rgb(%d,%d,%d) alpha %d (opacity %.2f)", name, n, base.R, base.G, base.B, wantA, opacity)
	}
}

func cyOptCardTestApprox(t *testing.T, name string, got, want float32) {
	t.Helper()
	if diff := got - want; diff > 0.02 || diff < -0.02 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func cyOptCardTestLayout(t *testing.T, g *CyOptionCardGroup, width float32) *cyOptionCardGroupRenderer {
	t.Helper()
	r := test.WidgetRenderer(g).(*cyOptionCardGroupRenderer)
	h := g.MinSize().Height
	g.Resize(fyne.NewSize(width, h))
	r.Layout(fyne.NewSize(width, h))
	return r
}

func cyOptCardTestCardRenderer(t *testing.T, c *cyOptionCard) *cyOptionCardRenderer {
	t.Helper()
	return test.WidgetRenderer(c).(*cyOptionCardRenderer)
}

func cyOptCardTestProtocolItems() []OptionCard {
	return []OptionCard{
		{Value: "sse", Label: "SSE", Note: "默认 · 服务端事件推送", CompactNote: "默认 · 当前可用"},
		{Value: "rabbitmq", Label: "RabbitMQ", Note: "二期迭代", CompactNote: "二期迭代", Disabled: true, DisabledBadge: "二期迭代"},
		{Value: "mqtt", Label: "MQTT", Note: "二期迭代", CompactNote: "二期迭代", Disabled: true, DisabledBadge: "二期迭代"},
	}
}

var (
	cyOptCardTestPrimarySoft = color.NRGBA{R: 0xea, G: 0xf1, B: 0xff, A: 0xff}
	cyOptCardTestPrimaryEdge = color.NRGBA{R: 0xa9, G: 0xc3, B: 0xf5, A: 0xff}
	cyOptCardTestInnerEdge   = color.NRGBA{R: 0xc3, G: 0xd7, B: 0xfd, A: 0xff}
	cyOptCardTestPrimary     = color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0xff}
	cyOptCardTestSurface     = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	cyOptCardTestBorderStr   = color.NRGBA{R: 0xd6, G: 0xdc, B: 0xe6, A: 0xff}
	cyOptCardTestDisabledBg  = color.NRGBA{R: 0xf6, G: 0xf7, B: 0xf9, A: 0xff}
	cyOptCardTestBadgeBg     = color.NRGBA{R: 0xdc, G: 0xe9, B: 0xff, A: 0xff}
	cyOptCardTestDisBadgeBg  = color.NRGBA{R: 0xec, G: 0xef, B: 0xf3, A: 0xff}
	cyOptCardTestText        = color.NRGBA{R: 0x1a, G: 0x24, B: 0x34, A: 0xff}
	cyOptCardTestText2       = color.NRGBA{R: 0x5b, G: 0x68, B: 0x79, A: 0xff}
	cyOptCardTestText3       = color.NRGBA{R: 0x8d, G: 0x99, B: 0xaa, A: 0xff}
)

// TC-C23-01：协议 3 项 Value:"sse", Columns:3, Compact:false 布局后三卡等宽三列、间距 9；
// SSE 选中态（primarySoft 底、#a9c3f5 边、标题 primary、「当前」徽标）；RabbitMQ/MQTT 禁用（灰底、徽标）。
func TestCyOptionCardGroup_TC_C23_01(t *testing.T) {
	for _, tc := range []struct {
		name    string
		bp      Breakpoint
		compact bool
		width   float32
	}{
		{"wide_1920x1080", BPWide, false, 720},
		{"compact_1366x768", BPCompact, false, 600},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cyOptCardTestUseBreakpoint(t, tc.bp)
			if tc.compact {
				t.Fatal("unexpected compact")
			}
			g := NewCyOptionCardGroup(CyOptionCardGroupOptions{
				Items:   cyOptCardTestProtocolItems(),
				Value:   "sse",
				Columns: 3,
			})
			r := cyOptCardTestLayout(t, g, tc.width)

			cellW := (tc.width - 2*9) / 3
			if len(r.placements) != 3 {
				t.Fatalf("placements = %d, want 3", len(r.placements))
			}
			for i, p := range r.placements {
				cyOptCardTestApprox(t, "card.W", p.W, cellW)
				cyOptCardTestApprox(t, "card.X", p.X, float32(i)*(cellW+9))
				cyOptCardTestApprox(t, "card.Y", p.Y, 0)
				cyOptCardTestApprox(t, "card.H >= 66", p.H, 66)
			}

			// SSE 选中态。
			r0 := cyOptCardTestCardRenderer(t, g.cards[0])
			cyOptCardTestAssertColorExact(t, "sse.bg", r0.bg.FillColor, cyOptCardTestPrimarySoft)
			cyOptCardTestAssertColorExact(t, "sse.border", r0.bg.StrokeColor, cyOptCardTestPrimaryEdge)
			cyOptCardTestApprox(t, "sse.borderWidth", r0.bg.StrokeWidth, 1)
			cyOptCardTestApprox(t, "sse.radius", r0.bg.CornerRadius, 9)
			if !r0.inner.Visible() {
				t.Error("selected card inner stroke should be visible")
			}
			cyOptCardTestAssertColorExact(t, "sse.inner", r0.inner.StrokeColor, cyOptCardTestInnerEdge)
			cyOptCardTestApprox(t, "sse.innerWidth", r0.inner.StrokeWidth, 1)
			cyOptCardTestApprox(t, "sse.opacity", r0.opacity, 1)
			if len(r0.titleTexts) == 0 || strings.Join(r0.titleLines, "") != "SSE" {
				t.Fatalf("sse title lines = %v, want [SSE]", r0.titleLines)
			}
			cyOptCardTestAssertColorExact(t, "sse.title", r0.titleTexts[0].Color, cyOptCardTestPrimary)
			cyOptCardTestApprox(t, "sse.titleSize", r0.titleTexts[0].TextSize, 14)
			if !r0.titleTexts[0].TextStyle.Bold {
				t.Error("title should be bold")
			}
			if len(r0.noteTexts) == 0 || strings.Join(r0.noteLines, "") != "默认 · 服务端事件推送" {
				t.Errorf("sse note lines = %v", r0.noteLines)
			}
			cyOptCardTestAssertColorExact(t, "sse.note", r0.noteTexts[0].Color, cyOptCardTestText2)
			cyOptCardTestApprox(t, "sse.noteSize", r0.noteTexts[0].TextSize, 11.5)
			if r0.badgeLabel != "当前" {
				t.Errorf("sse badge = %q, want 当前", r0.badgeLabel)
			}
			if !r0.badgeBg.Visible() || !r0.badgeText.Visible() {
				t.Error("selected card badge should be visible")
			}
			cyOptCardTestAssertColorExact(t, "sse.badgeBg", r0.badgeBg.FillColor, cyOptCardTestBadgeBg)
			cyOptCardTestAssertColorExact(t, "sse.badgeText", r0.badgeText.Color, cyOptCardTestPrimary)
			cyOptCardTestApprox(t, "sse.badgeHeight", r0.badgeBg.Size().Height, 19)
			cyOptCardTestApprox(t, "sse.badgeFont", r0.badgeText.TextSize, 10.5)
			if r0.badgeX+r0.badgeW > cellW-r0.padH+0.02 {
				t.Errorf("badge overflows right padding: x=%v w=%v", r0.badgeX, r0.badgeW)
			}

			// RabbitMQ / MQTT 禁用态：灰底 #f6f7f9、0.66 不透明度、徽标「二期迭代」。
			for _, idx := range []int{1, 2} {
				rc := cyOptCardTestCardRenderer(t, g.cards[idx])
				cyOptCardTestAssertColorFaded(t, "disabled.bg", rc.bg.FillColor, cyOptCardTestDisabledBg, 0.66)
				cyOptCardTestAssertColorFaded(t, "disabled.border", rc.bg.StrokeColor, cyOptCardTestBorderStr, 0.66)
				cyOptCardTestApprox(t, "disabled.opacity", rc.opacity, 0.66)
				if rc.inner.Visible() {
					t.Error("disabled card inner stroke should be hidden")
				}
				cyOptCardTestAssertColorFaded(t, "disabled.title", rc.titleTexts[0].Color, cyOptCardTestText3, 0.66)
				if rc.badgeLabel != "二期迭代" {
					t.Errorf("disabled badge = %q, want 二期迭代", rc.badgeLabel)
				}
				cyOptCardTestAssertColorFaded(t, "disabled.badgeBg", rc.badgeBg.FillColor, cyOptCardTestDisBadgeBg, 0.66)
				cyOptCardTestAssertColorFaded(t, "disabled.badgeText", rc.badgeText.Color, cyOptCardTestText3, 0.66)
				if g.cards[idx].selected {
					t.Errorf("disabled card %d should not be selected", idx)
				}
			}
		})
	}
}

// TC-C23-02：Compact:true 时卡片最小高 54、内边距 6×8、标题 12.5、说明 10.5、间距 6；说明取 CompactNote。
func TestCyOptionCardGroup_TC_C23_02(t *testing.T) {
	for _, tc := range []struct {
		name    string
		bp      Breakpoint
		compact bool
	}{
		{"wide_1920x1080", BPWide, false},
		{"compact_1366x768", BPCompact, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cyOptCardTestUseBreakpoint(t, tc.bp)
			compactGroup := NewCyOptionCardGroup(CyOptionCardGroupOptions{
				Items:   cyOptCardTestProtocolItems(),
				Value:   "sse",
				Columns: 3,
				Compact: true,
			})
			r := cyOptCardTestLayout(t, compactGroup, 600)
			m := compactGroup.metrics()
			cyOptCardTestApprox(t, "compact.minHeight", m.minHeight, 54)
			cyOptCardTestApprox(t, "compact.padV", m.padV, 6)
			cyOptCardTestApprox(t, "compact.padH", m.padH, 8)
			cyOptCardTestApprox(t, "compact.titleSize", m.titleSize, 12.5)
			cyOptCardTestApprox(t, "compact.noteSize", m.noteSize, 10.5)
			cyOptCardTestApprox(t, "compact.gap", m.gap, 6)

			if len(r.placements) != 3 {
				t.Fatalf("placements = %d, want 3", len(r.placements))
			}
			for i, p := range r.placements {
				cyOptCardTestApprox(t, "compact.cardHeight", p.H, 54)
				if i > 0 {
					prev := r.placements[i-1]
					cyOptCardTestApprox(t, "compact.gap between cols", p.X-(prev.X+prev.W), 6)
				}
			}
			rc := cyOptCardTestCardRenderer(t, compactGroup.cards[0])
			cyOptCardTestApprox(t, "compact.card.padV", rc.padV, 6)
			cyOptCardTestApprox(t, "compact.card.padH", rc.padH, 8)
			cyOptCardTestApprox(t, "compact.card.titleSize", rc.titleSize, 12.5)
			cyOptCardTestApprox(t, "compact.card.noteSize", rc.noteSize, 10.5)
			cyOptCardTestApprox(t, "compact.titleText.Size", rc.titleTexts[0].TextSize, 12.5)
			cyOptCardTestApprox(t, "compact.noteText.Size", rc.noteTexts[0].TextSize, 10.5)
			if got := strings.Join(rc.noteLines, ""); got != "默认 · 当前可用" {
				t.Errorf("compact note = %q, want 默认 · 当前可用", got)
			}

			// 非紧凑：最小高 66、内边距 9×12、标题 14、说明 11.5、间距 9；说明取 Note。
			normal := NewCyOptionCardGroup(CyOptionCardGroupOptions{
				Items:   cyOptCardTestProtocolItems(),
				Value:   "sse",
				Columns: 3,
				Compact: false,
			})
			rn := cyOptCardTestLayout(t, normal, 600)
			if len(rn.placements) != 3 {
				t.Fatalf("normal placements = %d", len(rn.placements))
			}
			cyOptCardTestApprox(t, "normal.cardHeight", rn.placements[0].H, 66)
			cyOptCardTestApprox(t, "normal.gap", rn.placements[1].X-(rn.placements[0].X+rn.placements[0].W), 9)
			rn0 := cyOptCardTestCardRenderer(t, normal.cards[0])
			cyOptCardTestApprox(t, "normal.padV", rn0.padV, 9)
			cyOptCardTestApprox(t, "normal.padH", rn0.padH, 12)
			cyOptCardTestApprox(t, "normal.titleSize", rn0.titleSize, 14)
			cyOptCardTestApprox(t, "normal.noteSize", rn0.noteSize, 11.5)
			if got := strings.Join(rn0.noteLines, ""); got != "默认 · 服务端事件推送" {
				t.Errorf("normal note = %q, want 默认 · 服务端事件推送", got)
			}
		})
	}
}

// TC-C23-03：选中 sse 时点击禁用项 RabbitMQ → 不触发 OnChanged，选中态不变。
func TestCyOptionCardGroup_TC_C23_03(t *testing.T) {
	cyOptCardTestUseBreakpoint(t, BPWide)
	calls := 0
	g := NewCyOptionCardGroup(CyOptionCardGroupOptions{
		Items:     cyOptCardTestProtocolItems(),
		Value:     "sse",
		Columns:   3,
		OnChanged: func(string) { calls++ },
	})
	cyOptCardTestLayout(t, g, 720)

	test.Tap(g.cards[1])
	test.Tap(g.cards[2])

	if calls != 0 {
		t.Fatalf("OnChanged calls = %d, want 0", calls)
	}
	if g.selected != 0 || g.selectedValue() != "sse" {
		t.Fatalf("selected = %d / %q, want 0 / sse", g.selected, g.selectedValue())
	}
	r0 := cyOptCardTestCardRenderer(t, g.cards[0])
	cyOptCardTestAssertColorExact(t, "sse.bg unchanged", r0.bg.FillColor, cyOptCardTestPrimarySoft)
	r1 := cyOptCardTestCardRenderer(t, g.cards[1])
	cyOptCardTestAssertColorFaded(t, "rabbitmq.bg unchanged", r1.bg.FillColor, cyOptCardTestDisabledBg, 0.66)
}

// TC-C23-04：模式组 2 项选中「全量接收」时点击「按账套角色」→ OnChanged 调用一次并传入对应 Value；
// 再次点击已选项不回调。
func TestCyOptionCardGroup_TC_C23_04(t *testing.T) {
	cyOptCardTestUseBreakpoint(t, BPWide)
	var calls []string
	g := NewCyOptionCardGroup(CyOptionCardGroupOptions{
		Items: []OptionCard{
			{Value: "full", Label: "全量接收", Note: "默认 · 接收全部账套发货单"},
			{Value: "role", Label: "按账套角色", Note: "按账套角色过滤接收范围"},
		},
		Value:     "full",
		Columns:   2,
		OnChanged: func(v string) { calls = append(calls, v) },
	})
	r := cyOptCardTestLayout(t, g, 520)
	if len(r.placements) != 2 {
		t.Fatalf("placements = %d, want 2", len(r.placements))
	}
	cyOptCardTestApprox(t, "mode card width", r.placements[0].W, float32(520-9)/2)

	test.Tap(g.cards[1])
	if len(calls) != 1 || calls[0] != "role" {
		t.Fatalf("OnChanged calls = %v, want [role]", calls)
	}
	if g.selected != 1 || g.selectedValue() != "role" {
		t.Fatalf("selected = %d / %q, want 1 / role", g.selected, g.selectedValue())
	}
	cyOptCardTestAssertColorExact(t, "role.bg", cyOptCardTestCardRenderer(t, g.cards[1]).bg.FillColor, cyOptCardTestPrimarySoft)
	cyOptCardTestAssertColorExact(t, "full.bg", cyOptCardTestCardRenderer(t, g.cards[0]).bg.FillColor, cyOptCardTestSurface)

	// 再次点击已选项不回调。
	test.Tap(g.cards[1])
	if len(calls) != 1 {
		t.Fatalf("OnChanged calls after second tap = %d, want 1", len(calls))
	}
	if g.selectedValue() != "role" {
		t.Errorf("selected = %q, want role", g.selectedValue())
	}
}

// TC-C23-05：Value:"rabbitmq"（禁用项）构造时回退为首个启用项 sse，记调试日志，不 panic。
func TestCyOptionCardGroup_TC_C23_05(t *testing.T) {
	cyOptCardTestUseBreakpoint(t, BPWide)
	g := NewCyOptionCardGroup(CyOptionCardGroupOptions{
		Items:   cyOptCardTestProtocolItems(),
		Value:   "rabbitmq",
		Columns: 3,
	})
	if g.selected != 0 || g.selectedValue() != "sse" {
		t.Fatalf("selected = %d / %q, want 0 / sse", g.selected, g.selectedValue())
	}
	cyOptCardTestLayout(t, g, 720)
	cyOptCardTestAssertColorExact(t, "fallback selected bg", cyOptCardTestCardRenderer(t, g.cards[0]).bg.FillColor, cyOptCardTestPrimarySoft)
	if g.cards[1].selected {
		t.Error("disabled fallback item should not be selected")
	}

	// 全部禁用时无选中项，不 panic。
	allDisabled := NewCyOptionCardGroup(CyOptionCardGroupOptions{
		Items: []OptionCard{
			{Value: "a", Label: "A", Disabled: true},
			{Value: "b", Label: "B", Disabled: true},
		},
		Value:   "a",
		Columns: 2,
	})
	if allDisabled.selected != -1 {
		t.Fatalf("all-disabled selected = %d, want -1", allDisabled.selected)
	}
	cyOptCardTestLayout(t, allDisabled, 300)
	cyOptCardTestAssertColorFaded(t, "all-disabled card bg", cyOptCardTestCardRenderer(t, allDisabled.cards[0]).bg.FillColor, cyOptCardTestDisabledBg, 0.66)
}

// TC-C23-06：Columns:0 / 9 分别钳制为 1 / 4；Items 少于列数时网格补齐空位且无 panic。
func TestCyOptionCardGroup_TC_C23_06(t *testing.T) {
	cyOptCardTestUseBreakpoint(t, BPWide)
	zero := NewCyOptionCardGroup(CyOptionCardGroupOptions{
		Items:   cyOptCardTestProtocolItems(),
		Value:   "sse",
		Columns: 0,
	})
	if zero.columns != 1 {
		t.Fatalf("Columns 0 clamped = %d, want 1", zero.columns)
	}
	r := cyOptCardTestLayout(t, zero, 300)
	for i, p := range r.placements {
		cyOptCardTestApprox(t, "single col W", p.W, 300)
		cyOptCardTestApprox(t, "single col X", p.X, 0)
		if i > 0 {
			prev := r.placements[i-1]
			cyOptCardTestApprox(t, "single col gap", p.Y-(prev.Y+prev.H), 9)
		}
	}

	nine := NewCyOptionCardGroup(CyOptionCardGroupOptions{
		Items:   cyOptCardTestProtocolItems(),
		Value:   "sse",
		Columns: 9,
	})
	if nine.columns != 4 {
		t.Fatalf("Columns 9 clamped = %d, want 4", nine.columns)
	}
	// 3 项少于 4 列：仅排 3 张，第 4 列留空且不 panic。
	r9 := cyOptCardTestLayout(t, nine, 440)
	if len(r9.placements) != 3 {
		t.Fatalf("placements = %d, want 3", len(r9.placements))
	}
	cellW := float32(440-3*9) / 4
	for i, p := range r9.placements {
		cyOptCardTestApprox(t, "4col.W", p.W, cellW)
		cyOptCardTestApprox(t, "4col.X", p.X, float32(i)*(cellW+9))
		cyOptCardTestApprox(t, "4col.Y", p.Y, 0)
	}

	// 空 Items 不 panic。
	empty := NewCyOptionCardGroup(CyOptionCardGroupOptions{Columns: 3})
	cyOptCardTestLayout(t, empty, 400)
	if empty.MinSize() != (fyne.Size{}) {
		t.Errorf("empty MinSize = %v, want zero", empty.MinSize())
	}
}

// TC-C23-07：Note:"" 时说明文本回退显示 Label；CompactNote 同理。
func TestCyOptionCardGroup_TC_C23_07(t *testing.T) {
	cyOptCardTestUseBreakpoint(t, BPWide)
	items := []OptionCard{
		{Value: "a", Label: "仅标题"},
		{Value: "b", Label: "有说明", Note: "标准说明", CompactNote: ""},
	}

	normal := NewCyOptionCardGroup(CyOptionCardGroupOptions{Items: items, Value: "a", Columns: 2})
	cyOptCardTestLayout(t, normal, 400)
	rn0 := cyOptCardTestCardRenderer(t, normal.cards[0])
	if got := strings.Join(rn0.noteLines, ""); got != "仅标题" {
		t.Errorf("Note empty fallback = %q, want 仅标题", got)
	}
	cyOptCardTestAssertColorExact(t, "fallback note color", rn0.noteTexts[0].Color, cyOptCardTestText2)

	compact := NewCyOptionCardGroup(CyOptionCardGroupOptions{Items: items, Value: "a", Columns: 2, Compact: true})
	cyOptCardTestLayout(t, compact, 400)
	rc0 := cyOptCardTestCardRenderer(t, compact.cards[0])
	if got := strings.Join(rc0.noteLines, ""); got != "仅标题" {
		t.Errorf("CompactNote empty fallback = %q, want 仅标题", got)
	}
	// CompactNote 空但 Note 非空：紧凑样式回退 Note。
	rc1 := cyOptCardTestCardRenderer(t, compact.cards[1])
	if got := strings.Join(rc1.noteLines, ""); got != "标准说明" {
		t.Errorf("CompactNote empty with Note = %q, want 标准说明", got)
	}
}

// 按下瞬时态、禁用徽标默认值、标题按宽换行。
func TestCyOptionCardGroup_PressedBadgeAndWrap(t *testing.T) {
	cyOptCardTestUseBreakpoint(t, BPWide)
	items := []OptionCard{
		{Value: "a", Label: "选项甲", Note: "说明甲"},
		{Value: "b", Label: "选项乙", Note: "说明乙", Disabled: true},
	}
	g := NewCyOptionCardGroup(CyOptionCardGroupOptions{Items: items, Value: "a", Columns: 2})
	cyOptCardTestLayout(t, g, 400)

	// 禁用项默认徽标「二期迭代」。
	if got := cyOptCardTestCardRenderer(t, g.cards[1]).badgeLabel; got != "二期迭代" {
		t.Errorf("default disabled badge = %q, want 二期迭代", got)
	}
	// 选中按下：底色加深一档 primaryBorderSoft；未选按下：按下底色；松开恢复。
	r0 := cyOptCardTestCardRenderer(t, g.cards[0])
	r0.pressed = true
	r0.Refresh()
	cyOptCardTestAssertColorExact(t, "selected pressed bg", r0.bg.FillColor, cyOptCardTestInnerEdge)
	r0.pressed = false
	r0.Refresh()
	cyOptCardTestAssertColorExact(t, "selected released bg", r0.bg.FillColor, cyOptCardTestPrimarySoft)

	// 标题按宽换行：卡片很窄时标题拆成多行且拼接文本不变。
	long := "这是一个非常长的选项标题文本"
	narrow := NewCyOptionCardGroup(CyOptionCardGroupOptions{
		Items:   []OptionCard{{Value: "x", Label: long, Note: "说明"}},
		Value:   "x",
		Columns: 1,
	})
	cyOptCardTestLayout(t, narrow, 90)
	rx := cyOptCardTestCardRenderer(t, narrow.cards[0])
	if len(rx.titleLines) <= 1 {
		t.Errorf("long title should wrap into multiple lines, got %v", rx.titleLines)
	}
	if strings.Join(rx.titleLines, "") != long {
		t.Errorf("wrapped title = %q, want %q", strings.Join(rx.titleLines, ""), long)
	}
}
