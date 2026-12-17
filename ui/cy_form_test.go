package ui

import (
	"bytes"
	"errors"
	"image/color"
	"log"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
)

// ---------------- C29 CyForm 测试辅助 ----------------

type cyFormTestTheme struct {
	fyne.Theme
	bp Breakpoint
}

func (t cyFormTestTheme) Breakpoint() Breakpoint { return t.bp }

func cyFormTestUseBreakpoint(t *testing.T, bp Breakpoint) {
	t.Helper()
	test.ApplyTheme(t, cyFormTestTheme{Theme: test.Theme(), bp: bp})
}

func cyFormTestNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func cyFormTestAssertColor(t *testing.T, name string, got color.Color, want color.NRGBA) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s color is nil, want %+v", name, want)
	}
	if n := cyFormTestNRGBA(got); n != want {
		t.Errorf("%s color = %+v, want %+v", name, n, want)
	}
}

func cyFormTestApprox(t *testing.T, name string, got, want float32) {
	t.Helper()
	if diff := got - want; diff > 0.01 || diff < -0.01 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func cyFormTestLayout(t *testing.T, f *CyForm, size fyne.Size) *cyFormRenderer {
	t.Helper()
	r, ok := test.WidgetRenderer(f).(*cyFormRenderer)
	if !ok {
		t.Fatalf("CyForm renderer type = %T", test.WidgetRenderer(f))
	}
	f.Resize(size)
	r.Layout(size)
	return r
}

func cyFormTestBox(w, h float32) *canvas.Rectangle {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(w, h))
	return r
}

type cyFormTestCases []struct {
	name    string
	bp      Breakpoint
	screen  fyne.Size
	compact bool
}

func cyFormTestBothBreakpoints() cyFormTestCases {
	return cyFormTestCases{
		{"wide_1920x1080", BPWide, fyne.NewSize(1920, 1080), false},
		{"compact_1366x768", BPCompact, fyne.NewSize(1366, 768), true},
	}
}

func cyFormTestPlacement(t *testing.T, r *cyFormRenderer, index int) cySpanPlacement {
	t.Helper()
	p, ok := r.grid.Placement(index)
	if !ok {
		t.Fatalf("grid placement for index %d not found", index)
	}
	return p
}

func cyFormTestContains(objs []fyne.CanvasObject, target fyne.CanvasObject) bool {
	for _, o := range objs {
		if o == target {
			return true
		}
	}
	return false
}

// cyFormTestBuild7 构造规格 B05 口径的 7 字段表单（首个「任务地址」Wide）。
func cyFormTestBuild7(o CyFormOptions) (*CyForm, []*CyInput, *CySelect, *CySwitch) {
	task := NewCyInput(CyInputOptions{Key: "taskUrl", Label: "任务地址", Required: true, PrefixIcon: "link"})
	method := NewCyInput(CyInputOptions{Key: "method", Value: "GET"})
	authOpts := []SelectOption{
		{Value: "token", Label: "Token"},
		{Value: "key", Label: "API Key"},
	}
	auth := NewCySelect(CySelectOptions{Key: "auth", Options: authOpts, Value: "token"})
	cred := NewCyInput(CyInputOptions{Key: "credential", Value: "Bearer demo"})
	interval := NewCyInput(CyInputOptions{Key: "interval", Kind: "number", Value: "30"})
	timeout := NewCyInput(CyInputOptions{Key: "timeout", Kind: "number", Value: "10"})
	auto := NewCySwitch(CySwitchOptions{Key: "autoSync", Checked: true})

	o.Fields = append([]FormField(nil),
		FormField{Field: task, Wide: true},
		FormField{Field: method},
		FormField{Field: auth},
		FormField{Field: cred},
		FormField{Field: interval},
		FormField{Field: timeout},
		FormField{Field: auto},
	)
	if o.Columns == 0 {
		o.Columns = 2
	}
	if o.ColumnGap == 0 {
		o.ColumnGap = 16
	}
	if o.RowGap == 0 {
		o.RowGap = 14
	}
	form := NewCyForm(o)
	return form, []*CyInput{task, method, cred, interval, timeout}, auth, auto
}

