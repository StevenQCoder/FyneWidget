package ui

import (
	"bytes"
	"image/color"
	"log"
	"math"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
)

// B03 测试辅助（均为 b03 前缀，避免与同包其它测试文件冲突）。

func b03TestBox(w, h float32) fyne.CanvasObject {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(w, h))
	return r
}

func b03TestCard(title, subtitle string, bodyW, bodyH float32, emphasized bool) *CyCard {
	return NewCyCard(CyCardOptions{
		Icon:       "activity",
		Title:      title,
		Subtitle:   subtitle,
		Body:       b03TestBox(bodyW, bodyH),
		Emphasized: emphasized,
		Scrollable: false,
	})
}

func b03TestLayout(view *B03TasksView, w, h float32) {
	_ = test.WidgetRenderer(view)
	view.Resize(fyne.NewSize(w, h))
}

func b03TestClose(t *testing.T, name string, got, want float32) {
	t.Helper()
	if math.Abs(float64(got-want)) > 0.5 {
		t.Errorf("%s = %.2f, want %.2f (±0.5)", name, got, want)
	}
}

func b03TestCaptureLog() (*bytes.Buffer, func()) {
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	return &buf, func() { log.SetOutput(prev) }
}

func b03TestAllCards(emphQueue bool) (current, received, queue, stats, history *CyCard) {
	current = b03TestCard("当前正在执行", "设备实时处理 · 自动推进", 300, 120, false)
	received = b03TestCard("已接收发货任务", "接口拉取 · 自动生成打印任务", 300, 180, false)
	queue = b03TestCard("即将执行的打印队列", "触摸行内按钮即可「优先」或「拦截」", 360, 360, emphQueue)
	stats = b03TestCard("统计信息", "发货 / 打印中 / 待打印 / 已打印", 280, 60, false)
	history = b03TestCard("已完成 / 已拦截", "「重新打印」移回队列", 300, 180, false)
	return
}

// TC-B03-01：Wide（1920×1080）三列 .92:1.5:.92、Gap 12；左列两行首行 256，
// 中列队列卡满高，右列行 0 按内容（auto）、行 1 占满剩余；A 与 D 顶对齐。
func TestB03TasksView_TC_B03_01_LayoutWide1920(t *testing.T) {
	test.NewTempApp(t)

	current, received, queue, stats, history := b03TestAllCards(true)
	view := NewB03TasksView(B03TasksOptions{
		CurrentCard:  current,
		ReceivedCard: received,
		QueueCard:    queue,
		StatsCard:    stats,
		HistoryCard:  history,
	})
	const w, h = float32(1892), float32(900)
	b03TestLayout(view, w, h)

	gap := float32(12)
	availW := w - 2*gap
	wantLeft := availW * 0.92 / 3.34
	wantMid := availW * 1.5 / 3.34
	wantRight := availW * 0.92 / 3.34

	if view.root == nil || view.leftCol == nil || view.rightCol == nil {
		t.Fatal("view internal grids must be initialized")
	}
	if view.queueCard != queue || view.currentCard != current || view.receivedCard != received ||
		view.statsCard != stats || view.historyCard != history {
		t.Fatal("view must retain the 5 injected card pointers")
	}
	if !queue.emphasized {
		t.Error("QueueCard must stay emphasized (only emphasized card)")
	}

	// 根网格列宽、位置与行高。
	b03TestClose(t, "left col width", view.leftCol.Size().Width, wantLeft)
	b03TestClose(t, "queue card width", queue.Size().Width, wantMid)
	b03TestClose(t, "right col width", view.rightCol.Size().Width, wantRight)
	b03TestClose(t, "left col x", view.leftCol.Position().X, 0)
	b03TestClose(t, "queue card x", queue.Position().X, wantLeft+gap)
	b03TestClose(t, "right col x", view.rightCol.Position().X, wantLeft+gap+wantMid+gap)
	b03TestClose(t, "queue card y", queue.Position().Y, 0)
	b03TestClose(t, "queue card height", queue.Size().Height, h)
	b03TestClose(t, "left col height", view.leftCol.Size().Height, h)
	b03TestClose(t, "right col height", view.rightCol.Size().Height, h)

	// 左列：Fixed 256 + Weight 1，Gap 12。
	b03TestClose(t, "current card y", current.Position().Y, 0)
	b03TestClose(t, "current card height", current.Size().Height, 256)
	b03TestClose(t, "current card width", current.Size().Width, wantLeft)
	b03TestClose(t, "received card y", received.Position().Y, 256+gap)
	b03TestClose(t, "received card height", received.Size().Height, h-256-gap)
	b03TestClose(t, "received card width", received.Size().Width, wantLeft)

	// 右列：行 0 auto（按内容），行 1 占满剩余。
	statsMinH := stats.MinSize().Height
	b03TestClose(t, "stats card y", stats.Position().Y, 0)
	b03TestClose(t, "stats card height", stats.Size().Height, statsMinH)
	b03TestClose(t, "stats card width", stats.Size().Width, wantRight)
	b03TestClose(t, "history card y", history.Position().Y, statsMinH+gap)
	b03TestClose(t, "history card height", history.Size().Height, h-statsMinH-gap)
	b03TestClose(t, "history card width", history.Size().Width, wantRight)
	if history.Size().Height <= 0 {
		t.Fatalf("history card height = %.2f, want > 0", history.Size().Height)
	}

	// 左 1 与右 1 顶对齐；队列为唯一强调卡；网格根对象顺序 左→中→右。
	if current.Position().Y != stats.Position().Y || current.Position().Y != 0 {
		t.Errorf("first row cards must be top aligned: current.y=%v stats.y=%v", current.Position().Y, stats.Position().Y)
	}
	for name, c := range map[string]*CyCard{"current": current, "received": received, "stats": stats, "history": history} {
		if c.emphasized {
			t.Errorf("%s card must not be emphasized", name)
		}
	}
	if len(view.root.objects) != 3 ||
		view.root.objects[0] != view.leftCol || view.root.objects[1] != queue || view.root.objects[2] != view.rightCol {
		t.Errorf("root objects order = %d entries, want [leftCol, queueCard, rightCol]", len(view.root.objects))
	}
}

