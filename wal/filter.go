package wal

// FilterOp 过滤出指定动作的记录。
func FilterOp(recs []Record, op string) []Record {
	out := make([]Record, 0, len(recs))
	for _, rec := range recs {
		if rec.Op == op {
			out = append(out, rec)
		}
	}
	return out
}

// GroupOp 按动作名分组。
func GroupOp(recs []Record) map[string][]Record {
	out := map[string][]Record{}
	for _, rec := range recs {
		out[rec.Op] = append(out[rec.Op], rec)
	}
	return out
}

// Take returns the first n records preserving order.
func Take(recs []Record, n int) []Record {
	if n <= 0 || len(recs) == 0 {
		return nil
	}
	if n >= len(recs) {
		out := make([]Record, len(recs))
		copy(out, recs)
		return out
	}
	out := make([]Record, n)
	copy(out, recs[:n])
	return out
}
