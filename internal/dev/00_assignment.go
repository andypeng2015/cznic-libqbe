package main

import "modernc.org/libc"

func __qbe_main(tls *libc.TLS, arc int32, argv uintptr) (ret int32)

func main() {
	libc.Start(__qbe_main)
}
