package ui

import (
	"image/color"
	"log"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// C31 CyDialog 通用对话框（规格 §5 C31 / 附录 A C31）。
//
// 头（标题 + 副标题 + 关闭按钮）— 体（可滚动内容）— 脚（动作区）三段式自绘弹层。
// 组件不负责显示/隐藏（由 C30 CyOverlayHost 增删层控制），也不处理遮罩点击。

const (
	cyDialogLogPrefix          = "[C31] "
	cyDialogDefaultWidth       = float32(520)
	cyDialogMinWidth           = float32(360)
	cyDialogMaxWidth           = float32(1200)
	cyDialogDefaultRatio       = float32(0.94)
	cyDialogMinRatio           = float32(0.8)
	cyDialogMaxRatio           = float32(0.96)
	cyDialogRadius             = float32(16)
	cyDialogBorderWidth        = float32(1)
	cyDialogHeaderPadV         = float32(16)
	cyDialogHeaderPadH         = float32(20)
	cyDialogTitleSizeWide      = float32(19)
	cyDialogTitleSizeCompact   = float32(18)
	cyDialogSubtitleSize       = float32(12.5)
	cyDialogTitleSubtitleGap   = float32(4)
	cyDialogCloseSize          = float32(44)
	cyDialogCloseIconSize      = float32(19)
	cyDialogCloseRadius        = float32(9)
	cyDialogHeaderCloseGap     = float32(14)
	cyDialogFooterPadV         = float32(12)
	cyDialogFooterPadH         = float32(20)
	cyDialogFooterMinHeight    = float32(44)
	cyDialogBodyPaddingMax     = float32(24)
	cyDialogCloseA11yLabel     = "关闭弹窗"
	cyDialogFooterAlignEnd     = "end"
	cyDialogFooterAlignBetween = "between"
)

// 组件私有色值，来自规格 §5 C31（头部渐变 #f5f9ff→#fff）。
var (
	cyDialogGradientStart = color.NRGBA{R: 0xf5, G: 0xf9, B: 0xff, A: 0xff}
	cyDialogGradientEnd   = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
)

// CyDialogOptions 是 CyDialog 的构造参数（字段与规格 §5 C31 参数表、附录 A 一致）。
type CyDialogOptions struct {
	Title          string
	Subtitle       string
	Width          float32
	Height         float32
	MaxHeightRatio float32
	HeaderGradient bool
	ShowHeader     bool
	ShowClose      bool
	CloseEnabled   bool
	MaskClosable   bool
	Body           fyne.CanvasObject
	BodyScroll     bool
	BodyPadding    [4]float32 // 上/右/下/左
	Footer         fyne.CanvasObject
	FooterAlign    string // "end" | "between"
	OnClose        func()
}

// CyDialog 通用对话框。
//
// 说明：HeaderGradient/ShowHeader/ShowClose/CloseEnabled/MaskClosable/BodyScroll
// 在规格中默认 true，但 Go 布尔零值为 false；与仓库内 C05 的约定一致，
// 调用方需显式传入 true 以启用（false 始终按字面值生效，例如强制态 CloseEnabled:false）。
type CyDialog struct {
	widget.BaseWidget

	title          string
	subtitle       string
	width          float32
	height         float32
	maxHeightRatio float32
	headerGradient bool
	showHeader     bool
	showClose      bool
	closeEnabled   bool
	maskClosable   bool
	body           fyne.CanvasObject
	bodyScroll     bool
	bodyPadding    [4]float32
	footer         fyne.CanvasObject
	footerAlign    string
	onClose        func()

	rend *cyDialogRenderer
}

// NewCyDialog 构造通用对话框，越界数值按规格钳制并记录调试日志。
func NewCyDialog(o CyDialogOptions) *CyDialog {
	d := &CyDialog{
		title:          o.Title,
		subtitle:       o.Subtitle,
		width:          cyDialogNormalizeWidth(o.Width),
		height:         cyDialogNormalizeHeight(o.Height),
		maxHeightRatio: cyDialogNormalizeRatio(o.MaxHeightRatio),
		headerGradient: o.HeaderGradient,
		showHeader:     o.ShowHeader,
		showClose:      o.ShowClose,
		closeEnabled:   o.CloseEnabled,
		maskClosable:   o.MaskClosable,
		body:           o.Body,
		bodyScroll:     o.BodyScroll,
		bodyPadding:    cyDialogNormalizeBodyPadding(o.BodyPadding),
		footer:         o.Footer,
		footerAlign:    cyDialogNormalizeFooterAlign(o.FooterAlign),
		onClose:        o.OnClose,
	}
	d.ExtendBaseWidget(d)
	return d
}

func cyDialogNormalizeWidth(w float32) float32 {
	if w == 0 {
		return cyDialogDefaultWidth
	}
	if math.IsNaN(float64(w)) || math.IsInf(float64(w), 0) {
		log.Printf("%sinvalid Width=%v, fallback to %.0f", cyDialogLogPrefix, w, cyDialogDefaultWidth)
		return cyDialogDefaultWidth
	}
	if w < cyDialogMinWidth {
		log.Printf("%sWidth=%v below minimum %.0f, clamped", cyDialogLogPrefix, w, cyDialogMinWidth)
		return cyDialogMinWidth
	}
	if w > cyDialogMaxWidth {
		log.Printf("%sWidth=%v above maximum %.0f, clamped", cyDialogLogPrefix, w, cyDialogMaxWidth)
		return cyDialogMaxWidth
	}
	return w
}

func cyDialogNormalizeHeight(h float32) float32 {
	if h == 0 {
		return 0
	}
	if math.IsNaN(float64(h)) || math.IsInf(float64(h), 0) || h < 0 {
		log.Printf("%sinvalid Height=%v, fallback to 0 (auto)", cyDialogLogPrefix, h)
		return 0
	}
	return h
}

func cyDialogNormalizeRatio(r float32) float32 {
	if r == 0 {
		return cyDialogDefaultRatio
	}
	if math.IsNaN(float64(r)) || math.IsInf(float64(r), 0) {
		log.Printf("%sinvalid MaxHeightRatio=%v, fallback to %.2f", cyDialogLogPrefix, r, cyDialogDefaultRatio)
		return cyDialogDefaultRatio
	}
	if r < cyDialogMinRatio {
		log.Printf("%sMaxHeightRatio=%v below minimum %.2f, clamped", cyDialogLogPrefix, r, cyDialogMinRatio)
		return cyDialogMinRatio
	}
	if r > cyDialogMaxRatio {
		log.Printf("%sMaxHeightRatio=%v above maximum %.2f, clamped", cyDialogLogPrefix, r, cyDialogMaxRatio)
		return cyDialogMaxRatio
	}
	return r
}

func cyDialogNormalizeBodyPadding(p [4]float32) [4]float32 {
	for i, v := range p {
		if math.IsNaN(float64(v)) || v < 0 {
			log.Printf("%sBodyPadding[%d]=%v invalid, fallback to 0", cyDialogLogPrefix, i, v)
			p[i] = 0
			continue
		}
		if v > cyDialogBodyPaddingMax {
			log.Printf("%sBodyPadding[%d]=%v above maximum %.0f, clamped", cyDialogLogPrefix, i, v, cyDialogBodyPaddingMax)
			p[i] = cyDialogBodyPaddingMax
		}
	}
	return p
}

func cyDialogNormalizeFooterAlign(align string) string {
	switch align {
	case "", cyDialogFooterAlignEnd:
		return cyDialogFooterAlignEnd
	case cyDialogFooterAlignBetween:
		return cyDialogFooterAlignBetween
	default:
		log.Printf("%sunknown FooterAlign %q, fallback to %q", cyDialogLogPrefix, align, cyDialogFooterAlignEnd)
		return cyDialogFooterAlignEnd
	}
}

// SetTitle 更新头部标题并重绘；ShowHeader=false 时仍保留字段供后续显示。
func (d *CyDialog) SetTitle(title string) {
	if d.title == title {
		return
	}
	d.title = title
	d.Refresh()
}

// SetSubtitle 更新头部副标题并重绘。
func (d *CyDialog) SetSubtitle(subtitle string) {
	if d.subtitle == subtitle {
		return
	}
	d.subtitle = subtitle
	d.Refresh()
}

// SetBody 替换主体内容并重排（BodyScroll 包络保持）。
func (d *CyDialog) SetBody(body fyne.CanvasObject) {
	if d.body == body {
		return
	}
	d.body = body
	d.Refresh()
}

// SetFooter 替换底部动作区（nil 隐藏底部）。
func (d *CyDialog) SetFooter(footer fyne.CanvasObject) {
	if d.footer == footer {
		return
	}
	d.footer = footer
	d.Refresh()
}

// Close 触发关闭：CloseEnabled=true 时同步调用 OnClose 一次；
// CloseEnabled=false 时无操作；不自行从宿主卸载。
func (d *CyDialog) Close() {
	if !d.closeEnabled {
		return
	}
	if d.onClose != nil {
		d.onClose()
	}
}

func (d *CyDialog) CreateRenderer() fyne.WidgetRenderer {
	d.ExtendBaseWidget(d)
	r := &cyDialogRenderer{dialog: d}
	r.rebuild()
	d.rend = r
	return r
}

// ---------------- 渲染器 ----------------

type cyDialogRenderer struct {
	dialog  *CyDialog
	surface *cyDialogSurface
	frame   *cyDialogFrame
	header  *cyDialogHeader
	body    fyne.CanvasObject
	scroll  *container.Scroll
	footer  *cyDialogFooter
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyDialogRenderer)(nil)

func (r *cyDialogRenderer) rebuild() {
	d := r.dialog
	r.header = nil
	if d.showHeader {
		r.header = newCyDialogHeader(d.title, d.subtitle, d.headerGradient, d.showClose && d.closeEnabled, d.onClose)
	}
	r.scroll = nil
	var inner fyne.CanvasObject = d.body
	if d.bodyScroll && d.body != nil {
		r.scroll = container.NewVScroll(d.body)
		r.scroll.Direction = container.ScrollVerticalOnly
		inner = r.scroll
	}
	if inner == nil {
		rect := canvas.NewRectangle(color.Transparent)
		rect.SetMinSize(fyne.NewSize(0, 0))
		inner = rect
	}
	p := d.bodyPadding
	bodyWrap := container.New(newCyPaddedLayout(CyInsets{Top: p[0], Right: p[1], Bottom: p[2], Left: p[3]}), inner)
	r.body = bodyWrap
	r.footer = nil
	if d.footer != nil {
		r.footer = newCyDialogFooter(d.footer, d.footerAlign)
	}
	// 注意：仅当指针非 nil 时才赋值给接口字段，避免 typed-nil 接口导致布局访问空指针。
	var headerObj, footerObj fyne.CanvasObject
	children := make([]fyne.CanvasObject, 0, 3)
	if r.header != nil {
		headerObj = r.header
		children = append(children, r.header)
	}
	children = append(children, bodyWrap)
	if r.footer != nil {
		footerObj = r.footer
		children = append(children, r.footer)
	}
	// 主体自然最小高：BodyScroll=true 时 Scroll 自身 MinSize 不反映内容高度，
	// 这里直接取未包滚动的主体内容最小高 + 主体内边距，保证自然高度按内容计算。
	bodyMinH := float32(0)
	if d.body != nil {
		bodyMinH = d.body.MinSize().Height + p[0] + p[2]
	}
	r.frame = &cyDialogFrame{width: d.width, height: d.height, header: headerObj, footer: footerObj, bodyMinH: bodyMinH}
	root := container.New(r.frame, children...)
	if r.surface == nil {
		r.surface = newCyDialogSurface(root)
	} else {
		r.surface.SetContent(root)
	}
	r.objects = []fyne.CanvasObject{r.surface}
}

func (r *cyDialogRenderer) Layout(size fyne.Size) {
	if r.surface == nil {
		r.rebuild()
	}
	r.surface.Move(fyne.NewPos(0, 0))
	r.surface.Resize(size)
}

func (r *cyDialogRenderer) MinSize() fyne.Size {
	if r.surface == nil {
		r.rebuild()
	}
	return r.surface.MinSize()
}

func (r *cyDialogRenderer) Refresh() {
	r.rebuild()
	if s := r.dialog.Size(); s.Width > 0 || s.Height > 0 {
		r.Layout(s)
	}
	if r.surface != nil {
		r.surface.Refresh()
	}
}

func (r *cyDialogRenderer) Objects() []fyne.CanvasObject {
	if r.objects == nil {
		r.rebuild()
	}
	return r.objects
}

func (r *cyDialogRenderer) Destroy() {}

// closeButton 返回当前渲染中的关闭按钮（未绘制时为 nil），供同包测试与内部使用。
func (r *cyDialogRenderer) closeButton() *cyDialogCloseButton {
	if r.header == nil {
		return nil
	}
	return r.header.closeBtn
}

// ---------------- 三段布局 ----------------

// cyDialogFrame 实现头-体-脚三段布局：
// 头部置顶（固定高）→ 底部贴底（Footer!=nil 时固定高）→ 主体填满中间。
type cyDialogFrame struct {
	width    float32
	height   float32 // >0 固定高；0 为内容自适应
	bodyMinH float32 // >0 时主体自然最小高（用于滚动包络下的内容自然高度）
	header   fyne.CanvasObject
	footer   fyne.CanvasObject
}

var _ fyne.Layout = (*cyDialogFrame)(nil)

func (f *cyDialogFrame) headerHeight() float32 {
	if f.header == nil {
		return 0
	}
	return f.header.MinSize().Height
}

func (f *cyDialogFrame) footerHeight() float32 {
	if f.footer == nil {
		return 0
	}
	return f.footer.MinSize().Height
}

func (f *cyDialogFrame) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	y := float32(0)
	if f.header != nil {
		h := f.headerHeight()
		f.header.Move(fyne.NewPos(0, 0))
		f.header.Resize(fyne.NewSize(size.Width, h))
		y += h
	}
	bottom := size.Height
	if f.footer != nil {
		h := f.footerHeight()
		bottom -= h
		f.footer.Move(fyne.NewPos(0, bottom))
		f.footer.Resize(fyne.NewSize(size.Width, h))
	}
	bodyH := bottom - y
	if bodyH < 0 {
		bodyH = 0
	}
	for _, o := range objects {
		if o == nil || o == f.header || o == f.footer {
			continue
		}
		o.Move(fyne.NewPos(0, y))
		o.Resize(fyne.NewSize(size.Width, bodyH))
	}
}

