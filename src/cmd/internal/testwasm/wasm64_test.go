// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package testwasm

import (
	"bytes"
	"cmd/internal/obj/wasm"
	"internal/testenv"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func buildWasm64(t *testing.T, src, gowasm string) string {
	t.Helper()
	testenv.MustHaveGoBuild(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module wasm64test\n\ngo 1.24\n"), 0o666); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(src), 0o666); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "prog.wasm")
	cmd := testenv.Command(t, testenv.GoToolPath(t), "build", "-o", out, ".")
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "GOOS=js", "GOARCH=wasm64", "GOWASM="+gowasm)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build (js/wasm64 GOWASM=%s): %v\n%s", gowasm, err, b)
	}
	return out
}

// TestWasm64Module verifies the Memory64 binary encoding for js/wasm64
// (both default and GOWASM=stackswitch):
//   - memory limits flag 0x04 (64-bit linear memory, no max)
//   - global 0 (SP) has value type i64 (0x7e)
//   - active data segments use i64.const (0x42) offset init expressions
//   - under GOWASM=stackswitch, tag section and continuation table are present
func TestWasm64Module(t *testing.T) {
	for _, gowasm := range []string{"", "stackswitch"} {
		t.Run("GOWASM="+gowasm, func(t *testing.T) {
			path := buildWasm64(t, helloSrc, gowasm)
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			m, err := parseModule(raw)
			if err != nil {
				t.Fatalf("parseModule: %v", err)
			}

			// Memory section: 1 memory with limits byte 0x04 (memory64, no max).
			memSec := m.section(sectionMemory)
			if memSec == nil {
				t.Fatal("missing memory section")
			}
			mr := &reader{b: memSec}
			if n := mr.uleb(); n != 1 {
				t.Fatalf("memory count = %d, want 1", n)
			}
			if flags := mr.byte(); flags != 0x04 {
				t.Fatalf("memory limits flags = %#x, want 0x04 (memory64, no max)", flags)
			}
			if minPages := mr.uleb(); minPages == 0 || mr.err != nil {
				t.Fatalf("bad memory min pages = %d, err = %v", minPages, mr.err)
			}

			// Global section: global 0 (SP) must be mutable i64.
			globSec := m.section(sectionGlobal)
			if globSec == nil {
				t.Fatal("missing global section")
			}
			gr := &reader{b: globSec}
			if n := gr.uleb(); n < 1 {
				t.Fatalf("global count = %d, want >= 1", n)
			}
			if valType := gr.byte(); valType != I64 {
				t.Fatalf("global 0 (SP) type = %#x, want %#x (i64)", valType, I64)
			}
			if mut := gr.byte(); mut != 0x01 {
				t.Fatalf("global 0 (SP) mutability = %#x, want 0x01", mut)
			}

			// Data section: active segments must start with memidx 0 and i64.const (0x42).
			dataSec := m.section(sectionData)
			if dataSec == nil {
				t.Fatal("missing data section")
			}
			dr := &reader{b: dataSec}
			segCount := dr.uleb()
			if segCount == 0 {
				t.Fatal("data segment count = 0, want > 0")
			}
			for i := range segCount {
				if mode := dr.byte(); mode != 0x00 {
					t.Fatalf("data segment %d mode = %#x, want 0x00", i, mode)
				}
				if op := dr.byte(); op != 0x42 {
					t.Fatalf("data segment %d offset opcode = %#x, want 0x42 (i64.const)", i, op)
				}
				dr.sleb()
				if end := dr.byte(); end != 0x0b {
					t.Fatalf("data segment %d end opcode = %#x, want 0x0b", i, end)
				}
				sz := dr.uleb()
				dr.bytes(int(sz))
				if dr.err != nil {
					t.Fatalf("data segment %d parse error: %v", i, dr.err)
				}
			}

			// Check getsp export returns i64.
			types, err := m.types()
			if err != nil {
				t.Fatalf("types: %v", err)
			}
			ft, err := m.funcTypes()
			if err != nil {
				t.Fatalf("funcTypes: %v", err)
			}
			getspTypeIdx, ok := ft["wasm_export_getsp"]
			if !ok {
				t.Fatal("missing wasm_export_getsp in name section")
			}
			wantGetsp := []byte{0x60, 0, 1, I64}
			if !bytes.Equal(types[getspTypeIdx], wantGetsp) {
				t.Errorf("wasm_export_getsp type = %x, want %x", types[getspTypeIdx], wantGetsp)
			}

			// Under GOWASM=stackswitch, check tag section and continuation table.
			tagSec := m.section(sectionTag)
			if gowasm == "stackswitch" {
				if tagSec == nil {
					t.Fatal("missing tag section under GOWASM=stackswitch")
				}
				tr := &reader{b: tagSec}
				if n := tr.uleb(); n != wasm.NumTags {
					t.Errorf("tag count = %d, want %d", n, wasm.NumTags)
				}
				tabSec := m.section(sectionTable)
				tabr := &reader{b: tabSec}
				if n := tabr.uleb(); n != 2 {
					t.Errorf("table count = %d, want 2 under GOWASM=stackswitch", n)
				}
			} else if tagSec != nil {
				t.Error("unexpected tag section without GOWASM=stackswitch")
			}
		})
	}
}

