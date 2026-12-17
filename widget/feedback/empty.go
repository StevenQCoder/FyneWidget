package feedback

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const emptyStateIconSize float32 = 48

// EmptyState 是空状态占位组件，通常用于列表无数据、搜索无结果或功能尚未配置时。
type EmptyState struct {
	widget.BaseWidget

	icon        fyne.Resource
	title       string
	description string
	actionText  string
	onAction    func()
}

// NewEmptyState 创建空状态组件。icon 可为 nil；title 与 description 可为空。
func NewEmptyState(icon fyne.Resource, title, description string) *EmptyState {
	e := &EmptyState{
		icon:        icon,
		title:       title,
		description: description,
	}
	e.ExtendBaseWidget(e)
	return e
}

// SetIcon 更新顶部图标资源；传入 nil 表示不显示图标。
func (e *EmptyState) SetIcon(icon fyne.Resource) {
	e.icon = icon
	e.Refresh()
}

// SetTitle 更新标题。
func (e *EmptyState) SetTitle(title string) {
	e.title = title
	e.Refresh()
}

// SetDescription 更新描述文字。
func (e *EmptyState) SetDescription(description string) {
	e.description = description
	e.Refresh()
}

// SetAction 设置底部操作按钮。text 为空或 onAction 为 nil 时不显示按钮。
func (e *EmptyState) SetAction(text string, onAction func()) {
	e.actionText = text
	e.onAction = onAction
	e.Refresh()
}

// CreateRenderer 创建空状态渲染器。
func (e *EmptyState) CreateRenderer() fyne.WidgetRenderer {
	r := &emptyStateRenderer{
		state: e,
		root:  container.NewCenter(),
	}
	r.Refresh()
	return r
}

type emptyStateRenderer struct {
	state *EmptyState
	root  *fyne.Container
}

func (r *emptyStateRenderer) Refresh() {
	e := r.state
	parts := make([]fyne.CanvasObject, 0, 4)

	if e.icon != nil {
		img := canvas.NewImageFromResource(e.icon)
		img.FillMode = canvas.ImageFillContain
		img.SetMinSize(fyne.NewSquareSize(emptyStateIconSize))
		parts = append(parts, container.NewCenter(img))
	}

	if e.title != "" {
		title := widget.NewLabelWithStyle(e.title, fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
		title.SizeName = fynetheme.SizeNameSubHeadingText
		title.Wrapping = fyne.TextWrapWord
		parts = append(parts, title)
	}

	if e.description != "" {
		description := widget.NewLabel(e.description)
		description.Alignment = fyne.TextAlignCenter
		description.Wrapping = fyne.TextWrapWord
		description.Importance = widget.LowImportance
		parts = append(parts, description)
	}

	if e.actionText != "" && e.onAction != nil {
		action := widget.NewButton(e.actionText, e.onAction)
		action.Importance = widget.HighImportance
		parts = append(parts, container.NewCenter(action))
	}

	var body fyne.CanvasObject
	if len(parts) == 0 {
		body = layout.NewSpacer()
	} else {
		body = container.NewVBox(parts...)
	}

	pad := fynetheme.Size(fynetheme.SizeNameInnerPadding)
	padded := container.New(layout.NewCustomPaddedLayout(pad, pad, pad, pad), body)
	r.root.Objects = []fyne.CanvasObject{padded}
	r.root.Refresh()
}

func (r *emptyStateRenderer) Layout(size fyne.Size) {
	r.root.Resize(size)
}

func (r *emptyStateRenderer) MinSize() fyne.Size {
	return r.root.MinSize()
}

func (r *emptyStateRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.root}
}

func (r *emptyStateRenderer) Destroy() {}
