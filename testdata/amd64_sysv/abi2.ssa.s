.text
.globl sum
sum:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	subq $16, %rsp
	movq %rdi, -16(%rbp)
	movq %xmm0, -8(%rbp)
	movss -16(%rbp), %xmm0
	movss -8(%rbp), %xmm1
	addss %xmm1, %xmm0
	leave
	ret
.type sum, @function
.size sum, .-sum
/* end function sum */

.section .note.GNU-stack,"",@progbits
