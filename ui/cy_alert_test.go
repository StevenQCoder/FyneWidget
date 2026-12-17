package ui

import (
	"bytes"
	"image/color"
	"log"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func cyAlertTestRenderer(t *testing.T, a *CyAlert) *cyAlertRenderer {
	t.Helper()
	wr := test.WidgetRenderer(a)
	r, ok := wr.(*cyAlertRenderer)
	if !ok {
		t.Fatalf("renderer = %T, want *cyAlertRenderer", wr)
	}
	return r
}

func cyAlertTestNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func cyAlertTestAssertColor(t *testing.T, name string, got color.Color, want color.Color) {
	t.Helper()
	if cyAlertTestNRGBA(got) != cyAlertTestNRGBA(want) {
		t.Errorf("%s color = %+v, want %+v", name, cyAlertTestNRGBA(got), cyAlertTestNRGBA(want))
	}
}

func cyAlertTestPlain(r *cyAlertRenderer) string {
	var b strings.Builder
	for _, t := range r.desc {
		b.WriteString(t.Text)
	}
	return b.String()
}

// TC-C15-01：地址未配置文案构造并布局 → warn 样式、标题/说明逐字一致、出现「前往参数配置」按钮。
func TestCyAlert_TC_C15_01(t *testing.T) {
	test.NewTempApp(t)
	const title = "任务地址未配置 · 已暂停同步"
	const desc = "页面加载前校验未通过：系统设置中尚未配置「打印任务数据获取接口」的任务地址。当前展示{b}本地演示数据{/b}，不拉取真实任务。"
	clicked := 0
	a := NewCyAlert(CyAlertOptions{
		Type:        "warn",
		Icon:        "alert",
		Title:       title,
		Description: desc,
		Actions: []AlertAction{{
			Label:    "前往参数配置",
			OnTapped: func() { clicked++ },
		}},
	})
	r := cyAlertTestRenderer(t, a)
	r.Layout(fyne.NewSize(900, 120))

	// 容器样式：warn 配色 + 1px 描边 + 圆角 9。
	cyAlertTestAssertColor(t, "bg", r.bg.FillColor, TokenColor(AlertWarnBg))
	cyAlertTestAssertColor(t, "border", r.bg.StrokeColor, TokenColor(AlertWarnBorder))
	if r.bg.StrokeWidth != 1 {
		t.Errorf("border width = %v, want 1", r.bg.StrokeWidth)
	}
	if r.bg.CornerRadius != 9 {
		t.Errorf("corner radius = %v, want 9", r.bg.CornerRadius)
	}
	if r.bg.Size().Width != 900 || r.bg.Size().Height != 120 {
		t.Errorf("bg size = %v, want 900x120", r.bg.Size())
	}
	// 图标 20、顶部对齐、warn 文字色。
	if r.icon.name != "alert" {
		t.Errorf("icon name = %q, want alert", r.icon.name)
	}
	if got := r.icon.MinSize(); got.Width != 20 || got.Height != 20 {
		t.Errorf("icon size = %v, want 20x20", got)
	}
	cyAlertTestAssertColor(t, "icon color", color.NRGBA(colorToNRGBA(r.icon.color)), TokenColor(AlertWarnText))
	if r.icon.Position().Y != 9 {
		t.Errorf("icon top y = %v, want 9", r.icon.Position().Y)
	}
	// 标题与说明逐字等于规格 §2.4.4 原文。
	if r.title.Text != title {
		t.Errorf("title = %q, want %q", r.title.Text, title)
	}
	if !r.title.TextStyle.Bold || r.title.TextSize != 14 {
		t.Errorf("title style bold=%v size=%v, want bold 14", r.title.TextStyle.Bold, r.title.TextSize)
	}
	cyAlertTestAssertColor(t, "title color", r.title.Color, TokenColor(AlertWarnText))
	wantPlain := "页面加载前校验未通过：系统设置中尚未配置「打印任务数据获取接口」的任务地址。当前展示本地演示数据，不拉取真实任务。"
	if got := cyAlertTestPlain(r); got != wantPlain {
		t.Errorf("description plain = %q, want %q", got, wantPlain)
	}
	if len(r.buttons) != 1 || r.buttons[0].label != "前往参数配置" {
		t.Fatalf("buttons = %d, want one 前往参数配置", len(r.buttons))
	}
	// 无关闭按钮：全部可点按钮仅此一个，且不存在「关闭」文案。
	for _, o := range r.Objects() {
		if tx, ok := o.(interface{ Textual() string }); ok && strings.Contains(tx.Textual(), "关闭") {
			t.Errorf("alert should not render close control: %q", tx.Textual())
		}
	}
	// 动作按钮：视觉高 38、热区 44、圆角 7、白 85% 底、1px 当前色描边、13px 粗。
	btn := r.buttons[0]
	br := test.WidgetRenderer(btn).(*cyAlertActionButtonRenderer)
	if btn.MinSize().Height != 44 {
		t.Errorf("action touch height = %v, want 44", btn.MinSize().Height)
	}
	if br.bg.Size().Height != 38 {
		t.Errorf("action visual height = %v, want 38", br.bg.Size().Height)
	}
	if br.bg.CornerRadius != 7 {
		t.Errorf("action radius = %v, want 7", br.bg.CornerRadius)
	}
	if a := cyAlertTestNRGBA(br.bg.FillColor).A; a != 0xd9 {
		t.Errorf("action bg alpha = %d, want 217 (85%%)", a)
	}
	cyAlertTestAssertColor(t, "action border", br.bg.StrokeColor, TokenColor(AlertWarnText))
	if br.bg.StrokeWidth != 1 {
		t.Errorf("action border width = %v, want 1", br.bg.StrokeWidth)
	}
	if br.text.Text != "前往参数配置" || br.text.TextSize != 13 || !br.text.TextStyle.Bold {
		t.Errorf("action text = %q size=%v bold=%v", br.text.Text, br.text.TextSize, br.text.TextStyle.Bold)
	}
	cyAlertTestAssertColor(t, "action text color", br.text.Color, TokenColor(AlertWarnText))
	if btn.Position().X+btn.Size().Width > 900-12+0.01 {
		t.Errorf("action right edge = %v, want <= 888", btn.Position().X+btn.Size().Width)
	}
	// 其它三态配色与默认图标。
	for _, tc := range []struct {
		typ        string
		bg, bd, tx color.Color
		icon       string
	}{
		{"error", TokenColor(AlertErrorBg), TokenColor(AlertErrorBorder), TokenColor(AlertErrorText), "alert"},
		{"ok", TokenColor(AlertOkBg), TokenColor(AlertOkBorder), TokenColor(AlertOkText), "check"},
		{"info", TokenColor(AlertInfoBg), TokenColor(AlertInfoBorder), TokenColor(AlertInfoText), "info"},
	} {
		other := NewCyAlert(CyAlertOptions{Type: tc.typ, Title: "T"})
		rr := cyAlertTestRenderer(t, other)
		rr.Layout(fyne.NewSize(400, 80))
		cyAlertTestAssertColor(t, tc.typ+".bg", rr.bg.FillColor, tc.bg)
		cyAlertTestAssertColor(t, tc.typ+".border", rr.bg.StrokeColor, tc.bd)
		cyAlertTestAssertColor(t, tc.typ+".title", rr.title.Color, tc.tx)
		if rr.icon.name != tc.icon {
			t.Errorf("%s default icon = %q, want %q", tc.typ, rr.icon.name, tc.icon)
		}
	}
}

func colorToNRGBA(c color.Color) color.NRGBA {
	return cyAlertTestNRGBA(c)
}

// TC-C15-02：Description 中 {b}、{code}、\n 生效，其它标记不解析。
func TestCyAlert_TC_C15_02(t *testing.T) {
	test.NewTempApp(t)
	desc := "当前展示{b}本地演示数据{/b}，地址 {code}http://192.168.1.100:8080/api/print/tasks{/code}\n第二行 <b>不解析</b> {i}保留{/i}"
	a := NewCyAlert(CyAlertOptions{Type: "warn", Title: "地址", Description: desc})
	r := cyAlertTestRenderer(t, a)
	r.Layout(fyne.NewSize(900, 160))

	var boldTexts, monoTexts, plainTexts []string
	for _, tx := range r.desc {
		if tx.TextStyle.Bold {
			boldTexts = append(boldTexts, tx.Text)
		}
		if tx.TextStyle.Monospace {
			monoTexts = append(monoTexts, tx.Text)
		}
		if !tx.TextStyle.Bold && !tx.TextStyle.Monospace {
			plainTexts = append(plainTexts, tx.Text)
		}
	}
	if len(boldTexts) != 1 || boldTexts[0] != "本地演示数据" {
		t.Errorf("bold runs = %v, want [本地演示数据]", boldTexts)
	}
	wantURL := "http://192.168.1.100:8080/api/print/tasks"
	if len(monoTexts) != 1 || monoTexts[0] != wantURL {
		t.Errorf("mono runs = %v, want [%s]", monoTexts, wantURL)
	}
	plain := strings.Join(plainTexts, "")
	if strings.Contains(plain, "{b}") || strings.Contains(plain, "{code}") || strings.Contains(plain, "{/code}") {
		t.Errorf("markers leaked into plain text: %q", plain)
	}
	if !strings.Contains(plain, "<b>不解析</b>") || !strings.Contains(plain, "{i}保留{/i}") {
		t.Errorf("unknown markup should be literal, got %q", plain)
	}
	// 换行：第二行 y 大于第一行 y。
	line2Found := false
	for _, tx := range r.desc {
		if strings.Contains(tx.Text, "<b>不解析</b>") {
			line2Found = true
			if tx.Position().Y <= r.title.Position().Y+14 {
				t.Errorf("second line y = %v should be below title/first line", tx.Position().Y)
			}
		}
	}
	if !line2Found {
		t.Error("second line text not rendered")
	}
}

// TC-C15-03：点击「前往参数配置」触发 OnTapped 一次；SetAlert 更新状态。
func TestCyAlert_TC_C15_03(t *testing.T) {
	test.NewTempApp(t)
	actions := 0
	a := NewCyAlert(CyAlertOptions{
		Type:  "warn",
		Title: "任务地址未配置 · 已暂停同步",
		Actions: []AlertAction{{
			Label: "前往参数配置",
			OnTapped: func() {
				actions++
			},
		}},
	})
	r := cyAlertTestRenderer(t, a)
	r.Layout(fyne.NewSize(900, 100))
	test.Tap(r.buttons[0])
	if actions != 1 {
		t.Fatalf("action OnTapped calls = %d, want 1", actions)
	}

	// SetAlert 替换全部字段并按新类型重绘。
	next := 0
	a.SetAlert(AlertData{
		Type:        "ok",
		Title:       "当前任务地址校验通过",
		Description: "任务地址：{code}http://192.168.1.100:8080{/code} · 打印任务页正常同步",
		Icon:        "check",
		Actions: []AlertAction{{
			Label:    "前往参数配置",
			OnTapped: func() { next++ },
		}},
	})
	r.Layout(fyne.NewSize(900, 100))
	cyAlertTestAssertColor(t, "setalert bg", r.bg.FillColor, TokenColor(AlertOkBg))
	cyAlertTestAssertColor(t, "setalert border", r.bg.StrokeColor, TokenColor(AlertOkBorder))
	if r.title.Text != "当前任务地址校验通过" {
		t.Errorf("title after SetAlert = %q", r.title.Text)
	}
	if r.icon.name != "check" {
		t.Errorf("icon after SetAlert = %q, want check", r.icon.name)
	}
	if !strings.Contains(cyAlertTestPlain(r), "http://192.168.1.100:8080") {
		t.Errorf("desc after SetAlert = %q", cyAlertTestPlain(r))
	}
	test.Tap(r.buttons[0])
	if actions != 1 || next != 1 {
		t.Errorf("after SetAlert tap: old=%d new=%d, want 1/1", actions, next)
	}

	// summary 变体：大图标 24、圆角 10、忽略动作按钮。
	sum := NewCyAlert(CyAlertOptions{Type: "warn", Title: "汇总", Description: "2 项异常", Summary: true, Actions: []AlertAction{{Label: "不应出现"}}})
	rs := cyAlertTestRenderer(t, sum)
	rs.Layout(fyne.NewSize(600, 80))
	if rs.icon.MinSize().Width != 24 {
		t.Errorf("summary icon = %v, want 24", rs.icon.MinSize().Width)
	}
	if rs.bg.CornerRadius != 10 {
		t.Errorf("summary radius = %v, want 10", rs.bg.CornerRadius)
	}
	if len(rs.buttons) != 0 {
		t.Errorf("summary buttons = %d, want 0", len(rs.buttons))
	}
	if rs.title.TextSize != 15 {
		t.Errorf("summary title size = %v, want 15", rs.title.TextSize)
	}
	if got := cyAlertTestNRGBA(rs.bg.StrokeColor); got != cyAlertSummaryWarnBorder {
		t.Errorf("summary warn border = %+v, want %+v", got, cyAlertSummaryWarnBorder)
	}
}

// TC-C15-04：error + 300 字描述，宽 900 自动换行，不覆盖动作按钮、无横向溢出。
func TestCyAlert_TC_C15_04(t *testing.T) {
	test.NewTempApp(t)
	long := strings.Repeat("地址无效或无法连接，同步已阻断，请检查网络与配置。", 14) // 308 字
	if len([]rune(long)) < 300 {
		t.Fatalf("test description length = %d, want >= 300 runes", len([]rune(long)))
	}
	a := NewCyAlert(CyAlertOptions{
		Type:        "error",
		Title:       "任务地址无效或无法连接 · 同步已阻断",
		Description: long,
		Actions: []AlertAction{{
			Label:    "前往参数配置",
			OnTapped: func() {},
		}},
	})
	r := cyAlertTestRenderer(t, a)
	r.Layout(fyne.NewSize(900, 220))

	cyAlertTestAssertColor(t, "error bg", r.bg.FillColor, TokenColor(AlertErrorBg))
	if len(r.desc) < 2 {
		t.Fatalf("wrapped text objects = %d, want multiple lines", len(r.desc))
	}
	if len(r.buttons) != 1 {
		t.Fatalf("buttons = %d, want 1 (actions must not shrink away)", len(r.buttons))
	}
	btnX := r.buttons[0].Position().X
	btnW := r.buttons[0].Size().Width
	if btnW < 44 {
		t.Errorf("action width = %v, want >= 44", btnW)
	}
	if btnX+btnW > 900-12+0.01 {
		t.Errorf("action right edge = %v exceeds content area", btnX+btnW)
	}
	for _, tx := range r.desc {
		right := tx.Position().X + fyne.MeasureText(tx.Text, tx.TextSize, tx.TextStyle).Width
		if right > btnX-cyAlertActionGap+0.51 {
			t.Errorf("desc run %q right edge %v overlaps action at %v", tx.Text, right, btnX)
		}
		if right > 900-12+0.01 {
			t.Errorf("desc run %q right edge %v overflows width 900", tx.Text, right)
		}
		if tx.Position().X < 12 {
			t.Errorf("desc run x = %v, want >= 12", tx.Position().X)
		}
	}
	// 动作按钮垂直居中。
	btnCenter := r.buttons[0].Position().Y + r.buttons[0].Size().Height/2
	if diff := btnCenter - 110; diff > 0.5 || diff < -0.5 {
		t.Errorf("action center y = %v, want 110", btnCenter)
	}
}

// 边界：非法 Type / Icon 回退并记日志。
func TestCyAlert_InvalidEnums(t *testing.T) {
	test.NewTempApp(t)
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(prev)
	a := NewCyAlert(CyAlertOptions{Type: "purple", Icon: "no-such", Title: "T"})
	if a.typeName != "info" {
		t.Errorf("type fallback = %q, want info", a.typeName)
	}
	if a.icon != "info" {
		t.Errorf("icon fallback = %q, want info", a.icon)
	}
	logs := buf.String()
	if !strings.Contains(logs, "[C15]") {
		t.Errorf("log = %q, want [C15] warning", logs)
	}
}
