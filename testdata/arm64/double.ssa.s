.text
.globl test
test:
	hint	#34
	stp	x29, x30, [sp, -16]!
	mov	x29, sp
	adrp	x0, ".Lfp2"
	add	x0, x0, #:lo12:".Lfp2"
	ldr	d1, [x0]
	adrp	x0, ".Lfp1"
	add	x0, x0, #:lo12:".Lfp1"
	ldr	d0, [x0]
	fadd	d0, d0, d1
	adrp	x0, ".Lfp0"
	add	x0, x0, #:lo12:".Lfp0"
	ldr	d1, [x0]
	fsub	d0, d0, d1
	mov	w0, #0
.L2:
	fadd	d0, d0, d0
	mov	w1, #1
	add	w0, w0, w1
	adrp	x1, ".Lfp3"
	add	x1, x1, #:lo12:".Lfp3"
	ldr	d1, [x1]
	fcmpe	d0, d1
	bls	.L2
	adrp	x1, a
	add	x1, x1, #:lo12:a
	str	w0, [x1]
	ldp	x29, x30, [sp], 16
	ret
.type test, @function
.size test, .-test
/* end function test */

/* floating point constants */
.section .rodata
.p2align 3
.Lfp0:
	.int 858993459
	.int 1070805811 /* 0.300000 */

.section .rodata
.p2align 3
.Lfp1:
	.int -1717986918
	.int 1070176665 /* 0.200000 */

.section .rodata
.p2align 3
.Lfp2:
	.int -1717986918
	.int 1069128089 /* 0.100000 */

.section .rodata
.p2align 3
.Lfp3:
	.int 0
	.int 1072693248 /* 1.000000 */

.section .note.GNU-stack,"",@progbits
