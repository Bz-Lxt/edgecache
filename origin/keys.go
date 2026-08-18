package origin

import (
	"context"
	"os"
	"sort"
	"strings"
)

// Keys 返回回源目录下的全部键（按文件名升序），即全部可回源的键。
func (l *Local) Keys(ctx context.Context) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ents, err := os.ReadDir(l.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	out := make([]string, 0, len(ents))
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(name, ".tmp") {
			continue
		}
		out = append(out, name)
	}
	sort.Strings(out)
	return out, nil
}

// Size 返回回源目录总字节数。
func (l *Local) Size(ctx context.Context) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	keys, err := l.Keys(ctx)
	if err != nil {
		return 0, err
	}
	var total int64
	for _, k := range keys {
		fi, err := os.Stat(l.path(k))
		if err != nil {
			continue
		}
		total += fi.Size()
	}
	return total, nil
}

// Path 返回键对应的回源文件路径。
func (l *Local) Path(key string) string { return l.path(key) }
