package segment

import (
	"errors"
	"io"
	"os"
	"path/filepath"
)

// Reader 是段文件的流式读取器，避免大值一次性进内存。
type Reader struct {
	f   *os.File
	rem int64
}

// OpenReader 打开一个段文件做流式读取，自带校验头剥离。
func OpenReader(dir, name string) (*Reader, error) {
	f, err := os.Open(filepath.Join(dir, name))
	if err != nil {
		return nil, err
	}
	fi, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	r := &Reader{f: f, rem: fi.Size()}
	if err := r.skipChecksum(); err != nil {
		_ = f.Close()
		return nil, err
	}
	return r, nil
}

// skipChecksum 跳过 4 字节校验头。
func (r *Reader) skipChecksum() error {
	header := make([]byte, 4)
	if _, err := io.ReadFull(r.f, header); err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			r.rem = 0
			return nil
		}
		return err
	}
	r.rem -= 4
	if r.rem < 0 {
		r.rem = 0
	}
	return nil
}

// Read 实现 io.Reader。
func (r *Reader) Read(p []byte) (int, error) {
	if r.rem <= 0 {
		return 0, io.EOF
	}
	if int64(len(p)) > r.rem {
		p = p[:r.rem]
	}
	n, err := r.f.Read(p)
	r.rem -= int64(n)
	return n, err
}

// Close 关闭读取器。
func (r *Reader) Close() error {
	if r == nil || r.f == nil {
		return nil
	}
	return r.f.Close()
}

// Remaining 返回剩余可读字节数。
func (r *Reader) Remaining() int64 { return r.rem }

// Writer 是段文件的流式写入器，带校验尾追加。
type Writer struct {
	f    *os.File
	cs   uint32
	n    int64
	dir  string
	name string
}

// NewWriter 构造一个写往 dir/name 的流式写入器。
func NewWriter(dir, name string) (*Writer, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	final := filepath.Join(dir, name)
	f, err := os.Create(final)
	if err != nil {
		return nil, err
	}
	return &Writer{f: f, dir: dir, name: name}, nil
}

// Write 实现 io.Writer，同时更新 CRC。
func (w *Writer) Write(p []byte) (int, error) {
	n, err := w.f.Write(p)
	if err == nil {
		w.cs = updateCRC(w.cs, p[:n])
		w.n += int64(n)
	}
	return n, err
}

// Close 把校验头补到段尾并关闭。段文件格式为：body + crc(u32 大端)。
func (w *Writer) Close() error {
	tail := make([]byte, 4)
	tail[0] = byte(w.cs >> 24)
	tail[1] = byte(w.cs >> 16)
	tail[2] = byte(w.cs >> 8)
	tail[3] = byte(w.cs)
	if _, err := w.f.Write(tail); err != nil {
		_ = w.f.Close()
		return err
	}
	return w.f.Close()
}

// Bytes 返回已写入字节数（不含校验尾）。
func (w *Writer) Bytes() int64 { return w.n }

// Name 返回段名。
func (w *Writer) Name() string { return w.name }

func updateCRC(cs uint32, b []byte) uint32 {
	cs = ^cs
	for _, x := range b {
		cs ^= uint32(x)
		for i := 0; i < 8; i++ {
			if cs&1 == 1 {
				cs = (cs >> 1) ^ 0xEDB88320
			} else {
				cs >>= 1
			}
		}
	}
	return ^cs
}
