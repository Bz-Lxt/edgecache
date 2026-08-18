package segment

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Bz-Lxt/edgecache/digest"
)

// Name 由键摘要生成段文件名，保证文件名只含十六进制字符。
func Name(key string) string {
	return fmt.Sprintf("seg-%s.bin", digest.NormalizeID(digest.SumString(key)))
}

// Write 把值写入 dir 下的段文件，目录不存在则创建。
func Write(dir, name string, body []byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp := filepath.Join(dir, name+".tmp")
	if err := os.WriteFile(tmp, body, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, name))
}

// Read 读出 dir 下段文件的全部字节。
func Read(dir, name string) ([]byte, error) {
	return os.ReadFile(filepath.Join(dir, name))
}

// Remove 删除段文件，文件不存在视为成功。
func Remove(dir, name string) error {
	err := os.Remove(filepath.Join(dir, name))
	if err != nil && os.IsNotExist(err) {
		return nil
	}
	return err
}

// Exists 判断段文件是否存在。
func Exists(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

// Size 返回段文件字节数，不存在返回 0。
func Size(dir, name string) (int64, error) {
	fi, err := os.Stat(filepath.Join(dir, name))
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	return fi.Size(), nil
}
