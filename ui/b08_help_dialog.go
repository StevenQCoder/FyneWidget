package ui

import (
	"fmt"
	"image/color"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// B08 HelpDialog 应用程序帮助弹层（规格 §6.8 O8 / 附录 A B08 / 确认结论 CONF-B08-01–04）。
//
// 以 C31 CyDialog 固定高变体承载：头部（标题 + 副标题 + 关闭 X）+ 主体左右两栏
// （左目录 8 项、右正文独立滚动）+ 底部分页器（上一页 ghost / 下一页 primary /
// 页码「第 N / M 页」/ 关闭 ghost）。组件不持有业务状态、不读写全局 store、
// 不发起 I/O；页码变化与关闭只通过构造回调向外抛出，不自行从宿主卸载。

const (
	cyB08LogPrefix = "[B08] "

	cyB08ExpectedPages = 8

	cyB08Width                 = float32(1120)
	cyB08HeightWide            = float32(760)
	cyB08HeightCompact         = float32(700)
	cyB08MaxHeightRatioWide    = float32(0.88)
	cyB08MaxHeightRatioCompact = float32(0.90)

	cyB08NavWidthWide     = float32(210)
	cyB08NavWidthCompact  = float32(190)
	cyB08NavItemHeight    = float32(42)
	cyB08NavItemRadius    = float32(8)
	cyB08NavItemInsetH    = float32(8)
	cyB08NavItemPadH      = float32(12)
	cyB08NavGap           = float32(8)
	cyB08NavPadVWide      = float32(10)
	cyB08NavPadVCompact   = float32(8)
	cyB08NavFontWide      = float32(13)
	cyB08NavFontCompact   = float32(12.5)
	cyB08DividerWidth     = float32(1)
	cyB08FooterGap        = float32(8)
	cyB08FooterPageGap    = float32(14)
	cyB08FooterPageFont   = float32(13)
	cyB08ButtonTouchSize  = "touch"
	cyB08DialogTitle      = "应用程序完整说明文档"
	cyB08SubtitlePrefix   = "创盈云枢 · 云印控制台"
	cyB08PrevText         = "上一页"
	cyB08NextText         = "下一页"
	cyB08CloseText        = "关闭"
	cyB08CloseA11yLabel   = "关闭文档"
	cyB08PrevA11yLabel    = "上一页"
	cyB08NextA11yLabel    = "下一页"
	cyB08EmptyPageListFmt = "第 %d / %d 页"
)

// HelpPage 是一个帮助页面（Key 为固定页标识，Title 为目录显示名，Content 为右正文）。
type HelpPage struct {
	Key     string
	Title   string
	Content fyne.CanvasObject
}

// B08HelpOptions 是 B08HelpDialog 的构造参数（与附录 A B08 冻结签名一致）。
// OnPageChange 可为 nil；Pages 少于 8 项时按实际项数渲染并记录调试日志。
type B08HelpOptions struct {
	Pages        []HelpPage
	Page         int
	OnPageChange func(page int)
	OnClose      func()
	Compact      bool
}

// B08HelpDialog 是应用程序完整说明文档弹层。
type B08HelpDialog struct {
	widget.BaseWidget

	pages        []HelpPage
	page         int
	compact      bool
	navWidth     float32
	onPageChange func(page int)
	onClose      func()

	body     *cyB08Body
	footer   *cyB08Footer
	dialog   *CyDialog
	navItems []*cyB08NavItem
	rend     *cyB08HelpRenderer
}

var _ fyne.Widget = (*B08HelpDialog)(nil)

// NewB08HelpDialog 构造应用程序完整说明文档弹层。
// Page 越界钳制到 [0, len(Pages)-1]；Pages 少于 8 项不 panic，按实际项数显示页码。
func NewB08HelpDialog(o B08HelpOptions) *B08HelpDialog {
	b := &B08HelpDialog{
		pages:        append([]HelpPage(nil), o.Pages...),
		compact:      o.Compact,
		onPageChange: o.OnPageChange,
		onClose:      o.OnClose,
	}
	b.navWidth = cyB08NavWidthWide
	if b.compact {
		b.navWidth = cyB08NavWidthCompact
	}
	b.page = cyB08ClampPage(o.Page, len(b.pages))

	if len(b.pages) == 0 {
		log.Printf("%sPages is empty; help body is empty and pager is disabled", cyB08LogPrefix)
	} else {
		if len(b.pages) != cyB08ExpectedPages {
			log.Printf("%sPages has %d items (expected %d); rendering actual count", cyB08LogPrefix, len(b.pages), cyB08ExpectedPages)
		}
		if o.Page != b.page {
			log.Printf("%sPage=%d out of range [0,%d], clamped to %d", cyB08LogPrefix, o.Page, len(b.pages)-1, b.page)
		}
	}

	b.body = newCyB08Body(b.navWidth, b.compact, b.pages, b.goTo)
	b.navItems = b.body.nav.items
	b.footer = newCyB08Footer(b.goPrev, b.goNext, b.handleClose)

	height := cyB08HeightWide
	ratio := cyB08MaxHeightRatioWide
	if b.compact {
		height = cyB08HeightCompact
		ratio = cyB08MaxHeightRatioCompact
	}
	b.dialog = NewCyDialog(CyDialogOptions{
		Title:          cyB08DialogTitle,
		Subtitle:       b.subtitle(),
		Width:          cyB08Width,
		Height:         height,
		MaxHeightRatio: ratio,
		HeaderGradient: true,
		ShowHeader:     true,
		ShowClose:      true,
		CloseEnabled:   true,
		MaskClosable:   true,
		Body:           b.body,
		BodyScroll:     false,
		BodyPadding:    [4]float32{},
		Footer:         b.footer,
		FooterAlign:    "between",
		OnClose:        b.handleClose,
	})
	b.ExtendBaseWidget(b)
	b.syncChrome()
	return b
}

// cyB08ClampPage 将 Page 钳制到 [0, total-1]；total<=0 时返回 0。
func cyB08ClampPage(page, total int) int {
	if total <= 0 {
		return 0
	}
	if page < 0 {
		return 0
	}
	if page >= total {
		return total - 1
	}
	return page
}

// cyB08PageTitle 返回目录显示名；Title 为空时回退 Key（不硬编码中文目录名）。
func cyB08PageTitle(p HelpPage) string {
	if p.Title != "" {
		return p.Title
	}
	return p.Key
}

// cyB08PageCountText 生成页码文案「第 N / M 页」（N 为 1 基序号）。
func cyB08PageCountText(page, total int) string {
	if total <= 0 {
		return fmt.Sprintf(cyB08EmptyPageListFmt, 0, 0)
	}
	return fmt.Sprintf(cyB08EmptyPageListFmt, page+1, total)
}

// subtitle 返回头部副标题「创盈云枢 · 云印控制台 · {当前页标题}」。
func (b *B08HelpDialog) subtitle() string {
	if len(b.pages) == 0 {
		return cyB08SubtitlePrefix
	}
	title := cyB08PageTitle(b.pages[b.page])
	if title == "" {
		return cyB08SubtitlePrefix
	}
	return cyB08SubtitlePrefix + " · " + title
}

// syncChrome 把当前 page 同步到目录高亮、右正文、页码、翻页按钮禁用态与头部副标题。
// 不触发 OnPageChange（仅交互导致页码变化时由 goTo 回调）。
func (b *B08HelpDialog) syncChrome() {
	var content fyne.CanvasObject
	if b.page >= 0 && b.page < len(b.pages) {
		p := b.pages[b.page]
		content = p.Content
		if content == nil {
			log.Printf("%sPages[%d] (%q) has nil Content; rendering empty body", cyB08LogPrefix, b.page, p.Key)
		}
	}
	if b.body != nil {
		for i, item := range b.body.nav.items {
			item.setActive(i == b.page)
		}
		b.body.setContent(content)
	}
	if b.footer != nil {
		b.footer.setPageText(cyB08PageCountText(b.page, len(b.pages)))
		hasPages := len(b.pages) > 0
		b.footer.prev.SetDisabled(!hasPages || b.page <= 0)
		b.footer.next.SetDisabled(!hasPages || b.page >= len(b.pages)-1)
	}
	if b.dialog != nil {
		b.dialog.SetSubtitle(b.subtitle())
	}
}

// goTo 切换当前页：更新状态与界面后回调 OnPageChange；越界或同页不动作。
func (b *B08HelpDialog) goTo(page int) {
	if page < 0 || page >= len(b.pages) || page == b.page {
		return
	}
	b.page = page
	b.syncChrome()
	if b.onPageChange != nil {
		b.onPageChange(page)
	}
}

func (b *B08HelpDialog) goPrev() {
	if b.page > 0 {
		b.goTo(b.page - 1)
	}
}

func (b *B08HelpDialog) goNext() {
	if b.page < len(b.pages)-1 {
		b.goTo(b.page + 1)
	}
}

// handleClose 转发关闭回调；不改变当前 page，不自行卸载宿主层。
func (b *B08HelpDialog) handleClose() {
	if b.onClose != nil {
		b.onClose()
	}
}

// CreateRenderer 创建 B08 渲染器：包装内部 C31 CyDialog 变体。
func (b *B08HelpDialog) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	r := &cyB08HelpRenderer{
		help:    b,
		dialog:  b.dialog,
		objects: []fyne.CanvasObject{b.dialog},
	}
	b.rend = r
	return r
}

