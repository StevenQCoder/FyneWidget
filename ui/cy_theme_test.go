package ui

import (
	"bytes"
	"image/color"
	"log"
	"math"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"golang.org/x/image/font/sfnt"
)

func cyThemeNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func cyThemeAssertColor(t *testing.T, name string, got color.Color, want color.NRGBA) {
	t.Helper()
	if nrgba := cyThemeNRGBA(got); nrgba != want {
		t.Errorf("%s = %+v (#%02x%02x%02x), want %+v (#%02x%02x%02x)",
			name, nrgba, nrgba.R, nrgba.G, nrgba.B, want, want.R, want.G, want.B)
	}
}

func cyThemeCaptureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(prev) })
	return &buf
}

// TC-C01-01：默认调色板下 Color 返回 §1.3 规定值。
func TestCyThemeTC01_01(t *testing.T) {
	th := NewCyTheme(CyThemeOptions{Palette: DefaultCyPalette()})
	if th == nil {
		t.Fatal("NewCyTheme returned nil")
	}
	cyThemeAssertColor(t, "Color(Background)", th.Color(theme.ColorNameBackground, theme.VariantLight),
		color.NRGBA{R: 0xf4, G: 0xf6, B: 0xfa, A: 0xff})
	cyThemeAssertColor(t, "Color(Foreground)", th.Color(theme.ColorNameForeground, theme.VariantLight),
		color.NRGBA{R: 0x1a, G: 0x24, B: 0x34, A: 0xff})
	cyThemeAssertColor(t, "Color(Primary)", th.Color(theme.ColorNamePrimary, theme.VariantLight),
		color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0xff})
}

// TC-C01-01 补充：全部 Fyne ColorName 映射与浅色唯一约束。
func TestCyThemeColorMapping(t *testing.T) {
	th := NewCyTheme(CyThemeOptions{})
	pal := DefaultCyPalette()

	cases := []struct {
		name fyne.ThemeColorName
		want color.Color
	}{
		{theme.ColorNameBackground, pal.Bg},
		{theme.ColorNameForeground, pal.Text},
		{theme.ColorNamePrimary, pal.Primary},
		{theme.ColorNameHyperlink, pal.Primary},
		{theme.ColorNameButton, pal.Surface},
		{theme.ColorNamePlaceHolder, pal.Text3},
		{theme.ColorNameError, pal.StBlocked},
		{theme.ColorNameSuccess, pal.StDone},
		{theme.ColorNameWarning, pal.StPriority},
		{theme.ColorNameFocus, pal.Primary},
		{theme.ColorNamePressed, pal.PrimarySoft},
		{theme.ColorNameSeparator, pal.Border},
		{theme.ColorNameSelection, pal.PrimarySoft},
		{theme.ColorNameScrollBar, color.NRGBA{R: 0xc9, G: 0xd3, B: 0xe2, A: 0xff}},
		{theme.ColorNameDisabled, color.NRGBA{R: 0xc2, G: 0xca, B: 0xd6, A: 0xff}},
		{theme.ColorNameHover, color.NRGBA{R: 0xf8, G: 0xfb, B: 0xff, A: 0xff}},
		{theme.ColorNameInputBackground, color.Transparent},
		{theme.ColorNameInputBorder, color.Transparent},
		{theme.ColorNameMenuBackground, pal.Surface},
		{theme.ColorNameOverlayBackground, pal.Surface},
		{theme.ColorNameHeaderBackground, pal.Surface2},
		{theme.ColorNameForegroundOnPrimary, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}},
	}
	for _, tc := range cases {
		got := th.Color(tc.name, theme.VariantLight)
		if got == nil {
			t.Errorf("Color(%q) returned nil", tc.name)
			continue
		}
		if cyThemeNRGBA(got) != cyThemeNRGBA(tc.want) {
			t.Errorf("Color(%q) = %+v, want %+v", tc.name, cyThemeNRGBA(got), cyThemeNRGBA(tc.want))
		}
		// 规格 §5 C01：只使用浅色变体，深色变体查询必须返回同一结果。
		if dark := th.Color(tc.name, theme.VariantDark); cyThemeNRGBA(dark) != cyThemeNRGBA(got) {
			t.Errorf("Color(%q, VariantDark) = %+v, want light value %+v",
				tc.name, cyThemeNRGBA(dark), cyThemeNRGBA(got))
		}
	}

	// 未知色名返回稳定中性色，不返回 nil。
	unknown := th.Color(fyne.ThemeColorName("no-such-color"), theme.VariantLight)
	if unknown == nil {
		t.Fatal("unknown ColorName returned nil")
	}
	cyThemeAssertColor(t, "Color(unknown)", unknown, cyThemeNRGBA(cyThemeNeutralColor))

	// 自定义调色板仅覆盖给定字段，其余字段回退默认调色板。
	custom := NewCyTheme(CyThemeOptions{Palette: CyPalette{
		Primary: color.NRGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff},
	}})
	cyThemeAssertColor(t, "custom Primary", custom.Color(theme.ColorNamePrimary, theme.VariantLight),
		color.NRGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff})
	cyThemeAssertColor(t, "custom fallback Bg", custom.Color(theme.ColorNameBackground, theme.VariantLight),
		cyThemeNRGBA(pal.Bg))
}

