#include "textflag.h"

TEXT ·xmain(SB),$64-16
	MOVQ tls+0(FP), AX
	MOVQ AX, 0(SP)
	LEAQ ·0<>+0(SB), AX
	MOVQ AX, 8(SP)
	LEAQ -40(BP), AX
	ADDQ $8, AX
	MOVQ AX, -16(BP)
	MOVQ AX, 16(SP)
	MOVL $42, -32(BP)
	CALL modernc·org∕libqbe∕internal∕dev∕libc·Yprintf(SB)
	MOVQ -16(BP), AX
	MOVQ tls+0(FP), CX
	MOVQ CX, 0(SP)
	LEAQ ·0<>+0(SB), CX
	MOVQ CX, 8(SP)
	MOVQ AX, 16(SP)
	MOVL $64, -32(BP)
	CALL modernc·org∕libqbe∕internal∕dev∕libc·Yprintf(SB)
	MOVQ -16(BP), AX
	MOVQ tls+0(FP), CX
	MOVQ CX, 0(SP)
	LEAQ ·1<>+0(SB), CX
	MOVQ CX, 8(SP)
	MOVQ AX, 16(SP)
	MOVL $12, -32(BP)
	MOVL $34, -24(BP)
	CALL modernc·org∕libqbe∕internal∕dev∕libc·Yprintf(SB)
	MOVL $0, x+8(FP)
	RET

DATA ·0<>+0(SB)/8, $"%d\n\x00"
GLOBL ·0<>+0(SB), RODATA, $8
DATA ·1<>+0(SB)/8, $"%d, %d\n\x00"
GLOBL ·1<>+0(SB), RODATA, $8
