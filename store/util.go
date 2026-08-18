package store

import "errors"

// ErrClosed 在未打开或已关闭的连接上操作时返回。
var ErrClosed = errors.New("store closed")

// Min returns the smaller of two ints.
func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Max returns the larger of two ints.
func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Clamp limits v to [lo, hi].
func Clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// ZeroAt returns v or 0 when negative.
func ZeroAt(v int64) int64 {
	if v < 0 {
		return 0
	}
	return v
}
