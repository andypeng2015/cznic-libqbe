// func Wprintf(tls *libc.TLS, s, va uintptr) (ret int32)
TEXT ·Yprintf(SB),$32-32
	MOVQ	tls+0(FP), AX
	MOVQ	AX, 0(SP)
	MOVQ	s+8(FP), AX
	MOVQ	AX, 8(SP)
	MOVQ	va+16(FP), AX
	MOVQ	AX, 16(SP)
	CALL	·Xprintf(SB)
	MOVQ	24(SP), AX
	MOVQ	AX, ret+24(FP)
	RET

// // func (tls *TLS) Y__tlsAlloc(n int) (r uintptr)
// // TEXT ·(*TLS)·Y__tlsAlloc(SB), $24-24 
// TEXT ·(∗TLS)·Y__tlsAlloc(SB), $24-24 
// 
//  	MOVQ	tls+0(FP), AX
//  	MOVQ	AX, 0(SP)
//  	MOVL	s+8(FP), AX
//  	MOVL	AX, 8(SP)
//  	MOVQ	va+16(FP), AX
//  	MOVQ	AX, 16(SP)
//  	CALL	·(*TLS)·alloc(SB)
//  	MOVQ	24(SP), AX
//  	MOVQ	AX, ret+24(FP)
//  	RET
//  
// // func Y__qbe_tlsFree(tls *libc.TLS)
// TEXT ·Y__qbe_tlsFree(SB),$8-0
// 	MOVQ	tls+0(FP), AX
// 	MOVQ	AX, 0(SP)
// 	CALL	·tlsFree(SB)
// 	RET