// ---------------- B08 外层渲染器 ----------------

type cyB08HelpRenderer struct {
	help    *B08HelpDialog
	dialog  *CyDialog
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyB08HelpRenderer)(nil)

func (r *cyB08HelpRenderer) Layout(size fyne.Size) {
	if r.dialog == nil {
		return
	}
	want := r.dialog.MinSize()
	w, h := want.Width, want.Height
	if size.Width > 0 && size.Width < w {
		w = size.Width
	}
	if size.Height > 0 && size.Height < h {
		h = size.Height
	}
	x := (size.Width - w) / 2
	if x < 0 {
		x = 0
	}
	y := (size.Height - h) / 2
	if y < 0 {
		y = 0
	}
	r.dialog.Move(fyne.NewPos(x, y))
	r.dialog.Resize(fyne.NewSize(w, h))
}

func (r *cyB08HelpRenderer) MinSize() fyne.Size {
	if r.dialog == nil {
		return fyne.Size{}
	}
	return r.dialog.MinSize()
}

func (r *cyB08HelpRenderer) Refresh() {
	if r.help != nil {
		if r.help.body != nil {
			r.help.body.Refresh()
		}
		if r.help.footer != nil {
			r.help.footer.Refresh()
		}
	}
	if r.dialog != nil {
		r.dialog.Refresh()
	}
	if r.help != nil {
		if s := r.help.Size(); s.Width > 0 || s.Height > 0 {
			r.Layout(s)
		}
	}
}

