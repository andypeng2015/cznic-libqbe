.text
.balign 16
.globl _ifmv
_ifmv:
	endbr64
	cmpl $0, %edi
	jnz Lbb3
	movl %esi, %eax
	subl %edx, %eax
	jmp Lbb4
Lbb3:
	movl %esi, %eax
	addl %edx, %eax
Lbb4:
	ret
/* end function ifmv */

.text
.balign 16
.globl _hoist1
_hoist1:
	endbr64
	movl $0, %eax
.p2align 4
Lbb7:
	subl $1, %edi
	addl $1, %eax
	cmpl $0, %edi
	jnz Lbb7
	movl %esi, %ecx
	addl %edx, %ecx
	addl %ecx, %eax
	ret
/* end function hoist1 */

.text
.balign 16
.globl _hoist2
_hoist2:
	endbr64
	movl %esi, %ecx
	addl %edx, %ecx
	movl $0, %eax
.p2align 4
Lbb13:
	subl $1, %edi
	addl %ecx, %eax
	cmpl $0, %edi
	jnz Lbb13
	addl %ecx, %eax
	ret
/* end function hoist2 */

