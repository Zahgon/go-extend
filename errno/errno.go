// MIT License
// Copyright (c) 2020 Qi Yin <qiyin@thinkeridea.com>

package errno

// Errno 包含错误码和错误消息的接口，适用于应用程序错误
type Errno interface {
	error

	// Code 返回错误编码
	Code() int

	// Message 返回错误消息文本
	Message() string
}

// errno 包含错误码和错误消息，适用于应用程序错误
type errno struct {
	code    int
	message string
}

// Code 返回错误编码
func (e *errno) Code() int {
	_ = "STUB: not implemented"

	// Message 返回错误消息文本
	return 0
}

func (e *errno) Message() string {
	_ = "STUB: not implemented"

	// Error error 接口实现，格式化 Errno 信息
	return ""
}

func (e *errno) Error() string { _ = "STUB: not implemented"; return "" }

// New 给定错误码及错误格式化文本，返回一个 Errno
// 每 New 一次返回一个新的 Errno， 即使 code 和 message 相同
func New(code int, message string) Errno { _ = "STUB: not implemented"; return *new(Errno) }

// NewCode 给定错误码，返回一个 Errno
// 每 New 一次返回一个新的 Errno， 即使 code 相同
func NewCode(code int) Errno { _ = "STUB: not implemented"; return *new(Errno) }
