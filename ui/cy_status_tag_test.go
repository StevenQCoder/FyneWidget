package ui

import (
	"bytes"
	"image/color"
	"log"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
)

// ---- 数据展示层（C09–C13）测试共用辅助 ----

// cyDataTestTheme 通过 Breakpoint() 模拟 Wide / Medium / Compact 断点（规格 §1.4）。
type cyDataTestTheme struct {
	fyne.Theme
	bp Breakpoint
}

func (t cyDataTestTheme) Breakpoint() Breakpoint { return t.bp }

func cyDataTestApplyBreakpoint(t *testing.T, bp Breakpoint) {
	t.Helper()
	test.ApplyTheme(t, cyDataTestTheme{Theme: test.Theme(), bp: bp})
}

var cyDataTestViewports = []struct {
	name          string
	bp            Breakpoint
	width, height float32
}{
	{name: "1920x1080", bp: BPWide, width: 1920, height: 1080},
	{name: "1366x768", bp: BPCompact, width: 1366, height: 768},
}

func cyDataTestNRGBA(c color.Color) color.NRGBA {
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func cyDataTestAssertColor(t *testing.T, name string, got color.Color, want color.NRGBA) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s color is nil, want %+v", name, want)
	}
	if n := cyDataTestNRGBA(got); n != want {
		t.Errorf("%s color = %+v, want %+v", name, n, want)
	}
}

func cyDataTestApprox(t *testing.T, name string, got, want float32) {
	t.Helper()
	if diff := got - want; diff > 0.01 || diff < -0.01 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

// cyDataTestCaptureLog 捕获标准 log 输出，返回缓冲与显式恢复函数（同时注册 Cleanup 兜底）。
func cyDataTestCaptureLog(t *testing.T) (*bytes.Buffer, func()) {
	t.Helper()
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	restored := false
	restore := func() {
		if restored {
			return
		}
		restored = true
		log.SetOutput(prev)
	}
	t.Cleanup(restore)
	return &buf, restore
}

func cyDataTestLogCount(buf *bytes.Buffer, substr string) int {
	n := 0
	for _, line := range strings.Split(buf.String(), "\n") {
		if strings.Contains(line, substr) {
			n++
		}
	}
	return n
}

// ---- C09 CyStatusTag ----

var cyStatusTagTestExpected = []struct {
	status, label string
	text, bg      color.NRGBA
}{
	{"running", "打印中", color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0xff}, color.NRGBA{R: 0xea, G: 0xf1, B: 0xff, A: 0xff}},
	{"queued", "待打印", color.NRGBA{R: 0x64, G: 0x74, B: 0x8b, A: 0xff}, color.NRGBA{R: 0xf0, G: 0xf3, B: 0xf8, A: 0xff}},
	{"priority", "优先", color.NRGBA{R: 0xd9, G: 0x77, B: 0x06, A: 0xff}, color.NRGBA{R: 0xff, G: 0xf4, B: 0xe4, A: 0xff}},
	{"normal", "普通", color.NRGBA{R: 0x64, G: 0x74, B: 0x8b, A: 0xff}, color.NRGBA{R: 0xf0, G: 0xf3, B: 0xf8, A: 0xff}},
	{"printed", "已打印", color.NRGBA{R: 0x16, G: 0xa3, B: 0x4a, A: 0xff}, color.NRGBA{R: 0xe8, G: 0xf7, B: 0xed, A: 0xff}},
	{"blocked", "已拦截", color.NRGBA{R: 0xdc, G: 0x26, B: 0x26, A: 0xff}, color.NRGBA{R: 0xfd, G: 0xec, B: 0xec, A: 0xff}},
	{"processing", "处理中", color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0xff}, color.NRGBA{R: 0xea, G: 0xf1, B: 0xff, A: 0xff}},
	{"pending", "等待中", color.NRGBA{R: 0x64, G: 0x74, B: 0x8b, A: 0xff}, color.NRGBA{R: 0xf0, G: 0xf3, B: 0xf8, A: 0xff}},
	{"completed", "已完成", color.NRGBA{R: 0x16, G: 0xa3, B: 0x4a, A: 0xff}, color.NRGBA{R: 0xe8, G: 0xf7, B: 0xed, A: 0xff}},
	{"held", "已暂停", color.NRGBA{R: 0xdc, G: 0x26, B: 0x26, A: 0xff}, color.NRGBA{R: 0xfd, G: 0xec, B: 0xec, A: 0xff}},
	{"received", "已接收", color.NRGBA{R: 0x16, G: 0xa3, B: 0x4a, A: 0xff}, color.NRGBA{R: 0xe8, G: 0xf7, B: 0xed, A: 0xff}},
	{"enabled", "已启用", color.NRGBA{R: 0x16, G: 0xa3, B: 0x4a, A: 0xff}, color.NRGBA{R: 0xe8, G: 0xf7, B: 0xed, A: 0xff}},
	{"authed", "已登录", color.NRGBA{R: 0x16, G: 0xa3, B: 0x4a, A: 0xff}, color.NRGBA{R: 0xe8, G: 0xf7, B: 0xed, A: 0xff}},
	{"online", "在线", color.NRGBA{R: 0x16, G: 0xa3, B: 0x4a, A: 0xff}, color.NRGBA{R: 0xe8, G: 0xf7, B: 0xed, A: 0xff}},
	{"offline", "离线", color.NRGBA{R: 0xdc, G: 0x26, B: 0x26, A: 0xff}, color.NRGBA{R: 0xfd, G: 0xec, B: 0xec, A: 0xff}},
	{"idle", "空闲", color.NRGBA{R: 0x64, G: 0x74, B: 0x8b, A: 0xff}, color.NRGBA{R: 0xf0, G: 0xf3, B: 0xf8, A: 0xff}},
}

