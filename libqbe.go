// Copyright 2023 The libqbe-go Authors. All rights reserved.
// Use of the source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:generate go run generator.go

// Package libqbe is a ccgo/v4 version of QBE in a library form (https://c9x.me/compile/)
package libqbe // import "modernc.org/libqbe"

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"sort"
	"unsafe"

	"modernc.org/libc"
	"modernc.org/libc/stdio"
	"modernc.org/libc/sys/types"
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

var (
	str1   = []byte("%s:%d: ")
	vaList [256]byte
)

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

func (qbe *_QBE) main(tls *libc.TLS, infn uintptr, outfn uintptr, target uintptr) (err error) {
	defer func() {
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

	b := bytes.NewBuffer(nil)
	qbe.w = b
	if rc := x_main(tls, qbe, infn, target); rc != 0 {
		return fmt.Errorf("FAIL rc=%v", rc)
	}

	fn := libc.GoString(outfn)
	return os.WriteFile(fn, b.Bytes(), 0660)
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

type byteScanner struct {
	t      *libc.TLS
	stream uintptr

	last byte
}

func (s *byteScanner) ReadByte() (byte, error) {
	c := libc.Xfgetc(s.t, s.stream)
	if c < 0 {
		return 0, io.EOF
	}

	s.last = byte(c)
	return byte(c), nil
}

func (s *byteScanner) UnreadByte() error {
	libc.Xungetc(s.t, int32(s.last), s.stream)
	return nil
}

func fclose(t *libc.TLS, qbe *_QBE, stream uintptr) int32 {
	// trc("stream=%#0x", stream)
	return libc.Xfclose(t, stream)
}

func fgetc(t *libc.TLS, qbe *_QBE, stream uintptr) (r int32) {
	// defer func() { trc("stream=%#0x -> %#U", stream, r) }()
	return libc.Xfgetc(t, stream)
}

func fopen(t *libc.TLS, qbe *_QBE, pathname, mode uintptr) (r uintptr) {
	// defer func() { trc("pathname=%q mode=%q -> r=%#0x", libc.GoString(pathname), libc.GoString(mode), r) }()
	return libc.Xfopen(t, pathname, mode)
}

func fprintf(t *libc.TLS, qbe *_QBE, stream, format, args uintptr) int32 {
	// trc("stream=%#0x format=%q", stream, libc.GoString(format))
	switch stream {
	case libc.Xstdout:
		b := printf(format, args)
		n, err := qbe.w.Write(b)
		if err != nil {
			return -1
		}

		return int32(n)
	default:
		return libc.Xfprintf(t, stream, format, args)
	}
}

func fputc(t *libc.TLS, qbe *_QBE, c int32, stream uintptr) int32 {
	// trc("c=%#U stream=%#0x", c, stream)
	switch stream {
	case libc.Xstdout:
		_, err := qbe.w.Write([]byte{byte(c)})
		if err != nil {
			return -1
		}

		return int32(byte(c))
	default:
		return libc.Xfputc(t, c, stream)
	}
}

func fputs(t *libc.TLS, qbe *_QBE, s, stream uintptr) int32 {
	// trc("s=%q stream=%#0x", libc.GoString(s), stream)
	switch stream {
	case libc.Xstdout:
		s := libc.GoString(s)
		n, err := qbe.w.Write([]byte(s))
		if err != nil {
			return stdio.EOF
		}

		return int32(n)
	default:
		return libc.Xfputs(t, s, stream)
	}
}

func fscanf(t *libc.TLS, qbe *_QBE, stream, format, va uintptr) (r int32) {
	// defer func() { trc("stream=%#0x format=%q va=%#0x-> r=%#0x", stream, libc.GoString(format), va, r) }()
	// return libc.Xfscanf(t, stream, format, va)
	return scanf(&byteScanner{t: t, stream: stream}, format, va)
}

func ungetc(t *libc.TLS, qbe *_QBE, c int32, stream uintptr) int32 {
	return libc.Xungetc(t, c, stream)
}

// // Options configure main.
// //
// // No options are defined at the moment.
// type Options struct{}
//
// // Main compiles QBE SSA from 'r', pretending it comes from file 'fname', and
// // writes the resulting assembly to 'w'.
// //
// // The 'target' select the resulting assembly ABI and it must be one of
// //
// //	amd64_apple
// //	amd64_sysv
// //	arm64
// //	arm64_apple
// //	rv64
// func Main(fname string, r io.Reader, target string, w io.Writer, opts *Options) (err error) {
// 	switch target {
// 	case
// 		"amd64_apple",
// 		"amd64_sysv",
// 		"arm64",
// 		"arm64_apple",
// 		"rv64":
//
// 		// ok
// 	default:
// 		return fmt.Errorf("unknown/unsupported target: %q", target)
// 	}
//
// 	tls := libc.NewTLS()
//
// 	defer tls.Close()
//
// 	infn, err := libc.CString(fname)
// 	if err != nil {
// 		return err
// 	}
//
// 	defer libc.Xfree(tls, infn)
//
// 	cTarget, err := libc.CString(target)
// 	if err != nil {
// 		return err
// 	}
//
// 	defer libc.Xfree(tls, cTarget)
//
// 	var pinner runtime.Pinner
// 	q := newQBE(&pinner)
//
// 	defer pinner.Unpin()
//
// 	defer func() {
// 		switch x := recover().(type) {
// 		case nil:
// 			// ok
// 		case error:
// 			if err == nil {
// 				err = x
// 			}
// 		default:
// 			if err == nil {
// 				err = fmt.Errorf("%v", x)
// 			}
// 		}
// 	}()
//
// 	q.w = w
// 	if rc := x_main(tls, q, infn, cTarget); rc != 0 {
// 		return fmt.Errorf("FAIL rc=%v", rc)
// 	}
//
// 	panic(todo(""))
// }
