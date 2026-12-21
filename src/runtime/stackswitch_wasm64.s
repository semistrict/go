// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasm64.stackswitch

#include "go_asm.h"
#include "textflag.h"

// Accessors for the continuation table (see stackswitch_wasmx.go).

// func wasmContTableSize() int32
TEXT ·wasmContTableSize(SB), NOSPLIT, $0-4
	Get SP
	TableSize $const_wasmContTable
	I32Store ret+0(FP)
	RET

// func wasmContTableGrow(delta int32) int32
TEXT ·wasmContTableGrow(SB), NOSPLIT, $0-12
	Get SP				// SP: address of the result
	RefNull				// SP, null: value of the new slots
	I32Load delta+0(FP)		// SP, null, delta
	TableGrow $const_wasmContTable	// SP, previous size or -1
	I32Store ret+8(FP)
	RET

// wasm_scheduler_loop resumes goroutine continuations in a loop until
// PAUSE != 0 (checked after each resume), then clears PAUSE and returns
// (signature () -> ()).
TEXT wasm_scheduler_loop(SB), NOSPLIT, $0
loop:
	Loop
		I32Load (g_wasmCont+wasmContPerG_index)(g)
		I32Eqz
		If
			Get CTXT
			CALLNORESUME runtime·wasmContStart(SB)
			Set CTXT
		End

		I32Load (g_wasmCont+wasmContPerG_index)(g)
		Tee R0
		Get R0
		Call wasm_resume(SB)
		TableSet $const_wasmContTable

		Get PAUSE
		I32Eqz
		BrIf loop
	End

	I32Const $0
	Set PAUSE

	Return

// FREE_SLOT pushes the 64-bit address of wasmContFree[wasmContPooled].
#define FREE_SLOT \
	I64Const $runtime·wasmContFree(SB); \
	I64Load $0; \
	I64Const $runtime·wasmContPooled(SB); \
	I64Load32U $0; \
	I64Const $4; \
	I64Mul; \
	I64Add

// wasm_resume resumes the continuation in wasmContTable slot R0 (signature
// (slot i32) -> (ref null $cont)) and returns the continuation that
// suspends on $yield, which the caller stores back into the slot.
TEXT wasm_resume(SB), NOSPLIT, $0
	// R1 (a ref null $cont local) = the continuation in slot R0.
	Get R0
	TableGet $const_wasmContTable
	Set R1
	Get R1
	RefIsNull
	If
		I64Const $runtime·wasmContPooled(SB)
		I32Load $0
		If
			// wasmContPooled--; R2 = wasmContFree[wasmContPooled].
			I64Const $runtime·wasmContPooled(SB)
			I64Const $runtime·wasmContPooled(SB)
			I32Load $0
			I32Const $1
			I32Sub
			I32Store $0
			FREE_SLOT
			I32Load $0
			Set R2

			// R1 = the continuation in slot R2, which becomes null.
			Get R2
			TableGet $const_wasmContTable
			Set R1
			Get R2
			RefNull
			TableSet $const_wasmContTable
		Else
			RefFunc wasm_goentry(SB)
			ContNew
			Set R1
			I64Const $runtime·wasmContCreated(SB)
			I64Const $runtime·wasmContCreated(SB)
			I32Load $0
			I32Const $1
			I32Add
			I32Store $0
		End
	Else
		Get R0
		RefNull
		TableSet $const_wasmContTable
	End

	Get R1
	Resume

	// Continuations never return normally; they always suspend.
	UNDEF

