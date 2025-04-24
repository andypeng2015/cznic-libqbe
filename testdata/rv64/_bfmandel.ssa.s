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
	li t6, -4096
	add t6, fp, t6
	ld t0, 0(t6)
	add t0, t0, 13
	li t6, -4096
	add t6, fp, t6
	sd t0, 0(t6)
	li t0, -4096
	add t0, fp, t0
.L1:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L3
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 2
	add t2, t0, 8
	sd t1, 0(t2)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 5
	add t2, t0, 32
	sd t1, 0(t2)
	add t1, t0, 40
	ld t1, 0(t1)
	add t1, t1, 2
	add t2, t0, 40
	sd t1, 0(t2)
	add t1, t0, 48
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 48
	sd t1, 0(t2)
	j .L1
.L3:
	mv t2, t0
	add t0, t2, 40
	ld t0, 0(t0)
	add t0, t0, 6
	add t1, t2, 40
	sd t0, 0(t1)
	add t0, t2, 48
	ld t0, 0(t0)
	add t0, t0, -3
	add t1, t2, 48
	sd t0, 0(t1)
	add t0, t2, 128
	add t1, t2, 128
	ld t1, 0(t1)
	add t1, t1, 15
	add t2, t2, 128
	sd t1, 0(t2)
.L5:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L12
.L6:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L8
	add t0, t0, 72
	j .L6
.L8:
	add t1, t1, 1
	sd t1, 0(t0)
.L9:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L11
	add t0, t0, -72
	j .L9
.L11:
	mv t2, t0
	add t0, t0, 72
	add t1, t2, 72
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t2, 72
	sd t1, 0(t2)
	j .L5
.L12:
	add t1, t1, 1
	sd t1, 0(t0)
.L13:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L17
.L14:
	add t1, t0, 64
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L16
	add t1, t1, -1
	add t2, t0, 64
	sd t1, 0(t2)
	j .L14
.L16:
	add t0, t0, 72
	j .L13
.L17:
	add t1, t0, -72
	mv t0, t1
.L19:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L21
	add t0, t0, -72
	j .L19
.L21:
	mv t1, t0
	mv t0, t1
.L23:
	add t1, t0, 64
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L25
	add t1, t1, -1
	add t2, t0, 64
	sd t1, 0(t2)
	j .L23
.L25:
	mv t6, t0
	mv t0, t1
	mv t1, t6
	add t0, t0, 1
	add t2, t1, 64
	sd t0, 0(t2)
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 5
	add t1, t1, 8
	sd t0, 0(t1)
.L27:
	ld t0, 0(t2)
	sext.w t1, t0
	beqz t1, .L32
	add t0, t0, -1
	sd t0, 0(t2)
	mv t0, t2
.L30:
	ld t1, 0(t0)
	add t2, t0, 72
	sext.w t3, t1
	beqz t3, .L27
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 72
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L30
.L32:
	add t0, t2, 56
	ld t0, 0(t0)
	add t0, t0, 1
	add t1, t2, 56
	sd t0, 0(t1)
	add t0, t2, 272
	ld t0, 0(t0)
	add t0, t0, 1
	add t1, t2, 272
	sd t0, 0(t1)
	add t2, t2, 136
	mv t1, t2
.L34:
	ld t0, 0(t1)
	sext.w t0, t0
	beqz t0, .L36
	add t1, t1, -72
	j .L34
.L36:
	mv t2, t1
	add t0, t2, 24
	mv t1, t2
.L39:
	add t2, t1, 24
	ld t2, 0(t2)
	sext.w t3, t2
	beqz t3, .L41
	add t2, t2, -1
	add t3, t1, 24
	sd t2, 0(t3)
	j .L39
.L41:
	mv t6, t1
	mv t1, t2
	mv t2, t6
	add t1, t1, 1
	add t2, t2, 24
	sd t1, 0(t2)
.L43:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1944
	add t0, t0, 48
.L45:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L49
.L46:
	add t1, t0, 56
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L48
	add t1, t1, -1
	add t2, t0, 56
	sd t1, 0(t2)
	j .L46
.L48:
	add t0, t0, 72
	j .L45
.L49:
	add t1, t0, -72
	mv t0, t1
.L51:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L53
	add t0, t0, -72
	j .L51
.L53:
	mv t1, t0
	mv t0, t1
.L55:
	add t1, t0, 56
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L57
	add t1, t1, -1
	add t2, t0, 56
	sd t1, 0(t2)
	j .L55
.L57:
	mv t6, t0
	mv t0, t1
	mv t1, t6
	add t0, t0, 1
	add t2, t1, 56
	sd t0, 0(t2)
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 4
	add t1, t1, 8
	sd t0, 0(t1)
.L59:
	ld t0, 0(t2)
	sext.w t1, t0
	beqz t1, .L64
	add t0, t0, -1
	sd t0, 0(t2)
	mv t0, t2
.L62:
	ld t1, 0(t0)
	add t2, t0, 72
	sext.w t3, t1
	beqz t3, .L59
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 72
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L62
.L64:
	add t1, t2, 48
	ld t1, 0(t1)
	add t1, t1, 1
	add t3, t2, 48
	sd t1, 0(t3)
	add t0, t0, 7
	sd t0, 0(t2)
.L65:
	ld t0, 0(t2)
	sext.w t1, t0
	beqz t1, .L70
	add t0, t0, -1
	sd t0, 0(t2)
	mv t0, t2
.L68:
	ld t1, 0(t0)
	add t2, t0, 72
	sext.w t3, t1
	beqz t3, .L65
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 72
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L68
.L70:
	add t0, t2, 48
	ld t0, 0(t0)
	add t0, t0, 1
	add t1, t2, 48
	sd t0, 0(t1)
	li t0, 80
	sub t0, t2, t0
.L71:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L73
	add t0, t0, -72
	j .L71
.L73:
	add t1, t0, 24
.L74:
	ld t0, 0(t1)
	add s1, t1, 48
	sext.w t2, t0
	beqz t2, .L1745
.L75:
	sext.w t2, t0
	bnez t2, .L1744
.L76:
	ld t0, 0(s1)
	sext.w t0, t0
	beqz t0, .L84
	add t0, s1, 56
.L78:
	ld t1, 0(t0)
	add t2, t0, -48
	sext.w t3, t1
	beqz t3, .L80
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -48
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -48
	sd t1, 0(t2)
	j .L78
.L80:
	mv t0, t2
.L81:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L83
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 48
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 48
	sd t1, 0(t2)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L81
.L83:
	add s1, t0, 64
	j .L76
.L84:
	add t0, s1, -72
.L85:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L87
	add t0, t0, -72
	j .L85
.L87:
	add t0, t0, 72
.L88:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L96
	add t0, t0, 64
.L90:
	ld t1, 0(t0)
	add t2, t0, -56
	sext.w t3, t1
	beqz t3, .L92
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -56
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -56
	sd t1, 0(t2)
	j .L90
.L92:
	mv t0, t2
.L93:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L95
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 56
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 56
	sd t1, 0(t2)
	add t1, t0, 40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 40
	sd t1, 0(t2)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L93
.L95:
	add t0, t0, 64
	j .L88
.L96:
	add t0, t0, -72
.L97:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L99
	li t1, 72
	sub t0, t0, t1
	j .L97
.L99:
	add t0, t0, 56
.L100:
	ld t1, 0(t0)
	add t2, t0, -56
	sext.w t3, t1
	beqz t3, .L102
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -56
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -56
	sd t1, 0(t2)
	j .L100
.L102:
	mv t0, t2
.L103:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L105
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 56
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 56
	sd t1, 0(t2)
	add t1, t0, 40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 40
	sd t1, 0(t2)
	j .L103
.L105:
	mv t2, t0
	add t0, t2, 72
	add t1, t2, 72
	ld t1, 0(t1)
	add t1, t1, 15
	add t2, t2, 72
	sd t1, 0(t2)
.L107:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L132
.L108:
	ld t2, 0(t0)
	add t1, t0, 72
	sext.w t3, t2
	beqz t3, .L110
	mv t0, t1
	j .L108
.L110:
	add t1, t2, 1
	sd t1, 0(t0)
.L111:
	add t1, t0, 8
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L131
.L112:
	add t1, t0, 16
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L130
.L113:
	add t1, t0, 24
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L129
.L114:
	add t1, t0, 32
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L128
.L115:
	add t1, t0, 40
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L127
.L116:
	add t1, t0, 48
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L126
.L117:
	add t1, t0, 56
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L125
.L118:
	add t1, t0, 64
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L124
.L119:
	add t1, t0, 72
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L123
.L120:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L122
	add t0, t0, -72
	j .L120
.L122:
	mv t2, t0
	add t0, t0, 72
	add t1, t2, 72
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t2, 72
	sd t1, 0(t2)
	j .L107
.L123:
	add t1, t1, -1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L119
.L124:
	add t1, t1, -1
	add t2, t0, 64
	sd t1, 0(t2)
	j .L118
.L125:
	add t1, t1, -1
	add t2, t0, 56
	sd t1, 0(t2)
	j .L117
.L126:
	add t1, t1, -1
	add t2, t0, 48
	sd t1, 0(t2)
	j .L116
.L127:
	add t1, t1, -1
	add t2, t0, 40
	sd t1, 0(t2)
	j .L115
.L128:
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L114
.L129:
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L113
.L130:
	add t1, t1, -1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L112
.L131:
	add t1, t1, -1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L111
.L132:
	add t1, t1, 1
	sd t1, 0(t0)
.L133:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L135
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	add t0, t0, 72
	j .L133
.L135:
	add t0, t0, -72
.L136:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L138
	add t0, t0, -72
	j .L136
.L138:
	add t0, t0, 72
.L139:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L168
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 8
	sd t1, 0(t2)
	add t0, t0, 40
.L141:
	ld t1, 0(t0)
	add t2, t0, -32
	sext.w t3, t1
	beqz t3, .L143
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -32
	sd t1, 0(t2)
	j .L141
.L143:
	mv t0, t2
.L144:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L157
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	li t1, 8
	sub t0, t0, t1
.L146:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L154
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, 16
.L148:
	ld t1, 0(t0)
	add t2, t0, -16
	sext.w t3, t1
	beqz t3, .L150
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -16
	sd t1, 0(t2)
	j .L148
.L150:
	mv t0, t2
.L151:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L153
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L151
.L153:
	add t1, t1, 1
	sd t1, 0(t0)
	add t0, t0, 72
	j .L146
.L154:
	add t0, t0, -64
.L155:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L144
	add t0, t0, -72
	j .L155
.L157:
	add t0, t0, 72
.L158:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L160
	add t0, t0, 72
	j .L158
.L160:
	li t1, 72
	sub t0, t0, t1
.L161:
	ld t1, 0(t0)
	add t0, t0, 8
	sext.w t1, t1
	beqz t1, .L165
.L162:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L164
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 72
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L162
.L164:
	add t0, t0, -80
	j .L161
.L165:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L167
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 72
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L165
.L167:
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -8
	sd t1, 0(t2)
	add t0, t0, 56
	j .L139
.L168:
	add t0, t0, -72
.L169:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L185
.L170:
	add t2, t0, 8
	ld t2, 0(t2)
	sext.w t3, t2
	beqz t3, .L172
	add t2, t2, -1
	add t3, t0, 8
	sd t2, 0(t3)
	j .L170
.L172:
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, 32
.L173:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L181
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -32
	sd t1, 0(t2)
	li t1, 24
	sub t0, t0, t1
.L175:
	ld t1, 0(t0)
	add t2, t0, -8
	sext.w t3, t1
	beqz t3, .L177
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, -1
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -48
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -48
	sd t1, 0(t2)
	j .L175
.L177:
	mv t0, t2
.L178:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L180
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L178
.L180:
	add t0, t0, 32
	j .L173
.L181:
	add t0, t0, -24
.L182:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L184
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L182
.L184:
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -8
	sd t1, 0(t2)
	li t1, 80
	sub t0, t0, t1
	j .L169
.L185:
	add t0, t0, 72
.L186:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L188
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	add t0, t0, 72
	j .L186
.L188:
	add t0, t0, -72
.L189:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L191
	add t0, t0, -72
	j .L189
.L191:
	add t0, t0, 72
.L192:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L221
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 8
	sd t1, 0(t2)
	add t0, t0, 48
.L194:
	ld t1, 0(t0)
	add t2, t0, -40
	sext.w t3, t1
	beqz t3, .L196
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -40
	sd t1, 0(t2)
	j .L194
.L196:
	mv t0, t2
.L197:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L210
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 40
	sd t1, 0(t2)
	li t1, 8
	sub t0, t0, t1
.L199:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L207
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, 24
.L201:
	ld t1, 0(t0)
	add t2, t0, -24
	sext.w t3, t1
	beqz t3, .L203
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -24
	sd t1, 0(t2)
	j .L201
.L203:
	mv t0, t2
.L204:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L206
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L204
.L206:
	add t1, t1, 1
	sd t1, 0(t0)
	add t0, t0, 72
	j .L199
.L207:
	add t0, t0, -64
.L208:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L197
	add t0, t0, -72
	j .L208
.L210:
	add t0, t0, 72
.L211:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L213
	add t0, t0, 72
	j .L211
.L213:
	add t0, t0, -72
.L214:
	ld t1, 0(t0)
	add t0, t0, 16
	sext.w t1, t1
	beqz t1, .L218
.L215:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L217
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 72
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L215
.L217:
	add t0, t0, -88
	j .L214
.L218:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L220
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 72
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L218
.L220:
	add t1, t0, -16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -16
	sd t1, 0(t2)
	add t0, t0, 48
	j .L192
.L221:
	add t0, t0, -72
.L222:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L238
.L223:
	add t2, t0, 8
	ld t2, 0(t2)
	sext.w t3, t2
	beqz t3, .L225
	add t2, t2, -1
	add t3, t0, 8
	sd t2, 0(t3)
	j .L223
.L225:
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, 32
.L226:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L234
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -32
	sd t1, 0(t2)
	li t1, 24
	sub t0, t0, t1
.L228:
	ld t1, 0(t0)
	add t2, t0, -8
	sext.w t3, t1
	beqz t3, .L230
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, -1
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -48
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -48
	sd t1, 0(t2)
	j .L228
.L230:
	mv t0, t2
.L231:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L233
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L231
.L233:
	add t0, t0, 32
	j .L226
