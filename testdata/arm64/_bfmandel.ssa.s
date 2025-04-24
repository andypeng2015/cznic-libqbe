.text
.balign 16
.globl main
main:
	hint	#34
	mov	x16, #4112
	sub	sp, sp, x16
	stp	x29, x30, [sp, -16]!
	mov	x29, sp
	str	x19, [x29, 4120]
	str	x20, [x29, 4112]
	mov	x2, #4096
	mov	x1, #0
	add	x0, x29, #16
	bl	memset
	add	x0, x29, #16
	ldr	x0, [x0]
	mov	x1, #13
	add	x0, x0, x1
	add	x1, x29, #16
	str	x0, [x1]
	add	x0, x29, #16
.L1:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L3
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #2
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #5
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #2
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #48
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #48
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1
.L3:
	mov	x2, x0
	mov	x0, #40
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x1, #6
	add	x0, x0, x1
	mov	x1, #40
	add	x1, x2, x1
	str	x0, [x1]
	mov	x0, #48
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x1, #-3
	add	x0, x0, x1
	mov	x1, #48
	add	x1, x2, x1
	str	x0, [x1]
	mov	x0, #128
	add	x0, x2, x0
	mov	x1, #128
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #15
	add	x1, x1, x3
	mov	x3, #128
	add	x2, x2, x3
	str	x1, [x2]
.L5:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L12
.L6:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L8
	mov	x1, #72
	add	x0, x0, x1
	b	.L6
.L8:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
.L9:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L11
	mov	x1, #-72
	add	x0, x0, x1
	b	.L9
.L11:
	mov	x2, x0
	mov	x0, #72
	add	x0, x2, x0
	mov	x1, #72
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #-1
	add	x1, x1, x3
	mov	x3, #72
	add	x2, x2, x3
	str	x1, [x2]
	b	.L5
.L12:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
.L13:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L17
.L14:
	mov	x1, #64
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L16
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #64
	add	x2, x0, x2
	str	x1, [x2]
	b	.L14
.L16:
	mov	x1, #72
	add	x0, x0, x1
	b	.L13
.L17:
	mov	x1, #-72
	add	x1, x0, x1
	mov	x0, x1
.L19:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L21
	mov	x1, #-72
	add	x0, x0, x1
	b	.L19
.L21:
	mov	x1, x0
	mov	x0, x1
.L23:
	mov	x1, #64
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L25
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #64
	add	x2, x0, x2
	str	x1, [x2]
	b	.L23
.L25:
	mov	x18, x0
	mov	x0, x1
	mov	x1, x18
	mov	x2, #1
	add	x0, x0, x2
	mov	x2, #64
	add	x2, x1, x2
	str	x0, [x2]
	mov	x0, #8
	add	x2, x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #5
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
.L27:
	ldr	x0, [x2]
	cmp	w0, #0
	beq	.L32
	mov	x1, #-1
	add	x0, x0, x1
	str	x0, [x2]
	mov	x0, x2
.L30:
	ldr	x1, [x0]
	mov	x2, #72
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L27
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L30
.L32:
	mov	x0, #56
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x1, #1
	add	x0, x0, x1
	mov	x1, #56
	add	x1, x2, x1
	str	x0, [x1]
	mov	x0, #272
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x1, #1
	add	x0, x0, x1
	mov	x1, #272
	add	x1, x2, x1
	str	x0, [x1]
	mov	x0, #136
	add	x2, x2, x0
	mov	x1, x2
.L34:
	ldr	x0, [x1]
	cmp	w0, #0
	beq	.L36
	mov	x0, #-72
	add	x1, x1, x0
	b	.L34
.L36:
	mov	x2, x1
	mov	x0, #24
	add	x0, x2, x0
	mov	x1, x2
.L39:
	mov	x2, #24
	add	x2, x1, x2
	ldr	x2, [x2]
	cmp	w2, #0
	beq	.L41
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #24
	add	x3, x1, x3
	str	x2, [x3]
	b	.L39
.L41:
	mov	x18, x1
	mov	x1, x2
	mov	x2, x18
	mov	x3, #1
	add	x1, x1, x3
	mov	x3, #24
	add	x2, x2, x3
	str	x1, [x2]
.L43:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1944
	mov	x1, #48
	add	x0, x0, x1
.L45:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L49
.L46:
	mov	x1, #56
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L48
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #56
	add	x2, x0, x2
	str	x1, [x2]
	b	.L46
.L48:
	mov	x1, #72
	add	x0, x0, x1
	b	.L45
.L49:
	mov	x1, #-72
	add	x1, x0, x1
	mov	x0, x1
.L51:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L53
	mov	x1, #-72
	add	x0, x0, x1
	b	.L51
.L53:
	mov	x1, x0
	mov	x0, x1
.L55:
	mov	x1, #56
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L57
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #56
	add	x2, x0, x2
	str	x1, [x2]
	b	.L55
.L57:
	mov	x18, x0
	mov	x0, x1
	mov	x1, x18
	mov	x2, #1
	add	x0, x0, x2
	mov	x2, #56
	add	x2, x1, x2
	str	x0, [x2]
	mov	x0, #8
	add	x2, x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #4
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
.L59:
	ldr	x0, [x2]
	cmp	w0, #0
	beq	.L64
	mov	x1, #-1
	add	x0, x0, x1
	str	x0, [x2]
	mov	x0, x2
.L62:
	ldr	x1, [x0]
	mov	x2, #72
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L59
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L62
.L64:
	mov	x1, #48
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #1
	add	x1, x1, x3
	mov	x3, #48
	add	x3, x2, x3
	str	x1, [x3]
	mov	x1, #7
	add	x0, x0, x1
	str	x0, [x2]
.L65:
	ldr	x0, [x2]
	cmp	w0, #0
	beq	.L70
	mov	x1, #-1
	add	x0, x0, x1
	str	x0, [x2]
	mov	x0, x2
.L68:
	ldr	x1, [x0]
	mov	x2, #72
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L65
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L68
.L70:
	mov	x0, #48
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x1, #1
	add	x0, x0, x1
	mov	x1, #48
	add	x1, x2, x1
	str	x0, [x1]
	mov	x0, #80
	sub	x0, x2, x0
.L71:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L73
	mov	x1, #-72
	add	x0, x0, x1
	b	.L71
.L73:
	mov	x1, #24
	add	x1, x0, x1
.L74:
	ldr	x0, [x1]
	mov	x2, #48
	add	x19, x1, x2
	cmp	w0, #0
	beq	.L1745
.L75:
	cmp	w0, #0
	bne	.L1744
.L76:
	ldr	x0, [x19]
	cmp	w0, #0
	beq	.L84
	mov	x0, #56
	add	x0, x19, x0
.L78:
	ldr	x1, [x0]
	mov	x2, #-48
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L80
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-48
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-48
	add	x2, x0, x2
	str	x1, [x2]
	b	.L78
.L80:
	mov	x0, x2
.L81:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L83
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #48
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #48
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L81
.L83:
	mov	x1, #64
	add	x19, x0, x1
	b	.L76
.L84:
	mov	x0, #-72
	add	x0, x19, x0
.L85:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L87
	mov	x1, #-72
	add	x0, x0, x1
	b	.L85
.L87:
	mov	x1, #72
	add	x0, x0, x1
.L88:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L96
	mov	x1, #64
	add	x0, x0, x1
.L90:
	ldr	x1, [x0]
	mov	x2, #-56
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L92
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-56
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-56
	add	x2, x0, x2
	str	x1, [x2]
	b	.L90
.L92:
	mov	x0, x2
.L93:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L95
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #56
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #56
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L93
.L95:
	mov	x1, #64
	add	x0, x0, x1
	b	.L88
.L96:
	mov	x1, #-72
	add	x0, x0, x1
.L97:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L99
	mov	x1, #72
	sub	x0, x0, x1
	b	.L97
.L99:
	mov	x1, #56
	add	x0, x0, x1
.L100:
	ldr	x1, [x0]
	mov	x2, #-56
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L102
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-56
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-56
	add	x2, x0, x2
	str	x1, [x2]
	b	.L100
.L102:
	mov	x0, x2
.L103:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L105
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #56
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #56
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L103
.L105:
	mov	x2, x0
	mov	x0, #72
	add	x0, x2, x0
	mov	x1, #72
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #15
	add	x1, x1, x3
	mov	x3, #72
	add	x2, x2, x3
	str	x1, [x2]
.L107:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L132
.L108:
	ldr	x2, [x0]
	mov	x1, #72
	add	x1, x0, x1
	cmp	w2, #0
	beq	.L110
	mov	x0, x1
	b	.L108
.L110:
	mov	x1, #1
	add	x1, x2, x1
	str	x1, [x0]
.L111:
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L131
.L112:
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L130
.L113:
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L129
.L114:
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L128
.L115:
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L127
.L116:
	mov	x1, #48
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L126
.L117:
	mov	x1, #56
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L125
.L118:
	mov	x1, #64
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L124
.L119:
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L123
.L120:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L122
	mov	x1, #-72
	add	x0, x0, x1
	b	.L120
.L122:
	mov	x2, x0
	mov	x0, #72
	add	x0, x2, x0
	mov	x1, #72
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #-1
	add	x1, x1, x3
	mov	x3, #72
	add	x2, x2, x3
	str	x1, [x2]
	b	.L107
.L123:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L119
.L124:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #64
	add	x2, x0, x2
	str	x1, [x2]
	b	.L118
.L125:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #56
	add	x2, x0, x2
	str	x1, [x2]
	b	.L117
.L126:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #48
	add	x2, x0, x2
	str	x1, [x2]
	b	.L116
.L127:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L115
.L128:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L114
.L129:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L113
.L130:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L112
.L131:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L111
.L132:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
.L133:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L135
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
	b	.L133
.L135:
	mov	x1, #-72
	add	x0, x0, x1
.L136:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L138
	mov	x1, #-72
	add	x0, x0, x1
	b	.L136
.L138:
	mov	x1, #72
	add	x0, x0, x1
.L139:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L168
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #40
	add	x0, x0, x1
.L141:
	ldr	x1, [x0]
	mov	x2, #-32
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L143
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L141
.L143:
	mov	x0, x2
.L144:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L157
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #8
	sub	x0, x0, x1
.L146:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L154
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x0, x0, x1
.L148:
	ldr	x1, [x0]
	mov	x2, #-16
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L150
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L148
.L150:
	mov	x0, x2
.L151:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L153
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L151
.L153:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x0, x0, x1
	b	.L146
.L154:
	mov	x1, #-64
	add	x0, x0, x1
.L155:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L144
	mov	x1, #-72
	add	x0, x0, x1
	b	.L155
.L157:
	mov	x1, #72
	add	x0, x0, x1
.L158:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L160
	mov	x1, #72
	add	x0, x0, x1
	b	.L158
.L160:
	mov	x1, #72
	sub	x0, x0, x1
.L161:
	ldr	x1, [x0]
	mov	x2, #8
	add	x0, x0, x2
	cmp	w1, #0
	beq	.L165
.L162:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L164
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L162
.L164:
	mov	x1, #-80
	add	x0, x0, x1
	b	.L161
.L165:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L167
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L165
.L167:
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #56
	add	x0, x0, x1
	b	.L139
.L168:
	mov	x1, #-72
	add	x0, x0, x1
.L169:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L185
.L170:
	mov	x2, #8
	add	x2, x0, x2
	ldr	x2, [x2]
	cmp	w2, #0
	beq	.L172
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #8
	add	x3, x0, x3
	str	x2, [x3]
	b	.L170
.L172:
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x0, x0, x1
.L173:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L181
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #24
	sub	x0, x0, x1
.L175:
	ldr	x1, [x0]
	mov	x2, #-8
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L177
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-48
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-48
	add	x2, x0, x2
	str	x1, [x2]
	b	.L175
.L177:
	mov	x0, x2
.L178:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L180
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L178
.L180:
	mov	x1, #32
	add	x0, x0, x1
	b	.L173
.L181:
	mov	x1, #-24
	add	x0, x0, x1
.L182:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L184
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L182
.L184:
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #80
	sub	x0, x0, x1
	b	.L169
.L185:
	mov	x1, #72
	add	x0, x0, x1
.L186:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L188
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
	b	.L186
.L188:
	mov	x1, #-72
	add	x0, x0, x1
.L189:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L191
	mov	x1, #-72
	add	x0, x0, x1
	b	.L189
.L191:
	mov	x1, #72
	add	x0, x0, x1
.L192:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L221
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #48
	add	x0, x0, x1
.L194:
	ldr	x1, [x0]
	mov	x2, #-40
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L196
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L194
.L196:
	mov	x0, x2
.L197:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L210
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #8
	sub	x0, x0, x1
.L199:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L207
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x0, x0, x1
.L201:
	ldr	x1, [x0]
	mov	x2, #-24
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L203
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L201
.L203:
	mov	x0, x2
.L204:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L206
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L204
.L206:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x0, x0, x1
	b	.L199
.L207:
	mov	x1, #-64
	add	x0, x0, x1
.L208:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L197
	mov	x1, #-72
	add	x0, x0, x1
	b	.L208
.L210:
	mov	x1, #72
	add	x0, x0, x1
.L211:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L213
	mov	x1, #72
	add	x0, x0, x1
	b	.L211
.L213:
	mov	x1, #-72
	add	x0, x0, x1
.L214:
	ldr	x1, [x0]
	mov	x2, #16
	add	x0, x0, x2
	cmp	w1, #0
	beq	.L218
