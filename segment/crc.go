package segment

import "github.com/Bz-Lxt/edgecache/digest"

// Checksum 返回值的 CRC-32 校验。
func Checksum(body []byte) uint32 { return digest.CRC32(body) }

// Intact 判断值与期望校验是否一致。
func Intact(body []byte, want uint32) bool { return Checksum(body) == want }

// WithChecksum 把 4 字节大端校验前置到值前面，写入时便于整体校验。
func WithChecksum(body []byte) []byte {
	cs := digest.CRC32(body)
	out := make([]byte, 4+len(body))
	out[0] = byte(cs >> 24)
	out[1] = byte(cs >> 16)
	out[2] = byte(cs >> 8)
	out[3] = byte(cs)
	copy(out[4:], body)
	return out
}

// StripChecksum 从带校验的值里拆出原始字节并校验完整性。
func StripChecksum(buf []byte) ([]byte, bool) {
	if len(buf) < 4 {
		return nil, false
	}
	want := uint32(buf[0])<<24 | uint32(buf[1])<<16 | uint32(buf[2])<<8 | uint32(buf[3])
	body := buf[4:]
	return body, Intact(body, want)
}
