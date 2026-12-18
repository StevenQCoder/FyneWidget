# TriwinFyneWidget · 文档导航

> **三处文档分工**（单一职责，避免重叠检索）：`docs/`（本文档）= 总导航；`fyne-components/` = 开发契约（规格书 v1.0 展开）；`site/` = 使用者文档（组件定位、参数表、SVG 效果图、集成指南）。

| 文档 | 说明 | 什么时候看 |
|---|---|---|
| [FyneV2-组件需求规格说明书.md](../FyneV2-组件需求规格说明书.md) | 需求与设计基线（v1.0，2026-12-17）：总体说明 → DEMO 拆解 → 映射 → 组件清单 → 组件规格 → 装配蓝图与验收 → 实施风险与附录 | 先读；**唯一事实源** |
| [fyne-components/README.md](../fyne-components/README.md) | 组件文档总览：分层索引、43 组件双文档入口、命名约定、待确认清单 | 找某个组件的用法或开发契约 |
| [fyne-components/00-文档规范与模板.md](../fyne-components/00-文档规范与模板.md) | 两类文档的统一结构、写作规则、命名归一化、修订流程与确认结论 | 写/改组件文档前 |
| [site/guide/quick-start.md](../site/guide/quick-start.md) | 业务项目集成：引入、主题、语言、三步接入清单与常见示例 | 接入组件库 / 上手 |
| [site/guide/i18n.md](../site/guide/i18n.md) | 多语言机制：`SetLocale` / `CurrentLocale` / 内置文案覆盖范围 / 扩展新语言 | 切换或扩展语言 |
| [site/guide/theme.md](../site/guide/theme.md) | 主题与设计令牌：`CyTheme` / `CyPalette` / 断点 / 字号与紧凑 | 定制主题与令牌 |
| [site/components/README.md](../site/components/README.md) | 43 组件说明 + SVG 效果图索引 | 查组件定位与参数 |
| [preview-build.md](./preview-build.md) | 跨平台预览程序：结构、依赖、构建、打包、三平台运行与验证矩阵 | 构建/分发预览程序 |
| [version-rules.md](./version-rules.md) | 版本号统一规则：事实源、同步目标清单、排除项与安全约束（`make version-check` / `make version-fix`） | 升级依赖/发版/改版本文案 |

## 使用顺序（按角色）

| 角色 | 路径 |
|---|---|
| 页面/业务开发 | 规格 §3 映射 → 组件「使用说明」→（必要时）规格 §5 原文 → 规格 §6 装配蓝图 |
| 组件开发 | 组件「开发文档」→ 组件「使用说明」参数表 → 规格 §1.5 能力边界 / §5 实现要点 → 附录 A 接口骨架 |
| 测试/验收 | 组件「开发文档」§8 测试用例与 §9 验收标准 → 规格 §6.10 A1–A35 验收点 |
| 评审 | 规格 §1.1 的 1:1 五项判定 → 各组件 §9 验收标准 → `fyne-components/README.md` §4 待确认清单（结论见 `00-文档规范与模板.md` §9） |

> DEMO 基线文件为外部参考工程（不在本仓库内），本文档不复制其源码，只引用行号与口径。
