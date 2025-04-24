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
	mov	x1, #8
	add	x0, x29, #16
	add	x0, x0, x1
	ldr	x0, [x0]
	mov	x1, #7
	add	x0, x0, x1
	mov	x2, #8
	add	x1, x29, #16
	add	x1, x1, x2
	str	x0, [x1]
	mov	x1, #16
	add	x0, x29, #16
	add	x2, x0, x1
	mov	x1, #16
	add	x0, x29, #16
	add	x0, x0, x1
	ldr	x0, [x0]
	mov	x1, #10
	add	x0, x0, x1
	mov	x3, #16
	add	x1, x29, #16
	add	x1, x1, x3
	str	x0, [x1]
	mov	x0, x2
.L2:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L4
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #5
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L2
.L4:
	mov	x2, x0
	mov	x0, #7
	add	x0, x1, x0
	str	x0, [x2]
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #10
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L7:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L9
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #5
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L7
.L9:
	mov	x18, x0
	mov	x0, x1
	mov	x1, x18
	mov	x2, #10
	add	x0, x0, x2
	str	x0, [x1]
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x2, #9
	add	x0, x0, x2
	mov	x2, #8
	add	x2, x1, x2
	str	x0, [x2]
	mov	x0, #24
	add	x2, x1, x0
	mov	x0, #24
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #8
	add	x0, x0, x3
	mov	x3, #24
	add	x1, x1, x3
	str	x0, [x1]
	mov	x0, x2
.L12:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L14
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #4
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L12
.L14:
	mov	x2, x0
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #14
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L17:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L19
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #7
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L17
.L19:
	mov	x18, x0
	mov	x0, x1
	mov	x1, x18
	mov	x2, #1
	add	x0, x0, x2
	str	x0, [x1]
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
	mov	x0, x2
.L22:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L24
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #10
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L22
.L24:
	mov	x2, x0
	mov	x0, #2
	add	x0, x1, x0
	str	x0, [x2]
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #19
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L27:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L29
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #6
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L27
.L29:
	mov	x18, x0
	mov	x0, x1
	mov	x1, x18
	mov	x2, #2
	add	x0, x0, x2
	str	x0, [x1]
	mov	x0, #8
	add	x2, x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #19
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
	mov	x0, x2
.L32:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L34
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #6
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L32
.L34:
	mov	x2, x0
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #12
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L37:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L39
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #9
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L37
.L39:
	mov	x18, x0
	mov	x0, x1
	mov	x1, x18
	mov	x2, #1
	add	x0, x0, x2
	str	x0, [x1]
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
	mov	x0, x2
.L42:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L44
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #10
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L42
.L44:
	mov	x2, x0
	mov	x0, #1
	add	x0, x1, x0
	str	x0, [x2]
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #19
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L47:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L49
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #6
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L47
.L49:
	mov	x1, x0
	mov	x0, #8
	add	x2, x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #8
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
	mov	x0, x2
.L52:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L54
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #4
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L52
.L54:
	mov	x2, x0
	mov	x0, #1
	add	x0, x1, x0
	str	x0, [x2]
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #11
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L57:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L59
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #10
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L57
.L59:
	mov	x18, x0
	mov	x0, x1
	mov	x1, x18
	mov	x2, #2
	add	x0, x0, x2
	str	x0, [x1]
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
	mov	x0, x2
.L62:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L64
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #10
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L62
.L64:
	mov	x2, x0
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #8
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L67:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L69
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #4
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L67
.L69:
	mov	x1, x0
	mov	x0, #8
	add	x2, x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #14
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
	mov	x0, x2
.L72:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L74
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #7
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L72
.L74:
	mov	x2, x0
	mov	x0, #1
	add	x0, x1, x0
	str	x0, [x2]
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #10
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L77:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L79
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #10
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L77
.L79:
	mov	x18, x0
	mov	x0, x1
	mov	x1, x18
	mov	x2, #1
	add	x0, x0, x2
	str	x0, [x1]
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
	mov	x0, x2
.L82:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L84
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #10
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L82
.L84:
	mov	x2, x0
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #19
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L87:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L89
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #6
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L87
.L89:
	mov	x1, x0
	mov	x0, #8
	add	x2, x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #8
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
	mov	x0, x2
