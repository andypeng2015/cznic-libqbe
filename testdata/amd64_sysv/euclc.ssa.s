.text
.globl test
test:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $747, %esi
	movl $380, %ecx
.Lbb2:
	cmpl $0, %ecx
	jz .Lbb5
	movl %esi, %eax
	cltd
	idivl %ecx
	movl %edx, %esi
	xchgl %ecx, %esi
	jmp .Lbb2
.Lbb5:
	movl %esi, %eax
	leave
	ret
.type test, @function
.size test, .-test
/* end function test */

.section .note.GNU-stack,"",@progbits
