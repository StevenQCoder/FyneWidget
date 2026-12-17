package navigation

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	fynetheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Crumb 表示面包屑导航中的一级路径。
type Crumb struct {
	// Text 为路径显示文字。
	Text string
	// OnTapped 非空时该路径可点击；当前页通常不设置回调。
	OnTapped func()
}

// Breadcrumb 以水平路径形式展示当前位置，支持点击任意历史路径回调。
type Breadcrumb struct {
	widget.BaseWidget

	items []Crumb
}

// NewBreadcrumb 创建面包屑导航；items 按从根路径到当前页的顺序传入。
func NewBreadcrumb(items ...Crumb) *Breadcrumb {
	b := &Breadcrumb{items: append([]Crumb(nil), items...)}
	b.ExtendBaseWidget(b)
	return b
}

// SetItems 替换全部路径项。传入的切片会被复制，调用方后续修改不会影响组件。
func (b *Breadcrumb) SetItems(items ...Crumb) {
	b.items = append([]Crumb(nil), items...)
	b.Refresh()
}

// CreateRenderer 创建面包屑渲染器。
func (b *Breadcrumb) CreateRenderer() fyne.WidgetRenderer {
	r := &breadcrumbRenderer{
		breadcrumb: b,
		root:       container.NewHBox(),
	}
	r.Refresh()
	return r
}

type breadcrumbRenderer struct {
	breadcrumb *Breadcrumb
	root       *fyne.Container
}

func (r *breadcrumbRenderer) Refresh() {
	objects := make([]fyne.CanvasObject, 0, len(r.breadcrumb.items)*2)
	for i, item := range r.breadcrumb.items {
		if i > 0 {
			objects = append(objects, widget.NewIcon(fynetheme.NavigateNextIcon()))
		}
		if item.OnTapped != nil {
			crumb := item
			link := widget.NewButton(crumb.Text, func() {
				if fn := crumb.OnTapped; fn != nil {
					fn()
				}
			})
			link.Importance = widget.LowImportance
			link.Alignment = widget.ButtonAlignLeading
			objects = append(objects, link)
			continue
		}
		objects = append(objects, widget.NewLabel(item.Text))
	}

	r.root.Objects = objects
	r.root.Refresh()
}

func (r *breadcrumbRenderer) Layout(size fyne.Size) {
	r.root.Resize(size)
}

func (r *breadcrumbRenderer) MinSize() fyne.Size {
	return r.root.MinSize()
}

func (r *breadcrumbRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.root}
}

func (r *breadcrumbRenderer) Destroy() {}
