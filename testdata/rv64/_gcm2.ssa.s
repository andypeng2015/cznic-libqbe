.text
.balign 16
gcm_test:
	sd fp, -16(sp)
	sd ra, -8(sp)
	add fp, sp, -16
	add sp, sp, -16
	addw t1, a0, 1
	li t0, 0
.L1:
	addw t0, t0, t1
	slt t2, t0, 10
	bnez t2, .L1
	li t1, 2
	mulw a0, t0, t1
	add sp, fp, 16
	ld ra, 8(fp)
	ld fp, 0(fp)
	ret
.type gcm_test, @function
.size gcm_test, .-gcm_test
/* end function gcm_test */

.text
.balign 16
gcm_test2:
	sd fp, -16(sp)
	sd ra, -8(sp)
	add fp, sp, -16
	add sp, sp, -16
	li t2, 0
	li t1, 1
	li t0, 0
	mv t6, t2
	mv t2, t1
	mv t1, t6
.L6:
	beqz a0, .L10
	beqz t2, .L9
	addw t0, t0, 1
.L9:
	addw t1, t1, t0
	li t2, 0
	j .L6
.L10:
	add sp, fp, 16
	ld ra, 8(fp)
	ld fp, 0(fp)
	ret
.type gcm_test2, @function
.size gcm_test2, .-gcm_test2
/* end function gcm_test2 */

.section .note.GNU-stack,"",@progbits