.L92:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L94
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #4
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L92
.L94:
	mov	x2, x0
	mov	x0, #1
	add	x0, x1, x0
	str	x0, [x2]
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #11
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L97:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L99
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #10
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L97
.L99:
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
	mov	x0, x2
.L102:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L104
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #10
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L102
.L104:
	mov	x2, x0
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #8
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L107:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L109
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #4
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L107
.L109:
	mov	x18, x0
	mov	x0, x1
	mov	x1, x18
	mov	x2, #2
	add	x0, x0, x2
	str	x0, [x1]
	mov	x0, #8
	add	x2, x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #19
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
	mov	x0, x2
.L112:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L114
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #6
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L112
.L114:
	mov	x2, x0
	mov	x0, #4
	add	x0, x1, x0
	str	x0, [x2]
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #10
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L117:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L119
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #10
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L117
.L119:
	mov	x18, x0
	mov	x0, x1
	mov	x1, x18
	mov	x2, #1
	add	x0, x0, x2
	str	x0, [x1]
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
	mov	x0, x2
.L122:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L124
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #10
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L122
.L124:
	mov	x2, x0
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #8
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L127:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L129
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #4
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L127
.L129:
	mov	x18, x0
	mov	x0, x1
	mov	x1, x18
	mov	x2, #2
	add	x0, x0, x2
	str	x0, [x1]
	mov	x0, #8
	add	x2, x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #13
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
	mov	x0, x2
.L132:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L134
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #9
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L132
.L134:
	mov	x2, x0
	mov	x0, #1
	add	x0, x1, x0
	str	x0, [x2]
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #12
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L137:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L139
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #8
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L137
.L139:
	mov	x1, x0
	mov	x0, #8
	add	x2, x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #12
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
	mov	x0, x2
.L142:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L144
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #9
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L142
.L144:
	mov	x2, x0
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #12
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L147:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L149
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #9
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L147
.L149:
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
	mov	x0, x2
.L152:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L154
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #2
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L152
.L154:
	mov	x2, x0
	mov	x0, #2
	add	x0, x1, x0
	str	x0, [x2]
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #19
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L157:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L159
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #6
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L157
.L159:
	mov	x18, x0
	mov	x0, x1
	mov	x1, x18
	mov	x2, #1
	add	x0, x0, x2
	str	x0, [x1]
	mov	x0, #8
	add	x2, x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #12
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
	mov	x0, x2
.L162:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L164
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #8
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L162
.L164:
	mov	x2, x0
	mov	x0, #3
	add	x0, x1, x0
	str	x0, [x2]
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #13
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L167:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L169
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #8
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L167
.L169:
	mov	x18, x0
	mov	x0, x1
	mov	x1, x18
	mov	x2, #1
	add	x0, x0, x2
	str	x0, [x1]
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
	mov	x0, x2
.L172:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L174
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #10
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L172
.L174:
	mov	x2, x0
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #8
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L177:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L179
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #4
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L177
.L179:
	mov	x18, x0
	mov	x0, x1
	mov	x1, x18
	mov	x2, #1
	add	x0, x0, x2
	str	x0, [x1]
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
	mov	x0, x2
.L182:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L184
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #10
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L182
.L184:
	mov	x2, x0
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #11
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L187:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L189
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #10
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L187
.L189:
	mov	x18, x0
	mov	x0, x1
	mov	x1, x18
	mov	x2, #1
	add	x0, x0, x2
	str	x0, [x1]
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
	mov	x0, x2
.L192:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L194
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #10
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L192
.L194:
	mov	x2, x0
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #8
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L197:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L199
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #4
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L197
.L199:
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
	mov	x0, x2
.L202:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L204
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #10
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L202
.L204:
	mov	x2, x0
	mov	x0, #1
	add	x0, x1, x0
	str	x0, [x2]
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #11
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L207:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L209
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #10
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L207
.L209:
	mov	x18, x0
	mov	x0, x1
	mov	x1, x18
	mov	x2, #2
	add	x0, x0, x2
	str	x0, [x1]
	mov	x0, #8
	add	x2, x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #13
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
	mov	x0, x2
