// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasm64.stackswitch

#include "go_asm.h"
#include "textflag.h"

// The js entry points and runtime·exit under GOWASM=stackswitch.
// rt0_js_wasm64.s has the versions for builds without GOWASM=stackswitch.

// wasm_export_run gets called from JavaScript. It initializes the Go runtime and executes Go code until it needs
// to wait for an event. It does NOT follow the Go ABI. It has two WebAssembly parameters:
// R0: argc (i32)
// R1: argv (i32)
TEXT wasm_export_run(SB),NOSPLIT,$0
	MOVD $runtime·wasmStack+(m0Stack__size-16)(SB), SP

	Get SP
	Get R0 // argc
	I64ExtendI32U
	I64Store $0

	Get SP
	Get R1 // argv
	I64ExtendI32U
	I64Store $8

	Block
		TryTable $const_wasmExitTag // catch $exit during startup (rt0_go)
			I32Const $0 // entry PC_B
			Call runtime·rt0_go(SB)
			Drop
			Call wasm_host_loop(SB) // wasmHostKind is wasmHostStart
		End
	End
	Return

// wasm_export_resume gets called from JavaScript. It resumes the execution of Go code until it needs to wait for
// an event.
TEXT wasm_export_resume(SB),NOSPLIT,$0
	// g0 has no continuation; a host callback would clobber g0.sched.pc.
	Get g
	I64Load g_m(g)
	I64Load $m_g0
	I64Eq
	If
		CALLNORESUME runtime·wasmBadHostCall(SB)
	End

	MOVD $runtime·wasmHandleEvent(SB), g_sched+gobuf_pc(g)
	I64Const $runtime·wasmHostKind(SB)
	I32Const $const_wasmHostCallback
	I32Store $0
	Call wasm_host_loop(SB)
	Return

// runtime·exit returns to the host by calling runtime.wasmExit and throwing
// $exit (caught by wasm_host_loop or wasm_export_run) instead of returning 1
// (RETUNWIND) through every frame.
TEXT runtime·exit(SB), NOSPLIT, $0-4
	I32Const $0
	Call runtime·wasmExit(SB)
	Throw $const_wasmExitTag
