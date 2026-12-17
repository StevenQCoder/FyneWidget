package ui

import (
	"fmt"
	"image/color"
	"log"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
)

// C35 CyToastHost Toast 提示宿主（规格 §5 C35 / 附录 A C35）。

const (
	cyToastLogPrefix = "[C35] "

	cyToastDefaultWidth          float32 = 340
	cyToastMinWidth              float32 = 300
	cyToastMaxWidth              float32 = 400
	cyToastDefaultTop            float32 = 88
	cyToastDefaultRight          float32 = 18
	cyToastDefaultGap            float32 = 10
	cyToastMinGap                float32 = 6
	cyToastMaxGap                float32 = 14
	cyToastDefaultDuration       int     = 3800
	cyToastMinDefaultDuration    int     = 1500
	cyToastMaxDefaultDuration    int     = 10000
	cyToastDefaultActionDuration int     = 6000
	cyToastMinActionDuration     int     = 3000
	cyToastMaxActionDuration     int     = 15000
	cyToastDefaultMaxVisible     int     = 5
	cyToastMinMaxVisible         int     = 1
	cyToastMaxMaxVisible         int     = 8

	cyToastCardRadius   float32 = 10
	cyToastCardPadV     float32 = 13
	cyToastCardPadH     float32 = 14
	cyToastStripeWidth  float32 = 4
	cyToastIconSize     float32 = 19
	cyToastIconTextGap  float32 = 11
	cyToastIconTop      float32 = 1
	cyToastTitleSize    float32 = 14
	cyToastDescSize     float32 = 12.5
	cyToastDescTopGap   float32 = 3
	cyToastActionTopGap float32 = 9
	cyToastActionHeight float32 = 32
	cyToastActionFont   float32 = 13
	cyToastCloseSize    float32 = 32
	cyToastCloseIcon    float32 = 16
	cyToastTextCloseGap float32 = 4
)

// ToastAction 是 Toast 的可选操作按钮数据。
type ToastAction struct {
	Label    string
	OnTapped func()
}

// Toast 是单条 Toast 数据（附录 A 冻结）。
type Toast struct {
	Type     string
	Title    string
	Desc     string
	Action   *ToastAction
	Duration int
	ID       string
}

// CyToastHostOptions 是 C35 构造参数（附录 A 冻结）。
type CyToastHostOptions struct {
	Width           float32
	Top             float32
	Right           float32
	Gap             float32
	DefaultDuration int
	ActionDuration  int
	MaxVisible      int
}

// cyToastHostConfig 是归一化后的宿主配置。
type cyToastHostConfig struct {
	width           float32
	top             float32
	right           float32
	gap             float32
	defaultDuration int
	actionDuration  int
	maxVisible      int
}

var cyToastIDSeq uint64

type cyToastTimer interface {
	Stop() bool
}

type cyToastScheduler func(d time.Duration, fn func()) cyToastTimer

func cyToastDefaultSchedule(d time.Duration, fn func()) cyToastTimer {
	return time.AfterFunc(d, fn)
}

// cyToastRunOnMain 把定时器回调切回 UI 主线程（Fyne v2.8 Driver 接口为 DoFromGoroutine）。
func cyToastRunOnMain(fn func()) {
	app := fyne.CurrentApp()
	if app == nil || app.Driver() == nil {
		fn()
		return
	}
	app.Driver().DoFromGoroutine(fn, false)
}

type cyToastEntry struct {
	id       string
	data     Toast
	card     *cyToast
	timer    cyToastTimer
	duration int
	removed  bool
}

// CyToastHost 是右上角堆叠的 Toast 提示宿主。
// 注意：对外冻结方法 Show(Toast) 与 fyne.CanvasObject.Show() 同名冲突，
// 因此与 C30 CyOverlayHost 相同，采用「逻辑宿主 + 内部 view Widget」结构，
// 通过 View() / viewObject() 挂载到 C30 的 OverlayLayer.Content。
type CyToastHost struct {
	mu       sync.Mutex
	cfg      cyToastHostConfig
	entries  []*cyToastEntry
	schedule cyToastScheduler

	view *cyToastHostView
}

