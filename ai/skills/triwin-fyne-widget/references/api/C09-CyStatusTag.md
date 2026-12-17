# C09 CyStatusTag — API 卡片

> 位置参数构造，无 Options 结构体。

```go
func NewCyStatusTag(status string) *CyStatusTag
```

状态键（16 种）；传空串进入自定义模式，用 SetLabel/SetTone/SetSize 覆盖。
