---
name: triwin-fyne-widget
description: >-
  在 Go + Fyne v2 项目中按 TriwinFyneWidget 组件库的真实规范编写桌面 UI 代码时使用。
  触发场景：使用或询问 TriwinFyneWidget / ui 包组件（Cy* 与 B* 组件）、构造 Cy*Options、
  设置主题 CyTheme、切换多语言 SetLocale、以及校验组件用法是否符合规范。写任何
  ui.NewCy* / ui.NewB* 之前先查 API 卡片，写完用校验脚本把属性/事件用法校到 0 违规。
---

# TriwinFyneWidget 组件库技能（消费侧）

本技能面向「在业务项目里用 TriwinFyneWidget 写 Fyne 页面」，不涉及组件库自身实现。
模块 `github.com/StevenQCoder/FyneWidget`，组件包 `ui`（导入路径 `github.com/StevenQCoder/FyneWidget/ui`）。

## 强制工作流（每次都要）

1. **先读规范**：`references/README.md`（手册索引 + 权威源优先级）。
2. **写组件前先查 API 卡片**：`references/api/<编号>-<Name>.md`，卡片之外的字段/取值**不得臆造**。
3. **取色只走令牌**：颜色一律 `ui.TokenColor(ui.<Token>)`，禁止硬编码色值。
4. **写完后跑校验**：`node <技能目录>/scripts/verify-usage.mjs <你的 .go 文件>`，0 违规才算完成。

## 铁律（不可违反）

- 构造函数统一 `ui.NewCy<Name>(ui.Cy<Name>Options) *Cy<Name>`；B 层 `ui.NewB<NN><Name>(ui.B<NN><Name>Options{...})`。
- 枚举以字符串字面量传入（`Kind:"primary"`、`Size:"md"`），只取卡片列出的取值；越界组件回退默认值并记日志，不 panic。
- 回调字段统一 `On*`（`OnTapped` / `OnChanged` / `OnSubmit`），`nil` 安全忽略。
- 插槽 = `Options` 中类型为 `fyne.CanvasObject` 的字段（`Body` / `Footer` / `HeaderTools` / `Content`）。
- 组件不接后端、不读写全局业务状态、不发起网络/文件/打印 I/O；数据经参数或 `Set*` 注入。
- UI 变更只在主线程；后台回调经 `fyne.Do(...)` 回投。
- 多语言：默认 `zh-CN`，`ui.SetLocale(ui.LocaleEnUS)` 切换，**须在构造组件之前调用**。
- 主题：`a.Settings().SetTheme(ui.NewCyTheme(ui.CyThemeOptions{}))`。

## 目录结构

```
triwin-fyne-widget/
├─ SKILL.md                 # 本文件
├─ references/
│  ├─ README.md             # 手册索引 + 权威源优先级
│  ├─ spec/                 # 规范正文（接入、组件分类、i18n、主题、线程）
│  └─ api/                  # 43 张组件 API 卡片 + model.json 快照
└─ scripts/
   ├─ verify-usage.mjs      # 用法校验（写后门禁）
   └─ gen-api-cards.mjs     # 从组件库源码重生成 API 卡片（维护侧）
```
