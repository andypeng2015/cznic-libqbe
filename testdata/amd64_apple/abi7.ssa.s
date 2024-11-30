.text
.globl _test
_test:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movq _s(%rip), %rax
	leaq _s(%rip), %rcx
	addq $8, %rcx
	movq (%rcx), %rdx
	leave
	ret
/* end function test */