func cyStatusTagTestLayout(t *testing.T, tag *CyStatusTag, size fyne.Size) *cyStatusTagRenderer {
	t.Helper()
	r := test.WidgetRenderer(tag).(*cyStatusTagRenderer)
	tag.Resize(size)
	r.Layout(size)
	return r
}

// cyStatusTagTestMinWidth 按规格 §5 C09 MinSize 公式计算期望宽度：
// 内边距(左右) + 圆点 + 间距 + 文本宽（plain 无圆点与间距）。
func cyStatusTagTestMinWidth(label string, mini, plain bool) float32 {
	font := cyStatusTagFontNormal
	padH := cyStatusTagPadHNormal
	dot := cyStatusTagDotNormal
	gap := cyStatusTagDotGapNorm
	if mini {
		font = cyStatusTagFontMini
		padH = cyStatusTagPadHMini
		dot = cyStatusTagDotMini
		gap = cyStatusTagDotGapMini
	}
	w := fyne.MeasureText(label, font, fyne.TextStyle{Bold: true}).Width + 2*padH
	if !plain {
		w += dot + gap
	}
	return w
}

// TC-C09-01：16 个状态键逐个构造并布局，文案、底色、圆点色与规格 §3.3/§5 C09 一致；
// 两档分辨率各执行一次。
func TestCyStatusTag_TC_C09_01(t *testing.T) {
	if len(cyStatusTagTestExpected) != 16 {
		t.Fatalf("expected 16 status keys, got %d", len(cyStatusTagTestExpected))
	}
	for _, vp := range cyDataTestViewports {
		t.Run(vp.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDataTestApplyBreakpoint(t, vp.bp)
			tag := NewCyStatusTag("running")
			if len(cyStatusTagSpecs) != 16 {
				t.Fatalf("cyStatusTagSpecs has %d keys, want 16", len(cyStatusTagSpecs))
			}
			for _, want := range cyStatusTagTestExpected {
				tag.SetStatus(want.status)
				label := tag.effectiveLabel()
				if label != want.label {
					t.Errorf("status %q label = %q, want %q", want.status, label, want.label)
				}
				r := test.WidgetRenderer(tag).(*cyStatusTagRenderer)
				min := tag.MinSize()
				tag.Resize(min)
				r.Layout(min)

				if r.text.Text != want.label {
					t.Errorf("status %q text.Text = %q, want %q", want.status, r.text.Text, want.label)
				}
				cyDataTestAssertColor(t, want.status+" bg", r.bg.FillColor, want.bg)
				cyDataTestAssertColor(t, want.status+" dot", r.dot.FillColor, want.text)
				cyDataTestAssertColor(t, want.status+" text", r.text.Color, want.text)
				if !r.dot.Visible() {
					t.Errorf("status %q dot should be visible", want.status)
				}
				if r.bg.CornerRadius != cyStatusTagRadiusNorm {
					t.Errorf("status %q corner radius = %v, want %v", want.status, r.bg.CornerRadius, cyStatusTagRadiusNorm)
				}
				if r.text.TextSize != cyStatusTagFontNormal || !r.text.TextStyle.Bold {
					t.Errorf("status %q font = %v bold=%v, want 12 bold", want.status, r.text.TextSize, r.text.TextStyle.Bold)
				}
				if r.bg.StrokeWidth != 0 {
					t.Errorf("status %q bg stroke = %v, want 0", want.status, r.bg.StrokeWidth)
				}
				wantW := cyStatusTagTestMinWidth(want.label, false, false)
				cyDataTestApprox(t, want.status+" minWidth", min.Width, wantW)
			}
		})
	}
}

