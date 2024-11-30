.text
_epar:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	addq %rdi, %rax
	leave
	ret
/* end function epar */

.text
.globl _earg
_earg:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movq %rdi, %rax
	movq %rsi, %rdi
	callq _epar
	movq %rax, %rdi
	movl $113, %eax
	callq _labs
	leave
	ret
/* end function earg */

