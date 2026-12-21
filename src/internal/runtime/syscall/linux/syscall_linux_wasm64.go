// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package linux

// Direct named env.kw_sys_* Linux syscall imports for kwwasm64 (and LTO/PGO
// inlining when linked directly into a wasm64 kernel), with env.kw_uk_syscall
// as fallback for uncommon syscall numbers.

//go:wasmimport env kw_uk_syscall
func kw_uk_syscall(nr, a0, a1, a2, a3, a4, a5 int64) int64

//go:wasmimport env kw_sys_getcwd
func kw_sys_getcwd(buf, size int64) int64

//go:wasmimport env kw_sys_eventfd2
func kw_sys_eventfd2(initval, flags int64) int64

//go:wasmimport env kw_sys_epoll_create1
func kw_sys_epoll_create1(flags int64) int64

//go:wasmimport env kw_sys_epoll_ctl
func kw_sys_epoll_ctl(epfd, op, fd, event int64) int64

//go:wasmimport env kw_sys_epoll_pwait
func kw_sys_epoll_pwait(epfd, events, maxevents, timeout, sigmask, sigsetsize int64) int64

//go:wasmimport env kw_sys_dup
func kw_sys_dup(oldfd int64) int64

//go:wasmimport env kw_sys_dup3
func kw_sys_dup3(oldfd, newfd, flags int64) int64

//go:wasmimport env kw_sys_fcntl
func kw_sys_fcntl(fd, cmd, arg int64) int64

//go:wasmimport env kw_sys_ioctl
func kw_sys_ioctl(fd, req, arg int64) int64

//go:wasmimport env kw_sys_mkdirat
func kw_sys_mkdirat(dirfd, path, mode int64) int64

//go:wasmimport env kw_sys_unlinkat
func kw_sys_unlinkat(dirfd, path, flags int64) int64

//go:wasmimport env kw_sys_symlinkat
func kw_sys_symlinkat(target, newdirfd, linkpath int64) int64

//go:wasmimport env kw_sys_linkat
func kw_sys_linkat(olddirfd, oldpath, newdirfd, newpath, flags int64) int64

//go:wasmimport env kw_sys_renameat
func kw_sys_renameat(olddirfd, oldpath, newdirfd, newpath int64) int64

//go:wasmimport env kw_sys_faccessat
func kw_sys_faccessat(dirfd, path, mode int64) int64

//go:wasmimport env kw_sys_chdir
func kw_sys_chdir(path int64) int64

//go:wasmimport env kw_sys_openat
func kw_sys_openat(dirfd, path, flags, mode int64) int64

//go:wasmimport env kw_sys_close
func kw_sys_close(fd int64) int64

//go:wasmimport env kw_sys_pipe2
func kw_sys_pipe2(fds, flags int64) int64

//go:wasmimport env kw_sys_getdents64
func kw_sys_getdents64(fd, dirp, count int64) int64

//go:wasmimport env kw_sys_lseek
func kw_sys_lseek(fd, offset, whence int64) int64

//go:wasmimport env kw_sys_read
func kw_sys_read(fd, buf, count int64) int64

//go:wasmimport env kw_sys_write
func kw_sys_write(fd, buf, count int64) int64

//go:wasmimport env kw_sys_readv
func kw_sys_readv(fd, iov, iovcnt int64) int64

//go:wasmimport env kw_sys_writev
func kw_sys_writev(fd, iov, iovcnt int64) int64

//go:wasmimport env kw_sys_pread64
func kw_sys_pread64(fd, buf, count, offset int64) int64

//go:wasmimport env kw_sys_pwrite64
func kw_sys_pwrite64(fd, buf, count, offset int64) int64

//go:wasmimport env kw_sys_readlinkat
func kw_sys_readlinkat(dirfd, path, buf, bufsiz int64) int64

//go:wasmimport env kw_sys_newfstatat
func kw_sys_newfstatat(dirfd, path, statbuf, flags int64) int64

//go:wasmimport env kw_sys_fstat
func kw_sys_fstat(fd, statbuf int64) int64

//go:wasmimport env kw_sys_fsync
func kw_sys_fsync(fd int64) int64

