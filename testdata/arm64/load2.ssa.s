.text
.globl f
f:
	hint	#34
	stp	x29, x30, [sp, -48]!
	mov	x29, sp
	str	x19, [x29, 40]
	add	x1, x29, #20
	mov	x0, #4
	add	x19, x0, x1
	add	x1, x29, #20
	mov	w0, #30600
	movk	w0, #0x5566, lsl #16
	str	w0, [x1]
	mov	w1, #8
	mov	w0, #30600
	movk	w0, #0x5566, lsl #16
	lsl	w0, w0, w1
	mov	w1, #65280
	and	w0, w0, w1
	mov	w2, #-65281
	mov	w1, #13124
	movk	w1, #0x1122, lsl #16
	and	w1, w1, w2
	orr	w0, w0, w1
	bl	px
	add	x1, x29, #20
	mov	w0, #30600
	movk	w0, #0x5566, lsl #16
	str	w0, [x1]
	mov	w1, #8
	mov	w0, #30600
	movk	w0, #0x5566, lsl #16
	lsl	w0, w0, w1
	mov	w1, #16776960
	and	w0, w0, w1
	mov	w2, #-16776961
	mov	w1, #13124
	movk	w1, #0x1122, lsl #16
	and	w1, w1, w2
	orr	w0, w0, w1
	bl	px
	add	x1, x29, #20
	mov	w0, #30600
	movk	w0, #0x5566, lsl #16
	str	w0, [x1]
	mov	w1, #8
	mov	w0, #30600
	movk	w0, #0x5566, lsl #16
	lsl	w0, w0, w1
	mov	w2, #255
	mov	w1, #13124
	movk	w1, #0x1122, lsl #16
	and	w1, w1, w2
	orr	w0, w0, w1
	bl	px
	add	x1, x29, #20
	mov	w0, #30600
	movk	w0, #0x5566, lsl #16
	str	w0, [x1]
	mov	w1, #16
	mov	w0, #30600
	movk	w0, #0x5566, lsl #16
	lsr	w0, w0, w1
	mov	w1, #65535
	and	w0, w0, w1
	mov	w2, #-65536
	mov	w1, #13124
	movk	w1, #0x1122, lsl #16
	and	w1, w1, w2
	orr	w0, w0, w1
	bl	px
	add	x1, x29, #20
	mov	w0, #0
	str	w0, [x1]
	mov	w0, #30600
	movk	w0, #0x5566, lsl #16
	str	w0, [x19]
	mov	w1, #8
	mov	w0, #30600
	movk	w0, #0x5566, lsl #16
	lsl	w0, w0, w1
	mov	w2, #24
	mov	x1, #0
	lsr	x1, x1, x2
	orr	w0, w0, w1
	bl	px
	ldr	x19, [x29, 40]
	ldp	x29, x30, [sp], 48
	ret
.type f, @function
.size f, .-f
/* end function f */

.section .note.GNU-stack,"",@progbits
