// MIT License
// Copyright (c) 2020 Qi Yin <qiyin@thinkeridea.com>

package exatomic

// SwapFloat64 atomically stores new into *addr and returns the previous *addr value.
func SwapFloat64(addr *float64, new float64) (old float64) { _ = "STUB: not implemented"; return 0 }

// CompareAndSwapFloat64 executes the compare-and-swap operation for an float64 value.
func CompareAndSwapFloat64(addr *float64, old, new float64) (swapped bool) {
	_ = "STUB: not implemented"
	return false
}

// AddFloat64 atomically adds delta to *addr and returns the new value.
func AddFloat64(addr *float64, delta float64) (new float64) { _ = "STUB: not implemented"; return 0 }

// LoadFloat64 atomically loads *addr.
func LoadFloat64(addr *float64) (val float64) { _ = "STUB: not implemented"; return 0 }

// StoreFloat64 atomically stores val into *addr.
func StoreFloat64(addr *float64, val float64) { _ = "STUB: not implemented"; return }
