.text
.globl lt
lt:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	ucomisd %xmm0, %xmm1
	seta %al
	movzbl %al, %eax
	leave
	ret
.type lt, @function
.size lt, .-lt
/* end function lt */

.text
.globl le
le:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	ucomisd %xmm0, %xmm1
	setae %al
	movzbl %al, %eax
	leave
	ret
.type le, @function
.size le, .-le
/* end function le */

.text
.globl gt
gt:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	ucomisd %xmm1, %xmm0
	seta %al
	movzbl %al, %eax
	leave
	ret
.type gt, @function
.size gt, .-gt
/* end function gt */

.text
.globl ge
ge:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	ucomisd %xmm1, %xmm0
	setae %al
	movzbl %al, %eax
	leave
	ret
.type ge, @function
.size ge, .-ge
/* end function ge */

.text
.globl eq1
eq1:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	ucomisd %xmm1, %xmm0
	setz %al
	movzbl %al, %eax
	setnp %cl
	movzbl %cl, %ecx
	andl %ecx, %eax
	leave
	ret
.type eq1, @function
.size eq1, .-eq1
/* end function eq1 */

.text
.globl eq2
eq2:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	ucomisd %xmm1, %xmm0
	setz %al
	movzbl %al, %eax
	setnp %cl
	movzbl %cl, %ecx
	andl %ecx, %eax
	jnz .Lbb12
	movl $0, %eax
	jmp .Lbb13
.Lbb12:
	movl $1, %eax
.Lbb13:
	leave
	ret
.type eq2, @function
.size eq2, .-eq2
/* end function eq2 */

.text
.globl eq3
eq3:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	ucomisd %xmm1, %xmm0
	setz %al
	movzbl %al, %eax
	setnp %cl
	movzbl %cl, %ecx
	andl %ecx, %eax
	jnz .Lbb16
	movl $0, %eax
.Lbb16:
	leave
	ret
.type eq3, @function
.size eq3, .-eq3
/* end function eq3 */

.text
.globl ne1
ne1:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	ucomisd %xmm1, %xmm0
	setnz %al
	movzbl %al, %eax
	setp %cl
	movzbl %cl, %ecx
	orl %ecx, %eax
	leave
	ret
.type ne1, @function
.size ne1, .-ne1
/* end function ne1 */

.text
.globl ne2
ne2:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	ucomisd %xmm1, %xmm0
	setnz %al
	movzbl %al, %eax
	setp %cl
	movzbl %cl, %ecx
	orl %ecx, %eax
	jnz .Lbb21
	movl $0, %eax
	jmp .Lbb22
.Lbb21:
	movl $1, %eax
.Lbb22:
	leave
	ret
.type ne2, @function
.size ne2, .-ne2
/* end function ne2 */

.text
.globl ne3
ne3:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	ucomisd %xmm1, %xmm0
	setnz %al
	movzbl %al, %eax
	setp %cl
	movzbl %cl, %ecx
	orl %ecx, %eax
	jnz .Lbb25
	movl $0, %eax
.Lbb25:
	leave
	ret
.type ne3, @function
.size ne3, .-ne3
/* end function ne3 */

.text
.globl o
o:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	ucomisd %xmm1, %xmm0
	setnp %al
	movzbl %al, %eax
	leave
	ret
.type o, @function
.size o, .-o
/* end function o */

.text
.globl uo
uo:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	ucomisd %xmm1, %xmm0
	setp %al
	movzbl %al, %eax
	leave
	ret
.type uo, @function
.size uo, .-uo
/* end function uo */

.section .note.GNU-stack,"",@progbits
