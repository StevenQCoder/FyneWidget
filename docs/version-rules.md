# 版本号统一规则与同步工具

本文说明 `scripts/version_sync.py` 管理的版本号维度、事实源位置、同步目标与安全约束。工具用于检测项目配置文件、包管理文件、文档与源码展示值中的版本号不一致，并按事实源同步修正。

## 1. 命令与退出码

```bash
python3 scripts/version_sync.py check   # 只检测，不修改文件（默认命令）
python3 scripts/version_sync.py fix     # 按事实源同步修正
python3 scripts/version_sync.py check --root /path/to/repo  # 指定仓库根（测试用）

make version-check                      # 等价于 check
make version-fix                        # 等价于 fix
make version-test                       # 运行 scripts/test_version_sync.py 单元测试
```

| 退出码 | `check` | `fix` |
|---|---|---|
| `0` | 所有受管位置与事实源一致 | 修正完成，或本来就一致 |
| `1` | 发现不一致（逐条打印 `文件:行号`、当前值、期望值与说明） | 不使用 |
| `2` | 规则校验失败（来源缺失/重复、目标位置命中数不符、文件不可读等） | 规则校验失败，**不修改任何文件** |

CI 的 `Check (Linux)` 流水线会执行 `python3 scripts/version_sync.py check`，防止版本号再次漂移。

## 2. 版本维度与事实源

每个版本维度只有一个事实源（source of truth）；其余位置一律视为同步目标，不允许单独改目标位置。

| 维度 | 事实源位置 | 事实源写法 | 版本格式 | 说明 |
|---|---|---|---|---|
| `project` 组件库发布版本 | `Makefile` 第 9 行 | `VERSION ?= v0.1.0` | `vX.Y.Z` | 保持 `?=` 以便 `make package VERSION=...` 命令行覆盖；发版标签应与该值一致 |
| `go` Go 工具链最低版本 | `go.mod` 第 3 行 | `go 1.26.0` | `X.Y` 或 `X.Y.Z` | 根模块的 `go` 指令；文档中"及以上/≥"使用短格式，引用 `go.mod` 声明时使用完整格式 |
| `fyne` Fyne 依赖版本 | `go.mod` 第 6 行 | `fyne.io/fyne/v2 v2.8.5` | `vX.Y.Z` | 根模块直接依赖 `fyne.io/fyne/v2` 的版本 |
| `mcp` MCP 服务器版本 | `ai/mcp/main.go` 第 26 行 | `serverVersion = "1.0.0"` | `X.Y.Z` | `initialize` 响应中的 `serverInfo.version` |

### Go 版本格式换算

以事实源 `go 1.26.0` 为例：

| 形式 | 规则 | 结果 | 使用位置 |
|---|---|---|---|
| 短格式（最低版本） | 补丁号为 `.0` 时省略补丁号，否则保留完整版本 | `1.26` | "Go 1.26 及以上"、"Go ≥ 1.26"、徽章 `Go-1.26%2B` |
| 完整格式 | 统一为 `X.Y.Z`（事实源为 `X.Y` 时补 `.0`） | `1.26.0` | 引用 `go.mod` 声明 `` `go 1.26.0` `` |
| 运行时展示格式 | `go` + 完整格式 | `go1.26.0` | 预览页运行环境信息展示值 |

若事实源升级为非零补丁号（如 `go 1.27.3`），短格式保持 `1.27.3`，避免把最低版本误写成不受支持的旧补丁版本。

## 3. 同步目标清单

`scripts/version_sync.py` 的 `TRACKS` 是机器可读的规则清单；每条目标规则使用带命名分组 `version` 的正则并限定命中次数为 1。

### 3.1 `project`（事实源：`Makefile`）

| 文件 | 出现形态 | 采用形式 |
|---|---|---|
| `scripts/package.sh` | 第 7 行注释 `版本号（默认 v0.1.0，写入包名与 Info.plist）` | 完整 `vX.Y.Z` |
| `scripts/package.sh` | 第 20 行 `VERSION="${3:-v0.1.0}"` 缺省回退值 | 完整 `vX.Y.Z` |
| `docs/preview-build.md` | `dist/preview-linux-amd64-v0.1.0.tar.gz` 产物示例 | 完整 `vX.Y.Z` |
| `docs/preview-build.md` | `dist/preview-windows-amd64-v0.1.0.zip` 产物示例 | 完整 `vX.Y.Z` |
| `.github/ISSUE_TEMPLATE/bug_report.yml` | `placeholder: v0.1.0 或 commit hash` | 完整 `vX.Y.Z` |

