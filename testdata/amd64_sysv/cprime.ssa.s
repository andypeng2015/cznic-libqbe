.text
.balign 16
.globl main
main:
	endbr64
	movl $5, %r8d
	movl $11, %ecx
	movl $12, %esi
.Lbb2:
	cmpl $201, %r8d
	jz .Lbb16
	movl %ecx, %r9d
	movl $2, %ecx
	movl %esi, %eax
	cltd
	idivl %ecx
	movl %edx, %eax
	cmpl $0, %eax
	setnz %dil
	movzbl %dil, %edi
	movl %esi, %ecx
	movl $3, %esi
.Lbb5:
	cmpl %ecx, %esi
	jge .Lbb10
	movl %ecx, %eax
	cltd
	idivl %esi
	movl %edx, %eax
	cmpl $0, %eax
	jz .Lbb8
	addl $2, %esi
	jmp .Lbb5
.Lbb8:
	movl %ecx, %esi
	movl $0, %edi
	jmp .Lbb11
.Lbb10:
	movl %ecx, %esi
.Lbb11:
	cmpl $0, %edi
	jnz .Lbb13
	movl %r9d, %ecx
	jmp .Lbb15
.Lbb13:
	addl $1, %r8d
	movl %esi, %ecx
.Lbb15:
	addl $1, %esi
	jmp .Lbb2
.Lbb16:
	cmpl $1229, %ecx
	jnz .Lbb18
	movl $0, %eax
	jmp .Lbb19
.Lbb18:
	movl $1, %eax
.Lbb19:
	ret
.type main, @function
.size main, .-main
/* end function main */

.section .note.GNU-stack,"",@progbits
