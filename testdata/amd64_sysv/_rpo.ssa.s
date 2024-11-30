.text
test:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	leave
	ret
.type test, @function
.size test, .-test
/* end function test */

.section .note.GNU-stack,"",@progbits
