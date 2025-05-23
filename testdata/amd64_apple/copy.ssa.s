.text
.balign 16
.globl _f
_f:
	endbr64
	movsbl _a(%rip), %eax
	movsbq %al, %rax
	cmpq $-1, %rax
	setz %al
	movzbl %al, %eax
	ret
/* end function f */