.L234:
	add t0, t0, -24
.L235:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L237
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L235
.L237:
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -8
	sd t1, 0(t2)
	li t1, 80
	sub t0, t0, t1
	j .L222
.L238:
	add t0, t0, 72
.L239:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L244
	add t0, t0, 32
.L241:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L243
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -288
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -288
	sd t1, 0(t2)
	j .L241
.L243:
	add t0, t0, 40
	j .L239
.L244:
	add t2, t0, -72
	mv t0, t2
.L246:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L248
	add t0, t0, -72
	j .L246
.L248:
	mv t2, t0
	add t0, t2, 72
	add t1, t2, 72
	ld t1, 0(t1)
	add t1, t1, 15
	add t2, t2, 72
	sd t1, 0(t2)
.L250:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L259
.L251:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L253
	add t0, t0, 72
	j .L251
.L253:
	add t1, t0, -72
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -72
	sd t1, 0(t2)
	li t1, 144
	sub t2, t0, t1
	mv t0, t2
.L255:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L257
	add t0, t0, -72
	j .L255
.L257:
	mv t2, t0
	add t0, t2, 72
	add t1, t2, 72
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t2, 72
	sd t1, 0(t2)
	j .L250
.L259:
	add t1, t1, 1
	sd t1, 0(t0)
	add t1, t0, 168
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 168
	sd t1, 0(t2)
	add t0, t0, 144
.L260:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L262
	li t1, 72
	sub t0, t0, t1
	j .L260
.L262:
	add t0, t0, 72
.L263:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L314
	add t0, t0, 24
.L265:
	ld t1, 0(t0)
	add t2, t0, -24
	sext.w t3, t1
	beqz t3, .L267
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -24
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -24
	sd t1, 0(t2)
	j .L265
.L267:
	add t1, t1, 1
	sd t1, 0(t0)
	mv t0, t2
.L269:
	ld t1, 0(t0)
	mv t2, t0
	add t0, t0, 32
	sext.w t3, t1
	beqz t3, .L284
	add t1, t1, -1
	sd t1, 0(t2)
	add t1, t2, 24
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t2, 24
	sd t1, 0(t2)
.L271:
	ld t1, 0(t0)
	add t2, t0, -32
	sext.w t3, t1
	beqz t3, .L273
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -32
	sd t1, 0(t2)
	j .L271
.L273:
	mv t0, t2
.L274:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L269
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	li t1, 72
	sub t0, t0, t1
.L276:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L283
.L277:
	add t1, t0, 32
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L279
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L277
.L279:
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	add t0, t0, 72
.L280:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L282
	add t0, t0, 72
	j .L280
.L282:
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L274
.L283:
	li t1, 72
	sub t0, t0, t1
	j .L276
.L284:
	mv t6, t2
	mv t2, t1
	mv t1, t6
	add t2, t2, 1
	sd t2, 0(t1)
.L286:
	ld t1, 0(t0)
	add t2, t0, -32
	sext.w t3, t1
	beqz t3, .L288
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -32
	sd t1, 0(t2)
	j .L286
.L288:
	add t1, t1, 1
	sd t1, 0(t0)
	mv t0, t2
.L290:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L307
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	add t0, t0, 24
.L292:
	ld t1, 0(t0)
	add t2, t0, -24
	sext.w t3, t1
	beqz t3, .L294
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -24
	sd t1, 0(t2)
	j .L292
.L294:
	mv t0, t2
.L295:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L290
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	li t1, 72
	sub t0, t0, t1
.L297:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L306
.L298:
	add t1, t0, 24
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L300
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L298
.L300:
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	add t0, t0, 72
.L301:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L305
.L302:
	add t1, t0, 8
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L304
	add t1, t1, -1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L302
.L304:
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L295
.L305:
	add t0, t0, 72
	j .L301
.L306:
	add t0, t0, -72
	j .L297
.L307:
	add t1, t1, 1
	sd t1, 0(t0)
	add t0, t0, 8
.L308:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L313
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, -8
.L310:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L312
	add t0, t0, 72
	j .L310
.L312:
	li t1, 64
	sub t0, t0, t1
	j .L308
.L313:
	add t0, t0, 64
	j .L263
.L314:
	add t0, t0, -72
.L315:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L317
	add t0, t0, -72
	j .L315
.L317:
	add t0, t0, -56
.L318:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L320
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L318
.L320:
	add t1, t0, 72
	ld t1, 0(t1)
	add t2, t1, 19
	add t3, t0, 72
	sd t2, 0(t3)
	add t1, t1, 26
	add t2, t0, 72
	sd t1, 0(t2)
	add t0, t0, 88
.L321:
	ld t1, 0(t0)
	add t2, t0, -32
	sext.w t3, t1
	beqz t3, .L323
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -32
	sd t1, 0(t2)
	j .L321
.L323:
	mv t0, t2
.L324:
	ld t1, 0(t0)
	add t2, t0, 16
	sext.w t3, t1
	bnez t3, .L1741
.L325:
	ld t0, 0(t2)
	sext.w t0, t0
	beqz t0, .L1502
	add t0, t2, -56
	ld t0, 0(t0)
	add t0, t0, 1
	add t1, t2, -56
	sd t0, 0(t1)
	li t0, 64
	sub t0, t2, t0
.L327:
	ld t2, 0(t0)
	add t1, t0, 8
	sext.w t3, t2
	beqz t3, .L332
	add t2, t2, -1
	sd t2, 0(t0)
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, 1
	add t3, t0, -8
	sd t2, 0(t3)
	add t2, t0, 24
	ld t2, 0(t2)
	add t2, t2, 1
	add t3, t0, 24
	sd t2, 0(t3)
.L329:
	add t2, t0, 8
	ld t2, 0(t2)
	sext.w t3, t2
	beqz t3, .L331
	add t2, t2, -1
	add t3, t0, 8
	sd t2, 0(t3)
	j .L329
.L331:
	mv t0, t1
	j .L327
.L332:
	mv t0, t1
.L333:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L338
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, -16
.L335:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L337
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L335
.L337:
	add t0, t0, 24
	j .L333
.L338:
	add t0, t0, 104
.L339:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L347
.L340:
	add t1, t0, 16
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L346
.L341:
	add t1, t0, 24
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L345
.L342:
	add t1, t0, 32
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L344
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L342
.L344:
	add t0, t0, 72
	j .L339
.L345:
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L341
.L346:
	add t1, t1, -1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L340
.L347:
	add t0, t0, -72
.L348:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L1501
.L349:
	add t1, t0, 24
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L351
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L349
.L351:
	add t0, t0, 72
.L352:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L360
	add t0, t0, 40
.L354:
	ld t1, 0(t0)
	add t2, t0, -32
	sext.w t3, t1
	beqz t3, .L356
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -32
	sd t1, 0(t2)
	j .L354
.L356:
	mv t0, t2
.L357:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L359
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L357
.L359:
	add t0, t0, 64
	j .L352
.L360:
	add t0, t0, -72
.L361:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L363
	add t0, t0, -72
	j .L361
.L363:
	add t0, t0, 72
.L364:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L369
	add t0, t0, 16
.L366:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L368
	add t1, t1, -1
	sd t1, 0(t0)
	li t1, 72
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L366
.L368:
	add t0, t0, 56
	j .L364
.L369:
	add t2, t0, -72
	mv t0, t2
.L371:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L373
	add t0, t0, -72
	j .L371
.L373:
	mv t2, t0
	add t0, t2, 72
	add t1, t2, 72
	ld t1, 0(t1)
	add t1, t1, 15
	add t2, t2, 72
	sd t1, 0(t2)
.L375:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L400
.L376:
	ld t2, 0(t0)
	add t1, t0, 72
	sext.w t3, t2
	beqz t3, .L378
	mv t0, t1
	j .L376
.L378:
	add t1, t2, 1
	sd t1, 0(t0)
.L379:
	add t1, t0, 8
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L399
.L380:
	add t1, t0, 16
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L398
.L381:
	add t1, t0, 24
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L397
.L382:
	add t1, t0, 32
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L396
.L383:
	add t1, t0, 40
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L395
.L384:
	add t1, t0, 48
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L394
.L385:
	add t1, t0, 56
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L393
.L386:
	add t1, t0, 64
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L392
.L387:
	add t1, t0, 72
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L391
.L388:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L390
	add t0, t0, -72
	j .L388
.L390:
	mv t2, t0
	add t0, t0, 72
	add t1, t2, 72
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t2, 72
	sd t1, 0(t2)
	j .L375
.L391:
	add t1, t1, -1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L387
.L392:
	add t1, t1, -1
	add t2, t0, 64
	sd t1, 0(t2)
	j .L386
.L393:
	add t1, t1, -1
	add t2, t0, 56
	sd t1, 0(t2)
	j .L385
.L394:
	add t1, t1, -1
	add t2, t0, 48
	sd t1, 0(t2)
	j .L384
.L395:
	add t1, t1, -1
	add t2, t0, 40
	sd t1, 0(t2)
	j .L383
.L396:
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L382
.L397:
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L381
.L398:
	add t1, t1, -1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L380
.L399:
	add t1, t1, -1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L379
.L400:
	add t1, t1, 1
	sd t1, 0(t0)
.L401:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L403
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	add t0, t0, 72
	j .L401
.L403:
	li t1, 72
	sub t0, t0, t1
.L404:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L406
	add t0, t0, -72
	j .L404
.L406:
	add t0, t0, 72
.L407:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L436
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 8
	sd t1, 0(t2)
	add t0, t0, 48
.L409:
	ld t1, 0(t0)
	add t2, t0, -40
	sext.w t3, t1
	beqz t3, .L411
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -40
	sd t1, 0(t2)
	j .L409
.L411:
	mv t0, t2
.L412:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L425
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 40
	sd t1, 0(t2)
	li t1, 8
	sub t0, t0, t1
.L414:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L422
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, 16
.L416:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L418
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -16
	sd t1, 0(t2)
	j .L416
.L418:
	li t1, 16
	sub t0, t0, t1
.L419:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L421
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L419
.L421:
	add t1, t1, 1
	sd t1, 0(t0)
	add t0, t0, 72
	j .L414
.L422:
	add t0, t0, -64
.L423:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L412
	add t0, t0, -72
	j .L423
.L425:
	add t0, t0, 72
.L426:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L428
	add t0, t0, 72
	j .L426
.L428:
	add t0, t0, -72
.L429:
	ld t1, 0(t0)
	add t0, t0, 8
	sext.w t1, t1
	beqz t1, .L433
.L430:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L432
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 72
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L430
.L432:
	add t0, t0, -80
	j .L429
.L433:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L435
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 72
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L433
.L435:
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -8
	sd t1, 0(t2)
	add t0, t0, 56
	j .L407
.L436:
	add t0, t0, -72
.L437:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L453
.L438:
	add t2, t0, 8
	ld t2, 0(t2)
	sext.w t3, t2
	beqz t3, .L440
	add t2, t2, -1
	add t3, t0, 8
	sd t2, 0(t3)
	j .L438
.L440:
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, 24
.L441:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L449
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -24
	sd t1, 0(t2)
	li t1, 16
	sub t0, t0, t1
.L443:
	ld t1, 0(t0)
	add t2, t0, -8
	sext.w t3, t1
	beqz t3, .L445
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, -1
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -56
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -56
	sd t1, 0(t2)
	j .L443
.L445:
	mv t0, t2
.L446:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L448
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L446
.L448:
	add t0, t0, 24
	j .L441
.L449:
	add t0, t0, -16
.L450:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L452
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L450
.L452:
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -8
	sd t1, 0(t2)
	li t1, 80
	sub t0, t0, t1
	j .L437
.L453:
	add t0, t0, 72
.L454:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L462
	add t0, t0, 48
.L456:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L458
	add t1, t1, -1
	sd t1, 0(t0)
	li t1, 40
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L456
.L458:
	add t0, t0, -40
.L459:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L461
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 40
	sd t1, 0(t2)
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L459
.L461:
	add t0, t0, 64
	j .L454
.L462:
	add t0, t0, -72
.L463:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L465
	add t0, t0, -72
	j .L463
.L465:
	add t0, t0, 72
.L466:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L468
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	add t0, t0, 72
	j .L466
.L468:
	add t0, t0, -72
.L469:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L471
	add t0, t0, -72
	j .L469
.L471:
	add t0, t0, 72
.L472:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L501
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 8
	sd t1, 0(t2)
	add t0, t0, 48
.L474:
	ld t1, 0(t0)
	add t2, t0, -40
	sext.w t3, t1
	beqz t3, .L476
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -40
	sd t1, 0(t2)
	j .L474
.L476:
	mv t0, t2
.L477:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L490
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 40
	sd t1, 0(t2)
	li t1, 8
	sub t0, t0, t1
.L479:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L487
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, 16
.L481:
	ld t1, 0(t0)
	add t2, t0, -16
	sext.w t3, t1
	beqz t3, .L483
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -16
	sd t1, 0(t2)
	j .L481
.L483:
	mv t0, t2
.L484:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L486
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L484
.L486:
	add t1, t1, 1
	sd t1, 0(t0)
	add t0, t0, 72
	j .L479
.L487:
	add t0, t0, -64
.L488:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L477
	add t0, t0, -72
	j .L488
.L490:
	add t0, t0, 72
.L491:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L493
	add t0, t0, 72
	j .L491
.L493:
	add t0, t0, -72
.L494:
	ld t1, 0(t0)
	add t0, t0, 8
	sext.w t1, t1
	beqz t1, .L498
.L495:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L497
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 72
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L495
.L497:
	add t0, t0, -80
	j .L494
.L498:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L500
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 72
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L498
.L500:
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -8
	sd t1, 0(t2)
	add t0, t0, 56
	j .L472
.L501:
	add t0, t0, -72
.L502:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L518
.L503:
	add t2, t0, 8
	ld t2, 0(t2)
	sext.w t3, t2
	beqz t3, .L505
	add t2, t2, -1
	add t3, t0, 8
	sd t2, 0(t3)
	j .L503
.L505:
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, 32
.L506:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L514
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -32
	sd t1, 0(t2)
	li t1, 24
	sub t0, t0, t1
.L508:
	ld t1, 0(t0)
	add t2, t0, -8
	sext.w t3, t1
	beqz t3, .L510
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, -1
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -48
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -48
	sd t1, 0(t2)
	j .L508