.L212:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L214
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #9
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L212
.L214:
	mov	x2, x0
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #11
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L217:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L219
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #10
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L217
.L219:
	mov	x1, x0
	mov	x0, #8
	add	x2, x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #8
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
	mov	x0, x2
.L222:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L224
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #4
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L222
.L224:
	mov	x2, x0
	mov	x0, #1
	add	x0, x1, x0
	str	x0, [x2]
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #12
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L227:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L229
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #8
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L227
.L229:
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
	mov	x0, x2
.L232:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L234
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #10
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L232
.L234:
	mov	x2, x0
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #10
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L237:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L239
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #10
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L237
.L239:
	mov	x1, x0
	mov	x0, #8
	add	x2, x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #8
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
	mov	x0, x2
.L242:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L244
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #4
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L242
.L244:
	mov	x2, x0
	mov	x0, #2
	add	x0, x1, x0
	str	x0, [x2]
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #11
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L247:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L249
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #10
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L247
.L249:
	mov	x18, x0
	mov	x0, x1
	mov	x1, x18
	mov	x2, #1
	add	x0, x0, x2
	str	x0, [x1]
	mov	x0, #8
	add	x2, x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #12
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
	mov	x0, x2
.L252:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L254
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #8
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L252
.L254:
	mov	x2, x0
	mov	x0, #1
	add	x0, x1, x0
	str	x0, [x2]
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #19
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L257:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L259
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #6
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L257
.L259:
	mov	x18, x0
	mov	x0, x1
	mov	x1, x18
	mov	x2, #1
	add	x0, x0, x2
	str	x0, [x1]
	mov	x0, #8
	add	x2, x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #19
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
	mov	x0, x2
.L262:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L264
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #6
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L262
.L264:
	mov	x2, x0
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #8
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L267:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L269
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #4
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L267
.L269:
	mov	x18, x0
	mov	x0, x1
	mov	x1, x18
	mov	x2, #1
	add	x0, x0, x2
	str	x0, [x1]
	mov	x0, #8
	add	x2, x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #13
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
	mov	x0, x2
.L272:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L274
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #8
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L272
.L274:
	mov	x2, x0
	mov	x0, #2
	add	x0, x1, x0
	str	x0, [x2]
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #19
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L277:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L279
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #6
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L277
.L279:
	mov	x1, x0
	mov	x0, #8
	add	x2, x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #8
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
	mov	x0, x2
.L282:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L284
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #4
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L282
.L284:
	mov	x2, x0
	mov	x0, #1
	add	x0, x1, x0
	str	x0, [x2]
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #12
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L287:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L289
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #8
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L287
.L289:
	mov	x1, x0
	mov	x0, #8
	add	x2, x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #19
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
	mov	x0, x2
.L292:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L294
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #6
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L292
.L294:
	mov	x2, x0
	mov	x0, #1
	add	x0, x1, x0
	str	x0, [x2]
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #11
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L297:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L299
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #10
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L297
.L299:
	mov	x1, x0
	mov	x0, #8
	add	x2, x1, x0
	mov	x0, #8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x3, #13
	add	x0, x0, x3
	mov	x3, #8
	add	x1, x1, x3
	str	x0, [x1]
	mov	x0, x2
.L302:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L304
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #9
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L302
.L304:
	mov	x2, x0
	mov	x0, #8
	add	x1, x2, x0
	mov	x0, #8
	add	x0, x2, x0
	ldr	x0, [x0]
	mov	x3, #11
	add	x0, x0, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x0, [x2]
	mov	x0, x1
.L307:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L309
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #10
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L307
.L309:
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
	mov	x0, x2
.L312:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L314
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #10
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L312
.L314:
	mov	x2, x0
	mov	x0, #8
	add	x0, x2, x0
	mov	x1, #8
	add	x1, x2, x1
	ldr	x1, [x1]
	mov	x3, #5
	add	x1, x1, x3
	mov	x3, #8
	add	x2, x2, x3
	str	x1, [x2]
.L316:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L318
	mov	x2, #-8
	add	x2, x0, x2
	ldr	x2, [x2]
	mov	x3, #2
	add	x2, x2, x3
	mov	x3, #-8
	add	x3, x0, x3
	str	x2, [x3]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
	b	.L316
