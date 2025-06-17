// Copyright 2023 The libqbe-go Authors. All rights reserved.
// Use of the source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package libqbe // import "modernc.org/libqbe"

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/pmezard/go-difflib/difflib"
	_ "modernc.org/ccgo/v4/lib"
	_ "modernc.org/fileutil/ccgo"
	_ "modernc.org/gc/v3"
	"modernc.org/libc"
	"modernc.org/libqbe/internal/parser"
)

var (
	gomaxprocs = runtime.GOMAXPROCS(-1)
	cc         string
	re         *regexp.Regexp

	oRE  = flag.String("re", "", "")
	oTrc = flag.Bool("trc", false, "")

	targets = []string{
		"amd64_apple",
		"amd64_sysv",
		"arm64",
		"arm64_apple",
		"rv64",
	}
)

func TestMain(m *testing.M) {
	flag.Parse()
	if s := *oRE; s != "" {
		re = regexp.MustCompile(s)
	}
	rc := m.Run()
	os.Exit(rc)
}

func test0(tls *libc.TLS, temp, target, path, driver string, runArgs []string, run bool) (asm, out []byte, err error) {
	r, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}

	defer r.Close()

	w := bytes.NewBuffer(nil)
	if err = Main(target, path, r, w, nil); err != nil {
		return nil, nil, err
	}

	asm = w.Bytes()
	if !run {
		return asm, nil, nil
	}

	ofn := filepath.Join(temp, "out.s")
	if err = os.WriteFile(ofn, asm, 0660); err != nil {
		return nil, nil, err
	}

	bin := filepath.Join(temp, "a.out")
	os.Remove(bin)
	compileArgs := []string{"-o", bin, ofn}
	if driver != "" {
		compileArgs = append(compileArgs, driver)
	}
	switch fmt.Sprintf("%s/%s", goos, goarch) {
	case
		"freebsd/amd64",
		"freebsd/arm64",
		"netbsd/amd64",
		"openbsd/amd64":

		compileArgs = append(compileArgs, "-lpthread")
	}
	if out, err = exec.Command(cc, compileArgs...).CombinedOutput(); err != nil {
		s, _ := os.ReadFile(ofn)
		var d []byte
		if driver != "" {
			d, _ = os.ReadFile(driver)
		}
		return nil, nil, fmt.Errorf("compiling %s:\n---- %s\n%s\n---- %s\n%s\n----\nout=%s FAIL err=%v", ofn, ofn, s, driver, d, out, err)
	}

	out, err = exec.Command(bin, runArgs...).CombinedOutput()
	return asm, out, err
}

func TestCompile(t *testing.T) {
	tempDir := t.TempDir()
	tls := libc.NewTLS()
	blacklist := map[string]struct{}{}
	dir := filepath.Join("internal", "test")
	for _, target := range targets {
		t.Run(target, func(t *testing.T) { testCompile(t, tls, blacklist, tempDir, dir, target) })
	}
}