### 3.2 `go`（事实源：根 `go.mod` 的 `go` 指令）

| 文件 | 出现形态 | 采用形式 |
|---|---|---|
| `README.md` | 徽章 URL `Go-1.26%2B-00ADD8` | 短格式 + `%2B` |
| `README.md` | 环境要求 `- Go 1.26 及以上` | 短格式 |
| `CONTRIBUTING.md` | 开发环境 `- Go 1.26 及以上（`go.mod` 声明 `go 1.26.0`）` | 同一行两处：短格式 + 完整格式 |
| `docs/preview-build.md` | `- **语言**：Go ≥ 1.26（`go.mod` 声明 `go 1.26.0`）` | 同一行两处：短格式 + 完整格式 |
| `site/guide/quick-start.md` | 环境要求表 `\| Go \| ≥ 1.26 \|` | 短格式 |
| `.github/ISSUE_TEMPLATE/bug_report.yml` | 运行环境占位 `macOS 15 / Go 1.26 / Fyne ...` | 短格式 |
| `examples/preview/previews_b.go` | `Label: "Go 版本", Value: "go1.26.0"` | `go` + 完整格式 |

### 3.3 `fyne`（事实源：根 `go.mod` 的 `fyne.io/fyne/v2`）

| 文件 | 出现形态 | 采用形式 |
|---|---|---|
| `README.md` | 徽章 URL `Fyne-v2.8.5-blue` | `vX.Y.Z` |
| `README.md` | 环境要求 `- Fyne v2.8.5（`go.mod` 声明…` | `vX.Y.Z` |
| `CONTRIBUTING.md` | 开发环境 `- Fyne v2.8.5（由 `go.mod` 锁定）` | `vX.Y.Z` |
| `docs/preview-build.md` | 依赖列表 `- **GUI 框架**：Fyne `fyne.io/fyne/v2 v2.8.5`` | `vX.Y.Z` |
| `site/guide/quick-start.md` | 环境要求表 `\| Fyne \| v2.8.5（`go.mod` 已声明…` | `vX.Y.Z` |
| `.github/ISSUE_TEMPLATE/bug_report.yml` | 运行环境占位 `… / Fyne v2.8.5 / 1920×1080` | `vX.Y.Z` |
| `examples/preview/previews_b.go` | `Label: "Fyne 版本", Value: "v2.8.5"` | `vX.Y.Z` |

### 3.4 `mcp`（事实源：`ai/mcp/main.go` 的 `serverVersion`）

| 文件 | 出现形态 | 采用形式 |
|---|---|---|
| `ai/mcp/data/build-data.mjs` | 生成 `components.json` 时写入的 `{ version: '1.0.0', ... }` | `X.Y.Z` |
| `ai/mcp/data/components.json` | 顶层 `"version": "1.0.0"` 字段 | `X.Y.Z` |

## 4. 统一规则

1. **以事实源为准**：先修改事实源，再运行 `fix`；禁止只改目标位置或手工维护第二份版本号。
2. **一致性判定**：目标位置的实际版本与由事实源换算出的期望值逐字符相等才算一致（含 `v` 前缀、Go 短/完整格式、徽章 URL 编码）。
3. **发布/升级流程**：
   - 组件库发版：修改 `Makefile` 的 `VERSION`（如 `v0.2.0`）→ `make version-fix` → `make check && make version-test` → 提交并在发布提交上打同名标签 `vX.Y.Z`（标签由发布流程手动创建，脚本不改 Git 引用）。
   - Go / Fyne 升级：修改根 `go.mod`（`go get` / `go mod edit`）→ `go mod tidy` → `make version-fix` → 校验。
   - MCP 版本：修改 `ai/mcp/main.go` 的 `serverVersion` → `make version-fix`；如需重生成 `components.json`，生成脚本中的版本字面量已由 `fix` 同步。
