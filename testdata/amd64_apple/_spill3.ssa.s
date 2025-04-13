.text
.balign 16
_test:
	endbr64
	movl _a(%rip), %eax
Lbb1:
	cmpl %eax, %eax
	jle Lbb1
	ret
/* end function test */