func (f *cyDialogFrame) MinSize(objects []fyne.CanvasObject) fyne.Size {
	w := f.width
	if f.height > 0 {
		return fyne.NewSize(w, f.height)
	}
	h := f.headerHeight() + f.footerHeight()
	bodyH := float32(0)
	if f.bodyMinH > 0 {
		bodyH = f.bodyMinH
	}
	for _, o := range objects {
		if o == nil || o == f.header || o == f.footer {
			continue
		}
		if f.bodyMinH > 0 {
			break
		}
		bodyH += o.MinSize().Height
	}
	h += bodyH
	return fyne.NewSize(w, h)
}

// ---------------- 底板 cyDialogSurface ----------------

// cyDialogSurface 是 C31 圆角白底 + 1px 边框近似（圆角白底 + 最外层 1px 描边叠放），
// 实现 fyne.Tappable 空实现吞掉内容区空白点击，避免穿透到宿主遮罩。
type cyDialogSurface struct {
	widget.BaseWidget
	content fyne.CanvasObject
	rend    *cyDialogSurfaceRenderer
}

var _ fyne.Tappable = (*cyDialogSurface)(nil)

func newCyDialogSurface(content fyne.CanvasObject) *cyDialogSurface {
	s := &cyDialogSurface{content: content}
	s.ExtendBaseWidget(s)
	return s
}

