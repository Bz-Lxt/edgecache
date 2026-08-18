package wal

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// Iterator 流式遍历 WAL 文件，避免大日志一次性进内存。
type Iterator struct {
	f    *os.File
	buf  []byte
	off  int64
}

// OpenIterator 打开一个 WAL 文件做顺序遍历。
func OpenIterator(path string) (*Iterator, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	return &Iterator{f: f, buf: make([]byte, 1<<16)}, nil
}

// Next 读出下一条记录；读到末尾返回 io.EOF。
func (it *Iterator) Next() (Record, error) {
	header := make([]byte, 8)
	if _, err := io.ReadFull(it.f, header); err != nil {
		return Record{}, err
	}
	n := int(uint32(header[4])<<24 | uint32(header[5])<<16 | uint32(header[6])<<8 | uint32(header[7]))
	body := make([]byte, n)
	if _, err := io.ReadFull(it.f, body); err != nil {
		return Record{}, err
	}
	rec, err := Decode(append(header, body...))
	if err != nil {
		return Record{}, err
	}
	it.off += int64(8 + n)
	return rec, nil
}

// Close 关闭迭代器。
func (it *Iterator) Close() error {
	if it == nil || it.f == nil {
		return nil
	}
	return it.f.Close()
}

// Offset 返回已读字节偏移。
func (it *Iterator) Offset() int64 { return it.off }

// Each 把 WAL 文件里每条记录回调一遍，读到 EOF 正常结束。
func Each(path string, fn func(Record) error) error {
	it, err := OpenIterator(path)
	if err != nil {
		return err
	}
	defer it.Close()
	for {
		rec, err := it.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if err := fn(rec); err != nil {
			return err
		}
	}
}

// Summarize 返回 WAL 文件的动作直方图与总条数。
func Summarize(path string) (map[string]int, int, error) {
	counts := map[string]int{}
	total := 0
	err := Each(path, func(r Record) error {
		counts[r.Op]++
		total++
		return nil
	})
	return counts, total, err
}

// MarshalRecords 把记录切片编成可读文本。
func MarshalRecords(recs []Record) ([]byte, error) {
	out, err := json.MarshalIndent(recs, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal records: %w", err)
	}
	return out, nil
}
