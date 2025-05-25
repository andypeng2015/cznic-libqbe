// https://g.co/gemini/share/f5cd9c7c19be

package main

import (
	"fmt"
	"unsafe"

	"modernc.org/libc"
	_ "modernc.org/libqbe/internal/poc/other"
)

func xmain(tls *libc.TLS) (ret int32)

func main() {
	tls := libc.NewTLS()
	fmt.Printf("main:14: tls=%v\n", uintptr(unsafe.Pointer(tls)))
	fmt.Printf("%#0x\n", xmain(tls))
}
