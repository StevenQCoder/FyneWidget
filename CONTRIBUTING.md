# 贡献指南（Contributing to TriwinFyneWidget）

感谢你愿意为 TriwinFyneWidget 做出贡献！无论是缺陷报告、文档改进、组件实现还是测试补充，都非常欢迎。

参与本项目即表示你同意遵守 [行为准则](CODE_OF_CONDUCT.md)。发现安全漏洞时，请按 [安全策略](SECURITY.md) 私下报告，不要提交公开 Issue。

## 开始之前

- 提交 Issue 前请先搜索现有 Issue，避免重复；功能建议请说明使用场景与期望行为。
- 较大的改动（新增组件、修改公共 API、调整生成文档结构）建议先开 Issue 讨论方案，再开始实现。
- 请遵守 [行为准则](CODE_OF_CONDUCT.md)，保持友善、专业和建设性的沟通。

## 开发环境

- Go 1.22 及以上（`go.mod` 声明 `go 1.22.0`）
- Fyne v2.8.4（由 `go.mod` 锁定）
- Fyne 桌面端需要 CGO 与系统图形库：

| 平台 | 安装命令 |
| --- | --- |
| macOS | `xcode-select --install` |
| Ubuntu / Debian | `sudo apt-get install -y gcc libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev` |
| Windows | 安装 Go 与 MSYS2 mingw-w64 工具链（`pacman -S mingw-w64-x86_64-gcc`） |

单元测试使用 Fyne 测试驱动，不依赖图形窗口，可在无头环境运行。

## 本地开发与校验

```bash
# 1. 克隆并进入仓库
git clone https://github.com/StevenQCoder/FyneWidget.git
cd TriwinFyneWidget

# 2. 运行可视化预览（全部 43 个组件）
make preview

# 3. 提交前完整校验
make check                         # gofmt 检查 + go vet + go test ./...
go test -race ./ui/...             # 竞态检测
python3 fyne-components/_tools/check.py   # 组件文档自检
```

涉及文档数据变更时：

```bash
make docs-gen                      # 从 fyne-components/_tools/data_*.py 重新生成组件文档
make docs-check                    # 文档自检
```

涉及组件 API 或 `ai/` 元数据变更时，按以下顺序重生成：

```bash
node ai/skills/triwin-fyne-widget/scripts/gen-api-cards.mjs --lib .
node ai/mcp/data/build-data.mjs
node site/_tools/gen-docs.mjs
```

## 开发流程

1. Fork 本仓库，从 `main` 创建分支，例如 `feat/cy-input-clearable`、`fix/cy-form-validate-order`、`docs/contributing`。
2. 完成代码、测试与必要文档更新。
3. 本地运行全部校验命令并确保通过。
4. 使用 [Conventional Commits](https://www.conventionalcommits.org/) 风格提交，例如：
   - `feat(ui): 新增 CyXxx 的 ... 能力`
   - `fix(ui): 修复 ...`
   - `docs(README): 补充 ...`
   - `refactor(ui): ...`、`test(ui): ...`、`build: ...`、`ci: ...`
5. 推送分支并创建 Pull Request，填写 PR 模板中的变更说明、验证记录与迁移说明。

## 代码约定

完整约束见 [fyne-components 组件开发规则](.codebuddy/rules/fyne-components-docs.mdc)、[组件文档规范](fyne-components/00-文档规范与模板.md) 与 [需求规格说明书](FyneV2-组件需求规格说明书.md)（v1.0，唯一事实源）。提交代码时请重点确保：

- **单包与复用**：全部组件落在仓库根 `ui/` 包，Widget 组件嵌入 `widget.BaseWidget` 并实现 `CreateRenderer`；优先复用 `ui/cy_primitives.go` 等共享基元，避免重复实现。
- **接口一致**：构造统一为 `ui.NewCy<Name>(ui.Cy<Name>Options) *Cy<Name>`（B 层为 `ui.NewB<NN><Name>`）；枚举以字符串字面量传入，越界回退默认值并记调试日志，不 panic；回调 `On*` 为 nil 时安全忽略；字段与行为不得超出规格书与组件文档已冻结的契约。
- **边界清晰**：组件层不接后端、不读写全局业务状态、不发起网络/文件/打印 I/O；数据经构造参数或 `Set*` 注入，事件只通过回调抛出。
- **线程与刷新**：UI 与属性变更只在主线程进行；后台回调经 `fyne.Do` 回投；使用 `Set*` 增量刷新，禁止整页重建。
- **样式与可访问性**：颜色、字号、圆角、间距与尺寸一律取 `CyTheme` 令牌（禁止散落硬编码色值）；交互目标、对比度、状态双编码与读屏标签满足规格书 §2.5 的基线要求。
- **测试**：新增能力或缺陷修复必须附带可复现的单元测试；测试与实现同包（`ui/*_test.go`），使用 Fyne 测试驱动；涉及组件契约变更时同步更新开发文档 §8 的 `TC-<ID>-NN` 用例编号。
- **不手改生成物**：`fyne-components/` 下的组件文档为生成物，应修改 `fyne-components/_tools/data_*.py`（必要时调整规格书或确认清单）后再运行 `make docs-gen`；`site/components/`、`ai/skills/.../references/api/`、`ai/mcp/data/components.json` 同为生成物，请改源头后重新生成。

## Pull Request 审查与合并

- 所有 PR 需通过 CI（`make check`、`go test -race ./ui/...` 与文档自检）及维护者审查；
- 至少一名维护者批准后合并；审查意见请在分支上继续提交，无需反复关闭重开 PR；
- 破坏性变更需在 PR 中说明迁移方式，并在合并时同步更新相关文档与版本说明。

## 许可证

本项目采用 [MIT 许可证](LICENSE) 发布。你提交的贡献将按照 MIT 许可证授权，即提交 Pull Request 表示你同意以 MIT 许可证发布你的贡献，并确认你有权这样做。

仓库内 `ui/assets/fonts/` 下的内嵌字体保留其各自许可证（Noto Sans SC 为 SIL Open Font License 1.1，DejaVu Sans Mono 为 Bitstream Vera / DejaVu 许可证），详见同目录下的许可证文件。
