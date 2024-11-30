.text
.globl fneg
fneg:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movq %xmm0, %rax
	xorl $2147483648, %eax
	movq %rax, %xmm0
	leave
	ret
.type fneg, @function
.size fneg, .-fneg
/* end function fneg */

.text
.globl ftrunc
ftrunc:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cvttsd2sil %xmm0, %eax
	cvtsi2sd %eax, %xmm0
	leave
	ret
.type ftrunc, @function
.size ftrunc, .-ftrunc
/* end function ftrunc */

.text
.globl wtos
wtos:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl %edi, %eax
	cvtsi2ss %rax, %xmm0
	leave
	ret
.type wtos, @function
.size wtos, .-wtos
/* end function wtos */

.text
.globl wtod
wtod:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl %edi, %eax
	cvtsi2sd %rax, %xmm0
	leave
	ret
.type wtod, @function
.size wtod, .-wtod
/* end function wtod */

.text
.globl ltos
ltos:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movq %rdi, %rax
	andq $1, %rax
	movq %rdi, %rdx
	shrq $63, %rdx
	movl %edx, %ecx
	movq %rdi, %rsi
	shrq %cl, %rsi
	orq %rsi, %rax
	cvtsi2ss %rax, %xmm0
	movq %xmm0, %rax
	movl %edx, %ecx
	shll $23, %ecx
	addl %ecx, %eax
	movq %rax, %xmm0
	leave
	ret
.type ltos, @function
.size ltos, .-ltos
/* end function ltos */

.text
.globl ltod
ltod:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movq %rdi, %rax
	andq $1, %rax
	movq %rdi, %rdx
	shrq $63, %rdx
	movl %edx, %ecx
	movq %rdi, %rsi
	shrq %cl, %rsi
	orq %rsi, %rax
	cvtsi2sd %rax, %xmm0
	movq %xmm0, %rax
	movq %rdx, %rcx
	shlq $52, %rcx
	addq %rcx, %rax
	movq %rax, %xmm0
	leave
	ret
.type ltod, @function
.size ltod, .-ltod
/* end function ltod */

.text
.globl stow
stow:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cvttss2siq %xmm0, %rax
	leave
	ret
.type stow, @function
.size stow, .-stow
/* end function stow */

.text
.globl dtow
dtow:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cvttsd2siq %xmm0, %rax
	leave
	ret
.type dtow, @function
.size dtow, .-dtow
/* end function dtow */

.text
.globl stol
stol:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cvttss2siq %xmm0, %rax
	movq %rax, %rdx
	sarq $63, %rdx
	addss ".Lfp0"(%rip), %xmm0
	cvttss2siq %xmm0, %rcx
	andq %rdx, %rcx
	orq %rcx, %rax
	leave
	ret
.type stol, @function
.size stol, .-stol
/* end function stol */

.text
.globl dtol
dtol:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cvttsd2siq %xmm0, %rax
	movq %rax, %rdx
	sarq $63, %rdx
	addsd ".Lfp1"(%rip), %xmm0
	cvttsd2siq %xmm0, %rcx
	andq %rdx, %rcx
	orq %rcx, %rax
	leave
	ret
.type dtol, @function
.size dtol, .-dtol
/* end function dtol */

/* floating point constants */
.section .rodata
.p2align 3
.Lfp1:
	.int 0
	.int -1008730112 /* -9223372036854775808.000000 */

.section .rodata
.p2align 2
.Lfp0:
	.int -553648128 /* -9223372036854775808.000000 */

.section .note.GNU-stack,"",@progbits