//go:wasmimport env kw_sys_fdatasync
func kw_sys_fdatasync(fd int64) int64

//go:wasmimport env kw_sys_utimensat
func kw_sys_utimensat(dirfd, path, times, flags int64) int64

//go:wasmimport env kw_sys_futex
func kw_sys_futex(uaddr, op, val, timeout, uaddr2, val3 int64) int64

//go:wasmimport env kw_sys_nanosleep
func kw_sys_nanosleep(req, rem int64) int64

//go:wasmimport env kw_sys_clock_gettime
func kw_sys_clock_gettime(clkid, tp int64) int64

//go:wasmimport env kw_sys_sched_yield
func kw_sys_sched_yield() int64

//go:wasmimport env kw_sys_kill
func kw_sys_kill(pid, sig int64) int64

//go:wasmimport env kw_sys_uname
func kw_sys_uname(buf int64) int64

//go:wasmimport env kw_sys_prctl
func kw_sys_prctl(option, a2, a3, a4, a5 int64) int64

//go:wasmimport env kw_sys_getpid
func kw_sys_getpid() int64

//go:wasmimport env kw_sys_gettid
func kw_sys_gettid() int64

//go:wasmimport env kw_sys_socket
func kw_sys_socket(domain, typ, protocol int64) int64

//go:wasmimport env kw_sys_socketpair
func kw_sys_socketpair(domain, typ, protocol, sv int64) int64

//go:wasmimport env kw_sys_bind
func kw_sys_bind(fd, addr, addrlen int64) int64

//go:wasmimport env kw_sys_listen
func kw_sys_listen(fd, backlog int64) int64

//go:wasmimport env kw_sys_accept
func kw_sys_accept(fd, addr, addrlen int64) int64

//go:wasmimport env kw_sys_connect
func kw_sys_connect(fd, addr, addrlen int64) int64

//go:wasmimport env kw_sys_getsockname
func kw_sys_getsockname(fd, addr, addrlen int64) int64

//go:wasmimport env kw_sys_getpeername
func kw_sys_getpeername(fd, addr, addrlen int64) int64

//go:wasmimport env kw_sys_sendto
func kw_sys_sendto(fd, buf, len, flags, destAddr, addrlen int64) int64

//go:wasmimport env kw_sys_recvfrom
func kw_sys_recvfrom(fd, buf, len, flags, srcAddr, addrlen int64) int64

//go:wasmimport env kw_sys_setsockopt
func kw_sys_setsockopt(fd, level, optname, optval, optlen int64) int64

//go:wasmimport env kw_sys_getsockopt
func kw_sys_getsockopt(fd, level, optname, optval, optlen int64) int64

//go:wasmimport env kw_sys_shutdown
func kw_sys_shutdown(fd, how int64) int64

//go:wasmimport env kw_sys_sendmsg
func kw_sys_sendmsg(fd, msg, flags int64) int64

//go:wasmimport env kw_sys_recvmsg
func kw_sys_recvmsg(fd, msg, flags int64) int64

//go:wasmimport env kw_sys_brk
func kw_sys_brk(addr int64) int64

//go:wasmimport env kw_sys_munmap
func kw_sys_munmap(addr, length int64) int64

//go:wasmimport env kw_sys_mmap
func kw_sys_mmap(addr, length, prot, flags, fd, offset int64) int64

//go:wasmimport env kw_sys_mprotect
func kw_sys_mprotect(addr, length, prot int64) int64

//go:wasmimport env kw_sys_accept4
func kw_sys_accept4(fd, addr, addrlen, flags int64) int64

//go:wasmimport env kw_sys_wait4
func kw_sys_wait4(pid, wstatus, options, rusage int64) int64

//go:wasmimport env kw_sys_prlimit64
func kw_sys_prlimit64(pid, resource, newLimit, oldLimit int64) int64

//go:wasmimport env kw_sys_renameat2
func kw_sys_renameat2(olddirfd, oldpath, newdirfd, newpath, flags int64) int64

//go:wasmimport env kw_sys_getrandom
func kw_sys_getrandom(buf, buflen, flags int64) int64

