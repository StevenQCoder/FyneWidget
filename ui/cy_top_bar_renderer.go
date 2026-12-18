package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

type cyTopBarRenderer struct {
	bar      *CyTopBar
	lastSize fyne.Size

	// metaCollapsed 表示窄窗下元信息区因空间不足与状态胶囊重叠而整体折叠（隐藏 meta 与品牌副标题），
	// 对齐 DEMO ≤1500px 的 .kb-meta / .brand-sub 降级口径。每次 Layout 按当前宽度重算。
	metaCollapsed bool

	bg         *canvas.LinearGradient
	bottomLine *canvas.Rectangle

	logoSlot  *canvas.Rectangle
	logoObj   fyne.CanvasObject
	brandName *canvas.Text
	brandSub  *canvas.Text

	sourceDot   *canvas.Circle
	sourceText  *canvas.Text
	metaSep1    *canvas.Rectangle
	printerText *canvas.Text
	metaSep2    *canvas.Rectangle
	clockIcon   *CyIcon
	clockText   *canvas.Text

	ctrlFrame *canvas.Rectangle
	groupSeps [3]*canvas.Rectangle

	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyTopBarRenderer)(nil)

func (r *cyTopBarRenderer) rebuildObjects() {
	b := r.bar
	objs := make([]fyne.CanvasObject, 0, 25)
	objs = append(objs, r.bg, r.bottomLine, r.logoSlot)
	if r.logoObj != nil {
		objs = append(objs, r.logoObj)
	}
	objs = append(objs, r.brandName, r.brandSub)
	if b.pill != nil {
		objs = append(objs, b.pill)
	}
	objs = append(objs, r.sourceDot, r.sourceText, r.metaSep1, r.printerText, r.metaSep2, r.clockIcon, r.clockText)
	objs = append(objs, r.ctrlFrame)
	for _, btn := range b.buttons {
		if btn != nil {
			objs = append(objs, btn)
		}
	}
	for _, sep := range r.groupSeps {
		if sep != nil {
			objs = append(objs, sep)
		}
	}
	r.objects = objs
}

func (r *cyTopBarRenderer) applyStyle() {
	b := r.bar
	r.bg.StartColor = TokenColor(Bar2)
	r.bg.EndColor = TokenColor(Bar)
	r.bg.Angle = 180
	r.bottomLine.FillColor = TokenColor(BarLine)

	r.logoSlot.FillColor = TokenColor(Surface)
	r.logoSlot.CornerRadius = cyTopBarBrandLogoRadius

	r.brandName.Text = b.brandName
	r.brandName.Color = cyTopBarBrandNameColor
	r.brandName.TextSize = cyTopBarBrandNameSize
	r.brandName.TextStyle = fyne.TextStyle{Bold: true}
	r.brandSub.Text = b.brandSub
	r.brandSub.Color = cyTopBarBrandSubColor
	r.brandSub.TextSize = cyTopBarBrandSubSize

	r.sourceDot.FillColor = cyTopBarToneColor(b.sourceTone)
	r.sourceText.Text = b.sourceText
	r.sourceText.Color = TokenColor(BarText)
	r.sourceText.TextSize = cyTopBarMetaFont
	r.metaSep1.FillColor = TokenColor(BarLine)
	r.printerText.Text = b.printerText
	r.printerText.Color = TokenColor(BarText)
	r.printerText.TextSize = cyTopBarMetaFont
	r.metaSep2.FillColor = TokenColor(BarLine)
	r.clockIcon.SetColor(TokenColor(BarClock))
	r.clockIcon.SetSize(cyTopBarClockIconSize)
	r.clockText.Text = b.clockText
	r.clockText.Color = TokenColor(BarClock)
	r.clockText.TextSize = cyTopBarMetaFont
	r.clockText.TextStyle = fyne.TextStyle{Monospace: true}

	r.ctrlFrame.FillColor = cyTopBarCtrlBg
	r.ctrlFrame.StrokeColor = cyTopBarCtrlBorder
	r.ctrlFrame.StrokeWidth = 1
	r.ctrlFrame.CornerRadius = cyTopBarCtrlRadius
	for _, sep := range r.groupSeps {
		if sep != nil {
			sep.FillColor = TokenColor(BarLine)
		}
	}
	r.applyVisibility()
}

// metaVisible 表示元信息区当前是否应显示：仅当 ShowMeta 开启且未被窄窗折叠时。
func (r *cyTopBarRenderer) metaVisible() bool {
	return r.bar.showMeta && !r.metaCollapsed
}