.L215:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L217
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L215
.L217:
	mov	x1, #-88
	add	x0, x0, x1
	b	.L214
.L218:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L220
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L218
.L220:
	mov	x1, #-16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-16
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #48
	add	x0, x0, x1
	b	.L192
.L221:
	mov	x1, #-72
	add	x0, x0, x1
.L222:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L238
.L223:
	mov	x2, #8
	add	x2, x0, x2
	ldr	x2, [x2]
	cmp	w2, #0
	beq	.L225
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #8
	add	x3, x0, x3
	str	x2, [x3]
	b	.L223
.L225:
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x0, x0, x1
.L226:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L234
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #24
	sub	x0, x0, x1
.L228:
	ldr	x1, [x0]
	mov	x2, #-8
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L230
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-48
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-48
	add	x2, x0, x2
	str	x1, [x2]
	b	.L228
.L230:
	mov	x0, x2
.L231:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L233
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L231
.L233:
	mov	x1, #32
	add	x0, x0, x1
	b	.L226
.L234:
	mov	x1, #-24
	add	x0, x0, x1
.L235:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L237
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L235
.L237:
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #80
	sub	x0, x0, x1
	b	.L222
.L238:
	mov	x1, #72
	add	x0, x0, x1
.L239:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L244
	mov	x1, #32
	add	x0, x0, x1
.L241:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L243
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-288
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-288
	add	x2, x0, x2
	str	x1, [x2]
	b	.L241
.L243:
	mov	x1, #40
	add	x0, x0, x1
	b	.L239
.L244:
	mov	x1, #-72
	add	x2, x0, x1
	mov	x0, x2
.L246:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L248
	mov	x1, #-72
	add	x0, x0, x1
	b	.L246
.L248:
	mov	x2, x0
	mov	x0, #72
	add	x0, x2, x0
	mov	x1, #72
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #15
	add	x1, x1, x3
	mov	x3, #72
	add	x2, x2, x3
	str	x1, [x2]
.L250:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L259
.L251:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L253
	mov	x1, #72
	add	x0, x0, x1
	b	.L251
.L253:
	mov	x1, #-72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-72
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #144
	sub	x2, x0, x1
	mov	x0, x2
.L255:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L257
	mov	x1, #-72
	add	x0, x0, x1
	b	.L255
.L257:
	mov	x2, x0
	mov	x0, #72
	add	x0, x2, x0
	mov	x1, #72
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #-1
	add	x1, x1, x3
	mov	x3, #72
	add	x2, x2, x3
	str	x1, [x2]
	b	.L250
.L259:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #168
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #168
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #144
	add	x0, x0, x1
.L260:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L262
	mov	x1, #72
	sub	x0, x0, x1
	b	.L260
.L262:
	mov	x1, #72
	add	x0, x0, x1
.L263:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L314
	mov	x1, #24
	add	x0, x0, x1
.L265:
	ldr	x1, [x0]
	mov	x2, #-24
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L267
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L265
.L267:
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x0]
	mov	x0, x2
.L269:
	ldr	x1, [x0]
	mov	x2, x0
	mov	x0, #32
	add	x0, x2, x0
	cmp	w1, #0
	beq	.L284
	mov	x3, #-1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #24
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #-1
	add	x1, x1, x3
	mov	x3, #24
	add	x2, x2, x3
	str	x1, [x2]
.L271:
	ldr	x1, [x0]
	mov	x2, #-32
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L273
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L271
.L273:
	mov	x0, x2
.L274:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L269
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	sub	x0, x0, x1
.L276:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L283
.L277:
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L279
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L277
.L279:
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
.L280:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L282
	mov	x1, #72
	add	x0, x0, x1
	b	.L280
.L282:
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L274
.L283:
	mov	x1, #72
	sub	x0, x0, x1
	b	.L276
.L284:
	mov	x18, x2
	mov	x2, x1
	mov	x1, x18
	mov	x3, #1
	add	x2, x2, x3
	str	x2, [x1]
.L286:
	ldr	x1, [x0]
	mov	x2, #-32
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L288
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L286
.L288:
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x0]
	mov	x0, x2
.L290:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L307
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #24
	add	x0, x0, x1
.L292:
	ldr	x1, [x0]
	mov	x2, #-24
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L294
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L292
.L294:
	mov	x0, x2
.L295:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L290
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	sub	x0, x0, x1
.L297:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L306
.L298:
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L300
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L298
.L300:
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
.L301:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L305
.L302:
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L304
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L302
.L304:
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L295
.L305:
	mov	x1, #72
	add	x0, x0, x1
	b	.L301
.L306:
	mov	x1, #-72
	add	x0, x0, x1
	b	.L297
.L307:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x0, x0, x1
.L308:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L313
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-8
	add	x0, x0, x1
.L310:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L312
	mov	x1, #72
	add	x0, x0, x1
	b	.L310
.L312:
	mov	x1, #64
	sub	x0, x0, x1
	b	.L308
.L313:
	mov	x1, #64
	add	x0, x0, x1
	b	.L263
.L314:
	mov	x1, #-72
	add	x0, x0, x1
.L315:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L317
	mov	x1, #-72
	add	x0, x0, x1
	b	.L315
.L317:
	mov	x1, #-56
	add	x0, x0, x1
.L318:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L320
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L318
.L320:
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #19
	add	x2, x1, x2
	mov	x3, #72
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #26
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #88
	add	x0, x0, x1
.L321:
	ldr	x1, [x0]
	mov	x2, #-32
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L323
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L321
.L323:
	mov	x0, x2
.L324:
	ldr	x1, [x0]
	mov	x2, #16
	add	x2, x0, x2
	cmp	w1, #0
	bne	.L1741
.L325:
	ldr	x0, [x2]
	cmp	w0, #0
	beq	.L1502
	mov	x0, #-56
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x1, #1
	add	x0, x0, x1
	mov	x1, #-56
	add	x1, x2, x1
	str	x0, [x1]
	mov	x0, #64
	sub	x0, x2, x0
.L327:
	ldr	x2, [x0]
	mov	x1, #8
	add	x1, x0, x1
	cmp	w2, #0
	beq	.L332
	mov	x3, #-1
	add	x2, x2, x3
	str	x2, [x0]
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #1
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #24
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #1
	add	x2, x2, x3
	mov	x3, #24
	add	x3, x0, x3
	str	x2, [x3]
.L329:
	mov	x2, #8
	add	x2, x0, x2
	ldr	x2, [x2]
	cmp	w2, #0
	beq	.L331
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #8
	add	x3, x0, x3
	str	x2, [x3]
	b	.L329
.L331:
	mov	x0, x1
	b	.L327
.L332:
	mov	x0, x1
.L333:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L338
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-16
	add	x0, x0, x1
.L335:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L337
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L335
.L337:
	mov	x1, #24
	add	x0, x0, x1
	b	.L333
.L338:
	mov	x1, #104
	add	x0, x0, x1
.L339:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L347
.L340:
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L346
.L341:
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L345
.L342:
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L344
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L342
.L344:
	mov	x1, #72
	add	x0, x0, x1
	b	.L339
.L345:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L341
.L346:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L340
.L347:
	mov	x1, #-72
	add	x0, x0, x1
.L348:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L1501
.L349:
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L351
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L349
.L351:
	mov	x1, #72
	add	x0, x0, x1
.L352:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L360
	mov	x1, #40
	add	x0, x0, x1
.L354:
	ldr	x1, [x0]
	mov	x2, #-32
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L356
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L354
.L356:
	mov	x0, x2
.L357:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L359
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L357
.L359:
	mov	x1, #64
	add	x0, x0, x1
	b	.L352
.L360:
	mov	x1, #-72
	add	x0, x0, x1
.L361:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L363
	mov	x1, #-72
	add	x0, x0, x1
	b	.L361
.L363:
	mov	x1, #72
	add	x0, x0, x1
.L364:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L369
	mov	x1, #16
	add	x0, x0, x1
.L366:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L368
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L366
.L368:
	mov	x1, #56
	add	x0, x0, x1
	b	.L364
.L369:
	mov	x1, #-72
	add	x2, x0, x1
	mov	x0, x2
.L371:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L373
	mov	x1, #-72
	add	x0, x0, x1
	b	.L371
.L373:
	mov	x2, x0
	mov	x0, #72
	add	x0, x2, x0
	mov	x1, #72
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #15
	add	x1, x1, x3
	mov	x3, #72
	add	x2, x2, x3
	str	x1, [x2]
.L375:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L400
.L376:
	ldr	x2, [x0]
	mov	x1, #72
	add	x1, x0, x1
	cmp	w2, #0
	beq	.L378
	mov	x0, x1
	b	.L376
.L378:
	mov	x1, #1
	add	x1, x2, x1
	str	x1, [x0]
.L379:
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L399
.L380:
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L398
.L381:
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L397
.L382:
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L396
.L383:
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L395
.L384:
	mov	x1, #48
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L394
.L385:
	mov	x1, #56
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L393
.L386:
	mov	x1, #64
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L392
.L387:
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L391
.L388:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L390
	mov	x1, #-72
	add	x0, x0, x1
	b	.L388
.L390:
	mov	x2, x0
	mov	x0, #72
	add	x0, x2, x0
	mov	x1, #72
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #-1
	add	x1, x1, x3
	mov	x3, #72
	add	x2, x2, x3
	str	x1, [x2]
	b	.L375
.L391:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L387
.L392:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #64
	add	x2, x0, x2
	str	x1, [x2]
	b	.L386
.L393:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #56
	add	x2, x0, x2
	str	x1, [x2]
	b	.L385
.L394:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #48
	add	x2, x0, x2
	str	x1, [x2]
	b	.L384
.L395:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L383
.L396:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L382
.L397:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L381
.L398:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L380
.L399:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L379
.L400:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
.L401:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L403
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
	b	.L401
.L403:
	mov	x1, #72
	sub	x0, x0, x1
.L404:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L406
	mov	x1, #-72
	add	x0, x0, x1
	b	.L404
.L406:
	mov	x1, #72
	add	x0, x0, x1
.L407:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L436
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #48
	add	x0, x0, x1
.L409:
	ldr	x1, [x0]
	mov	x2, #-40
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L411
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L409
.L411:
	mov	x0, x2
.L412:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L425
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #8
	sub	x0, x0, x1
.L414:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L422
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x0, x0, x1
.L416:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L418
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L416
.L418:
	mov	x1, #16
	sub	x0, x0, x1
.L419:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L421
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L419
.L421:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x0, x0, x1
	b	.L414
.L422:
	mov	x1, #-64
	add	x0, x0, x1
.L423:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L412
	mov	x1, #-72
	add	x0, x0, x1
	b	.L423
.L425:
	mov	x1, #72
	add	x0, x0, x1
.L426:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L428
	mov	x1, #72
	add	x0, x0, x1
	b	.L426
.L428:
	mov	x1, #-72
	add	x0, x0, x1
.L429:
	ldr	x1, [x0]
	mov	x2, #8
	add	x0, x0, x2
	cmp	w1, #0
	beq	.L433
.L430:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L432
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L430
.L432:
	mov	x1, #-80
	add	x0, x0, x1
	b	.L429
.L433:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L435
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L433
.L435:
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #56
	add	x0, x0, x1
	b	.L407
.L436:
	mov	x1, #-72
	add	x0, x0, x1
.L437:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L453
.L438:
	mov	x2, #8
	add	x2, x0, x2
	ldr	x2, [x2]
	cmp	w2, #0
	beq	.L440
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #8
	add	x3, x0, x3
	str	x2, [x3]
	b	.L438
.L440:
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x0, x0, x1
.L441:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L449
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #16
	sub	x0, x0, x1
.L443:
	ldr	x1, [x0]
	mov	x2, #-8
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L445
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-56
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-56
	add	x2, x0, x2
	str	x1, [x2]
	b	.L443
.L445:
	mov	x0, x2
.L446:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L448
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L446
.L448:
	mov	x1, #24
	add	x0, x0, x1
	b	.L441
.L449:
	mov	x1, #-16
	add	x0, x0, x1
.L450:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L452
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L450
.L452:
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #80
	sub	x0, x0, x1
	b	.L437
.L453:
	mov	x1, #72
	add	x0, x0, x1
.L454:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L462
	mov	x1, #48
	add	x0, x0, x1
.L456:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L458
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #40
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L456
.L458:
	mov	x1, #-40
	add	x0, x0, x1
.L459:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L461
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L459
.L461:
	mov	x1, #64
	add	x0, x0, x1
	b	.L454
.L462:
	mov	x1, #-72
	add	x0, x0, x1
.L463:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L465
	mov	x1, #-72
	add	x0, x0, x1
	b	.L463
.L465:
	mov	x1, #72
	add	x0, x0, x1
.L466:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L468
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
	b	.L466
.L468:
	mov	x1, #-72
	add	x0, x0, x1
.L469:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L471
	mov	x1, #-72
	add	x0, x0, x1
	b	.L469
.L471:
	mov	x1, #72
	add	x0, x0, x1
.L472:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L501
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #48
	add	x0, x0, x1
.L474:
	ldr	x1, [x0]
	mov	x2, #-40
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L476
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L474
.L476:
	mov	x0, x2
.L477:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L490
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #8
	sub	x0, x0, x1
.L479:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L487
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x0, x0, x1
.L481:
	ldr	x1, [x0]
	mov	x2, #-16
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L483
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L481
.L483:
	mov	x0, x2
.L484:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L486
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L484
.L486:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x0, x0, x1
	b	.L479