// TC-B03-02：Compact（1366×768）Gap 9、左/右列首行 242；卡片完整展开、按钮常驻可见的布局前提成立。
func TestB03TasksView_TC_B03_02_LayoutCompact1366(t *testing.T) {
	test.NewTempApp(t)

	current, received, queue, stats, history := b03TestAllCards(true)
	view := NewB03TasksView(B03TasksOptions{
		CurrentCard:  current,
		ReceivedCard: received,
		QueueCard:    queue,
		StatsCard:    stats,
		HistoryCard:  history,
		Compact:      true,
	})
	const w, h = float32(1346), float32(600)
	b03TestLayout(view, w, h)

	gap := float32(9)
	availW := w - 2*gap
	wantLeft := availW * 0.92 / 3.34
	wantMid := availW * 1.5 / 3.34
	wantRight := availW * 0.92 / 3.34

	b03TestClose(t, "compact left col width", view.leftCol.Size().Width, wantLeft)
	b03TestClose(t, "compact queue card width", queue.Size().Width, wantMid)
	b03TestClose(t, "compact right col width", view.rightCol.Size().Width, wantRight)
	b03TestClose(t, "compact queue card x", queue.Position().X, wantLeft+gap)
	if view.leftCol.gap != gap || view.rightCol.gap != gap || view.root.gap != gap {
		t.Errorf("compact gap: root=%v left=%v right=%v, want %v", view.root.gap, view.leftCol.gap, view.rightCol.gap, gap)
	}

	b03TestClose(t, "compact current height", current.Size().Height, 242)
	b03TestClose(t, "compact current y", current.Position().Y, 0)
	b03TestClose(t, "compact received y", received.Position().Y, 242+gap)
	b03TestClose(t, "compact received height", received.Size().Height, h-242-gap)
	b03TestClose(t, "compact queue height", queue.Size().Height, h)

	statsMinH := stats.MinSize().Height
	b03TestClose(t, "compact stats y", stats.Position().Y, 0)
	b03TestClose(t, "compact stats height", stats.Size().Height, statsMinH)
	b03TestClose(t, "compact history y", history.Position().Y, statsMinH+gap)
	b03TestClose(t, "compact history height", history.Size().Height, h-statsMinH-gap)

	// 五张卡片均完成布局且可见（页面自身不引入整页滚动，PageScroll=false 由 C03 外壳设置）。
	for name, c := range map[string]*CyCard{
		"current": current, "received": received, "queue": queue, "stats": stats, "history": history,
	} {
		if c.Size().Width <= 0 || c.Size().Height <= 0 {
			t.Errorf("%s card size = %v, want non-zero", name, c.Size())
		}
		if !c.Visible() {
			t.Errorf("%s card should be visible", name)
		}
	}
}