// Tapped 空实现：吞掉弹窗内容区空白点击，不触发业务行为。
func (s *cyDialogSurface) Tapped(*fyne.PointEvent) {}

// SetContent 替换底板内容并刷新。
func (s *cyDialogSurface) SetContent(content fyne.CanvasObject) {
	s.content = content
	if s.rend != nil {
		s.rend.content = content
		s.rend.rebuild()
		// 外壳尺寸未变时 Widget.Resize 会早退，需主动把新内容布局到当前外壳尺寸。
		if sz := s.Size(); sz.Width > 0 || sz.Height > 0 {
			s.rend.Layout(sz)
		}
		s.Refresh()
	}
}

func (s *cyDialogSurface) CreateRenderer() fyne.WidgetRenderer {
	s.ExtendBaseWidget(s)
	r := &cyDialogSurfaceRenderer{surface: s}
	r.bg = canvas.NewRectangle(TokenColor(Surface))
	r.bg.CornerRadius = cyDialogRadius
	r.border = canvas.NewRectangle(color.Transparent)
	r.border.StrokeColor = TokenColor(Border)
	r.border.StrokeWidth = cyDialogBorderWidth
	r.border.CornerRadius = cyDialogRadius
	r.rebuild()
	s.rend = r
	r.Refresh()
	return r
}

