package ui

import (
	"bytes"
	"image/color"
	"log"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// ---------------- C26 CySelect 测试辅助 ----------------

type cySelectTestTheme struct {
	fyne.Theme
	bp Breakpoint
}

func (t cySelectTestTheme) Breakpoint() Breakpoint { return t.bp }

func cySelectTestUseBreakpoint(t *testing.T, bp Breakpoint) {
	t.Helper()
	test.ApplyTheme(t, cySelectTestTheme{Theme: test.Theme(), bp: bp})
}

func cySelectTestNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func cySelectTestAssertColor(t *testing.T, name string, got color.Color, want color.NRGBA) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s color is nil, want %+v", name, want)
	}
	if n := cySelectTestNRGBA(got); n != want {
		t.Errorf("%s color = %+v, want %+v", name, n, want)
	}
}

func cySelectTestApprox(t *testing.T, name string, got, want float32) {
	t.Helper()
	if diff := got - want; diff > 0.01 || diff < -0.01 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func cySelectTestLayout(t *testing.T, s *CySelect, size fyne.Size) *cySelectRenderer {
	t.Helper()
	r, ok := test.WidgetRenderer(s).(*cySelectRenderer)
	if !ok {
		t.Fatalf("CySelect renderer type = %T", test.WidgetRenderer(s))
	}
	s.Resize(size)
	r.Layout(size)
	return r
}

func cySelectTestFrameRenderer(t *testing.T, s *CySelect) *cySelectFrameRenderer {
	t.Helper()
	r, ok := test.WidgetRenderer(s.frame).(*cySelectFrameRenderer)
	if !ok {
		t.Fatalf("cySelectFrame renderer type = %T", test.WidgetRenderer(s.frame))
	}
	return r
}

type cySelectTestCases []struct {
	name    string
	bp      Breakpoint
	screen  fyne.Size
	compact bool
}

func cySelectTestBothBreakpoints() cySelectTestCases {
	return cySelectTestCases{
		{"wide_1920x1080", BPWide, fyne.NewSize(1920, 1080), false},
		{"compact_1366x768", BPCompact, fyne.NewSize(1366, 768), true},
	}
}

// cySelectTestTopPopUp 从画布遮罩栈顶解析原生 PopUpMenu。
func cySelectTestTopPopUp(t *testing.T, w fyne.Window) *widget.PopUpMenu {
	t.Helper()
	top := w.Canvas().Overlays().Top()
	if top == nil {
		return nil
	}
	if p, ok := top.(*widget.PopUpMenu); ok {
		return p
	}
	wid, ok := top.(fyne.Widget)
	if !ok {
		return nil
	}
	var found *widget.PopUpMenu
	for _, o := range test.WidgetRenderer(wid).Objects() {
		if p, ok := o.(*widget.PopUpMenu); ok {
			found = p
			break
		}
	}
	return found
}

// TC-C26-01：Options:[GET,POST], Value:"GET" 布局：显示 GET；高 46、圆角 8；CanvasObject() 返回自身。
func TestCySelect_TC_C26_01(t *testing.T) {
	for _, tc := range cySelectTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cySelectTestUseBreakpoint(t, tc.bp)

			sel := NewCySelect(CySelectOptions{
				Key: "method",
				Options: []SelectOption{
					{Value: "GET", Label: "GET"},
					{Value: "POST", Label: "POST"},
				},
				Value: "GET",
			})
			const width float32 = 320
			r := cySelectTestLayout(t, sel, fyne.NewSize(width, 46))

			if sel.selectWidget.Selected != "GET" {
				t.Errorf("Select.Selected = %q, want GET", sel.selectWidget.Selected)
			}
			if sel.value != "GET" {
				t.Errorf("internal value = %q, want GET", sel.value)
			}
			if len(sel.selectWidget.Options) != 2 || sel.selectWidget.Options[0] != "GET" || sel.selectWidget.Options[1] != "POST" {
				t.Errorf("Select.Options = %v, want [GET POST]", sel.selectWidget.Options)
			}
			if sel.CanvasObject() != fyne.CanvasObject(sel) {
				t.Error("CanvasObject() should return sel itself")
			}
			if sel.FieldKey() != "method" {
				t.Errorf("FieldKey() = %q, want method", sel.FieldKey())
			}

			// 高度 46、圆角 8、1px borderStrong 边 + surface 底。
			cySelectTestApprox(t, "frame top", r.frameTop, 0)
			cySelectTestApprox(t, "frame height", r.frameH, 46)
			cySelectTestApprox(t, "frame widget height", sel.frame.Size().Height, 46)
			cySelectTestApprox(t, "frame widget width", sel.frame.Size().Width, width)
			if r.labelText.Visible() {
				t.Error("empty label should be hidden")
			}
			if r.errorText.Visible() {
				t.Error("empty error should be hidden")
			}
			fr := cySelectTestFrameRenderer(t, sel)
			cySelectTestApprox(t, "frame corner radius", fr.bg.CornerRadius, 8)
			cySelectTestApprox(t, "frame stroke width", fr.bg.StrokeWidth, 1)
			cySelectTestAssertColor(t, "frame fill", fr.bg.FillColor, cySelectTestNRGBA(TokenColor(Surface)))
			cySelectTestAssertColor(t, "frame stroke", fr.bg.StrokeColor, cySelectTestNRGBA(TokenColor(BorderStrong)))

			// 内部 Select 在内框 1px 处，撑满剩余区域。
			cySelectTestApprox(t, "select x", sel.selectWidget.Position().X, 1)
			cySelectTestApprox(t, "select y", sel.selectWidget.Position().Y, 1)
			cySelectTestApprox(t, "select width", sel.selectWidget.Size().Width, width-2)
			cySelectTestApprox(t, "select height", sel.selectWidget.Size().Height, 44)

			// 默认最小尺寸高 46。
			cySelectTestApprox(t, "MinSize height", r.MinSize().Height, 46)
			cySelectTestApprox(t, "frame MinSize height", sel.frame.MinSize().Height, 46)
		})
	}
}

