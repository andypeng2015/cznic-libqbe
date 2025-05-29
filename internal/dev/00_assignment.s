// .maxVaSlots=2 .maxFPSlots=2 .maxSPSlots=5 .otherAllocs=0 .rcls=0
TEXT ·xmain(SB),$40-16
	PUSHQ R14
	PUSHQ R15
	MOVQ tls+0(FP), AX
	MOVQ AX, 0(SP)
	MOVL $10, 8(SP)
	CALL modernc·org∕libqbe∕internal∕dev∕libc·Y__qbe_tlsAlloc(SB)
	MOVQ 16(SP), R14
	LEAQ 8(R14), R15
	leaq .0(%rip), %rsi
	movl $42, %edi
	movl $0, %eax
	callq printf
	leaq .0(%rip), %rsi
	movl $64, %edi
	movl $0, %eax
	callq printf
	leaq .1(%rip), %rdx
	movl $12, %esi
	movl $34, %edi
	movl $0, %eax
	callq printf
	movl $0, %eax
	RET
/* end function xmain */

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
