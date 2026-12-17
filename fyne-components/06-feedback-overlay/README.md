# 06 反馈与弹层（`06-feedback-overlay`）

叠层宿主、对话框、确认/选择弹窗、触摸日历与 Toast 通知。

- 组件范围：C30–C35，共 6 个，每个组件含「使用说明」与「开发文档」两份。
- 次级索引：[返回组件文档总览](../README.md) · [文档规范](../00-文档规范与模板.md)

| 编号 | 组件 | 名称 | Element Plus 对应 | 使用说明 | 开发文档 |
|---|---|---|---|---|---|
| `C30` | `CyOverlayHost` | 弹层宿主 | `el-dialog` 的 `modal` / `append-to-body` / `close-on-click-modal` 与 `z-index` 管理机制 | [使用说明](./C30-CyOverlayHost-使用说明.md) | [开发文档](./C30-CyOverlayHost-开发文档.md) |
| `C31` | `CyDialog` | 通用对话框 | `el-dialog`（`title` / `width` / `show-close` / `close-on-click-modal` / `destroy-on-close`）+ `header` / `footer` 插槽 | [使用说明](./C31-CyDialog-使用说明.md) | [开发文档](./C31-CyDialog-开发文档.md) |
| `C32` | `CyConfirmDialog` | 二次确认 / 通知弹窗 | `el-message-box`（`type` / `title` / `message` / `confirmButtonText` / `cancelButtonText` / `showCancelButton`）+ `el-dialog` 内容插槽 | [使用说明](./C32-CyConfirmDialog-使用说明.md) | [开发文档](./C32-CyConfirmDialog-开发文档.md) |
| `C33` | `CyChoiceDialog` | 选项选择弹窗 | `el-radio-group`（纵向）+ `el-dialog` 组合（替代触摸端过小的 `el-select` 下拉） | [使用说明](./C33-CyChoiceDialog-使用说明.md) | [开发文档](./C33-CyChoiceDialog-开发文档.md) |
| `C34` | `CyCalendarPicker` | 触摸日历弹层 | `el-date-picker`（`type="date"` / `value-format="YYYY-MM-DD"` / `clearable`），无原生控件、按 DEMO 42 格触摸日历自绘 | [使用说明](./C34-CyCalendarPicker-使用说明.md) | [开发文档](./C34-CyCalendarPicker-开发文档.md) |
| `C35` | `CyToastHost` | Toast 提示宿主 | `ElNotification`（`title` / `message` / `type` / `duration` / `position: top-right` / `showClose`）+ 操作按钮插槽（业务扩展） | [使用说明](./C35-CyToastHost-使用说明.md) | [开发文档](./C35-CyToastHost-开发文档.md) |
