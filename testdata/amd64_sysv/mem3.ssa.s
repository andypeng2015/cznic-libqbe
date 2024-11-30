.text
func:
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
.type func, @function
.size func, .-func
/* end function func */

.text
.globl main
main:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	subq $32, %rsp
	leaq -24(%rbp), %rdi
	callq func
	movq 16(%rax), %rax
	cmpq $2, %rax
	jz .Lbb6
	callq abort
.Lbb6:
	movl $0, %eax
	leave
	ret
.type main, @function
.size main, .-main
/* end function main */

.section .note.GNU-stack,"",@progbits
