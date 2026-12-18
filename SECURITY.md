# 安全策略（Security Policy）

## 支持的版本

本项目当前处于 `v0.x` 阶段，安全修复默认仅面向以下版本：

| 版本 | 是否接收安全修复 |
| --- | --- |
| `main` 分支（最新提交） | 是 |
| 最新发布的 `v0.x` 版本 | 是 |
| 更早的版本 / 分支 | 否，请先升级 |

## 报告漏洞

**请不要在公开 Issue、Pull Request 或讨论中披露安全漏洞。**

请通过 GitHub 的私下渠道报告：

1. 打开仓库的 [Security 标签页](https://github.com/StevenQCoder/FyneWidget/security)；
2. 点击 **Report a vulnerability**（或直接访问 [新建安全公告](https://github.com/StevenQCoder/FyneWidget/security/advisories/new)）；
3. 填写受影响的版本/提交、复现步骤、影响说明及（如可行）修复建议。

如果无法使用 GitHub 安全公告，请发送邮件至 `qianyaqun@outlook.com`，邮件标题注明 `[SECURITY] TriwinFyneWidget`。

## 处理流程

- 维护者会在收到报告后尽快确认收悉，并评估影响范围与严重程度；
- 在修复发布前，请对漏洞细节保密，避免公开披露；
- 修复完成后，维护者会发布新版本，并在安全公告中致谢报告者（如报告者同意）。

## 范围说明

本仓库是纯客户端 UI 组件库，按设计不发起网络请求、不读写业务文件、不执行打印或命令，也不读写全局业务状态。以下问题属于本策略关注范围：

- `ui/` 组件实现中的拒绝服务、越界访问、panic 导致的进程崩溃等可被输入触发的缺陷；
- 内嵌资源（SVG 图标、字体）或二维码/文本渲染相关的安全缺陷；
- 构建与发布脚本（`scripts/`、`Makefile`）中的安全问题。

以下情况不属于本仓库范围，请向对应上游或下游项目报告：

- Fyne 框架或第三方依赖本身的漏洞（请报告给 [Fyne](https://github.com/fyne-io/fyne) 或对应依赖维护者）；
- 使用本组件库的业务应用自身的鉴权、数据存储或网络接口问题。
