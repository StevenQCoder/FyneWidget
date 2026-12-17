# C02 CyIcon — API 卡片

> 位置参数构造，无 Options 结构体。

```go
func NewCyIcon(name string, size float32, c color.Color) *CyIcon
```

图标名、尺寸（px）、颜色；未知图标名回退 info。
