## 变更说明

<!-- 说明本 PR 解决什么问题、做了什么、为什么这样做。关联 Issue：Closes #... -->

## 变更类型

- [ ] 缺陷修复（fix）
- [ ] 新功能 / 能力增强（feat）
- [ ] 重构 / 性能优化（refactor / perf）
- [ ] 文档（docs）
- [ ] 构建 / CI / 工具链（build / ci / chore）
- [ ] 破坏性变更（请在下方说明迁移方式）

## 验证记录

- [ ] `make check`（gofmt 检查 + go vet + go test ./...）通过
- [ ] `go test -race ./ui/...` 通过
- [ ] 新增/修改行为已有对应单元测试（并在适用时同步开发文档 §8 用例编号）
- [ ] 涉及文档变更：`make docs-gen` 与 `python3 fyne-components/_tools/check.py` 通过
- [ ] 涉及 UI 变更：已在 1920×1080 与 1366×768 下自查（或说明未自查原因）

## 破坏性变更与迁移说明

<!-- 无则填「无」 -->

## 其他信息（截图 / 备注）