// TC-C09-02：未知状态回退 queued 的文案与配色，并恰好记一次 [C09] 调试日志。
func TestCyStatusTag_TC_C09_02(t *testing.T) {
	for _, vp := range cyDataTestViewports {
		t.Run(vp.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDataTestApplyBreakpoint(t, vp.bp)
			logBuf, restore := cyDataTestCaptureLog(t)

			tag := NewCyStatusTag("unknown")
			r := test.WidgetRenderer(tag).(*cyStatusTagRenderer)
			min := tag.MinSize()
			tag.Resize(min)
			r.Layout(min)

			restore()
			if tag.status != "queued" {
				t.Errorf("status = %q, want queued", tag.status)
			}
			if r.text.Text != "待打印" {
				t.Errorf("text = %q, want 待打印", r.text.Text)
			}
			cyDataTestAssertColor(t, "bg", r.bg.FillColor, cyStatusTagTestExpected[1].bg)
			cyDataTestAssertColor(t, "dot", r.dot.FillColor, cyStatusTagTestExpected[1].text)
			if got := cyDataTestLogCount(logBuf, "[C09]"); got != 1 {
				t.Errorf("[C09] log lines = %d, want 1; log=%q", got, logBuf.String())
			}
			if !strings.Contains(logBuf.String(), "unknown") {
				t.Errorf("log = %q, want mention of unknown status", logBuf.String())
			}
		})
	}
}

// TC-C09-03：running → SetStatus("printed") 后文案、色点、底色变绿系，
// MinSize 宽度按新文案重算；再切 2 字状态时宽度随文案变窄。
func TestCyStatusTag_TC_C09_03(t *testing.T) {
	for _, vp := range cyDataTestViewports {
		t.Run(vp.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDataTestApplyBreakpoint(t, vp.bp)

			tag := NewCyStatusTag("running")
			r := test.WidgetRenderer(tag).(*cyStatusTagRenderer)
			oldSize := tag.MinSize()
			tag.Resize(oldSize)
			r.Layout(oldSize)
			cyDataTestAssertColor(t, "running bg", r.bg.FillColor, color.NRGBA{R: 0xea, G: 0xf1, B: 0xff, A: 0xff})

			tag.SetStatus("printed")
			r = test.WidgetRenderer(tag).(*cyStatusTagRenderer)
			newSize := tag.MinSize()
			tag.Resize(newSize)
			r.Layout(newSize)

			if r.text.Text != "已打印" || tag.effectiveLabel() != "已打印" {
				t.Fatalf("text after SetStatus(printed) = %q, want 已打印", r.text.Text)
			}
			cyDataTestAssertColor(t, "printed bg", r.bg.FillColor, color.NRGBA{R: 0xe8, G: 0xf7, B: 0xed, A: 0xff})
			cyDataTestAssertColor(t, "printed dot", r.dot.FillColor, color.NRGBA{R: 0x16, G: 0xa3, B: 0x4a, A: 0xff})
			cyDataTestAssertColor(t, "printed text", r.text.Color, color.NRGBA{R: 0x16, G: 0xa3, B: 0x4a, A: 0xff})
			cyDataTestApprox(t, "minWidth(已打印)", newSize.Width, cyStatusTagTestMinWidth("已打印", false, false))

			// 切换到 2 字文案时宽度变窄，验证 MinSize 随文案重算。
			tag.SetStatus("online")
			onlineSize := tag.MinSize()
			cyDataTestApprox(t, "minWidth(在线)", onlineSize.Width, cyStatusTagTestMinWidth("在线", false, false))
			if !(onlineSize.Width < newSize.Width) {
				t.Errorf("minWidth(在线)=%v should be narrower than minWidth(已打印)=%v", onlineSize.Width, newSize.Width)
			}
		})
	}
}

