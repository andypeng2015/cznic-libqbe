.text
.globl _f1
_f1:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $4294967295, %eax
	leave
	ret
/* end function f1 */

.text
.globl _f2
_f2:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $4294967264, %eax
	leave
	ret
/* end function f2 */

.text
.globl _f3
_f3:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $4294967291, %eax
	leave
	ret
/* end function f3 */

.text
.globl _f4
_f4:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $0, %eax
	leave
	ret
/* end function f4 */

.text
.globl _f5
_f5:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $1, %eax
	leave
	ret
/* end function f5 */

.text
.globl _f6
_f6:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movl $0, %eax
	leave
	ret
/* end function f6 */