// TC-C29-01：7 字段 Columns=2, ColumnGap=16, RowGap=14：首行「任务地址」跨两列；
// 其后字段两列等宽排列；列间距 16、行间距 14；动作栏在字段下方。
func TestCyForm_TC_C29_01(t *testing.T) {
	for _, tc := range cyFormTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyFormTestUseBreakpoint(t, tc.bp)

			action := cyFormTestBox(96, 36)
			form, inputs, _, _ := cyFormTestBuild7(CyFormOptions{
				Columns:   2,
				ColumnGap: 16,
				RowGap:    14,
				Actions:   []fyne.CanvasObject{action},
			})
			const width float32 = 720
			r := cyFormTestLayout(t, form, fyne.NewSize(width, 600))

			if form.columns != 2 {
				t.Fatalf("columns = %d, want 2", form.columns)
			}
			cyFormTestApprox(t, "columnGap", form.columnGap, 16)
			cyFormTestApprox(t, "rowGap", form.rowGap, 14)

			// 默认 Padding={0,4,0,0}（上/右/下/左）→ 字段区宽 = 宽 - 4。
			innerW := width - 4
			cyFormTestApprox(t, "grid width", r.gridWidth, innerW)
			colW := (innerW - 16) / 2

			p0 := cyFormTestPlacement(t, r, 0)
			if p0.Row != 0 || p0.Col != 0 {
				t.Errorf("wide field row/col = (%d,%d), want (0,0)", p0.Row, p0.Col)
			}
			if p0.Span != 2 {
				t.Errorf("wide field span = %d, want 2", p0.Span)
			}
			cyFormTestApprox(t, "wide field x", p0.X, 0)
			cyFormTestApprox(t, "wide field y", p0.Y, 0)
			cyFormTestApprox(t, "wide field w", p0.W, innerW)
			cyFormTestApprox(t, "wide field h", p0.H, inputs[0].CanvasObject().MinSize().Height)

			// 其后 6 个字段：两列等宽排列，依次落在 row 1..3 的 col 0/1。
			wantRow := []int{1, 1, 2, 2, 3, 3}
			wantCol := []int{0, 1, 0, 1, 0, 1}
			for i := 1; i <= 6; i++ {
				p := cyFormTestPlacement(t, r, i)
				if p.Span != 1 {
					t.Errorf("field %d span = %d, want 1", i, p.Span)
				}
				if p.Row != wantRow[i-1] || p.Col != wantCol[i-1] {
					t.Errorf("field %d row/col = (%d,%d), want (%d,%d)", i, p.Row, p.Col, wantRow[i-1], wantCol[i-1])
				}
				cyFormTestApprox(t, "two-col field width", p.W, colW)
				if p.Col == 0 {
					cyFormTestApprox(t, "col0 field x", p.X, 0)
				} else {
					cyFormTestApprox(t, "col1 field x", p.X, colW+16)
				}
			}

			// 列间距 16：同行第二列 X - (第一列 X + 第一列宽) = 16。
			p1, p2 := cyFormTestPlacement(t, r, 1), cyFormTestPlacement(t, r, 2)
			cyFormTestApprox(t, "column gap row1", p2.X-(p1.X+p1.W), 16)
			p3, p4 := cyFormTestPlacement(t, r, 3), cyFormTestPlacement(t, r, 4)
			cyFormTestApprox(t, "column gap row2", p4.X-(p3.X+p3.W), 16)
			p5, p6 := cyFormTestPlacement(t, r, 5), cyFormTestPlacement(t, r, 6)
			cyFormTestApprox(t, "column gap row3", p6.X-(p5.X+p5.W), 16)

			// 行间距 14：下一行 Y - 上一行 (Y+H) = 14。
			cyFormTestApprox(t, "row gap 0->1", p1.Y-(p0.Y+p0.H), 14)
			cyFormTestApprox(t, "row gap 1->2", p3.Y-(p1.Y+p1.H), 14)
			cyFormTestApprox(t, "row gap 2->3", p5.Y-(p3.Y+p3.H), 14)

			// 字段对象被移动到网格实际坐标（左侧 Padding 0、上侧 Padding 0）。
			obj1 := inputs[1].CanvasObject()
			cyFormTestApprox(t, "field1 x", obj1.Position().X, 0)
			cyFormTestApprox(t, "field1 y", obj1.Position().Y, p1.Y)
			cyFormTestApprox(t, "field1 w", obj1.Size().Width, colW)
			cyFormTestApprox(t, "field1 h", obj1.Size().Height, p1.H)
			cyFormTestApprox(t, "field0 w", inputs[0].CanvasObject().Size().Width, innerW)

			// 动作栏位于字段网格下方（上外边距 16）。
			if len(form.actions) != 1 || form.actions[0] != action {
				t.Fatalf("actions = %v, want [action]", form.actions)
			}
			cyFormTestApprox(t, "action top", r.actionTop, r.gridHeight+16)
			cyFormTestApprox(t, "action height", r.actionHeight, 1+2*14+36)
			cyFormTestApprox(t, "line y", r.actionLine.Position().Y, r.actionTop)
			cyFormTestApprox(t, "line width", r.actionLine.Size().Width, width)
			cyFormTestApprox(t, "line height", r.actionLine.Size().Height, 1)
			cyFormTestAssertColor(t, "line color", r.actionLine.FillColor, cyFormTestNRGBA(TokenColor(Border)))
			lastBottom := p5.Y + p5.H
			if r.actionTop <= lastBottom {
				t.Errorf("action top = %v, want below last field bottom %v", r.actionTop, lastBottom)
			}
			cyFormTestApprox(t, "single action x (end)", action.Position().X, width-16-96)
			cyFormTestApprox(t, "single action y", action.Position().Y, r.actionTop+1+14)
		})
	}
}

