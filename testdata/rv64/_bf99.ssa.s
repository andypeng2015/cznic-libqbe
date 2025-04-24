.text
.balign 16
.globl main
main:
	sd fp, -16(sp)
	sd ra, -8(sp)
	add fp, sp, -16
	li t6, 4128
	sub sp, sp, t6
	sd s1, 0(sp)
	sd s2, 8(sp)
	li a2, 4096
	li a1, 0
	li a0, -4096
	add a0, fp, a0
	call memset
	li t0, -4096
	add t0, fp, t0
	add t0, t0, 8
	ld t0, 0(t0)
	add t0, t0, 7
	li t1, -4096
	add t1, fp, t1
	add t1, t1, 8
	sd t0, 0(t1)
	li t0, -4096
	add t0, fp, t0
	add t2, t0, 16
	li t0, -4096
	add t0, fp, t0
	add t0, t0, 16
	ld t0, 0(t0)
	add t0, t0, 10
	li t1, -4096
	add t1, fp, t1
	add t1, t1, 16
	sd t0, 0(t1)
	mv t0, t2
.L2:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L4
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 5
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L2
.L4:
	mv t2, t0
	add t0, t1, 7
	sd t0, 0(t2)
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 10
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L7:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L9
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 5
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L7
.L9:
	mv t6, t0
	mv t0, t1
	mv t1, t6
	add t0, t0, 10
	sd t0, 0(t1)
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 9
	add t2, t1, 8
	sd t0, 0(t2)
	add t2, t1, 24
	add t0, t1, 24
	ld t0, 0(t0)
	add t0, t0, 8
	add t1, t1, 24
	sd t0, 0(t1)
	mv t0, t2
.L12:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L14
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 4
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L12
.L14:
	mv t2, t0
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 14
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L17:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L19
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 7
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L17
.L19:
	mv t6, t0
	mv t0, t1
	mv t1, t6
	add t0, t0, 1
	sd t0, 0(t1)
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 11
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L22:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L24
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 10
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L22
.L24:
	mv t2, t0
	add t0, t1, 2
	sd t0, 0(t2)
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 19
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L27:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L29
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 6
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L27
.L29:
	mv t6, t0
	mv t0, t1
	mv t1, t6
	add t0, t0, 2
	sd t0, 0(t1)
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 19
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L32:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L34
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 6
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L32
.L34:
	mv t2, t0
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 12
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L37:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L39
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 9
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L37
.L39:
	mv t6, t0
	mv t0, t1
	mv t1, t6
	add t0, t0, 1
	sd t0, 0(t1)
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 10
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L42:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L44
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 10
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L42
.L44:
	mv t2, t0
	add t0, t1, 1
	sd t0, 0(t2)
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 19
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L47:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L49
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 6
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L47
.L49:
	mv t1, t0
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 8
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L52:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L54
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 4
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L52
.L54:
	mv t2, t0
	add t0, t1, 1
	sd t0, 0(t2)
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 11
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L57:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L59
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 10
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L57
.L59:
	mv t6, t0
	mv t0, t1
	mv t1, t6
	add t0, t0, 2
	sd t0, 0(t1)
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 10
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L62:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L64
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 10
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L62
.L64:
	mv t2, t0
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 8
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L67:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L69
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 4
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L67
.L69:
	mv t1, t0
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 14
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L72:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L74
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 7
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L72
.L74:
	mv t2, t0
	add t0, t1, 1
	sd t0, 0(t2)
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 10
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L77:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L79
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 10
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L77
.L79:
	mv t6, t0
	mv t0, t1
	mv t1, t6
	add t0, t0, 1
	sd t0, 0(t1)
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 10
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L82:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L84
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 10
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L82
.L84:
	mv t2, t0
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 19
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L87:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L89
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 6
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L87
.L89:
	mv t1, t0
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 8
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L92:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L94
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 4
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L92
.L94:
	mv t2, t0
	add t0, t1, 1
	sd t0, 0(t2)
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 11
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L97:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L99
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 10
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L97
.L99:
	mv t1, t0
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 11
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L102:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L104
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 10
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L102
.L104:
	mv t2, t0
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 8
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L107:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L109
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 4
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L107
.L109:
	mv t6, t0
	mv t0, t1
	mv t1, t6
	add t0, t0, 2
	sd t0, 0(t1)
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 19
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L112:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L114
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 6
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L112
.L114:
	mv t2, t0
	add t0, t1, 4
	sd t0, 0(t2)
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 10
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L117:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L119
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 10
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L117
.L119:
	mv t6, t0
	mv t0, t1
	mv t1, t6
	add t0, t0, 1
	sd t0, 0(t1)
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 10
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L122:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L124
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 10
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L122
.L124:
	mv t2, t0
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 8
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L127:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L129
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 4
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L127
.L129:
	mv t6, t0
	mv t0, t1
	mv t1, t6
	add t0, t0, 2
	sd t0, 0(t1)
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 13
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L132:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L134
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 9
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L132
.L134:
	mv t2, t0
	add t0, t1, 1
	sd t0, 0(t2)
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 12
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L137:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L139
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 8
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L137
.L139:
	mv t1, t0
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 12
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L142:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L144
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 9
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L142
.L144:
	mv t2, t0
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 12
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L147:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L149
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 9
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L147
.L149:
	mv t1, t0
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 5
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L152:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L154
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 2
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L152
.L154:
	mv t2, t0
	add t0, t1, 2
	sd t0, 0(t2)
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 19
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L157:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L159
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 6
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L157
.L159:
	mv t6, t0
	mv t0, t1
	mv t1, t6
	add t0, t0, 1
	sd t0, 0(t1)
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 12
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L162:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L164
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 8
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L162
.L164:
	mv t2, t0
	add t0, t1, 3
	sd t0, 0(t2)
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 13
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L167:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L169
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 8
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L167
.L169:
	mv t6, t0
	mv t0, t1
	mv t1, t6
	add t0, t0, 1
	sd t0, 0(t1)
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 10
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L172:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L174
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 10
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L172
.L174:
	mv t2, t0
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 8
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L177:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L179
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 4
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L177
.L179:
	mv t6, t0
	mv t0, t1
	mv t1, t6
	add t0, t0, 1
	sd t0, 0(t1)
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 11
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L182:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L184
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 10
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L182
.L184:
	mv t2, t0
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 11
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L187:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L189
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 10
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L187
.L189:
	mv t6, t0
	mv t0, t1
	mv t1, t6
	add t0, t0, 1
	sd t0, 0(t1)
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 10
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L192:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L194
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 10
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L192
.L194:
	mv t2, t0
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 8
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L197:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L199
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 4
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L197
.L199:
	mv t1, t0
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 10
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L202:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L204
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 10
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L202
.L204:
	mv t2, t0
	add t0, t1, 1
	sd t0, 0(t2)
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 11
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L207:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L209
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 10
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L207
.L209:
	mv t6, t0
	mv t0, t1
	mv t1, t6
	add t0, t0, 2
	sd t0, 0(t1)
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 13
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L212:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L214
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 9
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L212
.L214:
	mv t2, t0
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 11
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L217:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L219
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 10
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L217
.L219:
	mv t1, t0
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 8
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L222:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L224
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 4
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L222
.L224:
	mv t2, t0
	add t0, t1, 1
	sd t0, 0(t2)
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 12
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L227:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L229
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 8
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L227
.L229:
	mv t1, t0
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 11
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L232:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L234
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 10
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L232
.L234:
	mv t2, t0
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 10
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L237:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L239
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 10
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L237
.L239:
	mv t1, t0
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 8
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L242:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L244
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 4
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L242
.L244:
	mv t2, t0
	add t0, t1, 2
	sd t0, 0(t2)
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 11
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L247:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L249
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 10
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L247
.L249:
	mv t6, t0
	mv t0, t1
	mv t1, t6
	add t0, t0, 1
	sd t0, 0(t1)
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 12
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L252:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L254
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 8
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L252
.L254:
	mv t2, t0
	add t0, t1, 1
	sd t0, 0(t2)
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 19
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L257:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L259
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 6
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L257
.L259:
	mv t6, t0
	mv t0, t1
	mv t1, t6
	add t0, t0, 1
	sd t0, 0(t1)
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 19
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L262:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L264
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 6
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L262
.L264:
	mv t2, t0
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 8
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L267:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L269
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 4
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L267
.L269:
	mv t6, t0
	mv t0, t1
	mv t1, t6
	add t0, t0, 1
	sd t0, 0(t1)
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 13
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L272:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L274
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 8
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L272
.L274:
	mv t2, t0
	add t0, t1, 2
	sd t0, 0(t2)
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 19
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L277:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L279
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 6
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L277
.L279:
	mv t1, t0
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 8
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L282:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L284
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 4
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L282
.L284:
	mv t2, t0
	add t0, t1, 1
	sd t0, 0(t2)
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 12
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L287:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L289
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 8
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L287
.L289:
	mv t1, t0
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 19
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L292:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L294
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 6
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L292
.L294:
	mv t2, t0
	add t0, t1, 1
	sd t0, 0(t2)
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 11
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L297:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L299
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 10
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L297
.L299:
	mv t1, t0
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 13
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L302:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L304
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 9
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L302
.L304:
	mv t2, t0
	add t1, t2, 8
	add t0, t2, 8
	ld t0, 0(t0)
	add t0, t0, 11
	add t2, t2, 8
	sd t0, 0(t2)
	mv t0, t1
