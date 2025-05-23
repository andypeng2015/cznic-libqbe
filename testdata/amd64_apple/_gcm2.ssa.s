.text
.balign 16
_gcm_test:
	endbr64
	movl %edi, %ecx
	addl $1, %ecx
	movl $0, %eax
.p2align 4
Lbb2:
	addl %ecx, %eax
	cmpl $10, %eax
	jl Lbb2
	imull $2, %eax, %eax
	ret
/* end function gcm_test */

.text
.balign 16
_gcm_test2:
	endbr64
	movl $0, %edx
	movl $1, %ecx
	movl $0, %eax
.p2align 4
Lbb7:
	cmpl $0, %edi
	jz Lbb12
	cmpl $0, %ecx
	jz Lbb11
	addl $1, %eax
	movl $0, %ecx
Lbb11:
	addl %eax, %edx
	jmp Lbb7
Lbb12:
	ret
/* end function gcm_test2 */