// TC-C29-02：任务地址为空且 Required=true：Validate() false；仅任务地址出现错误行「请填写任务地址」；
// 其余字段不置错；OnSubmit 未调用。
func TestCyForm_TC_C29_02(t *testing.T) {
	for _, tc := range cyFormTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyFormTestUseBreakpoint(t, tc.bp)

			submitted := 0
			form, inputs, auth, sw := cyFormTestBuild7(CyFormOptions{
				OnSubmit: func() { submitted++ },
			})
			r := cyFormTestLayout(t, form, fyne.NewSize(720, 600))
			_ = r

			if ok := form.Validate(); ok {
				t.Fatal("Validate() = true, want false with empty required taskUrl")
			}
			if len(form.errors) != 1 {
				t.Fatalf("form.errors = %+v, want 1 entry", form.errors)
			}
			if form.errors[0].key != "taskUrl" || form.errors[0].msg != "请填写任务地址" {
				t.Errorf("form.errors[0] = %+v, want {taskUrl 请填写任务地址}", form.errors[0])
			}
			if form.firstErrorKey != "taskUrl" || form.firstErrorMsg != "请填写任务地址" {
				t.Errorf("firstError = (%q,%q), want (taskUrl,请填写任务地址)", form.firstErrorKey, form.firstErrorMsg)
			}
			if submitted != 0 {
				t.Errorf("OnSubmit calls = %d, want 0", submitted)
			}

			// 仅任务地址字段出现错误行。
			task := inputs[0]
			if task.errorMsg != "请填写任务地址" {
				t.Errorf("taskUrl errorMsg = %q, want 请填写任务地址", task.errorMsg)
			}
			ir := test.WidgetRenderer(task).(*cyInputRenderer)
			ir.Layout(task.Size())
			if !ir.errorText.Visible() {
				t.Error("taskUrl error line should be visible")
			}
			if ir.errorText.Text != "请填写任务地址" {
				t.Errorf("taskUrl error text = %q, want 请填写任务地址", ir.errorText.Text)
			}
			for i := 1; i < len(inputs); i++ {
				if inputs[i].errorMsg != "" {
					t.Errorf("field %q should not have error, got %q", inputs[i].FieldKey(), inputs[i].errorMsg)
				}
				other := test.WidgetRenderer(inputs[i]).(*cyInputRenderer)
				other.Layout(inputs[i].Size())
				if other.errorText.Visible() {
					t.Errorf("field %q error line should be hidden", inputs[i].FieldKey())
				}
			}
			if auth.errorMsg != "" {
				t.Errorf("select auth errorMsg = %q, want empty", auth.errorMsg)
			}
			if sw.checked != true {
				t.Error("switch state should be untouched by Validate")
			}

			// Submit 仍因校验失败不调用 OnSubmit。
			form.Submit()
			if submitted != 0 {
				t.Errorf("OnSubmit calls after Submit = %d, want 0", submitted)
			}
		})
	}
}

// TC-C29-03：所有字段合法时 Submit() → Validate() true；OnSubmit 调用一次。
func TestCyForm_TC_C29_03(t *testing.T) {
	for _, tc := range cyFormTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyFormTestUseBreakpoint(t, tc.bp)

			submitted := 0
			form, inputs, _, _ := cyFormTestBuild7(CyFormOptions{
				OnSubmit: func() { submitted++ },
			})
			inputs[0].SetValue("http://192.168.1.20/api/print")
			cyFormTestLayout(t, form, fyne.NewSize(720, 600))

			if ok := form.Validate(); !ok {
				t.Fatalf("Validate() = false, errors = %+v", form.errors)
			}
			if len(form.errors) != 0 || form.firstErrorKey != "" || form.firstErrorMsg != "" {
				t.Errorf("successful Validate left errors: %+v first=(%q,%q)", form.errors, form.firstErrorKey, form.firstErrorMsg)
			}
			if submitted != 0 {
				t.Errorf("Validate() alone should not call OnSubmit, calls = %d", submitted)
			}

			form.Submit()
			if submitted != 1 {
				t.Errorf("OnSubmit calls = %d, want 1", submitted)
			}
			// Submit 内部重跑校验仍为通过，不产生错误。
			if len(form.errors) != 0 {
				t.Errorf("errors after Submit = %+v, want empty", form.errors)
			}
		})
	}
}

