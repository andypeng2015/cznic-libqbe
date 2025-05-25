package other

import (
	"fmt"
	"modernc.org/libc"

	"unsafe"
)

func Xprintf(tls *libc.TLS, s, va uintptr) (ret int32) {
	fmt.Printf("other:10: tls=%v s=%v va=%v\n", uintptr(unsafe.Pointer(tls)), s, va)
	libc.Xprintf(tls, s, va)
	return 0x12345678
}

func Wprintf(tls *libc.TLS, s, va uintptr) (ret int32)


// '//go:export' directive used at
//
//	Xprintf		Wprintf		Outcome
//      ---------------------------------------
//	no		no		works
//	no		yes		works
//	yes		no		works
//	yes		yes		works
