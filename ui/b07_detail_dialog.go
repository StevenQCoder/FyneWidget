package ui

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// B07 DetailDialog 单条数据详情弹层（规格 §6.8 O7 / 附录 A B07）。
//
// 以 C31 CyDialog 变体承载：宽 900、最大高比例 0.9、主体滚动、头部关闭 X 可用。
// 标题为空时按 Src 三选一取默认标题；本组件不查询数据、不执行业务动作、不卸载自身。

const (
	b07DetailLogPrefix = "[B07] "

	b07SrcShipments = "shipments"
	b07SrcQueue     = "queue"
	b07SrcHistory   = "history"
	b07DefaultSrc   = b07SrcShipments

	b07DetailWidth          = float32(900)
	b07DetailMaxHeightRatio = float32(0.9)
	b07DetailMaxWidthRatio  = float32(0.94)

	b07DetailTitleQueue     = "打印任务 · 完整详细信息"
	b07DetailTitleHistory   = "已完成 / 已拦截 · 完整详细信息"
	b07DetailTitleShipments = "已接收发货任务 · 完整详细信息"

	b07DetailActionPriority = "设为优先"
	b07DetailActionBlock    = "拦截该任务"
	b07DetailActionReprint  = "重新打印"
	b07DetailActionClose    = "关闭"
)

// B07DetailOptions 是 B07DetailDialog 的构造参数（规格附录 A B07 / 开发文档 §4）。
type B07DetailOptions struct {
	Src      string // "shipments" | "queue" | "history"；空或未知回退 "shipments"
	Title    string // 空则按 Src 取默认标题
	Subtitle string
	Body     fyne.CanvasObject // 4 分区内容（由控制器用 C12 + C16 装配）
	Footer   fyne.CanvasObject // 动作组 +「关闭」ghost（由控制器按来源装配）
	OnClose  func()
}

// B07DetailDialog 是 O7 单条数据完整详情弹层。
type B07DetailDialog struct {
	widget.BaseWidget

	src    string
	dialog *CyDialog
	rend   *b07DetailRenderer
}

// NewB07DetailDialog 构造详情弹层并映射内部 C31 参数。
// 未知 Src 回退 "shipments" 并记调试日志；Footer 按钮组合与 Src 不符时仅记录调试日志，不修改按钮。
func NewB07DetailDialog(o B07DetailOptions) *B07DetailDialog {
	src := b07NormalizeSrc(o.Src)
	title := o.Title
	if title == "" {
		title = b07DefaultTitle(src)
	}
	if o.Footer != nil {
		b07ValidateFooter(src, o.Footer)
	}
	d := &B07DetailDialog{
		src: src,
		dialog: NewCyDialog(CyDialogOptions{
			Title:          title,
			Subtitle:       o.Subtitle,
			Width:          b07DetailWidth,
			Height:         0,
			MaxHeightRatio: b07DetailMaxHeightRatio,
			HeaderGradient: true,
			ShowHeader:     true,
			ShowClose:      true,
			CloseEnabled:   true,
			MaskClosable:   true,
			Body:           o.Body,
			BodyScroll:     true,
			BodyPadding:    [4]float32{0, 0, 0, 0},
			Footer:         o.Footer,
			FooterAlign:    "end",
			OnClose:        o.OnClose,
		}),
	}
	d.ExtendBaseWidget(d)
	return d
}

func b07NormalizeSrc(src string) string {
	switch src {
	case "", b07SrcShipments:
		return b07SrcShipments
	case b07SrcQueue, b07SrcHistory:
		return src
	default:
		log.Printf("%sunknown Src %q, fallback to %q", b07DetailLogPrefix, src, b07DefaultSrc)
		return b07DefaultSrc
	}
}

func b07DefaultTitle(src string) string {
	switch src {
	case b07SrcQueue:
		return b07DetailTitleQueue
	case b07SrcHistory:
		return b07DetailTitleHistory
	default:
		return b07DetailTitleShipments
	}
}

// CreateRenderer 创建渲染器：仅承载内部 C31 对话框。
func (d *B07DetailDialog) CreateRenderer() fyne.WidgetRenderer {
	d.ExtendBaseWidget(d)
	r := &b07DetailRenderer{view: d, dialog: d.dialog}
	if d.dialog != nil {
		r.objects = []fyne.CanvasObject{d.dialog}
	}
	d.rend = r
	return r
}

type b07DetailRenderer struct {
	view    *B07DetailDialog
	dialog  *CyDialog
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*b07DetailRenderer)(nil)

// Layout 将内部 C31 对话框居中铺放，并按 MaxHeightRatio / 94% 屏宽钳制尺寸。
func (r *b07DetailRenderer) Layout(size fyne.Size) {
	if r.dialog == nil {
		return
	}
	w, h := size.Width, size.Height
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	if dw := r.dialog.width; dw > 0 && w > dw {
		w = dw
	}
	if screen, ok := b07ScreenSize(r.view); ok {
		w, h = b07ClampToScreen(r.dialog, screen, w, h)
	} else if screen, ok := b07InferScreenSize(r.view, size); ok {
		// 无画布信息时（如未挂载窗口的宿主测试），由宿主居中位置反推屏幕尺寸。
		w, h = b07ClampToScreen(r.dialog, screen, w, h)
	}
	x := (size.Width - w) / 2
	y := (size.Height - h) / 2
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	r.dialog.Move(fyne.NewPos(x, y))
	r.dialog.Resize(fyne.NewSize(w, h))
}

