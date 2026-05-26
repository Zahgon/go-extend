// MIT License
// Copyright (c) 2020 Qi Yin <qiyin@thinkeridea.com>

package exstrings

const (
	// PadLeft 在左侧填充字符串为指定长度。
	PadLeft = iota

	// PadBoth 在两边填充字符串为指定长度，如果补充长度是奇数，右边的字符会更多一些。
	PadBoth

	// PadRight 在右侧填充字符串为指定长度。
	PadRight
)

// repeat 重复字符串到指定长度, []byte必须有充足的容量。
func repeat(b []byte, pad string, padLen int) { _ = "STUB: not implemented"; return }

/*
Pad 使用另一个字符串填充字符串为指定长度。

该函数返回 s 被从左端、右端或者同时两端被填充到制定长度后的结果。
填充方向由 falg 控制，可选值：PadLeft、PadBoth、PadRight。

在两边填充字符串为指定长度，如果补充长度是奇数，右边的字符会更多一些。
*/
func Pad(s, pad string, c, falg int) string { _ = "STUB: not implemented"; return "" }

// LeftPad 使用另一个字符串从左端填充字符串为指定长度。
func LeftPad(s, pad string, c int) string { _ = "STUB: not implemented"; return "" }

// RightPad 使用另一个字符串从右端填充字符串为指定长度。
func RightPad(s, pad string, c int) string { _ = "STUB: not implemented"; return "" }

// BothPad 使用另一个字符串从两端填充字符串为指定长度，
// 如果补充长度是奇数，右边的字符会更多一些。
func BothPad(s, pad string, c int) string { _ = "STUB: not implemented"; return "" }

/*
UnsafePad 使用另一个字符串填充字符串为指定长度。

该函数使用 unsafe 包转换数据类型，降低内存分配。

该函数返回 s 被从左端、右端或者同时两端被填充到制定长度后的结果。
填充方向由 falg 控制，可选值：PadLeft、PadBoth、PadRight。

在两边填充字符串为指定长度，如果补充长度是奇数，右边的字符会更多一些。

Deprecated: 不在使用 Unsafe 前缀
*/
func UnsafePad(s, pad string, c, falg int) string { _ = "STUB: not implemented"; return "" }

// UnsafeLeftPad 使用另一个字符串从左端填充字符串为指定长度。
//
// 该函数使用 unsafe 包转换数据类型，降低内存分配。
// Deprecated: 不在使用 Unsafe 前缀
func UnsafeLeftPad(s, pad string, c int) string { _ = "STUB: not implemented"; return "" }

// UnsafeRightPad 使用另一个字符串从右端填充字符串为指定长度。
//
// 该函数使用 unsafe 包转换数据类型，降低内存分配。
// Deprecated: 不在使用 Unsafe 前缀
func UnsafeRightPad(s, pad string, c int) string { _ = "STUB: not implemented"; return "" }

// UnsafeBothPad 使用另一个字符串从两端填充字符串为指定长度，
// 如果补充长度是奇数，右边的字符会更多一些。
//
// 该函数使用 unsafe 包转换数据类型，降低内存分配。
// Deprecated: 不在使用 Unsafe 前缀
func UnsafeBothPad(s, pad string, c int) string { _ = "STUB: not implemented"; return "" }
