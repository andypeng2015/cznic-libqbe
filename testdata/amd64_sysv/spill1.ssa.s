.text
.globl f
f:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	subq $56, %rsp
	pushq %rbx
	pushq %r12
	pushq %r13
	pushq %r14
	pushq %r15
	movl %edi, %r14d
	movl $0, -16(%rbp)
	movl $0, -12(%rbp)
	movl $0, -8(%rbp)
	movl $0, -4(%rbp)
	movl $0, %r13d
	movl $0, %r12d
	movl $0, %ebx
	movl $0, %r11d
	movl $0, %r10d
	movl $0, %r9d
	movl $0, %r8d
	movl $0, %edi
	movl $0, %esi
	movl $0, %edx
	movl $0, %ecx
	movl $0, %eax
.Lbb2:
	addl $1, %eax
	addl $2, %ecx
	addl $3, %edx
	addl $4, %esi
	addl $5, %edi
	addl $6, %r8d
	addl $7, %r9d
	addl $8, %r10d
	addl $9, %r11d
	addl $10, %ebx
	addl $11, %r12d
	addl $12, %r13d
	movl $13, %r15d
	addl -4(%rbp), %r15d
	movl %r15d, -20(%rbp)
	movl $14, %r15d
	addl -8(%rbp), %r15d
	movl %r15d, -32(%rbp)
	movl $15, %r15d
	addl -12(%rbp), %r15d
	movl %r15d, -44(%rbp)
	movl $16, %r15d
	addl -16(%rbp), %r15d
	movl %r15d, -40(%rbp)
	subl $1, %r14d
	movl %r14d, -24(%rbp)
	movl -32(%rbp), %r15d
	movl -20(%rbp), %r14d
	jz .Lbb4
	movss -40(%rbp), %xmm15
	movss %xmm15, -16(%rbp)
	movss -44(%rbp), %xmm15
	movss %xmm15, -12(%rbp)
	movl %r15d, -8(%rbp)
	movl %r14d, -4(%rbp)
	movl -24(%rbp), %r14d
	jmp .Lbb2
.Lbb4:
	xchgl %ecx, %eax
	movl $0, %r15d
	subl $0, %r15d
	movl %r15d, -28(%rbp)
	addl -28(%rbp), %ecx
	movl %ecx, -36(%rbp)
	movl -32(%rbp), %ecx
	addl -36(%rbp), %eax
	movl %eax, -48(%rbp)
	movl -40(%rbp), %r15d
	movl -44(%rbp), %eax
	addl -48(%rbp), %edx
	addl %esi, %edx
	addl %edi, %edx
	addl %r8d, %edx
	addl %r9d, %edx
	addl %r10d, %edx
	addl %r11d, %edx
	addl %ebx, %edx
	addl %r12d, %edx
	addl %r13d, %edx
	addl %r14d, %edx
	addl %edx, %ecx
	addl %ecx, %eax
	addl %r15d, %eax
	popq %r15
	popq %r14
	popq %r13
	popq %r12
	popq %rbx
	leave
	ret
.type f, @function
.size f, .-f
/* end function f */

.section .note.GNU-stack,"",@progbits
