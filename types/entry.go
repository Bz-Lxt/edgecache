package types

// Layer 常量：缓存条目所在层级。
const (
	LayerOrigin = 0 // 仅用于标注回源，不会落盘
	LayerL1     = 1 // 内存层，同时持久化到 SQLite
	LayerL2     = 2 // 文件段层，值落在 l2/ 目录
)

// LayerName 返回层级的可读名称。
func LayerName(layer int) string {
	switch layer {
	case LayerL1:
		return "L1"
	case LayerL2:
		return "L2"
	case LayerOrigin:
		return "ORIGIN"
	default:
		return "?"
	}
}

// Entry 是一条缓存条目。L1 条目把 Value 同时保存在内存与 SQLite；
// L2 条目把 Value 写在段文件里，SQLite 只存元数据与段名。
type Entry struct {
	Key        string `json:"key"`
	Value      []byte `json:"value,omitempty"`
	Layer      int    `json:"layer"`
	TTL        int    `json:"ttl"`          // 秒，0 表示不过期
	Expires    string `json:"expires"`      // 北京时间过期点，空表示永不过期
	Created    string `json:"created"`
	Updated    string `json:"updated"`
	Hits       int64  `json:"hits"`
	Generation uint64 `json:"generation"`
	Pinned     bool   `json:"pinned"`
	ETag       string `json:"etag"`  // 值的内容摘要
	Segment    string `json:"seg"`   // L2 条目的段文件名
}

// CloneEntry 返回条目的浅拷贝，Value 切片独立。
func CloneEntry(e Entry) Entry {
	out := e
	if len(e.Value) > 0 {
		v := make([]byte, len(e.Value))
		copy(v, e.Value)
		out.Value = v
	}
	return out
}

// ValidKey 判断键是否合法：非空、无空白字符、长度受限。
func ValidKey(key string) bool {
	if len(key) == 0 || len(key) > 4096 {
		return false
	}
	for i := 0; i < len(key); i++ {
		c := key[i]
		if c <= ' ' || c == 0x7f {
			return false
		}
	}
	return true
}