type cyDialogSurfaceRenderer struct {
	surface *cyDialogSurface
	bg      *canvas.Rectangle
	border  *canvas.Rectangle
	content fyne.CanvasObject
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyDialogSurfaceRenderer)(nil)

func (r *cyDialogSurfaceRenderer) rebuild() {
	r.content = r.surface.content
	r.objects = []fyne.CanvasObject{r.bg, r.border}
	if r.content != nil {
		r.objects = append(r.objects, r.content)
	}
}

func (r *cyDialogSurfaceRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	r.border.Move(fyne.NewPos(0, 0))
	r.border.Resize(size)
	if r.content != nil {
		r.content.Move(fyne.NewPos(0, 0))
		r.content.Resize(size)
	}
}

func (r *cyDialogSurfaceRenderer) MinSize() fyne.Size {
	if r.content == nil {
		return fyne.NewSize(cyDialogMinWidth, 0)
	}
	return r.content.MinSize()
}

func (r *cyDialogSurfaceRenderer) Refresh() {
	r.bg.FillColor = TokenColor(Surface)
	r.bg.Refresh()
	r.border.StrokeColor = TokenColor(Border)
	r.border.Refresh()
	for _, o := range r.objects {
		if w, ok := o.(fyne.Widget); ok && w != r.surface {
			w.Refresh()
		}
	}
}

