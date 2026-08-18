package types

import "strings"

// LayerError 记录最近一次失败的操作，供运维页「最近错误」视图展示。
type LayerError struct {
	ID     int64  `json:"id"`
	Stamp  string `json:"stamp"`
	Op     string `json:"op"`
	Key    string `json:"key"`
	Layer  int    `json:"layer"`
	Reason string `json:"reason"`
}

// Op 常量：写路径里记录到 WAL 与审计账本的动作名。
const (
	OpPut        = "put"
	OpPutLayer   = "put_layer"
	OpInvalidate = "invalidate"
	OpEvict      = "evict"
	OpWarm       = "warm"
	OpPromote    = "promote"
)

// FormatReason 把错误压成单行可展示文本。
func FormatReason(err error) string {
	if err == nil {
		return ""
	}
	return strings.TrimSpace(err.Error())
}

// OpKind 把动作归类为读或写。
func OpKind(op string) string {
	switch op {
	case OpPut, OpPutLayer, OpInvalidate, OpEvict, OpWarm, OpPromote:
		return "write"
	default:
		return "read"
	}
}