// TC-C01-02：零值构造自动使用 DefaultCyPalette() 与内嵌字体，不 panic。
func TestCyThemeTC01_02(t *testing.T) {
	th := NewCyTheme(CyThemeOptions{})
	pal := DefaultCyPalette()
	cyThemeAssertColor(t, "default Bg", th.Color(theme.ColorNameBackground, theme.VariantLight), cyThemeNRGBA(pal.Bg))
	cyThemeAssertColor(t, "default Primary", th.Color(theme.ColorNamePrimary, theme.VariantLight), cyThemeNRGBA(pal.Primary))

	if cyEmbeddedFonts.regular == nil || cyEmbeddedFonts.bold == nil || cyEmbeddedFonts.mono == nil {
		t.Fatal("embedded font resources must all be non-nil")
	}
	for _, style := range []fyne.TextStyle{{}, {Bold: true}, {Monospace: true}, {Bold: true, Italic: true}} {
		if res := th.Font(style); res == nil || len(res.Content()) == 0 {
			t.Errorf("Font(%+v) returned empty resource", style)
		}
	}
	if th.Breakpoint() != BPWide {
		t.Errorf("default Breakpoint = %q, want %q", th.Breakpoint(), BPWide)
	}
	if th.Compact() {
		t.Errorf("default Compact = true, want false")
	}
	if got := th.Size(theme.SizeNameText); got != 14 {
		t.Errorf("default Size(Text) = %v, want 14", got)
	}
}

// TC-C01-02 补充：内嵌字体（常规/粗体/等宽）覆盖中文与数字字形。
func TestCyThemeEmbeddedFontCoverage(t *testing.T) {
	samples := []string{"创盈云枢 · 云印控制台", "0123456789"}
	for _, fontCase := range []struct {
		name string
		res  fyne.Resource
	}{
		{"NotoSansSC-Regular", cyEmbeddedFonts.regular},
		{"NotoSansSC-Bold", cyEmbeddedFonts.bold},
	} {
		if fontCase.res == nil {
			t.Fatalf("%s resource is nil", fontCase.name)
		}
		f, err := sfnt.Parse(fontCase.res.Content())
		if err != nil {
			t.Fatalf("parse %s: %v", fontCase.name, err)
		}
		var buf sfnt.Buffer
		for _, sample := range samples {
			for _, r := range sample {
				if r == ' ' {
					continue
				}
				idx, err := f.GlyphIndex(&buf, r)
				if err != nil {
					t.Fatalf("%s glyph %q: %v", fontCase.name, r, err)
				}
				if idx == 0 {
					t.Errorf("%s missing glyph for %q (U+%04X)", fontCase.name, r, r)
				}
			}
		}
	}
	if cyEmbeddedFonts.mono == nil {
		t.Fatal("mono font resource is nil")
	}
	f, err := sfnt.Parse(cyEmbeddedFonts.mono.Content())
	if err != nil {
		t.Fatalf("parse DejaVuSansMono: %v", err)
	}
	var buf sfnt.Buffer
	for _, r := range "0123456789" {
		idx, err := f.GlyphIndex(&buf, r)
		if err != nil || idx == 0 {
			t.Errorf("DejaVuSansMono missing glyph for %q: idx=%d err=%v", r, idx, err)
		}
	}
}

