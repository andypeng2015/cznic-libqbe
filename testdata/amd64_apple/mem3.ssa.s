.text
_func:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	subq $32, %rsp
	movq %rdi, %rax
	movq $1, -24(%rbp)
	movq $2, -16(%rbp)
	movq -16(%rbp), %rcx
	movq %rcx, -8(%rbp)
	movq -24(%rbp), %rcx
	movq %rcx, -16(%rbp)
	movq -24(%rbp), %rcx
	movq %rcx, 0(%rax)
	movq -16(%rbp), %rcx
	movq %rcx, 8(%rax)
	movq -8(%rbp), %rcx
	movq %rcx, 16(%rax)
	leave
	ret
/* end function func */

.text
.globl _main
_main:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	subq $32, %rsp
	leaq -24(%rbp), %rdi
	callq _func
	movq 16(%rax), %rax
	cmpq $2, %rax
	jz Lbb6
	callq _abort
Lbb6:
	movl $0, %eax
	leave
	ret
/* end function main */

