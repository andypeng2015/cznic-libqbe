.text
.globl _t0
_t0:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $128, %edx
	movl $256, %eax
Lbb2:
	movl %edx, %ecx
	movl %eax, %edx
	shrl $1, %edx
	jz Lbb4
	movl %ecx, %eax
	jmp Lbb2
Lbb4:
	leave
	ret
/* end function t0 */

.text
.globl _t1
_t1:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $256, %eax
	movl $128, %edx
Lbb7:
	movl %edx, %ecx
	movl %eax, %edx
	shrl $1, %edx
	jz Lbb9
	movl %ecx, %eax
	jmp Lbb7
Lbb9:
	leave
	ret
/* end function t1 */

