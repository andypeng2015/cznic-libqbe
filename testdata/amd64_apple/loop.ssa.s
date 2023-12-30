.text
.globl _test
_test:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $100, %ecx
	movl $0, %eax
Lbb2:
	addl %ecx, %eax
	subl $1, %ecx
	jnz Lbb2
	movl %eax, _a(%rip)
	leave
	ret
/* end function test */