func (r *cyB08HelpRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyB08HelpRenderer) Destroy()                     {}

// ---------------- 主体：左目录 + 右正文滚动 ----------------

type cyB08Body struct {
	widget.BaseWidget

	compact  bool
	navWidth float32
	nav      *cyB08Nav
	scroll   *container.Scroll
	holder   *fyne.Container
	content  fyne.CanvasObject
	rend     *cyB08BodyRenderer
}

func newCyB08Body(navWidth float32, compact bool, pages []HelpPage, onTap func(int)) *cyB08Body {
	b := &cyB08Body{compact: compact, navWidth: navWidth}
	b.nav = newCyB08Nav(navWidth, compact, pages, onTap)
	b.holder = container.NewStack()
	b.scroll = container.NewVScroll(b.holder)
	b.scroll.Direction = container.ScrollVerticalOnly
	b.ExtendBaseWidget(b)
	return b
}

// setContent 切换右正文为指定页的 Content（nil 渲染为空），并重置右栏滚动到顶部。
func (b *cyB08Body) setContent(content fyne.CanvasObject) {
	b.content = content
	if content == nil {
		b.holder.Objects = nil
	} else {
		b.holder.Objects = []fyne.CanvasObject{content}
	}
	b.holder.Refresh()
	b.scroll.Offset = fyne.NewPos(0, 0)
	b.scroll.Refresh()
}

func (b *cyB08Body) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	r := &cyB08BodyRenderer{body: b, objects: []fyne.CanvasObject{b.nav, b.scroll}}
	b.rend = r
	return r
}

