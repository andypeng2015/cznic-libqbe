.text
test:
	sd fp, -16(sp)
	sd ra, -8(sp)
	add fp, sp, -16
	add sp, sp, -16
	lw t0, a
	li t3, 0
	li t2, 0
	li t1, 0
	mv t4, t3
.L2:
	mv t3, t2
	mv t2, t1
	addw t1, t1, t3
	addw t2, t2, t4
	addw t3, t4, t3
	slt t4, t0, t0
	xor t4, t4, 1
	beqz t4, .L4
	mv t4, t3
	j .L2
.L4:
	add sp, fp, 16
	ld ra, 8(fp)
	ld fp, 0(fp)
	ret
.type test, @function
.size test, .-test
/* end function test */

.section .note.GNU-stack,"",@progbits