// TC-C29-04：任务地址非法（ValidateFn 返回错误）时 Submit()：OnSubmit 不调用；地址字段错误行显示对应错误。
func TestCyForm_TC_C29_04(t *testing.T) {
	for _, tc := range cyFormTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyFormTestUseBreakpoint(t, tc.bp)

			const wantMsg = "请输入以 http:// 或 https:// 开头的任务地址"
			submitted := 0
			urlErr := errors.New(wantMsg)
			task := NewCyInput(CyInputOptions{
				Key:      "taskUrl",
				Label:    "任务地址",
				Required: true,
				Value:    "ftp://192.168.1.20",
				ValidateFn: func(v string) error {
					if !strings.HasPrefix(v, "http://") && !strings.HasPrefix(v, "https://") {
						return urlErr
					}
					return nil
				},
			})
			form := NewCyForm(CyFormOptions{
				Fields: []FormField{
					{Field: task, Wide: true},
					{Field: NewCyInput(CyInputOptions{Key: "method", Value: "GET"})},
					{Field: NewCyInput(CyInputOptions{Key: "credential", Value: "Bearer demo"})},
				},
				Columns:  2,
				OnSubmit: func() { submitted++ },
			})
			cyFormTestLayout(t, form, fyne.NewSize(720, 400))

			form.Submit()

			if submitted != 0 {
				t.Errorf("OnSubmit calls = %d, want 0 for invalid taskUrl", submitted)
			}
			if task.errorMsg != wantMsg {
				t.Errorf("taskUrl errorMsg = %q, want %q", task.errorMsg, wantMsg)
			}
			ir := test.WidgetRenderer(task).(*cyInputRenderer)
			ir.Layout(task.Size())
			if !ir.errorText.Visible() || ir.errorText.Text != wantMsg {
				t.Errorf("taskUrl error line visible=%v text=%q, want visible with %q", ir.errorText.Visible(), ir.errorText.Text, wantMsg)
			}
			if len(form.errors) != 1 || form.errors[0].key != "taskUrl" || form.errors[0].msg != wantMsg {
				t.Errorf("form.errors = %+v, want [{taskUrl %q}]", form.errors, wantMsg)
			}
			if form.firstErrorKey != "taskUrl" || form.firstErrorMsg != wantMsg {
				t.Errorf("firstError = (%q,%q), want (taskUrl,%q)", form.firstErrorKey, form.firstErrorMsg, wantMsg)
			}

			// 修正地址后 Submit 通过并调用 OnSubmit 一次，错误行清除。
			task.SetValue("https://192.168.1.20/api")
			form.Submit()
			if submitted != 1 {
				t.Errorf("OnSubmit calls after fix = %d, want 1", submitted)
			}
			if task.errorMsg != "" || len(form.errors) != 0 {
				t.Errorf("errors after fix: field=%q form=%+v, want empty", task.errorMsg, form.errors)
			}
		})
	}
}

// TC-C29-05：已有错误时 ClearErrors() 清除全部字段错误行；再次 Validate() 重新逐字段校验。
func TestCyForm_TC_C29_05(t *testing.T) {
	for _, tc := range cyFormTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyFormTestUseBreakpoint(t, tc.bp)

			urlIn := NewCyInput(CyInputOptions{Key: "taskUrl", Label: "任务地址", Required: true})
			credIn := NewCyInput(CyInputOptions{Key: "credential", Label: "凭据", Required: true})
			okIn := NewCyInput(CyInputOptions{Key: "method", Value: "GET"})
			form := NewCyForm(CyFormOptions{
				Fields: []FormField{
					{Field: urlIn},
					{Field: credIn},
					{Field: okIn},
				},
				Columns: 2,
			})
			cyFormTestLayout(t, form, fyne.NewSize(720, 400))

			// 两个必填字段为空 → 两个字段都置错。
			if form.Validate() {
				t.Fatal("Validate() = true, want false")
			}
			if len(form.errors) != 2 {
				t.Fatalf("form.errors = %+v, want 2 entries", form.errors)
			}
			if urlIn.errorMsg == "" || credIn.errorMsg == "" {
				t.Fatalf("both fields should show error, got url=%q cred=%q", urlIn.errorMsg, credIn.errorMsg)
			}
			if okIn.errorMsg != "" {
				t.Errorf("valid field errorMsg = %q, want empty", okIn.errorMsg)
			}

			form.ClearErrors()

			for i, in := range []*CyInput{urlIn, credIn, okIn} {
				if in.errorMsg != "" {
					t.Errorf("field %d errorMsg = %q after ClearErrors, want empty", i, in.errorMsg)
				}
				ir := test.WidgetRenderer(in).(*cyInputRenderer)
				ir.Layout(in.Size())
				if ir.errorText.Visible() {
					t.Errorf("field %d error line still visible after ClearErrors", i)
				}
			}
			if len(form.errors) != 0 || form.firstErrorKey != "" || form.firstErrorMsg != "" {
				t.Errorf("form errors not cleared: %+v first=(%q,%q)", form.errors, form.firstErrorKey, form.firstErrorMsg)
			}

			// 再次 Validate 重新逐字段校验 → 两个空必填字段重新置错。
			if form.Validate() {
				t.Fatal("Validate() after ClearErrors = true, want false")
			}
			if len(form.errors) != 2 {
				t.Errorf("form.errors after revalidate = %+v, want 2 entries", form.errors)
			}
			if urlIn.errorMsg != "请填写任务地址" || credIn.errorMsg != "请填写凭据" {
				t.Errorf("errors after revalidate: url=%q cred=%q", urlIn.errorMsg, credIn.errorMsg)
			}
			if form.firstErrorKey != "taskUrl" {
				t.Errorf("firstErrorKey = %q, want taskUrl (field order)", form.firstErrorKey)
			}
			ir := test.WidgetRenderer(urlIn).(*cyInputRenderer)
			ir.Layout(urlIn.Size())
			if !ir.errorText.Visible() {
				t.Error("taskUrl error line should be visible again after revalidate")
			}
		})
	}
}