type cyB08BodyRenderer struct {
	body    *cyB08Body
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyB08BodyRenderer)(nil)

func (r *cyB08BodyRenderer) Layout(size fyne.Size) {
	navW := r.body.navWidth
	if navW > size.Width {
		navW = size.Width
	}
	if navW < 0 {
		navW = 0
	}
	r.body.nav.Move(fyne.NewPos(0, 0))
	r.body.nav.Resize(fyne.NewSize(navW, size.Height))
	rightW := size.Width - navW
	if rightW < 0 {
		rightW = 0
	}
	r.body.scroll.Move(fyne.NewPos(navW, 0))
	r.body.scroll.Resize(fyne.NewSize(rightW, size.Height))
}

func (r *cyB08BodyRenderer) MinSize() fyne.Size {
	m := r.body.nav.MinSize()
	if r.body.content != nil {
		cm := r.body.content.MinSize()
		m.Width += cm.Width
		if cm.Height > m.Height {
			m.Height = cm.Height
		}
	}
	return m
}

func (r *cyB08BodyRenderer) Refresh() {
	r.body.nav.Refresh()
	r.body.scroll.Refresh()
	if s := r.body.Size(); s.Width > 0 || s.Height > 0 {
		r.Layout(s)
	}
}

func (r *cyB08BodyRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyB08BodyRenderer) Destroy()                     {}

// ---------------- 左目录 ----------------

type cyB08Nav struct {
	widget.BaseWidget

	width   float32
	compact bool
	padV    float32
	gap     float32
	items   []*cyB08NavItem
	rend    *cyB08NavRenderer
}

func newCyB08Nav(width float32, compact bool, pages []HelpPage, onTap func(int)) *cyB08Nav {
	n := &cyB08Nav{
		width:   width,
		compact: compact,
		padV:    cyB08NavPadVWide,
		gap:     cyB08NavGap,
	}
	font := cyB08NavFontWide
	if compact {
		n.padV = cyB08NavPadVCompact
		font = cyB08NavFontCompact
	}
	n.items = make([]*cyB08NavItem, 0, len(pages))
	for i, p := range pages {
		n.items = append(n.items, newCyB08NavItem(i, cyB08PageTitle(p), width, font, onTap))
	}
	n.ExtendBaseWidget(n)
	return n
}

func (n *cyB08Nav) minHeight() float32 {
	h := n.padV * 2
	if count := len(n.items); count > 0 {
		h += float32(count)*cyB08NavItemHeight + float32(count-1)*n.gap
	}
	return h
}

func (n *cyB08Nav) CreateRenderer() fyne.WidgetRenderer {
	n.ExtendBaseWidget(n)
	r := &cyB08NavRenderer{
		nav:     n,
		bg:      canvas.NewRectangle(TokenColor(Surface2)),
		divider: canvas.NewRectangle(TokenColor(Border)),
		objects: make([]fyne.CanvasObject, 0, len(n.items)+2),
	}
	r.objects = append(r.objects, r.bg, r.divider)
	for _, it := range n.items {
		r.objects = append(r.objects, it)
	}
	n.rend = r
	r.Refresh()
	return r
}

type cyB08NavRenderer struct {
	nav     *cyB08Nav
	bg      *canvas.Rectangle
	divider *canvas.Rectangle
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyB08NavRenderer)(nil)

func (r *cyB08NavRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	w := size.Width
	dw := cyB08DividerWidth
	if w < dw {
		dw = w
	}
	r.divider.Move(fyne.NewPos(w-dw, 0))
	r.divider.Resize(fyne.NewSize(dw, size.Height))
	y := r.nav.padV
	for i, it := range r.nav.items {
		it.Move(fyne.NewPos(0, y))
		it.Resize(fyne.NewSize(size.Width, cyB08NavItemHeight))
		y += cyB08NavItemHeight
		if i < len(r.nav.items)-1 {
			y += r.nav.gap
		}
	}
}

func (r *cyB08NavRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.nav.width, r.nav.minHeight())
}

