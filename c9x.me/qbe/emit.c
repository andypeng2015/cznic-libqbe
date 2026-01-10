#include "all.h"

enum {
	SecText,
	SecData,
	SecBss,
};

void
emitlnk(char *n, Lnk *l, int s, FILE *f)
{
	static char *sec[2][3] = {
		[0][SecText] = ".text",
		[0][SecData] = ".data",
		[0][SecBss] = ".bss",
		[1][SecText] = ".abort \"unreachable\"",
		[1][SecData] = ".section .tdata,\"awT\"",
		[1][SecBss] = ".section .tbss,\"awT\"",
	};
	char *pfx, *sfx;

	pfx = n[0] == '"' ? "" : T.assym;
	sfx = "";
	if (T.apple && l->thread) {
		l->sec = "__DATA";
		l->secf = "__thread_data,thread_local_regular";
		sfx = "$tlv$init";
		fputs(
			".section __DATA,__thread_vars,"
			"thread_local_variables\n",
			f
		);
		fprintf(f, "%s%s:\n", pfx, n);
		fprintf(f,
			"\t.quad __tlv_bootstrap\n"
			"\t.quad 0\n"
			"\t.quad %s%s%s\n\n",
			pfx, n, sfx
		);
	}
	if (l->sec) {
		fprintf(f, ".section %s", l->sec);
		if (l->secf)
			fprintf(f, ",%s", l->secf);
	} else
		fputs(sec[l->thread != 0][s], f);
	fputc('\n', f);
	if (l->align)
		fprintf(f, ".balign %d\n", l->align);
	if (l->export)
		fprintf(f, ".globl %s%s\n", pfx, n);
	fprintf(f, "%s%s%s:\n", pfx, n, sfx);
}

void
emitfnlnk(char *n, Lnk *l, FILE *f)
{
	emitlnk(n, l, SecText, f);
}

static char isTs(char *s) {
	return (s[0] == '.' && s[1] == 't' && s[2] == 's' && s[3] == '.');
}

static int contains(char *s, char c) {
	for (;*s;) {
		if ((unsigned char)(*s++) == (unsigned char)(c)) {
			return 1;
		}
	}
	return 0;
}

void putB7(char *s, FILE *f) {
	if (*s == '"') {
		s++;
	}
	int dot = *s == '.';
	if (!contains(s, '/')) {
		fprintf(f, "·");
	}
	for (; *s; s++) {
		switch (*s) {
		case '.':
			fprintf(f, "·");
			break;
		case '/':
			fprintf(f, "\xe2\x88\x95");
			break;
		case '"':
			break;
		default:
			fputc(*s, f);
		}
	}
	if (dot) {
		fprintf(f, "<>");
	}
}

int64_t roundUp(int64_t n, int64_t to) {
	int64_t m;
	m = n%to;
	if (m) {
		n += to-m;
	}
	return n;
}

char includeEmited;

