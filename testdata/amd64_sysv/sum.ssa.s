.text
.globl sum
sum:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $0, %eax
.Lbb2:
	movl %esi, %ecx
	subl $1, %esi
	cmpl $0, %ecx
	jle .Lbb4
	movslq %esi, %rcx
	movl (%rdi, %rcx, 4), %ecx
	addl %ecx, %eax
	jmp .Lbb2
.Lbb4:
	leave
	ret
.type sum, @function
.size sum, .-sum
/* end function sum */

.section .note.GNU-stack,"",@progbits