.L510:
	mv t0, t2
.L511:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L513
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L511
.L513:
	add t0, t0, 32
	j .L506
.L514:
	add t0, t0, -24
.L515:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L517
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L515
.L517:
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -8
	sd t1, 0(t2)
	li t1, 80
	sub t0, t0, t1
	j .L502
.L518:
	add t0, t0, 72
.L519:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L524
	add t0, t0, 32
.L521:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L523
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -288
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -288
	sd t1, 0(t2)
	j .L521
.L523:
	add t0, t0, 40
	j .L519
.L524:
	add t0, t0, -72
.L525:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L527
	add t0, t0, -72
	j .L525
.L527:
	add t0, t0, 72
.L528:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L533
	add t0, t0, 24
.L530:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L532
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -288
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -288
	sd t1, 0(t2)
	j .L530
.L532:
	add t0, t0, 48
	j .L528
.L533:
	add t2, t0, -72
	mv t0, t2
.L535:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L537
	add t0, t0, -72
	j .L535
.L537:
	mv t2, t0
	add t0, t2, 72
	add t1, t2, 72
	ld t1, 0(t1)
	add t3, t1, 8
	add t4, t2, 72
	sd t3, 0(t4)
	add t1, t1, 15
	add t2, t2, 72
	sd t1, 0(t2)
.L539:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L548
.L540:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L542
	add t0, t0, 72
	j .L540
.L542:
	add t1, t0, -72
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -72
	sd t1, 0(t2)
	li t1, 144
	sub t2, t0, t1
	mv t0, t2
.L544:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L546
	add t0, t0, -72
	j .L544
.L546:
	mv t2, t0
	add t0, t2, 72
	add t1, t2, 72
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t2, 72
	sd t1, 0(t2)
	j .L539
.L548:
	add t1, t1, 1
	sd t1, 0(t0)
.L549:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L557
	add t0, t0, 64
.L551:
	ld t1, 0(t0)
	add t2, t0, -56
	sext.w t3, t1
	beqz t3, .L553
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -56
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -56
	sd t1, 0(t2)
	j .L551
.L553:
	mv t0, t2
.L554:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L556
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 56
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 56
	sd t1, 0(t2)
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L554
.L556:
	add t0, t0, 64
	j .L549
.L557:
	add t0, t0, -72
.L558:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L560
	add t0, t0, -72
	j .L558
.L560:
	add t0, t0, 72
.L561:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L565
.L562:
	add t1, t0, 48
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L564
	add t1, t1, -1
	add t2, t0, 48
	sd t1, 0(t2)
	j .L562
.L564:
	add t0, t0, 72
	j .L561
.L565:
	add t0, t0, -72
.L566:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L568
	add t0, t0, -72
	j .L566
.L568:
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	add t0, t0, 40
.L569:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L571
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -8
	sd t1, 0(t2)
	li t1, 40
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L569
.L571:
	add t0, t0, 8
.L572:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L580
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, -48
.L574:
	ld t1, 0(t0)
	add t2, t0, 40
	sext.w t3, t1
	beqz t3, .L576
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 40
	sd t1, 0(t2)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 2
	add t2, t0, 32
	sd t1, 0(t2)
	j .L574
.L576:
	mv t0, t2
.L577:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L579
	add t1, t1, -1
	sd t1, 0(t0)
	li t1, 40
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L577
.L579:
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, -1
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, 1
	sd t1, 0(t0)
	add t0, t0, 8
	j .L572
.L580:
	add t0, t0, -8
.L581:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L583
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L581
.L583:
	add t0, t0, -40
.L584:
	ld t1, 0(t0)
	sext.w t2, t1
	bnez t2, .L1500
.L585:
	add t2, t0, 48
	ld t2, 0(t2)
	sext.w t3, t2
	beqz t3, .L587
	add t2, t2, -1
	add t3, t0, 48
	sd t2, 0(t3)
	j .L585
.L587:
	add t1, t1, 1
	sd t1, 0(t0)
	add t0, t0, 32
.L588:
	ld t1, 0(t0)
	add t2, t0, -32
	sext.w t3, t1
	beqz t3, .L590
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -32
	sd t1, 0(t2)
	j .L588
.L590:
	add t1, t1, 1
	sd t1, 0(t0)
	mv t0, t2
.L592:
	ld t1, 0(t0)
	add t2, t0, 32
	sext.w t3, t1
	beqz t3, .L723
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	add t0, t0, 72
.L594:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L645
	add t0, t0, 16
.L596:
	ld t1, 0(t0)
	add t2, t0, -16
	sext.w t3, t1
	beqz t3, .L598
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -16
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -16
	sd t1, 0(t2)
	j .L596
.L598:
	add t1, t1, 1
	sd t1, 0(t0)
	mv t0, t2
.L600:
	ld t1, 0(t0)
	mv t2, t0
	add t0, t0, 24
	sext.w t3, t1
	beqz t3, .L615
	add t1, t1, -1
	sd t1, 0(t2)
	add t1, t2, 16
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t2, 16
	sd t1, 0(t2)
.L602:
	ld t1, 0(t0)
	add t2, t0, -24
	sext.w t3, t1
	beqz t3, .L604
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -24
	sd t1, 0(t2)
	j .L602
.L604:
	mv t0, t2
.L605:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L600
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	li t1, 72
	sub t0, t0, t1
.L607:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L614
.L608:
	add t1, t0, 24
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L610
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L608
.L610:
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	add t0, t0, 72
.L611:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L613
	add t0, t0, 72
	j .L611
.L613:
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L605
.L614:
	add t0, t0, -72
	j .L607
.L615:
	mv t6, t2
	mv t2, t1
	mv t1, t6
	add t2, t2, 1
	sd t2, 0(t1)
.L617:
	ld t1, 0(t0)
	add t2, t0, -24
	sext.w t3, t1
	beqz t3, .L619
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -24
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -24
	sd t1, 0(t2)
	j .L617
.L619:
	add t1, t1, 1
	sd t1, 0(t0)
	mv t0, t2
.L621:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L638
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	add t0, t0, 16
.L623:
	ld t1, 0(t0)
	add t2, t0, -16
	sext.w t3, t1
	beqz t3, .L625
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -16
	sd t1, 0(t2)
	j .L623
.L625:
	mv t0, t2
.L626:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L621
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	li t1, 72
	sub t0, t0, t1
.L628:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L637
.L629:
	add t1, t0, 32
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L631
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L629
.L631:
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	add t0, t0, 72
.L632:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L636
.L633:
	add t1, t0, 8
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L635
	add t1, t1, -1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L633
.L635:
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L626
.L636:
	add t0, t0, 72
	j .L632
.L637:
	li t1, 72
	sub t0, t0, t1
	j .L628
.L638:
	add t1, t1, 1
	sd t1, 0(t0)
	add t0, t0, 8
.L639:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L644
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, -8
.L641:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L643
	add t0, t0, 72
	j .L641
.L643:
	add t0, t0, -64
	j .L639
.L644:
	add t0, t0, 64
	j .L594
.L645:
	add t0, t0, -72
.L646:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L648
	add t0, t0, -72
	j .L646
.L648:
	add t0, t0, 32
.L649:
	ld t1, 0(t0)
	add t2, t0, -32
	sext.w t3, t1
	beqz t3, .L651
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -32
	sd t1, 0(t2)
	j .L649
.L651:
	mv t0, t2
.L652:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L685
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	add t0, t0, 72
.L654:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L662
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	add t0, t0, 24
.L656:
	ld t1, 0(t0)
	add t2, t0, -16
	sext.w t3, t1
	beqz t3, .L658
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -16
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -16
	sd t1, 0(t2)
	j .L656
.L658:
	mv t0, t2
.L659:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L661
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L659
.L661:
	add t0, t0, 64
	j .L654
.L662:
	li t1, 64
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	li t1, 72
	sub t0, t0, t1
.L663:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L666
.L664:
	add t1, t0, 32
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L652
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L664
.L666:
	add t0, t0, 8
.L667:
	ld t1, 0(t0)
	mv t2, t0
	add t0, t0, 8
	sext.w t3, t1
	bnez t3, .L676
.L668:
	ld t1, 0(t0)
	mv t2, t0
	add t0, t0, 8
	sext.w t3, t1
	bnez t3, .L672
.L669:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L671
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L669
.L671:
	li t1, 96
	sub t0, t0, t1
	j .L663
.L672:
	add t1, t1, -1
	sd t1, 0(t2)
	add t1, t2, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t2, 32
	sd t1, 0(t2)
.L673:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L675
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	li t1, 88
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L673
.L675:
	add t0, t0, -8
	j .L668
.L676:
	add t1, t1, -1
	sd t1, 0(t2)
	add t1, t2, 40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t2, 40
	sd t1, 0(t2)
.L677:
	ld t2, 0(t0)
	mv t1, t0
	add t0, t0, 8
	sext.w t3, t2
	bnez t3, .L681
.L678:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L680
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	li t1, 88
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L678
.L680:
	add t0, t0, -16
	j .L667
.L681:
	add t2, t2, -1
	sd t2, 0(t1)
	add t2, t1, 32
	ld t2, 0(t2)
	add t2, t2, -1
	add t3, t1, 32
	sd t2, 0(t3)
	li t2, 80
	sub t2, t1, t2
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
.L682:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L684
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L682
.L684:
	add t0, t0, -8
	j .L677
.L685:
	add t0, t0, 24
.L686:
	ld t1, 0(t0)
	add t2, t0, -24
	sext.w t3, t1
	beqz t3, .L688
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -24
	sd t1, 0(t2)
	j .L686
.L688:
	mv t0, t2
.L689:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L592
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	add t0, t0, 72
.L691:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L699
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	add t0, t0, 16
.L693:
	ld t1, 0(t0)
	add t2, t0, -8
	sext.w t3, t1
	beqz t3, .L695
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -8
	sd t1, 0(t2)
	j .L693
.L695:
	mv t0, t2
.L696:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L698
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L696
.L698:
	add t0, t0, 64
	j .L691
.L699:
	li t1, 64
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	li t1, 72
	sub t0, t0, t1
.L700:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L722
	add t0, t0, 8
.L702:
	ld t1, 0(t0)
	mv t2, t0
	add t0, t0, 16
	sext.w t3, t1
	bnez t3, .L712
.L703:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L708
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	li t1, 8
	sub t0, t0, t1
.L705:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L707
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	li t1, 80
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L705
.L707:
	add t0, t0, 8
	j .L703
.L708:
	add t0, t0, -8
.L709:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L711
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L709
.L711:
	add t0, t0, -88
	j .L700
.L712:
	add t1, t1, -1
	sd t1, 0(t2)
	add t1, t2, 40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t2, 40
	sd t1, 0(t2)
.L713:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L718
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	li t1, 88
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	li t1, 8
	sub t0, t0, t1
.L715:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L717
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L715
.L717:
	add t0, t0, 8
	j .L713
.L718:
	add t0, t0, -8
.L719:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L721
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	li t1, 80
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L719
.L721:
	add t0, t0, -8
	j .L702
.L722:
	add t1, t0, 48
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 48
	sd t1, 0(t2)
	j .L689
.L723:
	mv t0, t2
.L724:
	ld t1, 0(t0)
	add t2, t0, -32
	sext.w t3, t1
	beqz t3, .L726
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -32
	sd t1, 0(t2)
	j .L724
.L726:
	mv t0, t2
.L727:
	ld t2, 0(t0)
	add t1, t0, 72
	sext.w t3, t2
	bnez t3, .L1475
.L728:
	add t2, t0, 8
	ld t2, 0(t2)
	sext.w t3, t2
	bnez t3, .L1474
.L729:
	add t2, t0, 24
	ld t2, 0(t2)
	sext.w t3, t2
	bnez t3, .L1473
.L730:
	add t2, t0, 32
	ld t2, 0(t2)
	sext.w t3, t2
	beqz t3, .L732
	add t2, t2, -1
	add t3, t0, 32
	sd t2, 0(t3)
	j .L730
.L732:
	mv t0, t1
.L733:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L739
.L734:
	add t1, t0, 16
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L738
.L735:
	add t1, t0, 24
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L737
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L735
.L737:
	add t0, t0, 72
	j .L733
.L738:
	add t1, t1, -1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L734
.L739:
	add t0, t0, -72
.L740:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L742
	add t0, t0, -72
	j .L740
.L742:
	add t0, t0, 72
.L743:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L751
	add t0, t0, 40
.L745:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L747
	add t1, t1, -1
	sd t1, 0(t0)
	li t1, 32
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L745
.L747:
	add t0, t0, -32
.L748:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L750
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L748
.L750:
	add t0, t0, 64
	j .L743
.L751:
	add t2, t0, -72
	mv t0, t2
.L753:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L755
	add t0, t0, -72
	j .L753
.L755:
	mv t2, t0
	add t0, t2, 72
	add t1, t2, 72
	ld t1, 0(t1)
	add t1, t1, 15
	add t2, t2, 72
	sd t1, 0(t2)
.L757:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L782
.L758:
	ld t2, 0(t0)
	add t1, t0, 72
	sext.w t3, t2
	beqz t3, .L760
	mv t0, t1
	j .L758
.L760:
	add t1, t2, 1
	sd t1, 0(t0)
.L761:
	add t1, t0, 8
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L781
.L762:
	add t1, t0, 16
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L780
.L763:
	add t1, t0, 24
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L779
.L764:
	add t1, t0, 32
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L778
.L765:
	add t1, t0, 40
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L777
.L766:
	add t1, t0, 48
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L776
.L767:
	add t1, t0, 56
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L775
.L768:
	add t1, t0, 64
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L774
.L769:
	add t1, t0, 72
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L773
.L770:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L772
	add t0, t0, -72
	j .L770
.L772:
	mv t2, t0
	add t0, t0, 72
	add t1, t2, 72
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t2, 72
	sd t1, 0(t2)
	j .L757
.L773:
	add t1, t1, -1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L769
.L774:
	add t1, t1, -1
	add t2, t0, 64
	sd t1, 0(t2)
	j .L768
.L775:
	add t1, t1, -1
	add t2, t0, 56
	sd t1, 0(t2)
	j .L767
.L776:
	add t1, t1, -1
	add t2, t0, 48
	sd t1, 0(t2)
	j .L766
.L777:
	add t1, t1, -1
	add t2, t0, 40
	sd t1, 0(t2)
	j .L765
