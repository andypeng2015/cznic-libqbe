.text
.globl f1
f1:
	hint	#34
	stp	x29, x30, [sp, -16]!
	mov	x29, sp
	mov	w1, #31
	mov	w0, #-2147483648
	asr	w0, w0, w1
	ldp	x29, x30, [sp], 16
	ret
.type f1, @function
.size f1, .-f1
/* end function f1 */

.text
.globl f2
f2:
	hint	#34
	stp	x29, x30, [sp, -16]!
	mov	x29, sp
	mov	w1, #8
	mov	w0, #-256
	sdiv	w0, w0, w1
	ldp	x29, x30, [sp], 16
	ret
.type f2, @function
.size f2, .-f2
/* end function f2 */

.text
.globl f3
f3:
	hint	#34
	stp	x29, x30, [sp, -16]!
	mov	x29, sp
	mov	w1, #7
	mov	w0, #-12
	sdiv	w18, w0, w1
	msub	w0, w18, w1, w0
	ldp	x29, x30, [sp], 16
	ret
.type f3, @function
.size f3, .-f3
/* end function f3 */

.text
.globl f4
f4:
	hint	#34
	stp	x29, x30, [sp, -16]!
	mov	x29, sp
	mov	w1, #1
	mov	w0, #0
	lsr	w0, w0, w1
	ldp	x29, x30, [sp], 16
	ret
.type f4, @function
.size f4, .-f4
/* end function f4 */

.text
.globl f5
f5:
	hint	#34
	stp	x29, x30, [sp, -16]!
	mov	x29, sp
	mov	w1, #1
	mov	w0, #1
	udiv	w0, w0, w1
	ldp	x29, x30, [sp], 16
	ret
.type f5, @function
.size f5, .-f5
/* end function f5 */

.text
.globl f6
f6:
	hint	#34
	stp	x29, x30, [sp, -16]!
	mov	x29, sp
	mov	w1, #7
	mov	w0, #0
	udiv	w18, w0, w1
	msub	w0, w18, w1, w0
	ldp	x29, x30, [sp], 16
	ret
.type f6, @function
.size f6, .-f6
/* end function f6 */

.section .note.GNU-stack,"",@progbits