// TC-C26-02：鉴权 3 项 Value:"token"，通过原生菜单选择「API Key」→ OnChanged("key") 一次（返回 Value 而非显示文）。
func TestCySelect_TC_C26_02(t *testing.T) {
	for _, tc := range cySelectTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cySelectTestUseBreakpoint(t, tc.bp)

			var got []string
			sel := NewCySelect(CySelectOptions{
				Key: "auth",
				Options: []SelectOption{
					{Value: "token", Label: "Token"},
					{Value: "key", Label: "API Key"},
					{Value: "basic", Label: "Basic Auth"},
				},
				Value:     "token",
				OnChanged: func(v string) { got = append(got, v) },
			})
			cySelectTestLayout(t, sel, fyne.NewSize(320, 60))
			w := test.NewTempWindow(t, sel)
			w.Resize(fyne.NewSize(800, 600))

			if sel.selectWidget.Selected != "Token" {
				t.Fatalf("initial Selected = %q, want Token", sel.selectWidget.Selected)
			}
			// 点击控件展开原生菜单。
			test.Tap(sel)
			pop := cySelectTestTopPopUp(t, w)
			if pop == nil {
				t.Fatal("native popup menu should be shown after tap")
			}
			if len(pop.Menu.Items) != 3 {
				t.Fatalf("popup items = %d, want 3", len(pop.Menu.Items))
			}

			// 在原生菜单中选择第二项「API Key」。
			item, ok := pop.Menu.Items[1].(fyne.Tappable)
			if !ok {
				t.Fatalf("popup item type = %T, want Tappable", pop.Menu.Items[1])
			}
			test.Tap(item)

			if len(got) != 1 {
				t.Fatalf("OnChanged calls = %v, want exactly one [key]", got)
			}
			if got[0] != "key" {
				t.Errorf("OnChanged arg = %q, want key (Value not Label)", got[0])
			}
			if sel.selectWidget.Selected != "API Key" {
				t.Errorf("Selected after choose = %q, want API Key", sel.selectWidget.Selected)
			}
			if sel.value != "key" {
				t.Errorf("internal value after choose = %q, want key", sel.value)
			}
			if cySelectTestTopPopUp(t, w) != nil {
				t.Error("popup menu should be dismissed after selection")
			}

			// 再次选择同一项不重复触发 OnChanged。
			sel.selectWidget.SetSelected("API Key")
			if len(got) != 1 {
				t.Errorf("OnChanged called again for same selection: %v", got)
			}
		})
	}
}