.L778:
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L764
.L779:
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L763
.L780:
	add t1, t1, -1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L762
.L781:
	add t1, t1, -1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L761
.L782:
	add t1, t1, 1
	sd t1, 0(t0)
.L783:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L785
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	add t0, t0, 72
	j .L783
.L785:
	add t0, t0, -72
.L786:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L788
	add t0, t0, -72
	j .L786
.L788:
	add t0, t0, 72
.L789:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L818
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 8
	sd t1, 0(t2)
	add t0, t0, 40
.L791:
	ld t1, 0(t0)
	add t2, t0, -32
	sext.w t3, t1
	beqz t3, .L793
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -32
	sd t1, 0(t2)
	j .L791
.L793:
	mv t0, t2
.L794:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L807
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	li t1, 8
	sub t0, t0, t1
.L796:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L804
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, 16
.L798:
	ld t1, 0(t0)
	add t2, t0, -16
	sext.w t3, t1
	beqz t3, .L800
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -16
	sd t1, 0(t2)
	j .L798
.L800:
	mv t0, t2
.L801:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L803
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L801
.L803:
	add t1, t1, 1
	sd t1, 0(t0)
	add t0, t0, 72
	j .L796
.L804:
	add t0, t0, -64
.L805:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L794
	add t0, t0, -72
	j .L805
.L807:
	add t0, t0, 72
.L808:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L810
	add t0, t0, 72
	j .L808
.L810:
	li t1, 72
	sub t0, t0, t1
.L811:
	ld t1, 0(t0)
	add t0, t0, 8
	sext.w t1, t1
	beqz t1, .L815
.L812:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L814
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 72
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L812
.L814:
	add t0, t0, -80
	j .L811
.L815:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L817
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 72
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L815
.L817:
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -8
	sd t1, 0(t2)
	add t0, t0, 56
	j .L789
.L818:
	add t0, t0, -72
.L819:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L835
.L820:
	add t2, t0, 8
	ld t2, 0(t2)
	sext.w t3, t2
	beqz t3, .L822
	add t2, t2, -1
	add t3, t0, 8
	sd t2, 0(t3)
	j .L820
.L822:
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, 24
.L823:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L831
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -24
	sd t1, 0(t2)
	li t1, 16
	sub t0, t0, t1
.L825:
	ld t1, 0(t0)
	add t2, t0, -8
	sext.w t3, t1
	beqz t3, .L827
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, -1
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -56
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -56
	sd t1, 0(t2)
	j .L825
.L827:
	mv t0, t2
.L828:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L830
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L828
.L830:
	add t0, t0, 24
	j .L823
.L831:
	add t0, t0, -16
.L832:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L834
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L832
.L834:
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -8
	sd t1, 0(t2)
	li t1, 80
	sub t0, t0, t1
	j .L819
.L835:
	add t0, t0, 72
.L836:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L841
	add t0, t0, 24
.L838:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L840
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -288
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -288
	sd t1, 0(t2)
	j .L838
.L840:
	add t0, t0, 48
	j .L836
.L841:
	add t2, t0, -72
	mv t0, t2
.L843:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L845
	add t0, t0, -72
	j .L843
.L845:
	mv t2, t0
	mv t0, t2
.L847:
	add t1, t0, 40
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L849
	add t1, t1, -1
	add t2, t0, 40
	sd t1, 0(t2)
	j .L847
.L849:
	mv t2, t0
	add t0, t2, 72
	add t1, t2, 72
	ld t1, 0(t1)
	add t1, t1, 15
	add t2, t2, 72
	sd t1, 0(t2)
.L851:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L860
.L852:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L854
	add t0, t0, 72
	j .L852
.L854:
	add t1, t0, -72
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -72
	sd t1, 0(t2)
	li t1, 144
	sub t2, t0, t1
	mv t0, t2
.L856:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L858
	add t0, t0, -72
	j .L856
.L858:
	mv t2, t0
	add t0, t2, 72
	add t1, t2, 72
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t2, 72
	sd t1, 0(t2)
	j .L851
.L860:
	add t1, t1, 1
	sd t1, 0(t0)
.L861:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L912
	add t0, t0, 24
.L863:
	ld t1, 0(t0)
	add t2, t0, -24
	sext.w t3, t1
	beqz t3, .L865
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -24
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -24
	sd t1, 0(t2)
	j .L863
.L865:
	add t1, t1, 1
	sd t1, 0(t0)
	mv t0, t2
.L867:
	ld t1, 0(t0)
	mv t2, t0
	add t0, t0, 32
	sext.w t3, t1
	beqz t3, .L882
	add t1, t1, -1
	sd t1, 0(t2)
	add t1, t2, 24
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t2, 24
	sd t1, 0(t2)
.L869:
	ld t1, 0(t0)
	add t2, t0, -32
	sext.w t3, t1
	beqz t3, .L871
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -32
	sd t1, 0(t2)
	j .L869
.L871:
	mv t0, t2
.L872:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L867
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	li t1, 72
	sub t0, t0, t1
.L874:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L881
.L875:
	add t1, t0, 32
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L877
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L875
.L877:
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	add t0, t0, 72
.L878:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L880
	add t0, t0, 72
	j .L878
.L880:
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L872
.L881:
	add t0, t0, -72
	j .L874
.L882:
	mv t6, t2
	mv t2, t1
	mv t1, t6
	add t2, t2, 1
	sd t2, 0(t1)
.L884:
	ld t1, 0(t0)
	add t2, t0, -32
	sext.w t3, t1
	beqz t3, .L886
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -32
	sd t1, 0(t2)
	j .L884
.L886:
	add t1, t1, 1
	sd t1, 0(t0)
	mv t0, t2
.L888:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L905
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	add t0, t0, 24
.L890:
	ld t1, 0(t0)
	add t2, t0, -24
	sext.w t3, t1
	beqz t3, .L892
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -24
	sd t1, 0(t2)
	j .L890
.L892:
	mv t0, t2
.L893:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L888
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	li t1, 72
	sub t0, t0, t1
.L895:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L904
.L896:
	add t1, t0, 24
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L898
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L896
.L898:
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	add t0, t0, 72
.L899:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L903
.L900:
	add t1, t0, 8
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L902
	add t1, t1, -1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L900
.L902:
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L893
.L903:
	add t0, t0, 72
	j .L899
.L904:
	add t0, t0, -72
	j .L895
.L905:
	add t1, t1, 1
	sd t1, 0(t0)
	add t0, t0, 8
.L906:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L911
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, -8
.L908:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L910
	add t0, t0, 72
	j .L908
.L910:
	add t0, t0, -64
	j .L906
.L911:
	add t0, t0, 64
	j .L861
.L912:
	add t0, t0, -72
.L913:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L915
	add t0, t0, -72
	j .L913
.L915:
	add t0, t0, 24
.L916:
	ld t1, 0(t0)
	add t2, t0, -24
	sext.w t3, t1
	beqz t3, .L918
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -24
	sd t1, 0(t2)
	j .L916
.L918:
	mv t0, t2
.L919:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L950
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	add t0, t0, 72
.L921:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L929
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	add t0, t0, 32
.L923:
	ld t1, 0(t0)
	add t2, t0, -24
	sext.w t3, t1
	beqz t3, .L925
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -24
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -24
	sd t1, 0(t2)
	j .L923
.L925:
	mv t0, t2
.L926:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L928
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L926
.L928:
	add t0, t0, 64
	j .L921
.L929:
	add t1, t0, -64
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -64
	sd t1, 0(t2)
	li t1, 72
	sub t0, t0, t1
.L930:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L919
	add t0, t0, 8
.L932:
	ld t1, 0(t0)
	mv t2, t0
	add t0, t0, 16
	sext.w t3, t1
	bnez t3, .L941
.L933:
	ld t1, 0(t0)
	mv t2, t0
	add t0, t0, 8
	sext.w t3, t1
	bnez t3, .L937
.L934:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L936
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -16
	sd t1, 0(t2)
	j .L934
.L936:
	add t0, t0, -104
	j .L930
.L937:
	add t1, t1, -1
	sd t1, 0(t2)
	add t1, t2, -8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t2, -8
	sd t1, 0(t2)
.L938:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L940
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -16
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -16
	sd t1, 0(t2)
	li t1, 96
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L938
.L940:
	add t0, t0, -8
	j .L933
.L941:
	add t1, t1, -1
	sd t1, 0(t2)
	add t1, t2, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t2, 8
	sd t1, 0(t2)
.L942:
	ld t2, 0(t0)
	mv t1, t0
	add t0, t0, 8
	sext.w t3, t2
	bnez t3, .L946
.L943:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L945
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -16
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -16
	sd t1, 0(t2)
	li t1, 96
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L943
.L945:
	add t0, t0, -24
	j .L932
.L946:
	add t2, t2, -1
	sd t2, 0(t1)
	add t2, t1, -8
	ld t2, 0(t2)
	add t2, t2, -1
	add t3, t1, -8
	sd t2, 0(t3)
	li t2, 88
	sub t2, t1, t2
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
.L947:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L949
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -16
	sd t1, 0(t2)
	j .L947
.L949:
	add t0, t0, -8
	j .L942
.L950:
	add t0, t0, 32
.L951:
	ld t1, 0(t0)
	add t2, t0, -32
	sext.w t3, t1
	beqz t3, .L953
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -32
	sd t1, 0(t2)
	j .L951
.L953:
	mv t0, t2
.L954:
	ld t1, 0(t0)
	mv t2, t0
	add t0, t0, 72
	sext.w t3, t1
	bnez t3, .L1440
.L955:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L963
.L956:
	add t1, t0, 24
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L962
.L957:
	add t1, t0, 32
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L961
.L958:
	add t1, t0, 40
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L960
	add t1, t1, -1
	add t2, t0, 40
	sd t1, 0(t2)
	j .L958
.L960:
	add t0, t0, 72
	j .L955
.L961:
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L957
.L962:
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L956
.L963:
	add t0, t0, -72
.L964:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L1439
.L965:
	add t1, t0, 24
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L1438
.L966:
	add t1, t0, 32
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L968
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L966
.L968:
	add t0, t0, 72
.L969:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L977
	add t0, t0, 56
.L971:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L973
	add t1, t1, -1
	sd t1, 0(t0)
	li t1, 48
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L971
.L973:
	add t0, t0, -48
.L974:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L976
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 48
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 48
	sd t1, 0(t2)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L974
.L976:
	add t0, t0, 64
	j .L969
.L977:
	add t0, t0, -72
.L978:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L980
	add t0, t0, -72
	j .L978
.L980:
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	add t0, t0, 40
.L981:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L983
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -8
	sd t1, 0(t2)
	li t1, 40
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L981
.L983:
	add t0, t0, 16
.L984:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L992
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, -56
.L986:
	ld t1, 0(t0)
	add t2, t0, 40
	sext.w t3, t1
	beqz t3, .L988
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 40
	sd t1, 0(t2)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 2
	add t2, t0, 32
	sd t1, 0(t2)
	j .L986
.L988:
	mv t0, t2
.L989:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L991
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -40
	sd t1, 0(t2)
	j .L989
.L991:
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, -1
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, 1
	sd t1, 0(t0)
	add t0, t0, 16
	j .L984
.L992:
	add t0, t0, -16
.L993:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L995
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L993
.L995:
	add t0, t0, -40
.L996:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L998
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 40
	sd t1, 0(t2)
	j .L996
.L998:
	add t1, t1, 1
	sd t1, 0(t0)
	add t0, t0, 32
.L999:
	ld t1, 0(t0)
	add t2, t0, -32
	sext.w t3, t1
	beqz t3, .L1001
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -32
	sd t1, 0(t2)
	j .L999
.L1001:
	add t1, t1, 1
	sd t1, 0(t0)
	mv t0, t2
.L1003:
	ld t1, 0(t0)
	add t2, t0, 32
	sext.w t3, t1
	beqz t3, .L1141
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	add t0, t0, 72
.L1005:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1056
	add t0, t0, 24
.L1007:
	ld t1, 0(t0)
	add t2, t0, -24
	sext.w t3, t1
	beqz t3, .L1009
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -24
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -24
	sd t1, 0(t2)
	j .L1007
.L1009:
	add t1, t1, 1
	sd t1, 0(t0)
	mv t0, t2
.L1011:
	ld t1, 0(t0)
	mv t2, t0
	add t0, t0, 16
	sext.w t3, t1
	beqz t3, .L1026
	add t1, t1, -1
	sd t1, 0(t2)
	add t1, t2, 24
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t2, 24
	sd t1, 0(t2)
.L1013:
	ld t1, 0(t0)
	add t2, t0, -16
	sext.w t3, t1
	beqz t3, .L1015
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -16
	sd t1, 0(t2)
	j .L1013
.L1015:
	mv t0, t2
.L1016:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1011
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	add t0, t0, -72
.L1018:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L1025
.L1019:
	add t1, t0, 32
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1021
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L1019
.L1021:
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	add t0, t0, 72
.L1022:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1024
	add t0, t0, 72
	j .L1022
.L1024:
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L1016
.L1025:
	add t0, t0, -72
	j .L1018
.L1026:
	mv t6, t2
	mv t2, t1
	mv t1, t6
	add t2, t2, 1
	sd t2, 0(t1)
.L1028:
	ld t1, 0(t0)
	add t2, t0, -16
	sext.w t3, t1
	beqz t3, .L1030
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -16
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -16
	sd t1, 0(t2)
	j .L1028
.L1030:
	add t1, t1, 1
	sd t1, 0(t0)
	mv t0, t2
.L1032:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1049
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 16
	sd t1, 0(t2)
	add t0, t0, 24
.L1034:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1036
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -24
	sd t1, 0(t2)
	j .L1034
.L1036:
	li t1, 24
	sub t0, t0, t1
.L1037:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1032
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	li t1, 72
	sub t0, t0, t1
.L1039:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L1048
.L1040:
	add t1, t0, 24
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1042
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L1040
.L1042:
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	add t0, t0, 72
.L1043:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L1047
.L1044:
	add t1, t0, 8
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1046
	add t1, t1, -1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L1044
.L1046:
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L1037
.L1047:
	add t0, t0, 72
	j .L1043
.L1048:
	add t0, t0, -72
	j .L1039
.L1049:
	add t1, t1, 1
	sd t1, 0(t0)
	add t0, t0, 8
