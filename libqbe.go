// Copyright 2023 The libqbe-go Authors. All rights reserved.
// Use of the source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:generate go run generator.go
package libqbe // import "modernc.org/libqbe"

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"runtime"
	"sort"
	"unsafe"

	"modernc.org/libc"
	"modernc.org/libc/stdio"
	"modernc.org/libc/sys/types"
)

var (
	goos   = runtime.GOOS
	goarch = runtime.GOARCH
)

func qsort(t *libc.TLS, qbe *_QBE, base uintptr, nmemb, size types.Size_t, compar uintptr) {
	sort.Sort(&sorter{
		qbe:  qbe,
		len:  int(nmemb),
		base: base,
		sz:   uintptr(size),
		f: (*struct {
			f func(*libc.TLS, *_QBE, uintptr, uintptr) int32
		})(unsafe.Pointer(&struct{ uintptr }{compar})).f,
		t: t,
	})
}

type sorter struct {
	qbe  *_QBE
	len  int
	base uintptr
	sz   uintptr
	f    func(*libc.TLS, *_QBE, uintptr, uintptr) int32
	t    *libc.TLS
}

func (s *sorter) Len() int { return s.len }

func (s *sorter) Less(i, j int) bool {
	return s.f(s.t, s.qbe, s.base+uintptr(i)*s.sz, s.base+uintptr(j)*s.sz) < 0
}

func (s *sorter) Swap(i, j int) {
	p := s.base + uintptr(i)*s.sz
	q := s.base + uintptr(j)*s.sz
	for i := 0; i < int(s.sz); i++ {
		*(*byte)(unsafe.Pointer(p)), *(*byte)(unsafe.Pointer(q)) = *(*byte)(unsafe.Pointer(q)), *(*byte)(unsafe.Pointer(p))
		p++
		q++
	}
}

func _err(tls *libc.TLS, qbe *_QBE, s uintptr, va uintptr) {
	const sz = 1000
	p := libc.Xmalloc(tls, sz)
	if p == 0 {
		panic("OOM")
	}

	defer libc.Xfree(tls, p)

	n := libc.Xvsnprintf(tls, p, sz, s, va)
	panic(fmt.Errorf("%s:%d: %s", libc.GoString(qbe.s_inpath), qbe.s_lnum, libc.GoBytes(p, int(n))))
}

func _die_(tls *libc.TLS, qbe *_QBE, file uintptr, s uintptr, va uintptr) {
	const sz = 1000
	p := libc.Xmalloc(tls, sz)
	if p == 0 {
		panic("OOM")
	}

	defer libc.Xfree(tls, p)

	n := libc.Xvsnprintf(tls, p, sz, s, va)
	panic(fmt.Errorf("%s: dying: %s", libc.GoString(file), libc.GoBytes(p, int(n))))
}

func calloc(t *libc.TLS, qbe *_QBE, n, size types.Size_t) (r uintptr) {
	if r = libc.Xcalloc(t, n, size); r != 0 {
		qbe.mallocs[r] = struct{}{}
	}
	return r
}

func free(t *libc.TLS, qbe *_QBE, p uintptr) {
	if p != 0 {
		delete(qbe.mallocs, p)
		libc.Xfree(t, p)
	}
}

func fgetc(t *libc.TLS, qbe *_QBE, stream uintptr) (r int32) {
	switch stream {
	case libc.Xstdin:
		c, err := qbe.r.ReadByte()
		if err != nil {
			return stdio.EOF
		}

		return int32(c)
	default:
		panic(todo("stream=%#0x", stream))
	}
}

func fscanf(t *libc.TLS, qbe *_QBE, stream, format, va uintptr) (r int32) {
	switch stream {
	case libc.Xstdin:
		return scanf(qbe.r, format, va)
	default:
		panic(todo("stream=%#0x format=%q va=%#0x", stream, libc.GoString(format), va))
	}
}

func ungetc(t *libc.TLS, qbe *_QBE, c int32, stream uintptr) int32 {
	switch stream {
	case libc.Xstdin:
		qbe.r.UnreadByte()
		return c
	default:
		panic(todo("stream=%#0x", stream))
	}
}

func fprintf(t *libc.TLS, qbe *_QBE, stream, format, args uintptr) int32 {
	b := printf(format, args)
	switch stream {
	case libc.Xstdout:
		n, err := qbe.w.Write(b)
		if err != nil {
			return -1
		}

		return int32(n)
	case libc.Xstderr:
		n, err := qbe.stderr.Write(b)
		if err != nil {
			return -1
		}

		return int32(n)
	default:
		panic(todo("stream=%#0x format=%q", stream, libc.GoString(format)))
	}
}