.L307:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L309
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 10
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L307
.L309:
	mv t1, t0
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 10
	add t1, t1, 8
	sd t0, 0(t1)
	mv t0, t2
.L312:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L314
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 10
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L312
.L314:
	mv t2, t0
	add t0, t2, 8
	add t1, t2, 8
	ld t1, 0(t1)
	add t1, t1, 5
	add t2, t2, 8
	sd t1, 0(t2)
.L316:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L318
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 2
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	j .L316
.L318:
	add t1, t1, 13
	sd t1, 0(t0)
.L319:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L321
	add t0, t0, -8
	j .L319
.L321:
	add t1, t0, 32
	mv t0, t1
.L323:
	ld t1, 0(t0)
	add s1, t0, -8
	sext.w t2, t1
	beqz t2, .L356
.L324:
	ld t0, 0(s1)
	sext.w t1, t0
	beqz t1, .L344
.L325:
	ld t0, 0(s1)
	sext.w t0, t0
	beqz t0, .L327
	add s1, s1, 8
	j .L325
.L327:
	mv s2, s1
	add s1, s1, -16
	add t0, s2, -16
	ld a0, 0(t0)
	call putchar
	add t0, s2, -16
	ld a0, 0(t0)
	call putchar
.L328:
	ld t0, 0(s1)
	sext.w t0, t0
	beqz t0, .L330
	add s1, s1, -8
	j .L328
