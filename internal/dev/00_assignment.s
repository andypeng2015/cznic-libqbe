#include "textflag.h"

/// .text
/// .balign 16
/// .globl xmain.2.4
/// xmain.2.4:
TEXT ·xmain(SB),$80-16
// fpSlots=2 spSlots=4 fsz=48
	/// pushq %rbp
	/// movq %rsp, %rbp
	/// subq $48, %rsp
	MOVQ tls+0(FP), AX
	MOVQ AX, 0(SP)
	LEAQ ·ts·0<>+0(SB), AX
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
	LEAQ ·ts·0<>+0(SB), CX
	MOVQ CX, 8(SP)
	MOVQ AX, 16(SP)
	MOVL $64, -32(BP)
	CALL modernc·org∕libqbe∕internal∕dev∕libc·Yprintf(SB)
	MOVQ -16(BP), AX
	MOVQ tls+0(FP), CX
	MOVQ CX, 0(SP)
	LEAQ ·ts·1<>+0(SB), CX
	MOVQ CX, 8(SP)
	MOVQ AX, 16(SP)
	MOVL $12, -32(BP)
	MOVL $34, -24(BP)
	CALL modernc·org∕libqbe∕internal∕dev∕libc·Yprintf(SB)
	MOVL $0, x+8(FP)
	/// leave
	RET
/// .type xmain.2.4, @function
/// .size xmain.2.4, .-xmain.2.4
/* end function xmain.2.4 */

/// .text
/// .balign 16
/// .globl xmainb.2.4
/// xmainb.2.4:
TEXT ·xmainb(SB),$48-16
// fpSlots=2 spSlots=4 fsz=16
	/// pushq %rbp
	/// movq %rsp, %rbp
	/// subq $16, %rsp
	MOVQ tls+0(FP), AX
	MOVQ AX, 0(SP)
	MOVQ $24, 8(SP)
	CALL modernc·org∕libqbe∕internal∕dev∕libc·Y__tlsAlloc(SB)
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
	MOVL $242, 8(AX)
	CALL modernc·org∕libqbe∕internal∕dev∕libc·Yprintf(SB)
	MOVQ -8(BP), CX
	MOVQ -16(BP), AX
	MOVQ tls+0(FP), DX
	MOVQ DX, 0(SP)
	LEAQ ·ts·0<>+0(SB), DX
	MOVQ DX, 8(SP)
	MOVQ CX, 16(SP)
	MOVL $264, 8(AX)
	CALL modernc·org∕libqbe∕internal∕dev∕libc·Yprintf(SB)
	MOVQ -8(BP), CX
	MOVQ -16(BP), AX
	MOVQ tls+0(FP), DX
	MOVQ DX, 0(SP)
	LEAQ ·ts·1<>+0(SB), DX
	MOVQ DX, 8(SP)
	MOVQ CX, 16(SP)
	MOVL $212, 8(AX)
	MOVL $234, 16(AX)
	CALL modernc·org∕libqbe∕internal∕dev∕libc·Yprintf(SB)
	MOVL $0, x+8(FP)
	/// leave
	RET
/// .type xmainb.2.4, @function
/// .size xmainb.2.4, .-xmainb.2.4
/* end function xmainb.2.4 */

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

