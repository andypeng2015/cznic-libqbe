.text
test:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
.Lbb1:
	jmp .Lbb1
.type test, @function
.size test, .-test
/* end function test */

.section .note.GNU-stack,"",@progbits
