package digest

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
)

// Derive 从主密钥与上下文派生一个子摘要，用于分层命名空间。
func Derive(master, context string) string {
	h := hmac.New(sha256.New, []byte(master))
	h.Write([]byte(context))
	return Encode(h.Sum(nil))
}

// Bucket 把键映射到 [0, n) 的桶号，用于分片。
func Bucket(key string, n int) int {
	if n <= 0 {
		return 0
	}
	return int(Mix64([]byte(key)) % uint64(n))
}

// Shard 把键映射到两位十六进制的前缀，用于目录分片。
func Shard(key string) string {
	h := FNV1a(key)
	out := make([]byte, 2)
	const hexd = "0123456789abcdef"
	out[0] = hexd[(h>>4)&0xf]
	out[1] = hexd[h&0xf]
	return string(out)
}

// Version 给摘要加一个版本前缀，便于未来升级哈希算法。
func Version(v int, sum string) string {
	buf := make([]byte, 4, 4+len(sum))
	binary.BigEndian.PutUint32(buf, uint32(v))
	return Encode(buf) + ":" + sum
}

// EqualVersion 判断两个带版本摘要是否同版本同值。
func EqualVersion(a, b string) bool {
	if len(a) < 9 || len(b) < 9 {
		return a == b
	}
	return a[:9] == b[:9] && a[9:] == b[9:]
}

// Fold 把长摘要折成 n 字节定长短摘要，便于索引。
func Fold(sum string, n int) string {
	if n <= 0 || len(sum) <= n {
		return sum
	}
	out := make([]byte, n)
	for i := 0; i < len(sum); i++ {
		out[i%n] ^= sum[i]
	}
	return string(out)
}
