.text
.globl _lt
_lt:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	ucomisd %xmm0, %xmm1
	seta %al
	movzbl %al, %eax
	leave
	ret
/* end function lt */

.text
.globl _le
_le:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	ucomisd %xmm0, %xmm1
	setae %al
	movzbl %al, %eax
	leave
	ret
/* end function le */

.text
.globl _gt
_gt:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	ucomisd %xmm1, %xmm0
	seta %al
	movzbl %al, %eax
	leave
	ret
/* end function gt */

.text
.globl _ge
_ge:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	ucomisd %xmm1, %xmm0
	setae %al
	movzbl %al, %eax
	leave
	ret
/* end function ge */

.text
.globl _eq1
_eq1:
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
/* end function eq1 */

.text
.globl _eq2
_eq2:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	ucomisd %xmm1, %xmm0
	setz %al
	movzbl %al, %eax
	setnp %cl
	movzbl %cl, %ecx
	andl %ecx, %eax
	jnz Lbb12
	movl $0, %eax
	jmp Lbb13
Lbb12:
	movl $1, %eax
Lbb13:
	leave
	ret
/* end function eq2 */

.text
.globl _eq3
_eq3:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	ucomisd %xmm1, %xmm0
	setz %al
	movzbl %al, %eax
	setnp %cl
	movzbl %cl, %ecx
	andl %ecx, %eax
	jnz Lbb16
	movl $0, %eax
Lbb16:
	leave
	ret
/* end function eq3 */

.text
.globl _ne1
_ne1:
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
/* end function ne1 */

.text
.globl _ne2
_ne2:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	ucomisd %xmm1, %xmm0
	setnz %al
	movzbl %al, %eax
	setp %cl
	movzbl %cl, %ecx
	orl %ecx, %eax
	jnz Lbb21
	movl $0, %eax
	jmp Lbb22
Lbb21:
	movl $1, %eax
Lbb22:
	leave
	ret
/* end function ne2 */

.text
.globl _ne3
_ne3:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	ucomisd %xmm1, %xmm0
	setnz %al
	movzbl %al, %eax
	setp %cl
	movzbl %cl, %ecx
	orl %ecx, %eax
	jnz Lbb25
	movl $0, %eax
Lbb25:
	leave
	ret
/* end function ne3 */

.text
.globl _o
_o:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	ucomisd %xmm1, %xmm0
	setnp %al
	movzbl %al, %eax
	leave
	ret
/* end function o */

.text
.globl _uo
_uo:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	ucomisd %xmm1, %xmm0
	setp %al
	movzbl %al, %eax
	leave
	ret
/* end function uo */