.L330:
	add t0, s1, 8
	ld a0, 0(t0)
	call putchar
	add t0, s1, 16
	ld a0, 0(t0)
	call putchar
	add t0, s1, 40
	ld a0, 0(t0)
	call putchar
	add t0, s1, 48
	ld a0, 0(t0)
	call putchar
	add t0, s1, 56
	ld a0, 0(t0)
	call putchar
	add t0, s1, 64
	ld a0, 0(t0)
	call putchar
	add t0, s1, 72
	ld a0, 0(t0)
	call putchar
	add t0, s1, 80
	ld a0, 0(t0)
	call putchar
	add t0, s1, 88
	ld a0, 0(t0)
	call putchar
	add t0, s1, 96
	ld a0, 0(t0)
	call putchar
	add t0, s1, 104
	ld a0, 0(t0)
	call putchar
	add t0, s1, 112
	ld a0, 0(t0)
	call putchar
	add t0, s1, 120
	ld a0, 0(t0)
	call putchar
	add t0, s1, 128
	ld a0, 0(t0)
	call putchar
	add t0, s1, 136
	ld a0, 0(t0)
	call putchar
	add t0, s1, 144
	ld a0, 0(t0)
	call putchar
	add t0, s1, 152
	ld a0, 0(t0)
	call putchar
	add t0, s1, 160
	ld a0, 0(t0)
	call putchar
	add t0, s1, 168
	ld a0, 0(t0)
	call putchar
	add t0, s1, 176
	ld a0, 0(t0)
	call putchar
	add t0, s1, 184
	ld a0, 0(t0)
	call putchar
	add t0, s1, 192
	ld a0, 0(t0)
	call putchar
	add t0, s1, 200
	ld a0, 0(t0)
	call putchar
	add t0, s1, 208
	ld a0, 0(t0)
	call putchar
	add t0, s1, 216
	ld a0, 0(t0)
	call putchar
	add t0, s1, 224
	ld a0, 0(t0)
	call putchar
	add t0, s1, 232
	ld a0, 0(t0)
	call putchar
	add t0, s1, 240
	ld a0, 0(t0)
	call putchar
	add t0, s1, 248
	ld a0, 0(t0)
	call putchar
	add t0, s1, 256
	ld a0, 0(t0)
	call putchar
	add s2, s1, 264
	add t0, s1, 264
	ld a0, 0(t0)
	call putchar
	mv s1, s2
.L332:
	ld t0, 0(s1)
	sext.w t0, t0
	beqz t0, .L334
	add s1, s1, -8
	j .L332
.L334:
	mv s2, s1
	add t0, s2, 8
	ld a0, 0(t0)
	call putchar
	add t0, s2, 16
	ld a0, 0(t0)
	call putchar
	add t0, s2, 40
	ld a0, 0(t0)
	call putchar
	add t0, s2, 48
	ld a0, 0(t0)
	call putchar
	add t0, s2, 56
	ld a0, 0(t0)
	call putchar
	add t0, s2, 64
	ld a0, 0(t0)
	call putchar
	add t0, s2, 72
	ld a0, 0(t0)
	call putchar
	add t0, s2, 80
	ld a0, 0(t0)
	call putchar
	add t0, s2, 88
	ld a0, 0(t0)
	call putchar
	add t0, s2, 96
	ld a0, 0(t0)
	call putchar
	add t0, s2, 104
	ld a0, 0(t0)
	call putchar
	add t0, s2, 112
	ld a0, 0(t0)
	call putchar
	add t0, s2, 120
	ld a0, 0(t0)
	call putchar
	add t0, s2, 128
	ld a0, 0(t0)
	call putchar
	add t0, s2, 136
	ld a0, 0(t0)
	call putchar
	add t0, s2, 144
	ld a0, 0(t0)
	call putchar
	add t0, s2, 152
	ld a0, 0(t0)
	call putchar
	add t0, s2, 160
	ld a0, 0(t0)
	call putchar
	add t0, s2, 264
	ld a0, 0(t0)
	call putchar
	add t0, s2, 272
	ld a0, 0(t0)
	call putchar
	add t0, s2, 280
	ld a0, 0(t0)
	call putchar
	add t0, s2, 288
	ld a0, 0(t0)
	call putchar
	add t0, s2, 296
	ld a0, 0(t0)
	call putchar
	add t0, s2, 304
	ld a0, 0(t0)
	call putchar
	add t0, s2, 312
	ld a0, 0(t0)
	call putchar
	add t0, s2, 320
	ld a0, 0(t0)
	call putchar
	add t0, s2, 328
	ld a0, 0(t0)
	call putchar
	add t0, s2, 336
	ld a0, 0(t0)
	call putchar
	add t0, s2, 344
	ld a0, 0(t0)
	call putchar
	add t0, s2, 352
	ld a0, 0(t0)
	call putchar
	add t0, s2, 360
	ld a0, 0(t0)
	call putchar
	add t0, s2, 368
	ld a0, 0(t0)
	call putchar
	add t0, s2, 376
	ld a0, 0(t0)
	call putchar
	add t0, s2, 384
	ld a0, 0(t0)
	call putchar
	add t0, s2, 392
	ld a0, 0(t0)
	call putchar
	add t0, s2, 400
	ld a0, 0(t0)
	call putchar
	add t0, s2, 408
	ld a0, 0(t0)
	call putchar
	add t0, s2, 416
	ld a0, 0(t0)
	call putchar
	add t0, s2, 424
	ld a0, 0(t0)
	call putchar
	add t0, s2, 432
	ld a0, 0(t0)
	call putchar
	add t0, s2, 440
	ld a0, 0(t0)
	call putchar
	add t0, s2, 448
	ld a0, 0(t0)
	call putchar
	add t0, s2, 456
	ld a0, 0(t0)
	call putchar
	add t0, s2, 464
	ld a0, 0(t0)
	call putchar
	add t0, s2, 472
	ld a0, 0(t0)
	call putchar
	add t0, s2, 480
	ld a0, 0(t0)
	call putchar
	add t0, s2, 488
	ld a0, 0(t0)
	call putchar
	add t0, s2, 496
	ld a0, 0(t0)
	call putchar
	add t0, s2, 504
	ld a0, 0(t0)
	call putchar
	add t0, s2, 512
	ld a0, 0(t0)
	call putchar
	add t0, s2, 520
	ld a0, 0(t0)
	call putchar
	add s1, s2, 528
	add t0, s2, 528
	ld a0, 0(t0)
	call putchar
