.text
.globl _tests
_tests:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $1, _a(%rip)
	movl $255, %eax
	shll $16, %eax
	movq $1311768467139281697, %rcx
	shrq $48, %rcx
	movl %eax, %edx
	orl %ecx, %edx
	cmpl $16716340, %edx
	jnz Lbb5
	movl $2, _a(%rip)
	movl $1311768467139281697, %eax
	shrl $24, %eax
	movzbl %al, %ecx
	cmpl $135, %ecx
	jnz Lbb5
	movl $3, _a(%rip)
	movl $2864434397, %eax
	shlq $40, %rax
	movl %ecx, %ecx
	andq $255, %rcx
	movl %edx, %edx
	shlq $24, %rdx
	movq $1099494850560, %rsi
	andq %rsi, %rdx
	movq $1311768467139281697, %rsi
	shrq $24, %rsi
	andq $16776960, %rsi
	orq %rsi, %rdx
	orq %rdx, %rcx
	orq %rax, %rcx
	movq $-4914310023110821753, %rax
	cmpq %rax, %rcx
	jnz Lbb5
	movl $0, _a(%rip)
Lbb5:
	leave
	ret
/* end function tests */

