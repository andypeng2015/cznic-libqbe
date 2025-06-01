TEXT ·xmain(SB),$64-16
	MOVQ x+0(FP), CX
	MOVQ CX, -16(BP)
	MOVQ CX, 0(SP)
	LEAQ ·0<>+0(SB), AX
	MOVQ AX, 8(SP)
	LEAQ -40(BP), AX
	ADDQ $8, AX
	MOVQ AX, -8(BP)
	MOVQ AX, 16(SP)
	MOVL $42, -32(BP)
	CALL printf(SB)
	MOVQ -8(BP), AX
	MOVQ -16(BP), CX
	MOVQ CX, 0(SP)
	LEAQ ·0<>+0(SB), CX
	MOVQ CX, 8(SP)
	MOVQ AX, 16(SP)
	MOVL $64, -32(BP)
	CALL printf(SB)
	MOVQ -8(BP), AX
	MOVQ -16(BP), CX
	MOVQ CX, 0(SP)
	LEAQ ·1<>+0(SB), CX
	MOVQ CX, 8(SP)
	MOVQ AX, 16(SP)
	MOVL $12, -32(BP)
	MOVL $34, -24(BP)
	CALL printf(SB)
	MOVL $0, x+8(FP)
	RET
.type xmain.2.4, @function
.size xmain.2.4, .-xmain.2.4
/* end function xmain.2.4 */

.data
.balign 8
.0:
	.ascii "%d\n\x00"
/* end data */

.data
.balign 8
.1:
	.ascii "%d, %d\n\x00"
/* end data */

.section .note.GNU-stack,"",@progbits
