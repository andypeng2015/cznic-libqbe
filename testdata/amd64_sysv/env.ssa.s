.text
epar:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	addq %rdi, %rax
	leave
	ret
.type epar, @function
.size epar, .-epar
/* end function epar */

.text
.globl earg
earg:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movq %rdi, %rax
	movq %rsi, %rdi
	callq epar
	movq %rax, %rdi
	movl $113, %eax
	callq labs
	leave
	ret
.type earg, @function
.size earg, .-earg
/* end function earg */

.section .note.GNU-stack,"",@progbits
