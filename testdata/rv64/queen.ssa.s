.text
.balign 16
.globl chk
chk:
	sd fp, -16(sp)
	sd ra, -8(sp)
	add fp, sp, -16
	add sp, sp, -32
	sd s1, 0(sp)
	sext.w t0, a0
	li t1, 8
	mul t2, t0, t1
	sext.w t0, a1
	li t1, 4
	mul t3, t0, t1
	li t1, 0
	li t0, 0
.L1:
	lw a6, glo1
	slt t4, t1, a6
	beqz t4, .L11
	ld t5, glo3
	add t4, t5, t2
	ld a2, 0(t4)
	sext.w t4, t1
	li a3, 4
	mul a3, t4, a3
	add a2, a2, a3
	lw a2, 0(a2)
	addw t0, a2, t0
	li a2, 8
	mul t4, t4, a2
	add t4, t5, t4
	ld t4, 0(t4)
	add t4, t4, t3
	lw t4, 0(t4)
	addw t0, t0, t4
	addw t4, a0, t1
	addw a5, a1, t1
	slt a2, t4, a6
	slt a3, a5, a6
	and a2, a2, a3
	sext.w a3, t4
	li a4, 8
	mul a3, a3, a4
	add a3, t5, a3
	sext.w a4, a5
	li a7, 4
	mul a4, a4, a7
	beqz a2, .L4
	ld a2, 0(a3)
	add a2, a2, a4
	lw a2, 0(a2)
	addw t0, t0, a2
.L4:
	subw a2, a1, t1
	slt t4, t4, a6
	slt a7, a2, 0
	xor a7, a7, 1
	and a7, t4, a7
	sext.w t4, a2
	li s1, 4
	mul t4, t4, s1
	beqz a7, .L6
	ld a3, 0(a3)
	add a3, a3, t4
	lw a3, 0(a3)
	addw t0, a3, t0
.L6:
	subw a3, a0, t1
	slt a5, a5, a6
	slt a6, a3, 0
	xor a6, a6, 1
	and a5, a5, a6
	sext.w a6, a3
	li a7, 8
	mul a6, a6, a7
	add t5, t5, a6
	beqz a5, .L8
	ld a5, 0(t5)
	add a4, a4, a5
	lw a4, 0(a4)
	addw t0, a4, t0
.L8:
	slt a2, a2, 0
	xor a2, a2, 1
	slt a3, a3, 0
	xor a3, a3, 1
	and a2, a2, a3
	beqz a2, .L10
	ld t5, 0(t5)
	add t4, t4, t5
	lw t4, 0(t4)
	addw t0, t4, t0
.L10:
	addw t1, t1, 1
	j .L1
.L11:
	mv a0, t0
	ld s1, 0(sp)
	add sp, fp, 16
	ld ra, 8(fp)
	ld fp, 0(fp)
	ret
.type chk, @function
.size chk, .-chk
/* end function chk */

.text
.balign 16
.globl go
go:
	sd fp, -16(sp)
	sd ra, -8(sp)
	add fp, sp, -16
	add sp, sp, -64
	sd s1, 0(sp)
	sd s2, 8(sp)
	sd s3, 16(sp)
	sd s4, 24(sp)
	sd s5, 32(sp)
	lw t0, glo1
	xor t0, a0, t0
	seqz t0, t0
	bnez t0, .L21
	sext.w t0, a0
	li t1, 4
	mul s1, t0, t1
	addw s3, a0, 1
	li t0, 0
	mv s2, t0
.L16:
	lw t0, glo1
	slt t0, s2, t0
	beqz t0, .L20
	mv a1, a0
	mv s4, a0
	mv a0, s2
	call chk
	mv t0, a0
	mv a0, s4
	xor t0, t0, 0
	seqz t0, t0
	beqz t0, .L19
	ld t0, glo3
	sext.w t1, s2
	li t2, 8
	mul s4, t1, t2
	add t0, t0, s4
	ld t0, 0(t0)
	add t1, t0, s1
	lw t0, 0(t1)
	addw t0, t0, 1
	sw t0, 0(t1)
	mv s5, a0
	mv a0, s3
	call go
	mv a0, s5
	ld t0, glo3
	add t0, s4, t0
	ld t0, 0(t0)
	add t1, s1, t0
	lw t0, 0(t1)
	li t2, 1
	subw t0, t0, t2
	sw t0, 0(t1)
.L19:
	addw s2, s2, 1
	j .L16
.L20:
	li a0, 0
	j .L22
.L21:
	lw t0, glo2
	addw t0, t0, 1
	sw t0, glo2, t6
	li a0, 0
.L22:
	ld s1, 0(sp)
	ld s2, 8(sp)
	ld s3, 16(sp)
	ld s4, 24(sp)
	ld s5, 32(sp)
	add sp, fp, 16
	ld ra, 8(fp)
	ld fp, 0(fp)
	ret
.type go, @function
.size go, .-go
/* end function go */

.text
.balign 16
.globl main
main:
	sd fp, -16(sp)
	sd ra, -8(sp)
	add fp, sp, -16
	add sp, sp, -32
	sd s1, 0(sp)
	li t0, 8
	sw t0, glo1, t6
	li a1, 8
	li a0, 8
	call calloc
	mv t0, a0
	sd t0, glo3, t6
	li t0, 0
	mv s1, t0
.L25:
	lw a0, glo1
	slt t0, s1, a0
	beqz t0, .L27
	li a1, 4
	call calloc
	mv t0, a0
	ld t1, glo3
	sext.w t2, s1
	li t3, 8
	mul t2, t2, t3
	add t1, t1, t2
	sd t0, 0(t1)
	addw s1, s1, 1
	j .L25
.L27:
	li a0, 0
	call go
	lw t0, glo2
	xor t0, t0, 92
	snez a0, t0
	ld s1, 0(sp)
	add sp, fp, 16
	ld ra, 8(fp)
	ld fp, 0(fp)
	ret
.type main, @function
.size main, .-main
/* end function main */

.data
.balign 8
glo1:
	.int 0
/* end data */

.data
.balign 8
glo2:
	.int 0
/* end data */

.data
.balign 8
glo3:
	.quad 0
/* end data */

.section .note.GNU-stack,"",@progbits
