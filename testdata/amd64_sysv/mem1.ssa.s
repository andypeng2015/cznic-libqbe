.text
.globl blit
blit:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	subq $16, %rsp
	movl $287454020, -12(%rbp)
	movl $1432778632, -8(%rbp)
	movl $2578103244, -4(%rbp)
	movzbl -2(%rbp), %eax
	movb %al, -1(%rbp)
	movzwl -4(%rbp), %eax
	movw %ax, -3(%rbp)
	movq -12(%rbp), %rax
	movq %rax, -11(%rbp)
	movb $221, -12(%rbp)
	movq -12(%rbp), %rax
	movq -4(%rbp), %rdx
	leave
	ret
.type blit, @function
.size blit, .-blit
/* end function blit */

.section .note.GNU-stack,"",@progbits
