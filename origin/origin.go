package origin

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Bz-Lxt/edgecache/types"
)

// Origin 抽象回源数据源：按键取值与查询存在性。
type Origin interface {
	Fetch(ctx context.Context, key string) ([]byte, error)
	Exists(ctx context.Context, key string) bool
	Name() string
}

// Local 用本机一个目录模拟回源：键直接作为目录下文件名，便于源更新后重读。
type Local struct {
	dir string
}

// NewLocal 构造一个指向 dir 的本地回源。
func NewLocal(dir string) *Local { return &Local{dir: dir} }

// Dir 返回回源目录。
func (l *Local) Dir() string { return l.dir }

// Name 返回回源标识。
func (l *Local) Name() string { return "local:" + l.dir }

// Fetch 读取回源文件；文件缺失返回 ErrNotFound，便于上层回填区分。
func (l *Local) Fetch(ctx context.Context, key string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, types.ErrCanceled
	}
	if l.dir == "" {
		return nil, types.ErrNotFound
	}
	body, err := os.ReadFile(l.path(key))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, types.ErrNotFound
		}
		return nil, types.ErrOrigin
	}
	return body, nil
}

// Exists 判断回源是否有该键。
func (l *Local) Exists(ctx context.Context, key string) bool {
	if l.dir == "" {
		return false
	}
	_, err := os.Stat(l.path(key))
	return err == nil
}

// Write 把值写入回源文件，用于测试与运维页注入。键中的不安全字符会被清洗，绝不逃逸出目录。
func (l *Local) Write(ctx context.Context, key string, body []byte) error {
	if err := ctx.Err(); err != nil {
		return types.ErrCanceled
	}
	if l.dir == "" {
		return types.ErrInvalid
	}
	if key == "" {
		return types.ErrInvalid
	}
	if err := os.MkdirAll(l.dir, 0o755); err != nil {
		return err
	}
	final := l.path(key)
	tmp := final + ".tmp"
	if err := os.WriteFile(tmp, body, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, final)
}

// Remove 删除回源文件。
func (l *Local) Remove(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return types.ErrCanceled
	}
	if l.dir == "" {
		return types.ErrInvalid
	}
	err := os.Remove(l.path(key))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func (l *Local) path(key string) string {
	return filepath.Join(l.dir, safe(key))
}

// safe 把键中的目录分隔符替换成下划线，防止逃逸出回源目录。
func safe(key string) string {
	if key == "" {
		return "_empty_"
	}
	out := strings.NewReplacer(string(filepath.Separator), "_", "\x00", "_", "..", "__").Replace(key)
	if out == "" {
		return "_empty_"
	}
	return out
}

// ETag 返回回源文件的内容摘要，便于判断是否需要刷新缓存。
func (l *Local) ETag(ctx context.Context, key string) (string, error) {
	body, err := l.Fetch(ctx, key)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", crc32Of(body)), nil
}

func crc32Of(body []byte) uint32 {
	var n uint32 = 0xFFFFFFFF
	for _, b := range body {
		n ^= uint32(b)
		for i := 0; i < 8; i++ {
			if n&1 == 1 {
				n = (n >> 1) ^ 0xEDB88320
			} else {
				n >>= 1
			}
		}
	}
	return n ^ 0xFFFFFFFF
}
