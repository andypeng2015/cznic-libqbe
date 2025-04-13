.text
.balign 16
.globl ifmv
ifmv:
	endbr64
	cmpl $0, %edi
	jnz .Lbb3
	movl %esi, %eax
	subl %edx, %eax
	jmp .Lbb4
.Lbb3:
	movl %esi, %eax
	addl %edx, %eax
.Lbb4:
	ret
.type ifmv, @function
.size ifmv, .-ifmv
/* end function ifmv */

.text
.balign 16
.globl hoist1
hoist1:
	endbr64
	movl $0, %eax
.p2align 4
.Lbb7:
	subl $1, %edi
	addl $1, %eax
	cmpl $0, %edi
	jnz .Lbb7
	movl %esi, %ecx
	addl %edx, %ecx
	addl %ecx, %eax
	ret
.type hoist1, @function
.size hoist1, .-hoist1
/* end function hoist1 */

.text
.balign 16
.globl hoist2
hoist2:
	endbr64
	movl %esi, %ecx
	addl %edx, %ecx
	movl $0, %eax
.p2align 4
.Lbb13:
	subl $1, %edi
	addl %ecx, %eax
	cmpl $0, %edi
	jnz .Lbb13
	addl %ecx, %eax
	ret
.type hoist2, @function
.size hoist2, .-hoist2
/* end function hoist2 */

.section .note.GNU-stack,"",@progbits