// TC-C01-03：SetCompact(true) 后 Breakpoint 变为 compact，字号随 BaseScale=13.5 生效。
func TestCyThemeTC01_03(t *testing.T) {
	th := NewCyTheme(CyThemeOptions{
		Palette:    DefaultCyPalette(),
		BaseScale:  13.5,
		Compact:    false,
		Breakpoint: BPWide,
	})
	if th.Breakpoint() != BPWide {
		t.Fatalf("initial Breakpoint = %q, want %q", th.Breakpoint(), BPWide)
	}
	if got := th.Size(theme.SizeNameText); math.Abs(float64(got-13.5)) > 0.001 {
		t.Fatalf("Size(Text) with BaseScale=13.5 = %v, want 13.5", got)
	}

	th.SetCompact(true)
	if th.Breakpoint() != BPCompact {
		t.Errorf("Breakpoint after SetCompact(true) = %q, want %q", th.Breakpoint(), BPCompact)
	}
	if !th.Compact() {
		t.Errorf("Compact() after SetCompact(true) = false, want true")
	}
	if got := th.Size(theme.SizeNameText); math.Abs(float64(got-13.5)) > 0.001 {
		t.Errorf("Size(Text) after SetCompact(true) = %v, want 13.5", got)
	}

	th.SetCompact(false)
	if th.Breakpoint() != BPWide {
		t.Errorf("Breakpoint after SetCompact(false) = %q, want %q", th.Breakpoint(), BPWide)
	}
	if th.Compact() {
		t.Errorf("Compact() after SetCompact(false) = true, want false")
	}
}

