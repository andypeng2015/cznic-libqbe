.text
func:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	subq $16, %rsp
	movl $1, -8(%rbp)
	movl -8(%rbp), %eax
	movl %eax, -4(%rbp)
	movl $2, -8(%rbp)
	movq -8(%rbp), %rax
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
	subq $16, %rsp
	callq func
	movq %rax, -8(%rbp)
	movl -4(%rbp), %eax
	cmpl $1, %eax
	jz .Lbb4
	callq abort
.Lbb4:
	movl $0, %eax
	leave
	ret
.type main, @function
.size main, .-main
/* end function main */

.section .note.GNU-stack,"",@progbits
