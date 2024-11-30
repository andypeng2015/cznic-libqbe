.text
.globl _f1
_f1:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $2147483648, %eax
	sarl $31, %eax
	leave
	ret
/* end function f1 */

.text
.globl _f2
_f2:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $8, %ecx
	movl $4294967040, %eax
	cltd
	idivl %ecx
	leave
	ret
/* end function f2 */

.text
.globl _f3
_f3:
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
/* end function f3 */

.text
.globl _f4
_f4:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $4294967296, %eax
	shrl $1, %eax
	leave
	ret
/* end function f4 */

.text
.globl _f5
_f5:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $4294967297, %ecx
	movl $1, %eax
	movl $0, %edx
	divl %ecx
	leave
	ret
/* end function f5 */

.text
.globl _f6
_f6:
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
/* end function f6 */

