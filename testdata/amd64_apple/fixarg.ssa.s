.text
.globl _test
_test:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	subq $16, %rsp
	leaq -16(%rbp), %rcx
	leaq -8(%rbp), %rax
	cmpq %rax, %rcx
	setnz %al
	movzbl %al, %eax
	leave
	ret
/* end function test */

