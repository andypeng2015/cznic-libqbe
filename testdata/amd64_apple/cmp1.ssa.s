.text
.balign 16
.globl _test
_test:
	endbr64
	cmpl $1, %edi
	seta %al
	movzbl %al, %eax
	ret
/* end function test */

