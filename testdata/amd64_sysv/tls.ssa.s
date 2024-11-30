.section .tdata,"awT"
.balign 4
i:
	.int 42
/* end data */

.data
.balign 1
fmti:
	.ascii "i%d==%d\n"
	.byte 0
/* end data */

.section .tdata,"awT"
.balign 8
x:
	.int 1
	.int 2
	.int 3
	.int 4
/* end data */

.data
.balign 1
fmtx:
	.ascii "*(x+%d)==%d\n"
	.byte 0
/* end data */

.text
.globl main
main:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	subq $16, %rsp
	movl $0, %ecx
	leaq thread(%rip), %rdx
	movl $0, %esi
	leaq -16(%rbp), %rdi
	callq pthread_create
	movq -16(%rbp), %rdi
	leaq -8(%rbp), %rsi
	callq pthread_join
	movl %fs:i@tpoff, %edx
	movl $0, %esi
	leaq fmti(%rip), %rdi
	movl $0, %eax
	callq printf
	movl -8(%rbp), %edx
	movl $1, %esi
	leaq fmti(%rip), %rdi
	movl $0, %eax
	callq printf
	callq xaddr
	movl (%rax), %edx
	movl $0, %esi
	leaq fmtx(%rip), %rdi
	movl $0, %eax
	callq printf
	callq xaddroff4
	movl (%rax), %edx
	movl $4, %esi
	leaq fmtx(%rip), %rdi
	movl $0, %eax
	callq printf
	movl $8, %edi
	callq xaddroff
	movl (%rax), %edx
	movl $8, %esi
	leaq fmtx(%rip), %rdi
	movl $0, %eax
	callq printf
	movl $3, %edi
	callq xvalcnt
	movq %rax, %rdx
	movl $12, %esi
	leaq fmtx(%rip), %rdi
	movl $0, %eax
	callq printf
	movl $0, %eax
	leave
	ret
.type main, @function
.size main, .-main
/* end function main */

.text
thread:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movq %fs:0, %rax
	leaq i@tpoff(%rax), %rax
	addq $3, %rax
	movb $24, (%rax)
	movslq %fs:i@tpoff, %rax
	leave
	ret
.type thread, @function
.size thread, .-thread
/* end function thread */

.text
xaddr:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movq %fs:0, %rax
	leaq x@tpoff(%rax), %rax
	leave
	ret
.type xaddr, @function
.size xaddr, .-xaddr
/* end function xaddr */

.text
xaddroff4:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movq %fs:0, %rax
	leaq x@tpoff(%rax), %rax
	addq $4, %rax
	leave
	ret
.type xaddroff4, @function
.size xaddroff4, .-xaddroff4
/* end function xaddroff4 */

.text
xaddroff:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movq %fs:0, %rax
	leaq x@tpoff(%rax), %rax
	addq %rdi, %rax
	leave
	ret
.type xaddroff, @function
.size xaddroff, .-xaddroff
/* end function xaddroff */

.text
xvalcnt:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movq %fs:0, %rax
	leaq x@tpoff(%rax), %rax
	movl (%rax, %rdi, 4), %eax
	leave
	ret
.type xvalcnt, @function
.size xvalcnt, .-xvalcnt
/* end function xvalcnt */

.section .note.GNU-stack,"",@progbits
