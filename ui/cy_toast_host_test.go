package ui

import (
	"image/color"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
)

// ---------------- C35 测试辅助：可控调度器 ----------------

type cyToastTestFakeTimer struct {
	sched *cyToastTestScheduler
	at    time.Duration
	fn    func()

	stopped bool
	fired   bool
}

func (t *cyToastTestFakeTimer) Stop() bool {
	t.sched.mu.Lock()
	defer t.sched.mu.Unlock()
	if t.stopped || t.fired {
		return false
	}
	t.stopped = true
	return true
}

type cyToastTestScheduler struct {
	mu     sync.Mutex
	now    time.Duration
	timers []*cyToastTestFakeTimer
}

func newCyToastTestScheduler() *cyToastTestScheduler {
	return &cyToastTestScheduler{}
}

func (s *cyToastTestScheduler) schedule(d time.Duration, fn func()) cyToastTimer {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := &cyToastTestFakeTimer{sched: s, at: s.now + d, fn: fn}
	s.timers = append(s.timers, t)
	return t
}

// advance 推进虚拟时钟并同步触发所有到期且未停止的定时器（按到期时间、创建顺序）。
func (s *cyToastTestScheduler) advance(d time.Duration) {
	s.mu.Lock()
	s.now += d
	s.mu.Unlock()

	for {
		s.mu.Lock()
		var next *cyToastTestFakeTimer
		for _, t := range s.timers {
			if t.stopped || t.fired || t.at > s.now {
				continue
			}
			if next == nil || t.at < next.at {
				next = t
			}
		}
		if next == nil {
			s.mu.Unlock()
			return
		}
		next.fired = true
		fn := next.fn
		s.mu.Unlock()
		if fn != nil {
			fn()
		}
	}
}

// activeTimers 返回未停止且未触发的定时器数。
func (s *cyToastTestScheduler) activeTimers() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, t := range s.timers {
		if !t.stopped && !t.fired {
			n++
		}
	}
	return n
}

// lastAt 返回最近创建定时器的到期时刻。
func (s *cyToastTestScheduler) lastAt(t *testing.T) time.Duration {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.timers) == 0 {
		t.Fatalf("scheduler has no timers")
	}
	return s.timers[len(s.timers)-1].at
}

func cyToastTestNewHost(t *testing.T, o CyToastHostOptions) (*CyToastHost, *cyToastTestScheduler) {
	t.Helper()
	h := NewCyToastHost(o)
	s := newCyToastTestScheduler()
	h.schedule = s.schedule
	return h, s
}

func cyToastTestFixedSize() []fyne.Size {
	return []fyne.Size{
		fyne.NewSize(1920, 1080),
		fyne.NewSize(1366, 768),
	}
}

// layout 以指定尺寸布局宿主并返回其渲染器。
func cyToastTestLayout(t *testing.T, h *CyToastHost, size fyne.Size) *cyToastHostRenderer {
	t.Helper()
	v, ok := h.View().(*cyToastHostView)
	if !ok {
		t.Fatalf("host view = %T, want *cyToastHostView", h.View())
	}
	wr := test.WidgetRenderer(v)
	r, ok := wr.(*cyToastHostRenderer)
	if !ok {
		t.Fatalf("host renderer = %T, want *cyToastHostRenderer", wr)
	}
	v.Resize(size)
	r.Layout(size)
	return r
}

func cyToastTestCardRenderer(t *testing.T, card *cyToast) *cyToastRenderer {
	t.Helper()
	wr := test.WidgetRenderer(card)
	r, ok := wr.(*cyToastRenderer)
	if !ok {
		t.Fatalf("card renderer = %T, want *cyToastRenderer", wr)
	}
	return r
}

func cyToastTestNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func cyToastTestAssertColor(t *testing.T, name string, got color.Color, want color.Color) {
	t.Helper()
	if g, w := cyToastTestNRGBA(got), cyToastTestNRGBA(want); g != w {
		t.Errorf("%s color = %+v, want %+v", name, g, w)
	}
}

