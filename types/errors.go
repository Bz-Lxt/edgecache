package types

import "errors"

var (
	ErrNotFound = errors.New("not found")
	ErrInvalid  = errors.New("invalid")
	ErrQuota    = errors.New("quota")
	ErrCanceled = errors.New("canceled")
	ErrConflict = errors.New("conflict")
	ErrExpired  = errors.New("expired")
	ErrLayer    = errors.New("layer")
	ErrOrigin   = errors.New("origin")
	ErrClosed   = errors.New("closed")
)

// Sentinel 列表，便于在 HTTP 层统一映射状态码。
var Sentinel = []error{
	ErrNotFound,
	ErrInvalid,
	ErrQuota,
	ErrCanceled,
	ErrConflict,
	ErrExpired,
	ErrLayer,
	ErrOrigin,
	ErrClosed,
}

// IsRetryable 返回错误是否值得上层重试（取消与参数错误不可重试）。
func IsRetryable(err error) bool {
	switch err {
	case ErrConflict, ErrQuota, ErrOrigin:
		return true
	default:
		return false
	}
}

// IsClientError 判断错误是否由调用方入参导致。
func IsClientError(err error) bool {
	switch err {
	case ErrInvalid, ErrNotFound, ErrLayer:
		return true
	default:
		return false
	}
}