// wasm_goentry is the root function of every goroutine continuation
// (signature () -> ()). It never returns: a continuation is never finished.
TEXT wasm_goentry(SB), NOSPLIT, $0
entry:
	Loop
		// g0 has no continuation.
		Get g
		I64Load g_m(g)
		I64Load $m_g0
		I64Eq
		If
			CALLNORESUME runtime·wasmBadG(SB)
		End

		// R0 = the PC to call.
		MOVD g_sched+gobuf_pc(g), R0

		// A goroutine starts (or resumes from the host) only at a function
		// entry: its PC_B is 0, and its PC is non-zero.
		Get R0
		I64Eqz
		Get R0
		I64Const $0xffff
		I64And
		I64Eqz
		I32Eqz
		I32Or
		If
			CALLNORESUME runtime·wasmBadEntry(SB)
		End

	done:
		Block
			// Push entry PC_B (0, checked above) and PC_F of R0.
			I32Const $0 // PC_B
			Get R0
			I64Const $16
			I64ShrU
			I32WrapI64 // PC_F

			// Type 0 is wasm.GoFuncTypeIndex, (PC_B i32) -> (i32).
			CallIndirect $0
			I32Eqz
			If
				// A normal return. RET added 8 to SP: the return PC is
				// at -8(SP).
				Get SP
				I64Const $8
				I64Sub
				I64Load $0
				Set R0

				// If it returns to the wrapper of the active
				// //go:wasmexport call, mark the call done and suspend
				// with PAUSE set so wasm_host_loop returns to
				// wasm_export_call (and then the wrapper).
				Get R0
				I64Const $16
				I64ShrU
				I32WrapI64 // PC_F
				I64Const $runtime·wasmExportStop(SB)
				I32Load $0
				I32Eq
				If
					// Export calls must return in LIFO order: check that g
					// and the wrapper's SP offset (g.stack.hi - (SP - 8))
					// match the active call (see wasmExportStop).
					I64Load (g_stack+stack_hi)(g)
					Get SP
					I64Const $8
					I64Sub
					I64Sub
					I64Const $runtime·wasmExportSP(SB)
					I64Load $0
					I64Ne
					Get g
					I64Const $runtime·wasmExportG(SB)
					I64Load $0
					I64Ne
					I32Or
					If
						CALLNORESUME runtime·wasmBadExportReturn(SB)
					End
					I64Const $runtime·wasmExportStop(SB)
					I32Const $-1
					I32Store $0
					I32Const $1
					Set PAUSE
					Suspend $const_wasmYieldTag
					Br entry
				End

				// If the goroutine's function returned to
				// runtime.goexit+PCQuantum, the goroutine is done.
				Get R0
				I64Const $runtime·goexit(SB)
				I64Const $1 // PCQuantum
				I64Add
				I64Eq
				BrIf done

				I32Load (g_wasmCont+wasmContPerG_exports)(g)
				If
					CALLNORESUME runtime·wasmBadExportReturn(SB)
				End
				CALLNORESUME runtime·wasmBadReturn(SB)
			End

			// A recovered panic must not unwind to the continuation's
			// root function (see wasmUnwindOff).
			I64Const $runtime·wasmUnwindOff(SB)
			I64Load $0
			I64Eqz
			I32Eqz
			If
				CALLNORESUME runtime·wasmBadUnwind(SB)
			End

			// On an unwind, PAUSE is set when pausing to the host.
			Get PAUSE
			If
				// Yield to wasm_scheduler_loop when pausing to the host.
				Suspend $const_wasmYieldTag
			End

			Br entry
		End

		// The goroutine is done.
		I32Const $0 // entry PC_B
		Call runtime·goexit(SB)
		Drop
		Get PAUSE
		If
			Suspend $const_wasmYieldTag
		End
		Br entry
	End
	UNDEF

// wasm_unwind_stop is called by the recovering frame's unwind handler with
// the PC it resumes at in R0. It clears wasmUnwindOff and checks that R0
// equals wasmUnwindTarget (the PC runtime.recovery recorded), or throws.
TEXT wasm_unwind_stop(SB), NOSPLIT, $0
	I64Const $runtime·wasmUnwindOff(SB)
	I64Const $0
	I64Store $0

	I64Const $runtime·wasmUnwindTarget(SB)
	I64Load $0
	Get R0
	I64Ne
	If
		CALLNORESUME runtime·wasmBadUnwindStop(SB)
	End

	Return