// TC-C29-06：按字段键 SetFieldError("taskUrl","地址无效")：仅该字段显示错误行，其他字段不受影响；
// SetFieldError("taskUrl","") 清除。
func TestCyForm_TC_C29_06(t *testing.T) {
	for _, tc := range cyFormTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyFormTestUseBreakpoint(t, tc.bp)

			urlIn := NewCyInput(CyInputOptions{Key: "taskUrl", Label: "任务地址", Value: "http://x"})
			credIn := NewCyInput(CyInputOptions{Key: "credential", Label: "凭据", Value: "Bearer demo"})
			form := NewCyForm(CyFormOptions{
				Fields:  []FormField{{Field: urlIn}, {Field: credIn}},
				Columns: 2,
			})
			cyFormTestLayout(t, form, fyne.NewSize(720, 300))

			form.SetFieldError("taskUrl", "地址无效")

			if urlIn.errorMsg != "地址无效" {
				t.Errorf("taskUrl errorMsg = %q, want 地址无效", urlIn.errorMsg)
			}
			ir := test.WidgetRenderer(urlIn).(*cyInputRenderer)
			ir.Layout(urlIn.Size())
			if !ir.errorText.Visible() || ir.errorText.Text != "地址无效" {
				t.Errorf("taskUrl error line visible=%v text=%q, want visible 地址无效", ir.errorText.Visible(), ir.errorText.Text)
			}
			if credIn.errorMsg != "" {
				t.Errorf("credential errorMsg = %q, want empty (unaffected)", credIn.errorMsg)
			}
			cr := test.WidgetRenderer(credIn).(*cyInputRenderer)
			cr.Layout(credIn.Size())
			if cr.errorText.Visible() {
				t.Error("credential error line should stay hidden")
			}
			if len(form.errors) != 1 || form.errors[0].key != "taskUrl" || form.errors[0].msg != "地址无效" {
				t.Errorf("form.errors = %+v, want [{taskUrl 地址无效}]", form.errors)
			}
			if form.firstErrorKey != "taskUrl" || form.firstErrorMsg != "地址无效" {
				t.Errorf("firstError = (%q,%q), want (taskUrl,地址无效)", form.firstErrorKey, form.firstErrorMsg)
			}

			form.SetFieldError("taskUrl", "")

			if urlIn.errorMsg != "" {
				t.Errorf("taskUrl errorMsg = %q after clear, want empty", urlIn.errorMsg)
			}
			ir.Layout(urlIn.Size())
			if ir.errorText.Visible() {
				t.Error("taskUrl error line should be hidden after SetFieldError empty")
			}
			if len(form.errors) != 0 || form.firstErrorKey != "" || form.firstErrorMsg != "" {
				t.Errorf("form errors after clear = %+v first=(%q,%q)", form.errors, form.firstErrorKey, form.firstErrorMsg)
			}

			// 未匹配的键记日志且不影响任何字段。
			var buf bytes.Buffer
			old := log.Writer()
			log.SetOutput(&buf)
			form.SetFieldError("no-such-key", "x")
			log.SetOutput(old)
			if urlIn.errorMsg != "" || credIn.errorMsg != "" {
				t.Error("unknown key SetFieldError should not touch fields")
			}
			if !strings.Contains(buf.String(), "unknown field key") {
				t.Errorf("log = %q, want unknown field key warning", buf.String())
			}
		})
	}
}

