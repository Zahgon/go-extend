// MIT License
// Copyright (c) 2020 Qi Yin <qiyin@thinkeridea.com>

package helper

const k = 1 << 10

// PanicRecover 帮助把 panic 转为 error返回，并获取堆栈信息打印日志。
// 该方法会把错误信息打印到标准错误输出，并包含一段堆栈信息，帮助我们快速查找程序问题。
func PanicRecover(r interface{}) error { _ = "STUB: not implemented"; return nil }