// TC-C01-03 补充：Compact 默认基准切换、SetBreakpoint 联动与监听广播（含防重入）。
func TestCyThemeCompactBreakpointAndListeners(t *testing.T) {
	// 未显式提供 BaseScale 时，紧凑档基准字号为 13.5。
	compact := NewCyTheme(CyThemeOptions{Compact: true})
	if compact.Breakpoint() != BPCompact {
		t.Errorf("Compact option should imply Breakpoint compact, got %q", compact.Breakpoint())
	}
	if got := compact.Size(theme.SizeNameText); math.Abs(float64(got-13.5)) > 0.001 {
		t.Errorf("compact default Size(Text) = %v, want 13.5", got)
	}
	if got := compact.Size(theme.SizeNamePadding); math.Abs(float64(got-12*13.5/14)) > 0.01 {
		t.Errorf("compact Size(Padding) = %v, want %v", got, 12*13.5/14)
	}
	if got := compact.Size(theme.SizeNameSeparatorThickness); got != 1 {
		t.Errorf("Size(SeparatorThickness) = %v, want 1", got)
	}

	// 默认 BaseScale=14 时切到紧凑档也使用 13.5。
	th := NewCyTheme(CyThemeOptions{BaseScale: 14, Breakpoint: BPWide})
	if got := th.Size(theme.SizeNameText); got != 14 {
		t.Fatalf("wide Size(Text) = %v, want 14", got)
	}
	th.SetCompact(true)
	if got := th.Size(theme.SizeNameText); math.Abs(float64(got-13.5)) > 0.001 {
		t.Errorf("compact Size(Text) = %v, want 13.5", got)
	}

	// BaseScale 15 档位按基准字号生效。
	wide15 := NewCyTheme(CyThemeOptions{BaseScale: 15})
	if got := wide15.Size(theme.SizeNameText); got != 15 {
		t.Errorf("BaseScale=15 Size(Text) = %v, want 15", got)
	}

	// 倍率形式（0.9–1.3）兼容规格参数表。
	ratio := NewCyTheme(CyThemeOptions{BaseScale: 1.2})
	if got := ratio.Size(theme.SizeNameText); math.Abs(float64(got-16.8)) > 0.01 {
		t.Errorf("BaseScale=1.2 Size(Text) = %v, want 16.8", got)
	}

	// 监听广播：相同值不重复通知；Breakpoint 联动 Compact。
	count := 0
	id := th.addThemeListener(func() { count++ })
	defer th.removeThemeListener(id)

	th.SetBreakpoint(BPMedium)
	if count != 1 {
		t.Errorf("listener count after SetBreakpoint(medium) = %d, want 1", count)
	}
	if th.Compact() {
		t.Errorf("Medium breakpoint should not be compact")
	}
	th.SetBreakpoint(BPMedium)
	if count != 1 {
		t.Errorf("same breakpoint must not notify again, count = %d", count)
	}
	th.SetBreakpoint(BPCompact)
	if count != 2 || !th.Compact() {
		t.Errorf("SetBreakpoint(compact): count=%d compact=%v, want 2/true", count, th.Compact())
	}

	// 非法断点忽略并记日志。
	logs := cyThemeCaptureLog(t)
	th.SetBreakpoint(Breakpoint("invalid"))
	if th.Breakpoint() != BPCompact {
		t.Errorf("invalid breakpoint should be ignored, got %q", th.Breakpoint())
	}
	if !strings.Contains(logs.String(), "invalid") {
		t.Errorf("invalid breakpoint should be logged, got %q", logs.String())
	}

	// 防重入：回调内再次切换状态时合批补发，不死锁、不丢通知。
	var reentrant *CyTheme
	calls := 0
	reentrant = NewCyTheme(CyThemeOptions{Breakpoint: BPWide})
	rid := reentrant.addThemeListener(func() {
		calls++
		if calls == 1 {
			reentrant.SetBreakpoint(BPMedium)
		}
	})
	defer reentrant.removeThemeListener(rid)
	reentrant.SetCompact(true)
	if calls != 2 {
		t.Errorf("reentrant listener calls = %d, want 2", calls)
	}
	if reentrant.Breakpoint() != BPMedium || reentrant.Compact() {
		t.Errorf("reentrant final state = %q compact=%v, want medium/false",
			reentrant.Breakpoint(), reentrant.Compact())
	}
}

// TC-C01-04：FontBold 为空时 TextStyle{Bold:true} 回退 FontRegular，不返回 nil。
func TestCyThemeTC01_04(t *testing.T) {
	th := NewCyTheme(CyThemeOptions{})
	regular := th.Font(fyne.TextStyle{})
	bold := th.Font(fyne.TextStyle{Bold: true})
	if regular == nil || bold == nil {
		t.Fatal("Font must never return nil")
	}
	if bold != regular {
		t.Errorf("Bold font should fall back to FontRegular when FontBold is nil")
	}

	customRegular := fyne.NewStaticResource("custom-regular.ttf", []byte("regular"))
	customBold := fyne.NewStaticResource("custom-bold.ttf", []byte("bold"))
	custom := NewCyTheme(CyThemeOptions{FontRegular: customRegular})
	if got := custom.Font(fyne.TextStyle{Bold: true}); got != customRegular {
		t.Errorf("custom regular fallback mismatch")
	}
	withBold := NewCyTheme(CyThemeOptions{FontRegular: customRegular, FontBold: customBold})
	if got := withBold.Font(fyne.TextStyle{Bold: true}); got != customBold {
		t.Errorf("explicit FontBold should be used")
	}
	if got := withBold.Font(fyne.TextStyle{Monospace: true}); got == nil {
		t.Errorf("Monospace font should never be nil")
	}
}

