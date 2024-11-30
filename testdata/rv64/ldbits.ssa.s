.text
.globl tests
tests:
	sd fp, -16(sp)
	sd ra, -8(sp)
	add fp, sp, -16
	add sp, sp, -16
	li t0, 1
	sw t0, a, t6
	li t0, 255
	sllw t0, t0, 16
	li t1, 1311768467139281697
	srl t1, t1, 48
	sext.w t1, t1
	or t2, t0, t1
	li t0, 16716340
	xor t0, t2, t0
	snez t0, t0
	bnez t0, .L5
	li t0, 2
	sw t0, a, t6
	li t0, -2023406815
	srlw t0, t0, 24
	zext.b t1, t0
	xor t0, t1, 135
	snez t0, t0
	bnez t0, .L5
	li t0, 3
	sw t0, a, t6
	li t0, 2864434397
	sll t0, t0, 40
	zext.w t1, t1
	and t1, t1, 255
	zext.w t2, t2
	sll t2, t2, 24
	li t3, 1099494850560
	and t2, t2, t3
	li t3, 1311768467139281697
	srl t3, t3, 24
	li t4, 16776960
	and t3, t3, t4
	or t2, t2, t3
	or t1, t1, t2
	or t0, t0, t1
	li t1, -4914310023110821753
	xor t0, t0, t1
	snez t0, t0
	bnez t0, .L5
	li t0, 0
	sw t0, a, t6
.L5:
	add sp, fp, 16
	ld ra, 8(fp)
	ld fp, 0(fp)
	ret
.type tests, @function
.size tests, .-tests
/* end function tests */

.section .note.GNU-stack,"",@progbits