.L487:
	mov	x1, #-64
	add	x0, x0, x1
.L488:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L477
	mov	x1, #-72
	add	x0, x0, x1
	b	.L488
.L490:
	mov	x1, #72
	add	x0, x0, x1
.L491:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L493
	mov	x1, #72
	add	x0, x0, x1
	b	.L491
.L493:
	mov	x1, #-72
	add	x0, x0, x1
.L494:
	ldr	x1, [x0]
	mov	x2, #8
	add	x0, x0, x2
	cmp	w1, #0
	beq	.L498
.L495:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L497
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L495
.L497:
	mov	x1, #-80
	add	x0, x0, x1
	b	.L494
.L498:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L500
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L498
.L500:
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #56
	add	x0, x0, x1
	b	.L472
.L501:
	mov	x1, #-72
	add	x0, x0, x1
.L502:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L518
.L503:
	mov	x2, #8
	add	x2, x0, x2
	ldr	x2, [x2]
	cmp	w2, #0
	beq	.L505
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #8
	add	x3, x0, x3
	str	x2, [x3]
	b	.L503
.L505:
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x0, x0, x1
.L506:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L514
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #24
	sub	x0, x0, x1
.L508:
	ldr	x1, [x0]
	mov	x2, #-8
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L510
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-48
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-48
	add	x2, x0, x2
	str	x1, [x2]
	b	.L508
.L510:
	mov	x0, x2
.L511:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L513
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L511
.L513:
	mov	x1, #32
	add	x0, x0, x1
	b	.L506
.L514:
	mov	x1, #-24
	add	x0, x0, x1
.L515:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L517
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L515
.L517:
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #80
	sub	x0, x0, x1
	b	.L502
.L518:
	mov	x1, #72
	add	x0, x0, x1
.L519:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L524
	mov	x1, #32
	add	x0, x0, x1
.L521:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L523
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-288
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-288
	add	x2, x0, x2
	str	x1, [x2]
	b	.L521
.L523:
	mov	x1, #40
	add	x0, x0, x1
	b	.L519
.L524:
	mov	x1, #-72
	add	x0, x0, x1
.L525:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L527
	mov	x1, #-72
	add	x0, x0, x1
	b	.L525
.L527:
	mov	x1, #72
	add	x0, x0, x1
.L528:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L533
	mov	x1, #24
	add	x0, x0, x1
.L530:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L532
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-288
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-288
	add	x2, x0, x2
	str	x1, [x2]
	b	.L530
.L532:
	mov	x1, #48
	add	x0, x0, x1
	b	.L528
.L533:
	mov	x1, #-72
	add	x2, x0, x1
	mov	x0, x2
.L535:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L537
	mov	x1, #-72
	add	x0, x0, x1
	b	.L535
.L537:
	mov	x2, x0
	mov	x0, #72
	add	x0, x2, x0
	mov	x1, #72
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #8
	add	x3, x1, x3
	mov	x4, #72
	add	x4, x2, x4
	str	x3, [x4]
	mov	x3, #15
	add	x1, x1, x3
	mov	x3, #72
	add	x2, x2, x3
	str	x1, [x2]
.L539:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L548
.L540:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L542
	mov	x1, #72
	add	x0, x0, x1
	b	.L540
.L542:
	mov	x1, #-72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-72
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #144
	sub	x2, x0, x1
	mov	x0, x2
.L544:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L546
	mov	x1, #-72
	add	x0, x0, x1
	b	.L544
.L546:
	mov	x2, x0
	mov	x0, #72
	add	x0, x2, x0
	mov	x1, #72
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #-1
	add	x1, x1, x3
	mov	x3, #72
	add	x2, x2, x3
	str	x1, [x2]
	b	.L539
.L548:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
.L549:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L557
	mov	x1, #64
	add	x0, x0, x1
.L551:
	ldr	x1, [x0]
	mov	x2, #-56
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L553
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-56
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-56
	add	x2, x0, x2
	str	x1, [x2]
	b	.L551
.L553:
	mov	x0, x2
.L554:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L556
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #56
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #56
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L554
.L556:
	mov	x1, #64
	add	x0, x0, x1
	b	.L549
.L557:
	mov	x1, #-72
	add	x0, x0, x1
.L558:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L560
	mov	x1, #-72
	add	x0, x0, x1
	b	.L558
.L560:
	mov	x1, #72
	add	x0, x0, x1
.L561:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L565
.L562:
	mov	x1, #48
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L564
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #48
	add	x2, x0, x2
	str	x1, [x2]
	b	.L562
.L564:
	mov	x1, #72
	add	x0, x0, x1
	b	.L561
.L565:
	mov	x1, #-72
	add	x0, x0, x1
.L566:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L568
	mov	x1, #-72
	add	x0, x0, x1
	b	.L566
.L568:
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #40
	add	x0, x0, x1
.L569:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L571
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #40
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L569
.L571:
	mov	x1, #8
	add	x0, x0, x1
.L572:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L580
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-48
	add	x0, x0, x1
.L574:
	ldr	x1, [x0]
	mov	x2, #40
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L576
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #2
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L574
.L576:
	mov	x0, x2
.L577:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L579
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #40
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L577
.L579:
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x0, x0, x1
	b	.L572
.L580:
	mov	x1, #-8
	add	x0, x0, x1
.L581:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L583
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L581
.L583:
	mov	x1, #-40
	add	x0, x0, x1
.L584:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L1500
.L585:
	mov	x2, #48
	add	x2, x0, x2
	ldr	x2, [x2]
	cmp	w2, #0
	beq	.L587
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #48
	add	x3, x0, x3
	str	x2, [x3]
	b	.L585
.L587:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x0, x0, x1
.L588:
	ldr	x1, [x0]
	mov	x2, #-32
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L590
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L588
.L590:
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x0]
	mov	x0, x2
.L592:
	ldr	x1, [x0]
	mov	x2, #32
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L723
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
.L594:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L645
	mov	x1, #16
	add	x0, x0, x1
.L596:
	ldr	x1, [x0]
	mov	x2, #-16
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L598
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L596
.L598:
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x0]
	mov	x0, x2
.L600:
	ldr	x1, [x0]
	mov	x2, x0
	mov	x0, #24
	add	x0, x2, x0
	cmp	w1, #0
	beq	.L615
	mov	x3, #-1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #16
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #-1
	add	x1, x1, x3
	mov	x3, #16
	add	x2, x2, x3
	str	x1, [x2]
.L602:
	ldr	x1, [x0]
	mov	x2, #-24
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L604
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L602
.L604:
	mov	x0, x2
.L605:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L600
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	sub	x0, x0, x1
.L607:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L614
.L608:
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L610
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L608
.L610:
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
.L611:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L613
	mov	x1, #72
	add	x0, x0, x1
	b	.L611
.L613:
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L605
.L614:
	mov	x1, #-72
	add	x0, x0, x1
	b	.L607
.L615:
	mov	x18, x2
	mov	x2, x1
	mov	x1, x18
	mov	x3, #1
	add	x2, x2, x3
	str	x2, [x1]
.L617:
	ldr	x1, [x0]
	mov	x2, #-24
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L619
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L617
.L619:
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x0]
	mov	x0, x2
.L621:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L638
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #16
	add	x0, x0, x1
.L623:
	ldr	x1, [x0]
	mov	x2, #-16
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L625
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L623
.L625:
	mov	x0, x2
.L626:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L621
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	sub	x0, x0, x1
.L628:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L637
.L629:
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L631
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L629
.L631:
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
.L632:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L636
.L633:
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L635
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L633
.L635:
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L626
.L636:
	mov	x1, #72
	add	x0, x0, x1
	b	.L632
.L637:
	mov	x1, #72
	sub	x0, x0, x1
	b	.L628
.L638:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x0, x0, x1
.L639:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L644
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-8
	add	x0, x0, x1
.L641:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L643
	mov	x1, #72
	add	x0, x0, x1
	b	.L641
.L643:
	mov	x1, #-64
	add	x0, x0, x1
	b	.L639
.L644:
	mov	x1, #64
	add	x0, x0, x1
	b	.L594
.L645:
	mov	x1, #-72
	add	x0, x0, x1
.L646:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L648
	mov	x1, #-72
	add	x0, x0, x1
	b	.L646
.L648:
	mov	x1, #32
	add	x0, x0, x1
.L649:
	ldr	x1, [x0]
	mov	x2, #-32
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L651
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L649
.L651:
	mov	x0, x2
.L652:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L685
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
.L654:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L662
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #24
	add	x0, x0, x1
.L656:
	ldr	x1, [x0]
	mov	x2, #-16
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L658
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L656
.L658:
	mov	x0, x2
.L659:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L661
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L659
.L661:
	mov	x1, #64
	add	x0, x0, x1
	b	.L654
.L662:
	mov	x1, #64
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #72
	sub	x0, x0, x1
.L663:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L666
.L664:
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L652
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L664
.L666:
	mov	x1, #8
	add	x0, x0, x1
.L667:
	ldr	x1, [x0]
	mov	x2, x0
	mov	x0, #8
	add	x0, x2, x0
	cmp	w1, #0
	bne	.L676
.L668:
	ldr	x1, [x0]
	mov	x2, x0
	mov	x0, #8
	add	x0, x2, x0
	cmp	w1, #0
	bne	.L672
.L669:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L671
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L669
.L671:
	mov	x1, #96
	sub	x0, x0, x1
	b	.L663
.L672:
	mov	x3, #-1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #32
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #1
	add	x1, x1, x3
	mov	x3, #32
	add	x2, x2, x3
	str	x1, [x2]
.L673:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L675
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #88
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L673
.L675:
	mov	x1, #-8
	add	x0, x0, x1
	b	.L668
.L676:
	mov	x3, #-1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #40
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #1
	add	x1, x1, x3
	mov	x3, #40
	add	x2, x2, x3
	str	x1, [x2]
.L677:
	ldr	x2, [x0]
	mov	x1, x0
	mov	x0, #8
	add	x0, x1, x0
	cmp	w2, #0
	bne	.L681
.L678:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L680
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #88
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L678
.L680:
	mov	x1, #-16
	add	x0, x0, x1
	b	.L667
.L681:
	mov	x3, #-1
	add	x2, x2, x3
	str	x2, [x1]
	mov	x2, #32
	add	x2, x1, x2
	ldr	x2, [x2]
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #32
	add	x3, x1, x3
	str	x2, [x3]
	mov	x2, #80
	sub	x2, x1, x2
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
.L682:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L684
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L682
.L684:
	mov	x1, #-8
	add	x0, x0, x1
	b	.L677
.L685:
	mov	x1, #24
	add	x0, x0, x1
.L686:
	ldr	x1, [x0]
	mov	x2, #-24
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L688
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L686
.L688:
	mov	x0, x2
.L689:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L592
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
.L691:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L699
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #16
	add	x0, x0, x1
.L693:
	ldr	x1, [x0]
	mov	x2, #-8
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L695
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L693
.L695:
	mov	x0, x2
.L696:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L698
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L696
.L698:
	mov	x1, #64
	add	x0, x0, x1
	b	.L691
.L699:
	mov	x1, #64
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #72
	sub	x0, x0, x1
.L700:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L722
	mov	x1, #8
	add	x0, x0, x1
.L702:
	ldr	x1, [x0]
	mov	x2, x0
	mov	x0, #16
	add	x0, x2, x0
	cmp	w1, #0
	bne	.L712
.L703:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L708
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #8
	sub	x0, x0, x1
.L705:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L707
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #80
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L705
.L707:
	mov	x1, #8
	add	x0, x0, x1
	b	.L703
.L708:
	mov	x1, #-8
	add	x0, x0, x1
.L709:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L711
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L709
.L711:
	mov	x1, #-88
	add	x0, x0, x1
	b	.L700
.L712:
	mov	x3, #-1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #40
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #1
	add	x1, x1, x3
	mov	x3, #40
	add	x2, x2, x3
	str	x1, [x2]
.L713:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L718
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #88
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #8
	sub	x0, x0, x1
.L715:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L717
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L715
.L717:
	mov	x1, #8
	add	x0, x0, x1
	b	.L713
.L718:
	mov	x1, #-8
	add	x0, x0, x1
.L719:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L721
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #80
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L719
.L721:
	mov	x1, #-8
	add	x0, x0, x1
	b	.L702
.L722:
	mov	x1, #48
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #48
	add	x2, x0, x2
	str	x1, [x2]
	b	.L689
.L723:
	mov	x0, x2
.L724:
	ldr	x1, [x0]
	mov	x2, #-32
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L726
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L724
.L726:
	mov	x0, x2
.L727:
	ldr	x2, [x0]
	mov	x1, #72
	add	x1, x0, x1
	cmp	w2, #0
	bne	.L1475
.L728:
	mov	x2, #8
	add	x2, x0, x2
	ldr	x2, [x2]
	cmp	w2, #0
	bne	.L1474
.L729:
	mov	x2, #24
	add	x2, x0, x2
	ldr	x2, [x2]
	cmp	w2, #0
	bne	.L1473
.L730:
	mov	x2, #32
	add	x2, x0, x2
	ldr	x2, [x2]
	cmp	w2, #0
	beq	.L732
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #32
	add	x3, x0, x3
	str	x2, [x3]
	b	.L730
.L732:
	mov	x0, x1
.L733:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L739
.L734:
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L738
.L735:
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L737
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L735
.L737:
	mov	x1, #72
	add	x0, x0, x1
	b	.L733
.L738:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L734
.L739:
	mov	x1, #-72
	add	x0, x0, x1