.L318:
	mov	x2, #13
	add	x1, x1, x2
	str	x1, [x0]
.L319:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L321
	mov	x1, #-8
	add	x0, x0, x1
	b	.L319
.L321:
	mov	x1, #32
	add	x1, x0, x1
	mov	x0, x1
.L323:
	ldr	x1, [x0]
	mov	x2, #-8
	add	x19, x0, x2
	cmp	w1, #0
	beq	.L356
.L324:
	ldr	x0, [x19]
	cmp	w0, #0
	beq	.L344
.L325:
	ldr	x0, [x19]
	cmp	w0, #0
	beq	.L327
	mov	x0, #8
	add	x19, x19, x0
	b	.L325
.L327:
	mov	x0, #-16
	mov	x20, x19
	add	x19, x19, x0
	mov	x0, #-16
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #-16
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
.L328:
	ldr	x0, [x19]
	cmp	w0, #0
	beq	.L330
	mov	x0, #-8
	add	x19, x19, x0
	b	.L328
.L330:
	mov	x0, #8
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #16
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #40
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #48
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #56
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #64
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #72
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #80
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #88
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #96
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #104
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #112
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #120
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #128
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #136
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #144
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #152
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #160
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #168
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #176
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #184
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #192
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #200
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #208
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #216
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #224
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #232
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #240
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #248
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #256
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #264
	add	x20, x19, x0
	mov	x0, #264
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x19, x20
.L332:
	ldr	x0, [x19]
	cmp	w0, #0
	beq	.L334
	mov	x0, #-8
	add	x19, x19, x0
	b	.L332
.L334:
	mov	x20, x19
	mov	x0, #8
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #16
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #40
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #48
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #56
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #64
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #72
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #80
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #88
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #96
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #104
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #112
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #120
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #128
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #136
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #144
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #152
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #160
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #264
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #272
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #280
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #288
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #296
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #304
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #312
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #320
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #328
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #336
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #344
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #352
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #360
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #368
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #376
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #384
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #392
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #400
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #408
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #416
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #424
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #432
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #440
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #448
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #456
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #464
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #472
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #480
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #488
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #496
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #504
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #512
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #520
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #528
	add	x19, x20, x0
	mov	x0, #528
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
.L336:
	ldr	x0, [x19]
	cmp	w0, #0
	beq	.L338
	mov	x0, #-8
	add	x19, x19, x0
	b	.L336
.L338:
	mov	x0, #16
	add	x0, x19, x0
	ldr	x0, [x0]
	mov	x1, #-1
	add	x0, x0, x1
	mov	x1, #16
	add	x1, x19, x1
	str	x0, [x1]
	mov	x0, #8
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #16
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #40
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #48
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #56
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #64
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #72
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #80
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #88
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #96
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #104
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #112
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #120
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #128
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #136
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #144
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #152
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #160
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #168
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #176
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #184
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #192
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #200
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #208
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #216
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #224
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #232
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #240
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #248
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #256
	add	x20, x19, x0
	mov	x0, #256
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x19, x20
.L340:
	ldr	x0, [x19]
	cmp	w0, #0
	beq	.L342
	mov	x0, #-8
	add	x19, x19, x0
	b	.L340
.L342:
	mov	x20, x19
	mov	x0, #24
	add	x19, x20, x0
	mov	x0, #24
	add	x0, x20, x0
	ldr	x0, [x0]
	mov	x1, #-1
	add	x0, x0, x1
	mov	x1, #24
	add	x1, x20, x1
	str	x0, [x1]
	b	.L324
.L344:
	mov	x1, #10
	add	x0, x0, x1
	str	x0, [x19]
	mov	x0, #-8
	add	x0, x19, x0
	ldr	x0, [x0]
	mov	x1, #10
	add	x0, x0, x1
	mov	x1, #-8
	add	x1, x19, x1
	str	x0, [x1]
	mov	x0, #16
	sub	x0, x19, x0
	ldr	x1, [x0]
	mov	x2, #-1
	add	x1, x1, x2
	str	x1, [x0]
.L345:
	ldr	x1, [x0]
	cmp	w1, #0
	beq	.L347
	mov	x1, #8
	add	x0, x0, x1
	b	.L345
