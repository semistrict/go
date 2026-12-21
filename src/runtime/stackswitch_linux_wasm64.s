// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasm64.stackswitch

#include "go_asm.h"
#include "textflag.h"

// _rt0_wasm64_linux under GOWASM=stackswitch (exported as "main" for kwwasm64).
// Signature: main(R0 argc i32, R1 argv i64, R2 envp i64) -> i32
TEXT _rt0_wasm64_linux(SB),NOSPLIT,$0
	MOVD $runtime·wasmStack+(m0Stack__size-16)(SB), SP

	Get SP
	Get R0 // argc
	I64ExtendI32U
	I64Store $0

	Get SP
	Get R1 // argv (followed by envp and auxv in linear memory)
	I64Store $8

	I32Const $0 // entry PC_B
	Call runtime·rt0_go(SB)
	Drop
	Call wasm_host_loop(SB) // wasmHostKind is wasmHostStart

	I32Const $0
	Return