void amd64_goabi0_emitdat(Dat *d, FILE *f) {
	if (!includeEmited) {
		includeEmited = 1;
		fprintf(f, "#include \"funcdata.h\"\n");
		fprintf(f, "#include \"textflag.h\"\n\n");
	}

        static struct {
                int n;
                int64_t mask;
        } di[] = {
                [DB] = {1, 0xffL},
                [DH] = {2, 0xffffL},
                [DW] = {4, 0xffffffffL},
                [DL] = {8, -1L},
	};

	int export = d->lnk->export;
	static int64_t zero, off;
	char *p;

	switch (d->type) {
	case DStart:
		zero = 0;
		off = 0;
		break;
	case DEnd:
		if (d->lnk->common) {
			die("TODO common data definition");
		}

		if (zero != -1) {
			off += zero;
		}
		fprintf(f, "GLOBL ");
		putB7(d->name, f);
		if (export) {
			fprintf(f, "(SB), ");
		} else {
			fprintf(f, "+0(SB), ");
		}
		if (isTs(d->name)) {
			fprintf(f, "RODATA, ");
			fprintf(f, "$%lu", off);
		} else {
			fprintf(f, "NOPTR, ");
			fprintf(f, "$%lu", off);
		}
		fprintf(f, "\n");
		break;
	case DZ:
		if (zero != -1) {
			zero += d->u.num;
		} else {
			off += d->u.num;
		}
		break;
	default:
		if (zero != -1) {
			if (zero > 0) {
				off += zero;
			}
			zero = -1;
		}
		if (d->isstr) {
			if (d->type != DB)
				err("strings only supported for 'b' currently");
			fprintf(f, "\t.ascii %s\n", d->u.str);
			break;
		}

		fprintf(f, "DATA ");
		putB7(d->name, f);
		int align = di[d->type].n;
		if (d->isref) {
			fprintf(f, "+%li(SB)/%i, $", off, align);
			off += align;
			putB7(d->u.ref.name, f);
			fprintf(f, "%+" PRId64 "(SB)\n", d->u.ref.off);
			break;
		}

		if (isTs(d->name)) {
			align = 1;
		}
		fprintf(f, "+%li(SB)/%i, $%li", off, align, d->u.num);
		off += align;
		if (d->u.num >= ' ' && d->u.num < 0x7f) {
			fprintf(f, "\t// '%c'", (int)d->u.num);
		}
		fprintf(f, "\n");
		break;
	}
}

void
emitdat(Dat *d, FILE *f)
{
	if (T.isAmd64GoABI0) {
		amd64_goabi0_emitdat(d, f);
		return;
	}

        static struct {
                char decl[8];
                int64_t mask;
        } di[] = {
                [DB] = {"\t.byte", 0xffL},
                [DH] = {"\t.short", 0xffffL},
                [DW] = {"\t.int", 0xffffffffL},
                [DL] = {"\t.quad", -1L},
	};

	static int64_t zero;
	char *p;

	switch (d->type) {
	case DStart:
		zero = 0;
		break;
	case DEnd:
		if (d->lnk->common) {
			if (zero == -1)
				die("invalid common data definition");
			p = d->name[0] == '"' ? "" : T.assym;
			fprintf(f, ".comm %s%s,%"PRId64,
				p, d->name, zero);
			if (d->lnk->align)
				fprintf(f, ",%d", d->lnk->align);
			fputc('\n', f);
		}
		else if (zero != -1) {
			emitlnk(d->name, d->lnk, SecBss, f);
			fprintf(f, "\t.fill %"PRId64",1,0\n", zero);
		}
		break;
	case DZ:
		if (zero != -1)
			zero += d->u.num;
		else
			fprintf(f, "\t.fill %"PRId64",1,0\n", d->u.num);
		break;
	default:
		if (zero != -1) {
			emitlnk(d->name, d->lnk, SecData, f);
			if (zero > 0)
				fprintf(f, "\t.fill %"PRId64",1,0\n", zero);
			zero = -1;
		}
		if (d->isstr) {
			if (d->type != DB)
				err("strings only supported for 'b' currently");
			fprintf(f, "\t.ascii %s\n", d->u.str);
		}
		else if (d->isref) {
			p = d->u.ref.name[0] == '"' ? "" : T.assym;
			fprintf(f, "%s %s%s%+"PRId64"\n",
				di[d->type].decl, p, d->u.ref.name,
				d->u.ref.off);
		}
		else {
			fprintf(f, "%s %"PRId64"\n",
				di[d->type].decl,
				d->u.num & di[d->type].mask);
		}
		break;
	}
}

typedef struct Asmbits Asmbits;

struct Asmbits {
	bits n;
	int size;
	Asmbits *link;
};

static Asmbits *stash;

int
stashbits(bits n, int size)
{
	Asmbits **pb, *b;
	int i;

	assert(size == 4 || size == 8 || size == 16);
	for (pb=&stash, i=0; (b=*pb); pb=&b->link, i++)
		if (size <= b->size && b->n == n)
			return i;
	b = emalloc(sizeof *b);
	b->n = n;
	b->size = size;
	b->link = 0;
	*pb = b;
	return i;
}