// TC-C29-07：Actions:[a,b,nil,c], ActionsAlign="between"：a、b 靠左相邻，c 靠右，nil 处为弹性空白；
// 动作栏上边框 1px、上外边距 16、内边距 14×16。
func TestCyForm_TC_C29_07(t *testing.T) {
	for _, tc := range cyFormTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyFormTestUseBreakpoint(t, tc.bp)

			a := cyFormTestBox(80, 36)
			b := cyFormTestBox(90, 36)
			c := cyFormTestBox(70, 36)
			form := NewCyForm(CyFormOptions{
				Fields:       []FormField{{Field: NewCyInput(CyInputOptions{Key: "taskUrl", Value: "x"})}},
				Columns:      1,
				Actions:      []fyne.CanvasObject{a, b, nil, c},
				ActionsAlign: "between",
			})
			const width float32 = 600
			r := cyFormTestLayout(t, form, fyne.NewSize(width, 400))

			// 动作栏本体：上边框 1px border、上外边距 16、内边距 14×16。
			cyFormTestApprox(t, "action top", r.actionTop, r.gridHeight+16)
			cyFormTestApprox(t, "action height", r.actionHeight, 1+2*14+36)
			cyFormTestApprox(t, "line y", r.actionLine.Position().Y, r.actionTop)
			cyFormTestApprox(t, "line x", r.actionLine.Position().X, 0)
			cyFormTestApprox(t, "line width", r.actionLine.Size().Width, width)
			cyFormTestApprox(t, "line height", r.actionLine.Size().Height, 1)
			cyFormTestAssertColor(t, "line color", r.actionLine.FillColor, cyFormTestNRGBA(TokenColor(Border)))
			if !r.actionLine.Visible() {
				t.Error("action top border line should be visible")
			}
			cyFormTestApprox(t, "action content y", r.actionContentY, r.actionTop+1+14)

			// 横向：left pad 16、right pad 16、按钮间距 10、nil 弹性空白 = innerW - Σ按钮宽 - 3*10。
			innerW := width - 2*16
			spacerW := innerW - (80 + 90 + 70) - 3*10
			cyFormTestApprox(t, "a x", a.Position().X, 16)
			cyFormTestApprox(t, "b x", b.Position().X, 16+80+10)
			cyFormTestApprox(t, "flex space", c.Position().X-(b.Position().X+b.Size().Width), spacerW+2*10)
			cyFormTestApprox(t, "c x", c.Position().X, 16+innerW-70)
			cyFormTestApprox(t, "c right edge", c.Position().X+c.Size().Width, width-16)
			if a.Position().X < 16 {
				t.Errorf("a x = %v violates left padding 16", a.Position().X)
			}
			if b.Position().X <= a.Position().X+a.Size().Width {
				t.Error("b should be to the right of a without overlap")
			}
			if c.Position().X <= b.Position().X+b.Size().Width {
				t.Error("c should be pushed to the right by nil spacer")
			}
			// 纵向：内容区顶部 = actionTop + 1 + 14；按钮高度 36 垂直居中于 maxH=36。
			cyFormTestApprox(t, "a y", a.Position().Y, r.actionTop+1+14)
			cyFormTestApprox(t, "b y", b.Position().Y, r.actionTop+1+14)
			cyFormTestApprox(t, "c y", c.Position().Y, r.actionTop+1+14)
			cyFormTestApprox(t, "a height", a.Size().Height, 36)
			cyFormTestApprox(t, "a width", a.Size().Width, 80)

			// nil 不作为子对象进入渲染对象列表，但三个按钮均在。
			objs := r.Objects()
			if !cyFormTestContains(objs, a) || !cyFormTestContains(objs, b) || !cyFormTestContains(objs, c) {
				t.Error("renderer objects should contain a, b, c")
			}
			for _, o := range objs {
				if o == nil {
					t.Error("renderer objects must not contain nil")
				}
			}
			cyFormTestApprox(t, "total height", r.totalHeight, r.actionTop+r.actionHeight)
		})
	}
}

// TC-C29-08：已构建表单调用 AddField(newField, true)：
// 新字段追加到网格末尾并独占一行；既有字段引用与值不变。
func TestCyForm_TC_C29_08(t *testing.T) {
	for _, tc := range cyFormTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyFormTestUseBreakpoint(t, tc.bp)

			f0 := NewCyInput(CyInputOptions{Key: "method", Value: "GET"})
			f1 := NewCyInput(CyInputOptions{Key: "auth", Value: "token"})
			form := NewCyForm(CyFormOptions{
				Fields:  []FormField{{Field: f0}, {Field: f1}},
				Columns: 2,
			})
			const width float32 = 600
			r := cyFormTestLayout(t, form, fyne.NewSize(width, 400))

			obj0, obj1 := f0.CanvasObject(), f1.CanvasObject()
			p0Before := cyFormTestPlacement(t, r, 0)
			p1Before := cyFormTestPlacement(t, r, 1)
			if len(form.fields) != 2 || len(r.fieldObjs) != 2 {
				t.Fatalf("precondition fields=%d fieldObjs=%d, want 2/2", len(form.fields), len(r.fieldObjs))
			}

			newField := NewCyInput(CyInputOptions{Key: "remark", Required: true, Value: "备注内容"})
			form.AddField(newField, true)

			// 字段引用与值不变。
			if len(form.fields) != 3 {
				t.Fatalf("fields len = %d, want 3", len(form.fields))
			}
			if form.fields[0].Field != CyField(f0) || form.fields[1].Field != CyField(f1) {
				t.Error("existing field references changed after AddField")
			}
			if form.fields[2].Field != CyField(newField) || !form.fields[2].Wide {
				t.Errorf("appended field = %+v, want newField with Wide=true", form.fields[2])
			}
			if f0.Value() != "GET" || f1.Value() != "token" || newField.Value() != "备注内容" {
				t.Errorf("field values changed: f0=%q f1=%q new=%q", f0.Value(), f1.Value(), newField.Value())
			}
			if f0.CanvasObject() != obj0 || f1.CanvasObject() != obj1 {
				t.Error("existing field canvas objects changed after AddField")
			}

			// 新字段独占一行追加在末尾。
			if len(r.fieldObjs) != 3 || r.fieldObjs[2] != newField.CanvasObject() {
				t.Fatalf("fieldObjs = %v, want 3 with newField last", r.fieldObjs)
			}
			if !cyFormTestContains(r.Objects(), newField.CanvasObject()) {
				t.Error("renderer objects should contain newField object")
			}
			p0After := cyFormTestPlacement(t, r, 0)
			p1After := cyFormTestPlacement(t, r, 1)
			if p0After != p0Before || p1After != p1Before {
				t.Errorf("existing placements changed: before %+v/%+v after %+v/%+v", p0Before, p1Before, p0After, p1After)
			}
			p2 := cyFormTestPlacement(t, r, 2)
			if p2.Span != 2 {
				t.Errorf("new field span = %d, want 2 (wide)", p2.Span)
			}
			if p2.Row != 1 || p2.Col != 0 {
				t.Errorf("new field row/col = (%d,%d), want (1,0)", p2.Row, p2.Col)
			}
			cyFormTestApprox(t, "new field x", p2.X, 0)
			cyFormTestApprox(t, "new field w", p2.W, r.gridWidth)
			cyFormTestApprox(t, "new field y", p2.Y, p0Before.Y+p0Before.H+14)

			// 重新布局后对象实际位置随之更新。
			form.Resize(fyne.NewSize(width, 400))
			r.Layout(fyne.NewSize(width, 400))
			newObj := newField.CanvasObject()
			cyFormTestApprox(t, "new object y", newObj.Position().Y, p2.Y)
			cyFormTestApprox(t, "new object x", newObj.Position().X, 0)
			cyFormTestApprox(t, "new object w", newObj.Size().Width, p2.W)

			// nil 字段安全忽略。
			form.AddField(nil, true)
			if len(form.fields) != 3 {
				t.Errorf("AddField(nil) appended field: len = %d, want 3", len(form.fields))
			}
		})
	}
}

