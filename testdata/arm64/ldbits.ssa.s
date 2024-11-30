.text
.globl tests
tests:
	hint	#34
	stp	x29, x30, [sp, -16]!
	mov	x29, sp
	adrp	x1, a
	add	x1, x1, #:lo12:a
	mov	w0, #1
	str	w0, [x1]
	mov	w1, #16
	mov	w0, #255
	lsl	w0, w0, w1
	mov	w2, #48
	mov	x1, #17185
	movk	x1, #0x8765, lsl #16
	movk	x1, #0x5678, lsl #32
	movk	x1, #0x1234, lsl #48
	lsr	x1, x1, x2
	orr	w2, w0, w1
	mov	w0, #4660
	movk	w0, #0xff, lsl #16
	cmp	w2, w0
	bne	.L5
	adrp	x1, a
	add	x1, x1, #:lo12:a
	mov	w0, #2
	str	w0, [x1]
	mov	w1, #24
	mov	w0, #17185
	movk	w0, #0x8765, lsl #16
	lsr	w0, w0, w1
	uxtb	w1, w0
	cmp	w1, #135
	bne	.L5
	adrp	x3, a
	add	x3, x3, #:lo12:a
	mov	w0, #3
	str	w0, [x3]
	mov	w3, #40
	mov	x0, #52445
	movk	x0, #0xaabb, lsl #16
	lsl	x0, x0, x3
	mov	w1, w1
	mov	x3, #255
	and	x1, x1, x3
	mov	w2, w2
	mov	w3, #24
	lsl	x2, x2, x3
	mov	x3, #1099494850560
	and	x2, x2, x3
	mov	w4, #24
	mov	x3, #17185
	movk	x3, #0x8765, lsl #16
	movk	x3, #0x5678, lsl #32
	movk	x3, #0x1234, lsl #48
	lsr	x3, x3, x4
	mov	x4, #16776960
	and	x3, x3, x4
	orr	x2, x2, x3
	orr	x1, x1, x2
	orr	x0, x0, x1
	mov	x1, #30855
	movk	x1, #0x3456, lsl #16
	movk	x1, #0xdd12, lsl #32
	movk	x1, #0xbbcc, lsl #48
	cmp	x0, x1
	bne	.L5
	adrp	x1, a
	add	x1, x1, #:lo12:a
	mov	w0, #0
	str	w0, [x1]
.L5:
	ldp	x29, x30, [sp], 16
	ret
.type tests, @function
.size tests, .-tests
/* end function tests */

.section .note.GNU-stack,"",@progbits
