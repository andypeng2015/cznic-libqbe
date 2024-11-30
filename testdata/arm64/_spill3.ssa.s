.text
test:
	hint	#34
	stp	x29, x30, [sp, -16]!
	mov	x29, sp
	adrp	x0, a
	add	x0, x0, #:lo12:a
	ldr	w0, [x0]
	mov	w4, #0
	mov	w2, #0
	mov	w1, #0
.L2:
	mov	w3, w2
	mov	w2, w1
	add	w1, w1, w3
	add	w2, w2, w4
	add	w3, w4, w3
	cmp	w0, w0
	bgt	.L4
	mov	w4, w3
	b	.L2
.L4:
	ldp	x29, x30, [sp], 16
	ret
.type test, @function
.size test, .-test
/* end function test */

.section .note.GNU-stack,"",@progbits