// TC-B03-03：任一卡片为 nil 时构造与布局不 panic，对应单元留空，其余卡片照常排布并记录 [B03] 日志。
func TestB03TasksView_TC_B03_03_NilCards(t *testing.T) {
	type cardField struct {
		name string
		set  func(o *B03TasksOptions)
	}
	allCards := func() B03TasksOptions {
		current, received, queue, stats, history := b03TestAllCards(true)
		return B03TasksOptions{
			CurrentCard: current, ReceivedCard: received, QueueCard: queue, StatsCard: stats, HistoryCard: history,
		}
	}
	fields := []cardField{
		{"CurrentCard", func(o *B03TasksOptions) { o.CurrentCard = nil }},
		{"ReceivedCard", func(o *B03TasksOptions) { o.ReceivedCard = nil }},
		{"QueueCard", func(o *B03TasksOptions) { o.QueueCard = nil }},
		{"StatsCard", func(o *B03TasksOptions) { o.StatsCard = nil }},
		{"HistoryCard", func(o *B03TasksOptions) { o.HistoryCard = nil }},
	}

	for _, f := range fields {
		f := f
		t.Run(f.name+"_nil", func(t *testing.T) {
			test.NewTempApp(t)
			buf, restore := b03TestCaptureLog()
			defer restore()

			o := allCards()
			f.set(&o)
			view := NewB03TasksView(o)
			b03TestLayout(view, 1892, 900)

			logged := buf.String()
			if !strings.Contains(logged, "[B03]") || !strings.Contains(logged, f.name) {
				t.Errorf("expected [B03] nil log mentioning %s, got %q", f.name, logged)
			}
			// 其余非 nil 卡片仍应获得有效布局尺寸。
			for name, c := range map[string]*CyCard{
				"CurrentCard": o.CurrentCard, "ReceivedCard": o.ReceivedCard, "QueueCard": o.QueueCard,
				"StatsCard": o.StatsCard, "HistoryCard": o.HistoryCard,
			} {
				if c == nil {
					continue
				}
				if c.Size().Width <= 0 || c.Size().Height <= 0 {
					t.Errorf("remaining card %s size = %v, want non-zero", name, c.Size())
				}
			}
		})
	}

	t.Run("all_nil", func(t *testing.T) {
		test.NewTempApp(t)
		buf, restore := b03TestCaptureLog()
		defer restore()

		view := NewB03TasksView(B03TasksOptions{})
		b03TestLayout(view, 1892, 900)
		if got := strings.Count(buf.String(), "[B03]"); got != 5 {
			t.Errorf("all-nil log entries = %d, want 5; log=%q", got, buf.String())
		}
	})
}