// TC-C29-09：Columns 0 / 9 取 1 / 3，RowGap 2 / 40 取 8 / 20，不 panic。
func TestCyForm_TC_C29_09(t *testing.T) {
	for _, tc := range cyFormTestBothBreakpoints() {
		t.Run(tc.name, func(t *testing.T) {
			test.NewTempApp(t)
			cyFormTestUseBreakpoint(t, tc.bp)

			low := NewCyForm(CyFormOptions{
				Fields:    []FormField{{Field: NewCyInput(CyInputOptions{Key: "a"})}, {Field: NewCyInput(CyInputOptions{Key: "b"})}},
				Columns:   0,
				ColumnGap: 2,
				RowGap:    2,
			})
			if low.columns != 1 {
				t.Errorf("Columns 0 → %d, want 1", low.columns)
			}
			cyFormTestApprox(t, "RowGap 2 →", low.rowGap, 8)
			cyFormTestApprox(t, "ColumnGap 2 →", low.columnGap, 8)
			rl := cyFormTestLayout(t, low, fyne.NewSize(500, 300))
			p0 := cyFormTestPlacement(t, rl, 0)
			p1 := cyFormTestPlacement(t, rl, 1)
			if p1.Row != 1 || p0.Row != 0 {
				t.Errorf("Columns 1 rows = (%d,%d), want (0,1)", p0.Row, p1.Row)
			}
			cyFormTestApprox(t, "single column width", p0.W, 500-4)
			cyFormTestApprox(t, "row gap clamped low", p1.Y-(p0.Y+p0.H), 8)

			high := NewCyForm(CyFormOptions{
				Fields:    []FormField{{Field: NewCyInput(CyInputOptions{Key: "a"})}, {Field: NewCyInput(CyInputOptions{Key: "b"})}},
				Columns:   9,
				ColumnGap: 40,
				RowGap:    40,
			})
			if high.columns != 3 {
				t.Errorf("Columns 9 → %d, want 3", high.columns)
			}
			cyFormTestApprox(t, "RowGap 40 →", high.rowGap, 20)
			cyFormTestApprox(t, "ColumnGap 40 →", high.columnGap, 20)
			rh := cyFormTestLayout(t, high, fyne.NewSize(500, 300))
			q0 := cyFormTestPlacement(t, rh, 0)
			q1 := cyFormTestPlacement(t, rh, 1)
			innerW := float32(500 - 4)
			colW := (innerW - 2*20) / 3
			cyFormTestApprox(t, "three-col width", q0.W, colW)
			cyFormTestApprox(t, "three-col gap", q1.X-(q0.X+q0.W), 20)
			if q0.Row != 0 || q1.Row != 0 || q1.Col != 1 {
				t.Errorf("Columns 3 layout = row(%d,%d) col(%d,%d)", q0.Row, q1.Row, q0.Col, q1.Col)
			}

			// ColumnGap / RowGap 零值回退 14。
			def := NewCyForm(CyFormOptions{Columns: 2})
			cyFormTestApprox(t, "default ColumnGap", def.columnGap, 14)
			cyFormTestApprox(t, "default RowGap", def.rowGap, 14)
			// Padding 零值回退 {0,4,0,0}，各分量钳制 0–20。
			if def.padding != ([4]float32{0, 4, 0, 0}) {
				t.Errorf("default Padding = %v, want {0,4,0,0}", def.padding)
			}
			pad := NewCyForm(CyFormOptions{Padding: [4]float32{-5, 30, 0, 21}})
			if pad.padding != ([4]float32{0, 20, 0, 20}) {
				t.Errorf("clamped Padding = %v, want {0,20,0,20}", pad.padding)
			}
		})
	}
}