const wasm64ExportPtrSrc = `package main

import (
	"structs"
	"unsafe"
)

type Node struct {
	_    structs.HostLayout
	val  int32
	next *Node
}

//go:wasmexport getNext
func getNext(n *Node) *Node {
	return n.next
}

//go:wasmexport roundTripPtr
func roundTripPtr(p unsafe.Pointer) unsafe.Pointer {
	return p
}

func main() {}
`

// TestWasm64ExportPointerTypes verifies that //go:wasmexport pointer parameters
// and results are encoded as i64 on GOARCH=wasm64.
func TestWasm64ExportPointerTypes(t *testing.T) {
	path := buildWasm64(t, wasm64ExportPtrSrc, "")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	m, err := parseModule(raw)
	if err != nil {
		t.Fatalf("parseModule: %v", err)
	}
	types, err := m.types()
	if err != nil {
		t.Fatalf("types: %v", err)
	}
	ft, err := m.funcTypes()
	if err != nil {
		t.Fatalf("funcTypes: %v", err)
	}
	wantSig := []byte{0x60, 1, I64, 1, I64}
	for _, name := range []string{"getNext", "roundTripPtr"} {
		idx, ok := ft[name]
		if !ok {
			t.Fatalf("missing %s in name section", name)
		}
		if !bytes.Equal(types[idx], wantSig) {
			t.Errorf("%s type = %x, want %x ((i64)->(i64))", name, types[idx], wantSig)
		}
	}
}

// TestWasm64StackSwitchFatalChecks verifies out-of-order export returns and
// Goexit inside exports are caught under js/wasm64 GOWASM=stackswitch.
func TestWasm64StackSwitchFatalChecks(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found in $PATH")
	}
	check := `process.exit(parseInt(process.versions.node) >= 26 ? 0 : 1)`
	if exec.Command(node, "--experimental-wasm-wasmfx", "-e", check).Run() != nil {
		t.Skipf("%s does not support stack switching", node)
	}

	tests := []struct {
		name string
		src  string
		want string
	}{
		{"OutOfOrder", wasmExportOrderSrc, "fatal error: wasm: out-of-order //go:wasmexport return"},
		{"Goexit", wasmExportGoexitSrc, "fatal error: wasm: goroutine exited during a //go:wasmexport call"},
		{"CoroGoexit", wasmExportCoroGoexitSrc, "fatal error: wasm: goroutine exited during a //go:wasmexport call"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			prog := buildWasm64(t, tc.src, "stackswitch")
			cmd := testenv.Command(t, filepath.Join(testenv.GOROOT(t), "lib", "wasm", "go_js_wasm64_exec"), prog)
			cmd.Env = append(cmd.Environ(), "GOOS=js", "GOARCH=wasm64", "GOWASM=stackswitch")
			out, err := cmd.CombinedOutput()
			if err == nil {
				t.Fatalf("program succeeded unexpectedly:\n%s", out)
			}
			if !bytes.Contains(out, []byte(tc.want)) {
				t.Errorf("output does not contain %q:\n%s", tc.want, out)
			}
		})
	}
}