// TC-C09-04：blocked → SetLabel("重打") 仅改变文案，底色/色点仍为红系 blocked。
func TestCyStatusTag_TC_C09_04(t *testing.T) {
	for _, vp := range cyDataTestViewports {
		t.Run(vp.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDataTestApplyBreakpoint(t, vp.bp)

			tag := NewCyStatusTag("blocked")
			r := test.WidgetRenderer(tag).(*cyStatusTagRenderer)
			tag.Resize(tag.MinSize())
			r.Layout(tag.MinSize())
			blockedText := color.NRGBA{R: 0xdc, G: 0x26, B: 0x26, A: 0xff}
			blockedBg := color.NRGBA{R: 0xfd, G: 0xec, B: 0xec, A: 0xff}

			tag.SetLabel("重打")
			r = test.WidgetRenderer(tag).(*cyStatusTagRenderer)
			size := tag.MinSize()
			tag.Resize(size)
			r.Layout(size)

			if r.text.Text != "重打" {
				t.Fatalf("text = %q, want 重打", r.text.Text)
			}
			cyDataTestAssertColor(t, "bg remains blocked", r.bg.FillColor, blockedBg)
			cyDataTestAssertColor(t, "dot remains blocked", r.dot.FillColor, blockedText)
			cyDataTestAssertColor(t, "text remains blocked", r.text.Color, blockedText)
			cyDataTestApprox(t, "minWidth(重打)", size.Width, cyStatusTagTestMinWidth("重打", false, false))
			if tag.status != "blocked" {
				t.Errorf("status = %q, want blocked", tag.status)
			}

			// 恢复状态默认文案：SetStatus 非空值清除 SetLabel 覆盖。
			tag.SetStatus("blocked")
			if got := tag.effectiveLabel(); got != "已拦截" {
				t.Errorf("after SetStatus(blocked) label = %q, want 已拦截", got)
			}
		})
	}
}