4. **只允许规则注册的位置**：新增版本文档描述或展示值时，必须在 `scripts/version_sync.py` 的 `TRACKS` 中登记目标规则，并更新本文档与 `scripts/test_version_sync.py`。删除/改写受管行后必须同步更新规则，否则 `check` / `fix` 以退出码 `2` 失败，避免静默漏检。
5. **严格匹配次数**：每个事实源必须恰好命中 1 处；每条目标规则默认必须恰好命中 1 处。命中 0 处（文档被改写/删除）或多处（规则过宽）都视为规则错误，绝不猜测替换。

## 5. 不纳入同步的版本号（排除项）

以下版本号属于独立维度、历史基线或示例占位，不受版本同步工具改写，避免误改配置与文档语义：

- **规格书与生成文档的设计基线**：`FyneV2-组件需求规格说明书.md` 中的 `v1.0`、`Fyne v2.5.x / Go 1.22+`，以及 `fyne-components/` 下由 `_tools/gen.py` 生成的同类基线文字（修改须走其 `data_*.py` 生成流程）；这些是需求基线/文档版本，不是当前构建依赖声明。
- **泛化兼容描述与能力说明**：`Fyne v2`、`Fyne v2.8.x`、`CardRadius 等 v2.8 API`、`Fyne v2.6+`（`fyne.Do` 可用版本说明）等非精确锁定版本。
- **本地联调伪版本占位**：README、`site/guide/quick-start.md`、`ai/skills/triwin-fyne-widget/references/spec/README.md` 中 `go mod edit -require=github.com/StevenQCoder/FyneWidget@v0.0.0` 的 `v0.0.0`（Go 本地 `replace` 联调用占位，不代表发布版本）。
- **自定义覆盖示例**：`docs/preview-build.md` 中 `make package VERSION=v1.2.3` 是任意版本号覆盖示例。
- **独立子模块**：`ai/mcp/go.mod` 的 `go 1.22` 是该独立标准库模块自身的兼容性声明，不跟随根模块 `go.mod`。
- **协议版本**：`ai/mcp/main.go` 的 `protoVersion = "2024-11-05"` 是 MCP 协议版本，不是服务器版本。
- **第三方依赖与演示夹具**：`go.mod` / `go.sum` 中除 `fyne.io/fyne/v2` 外的依赖版本（含间接依赖）、`.github/workflows/` 与 Dependabot 管理的 Action 版本、预览页 B04 演示数据中的非项目版本（固件 `1.0.4`、CUPS `2.4.2`、GTK `3.24.41` 等）。
- **Git 标签 / GitHub Release**：由发布流程保证与 `Makefile` 的 `project` 版本一致（当前 `v0.1.0`），脚本仅同步文件内容，不创建或移动标签。

## 6. 修改安全保证（不影响其他配置项）

1. **只改版本 Token**：正则必须带命名分组 `version`；修正时只替换该分组覆盖的字符区间，前缀、后缀、引号、YAML/JSON 键名、Makefile 其他变量、shell 引号结构、markdown 其他文案均保持不变。
2. **两阶段执行，失败零写入**：`fix` 先完整扫描所有维度并校验所有规则（文件存在、源唯一、目标命中次数、版本区间不重叠），再在内存中计算新文本；任一规则错误立即以退出码 `2` 中止，不写任何文件。
3. **原子写回与格式保留**：仅对发生变化的文件使用同目录临时文件 + 原子替换写入，保留原文件权限；以 UTF-8、`newline=""` 读写，LF/CRLF 行尾原样保留；未变化的文件不触碰。
4. **幂等**：已一致时 `fix` 输出"无需修改"且不改写任何文件；`fix` 后复检不通过时返回非 0。
5. **可复验**：`scripts/test_version_sync.py` 覆盖：当前仓库一致、单文件不一致检测与修复幂等、`project` 版本升级只改 5 个目标位置、`go`/`fyne` 版本升级与 Go 格式换算、MCP 版本同步、规则失效零写入、CRLF 与权限保留、受管文件缺失报错。