func fputc(t *libc.TLS, qbe *_QBE, c int32, stream uintptr) int32 {
	switch stream {
	case libc.Xstdout:
		_, err := qbe.w.Write([]byte{byte(c)})
		if err != nil {
			return -1
		}

		return int32(byte(c))
	case libc.Xstderr:
		_, err := qbe.stderr.Write([]byte{byte(c)})
		if err != nil {
			return -1
		}

		return int32(byte(c))
	default:
		panic(todo("c=%#U stream=%#0x", c, stream))
	}
}

func fputs(t *libc.TLS, qbe *_QBE, s, stream uintptr) int32 {
	switch stream {
	case libc.Xstdout:
		s := libc.GoString(s)
		n, err := qbe.w.Write([]byte(s))
		if err != nil {
			return stdio.EOF
		}

		return int32(n)
	default:
		panic(todo("s=%q stream=%#0x", libc.GoString(s), stream))
	}
}

// Options configure Main.
type Options struct {
	// When the target is "*_goabi0" the SSA is rewritten. Dump the rewritten form.
	DumpGoABI0SSA bool
	// When the target is "*_goabi0" do not emit `#include "{funcdata,textflag}.h"`
	SkipIncludes bool
}

func (o *Options) dumpGoABI0SSA() bool {
	return o != nil && o.DumpGoABI0SSA
}

func (o *Options) skipIncludes() bool {
	return o != nil && o.SkipIncludes
}

// Main compiles QBE SSA source code from 'r', pretending it comes from file
// 'name', and writes the resulting assembly source code to 'w'.
//
// The 'target' argument selects the resulting assembly ABI and it must be one
// of
//
//	amd64_apple
//	amd64_sysv
//	arm64
//	arm64_apple
//	rv64
//
// Passing nil 'opts' is ok.
func Main(target, name string, r io.Reader, w io.Writer, opts *Options) (err error) {
	wordSize := int64(8)
	switch goarch {
	case "arm", "386":
		wordSize = 4
	}
	switch target {
	case
		"amd64_apple",
		"amd64_sysv",
		"arm64",
		"arm64_apple",
		"rv64":

		// ok
	case "amd64_goabi0":
		w0 := w
		buf := bytes.NewBuffer(nil)
		w = buf

		defer func() {
			if e := fixAsm(w0, buf); e != nil && err == nil {
				err = e
			}
		}()

		wordSize = 8
		b, err := io.ReadAll(r)
		if err != nil {
			return err
		}

		b2, err := amd64GoABI0(wordSize, name, b)
		if err != nil {
			return err
		}

		if opts.dumpGoABI0SSA() {
			fmt.Fprintf(os.Stderr, "==== Go ABI0 SSA\n%s\n", b2)
		}
		r = bytes.NewReader(b2)
	default:
		return fmt.Errorf("unknown/unsupported target: %q", target)
	}

	tls := libc.NewTLS()

	defer tls.Close()

	infn, err := libc.CString(name)
	if err != nil {
		return err
	}

	defer libc.Xfree(tls, infn)

	cTarget, err := libc.CString(target)
	if err != nil {
		return err
	}

	defer libc.Xfree(tls, cTarget)

	var pinner runtime.Pinner
	q := newQBE(&pinner)
	if opts.skipIncludes() {
		q.x_includeEmited = 1
	}

	defer func() {
		*q = _QBE{}
		pinner.Unpin()
	}()

	defer func() {
		for k := range q.mallocs {
			libc.Xfree(tls, k)
		}
		switch x := recover().(type) {
		case nil:
			// ok
		case error:
			if err == nil {
				err = x
			}
		default:
			if err == nil {
				err = fmt.Errorf("%v", x)
			}
		}
	}()

	switch x, ok := r.(io.ByteScanner); {
	case ok:
		q.r = x
	default:
		q.r = bufio.NewReader(r)
	}
	q.w = w
	if rc := x_main(tls, q, infn, cTarget); rc != 0 {
		return fmt.Errorf("FAIL rc=%v", rc)
	}

	return nil
}

// DefaultTarget returns the C ABI QBE target string for given goos/goarch. It
// defaults to "amd64_sysv" on unsupported goos/goarch combinations.
func DefaultTarget(goos, goarch string) string {
	switch fmt.Sprintf("%s/%s", goos, goarch) {
	case "darwin/amd64":
		return "amd64_apple"
	case "darwin/arm64":
		return "arm64_apple"
	case "freebsd/arm64":
		return "arm64"
	case "linux/arm64":
		return "arm64"
	case "linux/riscv64":
		return "rv64"
	case "openbsd/arm64":
		return "arm64"
	default:
		return "amd64_sysv"
	}
}