// POOL_CHECK throws if wasmContFree has no null slot.
#define POOL_CHECK \
	I64Const $runtime·wasmContPooled(SB); \
	I64Load32U $0; \
	I64Const $runtime·wasmContFree+8(SB); \
	I64Load $0; \
	I64GeU; \
	If; \
		CALLNORESUME runtime·wasmBadPool(SB); \
	End

// POOL_INC increments wasmContPooled.
#define POOL_INC \
	I64Const $runtime·wasmContPooled(SB); \
	I64Const $runtime·wasmContPooled(SB); \
	I32Load $0; \
	I32Const $1; \
	I32Add; \
	I32Store $0

// FREE_END pushes the 64-bit address of wasmContFree[len(wasmContFree)].
#define FREE_END \
	I64Const $runtime·wasmContFree(SB); \
	I64Load $0; \
	I64Const $runtime·wasmContFree+8(SB); \
	I64Load $0; \
	I64Const $4; \
	I64Mul; \
	I64Add

// POOL_PUSH pools the dead g gp's slot and about-to-suspend continuation.
#define POOL_PUSH(gp) \
	I64Const $runtime·wasmContFree+8(SB); \
	I64Load $0; \
	I64Const $runtime·wasmContFree+16(SB); \
	I64Load $0; \
	I64GeU; \
	If; \
		CALLNORESUME runtime·wasmBadPool(SB); \
	End; \
	FREE_END; \
	FREE_SLOT; \
	I32Load $0; \
	I32Store $0; \
	FREE_SLOT; \
	I32Load (g_wasmCont+wasmContPerG_index)(gp); \
	I32Store $0; \
	Get gp; \
	I32Const $0; \
	I32Store $(g_wasmCont+wasmContPerG_index); \
	I64Const $runtime·wasmContFree+8(SB); \
	I64Const $runtime·wasmContFree+8(SB); \
	I64Load $0; \
	I64Const $1; \
	I64Add; \
	I64Store $0; \
	POOL_INC

#define RESUME_AFTER_G0(owner, pc, goid) \
	Get PAUSE; \
	If; \
		CALLNORESUME runtime·wasmBadPause(SB); \
	End; \
	Get g; \
	Get owner; \
	I64Ne; \
	If; \
		Suspend $const_wasmYieldTag; \
	End; \
	RESUME_SAME_G(owner, pc, goid)

#define RESUME_AFTER_MCALL(owner, pc, goid) \
	Get PAUSE; \
	If; \
		CALLNORESUME runtime·wasmBadPause(SB); \
	End; \
	Get g; \
	Get owner; \
	I64Ne; \
	If; \
		I32Load g_atomicstatus(owner); \
		I32Const $const__Gdead; \
		I32Eq; \
		If; \
			POOL_PUSH(owner); \
		End; \
		Suspend $const_wasmYieldTag; \
	End; \
	RESUME_SAME_G(owner, pc, goid)

// RESUME_SAME_G is the tail shared by RESUME_AFTER_G0 and RESUME_AFTER_MCALL.
#define RESUME_SAME_G(owner, pc, goid) \
	Get goid; \
	I64Load g_goid(g); \
	I64Ne; \
	If; \
		I64Const $runtime·wasmUnwindOff(SB); \
		I64Load $0; \
		I64Eqz; \
		I32Eqz; \
		If; \
			CALLNORESUME runtime·wasmBadUnwindOff(SB); \
		End; \
		I32Const $1; \
		Return; \
	End; \
	Get pc; \
	I64Load g_sched+gobuf_pc(g); \
	I64Ne; \
	If; \
		MOVD SP, R7; \
		MOVD g_m(g), R8; \
		MOVD m_g0(R8), R8; \
		I64Load (g_sched+gobuf_sp)(R8); \
		I64Const $24; \
		I64Sub; \
		Set SP; \
		MOVD R8, g; \
		MOVD owner, 0(SP); \
		MOVD R7, 8(SP); \
		MOVD g_sched+gobuf_pc(owner), 16(SP); \
		CALLNORESUME runtime·wasmPrepareUnwind(SB); \
		MOVD owner, g; \
		I64Const $runtime·wasmUnwindSP(SB); \
		I64Load $0; \
		Set SP; \
		I64Const $runtime·wasmUnwindAction(SB); \
		I32Load $0; \
		I32Const $const_wasmPendingThrowExit; \
		I32Eq; \
		If; \
			I32Const $1; \
			Set PAUSE; \
			Suspend $const_wasmYieldTag; \
		End; \
		I32Const $1; \
		Return; \
	End

