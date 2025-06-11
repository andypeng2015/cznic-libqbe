#include "textflag.h"

// func Yprintf(tls *libc.TLS, s, va uintptr) (r int32)
TEXT ·Yprintf(SB),$32-32
	MOVQ	tls+0(FP), AX
	MOVQ	AX, 0(SP)
	MOVQ	s+8(FP), AX
	MOVQ	AX, 8(SP)
	MOVQ	va+16(FP), AX
	MOVQ	AX, 16(SP)
	CALL	·Xprintf(SB)
	MOVQ	24(SP), AX
	MOVQ	AX, r+24(FP)
	RET

// func Y__tlsAlloc(tls *TLS, n int) (r uintptr)
TEXT ·Y__tlsAlloc(SB), $24-24
 	MOVQ	tls+0(FP), AX
 	MOVQ	AX, 0(SP)
 	MOVQ	n+8(FP), AX
 	MOVQ	AX, 8(SP)
 	CALL	·yalloc(SB)
 	MOVQ	16(SP), AX
 	MOVQ	AX, r+16(FP)
 	RET
 
// func Y__qbe_tlsFree(tls *libc.TLS)
// TEXT ·Y__qbe_tlsFree(SB),$8-0
// 	MOVQ	tls+0(FP), AX
// 	MOVQ	AX, 0(SP)
// 	CALL	·tlsFree(SB)
// 	RET
