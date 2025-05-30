//go:build ignore

.text
.balign 16
.globl xmain
xmain:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $42, %esi
	leaq .0(%rip), %rdi
	movl $0, %eax
	callq printf
	movl $64, %esi
	leaq .0(%rip), %rdi
	movl $0, %eax
	callq printf
	movl $34, %edx
	movl $12, %esi
	leaq .1(%rip), %rdi
	movl $0, %eax
	callq printf
	movl $0, %eax
	leave
	ret
.type xmain, @function
.size xmain, .-xmain
/* end function xmain */

.text
.balign 16
.globl xmain2.40.16
xmain2.40.16:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	subq $16, %rsp
	movq .fp_0(%rip), %rcx
	movq %rcx, -8(%rbp)
	movq %rcx, .sp_0(%rip)
	movq $24, .sp_1(%rip)
	callq "modernc·org∕libqbe∕internal∕dev∕libc·Y__qbe_tlsAlloc"
	movq -8(%rbp), %rcx
	movq .sp_2(%rip), %rax
	movq %rax, -16(%rbp)
	movq %rcx, .sp_0(%rip)
	leaq .0(%rip), %rcx
	movq %rcx, .sp_1(%rip)
	movq %rax, .sp_2(%rip)
	movl $42, (%rax)
	callq printf
	movq -16(%rbp), %rax
	movq -8(%rbp), %rcx
	movq %rcx, .sp_0(%rip)
	leaq .0(%rip), %rcx
	movq %rcx, .sp_1(%rip)
	movq %rax, .sp_2(%rip)
	movl $64, (%rax)
	callq printf
	movq -16(%rbp), %rax
	movq -8(%rbp), %rcx
	movq %rcx, .sp_0(%rip)
	leaq .1(%rip), %rcx
	movq %rcx, .sp_1(%rip)
	movq %rax, .sp_2(%rip)
	movl $12, (%rax)
	movl $34, 8(%rax)
	callq printf
	movl $0, %eax
	leave
	ret
.type xmain2.40.16, @function
.size xmain2.40.16, .-xmain2.40.16
/* end function xmain2.40.16 */

.data
.balign 8
.0:
	.ascii "%d\n\x00"
/* end data */

.data
.balign 8
.1:
	.ascii "%d, %d\n\x00"
/* end data */

.section .note.GNU-stack,"",@progbits