// func wasmGoexit0()
TEXT runtime·wasmGoexit0(SB), NOSPLIT|TOPFRAME, $8-0
	MOVD $runtime·wasmGoexit0Fn(SB), 0(SP)
	CALL runtime·mcall(SB)
	UNDEF

DATA	runtime·wasmGoexit0Fn+0(SB)/8, $runtime·goexit0(SB)
GLOBL	runtime·wasmGoexit0Fn(SB), RODATA, $8

// func wasmImportPending()
TEXT runtime·wasmImportPending(SB), NOSPLIT, $0-0
	CALLNORESUME runtime·wasmPendingAtImport(SB)
	I64Const $runtime·wasmUnwindAction(SB)
	I32Load $0
	I32Eqz
	If
		I32Const $0
		Return
	End
	I64Const $runtime·wasmUnwindSP(SB)
	I64Load $0
	Set SP
	I64Const $runtime·wasmUnwindAction(SB)
	I32Load $0
	I32Const $const_wasmPendingThrowExit
	I32Eq
	If
		I32Const $1
		Set PAUSE
		Suspend $const_wasmYieldTag
	End
	I32Const $1
	Return

// func wasmMcallGoexit()
TEXT runtime·wasmMcallGoexit(SB), NOSPLIT, $0-0
	Get CTXT
	I32Load $2 // fn's PC_F
	I64Const $runtime·goexit0(SB)
	I64Const $16
	I64ShrU
	I32WrapI64
	I32Ne
	If
		I32Const $0
		Return
	End
	CALLNORESUME runtime·wasmHostGoexit(SB)
	I64Const $runtime·wasmUnwindAction(SB)
	I32Load $0
	I32Const $const_wasmPendingThrowExit
	I32Ne
	If
		I32Const $0
		Return
	End
	I64Const $runtime·wasmUnwindSP(SB)
	I64Load $0
	Set SP
	I32Const $1
	Set PAUSE
	Suspend $const_wasmYieldTag
	I32Const $1
	Return

// func mcall(fn func(*g))
TEXT runtime·mcall(SB), NOSPLIT, $0-8
	MOVD fn+0(FP), CTXT

	I64Const $runtime·wasmHostDepth(SB)
	I32Load $0
	I32Const $1
	I32GtS
	If
		I32Const $0 // entry PC_B
		Call runtime·wasmMcallGoexit(SB)
		If
			I32Const $1
			Return
		End
		MOVD fn+0(FP), CTXT
	End

	// R2 = m.g0
	MOVD g_m(g), R1
	MOVD m_g0(R1), R2

	// Save the caller's PC and SP in g.sched, keeping caller's PC in R0.
	MOVD 0(SP), R0
	MOVD R0, g_sched+gobuf_pc(g)        // caller's PC
	MOVD $fn+0(FP), g_sched+gobuf_sp(g) // caller's SP

	// Calling mcall from g0 is a fatal runtime error.
	Get g
	Get R2
	I64Eq
	If
		JMP runtime·badmcall(SB)
	End

	// A goroutine must not exit while running a //go:wasmexport call.
	I32Load (g_wasmCont+wasmContPerG_exports)(g)
	If
		Get CTXT
		I32Load $2 // fn's PC_F
		I64Const $runtime·goexit0(SB)
		I64Const $16
		I64ShrU
		I32WrapI64
		I32Eq
		I32Load8U g_coroexit(g)
		I32Or
		If
			CALLNORESUME runtime·wasmBadExportExit(SB)
		End
	End

	// R3 = the g this Wasm stack belongs to, R4 = its goroutine's goid.
	MOVD g, R3
	MOVD g_goid(g), R4

	// Switch SP to g0's stack and push a synthetic mstart return address
	// plus the gp argument for fn(gp).
	I64Load (g_sched+gobuf_sp)(R2)
	I64Const $16
	I64Sub
	Set SP
	NOP	SP	// tell vet SP changed - stop checking offsets
	MOVD $runtime·mstart(SB), 0(SP)
	MOVD g, 8(SP)
	MOVD R2, g

	// Call fn. It returns 1 once gogo unwinds.
	I32Const $0 // entry PC_B
	Get CTXT
	I32Load $2 // PC_F
	CallIndirect $0
	I32Eqz
	If
		CALLNORESUME runtime·badmcall2(SB)
		CALLNORESUME runtime·abort(SB)
	End

	RESUME_AFTER_MCALL(R3, R0, R4)
	I32Const $0
	Return

