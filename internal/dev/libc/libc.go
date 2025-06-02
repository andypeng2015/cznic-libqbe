package libc

import (
	"fmt"

	"modernc.org/libc"
	"unsafe"
)

type TLS libc.TLS

func NewTLS() *TLS {
	return (*TLS)(libc.NewTLS())
}

func Y__tlsAlloc(tls *TLS, n int) (r uintptr)

var fake [3]uint64
var va = uintptr(unsafe.Pointer(&fake))

func yalloc(tls *TLS, n int) (r uintptr) {
	fmt.Printf("yalloc tls=%p n=%v\n", tls, n)
	va = (*libc.TLS)(tls).Alloc(n)
	r = va
	fmt.Printf("yalloc -> %#0x\n", r)
	return r
}

func Xprintf(tls *libc.TLS, s, va uintptr) (r int32) {
	fmt.Printf("printf tls=%p s=%#0x va=%#0x %v\n", tls, s, va, (*[3]uint64)(unsafe.Pointer(va)))
	return libc.Xprintf(tls, s, va)
}

func Yprintf(tls *libc.TLS, s, va uintptr) (r int32)
