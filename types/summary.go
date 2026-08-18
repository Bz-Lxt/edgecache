package types

// Summary 是面向运维页的单条缓存摘要，不含原始 Value。
type Summary struct {
	Key        string `json:"key"`
	Layer      int    `json:"layer"`
	TTL        int    `json:"ttl"`
	Expires    string `json:"expires"`
	Created    string `json:"created"`
	Updated    string `json:"updated"`
	Hits       int64  `json:"hits"`
	Generation uint64 `json:"generation"`
	Pinned     bool   `json:"pinned"`
	ETag       string `json:"etag"`
	Bytes      int    `json:"bytes"`
}

// FromEntry 把 Entry 压成 Summary。
func FromEntry(e Entry) Summary {
	return Summary{
		Key: e.Key, Layer: e.Layer, TTL: e.TTL, Expires: e.Expires,
		Created: e.Created, Updated: e.Updated, Hits: e.Hits,
		Generation: e.Generation, Pinned: e.Pinned, ETag: e.ETag,
		Bytes: len(e.Value),
	}
}

// Stats 是服务运行态统计。
type Stats struct {
	L1Size     int            `json:"l1_size"`
	L2Size     int            `json:"l2_size"`
	Capacity   int            `json:"capacity"`
	Generation uint64         `json:"generation"`
	Counters   map[string]int64 `json:"counters"`
}
