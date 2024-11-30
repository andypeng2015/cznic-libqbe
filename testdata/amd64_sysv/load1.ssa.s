.text
.globl f
f:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	subq $16, %rsp
	movl $0, -8(%rbp)
	cmpl $0, %edi
	jnz .Lbb2
	leaq -4(%rbp), %rax
	jmp .Lbb3
.Lbb2:
	leaq -8(%rbp), %rax
.Lbb3:
	movl $1, (%rax)
	movl -8(%rbp), %eax
	leave
	ret
.type f, @function
.size f, .-f
/* end function f */

.section .note.GNU-stack,"",@progbits
