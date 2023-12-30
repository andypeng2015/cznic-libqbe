.text
.globl tests
tests:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $1, a(%rip)
	movl $2, a(%rip)
	movl $3, a(%rip)
	movl $0, a(%rip)
	leave
	ret
.type tests, @function
.size tests, .-tests
/* end function tests */

.section .note.GNU-stack,"",@progbits