func testCompile(t *testing.T, tls *libc.TLS, blacklist map[string]struct{}, tempDir, dir, target string) {
	var files, ok int
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		base := filepath.Base(path)

		if info.IsDir() || strings.HasPrefix(base, "_") {
			return nil
		}

		switch {
		case re != nil:
			if !re.MatchString(path) {
				return nil
			}
		default:
			if _, ok := blacklist[base]; ok {
				return nil
			}
		}

		files++
		switch filepath.Ext(path) {
		case ".ssa":
			if *oTrc {
				fmt.Printf("%s target=%s\n", path, target)
			}

			wantFn := filepath.Join("testdata", target, base+".s")
			want, err := os.ReadFile(wantFn)
			if err != nil {
				return err
			}

			asm, _, err := test0(tls, tempDir, target, path, "", nil, false)
			if err != nil {
				t.Error(err)
				return nil
			}

			g, e := string(asm), string(want)
			if g != e {
				diff := difflib.UnifiedDiff{
					A:        difflib.SplitLines(e),
					B:        difflib.SplitLines(g),
					FromFile: wantFn + " - want",
					ToFile:   base + ".s - got",
					Context:  3,
				}
				text, _ := difflib.GetUnifiedDiffString(diff)
				t.Errorf("%v: FAIL output differs target=%v:\n%s\n---- asm want\n%s---- asm got\n%s", path, target, text, want, asm)
				return nil
			}

			ok++
			return nil
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("files %v, ok %v", files, ok)
}

func TestScanner(t *testing.T) {
	files := 0
	err := filepath.Walk(filepath.Join("internal", "test"), func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		switch filepath.Ext(path) {
		case ".ssa", ".qbe":
			s, err := parser.NewScanner(b, path, false)
			if err != nil {
				return err
			}

			toks := 0
			for s.Scan() {
				toks++
			}
			if err := s.Err(); err != nil {
				t.Errorf("%s: %v", path, err)
			}
		}
		files++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("files=%v", files)
}

func TestParser(t *testing.T) {
	files := 0
	err := filepath.Walk(filepath.Join("internal", "test"), func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		if strings.Contains(filepath.ToSlash(path), "/errchk/") {
			return nil
		}

		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		switch filepath.Ext(path) {
		case ".ssa", ".qbe":
			if _, err := parser.Parse(b, path, false); err != nil {
				t.Errorf("%s: %v", path, err)
			}
		}
		files++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("files=%v", files)
}

func Example_amd64Sysv() {
	const src = `# SSA for TCC test 00_assignment.c
export function w $main() {
@start.0
	%a.0 =w copy 0
	%a.0 =w copy 42
	%._w =w call $printf(l $.ts.0,...,w %a.0,)
	%b.1 =w copy 64
	%._w =w call $printf(l $.ts.0,...,w %b.1,)
	%c.2 =w copy 12
	%d.3 =w copy 34
	%._w =w call $printf(l $.ts.1,...,w %c.2,w %d.3,)
	ret 0
}

data $.ts.0 = { b "%d\n\x00" }
data $.ts.1 = { b "%d, %d\n\x00" }
`
	asm := bytes.NewBuffer(nil)
	if err := Main("amd64_sysv", "00_assignment.ssa", bytes.NewBuffer([]byte(src)), asm, nil); err != nil {
		fmt.Printf("FAIL err=%v", err)
		return
	}
	fmt.Printf("%s", asm.Bytes())
	// Output:
	// .text
	// .balign 16
	// .globl main
	// main:
	// 	endbr64
	// 	pushq %rbp
	// 	movq %rsp, %rbp
	// 	movl $42, %esi
	// 	leaq .ts.0(%rip), %rdi
	// 	movl $0, %eax
	// 	callq printf
	// 	movl $64, %esi
	// 	leaq .ts.0(%rip), %rdi
	// 	movl $0, %eax
	// 	callq printf
	// 	movl $34, %edx
	// 	movl $12, %esi
	// 	leaq .ts.1(%rip), %rdi
	// 	movl $0, %eax
	// 	callq printf
	// 	movl $0, %eax
	// 	leave
	// 	ret
	// .type main, @function
	// .size main, .-main
	// /* end function main */
	//
	// .data
	// .balign 8
	// .ts.0:
	// 	.ascii "%d\n\x00"
	// /* end data */
	//
	// .data
	// .balign 8
	// .ts.1:
	// 	.ascii "%d, %d\n\x00"
	// /* end data */
	//
	// .section .note.GNU-stack,"",@progbits
}

func Example_amd64GoABI0() {
	const src = `# SSA for TCC test 00_assignment.c
export function w $main() {
@start.0
	%a.0 =w copy 0
	%a.0 =w copy 42
	%._w =w call $printf(l $.ts.0,...,w %a.0,)
	%b.1 =w copy 64
	%._w =w call $printf(l $.ts.0,...,w %b.1,)
	%c.2 =w copy 12
	%d.3 =w copy 34
	%._w =w call $printf(l $.ts.1,...,w %c.2,w %d.3,)
	ret 0
}

data $.ts.0 = { b "%d\n\x00" }
data $.ts.1 = { b "%d, %d\n\x00" }
`
	asm := bytes.NewBuffer(nil)
	if err := Main("amd64_goabi0", "00_assignment.ssa", bytes.NewBuffer([]byte(src)), asm, nil); err != nil {
		fmt.Printf("FAIL err=%v", err)
		return
	}
	fmt.Printf("%s", asm.Bytes())

	// Output:
	// #include "textflag.h"
	// 
	// /// .text
	// /// .balign 16
	// /// .globl __qbe_main.32.28
	// /// __qbe_main.32.28:
	// 	/// endbr64
	// 	/// pushq %rbp
	// 	/// movq %rsp, %rbp
	// TEXT ·__qbe_main(SB),$48-28
	// // frame=32 args=28 fsz=16
	// 	/// pushq %rbp
	// 	/// movq %rsp, %rbp
	// 	/// subq $16, %rsp
	// 	MOVQ tls+0(FP), AX
	// 	MOVQ AX, 0(SP)
	// 	MOVQ $24, 8(SP)
	// 	CALL modernc·org∕libc·TLSAlloc(SB)
	// 	MOVQ 16(SP), AX
	// 	MOVQ AX, -16(BP)
	// 	MOVQ tls+0(FP), CX
	// 	MOVQ CX, 0(SP)
	// 	LEAQ ·ts·0<>+0(SB), CX
	// 	MOVQ CX, 8(SP)
	// 	MOVQ AX, CX
	// 	ADDQ $8, CX
	// 	MOVQ CX, -8(BP)
	// 	MOVQ CX, 16(SP)
	// 	MOVL $42, 8(AX)
	// 	CALL printf(SB)
	// 	MOVQ -8(BP), CX
	// 	MOVQ -16(BP), AX
	// 	MOVQ tls+0(FP), DX
	// 	MOVQ DX, 0(SP)
	// 	LEAQ ·ts·0<>+0(SB), DX
	// 	MOVQ DX, 8(SP)
	// 	MOVQ CX, 16(SP)
	// 	MOVL $64, 8(AX)
	// 	CALL printf(SB)
	// 	MOVQ -8(BP), CX
	// 	MOVQ -16(BP), AX
	// 	MOVQ tls+0(FP), DX
	// 	MOVQ DX, 0(SP)
	// 	LEAQ ·ts·1<>+0(SB), DX
	// 	MOVQ DX, 8(SP)
	// 	MOVQ CX, 16(SP)
	// 	MOVL $12, 8(AX)
	// 	MOVL $34, 16(AX)
	// 	CALL printf(SB)
	// 	MOVL $0, ret+24(FP)
	// 	MOVQ tls+0(FP), AX
	// 	MOVQ AX, 0(SP)
	// 	MOVQ $0, 8(SP)
	// 	CALL modernc·org∕libc·TLSFree(SB)
	// 	/// leave
	// 	RET
	// /// .type __qbe_main.32.28, @function
	// /// .size __qbe_main.32.28, .-__qbe_main.32.28
	// /* end function __qbe_main.32.28 */
	// 
	// DATA ·ts·0<>+0(SB)/1, $37	// '%'
	// DATA ·ts·0<>+1(SB)/1, $100	// 'd'
	// DATA ·ts·0<>+2(SB)/1, $10
	// DATA ·ts·0<>+3(SB)/1, $0
	// GLOBL ·ts·0<>+0(SB), RODATA, $4
	// /* end data */
	// 
	// DATA ·ts·1<>+0(SB)/1, $37	// '%'
	// DATA ·ts·1<>+1(SB)/1, $100	// 'd'
	// DATA ·ts·1<>+2(SB)/1, $44	// ','
	// DATA ·ts·1<>+3(SB)/1, $32	// ' '
	// DATA ·ts·1<>+4(SB)/1, $37	// '%'
	// DATA ·ts·1<>+5(SB)/1, $100	// 'd'
	// DATA ·ts·1<>+6(SB)/1, $10
	// DATA ·ts·1<>+7(SB)/1, $0
	// GLOBL ·ts·1<>+0(SB), RODATA, $8
	// /* end data */
}