func cyToastTestApprox(t *testing.T, name string, got, want float32) {
	t.Helper()
	if diff := got - want; diff > 0.01 || diff < -0.01 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func cyToastTestLineRuns(line []cyRichRun) string {
	var b strings.Builder
	for _, r := range line {
		b.WriteString(r.Text)
	}
	return b.String()
}

// ---------------- TC-C35-01 ----------------

func TestCyToastHost_TC_C35_01(t *testing.T) {
	test.NewTempApp(t)

	for _, size := range cyToastTestFixedSize() {
		size := size
		t.Run(cyToastSizeLabel(size), func(t *testing.T) {
			h, s := cyToastTestNewHost(t, CyToastHostOptions{})
			// 默认参数口径。
			if h.cfg.width != 340 || h.cfg.top != 88 || h.cfg.right != 18 || h.cfg.gap != 10 {
				t.Fatalf("default geometry cfg = %+v, want 340/88/18/10", h.cfg)
			}
			if h.cfg.defaultDuration != 3800 || h.cfg.actionDuration != 6000 || h.cfg.maxVisible != 5 {
				t.Fatalf("default timing cfg = %+v, want 3800/6000/5", h.cfg)
			}

			h.Show(Toast{Type: "success", Title: "设置已保存"})
			if got := h.Count(); got != 1 {
				t.Fatalf("Count() = %d, want 1", got)
			}
			if len(h.entries) != 1 {
				t.Fatalf("entries len = %d, want 1", len(h.entries))
			}
			entry := h.entries[0]
			if entry.id == "" || !strings.HasPrefix(entry.id, "toast-") {
				t.Errorf("auto ID = %q, want toast-<n>", entry.id)
			}
			if entry.duration != 3800 {
				t.Errorf("duration = %d, want 3800", entry.duration)
			}
			if got := s.lastAt(t); got != 3800*time.Millisecond {
				t.Errorf("timer at = %v, want 3.8s", got)
			}

			hr := cyToastTestLayout(t, h, size)
			if len(hr.Objects()) != 1 {
				t.Fatalf("host objects = %d, want 1", len(hr.Objects()))
			}
			card := entry.card
			wantX := size.Width - 18 - 340
			cyToastTestApprox(t, "card x", card.Position().X, wantX)
			cyToastTestApprox(t, "card y", card.Position().Y, 88)
			cyToastTestApprox(t, "card width", card.Size().Width, 340)

			cr := cyToastTestCardRenderer(t, card)
			cr.Layout(card.Size())

			// 卡片：白底、1px 边框、圆角 10。
			cyToastTestAssertColor(t, "bg fill", cr.bg.FillColor, TokenColor(Surface))
			cyToastTestAssertColor(t, "bg stroke", cr.bg.StrokeColor, TokenColor(Border))
			if cr.bg.StrokeWidth != 1 {
				t.Errorf("bg.StrokeWidth = %v, want 1", cr.bg.StrokeWidth)
			}
			if cr.bg.CornerRadius != 10 {
				t.Errorf("bg.CornerRadius = %v, want 10", cr.bg.CornerRadius)
			}
			if cr.bg.Size() != card.Size() {
				t.Errorf("bg size = %v, want card size %v", cr.bg.Size(), card.Size())
			}
			// 左侧 4px 状态色条：success -> done 绿。
			cyToastTestAssertColor(t, "stripe fill", cr.stripe.FillColor, TokenColor(StatusDone))
			cyToastTestApprox(t, "stripe width", cr.stripe.Size().Width, 4)
			cyToastTestApprox(t, "stripe x", cr.stripe.Position().X, 0)
			// 图标：check、19px、与状态色条同色。
			if cr.icon.name != "check" {
				t.Errorf("icon.name = %q, want check", cr.icon.name)
			}
			if cr.icon.size != 19 {
				t.Errorf("icon.size = %v, want 19", cr.icon.size)
			}
			cyToastTestAssertColor(t, "icon color", cr.icon.color, TokenColor(StatusDone))
			// 标题：14px 粗、text 色。
			if cr.titleText.Text != "设置已保存" {
				t.Errorf("title = %q, want 设置已保存", cr.titleText.Text)
			}
			if cr.titleText.TextSize != 14 {
				t.Errorf("title size = %v, want 14", cr.titleText.TextSize)
			}
			if !cr.titleText.TextStyle.Bold {
				t.Errorf("title bold = false, want true")
			}
			cyToastTestAssertColor(t, "title color", cr.titleText.Color, TokenColor(Text))
			// 关闭热区 32×32（图标 16、text3）。
			if cr.closeBtn == nil {
				t.Fatalf("closeBtn = nil")
			}
			cyToastTestApprox(t, "closeBtn width", cr.closeBtn.Size().Width, 32)
			cyToastTestApprox(t, "closeBtn height", cr.closeBtn.Size().Height, 32)
			if cr.closeBtn.Position().X < 0 {
				t.Errorf("closeBtn x = %v, want >= 0", cr.closeBtn.Position().X)
			}
			if len(cr.Objects()) != 5 {
				t.Errorf("card objects = %d, want 5 (bg/stripe/icon/title/close)", len(cr.Objects()))
			}
			// 无描述、无操作按钮。
			if cr.actionBtn != nil || len(cr.descTexts) != 0 {
				t.Errorf("unexpected desc/action on plain toast")
			}
		})
	}
}

func cyToastSizeLabel(s fyne.Size) string {
	if s.Width == 1920 {
		return "1920x1080"
	}
	return "1366x768"
}

// ---------------- TC-C35-02 ----------------

func TestCyToastHost_TC_C35_02(t *testing.T) {
	test.NewTempApp(t)
	h, s := cyToastTestNewHost(t, CyToastHostOptions{DefaultDuration: 3800})

	h.Show(Toast{Type: "info", Title: "已同步"})
	if h.Count() != 1 {
		t.Fatalf("Count() = %d, want 1", h.Count())
	}
	if got := s.lastAt(t); got != 3800*time.Millisecond {
		t.Fatalf("timer at = %v, want 3800ms", got)
	}

	s.advance(3000 * time.Millisecond)
	if h.Count() != 1 {
		t.Fatalf("Count() after 3000ms = %d, want 1", h.Count())
	}
	s.advance(799 * time.Millisecond)
	if h.Count() != 1 {
		t.Fatalf("Count() after 3799ms = %d, want 1", h.Count())
	}
	s.advance(1 * time.Millisecond)
	if h.Count() != 0 {
		t.Fatalf("Count() after 3800ms = %d, want 0", h.Count())
	}
	if len(h.entries) != 0 {
		t.Errorf("entries len = %d, want 0", len(h.entries))
	}
	hr := cyToastTestLayout(t, h, fyne.NewSize(1920, 1080))
	if len(hr.Objects()) != 0 {
		t.Errorf("host objects = %d, want 0", len(hr.Objects()))
	}
}

// ---------------- TC-C35-03 ----------------

func TestCyToastHost_TC_C35_03(t *testing.T) {
	test.NewTempApp(t)
	h, s := cyToastTestNewHost(t, CyToastHostOptions{})
	called := 0
	h.Show(Toast{
		Type:   "warn",
		Title:  "拦截到异常进程",
		Desc:   "已暂停无人值守自动运行",
		Action: &ToastAction{Label: "撤销拦截", OnTapped: func() { called++ }},
	})
	if h.Count() != 1 {
		t.Fatalf("Count() = %d, want 1", h.Count())
	}
	if got := h.entries[0].duration; got != 6000 {
		t.Errorf("action toast duration = %d, want 6000", got)
	}
	if got := s.lastAt(t); got != 6000*time.Millisecond {
		t.Errorf("timer at = %v, want 6000ms", got)
	}
	hr := cyToastTestLayout(t, h, fyne.NewSize(1920, 1080))
	cr := cyToastTestCardRenderer(t, h.entries[0].card)
	cr.Layout(h.entries[0].card.Size())
	if cr.actionBtn == nil {
		t.Fatalf("actionBtn = nil, want non-nil")
	}
	if len(hr.Objects()) != 1 {
		t.Fatalf("host objects = %d, want 1", len(hr.Objects()))
	}

	s.advance(3800 * time.Millisecond)
	if h.Count() != 1 {
		t.Fatalf("Count() after 3800ms = %d, want 1 (action toast must use 6000ms)", h.Count())
	}
	s.advance(2199 * time.Millisecond)
	if h.Count() != 1 {
		t.Fatalf("Count() after 5999ms = %d, want 1", h.Count())
	}
	s.advance(1 * time.Millisecond)
	if h.Count() != 0 {
		t.Fatalf("Count() after 6000ms = %d, want 0", h.Count())
	}
	if called != 0 {
		t.Errorf("OnTapped called %d times on expiry, want 0", called)
	}
}

// ---------------- TC-C35-04 ----------------

func TestCyToastHost_TC_C35_04(t *testing.T) {
	test.NewTempApp(t)
	h, s := cyToastTestNewHost(t, CyToastHostOptions{})

	calls := 0
	countInsideCallback := -1
	cardGoneInsideCallback := false
	h.Show(Toast{
		Type:  "warn",
		Title: "拦截到异常进程",
		Desc:  "已暂停无人值守自动运行",
		Action: &ToastAction{
			Label: "撤销拦截",
			OnTapped: func() {
				calls++
				countInsideCallback = h.Count()
				cardGoneInsideCallback = len(h.entries) == 0
			},
		},
	})
	// 点击前先建立布局与渲染器。
	hr := cyToastTestLayout(t, h, fyne.NewSize(1920, 1080))
	entry := h.entries[0]
	cr := cyToastTestCardRenderer(t, entry.card)
	cr.Layout(entry.card.Size())
	if cr.actionBtn == nil {
		t.Fatalf("actionBtn = nil, want non-nil")
	}

	cr.actionBtn.Tapped(&fyne.PointEvent{})
	if calls != 1 {
		t.Fatalf("OnTapped calls = %d, want 1", calls)
	}
	if countInsideCallback != 0 {
		t.Errorf("Count() inside OnTapped = %d, want 0 (card must be removed before callback)", countInsideCallback)
	}
	if !cardGoneInsideCallback {
		t.Errorf("card still present when OnTapped ran, want removed first")
	}
	if h.Count() != 0 {
		t.Errorf("Count() after action = %d, want 0", h.Count())
	}
	if len(hr.Objects()) != 0 {
		t.Errorf("host objects after action = %d, want 0", len(hr.Objects()))
	}
	if s.activeTimers() != 0 {
		t.Errorf("active timers after action = %d, want 0", s.activeTimers())
	}

	// 原定时器到期后不得再触发回调。
	s.advance(10000 * time.Millisecond)
	if calls != 1 {
		t.Errorf("OnTapped calls after timer expiry = %d, want 1", calls)
	}
	if h.Count() != 0 {
		t.Errorf("Count() after timer expiry = %d, want 0", h.Count())
	}
}

// ---------------- TC-C35-05 ----------------

func TestCyToastHost_TC_C35_05(t *testing.T) {
	test.NewTempApp(t)
	h, s := cyToastTestNewHost(t, CyToastHostOptions{})

	h.Show(Toast{Type: "info", Title: "第一条"})
	h.Show(Toast{Type: "info", Title: "第二条", Duration: 1500})
	h.Show(Toast{Type: "info", Title: "第三条"})
	if h.Count() != 3 {
		t.Fatalf("Count() = %d, want 3", h.Count())
	}
	hr := cyToastTestLayout(t, h, fyne.NewSize(1920, 1080))
	first, second, third := h.entries[0], h.entries[1], h.entries[2]
	secondCard := second.card
	cr := cyToastTestCardRenderer(t, secondCard)
	cr.Layout(secondCard.Size())

	cr.closeBtn.Tapped(&fyne.PointEvent{})
	if h.Count() != 2 {
		t.Fatalf("Count() after close = %d, want 2", h.Count())
	}
	if len(h.entries) != 2 || h.entries[0] != first || h.entries[1] != third {
		t.Fatalf("remaining entries order = %v, want first,third", cyToastTestEntryTitles(h.entries))
	}
	if !second.removed {
		t.Errorf("closed entry removed flag = false, want true")
	}
	if len(hr.Objects()) != 2 || hr.Objects()[0] != first.card || hr.Objects()[1] != third.card {
		t.Errorf("host objects after close = %d, want first,third cards", len(hr.Objects()))
	}

	// 被关闭条目的 1500ms 定时器到期不应影响其余两条。
	s.advance(1499 * time.Millisecond)
	if h.Count() != 2 {
		t.Fatalf("Count() after 1499ms = %d, want 2", h.Count())
	}
	s.advance(1 * time.Millisecond)
	if h.Count() != 2 {
		t.Fatalf("Count() after 1500ms (closed timer due) = %d, want 2", h.Count())
	}
	if len(h.entries) != 2 || h.entries[0] != first || h.entries[1] != third {
		t.Fatalf("remaining entries after closed timer = %v, want first,third", cyToastTestEntryTitles(h.entries))
	}

	// 其余两条在 3800ms 到期。
	s.advance(2300 * time.Millisecond)
	if h.Count() != 0 {
		t.Fatalf("Count() after 3800ms = %d, want 0", h.Count())
	}
}

func cyToastTestEntryTitles(entries []*cyToastEntry) []string {
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.data.Title
	}
	return out
}