void amd64_goabi0_emitfin(FILE *f)
{
	Asmbits *b;
	int lg, i;
	union { int32_t i; float f; } u;

	if (!stash)
		return;
	fprintf(f, "/* floating point constants */\n");
	for (lg=4; lg>=2; lg--)
		for (b=stash, i=0; b; b=b->link, i++) {
			if (b->size == (1<<lg)) {
				if (lg == 4) {
					fprintf(f, "DATA ··fc·%d<>(SB)/8, ", i);
					fprintf(f,
						"$0x%lx\n",
						(int64_t)b->n);
					fprintf(f, "GLOBL ··fc·%d<>(SB), RODATA, $16\n", i);
				} else if (lg == 3) {
					fprintf(f, "DATA ··fc·%d<>(SB)/8, ", i);
					fprintf(f,
						"$0x%lx /* %f */\n",
						(int64_t)b->n,
						*(double *)&b->n);
					fprintf(f, "GLOBL ··fc·%d<>(SB), RODATA, $16\n", i);
				} else if (lg == 2) {
					fprintf(f, "DATA ··fc·%d<>(SB)/4, ", i);
					u.i = b->n;
					fprintf(f,
						"$0x%x /* %f */\n",
						u.i, (double)u.f);
					fprintf(f, "GLOBL ··fc·%d<>(SB), RODATA, $16\n", i);
				}
			}
		}
	while ((b=stash)) {
		stash = b->link;
		free(b);
	}
}

static void
emitfin(FILE *f, char *sec[3])
{
	Asmbits *b;
	int lg, i;
	union { int32_t i; float f; } u;

	if (!stash)
		return;
	fprintf(f, "/* floating point constants */\n");
	for (lg=4; lg>=2; lg--)
		for (b=stash, i=0; b; b=b->link, i++) {
			if (b->size == (1<<lg)) {
				fprintf(f,
					".section %s\n"
					".p2align %d\n"
					"%sfp%d:",
					sec[lg-2], lg, T.asloc, i
				);
				if (lg == 4)
					fprintf(f,
						"\n\t.quad %"PRId64
						"\n\t.quad 0\n\n",
						(int64_t)b->n);
				else if (lg == 3)
					fprintf(f,
						"\n\t.quad %"PRId64
						" /* %f */\n\n",
						(int64_t)b->n,
						*(double *)&b->n);
				else if (lg == 2) {
					u.i = b->n;
					fprintf(f,
						"\n\t.int %"PRId32
						" /* %f */\n\n",
						u.i, (double)u.f);
				}
			}
		}
	while ((b=stash)) {
		stash = b->link;
		free(b);
	}
}

void
elf_emitfin(FILE *f)
{
	static char *sec[3] = { ".rodata", ".rodata", ".rodata" };

	emitfin(f ,sec);
	fprintf(f, ".section .note.GNU-stack,\"\",@progbits\n");
}

void
elf_emitfnfin(char *fn, FILE *f)
{
	fprintf(f, ".type %s, @function\n", fn);
	fprintf(f, ".size %s, .-%s\n", fn, fn);
}

void
macho_emitfin(FILE *f)
{
	static char *sec[3] = {
		"__TEXT,__literal4,4byte_literals",
		"__TEXT,__literal8,8byte_literals",
		".abort \"unreachable\"",
	};

	emitfin(f, sec);
}

static uint32_t *file;
static uint nfile;
static uint curfile;

void
emitdbgfile(char *fn, FILE *f)
{
	uint32_t id;
	uint n;

	id = intern(fn);
	for (n=0; n<nfile; n++)
		if (file[n] == id) {
			/* gas requires positive
			 * file numbers */
			curfile = n + 1;
			return;
		}
	if (!file)
		file = vnew(0, sizeof *file, PHeap);
	vgrow(&file, ++nfile);
	file[nfile-1] = id;
	curfile = nfile;
	fprintf(f, ".file %u %s\n", curfile, fn);
}

void
emitdbgloc(uint line, uint col, FILE *f)
{
	if (col != 0)
		fprintf(f, "\t.loc %u %u %u\n", curfile, line, col);
	else
		fprintf(f, "\t.loc %u %u\n", curfile, line);
}