//go:wasmimport env kw_sys_statx
func kw_sys_statx(dirfd, path, flags, mask, statxbuf int64) int64

//go:wasmimport env kw_sys_faccessat2
func kw_sys_faccessat2(dirfd, path, mode, flags int64) int64

//go:nosplit
func syscall6(num, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2, errno uintptr) {
	var r int64
	switch num {
	case 17: // getcwd
		r = kw_sys_getcwd(int64(a1), int64(a2))
	case 19: // eventfd2
		r = kw_sys_eventfd2(int64(a1), int64(a2))
	case 20: // epoll_create1
		r = kw_sys_epoll_create1(int64(a1))
	case 21: // epoll_ctl
		r = kw_sys_epoll_ctl(int64(a1), int64(a2), int64(a3), int64(a4))
	case 22: // epoll_pwait
		r = kw_sys_epoll_pwait(int64(a1), int64(a2), int64(a3), int64(a4), int64(a5), int64(a6))
	case 23: // dup
		r = kw_sys_dup(int64(a1))
	case 24: // dup3
		r = kw_sys_dup3(int64(a1), int64(a2), int64(a3))
	case 25: // fcntl
		r = kw_sys_fcntl(int64(a1), int64(a2), int64(a3))
	case 29: // ioctl
		r = kw_sys_ioctl(int64(a1), int64(a2), int64(a3))
	case 34: // mkdirat
		r = kw_sys_mkdirat(int64(a1), int64(a2), int64(a3))
	case 35: // unlinkat
		r = kw_sys_unlinkat(int64(a1), int64(a2), int64(a3))
	case 36: // symlinkat
		r = kw_sys_symlinkat(int64(a1), int64(a2), int64(a3))
	case 37: // linkat
		r = kw_sys_linkat(int64(a1), int64(a2), int64(a3), int64(a4), int64(a5))
	case 38: // renameat
		r = kw_sys_renameat(int64(a1), int64(a2), int64(a3), int64(a4))
	case 48: // faccessat
		r = kw_sys_faccessat(int64(a1), int64(a2), int64(a3))
	case 49: // chdir
		r = kw_sys_chdir(int64(a1))
	case 56: // openat
		r = kw_sys_openat(int64(a1), int64(a2), int64(a3), int64(a4))
	case 57: // close
		r = kw_sys_close(int64(a1))
	case 59: // pipe2
		r = kw_sys_pipe2(int64(a1), int64(a2))
	case 61: // getdents64
		r = kw_sys_getdents64(int64(a1), int64(a2), int64(a3))
	case 62: // lseek
		r = kw_sys_lseek(int64(a1), int64(a2), int64(a3))
	case 63: // read
		r = kw_sys_read(int64(a1), int64(a2), int64(a3))
	case 64: // write
		r = kw_sys_write(int64(a1), int64(a2), int64(a3))
	case 65: // readv
		r = kw_sys_readv(int64(a1), int64(a2), int64(a3))
	case 66: // writev
		r = kw_sys_writev(int64(a1), int64(a2), int64(a3))
	case 67: // pread64
		r = kw_sys_pread64(int64(a1), int64(a2), int64(a3), int64(a4))
	case 68: // pwrite64
		r = kw_sys_pwrite64(int64(a1), int64(a2), int64(a3), int64(a4))
	case 78: // readlinkat
		r = kw_sys_readlinkat(int64(a1), int64(a2), int64(a3), int64(a4))
	case 79: // newfstatat
		r = kw_sys_newfstatat(int64(a1), int64(a2), int64(a3), int64(a4))
	case 80: // fstat
		r = kw_sys_fstat(int64(a1), int64(a2))
	case 82: // fsync
		r = kw_sys_fsync(int64(a1))
	case 83: // fdatasync
		r = kw_sys_fdatasync(int64(a1))
	case 88: // utimensat
		r = kw_sys_utimensat(int64(a1), int64(a2), int64(a3), int64(a4))
	case 98: // futex (must use kw_sys_futex directly, not kw_uk_syscall)
		r = kw_sys_futex(int64(a1), int64(a2), int64(a3), int64(a4), int64(a5), int64(a6))
	case 101: // nanosleep
		r = kw_sys_nanosleep(int64(a1), int64(a2))
	case 113: // clock_gettime
		r = kw_sys_clock_gettime(int64(a1), int64(a2))
	case 124: // sched_yield
		r = kw_sys_sched_yield()
	case 129: // kill
		r = kw_sys_kill(int64(a1), int64(a2))
	case 160: // uname
		r = kw_sys_uname(int64(a1))
	case 167: // prctl
		r = kw_sys_prctl(int64(a1), int64(a2), int64(a3), int64(a4), int64(a5))
	case 172: // getpid
		r = kw_sys_getpid()
	case 178: // gettid
		r = kw_sys_gettid()
	case 198: // socket
		r = kw_sys_socket(int64(a1), int64(a2), int64(a3))
	case 199: // socketpair
		r = kw_sys_socketpair(int64(a1), int64(a2), int64(a3), int64(a4))
	case 200: // bind
		r = kw_sys_bind(int64(a1), int64(a2), int64(a3))
	case 201: // listen
		r = kw_sys_listen(int64(a1), int64(a2))
	case 202: // accept
		r = kw_sys_accept(int64(a1), int64(a2), int64(a3))
	case 203: // connect
		r = kw_sys_connect(int64(a1), int64(a2), int64(a3))
	case 204: // getsockname
		r = kw_sys_getsockname(int64(a1), int64(a2), int64(a3))
	case 205: // getpeername
		r = kw_sys_getpeername(int64(a1), int64(a2), int64(a3))
	case 206: // sendto
		r = kw_sys_sendto(int64(a1), int64(a2), int64(a3), int64(a4), int64(a5), int64(a6))
	case 207: // recvfrom
		r = kw_sys_recvfrom(int64(a1), int64(a2), int64(a3), int64(a4), int64(a5), int64(a6))
	case 208: // setsockopt
		r = kw_sys_setsockopt(int64(a1), int64(a2), int64(a3), int64(a4), int64(a5))
	case 209: // getsockopt
		r = kw_sys_getsockopt(int64(a1), int64(a2), int64(a3), int64(a4), int64(a5))
	case 210: // shutdown
		r = kw_sys_shutdown(int64(a1), int64(a2))
	case 211: // sendmsg
		r = kw_sys_sendmsg(int64(a1), int64(a2), int64(a3))
	case 212: // recvmsg
		r = kw_sys_recvmsg(int64(a1), int64(a2), int64(a3))
	case 214: // brk
		r = kw_sys_brk(int64(a1))
	case 215: // munmap
		r = kw_sys_munmap(int64(a1), int64(a2))
	case 222: // mmap
		r = kw_sys_mmap(int64(a1), int64(a2), int64(a3), int64(a4), int64(a5), int64(a6))
	case 226: // mprotect
		r = kw_sys_mprotect(int64(a1), int64(a2), int64(a3))
	case 242: // accept4
		r = kw_sys_accept4(int64(a1), int64(a2), int64(a3), int64(a4))
	case 260: // wait4
		r = kw_sys_wait4(int64(a1), int64(a2), int64(a3), int64(a4))
	case 261: // prlimit64
		r = kw_sys_prlimit64(int64(a1), int64(a2), int64(a3), int64(a4))
	case 276: // renameat2
		r = kw_sys_renameat2(int64(a1), int64(a2), int64(a3), int64(a4), int64(a5))
	case 278: // getrandom
		r = kw_sys_getrandom(int64(a1), int64(a2), int64(a3))
	case 291: // statx
		r = kw_sys_statx(int64(a1), int64(a2), int64(a3), int64(a4), int64(a5))
	case 439: // faccessat2
		r = kw_sys_faccessat2(int64(a1), int64(a2), int64(a3), int64(a4))
	default:
		r = kw_uk_syscall(int64(num), int64(a1), int64(a2), int64(a3), int64(a4), int64(a5), int64(a6))
	}
	if r < 0 && r >= -4095 {
		return ^uintptr(0), 0, uintptr(-r)
	}
	return uintptr(r), 0, 0
}
