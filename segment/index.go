package segment

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Index 是段文件名到元数据的索引，供运维页列出 L2 内容。
type Index struct {
	Name string
	Size int64
}

// BuildIndex 扫描目录生成段索引，按段名升序。
func BuildIndex(dir string) ([]Index, error) {
	names, err := List(dir)
	if err != nil {
		return nil, err
	}
	out := make([]Index, 0, len(names))
	for _, n := range names {
		sz, _ := Size(dir, n)
		out = append(out, Index{Name: n, Size: sz})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// TotalIndexSize 返回索引里所有段的总字节数。
func TotalIndexSize(idx []Index) int64 {
	var total int64
	for _, e := range idx {
		total += e.Size
	}
	return total
}

// FindIndex 在索引里按段名二分查找。
func FindIndex(idx []Index, name string) (Index, bool) {
	i := sort.Search(len(idx), func(i int) bool { return idx[i].Name >= name })
	if i < len(idx) && idx[i].Name == name {
		return idx[i], true
	}
	return Index{}, false
}

// CleanStale 删除 .tmp 残留文件。
func CleanStale(dir string) (int, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	n := 0
	for _, e := range ents {
		if e.IsDir() {
			continue
		}
		if strings.HasSuffix(e.Name(), ".tmp") {
			if err := os.Remove(filepath.Join(dir, e.Name())); err == nil {
				n++
			}
		}
	}
	return n, nil
}

// FormatIndex 把一行索引格式化为可展示文本。
func FormatIndex(e Index) string {
	return fmt.Sprintf("%s\t%dB", e.Name, e.Size)
}
