.text
.globl main
main:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	subq $16, %rsp
	movl $4, -8(%rbp)
	movl $5, -4(%rbp)
	leaq -8(%rbp), %rax
.Lbb1:
	movl (%rax), %eax
	cmpl $5, %eax
	leaq -4(%rbp), %rax
	jnz .Lbb1
	movl $0, %eax
	leave
	ret
.type main, @function
.size main, .-main
/* end function main */

.section .note.GNU-stack,"",@progbits
