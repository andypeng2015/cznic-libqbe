.text
_test:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl _a(%rip), %eax
Lbb1:
	cmpl %eax, %eax
	jle Lbb1
	leave
	ret
/* end function test */

