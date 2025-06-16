#include "textflag.h"

/// .text
/// .balign 16
/// .globl __qbe_main.32.28
/// __qbe_main.32.28:
TEXT ·__qbe_main(SB),$48-28
// frame=32 args=28 fsz=16
	/// pushq %rbp
	/// movq %rsp, %rbp
	/// subq $16, %rsp
	MOVQ tls+0(FP), AX
	MOVQ AX, 0(SP)
	MOVQ $24, 8(SP)
	CALL modernc·org∕libc·TLSAlloc(SB)
	MOVQ 16(SP), AX
	MOVQ AX, -16(BP)
	MOVQ tls+0(FP), CX
	MOVQ CX, 0(SP)
	LEAQ ·ts·0<>+0(SB), CX
	MOVQ CX, 8(SP)
	MOVQ AX, CX
	ADDQ $8, CX
	MOVQ CX, -8(BP)
	MOVQ CX, 16(SP)
	MOVL $42, 8(AX)
	CALL modernc·org∕libc·Yprintf(SB)
	MOVQ -8(BP), CX
	MOVQ -16(BP), AX
	MOVQ tls+0(FP), DX
	MOVQ DX, 0(SP)
	LEAQ ·ts·0<>+0(SB), DX
	MOVQ DX, 8(SP)
	MOVQ CX, 16(SP)
	MOVL $64, 8(AX)
	CALL modernc·org∕libc·Yprintf(SB)
	MOVQ -8(BP), CX
	MOVQ -16(BP), AX
	MOVQ tls+0(FP), DX
	MOVQ DX, 0(SP)
	LEAQ ·ts·1<>+0(SB), DX
	MOVQ DX, 8(SP)
	MOVQ CX, 16(SP)
	MOVL $12, 8(AX)
	MOVL $34, 16(AX)
	CALL modernc·org∕libc·Yprintf(SB)
	MOVL $0, ret+24(FP)
	MOVQ tls+0(FP), AX
	MOVQ AX, 0(SP)
	MOVQ $0, 8(SP)
	CALL modernc·org∕libc·TLSFree(SB)
	/// leave
	RET
/// .type __qbe_main.32.28, @function
/// .size __qbe_main.32.28, .-__qbe_main.32.28
/* end function __qbe_main.32.28 */

DATA ·ts·0<>+0(SB)/1, $37
DATA ·ts·0<>+1(SB)/1, $100
DATA ·ts·0<>+2(SB)/1, $10
DATA ·ts·0<>+3(SB)/1, $0
GLOBL ·ts·0<>+0(SB), RODATA, $4
/* end data */

DATA ·ts·1<>+0(SB)/1, $37
DATA ·ts·1<>+1(SB)/1, $100
DATA ·ts·1<>+2(SB)/1, $44
DATA ·ts·1<>+3(SB)/1, $32
DATA ·ts·1<>+4(SB)/1, $37
DATA ·ts·1<>+5(SB)/1, $100
DATA ·ts·1<>+6(SB)/1, $10
DATA ·ts·1<>+7(SB)/1, $0
GLOBL ·ts·1<>+0(SB), RODATA, $8
/* end data */
