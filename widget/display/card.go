package display

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Card 是带标题、副标题与可选右上角操作区的圆角卡片容器。
//
// 相较 Fyne 内置的 widget.Card，Card 提供：
//   - 右上角操作区（例如“更多”按钮或状态标签）
//   - 标题/副标题自动换行与统一内边距
//   - 可动态更新标题、副标题、内容与操作区
type Card struct {
	widget.BaseWidget

	title    string
	subtitle string
	content  fyne.CanvasObject
	action   fyne.CanvasObject
}

// NewCard 创建卡片。title、subtitle 可为空；content 为卡片主体，也可为 nil。
func NewCard(title, subtitle string, content fyne.CanvasObject) *Card {
	return NewCardWithAction(title, subtitle, content, nil)
}

// NewCardWithAction 创建带右上角操作区的卡片；action 可为 nil。
func NewCardWithAction(title, subtitle string, content, action fyne.CanvasObject) *Card {
	c := &Card{
		title:    title,
		subtitle: subtitle,
		content:  content,
		action:   action,
	}
	c.ExtendBaseWidget(c)
	return c
}

// SetTitle 更新卡片标题。
func (c *Card) SetTitle(title string) {
	c.title = title
	c.Refresh()
}

// SetSubtitle 更新卡片副标题。
func (c *Card) SetSubtitle(subtitle string) {
	c.subtitle = subtitle
	c.Refresh()
}

// SetContent 更新卡片主体内容。
func (c *Card) SetContent(content fyne.CanvasObject) {
	c.content = content
	c.Refresh()
}

// SetAction 更新卡片右上角操作区；传入 nil 表示移除。
func (c *Card) SetAction(action fyne.CanvasObject) {
	c.action = action
	c.Refresh()
}

// CreateRenderer 创建卡片渲染器。
func (c *Card) CreateRenderer() fyne.WidgetRenderer {
	r := &cardRenderer{
		card: c,
		bg:   canvas.NewRectangle(color.Transparent),
	}
	r.root = container.NewStack(r.bg)
	r.Refresh()
	return r
}

type cardRenderer struct {
	card *Card
	bg   *canvas.Rectangle
	root *fyne.Container
}

// Refresh 同步主题令牌并根据当前字段重建内部布局树。
func (r *cardRenderer) Refresh() {
	r.bg.FillColor = fynetheme.Color(fynetheme.ColorNameInputBackground)
	r.bg.StrokeColor = fynetheme.Color(fynetheme.ColorNameSeparator)
	r.bg.StrokeWidth = fynetheme.Size(fynetheme.SizeNameInputBorder)
	r.bg.CornerRadius = fynetheme.Size(fynetheme.SizeNameCardRadius)

	header := r.buildHeader()
	bodyItems := make([]fyne.CanvasObject, 0, 2)
	if header != nil {
		bodyItems = append(bodyItems, header)
	}
	if r.card.content != nil {
		bodyItems = append(bodyItems, r.card.content)
	}

	var body fyne.CanvasObject
	if len(bodyItems) == 0 {
		body = layout.NewSpacer()
	} else {
		body = container.NewVBox(bodyItems...)
	}

	r.root.Objects = []fyne.CanvasObject{r.bg, container.NewPadded(body)}
	r.root.Refresh()
}

func (r *cardRenderer) buildHeader() fyne.CanvasObject {
	titles := make([]fyne.CanvasObject, 0, 2)
	if r.card.title != "" {
		title := widget.NewLabelWithStyle(r.card.title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
		title.Wrapping = fyne.TextWrapWord
		titles = append(titles, title)
	}
	if r.card.subtitle != "" {
		subtitle := widget.NewLabel(r.card.subtitle)
		subtitle.SizeName = fynetheme.SizeNameCaptionText
		subtitle.Importance = widget.LowImportance
		subtitle.Wrapping = fyne.TextWrapWord
		titles = append(titles, subtitle)
	}

	if len(titles) == 0 {
		if r.card.action == nil {
			return nil
		}
		return container.NewHBox(layout.NewSpacer(), r.card.action)
	}

	center := container.NewVBox(titles...)
	if r.card.action == nil {
		return center
	}
	return container.NewBorder(nil, nil, nil, r.card.action, center)
}

func (r *cardRenderer) Layout(size fyne.Size) {
	r.root.Resize(size)
}

func (r *cardRenderer) MinSize() fyne.Size {
	return r.root.MinSize()
}

func (r *cardRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.root}
}

func (r *cardRenderer) Destroy() {}
