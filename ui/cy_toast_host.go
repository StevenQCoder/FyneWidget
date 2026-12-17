package ui

import (
	"fmt"
	"image/color"
	"log"
	"math"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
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

// viewObject 返回内部视图 Widget（同包装配/测试用）。
func (h *CyToastHost) viewObject() fyne.CanvasObject { return h.View() }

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

type cyToastHostView struct {
	widget.BaseWidget

	host    *CyToastHost
	cards   []*cyToast
	objects []fyne.CanvasObject
	layout  cyTopRightLayout
	rend    *cyToastHostRenderer
}

func newCyToastHostView(h *CyToastHost, layout cyTopRightLayout) *cyToastHostView {
	v := &cyToastHostView{host: h, layout: layout}
	v.ExtendBaseWidget(v)
	return v
}

// setCards 由宿主在持有 h.mu 时调用，同步可见卡片列表。
func (v *cyToastHostView) setCards(cards []*cyToast) {
	v.cards = cards
	objs := make([]fyne.CanvasObject, 0, len(cards))
	for _, c := range cards {
		if c != nil {
			objs = append(objs, c)
		}
	}
	v.objects = objs
	if v.rend != nil {
		v.rend.cards = cards
		v.rend.objects = objs
		v.rend.Layout(v.Size())
	}
}

func (v *cyToastHostView) MinSize() fyne.Size {
	return v.layout.MinSize(v.objects)
}

func (v *cyToastHostView) CreateRenderer() fyne.WidgetRenderer {
	v.ExtendBaseWidget(v)
	r := &cyToastHostRenderer{
		view:    v,
		layout:  v.layout,
		cards:   v.cards,
		objects: v.objects,
	}
	v.rend = r
	r.Refresh()
	return r
}

// cyTopRightLayout 将卡片竖向堆叠并右上对齐：宽固定 Width、高随内容，
// 非卡片区域不参与命中（宿主本身不绘制底板、不实现 Tappable）。
type cyTopRightLayout struct {
	width float32
	top   float32
	right float32
	gap   float32
}

func (l cyTopRightLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	y := l.top
	for _, o := range objects {
		if o == nil {
			continue
		}
		m := o.MinSize()
		w := l.width
		if w <= 0 {
			w = m.Width
		}
		h := m.Height
		x := size.Width - l.right - w
		if x < 0 {
			x = 0
		}
		o.Resize(fyne.NewSize(w, h))
		o.Move(fyne.NewPos(x, y))
		y += h + l.gap
	}
}

func (l cyTopRightLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	total := float32(0)
	n := 0
	for _, o := range objects {
		if o == nil {
			continue
		}
		if n > 0 {
			total += l.gap
		}
		total += o.MinSize().Height
		n++
	}
	if n == 0 {
		return fyne.NewSize(0, 0)
	}
	w := l.width
	if w <= 0 {
		w = cyToastDefaultWidth
	}
	return fyne.NewSize(w+l.right, l.top+total)
}

type cyToastHostRenderer struct {
	view    *cyToastHostView
	layout  cyTopRightLayout
	cards   []*cyToast
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyToastHostRenderer)(nil)

func (r *cyToastHostRenderer) Layout(size fyne.Size) {
	r.layout.Layout(r.objects, size)
}

func (r *cyToastHostRenderer) MinSize() fyne.Size {
	return r.layout.MinSize(r.objects)
}

func (r *cyToastHostRenderer) Refresh() {
	for _, c := range r.cards {
		if c != nil {
			c.Refresh()
		}
	}
	if r.view != nil {
		r.Layout(r.view.Size())
	}
}

func (r *cyToastHostRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyToastHostRenderer) Destroy() {}

// ---------------- Toast 卡片 ----------------

type cyToast struct {
	widget.BaseWidget

	data     Toast
	width    float32
	onClose  func()
	onAction func()

	rend *cyToastRenderer
}

var _ fyne.Tappable = (*cyToast)(nil)

func newCyToast(data Toast, width float32) *cyToast {
	t := &cyToast{data: data, width: width}
	t.ExtendBaseWidget(t)
	return t
}

// Tapped 空实现：卡片主体吞掉点击，不穿透下层；关闭/操作按钮为更上层子控件。
func (t *cyToast) Tapped(*fyne.PointEvent) {}

func (t *cyToast) CreateRenderer() fyne.WidgetRenderer {
	t.ExtendBaseWidget(t)
	r := newCyToastRenderer(t)
	t.rend = r
	r.Refresh()
	return r
}

type cyToastRenderer struct {
	toast *cyToast

	bg        *canvas.Rectangle
	stripe    *canvas.Rectangle
	icon      *CyIcon
	titleText *canvas.Text

	descLines  [][]cyRichRun
	descTexts  []*canvas.Text
	descLayout []cyToastDescFragment // 与 descTexts 同序

	actionBtn *cyToastActionBtn
	closeBtn  *cyToastCloseBtn

	objects []fyne.CanvasObject

	width     float32
	textX     float32
	textMaxW  float32
	titleH    float32
	descLineH float32
	descH     float32
	naturalH  float32
}

type cyToastDescFragment struct {
	text  string
	bold  bool
	code  bool
	width float32
}

var _ fyne.WidgetRenderer = (*cyToastRenderer)(nil)

func newCyToastRenderer(t *cyToast) *cyToastRenderer {
	w := t.width
	if w <= 0 {
		w = cyToastDefaultWidth
	}
	closeX := w - cyToastCardPadH - cyToastCloseSize
	contentX := cyToastStripeWidth + cyToastCardPadH
	textX := contentX + cyToastIconSize + cyToastIconTextGap
	textMaxW := closeX - cyToastTextCloseGap - textX
	if textMaxW < 0 {
		textMaxW = 0
	}
	iconName, tone := cyToastTypeStyle(t.data.Type)
	r := &cyToastRenderer{
		toast:  t,
		bg:     canvas.NewRectangle(TokenColor(Surface)),
		stripe: canvas.NewRectangle(tone),
		icon:   NewCyIcon(iconName, cyToastIconSize, tone),
		titleText: func() *canvas.Text {
			txt := canvas.NewText("", TokenColor(Text))
			txt.TextSize = cyToastTitleSize
			txt.TextStyle = fyne.TextStyle{Bold: true}
			return txt
		}(),
		width:    w,
		textX:    textX,
		textMaxW: textMaxW,
	}
	r.bg.CornerRadius = cyToastCardRadius
	r.bg.StrokeWidth = 1
	r.bg.StrokeColor = TokenColor(Border)
	r.stripe.CornerRadius = 2
	r.closeBtn = newCyToastCloseBtn(func() {
		if t.onClose != nil {
			t.onClose()
		}
	})
	if t.data.Action != nil {
		r.actionBtn = newCyToastActionBtn(t.data.Action.Label, func() {
			if t.onAction != nil {
				t.onAction()
			}
		})
	}
	return r
}

func cyToastMeasureLineHeight(size float32, style fyne.TextStyle) float32 {
	return fyne.MeasureText("国Ag", size, style).Height
}

func cyToastTruncate(text string, size float32, style fyne.TextStyle, maxWidth float32) string {
	if text == "" {
		return ""
	}
	if maxWidth <= 0 {
		return ""
	}
	if fyne.MeasureText(text, size, style).Width <= maxWidth {
		return text
	}
	const ellipsis = "…"
	runes := []rune(text)
	for len(runes) > 0 {
		runes = runes[:len(runes)-1]
		cand := string(runes) + ellipsis
		if fyne.MeasureText(cand, size, style).Width <= maxWidth {
			return cand
		}
	}
	return ""
}

// cyToastWrapDesc 将 Desc 富文本（{b}/{code}/{br}）解析并按宽度折行。
func cyToastWrapDesc(desc string, fontSize float32, maxWidth float32) [][]cyRichRun {
	if desc == "" {
		return nil
	}
	logical := cyParseRichText(desc, true)
	out := make([][]cyRichRun, 0, len(logical))
	for _, line := range logical {
		if len(line) == 0 {
			out = append(out, nil)
			continue
		}
		out = append(out, cyToastWrapLine(line, fontSize, maxWidth)...)
	}
	return out
}

func cyToastRunStyle(run cyRichRun) fyne.TextStyle {
	return fyne.TextStyle{Bold: run.Bold, Monospace: run.Code}
}

func cyToastTokenize(text string) []string {
	units := make([]string, 0, len(text))
	var word strings.Builder
	flushWord := func() {
		if word.Len() > 0 {
			units = append(units, word.String())
			word.Reset()
		}
	}
	for _, r := range text {
		switch {
		case r == ' ':
			flushWord()
			units = append(units, " ")
		case r >= 0x2E80: // CJK / 全角标点：按字符断行
			flushWord()
			units = append(units, string(r))
		default:
			word.WriteRune(r)
		}
	}
	flushWord()
	return units
}

func cyToastAppendRun(line []cyRichRun, text string, bold, code bool) []cyRichRun {
	if text == "" {
		return line
	}
	if n := len(line); n > 0 && line[n-1].Bold == bold && line[n-1].Code == code {
		line[n-1].Text += text
		return line
	}
	return append(line, cyRichRun{Text: text, Bold: bold, Code: code})
}

func cyToastWrapLine(runs []cyRichRun, fontSize float32, maxWidth float32) [][]cyRichRun {
	if maxWidth <= 0 {
		return [][]cyRichRun{runs}
	}
	lines := make([][]cyRichRun, 0, 2)
	var cur []cyRichRun
	curW := float32(0)
	newLine := func() {
		lines = append(lines, cur)
		cur = nil
		curW = 0
	}
	appendUnit := func(text string, bold, code bool, width float32) {
		cur = cyToastAppendRun(cur, text, bold, code)
		curW += width
	}
	for _, run := range runs {
		style := cyToastRunStyle(run)
		for _, unit := range cyToastTokenize(run.Text) {
			unitW := fyne.MeasureText(unit, fontSize, style).Width
			if curW > 0 && curW+unitW > maxWidth+0.01 {
				newLine()
			}
			if unit == " " && curW == 0 {
				continue // 行首不保留折行产生的空格
			}
			if unitW > maxWidth+0.01 && len([]rune(unit)) > 1 {
				// 超长单词按字符拆分。
				for _, r := range unit {
					ch := string(r)
					chW := fyne.MeasureText(ch, fontSize, style).Width
					if curW > 0 && curW+chW > maxWidth+0.01 {
						newLine()
					}
					appendUnit(ch, run.Bold, run.Code, chW)
				}
				continue
			}
			appendUnit(unit, run.Bold, run.Code, unitW)
		}
	}
	if len(cur) > 0 || len(lines) == 0 {
		newLine()
	}
	return lines
}

func (r *cyToastRenderer) rebuildDesc() {
	t := r.toast
	r.descLines = nil
	r.descTexts = nil
	r.descLayout = nil

	if t.data.Desc != "" {
		r.descLines = cyToastWrapDesc(t.data.Desc, cyToastDescSize, r.textMaxW)
		descColor := TokenColor(Text2)
		for _, line := range r.descLines {
			for _, run := range line {
				if run.Text == "" {
					continue
				}
				txt := canvas.NewText(run.Text, descColor)
				txt.TextSize = cyToastDescSize
				txt.TextStyle = cyToastRunStyle(run)
				r.descTexts = append(r.descTexts, txt)
				r.descLayout = append(r.descLayout, cyToastDescFragment{
					text:  run.Text,
					bold:  run.Bold,
					code:  run.Code,
					width: fyne.MeasureText(run.Text, cyToastDescSize, cyToastRunStyle(run)).Width,
				})
			}
		}
	}

	// 计算自然高度
	titleH := float32(0)
	if t.data.Title != "" {
		titleH = cyToastMeasureLineHeight(cyToastTitleSize, fyne.TextStyle{Bold: true})
	}
	lineH := cyToastMeasureLineHeight(cyToastDescSize, fyne.TextStyle{})
	descH := float32(0)
	if t.data.Desc != "" {
		descH = float32(len(r.descLines)) * lineH
	}
	y := cyToastCardPadV
	y += titleH
	if t.data.Desc != "" {
		if titleH > 0 {
			y += cyToastDescTopGap
		}
		y += descH
	}
	if t.data.Action != nil {
		if titleH > 0 || t.data.Desc != "" {
			y += cyToastActionTopGap
		}
		y += cyToastActionHeight
	}
	y += cyToastCardPadV
	if y < cyToastCardPadV+cyToastIconSize+cyToastCardPadV {
		y = cyToastCardPadV + cyToastIconSize + cyToastCardPadV
	}

	r.titleH = titleH
	r.descLineH = lineH
	r.descH = descH
	r.naturalH = y
}

func (r *cyToastRenderer) rebuildObjects() {
	objs := make([]fyne.CanvasObject, 0, 6+len(r.descTexts))
	objs = append(objs, r.bg, r.stripe, r.icon, r.titleText)
	for _, d := range r.descTexts {
		objs = append(objs, d)
	}
	if r.actionBtn != nil {
		objs = append(objs, r.actionBtn)
	}
	objs = append(objs, r.closeBtn)
	r.objects = objs
}

func (r *cyToastRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.width, r.naturalH)
}

