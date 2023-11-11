// Copyright 2023 The libqbe-go Authors. All rights reserved.
// Use of the source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:generate go run generator.go

// Package libqbe is a ccgo/v4 version of QBE in a library form (https://c9x.me/compile/)
package libqbe // import "modernc.org/libqbe"

import (
	"fmt"
	"sort"
	"unsafe"

	"modernc.org/libc"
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

func (qbe *_QBE) main(tls *libc.TLS, argc int32, argv uintptr, outfn uintptr, target uintptr) (err error) {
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

	if rc := x_main(tls, qbe, argc, argv, outfn, target); rc != 0 {
		return fmt.Errorf("FAIL rc=%v", rc)
	}

	return nil
}
