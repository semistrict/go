// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !linux && (wasm || wasm32 || wasm64)

package runtime

import (
	"internal/goarch"
	"unsafe"
)

func osinit() {
	// https://webassembly.github.io/spec/core/exec/runtime.html#memory-instances
	physPageSize = 64 * 1024
	if goarch.IsWasm32 != 0 && firstmoduledata.end > ^uintptr(0)-(physPageSize-1) {
		throw("initial WebAssembly memory exceeds uintptr range")
	}
	initBloc()
	pages := currentMemory()
	if pages < 0 {
		throw("negative WebAssembly memory size")
	}
	if goarch.IsWasm32 != 0 && uintptr(pages) > ^uintptr(0)/physPageSize {
		// Only account for memory whose exclusive end fits in uintptr.
		pages = int32(^uintptr(0) / physPageSize)
	}
	blocMax = uintptr(pages) * physPageSize // record the initial linear memory size
	numCPUStartup = getCPUCount()
	getg().m.procid = 2
}

// Stubs so tests can link correctly. These should never be called.
func open(name *byte, mode, perm int32) int32        { panic("not implemented") }
func closefd(fd int32) int32                         { panic("not implemented") }
func read(fd int32, p unsafe.Pointer, n int32) int32 { panic("not implemented") }
