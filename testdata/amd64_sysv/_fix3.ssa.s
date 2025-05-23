.text
.balign 16
test:
	endbr64
	movl $100, %ecx
	movl $0, %eax
.p2align 4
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
	ret
.type test, @function
.size test, .-test
/* end function test */

.section .note.GNU-stack,"",@progbits
