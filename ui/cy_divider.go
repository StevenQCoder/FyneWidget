package ui

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// C06 CyDivider 规格 §5 约束：Thickness 取值 1–2，越界按默认 1 处理。
const (
	cyDividerMinThickness     float32 = 1
	cyDividerMaxThickness     float32 = 2
	cyDividerDefaultThickness float32 = 1
)

// CyDivider 是规格 §5 C06 的一维分割线（纯装饰/结构元素）。
// 构造签名严格保持附录 A 冻结的 NewCyDivider(vertical bool, thickness float32)：
// Length 固定为 0（撑满交叉轴，由父容器拉伸）、Color 固定取主题 border 令牌。
// 组件无状态、无事件、不实现任何交互接口，也不设置 A11yLabel。
type CyDivider struct {
	widget.BaseWidget

	vertical  bool
	thickness float32
}

var _ fyne.Widget = (*CyDivider)(nil)

// NewCyDivider 创建分割线：vertical=true 绘制竖线，false 绘制横线。
// thickness 合法范围为 1–2；越界输入（含 0、负数、>2、NaN）归一为 1 并记 [C06] 调试日志，不 panic。
func NewCyDivider(vertical bool, thickness float32) *CyDivider {
	d := &CyDivider{
		vertical:  vertical,
		thickness: cyDividerNormalizeThickness(thickness),
	}
	d.ExtendBaseWidget(d)
	return d
}

// cyDividerNormalizeThickness 校验并归一化厚度；合法范围 [1,2]，其余回退 1 并记调试日志。
func cyDividerNormalizeThickness(thickness float32) float32 {
	if thickness >= cyDividerMinThickness && thickness <= cyDividerMaxThickness {
		return thickness
	}
	log.Printf("[C06] CyDivider: thickness %v out of range [%.0f, %.0f], fallback to %.0f",
		thickness, cyDividerMinThickness, cyDividerMaxThickness, cyDividerDefaultThickness)
	return cyDividerDefaultThickness
}

// cyDividerMinSize 计算规格 §5 的 MinSize：
// 竖线 = thickness × length（length=0 → 宽 thickness、高 0，由父容器拉伸高度）；
// 横线 = 0 × thickness（由父容器拉伸宽度）。
func cyDividerMinSize(vertical bool, thickness float32) fyne.Size {
	if vertical {
		return fyne.NewSize(thickness, 0)
	}
	return fyne.NewSize(0, thickness)
}

// CreateRenderer 创建单矩形线体渲染器（canvas.Rectangle 纯色填充，无圆角、无阴影、无描边）。
func (d *CyDivider) CreateRenderer() fyne.WidgetRenderer {
	d.ExtendBaseWidget(d)
	return &cyDividerRenderer{
		divider: d,
		rect:    canvas.NewRectangle(TokenColor(Border)),
	}
}

type cyDividerRenderer struct {
	divider *CyDivider
	rect    *canvas.Rectangle
}

var _ fyne.WidgetRenderer = (*cyDividerRenderer)(nil)

// Layout 将线体矩形布局到给定尺寸：
// 横线宽填满给定宽度、高固定为 thickness；竖线宽固定为 thickness、高撑满给定高度。
func (r *cyDividerRenderer) Layout(size fyne.Size) {
	w, h := size.Width, size.Height
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	r.rect.Move(fyne.NewPos(0, 0))
	if r.divider.vertical {
		r.rect.Resize(fyne.NewSize(r.divider.thickness, h))
		return
	}
	r.rect.Resize(fyne.NewSize(w, r.divider.thickness))
}

func (r *cyDividerRenderer) MinSize() fyne.Size {
	return cyDividerMinSize(r.divider.vertical, r.divider.thickness)
}

// Refresh 读取当前主题的 border 令牌色并刷新既有矩形，不重建子对象。
func (r *cyDividerRenderer) Refresh() {
	r.rect.FillColor = TokenColor(Border)
	r.rect.Refresh()
	canvas.Refresh(r.divider)
}

func (r *cyDividerRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.rect}
}

func (r *cyDividerRenderer) Destroy() {}
