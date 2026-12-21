// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import (
	"internal/runtime/syscall/linux"
	"structs"
	"unsafe"
)

const (
	_EINTR  = 4
	_EAGAIN = 11

	_AT_FDCWD = -100

	_CLOCK_REALTIME  = 0
	_CLOCK_MONOTONIC = 1

	_O_WRONLY   = 0x1
	_O_CREAT    = 0x40
	_O_TRUNC    = 0x200
	_O_NONBLOCK = 0x800
	_O_CLOEXEC  = 0x80000

	_F_GETFL = 3
	_F_SETFL = 4
)

type timespec struct {
	_    structs.HostLayout
	sec  int64
	nsec int64
}

//go:wasmimport env kw_sys_exit_group
func kw_sys_exit_group(code int64) int64

//go:wasmimport env kw_sys_write
//go:noescape
func kw_sys_write(fd int64, p unsafe.Pointer, n int64) int64

//go:wasmimport env kw_sys_read
//go:noescape
func kw_sys_read(fd int64, p unsafe.Pointer, n int64) int64

//go:wasmimport env kw_sys_openat
//go:noescape
func kw_sys_openat(dirfd int64, name *byte, flags, mode int64) int64

//go:wasmimport env kw_sys_close
func kw_sys_close(fd int64) int64

//go:wasmimport env kw_sys_fcntl
func kw_sys_fcntl(fd, cmd, arg int64) int64

//go:wasmimport env kw_sys_pipe2
//go:noescape
func kw_sys_pipe2(fds *[2]int32, flags int64) int64

//go:wasmimport env kw_sys_clock_gettime
//go:noescape
func kw_sys_clock_gettime(clkid int64, tp *timespec) int64

//go:wasmimport env kw_sys_nanosleep
//go:noescape
func kw_sys_nanosleep(req, rem *timespec) int64

//go:wasmimport env kw_sys_getrandom
//go:noescape
func kw_sys_getrandom(buf *byte, buflen, flags int64) int64

//go:wasmimport env kw_sys_brk
func kw_sys_brk(addr int64) int64

//go:wasmimport env kw_sys_mmap
func kw_sys_mmap(addr, length, prot, flags, fd, offset int64) int64

//go:wasmimport env kw_sys_sched_yield
func kw_sys_sched_yield() int64

func osinit() {
	physPageSize = 64 * 1024
	// On kwwasm64, the host places its MemAlloc metadata page and argv/envp/auxv
	// pages above the module's initial linear memory before calling main.
	// Start Go's sbrk break strictly above currentMemory() and sync brk so
	// Go's heap and kwwasm64's allocator never overlap.
	pages := currentMemory()
	if pages < 0 {
		throw("negative WebAssembly memory size")
	}
	top := uintptr(pages) * physPageSize
	if top < memRound(firstmoduledata.end) {
		top = memRound(firstmoduledata.end)
	}
	kw_sys_brk(int64(top))
	bloc = top
	blocMax = top
	numCPUStartup = getCPUCount()
	getg().m.procid = 2
}

//go:nosplit
func exit(code int32) {
	kw_sys_exit_group(int64(code))
}

//go:nosplit
func write1(fd uintptr, p unsafe.Pointer, n int32) int32 {
	return int32(kw_sys_write(int64(fd), p, int64(n)))
}

//go:nosplit
func read(fd int32, p unsafe.Pointer, n int32) int32 {
	return int32(kw_sys_read(int64(fd), p, int64(n)))
}

//go:nosplit
func open(name *byte, mode, perm int32) int32 {
	return int32(kw_sys_openat(_AT_FDCWD, name, int64(mode), int64(perm)))
}

//go:nosplit
func closefd(fd int32) int32 {
	return int32(kw_sys_close(int64(fd)))
}

//go:nosplit
func fcntl(fd, cmd, arg int32) (ret int32, errno int32) {
	r := kw_sys_fcntl(int64(fd), int64(cmd), int64(arg))
	if r < 0 && r >= -4095 {
		return -1, int32(-r)
	}
	return int32(r), 0
}

//go:nosplit
func pipe2(flags int32) (r, w int32, errno int32) {
	var fds [2]int32
	res := kw_sys_pipe2(&fds, int64(flags))
	if res < 0 && res >= -4095 {
		return -1, -1, int32(-res)
	}
	return fds[0], fds[1], 0
}

//go:nosplit
func setNonblock(fd int32) {
	flags, errno := fcntl(fd, _F_GETFL, 0)
	if errno == 0 {
		fcntl(fd, _F_SETFL, flags|_O_NONBLOCK)
	}
}

//go:nosplit
func walltime() (sec int64, nsec int32) {
	return walltime1()
}

//go:nosplit
func walltime1() (sec int64, nsec int32) {
	var ts timespec
	if kw_sys_clock_gettime(_CLOCK_REALTIME, &ts) != 0 {
		return 0, 0
	}
	return ts.sec, int32(ts.nsec)
}

//go:nosplit
func nanotime1() int64 {
	var ts timespec
	if kw_sys_clock_gettime(_CLOCK_MONOTONIC, &ts) != 0 {
		return 0
	}
	return ts.sec*1e9 + ts.nsec
}

//go:nosplit
func usleep(usec uint32) {
	var ts timespec
	ts.sec = int64(usec) / 1e6
	ts.nsec = (int64(usec) % 1e6) * 1e3
	kw_sys_nanosleep(&ts, nil)
}

func readRandom(r []byte) int {
	if len(r) == 0 {
		return 0
	}
	n := kw_sys_getrandom(&r[0], int64(len(r)), 0)
	if n < 0 {
		return 0
	}
	return int(n)
}

func goenvs() {
	goenvs_unix()
}

// Single-threaded implementation for syscall.AllThreadsSyscall.
//
//go:linkname syscall_runtime_doAllThreadsSyscall syscall.runtime_doAllThreadsSyscall
func syscall_runtime_doAllThreadsSyscall(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2, err uintptr) {
	return linux.Syscall6(trap, a1, a2, a3, a4, a5, a6)
}

//go:linkname ignoreSIGSYS os.ignoreSIGSYS
func ignoreSIGSYS() {}

//go:linkname restoreSIGSYS os.restoreSIGSYS
func restoreSIGSYS() {}

//go:linkname setsigsegv
func setsigsegv(pc uintptr) {}
