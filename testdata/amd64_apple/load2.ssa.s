.text
.globl _f
_f:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	subq $16, %rsp
	movl $1432778632, -12(%rbp)
	movl $1432778632, %eax
	shll $8, %eax
	andl $65280, %eax
	movl $287454020, %ecx
	andl $4294902015, %ecx
	movl %eax, %edi
	orl %ecx, %edi
	callq _px
	movl $1432778632, -12(%rbp)
	movl $1432778632, %eax
	shll $8, %eax
	andl $16776960, %eax
	movl $287454020, %ecx
	andl $4278190335, %ecx
	movl %eax, %edi
	orl %ecx, %edi
	callq _px
	movl $1432778632, -12(%rbp)
	movl $1432778632, %eax
	shll $8, %eax
	movl $287454020, %ecx
	andl $255, %ecx
	movl %eax, %edi
	orl %ecx, %edi
	callq _px
	movl $1432778632, -12(%rbp)
	movl $1432778632, %eax
	shrl $16, %eax
	andl $65535, %eax
	movl $287454020, %ecx
	andl $4294901760, %ecx
	movl %eax, %edi
	orl %ecx, %edi
	callq _px
	movl $0, -12(%rbp)
	movl $1432778632, -8(%rbp)
	movl $1432778632, %eax
	shll $8, %eax
	movl $0, %ecx
	shrq $24, %rcx
	movl %eax, %edi
	orl %ecx, %edi
	callq _px
	leave
	ret
/* end function f */