.L1050:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1055
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, -8
.L1052:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1054
	add t0, t0, 72
	j .L1052
.L1054:
	li t1, 64
	sub t0, t0, t1
	j .L1050
.L1055:
	add t0, t0, 64
	j .L1005
.L1056:
	add t0, t0, -72
.L1057:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1059
	add t0, t0, -72
	j .L1057
.L1059:
	add t0, t0, 24
.L1060:
	ld t1, 0(t0)
	add t2, t0, -24
	sext.w t3, t1
	beqz t3, .L1062
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -24
	sd t1, 0(t2)
	j .L1060
.L1062:
	mv t0, t2
.L1063:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1104
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	add t0, t0, 72
.L1065:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1073
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	add t0, t0, 16
.L1067:
	ld t1, 0(t0)
	add t2, t0, -8
	sext.w t3, t1
	beqz t3, .L1069
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -8
	sd t1, 0(t2)
	j .L1067
.L1069:
	mv t0, t2
.L1070:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1072
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L1070
.L1072:
	add t0, t0, 64
	j .L1065
.L1073:
	add t1, t0, -64
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -64
	sd t1, 0(t2)
	li t1, 72
	sub t0, t0, t1
.L1074:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L1083
.L1075:
	add t1, t0, 40
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1077
	add t1, t1, -1
	add t2, t0, 40
	sd t1, 0(t2)
	j .L1075
.L1077:
	add t0, t0, 56
.L1078:
	ld t1, 0(t0)
	add t2, t0, -56
	sext.w t3, t1
	beqz t3, .L1080
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -56
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -56
	sd t1, 0(t2)
	j .L1078
.L1080:
	mv t0, t2
.L1081:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1063
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 56
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 56
	sd t1, 0(t2)
	add t1, t0, 40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 40
	sd t1, 0(t2)
	j .L1081
.L1083:
	add t0, t0, 8
.L1084:
	ld t1, 0(t0)
	mv t2, t0
	add t0, t0, 16
	sext.w t3, t1
	bnez t3, .L1094
.L1085:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1090
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	li t1, 8
	sub t0, t0, t1
.L1087:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1089
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	li t1, 80
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L1087
.L1089:
	add t0, t0, 8
	j .L1085
.L1090:
	add t0, t0, -8
.L1091:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1093
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L1091
.L1093:
	add t0, t0, -88
	j .L1074
.L1094:
	add t1, t1, -1
	sd t1, 0(t2)
	add t1, t2, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t2, 32
	sd t1, 0(t2)
.L1095:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1100
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 16
	sd t1, 0(t2)
	li t1, 88
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	li t1, 8
	sub t0, t0, t1
.L1097:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1099
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L1097
.L1099:
	add t0, t0, 8
	j .L1095
.L1100:
	add t0, t0, -8
.L1101:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1103
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	li t1, 80
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L1101
.L1103:
	add t0, t0, -8
	j .L1084
.L1104:
	add t0, t0, 32
.L1105:
	ld t1, 0(t0)
	add t2, t0, -32
	sext.w t3, t1
	beqz t3, .L1107
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -32
	sd t1, 0(t2)
	j .L1105
.L1107:
	mv t0, t2
.L1108:
	ld t1, 0(t0)
	sext.w t2, t1
	bnez t2, .L1111
.L1109:
	add t1, t0, 32
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1003
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L1109
.L1111:
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	add t0, t0, 72
.L1112:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1120
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	add t0, t0, 24
.L1114:
	ld t1, 0(t0)
	add t2, t0, -16
	sext.w t3, t1
	beqz t3, .L1116
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -16
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -16
	sd t1, 0(t2)
	j .L1114
.L1116:
	mv t0, t2
.L1117:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1119
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L1117
.L1119:
	add t0, t0, 64
	j .L1112
.L1120:
	add t1, t0, -64
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -64
	sd t1, 0(t2)
	li t1, 72
	sub t0, t0, t1
.L1121:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1108
	add t0, t0, 8
.L1123:
	ld t1, 0(t0)
	mv t2, t0
	add t0, t0, 8
	sext.w t3, t1
	bnez t3, .L1132
.L1124:
	ld t1, 0(t0)
	mv t2, t0
	add t0, t0, 8
	sext.w t3, t1
	bnez t3, .L1128
.L1125:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1127
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L1125
.L1127:
	add t0, t0, -96
	j .L1121
.L1128:
	add t1, t1, -1
	sd t1, 0(t2)
	add t1, t2, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t2, 24
	sd t1, 0(t2)
.L1129:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1131
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 16
	sd t1, 0(t2)
	li t1, 88
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L1129
.L1131:
	add t0, t0, -8
	j .L1124
.L1132:
	add t1, t1, -1
	sd t1, 0(t2)
	add t1, t2, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t2, 32
	sd t1, 0(t2)
.L1133:
	ld t2, 0(t0)
	mv t1, t0
	add t0, t0, 8
	sext.w t3, t2
	bnez t3, .L1137
.L1134:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1136
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 16
	sd t1, 0(t2)
	li t1, 88
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L1134
.L1136:
	add t0, t0, -16
	j .L1123
.L1137:
	add t2, t2, -1
	sd t2, 0(t1)
	add t2, t1, 24
	ld t2, 0(t2)
	add t2, t2, -1
	add t3, t1, 24
	sd t2, 0(t3)
	li t2, 80
	sub t2, t1, t2
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
.L1138:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1140
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L1138
.L1140:
	add t0, t0, -8
	j .L1133
.L1141:
	mv t0, t2
.L1142:
	ld t1, 0(t0)
	add t2, t0, -32
	sext.w t3, t1
	beqz t3, .L1144
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -32
	sd t1, 0(t2)
	j .L1142
.L1144:
	mv t0, t2
.L1145:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1179
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
.L1147:
	add t1, t0, 40
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1149
	add t1, t1, -1
	add t2, t0, 40
	sd t1, 0(t2)
	j .L1147
.L1149:
	add t0, t0, 56
.L1150:
	ld t1, 0(t0)
	add t2, t0, -56
	sext.w t3, t1
	beqz t3, .L1152
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -56
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -56
	sd t1, 0(t2)
	j .L1150
.L1152:
	mv t0, t2
.L1153:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1155
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 56
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 56
	sd t1, 0(t2)
	add t1, t0, 40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 40
	sd t1, 0(t2)
	j .L1153
.L1155:
	add t0, t0, 72
.L1156:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1158
	add t0, t0, 72
	j .L1156
.L1158:
	add t0, t0, -72
.L1159:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1145
	add t0, t0, 8
.L1161:
	ld t1, 0(t0)
	mv t2, t0
	add t0, t0, 8
	sext.w t3, t1
	bnez t3, .L1170
.L1162:
	ld t1, 0(t0)
	mv t2, t0
	add t0, t0, 8
	sext.w t3, t1
	bnez t3, .L1166
.L1163:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1165
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L1163
.L1165:
	li t1, 96
	sub t0, t0, t1
	j .L1159
.L1166:
	add t1, t1, -1
	sd t1, 0(t2)
	add t1, t2, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t2, 24
	sd t1, 0(t2)
.L1167:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1169
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 16
	sd t1, 0(t2)
	li t1, 88
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L1167
.L1169:
	add t0, t0, -8
	j .L1162
.L1170:
	add t1, t1, -1
	sd t1, 0(t2)
	add t1, t2, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t2, 32
	sd t1, 0(t2)
.L1171:
	ld t2, 0(t0)
	mv t1, t0
	add t0, t0, 8
	sext.w t3, t2
	bnez t3, .L1175
.L1172:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1174
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 16
	sd t1, 0(t2)
	li t1, 88
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L1172
.L1174:
	add t0, t0, -16
	j .L1161
.L1175:
	add t2, t2, -1
	sd t2, 0(t1)
	add t2, t1, 24
	ld t2, 0(t2)
	add t2, t2, -1
	add t3, t1, 24
	sd t2, 0(t3)
	li t2, 80
	sub t2, t1, t2
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
.L1176:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1178
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L1176
.L1178:
	add t0, t0, -8
	j .L1171
.L1179:
	add t0, t0, 72
.L1180:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1186
.L1181:
	add t1, t0, 16
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L1185
.L1182:
	add t1, t0, 24
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1184
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L1182
.L1184:
	add t0, t0, 72
	j .L1180
.L1185:
	add t1, t1, -1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L1181
.L1186:
	add t0, t0, -72
.L1187:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L1437
.L1188:
	add t1, t0, 24
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L1436
.L1189:
	add t1, t0, 32
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1191
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L1189
.L1191:
	add t0, t0, 72
.L1192:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1200
	add t0, t0, 40
.L1194:
	ld t1, 0(t0)
	add t2, t0, -32
	sext.w t3, t1
	beqz t3, .L1196
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -32
	sd t1, 0(t2)
	j .L1194
.L1196:
	mv t0, t2
.L1197:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1199
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L1197
.L1199:
	add t0, t0, 64
	j .L1192
.L1200:
	add t0, t0, -72
.L1201:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1203
	add t0, t0, -72
	j .L1201
.L1203:
	add t0, t0, 72
.L1204:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1212
	add t0, t0, 48
.L1206:
	ld t1, 0(t0)
	add t2, t0, -40
	sext.w t3, t1
	beqz t3, .L1208
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -40
	sd t1, 0(t2)
	j .L1206
.L1208:
	mv t0, t2
.L1209:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1211
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 40
	sd t1, 0(t2)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L1209
.L1211:
	add t0, t0, 64
	j .L1204
.L1212:
	add t2, t0, -72
	mv t0, t2
.L1214:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1216
	add t0, t0, -72
	j .L1214
.L1216:
	mv t2, t0
	add t0, t2, 72
	add t1, t2, 72
	ld t1, 0(t1)
	add t1, t1, 15
	add t2, t2, 72
	sd t1, 0(t2)
.L1218:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1243
.L1219:
	ld t2, 0(t0)
	add t1, t0, 72
	sext.w t3, t2
	beqz t3, .L1221
	mv t0, t1
	j .L1219
.L1221:
	add t1, t2, 1
	sd t1, 0(t0)
.L1222:
	add t1, t0, 8
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L1242
.L1223:
	add t1, t0, 16
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L1241
.L1224:
	add t1, t0, 24
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L1240
.L1225:
	add t1, t0, 32
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L1239
.L1226:
	add t1, t0, 40
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L1238
.L1227:
	add t1, t0, 48
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L1237
.L1228:
	add t1, t0, 56
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L1236
.L1229:
	add t1, t0, 64
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L1235
.L1230:
	add t1, t0, 72
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L1234
.L1231:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1233
	add t0, t0, -72
	j .L1231
.L1233:
	mv t2, t0
	add t0, t0, 72
	add t1, t2, 72
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t2, 72
	sd t1, 0(t2)
	j .L1218
.L1234:
	add t1, t1, -1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L1230
.L1235:
	add t1, t1, -1
	add t2, t0, 64
	sd t1, 0(t2)
	j .L1229
.L1236:
	add t1, t1, -1
	add t2, t0, 56
	sd t1, 0(t2)
	j .L1228
.L1237:
	add t1, t1, -1
	add t2, t0, 48
	sd t1, 0(t2)
	j .L1227
.L1238:
	add t1, t1, -1
	add t2, t0, 40
	sd t1, 0(t2)
	j .L1226
.L1239:
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L1225
.L1240:
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L1224
.L1241:
	add t1, t1, -1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L1223
.L1242:
	add t1, t1, -1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L1222
.L1243:
	add t1, t1, 1
	sd t1, 0(t0)
.L1244:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1246
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	add t0, t0, 72
	j .L1244
.L1246:
	add t0, t0, -72
.L1247:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1249
	add t0, t0, -72
	j .L1247
.L1249:
	add t0, t0, 72
.L1250:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1279
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 8
	sd t1, 0(t2)
	add t0, t0, 40
.L1252:
	ld t1, 0(t0)
	add t2, t0, -32
	sext.w t3, t1
	beqz t3, .L1254
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -32
	sd t1, 0(t2)
	j .L1252
.L1254:
	mv t0, t2
.L1255:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1268
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	li t1, 8
	sub t0, t0, t1
.L1257:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1265
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, 16
.L1259:
	ld t1, 0(t0)
	add t2, t0, -16
	sext.w t3, t1
	beqz t3, .L1261
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -16
	sd t1, 0(t2)
	j .L1259
.L1261:
	mv t0, t2
.L1262:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1264
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L1262
.L1264:
	add t1, t1, 1
	sd t1, 0(t0)
	add t0, t0, 72
	j .L1257
.L1265:
	add t0, t0, -64
.L1266:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1255
	add t0, t0, -72
	j .L1266
.L1268:
	add t0, t0, 72
.L1269:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1271
	add t0, t0, 72
	j .L1269
.L1271:
	add t0, t0, -72
.L1272:
	ld t1, 0(t0)
	add t0, t0, 8
	sext.w t1, t1
	beqz t1, .L1276
.L1273:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1275
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 72
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L1273
.L1275:
	add t0, t0, -80
	j .L1272
.L1276:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1278
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 72
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L1276
.L1278:
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -8
	sd t1, 0(t2)
	add t0, t0, 56
	j .L1250
.L1279:
	add t0, t0, -72
.L1280:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1296
.L1281:
	add t2, t0, 8
	ld t2, 0(t2)
	sext.w t3, t2
	beqz t3, .L1283
	add t2, t2, -1
	add t3, t0, 8
	sd t2, 0(t3)
	j .L1281
.L1283:
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, 32
.L1284:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1292
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -32
	sd t1, 0(t2)
	li t1, 24
	sub t0, t0, t1
.L1286:
	ld t1, 0(t0)
	add t2, t0, -8
	sext.w t3, t1
	beqz t3, .L1288
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, -1
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -48
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -48
	sd t1, 0(t2)
	j .L1286
.L1288:
	mv t0, t2
.L1289:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1291
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L1289
.L1291:
	add t0, t0, 32
	j .L1284
.L1292:
	add t0, t0, -24
.L1293:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1295
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L1293
.L1295:
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -8
	sd t1, 0(t2)
	li t1, 80
	sub t0, t0, t1
	j .L1280
.L1296:
	add t0, t0, 72
.L1297:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1299
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	add t0, t0, 72
	j .L1297
.L1299:
	add t0, t0, -72
.L1300:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1302
	add t0, t0, -72
	j .L1300
.L1302:
	add t0, t0, 72
