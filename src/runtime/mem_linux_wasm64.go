// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import "unsafe"

func sbrk(n uintptr) unsafe.Pointer {
	const (
		protRW  = 0x3  // PROT_READ | PROT_WRITE
		mapAnon = 0x22 // MAP_PRIVATE | MAP_ANONYMOUS
	)
	if n > ^uintptr(0)-(physPageSize-1) {
		return nil
	}
	n = memRound(n)
	if bloc < blocMax && n <= blocMax-bloc {
		bl := bloc
		bloc += n
		return unsafe.Pointer(bl)
	}
	// Allocate through anonymous mmap so Go's heap and external file-backed
	// syscall.Mmap calls share kwwasm64's bump allocator without overlapping.
	res := kw_sys_mmap(0, int64(n), protRW, mapAnon, -1, 0)
	if res <= 0 {
		return nil
	}
	p := uintptr(res)
	if rem := p & (physPageSize - 1); rem != 0 {
		// kwwasm64 aligns mmap to 4 KiB; re-align to Go's 64 KiB physPageSize.
		pad := physPageSize - rem
		extra := kw_sys_mmap(0, int64(pad), protRW, mapAnon, -1, 0)
		if extra <= 0 {
			return nil
		}
		if uintptr(extra) == p+n {
			p += pad
		} else {
			big := kw_sys_mmap(0, int64(n+physPageSize), protRW, mapAnon, -1, 0)
			if big <= 0 {
				return nil
			}
			p = alignUp(uintptr(big), physPageSize)
		}
	}
	bloc = p + n
	blocMax = bloc
	return unsafe.Pointer(p)
}

// Implemented in src/runtime/sys_wasmx.s.
func currentMemory() int32
