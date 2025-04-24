.text
.balign 16
.globl _f
_f:
	endbr64
	cmpl $0, %esi
	movl $0, %eax
	ret
/* end function f */

