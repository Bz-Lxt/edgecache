package idgen

import "github.com/Bz-Lxt/edgecache/clock"

// Many 一次性生成 n 个不重复标识。
func Many(prefix string, n int) []string {
	if n <= 0 {
		return nil
	}
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, Next(prefix, nil))
	}
	return out
}

// Sequence 生成从 start 起递增的序号串，用于世代内部位次。
func Sequence(prefix string, start, count int) []string {
	if count <= 0 {
		return nil
	}
	out := make([]string, 0, count)
	for i := 0; i < count; i++ {
		out = append(out, Gen(prefix, uint64(start+i)))
	}
	return out
}

// Stamp 返回当前北京时间的字符串形式。
func Stamp(clk clock.Clock) string {
	if clk == nil {
		clk = clock.Beijing{}
	}
	return clock.Format(clk.Now())
}