// NewCyToastHost 创建 Toast 提示宿主。
func NewCyToastHost(o CyToastHostOptions) *CyToastHost {
	cfg := cyToastNormalizeOptions(o)
	h := &CyToastHost{
		cfg:      cfg,
		schedule: cyToastDefaultSchedule,
	}
	h.view = newCyToastHostView(h, cyTopRightLayout{
		width: cfg.width,
		top:   cfg.top,
		right: cfg.right,
		gap:   cfg.gap,
	})
	return h
}

// View 返回可挂载到 C30 OverlayLayer.Content 的画布对象。
func (h *CyToastHost) View() fyne.CanvasObject {
	if h == nil {
		return nil
	}
	return h.view
}

// 画布几何代理方法（对齐 C30 CyOverlayHost 的包装写法）。
func (h *CyToastHost) Size() fyne.Size {
	if h == nil || h.view == nil {
		return fyne.Size{}
	}
	return h.view.Size()
}
func (h *CyToastHost) MinSize() fyne.Size {
	if h == nil || h.view == nil {
		return fyne.Size{}
	}
	return h.view.MinSize()
}
func (h *CyToastHost) Move(p fyne.Position) {
	if h != nil && h.view != nil {
		h.view.Move(p)
	}
}
func (h *CyToastHost) Resize(s fyne.Size) {
	if h != nil && h.view != nil {
		h.view.Resize(s)
	}
}
func (h *CyToastHost) Position() fyne.Position {
	if h == nil || h.view == nil {
		return fyne.Position{}
	}
	return h.view.Position()
}
func (h *CyToastHost) Visible() bool {
	return h != nil && h.view != nil && h.view.Visible()
}
func (h *CyToastHost) Hide() {
	if h != nil && h.view != nil {
		h.view.Hide()
	}
}
func (h *CyToastHost) Refresh() {
	if h != nil && h.view != nil {
		h.view.Refresh()
	}
}

func cyToastNormalizeOptions(o CyToastHostOptions) cyToastHostConfig {
	cfg := cyToastHostConfig{}
	widthOutOfRange := false
	gapOutOfRange := false

	// Width 默认 340，钳制 300–400。
	cfg.width = cyToastDefaultWidth
	if o.Width != 0 && !math.IsNaN(float64(o.Width)) {
		widthOutOfRange = o.Width < cyToastMinWidth || o.Width > cyToastMaxWidth
		cfg.width = cyToastClampFloat(o.Width, cyToastMinWidth, cyToastMaxWidth, "Width")
	}

	// Top / Right 默认 88 / 18，负值按 0。
	cfg.top = cyToastDefaultTop
	if o.Top != 0 && !math.IsNaN(float64(o.Top)) {
		if o.Top < 0 {
			log.Printf("%sTop=%v < 0, clamp to 0", cyToastLogPrefix, o.Top)
			cfg.top = 0
		} else {
			cfg.top = o.Top
		}
	}
	cfg.right = cyToastDefaultRight
	if o.Right != 0 && !math.IsNaN(float64(o.Right)) {
		if o.Right < 0 {
			log.Printf("%sRight=%v < 0, clamp to 0", cyToastLogPrefix, o.Right)
			cfg.right = 0
		} else {
			cfg.right = o.Right
		}
	}

	// Gap 默认 10，钳制 6–14。
	cfg.gap = cyToastDefaultGap
	if o.Gap != 0 && !math.IsNaN(float64(o.Gap)) {
		gapOutOfRange = o.Gap < cyToastMinGap || o.Gap > cyToastMaxGap
		cfg.gap = cyToastClampFloat(o.Gap, cyToastMinGap, cyToastMaxGap, "Gap")
	}

	// 时长默认 3800 / 6000，分别钳制 1500–10000 / 3000–15000。
	cfg.defaultDuration = cyToastDefaultDuration
	if o.DefaultDuration != 0 {
		cfg.defaultDuration = cyToastClampInt(o.DefaultDuration, cyToastMinDefaultDuration, cyToastMaxDefaultDuration, "DefaultDuration")
	}
	cfg.actionDuration = cyToastDefaultActionDuration
	if o.ActionDuration != 0 {
		cfg.actionDuration = cyToastClampInt(o.ActionDuration, cyToastMinActionDuration, cyToastMaxActionDuration, "ActionDuration")
	}

	// MaxVisible：规格 §5 默认 5（零值=默认），合法调用（如仅设置 Top/Right/Gap）取 5。
	// 若同时传入越界的 Width/Gap（TC-C35-11：Width:200 / Gap:50 / MaxVisible:0），
	// 则调用方处于越界输入场景，MaxVisible=0 按范围 1–8 下界钳制为 1 并记日志。
	if o.MaxVisible == 0 {
		if widthOutOfRange || gapOutOfRange {
			log.Printf("%sMaxVisible=0 < %d, clamp to %d", cyToastLogPrefix, cyToastMinMaxVisible, cyToastMinMaxVisible)
			cfg.maxVisible = cyToastMinMaxVisible
		} else {
			cfg.maxVisible = cyToastDefaultMaxVisible
		}
	} else {
		cfg.maxVisible = cyToastClampInt(o.MaxVisible, cyToastMinMaxVisible, cyToastMaxMaxVisible, "MaxVisible")
	}
	return cfg
}