// TestWasm64LinuxModule verifies the kwwasm64 module contract for
// GOOS=linux GOARCH=wasm64 (both default and GOWASM=stackswitch):
//   - exports "main" with signature (i32, i64, i64) -> (i32)
//   - exports "memory" with Memory64 limits flag 0x04
//   - imports only from "env" (named kw_sys_* syscalls, zero gojs imports)
func TestWasm64LinuxModule(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	for _, gowasm := range []string{"", "stackswitch"} {
		t.Run("GOWASM="+gowasm, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module wasm64linux\n\ngo 1.24\n"), 0o666); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(helloSrc), 0o666); err != nil {
				t.Fatal(err)
			}
			out := filepath.Join(dir, "prog.wasm")
			cmd := testenv.Command(t, testenv.GoToolPath(t), "build", "-o", out, ".")
			cmd.Dir = dir
			cmd.Env = append(cmd.Environ(), "GOOS=linux", "GOARCH=wasm64", "GOWASM="+gowasm)
			if b, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("go build (linux/wasm64 GOWASM=%s): %v\n%s", gowasm, err, b)
			}
			raw, err := os.ReadFile(out)
			if err != nil {
				t.Fatal(err)
			}
			m, err := parseModule(raw)
			if err != nil {
				t.Fatalf("parseModule: %v", err)
			}

			// Verify all imports are from "env" (no "gojs" imports).
			ir := &reader{b: m.section(sectionImport)}
			for range ir.uleb() {
				mod := ir.name()
				name := ir.name()
				kind := ir.byte()
				ir.uleb()
				if mod != "env" {
					t.Errorf("unexpected import %s.%s (kind %d), want only env.*", mod, name, kind)
				}
			}

			// Verify Memory64 limits byte 0x04.
			mr := &reader{b: m.section(sectionMemory)}
			if n := mr.uleb(); n != 1 {
				t.Fatalf("memory count = %d, want 1", n)
			}
			if flags := mr.byte(); flags != 0x04 {
				t.Fatalf("memory flags = %#x, want 0x04", flags)
			}

			// Verify exports include "main" and "memory".
			er := &reader{b: m.section(sectionExport)}
			exports := map[string]byte{}
			for range er.uleb() {
				name := er.name()
				kind := er.byte()
				er.uleb()
				exports[name] = kind
			}
			if kind, ok := exports["main"]; !ok || kind != 0x00 {
				t.Errorf("export main: ok=%v kind=%#x, want func (0x00)", ok, kind)
			}
			if kind, ok := exports["memory"]; !ok || kind != 0x02 {
				t.Errorf("export memory: ok=%v kind=%#x, want mem (0x02)", ok, kind)
			}

			// Verify _rt0_wasm64_linux ("main") signature is (i32, i64, i64) -> (i32).
			types, err := m.types()
			if err != nil {
				t.Fatalf("types: %v", err)
			}
			ft, err := m.funcTypes()
			if err != nil {
				t.Fatalf("funcTypes: %v", err)
			}
			idx, ok := ft["_rt0_wasm64_linux"]
			if !ok {
				t.Fatal("missing _rt0_wasm64_linux in name section")
			}
			wantMain := []byte{0x60, 3, I32, I64, I64, 1, I32}
			if !bytes.Equal(types[idx], wantMain) {
				t.Errorf("_rt0_wasm64_linux type = %x, want %x", types[idx], wantMain)
			}
		})
	}
}
