.text
.globl _test
_test:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	subq $16, %rsp
	leaq -16(%rbp), %rax
	addq $8, %rax
	movl $16, %ecx
	cltd
	idivl %ecx
	movl %edx, %eax
	movl %eax, -8(%rbp)
	movl %eax, _a(%rip)
	leave
	ret
/* end function test */