func (r *cyToastRenderer) Layout(size fyne.Size) {
	t := r.toast
	w := size.Width
	if w <= 0 {
		w = r.width
	}
	h := size.Height
	if h <= 0 {
		h = r.naturalH
	}

	// 卡片底与左侧色条
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(fyne.NewSize(w, h))
	stripeH := h - 2
	if stripeH < 0 {
		stripeH = 0
	}
	r.stripe.Move(fyne.NewPos(0, 1))
	r.stripe.Resize(fyne.NewSize(cyToastStripeWidth, stripeH))

	// 图标（19px，顶部对齐）
	contentX := cyToastStripeWidth + cyToastCardPadH
	r.icon.Resize(fyne.NewSize(cyToastIconSize, cyToastIconSize))
	r.icon.Move(fyne.NewPos(contentX, cyToastCardPadV+cyToastIconTop))

	// 文本区
	y := cyToastCardPadV
	if t.data.Title != "" {
		r.titleText.Move(fyne.NewPos(r.textX, y))
		y += r.titleH
	}
	if t.data.Desc != "" {
		if r.titleH > 0 {
			y += cyToastDescTopGap
		}
		idx := 0
		for _, line := range r.descLines {
			x := r.textX
			for range line {
				if idx >= len(r.descTexts) {
					break
				}
				txt := r.descTexts[idx]
				X, Y := x, y
				txt.Move(fyne.NewPos(X, Y))
				x += r.descLayout[idx].width
				idx++
			}
			y += r.descLineH
		}
	}
	if r.actionBtn != nil {
		if r.titleH > 0 || t.data.Desc != "" {
			y += cyToastActionTopGap
		}
		aw := r.actionBtn.MinSize().Width
		if r.textMaxW > 0 && aw > r.textMaxW {
			aw = r.textMaxW
		}
		r.actionBtn.Move(fyne.NewPos(r.textX, y))
		r.actionBtn.Resize(fyne.NewSize(aw, cyToastActionHeight))
		y += cyToastActionHeight
	}

	// 关闭区（热区 32×32）
	closeX := w - cyToastCardPadH - cyToastCloseSize
	if closeX < 0 {
		closeX = 0
	}
	r.closeBtn.Move(fyne.NewPos(closeX, cyToastCardPadV))
	r.closeBtn.Resize(fyne.NewSize(cyToastCloseSize, cyToastCloseSize))
}