// b03TestQueueCard 构造带 3 行队列数据的队列卡；首行「优先」按 DEMO 默认禁用。
// 返回卡片与每行的 (优先, 拦截) 按钮引用，供测试直接驱动子组件回调。
func b03TestQueueCard(onTap func(slot int)) (*CyCard, [][2]*CyButton, *CyDataTable) {
	const rowsN = 3
	columns := []TableColumn{
		{Key: "idx", Title: "顺序", Width: 44},
		{Key: "task", Title: "打印任务 / 客户名称", Weight: 1},
		{Key: "state", Title: "状态", Width: 64},
		{Key: "ops", Title: "操作", Width: 128, Align: "right"},
	}
	rows := make([]TableRow, 0, rowsN)
	btns := make([][2]*CyButton, 0, rowsN)
	for i := 0; i < rowsN; i++ {
		rowIdx := i
		priority := NewCyButton(CyButtonOptions{
			Text: "优先", Kind: "top", Size: "xs",
			Disabled: i == 0,
			OnTapped: func() {
				if onTap != nil {
					onTap(rowIdx * 2)
				}
			},
		})
		block := NewCyButton(CyButtonOptions{
			Text: "拦截", Kind: "block", Size: "xs",
			OnTapped: func() {
				if onTap != nil {
					onTap(rowIdx*2 + 1)
				}
			},
		})
		btns = append(btns, [2]*CyButton{priority, block})
		task := canvas.NewText("PT-242"+string(rune('1'+i)), TokenColor(Text))
		rows = append(rows, TableRow{
			ID: "PT-242" + string(rune('1'+i)),
			Cells: map[string]fyne.CanvasObject{
				"idx":   canvas.NewText(string(rune('1'+i)), TokenColor(Text)),
				"task":  task,
				"state": NewCyStatusTag("queued"),
				"ops":   container.NewHBox(priority, block),
			},
		})
	}
	table := NewCyDataTable(CyDataTableOptions{
		Columns:    columns,
		Rows:       rows,
		ShowHeader: true,
		Dense:      false,
	})
	card := NewCyCard(CyCardOptions{
		Icon:       "tasks",
		Title:      "即将执行的打印队列",
		Subtitle:   "触摸行内按钮即可「优先」或「拦截」",
		Emphasized: true,
		Body:       table,
		Scrollable: true,
	})
	return card, btns, table
}

// TC-B03-04：控制器将队列首行设为已有任务后，首行「优先」保持 Disabled、点击不触发；
// 其余行「优先」「拦截」及首行「拦截」可点。
func TestB03TasksView_TC_B03_04_QueueRowPriorityState(t *testing.T) {
	test.NewTempApp(t)

	calls := make([]int, 6)
	queue, btns, table := b03TestQueueCard(func(slot int) { calls[slot]++ })
	if table == nil || queue.body != table {
		t.Fatal("queue card body table must be retained")
	}
	current, received, _, stats, history := b03TestAllCards(true)
	view := NewB03TasksView(B03TasksOptions{
		CurrentCard: current, ReceivedCard: received, QueueCard: queue, StatsCard: stats, HistoryCard: history,
	})
	b03TestLayout(view, 1892, 900)

	if view.queueCard != queue {
		t.Fatal("view must keep injected QueueCard pointer (no rebuild)")
	}
	if !btns[0][0].disabled {
		t.Fatal("first row priority button must remain disabled")
	}
	// 首行「优先」：点击无效果。
	btns[0][0].Tapped(&fyne.PointEvent{})
	if calls[0] != 0 {
		t.Errorf("disabled first-row priority callbacks = %d, want 0", calls[0])
	}
	// 其余行优先 + 所有行拦截可点。
	for row := 0; row < 3; row++ {
		if row != 0 {
			btns[row][0].Tapped(&fyne.PointEvent{})
			if calls[row*2] != 1 {
				t.Errorf("row %d priority callbacks = %d, want 1", row, calls[row*2])
			}
		}
		btns[row][1].Tapped(&fyne.PointEvent{})
		if calls[row*2+1] != 1 {
			t.Errorf("row %d block callbacks = %d, want 1", row, calls[row*2+1])
		}
	}
	// 禁用态不因视图布局/刷新被改写。
	view.Refresh()
	if !btns[0][0].disabled {
		t.Error("view refresh must not clear first-row priority Disabled")
	}
}

