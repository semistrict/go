// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import "unsafe"

func sbrk(n uintptr) unsafe.Pointer {
	bl := bloc
	if n > ^uintptr(0)-(physPageSize-1) {
		return nil
	}
	n = memRound(n)
	if n > ^uintptr(0)-bl {
		return nil
	}
	if bl+n > blocMax {
		res := uintptr(kw_sys_brk(int64(bl + n)))
		if res < bl+n {
			return nil
		}
		blocMax = bl + n
	}
	bloc += n
	return unsafe.Pointer(bl)
}

// Implemented in src/runtime/sys_wasmx.s.
func currentMemory() int32
