package ledger

import (
	"encoding/csv"
	"io"
	"strconv"
	"strings"
)

// ExportCSV 把账本条目写成 CSV，便于离线审计。
func ExportCSV(w io.Writer, entries []Entry) error {
	cw := csv.NewWriter(w)
	defer cw.Flush()
	if err := cw.Write([]string{"seq", "op", "key", "stamp", "layer", "note"}); err != nil {
		return err
	}
	for _, e := range entries {
		if err := cw.Write([]string{
			strconv.FormatUint(e.Seq, 10),
			e.Op, e.Key, e.Stamp,
			strconv.Itoa(e.Layer), e.Note,
		}); err != nil {
			return err
		}
	}
	return nil
}

// ImportCSV 把 CSV 文本解析回账本条目。
func ImportCSV(text string) ([]Entry, error) {
	r := csv.NewReader(strings.NewReader(text))
	r.FieldsPerRecord = -1
	rows, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	out := make([]Entry, 0, len(rows)-1)
	for i, row := range rows {
		if i == 0 {
			continue // 跳过表头
		}
		if len(row) < 6 {
			continue
		}
		seq, _ := strconv.ParseUint(row[0], 10, 64)
		layer, _ := strconv.Atoi(row[4])
		out = append(out, Entry{
			Seq: seq, Op: row[1], Key: row[2], Stamp: row[3], Layer: layer, Note: row[5],
		})
	}
	return out, nil
}

// Summary 返回按动作的计数与按键的最早时间。
type Summary struct {
	ByOp   map[string]int
	FirstByOp map[string]string
}

// Summarize 汇总一批账本条目。
func Summarize(entries []Entry) Summary {
	s := Summary{
		ByOp:       map[string]int{},
		FirstByOp:  map[string]string{},
	}
	for _, e := range entries {
		s.ByOp[e.Op]++
		if cur, ok := s.FirstByOp[e.Op]; !ok || e.Stamp < cur {
			s.FirstByOp[e.Op] = e.Stamp
		}
	}
	return s
}

// FilterOp 过滤出指定动作的账本条目。
func FilterOp(entries []Entry, op string) []Entry {
	out := make([]Entry, 0, len(entries))
	for _, e := range entries {
		if e.Op == op {
			out = append(out, e)
		}
	}
	return out
}

// Latest 返回每个键最近一次记录。
func Latest(entries []Entry) map[string]Entry {
	out := map[string]Entry{}
	for _, e := range entries {
		if cur, ok := out[e.Key]; !ok || e.Seq > cur.Seq {
			out[e.Key] = e
		}
	}
	return out
}
