.text
.balign 16
.globl main
main:
	sd fp, -16(sp)
	sd ra, -8(sp)
	add fp, sp, -16
	add sp, sp, -16
	li t2, 5
	li t1, 11
	li t0, 12
	mv t3, t2
	mv t6, t1
	mv t1, t0
	mv t0, t6
.L2:
	xor t2, t3, 201
	snez t2, t2
	beqz t2, .L17
	li t2, 2
	remw t2, t1, t2
	xor t2, t2, 0
	snez t2, t2
	li t4, 3
	mv t6, t0
	mv t0, t4
	mv t4, t6
	mv t6, t1
	mv t1, t0
	mv t0, t6
.L5:
	slt t5, t1, t0
	beqz t5, .L11
	remw t5, t0, t1
	xor t5, t5, 0
	seqz t5, t5
	bnez t5, .L8
	addw t1, t1, 2
	j .L5
.L8:
	mv t1, t0
	mv t0, t4
	mv t4, t0
	li t0, 0
	mv t2, t0
	j .L12
.L11:
	mv t1, t0
.L12:
	bnez t2, .L14
	mv t0, t4
	j .L16
.L14:
	addw t3, t3, 1
	mv t0, t1
.L16:
	addw t1, t1, 1
	j .L2
.L17:
	xor t0, t0, 1229
	snez t0, t0
	bnez t0, .L19
	li a0, 0
	j .L20
.L19:
	li a0, 1
.L20:
	add sp, fp, 16
	ld ra, 8(fp)
	ld fp, 0(fp)
	ret
.type main, @function
.size main, .-main
/* end function main */

.section .note.GNU-stack,"",@progbits
