// Go signature
//
// func Wprintf(tls *libc.TLS, s, va uintptr) (ret int32)
TEXT ·Wprintf(SB),$32-32	// 4 slots for Xprintf args, 4 slots for Wprintf params
	MOVQ	tls+0(FP), AX	// Wprintf 'tls' param #0 is at 0(FP)
	MOVQ	AX, 0(SP)	// Xprintf 'tls' arg #0 is at 0(SP)
	MOVQ	s+8(FP), AX	// Wprintf 's' param #1 is at 8(FP)
	MOVQ	AX, 8(SP)	// Xprintf 's' arg #1 is at 8(SP)
	MOVQ	va+16(FP), AX	// Wprintf 'va' arg #2 is at 16(FP)
	MOVQ	AX, 16(SP)	// Xprintf 'va' arg #2 is at 16(SP)
	CALL	·Xprintf(SB)
	MOVQ	24(SP), AX	// Xprintf 'ret' arg #3 is at 24(SP)
	MOVQ	AX, ret+24(FP)	// Wprintf 'ret' param #3 is at 24(FP)
	RET
