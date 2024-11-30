.text
.globl f1
f1:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $2147483648, %eax
	sarl $31, %eax
	leave
	ret
.type f1, @function
.size f1, .-f1
/* end function f1 */

.text
.globl f2
f2:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $8, %ecx
	movl $4294967040, %eax
	cltd
	idivl %ecx
	leave
	ret
.type f2, @function
.size f2, .-f2
/* end function f2 */

.text
.globl f3
f3:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $7, %ecx
	movl $4294967284, %eax
	cltd
	idivl %ecx
	movl %edx, %eax
	leave
	ret
.type f3, @function
.size f3, .-f3
/* end function f3 */

.text
.globl f4
f4:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $4294967296, %eax
	shrl $1, %eax
	leave
	ret
.type f4, @function
.size f4, .-f4
/* end function f4 */

.text
.globl f5
f5:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $4294967297, %ecx
	movl $1, %eax
	movl $0, %edx
	divl %ecx
	leave
	ret
.type f5, @function
.size f5, .-f5
/* end function f5 */

.text
.globl f6
f6:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $7, %ecx
	movl $4294967296, %eax
	movl $0, %edx
	divl %ecx
	movl %edx, %eax
	leave
	ret
.type f6, @function
.size f6, .-f6
/* end function f6 */

.section .note.GNU-stack,"",@progbits
