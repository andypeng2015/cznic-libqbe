package main

import (
	"fmt"

	"modernc.org/libqbe/internal/dev/libc"
)

// modernc·org∕libqbe∕internal∕dev∕libc·Y__tlsAlloc(SB)
// modernc·org∕libqbe∕internal∕dev∕libc·Yprintf(SB)

func xmain(tls *libc.TLS) (ret int32)
func xmainb(tls *libc.TLS) (ret int32)

func main() {
	tls := libc.NewTLS()
	fmt.Printf("tls=%p\n", tls)
	fmt.Printf("\nexit code=%#0x\n", xmain(tls))
	fmt.Printf("\nexit code=%#0x\n", xmainb(tls))
}
