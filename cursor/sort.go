package cursor

import (
	"sort"

	"github.com/Bz-Lxt/edgecache/types"
)

// SortByHits 把摘要按命中数降序排列。
func SortByHits(items []types.Summary) []types.Summary {
	out := make([]types.Summary, len(items))
	copy(out, items)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Hits > out[j].Hits })
	return out
}

// SortByCreated 把摘要按创建时间升序排列。
func SortByCreated(items []types.Summary) []types.Summary {
	out := make([]types.Summary, len(items))
	copy(out, items)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Created < out[j].Created })
	return out
}

// SortByLayer 把摘要按层级再按键排列。
func SortByLayer(items []types.Summary) []types.Summary {
	out := make([]types.Summary, len(items))
	copy(out, items)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Layer != out[j].Layer {
			return out[i].Layer < out[j].Layer
		}
		return out[i].Key < out[j].Key
	})
	return out
}

// Reverse 返回逆序副本。
func Reverse(items []types.Summary) []types.Summary {
	out := make([]types.Summary, len(items))
	n := len(items)
	for i := 0; i < n; i++ {
		out[i] = items[n-1-i]
	}
	return out
}