// C09 尺寸与自定义模式：normal / mini 两档字号、内边距、圆点、圆角符合 §5 C09 参数表；
// plain 无圆点、surface2 底、1px border、text2 字色；空状态进入自定义模式。
func TestCyStatusTag_SizesAndCustomMode(t *testing.T) {
	for _, vp := range cyDataTestViewports {
		t.Run(vp.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyDataTestApplyBreakpoint(t, vp.bp)

			// normal 尺寸：字号 12、内边距 5×10、圆点 7、圆角 7。
			normal := NewCyStatusTag("queued")
			nr := test.WidgetRenderer(normal).(*cyStatusTagRenderer)
			nMin := normal.MinSize()
			normal.Resize(nMin)
			nr.Layout(nMin)
			if nr.text.TextSize != 12 {
				t.Errorf("normal font = %v, want 12", nr.text.TextSize)
			}
			if nr.bg.CornerRadius != 7 {
				t.Errorf("normal radius = %v, want 7", nr.bg.CornerRadius)
			}
			cyDataTestApprox(t, "normal dot size", nr.dot.Size().Width, 7)
			cyDataTestApprox(t, "normal dot x", nr.dot.Position().X, 10)
			lineH := fyne.MeasureText("待打印", 12, fyne.TextStyle{Bold: true}).Height
			cyDataTestApprox(t, "normal height", nMin.Height, lineH+2*5)
			cyDataTestApprox(t, "normal text x", nr.text.Position().X, 10+7+6)
			cyDataTestApprox(t, "normal text centerY", nr.text.Position().Y+lineH/2, nMin.Height/2)
			cyDataTestApprox(t, "normal bg width", nr.bg.Size().Width, nMin.Width)
			cyDataTestApprox(t, "normal bg height", nr.bg.Size().Height, nMin.Height)

			// mini 尺寸：字号 11、内边距 2×7、圆点 5、圆角 5。
			tag := NewCyStatusTag("")
			tag.SetTone("blocked")
			tag.SetLabel("重打")
			tag.SetSize("mini")
			mr := test.WidgetRenderer(tag).(*cyStatusTagRenderer)
			mMin := tag.MinSize()
			tag.Resize(mMin)
			mr.Layout(mMin)
			if mr.text.Text != "重打" || mr.text.TextSize != 11 || !mr.text.TextStyle.Bold {
				t.Errorf("mini text = %q size=%v bold=%v, want 重打/11/bold", mr.text.Text, mr.text.TextSize, mr.text.TextStyle.Bold)
			}
			if mr.bg.CornerRadius != 5 {
				t.Errorf("mini radius = %v, want 5", mr.bg.CornerRadius)
			}
			cyDataTestAssertColor(t, "mini bg", mr.bg.FillColor, color.NRGBA{R: 0xfd, G: 0xec, B: 0xec, A: 0xff})
			cyDataTestAssertColor(t, "mini dot", mr.dot.FillColor, color.NRGBA{R: 0xdc, G: 0x26, B: 0x26, A: 0xff})
			cyDataTestApprox(t, "mini dot size", mr.dot.Size().Width, 5)
			cyDataTestApprox(t, "mini dot x", mr.dot.Position().X, 7)
			miniLineH := fyne.MeasureText("重打", 11, fyne.TextStyle{Bold: true}).Height
			cyDataTestApprox(t, "mini height", mMin.Height, miniLineH+2*2)
			cyDataTestApprox(t, "mini text x", mr.text.Position().X, 7+5+4)
			cyDataTestApprox(t, "mini minWidth", mMin.Width, cyStatusTagTestMinWidth("重打", true, false))
			if mMin.Height >= nMin.Height {
				t.Errorf("mini height %v should be less than normal %v", mMin.Height, nMin.Height)
			}

			// plain：无圆点、surface2 底、1px border 描边、text2 文字。
			plain := NewCyStatusTag("")
			plain.SetLabel("EPSON LQ-630KII / CUPS 2.4.6")
			plain.SetTone("plain")
			pr := test.WidgetRenderer(plain).(*cyStatusTagRenderer)
			pMin := plain.MinSize()
			plain.Resize(pMin)
			pr.Layout(pMin)
			if pr.dot.Visible() {
				t.Errorf("plain tag dot should be hidden")
			}
			cyDataTestAssertColor(t, "plain text", pr.text.Color, color.NRGBA{R: 0x5b, G: 0x68, B: 0x79, A: 0xff})
			cyDataTestAssertColor(t, "plain bg", pr.bg.FillColor, color.NRGBA{R: 0xfa, G: 0xfb, B: 0xfd, A: 0xff})
			cyDataTestAssertColor(t, "plain stroke", pr.bg.StrokeColor, color.NRGBA{R: 0xe5, G: 0xe9, B: 0xf0, A: 0xff})
			if pr.bg.StrokeWidth != 1 {
				t.Errorf("plain stroke width = %v, want 1", pr.bg.StrokeWidth)
			}
			cyDataTestApprox(t, "plain text x", pr.text.Position().X, 10)
			cyDataTestApprox(t, "plain minWidth", pMin.Width, cyStatusTagTestMinWidth("EPSON LQ-630KII / CUPS 2.4.6", false, true))

			// info 与 running 同色系。
			info := NewCyStatusTag("")
			info.SetTone("info")
			info.SetLabel("信息")
			ir := test.WidgetRenderer(info).(*cyStatusTagRenderer)
			info.Resize(info.MinSize())
			ir.Layout(info.MinSize())
			cyDataTestAssertColor(t, "info text", ir.text.Color, color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 0xff})
			cyDataTestAssertColor(t, "info bg", ir.bg.FillColor, color.NRGBA{R: 0xea, G: 0xf1, B: 0xff, A: 0xff})

			// warn 色系（#d97706 / #fff7e8）。
			warn := NewCyStatusTag("")
			warn.SetTone("warn")
			warn.SetLabel("注意")
			wr := test.WidgetRenderer(warn).(*cyStatusTagRenderer)
			warn.Resize(warn.MinSize())
			wr.Layout(warn.MinSize())
			cyDataTestAssertColor(t, "warn text", wr.text.Color, color.NRGBA{R: 0xd9, G: 0x77, B: 0x06, A: 0xff})
			cyDataTestAssertColor(t, "warn bg", wr.bg.FillColor, color.NRGBA{R: 0xff, G: 0xf7, B: 0xe8, A: 0xff})
		})
	}
}