// ---------------- TC-C35-06 ----------------

func TestCyToastHost_TC_C35_06(t *testing.T) {
	test.NewTempApp(t)
	h, s := cyToastTestNewHost(t, CyToastHostOptions{MaxVisible: 3})

	shown := make([]*cyToast, 0, 5)
	for i := 1; i <= 5; i++ {
		h.Show(Toast{Type: "info", Title: "提示"})
		if got := h.Count(); got != cyToastTestMinInt(i, 3) {
			t.Fatalf("after Show #%d Count() = %d, want %d", i, got, cyToastTestMinInt(i, 3))
		}
		shown = append(shown, h.entries[len(h.entries)-1].card)
	}
	if h.Count() != 3 {
		t.Fatalf("Count() = %d, want 3", h.Count())
	}
	if len(h.entries) != 3 {
		t.Fatalf("entries len = %d, want 3", len(h.entries))
	}
	for i, want := range []*cyToast{shown[2], shown[3], shown[4]} {
		if h.entries[i].card != want {
			t.Errorf("entries[%d] card mismatch, want newest order [3,4,5]", i)
		}
	}
	// 最早两条被移除：从其卡片已不再被宿主渲染器持有可判定；仅最新 3 条定时器仍活跃。
	hr := cyToastTestLayout(t, h, fyne.NewSize(1920, 1080))
	objs := hr.Objects()
	if len(objs) != 3 {
		t.Fatalf("host objects = %d, want 3", len(objs))
	}
	for i, want := range []*cyToast{shown[2], shown[3], shown[4]} {
		if objs[i] != want {
			t.Errorf("host object[%d] mismatch, want [3,4,5]", i)
		}
	}
	// 自上而下为加入顺序：Y 严格递增，间距为 Gap。
	for i := 1; i < len(objs); i++ {
		prev := objs[i-1]
		got := objs[i]
		wantY := prev.Position().Y + prev.Size().Height + 10
		cyToastTestApprox(t, "stacked card y", got.Position().Y, wantY)
		if got.Position().Y <= prev.Position().Y {
			t.Errorf("card order y not increasing: %v then %v", prev.Position().Y, got.Position().Y)
		}
	}

	// 未被移除的 3 条在 3800ms 到期后全部移除。
	s.advance(3800 * time.Millisecond)
	if h.Count() != 0 {
		t.Fatalf("Count() after 3800ms = %d, want 0", h.Count())
	}
	if s.activeTimers() != 0 {
		t.Errorf("active timers after expiry = %d, want 0", s.activeTimers())
	}
}

func cyToastTestMinInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ---------------- TC-C35-07 ----------------

func TestCyToastHost_TC_C35_07(t *testing.T) {
	test.NewTempApp(t)
	h, s := cyToastTestNewHost(t, CyToastHostOptions{})

	h.Show(Toast{Type: "info", Title: "限时提示", Duration: 1500})
	if got := h.entries[0].duration; got != 1500 {
		t.Fatalf("duration = %d, want 1500", got)
	}
	if got := s.lastAt(t); got != 1500*time.Millisecond {
		t.Fatalf("timer at = %v, want 1500ms", got)
	}
	s.advance(1499 * time.Millisecond)
	if h.Count() != 1 {
		t.Fatalf("Count() after 1499ms = %d, want 1", h.Count())
	}
	s.advance(1 * time.Millisecond)
	if h.Count() != 0 {
		t.Fatalf("Count() after 1500ms = %d, want 0", h.Count())
	}

	// Duration 同时覆盖带操作 Toast 的 6000ms 默认值。
	h.Show(Toast{
		Type:     "warn",
		Title:    "带操作限时",
		Action:   &ToastAction{Label: "撤销拦截"},
		Duration: 1500,
	})
	if got := h.entries[0].duration; got != 1500 {
		t.Fatalf("action toast override duration = %d, want 1500", got)
	}
	if got := s.lastAt(t); got != 3000*time.Millisecond {
		t.Fatalf("action timer at = %v, want 3000ms", got)
	}
	s.advance(1500 * time.Millisecond)
	if h.Count() != 0 {
		t.Fatalf("Count() after action override 1500ms = %d, want 0", h.Count())
	}
}