.L740:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L742
	mov	x1, #-72
	add	x0, x0, x1
	b	.L740
.L742:
	mov	x1, #72
	add	x0, x0, x1
.L743:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L751
	mov	x1, #40
	add	x0, x0, x1
.L745:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L747
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L745
.L747:
	mov	x1, #-32
	add	x0, x0, x1
.L748:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L750
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L748
.L750:
	mov	x1, #64
	add	x0, x0, x1
	b	.L743
.L751:
	mov	x1, #-72
	add	x2, x0, x1
	mov	x0, x2
.L753:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L755
	mov	x1, #-72
	add	x0, x0, x1
	b	.L753
.L755:
	mov	x2, x0
	mov	x0, #72
	add	x0, x2, x0
	mov	x1, #72
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #15
	add	x1, x1, x3
	mov	x3, #72
	add	x2, x2, x3
	str	x1, [x2]
.L757:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L782
.L758:
	ldr	x2, [x0]
	mov	x1, #72
	add	x1, x0, x1
	cmp	w2, #0
	beq	.L760
	mov	x0, x1
	b	.L758
.L760:
	mov	x1, #1
	add	x1, x2, x1
	str	x1, [x0]
.L761:
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L781
.L762:
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L780
.L763:
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L779
.L764:
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L778
.L765:
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L777
.L766:
	mov	x1, #48
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L776
.L767:
	mov	x1, #56
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L775
.L768:
	mov	x1, #64
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L774
.L769:
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L773
.L770:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L772
	mov	x1, #-72
	add	x0, x0, x1
	b	.L770
.L772:
	mov	x2, x0
	mov	x0, #72
	add	x0, x2, x0
	mov	x1, #72
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #-1
	add	x1, x1, x3
	mov	x3, #72
	add	x2, x2, x3
	str	x1, [x2]
	b	.L757
.L773:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L769
.L774:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #64
	add	x2, x0, x2
	str	x1, [x2]
	b	.L768
.L775:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #56
	add	x2, x0, x2
	str	x1, [x2]
	b	.L767
.L776:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #48
	add	x2, x0, x2
	str	x1, [x2]
	b	.L766
.L777:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L765
.L778:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L764
.L779:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L763
.L780:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L762
.L781:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L761
.L782:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
.L783:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L785
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
	b	.L783
.L785:
	mov	x1, #-72
	add	x0, x0, x1
.L786:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L788
	mov	x1, #-72
	add	x0, x0, x1
	b	.L786
.L788:
	mov	x1, #72
	add	x0, x0, x1
.L789:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L818
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #40
	add	x0, x0, x1
.L791:
	ldr	x1, [x0]
	mov	x2, #-32
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L793
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L791
.L793:
	mov	x0, x2
.L794:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L807
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #8
	sub	x0, x0, x1
.L796:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L804
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x0, x0, x1
.L798:
	ldr	x1, [x0]
	mov	x2, #-16
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L800
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L798
.L800:
	mov	x0, x2
.L801:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L803
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L801
.L803:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x0, x0, x1
	b	.L796
.L804:
	mov	x1, #-64
	add	x0, x0, x1
.L805:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L794
	mov	x1, #-72
	add	x0, x0, x1
	b	.L805
.L807:
	mov	x1, #72
	add	x0, x0, x1
.L808:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L810
	mov	x1, #72
	add	x0, x0, x1
	b	.L808
.L810:
	mov	x1, #72
	sub	x0, x0, x1
.L811:
	ldr	x1, [x0]
	mov	x2, #8
	add	x0, x0, x2
	cmp	w1, #0
	beq	.L815
.L812:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L814
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L812
.L814:
	mov	x1, #-80
	add	x0, x0, x1
	b	.L811
.L815:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L817
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L815
.L817:
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #56
	add	x0, x0, x1
	b	.L789
.L818:
	mov	x1, #-72
	add	x0, x0, x1
.L819:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L835
.L820:
	mov	x2, #8
	add	x2, x0, x2
	ldr	x2, [x2]
	cmp	w2, #0
	beq	.L822
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #8
	add	x3, x0, x3
	str	x2, [x3]
	b	.L820
.L822:
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x0, x0, x1
.L823:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L831
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #16
	sub	x0, x0, x1
.L825:
	ldr	x1, [x0]
	mov	x2, #-8
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L827
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-56
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-56
	add	x2, x0, x2
	str	x1, [x2]
	b	.L825
.L827:
	mov	x0, x2
.L828:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L830
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L828
.L830:
	mov	x1, #24
	add	x0, x0, x1
	b	.L823
.L831:
	mov	x1, #-16
	add	x0, x0, x1
.L832:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L834
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L832
.L834:
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #80
	sub	x0, x0, x1
	b	.L819
.L835:
	mov	x1, #72
	add	x0, x0, x1
.L836:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L841
	mov	x1, #24
	add	x0, x0, x1
.L838:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L840
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-288
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-288
	add	x2, x0, x2
	str	x1, [x2]
	b	.L838
.L840:
	mov	x1, #48
	add	x0, x0, x1
	b	.L836
.L841:
	mov	x1, #-72
	add	x2, x0, x1
	mov	x0, x2
.L843:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L845
	mov	x1, #-72
	add	x0, x0, x1
	b	.L843
.L845:
	mov	x2, x0
	mov	x0, x2
.L847:
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L849
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L847
.L849:
	mov	x2, x0
	mov	x0, #72
	add	x0, x2, x0
	mov	x1, #72
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #15
	add	x1, x1, x3
	mov	x3, #72
	add	x2, x2, x3
	str	x1, [x2]
.L851:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L860
.L852:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L854
	mov	x1, #72
	add	x0, x0, x1
	b	.L852
.L854:
	mov	x1, #-72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-72
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #144
	sub	x2, x0, x1
	mov	x0, x2
.L856:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L858
	mov	x1, #-72
	add	x0, x0, x1
	b	.L856
.L858:
	mov	x2, x0
	mov	x0, #72
	add	x0, x2, x0
	mov	x1, #72
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #-1
	add	x1, x1, x3
	mov	x3, #72
	add	x2, x2, x3
	str	x1, [x2]
	b	.L851
.L860:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
.L861:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L912
	mov	x1, #24
	add	x0, x0, x1
.L863:
	ldr	x1, [x0]
	mov	x2, #-24
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L865
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L863
.L865:
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x0]
	mov	x0, x2
.L867:
	ldr	x1, [x0]
	mov	x2, x0
	mov	x0, #32
	add	x0, x2, x0
	cmp	w1, #0
	beq	.L882
	mov	x3, #-1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #24
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #-1
	add	x1, x1, x3
	mov	x3, #24
	add	x2, x2, x3
	str	x1, [x2]
.L869:
	ldr	x1, [x0]
	mov	x2, #-32
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L871
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L869
.L871:
	mov	x0, x2
.L872:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L867
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	sub	x0, x0, x1
.L874:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L881
.L875:
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L877
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L875
.L877:
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
.L878:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L880
	mov	x1, #72
	add	x0, x0, x1
	b	.L878
.L880:
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L872
.L881:
	mov	x1, #-72
	add	x0, x0, x1
	b	.L874
.L882:
	mov	x18, x2
	mov	x2, x1
	mov	x1, x18
	mov	x3, #1
	add	x2, x2, x3
	str	x2, [x1]
.L884:
	ldr	x1, [x0]
	mov	x2, #-32
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L886
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L884
.L886:
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x0]
	mov	x0, x2
.L888:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L905
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #24
	add	x0, x0, x1
.L890:
	ldr	x1, [x0]
	mov	x2, #-24
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L892
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L890
.L892:
	mov	x0, x2
.L893:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L888
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	sub	x0, x0, x1
.L895:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L904
.L896:
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L898
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L896
.L898:
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
.L899:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L903
.L900:
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L902
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L900
.L902:
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L893
.L903:
	mov	x1, #72
	add	x0, x0, x1
	b	.L899
.L904:
	mov	x1, #-72
	add	x0, x0, x1
	b	.L895
.L905:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x0, x0, x1
.L906:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L911
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-8
	add	x0, x0, x1
.L908:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L910
	mov	x1, #72
	add	x0, x0, x1
	b	.L908
.L910:
	mov	x1, #-64
	add	x0, x0, x1
	b	.L906
.L911:
	mov	x1, #64
	add	x0, x0, x1
	b	.L861
.L912:
	mov	x1, #-72
	add	x0, x0, x1
.L913:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L915
	mov	x1, #-72
	add	x0, x0, x1
	b	.L913
.L915:
	mov	x1, #24
	add	x0, x0, x1
.L916:
	ldr	x1, [x0]
	mov	x2, #-24
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L918
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L916
.L918:
	mov	x0, x2
.L919:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L950
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
.L921:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L929
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #32
	add	x0, x0, x1
.L923:
	ldr	x1, [x0]
	mov	x2, #-24
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L925
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L923
.L925:
	mov	x0, x2
.L926:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L928
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L926
.L928:
	mov	x1, #64
	add	x0, x0, x1
	b	.L921
.L929:
	mov	x1, #-64
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-64
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	sub	x0, x0, x1
.L930:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L919
	mov	x1, #8
	add	x0, x0, x1
.L932:
	ldr	x1, [x0]
	mov	x2, x0
	mov	x0, #16
	add	x0, x2, x0
	cmp	w1, #0
	bne	.L941
.L933:
	ldr	x1, [x0]
	mov	x2, x0
	mov	x0, #8
	add	x0, x2, x0
	cmp	w1, #0
	bne	.L937
.L934:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L936
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L934
.L936:
	mov	x1, #-104
	add	x0, x0, x1
	b	.L930
.L937:
	mov	x3, #-1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #-8
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #1
	add	x1, x1, x3
	mov	x3, #-8
	add	x2, x2, x3
	str	x1, [x2]
.L938:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L940
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-16
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #96
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L938
.L940:
	mov	x1, #-8
	add	x0, x0, x1
	b	.L933
.L941:
	mov	x3, #-1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #8
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #1
	add	x1, x1, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x1, [x2]
.L942:
	ldr	x2, [x0]
	mov	x1, x0
	mov	x0, #8
	add	x0, x1, x0
	cmp	w2, #0
	bne	.L946
.L943:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L945
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-16
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #96
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L943
.L945:
	mov	x1, #-24
	add	x0, x0, x1
	b	.L932
.L946:
	mov	x3, #-1
	add	x2, x2, x3
	str	x2, [x1]
	mov	x2, #-8
	add	x2, x1, x2
	ldr	x2, [x2]
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x1, x3
	str	x2, [x3]
	mov	x2, #88
	sub	x2, x1, x2
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
.L947:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L949
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L947
.L949:
	mov	x1, #-8
	add	x0, x0, x1
	b	.L942
.L950:
	mov	x1, #32
	add	x0, x0, x1
.L951:
	ldr	x1, [x0]
	mov	x2, #-32
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L953
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L951
.L953:
	mov	x0, x2
.L954:
	ldr	x1, [x0]
	mov	x2, x0
	mov	x0, #72
	add	x0, x2, x0
	cmp	w1, #0
	bne	.L1440
.L955:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L963
.L956:
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L962
.L957:
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L961
.L958:
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L960
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L958
.L960:
	mov	x1, #72
	add	x0, x0, x1
	b	.L955
.L961:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L957
.L962:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L956
.L963:
	mov	x1, #-72
	add	x0, x0, x1
.L964:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L1439
.L965:
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L1438
.L966:
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L968
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L966
.L968:
	mov	x1, #72
	add	x0, x0, x1
.L969:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L977
	mov	x1, #56
	add	x0, x0, x1
.L971:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L973
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #48
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L971
.L973:
	mov	x1, #-48
	add	x0, x0, x1
.L974:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L976
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #48
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #48
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L974
.L976:
	mov	x1, #64
	add	x0, x0, x1
	b	.L969
.L977:
	mov	x1, #-72
	add	x0, x0, x1
.L978:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L980
	mov	x1, #-72
	add	x0, x0, x1
	b	.L978
.L980:
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #40
	add	x0, x0, x1
.L981:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L983
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #40
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L981
.L983:
	mov	x1, #16
	add	x0, x0, x1
.L984:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L992
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-56
	add	x0, x0, x1
.L986:
	ldr	x1, [x0]
	mov	x2, #40
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L988
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #2
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L986
.L988:
	mov	x0, x2
.L989:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L991
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L989
.L991:
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x0, x0, x1
	b	.L984
.L992:
	mov	x1, #-16
	add	x0, x0, x1
.L993:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L995
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L993
.L995:
	mov	x1, #-40
	add	x0, x0, x1
.L996:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L998
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L996
.L998:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x0, x0, x1
.L999:
	ldr	x1, [x0]
	mov	x2, #-32
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1001
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L999
.L1001:
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x0]
	mov	x0, x2
.L1003:
	ldr	x1, [x0]
	mov	x2, #32
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1141
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
.L1005:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1056
	mov	x1, #24
	add	x0, x0, x1
.L1007:
	ldr	x1, [x0]
	mov	x2, #-24
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1009
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1007
.L1009:
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x0]
	mov	x0, x2
.L1011:
	ldr	x1, [x0]
	mov	x2, x0
	mov	x0, #16
	add	x0, x2, x0
	cmp	w1, #0
	beq	.L1026
	mov	x3, #-1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #24
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #-1
	add	x1, x1, x3
	mov	x3, #24
	add	x2, x2, x3
	str	x1, [x2]