.L347:
	mov	x1, #-8
	add	x20, x0, x1
	mov	x1, #-8
	add	x0, x0, x1
	ldr	x0, [x0]
	bl	putchar
	mov	x19, x20
.L349:
	ldr	x0, [x19]
	cmp	w0, #0
	beq	.L351
	mov	x0, #-8
	add	x19, x19, x0
	b	.L349
.L351:
	mov	x20, x19
	mov	x0, #8
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #16
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #40
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #48
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #56
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #64
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #72
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #80
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #88
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #96
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #104
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #112
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #120
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #128
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #136
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #144
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #152
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #160
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #168
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #176
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #184
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #192
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #200
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #208
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #216
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #224
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #232
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #240
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #248
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #256
	add	x19, x20, x0
	mov	x0, #256
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
.L353:
	ldr	x0, [x19]
	cmp	w0, #0
	beq	.L355
	mov	x0, #-8
	add	x19, x19, x0
	b	.L353
.L355:
	mov	x0, #32
	add	x0, x19, x0
	mov	x1, #32
	add	x1, x19, x1
	ldr	x1, [x1]
	mov	x2, #-1
	add	x1, x1, x2
	mov	x2, #32
	add	x2, x19, x2
	str	x1, [x2]
	b	.L323
.L356:
	mov	x18, x0
	mov	x0, x1
	mov	x1, x18
	mov	x2, #1
	add	x0, x0, x2
	str	x0, [x1]
	mov	x0, #-8
	add	x0, x1, x0
	ldr	x0, [x0]
	mov	x2, #-2
	add	x0, x0, x2
	mov	x2, #-8
	add	x1, x1, x2
	str	x0, [x1]
.L358:
	ldr	x0, [x19]
	cmp	w0, #0
	beq	.L378
.L359:
	ldr	x0, [x19]
	cmp	w0, #0
	beq	.L361
	mov	x0, #8
	add	x19, x19, x0
	b	.L359
.L361:
	mov	x0, #-16
	mov	x20, x19
	add	x19, x19, x0
	mov	x0, #-16
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #-16
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
.L362:
	ldr	x0, [x19]
	cmp	w0, #0
	beq	.L364
	mov	x0, #-8
	add	x19, x19, x0
	b	.L362
.L364:
	mov	x0, #16
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #40
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #48
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #56
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #64
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #72
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #80
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #88
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #96
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #104
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #112
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #120
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #128
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #136
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #144
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #152
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #160
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #168
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #176
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #184
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #192
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #200
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #208
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #216
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #224
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #232
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #240
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #248
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #256
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #264
	add	x20, x19, x0
	mov	x0, #264
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x19, x20
.L366:
	ldr	x0, [x19]
	cmp	w0, #0
	beq	.L368
	mov	x0, #-8
	add	x19, x19, x0
	b	.L366
.L368:
	mov	x20, x19
	mov	x0, #16
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #40
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #48
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #56
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #64
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #72
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #80
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #88
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #96
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #104
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #112
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #120
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #128
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #136
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #144
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #152
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #160
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #264
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #272
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #280
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #288
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #296
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #304
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #312
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #320
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #328
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #336
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #344
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #352
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #360
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #368
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #376
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #384
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #392
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #400
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #408
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #416
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #424
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #432
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #440
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #448
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #456
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #464
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #472
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #480
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #488
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #496
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #504
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #512
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #520
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #528
	add	x19, x20, x0
	mov	x0, #528
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
.L370:
	ldr	x0, [x19]
	cmp	w0, #0
	beq	.L372
	mov	x0, #-8
	add	x19, x19, x0
	b	.L370
.L372:
	mov	x0, #16
	add	x0, x19, x0
	ldr	x0, [x0]
	mov	x1, #-1
	add	x1, x0, x1
	mov	x2, #16
	add	x2, x19, x2
	str	x1, [x2]
	mov	x1, #-1
	add	x0, x0, x1
	bl	putchar
	mov	x0, #40
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #48
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #56
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #64
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #72
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #80
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #88
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #96
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #104
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #112
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #120
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #128
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #136
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #144
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #152
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #160
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #168
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #176
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #184
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #192
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #200
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #208
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #216
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #224
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #232
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #240
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #248
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #256
	add	x20, x19, x0
	mov	x0, #256
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x19, x20
.L374:
	ldr	x0, [x19]
	cmp	w0, #0
	beq	.L376
	mov	x0, #-8
	add	x19, x19, x0
	b	.L374