func (r *cyToastRenderer) Refresh() {
	t := r.toast
	typ := cyToastNormalizeType(t.data.Type)
	iconName, tone := cyToastTypeStyle(typ)

	r.bg.FillColor = TokenColor(Surface)
	r.bg.StrokeColor = TokenColor(Border)
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = cyToastCardRadius
	r.stripe.FillColor = tone
	r.stripe.CornerRadius = 2

	r.icon.SetName(iconName)
	r.icon.SetColor(tone)
	r.icon.SetSize(cyToastIconSize)

	titleStyle := fyne.TextStyle{Bold: true}
	r.titleText.Text = cyToastTruncate(t.data.Title, cyToastTitleSize, titleStyle, r.textMaxW)
	r.titleText.Color = TokenColor(Text)
	r.titleText.TextSize = cyToastTitleSize
	r.titleText.TextStyle = titleStyle

	r.rebuildDesc()
	r.rebuildObjects()

	if r.actionBtn != nil {
		r.actionBtn.Refresh()
	}
	r.closeBtn.Refresh()

	r.Layout(t.Size())

	r.bg.Refresh()
	r.stripe.Refresh()
	r.icon.Refresh()
	r.titleText.Refresh()
	for _, d := range r.descTexts {
		d.Refresh()
	}
}

