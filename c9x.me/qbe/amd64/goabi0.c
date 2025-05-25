// The AMD64 Go ABI0 target (-t amd64_goabi0) is a merged copy of all other
// amd64/ files with the extern stuff renamed to have a amd64_goabi0_ prefix.
//

// https://tip.golang.org/doc/asm

#define trc(...) do { \
	__builtin_fprintf(stderr, "TRC %s:%i: ", __FILE__, __LINE__); \
	__builtin_fprintf(stderr, __VA_ARGS__); \
	__builtin_fprintf(stderr, "\n"); \
	} while(0);

#include "../all.h"


typedef struct Amd64Op Amd64Op;

enum Amd64Reg {
	RAX = RXX+1, /* caller-save */
	RCX,
	RDX,
	RSI,
	RDI,
	R8,
	R9,
	R10,
	R11,

	RBX, /* callee-save */
	R12,
	R13,
	R14,
	R15,

	RBP, /* globally live */
	RSP,

	XMM0, /* sse */
	XMM1,
	XMM2,
	XMM3,
	XMM4,
	XMM5,
	XMM6,
	XMM7,
	XMM8,
	XMM9,
	XMM10,
	XMM11,
	XMM12,
	XMM13,
	XMM14,
	XMM15,

	NFPR = XMM14 - XMM0 + 1, /* reserve XMM15 */
	NGPR = RSP - RAX + 1,
	NGPS = R11 - RAX + 1,
	NFPS = NFPR,
	NCLR = R15 - RBX + 1,
};
MAKESURE(reg_not_tmp, XMM15 < (int)Tmp0);

struct Amd64Op {
	char nmem;
	char zflag;
	char lflag;
};

/* targ.c */
extern Amd64Op amd64_op[];

/* sysv.c (abi) */
extern int amd64_sysv_rsave[];
extern int amd64_sysv_rclob[];
bits amd64_sysv_retregs(Ref, int[2]);
bits amd64_sysv_argregs(Ref, int[2]);
void amd64_sysv_abi(Fn *);

/* isel.c */
void amd64_isel(Fn *);

/* emit.c */
void amd64_emitfn(Fn *, FILE *);

extern Amd64Op amd64_op[];

static int
amd64_memargs(int op)
{
	return amd64_op[op].nmem;
}

Target T_amd64_goabi0 = {
	.name = "amd64_goabi0",
	.emitfin = elf_emitfin,
	.asloc = ".L",
	.gpr0 = RAX,
	.ngpr = NGPR,
	.fpr0 = XMM0,
	.nfpr = NFPR,
	.rglob = BIT(RBP) | BIT(RSP),
	.nrglob = 2,
	.rsave = amd64_sysv_rsave,
	.nrsave = {NGPS, NFPS},
	.retregs = amd64_sysv_retregs,
	.argregs = amd64_sysv_argregs,
	.memargs = amd64_memargs,
	.abi0 = elimsb,
	.abi1 = amd64_sysv_abi,
	.isel = amd64_isel,
	.emitfn = amd64_emitfn,
};
