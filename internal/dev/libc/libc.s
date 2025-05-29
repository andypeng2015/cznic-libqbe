// func Y__qbe_tlsAalloc(tls *libc.TLS, sz int32) uintptr
TEXT ·Y__qbe_tlsAlloc(SB),$24-24
	MOVQ	tls+0(FP), AX
	MOVQ	AX, 0(SP)
	MOVL	s+8(FP), AX
	MOVL	AX, 8(SP)
	MOVQ	va+16(FP), AX
	MOVQ	AX, 16(SP)
	CALL	·tlsAlloc(SB)
	MOVQ	24(SP), AX
	MOVQ	AX, ret+24(FP)
	RET

// func Y__qbe_tlsFree(tls *libc.TLS)
TEXT ·Y__qbe_tlsFree(SB),$8-0
	MOVQ	tls+0(FP), AX
	MOVQ	AX, 0(SP)
	CALL	·tlsFree(SB)
	RET
