// MIT License
// Copyright (c) 2020 Qi Yin <qiyin@thinkeridea.com>

package pool

import (
	"bytes"
	"sync"
	"unsafe"

	"github.com/thinkeridea/go-extend/exsync"
)

// BufferPool bytes.Buffer 的 sync.Pool 接口
// 可以直接 Get *bytes.Buffer 并 Reset Buffer
type BufferPool interface {

	// Get 从 Pool 中获取一个 *bytes.Buffer 实例, 该实例已经被 Reset
	Get() *bytes.Buffer
	// Put 把 *bytes.Buffer 放回 Pool 中
	Put(*bytes.Buffer)
}

var (
	buff64   exsync.OncePointer
	buff128  exsync.OncePointer
	buff512  exsync.OncePointer
	buff1024 exsync.OncePointer
	buff2048 exsync.OncePointer
	buff4096 exsync.OncePointer
	buff8192 exsync.OncePointer
)

type bufferPool struct {
	sync.Pool
}

// NewBuffer 创建一个指定容量的 BufferPool，这将是一个独立的非共享的，每次调用都会返回新的BufferPool
func NewBuffer(size int) BufferPool { _ = "STUB: not implemented"; return *new(BufferPool) }

func newBufferPool(size int) unsafe.Pointer { _ = "STUB: not implemented"; return *new(unsafe.Pointer) }

// GetBuff64 获取一个初始容量为 64 的 *bytes.Buffer Pool
func GetBuff64() BufferPool { _ = "STUB: not implemented"; return *new(BufferPool) }

// GetBuff128 获取一个初始容量为 128 的 *bytes.Buffer Pool
func GetBuff128() BufferPool { _ = "STUB: not implemented"; return *new(BufferPool) }

// GetBuff512 获取一个初始容量为 512 的 *bytes.Buffer Pool
func GetBuff512() BufferPool { _ = "STUB: not implemented"; return *new(BufferPool) }

// GetBuff1024 获取一个初始容量为 1024 的 *bytes.Buffer Pool
func GetBuff1024() BufferPool { _ = "STUB: not implemented"; return *new(BufferPool) }

// GetBuff2048 获取一个初始容量为 2048 的 *bytes.Buffer Pool
func GetBuff2048() BufferPool { _ = "STUB: not implemented"; return *new(BufferPool) }

// GetBuff4096 获取一个初始容量为 4096 的 *bytes.Buffer Pool
func GetBuff4096() BufferPool { _ = "STUB: not implemented"; return *new(BufferPool) }

// GetBuff8192 获取一个初始容量为 8192 的 *bytes.Buffer Pool
func GetBuff8192() BufferPool { _ = "STUB: not implemented"; return *new(BufferPool) }

// Get 从 Pool 中获取一个 *bytes.Buffer 实例, 该实例已经被 Reset
func (p *bufferPool) Get() *bytes.Buffer { _ = "STUB: not implemented"; return nil }

// Put 把 *bytes.Buffer 放回 Pool 中
func (p *bufferPool) Put(b *bytes.Buffer) { _ = "STUB: not implemented"; return }
