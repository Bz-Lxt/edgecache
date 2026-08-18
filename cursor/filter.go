package cursor

import "github.com/Bz-Lxt/edgecache/types"

// FilterExpired 挑出已过期的条目（Expires 非空且早于 now）。
func FilterExpired(items []types.Summary, now string) []types.Summary {
	out := make([]types.Summary, 0, len(items))
	for _, it := range items {
		if isExpired(it.Expires, now) {
			out = append(out, it)
		}
	}
	return out
}

// FilterLive 挑出仍存活的条目。
func FilterLive(items []types.Summary, now string) []types.Summary {
	out := make([]types.Summary, 0, len(items))
	for _, it := range items {
		if !isExpired(it.Expires, now) {
			out = append(out, it)
		}
	}
	return out
}

// FilterLayer 挑出指定层级的条目。
func FilterLayer(items []types.Summary, layer int) []types.Summary {
	out := make([]types.Summary, 0, len(items))
	for _, it := range items {
		if it.Layer == layer {
			out = append(out, it)
		}
	}
	return out
}

func isExpired(expires, now string) bool {
	if expires == "" {
		return false
	}
	if now == "" {
		return false
	}
	return now > expires
}