.L1013:
	ldr	x1, [x0]
	mov	x2, #-16
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1015
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1013
.L1015:
	mov	x0, x2
.L1016:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1011
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #-72
	add	x0, x0, x1
.L1018:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L1025
.L1019:
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1021
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1019
.L1021:
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
.L1022:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1024
	mov	x1, #72
	add	x0, x0, x1
	b	.L1022
.L1024:
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1016
.L1025:
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1018
.L1026:
	mov	x18, x2
	mov	x2, x1
	mov	x1, x18
	mov	x3, #1
	add	x2, x2, x3
	str	x2, [x1]
.L1028:
	ldr	x1, [x0]
	mov	x2, #-16
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1030
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1028
.L1030:
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x0]
	mov	x0, x2
.L1032:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1049
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #24
	add	x0, x0, x1
.L1034:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1036
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1034
.L1036:
	mov	x1, #24
	sub	x0, x0, x1
.L1037:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1032
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	sub	x0, x0, x1
.L1039:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L1048
.L1040:
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1042
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1040
.L1042:
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
.L1043:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L1047
.L1044:
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1046
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1044
.L1046:
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1037
.L1047:
	mov	x1, #72
	add	x0, x0, x1
	b	.L1043
.L1048:
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1039
.L1049:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x0, x0, x1
.L1050:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1055
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-8
	add	x0, x0, x1
.L1052:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1054
	mov	x1, #72
	add	x0, x0, x1
	b	.L1052
.L1054:
	mov	x1, #64
	sub	x0, x0, x1
	b	.L1050
.L1055:
	mov	x1, #64
	add	x0, x0, x1
	b	.L1005
.L1056:
	mov	x1, #-72
	add	x0, x0, x1
.L1057:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1059
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1057
.L1059:
	mov	x1, #24
	add	x0, x0, x1
.L1060:
	ldr	x1, [x0]
	mov	x2, #-24
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1062
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1060
.L1062:
	mov	x0, x2
.L1063:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1104
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
.L1065:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1073
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #16
	add	x0, x0, x1
.L1067:
	ldr	x1, [x0]
	mov	x2, #-8
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1069
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1067
.L1069:
	mov	x0, x2
.L1070:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1072
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1070
.L1072:
	mov	x1, #64
	add	x0, x0, x1
	b	.L1065
.L1073:
	mov	x1, #-64
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-64
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	sub	x0, x0, x1
.L1074:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L1083
.L1075:
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1077
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1075
.L1077:
	mov	x1, #56
	add	x0, x0, x1
.L1078:
	ldr	x1, [x0]
	mov	x2, #-56
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1080
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-56
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-56
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1078
.L1080:
	mov	x0, x2
.L1081:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1063
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #56
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #56
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1081
.L1083:
	mov	x1, #8
	add	x0, x0, x1
.L1084:
	ldr	x1, [x0]
	mov	x2, x0
	mov	x0, #16
	add	x0, x2, x0
	cmp	w1, #0
	bne	.L1094
.L1085:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1090
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #8
	sub	x0, x0, x1
.L1087:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1089
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #80
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L1087
.L1089:
	mov	x1, #8
	add	x0, x0, x1
	b	.L1085
.L1090:
	mov	x1, #-8
	add	x0, x0, x1
.L1091:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1093
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1091
.L1093:
	mov	x1, #-88
	add	x0, x0, x1
	b	.L1074
.L1094:
	mov	x3, #-1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #32
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #1
	add	x1, x1, x3
	mov	x3, #32
	add	x2, x2, x3
	str	x1, [x2]
.L1095:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1100
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #88
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #8
	sub	x0, x0, x1
.L1097:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1099
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1097
.L1099:
	mov	x1, #8
	add	x0, x0, x1
	b	.L1095
.L1100:
	mov	x1, #-8
	add	x0, x0, x1
.L1101:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1103
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #80
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L1101
.L1103:
	mov	x1, #-8
	add	x0, x0, x1
	b	.L1084
.L1104:
	mov	x1, #32
	add	x0, x0, x1
.L1105:
	ldr	x1, [x0]
	mov	x2, #-32
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1107
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1105
.L1107:
	mov	x0, x2
.L1108:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L1111
.L1109:
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1003
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1109
.L1111:
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
.L1112:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1120
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #24
	add	x0, x0, x1
.L1114:
	ldr	x1, [x0]
	mov	x2, #-16
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1116
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1114
.L1116:
	mov	x0, x2
.L1117:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1119
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1117
.L1119:
	mov	x1, #64
	add	x0, x0, x1
	b	.L1112
.L1120:
	mov	x1, #-64
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-64
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	sub	x0, x0, x1
.L1121:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1108
	mov	x1, #8
	add	x0, x0, x1
.L1123:
	ldr	x1, [x0]
	mov	x2, x0
	mov	x0, #8
	add	x0, x2, x0
	cmp	w1, #0
	bne	.L1132
.L1124:
	ldr	x1, [x0]
	mov	x2, x0
	mov	x0, #8
	add	x0, x2, x0
	cmp	w1, #0
	bne	.L1128
.L1125:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1127
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1125
.L1127:
	mov	x1, #-96
	add	x0, x0, x1
	b	.L1121
.L1128:
	mov	x3, #-1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #24
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #1
	add	x1, x1, x3
	mov	x3, #24
	add	x2, x2, x3
	str	x1, [x2]
.L1129:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1131
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #88
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L1129
.L1131:
	mov	x1, #-8
	add	x0, x0, x1
	b	.L1124
.L1132:
	mov	x3, #-1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #32
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #1
	add	x1, x1, x3
	mov	x3, #32
	add	x2, x2, x3
	str	x1, [x2]
.L1133:
	ldr	x2, [x0]
	mov	x1, x0
	mov	x0, #8
	add	x0, x1, x0
	cmp	w2, #0
	bne	.L1137
.L1134:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1136
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #88
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L1134
.L1136:
	mov	x1, #-16
	add	x0, x0, x1
	b	.L1123
.L1137:
	mov	x3, #-1
	add	x2, x2, x3
	str	x2, [x1]
	mov	x2, #24
	add	x2, x1, x2
	ldr	x2, [x2]
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #24
	add	x3, x1, x3
	str	x2, [x3]
	mov	x2, #80
	sub	x2, x1, x2
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
.L1138:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1140
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1138
.L1140:
	mov	x1, #-8
	add	x0, x0, x1
	b	.L1133
.L1141:
	mov	x0, x2
.L1142:
	ldr	x1, [x0]
	mov	x2, #-32
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1144
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1142
.L1144:
	mov	x0, x2
.L1145:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1179
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
.L1147:
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1149
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1147
.L1149:
	mov	x1, #56
	add	x0, x0, x1
.L1150:
	ldr	x1, [x0]
	mov	x2, #-56
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1152
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-56
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-56
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1150
.L1152:
	mov	x0, x2
.L1153:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1155
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #56
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #56
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1153
.L1155:
	mov	x1, #72
	add	x0, x0, x1
.L1156:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1158
	mov	x1, #72
	add	x0, x0, x1
	b	.L1156
.L1158:
	mov	x1, #-72
	add	x0, x0, x1
.L1159:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1145
	mov	x1, #8
	add	x0, x0, x1
.L1161:
	ldr	x1, [x0]
	mov	x2, x0
	mov	x0, #8
	add	x0, x2, x0
	cmp	w1, #0
	bne	.L1170
.L1162:
	ldr	x1, [x0]
	mov	x2, x0
	mov	x0, #8
	add	x0, x2, x0
	cmp	w1, #0
	bne	.L1166
.L1163:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1165
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1163
.L1165:
	mov	x1, #96
	sub	x0, x0, x1
	b	.L1159
.L1166:
	mov	x3, #-1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #24
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #1
	add	x1, x1, x3
	mov	x3, #24
	add	x2, x2, x3
	str	x1, [x2]
.L1167:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1169
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #88
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L1167
.L1169:
	mov	x1, #-8
	add	x0, x0, x1
	b	.L1162
.L1170:
	mov	x3, #-1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #32
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #1
	add	x1, x1, x3
	mov	x3, #32
	add	x2, x2, x3
	str	x1, [x2]
.L1171:
	ldr	x2, [x0]
	mov	x1, x0
	mov	x0, #8
	add	x0, x1, x0
	cmp	w2, #0
	bne	.L1175
.L1172:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1174
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #88
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L1172
.L1174:
	mov	x1, #-16
	add	x0, x0, x1
	b	.L1161
.L1175:
	mov	x3, #-1
	add	x2, x2, x3
	str	x2, [x1]
	mov	x2, #24
	add	x2, x1, x2
	ldr	x2, [x2]
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #24
	add	x3, x1, x3
	str	x2, [x3]
	mov	x2, #80
	sub	x2, x1, x2
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
.L1176:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1178
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1176
.L1178:
	mov	x1, #-8
	add	x0, x0, x1
	b	.L1171
.L1179:
	mov	x1, #72
	add	x0, x0, x1
.L1180:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1186
.L1181:
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L1185
.L1182:
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1184
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1182
.L1184:
	mov	x1, #72
	add	x0, x0, x1
	b	.L1180
.L1185:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1181
.L1186:
	mov	x1, #-72
	add	x0, x0, x1
.L1187:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L1437
.L1188:
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L1436
.L1189:
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1191
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1189
.L1191:
	mov	x1, #72
	add	x0, x0, x1
.L1192:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1200
	mov	x1, #40
	add	x0, x0, x1
.L1194:
	ldr	x1, [x0]
	mov	x2, #-32
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1196
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1194
.L1196:
	mov	x0, x2
.L1197:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1199
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1197
.L1199:
	mov	x1, #64
	add	x0, x0, x1
	b	.L1192
.L1200:
	mov	x1, #-72
	add	x0, x0, x1
.L1201:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1203
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1201
.L1203:
	mov	x1, #72
	add	x0, x0, x1
.L1204:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1212
	mov	x1, #48
	add	x0, x0, x1
.L1206:
	ldr	x1, [x0]
	mov	x2, #-40
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1208
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1206
.L1208:
	mov	x0, x2
.L1209:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1211
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1209
.L1211:
	mov	x1, #64
	add	x0, x0, x1
	b	.L1204
.L1212:
	mov	x1, #-72
	add	x2, x0, x1
	mov	x0, x2
.L1214:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1216
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1214
.L1216:
	mov	x2, x0
	mov	x0, #72
	add	x0, x2, x0
	mov	x1, #72
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #15
	add	x1, x1, x3
	mov	x3, #72
	add	x2, x2, x3
	str	x1, [x2]
.L1218:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1243
.L1219:
	ldr	x2, [x0]
	mov	x1, #72
	add	x1, x0, x1
	cmp	w2, #0
	beq	.L1221
	mov	x0, x1
	b	.L1219
.L1221:
	mov	x1, #1
	add	x1, x2, x1
	str	x1, [x0]
.L1222:
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L1242
.L1223:
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L1241
.L1224:
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L1240
.L1225:
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L1239
.L1226:
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L1238
.L1227:
	mov	x1, #48
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L1237
.L1228:
	mov	x1, #56
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L1236
.L1229:
	mov	x1, #64
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L1235
.L1230:
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L1234
.L1231:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1233
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1231
.L1233:
	mov	x2, x0
	mov	x0, #72
	add	x0, x2, x0
	mov	x1, #72
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #-1
	add	x1, x1, x3
	mov	x3, #72
	add	x2, x2, x3
	str	x1, [x2]
	b	.L1218
.L1234:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1230
.L1235:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #64
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1229
.L1236:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #56
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1228
.L1237:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #48
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1227
.L1238:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1226
.L1239:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1225
.L1240:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1224
.L1241:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1223
.L1242:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1222
.L1243:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
.L1244:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1246
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
	b	.L1244
.L1246:
	mov	x1, #-72
	add	x0, x0, x1
.L1247:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1249
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1247
.L1249:
	mov	x1, #72
	add	x0, x0, x1
.L1250:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1279
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #40
	add	x0, x0, x1
.L1252:
	ldr	x1, [x0]
	mov	x2, #-32
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1254
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1252
.L1254:
	mov	x0, x2
.L1255:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1268
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #8
	sub	x0, x0, x1
.L1257:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1265
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x0, x0, x1
.L1259:
	ldr	x1, [x0]
	mov	x2, #-16
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1261
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1259
.L1261:
	mov	x0, x2
.L1262:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1264
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1262
.L1264:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x0, x0, x1
	b	.L1257
.L1265:
	mov	x1, #-64
	add	x0, x0, x1
.L1266:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1255
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1266
.L1268:
	mov	x1, #72
	add	x0, x0, x1
.L1269:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1271
	mov	x1, #72
	add	x0, x0, x1
	b	.L1269
.L1271:
	mov	x1, #-72
	add	x0, x0, x1
.L1272:
	ldr	x1, [x0]
	mov	x2, #8
	add	x0, x0, x2
	cmp	w1, #0
	beq	.L1276
.L1273:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1275
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1273
.L1275:
	mov	x1, #-80
	add	x0, x0, x1
	b	.L1272
.L1276:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1278
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1276
.L1278:
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #56
	add	x0, x0, x1
	b	.L1250
.L1279:
	mov	x1, #-72
	add	x0, x0, x1
.L1280:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1296
.L1281:
	mov	x2, #8
	add	x2, x0, x2
	ldr	x2, [x2]
	cmp	w2, #0
	beq	.L1283
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #8
	add	x3, x0, x3
	str	x2, [x3]
	b	.L1281