// C09 边界：未知 Tone / Size 回退默认并记 [C09] 日志；SetTone 在 Status 非空时被忽略；
// SetLabel("") 恢复状态默认文案；SetStatus("") 进入自定义模式且保留 Label。
func TestCyStatusTag_InvalidEnumsAndOverrides(t *testing.T) {
	test.NewTempApp(t)
	logBuf, restore := cyDataTestCaptureLog(t)

	tag := NewCyStatusTag("")
	tag.SetLabel("自定义")
	tag.SetTone("bogus-tone")
	tag.SetSize("huge")
	r := test.WidgetRenderer(tag).(*cyStatusTagRenderer)
	tag.Resize(tag.MinSize())
	r.Layout(tag.MinSize())

	restore()
	if got := cyDataTestLogCount(logBuf, "[C09]"); got != 2 {
		t.Errorf("[C09] log lines = %d, want 2 (tone + size); log=%q", got, logBuf.String())
	}
	cyDataTestAssertColor(t, "fallback neutral text", r.text.Color, color.NRGBA{R: 0x64, G: 0x74, B: 0x8b, A: 0xff})
	cyDataTestAssertColor(t, "fallback neutral bg", r.bg.FillColor, color.NRGBA{R: 0xf0, G: 0xf3, B: 0xf8, A: 0xff})
	if r.text.TextSize != 12 {
		t.Errorf("fallback size font = %v, want 12", r.text.TextSize)
	}

	// Status 非空时 Tone 被忽略，仍使用状态配色。
	blocked := NewCyStatusTag("blocked")
	blocked.SetTone("done")
	br := test.WidgetRenderer(blocked).(*cyStatusTagRenderer)
	blocked.Resize(blocked.MinSize())
	br.Layout(blocked.MinSize())
	cyDataTestAssertColor(t, "status beats tone bg", br.bg.FillColor, color.NRGBA{R: 0xfd, G: 0xec, B: 0xec, A: 0xff})

	// SetLabel("") 恢复状态默认文案。
	blocked.SetLabel("重打")
	blocked.SetLabel("")
	if got := blocked.effectiveLabel(); got != "已拦截" {
		t.Errorf("label after clear = %q, want 已拦截", got)
	}
	// SetStatus("") 进入自定义模式，保留覆盖文案。
	blocked.SetLabel("重打")
	blocked.SetStatus("")
	if got := blocked.effectiveLabel(); got != "重打" {
		t.Errorf("label after SetStatus(\"\") = %q, want 重打", got)
	}
	if blocked.status != "" {
		t.Errorf("status after SetStatus(\"\") = %q, want empty custom mode", blocked.status)
	}
	// SetSize 可回到 normal。
	blocked.SetSize("mini")
	blocked.SetSize("normal")
	if blocked.size != cyStatusTagSizeNormal {
		t.Errorf("size = %q, want normal", blocked.size)
	}
	// 空标签自定义模式：不 panic，最小尺寸仍由内边距与圆点构成。
	empty := NewCyStatusTag("")
	er := test.WidgetRenderer(empty).(*cyStatusTagRenderer)
	eMin := empty.MinSize()
	empty.Resize(eMin)
	er.Layout(eMin)
	if er.text.Text != "" {
		t.Errorf("empty custom tag text = %q, want empty", er.text.Text)
	}
	if eMin.Width <= 0 || eMin.Height <= 0 {
		t.Errorf("empty custom tag MinSize = %v, want positive", eMin)
	}
}

// C09 只读：不实现 fyne.Tappable，不响应点击（规格 §5 C09「不响应点击」）。
func TestCyStatusTag_NotTappable(t *testing.T) {
	test.NewTempApp(t)
	tag := NewCyStatusTag("running")
	if _, ok := interface{}(tag).(fyne.Tappable); ok {
		t.Fatalf("CyStatusTag must not implement fyne.Tappable")
	}
	// 渲染对象仅由圆角底、圆点、文本构成且均非交互控件。
	r := test.WidgetRenderer(tag).(*cyStatusTagRenderer)
	if len(r.Objects()) != 3 {
		t.Fatalf("renderer objects = %d, want 3 (bg, dot, text)", len(r.Objects()))
	}
	if _, ok := r.Objects()[0].(*canvas.Rectangle); !ok {
		t.Errorf("objects[0] = %T, want *canvas.Rectangle", r.Objects()[0])
	}
	if _, ok := r.Objects()[1].(*canvas.Circle); !ok {
		t.Errorf("objects[1] = %T, want *canvas.Circle", r.Objects()[1])
	}
	if _, ok := r.Objects()[2].(*canvas.Text); !ok {
		t.Errorf("objects[2] = %T, want *canvas.Text", r.Objects()[2])
	}
}
