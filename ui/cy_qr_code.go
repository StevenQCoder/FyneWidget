package ui

import (
	"image"
	"image/color"
	"log"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// C18 CyQrCode 二维码占位图（规格 §5 C18 / 附录 A C18）。
//
// 自绘二维码：优先按外部 Matrix 原样绘制；Matrix 为空/非法时按 Modules/Seed
// 生成确定性演示矩阵（LCG + 三个 7×7 定位角 + 8×8 清空带），不引入编码库/网络。
// 无 setter；整块可点触发 OnTapped。

const (
	cyQrDefaultModules = 25
	cyQrDefaultSeed    = int64(20261216)
	cyQrDefaultSize    = float32(190)
	cyQrMinSize        = float32(120)
	cyQrMaxSize        = float32(260)
	cyQrMinModules     = 21
	cyQrMaxModules     = 33
)

// 规格 §5 C18 参数表声明的默认前景/背景色。
var (
	cyQrDefaultDark  = color.NRGBA{R: 0x11, G: 0x1a, B: 0x2b, A: 0xff}
	cyQrDefaultLight = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
)

// CyQrCodeOptions 是 C18 CyQrCode 的构造参数（使用说明 §5.1）。
type CyQrCodeOptions struct {
	Matrix     [][]bool
	Modules    int
	Seed       int64
	Size       float32
	DarkColor  color.Color
	LightColor color.Color
	OnTapped   func()
}

// CyQrCode 是二维码占位图组件（无 setter，更新由控制器重建或 Refresh）。
type CyQrCode struct {
	widget.BaseWidget

	matrix   [][]bool // 生效矩阵（外部 Matrix 副本或演示矩阵）
	modules  int
	seed     int64
	size     float32
	dark     color.NRGBA
	light    color.NRGBA
	onTapped func()

	rend *cyQrRenderer
}

var _ fyne.Tappable = (*CyQrCode)(nil)

// NewCyQrCode 构造二维码组件。Matrix 非法（非方阵/阶数不在 21–33/非奇数）时
// 回退演示矩阵并记告警日志；Modules 非法（非 21–33 奇数）回退 25；Size 范围 120–260。
func NewCyQrCode(o CyQrCodeOptions) *CyQrCode {
	modules := cyQrNormalizeModules(o.Modules)
	seed := o.Seed
	if seed == 0 {
		seed = cyQrDefaultSeed
	}
	size := cyQrNormalizeSize(o.Size)
	dark := cyQrNormalizeColor(o.DarkColor, cyQrDefaultDark)
	light := cyQrNormalizeColor(o.LightColor, cyQrDefaultLight)

	var matrix [][]bool
	if o.Matrix != nil {
		if cyQrValidateMatrix(o.Matrix) {
			matrix = cyQrCloneMatrix(o.Matrix)
		} else {
			log.Printf("[C18] invalid Matrix: want square odd %d–%d, got rows=%d; fallback to %d-order demo matrix",
				cyQrMinModules, cyQrMaxModules, len(o.Matrix), modules)
		}
	}
	if matrix == nil {
		matrix = cyQrGenerateDemo(modules, seed)
	}

	q := &CyQrCode{
		matrix:   matrix,
		modules:  modules,
		seed:     seed,
		size:     size,
		dark:     dark,
		light:    light,
		onTapped: o.OnTapped,
	}
	q.ExtendBaseWidget(q)
	return q
}

// Tapped 触发整块二维码点击回调（热区为整个 Size×Size 区域）。
func (q *CyQrCode) Tapped(*fyne.PointEvent) {
	if q.onTapped != nil {
		q.onTapped()
	}
}

func cyQrNormalizeModules(modules int) int {
	if modules == 0 {
		return cyQrDefaultModules
	}
	if modules < cyQrMinModules || modules > cyQrMaxModules || modules%2 == 0 {
		log.Printf("[C18] invalid Modules %d: want odd %d–%d, fallback to %d",
			modules, cyQrMinModules, cyQrMaxModules, cyQrDefaultModules)
		return cyQrDefaultModules
	}
	return modules
}

func cyQrNormalizeSize(size float32) float32 {
	if math.IsNaN(float64(size)) || math.IsInf(float64(size), 0) {
		log.Printf("[C18] invalid Size %v, fallback to %v", size, cyQrDefaultSize)
		return cyQrDefaultSize
	}
	if size == 0 {
		return cyQrDefaultSize
	}
	if size < cyQrMinSize {
		log.Printf("[C18] Size %v below minimum %v, clamped", size, cyQrMinSize)
		return cyQrMinSize
	}
	if size > cyQrMaxSize {
		log.Printf("[C18] Size %v above maximum %v, clamped", size, cyQrMaxSize)
		return cyQrMaxSize
	}
	return size
}

func cyQrNormalizeColor(c color.Color, fallback color.NRGBA) color.NRGBA {
	if c == nil {
		return fallback
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func cyQrValidateMatrix(m [][]bool) bool {
	n := len(m)
	if n < cyQrMinModules || n > cyQrMaxModules || n%2 == 0 {
		return false
	}
	for _, row := range m {
		if len(row) != n {
			return false
		}
	}
	return true
}

func cyQrCloneMatrix(m [][]bool) [][]bool {
	out := make([][]bool, len(m))
	for i, row := range m {
		out[i] = append([]bool(nil), row...)
	}
	return out
}

// cyQrFinder 返回 (x,y) 是否位于三个 7×7 定位角之一，以及定位图案该格是否为实心。
func cyQrFinder(x, y, n int) (inCorner bool, on bool) {
	inCorner = (x < 7 && y < 7) || (x >= n-7 && y < 7) || (x < 7 && y >= n-7)
	if !inCorner {
		return false, false
	}
	lx := x
	if x >= n-7 {
		lx = x - (n - 7)
	}
	ly := y
	if y >= n-7 {
		ly = y - (n - 7)
	}
	on = (lx == 0 || lx == 6 || ly == 0 || ly == 6) || (lx >= 2 && lx <= 4 && ly >= 2 && ly <= 4)
	return true, on
}

// cyQrGenerateDemo 按规格 §5 C18 生成规则（与 DEMO renderQR 一致）生成演示矩阵：
// LCG seed=(seed*1103515245+12345)&0x7fffffff，取值 seed/0x7fffffff；
// 非定位区随机 >0.52 为实；三个 8×8 定位角周围区域强制清空。
func cyQrGenerateDemo(n int, seed int64) [][]bool {
	out := make([][]bool, n)
	for i := range out {
		out[i] = make([]bool, n)
	}
	s := seed
	rnd := func() float64 {
		s = (s*1103515245 + 12345) & 0x7fffffff
		return float64(s) / float64(0x7fffffff)
	}
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			inCorner, finder := cyQrFinder(x, y, n)
			var on bool
			if inCorner {
				on = finder
			} else {
				on = rnd() > 0.52
				if (x < 8 && y < 8) || (x >= n-8 && y < 8) || (x < 8 && y >= n-8) {
					on = false
				}
			}
			out[y][x] = on
		}
	}
	return out
}

func cyQrModuleScale(size float32, modules int) int {
	if modules <= 0 {
		return 1
	}
	scale := int(math.Floor(float64(size) / float64(modules)))
	if scale < 1 {
		scale = 1
	}
	return scale
}

// CreateRenderer 创建二维码渲染器（生成整数像素模块的 RGBA 图）。
func (q *CyQrCode) CreateRenderer() fyne.WidgetRenderer {
	q.ExtendBaseWidget(q)
	r := &cyQrRenderer{qr: q}
	r.img = canvas.NewImageFromImage(r.buildImage())
	r.img.FillMode = canvas.ImageFillContain
	r.objects = []fyne.CanvasObject{r.img}
	q.rend = r
	r.Refresh()
	return r
}

type cyQrRenderer struct {
	qr  *CyQrCode
	img *canvas.Image

	built bool
	side  int // 图像像素边长 N*scale
	scale int
	dark  color.NRGBA
	light color.NRGBA

	objects []fyne.CanvasObject
}

func (r *cyQrRenderer) buildImage() *image.RGBA {
	q := r.qr
	n := len(q.matrix)
	scale := cyQrModuleScale(q.size, n)
	side := n * scale
	img := image.NewRGBA(image.Rect(0, 0, side, side))
	light := color.RGBAModel.Convert(q.light).(color.RGBA)
	dark := color.RGBAModel.Convert(q.dark).(color.RGBA)
	fill := func(x0, y0, x1, y1 int, c color.RGBA) {
		for yy := y0; yy < y1; yy++ {
			for xx := x0; xx < x1; xx++ {
				img.SetRGBA(xx, yy, c)
			}
		}
	}
	fill(0, 0, side, side, light)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			if q.matrix[y][x] {
				fill(x*scale, y*scale, (x+1)*scale, (y+1)*scale, dark)
			}
		}
	}
	r.built = true
	r.side = side
	r.scale = scale
	r.dark = q.dark
	r.light = q.light
	return img
}

