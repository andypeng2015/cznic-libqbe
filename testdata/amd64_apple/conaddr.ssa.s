.text
.globl _f0
_f0:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	leaq _a(%rip), %rax
	movzbl (%rax, %rdi, 1), %eax
	leave
	ret
/* end function f0 */

.text
.globl _f1
_f1:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movzbl 10(, %rdi, 1), %eax
	leave
	ret
/* end function f1 */

.text
.globl _f2
_f2:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	imulq $2, %rsi, %rax
	movq %rdi, %rcx
	addq %rax, %rcx
	leaq _a(%rip), %rax
	addq %rcx, %rax
	movzbl (%rax), %eax
	leave
	ret
/* end function f2 */

.text
.globl _f3
_f3:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	leaq _a(%rip), %rax
	addq %rdi, %rax
	leave
	ret
/* end function f3 */

.text
.globl _f4
_f4:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	leaq _p(%rip), %rax
	movq %rax, _p(%rip)
	leave
	ret
/* end function f4 */

.text
.globl _writeto0
_writeto0:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movq $0, 0
	leave
	ret
/* end function writeto0 */