.L1303:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1332
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 8
	sd t1, 0(t2)
	add t0, t0, 48
.L1305:
	ld t1, 0(t0)
	add t2, t0, -40
	sext.w t3, t1
	beqz t3, .L1307
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -40
	sd t1, 0(t2)
	j .L1305
.L1307:
	mv t0, t2
.L1308:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1321
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 40
	sd t1, 0(t2)
	li t1, 8
	sub t0, t0, t1
.L1310:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1318
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, 24
.L1312:
	ld t1, 0(t0)
	add t2, t0, -24
	sext.w t3, t1
	beqz t3, .L1314
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -24
	sd t1, 0(t2)
	j .L1312
.L1314:
	mv t0, t2
.L1315:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1317
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L1315
.L1317:
	add t1, t1, 1
	sd t1, 0(t0)
	add t0, t0, 72
	j .L1310
.L1318:
	add t0, t0, -64
.L1319:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1308
	add t0, t0, -72
	j .L1319
.L1321:
	add t0, t0, 72
.L1322:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1324
	add t0, t0, 72
	j .L1322
.L1324:
	add t0, t0, -72
.L1325:
	ld t1, 0(t0)
	add t0, t0, 16
	sext.w t1, t1
	beqz t1, .L1329
.L1326:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1328
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 72
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L1326
.L1328:
	add t0, t0, -88
	j .L1325
.L1329:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1331
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 72
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L1329
.L1331:
	add t1, t0, -16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -16
	sd t1, 0(t2)
	add t0, t0, 48
	j .L1303
.L1332:
	add t0, t0, -72
.L1333:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1349
.L1334:
	add t2, t0, 8
	ld t2, 0(t2)
	sext.w t3, t2
	beqz t3, .L1336
	add t2, t2, -1
	add t3, t0, 8
	sd t2, 0(t3)
	j .L1334
.L1336:
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, 32
.L1337:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1345
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -32
	sd t1, 0(t2)
	li t1, 24
	sub t0, t0, t1
.L1339:
	ld t1, 0(t0)
	add t2, t0, -8
	sext.w t3, t1
	beqz t3, .L1341
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, -1
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -48
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -48
	sd t1, 0(t2)
	j .L1339
.L1341:
	mv t0, t2
.L1342:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1344
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L1342
.L1344:
	add t0, t0, 32
	j .L1337
.L1345:
	add t0, t0, -24
.L1346:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1348
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L1346
.L1348:
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -8
	sd t1, 0(t2)
	li t1, 80
	sub t0, t0, t1
	j .L1333
.L1349:
	add t0, t0, 72
.L1350:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1355
	add t0, t0, 32
.L1352:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1354
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -288
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -288
	sd t1, 0(t2)
	j .L1352
.L1354:
	add t0, t0, 40
	j .L1350
.L1355:
	add t2, t0, -72
	mv t0, t2
.L1357:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1359
	add t0, t0, -72
	j .L1357
.L1359:
	mv t2, t0
	add t0, t2, 72
	add t1, t2, 72
	ld t1, 0(t1)
	add t1, t1, 15
	add t2, t2, 72
	sd t1, 0(t2)
.L1361:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1370
.L1362:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1364
	add t0, t0, 72
	j .L1362
.L1364:
	add t1, t0, -72
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -72
	sd t1, 0(t2)
	li t1, 144
	sub t2, t0, t1
	mv t0, t2
.L1366:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1368
	add t0, t0, -72
	j .L1366
.L1368:
	mv t2, t0
	add t0, t2, 72
	add t1, t2, 72
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t2, 72
	sd t1, 0(t2)
	j .L1361
.L1370:
	add t1, t1, 1
	sd t1, 0(t0)
	add t1, t0, 168
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 168
	sd t1, 0(t2)
	add t0, t0, 144
.L1371:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1373
	add t0, t0, -72
	j .L1371
.L1373:
	add t0, t0, 72
.L1374:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1425
	add t0, t0, 24
.L1376:
	ld t1, 0(t0)
	add t2, t0, -24
	sext.w t3, t1
	beqz t3, .L1378
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -24
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -24
	sd t1, 0(t2)
	j .L1376
.L1378:
	add t1, t1, 1
	sd t1, 0(t0)
	mv t0, t2
.L1380:
	ld t1, 0(t0)
	mv t2, t0
	add t0, t0, 32
	sext.w t3, t1
	beqz t3, .L1395
	add t1, t1, -1
	sd t1, 0(t2)
	add t1, t2, 24
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t2, 24
	sd t1, 0(t2)
.L1382:
	ld t1, 0(t0)
	add t2, t0, -32
	sext.w t3, t1
	beqz t3, .L1384
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -32
	sd t1, 0(t2)
	j .L1382
.L1384:
	mv t0, t2
.L1385:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1380
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	li t1, 72
	sub t0, t0, t1
.L1387:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L1394
.L1388:
	add t1, t0, 32
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1390
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L1388
.L1390:
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	add t0, t0, 72
.L1391:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1393
	add t0, t0, 72
	j .L1391
.L1393:
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L1385
.L1394:
	add t0, t0, -72
	j .L1387
.L1395:
	mv t6, t2
	mv t2, t1
	mv t1, t6
	add t2, t2, 1
	sd t2, 0(t1)
.L1397:
	ld t1, 0(t0)
	add t2, t0, -32
	sext.w t3, t1
	beqz t3, .L1399
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -32
	sd t1, 0(t2)
	j .L1397
.L1399:
	add t1, t1, 1
	sd t1, 0(t0)
	mv t0, t2
.L1401:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1418
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	add t0, t0, 24
.L1403:
	ld t1, 0(t0)
	add t2, t0, -24
	sext.w t3, t1
	beqz t3, .L1405
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -24
	sd t1, 0(t2)
	j .L1403
.L1405:
	mv t0, t2
.L1406:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1401
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	li t1, 72
	sub t0, t0, t1
.L1408:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L1417
.L1409:
	add t1, t0, 24
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1411
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L1409
.L1411:
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	add t0, t0, 72
.L1412:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L1416
.L1413:
	add t1, t0, 8
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1415
	add t1, t1, -1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L1413
.L1415:
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L1406
.L1416:
	add t0, t0, 72
	j .L1412
.L1417:
	add t0, t0, -72
	j .L1408
.L1418:
	add t1, t1, 1
	sd t1, 0(t0)
	add t0, t0, 8
.L1419:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1424
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, -8
.L1421:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1423
	add t0, t0, 72
	j .L1421
.L1423:
	add t0, t0, -64
	j .L1419
.L1424:
	add t0, t0, 64
	j .L1374
.L1425:
	add t0, t0, -72
.L1426:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1428
	add t0, t0, -72
	j .L1426
.L1428:
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 16
	sd t1, 0(t2)
	add t0, t0, 32
.L1429:
	ld t1, 0(t0)
	add t2, t0, -32
	sext.w t3, t1
	beqz t3, .L1431
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -32
	sd t1, 0(t2)
	j .L1429
.L1431:
	mv t0, t2
.L1432:
	ld t1, 0(t0)
	add t2, t0, 16
	sext.w t3, t1
	beqz t3, .L325
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
.L1434:
	add t1, t0, 16
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1432
	add t1, t1, -1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L1434
.L1436:
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L1188
.L1437:
	add t0, t0, -72
	j .L1187
.L1438:
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L965
.L1439:
	add t0, t0, -72
	j .L964
.L1440:
	add t1, t1, -1
	sd t1, 0(t2)
	add t1, t2, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t2, 32
	sd t1, 0(t2)
.L1441:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1449
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	add t0, t0, 24
.L1443:
	ld t1, 0(t0)
	add t2, t0, -16
	sext.w t3, t1
	beqz t3, .L1445
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -16
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -16
	sd t1, 0(t2)
	j .L1443
.L1445:
	mv t0, t2
.L1446:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1448
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L1446
.L1448:
	add t0, t0, 64
	j .L1441
.L1449:
	add t1, t0, -64
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -64
	sd t1, 0(t2)
	li t1, 72
	sub t0, t0, t1
.L1450:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1472
	add t0, t0, 8
.L1452:
	ld t1, 0(t0)
	mv t2, t0
	add t0, t0, 24
	sext.w t3, t1
	bnez t3, .L1462
.L1453:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1458
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -16
	sd t1, 0(t2)
	li t1, 8
	sub t0, t0, t1
.L1455:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1457
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -8
	sd t1, 0(t2)
	li t1, 88
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L1455
.L1457:
	add t0, t0, 8
	j .L1453
.L1458:
	add t0, t0, -8
.L1459:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1461
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -8
	sd t1, 0(t2)
	j .L1459
.L1461:
	add t0, t0, -96
	j .L1450
.L1462:
	add t1, t1, -1
	sd t1, 0(t2)
	add t1, t2, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t2, 8
	sd t1, 0(t2)
.L1463:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1468
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -16
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -16
	sd t1, 0(t2)
	li t1, 96
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	li t1, 8
	sub t0, t0, t1
.L1465:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1467
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -8
	sd t1, 0(t2)
	j .L1465
.L1467:
	add t0, t0, 8
	j .L1463
.L1468:
	add t0, t0, -8
.L1469:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1471
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -8
	sd t1, 0(t2)
	li t1, 88
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L1469
.L1471:
	add t0, t0, -16
	j .L1452
.L1472:
	add t1, t0, 40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 40
	sd t1, 0(t2)
	j .L954
.L1473:
	add t2, t2, -1
	add t3, t0, 24
	sd t2, 0(t3)
	j .L729
.L1474:
	add t2, t2, -1
	add t3, t0, 8
	sd t2, 0(t3)
	j .L728
.L1475:
	add t2, t2, -1
	sd t2, 0(t0)
	mv t2, t0
	add t0, t0, 32
	ld t0, 0(t0)
	add t0, t0, 1
	add t2, t2, 32
	sd t0, 0(t2)
	mv t0, t1
.L1477:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1479
	add t0, t0, 72
	j .L1477
.L1479:
	add t0, t0, -72
.L1480:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L727
	add t0, t0, 8
.L1482:
	ld t1, 0(t0)
	mv t2, t0
	add t0, t0, 8
	sext.w t3, t1
	bnez t3, .L1491
.L1483:
	ld t1, 0(t0)
	mv t2, t0
	add t0, t0, 8
	sext.w t3, t1
	bnez t3, .L1487
.L1484:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1486
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L1484
.L1486:
	li t1, 96
	sub t0, t0, t1
	j .L1480
.L1487:
	add t1, t1, -1
	sd t1, 0(t2)
	add t1, t2, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t2, 32
	sd t1, 0(t2)
.L1488:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1490
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	li t1, 88
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L1488
.L1490:
	add t0, t0, -8
	j .L1483
.L1491:
	add t1, t1, -1
	sd t1, 0(t2)
	add t1, t2, 40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t2, 40
	sd t1, 0(t2)
.L1492:
	ld t2, 0(t0)
	mv t1, t0
	add t0, t0, 8
	sext.w t3, t2
	bnez t3, .L1496
.L1493:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1495
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	li t1, 88
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L1493
.L1495:
	add t0, t0, -16
	j .L1482
.L1496:
	add t2, t2, -1
	sd t2, 0(t1)
	add t2, t1, 32
	ld t2, 0(t2)
	add t2, t2, -1
	add t3, t1, 32
	sd t2, 0(t3)
	li t2, 80
	sub t2, t1, t2
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
.L1497:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1499
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L1497
.L1499:
	add t0, t0, -8
	j .L1492
.L1500:
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 40
	sd t1, 0(t2)
	j .L584
.L1501:
	add t0, t0, -72
	j .L348
.L1502:
	add t0, t2, -16
	ld t0, 0(t0)
	add t0, t0, 1
	add t1, t2, -16
	sd t0, 0(t1)
	add t0, t2, 16
.L1503:
	ld t1, 0(t0)
	add s1, t0, -32
	sext.w t2, t1
	beqz t2, .L1505
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -32
	sd t1, 0(t2)
	j .L1503
.L1505:
	add t1, t1, 1
	sd t1, 0(t0)
.L1506:
	ld t0, 0(s1)
	add s2, s1, 32
	sext.w t1, t0
	beqz t1, .L1508
	add t0, t0, -1
	sd t0, 0(s1)
	add t0, s1, 32
	ld t0, 0(t0)
	add t0, t0, -1
	add t1, s1, 32
	sd t0, 0(t1)
	li t0, 16
	sub t0, s1, t0
	ld a0, 0(t0)
	call putchar
	j .L1506
.L1508:
	mv s1, s2
.L1509:
	ld t0, 0(s1)
	sext.w t1, t0
	bnez t1, .L1740
.L1510:
	add t1, s1, -24
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1512
	add t1, t1, -1
	add t2, s1, -24
	sd t1, 0(t2)
	j .L1510
.L1512:
	li t1, 16
	sub t1, s1, t1
.L1513:
	ld t2, 0(t1)
	sext.w t3, t2
	beqz t3, .L1515
	add t2, t2, -1
	sd t2, 0(t1)
	j .L1513
.L1515:
	li t1, 8
	sub t1, s1, t1
.L1516:
	ld t2, 0(t1)
	sext.w t3, t2
	bnez t3, .L1739
.L1517:
	sext.w t1, t0
	bnez t1, .L1738
.L1518:
	add t0, s1, 8
	ld t0, 0(t0)
	sext.w t1, t0
	bnez t1, .L1737
.L1519:
	add t0, s1, 16
	ld t0, 0(t0)
	sext.w t1, t0
	beqz t1, .L1521
	add t0, t0, -1
	add t1, s1, 16
	sd t0, 0(t1)
	j .L1519
.L1521:
	add t0, s1, 40
.L1522:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1536
.L1523:
	add t1, t0, 8
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L1535
.L1524:
	add t1, t0, 16
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L1534
.L1525:
	add t1, t0, 24
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L1533
.L1526:
	add t1, t0, 32
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L1532
.L1527:
	add t1, t0, 40
	ld t1, 0(t1)
	sext.w t2, t1
	bnez t2, .L1531
.L1528:
	add t1, t0, 48
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1530
	add t1, t1, -1
	add t2, t0, 48
	sd t1, 0(t2)
	j .L1528
.L1530:
	add t0, t0, 72
	j .L1522
.L1531:
	add t1, t1, -1
	add t2, t0, 40
	sd t1, 0(t2)
	j .L1527
