// Package ui implements the Triwin Fyne v2 component library.
package ui

import (
	"fmt"
	"image/color"
	"log"
	"math"
	"strconv"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

const (
	cyIconDefaultSize   float32 = 18
	cyIconMinSize       float32 = 11
	cyIconMaxSize       float32 = 32
	cyIconDefaultStroke float32 = 1.8
	cyIconMinStroke     float32 = 1.5
	cyIconMaxStroke     float32 = 2.2
	cyIconBarcodeStroke float32 = 2.0
)

// cyIconDefaultColor 为规格 §1.3 的 text2 令牌，作为 Color 为 nil 时的回退色。
var cyIconDefaultColor = color.NRGBA{R: 0x5b, G: 0x68, B: 0x79, A: 0xff}

const cyIconFallbackSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 16v-4M12 8h.01"/></svg>`

// cyIconNames 为规格 §5 C02 定义的 32 个内置图标名，顺序与清单一致。
var cyIconNames = [...]string{
	"printer", "tasks", "device", "settings",
	"alert", "check", "info", "x",
	"refresh", "block", "top", "reprint",
	"link", "clock", "box", "activity",
	"shield", "save", "pause", "play",
	"search", "barcode", "calendar", "log",
	"qr", "logout", "user", "dept",
	"help", "caret", "left", "right",
}

var cyIconNameSet = func() map[string]struct{} {
	m := make(map[string]struct{}, len(cyIconNames))
	for _, name := range cyIconNames {
		m[name] = struct{}{}
	}
	return m
}()

type cyIconCacheStore struct {
	mu        sync.RWMutex
	resources map[string]fyne.Resource
}

var cyIconCache = &cyIconCacheStore{resources: make(map[string]fyne.Resource)}

// resetIconCache 清空图标资源缓存，仅供同包测试隔离使用。
func resetIconCache() {
	cyIconCache.mu.Lock()
	defer cyIconCache.mu.Unlock()
	cyIconCache.resources = make(map[string]fyne.Resource)
}

// CyIcon 渲染规格 §5 C02 的 32 个内置矢量图标之一。
type CyIcon struct {
	widget.BaseWidget

	name   string
	size   float32
	color  color.NRGBA
	stroke float32

	// revision 仅在属性实际变化时递增，供同包测试验证无变化不重绘。
	revision uint64
}

// NewCyIcon 创建指定名称、尺寸与颜色的图标，默认线宽为 1.8。
// 表外图标名回退为 info 并记录调试日志；size 越界按 [11,32] 夹取，
// c 为 nil 时回退为 text2 令牌色。
func NewCyIcon(name string, size float32, c color.Color) *CyIcon {
	icon := &CyIcon{
		name:   cyIconNormalizeName(name),
		size:   cyIconNormalizeSize(size),
		color:  cyIconResolveColor(c),
		stroke: cyIconDefaultStroke,
	}
	icon.ExtendBaseWidget(icon)
	// 预热缓存，保证构造完成后对应资源已可用。
	_ = cyIconResource(icon.name, icon.color, icon.effectiveStroke())
	return icon
}

// SetName 切换图标名；表外名称回退为 info 并记录调试日志。
func (i *CyIcon) SetName(name string) {
	normalized := cyIconNormalizeName(name)
	if normalized == i.name {
		return
	}
	i.name = normalized
	i.markUpdated()
}

// SetColor 更新图标颜色；nil 回退为 text2 令牌色。
func (i *CyIcon) SetColor(c color.Color) {
	resolved := cyIconResolveColor(c)
	if resolved == i.color {
		return
	}
	i.color = resolved
	i.markUpdated()
}

// SetStroke 更新线宽，取值限定在 1.5–2.2。
func (i *CyIcon) SetStroke(w float32) {
	normalized := cyIconNormalizeStroke(w)
	if normalized == i.stroke {
		return
	}
	i.stroke = normalized
	i.markUpdated()
}

// SetSize 更新图标边长，取值限定在 11–32 px。
func (i *CyIcon) SetSize(size float32) {
	normalized := cyIconNormalizeSize(size)
	if normalized == i.size {
		return
	}
	i.size = normalized
	i.markUpdated()
}

func (i *CyIcon) markUpdated() {
	i.revision++
	i.Refresh()
}

func (i *CyIcon) effectiveStroke() float32 {
	if i.name == "barcode" {
		return cyIconBarcodeStroke
	}
	return i.stroke
}

// CreateRenderer 创建图标渲染器；渲染器持有单个按内容尺寸缩放的图像对象。
func (i *CyIcon) CreateRenderer() fyne.WidgetRenderer {
	img := canvas.NewImageFromResource(cyIconResource(i.name, i.color, i.effectiveStroke()))
	img.FillMode = canvas.ImageFillContain
	r := &cyIconRenderer{
		icon:    i,
		image:   img,
		objects: []fyne.CanvasObject{img},
	}
	r.Refresh()
	return r
}

type cyIconRenderer struct {
	icon    *CyIcon
	image   *canvas.Image
	objects []fyne.CanvasObject
}

func (r *cyIconRenderer) Refresh() {
	res := cyIconResource(r.icon.name, r.icon.color, r.icon.effectiveStroke())
	if r.image.Resource != res {
		r.image.Resource = res
		r.image.Image = nil
		r.image.Refresh()
	}
	r.Layout(r.icon.Size())
}

func (r *cyIconRenderer) Layout(size fyne.Size) {
	logical := fyne.NewSize(r.icon.size, r.icon.size)
	if r.image.Size() != logical {
		r.image.Resize(logical)
	}
	r.image.Move(fyne.NewPos(0, 0))
}

func (r *cyIconRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.icon.size, r.icon.size)
}

