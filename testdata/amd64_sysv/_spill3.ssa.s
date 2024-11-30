.text
test:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl a(%rip), %eax
	movl $0, %edi
	movl $0, %edx
	movl $0, %ecx
.Lbb2:
	movl %edx, %esi
	movl %ecx, %edx
	addl %esi, %ecx
	addl %edi, %edx
	addl %edi, %esi
	cmpl %eax, %eax
	jg .Lbb4
	movl %esi, %edi
	jmp .Lbb2
.Lbb4:
	leave
	ret
.type test, @function
.size test, .-test
/* end function test */

.section .note.GNU-stack,"",@progbits
