.text
.globl _slt
_slt:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cmpl %esi, %edi
	setl %al
	movzbl %al, %eax
	leave
	ret
/* end function slt */

.text
.globl _sle
_sle:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cmpl %esi, %edi
	setle %al
	movzbl %al, %eax
	leave
	ret
/* end function sle */

.text
.globl _sgt
_sgt:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cmpl %esi, %edi
	setg %al
	movzbl %al, %eax
	leave
	ret
/* end function sgt */

.text
.globl _sge
_sge:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cmpl %esi, %edi
	setge %al
	movzbl %al, %eax
	leave
	ret
/* end function sge */

.text
.globl _ult
_ult:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cmpl %esi, %edi
	setb %al
	movzbl %al, %eax
	leave
	ret
/* end function ult */

.text
.globl _ule
_ule:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cmpl %esi, %edi
	setbe %al
	movzbl %al, %eax
	leave
	ret
/* end function ule */

.text
.globl _ugt
_ugt:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cmpl %esi, %edi
	seta %al
	movzbl %al, %eax
	leave
	ret
/* end function ugt */

.text
.globl _uge
_uge:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cmpl %esi, %edi
	setae %al
	movzbl %al, %eax
	leave
	ret
/* end function uge */

.text
.globl _eq
_eq:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cmpl %esi, %edi
	setz %al
	movzbl %al, %eax
	leave
	ret
/* end function eq */

.text
.globl _ne
_ne:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cmpl %esi, %edi
	setnz %al
	movzbl %al, %eax
	leave
	ret
/* end function ne */

