package digest

import (
	"crypto/sha256"
	"encoding/binary"
)

// Sum 返回 body 的 SHA-256 摘要十六进制串。
func Sum(body []byte) string {
	sum := sha256.Sum256(body)
	return Encode(sum[:])
}

// SumString 返回字符串的摘要。
func SumString(s string) string { return Sum([]byte(s)) }

// CRC32 返回 body 的 CRC-32 校验（IEEE 多项式），用于段文件完整性校验。
func CRC32(body []byte) uint32 {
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

// Mix64 把任意多段字节混成一个 64 位无符号整数，用于世代与桶分配。
func Mix64(parts ...[]byte) uint64 {
	h := sha256.New()
	for _, p := range parts {
		_, _ = h.Write(p)
	}
	sum := h.Sum(nil)
	return binary.BigEndian.Uint64(sum[:8])
}

// FNV1a 是非加密的快速散列，用于内部哈希桶选择。
func FNV1a(s string) uint64 {
	var h uint64 = 14695981039346656037
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 1099511628211
	}
	return h
}
