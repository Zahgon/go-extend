// MIT License
// Copyright (c) 2020 Qi Yin <qiyin@thinkeridea.com>

package exnet

import (
	"net"
	"net/http"
)

// HasLocalIPddr 检测 IP 地址字符串是否是内网地址
// Deprecated: 此为一个错误名称错误拼写的函数，计划在将来移除，请使用 HasLocalIPAddr 函数
func HasLocalIPddr(ip string) bool { _ = "STUB: not implemented"; return false }

// HasLocalIPAddr 检测 IP 地址字符串是否是内网地址
func HasLocalIPAddr(ip string) bool { _ = "STUB: not implemented"; return false }

// HasLocalIP 检测 IP 地址是否是内网地址
// 通过直接对比ip段范围效率更高，详见：https://github.com/thinkeridea/go-extend/issues/2
func HasLocalIP(ip net.IP) bool { _ = "STUB: not implemented"; return false }

// 10.0.0.0/8
// 172.16.0.0/12
// 169.254.0.0/16
// 192.168.0.0/16

// ClientIP 尽最大努力实现获取客户端 IP 的算法。
// 解析 X-Real-IP 和 X-Forwarded-For 以便于反向代理（nginx 或 haproxy）可以正常工作。
func ClientIP(r *http.Request) string { _ = "STUB: not implemented"; return "" }

// ClientPublicIP 尽最大努力实现获取客户端公网 IP 的算法。
// 解析 X-Real-IP 和 X-Forwarded-For 以便于反向代理（nginx 或 haproxy）可以正常工作。
func ClientPublicIP(r *http.Request) string { _ = "STUB: not implemented"; return "" }

// RemoteIP 通过 RemoteAddr 获取 IP 地址， 只是一个快速解析方法。
func RemoteIP(r *http.Request) string { _ = "STUB: not implemented"; return "" }

// IPString2Long 把ip字符串转为数值
func IPString2Long(ip string) (uint, error) { _ = "STUB: not implemented"; return 0, nil }

// Long2IPString 把数值转为ip字符串
func Long2IPString(i uint) (string, error) { _ = "STUB: not implemented"; return "", nil }

// IP2Long 把net.IP转为数值
func IP2Long(ip net.IP) (uint, error) { _ = "STUB: not implemented"; return 0, nil }

// Long2IP 把数值转为net.IP
func Long2IP(i uint) (net.IP, error) { _ = "STUB: not implemented"; return *new(net.IP), nil }
