// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasm || wasm32 || wasm64

#include "textflag.h"

TEXT ·currentMemory(SB), NOSPLIT, $0
	Get SP
	CurrentMemory
#ifdef GOARCH_wasm64
	I32WrapI64
#endif
	I32Store ret+0(FP)
	RET