.L376:
	mov	x20, x19
	mov	x0, #24
	add	x19, x20, x0
	mov	x0, #24
	add	x0, x20, x0
	ldr	x0, [x0]
	mov	x1, #-1
	add	x0, x0, x1
	mov	x1, #24
	add	x1, x20, x1
	str	x0, [x1]
	b	.L358
.L378:
	mov	x1, #1
	add	x0, x0, x1
	str	x0, [x19]
.L379:
	ldr	x0, [x19]
	cmp	w0, #0
	beq	.L381
	mov	x0, #8
	add	x19, x19, x0
	b	.L379
.L381:
	mov	x20, x19
	mov	x0, #-8
	add	x19, x20, x0
	mov	x0, #-8
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
.L383:
	ldr	x0, [x19]
	cmp	w0, #0
	beq	.L385
	mov	x0, #-8
	add	x19, x19, x0
	b	.L383
.L385:
	mov	x0, #16
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #40
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #48
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #56
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #64
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #72
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #80
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #88
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #104
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #112
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #120
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #128
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #136
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #144
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #152
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #160
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #168
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #176
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #184
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #192
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #200
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #208
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #216
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #224
	add	x20, x19, x0
	mov	x0, #224
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #232
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #240
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #248
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #256
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #224
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x19, x20
.L387:
	ldr	x0, [x19]
	cmp	w0, #0
	beq	.L389
	mov	x0, #8
	add	x19, x19, x0
	b	.L387
.L389:
	mov	x20, x19
	mov	x0, #-16
	add	x19, x20, x0
	mov	x0, #-16
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #-16
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
.L391:
	ldr	x0, [x19]
	cmp	w0, #0
	beq	.L393
	mov	x0, #-8
	add	x19, x19, x0
	b	.L391
.L393:
	mov	x0, #16
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #40
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #48
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #56
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #64
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #72
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #80
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #88
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #104
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #112
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #120
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #128
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #136
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #144
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #152
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #160
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #168
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #176
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #184
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #192
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #200
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #208
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #216
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #224
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #232
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #240
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #248
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #256
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #264
	add	x20, x19, x0
	mov	x0, #264
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x19, x20
.L395:
	ldr	x0, [x19]
	cmp	w0, #0
	beq	.L397
	mov	x0, #-8
	add	x19, x19, x0
	b	.L395
.L397:
	mov	x20, x19
	mov	x0, #16
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #40
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #48
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #56
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #64
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #72
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #80
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #88
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #104
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #112
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #120
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #128
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #136
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #144
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #152
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #160
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #264
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #272
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #280
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #288
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #296
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #304
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #312
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #320
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #328
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #336
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #344
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #352
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #360
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #368
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #376
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #384
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #392
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #400
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #408
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #416
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #424
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #432
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #440
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #448
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #456
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #464
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #472
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #480
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #488
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #496
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #504
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #512
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #520
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #528
	add	x19, x20, x0
	mov	x0, #528
	add	x0, x20, x0
	ldr	x0, [x0]
	bl	putchar
.L399:
	ldr	x0, [x19]
	cmp	w0, #0
	beq	.L401
	mov	x0, #8
	add	x19, x19, x0
	b	.L399
.L401:
	mov	x0, #32
	sub	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #48
	sub	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #72
	sub	x19, x19, x0
	ldr	x0, [x19]
	bl	putchar
.L402:
	ldr	x0, [x19]
	cmp	w0, #0
	beq	.L404
	mov	x0, #-8
	add	x19, x19, x0
	b	.L402
.L404:
	mov	x0, #40
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #48
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #56
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #64
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #72
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #80
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #88
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #96
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #104
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #112
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #120
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #128
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #136
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #144
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #152
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #160
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #168
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #176
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #184
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #192
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #200
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #208
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #216
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #224
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #232
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #240
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #248
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #256
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
	mov	x0, #264
	add	x0, x19, x0
	ldr	x0, [x0]
	bl	putchar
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
