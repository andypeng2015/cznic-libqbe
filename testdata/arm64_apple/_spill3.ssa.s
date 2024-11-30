.text
.balign 4
_test:
	hint	#34
	stp	x29, x30, [sp, -16]!
	mov	x29, sp
	adrp	x0, _a@page
	add	x0, x0, _a@pageoff
	ldr	w0, [x0]
	mov	w4, #0
	mov	w2, #0
	mov	w1, #0
L2:
	mov	w3, w2
	mov	w2, w1
	add	w1, w1, w3
	add	w2, w2, w4
	add	w3, w4, w3
	cmp	w0, w0
	bgt	L4
	mov	w4, w3
	b	L2
L4:
	ldp	x29, x30, [sp], 16
	ret
/* end function test */