func (r *cyDialogSurfaceRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyDialogSurfaceRenderer) Destroy()                     {}

// ---------------- 头部 ----------------

type cyDialogHeader struct {
	widget.BaseWidget
	title, subtitle string
	gradient        bool
	closeBtn        *cyDialogCloseButton
	titleSize       float32
	titleH          float32
	subtitleH       float32
	textW           float32
	minSize         fyne.Size
	rend            *cyDialogHeaderRenderer
}

func newCyDialogHeader(title, subtitle string, gradient bool, showClose bool, onClose func()) *cyDialogHeader {
	h := &cyDialogHeader{
		title:     title,
		subtitle:  subtitle,
		gradient:  gradient,
		titleSize: cyDialogTitleSizeWide,
	}
	if cyIsCompact() {
		h.titleSize = cyDialogTitleSizeCompact
	}
	titleM := fyne.MeasureText(title, h.titleSize, fyne.TextStyle{Bold: true})
	h.titleH = titleM.Height
	h.textW = titleM.Width
	textH := titleM.Height
	if subtitle != "" {
		subM := fyne.MeasureText(subtitle, cyDialogSubtitleSize, fyne.TextStyle{})
		h.subtitleH = subM.Height
		textH += cyDialogTitleSubtitleGap + subM.Height
		if subM.Width > h.textW {
			h.textW = subM.Width
		}
	}
	contentH := textH
	minW := h.textW + 2*cyDialogHeaderPadH
	if showClose {
		h.closeBtn = newCyDialogCloseButton(onClose)
		if cyDialogCloseSize > contentH {
			contentH = cyDialogCloseSize
		}
		minW += cyDialogCloseSize + cyDialogHeaderCloseGap
	}
	h.minSize = fyne.NewSize(minW, contentH+2*cyDialogHeaderPadV)
	h.ExtendBaseWidget(h)
	return h
}