.L336:
	ld t0, 0(s1)
	sext.w t0, t0
	beqz t0, .L338
	add s1, s1, -8
	j .L336
.L338:
	add t0, s1, 16
	ld t0, 0(t0)
	add t0, t0, -1
	add t1, s1, 16
	sd t0, 0(t1)
	add t0, s1, 8
	ld a0, 0(t0)
	call putchar
	add t0, s1, 16
	ld a0, 0(t0)
	call putchar
	add t0, s1, 40
	ld a0, 0(t0)
	call putchar
	add t0, s1, 48
	ld a0, 0(t0)
	call putchar
	add t0, s1, 56
	ld a0, 0(t0)
	call putchar
	add t0, s1, 64
	ld a0, 0(t0)
	call putchar
	add t0, s1, 72
	ld a0, 0(t0)
	call putchar
	add t0, s1, 80
	ld a0, 0(t0)
	call putchar
	add t0, s1, 88
	ld a0, 0(t0)
	call putchar
	add t0, s1, 96
	ld a0, 0(t0)
	call putchar
	add t0, s1, 104
	ld a0, 0(t0)
	call putchar
	add t0, s1, 112
	ld a0, 0(t0)
	call putchar
	add t0, s1, 120
	ld a0, 0(t0)
	call putchar
	add t0, s1, 128
	ld a0, 0(t0)
	call putchar
	add t0, s1, 136
	ld a0, 0(t0)
	call putchar
	add t0, s1, 144
	ld a0, 0(t0)
	call putchar
	add t0, s1, 152
	ld a0, 0(t0)
	call putchar
	add t0, s1, 160
	ld a0, 0(t0)
	call putchar
	add t0, s1, 168
	ld a0, 0(t0)
	call putchar
	add t0, s1, 176
	ld a0, 0(t0)
	call putchar
	add t0, s1, 184
	ld a0, 0(t0)
	call putchar
	add t0, s1, 192
	ld a0, 0(t0)
	call putchar
	add t0, s1, 200
	ld a0, 0(t0)
	call putchar
	add t0, s1, 208
	ld a0, 0(t0)
	call putchar
	add t0, s1, 216
	ld a0, 0(t0)
	call putchar
	add t0, s1, 224
	ld a0, 0(t0)
	call putchar
	add t0, s1, 232
	ld a0, 0(t0)
	call putchar
	add t0, s1, 240
	ld a0, 0(t0)
	call putchar
	add t0, s1, 248
	ld a0, 0(t0)
	call putchar
	add s2, s1, 256
	add t0, s1, 256
	ld a0, 0(t0)
	call putchar
	mv s1, s2
.L340:
	ld t0, 0(s1)
	sext.w t0, t0
	beqz t0, .L342
	add s1, s1, -8
	j .L340
.L342:
	mv s2, s1
	add s1, s2, 24
	add t0, s2, 24
	ld t0, 0(t0)
	add t0, t0, -1
	add t1, s2, 24
	sd t0, 0(t1)
	j .L324
.L344:
	add t0, t0, 10
	sd t0, 0(s1)
	add t0, s1, -8
	ld t0, 0(t0)
	add t0, t0, 10
	add t1, s1, -8
	sd t0, 0(t1)
	li t0, 16
	sub t0, s1, t0
	ld t1, 0(t0)
	add t1, t1, -1
	sd t1, 0(t0)
.L345:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L347
	add t0, t0, 8
	j .L345
.L347:
	add s2, t0, -8
	add t0, t0, -8
	ld a0, 0(t0)
	call putchar
	mv s1, s2
.L349:
	ld t0, 0(s1)
	sext.w t0, t0
	beqz t0, .L351
	add s1, s1, -8
	j .L349
.L351:
	mv s2, s1
	add t0, s2, 8
	ld a0, 0(t0)
	call putchar
	add t0, s2, 16
	ld a0, 0(t0)
	call putchar
	add t0, s2, 40
	ld a0, 0(t0)
	call putchar
	add t0, s2, 48
	ld a0, 0(t0)
	call putchar
	add t0, s2, 56
	ld a0, 0(t0)
	call putchar
	add t0, s2, 64
	ld a0, 0(t0)
	call putchar
	add t0, s2, 72
	ld a0, 0(t0)
	call putchar
	add t0, s2, 80
	ld a0, 0(t0)
	call putchar
	add t0, s2, 88
	ld a0, 0(t0)
	call putchar
	add t0, s2, 96
	ld a0, 0(t0)
	call putchar
	add t0, s2, 104
	ld a0, 0(t0)
	call putchar
	add t0, s2, 112
	ld a0, 0(t0)
	call putchar
	add t0, s2, 120
	ld a0, 0(t0)
	call putchar
	add t0, s2, 128
	ld a0, 0(t0)
	call putchar
	add t0, s2, 136
	ld a0, 0(t0)
	call putchar
	add t0, s2, 144
	ld a0, 0(t0)
	call putchar
	add t0, s2, 152
	ld a0, 0(t0)
	call putchar
	add t0, s2, 160
	ld a0, 0(t0)
	call putchar
	add t0, s2, 168
	ld a0, 0(t0)
	call putchar
	add t0, s2, 176
	ld a0, 0(t0)
	call putchar
	add t0, s2, 184
	ld a0, 0(t0)
	call putchar
	add t0, s2, 192
	ld a0, 0(t0)
	call putchar
	add t0, s2, 200
	ld a0, 0(t0)
	call putchar
	add t0, s2, 208
	ld a0, 0(t0)
	call putchar
	add t0, s2, 216
	ld a0, 0(t0)
	call putchar
	add t0, s2, 224
	ld a0, 0(t0)
	call putchar
	add t0, s2, 232
	ld a0, 0(t0)
	call putchar
	add t0, s2, 240
	ld a0, 0(t0)
	call putchar
	add t0, s2, 248
	ld a0, 0(t0)
	call putchar
	add s1, s2, 256
	add t0, s2, 256
	ld a0, 0(t0)
	call putchar