// TC-C26-03：未传 Value 时默认选中第一项并以其 Value 为当前值。
func TestCySelect_TC_C26_03(t *testing.T) {
	for _, tc := range cySelectTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cySelectTestUseBreakpoint(t, tc.bp)

			sel := NewCySelect(CySelectOptions{
				Options: []SelectOption{
					{Value: "token", Label: "Token"},
					{Value: "key", Label: "API Key"},
				},
			})
			cySelectTestLayout(t, sel, fyne.NewSize(320, 60))

			if sel.selectWidget.Selected != "Token" {
				t.Errorf("Selected = %q, want Token (first option)", sel.selectWidget.Selected)
			}
			if sel.value != "token" {
				t.Errorf("value = %q, want token", sel.value)
			}
			if sel.selectedIndex != 0 {
				t.Errorf("selectedIndex = %d, want 0", sel.selectedIndex)
			}

			// 未知 Value 回退首项并记录日志，不 panic。
			unknown := NewCySelect(CySelectOptions{
				Options: []SelectOption{
					{Value: "token", Label: "Token"},
					{Value: "key", Label: "API Key"},
				},
				Value: "not-exist",
			})
			if unknown.selectWidget.Selected != "Token" || unknown.value != "token" {
				t.Errorf("unknown Value fallback = (%q,%q), want (Token,token)", unknown.selectWidget.Selected, unknown.value)
			}
		})
	}
}

// TC-C26-04：Disabled:true 时点击控件不弹出菜单、不触发 OnChanged。
func TestCySelect_TC_C26_04(t *testing.T) {
	for _, tc := range cySelectTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cySelectTestUseBreakpoint(t, tc.bp)

			calls := 0
			sel := NewCySelect(CySelectOptions{
				Options: []SelectOption{
					{Value: "token", Label: "Token"},
					{Value: "key", Label: "API Key"},
				},
				Value:     "token",
				Disabled:  true,
				OnChanged: func(string) { calls++ },
			})
			cySelectTestLayout(t, sel, fyne.NewSize(320, 60))
			w := test.NewTempWindow(t, sel)
			w.Resize(fyne.NewSize(800, 600))

			if !sel.selectWidget.Disabled() {
				t.Fatal("native Select should be disabled")
			}
			test.TapAt(sel, fyne.NewPos(20, 20))

			if len(w.Canvas().Overlays().List()) != 0 {
				t.Errorf("overlays = %d, want 0 (no popup when disabled)", len(w.Canvas().Overlays().List()))
			}
			if calls != 0 {
				t.Errorf("OnChanged calls = %d, want 0", calls)
			}
			if sel.value != "token" || sel.selectWidget.Selected != "Token" {
				t.Errorf("value changed while disabled: (%q,%q)", sel.value, sel.selectWidget.Selected)
			}
		})
	}
}

// TC-C26-05：SetError("请选择") 下方出现红色错误行，ClearError() 移除；Validate() 恒 nil；FieldKey() 返回 Key。
func TestCySelect_TC_C26_05(t *testing.T) {
	for _, tc := range cySelectTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cySelectTestUseBreakpoint(t, tc.bp)

			sel := NewCySelect(CySelectOptions{
				Key: "auth",
				Options: []SelectOption{
					{Value: "token", Label: "Token"},
				},
				Value: "token",
			})
			const width float32 = 320
			r := cySelectTestLayout(t, sel, fyne.NewSize(width, 60))
			fr := cySelectTestFrameRenderer(t, sel)

			if err := sel.Validate(); err != nil {
				t.Errorf("Validate() = %v, want nil", err)
			}
			if sel.FieldKey() != "auth" {
				t.Errorf("FieldKey() = %q, want auth", sel.FieldKey())
			}

			sel.SetError("请选择")

			if !r.errorText.Visible() {
				t.Fatal("error line should be visible after SetError")
			}
			if r.errorText.Text != "请选择" {
				t.Errorf("error text = %q, want 请选择", r.errorText.Text)
			}
			cySelectTestApprox(t, "error font size", r.errorText.TextSize, 12.5)
			cySelectTestAssertColor(t, "error text color", r.errorText.Color, cySelectTestNRGBA(TokenColor(StatusBlocked)))
			// 错误行距控件下方 6px。
			cySelectTestApprox(t, "error top gap", r.errorTop, r.frameTop+r.frameH+6)
			cySelectTestApprox(t, "error text y", r.errorText.Position().Y, r.frameTop+r.frameH+6)
			cySelectTestApprox(t, "error text x", r.errorText.Position().X, 0)
			cySelectTestApprox(t, "error width", r.errorText.Size().Width, width)
			if r.errorHeight <= 0 {
				t.Errorf("errorHeight = %v, want positive", r.errorHeight)
			}
			cySelectTestAssertColor(t, "frame stroke on error", fr.bg.StrokeColor, cySelectTestNRGBA(TokenColor(StatusBlocked)))
			cySelectTestApprox(t, "frame stroke width on error", fr.bg.StrokeWidth, 1)
			// 错误行进入最小高度。
			if mh := r.MinSize().Height; mh <= 46 {
				t.Errorf("MinSize height with error = %v, want > 46", mh)
			}
			if err := sel.Validate(); err != nil {
				t.Errorf("Validate() with error line = %v, want nil (always nil)", err)
			}

			sel.ClearError()

			if r.errorText.Visible() {
				t.Error("error line should be hidden after ClearError")
			}
			r.Layout(fyne.NewSize(width, 60))
			cySelectTestApprox(t, "error height after clear", r.errorHeight, 0)
			cySelectTestAssertColor(t, "frame stroke after clear", fr.bg.StrokeColor, cySelectTestNRGBA(TokenColor(BorderStrong)))
		})
	}
}