// 补充：TokenColor 包级函数从当前主题读取覆盖值，无主题时回退内置表。
func TestCyThemeTokenColor(t *testing.T) {
	fallback := cyThemeNRGBA(TokenColor(Primary))
	if fallback != cyThemeNRGBA(DefaultCyPalette().Primary) {
		t.Fatalf("fallback TokenColor(Primary) = %+v, want default primary", fallback)
	}

	app := test.NewTempApp(t)
	custom := NewCyTheme(CyThemeOptions{Palette: CyPalette{
		Primary: color.NRGBA{R: 0x01, G: 0x02, B: 0x03, A: 0xff},
	}})
	app.Settings().SetTheme(custom)

	cyThemeAssertColor(t, "TokenColor(Primary)", TokenColor(Primary),
		color.NRGBA{R: 0x01, G: 0x02, B: 0x03, A: 0xff})
	cyThemeAssertColor(t, "TokenColor(Text)", TokenColor(Text), cyThemeNRGBA(DefaultCyPalette().Text))
	if got := TokenColor(Token("unknown-token")); got == nil {
		t.Errorf("unknown token must not return nil")
	}
}

// 补充：Icon(name) 始终返回非 nil 资源，未知名称回退 info，资源不含 currentColor。
func TestCyThemeIcon(t *testing.T) {
	th := NewCyTheme(CyThemeOptions{})
	for _, name := range []fyne.ThemeIconName{
		theme.IconNameSearch, theme.IconNameInfo, theme.IconNameCancel,
		theme.IconNameConfirm, theme.IconNameWarning, theme.IconNameError,
		theme.IconNameQuestion, theme.IconNameMenu, theme.IconNameMenuExpand,
		fyne.ThemeIconName("printer"), fyne.ThemeIconName("no-such-icon"),
	} {
		res := th.Icon(name)
		if res == nil || len(res.Content()) == 0 {
			t.Errorf("Icon(%q) returned empty resource", name)
			continue
		}
		if strings.Contains(string(res.Content()), "currentColor") {
			t.Errorf("Icon(%q) resource still contains currentColor", name)
		}
	}
	if th.Icon(theme.IconNameSearch) == th.Icon(theme.IconNameInfo) {
		t.Errorf("search icon should differ from info icon resource")
	}
	// 二次查询命中主题内缓存。
	if th.Icon(theme.IconNameSearch) != th.Icon(theme.IconNameSearch) {
		t.Errorf("Icon lookup should be cached")
	}
}

// 补充：正文与背景对比度 ≥4.5:1（规格 §7 / §9）。
func TestCyThemeContrast(t *testing.T) {
	pal := DefaultCyPalette()
	lum := func(c color.Color) float64 {
		n := cyThemeNRGBA(c)
		lin := func(v uint8) float64 {
			s := float64(v) / 255
			if s <= 0.03928 {
				return s / 12.92
			}
			return math.Pow((s+0.055)/1.055, 2.4)
		}
		return 0.2126*lin(n.R) + 0.7152*lin(n.G) + 0.0722*lin(n.B)
	}
	contrast := func(a, b color.Color) float64 {
		la, lb := lum(a), lum(b)
		if la < lb {
			la, lb = lb, la
		}
		return (la + 0.05) / (lb + 0.05)
	}
	for _, tc := range []struct {
		name string
		fg   color.Color
		bg   color.Color
	}{
		{"text on bg", pal.Text, pal.Bg},
		{"text on surface", pal.Text, pal.Surface},
		{"text2 on surface", pal.Text2, pal.Surface},
	} {
		if ratio := contrast(tc.fg, tc.bg); ratio < 4.5 {
			t.Errorf("%s contrast = %.2f, want >= 4.5", tc.name, ratio)
		}
	}
}
