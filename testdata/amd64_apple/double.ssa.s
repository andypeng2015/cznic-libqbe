.text
.globl _test
_test:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	movsd "Lfp1"(%rip), %xmm0
	addsd "Lfp2"(%rip), %xmm0
	subsd "Lfp0"(%rip), %xmm0
	movl $0, %eax
Lbb2:
	addsd %xmm0, %xmm0
	addl $1, %eax
	movsd "Lfp3"(%rip), %xmm1
	ucomisd %xmm0, %xmm1
	jae Lbb2
	movl %eax, _a(%rip)
	leave
	ret
/* end function test */

/* floating point constants */
.section __TEXT,__literal8,8byte_literals
.p2align 3
Lfp0:
	.int 858993459
	.int 1070805811 /* 0.300000 */

.section __TEXT,__literal8,8byte_literals
.p2align 3
Lfp1:
	.int -1717986918
	.int 1070176665 /* 0.200000 */

.section __TEXT,__literal8,8byte_literals
.p2align 3
Lfp2:
	.int -1717986918
	.int 1069128089 /* 0.100000 */

.section __TEXT,__literal8,8byte_literals
.p2align 3
Lfp3:
	.int 0
	.int 1072693248 /* 1.000000 */

