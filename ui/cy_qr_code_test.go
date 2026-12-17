package ui

import (
	"bytes"
	"image"
	"image/color"
	"log"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func cyQrTestRenderer(t *testing.T, q *CyQrCode) *cyQrRenderer {
	t.Helper()
	wr := test.WidgetRenderer(q)
	r, ok := wr.(*cyQrRenderer)
	if !ok {
		t.Fatalf("renderer = %T, want *cyQrRenderer", wr)
	}
	return r
}

func cyQrTestMatrixEqual(a, b [][]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if len(a[i]) != len(b[i]) {
			return false
		}
		for j := range a[i] {
			if a[i][j] != b[i][j] {
				return false
			}
		}
	}
	return true
}

// TC-C18-01：Modules 25, Seed 20261216 构造并两次刷新 → 矩阵一致（确定性）；三个角存在 7×7 定位图案。
func TestCyQrCode_TC_C18_01(t *testing.T) {
	test.NewTempApp(t)
	q := NewCyQrCode(CyQrCodeOptions{Modules: 25, Seed: 20261216})
	first := cyQrCloneMatrix(q.matrix)
	r := cyQrTestRenderer(t, q)
	firstImg := r.img.Image.(*image.RGBA)
	firstPixels := append([]byte(nil), firstImg.Pix...)

	q.Refresh()
	q.Refresh()
	r.Refresh()
	if !cyQrTestMatrixEqual(first, q.matrix) {
		t.Error("matrix changed after Refresh; demo matrix must be deterministic")
	}
	secondImg := r.img.Image.(*image.RGBA)
	if !bytes.Equal(firstPixels, secondImg.Pix) {
		t.Error("rendered pixels changed after Refresh with same size; image should be cached")
	}

	other := NewCyQrCode(CyQrCodeOptions{Modules: 25, Seed: 20261216})
	if !cyQrTestMatrixEqual(first, other.matrix) {
		t.Error("same seed produced different matrix across instances")
	}
	diffSeed := NewCyQrCode(CyQrCodeOptions{Modules: 25, Seed: 42})
	if cyQrTestMatrixEqual(first, diffSeed.matrix) {
		t.Error("different seed should produce a different demo matrix")
	}

	n := 25
	if len(q.matrix) != n {
		t.Fatalf("matrix rows = %d, want %d", len(q.matrix), n)
	}
	for _, row := range q.matrix {
		if len(row) != n {
			t.Fatalf("matrix row len = %d, want %d", len(row), n)
		}
	}
	// 三个 7×7 定位图案：外框为实、1 环为空、中心 3×3 为实。
	corners := [][2]int{{0, 0}, {n - 7, 0}, {0, n - 7}}
	for _, c := range corners {
		ox, oy := c[0], c[1]
		for ly := 0; ly < 7; ly++ {
			for lx := 0; lx < 7; lx++ {
				want := (lx == 0 || lx == 6 || ly == 0 || ly == 6) || (lx >= 2 && lx <= 4 && ly >= 2 && ly <= 4)
				if got := q.matrix[oy+ly][ox+lx]; got != want {
					t.Errorf("finder at (%d,%d) rel(%d,%d) = %v, want %v", ox, oy, lx, ly, got, want)
				}
			}
		}
	}
	// 8×8 定位角周围清空带：拐角处 8×8 内、7×7 外的单元强制为空。
	clearChecks := []struct{ x, y int }{
		{7, 0}, {7, 7}, {0, 7}, {n - 8, 0}, {n - 8, 7}, {n - 1, 7},
		{0, n - 8}, {7, n - 8}, {7, n - 1},
	}
	for _, p := range clearChecks {
		if q.matrix[p.y][p.x] {
			t.Errorf("clear band cell (%d,%d) should be false", p.x, p.y)
		}
	}
	// 尺寸与像素模块：默认 190，N=25，scale=floor(190/25)=7，图像 175×175 居中。
	if r.MinSize().Width != 190 || r.MinSize().Height != 190 {
		t.Errorf("MinSize = %v, want 190x190", r.MinSize())
	}
	if r.scale != 7 {
		t.Errorf("scale = %d, want 7", r.scale)
	}
	if r.side != 175 {
		t.Errorf("image side = %d, want 175", r.side)
	}
	b := secondImg.Bounds()
	if b.Dx() != 175 || b.Dy() != 175 {
		t.Errorf("image bounds = %v, want 175x175", b)
	}
	if r.img.Size().Width != 175 || r.img.Size().Height != 175 {
		t.Errorf("image object size = %v, want 175x175", r.img.Size())
	}
	if r.img.Position().X < 0 || r.img.Position().X+r.img.Size().Width > 190 {
		t.Errorf("image x = %v out of 190 bounds", r.img.Position().X)
	}
}

