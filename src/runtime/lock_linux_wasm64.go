// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

// Single-threaded cooperative locking for linux/wasm64 (same model as wasip1).

const (
	mutex_unlocked = 0
	mutex_locked   = 1

	active_spin     = 4
	active_spin_cnt = 30

	mutexMLocksDelta = 16
)

type mWaitList struct{}

func lockVerifyMSize() {}

func mutexContended(l *mutex) bool {
	return false
}

func lock(l *mutex) {
	lockWithRank(l, getLockRank(l))
}

func lock2(l *mutex) {
	if l.key == mutex_locked {
		throw("self deadlock")
	}
	gp := getg()
	if gp.m.locks < 0 {
		throw("lock count")
	}
	gp.m.locks += mutexMLocksDelta
	l.key = mutex_locked
}

func unlock(l *mutex) {
	unlockWithRank(l)
}

func unlock2(l *mutex) {
	if l.key == mutex_unlocked {
		throw("unlock of unlocked lock")
	}
	gp := getg()
	gp.m.locks -= mutexMLocksDelta
	if gp.m.locks < 0 {
		throw("lock count")
	}
	l.key = mutex_unlocked
}

func noteclear(n *note) {
	n.key = 0
}

func notewakeup(n *note) {
	if n.key != 0 {
		print("notewakeup - double wakeup (", n.key, ")\n")
		throw("notewakeup - double wakeup")
	}
	n.key = 1
}

func notesleep(n *note) {
	throw("notesleep not supported on linux/wasm64")
}

func notetsleep(n *note, ns int64) bool {
	throw("notetsleep not supported on linux/wasm64")
	return false
}

//go:nosplit
func semacreate(mp *m) {}

func semasleep(ns int64) int32 {
	throw("semasleep not supported on linux/wasm64")
	return 0
}

func semawakeup(mp *m) {
	throw("semawakeup not supported on linux/wasm64")
}

func notetsleepg(n *note, ns int64) bool {
	gp := getg()
	if gp == gp.m.g0 {
		throw("notetsleepg on g0")
	}

	deadline := nanotime() + ns
	for {
		if n.key != 0 {
			return true
		}
		kw_sys_sched_yield()
		Gosched()
		if ns >= 0 {
			now := nanotime()
			if now >= deadline {
				return false
			}
			rem := deadline - now
			if rem > 1e6 {
				rem = 1e6
			}
			usleep(uint32(rem / 1e3))
		}
	}
}

func beforeIdle(int64, int64) (*g, bool) {
	return nil, false
}

func checkTimeouts() {}

func stealRunnextSleep(ns int64) {}
func stealRunnextWake()          {}
