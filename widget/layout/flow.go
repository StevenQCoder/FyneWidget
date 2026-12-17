package layout

import "fyne.io/fyne/v2"

// FlowAlignment 定义流式布局中每一行内容的水平对齐方式。
type FlowAlignment int

const (
	// FlowAlignLeading 行内容左对齐（默认）。
	FlowAlignLeading FlowAlignment = iota
	// FlowAlignCenter 行内容水平居中。
	FlowAlignCenter
	// FlowAlignTrailing 行内容右对齐。
	FlowAlignTrailing
)

// FlowLayout 将子对象按从左到右的顺序排列，空间不足时自动换行。
//
// 与 Fyne 内置 RowWrapLayout 相比，FlowLayout 支持自定义横纵向间距以及每一行的水平对齐方式。
// 与所有自动换行布局一样，换行结果依赖容器宽度；Layout 运行后 MinSize 会反映最近一次布局宽度下的实际行数。
type FlowLayout struct {
	// HorizontalGap 为同一行相邻子项的水平间距。
	HorizontalGap float32
	// VerticalGap 为相邻行之间的垂直间距。
	VerticalGap float32
	// Alignment 为每一行内容在容器宽度内的水平对齐方式。
	Alignment FlowAlignment

	lastWidth float32
}

// NewFlowLayout 创建流式布局；负间距会被当作 0 处理。
func NewFlowLayout(horizontalGap, verticalGap float32) *FlowLayout {
	if horizontalGap < 0 {
		horizontalGap = 0
	}
	if verticalGap < 0 {
		verticalGap = 0
	}
	return &FlowLayout{
		HorizontalGap: horizontalGap,
		VerticalGap:   verticalGap,
	}
}

var _ fyne.Layout = (*FlowLayout)(nil)

type flowItem struct {
	obj           fyne.CanvasObject
	width, height float32
}

type flowRow struct {
	items         []flowItem
	width, height float32
}

func (l *FlowLayout) gaps() (float32, float32) {
	hGap, vGap := l.HorizontalGap, l.VerticalGap
	if hGap < 0 {
		hGap = 0
	}
	if vGap < 0 {
		vGap = 0
	}
	return hGap, vGap
}

func (l *FlowLayout) buildRows(objects []fyne.CanvasObject, maxWidth float32) []flowRow {
	hGap, _ := l.gaps()
	rows := make([]flowRow, 0)
	var current flowRow

	for _, obj := range objects {
		if obj == nil || !obj.Visible() {
			continue
		}
		min := obj.MinSize()
		if len(current.items) > 0 && current.width+hGap+min.Width > maxWidth {
			rows = append(rows, current)
			current = flowRow{}
		}
		if len(current.items) > 0 {
			current.width += hGap
		}
		current.items = append(current.items, flowItem{
			obj:    obj,
			width:  min.Width,
			height: min.Height,
		})
		current.width += min.Width
		if min.Height > current.height {
			current.height = min.Height
		}
	}
	if len(current.items) > 0 {
		rows = append(rows, current)
	}
	return rows
}

// Layout 按给定容器尺寸排列子对象，必要时自动换行。
func (l *FlowLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	l.lastWidth = size.Width

	rows := l.buildRows(objects, size.Width)
	hGap, vGap := l.gaps()

	y := float32(0)
	for i, row := range rows {
		if i > 0 {
			y += vGap
		}

		offset := float32(0)
		if row.width < size.Width {
			switch l.Alignment {
			case FlowAlignCenter:
				offset = (size.Width - row.width) / 2
			case FlowAlignTrailing:
				offset = size.Width - row.width
			}
		}

		x := offset
		for j, item := range row.items {
			if j > 0 {
				x += hGap
			}
			item.obj.Resize(fyne.NewSize(item.width, item.height))
			item.obj.Move(fyne.NewPos(x, y))
			x += item.width
		}
		y += row.height
	}
}

// MinSize 返回当前布局下的最小尺寸。
// 首次 Layout 之前按最窄宽度（每项独占一行）估算；Layout 之后按最近一次布局宽度计算实际行数。
func (l *FlowLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	_, vGap := l.gaps()

	if l.lastWidth > 0 {
		rows := l.buildRows(objects, l.lastWidth)
		if len(rows) == 0 {
			return fyne.Size{}
		}
		var maxWidth, totalHeight float32
		for i, row := range rows {
			if i > 0 {
				totalHeight += vGap
			}
			if row.width > maxWidth {
				maxWidth = row.width
			}
			totalHeight += row.height
		}
		return fyne.NewSize(maxWidth, totalHeight)
	}

	var maxWidth, totalHeight float32
	count := 0
	for _, obj := range objects {
		if obj == nil || !obj.Visible() {
			continue
		}
		min := obj.MinSize()
		if min.Width > maxWidth {
			maxWidth = min.Width
		}
		if count > 0 {
			totalHeight += vGap
		}
		totalHeight += min.Height
		count++
	}
	return fyne.NewSize(maxWidth, totalHeight)
}
