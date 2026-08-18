package digest

import (
	"crypto/sha256"
	"hash"
	"io"
)

// Stream 是流式摘要写入器，用于大值的增量校验。
type Stream struct {
	h hash.Hash
}

// NewStream 构造一个 SHA-256 流式摘要。
func NewStream() *Stream { return &Stream{h: sha256.New()} }

// Write 写入一段字节。
func (s *Stream) Write(b []byte) (int, error) {
	return s.h.Write(b)
}

// Sum 结束并返回十六进制摘要。
func (s *Stream) Sum() string {
	return Encode(s.h.Sum(nil))
}

// Reset 复位以便复用。
func (s *Stream) Reset() { s.h.Reset() }

// CopyStream 把 r 全量拷到 w 并返回内容摘要。
func CopyStream(w io.Writer, r io.Reader) (string, int64, error) {
	h := sha256.New()
	mw := io.MultiWriter(w, h)
	n, err := io.Copy(mw, r)
	if err != nil {
		return "", n, err
	}
	return Encode(h.Sum(nil)), n, nil
}

// ReaderOf 把字节包装成可读流，便于统一接口。
type ReaderOf struct {
	data []byte
	pos  int
}

// NewReader 构造一个字节读取器。
func NewReader(b []byte) *ReaderOf { return &ReaderOf{data: b} }

// Read 实现 io.Reader。
func (r *ReaderOf) Read(p []byte) (int, error) {
	if r.pos >= len(r.data) {
		return 0, io.EOF
	}
	n := copy(p, r.data[r.pos:])
	r.pos += n
	return n, nil
}

// Len 返回剩余字节数。
func (r *ReaderOf) Len() int {
	if r.pos >= len(r.data) {
		return 0
	}
	return len(r.data) - r.pos
}
