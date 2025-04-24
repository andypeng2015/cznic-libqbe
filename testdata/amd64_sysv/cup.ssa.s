.text
.balign 16
.globl test
test:
	endbr64
	movq $-1988, %rax
.Lbb2:
	movq %rax, %rcx
	addq $1, %rax
	addq $1, %rcx
	cmpq $1991, %rcx
	jl .Lbb2
	ret
.type test, @function
.size test, .-test
/* end function test */

.section .note.GNU-stack,"",@progbits