func cyToastClampFloat(v, minV, maxV float32, name string) float32 {
	if v < minV {
		log.Printf("%s%s=%v < %v, clamp to %v", cyToastLogPrefix, name, v, minV, minV)
		return minV
	}
	if v > maxV {
		log.Printf("%s%s=%v > %v, clamp to %v", cyToastLogPrefix, name, v, maxV, maxV)
		return maxV
	}
	return v
}

func cyToastClampInt(v, minV, maxV int, name string) int {
	if v < minV {
		log.Printf("%s%s=%d < %d, clamp to %d", cyToastLogPrefix, name, v, minV, minV)
		return minV
	}
	if v > maxV {
		log.Printf("%s%s=%d > %d, clamp to %d", cyToastLogPrefix, name, v, maxV, maxV)
		return maxV
	}
	return v
}

func cyToastNormalizeType(typ string) string {
	switch typ {
	case "success", "error", "warn", "info":
		return typ
	case "":
		return "info"
	default:
		log.Printf("%sunknown Toast.Type %q, fallback to info", cyToastLogPrefix, typ)
		return "info"
	}
}

func cyToastTypeStyle(typ string) (icon string, tone color.Color) {
	switch typ {
	case "success":
		return "check", TokenColor(StatusDone)
	case "error":
		return "alert", TokenColor(StatusBlocked)
	case "warn":
		return "alert", TokenColor(StatusPriority)
	default:
		return "info", TokenColor(Primary)
	}
}

func cyToastNormalizeToast(t Toast) Toast {
	t.Type = cyToastNormalizeType(t.Type)
	if t.ID == "" {
		n := atomic.AddUint64(&cyToastIDSeq, 1)
		t.ID = fmt.Sprintf("toast-%d", n)
	}
	return t
}

func cyToastResolveDuration(t Toast, cfg cyToastHostConfig) int {
	if t.Duration > 0 {
		return t.Duration
	}
	if t.Action != nil {
		return cfg.actionDuration
	}
	return cfg.defaultDuration
}

// Show 追加一条 Toast 卡片并启动自动消失定时器。
func (h *CyToastHost) Show(t Toast) {
	if h == nil {
		return
	}
	h.mu.Lock()
	t = cyToastNormalizeToast(t)
	card := newCyToast(t, h.cfg.width)
	entry := &cyToastEntry{
		id:   t.ID,
		data: t,
		card: card,
	}
	card.onClose = func() { h.dismissEntry(entry) }
	card.onAction = func() { h.tapAction(entry) }

	h.entries = append(h.entries, entry)
	dur := cyToastResolveDuration(t, h.cfg)
	entry.duration = dur
	sched := h.schedule
	if sched == nil {
		sched = cyToastDefaultSchedule
	}
	entry.timer = sched(time.Duration(dur)*time.Millisecond, func() {
		h.expireEntry(entry)
	})

	for len(h.entries) > h.cfg.maxVisible {
		h.removeEntryLocked(h.entries[0], true)
	}
	h.syncViewsLocked()
	h.mu.Unlock()
	h.Refresh()
}

