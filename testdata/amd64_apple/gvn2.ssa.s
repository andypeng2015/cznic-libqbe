.text
.balign 16
.globl _test
_test:
	endbr64
	cmpl $0, %edi
	jnz Lbb2
	movl $0, %eax
	jmp Lbb3
Lbb2:
	movl $1, %eax
Lbb3:
	ret
/* end function test */

