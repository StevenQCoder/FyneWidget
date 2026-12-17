package ui

import "fyne.io/fyne/v2"

// CyInsets 四向内边距（C03 Padding、C31 BodyPadding 等）。
type CyInsets struct{ Top, Right, Bottom, Left float32 }

// cyPaddedLayout 按四边固定像素为单个子对象布局并计算最小尺寸。
type cyPaddedLayout struct {
	left, top, right, bottom float32
}

func newCyPaddedLayout(insets CyInsets) cyPaddedLayout {
	return cyPaddedLayout{left: insets.Left, top: insets.Top, right: insets.Right, bottom: insets.Bottom}
}

func (l cyPaddedLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	w := size.Width - l.left - l.right
	h := size.Height - l.top - l.bottom
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	for _, o := range objects {
		if o == nil {
			continue
		}
		o.Move(fyne.NewPos(l.left, l.top))
		o.Resize(fyne.NewSize(w, h))
	}
}

func (l cyPaddedLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var min fyne.Size
	for _, o := range objects {
		if o == nil {
			continue
		}
		m := o.MinSize()
		if m.Width > min.Width {
			min.Width = m.Width
		}
		if m.Height > min.Height {
			min.Height = m.Height
		}
	}
	return fyne.NewSize(min.Width+l.left+l.right, min.Height+l.top+l.bottom)
}