.L353:
	ld t0, 0(s1)
	sext.w t0, t0
	beqz t0, .L355
	add s1, s1, -8
	j .L353
.L355:
	add t0, s1, 32
	add t1, s1, 32
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, s1, 32
	sd t1, 0(t2)
	j .L323
.L356:
	mv t6, t0
	mv t0, t1
	mv t1, t6
	add t0, t0, 1
	sd t0, 0(t1)
	add t0, t1, -8
	ld t0, 0(t0)
	add t0, t0, -2
	add t1, t1, -8
	sd t0, 0(t1)
.L358:
	ld t0, 0(s1)
	sext.w t1, t0
	beqz t1, .L378
.L359:
	ld t0, 0(s1)
	sext.w t0, t0
	beqz t0, .L361
	add s1, s1, 8
	j .L359
.L361:
	mv s2, s1
	add s1, s1, -16
	add t0, s2, -16
	ld a0, 0(t0)
	call putchar
	add t0, s2, -16
	ld a0, 0(t0)
	call putchar
.L362:
	ld t0, 0(s1)
	sext.w t0, t0
	beqz t0, .L364
	add s1, s1, -8
	j .L362
.L364:
	add t0, s1, 16
	ld a0, 0(t0)
	call putchar
	add t0, s1, 40
	ld a0, 0(t0)
	call putchar
	add t0, s1, 48
	ld a0, 0(t0)
	call putchar
	add t0, s1, 56
	ld a0, 0(t0)
	call putchar
	add t0, s1, 64
	ld a0, 0(t0)
	call putchar
	add t0, s1, 72
	ld a0, 0(t0)
	call putchar
	add t0, s1, 80
	ld a0, 0(t0)
	call putchar
	add t0, s1, 88
	ld a0, 0(t0)
	call putchar
	add t0, s1, 96
	ld a0, 0(t0)
	call putchar
	add t0, s1, 104
	ld a0, 0(t0)
	call putchar
	add t0, s1, 112
	ld a0, 0(t0)
	call putchar
	add t0, s1, 120
	ld a0, 0(t0)
	call putchar
	add t0, s1, 128
	ld a0, 0(t0)
	call putchar
	add t0, s1, 136
	ld a0, 0(t0)
	call putchar
	add t0, s1, 144
	ld a0, 0(t0)
	call putchar
	add t0, s1, 152
	ld a0, 0(t0)
	call putchar
	add t0, s1, 160
	ld a0, 0(t0)
	call putchar
	add t0, s1, 168
	ld a0, 0(t0)
	call putchar
	add t0, s1, 176
	ld a0, 0(t0)
	call putchar
	add t0, s1, 184
	ld a0, 0(t0)
	call putchar
	add t0, s1, 192
	ld a0, 0(t0)
	call putchar
	add t0, s1, 200
	ld a0, 0(t0)
	call putchar
	add t0, s1, 208
	ld a0, 0(t0)
	call putchar
	add t0, s1, 216
	ld a0, 0(t0)
	call putchar
	add t0, s1, 224
	ld a0, 0(t0)
	call putchar
	add t0, s1, 232
	ld a0, 0(t0)
	call putchar
	add t0, s1, 240
	ld a0, 0(t0)
	call putchar
	add t0, s1, 248
	ld a0, 0(t0)
	call putchar
	add t0, s1, 256
	ld a0, 0(t0)
	call putchar
	add s2, s1, 264
	add t0, s1, 264
	ld a0, 0(t0)
	call putchar
	mv s1, s2
.L366:
	ld t0, 0(s1)
	sext.w t0, t0
	beqz t0, .L368
	add s1, s1, -8
	j .L366
