package wal

import "encoding/json"

// DumpJSON 把记录切片编成 JSON 字节，便于运维页转储。
func DumpJSON(recs []Record) ([]byte, error) {
	return json.Marshal(recs)
}

// CountByOp 按动作名统计记录数。
func CountByOp(recs []Record) map[string]int {
	out := map[string]int{}
	for _, rec := range recs {
		out[rec.Op]++
	}
	return out
}

// LastSeq 返回记录切片里的最大序号。
func LastSeq(recs []Record) uint64 {
	var n uint64
	for _, rec := range recs {
		if rec.Seq > n {
			n = rec.Seq
		}
	}
	return n
}
