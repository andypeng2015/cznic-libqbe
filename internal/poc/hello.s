#include "textflag.h"

// Go signatures
//
// func xmain(tls *libc.TLS) (ret int32)
//
// func Wprintf(tls *libc.TLS, s, va uintptr) (ret int32)
TEXT ·xmain(SB), $32-16			// 4 slots for Wprintf args, 2 slots for xmain params
	MOVQ	tls+0(FP), AX		// xmain 'tls' param #0 is at 0(FP)
	MOVQ	AX, 0(SP)		// Wprintf 'tls' arg #0 is at 0(SP)
	LEAQ	world<>+0(SB), AX	// "hello world\x00"
	MOVQ	AX, 8(SP)		// Wprintf 's' arg #1 is at 8(SP)
	MOVQ	$0, 16(SP)		// Wprintf 'va' arg #2 is at 16(SP)
	CALL	modernc·org∕libqbe∕internal∕poc∕other·Wprintf(SB)
	MOVQ	24(SP), AX		// Wprintf ret arg #3 is at 24(SP)
	MOVQ	AX, ret+8(FP)		// xmain 'ret' param #1 is at 8(FP)
	RET

DATA world<>+0(SB)/8, $"hello wo"
DATA world<>+8(SB)/8, $"rld\n\x00"
GLOBL world<>+0(SB), RODATA, $16
