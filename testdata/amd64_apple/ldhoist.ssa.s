.text
.globl _f
_f:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $0, %eax
Lbb2:
	subl $1, %edi
	cmpl $0, %edi
	jl Lbb4
	movl (%rsi), %eax
	jmp Lbb2
Lbb4:
	leave
	ret
/* end function f */

