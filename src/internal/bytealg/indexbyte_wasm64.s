// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "go_asm.h"
#include "textflag.h"

TEXT ·IndexByte(SB), NOSPLIT, $0-40
	I64Load b_base+0(FP)
	I32Load8U c+24(FP)
	I64Load b_len+8(FP)
	Call memchr<>(SB)
	Set R0

	Get SP
	I64Const $-1
	Get R0
	I64Load b_base+0(FP)
	I64Sub
	Get R0
	I64Eqz
	Select
	I64Store ret+32(FP)

	RET

TEXT ·IndexByteString(SB), NOSPLIT, $0-32
	I64Load s_base+0(FP)
	I32Load8U c+16(FP)
	I64Load s_len+8(FP)
	Call memchr<>(SB)
	Set R0

	Get SP
	I64Const $-1
	Get R0
	I64Load s_base+0(FP)
	I64Sub
	Get R0
	I64Eqz
	Select
	I64Store ret+24(FP)

	RET

// params:
//   R0: s (i64)
//   R1: c (i32)
//   R2: len (i64)
// ret: pointer to matching byte or 0 (i64)
TEXT memchr<>(SB), NOSPLIT, $0
	Get R2
	I64Eqz
	If
		I64Const $0
		Return
	End
	Loop
		Get R0
		I32Load8U $0
		Get R1
		I32Eq
		If
			Get R0
			Return
		End
		Get R0
		I64Const $1
		I64Add
		Set R0
		Get R2
		I64Const $1
		I64Sub
		Tee R2
		I64Eqz
		I32Eqz
		BrIf $0
	End
	I64Const $0
	Return