// morestack is called from function f's prologue when more stack space is
// required.
TEXT runtime·morestack(SB), NOSPLIT, $0-0
	// R1 = g.m, R2 = m.g0
	MOVD g_m(g), R1
	MOVD m_g0(R1), R2

	// Save f's context in g.sched, keeping f's PC in R0.
	NOP	SP	// tell vet SP changed - stop checking offsets
	MOVD 0(SP), R0
	MOVD R0, g_sched+gobuf_pc(g)
	MOVD $8(SP), g_sched+gobuf_sp(g) // f's SP
	MOVD CTXT, g_sched+gobuf_ctxt(g)

	// Cannot grow scheduler stack (m.g0).
	Get g
	Get R2
	I64Eq
	If
		CALLNORESUME runtime·badmorestackg0(SB)
		CALLNORESUME runtime·abort(SB)
	End

	// Cannot grow signal stack (m.gsignal).
	Get g
	I64Load m_gsignal(R1)
	I64Eq
	If
		CALLNORESUME runtime·badmorestackgsignal(SB)
		CALLNORESUME runtime·abort(SB)
	End

	// Record f's caller in m.morebuf.
	MOVD 8(SP), m_morebuf+gobuf_pc(R1)
	MOVD $16(SP), m_morebuf+gobuf_sp(R1) // f's caller's SP
	MOVD g, m_morebuf+gobuf_g(R1)

	// R3 = the g this Wasm stack belongs to, R4 = its goroutine's goid.
	MOVD g, R3
	MOVD g_goid(g), R4

	// Switch SP to g0's stack and push a synthetic morestack return address.
	I64Load (g_sched+gobuf_sp)(R2)
	I64Const $8
	I64Sub
	Set SP
	MOVD $runtime·morestack(SB), 0(SP)
	MOVD R2, g

	// Call newstack. It returns 1 once gogo unwinds.
	I32Const $0 // entry PC_B
	Call runtime·newstack(SB)
	I32Eqz
	If
		CALLNORESUME runtime·abort(SB) // newstack must not return
	End

	RESUME_AFTER_G0(R3, R0, R4)

	I32Const $0
	Return