func (r *cyB08NavRenderer) Refresh() {
	r.bg.FillColor = TokenColor(Surface2)
	r.bg.Refresh()
	r.divider.FillColor = TokenColor(Border)
	r.divider.Refresh()
	for _, it := range r.nav.items {
		it.Refresh()
	}
}

func (r *cyB08NavRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyB08NavRenderer) Destroy()                     {}

// cyB08NavItem 是目录行的整行可点热区（宽=目录列宽，高 42，属确认允许的触摸例外）。
type cyB08NavItem struct {
	widget.BaseWidget

	index  int
	title  string
	active bool
	width  float32
	font   float32
	onTap  func(int)
	rend   *cyB08NavItemRenderer
}

var (
	_ fyne.Tappable   = (*cyB08NavItem)(nil)
	_ fyne.Accessible = (*cyB08NavItem)(nil)
)

func newCyB08NavItem(index int, title string, width, font float32, onTap func(int)) *cyB08NavItem {
	it := &cyB08NavItem{
		index: index,
		title: title,
		width: width,
		font:  font,
		onTap: onTap,
	}
	it.ExtendBaseWidget(it)
	return it
}

// Tapped 点击目录项：转到对应页（同一页不触发回调）。
func (i *cyB08NavItem) Tapped(*fyne.PointEvent) {
	if i.onTap != nil {
		i.onTap(i.index)
	}
}

// AccessibilityLabel 返回目录显示名；当前项以「（当前页）」标出。
func (i *cyB08NavItem) AccessibilityLabel() string {
	if i.active {
		return i.title + "（当前页）"
	}
	return i.title
}

// AccessibilityRole 返回按钮语义角色。
func (i *cyB08NavItem) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleButton
}

func (i *cyB08NavItem) setActive(active bool) {
	if i.active == active {
		return
	}
	i.active = active
	i.Refresh()
}

func (i *cyB08NavItem) CreateRenderer() fyne.WidgetRenderer {
	i.ExtendBaseWidget(i)
	r := &cyB08NavItemRenderer{
		item:    i,
		bg:      canvas.NewRectangle(color.Transparent),
		label:   canvas.NewText(i.title, TokenColor(Text2)),
		objects: make([]fyne.CanvasObject, 0, 2),
	}
	r.bg.CornerRadius = cyB08NavItemRadius
	r.label.TextSize = i.font
	r.label.TextStyle = fyne.TextStyle{Bold: true}
	r.objects = []fyne.CanvasObject{r.bg, r.label}
	i.rend = r
	r.Refresh()
	return r
}

type cyB08NavItemRenderer struct {
	item    *cyB08NavItem
	bg      *canvas.Rectangle
	label   *canvas.Text
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyB08NavItemRenderer)(nil)

func (r *cyB08NavItemRenderer) Layout(size fyne.Size) {
	inset := cyB08NavItemInsetH
	w := size.Width - 2*inset
	if w < 0 {
		w = 0
	}
	r.bg.Move(fyne.NewPos(inset, 0))
	r.bg.Resize(fyne.NewSize(w, size.Height))
	m := fyne.MeasureText(r.item.title, r.item.font, fyne.TextStyle{Bold: true})
	x := inset + cyB08NavItemPadH
	r.label.Move(fyne.NewPos(x, (size.Height-m.Height)/2))
	r.label.Resize(fyne.NewSize(m.Width, m.Height))
}

func (r *cyB08NavItemRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.item.width, cyB08NavItemHeight)
}

func (r *cyB08NavItemRenderer) Refresh() {
	if r.item.active {
		r.bg.FillColor = TokenColor(PrimarySoft)
		r.label.Color = TokenColor(Primary)
	} else {
		r.bg.FillColor = color.Transparent
		r.label.Color = TokenColor(Text2)
	}
	r.bg.Refresh()
	r.label.Text = r.item.title
	r.label.TextSize = r.item.font
	r.label.TextStyle = fyne.TextStyle{Bold: true}
	r.label.Refresh()
}

func (r *cyB08NavItemRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyB08NavItemRenderer) Destroy()                     {}

// ---------------- 底部分页器 ----------------

type cyB08Footer struct {
	widget.BaseWidget

	prev  *CyButton
	next  *CyButton
	close *CyButton
	page  *canvas.Text
	rend  *cyB08FooterRenderer
}