func (r *cyQrRenderer) Refresh() {
	q := r.qr
	n := len(q.matrix)
	scale := cyQrModuleScale(q.size, n)
	side := n * scale
	// 缓存策略：模块矩阵在构造时确定；仅当模块像素尺寸/颜色变化时重算图像。
	if !r.built || r.side != side || r.scale != scale || r.dark != q.dark || r.light != q.light {
		r.img.Image = r.buildImage()
	}
	r.img.FillMode = canvas.ImageFillContain
	r.img.Refresh()
	r.Layout(fyne.NewSize(q.size, q.size))
}

func (r *cyQrRenderer) Layout(size fyne.Size) {
	q := r.qr
	side := q.size
	if side <= 0 {
		side = cyQrDefaultSize
	}
	n := len(q.matrix)
	scale := cyQrModuleScale(side, n)
	imgSide := float32(n * scale)
	offset := float32(int((side - imgSide) / 2))
	if offset < 0 {
		offset = 0
	}
	r.img.Move(fyne.NewPos(offset, offset))
	r.img.Resize(fyne.NewSize(imgSide, imgSide))
}

func (r *cyQrRenderer) MinSize() fyne.Size {
	side := r.qr.size
	if side <= 0 {
		side = cyQrDefaultSize
	}
	return fyne.NewSize(side, side)
}

func (r *cyQrRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyQrRenderer) Destroy()                     {}
