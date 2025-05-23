#include "all.h"

Amd64Op amd64_op[NOp] = {
#define O(op, t, x) [O##op] =
#define X(nm, zf, lf) { nm, zf, lf, },
	#include "../ops.h"
};

static int
amd64_memargs(int op)
{
	return amd64_op[op].nmem;
}

#define AMD64_COMMON \
	.gpr0 = RAX, \
	.ngpr = NGPR, \
	.fpr0 = XMM0, \
	.nfpr = NFPR, \
	.rglob = BIT(RBP) | BIT(RSP), \
	.nrglob = 2, \
	.rsave = amd64_sysv_rsave, \
	.nrsave = {NGPS, NFPS}, \
	.retregs = amd64_sysv_retregs, \
	.argregs = amd64_sysv_argregs, \
	.memargs = amd64_memargs, \
	.abi0 = elimsb, \
	.abi1 = amd64_sysv_abi, \
	.isel = amd64_isel, \
	.emitfn = amd64_emitfn, \

Target T_amd64_sysv = {
	.name = "amd64_sysv",
	.emitfin = elf_emitfin,
	.asloc = ".L",
	AMD64_COMMON
};

Target T_amd64_apple = {
	.name = "amd64_apple",
	.apple = 1,
	.emitfin = macho_emitfin,
	.asloc = "L",
	.assym = "_",
	AMD64_COMMON
};

Target T_amd64_goabi0 = {
	.name = "amd64_goabi0",
	.emitfin = elf_emitfin,		// orig from T_amd64_sysv
	.asloc = ".L",			// orig from T_amd64_sysv
	.gpr0 = RAX,			// orig from T_amd64_sysv
	.ngpr = NGPR,			// orig from T_amd64_sysv
	.fpr0 = XMM0,			// orig from T_amd64_sysv
	.nfpr = NFPR,			// orig from T_amd64_sysv
	.rglob = BIT(RBP) | BIT(RSP),	// orig from T_amd64_sysv
	.nrglob = 2,			// orig from T_amd64_sysv
	.rsave = amd64_sysv_rsave,	// orig from T_amd64_sysv
	.nrsave = {NGPS, NFPS},		// orig from T_amd64_sysv
	.retregs = amd64_sysv_retregs,	// orig from T_amd64_sysv
	.argregs = amd64_sysv_argregs,	// orig from T_amd64_sysv
	.memargs = amd64_memargs,	// orig from T_amd64_sysv
	.abi0 = elimsb,			// orig from T_amd64_sysv
	.abi1 = amd64_sysv_abi,		// orig from T_amd64_sysv
	.isel = amd64_isel,		// orig from T_amd64_sysv
	.emitfn = amd64_emitfn, 	// orig from T_amd64_sysv
};
