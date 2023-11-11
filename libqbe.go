// Copyright 2023 The libqbe-go Authors. All rights reserved.
// Use of the source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:generate go run generator.go

// Package libqbe is a ccgo/v4 version of QBE in a library form (https://c9x.me/compile/)
package libqbe // import "modernc.org/libqbe"

import (
	"sort"
	"unsafe"

	"modernc.org/libc"
	"modernc.org/libc/sys/types"
)

func qsort(t *libc.TLS, qbe *QBE, base uintptr, nmemb, size types.Size_t, compar uintptr) {
	sort.Sort(&sorter{
		qbe:  qbe,
		len:  int(nmemb),
		base: base,
		sz:   uintptr(size),
		f: (*struct {
			f func(*libc.TLS, *QBE, uintptr, uintptr) int32
		})(unsafe.Pointer(&struct{ uintptr }{compar})).f,
		t: t,
	})
}

type sorter struct {
	qbe  *QBE
	len  int
	base uintptr
	sz   uintptr
	f    func(*libc.TLS, *QBE, uintptr, uintptr) int32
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
