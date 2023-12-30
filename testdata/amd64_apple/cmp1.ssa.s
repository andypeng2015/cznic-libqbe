.text
.globl _test
_test:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cmpl $1, %edi
	seta %al
	movzbl %al, %eax
	jbe Lbb2
	movl $1, %eax
Lbb2:
	leave
	ret
/* end function test */

