package segment

import (
	"fmt"
	"path/filepath"
)

// Store 是 L2 段文件仓库，绑定一个目录。
type Store struct {
	dir string
}

// NewStore 构造一个指向 dir 的段仓库。
func NewStore(dir string) *Store { return &Store{dir: dir} }

// Dir 返回仓库目录。
func (s *Store) Dir() string { return s.dir }

// Put 写入一个键的值，段名由键摘要推导。
func (s *Store) Put(key string, body []byte) (string, error) {
	name := Name(key)
	if err := Write(s.dir, name, WithChecksum(body)); err != nil {
		return "", err
	}
	return name, nil
}

// Get 读出键的值并校验完整性；损坏返回错误。
func (s *Store) Get(key string) ([]byte, error) {
	name := Name(key)
	buf, err := Read(s.dir, name)
	if err != nil {
		return nil, err
	}
	body, ok := StripChecksum(buf)
	if !ok {
		return nil, fmt.Errorf("segment checksum mismatch: %s", name)
	}
	return body, nil
}

// Delete 删除键对应的段文件。
func (s *Store) Delete(key string) error {
	return Remove(s.dir, Name(key))
}

// Has 判断键是否有段文件。
func (s *Store) Has(key string) bool { return Exists(s.dir, Name(key)) }

// Names 返回所有段文件名。
func (s *Store) Names() ([]string, error) { return List(s.dir) }

// Size 返回仓库总字节数。
func (s *Store) Size() (int64, error) { return TotalSize(s.dir) }

// Purge 清空仓库目录下所有段文件。
func (s *Store) Purge() error {
	names, err := List(s.dir)
	if err != nil {
		return err
	}
	for _, n := range names {
		if err := Remove(s.dir, n); err != nil {
			return err
		}
	}
	return nil
}

// Path 返回键对应段文件的完整路径。
func (s *Store) Path(key string) string {
	return filepath.Join(s.dir, Name(key))
}