func (h *cyDialogHeader) CreateRenderer() fyne.WidgetRenderer {
	h.ExtendBaseWidget(h)
	r := &cyDialogHeaderRenderer{header: h}
	if h.gradient {
		r.bg = canvas.NewVerticalGradient(cyDialogGradientStart, cyDialogGradientEnd)
	} else {
		rect := canvas.NewRectangle(TokenColor(Surface))
		r.bg = rect
	}
	r.border = canvas.NewRectangle(TokenColor(Border))
	r.title = canvas.NewText(h.title, TokenColor(Text))
	r.title.TextSize = h.titleSize
	r.title.TextStyle = fyne.TextStyle{Bold: true}
	r.objects = []fyne.CanvasObject{r.bg, r.border, r.title}
	if h.subtitle != "" {
		r.subtitle = canvas.NewText(h.subtitle, TokenColor(Text3))
		r.subtitle.TextSize = cyDialogSubtitleSize
		r.objects = append(r.objects, r.subtitle)
	}
	if h.closeBtn != nil {
		r.objects = append(r.objects, h.closeBtn)
	}
	h.rend = r
	r.Refresh()
	return r
}

type cyDialogHeaderRenderer struct {
	header   *cyDialogHeader
	bg       fyne.CanvasObject
	border   *canvas.Rectangle
	title    *canvas.Text
	subtitle *canvas.Text
	objects  []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyDialogHeaderRenderer)(nil)

func (r *cyDialogHeaderRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	r.border.Move(fyne.NewPos(0, size.Height-cyDialogBorderWidth))
	r.border.Resize(fyne.NewSize(size.Width, cyDialogBorderWidth))
	r.title.Move(fyne.NewPos(cyDialogHeaderPadH, cyDialogHeaderPadV))
	if r.subtitle != nil {
		r.subtitle.Move(fyne.NewPos(cyDialogHeaderPadH, cyDialogHeaderPadV+r.header.titleH+cyDialogTitleSubtitleGap))
	}
	if r.header.closeBtn != nil {
		r.header.closeBtn.Move(fyne.NewPos(size.Width-cyDialogHeaderPadH-cyDialogCloseSize, cyDialogHeaderPadV))
		r.header.closeBtn.Resize(fyne.NewSize(cyDialogCloseSize, cyDialogCloseSize))
	}
}

func (r *cyDialogHeaderRenderer) MinSize() fyne.Size { return r.header.minSize }

func (r *cyDialogHeaderRenderer) Refresh() {
	r.title.Color = TokenColor(Text)
	r.title.Refresh()
	if r.subtitle != nil {
		r.subtitle.Color = TokenColor(Text3)
		r.subtitle.Refresh()
	}
	r.border.FillColor = TokenColor(Border)
	r.border.Refresh()
	if r.header.closeBtn != nil {
		r.header.closeBtn.Refresh()
	}
}

func (r *cyDialogHeaderRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyDialogHeaderRenderer) Destroy()                     {}

// cyDialogCloseButton 44×44 关闭按钮：surface2 底、1px border、圆角 9、X 图标 19 text2。
type cyDialogCloseButton struct {
	widget.BaseWidget
	onTap     func()
	a11yLabel string
	rend      *cyDialogCloseRenderer
}

var (
	_ fyne.Tappable   = (*cyDialogCloseButton)(nil)
	_ fyne.Accessible = (*cyDialogCloseButton)(nil)
)

func newCyDialogCloseButton(onTap func()) *cyDialogCloseButton {
	b := &cyDialogCloseButton{onTap: onTap, a11yLabel: cyTr("common.closeDialog")}
	b.ExtendBaseWidget(b)
	return b
}

func (b *cyDialogCloseButton) Tapped(*fyne.PointEvent) {
	if b.onTap != nil {
		b.onTap()
	}
}

// AccessibilityLabel 返回读屏标签（无可见文字的图标按钮必须提供）。
func (b *cyDialogCloseButton) AccessibilityLabel() string { return b.a11yLabel }

// AccessibilityRole 返回按钮语义角色。
func (b *cyDialogCloseButton) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleButton
}

func (b *cyDialogCloseButton) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	r := &cyDialogCloseRenderer{
		button: b,
		bg:     canvas.NewRectangle(TokenColor(Surface2)),
		icon:   NewCyIcon("x", cyDialogCloseIconSize, TokenColor(Text2)),
	}
	r.bg.StrokeColor = TokenColor(Border)
	r.bg.StrokeWidth = cyDialogBorderWidth
	r.bg.CornerRadius = cyDialogCloseRadius
	r.objects = []fyne.CanvasObject{r.bg, r.icon}
	b.rend = r
	r.Refresh()
	return r
}