func (r *cyIconRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *cyIconRenderer) Destroy() {}

func cyIconNormalizeName(name string) string {
	if _, ok := cyIconNameSet[name]; ok {
		return name
	}
	log.Printf("[ui] CyIcon: unknown icon name %q, fallback to %q", name, "info")
	return "info"
}

func cyIconNormalizeSize(size float32) float32 {
	if math.IsNaN(float64(size)) || size <= 0 {
		log.Printf("[ui] CyIcon: invalid size %v, fallback to %.0f", size, cyIconDefaultSize)
		return cyIconDefaultSize
	}
	if size < cyIconMinSize {
		log.Printf("[ui] CyIcon: size %v below minimum %.0f, clamped", size, cyIconMinSize)
		return cyIconMinSize
	}
	if size > cyIconMaxSize {
		log.Printf("[ui] CyIcon: size %v above maximum %.0f, clamped", size, cyIconMaxSize)
		return cyIconMaxSize
	}
	return size
}

func cyIconNormalizeStroke(w float32) float32 {
	if math.IsNaN(float64(w)) || w <= 0 {
		log.Printf("[ui] CyIcon: invalid stroke %v, fallback to %.1f", w, cyIconDefaultStroke)
		return cyIconDefaultStroke
	}
	if w < cyIconMinStroke {
		log.Printf("[ui] CyIcon: stroke %v below minimum %.1f, clamped", w, cyIconMinStroke)
		return cyIconMinStroke
	}
	if w > cyIconMaxStroke {
		log.Printf("[ui] CyIcon: stroke %v above maximum %.1f, clamped", w, cyIconMaxStroke)
		return cyIconMaxStroke
	}
	return w
}

func cyIconResolveColor(c color.Color) color.NRGBA {
	if c == nil {
		return cyIconDefaultColor
	}
	nrgba := color.NRGBAModel.Convert(c).(color.NRGBA)
	nrgba.A = 0xff
	return nrgba
}

func cyIconHex(c color.NRGBA) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

func cyIconStrokeText(stroke float32) string {
	return strconv.FormatFloat(float64(stroke), 'f', -1, 32)
}

func cyIconCacheKey(name string, c color.NRGBA, stroke float32) string {
	return name + "|" + cyIconHex(c) + "|" + cyIconStrokeText(stroke)
}

func cyIconResourceName(name, hex, stroke string) string {
	return "cy_icon_" + name + "_" + strings.TrimPrefix(hex, "#") + "_" + stroke + ".svg"
}

// cyIconInject 把模板中的 currentColor 替换为具体颜色，并仅替换 SVG 根节点
// 的默认线宽；子节点显式声明的 stroke-width（如 barcode 固定 2）保持不变。
func cyIconInject(tmpl, hex, strokeText string) string {
	content := strings.ReplaceAll(tmpl, "currentColor", hex)
	start := strings.Index(content, "<svg")
	if start < 0 {
		return content
	}
	endRel := strings.IndexByte(content[start:], '>')
	if endRel < 0 {
		return content
	}
	end := start + endRel
	root := content[start:end]
	root = strings.Replace(root, `stroke-width="1.8"`, `stroke-width="`+strokeText+`"`, 1)
	return content[:start] + root + content[end:]
}

func cyIconResource(name string, c color.NRGBA, stroke float32) fyne.Resource {
	if _, ok := cyIconNameSet[name]; !ok {
		name = "info"
	}
	key := cyIconCacheKey(name, c, stroke)

	cyIconCache.mu.RLock()
	if res, ok := cyIconCache.resources[key]; ok {
		cyIconCache.mu.RUnlock()
		return res
	}
	cyIconCache.mu.RUnlock()

	tmpl, err := cyAssets.ReadFile("assets/icons/" + name + ".svg")
	if err != nil {
		log.Printf("[ui] CyIcon: failed to load icon %q: %v, fallback to %q", name, err, "info")
		tmpl = []byte(cyIconFallbackSVG)
	}

	hex := cyIconHex(c)
	strokeText := cyIconStrokeText(stroke)
	content := cyIconInject(string(tmpl), hex, strokeText)

	res := fyne.Resource(fyne.NewStaticResource(cyIconResourceName(name, hex, strokeText), []byte(content)))

	cyIconCache.mu.Lock()
	if existing, ok := cyIconCache.resources[key]; ok {
		res = existing
	} else {
		cyIconCache.resources[key] = res
	}
	cyIconCache.mu.Unlock()
	return res
}
