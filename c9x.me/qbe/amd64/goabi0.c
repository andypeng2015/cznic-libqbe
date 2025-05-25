// The AMD64 Go ABI0 target (-t amd64_goabi0) is a merged copy of all other
// amd64/ files with the extern stuff renamed to have a amd64_goabi0_ prefix.
//

// https://tip.golang.org/doc/asm

#define trc(...) do { \
	__builtin_fprintf(stderr, "TRC %s:%i: ", __FILE__, __LINE__); \
	__builtin_fprintf(stderr, __VA_ARGS__); \
	__builtin_fprintf(stderr, "\n"); \
	} while(0);

#include "all.h"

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
