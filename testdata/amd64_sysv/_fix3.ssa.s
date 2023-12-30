.text
test:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $100, %ecx
	movl $0, %eax
.Lbb2:
	cmpl $10, %ecx
	jle .Lbb4
	subl %ecx, %eax
	jmp .Lbb5
.Lbb4:
	addl %ecx, %eax
	subl $1, %ecx
.Lbb5:
	subl $1, %ecx
	jnz .Lbb2
	leave
	ret
.type test, @function
.size test, .-test
/* end function test */

.section .note.GNU-stack,"",@progbits
