.text
.globl _tests
_tests:
	pushq %rbp
	movq %rsp, %rbp
	movl $1, _a(%rip)
	movl $2, _a(%rip)
	movl $3, _a(%rip)
	movl $0, _a(%rip)
	leave
	ret
/* end function tests */

