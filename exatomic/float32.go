// MIT License
// Copyright (c) 2020 Qi Yin <qiyin@thinkeridea.com>

package exatomic

// SwapFloat32 atomically stores new into *addr and returns the previous *addr value.
func SwapFloat32(addr *float32, new float32) (old float32) { _ = "STUB: not implemented"; return 0 }

// CompareAndSwapFloat32 executes the compare-and-swap operation for an float32 value.
func CompareAndSwapFloat32(addr *float32, old, new float32) (swapped bool) {
	_ = "STUB: not implemented"
	return false
}

// AddFloat32 atomically adds delta to *addr and returns the new value.
func AddFloat32(addr *float32, delta float32) (new float32) { _ = "STUB: not implemented"; return 0 }

// LoadFloat32 atomically loads *addr.
func LoadFloat32(addr *float32) (val float32) { _ = "STUB: not implemented"; return 0 }

// StoreFloat32 atomically stores val into *addr.
func StoreFloat32(addr *float32, val float32) { _ = "STUB: not implemented"; return }
