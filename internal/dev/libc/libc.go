package libc

import (
	"modernc.org/libc"
)

type TLS libc.TLS

func NewTLS() *TLS {
	return (*TLS)(libc.NewTLS())
}

// func (tls *TLS) Y__tlsAlloc(n int) (r uintptr)

func (tls *TLS) alloc(n int) (r uintptr) {
	return (*libc.TLS)(tls).Alloc(n)
}

func Xprintf(tls *libc.TLS, s, va uintptr) (ret int32) {
	return libc.Xprintf((*libc.TLS)(tls), s, va)
}

func Yprintf(tls *libc.TLS, s, va uintptr) (ret int32)

