# 扩展规范（新增 / 修改组件）

本文档约定在 TriwinFyneWidget 中新增或修改组件时的流程、编码规范与验收清单。目标是在保持目录简洁的前提下，让组件行为、主题适配与文档保持一致。

## 1. 先做归属判断

1. **能否扩展现有组件？** 如只是增加样式选项，优先为现有组件增加 `Option` 或 `SetXxx` 方法，避免重复造组件。
2. **属于哪个分类？** 参考 [architecture.md](architecture.md) 的分类表，按交互语义归入 `button` / `display` / `input` / `feedback` / `layout` / `navigation`。
3. **是否需要新分类？** 仅当职责明显无法归入现有分类时新增目录 `widget/<category>/`，并同时：
   - 新建 `doc.go` 写明分类职责与包名冲突提示（如适用）；
   - 更新 `docs/architecture.md` 分类表、`README.md` 组件清单与 `docs/components.md`。
4. **是否跨分类复用？** 禁止组件包之间互相导入。公共令牌放 `theme`；纯实现细节放 `internal/`。

## 2. 文件与命名规范

| 项目 | 约定 |
| --- | --- |
| 目录 / 包名 | 小写单词，与目录名一致；如 `widget/display` → `package display` |
| 文件名 | 组件实现 `card.go`、`search.go`；包文档 `doc.go`；测试 `*_test.go` |
| 类型名 | 大驼峰，避免与包名重复（`display.Card` 而非 `display.DisplayCard`） |
| 构造函数 | `New<Type>(...) *<Type>`；无状态预设用语义名如 `button.Primary` |
| 选项 | `type Option func(*widget.Button)` + `WithXxx(...) Option`（构造器封装场景） |
| setter | `SetXxx(...)`，更新状态后必须调用 `Refresh()` |
| 语义枚举 | 优先复用 `theme.Tone`；确实需要新枚举时提供 `String()` 便于调试 |
| 文档注释 | 所有导出符号必须有 Go doc 注释（中文），说明行为、边界与可空参数 |

与 Fyne 同名的类型（如 `Card`）需要在注释和组件手册中写清与原生控件的差异。

## 3. 自定义 Widget 实现规范

推荐骨架：

```go
type Example struct {
	widget.BaseWidget

	text string
}

func NewExample(text string) *Example {
	e := &Example{text: text}
	e.ExtendBaseWidget(e)
	return e
}

func (e *Example) SetText(text string) {
	e.text = text
	e.Refresh()
}

func (e *Example) CreateRenderer() fyne.WidgetRenderer {
	r := &exampleRenderer{
		widget: e,
		root:   container.NewVBox(),
	}
	r.Refresh()
	return r
}

type exampleRenderer struct {
	widget *Example
	root   *fyne.Container
}

func (r *exampleRenderer) Refresh() {
	r.root.Objects = []fyne.CanvasObject{
		widget.NewLabel(r.widget.text),
	}
	r.root.Refresh()
}

func (r *exampleRenderer) Layout(size fyne.Size) { r.root.Resize(size) }
func (r *exampleRenderer) MinSize() fyne.Size    { return r.root.MinSize() }
func (r *exampleRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.root}
}
func (r *exampleRenderer) Destroy() {}
```

硬性要求：

- [ ] 嵌入 `widget.BaseWidget`，构造函数调用 `ExtendBaseWidget`。
- [ ] 所有可变状态未导出；外部只能经 `SetXxx` 修改并触发 `Refresh()`。
- [ ] 不保存 `fyne.App` / `fyne.Window` 引用，不启动 goroutine，不使用包级可变全局状态。
- [ ] 渲染器实现 `Destroy`、`Layout`、`MinSize`、`Refresh`、`Objects` 五个方法。
- [ ] `Layout` 内只做 `Resize` / `Move`，不得调用 `Refresh`。
- [ ] `Refresh` 中重建对象树后重新赋值 `root.Objects` 并 `root.Refresh()`，确保布局按当前尺寸执行。
- [ ] 颜色来自主题令牌或 `theme.ToneColor` / `ToneBackground`，不写死业务色值（透明色除外）。
- [ ] 间距、圆角等尺寸优先使用 Fyne `SizeName*` 常量；必要的最小尺寸定义为有注释的包级常量。
- [ ] 文本控件按场景配置换行（`Wrapping`）或截断（`Truncation`）；图标资源允许为 `nil`。
- [ ] 事件回调可以为 `nil`，实现中必须判空。

## 4. 测试规范

- 使用 `test.NewTempApp(t)` 初始化 Fyne 测试应用，禁止在测试中调用 `app.New()` 或 `ShowAndRun()`。
- 每个组件至少覆盖：
  - 构造后 `MinSize()` 为正；
  - 初始状态与默认值；
  - 每个 setter 更新后的状态（重新创建渲染器或通过公开行为验证）；
  - 回调触发（按钮/操作可用 `test.Tap`）；
  - 边界场景（空文本、`nil` 回调、`nil` 内容、移除操作按钮等）。
- 测试与实现同包放置；只在必要时直接断言渲染器内部字段（如颜色令牌、提示文案样式）。
- 避免依赖具体像素值，除非是布局算法的纯计算测试（如 `FlowLayout` 使用自定义测试对象）。
- 运行 `go test ./...` 必须全部通过，不依赖图形桌面环境。

## 5. 文档与示例同步

新增或修改组件后，按以下清单同步：

- [ ] 导出符号的 Go doc 注释完整。
- [ ] 如新增分类，补充 `widget/<category>/doc.go`。
- [ ] 更新 `docs/components.md`：签名、行为说明与最小示例。
- [ ] 更新 `README.md` 的「组件分类与清单」。
- [ ] 在 `examples/showcase/main.go` 中补充可交互示例，确保 `make build-example` 通过。
- [ ] 如涉及目录/依赖规则变化，更新 `docs/architecture.md`。

## 6. 兼容性与版本

- 公开 API（类型、函数、导出字段、常量）遵循语义化版本。
- 不静默修改既有签名或语义；需要变更时优先新增构造函数/setter/选项，并通过带 `Deprecated:` 的注释标记旧 API。
- 组件新增对 Fyne 新版本 API 的依赖时，同步提升 `go.mod` 的最低 Fyne 版本，并更新 `README.md` 的「环境要求」。
- 不在补丁版本中移除公开 API。

## 7. 提交前检查清单

```bash
make check          # gofmt 检查 + go vet + go test ./...
make build-example  # 校验演示程序可编译
```

- [ ] `make check` 与 `make build-example` 均通过。
- [ ] 新增/修改的组件具备对应单元测试。
- [ ] 无跨分类依赖、无硬编码色值、无全局可变状态。
- [ ] 文档、组件清单与示例已更新。
- [ ] 公开 API 变化已评估兼容性影响并在说明中记录。