// TC-C26-06：Options 为空时构造不 panic，Validate() 返回 nil。
func TestCySelect_TC_C26_06(t *testing.T) {
	for _, tc := range cySelectTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cySelectTestUseBreakpoint(t, tc.bp)

			var sel *CySelect
			func() {
				defer func() {
					if p := recover(); p != nil {
						t.Fatalf("NewCySelect with empty Options panicked: %v", p)
					}
				}()
				sel = NewCySelect(CySelectOptions{Key: "empty", Value: "ignored"})
			}()
			r := cySelectTestLayout(t, sel, fyne.NewSize(300, 60))

			if len(sel.selectWidget.Options) != 0 {
				t.Errorf("Options len = %d, want 0", len(sel.selectWidget.Options))
			}
			if sel.selectWidget.Selected != "" {
				t.Errorf("Selected = %q, want empty", sel.selectWidget.Selected)
			}
			if sel.value != "" {
				t.Errorf("value = %q, want empty", sel.value)
			}
			if sel.selectedIndex != -1 {
				t.Errorf("selectedIndex = %d, want -1", sel.selectedIndex)
			}
			if err := sel.Validate(); err != nil {
				t.Errorf("Validate() = %v, want nil", err)
			}
			cySelectTestApprox(t, "frame height", r.frameH, 46)

			// 空选项点击不 panic。
			w := test.NewTempWindow(t, sel)
			w.Resize(fyne.NewSize(800, 600))
			func() {
				defer func() {
					if p := recover(); p != nil {
						t.Fatalf("tap on empty-options select panicked: %v", p)
					}
				}()
				test.Tap(sel)
			}()
		})
	}
}

// TC-C26-07：重复 Label 的两项：选择第二项时反查取首个匹配值并记录调试日志，不 panic。
func TestCySelect_TC_C26_07(t *testing.T) {
	for _, tc := range cySelectTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cySelectTestUseBreakpoint(t, tc.bp)

			var buf bytes.Buffer
			old := log.Writer()
			log.SetOutput(&buf)
			defer log.SetOutput(old)

			var got []string
			sel := NewCySelect(CySelectOptions{
				Options: []SelectOption{
					{Value: "v1", Label: "相同"},
					{Value: "v2", Label: "相同"},
					{Value: "v3", Label: "其他"},
				},
				Value:     "v3",
				OnChanged: func(v string) { got = append(got, v) },
			})
			cySelectTestLayout(t, sel, fyne.NewSize(300, 60))

			func() {
				defer func() {
					if p := recover(); p != nil {
						t.Fatalf("duplicate label selection panicked: %v", p)
					}
				}()
				// 选择第二项（显示文与第一项相同）。
				sel.selectWidget.SetSelectedIndex(1)
			}()

			if len(got) != 1 || got[0] != "v1" {
				t.Errorf("OnChanged = %v, want [v1] (first matching label)", got)
			}
			if sel.value != "v1" {
				t.Errorf("value = %q, want v1", sel.value)
			}
			if sel.selectedIndex != 0 {
				t.Errorf("selectedIndex = %d, want 0", sel.selectedIndex)
			}
			if !strings.Contains(buf.String(), "duplicate option Label") {
				t.Errorf("log output = %q, want duplicate option Label warning", buf.String())
			}
		})
	}
}

