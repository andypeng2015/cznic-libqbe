.text
.balign 16
.globl _ifmv
_ifmv:
	endbr64
	cmpl $0, %edi
	jnz Lbb2
	movl %esi, %eax
	subl %edx, %eax
	jmp Lbb3
Lbb2:
	movl %esi, %eax
	addl %edx, %eax
Lbb3:
	ret
/* end function ifmv */

.text
.balign 16
.globl _hoist1
_hoist1:
	endbr64
	movl $0, %eax
Lbb6:
	subl $1, %edi
	addl $1, %eax
	cmpl $0, %edi
	jnz Lbb6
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
Lbb11:
	subl $1, %edi
	addl %ecx, %eax
	cmpl $0, %edi
	jnz Lbb11
	addl %ecx, %eax
	ret
/* end function hoist2 */