.L368:
	mv s2, s1
	add t0, s2, 16
	ld a0, 0(t0)
	call putchar
	add t0, s2, 40
	ld a0, 0(t0)
	call putchar
	add t0, s2, 48
	ld a0, 0(t0)
	call putchar
	add t0, s2, 56
	ld a0, 0(t0)
	call putchar
	add t0, s2, 64
	ld a0, 0(t0)
	call putchar
	add t0, s2, 72
	ld a0, 0(t0)
	call putchar
	add t0, s2, 80
	ld a0, 0(t0)
	call putchar
	add t0, s2, 88
	ld a0, 0(t0)
	call putchar
	add t0, s2, 96
	ld a0, 0(t0)
	call putchar
	add t0, s2, 104
	ld a0, 0(t0)
	call putchar
	add t0, s2, 112
	ld a0, 0(t0)
	call putchar
	add t0, s2, 120
	ld a0, 0(t0)
	call putchar
	add t0, s2, 128
	ld a0, 0(t0)
	call putchar
	add t0, s2, 136
	ld a0, 0(t0)
	call putchar
	add t0, s2, 144
	ld a0, 0(t0)
	call putchar
	add t0, s2, 152
	ld a0, 0(t0)
	call putchar
	add t0, s2, 160
	ld a0, 0(t0)
	call putchar
	add t0, s2, 264
	ld a0, 0(t0)
	call putchar
	add t0, s2, 272
	ld a0, 0(t0)
	call putchar
	add t0, s2, 280
	ld a0, 0(t0)
	call putchar
	add t0, s2, 288
	ld a0, 0(t0)
	call putchar
	add t0, s2, 296
	ld a0, 0(t0)
	call putchar
	add t0, s2, 304
	ld a0, 0(t0)
	call putchar
	add t0, s2, 312
	ld a0, 0(t0)
	call putchar
	add t0, s2, 320
	ld a0, 0(t0)
	call putchar
	add t0, s2, 328
	ld a0, 0(t0)
	call putchar
	add t0, s2, 336
	ld a0, 0(t0)
	call putchar
	add t0, s2, 344
	ld a0, 0(t0)
	call putchar
	add t0, s2, 352
	ld a0, 0(t0)
	call putchar
	add t0, s2, 360
	ld a0, 0(t0)
	call putchar
	add t0, s2, 368
	ld a0, 0(t0)
	call putchar
	add t0, s2, 376
	ld a0, 0(t0)
	call putchar
	add t0, s2, 384
	ld a0, 0(t0)
	call putchar
	add t0, s2, 392
	ld a0, 0(t0)
	call putchar
	add t0, s2, 400
	ld a0, 0(t0)
	call putchar
	add t0, s2, 408
	ld a0, 0(t0)
	call putchar
	add t0, s2, 416
	ld a0, 0(t0)
	call putchar
	add t0, s2, 424
	ld a0, 0(t0)
	call putchar
	add t0, s2, 432
	ld a0, 0(t0)
	call putchar
	add t0, s2, 440
	ld a0, 0(t0)
	call putchar
	add t0, s2, 448
	ld a0, 0(t0)
	call putchar
	add t0, s2, 456
	ld a0, 0(t0)
	call putchar
	add t0, s2, 464
	ld a0, 0(t0)
	call putchar
	add t0, s2, 472
	ld a0, 0(t0)
	call putchar
	add t0, s2, 480
	ld a0, 0(t0)
	call putchar
	add t0, s2, 488
	ld a0, 0(t0)
	call putchar
	add t0, s2, 496
	ld a0, 0(t0)
	call putchar
	add t0, s2, 504
	ld a0, 0(t0)
	call putchar
	add t0, s2, 512
	ld a0, 0(t0)
	call putchar
	add t0, s2, 520
	ld a0, 0(t0)
	call putchar
	add s1, s2, 528
	add t0, s2, 528
	ld a0, 0(t0)
	call putchar
.L370:
	ld t0, 0(s1)
	sext.w t0, t0
	beqz t0, .L372
	add s1, s1, -8
	j .L370
.L372:
	add t0, s1, 16
	ld t0, 0(t0)
	add t1, t0, -1
	add t2, s1, 16
	sd t1, 0(t2)
	add a0, t0, -1
	call putchar
	add t0, s1, 40
	ld a0, 0(t0)
	call putchar
	add t0, s1, 48
	ld a0, 0(t0)
	call putchar
	add t0, s1, 56
	ld a0, 0(t0)
	call putchar
	add t0, s1, 64
	ld a0, 0(t0)
	call putchar
	add t0, s1, 72
	ld a0, 0(t0)
	call putchar
	add t0, s1, 80
	ld a0, 0(t0)
	call putchar
	add t0, s1, 88
	ld a0, 0(t0)
	call putchar
	add t0, s1, 96
	ld a0, 0(t0)
	call putchar
	add t0, s1, 104
	ld a0, 0(t0)
	call putchar
	add t0, s1, 112
	ld a0, 0(t0)
	call putchar
	add t0, s1, 120
	ld a0, 0(t0)
	call putchar
	add t0, s1, 128
	ld a0, 0(t0)
	call putchar
	add t0, s1, 136
	ld a0, 0(t0)
	call putchar
	add t0, s1, 144
	ld a0, 0(t0)
	call putchar
	add t0, s1, 152
	ld a0, 0(t0)
	call putchar
	add t0, s1, 160
	ld a0, 0(t0)
	call putchar
	add t0, s1, 168
	ld a0, 0(t0)
	call putchar
	add t0, s1, 176
	ld a0, 0(t0)
	call putchar
	add t0, s1, 184
	ld a0, 0(t0)
	call putchar
	add t0, s1, 192
	ld a0, 0(t0)
	call putchar
	add t0, s1, 200
	ld a0, 0(t0)
	call putchar
	add t0, s1, 208
	ld a0, 0(t0)
	call putchar
	add t0, s1, 216
	ld a0, 0(t0)
	call putchar
	add t0, s1, 224
	ld a0, 0(t0)
	call putchar
	add t0, s1, 232
	ld a0, 0(t0)
	call putchar
	add t0, s1, 240
	ld a0, 0(t0)
	call putchar
	add t0, s1, 248
	ld a0, 0(t0)
	call putchar
	add s2, s1, 256
	add t0, s1, 256
	ld a0, 0(t0)
	call putchar
	mv s1, s2
.L374:
	ld t0, 0(s1)
	sext.w t0, t0
	beqz t0, .L376
	add s1, s1, -8
	j .L374
.L376:
	mv s2, s1
	add s1, s2, 24
	add t0, s2, 24
	ld t0, 0(t0)
	add t0, t0, -1
	add t1, s2, 24
	sd t0, 0(t1)
	j .L358
.L378:
	add t0, t0, 1
	sd t0, 0(s1)
.L379:
	ld t0, 0(s1)
	sext.w t0, t0
	beqz t0, .L381
	add s1, s1, 8
	j .L379
.L381:
	mv s2, s1
	add s1, s2, -8
	add t0, s2, -8
	ld a0, 0(t0)
	call putchar
.L383:
	ld t0, 0(s1)
	sext.w t0, t0
	beqz t0, .L385
	add s1, s1, -8
	j .L383