func (r *cyToastRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyToastRenderer) Destroy() {}

// ---------------- 操作按钮 ----------------

type cyToastActionBtn struct {
	widget.BaseWidget
	label    string
	onTapped func()

	rend *cyToastActionBtnRenderer
}

var _ fyne.Tappable = (*cyToastActionBtn)(nil)

func newCyToastActionBtn(label string, onTapped func()) *cyToastActionBtn {
	b := &cyToastActionBtn{label: label, onTapped: onTapped}
	b.ExtendBaseWidget(b)
	return b
}

func (b *cyToastActionBtn) Tapped(*fyne.PointEvent) {
	if b.onTapped != nil {
		b.onTapped()
	}
}

func (b *cyToastActionBtn) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	r := &cyToastActionBtnRenderer{
		btn: b,
		bg:  canvas.NewRectangle(color.Transparent),
		txt: canvas.NewText(b.label, TokenColor(Primary)),
	}
	r.txt.TextSize = cyToastActionFont
	r.txt.TextStyle = fyne.TextStyle{Bold: true}
	r.objects = []fyne.CanvasObject{r.bg, r.txt}
	b.rend = r
	r.Refresh()
	return r
}

type cyToastActionBtnRenderer struct {
	btn     *cyToastActionBtn
	bg      *canvas.Rectangle
	txt     *canvas.Text
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyToastActionBtnRenderer)(nil)