// TC-C18-02：合法 Matrix（21×21）按矩阵绘制，忽略种子；输出与入参逐格一致。
func TestCyQrCode_TC_C18_02(t *testing.T) {
	test.NewTempApp(t)
	n := 21
	m := make([][]bool, n)
	for y := 0; y < n; y++ {
		m[y] = make([]bool, n)
		for x := 0; x < n; x++ {
			m[y][x] = (x+y)%3 == 0
		}
	}
	dark := color.NRGBA{R: 0x10, G: 0x20, B: 0x30, A: 0xff}
	light := color.NRGBA{R: 0xf0, G: 0xe0, B: 0xd0, A: 0xff}
	snap := cyQrCloneMatrix(m)
	q := NewCyQrCode(CyQrCodeOptions{Matrix: m, Seed: 77, DarkColor: dark, LightColor: light})
	if len(q.matrix) != n {
		t.Fatalf("matrix rows = %d, want %d", len(q.matrix), n)
	}
	if !cyQrTestMatrixEqual(q.matrix, snap) {
		t.Error("effective matrix differs from input Matrix")
	}
	// 修改入参不影响组件内部副本。
	m[0][0] = !m[0][0]
	if q.matrix[0][0] == m[0][0] {
		t.Error("component should keep an internal copy of Matrix")
	}
	if !cyQrTestMatrixEqual(q.matrix, snap) {
		t.Error("mutating caller Matrix should not change component matrix")
	}
	// 另一个不同种子但同矩阵，输出矩阵完全相同（忽略演示种子）。
	q2 := NewCyQrCode(CyQrCodeOptions{Matrix: snap, Seed: 999, DarkColor: dark, LightColor: light})
	if !cyQrTestMatrixEqual(q.matrix, q2.matrix) {
		t.Error("valid Matrix should ignore demo seed")
	}

	r := cyQrTestRenderer(t, q)
	if r.scale != 9 { // floor(190/21)=9
		t.Errorf("scale = %d, want 9", r.scale)
	}
	img := r.img.Image.(*image.RGBA)
	if img.Bounds().Dx() != 189 || img.Bounds().Dy() != 189 {
		t.Errorf("image bounds = %v, want 189x189", img.Bounds())
	}
	useMatrix := cyQrCloneMatrix(q.matrix)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			px := x*9 + 4
			py := y*9 + 4
			got := color.NRGBAModel.Convert(img.RGBAAt(px, py)).(color.NRGBA)
			want := light
			if useMatrix[y][x] {
				want = dark
			}
			if got != want {
				t.Fatalf("pixel module (%d,%d) color = %+v, want %+v", x, y, got, want)
			}
		}
	}
}

// TC-C18-03：点击二维码中心触发 OnTapped 一次（整块热区）。
func TestCyQrCode_TC_C18_03(t *testing.T) {
	test.NewTempApp(t)
	calls := 0
	q := NewCyQrCode(CyQrCodeOptions{OnTapped: func() { calls++ }})
	r := cyQrTestRenderer(t, q)
	r.Layout(fyne.NewSize(190, 190))
	if _, ok := any(q).(fyne.Tappable); !ok {
		t.Fatal("CyQrCode must implement fyne.Tappable")
	}
	test.TapAt(q, fyne.NewPos(95, 95))
	if calls != 1 {
		t.Fatalf("OnTapped calls = %d, want 1", calls)
	}
	if q.size < 44 {
		t.Errorf("touch size = %v, want >= 44", q.size)
	}
	// 默认可不传 OnTapped，不 panic。
	noop := NewCyQrCode(CyQrCodeOptions{})
	test.TapAt(noop, fyne.NewPos(10, 10))
}

