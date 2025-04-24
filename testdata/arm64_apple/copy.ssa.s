.text
.balign 4
.globl _f
_f:
	hint	#34
	stp	x29, x30, [sp, -16]!
	mov	x29, sp
	adrp	x0, _a@page
	add	x0, x0, _a@pageoff
	ldrsb	w0, [x0]
	sxtb	x0, w0
	cmn	x0, #1
	cset	w0, eq
	ldp	x29, x30, [sp], 16
	ret
/* end function f */