func (r *cyTopBarRenderer) applyVisibility() {
	if r.metaVisible() {
		r.brandSub.Show()
		r.sourceDot.Show()
		r.sourceText.Show()
		r.metaSep1.Show()
		r.printerText.Show()
		r.metaSep2.Show()
		r.clockIcon.Show()
		r.clockText.Show()
	} else {
		r.brandSub.Hide()
		r.sourceDot.Hide()
		r.sourceText.Hide()
		r.metaSep1.Hide()
		r.printerText.Hide()
		r.metaSep2.Hide()
		r.clockIcon.Hide()
		r.clockText.Hide()
	}
}

func (r *cyTopBarRenderer) Refresh() {
	r.applyStyle()
	r.bg.Refresh()
	r.bottomLine.Refresh()
	r.logoSlot.Refresh()
	if r.logoObj != nil {
		r.logoObj.Refresh()
	}
	r.brandName.Refresh()
	r.brandSub.Refresh()
	r.sourceDot.Refresh()
	r.sourceText.Refresh()
	r.metaSep1.Refresh()
	r.printerText.Refresh()
	r.metaSep2.Refresh()
	r.clockIcon.Refresh()
	r.clockText.Refresh()
	r.ctrlFrame.Refresh()
	for _, sep := range r.groupSeps {
		if sep != nil {
			sep.Refresh()
		}
	}
	if r.bar.pill != nil {
		r.bar.pill.Refresh()
	}
	for _, btn := range r.bar.buttons {
		if btn != nil {
			btn.Refresh()
		}
	}
	if r.lastSize.Width > 0 || r.lastSize.Height > 0 {
		r.Layout(r.lastSize)
	}
}

func (r *cyTopBarRenderer) brandWidth() float32 {
	b := r.bar
	nameW := fyne.MeasureText(b.brandName, cyTopBarBrandNameSize, fyne.TextStyle{Bold: true}).Width
	textW := nameW
	if r.metaVisible() {
		subW := fyne.MeasureText(b.brandSub, cyTopBarBrandSubSize, fyne.TextStyle{}).Width
		if subW > textW {
			textW = subW
		}
	}
	return cyTopBarBrandLogoW + cyTopBarBrandGap + textW
}

func (r *cyTopBarRenderer) metaWidth() float32 {
	b := r.bar
	sw := fyne.MeasureText(b.sourceText, cyTopBarMetaFont, fyne.TextStyle{}).Width
	pw := fyne.MeasureText(b.printerText, cyTopBarMetaFont, fyne.TextStyle{}).Width
	cw := fyne.MeasureText(b.clockText, cyTopBarMetaFont, fyne.TextStyle{Monospace: true}).Width
	return cyTopBarMetaDotSize + cyTopBarMetaDotGap + sw +
		cyTopBarMetaGap + 1 + cyTopBarMetaGap + pw +
		cyTopBarMetaGap + 1 + cyTopBarMetaGap +
		cyTopBarClockIconSize + cyTopBarMetaClockGap + cw
}

func (r *cyTopBarRenderer) actionGap() float32 {
	if r.bar.compact() {
		return cyTopBarActionGapCompact
	}
	return cyTopBarActionGapWide
}

func (r *cyTopBarRenderer) actionsWidth() float32 {
	b := r.bar
	gap := r.actionGap()
	ctrl := b.buttonSize(cyTopBarIdxToggle) + 2*cyTopBarCtrlPad
	w := ctrl + cyTopBarCtrlExtraGap + gap
	w += 1 + gap
	w += b.buttonSize(cyTopBarIdxRefresh) + cyTopBarGroupGap + b.buttonSize(cyTopBarIdxTasks) + gap
	w += 1 + gap
	w += b.buttonSize(cyTopBarIdxDevice) + cyTopBarGroupGap + b.buttonSize(cyTopBarIdxLogs) + gap
	w += 1 + gap
	w += b.buttonSize(cyTopBarIdxSettings) + cyTopBarGroupGap + b.buttonSize(cyTopBarIdxHelp)
	return w
}