.L385:
	add t0, s1, 16
	ld a0, 0(t0)
	call putchar
	add t0, s1, 40
	ld a0, 0(t0)
	call putchar
	add t0, s1, 48
	ld a0, 0(t0)
	call putchar
	add t0, s1, 56
	ld a0, 0(t0)
	call putchar
	add t0, s1, 64
	ld a0, 0(t0)
	call putchar
	add t0, s1, 72
	ld a0, 0(t0)
	call putchar
	add t0, s1, 80
	ld a0, 0(t0)
	call putchar
	add t0, s1, 88
	ld a0, 0(t0)
	call putchar
	add t0, s1, 104
	ld a0, 0(t0)
	call putchar
	add t0, s1, 112
	ld a0, 0(t0)
	call putchar
	add t0, s1, 120
	ld a0, 0(t0)
	call putchar
	add t0, s1, 128
	ld a0, 0(t0)
	call putchar
	add t0, s1, 136
	ld a0, 0(t0)
	call putchar
	add t0, s1, 144
	ld a0, 0(t0)
	call putchar
	add t0, s1, 152
	ld a0, 0(t0)
	call putchar
	add t0, s1, 160
	ld a0, 0(t0)
	call putchar
	add t0, s1, 168
	ld a0, 0(t0)
	call putchar
	add t0, s1, 176
	ld a0, 0(t0)
	call putchar
	add t0, s1, 184
	ld a0, 0(t0)
	call putchar
	add t0, s1, 192
	ld a0, 0(t0)
	call putchar
	add t0, s1, 200
	ld a0, 0(t0)
	call putchar
	add t0, s1, 208
	ld a0, 0(t0)
	call putchar
	add t0, s1, 216
	ld a0, 0(t0)
	call putchar
	add s2, s1, 224
	add t0, s1, 224
	ld a0, 0(t0)
	call putchar
	add t0, s1, 232
	ld a0, 0(t0)
	call putchar
	add t0, s1, 240
	ld a0, 0(t0)
	call putchar
	add t0, s1, 248
	ld a0, 0(t0)
	call putchar
	add t0, s1, 256
	ld a0, 0(t0)
	call putchar
	add t0, s1, 224
	ld a0, 0(t0)
	call putchar
	mv s1, s2
.L387:
	ld t0, 0(s1)
	sext.w t0, t0
	beqz t0, .L389
	add s1, s1, 8
	j .L387
.L389:
	mv s2, s1
	add s1, s2, -16
	add t0, s2, -16
	ld a0, 0(t0)
	call putchar
	add t0, s2, -16
	ld a0, 0(t0)
	call putchar
.L391:
	ld t0, 0(s1)
	sext.w t0, t0
	beqz t0, .L393
	add s1, s1, -8
	j .L391
.L393:
	add t0, s1, 16
	ld a0, 0(t0)
	call putchar
	add t0, s1, 40
	ld a0, 0(t0)
	call putchar
	add t0, s1, 48
	ld a0, 0(t0)
	call putchar
	add t0, s1, 56
	ld a0, 0(t0)
	call putchar
	add t0, s1, 64
	ld a0, 0(t0)
	call putchar
	add t0, s1, 72
	ld a0, 0(t0)
	call putchar
	add t0, s1, 80
	ld a0, 0(t0)
	call putchar
	add t0, s1, 88
	ld a0, 0(t0)
	call putchar
	add t0, s1, 104
	ld a0, 0(t0)
	call putchar
	add t0, s1, 112
	ld a0, 0(t0)
	call putchar
	add t0, s1, 120
	ld a0, 0(t0)
	call putchar
	add t0, s1, 128
	ld a0, 0(t0)
	call putchar
	add t0, s1, 136
	ld a0, 0(t0)
	call putchar
	add t0, s1, 144
	ld a0, 0(t0)
	call putchar
	add t0, s1, 152
	ld a0, 0(t0)
	call putchar
	add t0, s1, 160
	ld a0, 0(t0)
	call putchar
	add t0, s1, 168
	ld a0, 0(t0)
	call putchar
	add t0, s1, 176
	ld a0, 0(t0)
	call putchar
	add t0, s1, 184
	ld a0, 0(t0)
	call putchar
	add t0, s1, 192
	ld a0, 0(t0)
	call putchar
	add t0, s1, 200
	ld a0, 0(t0)
	call putchar
	add t0, s1, 208
	ld a0, 0(t0)
	call putchar
	add t0, s1, 216
	ld a0, 0(t0)
	call putchar
	add t0, s1, 224
	ld a0, 0(t0)
	call putchar
	add t0, s1, 232
	ld a0, 0(t0)
	call putchar
	add t0, s1, 240
	ld a0, 0(t0)
	call putchar
	add t0, s1, 248
	ld a0, 0(t0)
	call putchar
	add t0, s1, 256
	ld a0, 0(t0)
	call putchar
	add s2, s1, 264
	add t0, s1, 264
	ld a0, 0(t0)
	call putchar
	mv s1, s2
.L395:
	ld t0, 0(s1)
	sext.w t0, t0
	beqz t0, .L397
	add s1, s1, -8
	j .L395
