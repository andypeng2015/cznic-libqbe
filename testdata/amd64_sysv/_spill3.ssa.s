.text
test:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl a(%rip), %eax
.Lbb1:
	cmpl %eax, %eax
	jle .Lbb1
	leave
	ret
.type test, @function
.size test, .-test
/* end function test */

.section .note.GNU-stack,"",@progbits