func (r *cyTopBarRenderer) MinSize() fyne.Size {
	b := r.bar
	brandW := r.brandWidth()
	pillW := float32(0)
	if b.pill != nil {
		pillW = b.pill.MinSize().Width
	}
	w := 2*cyTopBarPadX + brandW + cyTopBarGap + pillW + cyTopBarGap + cyTopBarSpacerMin + cyTopBarGap + r.actionsWidth()
	if b.showMeta {
		w += r.metaWidth() + cyTopBarGap
	}
	return fyne.NewSize(w, cyTopBarHeight)
}

func cyTopBarPlaceButton(btn *CyIconButton, x, y, size float32) {
	if btn == nil {
		return
	}
	btn.Move(fyne.NewPos(x, y))
	btn.Resize(fyne.NewSize(size, size))
}

func cyTopBarPlaceVerticalSep(sep *canvas.Rectangle, x, height float32) {
	if sep == nil {
		return
	}
	sep.Move(fyne.NewPos(x, (height-cyTopBarSepHeight)/2))
	sep.Resize(fyne.NewSize(1, cyTopBarSepHeight))
}

func (r *cyTopBarRenderer) Layout(size fyne.Size) {
	r.lastSize = size
	b := r.bar
	w := size.Width
	h := size.Height
	if w < 0 {
		w = 0
	}
	if h <= 0 {
		h = cyTopBarHeight
	}

	// 操作区右对齐几何（与 meta 无关），先算出供响应式折叠判断。
	gap := r.actionGap()
	actionsW := r.actionsWidth()
	actionsX := w - cyTopBarPadX - actionsW

	// 响应式：窄窗下元信息区右缘一旦越过状态胶囊右缘，就整体折叠（隐藏 meta 与品牌副标题），
	// 对齐 DEMO ≤1500px 的 .kb-meta / .brand-sub 降级口径，避免与胶囊重叠。
	r.metaCollapsed = false
	if b.showMeta {
		pillRight := cyTopBarPadX + r.brandWidth() + cyTopBarGap
		if b.pill != nil {
			pillRight += b.pill.MinSize().Width
		}
		metaLeft := actionsX - cyTopBarGap - r.metaWidth()
		r.metaCollapsed = metaLeft < pillRight+cyTopBarGap
	}
	r.applyVisibility()

	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(fyne.NewSize(w, h))
	r.bottomLine.Move(fyne.NewPos(0, h-1))
	r.bottomLine.Resize(fyne.NewSize(w, 1))

	// 品牌区：logo 120×42 白底圆角，右侧品牌名 16px 粗白 + 副标题 11px。
	logoX := cyTopBarPadX
	logoY := (h - cyTopBarBrandLogoH) / 2
	r.logoSlot.Move(fyne.NewPos(logoX, logoY))
	r.logoSlot.Resize(fyne.NewSize(cyTopBarBrandLogoW, cyTopBarBrandLogoH))
	if r.logoObj != nil {
		innerW := cyTopBarBrandLogoW - 2*cyTopBarBrandLogoPadH
		innerH := cyTopBarBrandLogoH - 2*cyTopBarBrandLogoPadV
		m := r.logoObj.MinSize()
		lw, lh := m.Width, m.Height
		if lw <= 0 || lh <= 0 {
			lw, lh = innerW, innerH
		}
		if lw > innerW {
			lw = innerW
		}
		if lh > innerH {
			lh = innerH
		}
		if lw < 0 {
			lw = 0
		}
		if lh < 0 {
			lh = 0
		}
		r.logoObj.Resize(fyne.NewSize(lw, lh))
		r.logoObj.Move(fyne.NewPos(logoX+(cyTopBarBrandLogoW-lw)/2, logoY+(cyTopBarBrandLogoH-lh)/2))
	}
	nameSize := fyne.MeasureText(b.brandName, cyTopBarBrandNameSize, fyne.TextStyle{Bold: true})
	subSize := fyne.MeasureText(b.brandSub, cyTopBarBrandSubSize, fyne.TextStyle{})
	textX := logoX + cyTopBarBrandLogoW + cyTopBarBrandGap
	blockH := nameSize.Height
	if r.metaVisible() {
		blockH += cyTopBarBrandTextGap + subSize.Height
	}
	textY := (h - blockH) / 2
	r.brandName.Move(fyne.NewPos(textX, textY))
	r.brandName.Resize(nameSize)
	r.brandSub.Move(fyne.NewPos(textX, textY+nameSize.Height+cyTopBarBrandTextGap))
	r.brandSub.Resize(subSize)
	brandW := r.brandWidth()

	// 状态胶囊：与品牌区间距 10px，固定内容宽，不可压缩。
	if b.pill != nil {
		pillSize := b.pill.MinSize()
		pillX := cyTopBarPadX + brandW + cyTopBarGap
		b.pill.Move(fyne.NewPos(pillX, (h-pillSize.Height)/2))
		b.pill.Resize(pillSize)
	}

	// 操作区：右对齐 + 四组布局。
	x := actionsX

	s0 := b.buttonSize(cyTopBarIdxToggle)
	frameW := s0 + 2*cyTopBarCtrlPad
	r.ctrlFrame.Move(fyne.NewPos(x, (h-frameW)/2))
	r.ctrlFrame.Resize(fyne.NewSize(frameW, frameW))
	cyTopBarPlaceButton(b.buttons[cyTopBarIdxToggle], x+cyTopBarCtrlPad, (h-s0)/2, s0)
	x += frameW + cyTopBarCtrlExtraGap + gap

	cyTopBarPlaceVerticalSep(r.groupSeps[0], x, h)
	x += 1 + gap
	x = cyTopBarPlaceActionGroup(b, []int{cyTopBarIdxRefresh, cyTopBarIdxTasks}, x, h)
	x += gap
	cyTopBarPlaceVerticalSep(r.groupSeps[1], x, h)
	x += 1 + gap
	x = cyTopBarPlaceActionGroup(b, []int{cyTopBarIdxDevice, cyTopBarIdxLogs}, x, h)
	x += gap
	cyTopBarPlaceVerticalSep(r.groupSeps[2], x, h)
	x += 1 + gap
	cyTopBarPlaceActionGroup(b, []int{cyTopBarIdxSettings, cyTopBarIdxHelp}, x, h)

	// 元信息区（仅 Wide 且未被窄窗折叠）：数据源状态点+文字、打印机与纸张、时钟。
	if r.metaVisible() {
		metaW := r.metaWidth()
		metaX := actionsX - cyTopBarGap - metaW
		mx := metaX
		r.sourceDot.Move(fyne.NewPos(mx, (h-cyTopBarMetaDotSize)/2))
		r.sourceDot.Resize(fyne.NewSize(cyTopBarMetaDotSize, cyTopBarMetaDotSize))
		mx += cyTopBarMetaDotSize + cyTopBarMetaDotGap
		sw := fyne.MeasureText(b.sourceText, cyTopBarMetaFont, fyne.TextStyle{})
		r.sourceText.Move(fyne.NewPos(mx, (h-sw.Height)/2))
		r.sourceText.Resize(sw)
		mx += sw.Width + cyTopBarMetaGap
		cyTopBarPlaceMetaSep(r.metaSep1, mx, h)
		mx += 1 + cyTopBarMetaGap
		pw := fyne.MeasureText(b.printerText, cyTopBarMetaFont, fyne.TextStyle{})
		r.printerText.Move(fyne.NewPos(mx, (h-pw.Height)/2))
		r.printerText.Resize(pw)
		mx += pw.Width + cyTopBarMetaGap
		cyTopBarPlaceMetaSep(r.metaSep2, mx, h)
		mx += 1 + cyTopBarMetaGap
		r.clockIcon.Resize(fyne.NewSize(cyTopBarClockIconSize, cyTopBarClockIconSize))
		r.clockIcon.Move(fyne.NewPos(mx, (h-cyTopBarClockIconSize)/2))
		mx += cyTopBarClockIconSize + cyTopBarMetaClockGap
		cw := fyne.MeasureText(b.clockText, cyTopBarMetaFont, fyne.TextStyle{Monospace: true})
		r.clockText.Move(fyne.NewPos(mx, (h-cw.Height)/2))
		r.clockText.Resize(cw)
	}
}

func cyTopBarPlaceMetaSep(sep *canvas.Rectangle, x, height float32) {
	if sep == nil {
		return
	}
	sep.Move(fyne.NewPos(x, (height-cyTopBarMetaSepHeight)/2))
	sep.Resize(fyne.NewSize(1, cyTopBarMetaSepHeight))
}

func cyTopBarPlaceActionGroup(b *CyTopBar, indices []int, x, h float32) float32 {
	for j, idx := range indices {
		s := b.buttonSize(idx)
		cyTopBarPlaceButton(b.buttons[idx], x, (h-s)/2, s)
		x += s
		if j < len(indices)-1 {
			x += cyTopBarGroupGap
		}
	}
	return x
}

func (r *cyTopBarRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *cyTopBarRenderer) Destroy() {}
