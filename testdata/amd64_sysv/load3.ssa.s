.text
rand:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $0, %eax
	leave
	ret
.type rand, @function
.size rand, .-rand
/* end function rand */

.text
chk:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cmpl $1, %edi
	setz %al
	movzbl %al, %eax
	cmpl $0, %esi
	setz %cl
	movzbl %cl, %ecx
	andl %ecx, %eax
	xorl $1, %eax
	leave
	ret
.type chk, @function
.size chk, .-chk
/* end function chk */

.text
.globl main
main:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	subq $16, %rsp
	movl $1, -8(%rbp)
	movl $0, -4(%rbp)
	callq rand
	cmpl $0, %eax
	movl $0, %esi
	movl $1, %edi
	callq chk
	leave
	ret
.type main, @function
.size main, .-main
/* end function main */

.section .note.GNU-stack,"",@progbits
