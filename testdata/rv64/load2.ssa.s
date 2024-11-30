.text
.globl f
f:
	sd fp, -16(sp)
	sd ra, -8(sp)
	add fp, sp, -16
	add sp, sp, -48
	sd s1, 0(sp)
	add t1, fp, -12
	li t0, 4
	add s1, t0, t1
	li t0, 1432778632
	sw t0, -12(fp)
	li t0, 1432778632
	sllw t0, t0, 8
	li t1, 65280
	and t0, t0, t1
	li t2, -65281
	li t1, 287454020
	and t1, t1, t2
	or a0, t0, t1
	call px
	li t0, 1432778632
	sw t0, -12(fp)
	li t0, 1432778632
	sllw t0, t0, 8
	li t1, 16776960
	and t0, t0, t1
	li t2, -16776961
	li t1, 287454020
	and t1, t1, t2
	or a0, t0, t1
	call px
	li t0, 1432778632
	sw t0, -12(fp)
	li t0, 1432778632
	sllw t0, t0, 8
	li t1, 287454020
	and t1, t1, 255
	or a0, t0, t1
	call px
	li t0, 1432778632
	sw t0, -12(fp)
	li t0, 1432778632
	srlw t0, t0, 16
	li t1, 65535
	and t0, t0, t1
	li t2, -65536
	li t1, 287454020
	and t1, t1, t2
	or a0, t0, t1
	call px
	li t0, 0
	sw t0, -12(fp)
	li t0, 1432778632
	sw t0, 0(s1)
	li t0, 1432778632
	sllw t0, t0, 8
	li t1, 0
	srl t1, t1, 24
	sext.w t1, t1
	or a0, t0, t1
	call px
	ld s1, 0(sp)
	add sp, fp, 16
	ld ra, 8(fp)
	ld fp, 0(fp)
	ret
.type f, @function
.size f, .-f
/* end function f */

.section .note.GNU-stack,"",@progbits