// TC-C26-08：MinHeight 30 / 60 分别钳制为 40 / 52。
func TestCySelect_TC_C26_08(t *testing.T) {
	for _, tc := range cySelectTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cySelectTestUseBreakpoint(t, tc.bp)

			low := NewCySelect(CySelectOptions{MinHeight: 30})
			rLow := cySelectTestLayout(t, low, fyne.NewSize(300, 80))
			cySelectTestApprox(t, "low minHeight", low.minHeight, 40)
			cySelectTestApprox(t, "low frame height", rLow.frameH, 40)

			high := NewCySelect(CySelectOptions{MinHeight: 60})
			rHigh := cySelectTestLayout(t, high, fyne.NewSize(300, 80))
			cySelectTestApprox(t, "high minHeight", high.minHeight, 52)
			cySelectTestApprox(t, "high frame height", rHigh.frameH, 52)

			// 零值回退 46。
			def := NewCySelect(CySelectOptions{})
			rDef := cySelectTestLayout(t, def, fyne.NewSize(300, 80))
			cySelectTestApprox(t, "default minHeight", def.minHeight, 46)
			cySelectTestApprox(t, "default frame height", rDef.frameH, 46)
		})
	}
}

// 额外核对：带 Label 时标签 13px 粗 text 色，控件位于标签行（20）下 7px；点击标签区不展开菜单。
func TestCySelect_Extra_LabelAndHitArea(t *testing.T) {
	for _, tc := range cySelectTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cySelectTestUseBreakpoint(t, tc.bp)

			sel := NewCySelect(CySelectOptions{
				Label:   "鉴权方式",
				Options: []SelectOption{{Value: "token", Label: "Token"}, {Value: "key", Label: "API Key"}},
				Value:   "token",
			})
			r := cySelectTestLayout(t, sel, fyne.NewSize(320, 90))
			w := test.NewTempWindow(t, sel)
			w.Resize(fyne.NewSize(800, 600))

			if !r.labelText.Visible() || r.labelText.Text != "鉴权方式" {
				t.Errorf("label = %q visible=%v, want 鉴权方式 visible", r.labelText.Text, r.labelText.Visible())
			}
			cySelectTestApprox(t, "label font size", r.labelText.TextSize, 13)
			if !r.labelText.TextStyle.Bold {
				t.Error("label should be bold")
			}
			cySelectTestAssertColor(t, "label color", r.labelText.Color, cySelectTestNRGBA(TokenColor(Text)))
			cySelectTestApprox(t, "frame top with label", r.frameTop, 27)
			cySelectTestApprox(t, "frame widget y", sel.frame.Position().Y, 27)

			// 点击标签区（y < 27）不触发下拉。
			test.TapAt(sel, fyne.NewPos(5, 5))
			if len(w.Canvas().Overlays().List()) != 0 {
				t.Error("tapping label area should not open popup")
			}
			// 点击控件区（y >= 27）展开菜单。
			test.TapAt(sel, fyne.NewPos(5, 35))
			if len(w.Canvas().Overlays().List()) == 0 {
				t.Error("tapping frame area should open native popup")
			}
			w.Canvas().Overlays().Remove(w.Canvas().Overlays().Top())
		})
	}
}

// 补充：下拉箭头主题映射为 caret（chevron），空 Placeholder 回退组件库翻译「请选择」。
func TestCySelect_ChevronAndPlaceholder(t *testing.T) {
	test.NewTempApp(t)

	// 原生 Select 依赖 IconNameArrowDropDown 绘制下拉箭头，须映射为内置 caret 而非 info。
	if got := cyThemeIconName(theme.IconNameArrowDropDown); got != "caret" {
		t.Errorf("IconNameArrowDropDown maps to %q, want caret", got)
	}
	th := NewCyTheme(CyThemeOptions{})
	if res := th.Icon(theme.IconNameArrowDropDown); res == nil || len(res.Content()) == 0 {
		t.Error("dropdown icon resource is empty")
	}

	// 空 Placeholder 回退「请选择」（避免 Fyne 原生 "(Select one)" 未翻译）。
	def := NewCySelect(CySelectOptions{Options: []SelectOption{{Value: "a", Label: "A"}}})
	if def.selectWidget.PlaceHolder != "请选择" {
		t.Errorf("default PlaceHolder = %q, want 请选择", def.selectWidget.PlaceHolder)
	}
	if def.placeholder != "请选择" {
		t.Errorf("default placeholder field = %q, want 请选择", def.placeholder)
	}
	// 显式 Placeholder 保留，不被覆盖。
	custom := NewCySelect(CySelectOptions{Placeholder: "自定义"})
	if custom.selectWidget.PlaceHolder != "自定义" {
		t.Errorf("custom PlaceHolder = %q, want 自定义", custom.selectWidget.PlaceHolder)
	}
}
