.text
.globl _f
_f:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	imulq $8, %rdi, %rcx
	leaq _a(%rip), %rax
	addq %rcx, %rax
	imulq $4, %rsi, %rcx
	addq %rcx, %rax
	movl (%rax), %eax
	leave
	ret
/* end function f */