// ---------------- TC-C35-08 ----------------

func TestCyToastHost_TC_C35_08(t *testing.T) {
	test.NewTempApp(t)
	const desc = "共 {b}3{/b} 项，单号 {code}PT-2421{/code}{br}已拦截"
	forbid := []string{"{b}", "{/b}", "{code}", "{/code}", "{br}"}

	for _, size := range cyToastTestFixedSize() {
		size := size
		t.Run(cyToastSizeLabel(size), func(t *testing.T) {
			h, _ := cyToastTestNewHost(t, CyToastHostOptions{})
			h.Show(Toast{Type: "info", Title: "规则命中", Desc: desc})
			cyToastTestLayout(t, h, size)
			card := h.entries[0].card
			cr := cyToastTestCardRenderer(t, card)
			cr.Layout(card.Size())

			if len(cr.descLines) != 2 {
				t.Fatalf("desc lines = %d, want 2 (first logical line + {br} line); lines=%v", len(cr.descLines), cyToastTestDescLines(cr.descLines))
			}
			for i, line := range cr.descLines {
				lineText := cyToastTestLineRuns(line)
				for _, mark := range forbid {
					if strings.Contains(lineText, mark) {
						t.Errorf("desc line %d contains literal markup %q: %q", i, mark, lineText)
					}
				}
			}
			if got := cyToastTestLineRuns(cr.descLines[1]); got != "已拦截" {
				t.Errorf("second line = %q, want 已拦截", got)
			}
			// 所有渲染文本不得包含字面标记。
			if len(cr.descTexts) != len(cr.descLayout) {
				t.Fatalf("descTexts = %d, descLayout = %d, want equal", len(cr.descTexts), len(cr.descLayout))
			}
			foundBold3 := false
			foundCode := false
			foundSecond := false
			var yFirst, ySecond float32 = -1, -1
			for idx, frag := range cr.descLayout {
				txt := cr.descTexts[idx]
				if txt.Text != frag.text {
					t.Errorf("descTexts[%d].Text = %q, want %q", idx, txt.Text, frag.text)
				}
				for _, mark := range forbid {
					if strings.Contains(txt.Text, mark) {
						t.Errorf("descTexts[%d] contains literal markup %q: %q", idx, mark, txt.Text)
					}
				}
				if txt.TextSize != 12.5 {
					t.Errorf("descTexts[%d].TextSize = %v, want 12.5", idx, txt.TextSize)
				}
				cyToastTestAssertColor(t, "desc color", txt.Color, TokenColor(Text2))
				switch frag.text {
				case "3":
					foundBold3 = true
					if !frag.bold || frag.code {
						t.Errorf("fragment 3 flags bold=%v code=%v, want bold only", frag.bold, frag.code)
					}
					if !txt.TextStyle.Bold || txt.TextStyle.Monospace {
						t.Errorf("descTexts[%d] style bold=%v mono=%v, want bold only", idx, txt.TextStyle.Bold, txt.TextStyle.Monospace)
					}
				case "PT-2421":
					foundCode = true
					if !frag.code || frag.bold {
						t.Errorf("fragment PT-2421 flags bold=%v code=%v, want code only", frag.bold, frag.code)
					}
					if !txt.TextStyle.Monospace || txt.TextStyle.Bold {
						t.Errorf("descTexts[%d] style bold=%v mono=%v, want mono only", idx, txt.TextStyle.Bold, txt.TextStyle.Monospace)
					}
				case "已拦截":
					foundSecond = true
					ySecond = txt.Position().Y
					if frag.bold || frag.code || txt.TextStyle.Bold || txt.TextStyle.Monospace {
						t.Errorf("已拦截 style = bold:%v code:%v, want plain", frag.bold, frag.code)
					}
				}
				if strings.ContainsAny(frag.text, "共项") {
					if yFirst < 0 {
						yFirst = txt.Position().Y
					}
				}
			}
			if !foundBold3 {
				t.Errorf("bold fragment {b}3{/b} not rendered as bold run")
			}
			if !foundCode {
				t.Errorf("code fragment {code}PT-2421{/code} not rendered as monospace run")
			}
			if !foundSecond {
				t.Errorf("second line fragment 已拦截 not rendered")
			}
			if yFirst < 0 || ySecond < 0 {
				t.Fatalf("missing line y positions: first=%v second=%v", yFirst, ySecond)
			}
			cyToastTestApprox(t, "second line y", ySecond, yFirst+cr.descLineH)
			if ySecond <= yFirst {
				t.Errorf("second line y = %v, want > first line y = %v", ySecond, yFirst)
			}
		})
	}
}

