# 手册索引与权威源优先级

## 权威源优先级（冲突时从高到低）

1. **组件库源码**（`ui/*.go` 的 `type Cy*Options` / `type B*Options` 与方法签名）——最终事实源。
2. **本目录 `api/` 卡片**——由源码生成的消费侧契约（字段、取值、方法、回调）。
3. **组件文档站**（`site/components/*.md`）与 `FyneV2-组件需求规格说明书.md`（v1.0）。
4. 其余二手资料。

三者不一致时以源码为准，并在结果里提示用户刷新技能。

## 手册索引

| 主题 | 文件 | 内容 |
|---|---|---|
| 规范正文 | `spec/README.md` | 接入、组件分类速查、多语言、主题与令牌、线程与刷新 |
| 组件 API | `api/*.md` | 43 张组件卡片（字段 / 取值 / 回调 / 方法） |

## 校验命令

```bash
# 消费侧：校验单个文件（或目录，递归扫描 *.go）
node <技能目录>/scripts/verify-usage.mjs path/to/page.go
node <技能目录>/scripts/verify-usage.mjs path/to/pages/

# 维护侧：从组件库源码重生成卡片
node <技能目录>/scripts/gen-api-cards.mjs --lib /path/to/TriwinFyneWidget
```