// b07InferScreenSize 在无可用画布时，从宿主居中定位反推屏幕尺寸：
// 宿主将内容居中放置时 pos = (screen - size)/2，故 screen = 2*pos + size。
func b07InferScreenSize(view *B07DetailDialog, size fyne.Size) (fyne.Size, bool) {
	if view == nil || size.Width <= 0 || size.Height <= 0 {
		return fyne.Size{}, false
	}
	pos := view.Position()
	if pos.X <= 0 && pos.Y <= 0 {
		return fyne.Size{}, false
	}
	w := size.Width
	if pos.X > 0 {
		w = 2*pos.X + size.Width
	}
	h := size.Height
	if pos.Y > 0 {
		h = 2*pos.Y + size.Height
	}
	if w <= 0 || h <= 0 {
		return fyne.Size{}, false
	}
	return fyne.NewSize(w, h), true
}

// MinSize 返回内部 C31 自然最小尺寸，并在挂载到画布时按屏高/屏宽上限钳制，
// 使宿主分配的高度不超过 0.9×屏高、宽度不超过 94% 屏宽（C31 的 MaxHeightRatio 字段自身不参与布局）。
func (r *b07DetailRenderer) MinSize() fyne.Size {
	if r.dialog == nil {
		return fyne.Size{}
	}
	m := r.dialog.MinSize()
	w, h := b07ClampDetailSize(r.view, r.dialog, m.Width, m.Height)
	return fyne.NewSize(w, h)
}

func (r *b07DetailRenderer) Refresh() {
	if r.dialog != nil {
		r.dialog.Refresh()
	}
}

func (r *b07DetailRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *b07DetailRenderer) Destroy() {}

// b07ClampDetailSize 按当前画布尺寸钳制弹层宽高：宽 ≤ 94% 屏宽、高 ≤ MaxHeightRatio×屏高。
// 未挂载到画布（或无可用屏尺寸）时原样返回。
func b07ClampDetailSize(o fyne.CanvasObject, dlg *CyDialog, w, h float32) (float32, float32) {
	if dlg == nil {
		return w, h
	}
	screen, ok := b07ScreenSize(o)
	if !ok {
		return w, h
	}
	return b07ClampToScreen(dlg, screen, w, h)
}

func b07ClampToScreen(dlg *CyDialog, screen fyne.Size, w, h float32) (float32, float32) {
	if dlg == nil {
		return w, h
	}
	if maxW := screen.Width * b07DetailMaxWidthRatio; maxW > 0 && w > maxW {
		w = maxW
	}
	if dlg.maxHeightRatio > 0 {
		if maxH := screen.Height * dlg.maxHeightRatio; maxH > 0 && h > maxH {
			h = maxH
		}
	}
	return w, h
}

// b07ScreenSize 返回承载对象的画布尺寸；无窗口/未挂内容时返回 false，避免测试驱动无窗口时访问越界。
func b07ScreenSize(o fyne.CanvasObject) (fyne.Size, bool) {
	app := fyne.CurrentApp()
	if app == nil {
		return fyne.Size{}, false
	}
	drv := app.Driver()
	if drv == nil {
		return fyne.Size{}, false
	}
	if len(drv.AllWindows()) == 0 {
		return fyne.Size{}, false
	}
	c := drv.CanvasForObject(o)
	if c == nil || c.Content() == nil {
		return fyne.Size{}, false
	}
	sz := c.Size()
	if sz.Width <= 0 || sz.Height <= 0 {
		return fyne.Size{}, false
	}
	return sz, true
}

// b07FooterButtons 递归收集 Footer 中的 C19 按钮（用于调试期动作组合校验，不修改任何按钮）。
func b07FooterButtons(o fyne.CanvasObject) []*CyButton {
	var out []*CyButton
	var walk func(fyne.CanvasObject)
	walk = func(obj fyne.CanvasObject) {
		if obj == nil {
			return
		}
		switch v := obj.(type) {
		case *CyButton:
			out = append(out, v)
		case *fyne.Container:
			for _, child := range v.Objects {
				walk(child)
			}
		}
	}
	walk(o)
	return out
}

func b07ExpectedFooterActions(src string) map[string]string {
	expected := map[string]string{b07DetailActionClose: "ghost"}
	switch src {
	case b07SrcQueue:
		expected[b07DetailActionPriority] = "top"
		expected[b07DetailActionBlock] = "block"
	case b07SrcHistory:
		expected[b07DetailActionReprint] = "reprint"
	}
	return expected
}

// b07ValidateFooter 校验 Footer 动作组合是否符合来源（调试期断言：仅记录 [B07] 日志，不改按钮）。
func b07ValidateFooter(src string, footer fyne.CanvasObject) {
	buttons := b07FooterButtons(footer)
	if len(buttons) == 0 {
		return
	}
	expected := b07ExpectedFooterActions(src)
	seen := make(map[string]bool, len(buttons))
	for _, b := range buttons {
		if b == nil {
			continue
		}
		name := b.text
		seen[name] = true
		wantKind, ok := expected[name]
		if !ok {
			log.Printf("%sFooter button %q is unexpected for Src=%q", b07DetailLogPrefix, name, src)
			continue
		}
		if b.kind != wantKind {
			log.Printf("%sFooter button %q Kind=%q, want %q for Src=%q", b07DetailLogPrefix, name, b.kind, wantKind, src)
		}
	}
	for name := range expected {
		if !seen[name] {
			log.Printf("%sFooter for Src=%q missing button %q", b07DetailLogPrefix, src, name)
		}
	}
}
