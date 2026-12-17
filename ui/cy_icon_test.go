package ui

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"log"
	"os"
	"regexp"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
)

var cyIconTestPrimary = color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0xff}

func cyIconTestCaptureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(prev) })
	return &buf
}

func cyIconTestCachedResource(t *testing.T, key string) fyne.Resource {
	t.Helper()
	cyIconCache.mu.RLock()
	defer cyIconCache.mu.RUnlock()
	res, ok := cyIconCache.resources[key]
	if !ok {
		t.Fatalf("icon resource %q not found in cache", key)
	}
	return res
}

func cyIconTestCacheLen() int {
	cyIconCache.mu.RLock()
	defer cyIconCache.mu.RUnlock()
	return len(cyIconCache.resources)
}

func cyIconNormalizeShape(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func cyIconAbsDiff(a, b int) int {
	if a > b {
		return a - b
	}
	return b - a
}

func cyIconTestPixelNear(got, want color.NRGBA, tolerance int) bool {
	return got.A >= 200 &&
		cyIconAbsDiff(int(got.R), int(want.R)) <= tolerance &&
		cyIconAbsDiff(int(got.G), int(want.G)) <= tolerance &&
		cyIconAbsDiff(int(got.B), int(want.B)) <= tolerance
}

func cyIconHasFilledPixel(img image.Image, vx, vy, viewBox float64, want color.NRGBA) bool {
	if img == nil {
		return false
	}
	bounds := img.Bounds()
	cx := bounds.Min.X + int(vx/viewBox*float64(bounds.Dx()))
	cy := bounds.Min.Y + int(vy/viewBox*float64(bounds.Dy()))
	for dy := -3; dy <= 3; dy++ {
		for dx := -3; dx <= 3; dx++ {
			x, y := cx+dx, cy+dy
			if !image.Pt(x, y).In(bounds) {
				continue
			}
			got := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if cyIconTestPixelNear(got, want, 16) {
				return true
			}
		}
	}
	return false
}

func TestCyIconTC02_01(t *testing.T) {
	test.NewTempApp(t)
	resetIconCache()
	t.Cleanup(resetIconCache)

	icon := NewCyIcon("printer", 18, cyIconTestPrimary)
	size := icon.MinSize()
	if size.Width != 18 || size.Height != 18 {
		t.Fatalf("MinSize = %v, want 18x18", size)
	}

	key := cyIconCacheKey("printer", cyIconResolveColor(cyIconTestPrimary), 1.8)
	res := cyIconTestCachedResource(t, key)
	if !strings.HasSuffix(res.Name(), ".svg") {
		t.Errorf("resource name = %q, want .svg suffix", res.Name())
	}
	content := string(res.Content())
	if !strings.Contains(content, `stroke="#2563eb"`) {
		t.Errorf("resource should inject concrete stroke color, got %q", content)
	}
	if strings.Contains(content, "currentColor") {
		t.Errorf("resource must not contain currentColor")
	}

	r := icon.CreateRenderer().(*cyIconRenderer)
	if r.MinSize() != fyne.NewSize(18, 18) {
		t.Errorf("renderer MinSize = %v, want 18x18", r.MinSize())
	}
	if r.image.Resource != res {
		t.Errorf("renderer image should use the cached resource")
	}
	if r.image.FillMode != canvas.ImageFillContain {
		t.Errorf("renderer image FillMode = %v, want ImageFillContain", r.image.FillMode)
	}
	if r.image.Image == nil {
		t.Errorf("renderer image should rasterize the SVG resource")
	}
	if len(r.Objects()) != 1 || r.Objects()[0] != r.image {
		t.Errorf("renderer should expose exactly the image object")
	}
}

func TestCyIconTC02_02(t *testing.T) {
	test.NewTempApp(t)
	logs := cyIconTestCaptureLog(t)
	resetIconCache()
	t.Cleanup(resetIconCache)

	wantNames := []string{
		"printer", "tasks", "device", "settings", "alert", "check", "info", "x",
		"refresh", "block", "top", "reprint", "link", "clock", "box", "activity",
		"shield", "save", "pause", "play", "search", "barcode", "calendar", "log",
		"qr", "logout", "user", "dept", "help", "caret", "left", "right",
	}
	if len(cyIconNames) != len(wantNames) {
		t.Fatalf("icon count = %d, want %d", len(cyIconNames), len(wantNames))
	}
	for idx, name := range wantNames {
		if cyIconNames[idx] != name {
			t.Errorf("icon name[%d] = %q, want %q", idx, cyIconNames[idx], name)
		}
	}

	for _, name := range wantNames {
		icon := NewCyIcon(name, 18, cyIconTestPrimary)
		if icon.name != name {
			t.Errorf("icon %q normalized to %q", name, icon.name)
		}
		if got := icon.MinSize(); got.Width != 18 || got.Height != 18 {
			t.Errorf("icon %q MinSize = %v, want 18x18", name, got)
		}
		keyStroke := float32(1.8)
		if name == "barcode" {
			keyStroke = cyIconBarcodeStroke
		}
		key := cyIconCacheKey(name, cyIconResolveColor(cyIconTestPrimary), keyStroke)
		res := cyIconTestCachedResource(t, key)
		if strings.Contains(string(res.Content()), "currentColor") {
			t.Errorf("icon %q resource contains currentColor", name)
		}
		r := icon.CreateRenderer().(*cyIconRenderer)
		if r.image.Image == nil {
			t.Errorf("icon %q SVG should rasterize successfully", name)
		}
	}
	if logs.Len() != 0 {
		t.Errorf("valid icon construction logged unexpected output: %q", logs.String())
	}
}

func TestCyIconTC02_03(t *testing.T) {
	test.NewTempApp(t)
	logs := cyIconTestCaptureLog(t)
	resetIconCache()
	t.Cleanup(resetIconCache)

	icon := NewCyIcon("not-exist", 18, color.Black)
	if icon.name != "info" {
		t.Fatalf("unknown icon normalized to %q, want info", icon.name)
	}
	if got := icon.MinSize(); got.Width != 18 || got.Height != 18 {
		t.Errorf("fallback icon MinSize = %v, want 18x18", got)
	}

	infoKey := cyIconCacheKey("info", cyIconResolveColor(color.Black), 1.8)
	_ = cyIconTestCachedResource(t, infoKey)
	badKey := cyIconCacheKey("not-exist", cyIconResolveColor(color.Black), 1.8)
	cyIconCache.mu.RLock()
	_, badCached := cyIconCache.resources[badKey]
	cyIconCache.mu.RUnlock()
	if badCached {
		t.Errorf("unknown icon name must not be cached under its raw name")
	}

	if !strings.Contains(logs.String(), "not-exist") {
		t.Errorf("expected debug log mentioning unknown icon name, got %q", logs.String())
	}
	if lines := strings.Count(logs.String(), "\n"); lines != 1 {
		t.Errorf("expected exactly one debug log line, got %d: %q", lines, logs.String())
	}
}

func TestCyIconTC02_04(t *testing.T) {
	test.NewTempApp(t)
	resetIconCache()
	t.Cleanup(resetIconCache)

	icon := NewCyIcon("printer", 18, cyIconTestPrimary)
	if got := cyIconTestCacheLen(); got != 1 {
		t.Fatalf("initial cache size = %d, want 1", got)
	}

	red := color.NRGBA{R: 0xff, A: 0xff}
	icon.SetColor(red)
	if got := cyIconTestCacheLen(); got != 2 {
		t.Fatalf("cache size after color change = %d, want 2", got)
	}
	afterChange := icon.revision
	redKey := cyIconCacheKey("printer", cyIconResolveColor(red), 1.8)
	_ = cyIconTestCachedResource(t, redKey)

	icon.SetColor(red)
	if icon.revision != afterChange {
		t.Errorf("setting the same color must not trigger a redraw")
	}
	if got := cyIconTestCacheLen(); got != 2 {
		t.Errorf("cache size after setting same color = %d, want 2", got)
	}

	r := icon.CreateRenderer().(*cyIconRenderer)
	if r.image.Resource != cyIconTestCachedResource(t, redKey) {
		t.Errorf("renderer should pick the updated color resource")
	}
	if !strings.Contains(string(r.image.Resource.Content()), `stroke="#ff0000"`) {
		t.Errorf("updated resource should contain red stroke")
	}

	// color.RGBA 与等值的 color.NRGBA 应视为同一颜色，不触发重绘。
	icon.SetColor(color.RGBA{R: 0xff, A: 0xff})
	if icon.revision != afterChange {
		t.Errorf("equivalent RGB color must not trigger a redraw")
	}
}

func TestCyIconSettersAndBounds(t *testing.T) {
	test.NewTempApp(t)
	logs := cyIconTestCaptureLog(t)
	resetIconCache()
	t.Cleanup(resetIconCache)

	icon := NewCyIcon("printer", 18, nil)
	if icon.color != cyIconDefaultColor {
		t.Errorf("nil color resolved to %+v, want text2 %+v", icon.color, cyIconDefaultColor)
	}
	defaultKey := cyIconCacheKey("printer", cyIconDefaultColor, 1.8)
	res := cyIconTestCachedResource(t, defaultKey)
	if !strings.Contains(string(res.Content()), `stroke="#5b6879"`) {
		t.Errorf("nil color resource should use text2 stroke")
	}

	icon.SetSize(26)
	if got := icon.MinSize(); got != fyne.NewSize(26, 26) {
		t.Errorf("MinSize after SetSize = %v, want 26x26", got)
	}
	r := icon.CreateRenderer().(*cyIconRenderer)
	if r.image.Size() != fyne.NewSize(26, 26) {
		t.Errorf("image size after SetSize = %v, want 26x26", r.image.Size())
	}

	icon.SetStroke(2.2)
	strokeKey := cyIconCacheKey("printer", cyIconDefaultColor, 2.2)
	strokeRes := cyIconTestCachedResource(t, strokeKey)
	if !strings.Contains(string(strokeRes.Content()), `stroke-width="2.2"`) {
		t.Errorf("resource should replace stroke width with 2.2")
	}
	if got := strings.Count(string(strokeRes.Content()), `stroke-width="2.2"`); got != 1 {
		t.Errorf("root stroke width replacement count = %d, want 1", got)
	}
	r.Refresh()
	if r.image.Resource != strokeRes {
		t.Errorf("renderer should refresh to new stroke resource")
	}

	icon.SetName("check")
	nameKey := cyIconCacheKey("check", cyIconDefaultColor, 2.2)
	nameRes := cyIconTestCachedResource(t, nameKey)
	r.Refresh()
	if r.image.Resource != nameRes {
		t.Errorf("renderer should refresh to new name resource")
	}

	// 越界输入夹取或回退默认值，不 panic 且记录日志。
	small := NewCyIcon("printer", 5, nil)
	if small.size != cyIconMinSize {
		t.Errorf("size 5 normalized to %v, want %v", small.size, cyIconMinSize)
	}
	large := NewCyIcon("printer", 64, nil)
	if large.size != cyIconMaxSize {
		t.Errorf("size 64 normalized to %v, want %v", large.size, cyIconMaxSize)
	}
	zero := NewCyIcon("printer", 0, nil)
	if zero.size != cyIconDefaultSize {
		t.Errorf("size 0 normalized to %v, want default %v", zero.size, cyIconDefaultSize)
	}
	small.SetStroke(0.5)
	if small.stroke != cyIconMinStroke {
		t.Errorf("stroke 0.5 normalized to %v, want %v", small.stroke, cyIconMinStroke)
	}
	small.SetStroke(5)
	if small.stroke != cyIconMaxStroke {
		t.Errorf("stroke 5 normalized to %v, want %v", small.stroke, cyIconMaxStroke)
	}
	if logs.Len() == 0 {
		t.Errorf("out-of-range inputs should emit debug logs")
	}
}

func TestCyIconCacheReuseAndBarcodeStroke(t *testing.T) {
	test.NewTempApp(t)
	resetIconCache()
	t.Cleanup(resetIconCache)

	key := cyIconCacheKey("printer", cyIconResolveColor(cyIconTestPrimary), 1.8)
	first := NewCyIcon("printer", 18, cyIconTestPrimary)
	firstRes := cyIconTestCachedResource(t, key)

	for n := 0; n < 1000; n++ {
		icon := NewCyIcon("printer", 18, cyIconTestPrimary)
		if icon.MinSize() != fyne.NewSize(18, 18) {
			t.Fatalf("iteration %d MinSize = %v", n, icon.MinSize())
		}
	}
	if got := cyIconTestCacheLen(); got != 1 {
		t.Fatalf("cache size after 1000 constructs = %d, want 1", got)
	}
	_ = first
	if cyIconTestCachedResource(t, key) != firstRes {
		t.Errorf("repeated construction should reuse the same cached resource")
	}

	barcode := NewCyIcon("barcode", 18, cyIconTestPrimary)
	barcodeKey := cyIconCacheKey("barcode", cyIconResolveColor(cyIconTestPrimary), cyIconBarcodeStroke)
	barcodeRes := cyIconTestCachedResource(t, barcodeKey)
	barcodeContent := string(barcodeRes.Content())
	if got := strings.Count(barcodeContent, `stroke-width="2"`); got != 2 {
		t.Errorf("barcode root and explicit path stroke width count = %d, want 2", got)
	}
	cacheLenBefore := cyIconTestCacheLen()
	barcode.SetStroke(1.6)
	if barcode.effectiveStroke() != cyIconBarcodeStroke {
		t.Errorf("barcode effective stroke = %v, want fixed 2", barcode.effectiveStroke())
	}
	if got := cyIconTestCacheLen(); got != cacheLenBefore {
		t.Errorf("barcode stroke change must not add cache entry: got %d, want %d", got, cacheLenBefore)
	}
	if res := cyIconResource("barcode", cyIconResolveColor(cyIconTestPrimary), barcode.effectiveStroke()); res != barcodeRes {
		t.Errorf("barcode should keep the fixed stroke 2 resource after SetStroke")
	}
	barcode.SetStroke(2.2)
	if barcode.effectiveStroke() != cyIconBarcodeStroke {
		t.Errorf("barcode effective stroke after 2.2 = %v, want fixed 2", barcode.effectiveStroke())
	}
	if got := string(cyIconResource("barcode", cyIconResolveColor(cyIconTestPrimary), barcode.effectiveStroke()).Content()); got != barcodeContent {
		t.Errorf("barcode SVG content must stay unchanged after SetStroke")
	}
}

func TestCyIconAssetsMatchDemoSprite(t *testing.T) {
	raw, err := os.ReadFile("../print-manager/index.html")
	if errors.Is(err, os.ErrNotExist) {
		t.Skip("print-manager DEMO sprite not present; skipping consistency check")
	}
	if err != nil {
		t.Fatalf("read print-manager/index.html: %v", err)
	}

	symbolPattern := regexp.MustCompile(`(?s)<symbol id="i-([^"]+)" viewBox="0 0 24 24">(.*?)</symbol>`)
	matches := symbolPattern.FindAllStringSubmatch(string(raw), -1)
	if len(matches) != len(cyIconNames) {
		t.Fatalf("DEMO symbol count = %d, want %d", len(matches), len(cyIconNames))
	}

	seen := make(map[string]struct{}, len(matches))
	requiredRootAttrs := []string{
		`viewBox="0 0 24 24"`,
		`fill="none"`,
		`stroke="currentColor"`,
		`stroke-width="1.8"`,
		`stroke-linecap="round"`,
		`stroke-linejoin="round"`,
	}
	for idx, match := range matches {
		name := match[1]
		if cyIconNames[idx] != name {
			t.Errorf("DEMO symbol[%d] = %q, want %q", idx, name, cyIconNames[idx])
		}
		if _, dup := seen[name]; dup {
			t.Errorf("duplicate DEMO symbol %q", name)
		}
		seen[name] = struct{}{}

		asset, err := cyAssets.ReadFile("assets/icons/" + name + ".svg")
		if err != nil {
			t.Errorf("read embedded icon %q: %v", name, err)
			continue
		}
		text := string(asset)
		openEnd := strings.IndexByte(text, '>')
		closeStart := strings.LastIndex(text, "</svg>")
		if openEnd < 0 || closeStart < 0 || closeStart <= openEnd {
			t.Errorf("icon %q has malformed SVG wrapper", name)
			continue
		}
		root := text[:openEnd]
		for _, attr := range requiredRootAttrs {
			if !strings.Contains(root, attr) {
				t.Errorf("icon %q root missing %s", name, attr)
			}
		}
		gotShape := cyIconNormalizeShape(text[openEnd+1 : closeStart])
		wantShape := cyIconNormalizeShape(match[2])
		if gotShape != wantShape {
			t.Errorf("icon %q shape differs from DEMO symbol\ngot:  %s\nwant: %s", name, gotShape, wantShape)
		}
	}
	if len(seen) != len(cyIconNames) {
		t.Errorf("asset name set size = %d, want %d", len(seen), len(cyIconNames))
	}
}

func TestCyIconSpecialShapeOverrides(t *testing.T) {
	test.NewTempApp(t)
	resetIconCache()
	t.Cleanup(resetIconCache)

	cases := []struct {
		name   string
		vx, vy float64
	}{
		{name: "printer", vx: 17.5, vy: 12.5},
		{name: "device", vx: 17, vy: 8},
	}
	for _, tc := range cases {
		icon := NewCyIcon(tc.name, 24, cyIconTestPrimary)
		key := cyIconCacheKey(tc.name, cyIconResolveColor(cyIconTestPrimary), 1.8)
		res := cyIconTestCachedResource(t, key)
		content := string(res.Content())
		if !strings.Contains(content, `fill="#2563eb"`) || !strings.Contains(content, `stroke="none"`) {
			t.Errorf("%s should keep the filled dot override after color injection", tc.name)
		}
		r := icon.CreateRenderer().(*cyIconRenderer)
		if r.image.Image == nil {
			t.Fatalf("%s SVG should rasterize successfully", tc.name)
		}
		if !cyIconHasFilledPixel(r.image.Image, tc.vx, tc.vy, 24, cyIconTestPrimary) {
			t.Errorf("%s dot at viewBox (%.1f, %.1f) should render as a filled pixel", tc.name, tc.vx, tc.vy)
		}
	}
}

func TestCyIconInjectPreservesChildStrokeWidth(t *testing.T) {
	tmpl := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"><path d="M3 5v14" stroke-width="2"/><circle cx="17.5" cy="12.5" r="1" fill="currentColor" stroke="none"/></svg>`
	got := cyIconInject(tmpl, "#2563eb", "1.6")
	if strings.Contains(got, "currentColor") {
		t.Errorf("injected SVG must not contain currentColor: %s", got)
	}
	if strings.Count(got, `stroke="#2563eb"`) != 1 || strings.Count(got, `fill="#2563eb"`) != 1 {
		t.Errorf("both root stroke and child fill should be injected: %s", got)
	}
	if strings.Count(got, `stroke-width="1.6"`) != 1 {
		t.Errorf("root default stroke width should become 1.6: %s", got)
	}
	if strings.Count(got, `stroke-width="2"`) != 1 {
		t.Errorf("child explicit stroke width 2 must be preserved: %s", got)
	}
}
