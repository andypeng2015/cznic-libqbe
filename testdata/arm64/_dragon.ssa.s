.text
dragon:
	stp	x29, x30, [sp, -16]!
	mov	x29, sp
.L1:
	b	.L1
.type dragon, @function
.size dragon, .-dragon
/* end function dragon */

.section .note.GNU-stack,"",@progbits
