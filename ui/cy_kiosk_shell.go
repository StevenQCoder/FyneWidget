package ui

import (
	"image/color"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// C03 CyKioskShell 单屏外壳（规格书 §5 C03 / §6.9）。
const (
	cyKioskLogPrefix     = "[C03] "
	cyKioskTopBarHeight  = float32(76)
	cyKioskAlertPadV     = float32(8)
	cyKioskPadTopWide    = float32(12)
	cyKioskPadRightWide  = float32(14)
	cyKioskPadBottomWide = float32(14)
	cyKioskPadLeftWide   = float32(14)
)

// CyKioskShellOptions 是 C03 的构造参数（字段与规格 §5 参数表、附录 A 一致）。
type CyKioskShellOptions struct {
	TopBar       *CyTopBar         // C07（必需）
	AlertBar     fyne.CanvasObject // C15，可空
	AlertVisible bool              // 控制告警条占位（默认 false）
	Content      fyne.CanvasObject // B03|B04|B05|B06
	OverlayHost  *CyOverlayHost    // C30
	LoginLayer   fyne.CanvasObject // B01，可空
	ShowLogin    bool
	PageScroll   bool
	Padding      CyInsets // Wide 12/14/14/14；Compact 9/10/10/10（由调用方传入）
}

// CyKioskShell 是应用根容器：纵向排布顶栏（固定 76px）→ 告警条（按需占位）→
// 主内容区（剩余高度、内边距由 Padding 决定），同时在根 Stack 上承载 C30 叠层宿主
// 与可阻断下层输入的登录层。
type CyKioskShell struct {
	widget.BaseWidget

	topBar       *CyTopBar
	alertBar     fyne.CanvasObject
	alertVisible bool
	content      fyne.CanvasObject
	overlayHost  *CyOverlayHost
	loginLayer   fyne.CanvasObject
	showLogin    bool
	pageScroll   bool
	padding      CyInsets

	built        bool
	bg           *canvas.Rectangle
	root         *fyne.Container
	column       *fyne.Container
	topBarSlot   *fyne.Container
	alertRow     *fyne.Container
	alertHolder  *fyne.Container
	main         *fyne.Container
	scroll       *container.Scroll
	loginOverlay *fyne.Container
	loginBlocker *cyKioskTouchBlocker
}

// NewCyKioskShell 创建 C03 单屏外壳。
func NewCyKioskShell(o CyKioskShellOptions) *CyKioskShell {
	s := &CyKioskShell{
		topBar:       o.TopBar,
		alertBar:     o.AlertBar,
		alertVisible: o.AlertVisible,
		content:      o.Content,
		overlayHost:  o.OverlayHost,
		loginLayer:   o.LoginLayer,
		showLogin:    o.ShowLogin,
		pageScroll:   o.PageScroll,
		padding:      cyKioskNormalizePadding(o.Padding),
	}
	s.ExtendBaseWidget(s)
	s.build()
	return s
}

// cyKioskNormalizePadding 在 Padding 全零时回退 Wide 默认值，并把负值/NaN 钳制为 0。
func cyKioskNormalizePadding(p CyInsets) CyInsets {
	if p.Top == 0 && p.Right == 0 && p.Bottom == 0 && p.Left == 0 {
		return CyInsets{
			Top:    cyKioskPadTopWide,
			Right:  cyKioskPadRightWide,
			Bottom: cyKioskPadBottomWide,
			Left:   cyKioskPadLeftWide,
		}
	}
	clamped := false
	norm := func(v float32) float32 {
		if v < 0 || v != v {
			clamped = true
			return 0
		}
		return v
	}
	p.Top = norm(p.Top)
	p.Right = norm(p.Right)
	p.Bottom = norm(p.Bottom)
	p.Left = norm(p.Left)
	if clamped {
		log.Printf("%s negative or NaN padding clamped to 0: %+v", cyKioskLogPrefix, p)
	}
	return p
}

func (s *CyKioskShell) build() {
	if s.built {
		return
	}
	s.built = true
	pad := s.padding

	s.bg = canvas.NewRectangle(TokenColor(Bg))

	s.topBarSlot = container.NewStack()
	if s.topBar != nil {
		s.topBarSlot.Objects = []fyne.CanvasObject{s.topBar}
	}

	s.alertHolder = container.New(cyKioskAlertLayout{})
	s.alertRow = container.New(
		newCyPaddedLayout(CyInsets{Left: pad.Left, Right: pad.Right}),
		s.alertHolder,
	)

	s.main = container.New(newCyPaddedLayout(pad))

	s.column = container.New(cyKioskColumnLayout{}, s.topBarSlot, s.alertRow, s.main)

	if s.loginLayer != nil {
		s.loginBlocker = newCyKioskTouchBlocker()
		s.loginOverlay = container.NewStack(s.loginBlocker, s.loginLayer)
	}

	s.root = container.NewStack()

	s.syncAlert()
	s.syncMain()
	s.setRootObjects()
}

func (s *CyKioskShell) ensureBuilt() {
	if !s.built {
		s.build()
	}
}

// setRootObjects 按规格顺序装配根 Stack 图层：背景 → 顶栏/告警条/主区 → C30 叠层 → 登录层。
func (s *CyKioskShell) setRootObjects() {
	if s.root == nil {
		return
	}
	objs := make([]fyne.CanvasObject, 0, 4)
	if s.bg != nil {
		objs = append(objs, s.bg)
	}
	if s.column != nil {
		objs = append(objs, s.column)
	}
	if s.overlayHost != nil {
		objs = append(objs, s.overlayHost.viewObject())
	}
	if s.loginLayer != nil && s.loginOverlay != nil && s.showLogin {
		objs = append(objs, s.loginOverlay)
	}
	s.root.Objects = objs
}

func (s *CyKioskShell) syncAlert() {
	if s.alertHolder == nil {
		return
	}
	if s.alertBar != nil && s.alertVisible {
		s.alertHolder.Objects = []fyne.CanvasObject{s.alertBar}
	} else {
		s.alertHolder.Objects = nil
	}
	s.alertHolder.Refresh()
}

func (s *CyKioskShell) syncMain() {
	if s.main == nil {
		return
	}
	var objs []fyne.CanvasObject
	if s.pageScroll && s.content != nil {
		if s.scroll == nil {
			s.scroll = container.NewScroll(s.content)
		} else {
			s.scroll.Content = s.content
		}
		s.scroll.Direction = container.ScrollVerticalOnly
		objs = append(objs, s.scroll)
	} else if !s.pageScroll && s.content != nil {
		objs = append(objs, s.content)
	}
	s.main.Objects = objs
	if s.scroll != nil {
		s.scroll.Refresh()
	}
	s.main.Refresh()
}

func (s *CyKioskShell) refreshAll() {
	if s.root == nil {
		return
	}
	s.root.Refresh()
}

// CreateRenderer 实现 fyne.Widget。
func (s *CyKioskShell) CreateRenderer() fyne.WidgetRenderer {
	s.ExtendBaseWidget(s)
	s.ensureBuilt()
	return widget.NewSimpleRenderer(s.root)
}

// MinSize 返回顶栏（固定 76）+ 可见告警条 + Main（含 Padding）的最小尺寸；
// 不含隐藏的告警条与登录层。
func (s *CyKioskShell) MinSize() fyne.Size {
	s.ensureBuilt()
	pad := s.padding
	var min fyne.Size
	min.Height = cyKioskTopBarHeight
	if s.topBar != nil {
		tm := s.topBar.MinSize()
		if tm.Width > min.Width {
			min.Width = tm.Width
		}
	}
	if s.alertVisible && s.alertBar != nil {
		am := s.alertBar.MinSize()
		w := am.Width + pad.Left + pad.Right
		if w > min.Width {
			min.Width = w
		}
		h := am.Height + 2*cyKioskAlertPadV
		if h < 0 {
			h = 0
		}
		min.Height += h
	}
	var mainMin fyne.Size
	if s.content != nil {
		if s.pageScroll && s.scroll != nil {
			mainMin = s.scroll.MinSize()
		} else {
			mainMin = s.content.MinSize()
		}
	}
	mainW := mainMin.Width + pad.Left + pad.Right
	if mainW > min.Width {
		min.Width = mainW
	}
	mainH := mainMin.Height + pad.Top + pad.Bottom
	if mainH < 0 {
		mainH = 0
	}
	min.Height += mainH
	return min
}

// SetContent 替换当前功能页内容（同一时刻仅一个页面对象）。
func (s *CyKioskShell) SetContent(o fyne.CanvasObject) {
	s.ensureBuilt()
	if s.scroll != nil {
		s.scroll.Offset = fyne.NewPos(0, 0)
	}
	s.content = o
	s.syncMain()
	s.refreshAll()
}

// SetAlert 替换告警条对象（nil 表示空态，不占位）。
func (s *CyKioskShell) SetAlert(o fyne.CanvasObject) {
	s.ensureBuilt()
	s.alertBar = o
	s.syncAlert()
	s.refreshAll()
}

// SetAlertVisible 控制告警条是否参与布局；切换时 Main 高度重算。
func (s *CyKioskShell) SetAlertVisible(visible bool) {
	s.ensureBuilt()
	if s.alertVisible == visible {
		return
	}
	s.alertVisible = visible
	s.syncAlert()
	s.refreshAll()
}

// SetPageScroll 切换主区整页垂直滚动；切换时替换 Main 内容且不重建外壳。
func (s *CyKioskShell) SetPageScroll(b bool) {
	s.ensureBuilt()
	if s.pageScroll == b {
		return
	}
	s.pageScroll = b
	if b && s.scroll != nil {
		s.scroll.Offset = fyne.NewPos(0, 0)
	}
	s.syncMain()
	s.refreshAll()
}

// SetShowLogin 控制登录层显隐；显示时登录层置于最上层并阻断下方输入。
func (s *CyKioskShell) SetShowLogin(b bool) {
	s.ensureBuilt()
	if s.showLogin == b {
		return
	}
	s.showLogin = b
	s.setRootObjects()
	s.refreshAll()
}

// Overlay 返回构造时注入的 C30 叠层宿主指针（可能为 nil）。
func (s *CyKioskShell) Overlay() *CyOverlayHost {
	return s.overlayHost
}

// cyKioskColumnLayout 纵向排布顶栏（固定 76）、告警行（按内容最小高，隐藏为 0）、
// Main（占满剩余高度）。
type cyKioskColumnLayout struct{}

func (cyKioskColumnLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	width := size.Width
	if width < 0 {
		width = 0
	}
	height := size.Height
	if height < 0 {
		height = 0
	}
	y := float32(0)
	if len(objects) > 0 && objects[0] != nil {
		topH := cyKioskTopBarHeight
		if topH > height {
			topH = height
		}
		objects[0].Move(fyne.NewPos(0, 0))
		objects[0].Resize(fyne.NewSize(width, topH))
		y += topH
	}
	if len(objects) > 1 && objects[1] != nil {
		ah := objects[1].MinSize().Height
		if ah < 0 {
			ah = 0
		}
		remaining := height - y
		if remaining < 0 {
			remaining = 0
		}
		if ah > remaining {
			ah = remaining
		}
		objects[1].Move(fyne.NewPos(0, y))
		objects[1].Resize(fyne.NewSize(width, ah))
		y += ah
	}
	if len(objects) > 2 && objects[2] != nil {
		mh := height - y
		if mh < 0 {
			mh = 0
		}
		objects[2].Move(fyne.NewPos(0, y))
		objects[2].Resize(fyne.NewSize(width, mh))
	}
}

func (cyKioskColumnLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var min fyne.Size
	for i, o := range objects {
		if o == nil {
			continue
		}
		m := o.MinSize()
		if m.Width > min.Width {
			min.Width = m.Width
		}
		if i == 0 {
			min.Height += cyKioskTopBarHeight
		} else {
			min.Height += m.Height
		}
	}
	return min
}

// cyKioskAlertLayout 在告警位内施加 8px 上下内边距；无内容时最小尺寸为 0。
type cyKioskAlertLayout struct{}

func (cyKioskAlertLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	h := size.Height - 2*cyKioskAlertPadV
	if h < 0 {
		h = 0
	}
	w := size.Width
	if w < 0 {
		w = 0
	}
	for _, o := range objects {
		if o == nil {
			continue
		}
		o.Move(fyne.NewPos(0, cyKioskAlertPadV))
		o.Resize(fyne.NewSize(w, h))
	}
}

func (cyKioskAlertLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var min fyne.Size
	count := 0
	for _, o := range objects {
		if o == nil {
			continue
		}
		count++
		m := o.MinSize()
		if m.Width > min.Width {
			min.Width = m.Width
		}
		if m.Height > min.Height {
			min.Height = m.Height
		}
		if min.Width < 0 {
			min.Width = 0
		}
		if min.Height < 0 {
			min.Height = 0
		}
	}
	if count == 0 {
		return fyne.Size{}
	}
	min.Height += 2 * cyKioskAlertPadV
	return min
}

// cyKioskTouchBlocker 是登录层底部全屏触摸拦截层：自身不产生视觉，
// 只吞掉未命中 LoginLayer 可交互控件的点击，防止事件穿透到下层。
type cyKioskTouchBlocker struct {
	widget.BaseWidget
}

func newCyKioskTouchBlocker() *cyKioskTouchBlocker {
	b := &cyKioskTouchBlocker{}
	b.ExtendBaseWidget(b)
	return b
}

func (b *cyKioskTouchBlocker) Tapped(*fyne.PointEvent) {}

func (b *cyKioskTouchBlocker) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	rect := canvas.NewRectangle(color.Transparent)
	return widget.NewSimpleRenderer(rect)
}