.L1283:
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x0, x0, x1
.L1284:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1292
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #24
	sub	x0, x0, x1
.L1286:
	ldr	x1, [x0]
	mov	x2, #-8
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1288
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-48
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-48
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1286
.L1288:
	mov	x0, x2
.L1289:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1291
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1289
.L1291:
	mov	x1, #32
	add	x0, x0, x1
	b	.L1284
.L1292:
	mov	x1, #-24
	add	x0, x0, x1
.L1293:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1295
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1293
.L1295:
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #80
	sub	x0, x0, x1
	b	.L1280
.L1296:
	mov	x1, #72
	add	x0, x0, x1
.L1297:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1299
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
	b	.L1297
.L1299:
	mov	x1, #-72
	add	x0, x0, x1
.L1300:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1302
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1300
.L1302:
	mov	x1, #72
	add	x0, x0, x1
.L1303:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1332
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #48
	add	x0, x0, x1
.L1305:
	ldr	x1, [x0]
	mov	x2, #-40
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1307
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1305
.L1307:
	mov	x0, x2
.L1308:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1321
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #8
	sub	x0, x0, x1
.L1310:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1318
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x0, x0, x1
.L1312:
	ldr	x1, [x0]
	mov	x2, #-24
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1314
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1312
.L1314:
	mov	x0, x2
.L1315:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1317
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1315
.L1317:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x0, x0, x1
	b	.L1310
.L1318:
	mov	x1, #-64
	add	x0, x0, x1
.L1319:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1308
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1319
.L1321:
	mov	x1, #72
	add	x0, x0, x1
.L1322:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1324
	mov	x1, #72
	add	x0, x0, x1
	b	.L1322
.L1324:
	mov	x1, #-72
	add	x0, x0, x1
.L1325:
	ldr	x1, [x0]
	mov	x2, #16
	add	x0, x0, x2
	cmp	w1, #0
	beq	.L1329
.L1326:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1328
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1326
.L1328:
	mov	x1, #-88
	add	x0, x0, x1
	b	.L1325
.L1329:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1331
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1329
.L1331:
	mov	x1, #-16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-16
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #48
	add	x0, x0, x1
	b	.L1303
.L1332:
	mov	x1, #-72
	add	x0, x0, x1
.L1333:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1349
.L1334:
	mov	x2, #8
	add	x2, x0, x2
	ldr	x2, [x2]
	cmp	w2, #0
	beq	.L1336
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #8
	add	x3, x0, x3
	str	x2, [x3]
	b	.L1334
.L1336:
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x0, x0, x1
.L1337:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1345
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #24
	sub	x0, x0, x1
.L1339:
	ldr	x1, [x0]
	mov	x2, #-8
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1341
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-48
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-48
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1339
.L1341:
	mov	x0, x2
.L1342:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1344
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1342
.L1344:
	mov	x1, #32
	add	x0, x0, x1
	b	.L1337
.L1345:
	mov	x1, #-24
	add	x0, x0, x1
.L1346:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1348
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1346
.L1348:
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #80
	sub	x0, x0, x1
	b	.L1333
.L1349:
	mov	x1, #72
	add	x0, x0, x1
.L1350:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1355
	mov	x1, #32
	add	x0, x0, x1
.L1352:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1354
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-288
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-288
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1352
.L1354:
	mov	x1, #40
	add	x0, x0, x1
	b	.L1350
.L1355:
	mov	x1, #-72
	add	x2, x0, x1
	mov	x0, x2
.L1357:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1359
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1357
.L1359:
	mov	x2, x0
	mov	x0, #72
	add	x0, x2, x0
	mov	x1, #72
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #15
	add	x1, x1, x3
	mov	x3, #72
	add	x2, x2, x3
	str	x1, [x2]
.L1361:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1370
.L1362:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1364
	mov	x1, #72
	add	x0, x0, x1
	b	.L1362
.L1364:
	mov	x1, #-72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-72
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #144
	sub	x2, x0, x1
	mov	x0, x2
.L1366:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1368
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1366
.L1368:
	mov	x2, x0
	mov	x0, #72
	add	x0, x2, x0
	mov	x1, #72
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #-1
	add	x1, x1, x3
	mov	x3, #72
	add	x2, x2, x3
	str	x1, [x2]
	b	.L1361
.L1370:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #168
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #168
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #144
	add	x0, x0, x1
.L1371:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1373
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1371
.L1373:
	mov	x1, #72
	add	x0, x0, x1
.L1374:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1425
	mov	x1, #24
	add	x0, x0, x1
.L1376:
	ldr	x1, [x0]
	mov	x2, #-24
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1378
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1376
.L1378:
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x0]
	mov	x0, x2
.L1380:
	ldr	x1, [x0]
	mov	x2, x0
	mov	x0, #32
	add	x0, x2, x0
	cmp	w1, #0
	beq	.L1395
	mov	x3, #-1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #24
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #-1
	add	x1, x1, x3
	mov	x3, #24
	add	x2, x2, x3
	str	x1, [x2]
.L1382:
	ldr	x1, [x0]
	mov	x2, #-32
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1384
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1382
.L1384:
	mov	x0, x2
.L1385:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1380
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	sub	x0, x0, x1
.L1387:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L1394
.L1388:
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1390
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1388
.L1390:
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
.L1391:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1393
	mov	x1, #72
	add	x0, x0, x1
	b	.L1391
.L1393:
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1385
.L1394:
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1387
.L1395:
	mov	x18, x2
	mov	x2, x1
	mov	x1, x18
	mov	x3, #1
	add	x2, x2, x3
	str	x2, [x1]
.L1397:
	ldr	x1, [x0]
	mov	x2, #-32
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1399
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1397
.L1399:
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x0]
	mov	x0, x2
.L1401:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1418
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #24
	add	x0, x0, x1
.L1403:
	ldr	x1, [x0]
	mov	x2, #-24
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1405
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1403
.L1405:
	mov	x0, x2
.L1406:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1401
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	sub	x0, x0, x1
.L1408:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L1417
.L1409:
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1411
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1409
.L1411:
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
.L1412:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L1416
.L1413:
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1415
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1413
.L1415:
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1406
.L1416:
	mov	x1, #72
	add	x0, x0, x1
	b	.L1412
.L1417:
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1408
.L1418:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x0, x0, x1
.L1419:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1424
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-8
	add	x0, x0, x1
.L1421:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1423
	mov	x1, #72
	add	x0, x0, x1
	b	.L1421
.L1423:
	mov	x1, #-64
	add	x0, x0, x1
	b	.L1419
.L1424:
	mov	x1, #64
	add	x0, x0, x1
	b	.L1374
.L1425:
	mov	x1, #-72
	add	x0, x0, x1
.L1426:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1428
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1426
.L1428:
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #32
	add	x0, x0, x1
.L1429:
	ldr	x1, [x0]
	mov	x2, #-32
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1431
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1429
.L1431:
	mov	x0, x2
.L1432:
	ldr	x1, [x0]
	mov	x2, #16
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L325
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
.L1434:
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1432
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1434
.L1436:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1188
.L1437:
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1187
.L1438:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L965
.L1439:
	mov	x1, #-72
	add	x0, x0, x1
	b	.L964
.L1440:
	mov	x3, #-1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #32
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #1
	add	x1, x1, x3
	mov	x3, #32
	add	x2, x2, x3
	str	x1, [x2]
.L1441:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1449
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #24
	add	x0, x0, x1
.L1443:
	ldr	x1, [x0]
	mov	x2, #-16
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1445
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1443
.L1445:
	mov	x0, x2
.L1446:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1448
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1446
.L1448:
	mov	x1, #64
	add	x0, x0, x1
	b	.L1441
.L1449:
	mov	x1, #-64
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-64
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	sub	x0, x0, x1
.L1450:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1472
	mov	x1, #8
	add	x0, x0, x1
.L1452:
	ldr	x1, [x0]
	mov	x2, x0
	mov	x0, #24
	add	x0, x2, x0
	cmp	w1, #0
	bne	.L1462
.L1453:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1458
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-16
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #8
	sub	x0, x0, x1
.L1455:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1457
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #88
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L1455
.L1457:
	mov	x1, #8
	add	x0, x0, x1
	b	.L1453
.L1458:
	mov	x1, #-8
	add	x0, x0, x1
.L1459:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1461
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1459
.L1461:
	mov	x1, #-96
	add	x0, x0, x1
	b	.L1450
.L1462:
	mov	x3, #-1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #8
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #1
	add	x1, x1, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x1, [x2]
.L1463:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1468
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-16
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #96
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #8
	sub	x0, x0, x1
.L1465:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1467
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1465
.L1467:
	mov	x1, #8
	add	x0, x0, x1
	b	.L1463
.L1468:
	mov	x1, #-8
	add	x0, x0, x1
.L1469:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1471
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #88
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L1469
.L1471:
	mov	x1, #-16
	add	x0, x0, x1
	b	.L1452
.L1472:
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L954
.L1473:
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #24
	add	x3, x0, x3
	str	x2, [x3]
	b	.L729
.L1474:
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #8
	add	x3, x0, x3
	str	x2, [x3]
	b	.L728
.L1475:
	mov	x3, #-1
	add	x2, x2, x3
	str	x2, [x0]
	mov	x2, x0
	mov	x0, #32
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #1
	add	x0, x0, x3
	mov	x3, #32
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L1477:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1479
	mov	x1, #72
	add	x0, x0, x1
	b	.L1477
.L1479:
	mov	x1, #-72
	add	x0, x0, x1
.L1480:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L727
	mov	x1, #8
	add	x0, x0, x1
.L1482:
	ldr	x1, [x0]
	mov	x2, x0
	mov	x0, #8
	add	x0, x2, x0
	cmp	w1, #0
	bne	.L1491
.L1483:
	ldr	x1, [x0]
	mov	x2, x0
	mov	x0, #8
	add	x0, x2, x0
	cmp	w1, #0
	bne	.L1487
.L1484:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1486
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1484
.L1486:
	mov	x1, #96
	sub	x0, x0, x1
	b	.L1480
.L1487:
	mov	x3, #-1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #32
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #1
	add	x1, x1, x3
	mov	x3, #32
	add	x2, x2, x3
	str	x1, [x2]
.L1488:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1490
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #88
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L1488
.L1490:
	mov	x1, #-8
	add	x0, x0, x1
	b	.L1483
.L1491:
	mov	x3, #-1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #40
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #1
	add	x1, x1, x3
	mov	x3, #40
	add	x2, x2, x3
	str	x1, [x2]
.L1492:
	ldr	x2, [x0]
	mov	x1, x0
	mov	x0, #8
	add	x0, x1, x0
	cmp	w2, #0
	bne	.L1496
.L1493:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1495
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #88
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L1493
.L1495:
	mov	x1, #-16
	add	x0, x0, x1
	b	.L1482
.L1496:
	mov	x3, #-1
	add	x2, x2, x3
	str	x2, [x1]
	mov	x2, #32
	add	x2, x1, x2
	ldr	x2, [x2]
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #32
	add	x3, x1, x3
	str	x2, [x3]
	mov	x2, #80
	sub	x2, x1, x2
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
.L1497:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1499
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1497
.L1499:
	mov	x1, #-8
	add	x0, x0, x1
	b	.L1492
.L1500:
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L584
.L1501:
	mov	x1, #-72
	add	x0, x0, x1
	b	.L348
.L1502:
	mov	x0, #-16
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x1, #1
	add	x0, x0, x1
	mov	x1, #-16
	add	x1, x2, x1
	str	x0, [x1]
	mov	x0, #16
	add	x0, x2, x0
.L1503:
	ldr	x1, [x0]
	mov	x2, #-32
	add	x19, x0, x2
	cmp	w1, #0
	beq	.L1505
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1503
.L1505:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
.L1506:
	ldr	x0, [x19]
	mov	x1, #32
	add	x20, x19, x1
	cmp	w0, #0
	beq	.L1508
	mov	x1, #-1
	add	x0, x0, x1
	str	x0, [x19]
	mov	x0, #32
	add	x0, x19, x0
	ldr	x0, [x0]
	mov	x1, #-1
	add	x0, x0, x1
	mov	x1, #32
	add	x1, x19, x1
	str	x0, [x1]
	mov	x0, #16
	sub	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	b	.L1506
.L1508:
	mov	x19, x20
.L1509:
	ldr	x0, [x19]
	cmp	w0, #0
	bne	.L1740
.L1510:
	mov	x1, #-24
	add	x1, x19, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1512
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-24
	add	x2, x19, x2
	str	x1, [x2]
	b	.L1510
.L1512:
	mov	x1, #16
	sub	x1, x19, x1
.L1513:
	ldr	x2, [x1]
	cmp	w2, #0
	beq	.L1515
	mov	x3, #-1
	add	x2, x2, x3
	str	x2, [x1]
	b	.L1513
.L1515:
	mov	x1, #8
	sub	x1, x19, x1
.L1516:
	ldr	x2, [x1]
	cmp	w2, #0
	bne	.L1739
.L1517:
	cmp	w0, #0
	bne	.L1738
.L1518:
	mov	x0, #8
	add	x0, x19, x0
	ldr	x0, [x0]
	cmp	w0, #0
	bne	.L1737
.L1519:
	mov	x0, #16
	add	x0, x19, x0
	ldr	x0, [x0]
	cmp	w0, #0
	beq	.L1521
	mov	x1, #-1
	add	x0, x0, x1
	mov	x1, #16
	add	x1, x19, x1
	str	x0, [x1]
	b	.L1519