func cyToastTestDescLines(lines [][]cyRichRun) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = cyToastTestLineRuns(l)
	}
	return out
}

// ---------------- TC-C35-09 ----------------

func TestCyToastHost_TC_C35_09(t *testing.T) {
	test.NewTempApp(t)
	for _, size := range cyToastTestFixedSize() {
		size := size
		t.Run(cyToastSizeLabel(size), func(t *testing.T) {
			h, _ := cyToastTestNewHost(t, CyToastHostOptions{Top: 88, Right: 18, Gap: 10})
			for i := 0; i < 5; i++ {
				h.Show(Toast{Type: "info", Title: "布局提示"})
			}
			if h.Count() != 5 {
				t.Fatalf("Count() = %d, want 5", h.Count())
			}
			hr := cyToastTestLayout(t, h, size)
			objs := hr.Objects()
			if len(objs) != 5 {
				t.Fatalf("host objects = %d, want 5", len(objs))
			}
			wantX := size.Width - 18 - 340
			prevBottom := float32(0)
			for i, o := range objs {
				card, ok := o.(*cyToast)
				if !ok {
					t.Fatalf("object[%d] = %T, want *cyToast", i, o)
				}
				cyToastTestApprox(t, "card width", card.Size().Width, 340)
				cyToastTestApprox(t, "card x", card.Position().X, wantX)
				if i == 0 {
					cyToastTestApprox(t, "first card y", card.Position().Y, 88)
				} else {
					cyToastTestApprox(t, "card gap", card.Position().Y-prevBottom, 10)
				}
				prevBottom = card.Position().Y + card.Size().Height
				if card.Position().X < 0 || card.Position().Y < 0 {
					t.Errorf("card[%d] position = %v, want inside view", i, card.Position())
				}
				if card.Position().X+card.Size().Width > size.Width+0.01 {
					t.Errorf("card[%d] right edge = %v > view width %v", i, card.Position().X+card.Size().Width, size.Width)
				}
			}
			// 卡片主体吞掉自身点击（不穿透到下层）。
			first, ok := objs[0].(*cyToast)
			if !ok {
				t.Fatalf("object[0] = %T, want *cyToast", objs[0])
			}
			tapper, ok := any(first).(fyne.Tappable)
			if !ok {
				t.Fatalf("*cyToast does not implement fyne.Tappable")
			}
			tapper.Tapped(&fyne.PointEvent{})
			if h.Count() != 5 {
				t.Errorf("tapping card body changed Count() to %d, want 5", h.Count())
			}
			// 宿主本身不拦截触摸；且不存在覆盖非卡片区域的宿主对象。
			if _, ok := any(h.View()).(fyne.Tappable); ok {
				t.Errorf("host view implements fyne.Tappable, want non-interactive host surface")
			}
			if _, ok := any(h).(fyne.Tappable); ok {
				t.Errorf("CyToastHost implements fyne.Tappable, want non-interactive")
			}
			if _, ok := any(h.View()).(fyne.DoubleTappable); ok {
				t.Errorf("host view implements fyne.DoubleTappable, want non-interactive host surface")
			}
			for _, o := range objs {
				if _, ok := o.(*canvas.Rectangle); ok {
					t.Errorf("host renderer exposes raw background rectangle %T; want cards only", o)
				}
			}
			// 非卡片区域样点：左侧 (100,100) 不落在任何卡片矩形内。
			probe := fyne.NewPos(100, 100)
			for i, o := range objs {
				p := o.Position()
				s := o.Size()
				if probe.X >= p.X && probe.X <= p.X+s.Width && probe.Y >= p.Y && probe.Y <= p.Y+s.Height {
					t.Errorf("probe point %v lies inside card[%d] rect pos=%v size=%v; test point invalid", probe, i, p, s)
				}
			}
			if probe.X < 0 || probe.X > size.Width {
				t.Fatalf("probe x invalid for size %v", size)
			}
		})
	}
}

// ---------------- TC-C35-10 ----------------

