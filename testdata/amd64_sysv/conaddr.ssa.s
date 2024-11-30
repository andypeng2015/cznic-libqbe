.text
.globl f0
f0:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	leaq a(%rip), %rax
	movzbl (%rax, %rdi, 1), %eax
	leave
	ret
.type f0, @function
.size f0, .-f0
/* end function f0 */

.text
.globl f1
f1:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movzbl 10(, %rdi, 1), %eax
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
	imulq $2, %rsi, %rax
	movq %rdi, %rcx
	addq %rax, %rcx
	leaq a(%rip), %rax
	addq %rcx, %rax
	movzbl (%rax), %eax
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
	leaq a(%rip), %rax
	addq %rdi, %rax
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
	leaq p(%rip), %rax
	movq %rax, p(%rip)
	leave
	ret
.type f4, @function
.size f4, .-f4
/* end function f4 */

.text
.globl writeto0
writeto0:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movq $0, 0
	leave
	ret
.type writeto0, @function
.size writeto0, .-writeto0
/* end function writeto0 */

.section .note.GNU-stack,"",@progbits
