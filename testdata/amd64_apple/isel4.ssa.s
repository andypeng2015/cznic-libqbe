.text
.globl _f0
_f0:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movslq 8(%rdi, %rsi, 4), %rax
	leave
	ret
/* end function f0 */

.text
.globl _f1
_f1:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movslq 8(%rdi, %rsi, 4), %rax
	leave
	ret
/* end function f1 */

.text
.globl _f2
_f2:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movslq 8(%rdi, %rsi, 4), %rax
	leave
	ret
/* end function f2 */

.text
.globl _f3
_f3:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	imulq $4, %rsi, %rax
	movslq 8(%rdi, %rax, 1), %rax
	leave
	ret
/* end function f3 */

.text
.globl _f4
_f4:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movslq 8(%rdi, %rsi, 4), %rax
	leave
	ret
/* end function f4 */