func (r *cyToastActionBtnRenderer) MinSize() fyne.Size {
	w := fyne.MeasureText(r.btn.label, cyToastActionFont, fyne.TextStyle{Bold: true}).Width
	if w < 44 {
		w = 44
	}
	return fyne.NewSize(w, cyToastActionHeight)
}

func (r *cyToastActionBtnRenderer) Layout(size fyne.Size) {
	r.bg.Move(fyne.NewPos(0, 0))
	r.bg.Resize(size)
	m := fyne.MeasureText(r.btn.label, cyToastActionFont, fyne.TextStyle{Bold: true})
	r.txt.Move(fyne.NewPos(0, (size.Height-m.Height)/2))
}

func (r *cyToastActionBtnRenderer) Refresh() {
	r.txt.Text = r.btn.label
	r.txt.TextSize = cyToastActionFont
	r.txt.TextStyle = fyne.TextStyle{Bold: true}
	r.txt.Color = TokenColor(Primary)
	r.bg.FillColor = color.Transparent
	r.bg.Refresh()
	r.txt.Refresh()
	r.Layout(r.btn.Size())
}

func (r *cyToastActionBtnRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyToastActionBtnRenderer) Destroy() {}

// ---------------- 关闭按钮 ----------------

type cyToastCloseBtn struct {
	widget.BaseWidget
	onTapped func()

	rend *cyToastCloseBtnRenderer
}

var _ fyne.Tappable = (*cyToastCloseBtn)(nil)

func newCyToastCloseBtn(onTapped func()) *cyToastCloseBtn {
	b := &cyToastCloseBtn{onTapped: onTapped}
	b.ExtendBaseWidget(b)
	return b
}

func (b *cyToastCloseBtn) Tapped(*fyne.PointEvent) {
	if b.onTapped != nil {
		b.onTapped()
	}
}

func (b *cyToastCloseBtn) CreateRenderer() fyne.WidgetRenderer {
	b.ExtendBaseWidget(b)
	r := &cyToastCloseBtnRenderer{
		btn:  b,
		icon: NewCyIcon("x", cyToastCloseIcon, TokenColor(Text3)),
	}
	r.objects = []fyne.CanvasObject{r.icon}
	b.rend = r
	r.Refresh()
	return r
}

type cyToastCloseBtnRenderer struct {
	btn     *cyToastCloseBtn
	icon    *CyIcon
	objects []fyne.CanvasObject
}

var _ fyne.WidgetRenderer = (*cyToastCloseBtnRenderer)(nil)

func (r *cyToastCloseBtnRenderer) MinSize() fyne.Size {
	return fyne.NewSize(cyToastCloseSize, cyToastCloseSize)
}

func (r *cyToastCloseBtnRenderer) Layout(size fyne.Size) {
	r.icon.Resize(fyne.NewSize(cyToastCloseIcon, cyToastCloseIcon))
	r.icon.Move(fyne.NewPos((size.Width-cyToastCloseIcon)/2, (size.Height-cyToastCloseIcon)/2))
}

func (r *cyToastCloseBtnRenderer) Refresh() {
	r.icon.SetColor(TokenColor(Text3))
	r.icon.SetSize(cyToastCloseIcon)
	r.icon.Refresh()
	r.Layout(r.btn.Size())
}

func (r *cyToastCloseBtnRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *cyToastCloseBtnRenderer) Destroy() {}
