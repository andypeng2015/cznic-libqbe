.text
.balign 16
.globl _f1
_f1:
	endbr64
	movl $4294967295, %eax
	ret

.text
.balign 16
.globl _f2
_f2:
	endbr64
	movl $8, %ecx
	movl $4294967040, %eax
	cltd
	idivl %ecx
	ret

.text
.balign 16
.globl _f3
_f3:
	endbr64
	movl $7, %ecx
	movl $4294967284, %eax
	cltd
	idivl %ecx
	movl %edx, %eax
	ret

.text
.balign 16
.globl _f4
_f4:
	endbr64
	movl $0, %eax
	ret

.text
.balign 16
.globl _f5
_f5:
	endbr64
	movl $1, %eax
	shrl $0, %eax
	ret

.text
.balign 16
.globl _f6
_f6:
	endbr64
	movl $7, %ecx
	movl $0, %eax
	movl $0, %edx
	divl %ecx
	movl %edx, %eax
	ret

