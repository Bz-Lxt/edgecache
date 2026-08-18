package metric

// Ratio 返回 ok 占 all 的比例，分母非正返回 0。
func Ratio(ok, all int64) float64 {
	if all <= 0 {
		return 0
	}
	return float64(ok) / float64(all)
}

// Percent 返回百分比整数。
func Percent(ok, all int64) int {
	return int(Ratio(ok, all) * 100)
}

// Sum 把多个命名计数器相加。
func Sum(values ...int64) int64 {
	var total int64
	for _, v := range values {
		total += v
	}
	return total
}

// Diff 返回新旧快照之间的增量。
func Diff(prev, next map[string]int64) map[string]int64 {
	out := make(map[string]int64, len(next))
	for k, v := range next {
		out[k] = v - prev[k]
	}
	return out
}
