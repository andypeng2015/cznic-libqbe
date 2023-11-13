.text
.globl test
test:
	pushq %rbp
	movq %rsp, %rbp
	movq s(%rip), %rax
	leaq s(%rip), %rcx
	addq $8, %rcx
	movq (%rcx), %rdx
	leave
	ret
.type test, @function
.size test, .-test
/* end function test */

.section .note.GNU-stack,"",@progbits