// TC-B03-05：历史行 C20 重打按钮点击后由卡片内 C20 回调进入重打流程，B03 不拦截、不转发。
func TestB03TasksView_TC_B03_05_HistoryReprintButton(t *testing.T) {
	test.NewTempApp(t)

	calls := 0
	reprint := NewCyIconButton(CyIconButtonOptions{
		Icon:      "reprint",
		Kind:      "reprint",
		Size:      44,
		A11yLabel: "重新打印",
		OnTapped:  func() { calls++ },
	})
	table := NewCyDataTable(CyDataTableOptions{
		Columns: []TableColumn{
			{Key: "deliver", Title: "发货单号", Weight: 1.3},
			{Key: "time", Title: "打印时间", Width: 96},
			{Key: "state", Title: "状态", Width: 84},
			{Key: "ops", Title: "操作", Width: 52, Align: "right"},
		},
		Rows: []TableRow{{
			ID: "SH-1001",
			Cells: map[string]fyne.CanvasObject{
				"deliver": canvas.NewText("SH-1001", TokenColor(Text)),
				"time":    canvas.NewText("12:05:00", TokenColor(Text3)),
				"state":   NewCyStatusTag("printed"),
				"ops":     reprint,
			},
		}},
		ShowHeader: true,
		Dense:      true,
	})
	history := NewCyCard(CyCardOptions{
		Icon:       "clock",
		Title:      "已完成 / 已拦截",
		Subtitle:   "「重新打印」移回队列",
		Body:       table,
		Scrollable: true,
	})
	current, received, queue, stats, _ := b03TestAllCards(true)
	view := NewB03TasksView(B03TasksOptions{
		CurrentCard: current, ReceivedCard: received, QueueCard: queue, StatsCard: stats, HistoryCard: history,
	})
	b03TestLayout(view, 1892, 900)

	if calls != 0 {
		t.Fatalf("reprint callback must not fire before tap, got %d", calls)
	}
	reprint.Tapped(&fyne.PointEvent{})
	if calls != 1 {
		t.Fatalf("reprint callback count = %d, want 1 (B03 must not intercept or forward)", calls)
	}
	if view.historyCard != history || history.body != table {
		t.Error("history card and its table must be retained after tap")
	}
}

// TC-B03-06：5 卡标题/副标题与统计四格标题逐字一致，视图不修改卡片内容。
func TestB03TasksView_TC_B03_06_CardTitlesAndStatTiles(t *testing.T) {
	test.NewTempApp(t)

	current := b03TestCard("当前正在执行", "设备实时处理 · 自动推进", 300, 100, false)
	received := b03TestCard("已接收发货任务", "接口拉取 · 自动生成打印任务", 300, 100, false)
	queue := b03TestCard("即将执行的打印队列", "触摸行内按钮即可「优先」或「拦截」", 360, 200, true)
	history := b03TestCard("已完成 / 已拦截", "「重新打印」移回队列", 300, 100, false)

	tiles := []*CyStatTile{
		NewCyStatTile(CyStatTileOptions{Label: "发货", Value: "12", Tone: "slate", Icon: "box"}),
		NewCyStatTile(CyStatTileOptions{Label: "打印中", Value: "2", Tone: "blue", Icon: "printer"}),
		NewCyStatTile(CyStatTileOptions{Label: "待打印", Value: "5", Tone: "amber", Icon: "tasks"}),
		NewCyStatTile(CyStatTileOptions{Label: "已打印", Value: "9", Tone: "green", Icon: "check"}),
	}
	stats := NewCyCard(CyCardOptions{
		Icon:       "activity",
		Title:      "统计信息",
		Subtitle:   "发货 / 打印中 / 待打印 / 已打印",
		Body:       container.NewGridWithColumns(2, tiles[0], tiles[1], tiles[2], tiles[3]),
		Scrollable: false,
	})

	view := NewB03TasksView(B03TasksOptions{
		CurrentCard: current, ReceivedCard: received, QueueCard: queue, StatsCard: stats, HistoryCard: history,
	})
	b03TestLayout(view, 1892, 900)

	wantCards := []struct {
		name     string
		card     *CyCard
		title    string
		subtitle string
	}{
		{"CurrentCard", current, "当前正在执行", "设备实时处理 · 自动推进"},
		{"ReceivedCard", received, "已接收发货任务", "接口拉取 · 自动生成打印任务"},
		{"QueueCard", queue, "即将执行的打印队列", "触摸行内按钮即可「优先」或「拦截」"},
		{"StatsCard", stats, "统计信息", "发货 / 打印中 / 待打印 / 已打印"},
		{"HistoryCard", history, "已完成 / 已拦截", "「重新打印」移回队列"},
	}
	for _, wc := range wantCards {
		if wc.card.title != wc.title || wc.card.subtitle != wc.subtitle {
			t.Errorf("%s title/subtitle = %q/%q, want %q/%q",
				wc.name, wc.card.title, wc.card.subtitle, wc.title, wc.subtitle)
		}
		cr := test.WidgetRenderer(wc.card).(*cyCardRenderer)
		if cr.titleText.Text != wc.title {
			t.Errorf("%s rendered title = %q, want %q", wc.name, cr.titleText.Text, wc.title)
		}
		if cr.subtitleText.Text != wc.subtitle {
			t.Errorf("%s rendered subtitle = %q, want %q", wc.name, cr.subtitleText.Text, wc.subtitle)
		}
	}

	wantTileLabels := []string{"发货", "打印中", "待打印", "已打印"}
	for i, tile := range tiles {
		if tile.label != wantTileLabels[i] {
			t.Errorf("stat tile[%d] label = %q, want %q", i, tile.label, wantTileLabels[i])
		}
	}
}

