package ui

import "fyne.io/fyne/v2"

// Breakpoint 断点（规格 §1.4）。
type Breakpoint string

const (
	BPCompact Breakpoint = "compact" // ≤1400
	BPMedium  Breakpoint = "medium"  // 1401–1500
	BPWide    Breakpoint = "wide"    // ≥1501
)

const (
	cyCompactMaxWidth float32 = 1400
	cyMediumMaxWidth  float32 = 1500
)

// cyBreakpointForWidth 按可用宽度解析断点（1400/1500 两界，三档）。
func cyBreakpointForWidth(width float32) Breakpoint {
	switch {
	case width <= cyCompactMaxWidth:
		return BPCompact
	case width <= cyMediumMaxWidth:
		return BPMedium
	default:
		return BPWide
	}
}

// cyIsCompact 读取当前应用主题的断点/紧凑状态；无主题或主题未提供断点时按非紧凑处理。
func cyIsCompact() bool {
	app := fyne.CurrentApp()
	if app == nil {
		return false
	}
	settings := app.Settings()
	if settings == nil {
		return false
	}
	th := settings.Theme()
	if th == nil {
		return false
	}
	if c, ok := th.(interface{ Compact() bool }); ok {
		return c.Compact()
	}
	if b, ok := th.(interface{ Breakpoint() Breakpoint }); ok {
		return b.Breakpoint() == BPCompact
	}
	return false
}
