.text
.globl test
test:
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
.type test, @function
.size test, .-test
/* end function test */

.section .note.GNU-stack,"",@progbits