// wasm_host_loop runs wasm_scheduler_loop for a call from the host, on a new
// host level d (see wasmHostLevel).
TEXT wasm_host_loop(SB), NOSPLIT, $0
	CALLNORESUME runtime·wasmHostEnter(SB)

	// R1 = d, the new level.
	I64Const $runtime·wasmHostDepth(SB)
	I32Load $0
	I32Const $1
	I32Sub
	Set R1

	// R0 = g's slot, R2 = g.
	I32Load (g_wasmCont+wasmContPerG_index)(g)
	Set R0
	MOVD g, R2

	// R3 stays 1 if $exit is caught, 0 on normal return.
	I32Const $1
	Set R3
	Block
		TryTable $const_wasmExitTag // catch $exit, branching to the end of Block
			Call wasm_scheduler_loop(SB)
			I32Const $0
			Set R3
		End
	End
	I32Const $0
	Set PAUSE

	// wasmHostDepth = d.
	I64Const $runtime·wasmHostDepth(SB)
	Get R1
	I32Store $0

	Get R1
	I32Eqz
	If
		I64Const $runtime·wasmUnwindAction(SB)
		I32Const $0
		I32Store $0
		Return
	End

	Get R3
	If
		Get R0
		RefNull
		TableSet $const_wasmContTable
		Throw $const_wasmExitTag
	End

	Get R2
	Get g
	I64Ne
	If
		CALLNORESUME runtime·wasmHostBadReturn(SB)
	End

	// Pool R0's continuation.
	POOL_CHECK
	FREE_SLOT
	I32Load $0
	Get R0
	TableGet $const_wasmContTable
	TableSet $const_wasmContTable
	Get R0
	RefNull
	TableSet $const_wasmContTable
	POOL_INC

	I64Const $runtime·wasmUnwindAction(SB)
	I32Const $0
	I32Store $0
	Return

// wasm_export_call runs the Go function at pc (R0) for the wrapper of a
// //go:wasmexport function, generated by cmd/internal/obj/wasm.
TEXT wasm_export_call(SB), NOSPLIT, $0
	// Calling into Go while g is g0 would clobber g0's sched.pc.
	Get g
	I64Load g_m(g)
	I64Load $m_g0
	I64Eq
	If
		CALLNORESUME runtime·wasmBadHostCall(SB)
	End

	// R1 (i32), R2 (i64), R3 (i64) = the previous wasmExportStop, wasmExportSP
	// and wasmExportG.
	I64Const $runtime·wasmExportStop(SB)
	I32Load $0
	Set R1
	I64Const $runtime·wasmExportSP(SB)
	I64Load $0
	Set R2
	I64Const $runtime·wasmExportG(SB)
	I64Load $0
	Set R3

	// wasmExportStop = PC_F of the wrapper, from the return address at
	// 0(SP); wasmExportSP = g.stack.hi - SP; wasmExportG = g.
	I64Const $runtime·wasmExportStop(SB)
	Get SP
	I32Load $2
	I32Store $0
	I64Const $runtime·wasmExportSP(SB)
	I64Load (g_stack+stack_hi)(g)
	Get SP
	I64Sub
	I64Store $0
	I64Const $runtime·wasmExportG(SB)
	Get g
	I64Store $0

	// g.wasmCont.exports++ for the duration of the call.
	Get g
	I32Load (g_wasmCont+wasmContPerG_exports)(g)
	I32Const $1
	I32Add
	I32Store $(g_wasmCont+wasmContPerG_exports)

	MOVD R0, g_sched+gobuf_pc(g)
	I64Const $runtime·wasmHostKind(SB)
	I32Const $const_wasmHostExport
	I32Store $0
	Call wasm_host_loop(SB)

	I64Const $runtime·wasmExportStop(SB)
	I32Load $0
	I32Const $-1
	I32Ne
	If
		I64Const $runtime·wasmExportG(SB)
		I64Load $0
		Set R0
		Get R0
		Get R0
		I32Load $(g_wasmCont+wasmContPerG_exports)
		I32Const $1
		I32Sub
		I32Store $(g_wasmCont+wasmContPerG_exports)
		I64Const $runtime·wasmExportStop(SB)
		Get R1
		I32Store $0
		I64Const $runtime·wasmExportSP(SB)
		Get R2
		I64Store $0
		I64Const $runtime·wasmExportG(SB)
		Get R3
		I64Store $0
		UNDEF
	End

	// g.wasmCont.exports--.
	Get g
	I32Load (g_wasmCont+wasmContPerG_exports)(g)
	I32Const $1
	I32Sub
	I32Store $(g_wasmCont+wasmContPerG_exports)

	I64Const $runtime·wasmExportStop(SB)
	Get R1
	I32Store $0
	I64Const $runtime·wasmExportSP(SB)
	Get R2
	I64Store $0
	I64Const $runtime·wasmExportG(SB)
	Get R3
	I64Store $0
	Return
