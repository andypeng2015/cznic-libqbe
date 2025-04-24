.text
.balign 16
.globl main
main:
	endbr64
	pushq %rbp
	movq %rsp, %rbp
	subq $4096, %rsp
	pushq %rbx
	pushq %r12
	movl $4096, %edx
	movl $0, %esi
	leaq -4096(%rbp), %rdi
	callq memset
	movq -4096(%rbp), %rax
	addq $13, %rax
	movq %rax, -4096(%rbp)
	leaq -4096(%rbp), %rax
.Lbb1:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb3
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 8(%rax), %rcx
	addq $2, %rcx
	movq %rcx, 8(%rax)
	movq 32(%rax), %rcx
	addq $5, %rcx
	movq %rcx, 32(%rax)
	movq 40(%rax), %rcx
	addq $2, %rcx
	movq %rcx, 40(%rax)
	movq 48(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 48(%rax)
	jmp .Lbb1
.Lbb3:
	movq %rax, %rcx
	movq 40(%rcx), %rax
	addq $6, %rax
	movq %rax, 40(%rcx)
	movq 48(%rcx), %rax
	addq $-3, %rax
	movq %rax, 48(%rcx)
	movq %rcx, %rax
	addq $128, %rax
	movq 128(%rcx), %rdx
	addq $15, %rdx
	movq %rdx, 128(%rcx)
.Lbb5:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb12
.Lbb6:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb8
	addq $72, %rax
	jmp .Lbb6
.Lbb8:
	addq $1, %rcx
	movq %rcx, (%rax)
.Lbb9:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb11
	addq $-72, %rax
	jmp .Lbb9
.Lbb11:
	movq %rax, %rcx
	addq $72, %rax
	movq 72(%rcx), %rdx
	addq $-1, %rdx
	movq %rdx, 72(%rcx)
	jmp .Lbb5
.Lbb12:
	addq $1, %rcx
	movq %rcx, (%rax)
.Lbb13:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb17
.Lbb14:
	movq 64(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb16
	addq $-1, %rcx
	movq %rcx, 64(%rax)
	jmp .Lbb14
.Lbb16:
	addq $72, %rax
	jmp .Lbb13
.Lbb17:
	addq $-72, %rax
.Lbb18:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1910
.Lbb19:
	movq 64(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb21
	addq $-1, %rcx
	movq %rcx, 64(%rax)
	jmp .Lbb19
.Lbb21:
	addq $1, %rcx
	movq %rcx, 64(%rax)
	movq %rax, %rdx
	addq $8, %rdx
	movq 8(%rax), %rcx
	addq $5, %rcx
	movq %rcx, 8(%rax)
.Lbb22:
	movq (%rdx), %rax
	cmpl $0, %eax
	jz .Lbb27
	addq $-1, %rax
	movq %rax, (%rdx)
	movq %rdx, %rax
.Lbb25:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $72, %rdx
	cmpl $0, %ecx
	jz .Lbb22
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 72(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb25
.Lbb27:
	movq 56(%rdx), %rax
	addq $1, %rax
	movq %rax, 56(%rdx)
	movq 272(%rdx), %rax
	addq $1, %rax
	movq %rax, 272(%rdx)
	movq %rdx, %rcx
	addq $136, %rcx
.Lbb28:
	movq (%rcx), %rax
	cmpl $0, %eax
	jz .Lbb30
	addq $-72, %rcx
	jmp .Lbb28
.Lbb30:
	movq %rcx, %rax
	addq $24, %rax
.Lbb31:
	movq 24(%rcx), %rdx
	cmpl $0, %edx
	jz .Lbb33
	addq $-1, %rdx
	movq %rdx, 24(%rcx)
	jmp .Lbb31
.Lbb33:
	addq $1, %rdx
	movq %rdx, 24(%rcx)
.Lbb34:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1908
	addq $48, %rax
.Lbb36:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb40
.Lbb37:
	movq 56(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb39
	addq $-1, %rcx
	movq %rcx, 56(%rax)
	jmp .Lbb37
.Lbb39:
	addq $72, %rax
	jmp .Lbb36
.Lbb40:
	addq $-72, %rax
.Lbb41:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1907
.Lbb42:
	movq 56(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb44
	addq $-1, %rcx
	movq %rcx, 56(%rax)
	jmp .Lbb42
.Lbb44:
	addq $1, %rcx
	movq %rcx, 56(%rax)
	movq %rax, %rdx
	addq $8, %rdx
	movq 8(%rax), %rcx
	addq $4, %rcx
	movq %rcx, 8(%rax)
.Lbb45:
	movq (%rdx), %rax
	cmpl $0, %eax
	jz .Lbb50
	addq $-1, %rax
	movq %rax, (%rdx)
	movq %rdx, %rax
.Lbb48:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $72, %rdx
	cmpl $0, %ecx
	jz .Lbb45
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 72(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb48
.Lbb50:
	movq 48(%rdx), %rcx
	addq $1, %rcx
	movq %rcx, 48(%rdx)
	addq $7, %rax
	movq %rax, (%rdx)
.Lbb51:
	movq (%rdx), %rax
	cmpl $0, %eax
	jz .Lbb56
	addq $-1, %rax
	movq %rax, (%rdx)
	movq %rdx, %rax
.Lbb54:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $72, %rdx
	cmpl $0, %ecx
	jz .Lbb51
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 72(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb54
.Lbb56:
	movq 48(%rdx), %rax
	addq $1, %rax
	movq %rax, 48(%rdx)
	movq %rdx, %rax
	subq $80, %rax
.Lbb57:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb59
	addq $-72, %rax
	jmp .Lbb57
.Lbb59:
	movq %rax, %rcx
	addq $24, %rcx
.Lbb60:
	movq (%rcx), %rax
	movq %rcx, %rbx
	addq $48, %rbx
	cmpl $0, %eax
	jz .Lbb1717
.Lbb61:
	cmpl $0, %eax
	jnz .Lbb1716
.Lbb62:
	movq (%rbx), %rax
	cmpl $0, %eax
	jz .Lbb70
	movq %rbx, %rax
	addq $56, %rax
.Lbb64:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-48, %rdx
	cmpl $0, %ecx
	jz .Lbb66
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -48(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -48(%rax)
	jmp .Lbb64
.Lbb66:
	movq %rdx, %rax
.Lbb67:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb69
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 48(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 48(%rax)
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb67
.Lbb69:
	movq %rax, %rbx
	addq $64, %rbx
	jmp .Lbb62
.Lbb70:
	movq %rbx, %rax
	addq $-72, %rax
.Lbb71:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb73
	addq $-72, %rax
	jmp .Lbb71
.Lbb73:
	addq $72, %rax
.Lbb74:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb82
	addq $64, %rax
.Lbb76:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-56, %rdx
	cmpl $0, %ecx
	jz .Lbb78
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -56(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -56(%rax)
	jmp .Lbb76
.Lbb78:
	movq %rdx, %rax
.Lbb79:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb81
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 56(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 56(%rax)
	movq 40(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 40(%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb79
.Lbb81:
	addq $64, %rax
	jmp .Lbb74
.Lbb82:
	addq $-72, %rax
.Lbb83:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb85
	subq $72, %rax
	jmp .Lbb83
.Lbb85:
	addq $56, %rax
.Lbb86:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-56, %rdx
	cmpl $0, %ecx
	jz .Lbb88
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -56(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -56(%rax)
	jmp .Lbb86
.Lbb88:
	movq %rdx, %rax
.Lbb89:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb91
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 56(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 56(%rax)
	movq 40(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 40(%rax)
	jmp .Lbb89
.Lbb91:
	movq %rax, %rcx
	movq %rcx, %rax
	addq $72, %rax
	movq 72(%rcx), %rdx
	addq $15, %rdx
	movq %rdx, 72(%rcx)
.Lbb93:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb118
.Lbb94:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $72, %rcx
	cmpl $0, %edx
	jz .Lbb96
	movq %rcx, %rax
	jmp .Lbb94
.Lbb96:
	movq %rdx, %rcx
	addq $1, %rcx
	movq %rcx, (%rax)
.Lbb97:
	movq 8(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb117
.Lbb98:
	movq 16(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb116
.Lbb99:
	movq 24(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb115
.Lbb100:
	movq 32(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb114
.Lbb101:
	movq 40(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb113
.Lbb102:
	movq 48(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb112
.Lbb103:
	movq 56(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb111
.Lbb104:
	movq 64(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb110
.Lbb105:
	movq 72(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb109
.Lbb106:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb108
	addq $-72, %rax
	jmp .Lbb106
.Lbb108:
	movq %rax, %rcx
	addq $72, %rax
	movq 72(%rcx), %rdx
	addq $-1, %rdx
	movq %rdx, 72(%rcx)
	jmp .Lbb93
.Lbb109:
	addq $-1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb105
.Lbb110:
	addq $-1, %rcx
	movq %rcx, 64(%rax)
	jmp .Lbb104
.Lbb111:
	addq $-1, %rcx
	movq %rcx, 56(%rax)
	jmp .Lbb103
.Lbb112:
	addq $-1, %rcx
	movq %rcx, 48(%rax)
	jmp .Lbb102
.Lbb113:
	addq $-1, %rcx
	movq %rcx, 40(%rax)
	jmp .Lbb101
.Lbb114:
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb100
.Lbb115:
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb99
.Lbb116:
	addq $-1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb98
.Lbb117:
	addq $-1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb97
.Lbb118:
	addq $1, %rcx
	movq %rcx, (%rax)
.Lbb119:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb121
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	addq $72, %rax
	jmp .Lbb119
.Lbb121:
	addq $-72, %rax
.Lbb122:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb124
	addq $-72, %rax
	jmp .Lbb122
.Lbb124:
	addq $72, %rax
.Lbb125:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb154
	movq 8(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 8(%rax)
	addq $40, %rax
.Lbb127:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-32, %rdx
	cmpl $0, %ecx
	jz .Lbb129
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -32(%rax)
	jmp .Lbb127
.Lbb129:
	movq %rdx, %rax
.Lbb130:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb143
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
	subq $8, %rax
.Lbb132:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb140
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $16, %rax
.Lbb134:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-16, %rdx
	cmpl $0, %ecx
	jz .Lbb136
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -16(%rax)
	jmp .Lbb134
.Lbb136:
	movq %rdx, %rax
.Lbb137:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb139
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb137
.Lbb139:
	addq $1, %rcx
	movq %rcx, (%rax)
	addq $72, %rax
	jmp .Lbb132
.Lbb140:
	addq $-64, %rax
.Lbb141:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb130
	addq $-72, %rax
	jmp .Lbb141
.Lbb143:
	addq $72, %rax
.Lbb144:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb146
	addq $72, %rax
	jmp .Lbb144
.Lbb146:
	subq $72, %rax
.Lbb147:
	movq (%rax), %rcx
	addq $8, %rax
	cmpl $0, %ecx
	jz .Lbb151
.Lbb148:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb150
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 72(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb148
.Lbb150:
	addq $-80, %rax
	jmp .Lbb147
.Lbb151:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb153
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 72(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb151
.Lbb153:
	movq -8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -8(%rax)
	addq $56, %rax
	jmp .Lbb125
.Lbb154:
	addq $-72, %rax
.Lbb155:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb171
.Lbb156:
	movq 8(%rax), %rdx
	cmpl $0, %edx
	jz .Lbb158
	addq $-1, %rdx
	movq %rdx, 8(%rax)
	jmp .Lbb156
.Lbb158:
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $32, %rax
.Lbb159:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb167
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -32(%rax)
	subq $24, %rax
.Lbb161:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-8, %rdx
	cmpl $0, %ecx
	jz .Lbb163
	movq -8(%rax), %rdx
	addq $-1, %rdx
	movq %rdx, -8(%rax)
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -48(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -48(%rax)
	jmp .Lbb161
.Lbb163:
	movq %rdx, %rax
.Lbb164:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb166
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb164
.Lbb166:
	addq $32, %rax
	jmp .Lbb159
.Lbb167:
	addq $-24, %rax
.Lbb168:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb170
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb168
.Lbb170:
	movq -8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -8(%rax)
	subq $80, %rax
	jmp .Lbb155
.Lbb171:
	addq $72, %rax
.Lbb172:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb174
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	addq $72, %rax
	jmp .Lbb172
.Lbb174:
	addq $-72, %rax
.Lbb175:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb177
	addq $-72, %rax
	jmp .Lbb175
.Lbb177:
	addq $72, %rax
.Lbb178:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb207
	movq 8(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 8(%rax)
	addq $48, %rax
.Lbb180:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-40, %rdx
	cmpl $0, %ecx
	jz .Lbb182
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -40(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -40(%rax)
	jmp .Lbb180
.Lbb182:
	movq %rdx, %rax
.Lbb183:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb196
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 40(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 40(%rax)
	subq $8, %rax
.Lbb185:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb193
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $24, %rax
.Lbb187:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-24, %rdx
	cmpl $0, %ecx
	jz .Lbb189
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -24(%rax)
	jmp .Lbb187
.Lbb189:
	movq %rdx, %rax
.Lbb190:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb192
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb190
.Lbb192:
	addq $1, %rcx
	movq %rcx, (%rax)
	addq $72, %rax
	jmp .Lbb185
.Lbb193:
	addq $-64, %rax
.Lbb194:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb183
	addq $-72, %rax
	jmp .Lbb194
.Lbb196:
	addq $72, %rax
.Lbb197:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb199
	addq $72, %rax
	jmp .Lbb197
.Lbb199:
	addq $-72, %rax
.Lbb200:
	movq (%rax), %rcx
	addq $16, %rax
	cmpl $0, %ecx
	jz .Lbb204
.Lbb201:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb203
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 72(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb201
.Lbb203:
	addq $-88, %rax
	jmp .Lbb200
.Lbb204:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb206
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 72(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb204
.Lbb206:
	movq -16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -16(%rax)
	addq $48, %rax
	jmp .Lbb178
.Lbb207:
	addq $-72, %rax
.Lbb208:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb224
.Lbb209:
	movq 8(%rax), %rdx
	cmpl $0, %edx
	jz .Lbb211
	addq $-1, %rdx
	movq %rdx, 8(%rax)
	jmp .Lbb209
.Lbb211:
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $32, %rax
.Lbb212:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb220
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -32(%rax)
	subq $24, %rax
.Lbb214:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-8, %rdx
	cmpl $0, %ecx
	jz .Lbb216
	movq -8(%rax), %rdx
	addq $-1, %rdx
	movq %rdx, -8(%rax)
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -48(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -48(%rax)
	jmp .Lbb214
.Lbb216:
	movq %rdx, %rax
.Lbb217:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb219
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb217
.Lbb219:
	addq $32, %rax
	jmp .Lbb212
.Lbb220:
	addq $-24, %rax
.Lbb221:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb223
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb221
.Lbb223:
	movq -8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -8(%rax)
	subq $80, %rax
	jmp .Lbb208
.Lbb224:
	addq $72, %rax
.Lbb225:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb230
	addq $32, %rax
.Lbb227:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb229
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -288(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -288(%rax)
	jmp .Lbb227
.Lbb229:
	addq $40, %rax
	jmp .Lbb225
.Lbb230:
	movq %rax, %rcx
	addq $-72, %rcx
	movq %rcx, %rax
.Lbb232:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb234
	addq $-72, %rax
	jmp .Lbb232
.Lbb234:
	movq %rax, %rcx
	movq %rcx, %rax
	addq $72, %rax
	movq 72(%rcx), %rdx
	addq $15, %rdx
	movq %rdx, 72(%rcx)
.Lbb236:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb245
.Lbb237:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb239
	addq $72, %rax
	jmp .Lbb237
.Lbb239:
	movq -72(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -72(%rax)
	movq %rax, %rcx
	subq $144, %rcx
	movq %rcx, %rax
.Lbb241:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb243
	addq $-72, %rax
	jmp .Lbb241
.Lbb243:
	movq %rax, %rcx
	movq %rcx, %rax
	addq $72, %rax
	movq 72(%rcx), %rdx
	addq $-1, %rdx
	movq %rdx, 72(%rcx)
	jmp .Lbb236
.Lbb245:
	addq $1, %rcx
	movq %rcx, (%rax)
	movq 168(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 168(%rax)
	addq $144, %rax
.Lbb246:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb248
	subq $72, %rax
	jmp .Lbb246
.Lbb248:
	addq $72, %rax
.Lbb249:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb299
	addq $24, %rax
.Lbb251:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-24, %rdx
	cmpl $0, %ecx
	jz .Lbb253
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -24(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -24(%rax)
	jmp .Lbb251
.Lbb253:
	addq $1, %rcx
	movq %rcx, (%rax)
	movq %rdx, %rax
.Lbb255:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $32, %rax
	cmpl $0, %edx
	jz .Lbb270
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq 24(%rcx), %rdx
	addq $-1, %rdx
	movq %rdx, 24(%rcx)
.Lbb257:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-32, %rdx
	cmpl $0, %ecx
	jz .Lbb259
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -32(%rax)
	jmp .Lbb257
.Lbb259:
	movq %rdx, %rax
.Lbb260:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb255
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
	subq $72, %rax
.Lbb262:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb269
.Lbb263:
	movq 32(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb265
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb263
.Lbb265:
	addq $1, %rcx
	movq %rcx, 32(%rax)
	addq $72, %rax
.Lbb266:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb268
	addq $72, %rax
	jmp .Lbb266
.Lbb268:
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb260
.Lbb269:
	subq $72, %rax
	jmp .Lbb262
.Lbb270:
	addq $1, %rdx
	movq %rdx, (%rcx)
.Lbb271:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-32, %rdx
	cmpl $0, %ecx
	jz .Lbb273
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -32(%rax)
	jmp .Lbb271
.Lbb273:
	addq $1, %rcx
	movq %rcx, (%rax)
	movq %rdx, %rax
.Lbb275:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb292
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 32(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	addq $24, %rax
.Lbb277:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-24, %rdx
	cmpl $0, %ecx
	jz .Lbb279
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -24(%rax)
	jmp .Lbb277
.Lbb279:
	movq %rdx, %rax
.Lbb280:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb275
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	subq $72, %rax
.Lbb282:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb291
.Lbb283:
	movq 24(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb285
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb283
.Lbb285:
	addq $1, %rcx
	movq %rcx, 24(%rax)
	addq $72, %rax
.Lbb286:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb290
.Lbb287:
	movq 8(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb289
	addq $-1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb287
.Lbb289:
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb280
.Lbb290:
	addq $72, %rax
	jmp .Lbb286
.Lbb291:
	addq $-72, %rax
	jmp .Lbb282
.Lbb292:
	addq $1, %rcx
	movq %rcx, (%rax)
	addq $8, %rax
.Lbb293:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb298
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $-8, %rax
.Lbb295:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb297
	addq $72, %rax
	jmp .Lbb295
.Lbb297:
	subq $64, %rax
	jmp .Lbb293
.Lbb298:
	addq $64, %rax
	jmp .Lbb249
.Lbb299:
	addq $-72, %rax
.Lbb300:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb302
	addq $-72, %rax
	jmp .Lbb300
.Lbb302:
	addq $-56, %rax
.Lbb303:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb305
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	movq 32(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb303
.Lbb305:
	movq 72(%rax), %rcx
	movq %rcx, %rdx
	addq $19, %rdx
	movq %rdx, 72(%rax)
	addq $26, %rcx
	movq %rcx, 72(%rax)
	addq $88, %rax
.Lbb306:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-32, %rdx
	cmpl $0, %ecx
	jz .Lbb308
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -32(%rax)
	jmp .Lbb306
.Lbb308:
	movq %rdx, %rax
.Lbb309:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $16, %rdx
	cmpl $0, %ecx
	jnz .Lbb1713
.Lbb310:
	movq (%rdx), %rax
	cmpl $0, %eax
	jz .Lbb1483
	movq -56(%rdx), %rax
	addq $1, %rax
	movq %rax, -56(%rdx)
	movq %rdx, %rax
	subq $64, %rax
.Lbb312:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $8, %rcx
	cmpl $0, %edx
	jz .Lbb317
	addq $-1, %rdx
	movq %rdx, (%rax)
	movq -8(%rax), %rdx
	addq $1, %rdx
	movq %rdx, -8(%rax)
	movq 24(%rax), %rdx
	addq $1, %rdx
	movq %rdx, 24(%rax)
.Lbb314:
	movq 8(%rax), %rdx
	cmpl $0, %edx
	jz .Lbb316
	addq $-1, %rdx
	movq %rdx, 8(%rax)
	jmp .Lbb314
.Lbb316:
	movq %rcx, %rax
	jmp .Lbb312
.Lbb317:
	movq %rcx, %rax
.Lbb318:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb323
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $-16, %rax
.Lbb320:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb322
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	movq 32(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb320
.Lbb322:
	addq $24, %rax
	jmp .Lbb318
.Lbb323:
	addq $104, %rax
.Lbb324:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb332
.Lbb325:
	movq 16(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb331
.Lbb326:
	movq 24(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb330
.Lbb327:
	movq 32(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb329
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb327
.Lbb329:
	addq $72, %rax
	jmp .Lbb324
.Lbb330:
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb326
.Lbb331:
	addq $-1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb325
.Lbb332:
	addq $-72, %rax
.Lbb333:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1482
.Lbb334:
	movq 24(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb336
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb334
.Lbb336:
	addq $72, %rax
.Lbb337:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb345
	addq $40, %rax
.Lbb339:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-32, %rdx
	cmpl $0, %ecx
	jz .Lbb341
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -32(%rax)
	jmp .Lbb339
.Lbb341:
	movq %rdx, %rax
.Lbb342:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb344
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb342
.Lbb344:
	addq $64, %rax
	jmp .Lbb337
.Lbb345:
	addq $-72, %rax
.Lbb346:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb348
	addq $-72, %rax
	jmp .Lbb346
.Lbb348:
	addq $72, %rax
.Lbb349:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb354
	addq $16, %rax
.Lbb351:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb353
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq %rax, %rdx
	subq $72, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb351
.Lbb353:
	addq $56, %rax
	jmp .Lbb349
.Lbb354:
	movq %rax, %rcx
	addq $-72, %rcx
	movq %rcx, %rax
.Lbb356:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb358
	addq $-72, %rax
	jmp .Lbb356
.Lbb358:
	movq %rax, %rcx
	movq %rcx, %rax
	addq $72, %rax
	movq 72(%rcx), %rdx
	addq $15, %rdx
	movq %rdx, 72(%rcx)
.Lbb360:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb385
.Lbb361:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $72, %rcx
	cmpl $0, %edx
	jz .Lbb363
	movq %rcx, %rax
	jmp .Lbb361
.Lbb363:
	movq %rdx, %rcx
	addq $1, %rcx
	movq %rcx, (%rax)
.Lbb364:
	movq 8(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb384
.Lbb365:
	movq 16(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb383
.Lbb366:
	movq 24(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb382
.Lbb367:
	movq 32(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb381
.Lbb368:
	movq 40(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb380
.Lbb369:
	movq 48(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb379
.Lbb370:
	movq 56(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb378
.Lbb371:
	movq 64(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb377
.Lbb372:
	movq 72(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb376
.Lbb373:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb375
	addq $-72, %rax
	jmp .Lbb373
.Lbb375:
	movq %rax, %rcx
	addq $72, %rax
	movq 72(%rcx), %rdx
	addq $-1, %rdx
	movq %rdx, 72(%rcx)
	jmp .Lbb360
.Lbb376:
	addq $-1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb372
.Lbb377:
	addq $-1, %rcx
	movq %rcx, 64(%rax)
	jmp .Lbb371
.Lbb378:
	addq $-1, %rcx
	movq %rcx, 56(%rax)
	jmp .Lbb370
.Lbb379:
	addq $-1, %rcx
	movq %rcx, 48(%rax)
	jmp .Lbb369
.Lbb380:
	addq $-1, %rcx
	movq %rcx, 40(%rax)
	jmp .Lbb368
.Lbb381:
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb367
.Lbb382:
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb366
.Lbb383:
	addq $-1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb365
.Lbb384:
	addq $-1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb364
.Lbb385:
	addq $1, %rcx
	movq %rcx, (%rax)
.Lbb386:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb388
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	addq $72, %rax
	jmp .Lbb386
.Lbb388:
	subq $72, %rax
.Lbb389:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb391
	addq $-72, %rax
	jmp .Lbb389
.Lbb391:
	addq $72, %rax
.Lbb392:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb421
	movq 8(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 8(%rax)
	addq $48, %rax
.Lbb394:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-40, %rdx
	cmpl $0, %ecx
	jz .Lbb396
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -40(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -40(%rax)
	jmp .Lbb394
.Lbb396:
	movq %rdx, %rax
.Lbb397:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb410
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 40(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 40(%rax)
	subq $8, %rax
.Lbb399:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb407
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $16, %rax
.Lbb401:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb403
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -16(%rax)
	jmp .Lbb401
.Lbb403:
	subq $16, %rax
.Lbb404:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb406
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb404
.Lbb406:
	addq $1, %rcx
	movq %rcx, (%rax)
	addq $72, %rax
	jmp .Lbb399
.Lbb407:
	addq $-64, %rax
.Lbb408:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb397
	addq $-72, %rax
	jmp .Lbb408
.Lbb410:
	addq $72, %rax
.Lbb411:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb413
	addq $72, %rax
	jmp .Lbb411
.Lbb413:
	addq $-72, %rax
.Lbb414:
	movq (%rax), %rcx
	addq $8, %rax
	cmpl $0, %ecx
	jz .Lbb418
.Lbb415:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb417
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 72(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb415
.Lbb417:
	addq $-80, %rax
	jmp .Lbb414
.Lbb418:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb420
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 72(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb418
.Lbb420:
	movq -8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -8(%rax)
	addq $56, %rax
	jmp .Lbb392
.Lbb421:
	addq $-72, %rax
.Lbb422:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb438
.Lbb423:
	movq 8(%rax), %rdx
	cmpl $0, %edx
	jz .Lbb425
	addq $-1, %rdx
	movq %rdx, 8(%rax)
	jmp .Lbb423
.Lbb425:
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $24, %rax
.Lbb426:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb434
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -24(%rax)
	subq $16, %rax
.Lbb428:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-8, %rdx
	cmpl $0, %ecx
	jz .Lbb430
	movq -8(%rax), %rdx
	addq $-1, %rdx
	movq %rdx, -8(%rax)
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -56(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -56(%rax)
	jmp .Lbb428
.Lbb430:
	movq %rdx, %rax
.Lbb431:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb433
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb431
.Lbb433:
	addq $24, %rax
	jmp .Lbb426
.Lbb434:
	addq $-16, %rax
.Lbb435:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb437
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb435
.Lbb437:
	movq -8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -8(%rax)
	subq $80, %rax
	jmp .Lbb422
.Lbb438:
	addq $72, %rax
.Lbb439:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb447
	addq $48, %rax
.Lbb441:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb443
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq %rax, %rdx
	subq $40, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb441
.Lbb443:
	addq $-40, %rax
.Lbb444:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb446
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 40(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 40(%rax)
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb444
.Lbb446:
	addq $64, %rax
	jmp .Lbb439
.Lbb447:
	addq $-72, %rax
.Lbb448:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb450
	addq $-72, %rax
	jmp .Lbb448
.Lbb450:
	addq $72, %rax
.Lbb451:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb453
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	addq $72, %rax
	jmp .Lbb451
.Lbb453:
	addq $-72, %rax
.Lbb454:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb456
	addq $-72, %rax
	jmp .Lbb454
.Lbb456:
	addq $72, %rax
.Lbb457:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb486
	movq 8(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 8(%rax)
	addq $48, %rax
.Lbb459:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-40, %rdx
	cmpl $0, %ecx
	jz .Lbb461
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -40(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -40(%rax)
	jmp .Lbb459
.Lbb461:
	movq %rdx, %rax
.Lbb462:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb475
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 40(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 40(%rax)
	subq $8, %rax
.Lbb464:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb472
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $16, %rax
.Lbb466:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-16, %rdx
	cmpl $0, %ecx
	jz .Lbb468
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -16(%rax)
	jmp .Lbb466
.Lbb468:
	movq %rdx, %rax
.Lbb469:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb471
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb469
.Lbb471:
	addq $1, %rcx
	movq %rcx, (%rax)
	addq $72, %rax
	jmp .Lbb464
.Lbb472:
	addq $-64, %rax
.Lbb473:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb462
	addq $-72, %rax
	jmp .Lbb473
.Lbb475:
	addq $72, %rax
.Lbb476:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb478
	addq $72, %rax
	jmp .Lbb476
.Lbb478:
	addq $-72, %rax
.Lbb479:
	movq (%rax), %rcx
	addq $8, %rax
	cmpl $0, %ecx
	jz .Lbb483
.Lbb480:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb482
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 72(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb480
.Lbb482:
	addq $-80, %rax
	jmp .Lbb479
.Lbb483:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb485
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 72(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb483
.Lbb485:
	movq -8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -8(%rax)
	addq $56, %rax
	jmp .Lbb457
.Lbb486:
	addq $-72, %rax
.Lbb487:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb503
.Lbb488:
	movq 8(%rax), %rdx
	cmpl $0, %edx
	jz .Lbb490
	addq $-1, %rdx
	movq %rdx, 8(%rax)
	jmp .Lbb488
.Lbb490:
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $32, %rax
.Lbb491:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb499
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -32(%rax)
	subq $24, %rax
.Lbb493:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-8, %rdx
	cmpl $0, %ecx
	jz .Lbb495
	movq -8(%rax), %rdx
	addq $-1, %rdx
	movq %rdx, -8(%rax)
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -48(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -48(%rax)
	jmp .Lbb493
.Lbb495:
	movq %rdx, %rax
.Lbb496:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb498
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb496
.Lbb498:
	addq $32, %rax
	jmp .Lbb491
.Lbb499:
	addq $-24, %rax
.Lbb500:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb502
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb500
.Lbb502:
	movq -8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -8(%rax)
	subq $80, %rax
	jmp .Lbb487
.Lbb503:
	addq $72, %rax
.Lbb504:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb509
	addq $32, %rax
.Lbb506:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb508
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -288(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -288(%rax)
	jmp .Lbb506
.Lbb508:
	addq $40, %rax
	jmp .Lbb504
.Lbb509:
	addq $-72, %rax
.Lbb510:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb512
	addq $-72, %rax
	jmp .Lbb510
.Lbb512:
	addq $72, %rax
.Lbb513:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb518
	addq $24, %rax
.Lbb515:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb517
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -288(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -288(%rax)
	jmp .Lbb515
.Lbb517:
	addq $48, %rax
	jmp .Lbb513
.Lbb518:
	movq %rax, %rcx
	addq $-72, %rcx
	movq %rcx, %rax
.Lbb520:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb522
	addq $-72, %rax
	jmp .Lbb520
.Lbb522:
	movq %rax, %rcx
	movq %rcx, %rax
	addq $72, %rax
	movq 72(%rcx), %rdx
	movq %rdx, %rsi
	addq $8, %rsi
	movq %rsi, 72(%rcx)
	addq $15, %rdx
	movq %rdx, 72(%rcx)
.Lbb524:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb533
.Lbb525:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb527
	addq $72, %rax
	jmp .Lbb525
.Lbb527:
	movq -72(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -72(%rax)
	movq %rax, %rcx
	subq $144, %rcx
	movq %rcx, %rax
.Lbb529:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb531
	addq $-72, %rax
	jmp .Lbb529
.Lbb531:
	movq %rax, %rcx
	movq %rcx, %rax
	addq $72, %rax
	movq 72(%rcx), %rdx
	addq $-1, %rdx
	movq %rdx, 72(%rcx)
	jmp .Lbb524
.Lbb533:
	addq $1, %rcx
	movq %rcx, (%rax)
.Lbb534:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb542
	addq $64, %rax
.Lbb536:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-56, %rdx
	cmpl $0, %ecx
	jz .Lbb538
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -56(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -56(%rax)
	jmp .Lbb536
.Lbb538:
	movq %rdx, %rax
.Lbb539:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb541
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 56(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 56(%rax)
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb539
.Lbb541:
	addq $64, %rax
	jmp .Lbb534
.Lbb542:
	addq $-72, %rax
.Lbb543:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb545
	addq $-72, %rax
	jmp .Lbb543
.Lbb545:
	addq $72, %rax
.Lbb546:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb550
.Lbb547:
	movq 48(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb549
	addq $-1, %rcx
	movq %rcx, 48(%rax)
	jmp .Lbb547
.Lbb549:
	addq $72, %rax
	jmp .Lbb546
.Lbb550:
	addq $-72, %rax
.Lbb551:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb553
	addq $-72, %rax
	jmp .Lbb551
.Lbb553:
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
	addq $40, %rax
.Lbb554:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb556
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -8(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -8(%rax)
	movq %rax, %rdx
	subq $40, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb554
.Lbb556:
	addq $8, %rax
.Lbb557:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb565
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $-48, %rax
.Lbb559:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $40, %rdx
	cmpl $0, %ecx
	jz .Lbb561
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 40(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 40(%rax)
	movq 32(%rax), %rcx
	addq $2, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb559
.Lbb561:
	movq %rdx, %rax
.Lbb562:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb564
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq %rax, %rdx
	subq $40, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb562
.Lbb564:
	movq -8(%rax), %rdx
	addq $-1, %rdx
	movq %rdx, -8(%rax)
	addq $1, %rcx
	movq %rcx, (%rax)
	addq $8, %rax
	jmp .Lbb557
.Lbb565:
	addq $-8, %rax
.Lbb566:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb568
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb566
.Lbb568:
	addq $-40, %rax
.Lbb569:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1481
.Lbb570:
	movq 48(%rax), %rdx
	cmpl $0, %edx
	jz .Lbb572
	addq $-1, %rdx
	movq %rdx, 48(%rax)
	jmp .Lbb570
.Lbb572:
	addq $1, %rcx
	movq %rcx, (%rax)
	addq $32, %rax
.Lbb573:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-32, %rdx
	cmpl $0, %ecx
	jz .Lbb575
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -32(%rax)
	jmp .Lbb573
.Lbb575:
	addq $1, %rcx
	movq %rcx, (%rax)
	movq %rdx, %rax
.Lbb577:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $32, %rdx
	cmpl $0, %ecx
	jz .Lbb707
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 32(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	addq $72, %rax
.Lbb579:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb629
	addq $16, %rax
.Lbb581:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-16, %rdx
	cmpl $0, %ecx
	jz .Lbb583
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -16(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -16(%rax)
	jmp .Lbb581
.Lbb583:
	addq $1, %rcx
	movq %rcx, (%rax)
	movq %rdx, %rax
.Lbb585:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $24, %rax
	cmpl $0, %edx
	jz .Lbb600
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq 16(%rcx), %rdx
	addq $-1, %rdx
	movq %rdx, 16(%rcx)
.Lbb587:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-24, %rdx
	cmpl $0, %ecx
	jz .Lbb589
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -24(%rax)
	jmp .Lbb587
.Lbb589:
	movq %rdx, %rax
.Lbb590:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb585
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	subq $72, %rax
.Lbb592:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb599
.Lbb593:
	movq 24(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb595
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb593
.Lbb595:
	addq $1, %rcx
	movq %rcx, 24(%rax)
	addq $72, %rax
.Lbb596:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb598
	addq $72, %rax
	jmp .Lbb596
.Lbb598:
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb590
.Lbb599:
	addq $-72, %rax
	jmp .Lbb592
.Lbb600:
	addq $1, %rdx
	movq %rdx, (%rcx)
.Lbb601:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-24, %rdx
	cmpl $0, %ecx
	jz .Lbb603
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -24(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -24(%rax)
	jmp .Lbb601
.Lbb603:
	addq $1, %rcx
	movq %rcx, (%rax)
	movq %rdx, %rax
.Lbb605:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb622
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	addq $16, %rax
.Lbb607:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-16, %rdx
	cmpl $0, %ecx
	jz .Lbb609
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -16(%rax)
	jmp .Lbb607
.Lbb609:
	movq %rdx, %rax
.Lbb610:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb605
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	subq $72, %rax
.Lbb612:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb621
.Lbb613:
	movq 32(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb615
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb613
.Lbb615:
	addq $1, %rcx
	movq %rcx, 32(%rax)
	addq $72, %rax
.Lbb616:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb620
.Lbb617:
	movq 8(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb619
	addq $-1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb617
.Lbb619:
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb610
.Lbb620:
	addq $72, %rax
	jmp .Lbb616
.Lbb621:
	subq $72, %rax
	jmp .Lbb612
.Lbb622:
	addq $1, %rcx
	movq %rcx, (%rax)
	addq $8, %rax
.Lbb623:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb628
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $-8, %rax
.Lbb625:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb627
	addq $72, %rax
	jmp .Lbb625
.Lbb627:
	addq $-64, %rax
	jmp .Lbb623
.Lbb628:
	addq $64, %rax
	jmp .Lbb579
.Lbb629:
	addq $-72, %rax
.Lbb630:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb632
	addq $-72, %rax
	jmp .Lbb630
.Lbb632:
	addq $32, %rax
.Lbb633:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-32, %rdx
	cmpl $0, %ecx
	jz .Lbb635
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -32(%rax)
	jmp .Lbb633
.Lbb635:
	movq %rdx, %rax
.Lbb636:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb669
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
	addq $72, %rax
.Lbb638:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb646
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	addq $24, %rax
.Lbb640:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-16, %rdx
	cmpl $0, %ecx
	jz .Lbb642
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -16(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -16(%rax)
	jmp .Lbb640
.Lbb642:
	movq %rdx, %rax
.Lbb643:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb645
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb643
.Lbb645:
	addq $64, %rax
	jmp .Lbb638
.Lbb646:
	movq %rax, %rdx
	subq $64, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	subq $72, %rax
.Lbb647:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb650
.Lbb648:
	movq 32(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb636
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb648
.Lbb650:
	addq $8, %rax
.Lbb651:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $8, %rax
	cmpl $0, %edx
	jnz .Lbb660
.Lbb652:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $8, %rax
	cmpl $0, %edx
	jnz .Lbb656
.Lbb653:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb655
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb653
.Lbb655:
	subq $96, %rax
	jmp .Lbb647
.Lbb656:
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq 32(%rcx), %rdx
	addq $1, %rdx
	movq %rdx, 32(%rcx)
.Lbb657:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb659
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	movq %rax, %rdx
	subq $88, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb657
.Lbb659:
	addq $-8, %rax
	jmp .Lbb652
.Lbb660:
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq 40(%rcx), %rdx
	addq $1, %rdx
	movq %rdx, 40(%rcx)
.Lbb661:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $8, %rax
	cmpl $0, %edx
	jnz .Lbb665
.Lbb662:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb664
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	movq %rax, %rdx
	subq $88, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb662
.Lbb664:
	addq $-16, %rax
	jmp .Lbb651
.Lbb665:
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq 32(%rcx), %rdx
	addq $-1, %rdx
	movq %rdx, 32(%rcx)
	movq %rcx, %rdx
	subq $80, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
.Lbb666:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb668
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb666
.Lbb668:
	addq $-8, %rax
	jmp .Lbb661
.Lbb669:
	addq $24, %rax
.Lbb670:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-24, %rdx
	cmpl $0, %ecx
	jz .Lbb672
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -24(%rax)
	jmp .Lbb670
.Lbb672:
	movq %rdx, %rax
.Lbb673:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb577
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	addq $72, %rax
.Lbb675:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb683
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	addq $16, %rax
.Lbb677:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-8, %rdx
	cmpl $0, %ecx
	jz .Lbb679
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -8(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -8(%rax)
	jmp .Lbb677
.Lbb679:
	movq %rdx, %rax
.Lbb680:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb682
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb680
.Lbb682:
	addq $64, %rax
	jmp .Lbb675
.Lbb683:
	movq %rax, %rdx
	subq $64, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	subq $72, %rax
.Lbb684:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb706
	addq $8, %rax
.Lbb686:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $16, %rax
	cmpl $0, %edx
	jnz .Lbb696
.Lbb687:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb692
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	subq $8, %rax
.Lbb689:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb691
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 32(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	movq %rax, %rdx
	subq $80, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb689
.Lbb691:
	addq $8, %rax
	jmp .Lbb687
.Lbb692:
	addq $-8, %rax
.Lbb693:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb695
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb693
.Lbb695:
	addq $-88, %rax
	jmp .Lbb684
.Lbb696:
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq 40(%rcx), %rdx
	addq $1, %rdx
	movq %rdx, 40(%rcx)
.Lbb697:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb702
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	movq %rax, %rdx
	subq $88, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	subq $8, %rax
.Lbb699:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb701
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb699
.Lbb701:
	addq $8, %rax
	jmp .Lbb697
.Lbb702:
	addq $-8, %rax
.Lbb703:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb705
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 32(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	movq %rax, %rdx
	subq $80, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb703
.Lbb705:
	addq $-8, %rax
	jmp .Lbb686
.Lbb706:
	movq 48(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 48(%rax)
	jmp .Lbb673
.Lbb707:
	movq %rdx, %rax
.Lbb708:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-32, %rdx
	cmpl $0, %ecx
	jz .Lbb710
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -32(%rax)
	jmp .Lbb708
.Lbb710:
	movq %rdx, %rax
.Lbb711:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $72, %rcx
	cmpl $0, %edx
	jnz .Lbb1456
.Lbb712:
	movq 8(%rax), %rdx
	cmpl $0, %edx
	jnz .Lbb1455
.Lbb713:
	movq 24(%rax), %rdx
	cmpl $0, %edx
	jnz .Lbb1454
.Lbb714:
	movq 32(%rax), %rdx
	cmpl $0, %edx
	jz .Lbb716
	addq $-1, %rdx
	movq %rdx, 32(%rax)
	jmp .Lbb714
.Lbb716:
	movq %rcx, %rax
.Lbb717:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb723
.Lbb718:
	movq 16(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb722
.Lbb719:
	movq 24(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb721
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb719
.Lbb721:
	addq $72, %rax
	jmp .Lbb717
.Lbb722:
	addq $-1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb718
.Lbb723:
	addq $-72, %rax
.Lbb724:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb726
	addq $-72, %rax
	jmp .Lbb724
.Lbb726:
	addq $72, %rax
.Lbb727:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb735
	addq $40, %rax
.Lbb729:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb731
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq %rax, %rdx
	subq $32, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb729
.Lbb731:
	addq $-32, %rax
.Lbb732:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb734
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb732
.Lbb734:
	addq $64, %rax
	jmp .Lbb727
.Lbb735:
	movq %rax, %rcx
	addq $-72, %rcx
	movq %rcx, %rax
.Lbb737:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb739
	addq $-72, %rax
	jmp .Lbb737
.Lbb739:
	movq %rax, %rcx
	movq %rcx, %rax
	addq $72, %rax
	movq 72(%rcx), %rdx
	addq $15, %rdx
	movq %rdx, 72(%rcx)
.Lbb741:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb766
.Lbb742:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $72, %rcx
	cmpl $0, %edx
	jz .Lbb744
	movq %rcx, %rax
	jmp .Lbb742
.Lbb744:
	movq %rdx, %rcx
	addq $1, %rcx
	movq %rcx, (%rax)
.Lbb745:
	movq 8(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb765
.Lbb746:
	movq 16(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb764
.Lbb747:
	movq 24(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb763
.Lbb748:
	movq 32(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb762
.Lbb749:
	movq 40(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb761
.Lbb750:
	movq 48(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb760
.Lbb751:
	movq 56(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb759
.Lbb752:
	movq 64(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb758
.Lbb753:
	movq 72(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb757
.Lbb754:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb756
	addq $-72, %rax
	jmp .Lbb754
.Lbb756:
	movq %rax, %rcx
	addq $72, %rax
	movq 72(%rcx), %rdx
	addq $-1, %rdx
	movq %rdx, 72(%rcx)
	jmp .Lbb741
.Lbb757:
	addq $-1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb753
.Lbb758:
	addq $-1, %rcx
	movq %rcx, 64(%rax)
	jmp .Lbb752
.Lbb759:
	addq $-1, %rcx
	movq %rcx, 56(%rax)
	jmp .Lbb751
.Lbb760:
	addq $-1, %rcx
	movq %rcx, 48(%rax)
	jmp .Lbb750
.Lbb761:
	addq $-1, %rcx
	movq %rcx, 40(%rax)
	jmp .Lbb749
.Lbb762:
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb748
.Lbb763:
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb747
.Lbb764:
	addq $-1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb746
.Lbb765:
	addq $-1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb745
.Lbb766:
	addq $1, %rcx
	movq %rcx, (%rax)
.Lbb767:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb769
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	addq $72, %rax
	jmp .Lbb767
.Lbb769:
	addq $-72, %rax
.Lbb770:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb772
	addq $-72, %rax
	jmp .Lbb770
.Lbb772:
	addq $72, %rax
.Lbb773:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb802
	movq 8(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 8(%rax)
	addq $40, %rax
.Lbb775:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-32, %rdx
	cmpl $0, %ecx
	jz .Lbb777
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -32(%rax)
	jmp .Lbb775
.Lbb777:
	movq %rdx, %rax
.Lbb778:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb791
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
	subq $8, %rax
.Lbb780:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb788
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $16, %rax
.Lbb782:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-16, %rdx
	cmpl $0, %ecx
	jz .Lbb784
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -16(%rax)
	jmp .Lbb782
.Lbb784:
	movq %rdx, %rax
.Lbb785:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb787
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb785
.Lbb787:
	addq $1, %rcx
	movq %rcx, (%rax)
	addq $72, %rax
	jmp .Lbb780
.Lbb788:
	addq $-64, %rax
.Lbb789:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb778
	addq $-72, %rax
	jmp .Lbb789
.Lbb791:
	addq $72, %rax
.Lbb792:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb794
	addq $72, %rax
	jmp .Lbb792
.Lbb794:
	subq $72, %rax
.Lbb795:
	movq (%rax), %rcx
	addq $8, %rax
	cmpl $0, %ecx
	jz .Lbb799
.Lbb796:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb798
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 72(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb796
.Lbb798:
	addq $-80, %rax
	jmp .Lbb795
.Lbb799:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb801
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 72(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb799
.Lbb801:
	movq -8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -8(%rax)
	addq $56, %rax
	jmp .Lbb773
.Lbb802:
	addq $-72, %rax
.Lbb803:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb819
.Lbb804:
	movq 8(%rax), %rdx
	cmpl $0, %edx
	jz .Lbb806
	addq $-1, %rdx
	movq %rdx, 8(%rax)
	jmp .Lbb804
.Lbb806:
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $24, %rax
.Lbb807:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb815
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -24(%rax)
	subq $16, %rax
.Lbb809:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-8, %rdx
	cmpl $0, %ecx
	jz .Lbb811
	movq -8(%rax), %rdx
	addq $-1, %rdx
	movq %rdx, -8(%rax)
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -56(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -56(%rax)
	jmp .Lbb809
.Lbb811:
	movq %rdx, %rax
.Lbb812:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb814
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb812
.Lbb814:
	addq $24, %rax
	jmp .Lbb807
.Lbb815:
	addq $-16, %rax
.Lbb816:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb818
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb816
.Lbb818:
	movq -8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -8(%rax)
	subq $80, %rax
	jmp .Lbb803
.Lbb819:
	addq $72, %rax
.Lbb820:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb825
	addq $24, %rax
.Lbb822:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb824
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -288(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -288(%rax)
	jmp .Lbb822
.Lbb824:
	addq $48, %rax
	jmp .Lbb820
.Lbb825:
	movq %rax, %rcx
	addq $-72, %rcx
	movq %rcx, %rax
.Lbb827:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb829
	addq $-72, %rax
	jmp .Lbb827
.Lbb829:
	movq %rax, %rcx
	movq %rcx, %rax
.Lbb831:
	movq 40(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb833
	addq $-1, %rcx
	movq %rcx, 40(%rax)
	jmp .Lbb831
.Lbb833:
	movq %rax, %rcx
	movq %rcx, %rax
	addq $72, %rax
	movq 72(%rcx), %rdx
	addq $15, %rdx
	movq %rdx, 72(%rcx)
.Lbb835:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb844
.Lbb836:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb838
	addq $72, %rax
	jmp .Lbb836
.Lbb838:
	movq -72(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -72(%rax)
	movq %rax, %rcx
	subq $144, %rcx
	movq %rcx, %rax
.Lbb840:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb842
	addq $-72, %rax
	jmp .Lbb840
.Lbb842:
	movq %rax, %rcx
	movq %rcx, %rax
	addq $72, %rax
	movq 72(%rcx), %rdx
	addq $-1, %rdx
	movq %rdx, 72(%rcx)
	jmp .Lbb835
.Lbb844:
	addq $1, %rcx
	movq %rcx, (%rax)
.Lbb845:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb895
	addq $24, %rax
.Lbb847:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-24, %rdx
	cmpl $0, %ecx
	jz .Lbb849
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -24(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -24(%rax)
	jmp .Lbb847
.Lbb849:
	addq $1, %rcx
	movq %rcx, (%rax)
	movq %rdx, %rax
.Lbb851:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $32, %rax
	cmpl $0, %edx
	jz .Lbb866
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq 24(%rcx), %rdx
	addq $-1, %rdx
	movq %rdx, 24(%rcx)
.Lbb853:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-32, %rdx
	cmpl $0, %ecx
	jz .Lbb855
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -32(%rax)
	jmp .Lbb853
.Lbb855:
	movq %rdx, %rax
.Lbb856:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb851
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
	subq $72, %rax
.Lbb858:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb865
.Lbb859:
	movq 32(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb861
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb859
.Lbb861:
	addq $1, %rcx
	movq %rcx, 32(%rax)
	addq $72, %rax
.Lbb862:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb864
	addq $72, %rax
	jmp .Lbb862
.Lbb864:
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb856
.Lbb865:
	addq $-72, %rax
	jmp .Lbb858
.Lbb866:
	addq $1, %rdx
	movq %rdx, (%rcx)
.Lbb867:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-32, %rdx
	cmpl $0, %ecx
	jz .Lbb869
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -32(%rax)
	jmp .Lbb867
.Lbb869:
	addq $1, %rcx
	movq %rcx, (%rax)
	movq %rdx, %rax
.Lbb871:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb888
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 32(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	addq $24, %rax
.Lbb873:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-24, %rdx
	cmpl $0, %ecx
	jz .Lbb875
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -24(%rax)
	jmp .Lbb873
.Lbb875:
	movq %rdx, %rax
.Lbb876:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb871
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	subq $72, %rax
.Lbb878:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb887
.Lbb879:
	movq 24(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb881
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb879
.Lbb881:
	addq $1, %rcx
	movq %rcx, 24(%rax)
	addq $72, %rax
.Lbb882:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb886
.Lbb883:
	movq 8(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb885
	addq $-1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb883
.Lbb885:
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb876
.Lbb886:
	addq $72, %rax
	jmp .Lbb882
.Lbb887:
	addq $-72, %rax
	jmp .Lbb878
.Lbb888:
	addq $1, %rcx
	movq %rcx, (%rax)
	addq $8, %rax
.Lbb889:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb894
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $-8, %rax
.Lbb891:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb893
	addq $72, %rax
	jmp .Lbb891
.Lbb893:
	addq $-64, %rax
	jmp .Lbb889
.Lbb894:
	addq $64, %rax
	jmp .Lbb845
.Lbb895:
	addq $-72, %rax
.Lbb896:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb898
	addq $-72, %rax
	jmp .Lbb896
.Lbb898:
	addq $24, %rax
.Lbb899:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-24, %rdx
	cmpl $0, %ecx
	jz .Lbb901
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -24(%rax)
	jmp .Lbb899
.Lbb901:
	movq %rdx, %rax
.Lbb902:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb933
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	addq $72, %rax
.Lbb904:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb912
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	addq $32, %rax
.Lbb906:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-24, %rdx
	cmpl $0, %ecx
	jz .Lbb908
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -24(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -24(%rax)
	jmp .Lbb906
.Lbb908:
	movq %rdx, %rax
.Lbb909:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb911
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb909
.Lbb911:
	addq $64, %rax
	jmp .Lbb904
.Lbb912:
	movq -64(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -64(%rax)
	subq $72, %rax
.Lbb913:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb902
	addq $8, %rax
.Lbb915:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $16, %rax
	cmpl $0, %edx
	jnz .Lbb924
.Lbb916:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $8, %rax
	cmpl $0, %edx
	jnz .Lbb920
.Lbb917:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb919
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -16(%rax)
	jmp .Lbb917
.Lbb919:
	addq $-104, %rax
	jmp .Lbb913
.Lbb920:
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq -8(%rcx), %rdx
	addq $1, %rdx
	movq %rdx, -8(%rcx)
.Lbb921:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb923
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -16(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -16(%rax)
	movq %rax, %rdx
	subq $96, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb921
.Lbb923:
	addq $-8, %rax
	jmp .Lbb916
.Lbb924:
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq 8(%rcx), %rdx
	addq $1, %rdx
	movq %rdx, 8(%rcx)
.Lbb925:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $8, %rax
	cmpl $0, %edx
	jnz .Lbb929
.Lbb926:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb928
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -16(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -16(%rax)
	movq %rax, %rdx
	subq $96, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb926
.Lbb928:
	addq $-24, %rax
	jmp .Lbb915
.Lbb929:
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq -8(%rcx), %rdx
	addq $-1, %rdx
	movq %rdx, -8(%rcx)
	movq %rcx, %rdx
	subq $88, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
.Lbb930:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb932
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -16(%rax)
	jmp .Lbb930
.Lbb932:
	addq $-8, %rax
	jmp .Lbb925
.Lbb933:
	addq $32, %rax
.Lbb934:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-32, %rdx
	cmpl $0, %ecx
	jz .Lbb936
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -32(%rax)
	jmp .Lbb934
.Lbb936:
	movq %rdx, %rax
.Lbb937:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $72, %rax
	cmpl $0, %edx
	jnz .Lbb1421
.Lbb938:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb946
.Lbb939:
	movq 24(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb945
.Lbb940:
	movq 32(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb944
.Lbb941:
	movq 40(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb943
	addq $-1, %rcx
	movq %rcx, 40(%rax)
	jmp .Lbb941
.Lbb943:
	addq $72, %rax
	jmp .Lbb938
.Lbb944:
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb940
.Lbb945:
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb939
.Lbb946:
	addq $-72, %rax
.Lbb947:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1420
.Lbb948:
	movq 24(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1419
.Lbb949:
	movq 32(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb951
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb949
.Lbb951:
	addq $72, %rax
.Lbb952:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb960
	addq $56, %rax
.Lbb954:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb956
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq %rax, %rdx
	subq $48, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb954
.Lbb956:
	addq $-48, %rax
.Lbb957:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb959
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 48(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 48(%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb957
.Lbb959:
	addq $64, %rax
	jmp .Lbb952
.Lbb960:
	addq $-72, %rax
.Lbb961:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb963
	addq $-72, %rax
	jmp .Lbb961
.Lbb963:
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
	addq $40, %rax
.Lbb964:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb966
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -8(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -8(%rax)
	movq %rax, %rdx
	subq $40, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb964
.Lbb966:
	addq $16, %rax
.Lbb967:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb975
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $-56, %rax
.Lbb969:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $40, %rdx
	cmpl $0, %ecx
	jz .Lbb971
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 40(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 40(%rax)
	movq 32(%rax), %rcx
	addq $2, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb969
.Lbb971:
	movq %rdx, %rax
.Lbb972:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb974
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -40(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -40(%rax)
	jmp .Lbb972
.Lbb974:
	movq -8(%rax), %rdx
	addq $-1, %rdx
	movq %rdx, -8(%rax)
	addq $1, %rcx
	movq %rcx, (%rax)
	addq $16, %rax
	jmp .Lbb967
.Lbb975:
	addq $-16, %rax
.Lbb976:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb978
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb976
.Lbb978:
	addq $-40, %rax
.Lbb979:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb981
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 40(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 40(%rax)
	jmp .Lbb979
.Lbb981:
	addq $1, %rcx
	movq %rcx, (%rax)
	addq $32, %rax
.Lbb982:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-32, %rdx
	cmpl $0, %ecx
	jz .Lbb984
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -32(%rax)
	jmp .Lbb982
.Lbb984:
	addq $1, %rcx
	movq %rcx, (%rax)
	movq %rdx, %rax
.Lbb986:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $32, %rdx
	cmpl $0, %ecx
	jz .Lbb1123
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 32(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	addq $72, %rax
.Lbb988:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1038
	addq $24, %rax
.Lbb990:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-24, %rdx
	cmpl $0, %ecx
	jz .Lbb992
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -24(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -24(%rax)
	jmp .Lbb990
.Lbb992:
	addq $1, %rcx
	movq %rcx, (%rax)
	movq %rdx, %rax
.Lbb994:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $16, %rax
	cmpl $0, %edx
	jz .Lbb1009
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq 24(%rcx), %rdx
	addq $-1, %rdx
	movq %rdx, 24(%rcx)
.Lbb996:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-16, %rdx
	cmpl $0, %ecx
	jz .Lbb998
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -16(%rax)
	jmp .Lbb996
.Lbb998:
	movq %rdx, %rax
.Lbb999:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb994
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	addq $-72, %rax
.Lbb1001:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1008
.Lbb1002:
	movq 32(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1004
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb1002
.Lbb1004:
	addq $1, %rcx
	movq %rcx, 32(%rax)
	addq $72, %rax
.Lbb1005:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1007
	addq $72, %rax
	jmp .Lbb1005
.Lbb1007:
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb999
.Lbb1008:
	addq $-72, %rax
	jmp .Lbb1001
.Lbb1009:
	addq $1, %rdx
	movq %rdx, (%rcx)
.Lbb1010:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-16, %rdx
	cmpl $0, %ecx
	jz .Lbb1012
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -16(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -16(%rax)
	jmp .Lbb1010
.Lbb1012:
	addq $1, %rcx
	movq %rcx, (%rax)
	movq %rdx, %rax
.Lbb1014:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1031
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 16(%rax)
	addq $24, %rax
.Lbb1016:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1018
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -24(%rax)
	jmp .Lbb1016
.Lbb1018:
	subq $24, %rax
.Lbb1019:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1014
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	subq $72, %rax
.Lbb1021:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1030
.Lbb1022:
	movq 24(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1024
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb1022
.Lbb1024:
	addq $1, %rcx
	movq %rcx, 24(%rax)
	addq $72, %rax
.Lbb1025:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1029
.Lbb1026:
	movq 8(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1028
	addq $-1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb1026
.Lbb1028:
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb1019
.Lbb1029:
	addq $72, %rax
	jmp .Lbb1025
.Lbb1030:
	addq $-72, %rax
	jmp .Lbb1021
.Lbb1031:
	addq $1, %rcx
	movq %rcx, (%rax)
	addq $8, %rax
.Lbb1032:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1037
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $-8, %rax
.Lbb1034:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1036
	addq $72, %rax
	jmp .Lbb1034
.Lbb1036:
	subq $64, %rax
	jmp .Lbb1032
.Lbb1037:
	addq $64, %rax
	jmp .Lbb988
.Lbb1038:
	addq $-72, %rax
.Lbb1039:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1041
	addq $-72, %rax
	jmp .Lbb1039
.Lbb1041:
	addq $24, %rax
.Lbb1042:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-24, %rdx
	cmpl $0, %ecx
	jz .Lbb1044
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -24(%rax)
	jmp .Lbb1042
.Lbb1044:
	movq %rdx, %rax
.Lbb1045:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1086
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	addq $72, %rax
.Lbb1047:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1055
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	addq $16, %rax
.Lbb1049:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-8, %rdx
	cmpl $0, %ecx
	jz .Lbb1051
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -8(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -8(%rax)
	jmp .Lbb1049
.Lbb1051:
	movq %rdx, %rax
.Lbb1052:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1054
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb1052
.Lbb1054:
	addq $64, %rax
	jmp .Lbb1047
.Lbb1055:
	movq -64(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -64(%rax)
	subq $72, %rax
.Lbb1056:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1065
.Lbb1057:
	movq 40(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1059
	addq $-1, %rcx
	movq %rcx, 40(%rax)
	jmp .Lbb1057
.Lbb1059:
	addq $56, %rax
.Lbb1060:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-56, %rdx
	cmpl $0, %ecx
	jz .Lbb1062
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -56(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -56(%rax)
	jmp .Lbb1060
.Lbb1062:
	movq %rdx, %rax
.Lbb1063:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1045
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 56(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 56(%rax)
	movq 40(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 40(%rax)
	jmp .Lbb1063
.Lbb1065:
	addq $8, %rax
.Lbb1066:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $16, %rax
	cmpl $0, %edx
	jnz .Lbb1076
.Lbb1067:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1072
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	subq $8, %rax
.Lbb1069:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1071
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	movq %rax, %rdx
	subq $80, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb1069
.Lbb1071:
	addq $8, %rax
	jmp .Lbb1067
.Lbb1072:
	addq $-8, %rax
.Lbb1073:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1075
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb1073
.Lbb1075:
	addq $-88, %rax
	jmp .Lbb1056
.Lbb1076:
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq 32(%rcx), %rdx
	addq $1, %rdx
	movq %rdx, 32(%rcx)
.Lbb1077:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1082
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 16(%rax)
	movq %rax, %rdx
	subq $88, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	subq $8, %rax
.Lbb1079:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1081
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb1079
.Lbb1081:
	addq $8, %rax
	jmp .Lbb1077
.Lbb1082:
	addq $-8, %rax
.Lbb1083:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1085
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	movq %rax, %rdx
	subq $80, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb1083
.Lbb1085:
	addq $-8, %rax
	jmp .Lbb1066
.Lbb1086:
	addq $32, %rax
.Lbb1087:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-32, %rdx
	cmpl $0, %ecx
	jz .Lbb1089
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -32(%rax)
	jmp .Lbb1087
.Lbb1089:
	movq %rdx, %rax
.Lbb1090:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1093
.Lbb1091:
	movq 32(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb986
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb1091
.Lbb1093:
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
	addq $72, %rax
.Lbb1094:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1102
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	addq $24, %rax
.Lbb1096:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-16, %rdx
	cmpl $0, %ecx
	jz .Lbb1098
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -16(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -16(%rax)
	jmp .Lbb1096
.Lbb1098:
	movq %rdx, %rax
.Lbb1099:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1101
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb1099
.Lbb1101:
	addq $64, %rax
	jmp .Lbb1094
.Lbb1102:
	movq -64(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -64(%rax)
	subq $72, %rax
.Lbb1103:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1090
	addq $8, %rax
.Lbb1105:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $8, %rax
	cmpl $0, %edx
	jnz .Lbb1114
.Lbb1106:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $8, %rax
	cmpl $0, %edx
	jnz .Lbb1110
.Lbb1107:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1109
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb1107
.Lbb1109:
	addq $-96, %rax
	jmp .Lbb1103
.Lbb1110:
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq 24(%rcx), %rdx
	addq $1, %rdx
	movq %rdx, 24(%rcx)
.Lbb1111:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1113
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 16(%rax)
	movq %rax, %rdx
	subq $88, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb1111
.Lbb1113:
	addq $-8, %rax
	jmp .Lbb1106
.Lbb1114:
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq 32(%rcx), %rdx
	addq $1, %rdx
	movq %rdx, 32(%rcx)
.Lbb1115:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $8, %rax
	cmpl $0, %edx
	jnz .Lbb1119
.Lbb1116:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1118
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 16(%rax)
	movq %rax, %rdx
	subq $88, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb1116
.Lbb1118:
	addq $-16, %rax
	jmp .Lbb1105
.Lbb1119:
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq 24(%rcx), %rdx
	addq $-1, %rdx
	movq %rdx, 24(%rcx)
	movq %rcx, %rdx
	subq $80, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
.Lbb1120:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1122
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb1120
.Lbb1122:
	addq $-8, %rax
	jmp .Lbb1115
.Lbb1123:
	movq %rdx, %rax
.Lbb1124:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-32, %rdx
	cmpl $0, %ecx
	jz .Lbb1126
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -32(%rax)
	jmp .Lbb1124
.Lbb1126:
	movq %rdx, %rax
.Lbb1127:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1161
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
.Lbb1129:
	movq 40(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1131
	addq $-1, %rcx
	movq %rcx, 40(%rax)
	jmp .Lbb1129
.Lbb1131:
	addq $56, %rax
.Lbb1132:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-56, %rdx
	cmpl $0, %ecx
	jz .Lbb1134
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -56(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -56(%rax)
	jmp .Lbb1132
.Lbb1134:
	movq %rdx, %rax
.Lbb1135:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1137
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 56(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 56(%rax)
	movq 40(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 40(%rax)
	jmp .Lbb1135
.Lbb1137:
	addq $72, %rax
.Lbb1138:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1140
	addq $72, %rax
	jmp .Lbb1138
.Lbb1140:
	addq $-72, %rax
.Lbb1141:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1127
	addq $8, %rax
.Lbb1143:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $8, %rax
	cmpl $0, %edx
	jnz .Lbb1152
.Lbb1144:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $8, %rax
	cmpl $0, %edx
	jnz .Lbb1148
.Lbb1145:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1147
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb1145
.Lbb1147:
	subq $96, %rax
	jmp .Lbb1141
.Lbb1148:
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq 24(%rcx), %rdx
	addq $1, %rdx
	movq %rdx, 24(%rcx)
.Lbb1149:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1151
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 16(%rax)
	movq %rax, %rdx
	subq $88, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb1149
.Lbb1151:
	addq $-8, %rax
	jmp .Lbb1144
.Lbb1152:
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq 32(%rcx), %rdx
	addq $1, %rdx
	movq %rdx, 32(%rcx)
.Lbb1153:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $8, %rax
	cmpl $0, %edx
	jnz .Lbb1157
.Lbb1154:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1156
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 16(%rax)
	movq %rax, %rdx
	subq $88, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb1154
.Lbb1156:
	addq $-16, %rax
	jmp .Lbb1143
.Lbb1157:
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq 24(%rcx), %rdx
	addq $-1, %rdx
	movq %rdx, 24(%rcx)
	movq %rcx, %rdx
	subq $80, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
.Lbb1158:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1160
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb1158
.Lbb1160:
	addq $-8, %rax
	jmp .Lbb1153
.Lbb1161:
	addq $72, %rax
.Lbb1162:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1168
.Lbb1163:
	movq 16(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1167
.Lbb1164:
	movq 24(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1166
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb1164
.Lbb1166:
	addq $72, %rax
	jmp .Lbb1162
.Lbb1167:
	addq $-1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb1163
.Lbb1168:
	addq $-72, %rax
.Lbb1169:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1418
.Lbb1170:
	movq 24(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1417
.Lbb1171:
	movq 32(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1173
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb1171
.Lbb1173:
	addq $72, %rax
.Lbb1174:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1182
	addq $40, %rax
.Lbb1176:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-32, %rdx
	cmpl $0, %ecx
	jz .Lbb1178
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -32(%rax)
	jmp .Lbb1176
.Lbb1178:
	movq %rdx, %rax
.Lbb1179:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1181
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb1179
.Lbb1181:
	addq $64, %rax
	jmp .Lbb1174
.Lbb1182:
	addq $-72, %rax
.Lbb1183:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1185
	addq $-72, %rax
	jmp .Lbb1183
.Lbb1185:
	addq $72, %rax
.Lbb1186:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1194
	addq $48, %rax
.Lbb1188:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-40, %rdx
	cmpl $0, %ecx
	jz .Lbb1190
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -40(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -40(%rax)
	jmp .Lbb1188
.Lbb1190:
	movq %rdx, %rax
.Lbb1191:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1193
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 40(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 40(%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb1191
.Lbb1193:
	addq $64, %rax
	jmp .Lbb1186
.Lbb1194:
	movq %rax, %rcx
	addq $-72, %rcx
	movq %rcx, %rax
.Lbb1196:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1198
	addq $-72, %rax
	jmp .Lbb1196
.Lbb1198:
	movq %rax, %rcx
	movq %rcx, %rax
	addq $72, %rax
	movq 72(%rcx), %rdx
	addq $15, %rdx
	movq %rdx, 72(%rcx)
.Lbb1200:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1225
.Lbb1201:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $72, %rcx
	cmpl $0, %edx
	jz .Lbb1203
	movq %rcx, %rax
	jmp .Lbb1201
.Lbb1203:
	movq %rdx, %rcx
	addq $1, %rcx
	movq %rcx, (%rax)
.Lbb1204:
	movq 8(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1224
.Lbb1205:
	movq 16(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1223
.Lbb1206:
	movq 24(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1222
.Lbb1207:
	movq 32(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1221
.Lbb1208:
	movq 40(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1220
.Lbb1209:
	movq 48(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1219
.Lbb1210:
	movq 56(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1218
.Lbb1211:
	movq 64(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1217
.Lbb1212:
	movq 72(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1216
.Lbb1213:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1215
	addq $-72, %rax
	jmp .Lbb1213
.Lbb1215:
	movq %rax, %rcx
	addq $72, %rax
	movq 72(%rcx), %rdx
	addq $-1, %rdx
	movq %rdx, 72(%rcx)
	jmp .Lbb1200
.Lbb1216:
	addq $-1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb1212
.Lbb1217:
	addq $-1, %rcx
	movq %rcx, 64(%rax)
	jmp .Lbb1211
.Lbb1218:
	addq $-1, %rcx
	movq %rcx, 56(%rax)
	jmp .Lbb1210
.Lbb1219:
	addq $-1, %rcx
	movq %rcx, 48(%rax)
	jmp .Lbb1209
.Lbb1220:
	addq $-1, %rcx
	movq %rcx, 40(%rax)
	jmp .Lbb1208
.Lbb1221:
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb1207
.Lbb1222:
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb1206
.Lbb1223:
	addq $-1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb1205
.Lbb1224:
	addq $-1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb1204
.Lbb1225:
	addq $1, %rcx
	movq %rcx, (%rax)
.Lbb1226:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1228
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	addq $72, %rax
	jmp .Lbb1226
.Lbb1228:
	addq $-72, %rax
.Lbb1229:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1231
	addq $-72, %rax
	jmp .Lbb1229
.Lbb1231:
	addq $72, %rax
.Lbb1232:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1261
	movq 8(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 8(%rax)
	addq $40, %rax
.Lbb1234:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-32, %rdx
	cmpl $0, %ecx
	jz .Lbb1236
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -32(%rax)
	jmp .Lbb1234
.Lbb1236:
	movq %rdx, %rax
.Lbb1237:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1250
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
	subq $8, %rax
.Lbb1239:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1247
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $16, %rax
.Lbb1241:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-16, %rdx
	cmpl $0, %ecx
	jz .Lbb1243
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -16(%rax)
	jmp .Lbb1241
.Lbb1243:
	movq %rdx, %rax
.Lbb1244:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1246
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb1244
.Lbb1246:
	addq $1, %rcx
	movq %rcx, (%rax)
	addq $72, %rax
	jmp .Lbb1239
.Lbb1247:
	addq $-64, %rax
.Lbb1248:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1237
	addq $-72, %rax
	jmp .Lbb1248
.Lbb1250:
	addq $72, %rax
.Lbb1251:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1253
	addq $72, %rax
	jmp .Lbb1251
.Lbb1253:
	addq $-72, %rax
.Lbb1254:
	movq (%rax), %rcx
	addq $8, %rax
	cmpl $0, %ecx
	jz .Lbb1258
.Lbb1255:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1257
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 72(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb1255
.Lbb1257:
	addq $-80, %rax
	jmp .Lbb1254
.Lbb1258:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1260
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 72(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb1258
.Lbb1260:
	movq -8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -8(%rax)
	addq $56, %rax
	jmp .Lbb1232
.Lbb1261:
	addq $-72, %rax
.Lbb1262:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1278
.Lbb1263:
	movq 8(%rax), %rdx
	cmpl $0, %edx
	jz .Lbb1265
	addq $-1, %rdx
	movq %rdx, 8(%rax)
	jmp .Lbb1263
.Lbb1265:
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $32, %rax
.Lbb1266:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1274
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -32(%rax)
	subq $24, %rax
.Lbb1268:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-8, %rdx
	cmpl $0, %ecx
	jz .Lbb1270
	movq -8(%rax), %rdx
	addq $-1, %rdx
	movq %rdx, -8(%rax)
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -48(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -48(%rax)
	jmp .Lbb1268
.Lbb1270:
	movq %rdx, %rax
.Lbb1271:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1273
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb1271
.Lbb1273:
	addq $32, %rax
	jmp .Lbb1266
.Lbb1274:
	addq $-24, %rax
.Lbb1275:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1277
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb1275
.Lbb1277:
	movq -8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -8(%rax)
	subq $80, %rax
	jmp .Lbb1262
.Lbb1278:
	addq $72, %rax
.Lbb1279:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1281
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	addq $72, %rax
	jmp .Lbb1279
.Lbb1281:
	addq $-72, %rax
.Lbb1282:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1284
	addq $-72, %rax
	jmp .Lbb1282
.Lbb1284:
	addq $72, %rax
.Lbb1285:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1314
	movq 8(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 8(%rax)
	addq $48, %rax
.Lbb1287:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-40, %rdx
	cmpl $0, %ecx
	jz .Lbb1289
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -40(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -40(%rax)
	jmp .Lbb1287
.Lbb1289:
	movq %rdx, %rax
.Lbb1290:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1303
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 40(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 40(%rax)
	subq $8, %rax
.Lbb1292:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1300
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $24, %rax
.Lbb1294:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-24, %rdx
	cmpl $0, %ecx
	jz .Lbb1296
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -24(%rax)
	jmp .Lbb1294
.Lbb1296:
	movq %rdx, %rax
.Lbb1297:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1299
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb1297
.Lbb1299:
	addq $1, %rcx
	movq %rcx, (%rax)
	addq $72, %rax
	jmp .Lbb1292
.Lbb1300:
	addq $-64, %rax
.Lbb1301:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1290
	addq $-72, %rax
	jmp .Lbb1301
.Lbb1303:
	addq $72, %rax
.Lbb1304:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1306
	addq $72, %rax
	jmp .Lbb1304
.Lbb1306:
	addq $-72, %rax
.Lbb1307:
	movq (%rax), %rcx
	addq $16, %rax
	cmpl $0, %ecx
	jz .Lbb1311
.Lbb1308:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1310
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 72(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb1308
.Lbb1310:
	addq $-88, %rax
	jmp .Lbb1307
.Lbb1311:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1313
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 72(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb1311
.Lbb1313:
	movq -16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -16(%rax)
	addq $48, %rax
	jmp .Lbb1285
.Lbb1314:
	addq $-72, %rax
.Lbb1315:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1331
.Lbb1316:
	movq 8(%rax), %rdx
	cmpl $0, %edx
	jz .Lbb1318
	addq $-1, %rdx
	movq %rdx, 8(%rax)
	jmp .Lbb1316
.Lbb1318:
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $32, %rax
.Lbb1319:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1327
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -32(%rax)
	subq $24, %rax
.Lbb1321:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-8, %rdx
	cmpl $0, %ecx
	jz .Lbb1323
	movq -8(%rax), %rdx
	addq $-1, %rdx
	movq %rdx, -8(%rax)
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -48(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -48(%rax)
	jmp .Lbb1321
.Lbb1323:
	movq %rdx, %rax
.Lbb1324:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1326
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb1324
.Lbb1326:
	addq $32, %rax
	jmp .Lbb1319
.Lbb1327:
	addq $-24, %rax
.Lbb1328:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1330
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb1328
.Lbb1330:
	movq -8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -8(%rax)
	subq $80, %rax
	jmp .Lbb1315
.Lbb1331:
	addq $72, %rax
.Lbb1332:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1337
	addq $32, %rax
.Lbb1334:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1336
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -288(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -288(%rax)
	jmp .Lbb1334
.Lbb1336:
	addq $40, %rax
	jmp .Lbb1332
.Lbb1337:
	movq %rax, %rcx
	addq $-72, %rcx
	movq %rcx, %rax
.Lbb1339:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1341
	addq $-72, %rax
	jmp .Lbb1339
.Lbb1341:
	movq %rax, %rcx
	movq %rcx, %rax
	addq $72, %rax
	movq 72(%rcx), %rdx
	addq $15, %rdx
	movq %rdx, 72(%rcx)
.Lbb1343:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1352
.Lbb1344:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1346
	addq $72, %rax
	jmp .Lbb1344
.Lbb1346:
	movq -72(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -72(%rax)
	movq %rax, %rcx
	subq $144, %rcx
	movq %rcx, %rax
.Lbb1348:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1350
	addq $-72, %rax
	jmp .Lbb1348
.Lbb1350:
	movq %rax, %rcx
	movq %rcx, %rax
	addq $72, %rax
	movq 72(%rcx), %rdx
	addq $-1, %rdx
	movq %rdx, 72(%rcx)
	jmp .Lbb1343
.Lbb1352:
	addq $1, %rcx
	movq %rcx, (%rax)
	movq 168(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 168(%rax)
	addq $144, %rax
.Lbb1353:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1355
	addq $-72, %rax
	jmp .Lbb1353
.Lbb1355:
	addq $72, %rax
.Lbb1356:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1406
	addq $24, %rax
.Lbb1358:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-24, %rdx
	cmpl $0, %ecx
	jz .Lbb1360
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -24(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -24(%rax)
	jmp .Lbb1358
.Lbb1360:
	addq $1, %rcx
	movq %rcx, (%rax)
	movq %rdx, %rax
.Lbb1362:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $32, %rax
	cmpl $0, %edx
	jz .Lbb1377
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq 24(%rcx), %rdx
	addq $-1, %rdx
	movq %rdx, 24(%rcx)
.Lbb1364:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-32, %rdx
	cmpl $0, %ecx
	jz .Lbb1366
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -32(%rax)
	jmp .Lbb1364
.Lbb1366:
	movq %rdx, %rax
.Lbb1367:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1362
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
	subq $72, %rax
.Lbb1369:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1376
.Lbb1370:
	movq 32(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1372
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb1370
.Lbb1372:
	addq $1, %rcx
	movq %rcx, 32(%rax)
	addq $72, %rax
.Lbb1373:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1375
	addq $72, %rax
	jmp .Lbb1373
.Lbb1375:
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb1367
.Lbb1376:
	addq $-72, %rax
	jmp .Lbb1369
.Lbb1377:
	addq $1, %rdx
	movq %rdx, (%rcx)
.Lbb1378:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-32, %rdx
	cmpl $0, %ecx
	jz .Lbb1380
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -32(%rax)
	jmp .Lbb1378
.Lbb1380:
	addq $1, %rcx
	movq %rcx, (%rax)
	movq %rdx, %rax
.Lbb1382:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1399
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 32(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	addq $24, %rax
.Lbb1384:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-24, %rdx
	cmpl $0, %ecx
	jz .Lbb1386
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -24(%rax)
	jmp .Lbb1384
.Lbb1386:
	movq %rdx, %rax
.Lbb1387:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1382
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	subq $72, %rax
.Lbb1389:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1398
.Lbb1390:
	movq 24(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1392
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb1390
.Lbb1392:
	addq $1, %rcx
	movq %rcx, 24(%rax)
	addq $72, %rax
.Lbb1393:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1397
.Lbb1394:
	movq 8(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1396
	addq $-1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb1394
.Lbb1396:
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb1387
.Lbb1397:
	addq $72, %rax
	jmp .Lbb1393
.Lbb1398:
	addq $-72, %rax
	jmp .Lbb1389
.Lbb1399:
	addq $1, %rcx
	movq %rcx, (%rax)
	addq $8, %rax
.Lbb1400:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1405
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $-8, %rax
.Lbb1402:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1404
	addq $72, %rax
	jmp .Lbb1402
.Lbb1404:
	addq $-64, %rax
	jmp .Lbb1400
.Lbb1405:
	addq $64, %rax
	jmp .Lbb1356
.Lbb1406:
	addq $-72, %rax
.Lbb1407:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1409
	addq $-72, %rax
	jmp .Lbb1407
.Lbb1409:
	movq 16(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 16(%rax)
	addq $32, %rax
.Lbb1410:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-32, %rdx
	cmpl $0, %ecx
	jz .Lbb1412
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -32(%rax)
	jmp .Lbb1410
.Lbb1412:
	movq %rdx, %rax
.Lbb1413:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $16, %rdx
	cmpl $0, %ecx
	jz .Lbb310
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
.Lbb1415:
	movq 16(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1413
	addq $-1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb1415
.Lbb1417:
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb1170
.Lbb1418:
	addq $-72, %rax
	jmp .Lbb1169
.Lbb1419:
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb948
.Lbb1420:
	addq $-72, %rax
	jmp .Lbb947
.Lbb1421:
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq 32(%rcx), %rdx
	addq $1, %rdx
	movq %rdx, 32(%rcx)
.Lbb1422:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1430
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	addq $24, %rax
.Lbb1424:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-16, %rdx
	cmpl $0, %ecx
	jz .Lbb1426
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -16(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -16(%rax)
	jmp .Lbb1424
.Lbb1426:
	movq %rdx, %rax
.Lbb1427:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1429
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb1427
.Lbb1429:
	addq $64, %rax
	jmp .Lbb1422
.Lbb1430:
	movq -64(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -64(%rax)
	subq $72, %rax
.Lbb1431:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1453
	addq $8, %rax
.Lbb1433:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $24, %rax
	cmpl $0, %edx
	jnz .Lbb1443
.Lbb1434:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1439
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -16(%rax)
	subq $8, %rax
.Lbb1436:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1438
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -8(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -8(%rax)
	movq %rax, %rdx
	subq $88, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb1436
.Lbb1438:
	addq $8, %rax
	jmp .Lbb1434
.Lbb1439:
	addq $-8, %rax
.Lbb1440:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1442
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -8(%rax)
	jmp .Lbb1440
.Lbb1442:
	addq $-96, %rax
	jmp .Lbb1431
.Lbb1443:
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq 8(%rcx), %rdx
	addq $1, %rdx
	movq %rdx, 8(%rcx)
.Lbb1444:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1449
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -16(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -16(%rax)
	movq %rax, %rdx
	subq $96, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	subq $8, %rax
.Lbb1446:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1448
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -8(%rax)
	jmp .Lbb1446
.Lbb1448:
	addq $8, %rax
	jmp .Lbb1444
.Lbb1449:
	addq $-8, %rax
.Lbb1450:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1452
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -8(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -8(%rax)
	movq %rax, %rdx
	subq $88, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb1450
.Lbb1452:
	addq $-16, %rax
	jmp .Lbb1433
.Lbb1453:
	movq 40(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 40(%rax)
	jmp .Lbb937
.Lbb1454:
	addq $-1, %rdx
	movq %rdx, 24(%rax)
	jmp .Lbb713
.Lbb1455:
	addq $-1, %rdx
	movq %rdx, 8(%rax)
	jmp .Lbb712
.Lbb1456:
	addq $-1, %rdx
	movq %rdx, (%rax)
	movq 32(%rax), %rdx
	addq $1, %rdx
	movq %rdx, 32(%rax)
	movq %rcx, %rax
.Lbb1458:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1460
	addq $72, %rax
	jmp .Lbb1458
.Lbb1460:
	addq $-72, %rax
.Lbb1461:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb711
	addq $8, %rax
.Lbb1463:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $8, %rax
	cmpl $0, %edx
	jnz .Lbb1472
.Lbb1464:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $8, %rax
	cmpl $0, %edx
	jnz .Lbb1468
.Lbb1465:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1467
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb1465
.Lbb1467:
	subq $96, %rax
	jmp .Lbb1461
.Lbb1468:
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq 32(%rcx), %rdx
	addq $1, %rdx
	movq %rdx, 32(%rcx)
.Lbb1469:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1471
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	movq %rax, %rdx
	subq $88, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb1469
.Lbb1471:
	addq $-8, %rax
	jmp .Lbb1464
.Lbb1472:
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq 40(%rcx), %rdx
	addq $1, %rdx
	movq %rdx, 40(%rcx)
.Lbb1473:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $8, %rax
	cmpl $0, %edx
	jnz .Lbb1477
.Lbb1474:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1476
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	movq %rax, %rdx
	subq $88, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb1474
.Lbb1476:
	addq $-16, %rax
	jmp .Lbb1463
.Lbb1477:
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq 32(%rcx), %rdx
	addq $-1, %rdx
	movq %rdx, 32(%rcx)
	movq %rcx, %rdx
	subq $80, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
.Lbb1478:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1480
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb1478
.Lbb1480:
	addq $-8, %rax
	jmp .Lbb1473
.Lbb1481:
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 40(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 40(%rax)
	jmp .Lbb569
.Lbb1482:
	addq $-72, %rax
	jmp .Lbb333
.Lbb1483:
	movq -16(%rdx), %rax
	addq $1, %rax
	movq %rax, -16(%rdx)
	movq %rdx, %rax
	addq $16, %rax
.Lbb1484:
	movq (%rax), %rcx
	movq %rax, %rbx
	addq $-32, %rbx
	cmpl $0, %ecx
	jz .Lbb1486
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -32(%rax)
	jmp .Lbb1484
.Lbb1486:
	addq $1, %rcx
	movq %rcx, (%rax)
.Lbb1487:
	movq (%rbx), %rax
	movq %rbx, %r12
	addq $32, %r12
	cmpl $0, %eax
	jz .Lbb1489
	addq $-1, %rax
	movq %rax, (%rbx)
	movq 32(%rbx), %rax
	addq $-1, %rax
	movq %rax, 32(%rbx)
	movq %rbx, %rax
	subq $16, %rax
	movq (%rax), %rdi
	callq putchar
	jmp .Lbb1487
.Lbb1489:
	movq %r12, %rbx
.Lbb1490:
	movq (%rbx), %rax
	cmpl $0, %eax
	jnz .Lbb1712
.Lbb1491:
	movq -24(%rbx), %rcx
	cmpl $0, %ecx
	jz .Lbb1493
	addq $-1, %rcx
	movq %rcx, -24(%rbx)
	jmp .Lbb1491
.Lbb1493:
	movq %rbx, %rcx
	subq $16, %rcx
.Lbb1494:
	movq (%rcx), %rdx
	cmpl $0, %edx
	jz .Lbb1496
	addq $-1, %rdx
	movq %rdx, (%rcx)
	jmp .Lbb1494
.Lbb1496:
	movq %rbx, %rcx
	subq $8, %rcx
.Lbb1497:
	movq (%rcx), %rdx
	cmpl $0, %edx
	jnz .Lbb1711
.Lbb1498:
	cmpl $0, %eax
	jnz .Lbb1710
.Lbb1499:
	movq 8(%rbx), %rax
	cmpl $0, %eax
	jnz .Lbb1709
.Lbb1500:
	movq 16(%rbx), %rax
	cmpl $0, %eax
	jz .Lbb1502
	addq $-1, %rax
	movq %rax, 16(%rbx)
	jmp .Lbb1500
.Lbb1502:
	movq %rbx, %rax
	addq $40, %rax
.Lbb1503:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1517
.Lbb1504:
	movq 8(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1516
.Lbb1505:
	movq 16(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1515
.Lbb1506:
	movq 24(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1514
.Lbb1507:
	movq 32(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1513
.Lbb1508:
	movq 40(%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1512
.Lbb1509:
	movq 48(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1511
	addq $-1, %rcx
	movq %rcx, 48(%rax)
	jmp .Lbb1509
.Lbb1511:
	addq $72, %rax
	jmp .Lbb1503
.Lbb1512:
	addq $-1, %rcx
	movq %rcx, 40(%rax)
	jmp .Lbb1508
.Lbb1513:
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb1507
.Lbb1514:
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb1506
.Lbb1515:
	addq $-1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb1505
.Lbb1516:
	addq $-1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb1504
.Lbb1517:
	addq $-72, %rax
.Lbb1518:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1520
	addq $-72, %rax
	jmp .Lbb1518
.Lbb1520:
	addq $72, %rax
.Lbb1521:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1525
.Lbb1522:
	movq 40(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1524
	addq $-1, %rcx
	movq %rcx, 40(%rax)
	jmp .Lbb1522
.Lbb1524:
	addq $72, %rax
	jmp .Lbb1521
.Lbb1525:
	addq $-72, %rax
.Lbb1526:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1528
	addq $-72, %rax
	jmp .Lbb1526
.Lbb1528:
	movq %rax, %rdx
	addq $8, %rdx
	movq 8(%rax), %rcx
	addq $11, %rcx
	movq %rcx, 8(%rax)
.Lbb1529:
	movq (%rdx), %rax
	cmpl $0, %eax
	jz .Lbb1534
	addq $-1, %rax
	movq %rax, (%rdx)
	movq %rdx, %rax
.Lbb1532:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $72, %rdx
	cmpl $0, %ecx
	jz .Lbb1529
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 72(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb1532
.Lbb1534:
	movq 32(%rdx), %rax
	addq $1, %rax
	movq %rax, 32(%rdx)
	movq 104(%rdx), %rax
	addq $1, %rax
	movq %rax, 104(%rdx)
	movq %rdx, %rax
	subq $8, %rax
.Lbb1535:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1537
	addq $-72, %rax
	jmp .Lbb1535
.Lbb1537:
	addq $56, %rax
.Lbb1538:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-56, %rdx
	cmpl $0, %ecx
	jz .Lbb1540
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -56(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -56(%rax)
	jmp .Lbb1538
.Lbb1540:
	movq %rdx, %rax
.Lbb1541:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $56, %rdx
	cmpl $0, %ecx
	jz .Lbb1562
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 56(%rax), %rdx
	movq %rdx, %rcx
	addq $1, %rcx
	addq $1, %rdx
	movq %rdx, 56(%rax)
.Lbb1543:
	cmpl $0, %ecx
	jz .Lbb1545
	movq %rcx, %rdx
	addq $-1, %rcx
	addq $-1, %rdx
	movq %rdx, 56(%rax)
	jmp .Lbb1543
.Lbb1545:
	addq $72, %rax
.Lbb1546:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1548
	addq $72, %rax
	jmp .Lbb1546
.Lbb1548:
	subq $72, %rax
.Lbb1549:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1541
	addq $56, %rax
.Lbb1551:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-48, %rdx
	cmpl $0, %ecx
	jz .Lbb1553
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -48(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -48(%rax)
	jmp .Lbb1551
.Lbb1553:
	movq %rdx, %rax
.Lbb1554:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1561
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 48(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 48(%rax)
	subq $8, %rax
.Lbb1556:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1560
.Lbb1557:
	movq 56(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1559
	addq $-1, %rcx
	movq %rcx, 56(%rax)
	jmp .Lbb1557
.Lbb1559:
	addq $1, %rcx
	movq %rcx, 56(%rax)
	addq $80, %rax
	jmp .Lbb1554
.Lbb1560:
	addq $-72, %rax
	jmp .Lbb1556
.Lbb1561:
	subq $80, %rax
	jmp .Lbb1549
.Lbb1562:
	movq %rdx, %rax
.Lbb1563:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-56, %rdx
	cmpl $0, %ecx
	jz .Lbb1565
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -56(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -56(%rax)
	jmp .Lbb1563
.Lbb1565:
	movq %rdx, %rcx
.Lbb1566:
	movq (%rcx), %rax
	movq %rcx, %rdx
	addq $56, %rdx
	cmpl $0, %eax
	jz .Lbb1606
	addq $-1, %rax
	movq %rax, (%rcx)
	movq 56(%rcx), %rax
	addq $1, %rax
	movq %rax, 56(%rcx)
	movq %rcx, %rax
	addq $72, %rax
.Lbb1568:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1576
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	addq $40, %rax
.Lbb1570:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-32, %rdx
	cmpl $0, %ecx
	jz .Lbb1572
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -32(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -32(%rax)
	jmp .Lbb1570
.Lbb1572:
	movq %rdx, %rax
.Lbb1573:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1575
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb1573
.Lbb1575:
	addq $64, %rax
	jmp .Lbb1568
.Lbb1576:
	movq -16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -16(%rax)
	subq $72, %rax
.Lbb1577:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1582
	addq $40, %rax
.Lbb1579:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1581
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb1579
.Lbb1581:
	addq $-112, %rax
	jmp .Lbb1577
.Lbb1582:
	addq $72, %rax
.Lbb1583:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1585
	addq $72, %rax
	jmp .Lbb1583
.Lbb1585:
	movq %rax, %rcx
	subq $72, %rcx
.Lbb1586:
	movq (%rcx), %rdx
	movq %rcx, %rax
	addq $56, %rax
	cmpl $0, %edx
	jz .Lbb1602
.Lbb1587:
	movq 8(%rcx), %rsi
	cmpl $0, %esi
	jz .Lbb1589
	addq $-1, %rsi
	movq %rsi, 8(%rcx)
	jmp .Lbb1587
.Lbb1589:
	addq $-1, %rdx
	movq %rdx, (%rcx)
.Lbb1590:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1598
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -56(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -56(%rax)
	subq $48, %rax
.Lbb1592:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-8, %rdx
	cmpl $0, %ecx
	jz .Lbb1594
	movq -8(%rax), %rdx
	addq $-1, %rdx
	movq %rdx, -8(%rax)
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -24(%rax)
	jmp .Lbb1592
.Lbb1594:
	movq %rdx, %rax
.Lbb1595:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1597
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb1595
.Lbb1597:
	addq $56, %rax
	jmp .Lbb1590
.Lbb1598:
	addq $-48, %rax
.Lbb1599:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1601
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 48(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 48(%rax)
	jmp .Lbb1599
.Lbb1601:
	movq -8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -8(%rax)
	movq %rax, %rcx
	subq $80, %rcx
	jmp .Lbb1586
.Lbb1602:
	movq 56(%rcx), %rax
	addq $-1, %rax
	movq %rax, 56(%rcx)
.Lbb1603:
	movq 24(%rcx), %rax
	cmpl $0, %eax
	jz .Lbb1605
	addq $-1, %rax
	movq %rax, 24(%rcx)
	jmp .Lbb1603
.Lbb1605:
	addq $1, %rax
	movq %rax, 24(%rcx)
	jmp .Lbb1566
.Lbb1606:
	addq $1, %rax
	movq %rax, (%rcx)
	movq %rdx, %rax
.Lbb1608:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-56, %rdx
	cmpl $0, %ecx
	jz .Lbb1610
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -56(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -56(%rax)
	jmp .Lbb1608
.Lbb1610:
	addq $1, %rcx
	movq %rcx, (%rax)
	movq %rdx, %rax
.Lbb1612:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1708
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 56(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 56(%rax)
	addq $72, %rax
.Lbb1614:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1619
	addq $40, %rax
.Lbb1616:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1618
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb1616
.Lbb1618:
	addq $32, %rax
	jmp .Lbb1614
.Lbb1619:
	addq $-72, %rax
.Lbb1620:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $8, %rdx
	cmpl $0, %ecx
	jz .Lbb1635
.Lbb1621:
	movq 8(%rax), %rdx
	cmpl $0, %edx
	jz .Lbb1623
	addq $-1, %rdx
	movq %rdx, 8(%rax)
	jmp .Lbb1621
.Lbb1623:
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $56, %rax
.Lbb1624:
	movq (%rax), %rdx
	movq %rax, %rcx
	subq $48, %rax
	cmpl $0, %edx
	jnz .Lbb1628
.Lbb1625:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1627
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 48(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 48(%rax)
	jmp .Lbb1625
.Lbb1627:
	movq -8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -8(%rax)
	subq $80, %rax
	jmp .Lbb1620
.Lbb1628:
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq -56(%rcx), %rdx
	addq $1, %rdx
	movq %rdx, -56(%rcx)
.Lbb1629:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-8, %rdx
	cmpl $0, %ecx
	jz .Lbb1631
	movq -8(%rax), %rdx
	addq $-1, %rdx
	movq %rdx, -8(%rax)
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -24(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -24(%rax)
	jmp .Lbb1629
.Lbb1631:
	movq %rdx, %rax
.Lbb1632:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1634
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb1632
.Lbb1634:
	addq $56, %rax
	jmp .Lbb1624
.Lbb1635:
	movq 8(%rax), %rcx
	addq $5, %rcx
	movq %rcx, 8(%rax)
.Lbb1636:
	movq (%rdx), %rax
	cmpl $0, %eax
	jz .Lbb1641
	addq $-1, %rax
	movq %rax, (%rdx)
	movq %rdx, %rax
.Lbb1639:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $72, %rdx
	cmpl $0, %ecx
	jz .Lbb1636
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 72(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb1639
.Lbb1641:
	movq 32(%rdx), %rax
	addq $1, %rax
	movq %rax, 32(%rdx)
	movq %rdx, %rax
	subq $8, %rax
.Lbb1642:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1644
	addq $-72, %rax
	jmp .Lbb1642
.Lbb1644:
	addq $72, %rax
.Lbb1645:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1694
	addq $40, %rax
.Lbb1647:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-40, %rdx
	cmpl $0, %ecx
	jz .Lbb1649
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -40(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -40(%rax)
	jmp .Lbb1647
.Lbb1649:
	addq $1, %rcx
	movq %rcx, (%rax)
	movq %rdx, %rax
.Lbb1651:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $56, %rax
	cmpl $0, %edx
	jz .Lbb1666
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq 40(%rcx), %rdx
	addq $-1, %rdx
	movq %rdx, 40(%rcx)
.Lbb1653:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1655
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -56(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -56(%rax)
	jmp .Lbb1653
.Lbb1655:
	subq $56, %rax
.Lbb1656:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1651
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 56(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 56(%rax)
	subq $72, %rax
.Lbb1658:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1665
.Lbb1659:
	movq 32(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1661
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb1659
.Lbb1661:
	addq $1, %rcx
	movq %rcx, 32(%rax)
	addq $72, %rax
.Lbb1662:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1664
	addq $72, %rax
	jmp .Lbb1662
.Lbb1664:
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb1656
.Lbb1665:
	addq $-72, %rax
	jmp .Lbb1658
.Lbb1666:
	addq $1, %rdx
	movq %rdx, (%rcx)
.Lbb1667:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1669
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq %rax, %rdx
	subq $56, %rdx
	movq (%rdx), %rcx
	addq $-1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb1667
.Lbb1669:
	addq $1, %rcx
	movq %rcx, (%rax)
	addq $-56, %rax
.Lbb1670:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1687
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 56(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 56(%rax)
	addq $40, %rax
.Lbb1672:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-40, %rdx
	cmpl $0, %ecx
	jz .Lbb1674
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -40(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -40(%rax)
	jmp .Lbb1672
.Lbb1674:
	movq %rdx, %rax
.Lbb1675:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1670
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 40(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 40(%rax)
	subq $72, %rax
.Lbb1677:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1686
.Lbb1678:
	movq 24(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1680
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb1678
.Lbb1680:
	addq $1, %rcx
	movq %rcx, 24(%rax)
	addq $72, %rax
.Lbb1681:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1685
.Lbb1682:
	movq 8(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1684
	addq $-1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb1682
.Lbb1684:
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb1675
.Lbb1685:
	addq $72, %rax
	jmp .Lbb1681
.Lbb1686:
	subq $72, %rax
	jmp .Lbb1677
.Lbb1687:
	addq $1, %rcx
	movq %rcx, (%rax)
	addq $8, %rax
.Lbb1688:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1693
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $-8, %rax
.Lbb1690:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1692
	addq $72, %rax
	jmp .Lbb1690
.Lbb1692:
	addq $-64, %rax
	jmp .Lbb1688
.Lbb1693:
	addq $64, %rax
	jmp .Lbb1645
.Lbb1694:
	subq $72, %rax
.Lbb1695:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1707
.Lbb1696:
	movq 32(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1698
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb1696
.Lbb1698:
	movq %rax, %rdx
	addq $8, %rdx
	movq 8(%rax), %rcx
	addq $5, %rcx
	movq %rcx, 8(%rax)
.Lbb1699:
	movq (%rdx), %rax
	cmpl $0, %eax
	jz .Lbb1704
	addq $-1, %rax
	movq %rax, (%rdx)
	movq %rdx, %rax
.Lbb1702:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $72, %rdx
	cmpl $0, %ecx
	jz .Lbb1699
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 72(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb1702
.Lbb1704:
	movq 32(%rdx), %rax
	addq $-1, %rax
	movq %rax, 32(%rdx)
	movq %rdx, %rax
	subq $8, %rax
.Lbb1705:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1612
	subq $72, %rax
	jmp .Lbb1705
.Lbb1707:
	addq $-72, %rax
	jmp .Lbb1695
.Lbb1708:
	movq %rax, %rcx
	addq $24, %rcx
	jmp .Lbb60
.Lbb1709:
	addq $-1, %rax
	movq %rax, 8(%rbx)
	jmp .Lbb1499
.Lbb1710:
	movq %rax, %rcx
	addq $-1, %rax
	addq $-1, %rcx
	movq %rcx, (%rbx)
	jmp .Lbb1498
.Lbb1711:
	addq $-1, %rdx
	movq %rdx, (%rcx)
	jmp .Lbb1497
.Lbb1712:
	addq $-1, %rax
	movq %rax, (%rbx)
	movq -56(%rbx), %rdi
	callq putchar
	jmp .Lbb1490
.Lbb1713:
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 32(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 32(%rax)
.Lbb1714:
	movq 16(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb309
	addq $-1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb1714
.Lbb1716:
	movq %rax, %rdx
	addq $-1, %rax
	addq $-1, %rdx
	movq %rdx, (%rcx)
	jmp .Lbb61
.Lbb1717:
	movq -32(%rcx), %rdi
	callq putchar
.Lbb1718:
	movq (%rbx), %rax
	cmpl $0, %eax
	jz .Lbb1722
.Lbb1719:
	movq 48(%rbx), %rax
	cmpl $0, %eax
	jz .Lbb1721
	addq $-1, %rax
	movq %rax, 48(%rbx)
	jmp .Lbb1719
.Lbb1721:
	addq $72, %rbx
	jmp .Lbb1718
.Lbb1722:
	movq %rbx, %rax
	addq $-72, %rax
.Lbb1723:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1725
	addq $-72, %rax
	jmp .Lbb1723
.Lbb1725:
	movq %rax, %rdx
	addq $8, %rdx
	movq 8(%rax), %rcx
	addq $10, %rcx
	movq %rcx, 8(%rax)
.Lbb1726:
	movq (%rdx), %rax
	cmpl $0, %eax
	jz .Lbb1731
	addq $-1, %rax
	movq %rax, (%rdx)
	movq %rdx, %rax
.Lbb1729:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $72, %rdx
	cmpl $0, %ecx
	jz .Lbb1726
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 72(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb1729
.Lbb1731:
	movq 40(%rdx), %rax
	addq $1, %rax
	movq %rax, 40(%rdx)
	movq 112(%rdx), %rax
	addq $1, %rax
	movq %rax, 112(%rdx)
	movq %rdx, %rax
	subq $8, %rax
.Lbb1732:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1734
	addq $-72, %rax
	jmp .Lbb1732
.Lbb1734:
	addq $64, %rax
.Lbb1735:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1737
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq %rax, %rdx
	subq $64, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb1735
.Lbb1737:
	addq $-64, %rax
.Lbb1738:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $64, %rdx
	cmpl $0, %ecx
	jz .Lbb1759
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 64(%rax), %rdx
	movq %rdx, %rcx
	addq $1, %rcx
	addq $1, %rdx
	movq %rdx, 64(%rax)
.Lbb1740:
	cmpl $0, %ecx
	jz .Lbb1742
	movq %rcx, %rdx
	addq $-1, %rcx
	addq $-1, %rdx
	movq %rdx, 64(%rax)
	jmp .Lbb1740
.Lbb1742:
	addq $72, %rax
.Lbb1743:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1745
	addq $72, %rax
	jmp .Lbb1743
.Lbb1745:
	addq $-72, %rax
.Lbb1746:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1738
	addq $64, %rax
.Lbb1748:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-56, %rdx
	cmpl $0, %ecx
	jz .Lbb1750
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -56(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -56(%rax)
	jmp .Lbb1748
.Lbb1750:
	movq %rdx, %rax
.Lbb1751:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1758
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 56(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 56(%rax)
	subq $8, %rax
.Lbb1753:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1757
.Lbb1754:
	movq 64(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1756
	addq $-1, %rcx
	movq %rcx, 64(%rax)
	jmp .Lbb1754
.Lbb1756:
	addq $1, %rcx
	movq %rcx, 64(%rax)
	addq $80, %rax
	jmp .Lbb1751
.Lbb1757:
	addq $-72, %rax
	jmp .Lbb1753
.Lbb1758:
	addq $-80, %rax
	jmp .Lbb1746
.Lbb1759:
	movq %rdx, %rax
.Lbb1760:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1762
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq %rax, %rdx
	subq $64, %rdx
	movq (%rdx), %rcx
	addq $1, %rcx
	movq %rcx, (%rdx)
	jmp .Lbb1760
.Lbb1762:
	movq %rax, %rcx
	addq $-64, %rcx
.Lbb1763:
	movq (%rcx), %rax
	movq %rcx, %rdx
	addq $64, %rdx
	cmpl $0, %eax
	jz .Lbb1803
	addq $-1, %rax
	movq %rax, (%rcx)
	movq 64(%rcx), %rax
	addq $1, %rax
	movq %rax, 64(%rcx)
	movq %rcx, %rax
	addq $72, %rax
.Lbb1765:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1773
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	addq $48, %rax
.Lbb1767:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-40, %rdx
	cmpl $0, %ecx
	jz .Lbb1769
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -40(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -40(%rax)
	jmp .Lbb1767
.Lbb1769:
	movq %rdx, %rax
.Lbb1770:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1772
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 40(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 40(%rax)
	jmp .Lbb1770
.Lbb1772:
	addq $64, %rax
	jmp .Lbb1765
.Lbb1773:
	movq -8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -8(%rax)
	subq $72, %rax
.Lbb1774:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1779
	addq $48, %rax
.Lbb1776:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1778
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb1776
.Lbb1778:
	addq $-120, %rax
	jmp .Lbb1774
.Lbb1779:
	addq $72, %rax
.Lbb1780:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1782
	addq $72, %rax
	jmp .Lbb1780
.Lbb1782:
	movq %rax, %rcx
	addq $-72, %rcx
.Lbb1783:
	movq (%rcx), %rdx
	movq %rcx, %rax
	addq $64, %rax
	cmpl $0, %edx
	jz .Lbb1799
.Lbb1784:
	movq 8(%rcx), %rsi
	cmpl $0, %esi
	jz .Lbb1786
	addq $-1, %rsi
	movq %rsi, 8(%rcx)
	jmp .Lbb1784
.Lbb1786:
	addq $-1, %rdx
	movq %rdx, (%rcx)
.Lbb1787:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1795
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -64(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -64(%rax)
	subq $56, %rax
.Lbb1789:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-8, %rdx
	cmpl $0, %ecx
	jz .Lbb1791
	movq -8(%rax), %rdx
	addq $-1, %rdx
	movq %rdx, -8(%rax)
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -16(%rax)
	jmp .Lbb1789
.Lbb1791:
	movq %rdx, %rax
.Lbb1792:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1794
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb1792
.Lbb1794:
	addq $64, %rax
	jmp .Lbb1787
.Lbb1795:
	addq $-56, %rax
.Lbb1796:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1798
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 56(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 56(%rax)
	jmp .Lbb1796
.Lbb1798:
	movq -8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -8(%rax)
	movq %rax, %rcx
	subq $80, %rcx
	jmp .Lbb1783
.Lbb1799:
	movq 64(%rcx), %rax
	addq $-1, %rax
	movq %rax, 64(%rcx)
.Lbb1800:
	movq 24(%rcx), %rax
	cmpl $0, %eax
	jz .Lbb1802
	addq $-1, %rax
	movq %rax, 24(%rcx)
	jmp .Lbb1800
.Lbb1802:
	addq $1, %rax
	movq %rax, 24(%rcx)
	jmp .Lbb1763
.Lbb1803:
	addq $1, %rax
	movq %rax, (%rcx)
	movq %rdx, %rax
.Lbb1805:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-64, %rdx
	cmpl $0, %ecx
	jz .Lbb1807
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -64(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -64(%rax)
	jmp .Lbb1805
.Lbb1807:
	addq $1, %rcx
	movq %rcx, (%rax)
	movq %rdx, %rax
.Lbb1809:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1906
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 64(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 64(%rax)
	addq $72, %rax
.Lbb1811:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1816
	addq $48, %rax
.Lbb1813:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1815
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 16(%rax)
	jmp .Lbb1813
.Lbb1815:
	addq $24, %rax
	jmp .Lbb1811
.Lbb1816:
	addq $-72, %rax
.Lbb1817:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $8, %rdx
	cmpl $0, %ecx
	jz .Lbb1832
.Lbb1818:
	movq 8(%rax), %rdx
	cmpl $0, %edx
	jz .Lbb1820
	addq $-1, %rdx
	movq %rdx, 8(%rax)
	jmp .Lbb1818
.Lbb1820:
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $64, %rax
.Lbb1821:
	movq (%rax), %rdx
	movq %rax, %rcx
	subq $56, %rax
	cmpl $0, %edx
	jnz .Lbb1825
.Lbb1822:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1824
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 56(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 56(%rax)
	jmp .Lbb1822
.Lbb1824:
	movq -8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -8(%rax)
	subq $80, %rax
	jmp .Lbb1817
.Lbb1825:
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq -64(%rcx), %rdx
	addq $1, %rdx
	movq %rdx, -64(%rcx)
.Lbb1826:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-8, %rdx
	cmpl $0, %ecx
	jz .Lbb1828
	movq -8(%rax), %rdx
	addq $-1, %rdx
	movq %rdx, -8(%rax)
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -16(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -16(%rax)
	jmp .Lbb1826
.Lbb1828:
	movq %rdx, %rax
.Lbb1829:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1831
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb1829
.Lbb1831:
	addq $64, %rax
	jmp .Lbb1821
.Lbb1832:
	movq 8(%rax), %rcx
	addq $5, %rcx
	movq %rcx, 8(%rax)
.Lbb1833:
	movq (%rdx), %rax
	cmpl $0, %eax
	jz .Lbb1838
	addq $-1, %rax
	movq %rax, (%rdx)
	movq %rdx, %rax
.Lbb1836:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $72, %rdx
	cmpl $0, %ecx
	jz .Lbb1833
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 72(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb1836
.Lbb1838:
	movq 40(%rdx), %rax
	addq $1, %rax
	movq %rax, 40(%rdx)
	movq 256(%rdx), %rax
	addq $1, %rax
	movq %rax, 256(%rdx)
	movq %rdx, %rax
	addq $208, %rax
.Lbb1839:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1841
	addq $-72, %rax
	jmp .Lbb1839
.Lbb1841:
	addq $72, %rax
.Lbb1842:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1892
	addq $48, %rax
.Lbb1844:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1846
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -48(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -48(%rax)
	jmp .Lbb1844
.Lbb1846:
	addq $1, %rcx
	movq %rcx, (%rax)
	movq %rax, %rcx
	subq $48, %rcx
	movq %rcx, %rax
.Lbb1848:
	movq (%rax), %rdx
	movq %rax, %rcx
	addq $64, %rax
	cmpl $0, %edx
	jz .Lbb1863
	addq $-1, %rdx
	movq %rdx, (%rcx)
	movq 48(%rcx), %rdx
	addq $-1, %rdx
	movq %rdx, 48(%rcx)
.Lbb1850:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-64, %rdx
	cmpl $0, %ecx
	jz .Lbb1852
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -64(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -64(%rax)
	jmp .Lbb1850
.Lbb1852:
	movq %rdx, %rax
.Lbb1853:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1848
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 64(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 64(%rax)
	subq $72, %rax
.Lbb1855:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1862
.Lbb1856:
	movq 32(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1858
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb1856
.Lbb1858:
	addq $1, %rcx
	movq %rcx, 32(%rax)
	addq $72, %rax
.Lbb1859:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1861
	addq $72, %rax
	jmp .Lbb1859
.Lbb1861:
	movq 8(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb1853
.Lbb1862:
	subq $72, %rax
	jmp .Lbb1855
.Lbb1863:
	addq $1, %rdx
	movq %rdx, (%rcx)
.Lbb1864:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-64, %rdx
	cmpl $0, %ecx
	jz .Lbb1866
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -64(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, -64(%rax)
	jmp .Lbb1864
.Lbb1866:
	addq $1, %rcx
	movq %rcx, (%rax)
	movq %rdx, %rax
.Lbb1868:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1885
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 64(%rax), %rcx
	addq $-1, %rcx
	movq %rcx, 64(%rax)
	addq $48, %rax
.Lbb1870:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $-48, %rdx
	cmpl $0, %ecx
	jz .Lbb1872
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq -48(%rax), %rcx
	addq $1, %rcx
	movq %rcx, -48(%rax)
	jmp .Lbb1870
.Lbb1872:
	movq %rdx, %rax
.Lbb1873:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1868
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 48(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 48(%rax)
	subq $72, %rax
.Lbb1875:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1884
.Lbb1876:
	movq 24(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1878
	addq $-1, %rcx
	movq %rcx, 24(%rax)
	jmp .Lbb1876
.Lbb1878:
	addq $1, %rcx
	movq %rcx, 24(%rax)
	addq $72, %rax
.Lbb1879:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1883
.Lbb1880:
	movq 8(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1882
	addq $-1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb1880
.Lbb1882:
	addq $1, %rcx
	movq %rcx, 8(%rax)
	jmp .Lbb1873
.Lbb1883:
	addq $72, %rax
	jmp .Lbb1879
.Lbb1884:
	addq $-72, %rax
	jmp .Lbb1875
.Lbb1885:
	addq $1, %rcx
	movq %rcx, (%rax)
	addq $8, %rax
.Lbb1886:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1891
	addq $-1, %rcx
	movq %rcx, (%rax)
	addq $-8, %rax
.Lbb1888:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1890
	addq $72, %rax
	jmp .Lbb1888
.Lbb1890:
	addq $-64, %rax
	jmp .Lbb1886
.Lbb1891:
	addq $64, %rax
	jmp .Lbb1842
.Lbb1892:
	addq $-72, %rax
.Lbb1893:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jnz .Lbb1905
.Lbb1894:
	movq 32(%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1896
	addq $-1, %rcx
	movq %rcx, 32(%rax)
	jmp .Lbb1894
.Lbb1896:
	movq %rax, %rdx
	addq $8, %rdx
	movq 8(%rax), %rcx
	movq %rcx, %rsi
	addq $4, %rsi
	movq %rsi, 8(%rax)
	addq $5, %rcx
	movq %rcx, 8(%rax)
.Lbb1897:
	movq (%rdx), %rax
	cmpl $0, %eax
	jz .Lbb1902
	addq $-1, %rax
	movq %rax, (%rdx)
	movq %rdx, %rax
.Lbb1900:
	movq (%rax), %rcx
	movq %rax, %rdx
	addq $72, %rdx
	cmpl $0, %ecx
	jz .Lbb1897
	addq $-1, %rcx
	movq %rcx, (%rax)
	movq 72(%rax), %rcx
	addq $1, %rcx
	movq %rcx, 72(%rax)
	jmp .Lbb1900
.Lbb1902:
	movq 40(%rdx), %rax
	addq $-1, %rax
	movq %rax, 40(%rdx)
	movq 256(%rdx), %rax
	addq $-1, %rax
	movq %rax, 256(%rdx)
	movq %rdx, %rax
	addq $208, %rax
.Lbb1903:
	movq (%rax), %rcx
	cmpl $0, %ecx
	jz .Lbb1809
	subq $72, %rax
	jmp .Lbb1903
.Lbb1905:
	addq $-72, %rax
	jmp .Lbb1893
.Lbb1906:
	addq $24, %rax
	jmp .Lbb34
.Lbb1907:
	addq $-72, %rax
	jmp .Lbb41
.Lbb1908:
	movl $0, %eax
	popq %r12
	popq %rbx
	leave
	ret
.Lbb1910:
	addq $-72, %rax
	jmp .Lbb18
.type main, @function
.size main, .-main
/* end function main */

.section .note.GNU-stack,"",@progbits
