.text
.globl test
test:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cmpl $1, %edi
	seta %al
	movzbl %al, %eax
	jbe .Lbb2
	movl $1, %eax
.Lbb2:
	leave
	ret
.type test, @function
.size test, .-test
/* end function test */

.section .note.GNU-stack,"",@progbits