// 额外核对：错误汇总（ShowErrorSummary=true）以「；」拼接全部错误显示在动作栏上方；
// ActionsAlign start/end 的布局与未知取值回退 end。
func TestCyForm_Extra_SummaryAndAligns(t *testing.T) {
	test.NewTempApp(t)
	cyFormTestUseBreakpoint(t, BPWide)

	mk := func() (*CyForm, *CyInput, *CyInput) {
		a := NewCyInput(CyInputOptions{Key: "taskUrl", Label: "任务地址", Required: true})
		b := NewCyInput(CyInputOptions{Key: "credential", Label: "凭据", Required: true})
		f := NewCyForm(CyFormOptions{
			Fields:           []FormField{{Field: a}, {Field: b}},
			Columns:          2,
			ShowErrorSummary: true,
			Actions:          []fyne.CanvasObject{cyFormTestBox(60, 30)},
		})
		return f, a, b
	}

	form, _, _ := mk()
	r := cyFormTestLayout(t, form, fyne.NewSize(600, 400))
	if form.Validate() {
		t.Fatal("Validate() = true, want false")
	}
	r.Layout(fyne.NewSize(600, 400))
	if !r.summaryVisible || !r.summaryText.Visible() {
		t.Fatal("summary should be visible with ShowErrorSummary=true and errors")
	}
	wantSummary := "请填写任务地址；请填写凭据"
	if r.summaryText.Text != wantSummary {
		t.Errorf("summary text = %q, want %q", r.summaryText.Text, wantSummary)
	}
	cyFormTestApprox(t, "summary font size", r.summaryText.TextSize, 12.5)
	cyFormTestAssertColor(t, "summary color", r.summaryText.Color, cyFormTestNRGBA(TokenColor(StatusBlocked)))
	// 汇总位于动作栏上方，动作栏上移。
	if r.summaryTop+r.summaryHeight >= r.actionTop {
		t.Errorf("summary bottom %v should be above action top %v", r.summaryTop+r.summaryHeight, r.actionTop)
	}
	if r.actionTop <= r.gridHeight+16 {
		t.Errorf("action top = %v, want pushed down by summary above %v", r.actionTop, r.gridHeight+16)
	}

	form.ClearErrors()
	r.Layout(fyne.NewSize(600, 400))
	if r.summaryVisible || r.summaryText.Visible() || r.summaryText.Text != "" {
		t.Errorf("summary should hide after ClearErrors: visible=%v text=%q", r.summaryText.Visible(), r.summaryText.Text)
	}

	// ActionsAlign "start"：按钮从左侧内边距 16 起依次排列，nil 仅跳过。
	alignCase := func(align string, wantXs [3]float32) {
		t.Helper()
		a, b, c := cyFormTestBox(60, 30), cyFormTestBox(70, 30), cyFormTestBox(50, 30)
		f := NewCyForm(CyFormOptions{
			Fields:       []FormField{{Field: NewCyInput(CyInputOptions{Key: "x", Value: "1"})}},
			Columns:      1,
			Actions:      []fyne.CanvasObject{a, nil, b, c},
			ActionsAlign: align,
		})
		rr := cyFormTestLayout(t, f, fyne.NewSize(600, 300))
		if a.Position().X != wantXs[0] || b.Position().X != wantXs[1] || c.Position().X != wantXs[2] {
			t.Errorf("align %q xs = (%v,%v,%v), want %v", align, a.Position().X, b.Position().X, c.Position().X, wantXs)
		}
		_ = rr
	}
	// start: a@16, b@16+60+10=86, c@86+70+10=166（nil 跳过）。
	alignCase("start", [3]float32{16, 86, 166})
	// end: totalW=180, gaps=2*10=20 → startX = 16 + (600-32) - 180 - 20 = 384。
	alignCase("end", [3]float32{384, 454, 534})
	// 未知 ActionsAlign 回退 end，与 end 相同。
	alignCase("justify-x", [3]float32{384, 454, 534})
	formUnknown := NewCyForm(CyFormOptions{ActionsAlign: "weird"})
	if formUnknown.actionsAlign != "end" {
		t.Errorf("unknown ActionsAlign fallback = %q, want end", formUnknown.actionsAlign)
	}
	formDefault := NewCyForm(CyFormOptions{})
	if formDefault.actionsAlign != "end" || formDefault.columns != 1 {
		t.Errorf("defaults = (align %q, columns %d), want (end, 1)", formDefault.actionsAlign, formDefault.columns)
	}
}
