package clock

import "time"

// Format 把时间格式化为北京时间字符串，零值返回空串。
func Format(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(Zone()).Format("2006-01-02 15:04:05")
}

// Parse 解析北京时间字符串，空串返回零值。
func Parse(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	return time.ParseInLocation("2006-01-02 15:04:05", s, Zone())
}

// Since 返回 now 相对 t 的经过时长，任一为零则返回 0。
func Since(now, t time.Time) time.Duration {
	if t.IsZero() || now.IsZero() {
		return 0
	}
	return now.Sub(t)
}

// AddSeconds 把秒数加到时间上，0 原样返回。
func AddSeconds(t time.Time, sec int) time.Time {
	if sec == 0 {
		return t
	}
	return t.Add(time.Duration(sec) * time.Second)
}

// Zone 返回北京时区。
func Zone() *time.Location {
	return time.FixedZone("CST", int(Offset.Seconds()))
}

// Before 在北京时间语义下判断 t 是否严格早于边界。
func Before(t, edge time.Time) bool {
	if t.IsZero() || edge.IsZero() {
		return false
	}
	return t.Before(edge)
}

// Expired 判断 now 是否已越过 expires；expires 为空表示永不过期。
func Expired(now, expires string) bool {
	if expires == "" {
		return false
	}
	t, err := Parse(expires)
	if err != nil || t.IsZero() {
		return false
	}
	nowT, err := Parse(now)
	if err != nil || nowT.IsZero() {
		return false
	}
	return nowT.After(t)
}
