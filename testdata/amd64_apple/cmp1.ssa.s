.text
.balign 16
.globl _test
_test:
	endbr64
	cmpl $1, %edi
	seta %al
	movzbl %al, %eax
	jbe Lbb2
	movl $1, %eax
Lbb2:
	ret
/* end function test */