.L1521:
	mov	x0, #40
	add	x0, x19, x0
.L1522:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1536
.L1523:
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L1535
.L1524:
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L1534
.L1525:
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L1533
.L1526:
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L1532
.L1527:
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	bne	.L1531
.L1528:
	mov	x1, #48
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1530
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #48
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1528
.L1530:
	mov	x1, #72
	add	x0, x0, x1
	b	.L1522
.L1531:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1527
.L1532:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1526
.L1533:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1525
.L1534:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1524
.L1535:
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1523
.L1536:
	mov	x1, #-72
	add	x0, x0, x1
.L1537:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1539
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1537
.L1539:
	mov	x1, #72
	add	x0, x0, x1
.L1540:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1544
.L1541:
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1543
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1541
.L1543:
	mov	x1, #72
	add	x0, x0, x1
	b	.L1540
.L1544:
	mov	x1, #-72
	add	x1, x0, x1
	mov	x0, x1
.L1546:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1548
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1546
.L1548:
	mov	x1, x0
	mov	x0, #8
	add	x2, x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #11
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
.L1550:
	ldr	x0, [x2]
	cmp	w0, #0
	beq	.L1555
	mov	x1, #-1
	add	x0, x0, x1
	str	x0, [x2]
	mov	x0, x2
.L1553:
	ldr	x1, [x0]
	mov	x2, #72
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1550
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1553
.L1555:
	mov	x0, #32
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x1, #1
	add	x0, x0, x1
	mov	x1, #32
	add	x1, x2, x1
	str	x0, [x1]
	mov	x0, #104
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x1, #1
	add	x0, x0, x1
	mov	x1, #104
	add	x1, x2, x1
	str	x0, [x1]
	mov	x0, #8
	sub	x0, x2, x0
.L1556:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1558
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1556
.L1558:
	mov	x1, #56
	add	x0, x0, x1
.L1559:
	ldr	x1, [x0]
	mov	x2, #-56
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1561
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-56
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-56
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1559
.L1561:
	mov	x0, x2
.L1562:
	ldr	x1, [x0]
	mov	x2, #56
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1583
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #56
	add	x1, x0, x1
	ldr	x2, [x1]
	mov	x1, #1
	add	x1, x2, x1
	mov	x3, #1
	add	x2, x2, x3
	mov	x3, #56
	add	x3, x0, x3
	str	x2, [x3]
.L1564:
	cmp	w1, #0
	beq	.L1566
	mov	x2, x1
	mov	x1, #-1
	add	x1, x2, x1
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #56
	add	x3, x0, x3
	str	x2, [x3]
	b	.L1564
.L1566:
	mov	x1, #72
	add	x0, x0, x1
.L1567:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1569
	mov	x1, #72
	add	x0, x0, x1
	b	.L1567
.L1569:
	mov	x1, #72
	sub	x0, x0, x1
.L1570:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1562
	mov	x1, #56
	add	x0, x0, x1
.L1572:
	ldr	x1, [x0]
	mov	x2, #-48
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1574
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-48
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-48
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1572
.L1574:
	mov	x0, x2
.L1575:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1582
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #48
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #48
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #8
	sub	x0, x0, x1
.L1577:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L1581
.L1578:
	mov	x1, #56
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1580
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #56
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1578
.L1580:
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #56
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #80
	add	x0, x0, x1
	b	.L1575
.L1581:
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1577
.L1582:
	mov	x1, #80
	sub	x0, x0, x1
	b	.L1570
.L1583:
	mov	x0, x2
.L1584:
	ldr	x1, [x0]
	mov	x2, #-56
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1586
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-56
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-56
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1584
.L1586:
	mov	x1, x2
.L1587:
	ldr	x0, [x1]
	mov	x2, #56
	add	x2, x1, x2
	cmp	w0, #0
	beq	.L1627
	mov	x2, #-1
	add	x0, x0, x2
	str	x0, [x1]
	mov	x0, #56
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x2, #1
	add	x0, x0, x2
	mov	x2, #56
	add	x2, x1, x2
	str	x0, [x2]
	mov	x0, #72
	add	x0, x1, x0
.L1589:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1597
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #40
	add	x0, x0, x1
.L1591:
	ldr	x1, [x0]
	mov	x2, #-32
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1593
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1591
.L1593:
	mov	x0, x2
.L1594:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1596
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1594
.L1596:
	mov	x1, #64
	add	x0, x0, x1
	b	.L1589
.L1597:
	mov	x1, #-16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-16
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	sub	x0, x0, x1
.L1598:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1603
	mov	x1, #40
	add	x0, x0, x1
.L1600:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1602
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1600
.L1602:
	mov	x1, #-112
	add	x0, x0, x1
	b	.L1598
.L1603:
	mov	x1, #72
	add	x0, x0, x1
.L1604:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1606
	mov	x1, #72
	add	x0, x0, x1
	b	.L1604
.L1606:
	mov	x1, #72
	sub	x1, x0, x1
.L1607:
	ldr	x2, [x1]
	mov	x0, #56
	add	x0, x1, x0
	cmp	w2, #0
	beq	.L1623
.L1608:
	mov	x3, #8
	add	x3, x1, x3
	ldr	x3, [x3]
	cmp	w3, #0
	beq	.L1610
	mov	x4, #-1
	add	x3, x3, x4
	mov	x4, #8
	add	x4, x1, x4
	str	x3, [x4]
	b	.L1608
.L1610:
	mov	x3, #-1
	add	x2, x2, x3
	str	x2, [x1]
.L1611:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1619
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-56
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-56
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #48
	sub	x0, x0, x1
.L1613:
	ldr	x1, [x0]
	mov	x2, #-8
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1615
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1613
.L1615:
	mov	x0, x2
.L1616:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1618
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1616
.L1618:
	mov	x1, #56
	add	x0, x0, x1
	b	.L1611
.L1619:
	mov	x1, #-48
	add	x0, x0, x1
.L1620:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1622
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #48
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #48
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1620
.L1622:
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #80
	sub	x1, x0, x1
	b	.L1607
.L1623:
	mov	x0, #56
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x2, #-1
	add	x0, x0, x2
	mov	x2, #56
	add	x2, x1, x2
	str	x0, [x2]
.L1624:
	mov	x0, #24
	add	x0, x1, x0
	ldr	x0, [x0]
	cmp	w0, #0
	beq	.L1626
	mov	x2, #-1
	add	x0, x0, x2
	mov	x2, #24
	add	x2, x1, x2
	str	x0, [x2]
	b	.L1624
.L1626:
	mov	x2, #1
	add	x0, x0, x2
	mov	x2, #24
	add	x2, x1, x2
	str	x0, [x2]
	b	.L1587
.L1627:
	mov	x3, #1
	add	x0, x0, x3
	str	x0, [x1]
	mov	x0, x2
.L1629:
	ldr	x1, [x0]
	mov	x2, #-56
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1631
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-56
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-56
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1629
.L1631:
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x0]
	mov	x0, x2
.L1633:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1736
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #56
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #56
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
.L1635:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1640
	mov	x1, #40
	add	x0, x0, x1
.L1637:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1639
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1637
.L1639:
	mov	x1, #32
	add	x0, x0, x1
	b	.L1635
.L1640:
	mov	x1, #-72
	add	x1, x0, x1
	mov	x0, x1
.L1642:
	ldr	x1, [x0]
	mov	x2, #8
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1657
.L1643:
	mov	x2, #8
	add	x2, x0, x2
	ldr	x2, [x2]
	cmp	w2, #0
	beq	.L1645
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #8
	add	x3, x0, x3
	str	x2, [x3]
	b	.L1643
.L1645:
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #56
	add	x0, x0, x1
.L1646:
	ldr	x1, [x0]
	mov	x2, x0
	mov	x0, #48
	sub	x0, x2, x0
	cmp	w1, #0
	bne	.L1650
.L1647:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1649
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #48
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #48
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1647
.L1649:
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #80
	sub	x0, x0, x1
	b	.L1642
.L1650:
	mov	x3, #-1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #-56
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #1
	add	x1, x1, x3
	mov	x3, #-56
	add	x2, x2, x3
	str	x1, [x2]
.L1651:
	ldr	x1, [x0]
	mov	x2, #-8
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1653
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-24
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1651
.L1653:
	mov	x0, x2
.L1654:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1656
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1654
.L1656:
	mov	x1, #56
	add	x0, x0, x1
	b	.L1646
.L1657:
	mov	x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #5
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
.L1659:
	ldr	x0, [x2]
	cmp	w0, #0
	beq	.L1664
	mov	x1, #-1
	add	x0, x0, x1
	str	x0, [x2]
	mov	x0, x2
.L1662:
	ldr	x1, [x0]
	mov	x2, #72
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1659
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1662
.L1664:
	mov	x0, #32
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x1, #1
	add	x0, x0, x1
	mov	x1, #32
	add	x1, x2, x1
	str	x0, [x1]
	mov	x0, #8
	sub	x0, x2, x0
.L1665:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1667
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1665
.L1667:
	mov	x1, #72
	add	x0, x0, x1
.L1668:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1718
	mov	x1, #40
	add	x0, x0, x1
.L1670:
	ldr	x1, [x0]
	mov	x2, #-40
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1672
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1670
.L1672:
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x0]
	mov	x0, x2
.L1674:
	ldr	x1, [x0]
	mov	x2, x0
	mov	x0, #56
	add	x0, x2, x0
	cmp	w1, #0
	beq	.L1689
	mov	x3, #-1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #40
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #-1
	add	x1, x1, x3
	mov	x3, #40
	add	x2, x2, x3
	str	x1, [x2]
.L1676:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1678
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-56
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-56
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1676
.L1678:
	mov	x1, #56
	sub	x0, x0, x1
.L1679:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1674
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #56
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #56
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	sub	x0, x0, x1
.L1681:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L1688
.L1682:
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1684
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1682
.L1684:
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
.L1685:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1687
	mov	x1, #72
	add	x0, x0, x1
	b	.L1685
.L1687:
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1679
.L1688:
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1681
.L1689:
	mov	x18, x2
	mov	x2, x1
	mov	x1, x18
	mov	x3, #1
	add	x2, x2, x3
	str	x2, [x1]
.L1691:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1693
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #56
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #-1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L1691
.L1693:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-56
	add	x0, x0, x1
.L1694:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1711
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #56
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #56
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #40
	add	x0, x0, x1
.L1696:
	ldr	x1, [x0]
	mov	x2, #-40
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1698
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1696
.L1698:
	mov	x0, x2
.L1699:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1694
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	sub	x0, x0, x1
.L1701:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L1710
.L1702:
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1704
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1702
.L1704:
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
.L1705:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L1709
.L1706:
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1708
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1706
.L1708:
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1699
.L1709:
	mov	x1, #72
	add	x0, x0, x1
	b	.L1705
.L1710:
	mov	x1, #72
	sub	x0, x0, x1
	b	.L1701
.L1711:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x0, x0, x1
.L1712:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1717
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-8
	add	x0, x0, x1
.L1714:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1716
	mov	x1, #72
	add	x0, x0, x1
	b	.L1714
.L1716:
	mov	x1, #-64
	add	x0, x0, x1
	b	.L1712
.L1717:
	mov	x1, #64
	add	x0, x0, x1
	b	.L1668
.L1718:
	mov	x1, #72
	sub	x1, x0, x1
	mov	x0, x1
.L1720:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1722
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1720
.L1722:
	mov	x1, x0
	mov	x0, x1
.L1724:
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1726
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1724
.L1726:
	mov	x1, x0
	mov	x0, #8
	add	x2, x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #5
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
.L1728:
	ldr	x0, [x2]
	cmp	w0, #0
	beq	.L1733
	mov	x1, #-1
	add	x0, x0, x1
	str	x0, [x2]
	mov	x0, x2
.L1731:
	ldr	x1, [x0]
	mov	x2, #72
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1728
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1731
.L1733:
	mov	x0, #32
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x1, #-1
	add	x0, x0, x1
	mov	x1, #32
	add	x1, x2, x1
	str	x0, [x1]
	mov	x0, #8
	sub	x0, x2, x0
.L1734:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1633
	mov	x1, #72
	sub	x0, x0, x1
	b	.L1734
.L1736:
	mov	x1, #24
	add	x1, x0, x1
	b	.L74
.L1737:
	mov	x1, #-1
	add	x0, x0, x1
	mov	x1, #8
	add	x1, x19, x1
	str	x0, [x1]
	b	.L1518
.L1738:
	mov	x1, x0
	mov	x0, #-1
	add	x0, x1, x0
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x19]
	b	.L1517
.L1739:
	mov	x3, #-1
	add	x2, x2, x3
	str	x2, [x1]
	b	.L1516
.L1740:
	mov	x1, #-1
	add	x0, x0, x1
	str	x0, [x19]
	mov	x0, #-56
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	b	.L1509
.L1741:
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
.L1742:
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L324
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1742
.L1744:
	mov	x2, x0
	mov	x0, #-1
	add	x0, x2, x0
	mov	x3, #-1
	add	x2, x2, x3
	str	x2, [x1]
	b	.L75
.L1745:
	mov	x0, #-32
	add	x0, x1, x0
	ldr	x0, [x0]
	bl	putchar
.L1746:
	ldr	x0, [x19]
	cmp	w0, #0
	beq	.L1750
.L1747:
	mov	x0, #48
	add	x0, x19, x0
	ldr	x0, [x0]
	cmp	w0, #0
	beq	.L1749
	mov	x1, #-1
	add	x0, x0, x1
	mov	x1, #48
	add	x1, x19, x1
	str	x0, [x1]
	b	.L1747