.L1532:
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L1526
.L1533:
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L1525
.L1534:
	add t1, t1, -1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L1524
.L1535:
	add t1, t1, -1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L1523
.L1536:
	add t0, t0, -72
.L1537:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1539
	add t0, t0, -72
	j .L1537
.L1539:
	add t0, t0, 72
.L1540:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1544
.L1541:
	add t1, t0, 40
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1543
	add t1, t1, -1
	add t2, t0, 40
	sd t1, 0(t2)
	j .L1541
.L1543:
	add t0, t0, 72
	j .L1540
.L1544:
	add t1, t0, -72
	mv t0, t1
.L1546:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1548
	add t0, t0, -72
	j .L1546
.L1548:
	mv t1, t0
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 11
	add t1, t1, 8
	sd t0, 0(t1)
.L1550:
	ld t0, 0(t2)
	sext.w t1, t0
	beqz t1, .L1555
	add t0, t0, -1
	sd t0, 0(t2)
	mv t0, t2
.L1553:
	ld t1, 0(t0)
	add t2, t0, 72
	sext.w t3, t1
	beqz t3, .L1550
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 72
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L1553
.L1555:
	add t0, t2, 32
	ld t0, 0(t0)
	add t0, t0, 1
	add t1, t2, 32
	sd t0, 0(t1)
	add t0, t2, 104
	ld t0, 0(t0)
	add t0, t0, 1
	add t1, t2, 104
	sd t0, 0(t1)
	li t0, 8
	sub t0, t2, t0
.L1556:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1558
	add t0, t0, -72
	j .L1556
.L1558:
	add t0, t0, 56
.L1559:
	ld t1, 0(t0)
	add t2, t0, -56
	sext.w t3, t1
	beqz t3, .L1561
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -56
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -56
	sd t1, 0(t2)
	j .L1559
.L1561:
	mv t0, t2
.L1562:
	ld t1, 0(t0)
	add t2, t0, 56
	sext.w t3, t1
	beqz t3, .L1583
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 56
	ld t2, 0(t1)
	add t1, t2, 1
	add t2, t2, 1
	add t3, t0, 56
	sd t2, 0(t3)
.L1564:
	sext.w t2, t1
	beqz t2, .L1566
	mv t2, t1
	add t1, t1, -1
	add t2, t2, -1
	add t3, t0, 56
	sd t2, 0(t3)
	j .L1564
.L1566:
	add t0, t0, 72
.L1567:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1569
	add t0, t0, 72
	j .L1567
.L1569:
	li t1, 72
	sub t0, t0, t1
.L1570:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1562
	add t0, t0, 56
.L1572:
	ld t1, 0(t0)
	add t2, t0, -48
	sext.w t3, t1
	beqz t3, .L1574
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -48
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -48
	sd t1, 0(t2)
	j .L1572
.L1574:
	mv t0, t2
.L1575:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1582
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 48
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 48
	sd t1, 0(t2)
	li t1, 8
	sub t0, t0, t1
.L1577:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L1581
.L1578:
	add t1, t0, 56
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1580
	add t1, t1, -1
	add t2, t0, 56
	sd t1, 0(t2)
	j .L1578
.L1580:
	add t1, t1, 1
	add t2, t0, 56
	sd t1, 0(t2)
	add t0, t0, 80
	j .L1575
.L1581:
	add t0, t0, -72
	j .L1577
.L1582:
	li t1, 80
	sub t0, t0, t1
	j .L1570
.L1583:
	mv t0, t2
.L1584:
	ld t1, 0(t0)
	add t2, t0, -56
	sext.w t3, t1
	beqz t3, .L1586
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -56
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -56
	sd t1, 0(t2)
	j .L1584
.L1586:
	mv t1, t2
.L1587:
	ld t0, 0(t1)
	add t2, t1, 56
	sext.w t3, t0
	beqz t3, .L1627
	add t0, t0, -1
	sd t0, 0(t1)
	add t0, t1, 56
	ld t0, 0(t0)
	add t0, t0, 1
	add t2, t1, 56
	sd t0, 0(t2)
	add t0, t1, 72
.L1589:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1597
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	add t0, t0, 40
.L1591:
	ld t1, 0(t0)
	add t2, t0, -32
	sext.w t3, t1
	beqz t3, .L1593
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -32
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -32
	sd t1, 0(t2)
	j .L1591
.L1593:
	mv t0, t2
.L1594:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1596
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L1594
.L1596:
	add t0, t0, 64
	j .L1589
.L1597:
	add t1, t0, -16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -16
	sd t1, 0(t2)
	li t1, 72
	sub t0, t0, t1
.L1598:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1603
	add t0, t0, 40
.L1600:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1602
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L1600
.L1602:
	add t0, t0, -112
	j .L1598
.L1603:
	add t0, t0, 72
.L1604:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1606
	add t0, t0, 72
	j .L1604
.L1606:
	li t1, 72
	sub t1, t0, t1
.L1607:
	ld t2, 0(t1)
	add t0, t1, 56
	sext.w t3, t2
	beqz t3, .L1623
.L1608:
	add t3, t1, 8
	ld t3, 0(t3)
	sext.w t4, t3
	beqz t4, .L1610
	add t3, t3, -1
	add t4, t1, 8
	sd t3, 0(t4)
	j .L1608
.L1610:
	add t2, t2, -1
	sd t2, 0(t1)
.L1611:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1619
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -56
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -56
	sd t1, 0(t2)
	li t1, 48
	sub t0, t0, t1
.L1613:
	ld t1, 0(t0)
	add t2, t0, -8
	sext.w t3, t1
	beqz t3, .L1615
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, -1
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -24
	sd t1, 0(t2)
	j .L1613
.L1615:
	mv t0, t2
.L1616:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1618
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L1616
.L1618:
	add t0, t0, 56
	j .L1611
.L1619:
	add t0, t0, -48
.L1620:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1622
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 48
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 48
	sd t1, 0(t2)
	j .L1620
.L1622:
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -8
	sd t1, 0(t2)
	li t1, 80
	sub t1, t0, t1
	j .L1607
.L1623:
	add t0, t1, 56
	ld t0, 0(t0)
	add t0, t0, -1
	add t2, t1, 56
	sd t0, 0(t2)
.L1624:
	add t0, t1, 24
	ld t0, 0(t0)
	sext.w t2, t0
	beqz t2, .L1626
	add t0, t0, -1
	add t2, t1, 24
	sd t0, 0(t2)
	j .L1624
.L1626:
	add t0, t0, 1
	add t2, t1, 24
	sd t0, 0(t2)
	j .L1587
.L1627:
	add t0, t0, 1
	sd t0, 0(t1)
	mv t0, t2
.L1629:
	ld t1, 0(t0)
	add t2, t0, -56
	sext.w t3, t1
	beqz t3, .L1631
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -56
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -56
	sd t1, 0(t2)
	j .L1629
.L1631:
	add t1, t1, 1
	sd t1, 0(t0)
	mv t0, t2
.L1633:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1736
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 56
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 56
	sd t1, 0(t2)
	add t0, t0, 72
.L1635:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1640
	add t0, t0, 40
.L1637:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1639
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L1637
.L1639:
	add t0, t0, 32
	j .L1635
.L1640:
	add t1, t0, -72
	mv t0, t1
.L1642:
	ld t1, 0(t0)
	add t2, t0, 8
	sext.w t3, t1
	beqz t3, .L1657
.L1643:
	add t2, t0, 8
	ld t2, 0(t2)
	sext.w t3, t2
	beqz t3, .L1645
	add t2, t2, -1
	add t3, t0, 8
	sd t2, 0(t3)
	j .L1643
.L1645:
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, 56
.L1646:
	ld t1, 0(t0)
	mv t2, t0
	li t0, 48
	sub t0, t2, t0
	sext.w t3, t1
	bnez t3, .L1650
.L1647:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1649
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 48
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 48
	sd t1, 0(t2)
	j .L1647
.L1649:
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -8
	sd t1, 0(t2)
	li t1, 80
	sub t0, t0, t1
	j .L1642
.L1650:
	add t1, t1, -1
	sd t1, 0(t2)
	add t1, t2, -56
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t2, -56
	sd t1, 0(t2)
.L1651:
	ld t1, 0(t0)
	add t2, t0, -8
	sext.w t3, t1
	beqz t3, .L1653
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, -1
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -24
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -24
	sd t1, 0(t2)
	j .L1651
.L1653:
	mv t0, t2
.L1654:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1656
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L1654
.L1656:
	add t0, t0, 56
	j .L1646
.L1657:
	mv t1, t0
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 5
	add t1, t1, 8
	sd t0, 0(t1)
.L1659:
	ld t0, 0(t2)
	sext.w t1, t0
	beqz t1, .L1664
	add t0, t0, -1
	sd t0, 0(t2)
	mv t0, t2
.L1662:
	ld t1, 0(t0)
	add t2, t0, 72
	sext.w t3, t1
	beqz t3, .L1659
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 72
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L1662
.L1664:
	add t0, t2, 32
	ld t0, 0(t0)
	add t0, t0, 1
	add t1, t2, 32
	sd t0, 0(t1)
	li t0, 8
	sub t0, t2, t0
.L1665:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1667
	add t0, t0, -72
	j .L1665
.L1667:
	add t0, t0, 72
.L1668:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1718
	add t0, t0, 40
.L1670:
	ld t1, 0(t0)
	add t2, t0, -40
	sext.w t3, t1
	beqz t3, .L1672
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -40
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -40
	sd t1, 0(t2)
	j .L1670
.L1672:
	add t1, t1, 1
	sd t1, 0(t0)
	mv t0, t2
.L1674:
	ld t1, 0(t0)
	mv t2, t0
	add t0, t0, 56
	sext.w t3, t1
	beqz t3, .L1689
	add t1, t1, -1
	sd t1, 0(t2)
	add t1, t2, 40
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t2, 40
	sd t1, 0(t2)
.L1676:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1678
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -56
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -56
	sd t1, 0(t2)
	j .L1676
.L1678:
	li t1, 56
	sub t0, t0, t1
.L1679:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1674
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 56
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 56
	sd t1, 0(t2)
	li t1, 72
	sub t0, t0, t1
.L1681:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L1688
.L1682:
	add t1, t0, 32
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1684
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L1682
.L1684:
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	add t0, t0, 72
.L1685:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1687
	add t0, t0, 72
	j .L1685
.L1687:
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L1679
.L1688:
	add t0, t0, -72
	j .L1681
.L1689:
	mv t6, t2
	mv t2, t1
	mv t1, t6
	add t2, t2, 1
	sd t2, 0(t1)
.L1691:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1693
	add t1, t1, -1
	sd t1, 0(t0)
	li t1, 56
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, -1
	sd t1, 0(t2)
	j .L1691
.L1693:
	add t1, t1, 1
	sd t1, 0(t0)
	add t0, t0, -56
.L1694:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1711
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 56
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 56
	sd t1, 0(t2)
	add t0, t0, 40
.L1696:
	ld t1, 0(t0)
	add t2, t0, -40
	sext.w t3, t1
	beqz t3, .L1698
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -40
	sd t1, 0(t2)
	j .L1696
.L1698:
	mv t0, t2
.L1699:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1694
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 40
	sd t1, 0(t2)
	li t1, 72
	sub t0, t0, t1
.L1701:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L1710
.L1702:
	add t1, t0, 24
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1704
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L1702
.L1704:
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	add t0, t0, 72
.L1705:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L1709
.L1706:
	add t1, t0, 8
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1708
	add t1, t1, -1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L1706
.L1708:
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L1699
.L1709:
	add t0, t0, 72
	j .L1705
.L1710:
	li t1, 72
	sub t0, t0, t1
	j .L1701
.L1711:
	add t1, t1, 1
	sd t1, 0(t0)
	add t0, t0, 8
.L1712:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1717
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, -8
.L1714:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1716
	add t0, t0, 72
	j .L1714
.L1716:
	add t0, t0, -64
	j .L1712
.L1717:
	add t0, t0, 64
	j .L1668
.L1718:
	li t1, 72
	sub t1, t0, t1
	mv t0, t1
.L1720:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1722
	add t0, t0, -72
	j .L1720
.L1722:
	mv t1, t0
	mv t0, t1
.L1724:
	add t1, t0, 32
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1726
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L1724
.L1726:
	mv t1, t0
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 5
	add t1, t1, 8
	sd t0, 0(t1)
.L1728:
	ld t0, 0(t2)
	sext.w t1, t0
	beqz t1, .L1733
	add t0, t0, -1
	sd t0, 0(t2)
	mv t0, t2
.L1731:
	ld t1, 0(t0)
	add t2, t0, 72
	sext.w t3, t1
	beqz t3, .L1728
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 72
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L1731
.L1733:
	add t0, t2, 32
	ld t0, 0(t0)
	add t0, t0, -1
	add t1, t2, 32
	sd t0, 0(t1)
	li t0, 8
	sub t0, t2, t0
.L1734:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1633
	li t1, 72
	sub t0, t0, t1
	j .L1734
.L1736:
	add t1, t0, 24
	j .L74
.L1737:
	add t0, t0, -1
	add t1, s1, 8
	sd t0, 0(t1)
	j .L1518
.L1738:
	mv t1, t0
	add t0, t0, -1
	add t1, t1, -1
	sd t1, 0(s1)
	j .L1517
.L1739:
	add t2, t2, -1
	sd t2, 0(t1)
	j .L1516
.L1740:
	add t0, t0, -1
	sd t0, 0(s1)
	add t0, s1, -56
	ld a0, 0(t0)
	call putchar
	j .L1509
.L1741:
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 32
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
.L1742:
	add t1, t0, 16
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L324
	add t1, t1, -1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L1742
.L1744:
	mv t2, t0
	add t0, t0, -1
	add t2, t2, -1
	sd t2, 0(t1)
	j .L75
.L1745:
	add t0, t1, -32
	ld a0, 0(t0)
	call putchar
.L1746:
	ld t0, 0(s1)
	sext.w t0, t0
	beqz t0, .L1750
.L1747:
	add t0, s1, 48
	ld t0, 0(t0)
	sext.w t1, t0
	beqz t1, .L1749
	add t0, t0, -1
	add t1, s1, 48
	sd t0, 0(t1)
	j .L1747
.L1749:
	add s1, s1, 72
	j .L1746