func TestCyToastHost_TC_C35_10(t *testing.T) {
	test.NewTempApp(t)
	h, s := cyToastTestNewHost(t, CyToastHostOptions{})

	actionCalls := 0
	h.Show(Toast{Type: "info", Title: "普通提示"})
	h.Show(Toast{Type: "warn", Title: "带操作提示", Action: &ToastAction{Label: "撤销拦截", OnTapped: func() { actionCalls++ }}})
	if h.Count() != 2 {
		t.Fatalf("Count() = %d, want 2", h.Count())
	}
	hr := cyToastTestLayout(t, h, fyne.NewSize(1920, 1080))
	if len(hr.Objects()) != 2 {
		t.Fatalf("host objects = %d, want 2", len(hr.Objects()))
	}
	if s.activeTimers() != 2 {
		t.Fatalf("active timers = %d, want 2", s.activeTimers())
	}

	h.Clear()
	if h.Count() != 0 {
		t.Fatalf("Count() after Clear = %d, want 0", h.Count())
	}
	if len(h.entries) != 0 {
		t.Errorf("entries len after Clear = %d, want 0", len(h.entries))
	}
	if len(hr.Objects()) != 0 {
		t.Errorf("host objects after Clear = %d, want 0", len(hr.Objects()))
	}
	if s.activeTimers() != 0 {
		t.Errorf("active timers after Clear = %d, want 0", s.activeTimers())
	}

	// 原定时器到期后无异常、无回调、无计数回弹。
	s.advance(20000 * time.Millisecond)
	if h.Count() != 0 {
		t.Errorf("Count() after timers due = %d, want 0", h.Count())
	}
	if len(hr.Objects()) != 0 {
		t.Errorf("host objects after timers due = %d, want 0", len(hr.Objects()))
	}
	if actionCalls != 0 {
		t.Errorf("action callback called %d times after Clear, want 0", actionCalls)
	}
	// 空态 Clear 幂等。
	h.Clear()
	if h.Count() != 0 {
		t.Errorf("Count() after second Clear = %d, want 0", h.Count())
	}
}

// ---------------- TC-C35-11 ----------------

func TestCyToastHost_TC_C35_11(t *testing.T) {
	test.NewTempApp(t)
	h, _ := cyToastTestNewHost(t, CyToastHostOptions{Width: 200, Gap: 50, MaxVisible: 0})

	if h.cfg.width != 300 {
		t.Errorf("Width clamp = %v, want 300", h.cfg.width)
	}
	if h.cfg.gap != 14 {
		t.Errorf("Gap clamp = %v, want 14", h.cfg.gap)
	}
	if h.cfg.maxVisible != 1 {
		t.Errorf("MaxVisible clamp = %d, want 1", h.cfg.maxVisible)
	}
	if h.cfg.top != 88 || h.cfg.right != 18 {
		t.Errorf("Top/Right = %v/%v, want defaults 88/18", h.cfg.top, h.cfg.right)
	}
	if h.cfg.defaultDuration != 3800 || h.cfg.actionDuration != 6000 {
		t.Errorf("durations = %d/%d, want 3800/6000", h.cfg.defaultDuration, h.cfg.actionDuration)
	}
	// Width=300 生效且 MaxVisible=1 使第二条顶掉第一条。
	h.Show(Toast{Type: "info", Title: "第一条"})
	h.Show(Toast{Type: "info", Title: "第二条"})
	if h.Count() != 1 {
		t.Fatalf("Count() = %d, want 1 (MaxVisible clamped to 1)", h.Count())
	}
	if h.entries[0].data.Title != "第二条" {
		t.Errorf("remaining title = %q, want 第二条", h.entries[0].data.Title)
	}
	hr := cyToastTestLayout(t, h, fyne.NewSize(1920, 1080))
	if len(hr.Objects()) != 1 {
		t.Fatalf("host objects = %d, want 1", len(hr.Objects()))
	}
	cyToastTestApprox(t, "clamped width", hr.Objects()[0].Size().Width, 300)
	cyToastTestApprox(t, "x with clamped width", hr.Objects()[0].Position().X, 1920-18-300)

	// Gap=14 生效：两条卡片纵向间距为 14（MaxVisible 显式 2 不钳制）。
	h2, _ := cyToastTestNewHost(t, CyToastHostOptions{Gap: 50, MaxVisible: 2})
	h2.Show(Toast{Type: "info", Title: "甲"})
	h2.Show(Toast{Type: "info", Title: "乙"})
	hr2 := cyToastTestLayout(t, h2, fyne.NewSize(1920, 1080))
	objs := hr2.Objects()
	if len(objs) != 2 {
		t.Fatalf("host2 objects = %d, want 2", len(objs))
	}
	cyToastTestApprox(t, "gap clamp 14", objs[1].Position().Y-(objs[0].Position().Y+objs[0].Size().Height), 14)
}

// ---------------- 补充：类型映射、Dismiss、选项边界 ----------------

