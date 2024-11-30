.text
.globl slt
slt:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cmpl %esi, %edi
	setl %al
	movzbl %al, %eax
	leave
	ret
.type slt, @function
.size slt, .-slt
/* end function slt */

.text
.globl sle
sle:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cmpl %esi, %edi
	setle %al
	movzbl %al, %eax
	leave
	ret
.type sle, @function
.size sle, .-sle
/* end function sle */

.text
.globl sgt
sgt:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cmpl %esi, %edi
	setg %al
	movzbl %al, %eax
	leave
	ret
.type sgt, @function
.size sgt, .-sgt
/* end function sgt */

.text
.globl sge
sge:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cmpl %esi, %edi
	setge %al
	movzbl %al, %eax
	leave
	ret
.type sge, @function
.size sge, .-sge
/* end function sge */

.text
.globl ult
ult:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cmpl %esi, %edi
	setb %al
	movzbl %al, %eax
	leave
	ret
.type ult, @function
.size ult, .-ult
/* end function ult */

.text
.globl ule
ule:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cmpl %esi, %edi
	setbe %al
	movzbl %al, %eax
	leave
	ret
.type ule, @function
.size ule, .-ule
/* end function ule */

.text
.globl ugt
ugt:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cmpl %esi, %edi
	seta %al
	movzbl %al, %eax
	leave
	ret
.type ugt, @function
.size ugt, .-ugt
/* end function ugt */

.text
.globl uge
uge:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cmpl %esi, %edi
	setae %al
	movzbl %al, %eax
	leave
	ret
.type uge, @function
.size uge, .-uge
/* end function uge */

.text
.globl eq
eq:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cmpl %esi, %edi
	setz %al
	movzbl %al, %eax
	leave
	ret
.type eq, @function
.size eq, .-eq
/* end function eq */

.text
.globl ne
ne:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	cmpl %esi, %edi
	setnz %al
	movzbl %al, %eax
	leave
	ret
.type ne, @function
.size ne, .-ne
/* end function ne */

.section .note.GNU-stack,"",@progbits
