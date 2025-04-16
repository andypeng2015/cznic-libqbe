.text
.balign 16
test:
	endbr64
	movl a(%rip), %eax
.Lbb1:
	cmpl %eax, %eax
	jle .Lbb1
	ret
.type test, @function
.size test, .-test
/* end function test */

.section .note.GNU-stack,"",@progbits
