package segment

import (
	"os"
	"sort"
)

// List 返回 dir 下所有段文件名，按名字升序。
func List(dir string) ([]string, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	out := make([]string, 0, len(ents))
	for _, e := range ents {
		if !e.IsDir() {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out, nil
}

// Count 返回段文件数量。
func Count(dir string) (int, error) {
	names, err := List(dir)
	if err != nil {
		return 0, err
	}
	return len(names), nil
}

// TotalSize 返回所有段文件字节数之和。
func TotalSize(dir string) (int64, error) {
	names, err := List(dir)
	if err != nil {
		return 0, err
	}
	var total int64
	for _, n := range names {
		sz, err := Size(dir, n)
		if err != nil {
			return 0, err
		}
		total += sz
	}
	return total, nil
}
