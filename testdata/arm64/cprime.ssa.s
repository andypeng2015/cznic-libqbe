.text
.balign 16
.globl main
main:
	hint	#34
	stp	x29, x30, [sp, -16]!
	mov	x29, sp
	mov	w3, #5
	mov	w4, #11
	mov	w1, #12
.L2:
	mov	w0, w1
	cmp	w3, #201
	beq	.L15
	mov	w1, #2
	sdiv	w18, w0, w1
	msub	w1, w18, w1, w0
	cmp	w1, #0
	cset	w2, ne
	mov	w1, #3
.L5:
	cmp	w1, w0
	bge	.L9
	sdiv	w18, w0, w1
	msub	w5, w18, w1, w0
	cmp	w5, #0
	beq	.L8
	mov	w5, #2
	add	w1, w1, w5
	b	.L5
.L8:
	mov	w2, #0
.L9:
	cmp	w2, #0
	bne	.L11
	mov	w1, w0
	mov	w0, w4
	b	.L13
.L11:
	mov	w1, w0
	mov	w0, #1
	add	w3, w3, w0
	mov	w0, w1
.L13:
	mov	w2, #1
	add	w1, w1, w2
	mov	w4, w0
	b	.L2
.L15:
	cmp	w4, #1229
	bne	.L17
	mov	w0, #0
	b	.L18
.L17:
	mov	w0, #1
.L18:
	ldp	x29, x30, [sp], 16
	ret
.type main, @function
.size main, .-main
/* end function main */

.section .note.GNU-stack,"",@progbits
