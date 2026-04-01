package timefmt

import "time"

const layout = "2006-01-02 15:04:05"

// Format 把时间统一格式化为 yyyy-MM-dd HH:mm:ss。
func Format(t time.Time) string {
	return t.Local().Format(layout)
}

// Now 返回当前时间的统一格式字符串。
func Now() string {
	return Format(time.Now())
}

// NowMilli 返回当前时间的 Unix 毫秒时间戳。
func NowMilli() int64 {
	return time.Now().UnixMilli()
}