func TestCyToastHost_Extra_TypeMappingAndBounds(t *testing.T) {
	test.NewTempApp(t)

	cases := []struct {
		typ      string
		wantIcon string
		wantTone Token
	}{
		{"success", "check", StatusDone},
		{"error", "alert", StatusBlocked},
		{"warn", "alert", StatusPriority},
		{"info", "info", Primary},
		{"", "info", Primary},
		{"unknown-type", "info", Primary},
	}
	for _, tc := range cases {
		h, _ := cyToastTestNewHost(t, CyToastHostOptions{})
		h.Show(Toast{Type: tc.typ, Title: "类型测试"})
		cyToastTestLayout(t, h, fyne.NewSize(1920, 1080))
		card := h.entries[0].card
		cr := cyToastTestCardRenderer(t, card)
		cr.Layout(card.Size())
		if cr.icon.name != tc.wantIcon {
			t.Errorf("type %q icon = %q, want %q", tc.typ, cr.icon.name, tc.wantIcon)
		}
		cyToastTestAssertColor(t, "type "+tc.typ+" icon", cr.icon.color, TokenColor(tc.wantTone))
		cyToastTestAssertColor(t, "type "+tc.typ+" stripe", cr.stripe.FillColor, TokenColor(tc.wantTone))
		if entry := h.entries[0]; entry.data.Type != cyToastTestNormalizeType(tc.typ) {
			t.Errorf("normalized Type = %q, want %q", entry.data.Type, cyToastTestNormalizeType(tc.typ))
		}
	}

	// 上界钳制与 Top/Right 负值按 0。
	h := NewCyToastHost(CyToastHostOptions{
		Width: 9999, Top: -5, Right: -1, Gap: 1,
		DefaultDuration: 100, ActionDuration: 99999, MaxVisible: 20,
	})
	if h.cfg.width != 400 {
		t.Errorf("Width upper clamp = %v, want 400", h.cfg.width)
	}
	if h.cfg.top != 0 || h.cfg.right != 0 {
		t.Errorf("Top/Right negative = %v/%v, want 0/0", h.cfg.top, h.cfg.right)
	}
	if h.cfg.gap != 6 {
		t.Errorf("Gap lower clamp = %v, want 6", h.cfg.gap)
	}
	if h.cfg.defaultDuration != 1500 {
		t.Errorf("DefaultDuration lower clamp = %d, want 1500", h.cfg.defaultDuration)
	}
	if h.cfg.actionDuration != 15000 {
		t.Errorf("ActionDuration upper clamp = %d, want 15000", h.cfg.actionDuration)
	}
	if h.cfg.maxVisible != 8 {
		t.Errorf("MaxVisible upper clamp = %d, want 8", h.cfg.maxVisible)
	}
}

func cyToastTestNormalizeType(typ string) string {
	switch typ {
	case "success", "error", "warn", "info":
		return typ
	default:
		return "info"
	}
}

func TestCyToastHost_Extra_DismissAndNilSafety(t *testing.T) {
	test.NewTempApp(t)
	h, s := cyToastTestNewHost(t, CyToastHostOptions{})

	// 显式 ID 原样保留；重复 ID 一并 Dismiss。
	h.Show(Toast{Type: "info", Title: "重复甲", ID: "dup"})
	h.Show(Toast{Type: "info", Title: "保留", ID: "keep"})
	h.Show(Toast{Type: "info", Title: "重复乙", ID: "dup-2"})
	if h.entries[0].data.ID != "dup" || h.entries[1].data.ID != "keep" {
		t.Fatalf("explicit IDs = %q/%q, want dup/keep", h.entries[0].data.ID, h.entries[1].data.ID)
	}
	if h.Count() != 3 {
		t.Fatalf("Count() = %d, want 3", h.Count())
	}
	h.Dismiss("missing")
	if h.Count() != 3 {
		t.Errorf("Count() after dismissing missing ID = %d, want 3", h.Count())
	}
	h.Dismiss("dup")
	if h.Count() != 2 {
		t.Errorf("Count() after Dismiss(dup) = %d, want 2", h.Count())
	}
	if h.entries[0].data.ID != "keep" || h.entries[1].data.ID != "dup-2" {
		t.Errorf("remaining IDs = %q/%q, want keep/dup-2", h.entries[0].data.ID, h.entries[1].data.ID)
	}
	if s.activeTimers() != 2 {
		t.Errorf("active timers after Dismiss = %d, want 2", s.activeTimers())
	}
	s.advance(3800 * time.Millisecond)
	if h.Count() != 0 {
		t.Errorf("Count() after expiry = %d, want 0", h.Count())
	}

	// 重复显式 ID 一并移除。
	h.Show(Toast{Type: "info", Title: "重复一", ID: "same"})
	h.Show(Toast{Type: "info", Title: "重复二", ID: "same"})
	if h.Count() != 2 {
		t.Fatalf("duplicate ID Count() = %d, want 2", h.Count())
	}
	h.Dismiss("same")
	if h.Count() != 0 {
		t.Errorf("Count() after Dismiss(same) = %d, want 0", h.Count())
	}
	if s.activeTimers() != 0 {
		t.Errorf("active timers after duplicate Dismiss = %d, want 0", s.activeTimers())
	}

	// nil 回调 / 空字段不 panic。
	h.Show(Toast{})
	if h.Count() != 1 {
		t.Fatalf("empty Toast Count() = %d, want 1", h.Count())
	}
	cyToastTestLayout(t, h, fyne.NewSize(1366, 768))
	card := h.entries[0].card
	cr := cyToastTestCardRenderer(t, card)
	cr.Layout(card.Size())
	cr.closeBtn.Tapped(&fyne.PointEvent{})
	if h.Count() != 0 {
		t.Errorf("Count() after closing empty Toast = %d, want 0", h.Count())
	}

	// nil 接收者安全。
	var nilHost *CyToastHost
	nilHost.Show(Toast{Title: "x"})
	nilHost.Dismiss("x")
	nilHost.Clear()
	if got := nilHost.Count(); got != 0 {
		t.Errorf("nil host Count() = %d, want 0", got)
	}
	if nilHost.View() != nil {
		t.Errorf("nil host View() != nil")
	}
}
