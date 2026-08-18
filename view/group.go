package view

import "github.com/Bz-Lxt/edgecache/types"

// GroupByLayer 把摘要按层级分桶。
func GroupByLayer(items []types.Summary) map[int][]types.Summary {
	out := map[int][]types.Summary{}
	for _, it := range items {
		out[it.Layer] = append(out[it.Layer], it)
	}
	return out
}

// GroupByGeneration 把摘要按世代分桶。
func GroupByGeneration(items []types.Summary) map[uint64][]types.Summary {
	out := map[uint64][]types.Summary{}
	for _, it := range items {
		out[it.Generation] = append(out[it.Generation], it)
	}
	return out
}

// Totals 返回按层级的字节数与条目数小计。
func Totals(items []types.Summary) (byLayer map[int]int64, count map[int]int) {
	byLayer = map[int]int64{}
	count = map[int]int{}
	for _, it := range items {
		byLayer[it.Layer] += int64(it.Bytes)
		count[it.Layer]++
	}
	return byLayer, count
}

// PickPinned 挑出被钉住的条目。
func PickPinned(items []types.Summary) []types.Summary {
	out := make([]types.Summary, 0, len(items))
	for _, it := range items {
		if it.Pinned {
			out = append(out, it)
		}
	}
	return out
}

// PickExpired 挑出已过期的条目。
func PickExpired(items []types.Summary, now string) []types.Summary {
	out := make([]types.Summary, 0, len(items))
	for _, it := range items {
		if it.Expires != "" && now != "" && now > it.Expires {
			out = append(out, it)
		}
	}
	return out
}

// IndexByKey 把摘要按键索引。
func IndexByKey(items []types.Summary) map[string]types.Summary {
	out := make(map[string]types.Summary, len(items))
	for _, it := range items {
		out[it.Key] = it
	}
	return out
}

// Keys 提取摘要的键序列。
func Keys(items []types.Summary) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		out = append(out, it.Key)
	}
	return out
}