func newCyB08Footer(onPrev, onNext, onClose func()) *cyB08Footer {
	f := &cyB08Footer{
		prev: NewCyButton(CyButtonOptions{
			Text: cyB08PrevText, Kind: "ghost", Size: cyB08ButtonTouchSize,
			A11yLabel: cyB08PrevA11yLabel, OnTapped: onPrev,
		}),
		next: NewCyButton(CyButtonOptions{
			Text: cyB08NextText, Kind: "primary", Size: cyB08ButtonTouchSize,
			A11yLabel: cyB08NextA11yLabel, OnTapped: onNext,
		}),
		close: NewCyButton(CyButtonOptions{
			Text: cyB08CloseText, Kind: "ghost", Size: cyB08ButtonTouchSize,
			A11yLabel: cyB08CloseA11yLabel, OnTapped: onClose,
		}),
	}
	page := canvas.NewText("", TokenColor(Text3))
	page.TextSize = cyB08FooterPageFont
	page.TextStyle = fyne.TextStyle{Monospace: true}
	f.page = page
	f.ExtendBaseWidget(f)
	return f
}

func (f *cyB08Footer) setPageText(text string) {
	if f.page.Text == text {
		return
	}
	f.page.Text = text
	f.page.Refresh()
	f.Refresh()
}

func (f *cyB08Footer) CreateRenderer() fyne.WidgetRenderer {
	f.ExtendBaseWidget(f)
	r := &cyB08FooterRenderer{
		footer:  f,
		objects: []fyne.CanvasObject{f.prev, f.next, f.page, f.close},
	}
	f.rend = r
	return r
}

type cyB08FooterRenderer struct {
	footer  *cyB08Footer
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyB08FooterRenderer)(nil)

func (r *cyB08FooterRenderer) Layout(size fyne.Size) {
	f := r.footer
	prevM := f.prev.MinSize()
	nextM := f.next.MinSize()
	closeM := f.close.MinSize()
	pageM := f.page.MinSize()
	centerY := func(h float32) float32 {
		y := (size.Height - h) / 2
		if y < 0 {
			y = 0
		}
		return y
	}
	x := float32(0)
	f.prev.Move(fyne.NewPos(x, centerY(prevM.Height)))
	f.prev.Resize(prevM)
	x += prevM.Width + cyB08FooterGap
	f.next.Move(fyne.NewPos(x, centerY(nextM.Height)))
	f.next.Resize(nextM)
	x += nextM.Width

	closeX := size.Width - closeM.Width
	if closeX < x {
		closeX = x
	}
	f.close.Move(fyne.NewPos(closeX, centerY(closeM.Height)))
	f.close.Resize(closeM)

	pageX := closeX - cyB08FooterPageGap - pageM.Width
	if pageX < x {
		pageX = x
	}
	f.page.Move(fyne.NewPos(pageX, centerY(pageM.Height)))
	f.page.Resize(pageM)
}

func (r *cyB08FooterRenderer) MinSize() fyne.Size {
	f := r.footer
	prevM := f.prev.MinSize()
	nextM := f.next.MinSize()
	closeM := f.close.MinSize()
	pageM := f.page.MinSize()
	w := prevM.Width + cyB08FooterGap + nextM.Width + pageM.Width + cyB08FooterPageGap + closeM.Width
	h := prevM.Height
	if nextM.Height > h {
		h = nextM.Height
	}
	if pageM.Height > h {
		h = pageM.Height
	}
	if closeM.Height > h {
		h = closeM.Height
	}
	return fyne.NewSize(w, h)
}

func (r *cyB08FooterRenderer) Refresh() {
	f := r.footer
	f.page.Color = TokenColor(Text3)
	f.page.TextSize = cyB08FooterPageFont
	f.page.TextStyle = fyne.TextStyle{Monospace: true}
	f.page.Refresh()
	f.prev.Refresh()
	f.next.Refresh()
	f.close.Refresh()
	if s := f.Size(); s.Width > 0 || s.Height > 0 {
		r.Layout(s)
	}
}

func (r *cyB08FooterRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cyB08FooterRenderer) Destroy()                     {}
