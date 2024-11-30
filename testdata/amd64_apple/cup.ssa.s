.text
.globl _test
_test:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movq $-1988, %rax
Lbb2:
	addq $1, %rax
	cmpq $1991, %rax
	jl Lbb2
	leave
	ret
/* end function test */