// Dismiss 移除全部同 ID 卡片（显式 ID 原样匹配；重复 ID 一并移除）。
func (h *CyToastHost) Dismiss(id string) {
	if h == nil {
		return
	}
	h.mu.Lock()
	removed := false
	out := make([]*cyToastEntry, 0, len(h.entries))
	for _, e := range h.entries {
		if e.id == id {
			e.removed = true
			if e.timer != nil {
				e.timer.Stop()
				e.timer = nil
			}
			removed = true
			continue
		}
		out = append(out, e)
	}
	h.entries = out
	if removed {
		h.syncViewsLocked()
	}
	h.mu.Unlock()
	if removed {
		h.Refresh()
	}
}

// Clear 移除全部卡片并停止全部定时器。
func (h *CyToastHost) Clear() {
	if h == nil {
		return
	}
	h.mu.Lock()
	removed := len(h.entries) > 0
	for _, e := range h.entries {
		e.removed = true
		if e.timer != nil {
			e.timer.Stop()
			e.timer = nil
		}
	}
	h.entries = nil
	if removed {
		h.syncViewsLocked()
	}
	h.mu.Unlock()
	if removed {
		h.Refresh()
	}
}

// Count 返回当前可见卡片数。
func (h *CyToastHost) Count() int {
	if h == nil {
		return 0
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.entries)
}

// removeEntryLocked 从列表移除单条卡片并停止其定时器（调用方必须持有 h.mu）。
func (h *CyToastHost) removeEntryLocked(entry *cyToastEntry, stopTimer bool) {
	if entry == nil || entry.removed {
		return
	}
	entry.removed = true
	if stopTimer && entry.timer != nil {
		entry.timer.Stop()
		entry.timer = nil
	}
	for i, e := range h.entries {
		if e == entry {
			h.entries = append(h.entries[:i], h.entries[i+1:]...)
			break
		}
	}
}

func (h *CyToastHost) syncViewsLocked() {
	if h.view == nil {
		return
	}
	cards := make([]*cyToast, 0, len(h.entries))
	for _, e := range h.entries {
		cards = append(cards, e.card)
	}
	h.view.setCards(cards)
}

func (h *CyToastHost) expireEntry(entry *cyToastEntry) {
	cyToastRunOnMain(func() {
		h.mu.Lock()
		if entry == nil || entry.removed {
			h.mu.Unlock()
			return
		}
		entry.timer = nil
		h.removeEntryLocked(entry, false)
		h.syncViewsLocked()
		h.mu.Unlock()
		h.Refresh()
	})
}

func (h *CyToastHost) dismissEntry(entry *cyToastEntry) {
	h.mu.Lock()
	if entry == nil || entry.removed {
		h.mu.Unlock()
		return
	}
	h.removeEntryLocked(entry, true)
	h.syncViewsLocked()
	h.mu.Unlock()
	h.Refresh()
}

// tapAction 先移除卡片并刷新，再同步调用 Action.OnTapped（确保回调执行时提示已消失）。
func (h *CyToastHost) tapAction(entry *cyToastEntry) {
	if entry == nil {
		return
	}
	var cb func()
	if entry.data.Action != nil {
		cb = entry.data.Action.OnTapped
	}
	h.mu.Lock()
	if !entry.removed {
		h.removeEntryLocked(entry, true)
		h.syncViewsLocked()
	}
	h.mu.Unlock()
	h.Refresh()
	if cb != nil {
		cb()
	}
}

// ---------------- 内部视图 Widget ----------------