// 断点细节：Medium/Compact 首行高与间距，以及动态 Resize 时行高/间距切换。
func TestB03TasksView_BreakpointRowsAndGap(t *testing.T) {
	cases := []struct {
		name    string
		width   float32
		height  float32
		compact bool
		wantGap float32
		wantTop float32
	}{
		{"wide_1501", 1501, 900, false, 12, 256},
		{"wide_1892", 1892, 900, false, 12, 256},
		{"medium_1500", 1500, 900, false, 12, 242},
		{"medium_1401", 1401, 900, false, 12, 242},
		{"compact_width_1400", 1400, 800, false, 9, 242},
		{"compact_option_at_wide", 1920, 900, true, 9, 242},
		{"compact_option_and_width", 1346, 600, true, 9, 242},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			current, received, queue, stats, history := b03TestAllCards(true)
			view := NewB03TasksView(B03TasksOptions{
				CurrentCard: current, ReceivedCard: received, QueueCard: queue, StatsCard: stats, HistoryCard: history,
				Compact: tc.compact,
			})
			b03TestLayout(view, tc.width, tc.height)
			if view.root.gap != tc.wantGap || view.leftCol.gap != tc.wantGap || view.rightCol.gap != tc.wantGap {
				t.Errorf("gap: root=%v left=%v right=%v, want %v", view.root.gap, view.leftCol.gap, view.rightCol.gap, tc.wantGap)
			}
			if current.Size().Height != tc.wantTop {
				t.Errorf("first row height = %v, want %v", current.Size().Height, tc.wantTop)
			}
			if received.Position().Y != tc.wantTop+tc.wantGap {
				t.Errorf("received y = %v, want %v", received.Position().Y, tc.wantTop+tc.wantGap)
			}
			if stats.Position().Y != 0 || current.Position().Y != 0 {
				t.Errorf("first row top must align at 0: current=%v stats=%v", current.Position().Y, stats.Position().Y)
			}
		})
	}

	t.Run("dynamic_resize_wide_to_compact", func(t *testing.T) {
		test.NewTempApp(t)
		current, received, queue, stats, history := b03TestAllCards(true)
		view := NewB03TasksView(B03TasksOptions{
			CurrentCard: current, ReceivedCard: received, QueueCard: queue, StatsCard: stats, HistoryCard: history,
		})
		b03TestLayout(view, 1892, 900)
		if view.root.gap != 12 || current.Size().Height != 256 {
			t.Fatalf("wide state: gap=%v top=%v, want 12/256", view.root.gap, current.Size().Height)
		}
		b03TestLayout(view, 1346, 600)
		if view.root.gap != 9 || view.leftCol.gap != 9 || view.rightCol.gap != 9 {
			t.Errorf("after compact resize: gap root=%v left=%v right=%v, want 9",
				view.root.gap, view.leftCol.gap, view.rightCol.gap)
		}
		if current.Size().Height != 242 {
			t.Errorf("after compact resize: first row height = %v, want 242", current.Size().Height)
		}
		if received.Position().Y != 242+9 {
			t.Errorf("after compact resize: received y = %v, want %v", received.Position().Y, 242+9)
		}
	})
}