type cyDialogCloseRenderer struct {
	button  *cyDialogCloseButton
	bg      *canvas.Rectangle
	icon    *CyIcon
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyDialogCloseRenderer)(nil)

func (r *cyDialogCloseRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	iconSize := cyDialogCloseIconSize
	r.icon.Resize(fyne.NewSize(iconSize, iconSize))
	r.icon.Move(fyne.NewPos((size.Width-iconSize)/2, (size.Height-iconSize)/2))
}

func (r *cyDialogCloseRenderer) MinSize() fyne.Size {
	return fyne.NewSize(cyDialogCloseSize, cyDialogCloseSize)
}

func (r *cyDialogCloseRenderer) Refresh() {
	r.bg.FillColor = TokenColor(Surface2)
	r.bg.StrokeColor = TokenColor(Border)
	r.bg.Refresh()
	r.icon.SetColor(TokenColor(Text2))
	r.icon.SetSize(cyDialogCloseIconSize)
	r.icon.Refresh()
}

func (r *cyDialogCloseRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyDialogCloseRenderer) Destroy()                     {}

// ---------------- 底部动作区 ----------------

type cyDialogFooter struct {
	widget.BaseWidget
	content  fyne.CanvasObject
	align    string
	contentH float32
	contentW float32
	minSize  fyne.Size
	rend     *cyDialogFooterRenderer
}

func newCyDialogFooter(content fyne.CanvasObject, align string) *cyDialogFooter {
	f := &cyDialogFooter{content: content, align: align}
	m := content.MinSize()
	f.contentW = m.Width
	f.contentH = m.Height
	if f.contentH < cyDialogFooterMinHeight {
		f.contentH = cyDialogFooterMinHeight
	}
	f.minSize = fyne.NewSize(f.contentW+2*cyDialogFooterPadH, f.contentH+2*cyDialogFooterPadV)
	f.ExtendBaseWidget(f)
	return f
}

func (f *cyDialogFooter) CreateRenderer() fyne.WidgetRenderer {
	f.ExtendBaseWidget(f)
	r := &cyDialogFooterRenderer{
		footer: f,
		bg:     canvas.NewRectangle(TokenColor(Surface2)),
		top:    canvas.NewRectangle(TokenColor(Surface2)),
		border: canvas.NewRectangle(TokenColor(Border)),
	}
	r.bg.CornerRadius = cyDialogRadius
	r.objects = []fyne.CanvasObject{r.bg, r.top, r.border, f.content}
	f.rend = r
	r.Refresh()
	return r
}

type cyDialogFooterRenderer struct {
	footer  *cyDialogFooter
	bg      *canvas.Rectangle
	top     *canvas.Rectangle
	border  *canvas.Rectangle
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyDialogFooterRenderer)(nil)

func (r *cyDialogFooterRenderer) Layout(size fyne.Size) {
	f := r.footer
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	r.top.Move(fyne.NewPos(0, 0))
	r.top.Resize(fyne.NewSize(size.Width, cyDialogRadius))
	r.border.Move(fyne.NewPos(0, 0))
	r.border.Resize(fyne.NewSize(size.Width, cyDialogBorderWidth))
	innerW := size.Width - 2*cyDialogFooterPadH
	if innerW < 0 {
		innerW = 0
	}
	cw := innerW
	if f.align != cyDialogFooterAlignBetween {
		if f.contentW < innerW {
			cw = f.contentW
		}
	}
	x := cyDialogFooterPadH
	if f.align != cyDialogFooterAlignBetween {
		x = size.Width - cyDialogFooterPadH - cw
	}
	if x < 0 {
		x = 0
	}
	f.content.Move(fyne.NewPos(x, cyDialogFooterPadV))
	f.content.Resize(fyne.NewSize(cw, f.contentH))
}

func (r *cyDialogFooterRenderer) MinSize() fyne.Size { return r.footer.minSize }

func (r *cyDialogFooterRenderer) Refresh() {
	r.bg.FillColor = TokenColor(Surface2)
	r.bg.Refresh()
	r.top.FillColor = TokenColor(Surface2)
	r.top.Refresh()
	r.border.FillColor = TokenColor(Border)
	r.border.Refresh()
	r.footer.content.Refresh()
}

func (r *cyDialogFooterRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyDialogFooterRenderer) Destroy()                     {}
