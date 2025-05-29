package libc

import (
	"modernc.org/libc"
)

type TLS = libc.TLS

func NewTLS() *TLS {
	return libc.NewTLS()
}

func tlsAlloc(tls *TLS, sz int32) uintptr {
	return tls.Alloc(int(sz))
}

func Y__qbe_tlsAlloc(tls *TLS, sz int32) uintptr

func tlsFree(tls *TLS) {
	tls.Free(0)
}

func Y__qbe_tlsFree(tls *TLS)