.L1749:
	mov	x0, #72
	add	x19, x19, x0
	b	.L1746
.L1750:
	mov	x0, #-72
	add	x1, x19, x0
	mov	x0, x1
.L1752:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1754
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1752
.L1754:
	mov	x1, x0
	mov	x0, #8
	add	x2, x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #10
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
.L1756:
	ldr	x0, [x2]
	cmp	w0, #0
	beq	.L1761
	mov	x1, #-1
	add	x0, x0, x1
	str	x0, [x2]
	mov	x0, x2
.L1759:
	ldr	x1, [x0]
	mov	x2, #72
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1756
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1759
.L1761:
	mov	x0, #40
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x1, #1
	add	x0, x0, x1
	mov	x1, #40
	add	x1, x2, x1
	str	x0, [x1]
	mov	x0, #112
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x1, #1
	add	x0, x0, x1
	mov	x1, #112
	add	x1, x2, x1
	str	x0, [x1]
	mov	x0, #8
	sub	x0, x2, x0
.L1762:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1764
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1762
.L1764:
	mov	x1, #64
	add	x0, x0, x1
.L1765:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1767
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #64
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L1765
.L1767:
	mov	x1, #-64
	add	x0, x0, x1
.L1768:
	ldr	x1, [x0]
	mov	x2, #64
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1789
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #64
	add	x1, x0, x1
	ldr	x2, [x1]
	mov	x1, #1
	add	x1, x2, x1
	mov	x3, #1
	add	x2, x2, x3
	mov	x3, #64
	add	x3, x0, x3
	str	x2, [x3]
.L1770:
	cmp	w1, #0
	beq	.L1772
	mov	x2, x1
	mov	x1, #-1
	add	x1, x2, x1
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #64
	add	x3, x0, x3
	str	x2, [x3]
	b	.L1770
.L1772:
	mov	x1, #72
	add	x0, x0, x1
.L1773:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1775
	mov	x1, #72
	add	x0, x0, x1
	b	.L1773
.L1775:
	mov	x1, #-72
	add	x0, x0, x1
.L1776:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1768
	mov	x1, #64
	add	x0, x0, x1
.L1778:
	ldr	x1, [x0]
	mov	x2, #-56
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1780
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-56
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-56
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1778
.L1780:
	mov	x0, x2
.L1781:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1788
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #56
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #56
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #8
	sub	x0, x0, x1
.L1783:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L1787
.L1784:
	mov	x1, #64
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1786
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #64
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1784
.L1786:
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #64
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #80
	add	x0, x0, x1
	b	.L1781
.L1787:
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1783
.L1788:
	mov	x1, #-80
	add	x0, x0, x1
	b	.L1776
.L1789:
	mov	x0, x2
.L1790:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1792
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #64
	sub	x2, x0, x1
	ldr	x1, [x2]
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x2]
	b	.L1790
.L1792:
	mov	x1, #-64
	add	x1, x0, x1
.L1793:
	ldr	x0, [x1]
	mov	x2, #64
	add	x2, x1, x2
	cmp	w0, #0
	beq	.L1833
	mov	x2, #-1
	add	x0, x0, x2
	str	x0, [x1]
	mov	x0, #64
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x2, #1
	add	x0, x0, x2
	mov	x2, #64
	add	x2, x1, x2
	str	x0, [x2]
	mov	x0, #72
	add	x0, x1, x0
.L1795:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1803
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #48
	add	x0, x0, x1
.L1797:
	ldr	x1, [x0]
	mov	x2, #-40
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1799
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1797
.L1799:
	mov	x0, x2
.L1800:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1802
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #40
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #40
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1800
.L1802:
	mov	x1, #64
	add	x0, x0, x1
	b	.L1795
.L1803:
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	sub	x0, x0, x1
.L1804:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1809
	mov	x1, #48
	add	x0, x0, x1
.L1806:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1808
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1806
.L1808:
	mov	x1, #-120
	add	x0, x0, x1
	b	.L1804
.L1809:
	mov	x1, #72
	add	x0, x0, x1
.L1810:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1812
	mov	x1, #72
	add	x0, x0, x1
	b	.L1810
.L1812:
	mov	x1, #-72
	add	x1, x0, x1
.L1813:
	ldr	x2, [x1]
	mov	x0, #64
	add	x0, x1, x0
	cmp	w2, #0
	beq	.L1829
.L1814:
	mov	x3, #8
	add	x3, x1, x3
	ldr	x3, [x3]
	cmp	w3, #0
	beq	.L1816
	mov	x4, #-1
	add	x3, x3, x4
	mov	x4, #8
	add	x4, x1, x4
	str	x3, [x4]
	b	.L1814
.L1816:
	mov	x3, #-1
	add	x2, x2, x3
	str	x2, [x1]
.L1817:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1825
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-64
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-64
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #56
	sub	x0, x0, x1
.L1819:
	ldr	x1, [x0]
	mov	x2, #-8
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1821
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1819
.L1821:
	mov	x0, x2
.L1822:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1824
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1822
.L1824:
	mov	x1, #64
	add	x0, x0, x1
	b	.L1817
.L1825:
	mov	x1, #-56
	add	x0, x0, x1
.L1826:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1828
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #56
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #56
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1826
.L1828:
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #80
	sub	x1, x0, x1
	b	.L1813
.L1829:
	mov	x0, #64
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x2, #-1
	add	x0, x0, x2
	mov	x2, #64
	add	x2, x1, x2
	str	x0, [x2]
.L1830:
	mov	x0, #24
	add	x0, x1, x0
	ldr	x0, [x0]
	cmp	w0, #0
	beq	.L1832
	mov	x2, #-1
	add	x0, x0, x2
	mov	x2, #24
	add	x2, x1, x2
	str	x0, [x2]
	b	.L1830
.L1832:
	mov	x2, #1
	add	x0, x0, x2
	mov	x2, #24
	add	x2, x1, x2
	str	x0, [x2]
	b	.L1793
.L1833:
	mov	x3, #1
	add	x0, x0, x3
	str	x0, [x1]
	mov	x0, x2
.L1835:
	ldr	x1, [x0]
	mov	x2, #-64
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1837
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-64
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-64
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1835
.L1837:
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x0]
	mov	x0, x2
.L1839:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1943
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #64
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #64
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
.L1841:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1846
	mov	x1, #48
	add	x0, x0, x1
.L1843:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1845
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1843
.L1845:
	mov	x1, #24
	add	x0, x0, x1
	b	.L1841
.L1846:
	mov	x1, #-72
	add	x1, x0, x1
	mov	x0, x1
.L1848:
	ldr	x1, [x0]
	mov	x2, #8
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1863
.L1849:
	mov	x2, #8
	add	x2, x0, x2
	ldr	x2, [x2]
	cmp	w2, #0
	beq	.L1851
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #8
	add	x3, x0, x3
	str	x2, [x3]
	b	.L1849
.L1851:
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #64
	add	x0, x0, x1
.L1852:
	ldr	x1, [x0]
	mov	x2, x0
	mov	x0, #56
	sub	x0, x2, x0
	cmp	w1, #0
	bne	.L1856
.L1853:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1855
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #56
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #56
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1853
.L1855:
	mov	x1, #-8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-8
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #80
	sub	x0, x0, x1
	b	.L1848
.L1856:
	mov	x3, #-1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #-64
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #1
	add	x1, x1, x3
	mov	x3, #-64
	add	x2, x2, x3
	str	x1, [x2]
.L1857:
	ldr	x1, [x0]
	mov	x2, #-8
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1859
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #-1
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-16
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-16
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1857
.L1859:
	mov	x0, x2
.L1860:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1862
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1860
.L1862:
	mov	x1, #64
	add	x0, x0, x1
	b	.L1852
.L1863:
	mov	x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #5
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
.L1865:
	ldr	x0, [x2]
	cmp	w0, #0
	beq	.L1870
	mov	x1, #-1
	add	x0, x0, x1
	str	x0, [x2]
	mov	x0, x2
.L1868:
	ldr	x1, [x0]
	mov	x2, #72
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1865
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1868
.L1870:
	mov	x0, #40
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x1, #1
	add	x0, x0, x1
	mov	x1, #40
	add	x1, x2, x1
	str	x0, [x1]
	mov	x0, #256
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x1, #1
	add	x0, x0, x1
	mov	x1, #256
	add	x1, x2, x1
	str	x0, [x1]
	mov	x0, #208
	add	x0, x2, x0
.L1871:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1873
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1871
.L1873:
	mov	x1, #72
	add	x0, x0, x1
.L1874:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1925
	mov	x1, #48
	add	x0, x0, x1
.L1876:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1878
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-48
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-48
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1876
.L1878:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #48
	sub	x1, x0, x1
	mov	x0, x1
.L1880:
	ldr	x1, [x0]
	mov	x2, x0
	mov	x0, #64
	add	x0, x2, x0
	cmp	w1, #0
	beq	.L1895
	mov	x3, #-1
	add	x1, x1, x3
	str	x1, [x2]
	mov	x1, #48
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #-1
	add	x1, x1, x3
	mov	x3, #48
	add	x2, x2, x3
	str	x1, [x2]
.L1882:
	ldr	x1, [x0]
	mov	x2, #-64
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1884
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-64
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-64
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1882
.L1884:
	mov	x0, x2
.L1885:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1880
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #64
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #64
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	sub	x0, x0, x1
.L1887:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L1894
.L1888:
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1890
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1888
.L1890:
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
.L1891:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1893
	mov	x1, #72
	add	x0, x0, x1
	b	.L1891
.L1893:
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1885
.L1894:
	mov	x1, #72
	sub	x0, x0, x1
	b	.L1887
.L1895:
	mov	x18, x2
	mov	x2, x1
	mov	x1, x18
	mov	x3, #1
	add	x2, x2, x3
	str	x2, [x1]
.L1897:
	ldr	x1, [x0]
	mov	x2, #-64
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1899
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-64
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #-64
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1897
.L1899:
	mov	x3, #1
	add	x1, x1, x3
	str	x1, [x0]
	mov	x0, x2
.L1901:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1918
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #64
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #64
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #48
	add	x0, x0, x1
.L1903:
	ldr	x1, [x0]
	mov	x2, #-48
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1905
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-48
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #-48
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1903
.L1905:
	mov	x0, x2
.L1906:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1901
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #48
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #48
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	sub	x0, x0, x1
.L1908:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L1917
.L1909:
	mov	x1, #24
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1911
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1909
.L1911:
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #24
	add	x2, x0, x2
	str	x1, [x2]
	mov	x1, #72
	add	x0, x0, x1
.L1912:
	ldr	x1, [x0]
	cmp	w1, #0
	bne	.L1916
.L1913:
	mov	x1, #8
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1915
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1913
.L1915:
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #8
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1906
.L1916:
	mov	x1, #72
	add	x0, x0, x1
	b	.L1912
.L1917:
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1908
.L1918:
	mov	x2, #1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #8
	add	x0, x0, x1
.L1919:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1924
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #-8
	add	x0, x0, x1
.L1921:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1923
	mov	x1, #72
	add	x0, x0, x1
	b	.L1921
.L1923:
	mov	x1, #-64
	add	x0, x0, x1
	b	.L1919
.L1924:
	mov	x1, #64
	add	x0, x0, x1
	b	.L1874
.L1925:
	mov	x1, #-72
	add	x1, x0, x1
	mov	x0, x1
.L1927:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1929
	mov	x1, #-72
	add	x0, x0, x1
	b	.L1927
.L1929:
	mov	x1, x0
	mov	x0, x1
.L1931:
	mov	x1, #32
	add	x1, x0, x1
	ldr	x1, [x1]
	cmp	w1, #0
	beq	.L1933
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1931
.L1933:
	mov	x1, x0
	mov	x0, #8
	add	x2, x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #4
	add	x3, x0, x3
	mov	x4, #8
	add	x4, x1, x4
	str	x3, [x4]
	mov	x3, #5
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
.L1935:
	ldr	x0, [x2]
	cmp	w0, #0
	beq	.L1940
	mov	x1, #-1
	add	x0, x0, x1
	str	x0, [x2]
	mov	x0, x2
.L1938:
	ldr	x1, [x0]
	mov	x2, #72
	add	x2, x0, x2
	cmp	w1, #0
	beq	.L1935
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	mov	x1, #72
	add	x1, x0, x1
	ldr	x1, [x1]
	mov	x2, #1
	add	x1, x1, x2
	mov	x2, #72
	add	x2, x0, x2
	str	x1, [x2]
	b	.L1938
.L1940:
	mov	x0, #40
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x1, #-1
	add	x0, x0, x1
	mov	x1, #40
	add	x1, x2, x1
	str	x0, [x1]
	mov	x0, #256
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x1, #-1
	add	x0, x0, x1
	mov	x1, #256
	add	x1, x2, x1
	str	x0, [x1]
	mov	x0, #208
	add	x0, x2, x0
.L1941:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L1839
	mov	x1, #72
	sub	x0, x0, x1
	b	.L1941
.L1943:
	mov	x1, #24
	add	x0, x0, x1
	b	.L43
.L1944:
	mov	w0, #0
	ldr	x19, [x29, 4120]
	ldr	x20, [x29, 4112]
	ldp	x29, x30, [sp], 16
	mov	x16, #4112
	add	sp, sp, x16
	ret
.type main, @function
.size main, .-main
/* end function main */

.section .note.GNU-stack,"",@progbits
