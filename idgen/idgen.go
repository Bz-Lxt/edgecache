package idgen

import (
	"fmt"
	"sync/atomic"

	"github.com/Bz-Lxt/edgecache/clock"
	"github.com/Bz-Lxt/edgecache/digest"
)

var seq uint64

// Next 生成一个摘要形式的唯一标识，绑定前缀、时间与进程内序号。
func Next(prefix string, clk clock.Clock) string {
	if clk == nil {
		clk = clock.Beijing{}
	}
	n := atomic.AddUint64(&seq, 1)
	raw := fmt.Sprintf("%s|%s|%d", prefix, clock.Format(clk.Now()), n)
	return digest.SumString(raw)
}

// Short 截取标识前 16 位用于短展示。
func Short(id string) string { return digest.Short(id, 16) }

// Gen 生成按世代编号的段名前缀。
func Gen(prefix string, gen uint64) string {
	return fmt.Sprintf("%s-%010d", prefix, gen)
}