.L1750:
	add t1, s1, -72
	mv t0, t1
.L1752:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1754
	add t0, t0, -72
	j .L1752
.L1754:
	mv t1, t0
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 10
	add t1, t1, 8
	sd t0, 0(t1)
.L1756:
	ld t0, 0(t2)
	sext.w t1, t0
	beqz t1, .L1761
	add t0, t0, -1
	sd t0, 0(t2)
	mv t0, t2
.L1759:
	ld t1, 0(t0)
	add t2, t0, 72
	sext.w t3, t1
	beqz t3, .L1756
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 72
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L1759
.L1761:
	add t0, t2, 40
	ld t0, 0(t0)
	add t0, t0, 1
	add t1, t2, 40
	sd t0, 0(t1)
	add t0, t2, 112
	ld t0, 0(t0)
	add t0, t0, 1
	add t1, t2, 112
	sd t0, 0(t1)
	li t0, 8
	sub t0, t2, t0
.L1762:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1764
	add t0, t0, -72
	j .L1762
.L1764:
	add t0, t0, 64
.L1765:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1767
	add t1, t1, -1
	sd t1, 0(t0)
	li t1, 64
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L1765
.L1767:
	add t0, t0, -64
.L1768:
	ld t1, 0(t0)
	add t2, t0, 64
	sext.w t3, t1
	beqz t3, .L1789
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 64
	ld t2, 0(t1)
	add t1, t2, 1
	add t2, t2, 1
	add t3, t0, 64
	sd t2, 0(t3)
.L1770:
	sext.w t2, t1
	beqz t2, .L1772
	mv t2, t1
	add t1, t1, -1
	add t2, t2, -1
	add t3, t0, 64
	sd t2, 0(t3)
	j .L1770
.L1772:
	add t0, t0, 72
.L1773:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1775
	add t0, t0, 72
	j .L1773
.L1775:
	add t0, t0, -72
.L1776:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1768
	add t0, t0, 64
.L1778:
	ld t1, 0(t0)
	add t2, t0, -56
	sext.w t3, t1
	beqz t3, .L1780
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -56
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -56
	sd t1, 0(t2)
	j .L1778
.L1780:
	mv t0, t2
.L1781:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1788
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 56
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 56
	sd t1, 0(t2)
	li t1, 8
	sub t0, t0, t1
.L1783:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L1787
.L1784:
	add t1, t0, 64
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1786
	add t1, t1, -1
	add t2, t0, 64
	sd t1, 0(t2)
	j .L1784
.L1786:
	add t1, t1, 1
	add t2, t0, 64
	sd t1, 0(t2)
	add t0, t0, 80
	j .L1781
.L1787:
	add t0, t0, -72
	j .L1783
.L1788:
	add t0, t0, -80
	j .L1776
.L1789:
	mv t0, t2
.L1790:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1792
	add t1, t1, -1
	sd t1, 0(t0)
	li t1, 64
	sub t2, t0, t1
	ld t1, 0(t2)
	add t1, t1, 1
	sd t1, 0(t2)
	j .L1790
.L1792:
	add t1, t0, -64
.L1793:
	ld t0, 0(t1)
	add t2, t1, 64
	sext.w t3, t0
	beqz t3, .L1833
	add t0, t0, -1
	sd t0, 0(t1)
	add t0, t1, 64
	ld t0, 0(t0)
	add t0, t0, 1
	add t2, t1, 64
	sd t0, 0(t2)
	add t0, t1, 72
.L1795:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1803
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	add t0, t0, 48
.L1797:
	ld t1, 0(t0)
	add t2, t0, -40
	sext.w t3, t1
	beqz t3, .L1799
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -40
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -40
	sd t1, 0(t2)
	j .L1797
.L1799:
	mv t0, t2
.L1800:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1802
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 40
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 40
	sd t1, 0(t2)
	j .L1800
.L1802:
	add t0, t0, 64
	j .L1795
.L1803:
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -8
	sd t1, 0(t2)
	li t1, 72
	sub t0, t0, t1
.L1804:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1809
	add t0, t0, 48
.L1806:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1808
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L1806
.L1808:
	add t0, t0, -120
	j .L1804
.L1809:
	add t0, t0, 72
.L1810:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1812
	add t0, t0, 72
	j .L1810
.L1812:
	add t1, t0, -72
.L1813:
	ld t2, 0(t1)
	add t0, t1, 64
	sext.w t3, t2
	beqz t3, .L1829
.L1814:
	add t3, t1, 8
	ld t3, 0(t3)
	sext.w t4, t3
	beqz t4, .L1816
	add t3, t3, -1
	add t4, t1, 8
	sd t3, 0(t4)
	j .L1814
.L1816:
	add t2, t2, -1
	sd t2, 0(t1)
.L1817:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1825
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -64
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -64
	sd t1, 0(t2)
	li t1, 56
	sub t0, t0, t1
.L1819:
	ld t1, 0(t0)
	add t2, t0, -8
	sext.w t3, t1
	beqz t3, .L1821
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, -1
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -16
	sd t1, 0(t2)
	j .L1819
.L1821:
	mv t0, t2
.L1822:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1824
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L1822
.L1824:
	add t0, t0, 64
	j .L1817
.L1825:
	add t0, t0, -56
.L1826:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1828
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 56
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 56
	sd t1, 0(t2)
	j .L1826
.L1828:
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -8
	sd t1, 0(t2)
	li t1, 80
	sub t1, t0, t1
	j .L1813
.L1829:
	add t0, t1, 64
	ld t0, 0(t0)
	add t0, t0, -1
	add t2, t1, 64
	sd t0, 0(t2)
.L1830:
	add t0, t1, 24
	ld t0, 0(t0)
	sext.w t2, t0
	beqz t2, .L1832
	add t0, t0, -1
	add t2, t1, 24
	sd t0, 0(t2)
	j .L1830
.L1832:
	add t0, t0, 1
	add t2, t1, 24
	sd t0, 0(t2)
	j .L1793
.L1833:
	add t0, t0, 1
	sd t0, 0(t1)
	mv t0, t2
.L1835:
	ld t1, 0(t0)
	add t2, t0, -64
	sext.w t3, t1
	beqz t3, .L1837
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -64
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -64
	sd t1, 0(t2)
	j .L1835
.L1837:
	add t1, t1, 1
	sd t1, 0(t0)
	mv t0, t2
.L1839:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1943
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 64
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 64
	sd t1, 0(t2)
	add t0, t0, 72
.L1841:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1846
	add t0, t0, 48
.L1843:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1845
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 16
	sd t1, 0(t2)
	j .L1843
.L1845:
	add t0, t0, 24
	j .L1841
.L1846:
	add t1, t0, -72
	mv t0, t1
.L1848:
	ld t1, 0(t0)
	add t2, t0, 8
	sext.w t3, t1
	beqz t3, .L1863
.L1849:
	add t2, t0, 8
	ld t2, 0(t2)
	sext.w t3, t2
	beqz t3, .L1851
	add t2, t2, -1
	add t3, t0, 8
	sd t2, 0(t3)
	j .L1849
.L1851:
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, 64
.L1852:
	ld t1, 0(t0)
	mv t2, t0
	li t0, 56
	sub t0, t2, t0
	sext.w t3, t1
	bnez t3, .L1856
.L1853:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1855
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 56
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 56
	sd t1, 0(t2)
	j .L1853
.L1855:
	add t1, t0, -8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -8
	sd t1, 0(t2)
	li t1, 80
	sub t0, t0, t1
	j .L1848
.L1856:
	add t1, t1, -1
	sd t1, 0(t2)
	add t1, t2, -64
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t2, -64
	sd t1, 0(t2)
.L1857:
	ld t1, 0(t0)
	add t2, t0, -8
	sext.w t3, t1
	beqz t3, .L1859
	add t2, t0, -8
	ld t2, 0(t2)
	add t2, t2, -1
	add t3, t0, -8
	sd t2, 0(t3)
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -16
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -16
	sd t1, 0(t2)
	j .L1857
.L1859:
	mv t0, t2
.L1860:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1862
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L1860
.L1862:
	add t0, t0, 64
	j .L1852
.L1863:
	mv t1, t0
	add t0, t1, 8
	ld t0, 0(t0)
	add t0, t0, 5
	add t1, t1, 8
	sd t0, 0(t1)
.L1865:
	ld t0, 0(t2)
	sext.w t1, t0
	beqz t1, .L1870
	add t0, t0, -1
	sd t0, 0(t2)
	mv t0, t2
.L1868:
	ld t1, 0(t0)
	add t2, t0, 72
	sext.w t3, t1
	beqz t3, .L1865
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 72
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L1868
.L1870:
	add t0, t2, 40
	ld t0, 0(t0)
	add t0, t0, 1
	add t1, t2, 40
	sd t0, 0(t1)
	add t0, t2, 256
	ld t0, 0(t0)
	add t0, t0, 1
	add t1, t2, 256
	sd t0, 0(t1)
	add t0, t2, 208
.L1871:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1873
	add t0, t0, -72
	j .L1871
.L1873:
	add t0, t0, 72
.L1874:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1925
	add t0, t0, 48
.L1876:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1878
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -48
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -48
	sd t1, 0(t2)
	j .L1876
.L1878:
	add t1, t1, 1
	sd t1, 0(t0)
	li t1, 48
	sub t1, t0, t1
	mv t0, t1
.L1880:
	ld t1, 0(t0)
	mv t2, t0
	add t0, t0, 64
	sext.w t3, t1
	beqz t3, .L1895
	add t1, t1, -1
	sd t1, 0(t2)
	add t1, t2, 48
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t2, 48
	sd t1, 0(t2)
.L1882:
	ld t1, 0(t0)
	add t2, t0, -64
	sext.w t3, t1
	beqz t3, .L1884
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -64
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -64
	sd t1, 0(t2)
	j .L1882
.L1884:
	mv t0, t2
.L1885:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1880
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 64
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 64
	sd t1, 0(t2)
	li t1, 72
	sub t0, t0, t1
.L1887:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L1894
.L1888:
	add t1, t0, 32
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1890
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L1888
.L1890:
	add t1, t1, 1
	add t2, t0, 32
	sd t1, 0(t2)
	add t0, t0, 72
.L1891:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1893
	add t0, t0, 72
	j .L1891
.L1893:
	add t1, t0, 8
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L1885
.L1894:
	li t1, 72
	sub t0, t0, t1
	j .L1887
.L1895:
	mv t6, t2
	mv t2, t1
	mv t1, t6
	add t2, t2, 1
	sd t2, 0(t1)
.L1897:
	ld t1, 0(t0)
	add t2, t0, -64
	sext.w t3, t1
	beqz t3, .L1899
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -64
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, -64
	sd t1, 0(t2)
	j .L1897
.L1899:
	add t1, t1, 1
	sd t1, 0(t0)
	mv t0, t2
.L1901:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1918
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 64
	ld t1, 0(t1)
	add t1, t1, -1
	add t2, t0, 64
	sd t1, 0(t2)
	add t0, t0, 48
.L1903:
	ld t1, 0(t0)
	add t2, t0, -48
	sext.w t3, t1
	beqz t3, .L1905
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, -48
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, -48
	sd t1, 0(t2)
	j .L1903
.L1905:
	mv t0, t2
.L1906:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1901
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 48
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 48
	sd t1, 0(t2)
	li t1, 72
	sub t0, t0, t1
.L1908:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L1917
.L1909:
	add t1, t0, 24
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1911
	add t1, t1, -1
	add t2, t0, 24
	sd t1, 0(t2)
	j .L1909
.L1911:
	add t1, t1, 1
	add t2, t0, 24
	sd t1, 0(t2)
	add t0, t0, 72
.L1912:
	ld t1, 0(t0)
	sext.w t1, t1
	bnez t1, .L1916
.L1913:
	add t1, t0, 8
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1915
	add t1, t1, -1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L1913
.L1915:
	add t1, t1, 1
	add t2, t0, 8
	sd t1, 0(t2)
	j .L1906
.L1916:
	add t0, t0, 72
	j .L1912
.L1917:
	add t0, t0, -72
	j .L1908
.L1918:
	add t1, t1, 1
	sd t1, 0(t0)
	add t0, t0, 8
.L1919:
	ld t1, 0(t0)
	sext.w t2, t1
	beqz t2, .L1924
	add t1, t1, -1
	sd t1, 0(t0)
	add t0, t0, -8
.L1921:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1923
	add t0, t0, 72
	j .L1921
.L1923:
	add t0, t0, -64
	j .L1919
.L1924:
	add t0, t0, 64
	j .L1874
.L1925:
	add t1, t0, -72
	mv t0, t1
.L1927:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1929
	add t0, t0, -72
	j .L1927
.L1929:
	mv t1, t0
	mv t0, t1
.L1931:
	add t1, t0, 32
	ld t1, 0(t1)
	sext.w t2, t1
	beqz t2, .L1933
	add t1, t1, -1
	add t2, t0, 32
	sd t1, 0(t2)
	j .L1931
.L1933:
	mv t1, t0
	add t2, t1, 8
	add t0, t1, 8
	ld t0, 0(t0)
	add t3, t0, 4
	add t4, t1, 8
	sd t3, 0(t4)
	add t0, t0, 5
	add t1, t1, 8
	sd t0, 0(t1)
.L1935:
	ld t0, 0(t2)
	sext.w t1, t0
	beqz t1, .L1940
	add t0, t0, -1
	sd t0, 0(t2)
	mv t0, t2
.L1938:
	ld t1, 0(t0)
	add t2, t0, 72
	sext.w t3, t1
	beqz t3, .L1935
	add t1, t1, -1
	sd t1, 0(t0)
	add t1, t0, 72
	ld t1, 0(t1)
	add t1, t1, 1
	add t2, t0, 72
	sd t1, 0(t2)
	j .L1938
.L1940:
	add t0, t2, 40
	ld t0, 0(t0)
	add t0, t0, -1
	add t1, t2, 40
	sd t0, 0(t1)
	add t0, t2, 256
	ld t0, 0(t0)
	add t0, t0, -1
	add t1, t2, 256
	sd t0, 0(t1)
	add t0, t2, 208
.L1941:
	ld t1, 0(t0)
	sext.w t1, t1
	beqz t1, .L1839
	li t1, 72
	sub t0, t0, t1
	j .L1941
.L1943:
	add t0, t0, 24
	j .L43
.L1944:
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
