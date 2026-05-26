// MIT License
// Copyright (c) 2020 Qi Yin <qiyin@thinkeridea.com>

package exstrings

// UnsafeReplaceToBytes 替换字符串，并返回 []byte，减少类型转换
// 如果输入是字面量字符串，返回结果不可以修改
func UnsafeReplaceToBytes(s, old, new string, n int) []byte { _ = "STUB: not implemented"; return nil }

// avoid allocation

// Compute number of replacements.

// avoid allocation

// Apply replacements to buffer.

// ReplaceToBytes 替换字符串，并返回 []byte，减少类型转换
// 如果在字符串串中找不到子串，会发生内存拷贝
// 这个方法返回的 []byte 是安全，可以进行修改
func ReplaceToBytes(s, old, new string, n int) []byte { _ = "STUB: not implemented"; return nil }

// avoid allocation

// Compute number of replacements.

// avoid allocation

// Apply replacements to buffer.

/*
RepeatToBytes 返回由字符串s的计数副本组成的 []byte。
该方法是对标准库 strings.Repeat 修改，对于创建大字符串能有效减少内存分配。

如果计数为负或 len(s) * count 溢出将触发panic。
*/
func RepeatToBytes(s string, count int) []byte {
	_ = "STUB: not implemented"
	// Since we cannot return an error on overflow,
	// we should panic if the repeat will generate
	// an overflow.
	// See Issue golang.org/issue/16237
	return nil
}

// JoinToBytes 使用 sep 连接 a 的字符串并返回 []byte
// 该方法是对标准库 strings.Join 修改，配合 unsafe 包能有效减少内存分配。
func JoinToBytes(a []string, sep string) []byte { _ = "STUB: not implemented"; return nil }