// TC-C18-04：Modules 24（偶数）/ Matrix 行数不匹配 → 回退 25 阶演示矩阵并记告警日志，不 panic。
func TestCyQrCode_TC_C18_04(t *testing.T) {
	test.NewTempApp(t)
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(prev)

	q := NewCyQrCode(CyQrCodeOptions{Modules: 24})
	if q.modules != 25 || len(q.matrix) != 25 {
		t.Errorf("even Modules fallback: modules=%d rows=%d, want 25/25", q.modules, len(q.matrix))
	}
	if !strings.Contains(buf.String(), "[C18]") {
		t.Errorf("log = %q, want [C18] warning", buf.String())
	}
	// 回退矩阵应为 25 阶默认种子演示矩阵。
	want := NewCyQrCode(CyQrCodeOptions{Modules: 25, Seed: 20261216})
	if !cyQrTestMatrixEqual(q.matrix, want.matrix) {
		t.Error("fallback matrix should equal 25-order default demo matrix")
	}

	// Matrix 行数/列数不匹配。
	buf.Reset()
	bad := make([][]bool, 21)
	for i := range bad {
		bad[i] = make([]bool, 21)
	}
	bad[3] = make([]bool, 20)
	q2 := NewCyQrCode(CyQrCodeOptions{Matrix: bad})
	if len(q2.matrix) != 25 {
		t.Errorf("invalid Matrix fallback rows = %d, want 25", len(q2.matrix))
	}
	if !strings.Contains(buf.String(), "[C18]") {
		t.Errorf("log after invalid Matrix = %q, want [C18] warning", buf.String())
	}
	if !cyQrTestMatrixEqual(q2.matrix, want.matrix) {
		t.Error("invalid Matrix should fall back to 25-order default demo matrix")
	}

	// 非方阵 / 偶数阶外部矩阵同样回退，不 panic。
	buf.Reset()
	q3 := NewCyQrCode(CyQrCodeOptions{Matrix: make([][]bool, 22)})
	if len(q3.matrix) != 25 {
		t.Errorf("non-square/even Matrix fallback rows = %d, want 25", len(q3.matrix))
	}
	if !strings.Contains(buf.String(), "[C18]") {
		t.Errorf("log after 22x?? Matrix = %q, want [C18] warning", buf.String())
	}
	// 其它非法 Modules 回退 25。
	for _, mod := range []int{20, 23 + 1, 35, 1} {
		buf.Reset()
		qq := NewCyQrCode(CyQrCodeOptions{Modules: mod})
		if qq.modules != 25 || len(qq.matrix) != 25 {
			t.Errorf("Modules %d fallback = %d/%d rows, want 25/25", mod, qq.modules, len(qq.matrix))
		}
		if !strings.Contains(buf.String(), "[C18]") {
			t.Errorf("Modules %d should log [C18], got %q", mod, buf.String())
		}
	}
	// 合法奇数 Modules 与 Size 范围。
	q4 := NewCyQrCode(CyQrCodeOptions{Modules: 33, Size: 100})
	if q4.modules != 33 || len(q4.matrix) != 33 {
		t.Errorf("valid Modules 33: modules=%d rows=%d", q4.modules, len(q4.matrix))
	}
	if q4.size != 120 {
		t.Errorf("Size clamped low = %v, want 120", q4.size)
	}
	// 默认值。
	def := NewCyQrCode(CyQrCodeOptions{})
	if def.modules != 25 || def.seed != 20261216 || def.size != 190 {
		t.Errorf("defaults = modules %d seed %d size %v, want 25/20261216/190", def.modules, def.seed, def.size)
	}
	if def.dark != cyQrDefaultDark || def.light != cyQrDefaultLight {
		t.Errorf("default colors = %+v/%+v", def.dark, def.light)
	}
}
