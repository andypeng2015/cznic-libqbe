.text
.balign 16
.globl test
test:
	hint	#34
	stp	x29, x30, [sp, -16]!
	mov	x29, sp
	mov	x0, #-1988
.L2:
	mov	x1, x0
	mov	x0, #1
	add	x0, x1, x0
	mov	x2, #1
	add	x1, x1, x2
	cmp	x1, #1991
	blt	.L2
	ldp	x29, x30, [sp], 16
	ret
.type test, @function
.size test, .-test
/* end function test */

.section .note.GNU-stack,"",@progbits