.L397:
	mv s2, s1
	add t0, s2, 16
	ld a0, 0(t0)
	call putchar
	add t0, s2, 40
	ld a0, 0(t0)
	call putchar
	add t0, s2, 48
	ld a0, 0(t0)
	call putchar
	add t0, s2, 56
	ld a0, 0(t0)
	call putchar
	add t0, s2, 64
	ld a0, 0(t0)
	call putchar
	add t0, s2, 72
	ld a0, 0(t0)
	call putchar
	add t0, s2, 80
	ld a0, 0(t0)
	call putchar
	add t0, s2, 88
	ld a0, 0(t0)
	call putchar
	add t0, s2, 104
	ld a0, 0(t0)
	call putchar
	add t0, s2, 112
	ld a0, 0(t0)
	call putchar
	add t0, s2, 120
	ld a0, 0(t0)
	call putchar
	add t0, s2, 128
	ld a0, 0(t0)
	call putchar
	add t0, s2, 136
	ld a0, 0(t0)
	call putchar
	add t0, s2, 144
	ld a0, 0(t0)
	call putchar
	add t0, s2, 152
	ld a0, 0(t0)
	call putchar
	add t0, s2, 160
	ld a0, 0(t0)
	call putchar
	add t0, s2, 264
	ld a0, 0(t0)
	call putchar
	add t0, s2, 272
	ld a0, 0(t0)
	call putchar
	add t0, s2, 280
	ld a0, 0(t0)
	call putchar
	add t0, s2, 288
	ld a0, 0(t0)
	call putchar
	add t0, s2, 296
	ld a0, 0(t0)
	call putchar
	add t0, s2, 304
	ld a0, 0(t0)
	call putchar
	add t0, s2, 312
	ld a0, 0(t0)
	call putchar
	add t0, s2, 320
	ld a0, 0(t0)
	call putchar
	add t0, s2, 328
	ld a0, 0(t0)
	call putchar
	add t0, s2, 336
	ld a0, 0(t0)
	call putchar
	add t0, s2, 344
	ld a0, 0(t0)
	call putchar
	add t0, s2, 352
	ld a0, 0(t0)
	call putchar
	add t0, s2, 360
	ld a0, 0(t0)
	call putchar
	add t0, s2, 368
	ld a0, 0(t0)
	call putchar
	add t0, s2, 376
	ld a0, 0(t0)
	call putchar
	add t0, s2, 384
	ld a0, 0(t0)
	call putchar
	add t0, s2, 392
	ld a0, 0(t0)
	call putchar
	add t0, s2, 400
	ld a0, 0(t0)
	call putchar
	add t0, s2, 408
	ld a0, 0(t0)
	call putchar
	add t0, s2, 416
	ld a0, 0(t0)
	call putchar
	add t0, s2, 424
	ld a0, 0(t0)
	call putchar
	add t0, s2, 432
	ld a0, 0(t0)
	call putchar
	add t0, s2, 440
	ld a0, 0(t0)
	call putchar
	add t0, s2, 448
	ld a0, 0(t0)
	call putchar
	add t0, s2, 456
	ld a0, 0(t0)
	call putchar
	add t0, s2, 464
	ld a0, 0(t0)
	call putchar
	add t0, s2, 472
	ld a0, 0(t0)
	call putchar
	add t0, s2, 480
	ld a0, 0(t0)
	call putchar
	add t0, s2, 488
	ld a0, 0(t0)
	call putchar
	add t0, s2, 496
	ld a0, 0(t0)
	call putchar
	add t0, s2, 504
	ld a0, 0(t0)
	call putchar
	add t0, s2, 512
	ld a0, 0(t0)
	call putchar
	add t0, s2, 520
	ld a0, 0(t0)
	call putchar
	add s1, s2, 528
	add t0, s2, 528
	ld a0, 0(t0)
	call putchar
.L399:
	ld t0, 0(s1)
	sext.w t0, t0
	beqz t0, .L401
	add s1, s1, 8
	j .L399
.L401:
	li t0, 32
	sub t0, s1, t0
	ld a0, 0(t0)
	call putchar
	li t0, 48
	sub t0, s1, t0
	ld a0, 0(t0)
	call putchar
	li t0, 72
	sub s1, s1, t0
	ld a0, 0(s1)
	call putchar
.L402:
	ld t0, 0(s1)
	sext.w t0, t0
	beqz t0, .L404
	add s1, s1, -8
	j .L402
.L404:
	add t0, s1, 40
	ld a0, 0(t0)
	call putchar
	add t0, s1, 48
	ld a0, 0(t0)
	call putchar
	add t0, s1, 56
	ld a0, 0(t0)
	call putchar
	add t0, s1, 64
	ld a0, 0(t0)
	call putchar
	add t0, s1, 72
	ld a0, 0(t0)
	call putchar
	add t0, s1, 80
	ld a0, 0(t0)
	call putchar
	add t0, s1, 88
	ld a0, 0(t0)
	call putchar
	add t0, s1, 96
	ld a0, 0(t0)
	call putchar
	add t0, s1, 104
	ld a0, 0(t0)
	call putchar
	add t0, s1, 112
	ld a0, 0(t0)
	call putchar
	add t0, s1, 120
	ld a0, 0(t0)
	call putchar
	add t0, s1, 128
	ld a0, 0(t0)
	call putchar
	add t0, s1, 136
	ld a0, 0(t0)
	call putchar
	add t0, s1, 144
	ld a0, 0(t0)
	call putchar
	add t0, s1, 152
	ld a0, 0(t0)
	call putchar
	add t0, s1, 160
	ld a0, 0(t0)
	call putchar
	add t0, s1, 168
	ld a0, 0(t0)
	call putchar
	add t0, s1, 176
	ld a0, 0(t0)
	call putchar
	add t0, s1, 184
	ld a0, 0(t0)
	call putchar
	add t0, s1, 192
	ld a0, 0(t0)
	call putchar
	add t0, s1, 200
	ld a0, 0(t0)
	call putchar
	add t0, s1, 208
	ld a0, 0(t0)
	call putchar
	add t0, s1, 216
	ld a0, 0(t0)
	call putchar
	add t0, s1, 224
	ld a0, 0(t0)
	call putchar
	add t0, s1, 232
	ld a0, 0(t0)
	call putchar
	add t0, s1, 240
	ld a0, 0(t0)
	call putchar
	add t0, s1, 248
	ld a0, 0(t0)
	call putchar
	add t0, s1, 256
	ld a0, 0(t0)
	call putchar
	add t0, s1, 264
	ld a0, 0(t0)
	call putchar
	li a0, 0
	ld s1, 0(sp)
	ld s2, 8(sp)
	add sp, fp, 16
	ld ra, 8(fp)
	ld fp, 0(fp)
	ret
.type main, @function
.size main, .-main
/* end function main */

.section .note.GNU-stack,"",@progbits
