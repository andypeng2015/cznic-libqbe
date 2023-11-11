// Code generated for linux/amd64 by 'gcc --libc modernc.org/libc --prefix-enumerator=_ --prefix-external=x_ --prefix-macro=m_ --prefix-static-internal=s_ --prefix-static-none=s_ --prefix-tagged-enum=_ --prefix-tagged-struct=_ --prefix-tagged-union=_ --prefix-typename=_ --prefix-undefined=_ -UNDEBUG -D__CCGO__ -extended-errors -mlong-double-64 -std=c99 main.o.go util.o.go parse.o.go abi.o.go cfg.o.go mem.o.go ssa.o.go alias.o.go load.o.go copy.o.go fold.o.go simpl.o.go live.o.go spill.o.go rega.o.go emit.o.go amd64/targ.o.go amd64/sysv.o.go amd64/isel.o.go amd64/emit.o.go arm64/targ.o.go arm64/abi.o.go arm64/isel.o.go arm64/emit.o.go rv64/targ.o.go rv64/abi.o.go rv64/isel.o.go rv64/emit.o.go -o qbe.go', DO NOT EDIT.

//go:build linux && amd64
// +build linux,amd64

package libqbe

import (
	"reflect"
	"unsafe"

	"modernc.org/libc"
)

var (
	_ reflect.Type
	_ unsafe.Pointer
)

const m_L_tmpnam = 20

const m___CHAR_BIT__ = 8

type ___builtin_va_list = uintptr

type ___predefined_size_t = uint64

type ___predefined_wchar_t = int32

type ___predefined_ptrdiff_t = int64

type _size_t = uint64

type ___gnuc_va_list = uintptr

type ___u_char = uint8

type ___u_short = uint16

type ___u_int = uint32

type ___u_long = uint64

type ___int8_t = int8

type ___uint8_t = uint8

type ___int16_t = int16

type ___uint16_t = uint16

type ___int32_t = int32

type ___uint32_t = uint32

type ___int64_t = int64

type ___uint64_t = uint64

type ___int_least8_t = int8

type ___uint_least8_t = uint8

type ___int_least16_t = int16

type ___uint_least16_t = uint16

type ___int_least32_t = int32

type ___uint_least32_t = uint32

type ___int_least64_t = int64

type ___uint_least64_t = uint64

type ___quad_t = int64

type ___u_quad_t = uint64

type ___intmax_t = int64

type ___uintmax_t = uint64

type ___dev_t = uint64

type ___uid_t = uint32

type ___gid_t = uint32

type ___ino_t = uint64

type ___ino64_t = uint64

type ___mode_t = uint32

type ___nlink_t = uint64

type ___off_t = int64

type ___off64_t = int64

type ___pid_t = int32

type ___fsid_t = struct {
	__val [2]int32
}

type ___clock_t = int64

type ___rlim_t = uint64

type ___rlim64_t = uint64

type ___id_t = uint32

type ___time_t = int64

type ___useconds_t = uint32

type ___suseconds_t = int64

type ___suseconds64_t = int64

type ___daddr_t = int32

type ___key_t = int32

type ___clockid_t = int32

type ___timer_t = uintptr

type ___blksize_t = int64

type ___blkcnt_t = int64

type ___blkcnt64_t = int64

type ___fsblkcnt_t = uint64

type ___fsblkcnt64_t = uint64

type ___fsfilcnt_t = uint64

type ___fsfilcnt64_t = uint64

type ___fsword_t = int64

type ___ssize_t = int64

type ___syscall_slong_t = int64

type ___syscall_ulong_t = uint64

type ___loff_t = int64

type ___caddr_t = uintptr

type ___intptr_t = int64

type ___socklen_t = uint32

type ___sig_atomic_t = int32

type ___mbstate_t = struct {
	__count int32
	__value struct {
		__wchb [0][4]int8
		__wch  uint32
	}
}

type ___fpos_t = struct {
	__pos   ___off_t
	__state ___mbstate_t
}

type __G_fpos_t = ___fpos_t

type ___fpos64_t = struct {
	__pos   ___off64_t
	__state ___mbstate_t
}

type __G_fpos64_t = ___fpos64_t

type __IO_FILE = struct {
	_flags          int32
	_IO_read_ptr    uintptr
	_IO_read_end    uintptr
	_IO_read_base   uintptr
	_IO_write_base  uintptr
	_IO_write_ptr   uintptr
	_IO_write_end   uintptr
	_IO_buf_base    uintptr
	_IO_buf_end     uintptr
	_IO_save_base   uintptr
	_IO_backup_base uintptr
	_IO_save_end    uintptr
	_markers        uintptr
	_chain          uintptr
	_fileno         int32
	_flags2         int32
	_old_offset     ___off_t
	_cur_column     uint16
	_vtable_offset  int8
	_shortbuf       [1]int8
	_lock           uintptr
	_offset         ___off64_t
	_codecvt        uintptr
	_wide_data      uintptr
	_freeres_list   uintptr
	_freeres_buf    uintptr
	__pad5          _size_t
	_mode           int32
	_unused2        [20]int8
}

type ___FILE = struct {
	_flags          int32
	_IO_read_ptr    uintptr
	_IO_read_end    uintptr
	_IO_read_base   uintptr
	_IO_write_base  uintptr
	_IO_write_ptr   uintptr
	_IO_write_end   uintptr
	_IO_buf_base    uintptr
	_IO_buf_end     uintptr
	_IO_save_base   uintptr
	_IO_backup_base uintptr
	_IO_save_end    uintptr
	_markers        uintptr
	_chain          uintptr
	_fileno         int32
	_flags2         int32
	_old_offset     ___off_t
	_cur_column     uint16
	_vtable_offset  int8
	_shortbuf       [1]int8
	_lock           uintptr
	_offset         ___off64_t
	_codecvt        uintptr
	_wide_data      uintptr
	_freeres_list   uintptr
	_freeres_buf    uintptr
	__pad5          _size_t
	_mode           int32
	_unused2        [20]int8
}

type _FILE = struct {
	_flags          int32
	_IO_read_ptr    uintptr
	_IO_read_end    uintptr
	_IO_read_base   uintptr
	_IO_write_base  uintptr
	_IO_write_ptr   uintptr
	_IO_write_end   uintptr
	_IO_buf_base    uintptr
	_IO_buf_end     uintptr
	_IO_save_base   uintptr
	_IO_backup_base uintptr
	_IO_save_end    uintptr
	_markers        uintptr
	_chain          uintptr
	_fileno         int32
	_flags2         int32
	_old_offset     ___off_t
	_cur_column     uint16
	_vtable_offset  int8
	_shortbuf       [1]int8
	_lock           uintptr
	_offset         ___off64_t
	_codecvt        uintptr
	_wide_data      uintptr
	_freeres_list   uintptr
	_freeres_buf    uintptr
	__pad5          _size_t
	_mode           int32
	_unused2        [20]int8
}

type __IO_lock_t = struct{}

type _fpos_t = struct {
	__pos   ___off_t
	__state ___mbstate_t
}

type _int8_t = int8

type _int16_t = int16

type _int32_t = int32

type _int64_t = int64

type _uint8_t = uint8

type _uint16_t = uint16

type _uint32_t = uint32

type _uint64_t = uint64

type _int_least8_t = int8

type _int_least16_t = int16

type _int_least32_t = int32

type _int_least64_t = int64

type _uint_least8_t = uint8

type _uint_least16_t = uint16

type _uint_least32_t = uint32

type _uint_least64_t = uint64

type _int_fast8_t = int8

type _int_fast16_t = int64

type _int_fast32_t = int64

type _int_fast64_t = int64

type _uint_fast8_t = uint8

type _uint_fast16_t = uint64

type _uint_fast32_t = uint64

type _uint_fast64_t = uint64

type _intptr_t = int64

type _uintptr_t = uint64

type _intmax_t = int64

type _uintmax_t = uint64

type ___gwchar_t = int32

type _imaxdiv_t = struct {
	quot int64
	rem  int64
}

type _wchar_t = int32

type _div_t = struct {
	quot int32
	rem  int32
}

type _ldiv_t = struct {
	quot int64
	rem  int64
}

type _lldiv_t = struct {
	quot int64
	rem  int64
}

type ___compar_fn_t = uintptr

type _uchar = uint8

type _uint = uint32

type _ulong = uint64

type _bits = uint64

type _BSet = struct {
	nt _uint
	t  uintptr
}

type _Ref = struct {
	__ccgo0 uint32
}

type _Op = struct {
	name    uintptr
	argcls  [2][4]int16
	canfold int32
}

type _Ins = struct {
	__ccgo0 uint32
	to      _Ref
	arg     [2]_Ref
}

type _Phi = struct {
	to   _Ref
	arg  uintptr
	blk  uintptr
	narg _uint
	cls  int32
	link uintptr
}

type _Blk = struct {
	phi  uintptr
	ins  uintptr
	nins _uint
	jmp  struct {
		type1 int16
		arg   _Ref
	}
	s1    uintptr
	s2    uintptr
	link  uintptr
	id    _uint
	visit _uint
	idom  uintptr
	dom   uintptr
	dlink uintptr
	fron  uintptr
	nfron _uint
	pred  uintptr
	npred _uint
	in    [1]_BSet
	out   [1]_BSet
	gen   [1]_BSet
	nlive [2]int32
	loop  int32
	name  [80]int8
}

type _Use = struct {
	type1 int32
	bid   _uint
	u     struct {
		phi [0]uintptr
		ins uintptr
	}
}

const _UXXX = 0

const _UPhi = 1

const _UIns = 2

const _UJmp = 3

type _Sym = struct {
	type1 int32
	id    _uint32_t
}

const _SGlo = 0

const _SThr = 1

type _Alias = struct {
	type1  int32
	base   int32
	offset _int64_t
	u      struct {
		loc [0]struct {
			sz int32
			m  _bits
		}
		sym         _Sym
		__ccgo_pad2 [8]byte
	}
	slot uintptr
}

const _ABot = 0

const _ALoc = 1

const _ACon = 2

const _AEsc = 3

const _ASym = 4

const _AUnk = 6

type _Tmp = struct {
	name [80]int8
	def  uintptr
	use  uintptr
	ndef _uint
	nuse _uint
	bid  _uint
	cost _uint
	slot int32
	cls  int16
	hint struct {
		r int32
		w int32
		m _bits
	}
	phi   int32
	alias _Alias
	width int32
	visit int32
}

const _WFull = 0

const _Wsb = 1

const _Wub = 2

const _Wsh = 3

const _Wuh = 4

const _Wsw = 5

const _Wuw = 6

type _Con = struct {
	type1 int32
	sym   _Sym
	bits  struct {
		d [0]float64
		s [0]float32
		i _int64_t
	}
	flt int8
}

const _CUndef = 0

const _CBits = 1

const _CAddr = 2

type _Mem = struct {
	offset _Con
	base   _Ref
	index  _Ref
	scale  int32
}

type _Addr1 = _Mem

type _Fn = struct {
	start    uintptr
	tmp      uintptr
	con      uintptr
	mem      uintptr
	ntmp     int32
	ncon     int32
	nmem     int32
	nblk     _uint
	retty    int32
	retr     _Ref
	rpo      uintptr
	reg      _bits
	slot     int32
	vararg   int8
	dynalloc int8
	name     [80]int8
	lnk      _Lnk
}

type _Typ = struct {
	name    [80]int8
	isdark  int8
	isunion int8
	align   int32
	size    _uint64_t
	nunion  _uint
	fields  uintptr
}

type _Field = struct {
	type1 int32
	len1  _uint
}

const _FEnd = 0

const _Fb = 1

const _Fh = 2

const _Fw = 3

const _Fl = 4

const _Fs = 5

const _Fd = 6

const _FPad = 7

const _FTyp = 8

type _Dat = struct {
	type1 int32
	name  uintptr
	lnk   uintptr
	u     struct {
		fltd [0]float64
		flts [0]float32
		str  [0]uintptr
		ref  [0]struct {
			name uintptr
			off  _int64_t
		}
		num         _int64_t
		__ccgo_pad5 [8]byte
	}
	isref int8
	isstr int8
}

const _DStart = 0

const _DEnd = 1

const _DB = 2

const _DH = 3

const _DW = 4

const _DL = 5

const _DZ = 6

type _Lnk = struct {
	export int8
	thread int8
	align  int8
	sec    uintptr
	secf   uintptr
}

type _Target = struct {
	name    [16]int8
	apple   int8
	gpr0    int32
	ngpr    int32
	fpr0    int32
	nfpr    int32
	rglob   _bits
	nrglob  int32
	rsave   uintptr
	nrsave  [2]int32
	retregs uintptr
	argregs uintptr
	memargs uintptr
	abi0    uintptr
	abi1    uintptr
	isel    uintptr
	emitfn  uintptr
	emitfin uintptr
	asloc   [4]int8
	assym   [4]int8
}

const _NString = 80

const _NIns = 1048576

const _NAlign = 3

const _NField = 32

const _NBit = 64

type _Target1 = struct {
	name    [16]int8
	apple   int8
	gpr0    int32
	ngpr    int32
	fpr0    int32
	nfpr    int32
	rglob   _bits
	nrglob  int32
	rsave   uintptr
	nrsave  [2]int32
	retregs uintptr
	argregs uintptr
	memargs uintptr
	abi0    uintptr
	abi1    uintptr
	isel    uintptr
	emitfn  uintptr
	emitfin uintptr
	asloc   [4]int8
	assym   [4]int8
}

const _RXX = 0

const _Tmp0 = 64

type _BSet1 = struct {
	nt _uint
	t  uintptr
}

type _Ref1 = struct {
	__ccgo0 uint32
}

const _RTmp = 0

const _RCon = 1

const _RInt = 2

const _RType = 3

const _RSlot = 4

const _RCall = 5

const _RMem = 6

type _CmpI = int32

const _Cieq = 0

const _Cine = 1

const _Cisge = 2

const _Cisgt = 3

const _Cisle = 4

const _Cislt = 5

const _Ciuge = 6

const _Ciugt = 7

const _Ciule = 8

const _Ciult = 9

const _NCmpI = 10

type _CmpF = int32

const _Cfeq = 0

const _Cfge = 1

const _Cfgt = 2

const _Cfle = 3

const _Cflt = 4

const _Cfne = 5

const _Cfo = 6

const _Cfuo = 7

const _NCmpF = 8

const _NCmp = 18

type _O = int32

const _Oxxx = 0

const _Oadd = 1

const _Osub = 2

const _Oneg = 3

const _Odiv = 4

const _Orem = 5

const _Oudiv = 6

const _Ourem = 7

const _Omul = 8

const _Oand = 9

const _Oor = 10

const _Oxor = 11

const _Osar = 12

const _Oshr = 13

const _Oshl = 14

const _Oceqw = 15

const _Ocnew = 16

const _Ocsgew = 17

const _Ocsgtw = 18

const _Ocslew = 19

const _Ocsltw = 20

const _Ocugew = 21

const _Ocugtw = 22

const _Oculew = 23

const _Ocultw = 24

const _Oceql = 25

const _Ocnel = 26

const _Ocsgel = 27

const _Ocsgtl = 28

const _Ocslel = 29

const _Ocsltl = 30

const _Ocugel = 31

const _Ocugtl = 32

const _Oculel = 33

const _Ocultl = 34

const _Oceqs = 35

const _Ocges = 36

const _Ocgts = 37

const _Ocles = 38

const _Oclts = 39

const _Ocnes = 40

const _Ocos = 41

const _Ocuos = 42

const _Oceqd = 43

const _Ocged = 44

const _Ocgtd = 45

const _Ocled = 46

const _Ocltd = 47

const _Ocned = 48

const _Ocod = 49

const _Ocuod = 50

const _Ostoreb = 51

const _Ostoreh = 52

const _Ostorew = 53

const _Ostorel = 54

const _Ostores = 55

const _Ostored = 56

const _Oloadsb = 57

const _Oloadub = 58

const _Oloadsh = 59

const _Oloaduh = 60

const _Oloadsw = 61

const _Oloaduw = 62

const _Oload = 63

const _Oextsb = 64

const _Oextub = 65

const _Oextsh = 66

const _Oextuh = 67

const _Oextsw = 68

const _Oextuw = 69

const _Oexts = 70

const _Otruncd = 71

const _Ostosi = 72

const _Ostoui = 73

const _Odtosi = 74

const _Odtoui = 75

const _Oswtof = 76

const _Ouwtof = 77

const _Osltof = 78

const _Oultof = 79

const _Ocast = 80

const _Oalloc4 = 81

const _Oalloc8 = 82

const _Oalloc16 = 83

const _Ovaarg = 84

const _Ovastart = 85

const _Ocopy = 86

const _Odbgloc = 87

const _Onop = 88

const _Oaddr = 89

const _Oblit0 = 90

const _Oblit1 = 91

const _Oswap = 92

const _Osign = 93

const _Osalloc = 94

const _Oxidiv = 95

const _Oxdiv = 96

const _Oxcmp = 97

const _Oxtest = 98

const _Oacmp = 99

const _Oacmn = 100

const _Oafcmp = 101

const _Oreqz = 102

const _Ornez = 103

const _Opar = 104

const _Oparsb = 105

const _Oparub = 106

const _Oparsh = 107

const _Oparuh = 108

const _Oparc = 109

const _Opare = 110

const _Oarg = 111

const _Oargsb = 112

const _Oargub = 113

const _Oargsh = 114

const _Oarguh = 115

const _Oargc = 116

const _Oarge = 117

const _Oargv = 118

const _Ocall = 119

const _Oflagieq = 120

const _Oflagine = 121

const _Oflagisge = 122

const _Oflagisgt = 123

const _Oflagisle = 124

const _Oflagislt = 125

const _Oflagiuge = 126

const _Oflagiugt = 127

const _Oflagiule = 128

const _Oflagiult = 129

const _Oflagfeq = 130

const _Oflagfge = 131

const _Oflagfgt = 132

const _Oflagfle = 133

const _Oflagflt = 134

const _Oflagfne = 135

const _Oflagfo = 136

const _Oflagfuo = 137

const _NOp = 138

type _J = int32

const _Jxxx = 0

const _Jretw = 1

const _Jretl = 2

const _Jrets = 3

const _Jretd = 4

const _Jretsb = 5

const _Jretub = 6

const _Jretsh = 7

const _Jretuh = 8

const _Jretc = 9

const _Jret0 = 10

const _Jjmp = 11

const _Jjnz = 12

const _Jjfieq = 13

const _Jjfine = 14

const _Jjfisge = 15

const _Jjfisgt = 16

const _Jjfisle = 17

const _Jjfislt = 18

const _Jjfiuge = 19

const _Jjfiugt = 20

const _Jjfiule = 21

const _Jjfiult = 22

const _Jjffeq = 23

const _Jjffge = 24

const _Jjffgt = 25

const _Jjffle = 26

const _Jjfflt = 27

const _Jjffne = 28

const _Jjffo = 29

const _Jjffuo = 30

const _Jhlt = 31

const _NJmp = 32

const _Ocmpw = 15

const _Ocmpw1 = 24

const _Ocmpl = 25

const _Ocmpl1 = 34

const _Ocmps = 35

const _Ocmps1 = 42

const _Ocmpd = 43

const _Ocmpd1 = 50

const _Oalloc = 81

const _Oalloc1 = 83

const _Oflag = 120

const _Oflag1 = 137

const _NPubOp = 88

const _Jjf = 13

const _Jjf1 = 30

const _Kx = -1

const _Kw = 0

const _Kl = 1

const _Ks = 2

const _Kd = 3

type _Op1 = struct {
	name        uintptr
	argcls      [2][4]int16
	canfold     int32
	__ccgo_pad3 [4]byte
}

type _Ins1 = struct {
	__ccgo0 uint32
	to      _Ref
	arg     [2]_Ref
}

type _Phi1 = struct {
	to   _Ref
	arg  uintptr
	blk  uintptr
	narg _uint
	cls  int32
	link uintptr
}

type _Blk1 = struct {
	phi  uintptr
	ins  uintptr
	nins _uint
	jmp  struct {
		type1 int16
		arg   _Ref
	}
	s1           uintptr
	s2           uintptr
	link         uintptr
	id           _uint
	visit        _uint
	idom         uintptr
	dom          uintptr
	dlink        uintptr
	fron         uintptr
	nfron        _uint
	pred         uintptr
	npred        _uint
	in           [1]_BSet
	out          [1]_BSet
	gen          [1]_BSet
	nlive        [2]int32
	loop         int32
	name         [80]int8
	__ccgo_pad22 [4]byte
}

type _Use1 = struct {
	type1 int32
	bid   _uint
	u     struct {
		phi [0]uintptr
		ins uintptr
	}
}

type _Sym1 = struct {
	type1 int32
	id    _uint32_t
}

const _NoAlias = 0

const _MayAlias = 1

const _MustAlias = 2

type _Alias1 = struct {
	type1  int32
	base   int32
	offset _int64_t
	u      struct {
		loc [0]struct {
			sz int32
			m  _bits
		}
		sym         _Sym
		__ccgo_pad2 [8]byte
	}
	slot uintptr
}

type _Tmp1 = struct {
	name [80]int8
	def  uintptr
	use  uintptr
	ndef _uint
	nuse _uint
	bid  _uint
	cost _uint
	slot int32
	cls  int16
	hint struct {
		r int32
		w int32
		m _bits
	}
	phi   int32
	alias _Alias
	width int32
	visit int32
}

type _Con1 = struct {
	type1 int32
	sym   _Sym
	bits  struct {
		d [0]float64
		s [0]float32
		i _int64_t
	}
	flt         int8
	__ccgo_pad4 [7]byte
}

type _Addr = struct {
	offset _Con
	base   _Ref
	index  _Ref
	scale  int32
}

type _Lnk1 = struct {
	export int8
	thread int8
	align  int8
	sec    uintptr
	secf   uintptr
}

type _Fn1 = struct {
	start    uintptr
	tmp      uintptr
	con      uintptr
	mem      uintptr
	ntmp     int32
	ncon     int32
	nmem     int32
	nblk     _uint
	retty    int32
	retr     _Ref
	rpo      uintptr
	reg      _bits
	slot     int32
	vararg   int8
	dynalloc int8
	name     [80]int8
	lnk      _Lnk
}

type _Typ1 = struct {
	name    [80]int8
	isdark  int8
	isunion int8
	align   int32
	size    _uint64_t
	nunion  _uint
	fields  uintptr
}

type _Dat1 = struct {
	type1 int32
	name  uintptr
	lnk   uintptr
	u     struct {
		fltd [0]float64
		flts [0]float32
		str  [0]uintptr
		ref  [0]struct {
			name uintptr
			off  _int64_t
		}
		num         _int64_t
		__ccgo_pad5 [8]byte
	}
	isref       int8
	isstr       int8
	__ccgo_pad6 [6]byte
}

type _Pool = int32

const _PHeap = 0

const _PFn = 1

const __ISupper = 256

const __ISlower = 512

const __ISalpha = 1024

const __ISdigit = 2048

const __ISxdigit = 4096

const __ISspace = 8192

const __ISprint = 16384

const __ISgraph = 32768

const __ISblank = 1

const __IScntrl = 2

const __ISpunct = 4

const __ISalnum = 8

type _option = struct {
	name        uintptr
	has_arg     int32
	flag        uintptr
	val         int32
	__ccgo_pad4 [4]byte
}

func s_data(tls *libc.TLS, qbe *QBE, d uintptr) {
	if qbe.s_dbg != 0 {
		return
	}
	x_emitdat(tls, qbe, d, qbe.s_outf)
	if (*_Dat)(unsafe.Pointer(d)).type1 == int32(_DEnd) {
		libc.Xfputs(tls, __ccgo_ts, qbe.s_outf)
		x_freeall(tls, qbe)
	}
}

func s_func(tls *libc.TLS, qbe *QBE, fn uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var n _uint
	_ = n
	if qbe.s_dbg != 0 {
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+17, libc.VaList(bp+8, fn+78))
	}
	if qbe.x_debug[int32('P')] != 0 {
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+39, 0)
		x_printfn(tls, qbe, fn, libc.Xstderr)
	}
	(*(*func(*libc.TLS, *QBE, uintptr))(unsafe.Pointer(&struct{ uintptr }{qbe.x_T.abi0})))(tls, qbe, fn)
	x_fillrpo(tls, qbe, fn)
	x_fillpreds(tls, qbe, fn)
	x_filluse(tls, qbe, fn)
	x_promote(tls, qbe, fn)
	x_filluse(tls, qbe, fn)
	x_ssa(tls, qbe, fn)
	x_filluse(tls, qbe, fn)
	x_ssacheck(tls, qbe, fn)
	x_fillalias(tls, qbe, fn)
	x_loadopt(tls, qbe, fn)
	x_filluse(tls, qbe, fn)
	x_fillalias(tls, qbe, fn)
	x_coalesce(tls, qbe, fn)
	x_filluse(tls, qbe, fn)
	x_ssacheck(tls, qbe, fn)
	x_copy(tls, qbe, fn)
	x_filluse(tls, qbe, fn)
	x_fold(tls, qbe, fn)
	(*(*func(*libc.TLS, *QBE, uintptr))(unsafe.Pointer(&struct{ uintptr }{qbe.x_T.abi1})))(tls, qbe, fn)
	x_simpl(tls, qbe, fn)
	x_fillpreds(tls, qbe, fn)
	x_filluse(tls, qbe, fn)
	(*(*func(*libc.TLS, *QBE, uintptr))(unsafe.Pointer(&struct{ uintptr }{qbe.x_T.isel})))(tls, qbe, fn)
	x_fillrpo(tls, qbe, fn)
	x_filllive(tls, qbe, fn)
	x_fillloop(tls, qbe, fn)
	x_fillcost(tls, qbe, fn)
	x_spill(tls, qbe, fn)
	x_rega(tls, qbe, fn)
	x_fillrpo(tls, qbe, fn)
	x_simpljmp(tls, qbe, fn)
	x_fillpreds(tls, qbe, fn)
	x_fillrpo(tls, qbe, fn)
	if !(*(*uintptr)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).rpo)) == (*_Fn)(unsafe.Pointer(fn)).start) {
		libc.X__assert_fail(tls, __ccgo_ts+58, __ccgo_ts+82, uint32(98), uintptr(unsafe.Pointer(&qbe.s___func__)))
	}
	n = uint32(0)
	for {
		if n == (*_Fn)(unsafe.Pointer(fn)).nblk-uint32(1) {
			(*_Blk)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).rpo + uintptr(n)*8)))).link = uintptr(0)
			break
		} else {
			(*_Blk)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).rpo + uintptr(n)*8)))).link = *(*uintptr)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).rpo + uintptr(n+uint32(1))*8))
		}
		goto _2
	_2:
		n++
	}
	if !(qbe.s_dbg != 0) {
		(*(*func(*libc.TLS, *QBE, uintptr, uintptr))(unsafe.Pointer(&struct{ uintptr }{qbe.x_T.emitfn})))(tls, qbe, fn, qbe.s_outf)
		libc.Xfprintf(tls, qbe.s_outf, __ccgo_ts+89, libc.VaList(bp+8, fn+78))
	} else {
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+113, 0)
	}
	x_freeall(tls, qbe)
}

func s_dbgfile(tls *libc.TLS, qbe *QBE, fn uintptr) {
	x_emitdbgfile(tls, qbe, fn, qbe.s_outf)
}

func x_main(tls *libc.TLS, qbe *QBE, argc int32, argv uintptr, outfn uintptr, target uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var c, i int32
	var f, hf, inf, sep, t uintptr
	_, _, _, _, _, _, _ = c, f, hf, i, inf, sep, t
	qbe.x_T = qbe.x_T_amd64_sysv
	qbe.s_outf = libc.Xstdout
	if outfn != 0 {
		qbe.s_outf = libc.Xfopen(tls, outfn, __ccgo_ts+115)
		if !(qbe.s_outf != 0) {
			libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+117, libc.VaList(bp+8, outfn))
			return int32(1)
		}
	}
	if target != 0 {
		t = uintptr(unsafe.Pointer(&qbe.s_tlist))
		for {
			if !(*(*uintptr)(unsafe.Pointer(t)) != 0) {
				libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+142, libc.VaList(bp+8, target))
				return int32(1)
			}
			if libc.Xstrcmp(tls, target, *(*uintptr)(unsafe.Pointer(t))) == 0 {
				qbe.x_T = *(*_Target)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(t))))
				break
			}
			goto _1
		_1:
			t += 8
		}
	}
	if argv != 0 {
		i = 0
		for {
			f = *(*uintptr)(unsafe.Pointer(argv + uintptr(i)*8))
			if !(f != 0) {
				break
			}
			i++
			inf = libc.Xfopen(tls, f, __ccgo_ts+163)
			if !(inf != 0) {
				libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+165, libc.VaList(bp+8, f))
				return int32(1)
			}
			x_parse(tls, qbe, inf, f, __ccgo_fp(s_dbgfile), __ccgo_fp(s_data), __ccgo_fp(s_func))
			libc.Xfclose(tls, inf)
			goto _2
		_2:
		}
	}
	(*(*func(*libc.TLS, *QBE, uintptr))(unsafe.Pointer(&struct{ uintptr }{qbe.x_T.emitfin})))(tls, qbe, qbe.s_outf)
	return 0
}

const m___INT_MAX__ = 2147483647

type _va_list = uintptr

type _Vec = struct {
	mag  _ulong
	pool _Pool
	esz  _size_t
	cap1 _ulong
}

type _Bucket = struct {
	nstr _uint
	str  uintptr
}

type _Vec1 = struct {
	mag  _ulong
	pool _Pool
	esz  _size_t
	cap1 _ulong
}

type _Bucket1 = struct {
	nstr _uint
	str  uintptr
}

const _VMin = 2

const _VMag = 212581022

const _NPtr = 256

const _IBits = 12

const _IMask = 4095

func x_hash(tls *libc.TLS, qbe *QBE, s uintptr) (r _uint32_t) {
	var h _uint32_t
	_ = h
	h = uint32(0)
	for {
		if !(*(*int8)(unsafe.Pointer(s)) != 0) {
			break
		}
		h = uint32(*(*int8)(unsafe.Pointer(s))) + uint32(17)*h
		goto _1
	_1:
		s++
	}
	return h
}

func x_die_(tls *libc.TLS, qbe *QBE, file uintptr, s uintptr, va uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var ap _va_list
	_ = ap
	libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+189, libc.VaList(bp+8, file))
	ap = va
	libc.Xvfprintf(tls, libc.Xstderr, s, ap)
	_ = ap
	libc.Xfputc(tls, int32('\n'), libc.Xstderr)
	libc.Xabort(tls)
}

func x_emalloc(tls *libc.TLS, qbe *QBE, n _size_t) (r uintptr) {
	var p uintptr
	_ = p
	p = libc.Xcalloc(tls, uint64(1), n)
	if !(p != 0) {
		x_die_(tls, qbe, __ccgo_ts+201, __ccgo_ts+208, 0)
	}
	return p
}

func x_alloc(tls *libc.TLS, qbe *QBE, n _size_t) (r uintptr) {
	var pp, v1 uintptr
	var v2 int32
	_, _, _ = pp, v1, v2
	if n == uint64(0) {
		return uintptr(0)
	}
	if qbe.s_nptr >= int32(_NPtr) {
		pp = x_emalloc(tls, qbe, uint64(_NPtr)*libc.Uint64FromInt64(8))
		*(*uintptr)(unsafe.Pointer(pp)) = qbe.s_pool
		qbe.s_pool = pp
		qbe.s_nptr = int32(1)
	}
	v1 = x_emalloc(tls, qbe, n)
	v2 = qbe.s_nptr
	qbe.s_nptr++
	*(*uintptr)(unsafe.Pointer(qbe.s_pool + uintptr(v2)*8)) = v1
	return v1
}

func x_freeall(tls *libc.TLS, qbe *QBE) {
	var pp uintptr
	_ = pp
	for {
		pp = qbe.s_pool + 1*8
		for {
			if !(pp < qbe.s_pool+uintptr(qbe.s_nptr)*8) {
				break
			}
			libc.Xfree(tls, *(*uintptr)(unsafe.Pointer(pp)))
			goto _2
		_2:
			pp += 8
		}
		pp = *(*uintptr)(unsafe.Pointer(qbe.s_pool))
		if !(pp != 0) {
			break
		}
		libc.Xfree(tls, qbe.s_pool)
		qbe.s_pool = pp
		qbe.s_nptr = int32(_NPtr)
		goto _1
	_1:
	}
	qbe.s_nptr = int32(1)
}

func x_vnew(tls *libc.TLS, qbe *QBE, len1 _ulong, esz _size_t, pool _Pool) (r uintptr) {
	var cap1 _ulong
	var f, v, v2 uintptr
	_, _, _, _ = cap1, f, v, v2
	cap1 = uint64(_VMin)
	for {
		if !(cap1 < len1) {
			break
		}
		goto _1
	_1:
		cap1 *= uint64(2)
	}
	if int32(pool) == int32(_PHeap) {
		v2 = __ccgo_fp(x_emalloc)
	} else {
		v2 = __ccgo_fp(x_alloc)
	}
	f = v2
	v = (*(*func(*libc.TLS, *QBE, _size_t) uintptr)(unsafe.Pointer(&struct{ uintptr }{f})))(tls, qbe, cap1*esz+uint64(32))
	(*_Vec)(unsafe.Pointer(v)).mag = uint64(_VMag)
	(*_Vec)(unsafe.Pointer(v)).cap1 = cap1
	(*_Vec)(unsafe.Pointer(v)).esz = esz
	(*_Vec)(unsafe.Pointer(v)).pool = pool
	return v + uintptr(1)*32
}

func x_vfree(tls *libc.TLS, qbe *QBE, p uintptr) {
	var v uintptr
	_ = v
	v = p - uintptr(1)*32
	if !((*_Vec)(unsafe.Pointer(v)).mag == uint64(_VMag)) {
		libc.X__assert_fail(tls, __ccgo_ts+231, __ccgo_ts+201, uint32(134), uintptr(unsafe.Pointer(&qbe.s___func__1)))
	}
	if (*_Vec)(unsafe.Pointer(v)).pool == int32(_PHeap) {
		(*_Vec)(unsafe.Pointer(v)).mag = uint64(0)
		libc.Xfree(tls, v)
	}
}

func x_vgrow(tls *libc.TLS, qbe *QBE, vp uintptr, len1 _ulong) {
	var v, v1 uintptr
	_, _ = v, v1
	v = *(*uintptr)(unsafe.Pointer(vp)) - uintptr(1)*32
	if !(v+uintptr(1)*32 != 0 && (*_Vec)(unsafe.Pointer(v)).mag == uint64(_VMag)) {
		libc.X__assert_fail(tls, __ccgo_ts+246, __ccgo_ts+201, uint32(148), uintptr(unsafe.Pointer(&qbe.s___func__2)))
	}
	if (*_Vec)(unsafe.Pointer(v)).cap1 >= len1 {
		return
	}
	v1 = x_vnew(tls, qbe, len1, (*_Vec)(unsafe.Pointer(v)).esz, (*_Vec)(unsafe.Pointer(v)).pool)
	libc.Xmemcpy(tls, v1, v+uintptr(1)*32, (*_Vec)(unsafe.Pointer(v)).cap1*(*_Vec)(unsafe.Pointer(v)).esz)
	x_vfree(tls, qbe, v+uintptr(1)*32)
	*(*uintptr)(unsafe.Pointer(vp)) = v1
}

func x_strf(tls *libc.TLS, qbe *QBE, str uintptr, s uintptr, va uintptr) {
	var ap _va_list
	_ = ap
	ap = va
	libc.X__builtin_vsnprintf(tls, str, uint64(_NString), s, ap)
	_ = ap
}

func x_intern(tls *libc.TLS, qbe *QBE, s uintptr) (r _uint32_t) {
	var b uintptr
	var h _uint32_t
	var i, n _uint
	_, _, _, _ = b, h, i, n
	h = x_hash(tls, qbe, s) & uint32(_IMask)
	b = uintptr(unsafe.Pointer(&qbe.s_itbl)) + uintptr(h)*16
	n = (*_Bucket)(unsafe.Pointer(b)).nstr
	i = uint32(0)
	for {
		if !(i < n) {
			break
		}
		if libc.Xstrcmp(tls, s, *(*uintptr)(unsafe.Pointer((*_Bucket)(unsafe.Pointer(b)).str + uintptr(i)*8))) == 0 {
			return h + i<<int32(_IBits)
		}
		goto _1
	_1:
		i++
	}
	if n == uint32(libc.Int32FromInt32(1)<<(libc.Int32FromInt32(32)-int32(_IBits))) {
		x_die_(tls, qbe, __ccgo_ts+201, __ccgo_ts+268, 0)
	}
	if n == uint32(0) {
		(*_Bucket)(unsafe.Pointer(b)).str = x_vnew(tls, qbe, uint64(1), uint64(8), int32(_PHeap))
	} else {
		if n&(n-uint32(1)) == uint32(0) {
			x_vgrow(tls, qbe, b+8, uint64(n+n))
		}
	}
	*(*uintptr)(unsafe.Pointer((*_Bucket)(unsafe.Pointer(b)).str + uintptr(n)*8)) = x_emalloc(tls, qbe, libc.Xstrlen(tls, s)+uint64(1))
	(*_Bucket)(unsafe.Pointer(b)).nstr = n + uint32(1)
	libc.Xstrcpy(tls, *(*uintptr)(unsafe.Pointer((*_Bucket)(unsafe.Pointer(b)).str + uintptr(n)*8)), s)
	return h + n<<int32(_IBits)
}

func x_str(tls *libc.TLS, qbe *QBE, id _uint32_t) (r uintptr) {
	if !(id>>int32(_IBits) < qbe.s_itbl[id&uint32(_IMask)].nstr) {
		libc.X__assert_fail(tls, __ccgo_ts+293, __ccgo_ts+201, uint32(198), uintptr(unsafe.Pointer(&qbe.s___func__3)))
	}
	return *(*uintptr)(unsafe.Pointer(qbe.s_itbl[id&uint32(_IMask)].str + uintptr(id>>int32(_IBits))*8))
}

func x_isreg(tls *libc.TLS, qbe *QBE, _r _Ref) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var v1, v2, v3 _Ref
	var v4, v6 int32
	_, _, _, _, _ = v1, v2, v3, v4, v6
	v1 = *(*_Ref)(unsafe.Pointer(bp))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	return libc.BoolInt32(v6 == int32(_RTmp) && int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)) < int32(_Tmp0))
}

func x_iscmp(tls *libc.TLS, qbe *QBE, op int32, pk uintptr, pc uintptr) (r int32) {
	if int32(_Ocmpw) <= op && op <= int32(_Ocmpw1) {
		*(*int32)(unsafe.Pointer(pc)) = op - int32(_Ocmpw)
		*(*int32)(unsafe.Pointer(pk)) = int32(_Kw)
	} else {
		if int32(_Ocmpl) <= op && op <= int32(_Ocmpl1) {
			*(*int32)(unsafe.Pointer(pc)) = op - int32(_Ocmpl)
			*(*int32)(unsafe.Pointer(pk)) = int32(_Kl)
		} else {
			if int32(_Ocmps) <= op && op <= int32(_Ocmps1) {
				*(*int32)(unsafe.Pointer(pc)) = int32(_NCmpI) + op - int32(_Ocmps)
				*(*int32)(unsafe.Pointer(pk)) = int32(_Ks)
			} else {
				if int32(_Ocmpd) <= op && op <= int32(_Ocmpd1) {
					*(*int32)(unsafe.Pointer(pc)) = int32(_NCmpI) + op - int32(_Ocmpd)
					*(*int32)(unsafe.Pointer(pk)) = int32(_Kd)
				} else {
					return 0
				}
			}
		}
	}
	return int32(1)
}

func x_argcls(tls *libc.TLS, qbe *QBE, i uintptr, n int32) (r int32) {
	return int32(*(*int16)(unsafe.Pointer(uintptr(unsafe.Pointer(&qbe.x_optab)) + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))*32 + 8 + uintptr(n)*8 + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)))*2)))
}

func x_emit(tls *libc.TLS, qbe *QBE, op int32, k int32, to _Ref, arg0 _Ref, arg1 _Ref) {
	var v1 uintptr
	_ = v1
	if qbe.x_curi == uintptr(unsafe.Pointer(&qbe.x_insb)) {
		x_die_(tls, qbe, __ccgo_ts+201, __ccgo_ts+325, 0)
	}
	qbe.x_curi -= 16
	v1 = qbe.x_curi
	*(*_Ins)(unsafe.Pointer(v1)) = _Ins{
		__ccgo0: uint32(uint32(op))&0x3fffffff<<0 | uint32(uint32(k))&0x3<<30,
		to:      to,
		arg: [2]_Ref{
			0: arg0,
			1: arg1,
		},
	}
}

func x_emiti(tls *libc.TLS, qbe *QBE, _i _Ins) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ins)(unsafe.Pointer(bp)) = _i
	x_emit(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0x3fffffff>>0)), int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xc0000000>>30)), (*(*_Ins)(unsafe.Pointer(bp))).to, *(*_Ref)(unsafe.Pointer(bp + 8)), *(*_Ref)(unsafe.Pointer(bp + 8 + 1*4)))
}

func x_idup(tls *libc.TLS, qbe *QBE, pd uintptr, s uintptr, n _ulong) {
	*(*uintptr)(unsafe.Pointer(pd)) = x_alloc(tls, qbe, n*uint64(16))
	if n != 0 {
		libc.Xmemcpy(tls, *(*uintptr)(unsafe.Pointer(pd)), s, n*uint64(16))
	}
}

func x_icpy(tls *libc.TLS, qbe *QBE, d uintptr, s uintptr, n _ulong) (r uintptr) {
	if n != 0 {
		libc.Xmemcpy(tls, d, s, n*uint64(16))
	}
	return d + uintptr(n)*16
}

func x_cmpneg(tls *libc.TLS, qbe *QBE, c int32) (r int32) {
	if !(0 <= c && c < int32(_NCmp)) {
		libc.X__assert_fail(tls, __ccgo_ts+353, __ccgo_ts+201, uint32(296), uintptr(unsafe.Pointer(&qbe.s___func__4)))
	}
	return *(*int32)(unsafe.Pointer(uintptr(unsafe.Pointer(&qbe.s_cmptab)) + uintptr(c)*8))
}

func x_cmpop(tls *libc.TLS, qbe *QBE, c int32) (r int32) {
	if !(0 <= c && c < int32(_NCmp)) {
		libc.X__assert_fail(tls, __ccgo_ts+353, __ccgo_ts+201, uint32(303), uintptr(unsafe.Pointer(&qbe.s___func__5)))
	}
	return *(*int32)(unsafe.Pointer(uintptr(unsafe.Pointer(&qbe.s_cmptab)) + uintptr(c)*8 + 1*4))
}

func x_clsmerge(tls *libc.TLS, qbe *QBE, pk uintptr, k int16) (r int32) {
	var k1 int16
	_ = k1
	k1 = *(*int16)(unsafe.Pointer(pk))
	if int32(int32(k1)) == int32(_Kx) {
		*(*int16)(unsafe.Pointer(pk)) = k
		return 0
	}
	if int32(int32(k1)) == int32(_Kw) && int32(int32(k)) == int32(_Kl) || int32(int32(k1)) == int32(_Kl) && int32(int32(k)) == int32(_Kw) {
		*(*int16)(unsafe.Pointer(pk)) = int16(_Kw)
		return 0
	}
	return libc.BoolInt32(int32(int32(k1)) != int32(int32(k)))
}

func x_phicls(tls *libc.TLS, qbe *QBE, t int32, tmp uintptr) (r int32) {
	var t1 int32
	_ = t1
	t1 = (*(*_Tmp)(unsafe.Pointer(tmp + uintptr(t)*192))).phi
	if !(t1 != 0) {
		return t
	}
	t1 = x_phicls(tls, qbe, t1, tmp)
	(*(*_Tmp)(unsafe.Pointer(tmp + uintptr(t)*192))).phi = t1
	return t1
}

func x_newtmp(tls *libc.TLS, qbe *QBE, prfx uintptr, k int32, fn uintptr) (r _Ref) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var t, v1, v3 int32
	var v2 uintptr
	_, _, _, _ = t, v1, v2, v3
	v2 = fn + 32
	v1 = *(*int32)(unsafe.Pointer(v2))
	*(*int32)(unsafe.Pointer(v2))++
	t = v1
	x_vgrow(tls, qbe, fn+8, uint64((*_Fn)(unsafe.Pointer(fn)).ntmp))
	libc.Xmemset(tls, (*_Fn)(unsafe.Pointer(fn)).tmp+uintptr(t)*192, 0, uint64(192))
	if prfx != 0 {
		qbe.s_n++
		v3 = qbe.s_n
		x_strf(tls, qbe, (*_Fn)(unsafe.Pointer(fn)).tmp+uintptr(t)*192, __ccgo_ts+372, libc.VaList(bp+8, prfx, v3))
	}
	(*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(t)*192))).cls = int16(int16(k))
	(*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(t)*192))).slot = -int32(1)
	(*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(t)*192))).nuse = uint32(+libc.Int32FromInt32(1))
	(*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(t)*192))).ndef = uint32(+libc.Int32FromInt32(1))
	return _Ref{
		__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(uint32(t))&0x1fffffff<<3,
	}
}

func x_chuse(tls *libc.TLS, qbe *QBE, _r _Ref, du int32, fn uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var v1, v2, v3 _Ref
	var v4, v6 int32
	_, _, _, _, _ = v1, v2, v3, v4, v6
	v1 = *(*_Ref)(unsafe.Pointer(bp))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	if v6 == int32(_RTmp) {
		(*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*192))).nuse += uint32(uint32(du))
	}
}

func x_symeq(tls *libc.TLS, qbe *QBE, s0 _Sym, s1 _Sym) (r int32) {
	return libc.BoolInt32(s0.type1 == s1.type1 && s0.id == s1.id)
}

func x_newcon(tls *libc.TLS, qbe *QBE, c0 uintptr, fn uintptr) (r _Ref) {
	var c1, v3 uintptr
	var i, v2 int32
	_, _, _, _ = c1, i, v2, v3
	i = int32(1)
	for {
		if !(i < (*_Fn)(unsafe.Pointer(fn)).ncon) {
			break
		}
		c1 = (*_Fn)(unsafe.Pointer(fn)).con + uintptr(i)*32
		if (*_Con)(unsafe.Pointer(c0)).type1 == (*_Con)(unsafe.Pointer(c1)).type1 && x_symeq(tls, qbe, (*_Con)(unsafe.Pointer(c0)).sym, (*_Con)(unsafe.Pointer(c1)).sym) != 0 && *(*_int64_t)(unsafe.Pointer(c0 + 16)) == *(*_int64_t)(unsafe.Pointer(c1 + 16)) {
			return _Ref{
				__ccgo0: uint32(_RCon)&0x7<<0 | uint32(uint32(i))&0x1fffffff<<3,
			}
		}
		goto _1
	_1:
		i++
	}
	v3 = fn + 36
	*(*int32)(unsafe.Pointer(v3))++
	v2 = *(*int32)(unsafe.Pointer(v3))
	x_vgrow(tls, qbe, fn+16, uint64(v2))
	*(*_Con)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).con + uintptr(i)*32)) = *(*_Con)(unsafe.Pointer(c0))
	return _Ref{
		__ccgo0: uint32(_RCon)&0x7<<0 | uint32(uint32(i))&0x1fffffff<<3,
	}
}

func x_getcon(tls *libc.TLS, qbe *QBE, val _int64_t, fn uintptr) (r _Ref) {
	var c, v2 int32
	var v3 uintptr
	_, _, _ = c, v2, v3
	c = int32(1)
	for {
		if !(c < (*_Fn)(unsafe.Pointer(fn)).ncon) {
			break
		}
		if (*(*_Con)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).con + uintptr(c)*32))).type1 == int32(_CBits) && *(*_int64_t)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).con + uintptr(c)*32 + 16)) == val {
			return _Ref{
				__ccgo0: uint32(_RCon)&0x7<<0 | uint32(uint32(c))&0x1fffffff<<3,
			}
		}
		goto _1
	_1:
		c++
	}
	v3 = fn + 36
	*(*int32)(unsafe.Pointer(v3))++
	v2 = *(*int32)(unsafe.Pointer(v3))
	x_vgrow(tls, qbe, fn+16, uint64(v2))
	*(*_Con)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).con + uintptr(c)*32)) = _Con{
		type1: int32(_CBits),
		bits: *(*struct {
			d [0]float64
			s [0]float32
			i _int64_t
		})(unsafe.Pointer(&struct{ f _int64_t }{f: val})),
	}
	return _Ref{
		__ccgo0: uint32(_RCon)&0x7<<0 | uint32(uint32(c))&0x1fffffff<<3,
	}
}

func x_addcon(tls *libc.TLS, qbe *QBE, c0 uintptr, c1 uintptr) (r int32) {
	if (*_Con)(unsafe.Pointer(c0)).type1 == int32(_CUndef) {
		*(*_Con)(unsafe.Pointer(c0)) = *(*_Con)(unsafe.Pointer(c1))
	} else {
		if (*_Con)(unsafe.Pointer(c1)).type1 == int32(_CAddr) {
			if (*_Con)(unsafe.Pointer(c0)).type1 == int32(_CAddr) {
				return 0
			}
			(*_Con)(unsafe.Pointer(c0)).type1 = int32(_CAddr)
			(*_Con)(unsafe.Pointer(c0)).sym = (*_Con)(unsafe.Pointer(c1)).sym
		}
		*(*_int64_t)(unsafe.Pointer(c0 + 16)) += *(*_int64_t)(unsafe.Pointer(c1 + 16))
	}
	return int32(1)
}

func x_salloc(tls *libc.TLS, qbe *QBE, _rt _Ref, _rs _Ref, fn uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	*(*_Ref)(unsafe.Pointer(bp)) = _rt
	*(*_Ref)(unsafe.Pointer(bp + 4)) = _rs
	var r0, r1, v1, v2, v3 _Ref
	var sz _int64_t
	var v4, v6 int32
	_, _, _, _, _, _, _, _ = r0, r1, sz, v1, v2, v3, v4, v6
	/* we need to make sure
	 * the stack remains aligned
	 * (rsp = 0) mod 16
	 */
	(*_Fn)(unsafe.Pointer(fn)).dynalloc = int8(1)
	v1 = *(*_Ref)(unsafe.Pointer(bp + 4))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	if v6 == int32(_RCon) {
		sz = *(*_int64_t)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 4 + 0))&0xfffffff8>>3)))*32 + 16))
		if sz < 0 || sz >= int64(libc.Int32FromInt32(m___INT_MAX__)-libc.Int32FromInt32(15)) {
			x_err(tls, qbe, __ccgo_ts+378, libc.VaList(bp+16, sz))
		}
		sz = (sz + int64(15)) & int64(-int32(16))
		x_emit(tls, qbe, int32(_Osalloc), int32(_Kl), *(*_Ref)(unsafe.Pointer(bp)), x_getcon(tls, qbe, sz, fn), _Ref{})
	} else {
		/* r0 = (r + 15) & -16 */
		r0 = x_newtmp(tls, qbe, __ccgo_ts+401, int32(_Kl), fn)
		r1 = x_newtmp(tls, qbe, __ccgo_ts+401, int32(_Kl), fn)
		x_emit(tls, qbe, int32(_Osalloc), int32(_Kl), *(*_Ref)(unsafe.Pointer(bp)), r0, _Ref{})
		x_emit(tls, qbe, int32(_Oand), int32(_Kl), r0, r1, x_getcon(tls, qbe, int64(-int32(16)), fn))
		x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r1, *(*_Ref)(unsafe.Pointer(bp + 4)), x_getcon(tls, qbe, int64(15), fn))
		if (*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 4 + 0))&0xfffffff8>>3)))*192))).slot != -int32(1) {
			x_err(tls, qbe, __ccgo_ts+406, libc.VaList(bp+16, (*_Fn)(unsafe.Pointer(fn)).tmp+uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 4 + 0))&0xfffffff8>>3)))*192, (*_Fn)(unsafe.Pointer(fn)).tmp+uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*192))
		}
	}
}

func x_bsinit(tls *libc.TLS, qbe *QBE, bs uintptr, n _uint) {
	n = (n + uint32(_NBit) - uint32(1)) / uint32(_NBit)
	(*_BSet)(unsafe.Pointer(bs)).nt = n
	(*_BSet)(unsafe.Pointer(bs)).t = x_alloc(tls, qbe, uint64(uint64(n))*uint64(8))
}

type _make_sure_NBit_is_64 = [1]int8

func s_popcnt(tls *libc.TLS, qbe *QBE, b _bits) (r _uint) {
	b = b&uint64(0x5555555555555555) + b>>libc.Int32FromInt32(1)&uint64(0x5555555555555555)
	b = b&uint64(0x3333333333333333) + b>>libc.Int32FromInt32(2)&uint64(0x3333333333333333)
	b = b&uint64(0x0f0f0f0f0f0f0f0f) + b>>libc.Int32FromInt32(4)&uint64(0x0f0f0f0f0f0f0f0f)
	b += b >> libc.Int32FromInt32(8)
	b += b >> libc.Int32FromInt32(16)
	b += b >> libc.Int32FromInt32(32)
	return uint32(b & uint64(0xff))
}

func s_firstbit(tls *libc.TLS, qbe *QBE, b _bits) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var n int32
	_ = n
	n = 0
	if !(b&libc.Uint64FromUint32(0xffffffff) != 0) {
		n += int32(32)
		b >>= uint64(32)
	}
	if !(b&libc.Uint64FromInt32(0xffff) != 0) {
		n += int32(16)
		b >>= uint64(16)
	}
	if !(b&libc.Uint64FromInt32(0xff) != 0) {
		n += int32(8)
		b >>= uint64(8)
	}
	if !(b&libc.Uint64FromInt32(0xf) != 0) {
		n += int32(4)
		b >>= uint64(4)
	}
	*(*[16]int8)(unsafe.Pointer(bp)) = [16]int8{
		0:  int8(4),
		2:  int8(1),
		4:  int8(2),
		6:  int8(1),
		8:  int8(3),
		10: int8(1),
		12: int8(2),
		14: int8(1),
	}
	n += int32(*(*int8)(unsafe.Pointer(bp + uintptr(b&uint64(0xf)))))
	return n
}

func x_bscount(tls *libc.TLS, qbe *QBE, bs uintptr) (r _uint) {
	var i, n _uint
	_, _ = i, n
	n = uint32(0)
	i = uint32(0)
	for {
		if !(i < (*_BSet)(unsafe.Pointer(bs)).nt) {
			break
		}
		n += s_popcnt(tls, qbe, *(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(bs)).t + uintptr(i)*8)))
		goto _1
	_1:
		i++
	}
	return n
}

func s_bsmax(tls *libc.TLS, qbe *QBE, bs uintptr) (r _uint) {
	return (*_BSet)(unsafe.Pointer(bs)).nt * uint32(_NBit)
}

func x_bsset(tls *libc.TLS, qbe *QBE, bs uintptr, elt _uint) {
	if !(elt < s_bsmax(tls, qbe, bs)) {
		libc.X__assert_fail(tls, __ccgo_ts+444, __ccgo_ts+201, uint32(514), uintptr(unsafe.Pointer(&qbe.s___func__6)))
	}
	*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(bs)).t + uintptr(elt/uint32(_NBit))*8)) |= libc.Uint64FromInt32(1) << (elt % uint32(_NBit))
}

func x_bsclr(tls *libc.TLS, qbe *QBE, bs uintptr, elt _uint) {
	if !(elt < s_bsmax(tls, qbe, bs)) {
		libc.X__assert_fail(tls, __ccgo_ts+444, __ccgo_ts+201, uint32(521), uintptr(unsafe.Pointer(&qbe.s___func__7)))
	}
	*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(bs)).t + uintptr(elt/uint32(_NBit))*8)) &= ^(libc.Uint64FromInt32(1) << (elt % uint32(_NBit)))
}

func x_bscopy(tls *libc.TLS, qbe *QBE, a uintptr, b uintptr) {
	var i _uint
	_ = i
	if !((*_BSet)(unsafe.Pointer(a)).nt == (*_BSet)(unsafe.Pointer(b)).nt) {
		libc.X__assert_fail(tls, __ccgo_ts+460, __ccgo_ts+201, uint32(536), uintptr(unsafe.Pointer(&qbe.s___func__8)))
	}
	i = uint32(0)
	for {
		if !(i < (*_BSet)(unsafe.Pointer(a)).nt) {
			break
		}
		*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(a)).t + uintptr(i)*8)) = *(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(b)).t + uintptr(i)*8))
		goto _2
	_2:
		i++
	}
}

func x_bsunion(tls *libc.TLS, qbe *QBE, a uintptr, b uintptr) {
	var i _uint
	_ = i
	if !((*_BSet)(unsafe.Pointer(a)).nt == (*_BSet)(unsafe.Pointer(b)).nt) {
		libc.X__assert_fail(tls, __ccgo_ts+460, __ccgo_ts+201, uint32(537), uintptr(unsafe.Pointer(&qbe.s___func__9)))
	}
	i = uint32(0)
	for {
		if !(i < (*_BSet)(unsafe.Pointer(a)).nt) {
			break
		}
		*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(a)).t + uintptr(i)*8)) |= *(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(b)).t + uintptr(i)*8))
		goto _2
	_2:
		i++
	}
}

func x_bsinter(tls *libc.TLS, qbe *QBE, a uintptr, b uintptr) {
	var i _uint
	_ = i
	if !((*_BSet)(unsafe.Pointer(a)).nt == (*_BSet)(unsafe.Pointer(b)).nt) {
		libc.X__assert_fail(tls, __ccgo_ts+460, __ccgo_ts+201, uint32(538), uintptr(unsafe.Pointer(&qbe.s___func__10)))
	}
	i = uint32(0)
	for {
		if !(i < (*_BSet)(unsafe.Pointer(a)).nt) {
			break
		}
		*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(a)).t + uintptr(i)*8)) &= *(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(b)).t + uintptr(i)*8))
		goto _2
	_2:
		i++
	}
}

func x_bsdiff(tls *libc.TLS, qbe *QBE, a uintptr, b uintptr) {
	var i _uint
	_ = i
	if !((*_BSet)(unsafe.Pointer(a)).nt == (*_BSet)(unsafe.Pointer(b)).nt) {
		libc.X__assert_fail(tls, __ccgo_ts+460, __ccgo_ts+201, uint32(539), uintptr(unsafe.Pointer(&qbe.s___func__11)))
	}
	i = uint32(0)
	for {
		if !(i < (*_BSet)(unsafe.Pointer(a)).nt) {
			break
		}
		*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(a)).t + uintptr(i)*8)) &= ^*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(b)).t + uintptr(i)*8))
		goto _2
	_2:
		i++
	}
}

func x_bsequal(tls *libc.TLS, qbe *QBE, a uintptr, b uintptr) (r int32) {
	var i _uint
	_ = i
	if !((*_BSet)(unsafe.Pointer(a)).nt == (*_BSet)(unsafe.Pointer(b)).nt) {
		libc.X__assert_fail(tls, __ccgo_ts+460, __ccgo_ts+201, uint32(546), uintptr(unsafe.Pointer(&qbe.s___func__12)))
	}
	i = uint32(0)
	for {
		if !(i < (*_BSet)(unsafe.Pointer(a)).nt) {
			break
		}
		if *(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(a)).t + uintptr(i)*8)) != *(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(b)).t + uintptr(i)*8)) {
			return 0
		}
		goto _2
	_2:
		i++
	}
	return int32(1)
}

func x_bszero(tls *libc.TLS, qbe *QBE, bs uintptr) {
	libc.Xmemset(tls, (*_BSet)(unsafe.Pointer(bs)).t, 0, uint64((*_BSet)(unsafe.Pointer(bs)).nt)*uint64(8))
}

// C documentation
//
//	/* iterates on a bitset, use as follows
//	 *
//	 * 	for (i=0; bsiter(set, &i); i++)
//	 * 		use(i);
//	 *
//	 */
func x_bsiter(tls *libc.TLS, qbe *QBE, bs uintptr, elt uintptr) (r int32) {
	var b _bits
	var i, t _uint
	_, _, _ = b, i, t
	i = uint32(*(*int32)(unsafe.Pointer(elt)))
	t = i / uint32(_NBit)
	if t >= (*_BSet)(unsafe.Pointer(bs)).nt {
		return 0
	}
	b = *(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(bs)).t + uintptr(t)*8))
	b &= ^(libc.Uint64FromInt32(1)<<(i%uint32(_NBit)) - libc.Uint64FromInt32(1))
	for !(b != 0) {
		t++
		if t >= (*_BSet)(unsafe.Pointer(bs)).nt {
			return 0
		}
		b = *(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(bs)).t + uintptr(t)*8))
	}
	*(*int32)(unsafe.Pointer(elt)) = int32(uint32(_NBit)*t + uint32(s_firstbit(tls, qbe, b)))
	return int32(1)
}

func x_dumpts(tls *libc.TLS, qbe *QBE, bs uintptr, tmp uintptr, f uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var _ /* t at bp+0 */ int32
	libc.Xfprintf(tls, f, __ccgo_ts+475, 0)
	*(*int32)(unsafe.Pointer(bp)) = int32(_Tmp0)
	for {
		if !(x_bsiter(tls, qbe, bs, bp) != 0) {
			break
		}
		libc.Xfprintf(tls, f, __ccgo_ts+477, libc.VaList(bp+16, tmp+uintptr(*(*int32)(unsafe.Pointer(bp)))*192))
		goto _1
	_1:
		*(*int32)(unsafe.Pointer(bp))++
	}
	libc.Xfprintf(tls, f, __ccgo_ts+481, 0)
}

const m___SCHAR_MAX__ = 127

const _Ksb = 4

const /* matches Oarg/Opar/Jret */
_Kub = 5

const _Ksh = 6

const _Kuh = 7

const _Kc = 8

const _K0 = 9

const _Ke = -2

const /* erroneous mode */
_Km = 1

type _PState = int32

const _PXXX = 0

const _PLbl = 1

const _PPhi = 2

const _PIns = 3

const _PEnd = 4

type _Token = int32

const _Txxx = 0

const

/* aliases */
_Tloadw = 88

const _Tloadl = 89

const _Tloads = 90

const _Tloadd = 91

const _Talloc1 = 92

const _Talloc2 = 93

const _Tblit = 94

const _Tcall = 95

const _Tenv = 96

const _Tphi = 97

const _Tjmp = 98

const _Tjnz = 99

const _Tret = 100

const _Thlt = 101

const _Texport = 102

const _Tthread = 103

const _Tfunc = 104

const _Ttype = 105

const _Tdata = 106

const _Tsection = 107

const _Talign = 108

const _Tdbgfile = 109

const _Tl = 110

const _Tw = 111

const _Tsh = 112

const _Tuh = 113

const _Th = 114

const _Tsb = 115

const _Tub = 116

const _Tb = 117

const _Td = 118

const _Ts = 119

const _Tz = 120

const _Tint = 121

const _Tflts = 122

const _Tfltd = 123

const _Ttmp = 124

const _Tlbl = 125

const _Tglo = 126

const _Ttyp = 127

const _Tstr = 128

const _Tplus = 129

const _Teq = 130

const _Tcomma = 131

const _Tlparen = 132

const _Trparen = 133

const _Tlbrace = 134

const _Trbrace = 135

const _Tnl = 136

const _Tdots = 137

const _Teof = 138

const _Ntok = 139

const _NPred = 63

const _TMask = 16383

const /* for temps hash */
_BMask = 8191

const /* for blocks hash */

_K = 9583425

const /* found using tools/lexh.c */
_M = 23

func x_err(tls *libc.TLS, qbe *QBE, s uintptr, va uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var ap _va_list
	_ = ap
	ap = va
	libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+1447, libc.VaList(bp+8, qbe.s_inpath, qbe.s_lnum))
	libc.Xvfprintf(tls, libc.Xstderr, s, ap)
	libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+113, 0)
	_ = ap
	libc.Xexit(tls, int32(1))
}

func s_lexinit(tls *libc.TLS, qbe *QBE) {
	var h int64
	var i int32
	_, _ = h, i
	if qbe.s_done != 0 {
		return
	}
	i = 0
	for {
		if !(i < int32(_NPubOp)) {
			break
		}
		if qbe.x_optab[i].name != 0 {
			qbe.s_kwmap[i] = qbe.x_optab[i].name
		}
		goto _1
	_1:
		i++
	}
	i = 0
	for {
		if !(i < int32(_Ntok)) {
			break
		}
		if qbe.s_kwmap[i] != 0 {
			h = int64(x_hash(tls, qbe, qbe.s_kwmap[i]) * uint32(_K) >> int32(_M))
			if !(int32(qbe.s_lexh[h]) == int32(_Txxx)) {
				libc.X__assert_fail(tls, __ccgo_ts+1459, __ccgo_ts+1475, uint32(191), uintptr(unsafe.Pointer(&qbe.s___func__13)))
			}
			qbe.s_lexh[h] = uint8(uint8(i))
		}
		goto _2
	_2:
		i++
	}
	qbe.s_done = int32(1)
}

func s_getint(tls *libc.TLS, qbe *QBE) (r _int64_t) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var c, m int32
	var _ /* n at bp+0 */ _uint64_t
	_, _ = c, m
	*(*_uint64_t)(unsafe.Pointer(bp)) = uint64(0)
	c = libc.Xfgetc(tls, qbe.s_inf)
	m = libc.BoolInt32(c == int32('-'))
	if m != 0 || c == int32('+') {
		c = libc.Xfgetc(tls, qbe.s_inf)
	}
	for cond := true; cond; cond = int32('0') <= c && c <= int32('9') {
		*(*_uint64_t)(unsafe.Pointer(bp)) = uint64(10)**(*_uint64_t)(unsafe.Pointer(bp)) + uint64(c-libc.Int32FromUint8('0'))
		c = libc.Xfgetc(tls, qbe.s_inf)
	}
	libc.Xungetc(tls, c, qbe.s_inf)
	if m != 0 {
		*(*_uint64_t)(unsafe.Pointer(bp)) = uint64(1) + ^*(*_uint64_t)(unsafe.Pointer(bp))
	}
	return *(*_int64_t)(unsafe.Pointer(bp))
}

func s_lex(tls *libc.TLS, qbe *QBE) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var c, esc, i, t, v18, v21, v24 int32
	_, _, _, _, _, _, _ = c, esc, i, t, v18, v21, v24
	for cond := true; cond; cond = int32(*(*uint16)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(libc.X__ctype_b_loc(tls))) + uintptr(c)*2)))&int32(uint16(__ISblank)) != 0 {
		c = libc.Xfgetc(tls, qbe.s_inf)
	}
	t = int32(_Txxx)
	qbe.s_tokval.chr = int8(int8(c))
	switch c {
	case -int32(1):
		goto _1
	case int32(','):
		goto _2
	case int32('('):
		goto _3
	case int32(')'):
		goto _4
	case int32('{'):
		goto _5
	case int32('}'):
		goto _6
	case int32('='):
		goto _7
	case int32('+'):
		goto _8
	case int32('s'):
		goto _9
	case int32('d'):
		goto _10
	case int32('%'):
		goto _11
	case int32('@'):
		goto _12
	case int32('$'):
		goto _13
	case int32(':'):
		goto _14
	case int32('#'):
		goto _15
	case int32('\n'):
		goto _16
	}
	goto _17
_1:
	return int32(_Teof)
_2:
	return int32(_Tcomma)
_3:
	return int32(_Tlparen)
_4:
	return int32(_Trparen)
_5:
	return int32(_Tlbrace)
_6:
	return int32(_Trbrace)
_7:
	return int32(_Teq)
_8:
	return int32(_Tplus)
_9:
	if libc.Xfscanf(tls, qbe.s_inf, __ccgo_ts+1483, libc.VaList(bp+8, uintptr(unsafe.Pointer(&qbe.s_tokval))+16)) != int32(1) {
		goto _17
	}
	return int32(_Tflts)
_10:
	if libc.Xfscanf(tls, qbe.s_inf, __ccgo_ts+1487, libc.VaList(bp+8, uintptr(unsafe.Pointer(&qbe.s_tokval))+8)) != int32(1) {
		goto _17
	}
	return int32(_Tfltd)
_11:
	t = int32(_Ttmp)
	c = libc.Xfgetc(tls, qbe.s_inf)
	goto Alpha
_12:
	t = int32(_Tlbl)
	c = libc.Xfgetc(tls, qbe.s_inf)
	goto Alpha
_13:
	t = int32(_Tglo)
	v18 = libc.Xfgetc(tls, qbe.s_inf)
	c = v18
	if v18 == int32('"') {
		goto Quoted
	}
	goto Alpha
_14:
	t = int32(_Ttyp)
	c = libc.Xfgetc(tls, qbe.s_inf)
	goto Alpha
_15:
_20:
	v21 = libc.Xfgetc(tls, qbe.s_inf)
	c = v21
	if !(v21 != int32('\n') && c != -int32(1)) {
		goto _19
	}
	goto _20
_19:
	/* fall through */
_16:
	qbe.s_lnum++
	return int32(_Tnl)
_17:
	if int32(*(*uint16)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(libc.X__ctype_b_loc(tls))) + uintptr(c)*2)))&int32(uint16(__ISdigit)) != 0 || c == int32('-') || c == int32('+') {
		libc.Xungetc(tls, c, qbe.s_inf)
		qbe.s_tokval.num = s_getint(tls, qbe)
		return int32(_Tint)
	}
	if !(c == int32('"')) {
		goto _22
	}
	t = int32(_Tstr)
Quoted:
	qbe.s_tokval.str = x_vnew(tls, qbe, uint64(2), uint64(1), int32(_PFn))
	*(*int8)(unsafe.Pointer(qbe.s_tokval.str)) = int8(int8(c))
	esc = 0
	i = int32(1)
	for {
		c = libc.Xfgetc(tls, qbe.s_inf)
		if c == -int32(1) {
			x_err(tls, qbe, __ccgo_ts+1492, 0)
		}
		x_vgrow(tls, qbe, uintptr(unsafe.Pointer(&qbe.s_tokval))+32, uint64(i+int32(2)))
		*(*int8)(unsafe.Pointer(qbe.s_tokval.str + uintptr(i))) = int8(int8(c))
		if c == int32('"') && !(esc != 0) {
			*(*int8)(unsafe.Pointer(qbe.s_tokval.str + uintptr(i+int32(1)))) = 0
			return t
		}
		esc = libc.BoolInt32(c == int32('\\') && !(esc != 0))
		goto _23
	_23:
		i++
	}
_22:
Alpha:
	if !(int32(*(*uint16)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(libc.X__ctype_b_loc(tls))) + uintptr(c)*2)))&int32(uint16(__ISalpha)) != 0) && c != int32('.') && c != int32('_') {
		x_err(tls, qbe, __ccgo_ts+1512, libc.VaList(bp+8, c, c))
	}
	i = 0
	for cond := true; cond; cond = int32(*(*uint16)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(libc.X__ctype_b_loc(tls))) + uintptr(c)*2)))&int32(uint16(__ISalpha)) != 0 || c == int32('$') || c == int32('.') || c == int32('_') || int32(*(*uint16)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(libc.X__ctype_b_loc(tls))) + uintptr(c)*2)))&int32(uint16(__ISdigit)) != 0 {
		if i >= int32(_NString)-libc.Int32FromInt32(1) {
			x_err(tls, qbe, __ccgo_ts+1538, 0)
		}
		v24 = i
		i++
		qbe.s_tok[v24] = int8(int8(c))
		c = libc.Xfgetc(tls, qbe.s_inf)
	}
	qbe.s_tok[i] = 0
	libc.Xungetc(tls, c, qbe.s_inf)
	qbe.s_tokval.str = uintptr(unsafe.Pointer(&qbe.s_tok))
	if t != int32(_Txxx) {
		return t
	}
	t = int32(qbe.s_lexh[x_hash(tls, qbe, uintptr(unsafe.Pointer(&qbe.s_tok)))*uint32(_K)>>int32(_M)])
	if t == int32(_Txxx) || libc.Xstrcmp(tls, qbe.s_kwmap[t], uintptr(unsafe.Pointer(&qbe.s_tok))) != 0 {
		x_err(tls, qbe, __ccgo_ts+1558, libc.VaList(bp+8, uintptr(unsafe.Pointer(&qbe.s_tok))))
		return int32(_Txxx)
	}
	return t
}

func s_peek(tls *libc.TLS, qbe *QBE) (r int32) {
	if qbe.s_thead == int32(_Txxx) {
		qbe.s_thead = s_lex(tls, qbe)
	}
	return qbe.s_thead
}

func s_next(tls *libc.TLS, qbe *QBE) (r int32) {
	var t int32
	_ = t
	t = s_peek(tls, qbe)
	qbe.s_thead = int32(_Txxx)
	return t
}

func s_nextnl(tls *libc.TLS, qbe *QBE) (r int32) {
	var t, v1 int32
	_, _ = t, v1
	for {
		v1 = s_next(tls, qbe)
		t = v1
		if !(v1 == int32(_Tnl)) {
			break
		}
	}
	return t
}

func s_expect(tls *libc.TLS, qbe *QBE, t int32) {
	bp := tls.Alloc(160)
	defer tls.Free(160)
	var s1, s2, v1, v2 uintptr
	var t1 int32
	var _ /* buf at bp+0 */ [128]int8
	_, _, _, _, _ = s1, s2, t1, v1, v2
	t1 = s_next(tls, qbe)
	if t == t1 {
		return
	}
	if qbe.s_ttoa[t] != 0 {
		v1 = qbe.s_ttoa[t]
	} else {
		v1 = __ccgo_ts + 1603
	}
	s1 = v1
	if qbe.s_ttoa[t1] != 0 {
		v2 = qbe.s_ttoa[t1]
	} else {
		v2 = __ccgo_ts + 1603
	}
	s2 = v2
	libc.Xsprintf(tls, bp, __ccgo_ts+1606, libc.VaList(bp+136, s1, s2))
	x_err(tls, qbe, bp, 0)
}

func s_tmpref(tls *libc.TLS, qbe *QBE, v uintptr) (r _Ref) {
	var h uintptr
	var t int32
	_, _ = h, t
	h = uintptr(unsafe.Pointer(&qbe.s_tmph)) + uintptr(x_hash(tls, qbe, v)&uint32(_TMask))*4
	t = *(*int32)(unsafe.Pointer(h))
	if t != 0 {
		if libc.Xstrcmp(tls, (*_Fn)(unsafe.Pointer(qbe.s_curf)).tmp+uintptr(t)*192, v) == 0 {
			return _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(uint32(t))&0x1fffffff<<3,
			}
		}
		t = (*_Fn)(unsafe.Pointer(qbe.s_curf)).ntmp - int32(1)
		for {
			if !(t >= int32(_Tmp0)) {
				break
			}
			if libc.Xstrcmp(tls, (*_Fn)(unsafe.Pointer(qbe.s_curf)).tmp+uintptr(t)*192, v) == 0 {
				return _Ref{
					__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(uint32(t))&0x1fffffff<<3,
				}
			}
			goto _1
		_1:
			t--
		}
	}
	t = (*_Fn)(unsafe.Pointer(qbe.s_curf)).ntmp
	*(*int32)(unsafe.Pointer(h)) = t
	x_newtmp(tls, qbe, uintptr(0), int32(_Kx), qbe.s_curf)
	libc.Xstrcpy(tls, (*_Fn)(unsafe.Pointer(qbe.s_curf)).tmp+uintptr(t)*192, v)
	return _Ref{
		__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(uint32(t))&0x1fffffff<<3,
	}
}

func s_parseref(tls *libc.TLS, qbe *QBE) (r _Ref) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var _ /* c at bp+0 */ _Con
	libc.Xmemset(tls, bp, 0, uint64(32))
	switch s_next(tls, qbe) {
	default:
		return _Ref{}
	case int32(_Ttmp):
		return s_tmpref(tls, qbe, qbe.s_tokval.str)
	case int32(_Tint):
		(*(*_Con)(unsafe.Pointer(bp))).type1 = int32(_CBits)
		*(*_int64_t)(unsafe.Pointer(bp + 16)) = qbe.s_tokval.num
	case int32(_Tflts):
		(*(*_Con)(unsafe.Pointer(bp))).type1 = int32(_CBits)
		*(*float32)(unsafe.Pointer(bp + 16)) = qbe.s_tokval.flts
		(*(*_Con)(unsafe.Pointer(bp))).flt = int8(1)
	case int32(_Tfltd):
		(*(*_Con)(unsafe.Pointer(bp))).type1 = int32(_CBits)
		*(*float64)(unsafe.Pointer(bp + 16)) = qbe.s_tokval.fltd
		(*(*_Con)(unsafe.Pointer(bp))).flt = int8(2)
	case int32(_Tthread):
		(*(*_Con)(unsafe.Pointer(bp))).sym.type1 = int32(_SThr)
		s_expect(tls, qbe, int32(_Tglo))
		/* fall through */
		fallthrough
	case int32(_Tglo):
		(*(*_Con)(unsafe.Pointer(bp))).type1 = int32(_CAddr)
		(*(*_Con)(unsafe.Pointer(bp))).sym.id = x_intern(tls, qbe, qbe.s_tokval.str)
		break
	}
	return x_newcon(tls, qbe, bp, qbe.s_curf)
}

func s_findtyp(tls *libc.TLS, qbe *QBE, i int32) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var v1 int32
	_ = v1
	for {
		i--
		v1 = i
		if !(v1 >= 0) {
			break
		}
		if libc.Xstrcmp(tls, qbe.s_tokval.str, qbe.x_typ+uintptr(i)*112) == 0 {
			return i
		}
	}
	x_err(tls, qbe, __ccgo_ts+1634, libc.VaList(bp+8, qbe.s_tokval.str))
	return r
}

func s_parsecls(tls *libc.TLS, qbe *QBE, tyn uintptr) (r int32) {
	switch s_next(tls, qbe) {
	default:
		x_err(tls, qbe, __ccgo_ts+1653, 0)
		fallthrough
	case int32(_Ttyp):
		*(*int32)(unsafe.Pointer(tyn)) = s_findtyp(tls, qbe, int32(int32(qbe.s_ntyp)))
		return int32(_Kc)
	case int32(_Tsb):
		return int32(_Ksb)
	case int32(_Tub):
		return int32(_Kub)
	case int32(_Tsh):
		return int32(_Ksh)
	case int32(_Tuh):
		return int32(_Kuh)
	case int32(_Tw):
		return int32(_Kw)
	case int32(_Tl):
		return int32(_Kl)
	case int32(_Ts):
		return int32(_Ks)
	case int32(_Td):
		return int32(_Kd)
	}
	return r
}

func s_parserefl(tls *libc.TLS, qbe *QBE, arg int32) (r1 int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var env, hasenv, k, vararg, v10, v3, v8 int32
	var r, v1, v2, v5, v6, v7 _Ref
	var v12 bool
	var _ /* ty at bp+0 */ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = env, hasenv, k, r, vararg, v1, v10, v12, v2, v3, v5, v6, v7, v8
	hasenv = 0
	vararg = 0
	s_expect(tls, qbe, int32(_Tlparen))
	for s_peek(tls, qbe) != int32(_Trparen) {
		if (int64(int64(qbe.x_curi))-___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.x_insb))))/16 >= int64(_NIns) {
			x_err(tls, qbe, __ccgo_ts+1677, 0)
		}
		if !(arg != 0) && vararg != 0 {
			x_err(tls, qbe, __ccgo_ts+1699, 0)
		}
		switch s_peek(tls, qbe) {
		case int32(_Tdots):
			if vararg != 0 {
				x_err(tls, qbe, __ccgo_ts+1733, 0)
			}
			vararg = int32(1)
			if arg != 0 {
				*(*_Ins)(unsafe.Pointer(qbe.x_curi)) = _Ins{
					__ccgo0: uint32(_Oargv) & 0x3fffffff << 0,
				}
				qbe.x_curi += 16
			}
			s_next(tls, qbe)
			goto Next
		case int32(_Tenv):
			if hasenv != 0 {
				x_err(tls, qbe, __ccgo_ts+1756, 0)
			}
			hasenv = int32(1)
			env = int32(1)
			s_next(tls, qbe)
			k = int32(_Kl)
		default:
			env = 0
			k = s_parsecls(tls, qbe, bp)
			break
		}
		r = s_parseref(tls, qbe)
		v1 = r
		v2 = _Ref{}
		v3 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)))
		goto _4
	_4:
		if v3 != 0 {
			x_err(tls, qbe, __ccgo_ts+1785, 0)
		}
		if v12 = !(arg != 0); v12 {
			v5 = r
			v6 = v5
			v7 = _Ref{}
			v8 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0xfffffff8>>3)))
			goto _9
		_9:
			if v8 != 0 {
				v10 = -int32(1)
				goto _11
			}
			v10 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0)) & 0x7 >> 0))
			goto _11
		_11:
		}
		if v12 && v10 != int32(_RTmp) {
			x_err(tls, qbe, __ccgo_ts+1802, 0)
		}
		if env != 0 {
			if arg != 0 {
				*(*_Ins)(unsafe.Pointer(qbe.x_curi)) = _Ins{
					__ccgo0: uint32(_Oarge)&0x3fffffff<<0 | uint32(uint32(k))&0x3<<30,
					to:      _Ref{},
					arg: [2]_Ref{
						0: r,
					},
				}
			} else {
				*(*_Ins)(unsafe.Pointer(qbe.x_curi)) = _Ins{
					__ccgo0: uint32(_Opare)&0x3fffffff<<0 | uint32(uint32(k))&0x3<<30,
					to:      r,
					arg: [2]_Ref{
						0: {},
					},
				}
			}
		} else {
			if k == int32(_Kc) {
				if arg != 0 {
					*(*_Ins)(unsafe.Pointer(qbe.x_curi)) = _Ins{
						__ccgo0: uint32(_Oargc)&0x3fffffff<<0 | uint32(_Kl)&0x3<<30,
						to:      _Ref{},
						arg: [2]_Ref{
							0: {
								__ccgo0: uint32(_RType)&0x7<<0 | uint32(*(*int32)(unsafe.Pointer(bp)))&0x1fffffff<<3,
							},
							1: r,
						},
					}
				} else {
					*(*_Ins)(unsafe.Pointer(qbe.x_curi)) = _Ins{
						__ccgo0: uint32(_Oparc)&0x3fffffff<<0 | uint32(_Kl)&0x3<<30,
						to:      r,
						arg: [2]_Ref{
							0: {
								__ccgo0: uint32(_RType)&0x7<<0 | uint32(*(*int32)(unsafe.Pointer(bp)))&0x1fffffff<<3,
							},
						},
					}
				}
			} else {
				if k >= int32(_Ksb) {
					if arg != 0 {
						*(*_Ins)(unsafe.Pointer(qbe.x_curi)) = _Ins{
							__ccgo0: uint32(int32(_Oargsb)+(k-int32(_Ksb)))&0x3fffffff<<0 | uint32(_Kw)&0x3<<30,
							to:      _Ref{},
							arg: [2]_Ref{
								0: r,
							},
						}
					} else {
						*(*_Ins)(unsafe.Pointer(qbe.x_curi)) = _Ins{
							__ccgo0: uint32(int32(_Oparsb)+(k-int32(_Ksb)))&0x3fffffff<<0 | uint32(_Kw)&0x3<<30,
							to:      r,
							arg: [2]_Ref{
								0: {},
							},
						}
					}
				} else {
					if arg != 0 {
						*(*_Ins)(unsafe.Pointer(qbe.x_curi)) = _Ins{
							__ccgo0: uint32(_Oarg)&0x3fffffff<<0 | uint32(uint32(k))&0x3<<30,
							to:      _Ref{},
							arg: [2]_Ref{
								0: r,
							},
						}
					} else {
						*(*_Ins)(unsafe.Pointer(qbe.x_curi)) = _Ins{
							__ccgo0: uint32(_Opar)&0x3fffffff<<0 | uint32(uint32(k))&0x3<<30,
							to:      r,
							arg: [2]_Ref{
								0: {},
							},
						}
					}
				}
			}
		}
		qbe.x_curi += 16
	Next:
		if s_peek(tls, qbe) == int32(_Trparen) {
			break
		}
		s_expect(tls, qbe, int32(_Tcomma))
	}
	s_expect(tls, qbe, int32(_Trparen))
	return vararg
}

func s_findblk(tls *libc.TLS, qbe *QBE, name uintptr) (r uintptr) {
	var b uintptr
	var h _uint32_t
	var v2 int32
	_, _, _ = b, h, v2
	h = x_hash(tls, qbe, name) & uint32(_BMask)
	b = qbe.s_blkh[h]
	for {
		if !(b != 0) {
			break
		}
		if libc.Xstrcmp(tls, b+180, name) == 0 {
			return b
		}
		goto _1
	_1:
		b = (*_Blk)(unsafe.Pointer(b)).dlink
	}
	b = x_newblk(tls, qbe)
	v2 = qbe.s_nblk
	qbe.s_nblk++
	(*_Blk)(unsafe.Pointer(b)).id = uint32(v2)
	libc.Xstrcpy(tls, b+180, name)
	(*_Blk)(unsafe.Pointer(b)).dlink = qbe.s_blkh[h]
	qbe.s_blkh[h] = b
	return b
}

func s_closeblk(tls *libc.TLS, qbe *QBE) {
	(*_Blk)(unsafe.Pointer(qbe.s_curb)).nins = uint32((int64(int64(qbe.x_curi)) - ___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.x_insb)))) / 16)
	x_idup(tls, qbe, qbe.s_curb+8, uintptr(unsafe.Pointer(&qbe.x_insb)), uint64((*_Blk)(unsafe.Pointer(qbe.s_curb)).nins))
	qbe.s_blink = qbe.s_curb + 48
	qbe.x_curi = uintptr(unsafe.Pointer(&qbe.x_insb))
}

func s_parseline(tls *libc.TLS, qbe *QBE, ps _PState) (r1 _PState) {
	bp := tls.Alloc(784)
	defer tls.Free(784)
	var b, c, phi uintptr
	var i, k, op, t, v17, v21, v26, v35, v37, v39, v42 int32
	var r, v15, v16, v19, v20, v24, v25, v32, v33, v34 _Ref
	var v41, v44 bool
	var _ /* arg at bp+0 */ [63]_Ref
	var _ /* blk at bp+256 */ [63]uintptr
	var _ /* ty at bp+760 */ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b, c, i, k, op, phi, r, t, v15, v16, v17, v19, v20, v21, v24, v25, v26, v32, v33, v34, v35, v37, v39, v41, v42, v44
	*(*[63]_Ref)(unsafe.Pointer(bp)) = [63]_Ref{
		0: {},
	}
	t = s_nextnl(tls, qbe)
	if int32(ps) == int32(_PLbl) && t != int32(_Tlbl) && t != int32(_Trbrace) {
		x_err(tls, qbe, __ccgo_ts+1829, 0)
	}
	switch t {
	case int32(_Ttmp):
		goto _1
	case int32(_Ovastart):
		goto _2
	case int32(_Tcall):
		goto _3
	case int32(_Tblit):
		goto _4
	default:
		goto _5
	case int32(_Trbrace):
		goto _6
	case int32(_Tlbl):
		goto _7
	case int32(_Tret):
		goto _8
	case int32(_Tjmp):
		goto _9
	case int32(_Tjnz):
		goto _10
	case int32(_Thlt):
		goto _11
	case int32(_Odbgloc):
		goto _12
	}
	goto _13
_1:
	r = s_tmpref(tls, qbe, qbe.s_tokval.str)
	s_expect(tls, qbe, int32(_Teq))
	k = s_parsecls(tls, qbe, bp+760)
	op = s_next(tls, qbe)
	goto _13
_5:
	if !(uint32(t)-uint32(_Ostoreb) <= uint32(int32(_Ostored)-int32(_Ostoreb))) {
		goto _14
	}
_4:
_3:
_2:
	/* operations without result */
	r = _Ref{}
	k = int32(_Kw)
	op = t
	goto _13
_14:
	x_err(tls, qbe, __ccgo_ts+1849, 0)
_6:
	return int32(_PEnd)
_7:
	b = s_findblk(tls, qbe, qbe.s_tokval.str)
	if qbe.s_curb != 0 && int32((*_Blk)(unsafe.Pointer(qbe.s_curb)).jmp.type1) == int32(_Jxxx) {
		s_closeblk(tls, qbe)
		(*_Blk)(unsafe.Pointer(qbe.s_curb)).jmp.type1 = int16(_Jjmp)
		(*_Blk)(unsafe.Pointer(qbe.s_curb)).s1 = b
	}
	if int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) != int32(_Jxxx) {
		x_err(tls, qbe, __ccgo_ts+1885, libc.VaList(bp+776, b+180))
	}
	*(*uintptr)(unsafe.Pointer(qbe.s_blink)) = b
	qbe.s_curb = b
	qbe.s_plink = qbe.s_curb
	s_expect(tls, qbe, int32(_Tnl))
	return int32(_PPhi)
_8:
	(*_Blk)(unsafe.Pointer(qbe.s_curb)).jmp.type1 = int16(int32(_Jretw) + qbe.s_rcls)
	if s_peek(tls, qbe) == int32(_Tnl) {
		(*_Blk)(unsafe.Pointer(qbe.s_curb)).jmp.type1 = int16(_Jret0)
	} else {
		if qbe.s_rcls != int32(_K0) {
			r = s_parseref(tls, qbe)
			v15 = r
			v16 = _Ref{}
			v17 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0xfffffff8>>3)))
			goto _18
		_18:
			if v17 != 0 {
				x_err(tls, qbe, __ccgo_ts+1919, 0)
			}
			(*_Blk)(unsafe.Pointer(qbe.s_curb)).jmp.arg = r
		}
	}
	goto Close
_9:
	(*_Blk)(unsafe.Pointer(qbe.s_curb)).jmp.type1 = int16(_Jjmp)
	goto Jump
_10:
	(*_Blk)(unsafe.Pointer(qbe.s_curb)).jmp.type1 = int16(_Jjnz)
	r = s_parseref(tls, qbe)
	v19 = r
	v20 = _Ref{}
	v21 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v19)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v20)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v19)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v20)) + 0))&0xfffffff8>>3)))
	goto _22
_22:
	if v21 != 0 {
		x_err(tls, qbe, __ccgo_ts+1940, 0)
	}
	(*_Blk)(unsafe.Pointer(qbe.s_curb)).jmp.arg = r
	s_expect(tls, qbe, int32(_Tcomma))
Jump:
	s_expect(tls, qbe, int32(_Tlbl))
	(*_Blk)(unsafe.Pointer(qbe.s_curb)).s1 = s_findblk(tls, qbe, qbe.s_tokval.str)
	if int32((*_Blk)(unsafe.Pointer(qbe.s_curb)).jmp.type1) != int32(_Jjmp) {
		s_expect(tls, qbe, int32(_Tcomma))
		s_expect(tls, qbe, int32(_Tlbl))
		(*_Blk)(unsafe.Pointer(qbe.s_curb)).s2 = s_findblk(tls, qbe, qbe.s_tokval.str)
	}
	if (*_Blk)(unsafe.Pointer(qbe.s_curb)).s1 == (*_Fn)(unsafe.Pointer(qbe.s_curf)).start || (*_Blk)(unsafe.Pointer(qbe.s_curb)).s2 == (*_Fn)(unsafe.Pointer(qbe.s_curf)).start {
		x_err(tls, qbe, __ccgo_ts+1970, 0)
	}
	goto Close
_11:
	(*_Blk)(unsafe.Pointer(qbe.s_curb)).jmp.type1 = int16(_Jhlt)
Close:
	s_expect(tls, qbe, int32(_Tnl))
	s_closeblk(tls, qbe)
	return int32(_PLbl)
_12:
	op = t
	k = int32(_Kw)
	r = _Ref{}
	s_expect(tls, qbe, int32(_Tint))
	(*(*[63]_Ref)(unsafe.Pointer(bp)))[0] = _Ref{
		__ccgo0: uint32(_RInt)&0x7<<0 | uint32(qbe.s_tokval.num&libc.Int64FromInt32(0x1fffffff))&0x1fffffff<<3,
	}
	if int64(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3))) != qbe.s_tokval.num {
		x_err(tls, qbe, __ccgo_ts+2002, 0)
	}
	goto Ins
_13:
	if op == int32(_Tcall) {
		(*(*[63]_Ref)(unsafe.Pointer(bp)))[0] = s_parseref(tls, qbe)
		s_parserefl(tls, qbe, int32(1))
		op = int32(_Ocall)
		s_expect(tls, qbe, int32(_Tnl))
		if k == int32(_Kc) {
			k = int32(_Kl)
			(*(*[63]_Ref)(unsafe.Pointer(bp)))[int32(1)] = _Ref{
				__ccgo0: uint32(_RType)&0x7<<0 | uint32(*(*int32)(unsafe.Pointer(bp + 760)))&0x1fffffff<<3,
			}
		}
		if k >= int32(_Ksb) {
			k = int32(_Kw)
		}
		goto Ins
	}
	if op == int32(_Tloadw) {
		op = int32(_Oloadsw)
	}
	if op >= int32(_Tloadl) && op <= int32(_Tloadd) {
		op = int32(_Oload)
	}
	if op == int32(_Talloc1) || op == int32(_Talloc2) {
		op = int32(_Oalloc)
	}
	if op == int32(_Ovastart) && !((*_Fn)(unsafe.Pointer(qbe.s_curf)).vararg != 0) {
		x_err(tls, qbe, __ccgo_ts+2022, 0)
	}
	if k >= int32(_Ksb) {
		x_err(tls, qbe, __ccgo_ts+2066, 0)
	}
	i = 0
	if s_peek(tls, qbe) != int32(_Tnl) {
		for {
			if i == int32(_NPred) {
				x_err(tls, qbe, __ccgo_ts+2099, 0)
			}
			if op == int32(_Tphi) {
				s_expect(tls, qbe, int32(_Tlbl))
				(*(*[63]uintptr)(unsafe.Pointer(bp + 256)))[i] = s_findblk(tls, qbe, qbe.s_tokval.str)
			}
			(*(*[63]_Ref)(unsafe.Pointer(bp)))[i] = s_parseref(tls, qbe)
			v24 = (*(*[63]_Ref)(unsafe.Pointer(bp)))[i]
			v25 = _Ref{}
			v26 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v24)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v25)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v24)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v25)) + 0))&0xfffffff8>>3)))
			goto _27
		_27:
			if v26 != 0 {
				x_err(tls, qbe, __ccgo_ts+2118, 0)
			}
			i++
			t = s_peek(tls, qbe)
			if t == int32(_Tnl) {
				break
			}
			if t != int32(_Tcomma) {
				x_err(tls, qbe, __ccgo_ts+2147, 0)
			}
			s_next(tls, qbe)
			goto _23
		_23:
		}
	}
	s_next(tls, qbe)
	switch op {
	case int32(_Tphi):
		goto _28
	case int32(_Tblit):
		goto _29
	default:
		goto _30
	}
	goto _31
_28:
	if int32(ps) != int32(_PPhi) || qbe.s_curb == (*_Fn)(unsafe.Pointer(qbe.s_curf)).start {
		x_err(tls, qbe, __ccgo_ts+2173, 0)
	}
	phi = x_alloc(tls, qbe, uint64(40))
	(*_Phi)(unsafe.Pointer(phi)).to = r
	(*_Phi)(unsafe.Pointer(phi)).cls = k
	(*_Phi)(unsafe.Pointer(phi)).arg = x_vnew(tls, qbe, uint64(uint64(i)), uint64(4), int32(_PFn))
	libc.Xmemcpy(tls, (*_Phi)(unsafe.Pointer(phi)).arg, bp, uint64(uint64(i))*uint64(4))
	(*_Phi)(unsafe.Pointer(phi)).blk = x_vnew(tls, qbe, uint64(uint64(i)), uint64(8), int32(_PFn))
	libc.Xmemcpy(tls, (*_Phi)(unsafe.Pointer(phi)).blk, bp+256, uint64(uint64(i))*uint64(8))
	(*_Phi)(unsafe.Pointer(phi)).narg = uint32(uint32(i))
	*(*uintptr)(unsafe.Pointer(qbe.s_plink)) = phi
	qbe.s_plink = phi + 32
	return int32(_PPhi)
_29:
	if (int64(int64(qbe.x_curi))-___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.x_insb))))/16 >= int64(int32(_NIns)-libc.Int32FromInt32(1)) {
		x_err(tls, qbe, __ccgo_ts+1677, 0)
	}
	libc.Xmemset(tls, qbe.x_curi, 0, libc.Uint64FromInt32(2)*libc.Uint64FromInt64(16))
	libc.SetBitFieldPtr32Uint32(qbe.x_curi+0, uint32(_Oblit0), 0, 0x3fffffff)
	*(*_Ref)(unsafe.Pointer(qbe.x_curi + 8)) = (*(*[63]_Ref)(unsafe.Pointer(bp)))[0]
	*(*_Ref)(unsafe.Pointer(qbe.x_curi + 8 + 1*4)) = (*(*[63]_Ref)(unsafe.Pointer(bp)))[int32(1)]
	qbe.x_curi += 16
	v32 = (*(*[63]_Ref)(unsafe.Pointer(bp)))[int32(2)]
	v33 = v32
	v34 = _Ref{}
	v35 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v33)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v34)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v33)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v34)) + 0))&0xfffffff8>>3)))
	goto _36
_36:
	if v35 != 0 {
		v37 = -int32(1)
		goto _38
	}
	v37 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v32)) + 0)) & 0x7 >> 0))
	goto _38
_38:
	if v37 != int32(_RCon) {
		x_err(tls, qbe, __ccgo_ts+2200, 0)
	}
	c = (*_Fn)(unsafe.Pointer(qbe.s_curf)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 2*4 + 0))&0xfffffff8>>3)))*32
	r = _Ref{
		__ccgo0: uint32(_RInt)&0x7<<0 | uint32(*(*_int64_t)(unsafe.Pointer(c + 16))&libc.Int64FromInt32(0x1fffffff))&0x1fffffff<<3,
	}
	if v41 = (*_Con)(unsafe.Pointer(c)).type1 != int32(_CBits); !v41 {
		v39 = int32(int64(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&r)) + 0))&0xfffffff8>>3)))<<libc.Int32FromInt32(3)) >> int32(3)
		goto _40
	_40:
	}
	if v44 = v41 || v39 < 0; !v44 {
		v42 = int32(int64(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&r)) + 0))&0xfffffff8>>3)))<<libc.Int32FromInt32(3)) >> int32(3)
		goto _43
	_43:
	}
	if v44 || int64(v42) != *(*_int64_t)(unsafe.Pointer(c + 16)) {
		x_err(tls, qbe, __ccgo_ts+2227, 0)
	}
	libc.SetBitFieldPtr32Uint32(qbe.x_curi+0, uint32(_Oblit1), 0, 0x3fffffff)
	*(*_Ref)(unsafe.Pointer(qbe.x_curi + 8)) = r
	qbe.x_curi += 16
	return int32(_PIns)
_30:
	if op >= int32(_NPubOp) {
		x_err(tls, qbe, __ccgo_ts+2245, 0)
	}
Ins:
	if (int64(int64(qbe.x_curi))-___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.x_insb))))/16 >= int64(_NIns) {
		x_err(tls, qbe, __ccgo_ts+1677, 0)
	}
	libc.SetBitFieldPtr32Uint32(qbe.x_curi+0, uint32(uint32(op)), 0, 0x3fffffff)
	libc.SetBitFieldPtr32Uint32(qbe.x_curi+0, uint32(uint32(k)), 30, 0xc0000000)
	(*_Ins)(unsafe.Pointer(qbe.x_curi)).to = r
	*(*_Ref)(unsafe.Pointer(qbe.x_curi + 8)) = (*(*[63]_Ref)(unsafe.Pointer(bp)))[0]
	*(*_Ref)(unsafe.Pointer(qbe.x_curi + 8 + 1*4)) = (*(*[63]_Ref)(unsafe.Pointer(bp)))[int32(1)]
	qbe.x_curi += 16
	return int32(_PIns)
_31:
	return r1
}

func s_usecheck(tls *libc.TLS, qbe *QBE, _r _Ref, k int32, fn uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var v1, v2, v3 _Ref
	var v4, v6 int32
	_, _, _, _, _ = v1, v2, v3, v4, v6
	v1 = *(*_Ref)(unsafe.Pointer(bp))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	return libc.BoolInt32(v6 != int32(_RTmp) || int32((*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*192))).cls) == k || int32((*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*192))).cls) == int32(_Kl) && k == int32(_Kw))
}

func s_typecheck(tls *libc.TLS, qbe *QBE, fn uintptr) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	var b, i, p, t, v17, v38, v46, v47 uintptr
	var k, v20, v27, v29, v34, v36, v42, v44, v7, v9 int32
	var n, v18 _uint
	var v24, v25, v26, v31, v32, v33, v39, v4, v40, v41, v5, v6 _Ref
	var _ /* pb at bp+8 */ [1]_BSet
	var _ /* ppb at bp+24 */ [1]_BSet
	var _ /* r at bp+0 */ _Ref
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b, i, k, n, p, t, v17, v18, v20, v24, v25, v26, v27, v29, v31, v32, v33, v34, v36, v38, v39, v4, v40, v41, v42, v44, v46, v47, v5, v6, v7, v9
	x_fillpreds(tls, qbe, fn)
	x_bsinit(tls, qbe, bp+8, (*_Fn)(unsafe.Pointer(fn)).nblk)
	x_bsinit(tls, qbe, bp+24, (*_Fn)(unsafe.Pointer(fn)).nblk)
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		p = (*_Blk)(unsafe.Pointer(b)).phi
		for {
			if !(p != 0) {
				break
			}
			(*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(p + 0))&0xfffffff8>>3)))*192))).cls = int16((*_Phi)(unsafe.Pointer(p)).cls)
			goto _2
		_2:
			p = (*_Phi)(unsafe.Pointer(p)).link
		}
		i = (*_Blk)(unsafe.Pointer(b)).ins
		for {
			if !(i < (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
				break
			}
			v4 = (*_Ins)(unsafe.Pointer(i)).to
			v5 = v4
			v6 = _Ref{}
			v7 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0xfffffff8>>3)))
			goto _8
		_8:
			if v7 != 0 {
				v9 = -int32(1)
				goto _10
			}
			v9 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0)) & 0x7 >> 0))
			goto _10
		_10:
			if v9 == int32(_RTmp) {
				t = (*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3)))*192
				if x_clsmerge(tls, qbe, t+116, int16(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)))) != 0 {
					x_err(tls, qbe, __ccgo_ts+2265, libc.VaList(bp+48, t))
				}
			}
			goto _3
		_3:
			i += 16
		}
		goto _1
	_1:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	b = (*_Fn)(unsafe.Pointer(fn)).start
_13:
	if !(b != 0) {
		goto _11
	}
	x_bszero(tls, qbe, bp+8)
	n = uint32(0)
	for {
		if !(n < (*_Blk)(unsafe.Pointer(b)).npred) {
			break
		}
		x_bsset(tls, qbe, bp+8, (*_Blk)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b)).pred + uintptr(n)*8)))).id)
		goto _14
	_14:
		n++
	}
	p = (*_Blk)(unsafe.Pointer(b)).phi
	for {
		if !(p != 0) {
			break
		}
		x_bszero(tls, qbe, bp+24)
		t = (*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(p + 0))&0xfffffff8>>3)))*192
		n = uint32(0)
		for {
			if !(n < (*_Phi)(unsafe.Pointer(p)).narg) {
				break
			}
			k = int32((*_Tmp)(unsafe.Pointer(t)).cls)
			v17 = bp + 24
			v18 = (*_Blk)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).blk + uintptr(n)*8)))).id
			if !(v18 < (*_BSet)(unsafe.Pointer(v17)).nt*uint32(_NBit)) {
				libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+2338)
			}
			v20 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v17)).t + uintptr(v18/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v18%uint32(_NBit))) != uint64(0))
			goto _21
		_21:
			if v20 != 0 {
				x_err(tls, qbe, __ccgo_ts+2348, libc.VaList(bp+48, *(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).blk + uintptr(n)*8))+180, t))
			}
			if !(s_usecheck(tls, qbe, *(*_Ref)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).arg + uintptr(n)*4)), k, fn) != 0) {
				x_err(tls, qbe, __ccgo_ts+2385, libc.VaList(bp+48, (*_Fn)(unsafe.Pointer(fn)).tmp+uintptr(int32(_uint(*(*uint32)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).arg + uintptr(n)*4 + 0))&0xfffffff8>>3)))*192, t))
			}
			x_bsset(tls, qbe, bp+24, (*_Blk)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).blk + uintptr(n)*8)))).id)
			goto _16
		_16:
			n++
		}
		if !(x_bsequal(tls, qbe, bp+8, bp+24) != 0) {
			x_err(tls, qbe, __ccgo_ts+2427, libc.VaList(bp+48, t))
		}
		goto _15
	_15:
		p = (*_Phi)(unsafe.Pointer(p)).link
	}
	i = (*_Blk)(unsafe.Pointer(b)).ins
	for {
		if !(i < (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
			break
		}
		n = uint32(0)
		for {
			if !(n < uint32(2)) {
				break
			}
			k = int32(*(*int16)(unsafe.Pointer(uintptr(unsafe.Pointer(&qbe.x_optab)) + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))*32 + 8 + uintptr(n)*8 + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)))*2)))
			*(*_Ref)(unsafe.Pointer(bp)) = *(*_Ref)(unsafe.Pointer(i + 8 + uintptr(n)*4))
			t = (*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*192
			if k == int32(_Ke) {
				x_err(tls, qbe, __ccgo_ts+2464, libc.VaList(bp+48, qbe.x_optab[int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0))].name))
			}
			v24 = *(*_Ref)(unsafe.Pointer(bp))
			v25 = v24
			v26 = _Ref{}
			v27 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v25)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v26)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v25)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v26)) + 0))&0xfffffff8>>3)))
			goto _28
		_28:
			if v27 != 0 {
				v29 = -int32(1)
				goto _30
			}
			v29 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v24)) + 0)) & 0x7 >> 0))
			goto _30
		_30:
			if v29 == int32(_RType) {
				goto _23
			}
			v31 = *(*_Ref)(unsafe.Pointer(bp))
			v32 = v31
			v33 = _Ref{}
			v34 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v32)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v33)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v32)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v33)) + 0))&0xfffffff8>>3)))
			goto _35
		_35:
			if v34 != 0 {
				v36 = -int32(1)
				goto _37
			}
			v36 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v31)) + 0)) & 0x7 >> 0))
			goto _37
		_37:
			if v36 != -int32(1) && k == int32(_Kx) {
				if n == uint32(1) {
					v38 = __ccgo_ts + 2495
				} else {
					v38 = __ccgo_ts + 2502
				}
				x_err(tls, qbe, __ccgo_ts+2508, libc.VaList(bp+48, v38, qbe.x_optab[int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0))].name))
			}
			v39 = *(*_Ref)(unsafe.Pointer(bp))
			v40 = v39
			v41 = _Ref{}
			v42 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v40)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v41)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v40)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v41)) + 0))&0xfffffff8>>3)))
			goto _43
		_43:
			if v42 != 0 {
				v44 = -int32(1)
				goto _45
			}
			v44 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v39)) + 0)) & 0x7 >> 0))
			goto _45
		_45:
			if v44 == -int32(1) && k != int32(_Kx) {
				if n == uint32(1) {
					v46 = __ccgo_ts + 2495
				} else {
					v46 = __ccgo_ts + 2502
				}
				x_err(tls, qbe, __ccgo_ts+2537, libc.VaList(bp+48, v46, qbe.x_optab[int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0))].name))
			}
			if !(s_usecheck(tls, qbe, *(*_Ref)(unsafe.Pointer(bp)), k, fn) != 0) {
				if n == uint32(1) {
					v47 = __ccgo_ts + 2495
				} else {
					v47 = __ccgo_ts + 2502
				}
				x_err(tls, qbe, __ccgo_ts+2562, libc.VaList(bp+48, v47, t, qbe.x_optab[int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0))].name))
			}
			goto _23
		_23:
			n++
		}
		goto _22
	_22:
		i += 16
	}
	*(*_Ref)(unsafe.Pointer(bp)) = (*_Blk)(unsafe.Pointer(b)).jmp.arg
	if uint32((*_Blk)(unsafe.Pointer(b)).jmp.type1)-uint32(_Jretw) <= uint32(int32(_Jret0)-int32(_Jretw)) {
		if int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) == int32(_Jretc) {
			k = int32(_Kl)
		} else {
			if int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) >= int32(_Jretsb) {
				k = int32(_Kw)
			} else {
				k = int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) - int32(_Jretw)
			}
		}
		if !(s_usecheck(tls, qbe, *(*_Ref)(unsafe.Pointer(bp)), k, fn) != 0) {
			goto JErr
		}
	}
	if !(int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) == int32(_Jjnz) && !(s_usecheck(tls, qbe, *(*_Ref)(unsafe.Pointer(bp)), int32(_Kw), fn) != 0)) {
		goto _48
	}
JErr:
	x_err(tls, qbe, __ccgo_ts+2601, libc.VaList(bp+48, (*_Fn)(unsafe.Pointer(fn)).tmp+uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*192, b+180))
_48:
	if (*_Blk)(unsafe.Pointer(b)).s1 != 0 && int32((*_Blk)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b)).s1)).jmp.type1) == int32(_Jxxx) {
		x_err(tls, qbe, __ccgo_ts+2650, libc.VaList(bp+48, (*_Blk)(unsafe.Pointer(b)).s1+180))
	}
	if (*_Blk)(unsafe.Pointer(b)).s2 != 0 && int32((*_Blk)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b)).s2)).jmp.type1) == int32(_Jxxx) {
		x_err(tls, qbe, __ccgo_ts+2650, libc.VaList(bp+48, (*_Blk)(unsafe.Pointer(b)).s2+180))
	}
	goto _12
_12:
	b = (*_Blk)(unsafe.Pointer(b)).link
	goto _13
	goto _11
_11:
}

func s_parsefn(tls *libc.TLS, qbe *QBE, lnk uintptr) (r uintptr) {
	var b uintptr
	var i int32
	var ps _PState
	_, _, _ = b, i, ps
	qbe.s_curb = uintptr(0)
	qbe.s_nblk = 0
	qbe.x_curi = uintptr(unsafe.Pointer(&qbe.x_insb))
	qbe.s_curf = x_alloc(tls, qbe, uint64(184))
	(*_Fn)(unsafe.Pointer(qbe.s_curf)).ntmp = 0
	(*_Fn)(unsafe.Pointer(qbe.s_curf)).ncon = int32(2)
	(*_Fn)(unsafe.Pointer(qbe.s_curf)).tmp = x_vnew(tls, qbe, uint64((*_Fn)(unsafe.Pointer(qbe.s_curf)).ntmp), uint64(192), int32(_PFn))
	(*_Fn)(unsafe.Pointer(qbe.s_curf)).con = x_vnew(tls, qbe, uint64((*_Fn)(unsafe.Pointer(qbe.s_curf)).ncon), uint64(32), int32(_PFn))
	i = 0
	for {
		if !(i < int32(_Tmp0)) {
			break
		}
		if qbe.x_T.fpr0 <= i && i < qbe.x_T.fpr0+qbe.x_T.nfpr {
			x_newtmp(tls, qbe, uintptr(0), int32(_Kd), qbe.s_curf)
		} else {
			x_newtmp(tls, qbe, uintptr(0), int32(_Kl), qbe.s_curf)
		}
		goto _1
	_1:
		i++
	}
	(*(*_Con)(unsafe.Pointer((*_Fn)(unsafe.Pointer(qbe.s_curf)).con))).type1 = int32(_CBits)
	*(*_int64_t)(unsafe.Pointer((*_Fn)(unsafe.Pointer(qbe.s_curf)).con + 16)) = libc.Int64FromUint32(0xdeaddead) /* UNDEF */
	(*(*_Con)(unsafe.Pointer((*_Fn)(unsafe.Pointer(qbe.s_curf)).con + 1*32))).type1 = int32(_CBits)
	(*_Fn)(unsafe.Pointer(qbe.s_curf)).lnk = *(*_Lnk)(unsafe.Pointer(lnk))
	qbe.s_blink = qbe.s_curf
	(*_Fn)(unsafe.Pointer(qbe.s_curf)).retty = int32(_Kx)
	if s_peek(tls, qbe) != int32(_Tglo) {
		qbe.s_rcls = s_parsecls(tls, qbe, qbe.s_curf+48)
	} else {
		qbe.s_rcls = int32(_K0)
	}
	if s_next(tls, qbe) != int32(_Tglo) {
		x_err(tls, qbe, __ccgo_ts+2678, 0)
	}
	libc.Xstrncpy(tls, qbe.s_curf+78, qbe.s_tokval.str, uint64(int32(_NString)-libc.Int32FromInt32(1)))
	(*_Fn)(unsafe.Pointer(qbe.s_curf)).vararg = int8(s_parserefl(tls, qbe, 0))
	if s_nextnl(tls, qbe) != int32(_Tlbrace) {
		x_err(tls, qbe, __ccgo_ts+2701, 0)
	}
	ps = int32(_PLbl)
	for cond := true; cond; cond = int32(ps) != int32(_PEnd) {
		ps = s_parseline(tls, qbe, ps)
	}
	if !(qbe.s_curb != 0) {
		x_err(tls, qbe, __ccgo_ts+2733, 0)
	}
	if int32((*_Blk)(unsafe.Pointer(qbe.s_curb)).jmp.type1) == int32(_Jxxx) {
		x_err(tls, qbe, __ccgo_ts+2748, 0)
	}
	(*_Fn)(unsafe.Pointer(qbe.s_curf)).mem = x_vnew(tls, qbe, uint64(0), uint64(48), int32(_PFn))
	(*_Fn)(unsafe.Pointer(qbe.s_curf)).nmem = 0
	(*_Fn)(unsafe.Pointer(qbe.s_curf)).nblk = uint32(uint32(qbe.s_nblk))
	(*_Fn)(unsafe.Pointer(qbe.s_curf)).rpo = uintptr(0)
	b = uintptr(0)
	for {
		if !(b != 0) {
			break
		}
		(*_Blk)(unsafe.Pointer(b)).dlink = uintptr(0)
		goto _2
	_2:
		b = (*_Blk)(unsafe.Pointer(b)).link
	} /* was trashed by findblk() */
	i = 0
	for {
		if !(i < int32(_BMask)+libc.Int32FromInt32(1)) {
			break
		}
		qbe.s_blkh[i] = uintptr(0)
		goto _3
	_3:
		i++
	}
	libc.Xmemset(tls, uintptr(unsafe.Pointer(&qbe.s_tmph)), 0, uint64(65536))
	s_typecheck(tls, qbe, qbe.s_curf)
	return qbe.s_curf
}

func s_parsefields(tls *libc.TLS, qbe *QBE, fld uintptr, ty uintptr, t int32) {
	var a, al, c, n, type1 int32
	var s, sz _uint64_t
	var ty1 uintptr
	_, _, _, _, _, _, _, _ = a, al, c, n, s, sz, ty1, type1
	n = 0
	sz = uint64(0)
	al = (*_Typ)(unsafe.Pointer(ty)).align
	for t != int32(_Trbrace) {
		ty1 = uintptr(0)
		switch t {
		default:
			x_err(tls, qbe, __ccgo_ts+2771, 0)
			fallthrough
		case int32(_Td):
			type1 = int32(_Fd)
			s = uint64(8)
			a = int32(3)
		case int32(_Tl):
			type1 = int32(_Fl)
			s = uint64(8)
			a = int32(3)
		case int32(_Ts):
			type1 = int32(_Fs)
			s = uint64(4)
			a = int32(2)
		case int32(_Tw):
			type1 = int32(_Fw)
			s = uint64(4)
			a = int32(2)
		case int32(_Th):
			type1 = int32(_Fh)
			s = uint64(2)
			a = int32(1)
		case int32(_Tb):
			type1 = int32(_Fb)
			s = uint64(1)
			a = 0
		case int32(_Ttyp):
			type1 = int32(_FTyp)
			ty1 = qbe.x_typ + uintptr(s_findtyp(tls, qbe, int32(qbe.s_ntyp-uint32(1))))*112
			s = (*_Typ)(unsafe.Pointer(ty1)).size
			a = (*_Typ)(unsafe.Pointer(ty1)).align
			break
		}
		if a > al {
			al = a
		}
		a = int32(1)<<a - int32(1)
		a = int32((sz+uint64(uint64(a)))&uint64(^a) - sz)
		if a != 0 {
			if n < int32(_NField) {
				/* padding */
				(*(*_Field)(unsafe.Pointer(fld + uintptr(n)*8))).type1 = int32(_FPad)
				(*(*_Field)(unsafe.Pointer(fld + uintptr(n)*8))).len1 = uint32(uint32(a))
				n++
			}
		}
		t = s_nextnl(tls, qbe)
		if t == int32(_Tint) {
			c = int32(qbe.s_tokval.num)
			t = s_nextnl(tls, qbe)
		} else {
			c = int32(1)
		}
		sz += uint64(uint64(a)) + uint64(uint64(c))*s
		if type1 == int32(_FTyp) {
			s = uint64((int64(int64(ty1)) - int64(int64(qbe.x_typ))) / 112)
		}
		for {
			if !(c > 0 && n < int32(_NField)) {
				break
			}
			(*(*_Field)(unsafe.Pointer(fld + uintptr(n)*8))).type1 = int32(type1)
			(*(*_Field)(unsafe.Pointer(fld + uintptr(n)*8))).len1 = uint32(uint32(s))
			goto _1
		_1:
			c--
			n++
		}
		if t != int32(_Tcomma) {
			break
		}
		t = s_nextnl(tls, qbe)
	}
	if t != int32(_Trbrace) {
		x_err(tls, qbe, __ccgo_ts+2801, 0)
	}
	(*(*_Field)(unsafe.Pointer(fld + uintptr(n)*8))).type1 = int32(_FEnd)
	a = int32(1) << al
	if sz < (*_Typ)(unsafe.Pointer(ty)).size {
		sz = (*_Typ)(unsafe.Pointer(ty)).size
	}
	(*_Typ)(unsafe.Pointer(ty)).size = (sz + uint64(uint64(a)) - uint64(1)) & uint64(-a)
	(*_Typ)(unsafe.Pointer(ty)).align = al
}

func s_parsetyp(tls *libc.TLS, qbe *QBE) {
	var al, t int32
	var n, v1, v4, v5 _uint
	var ty, p3 uintptr
	_, _, _, _, _, _, _, _ = al, n, t, ty, v1, v4, v5, p3
	/* be careful if extending the syntax
	 * to handle nested types, any pointer
	 * held to typ[] might be invalidated!
	 */
	x_vgrow(tls, qbe, uintptr(unsafe.Pointer(&qbe.x_typ)), uint64(qbe.s_ntyp+uint32(1)))
	v1 = qbe.s_ntyp
	qbe.s_ntyp++
	ty = qbe.x_typ + uintptr(v1)*112
	(*_Typ)(unsafe.Pointer(ty)).isdark = 0
	(*_Typ)(unsafe.Pointer(ty)).isunion = 0
	(*_Typ)(unsafe.Pointer(ty)).align = -int32(1)
	(*_Typ)(unsafe.Pointer(ty)).size = uint64(0)
	if s_nextnl(tls, qbe) != int32(_Ttyp) || s_nextnl(tls, qbe) != int32(_Teq) {
		x_err(tls, qbe, __ccgo_ts+2817, 0)
	}
	libc.Xstrcpy(tls, ty, qbe.s_tokval.str)
	t = s_nextnl(tls, qbe)
	if t == int32(_Talign) {
		if s_nextnl(tls, qbe) != int32(_Tint) {
			x_err(tls, qbe, __ccgo_ts+2847, 0)
		}
		al = 0
		for {
			p3 = uintptr(unsafe.Pointer(&qbe.s_tokval)) + 24
			*(*_int64_t)(unsafe.Pointer(p3)) /= int64(2)
			if !(*(*_int64_t)(unsafe.Pointer(p3)) != 0) {
				break
			}
			goto _2
		_2:
			al++
		}
		(*_Typ)(unsafe.Pointer(ty)).align = al
		t = s_nextnl(tls, qbe)
	}
	if t != int32(_Tlbrace) {
		x_err(tls, qbe, __ccgo_ts+2866, 0)
	}
	t = s_nextnl(tls, qbe)
	if t == int32(_Tint) {
		(*_Typ)(unsafe.Pointer(ty)).isdark = int8(1)
		(*_Typ)(unsafe.Pointer(ty)).size = uint64(qbe.s_tokval.num)
		if (*_Typ)(unsafe.Pointer(ty)).align == -int32(1) {
			x_err(tls, qbe, __ccgo_ts+2894, 0)
		}
		if s_nextnl(tls, qbe) != int32(_Trbrace) {
			x_err(tls, qbe, __ccgo_ts+2920, 0)
		}
		return
	}
	n = uint32(0)
	(*_Typ)(unsafe.Pointer(ty)).fields = x_vnew(tls, qbe, uint64(1), uint64(264), int32(_PHeap))
	if t == int32(_Tlbrace) {
		(*_Typ)(unsafe.Pointer(ty)).isunion = int8(1)
		for cond := true; cond; cond = t != int32(_Trbrace) {
			if t != int32(_Tlbrace) {
				x_err(tls, qbe, __ccgo_ts+2931, 0)
			}
			x_vgrow(tls, qbe, ty+104, uint64(n+uint32(1)))
			v4 = n
			n++
			s_parsefields(tls, qbe, (*_Typ)(unsafe.Pointer(ty)).fields+uintptr(v4)*264, ty, s_nextnl(tls, qbe))
			t = s_nextnl(tls, qbe)
		}
	} else {
		v5 = n
		n++
		s_parsefields(tls, qbe, (*_Typ)(unsafe.Pointer(ty)).fields+uintptr(v5)*264, ty, t)
	}
	(*_Typ)(unsafe.Pointer(ty)).nunion = n
}

func s_parsedatref(tls *libc.TLS, qbe *QBE, d uintptr) {
	var t int32
	_ = t
	(*_Dat)(unsafe.Pointer(d)).isref = int8(1)
	(*(*struct {
		name uintptr
		off  _int64_t
	})(unsafe.Pointer(d + 24))).name = qbe.s_tokval.str
	(*(*struct {
		name uintptr
		off  _int64_t
	})(unsafe.Pointer(d + 24))).off = 0
	t = s_peek(tls, qbe)
	if t == int32(_Tplus) {
		s_next(tls, qbe)
		if s_next(tls, qbe) != int32(_Tint) {
			x_err(tls, qbe, __ccgo_ts+2952, 0)
		}
		(*(*struct {
			name uintptr
			off  _int64_t
		})(unsafe.Pointer(d + 24))).off = qbe.s_tokval.num
	}
}

func s_parsedatstr(tls *libc.TLS, qbe *QBE, d uintptr) {
	(*_Dat)(unsafe.Pointer(d)).isstr = int8(1)
	*(*uintptr)(unsafe.Pointer(&(*_Dat)(unsafe.Pointer(d)).u)) = qbe.s_tokval.str
}

func s_parsedat(tls *libc.TLS, qbe *QBE, cb uintptr, lnk uintptr) {
	bp := tls.Alloc(144)
	defer tls.Free(144)
	var t int32
	var _ /* d at bp+80 */ _Dat
	var _ /* name at bp+0 */ [80]int8
	_ = t
	*(*[80]int8)(unsafe.Pointer(bp)) = [80]int8{}
	if s_nextnl(tls, qbe) != int32(_Tglo) || s_nextnl(tls, qbe) != int32(_Teq) {
		x_err(tls, qbe, __ccgo_ts+2986, 0)
	}
	libc.Xstrncpy(tls, bp, qbe.s_tokval.str, uint64(int32(_NString)-libc.Int32FromInt32(1)))
	t = s_nextnl(tls, qbe)
	(*_Lnk)(unsafe.Pointer(lnk)).align = int8(8)
	if t == int32(_Talign) {
		if s_nextnl(tls, qbe) != int32(_Tint) {
			x_err(tls, qbe, __ccgo_ts+2847, 0)
		}
		(*_Lnk)(unsafe.Pointer(lnk)).align = int8(qbe.s_tokval.num)
		t = s_nextnl(tls, qbe)
	}
	(*(*_Dat)(unsafe.Pointer(bp + 80))).type1 = int32(_DStart)
	(*(*_Dat)(unsafe.Pointer(bp + 80))).name = bp
	(*(*_Dat)(unsafe.Pointer(bp + 80))).lnk = lnk
	(*(*func(*libc.TLS, *QBE, uintptr))(unsafe.Pointer(&struct{ uintptr }{cb})))(tls, qbe, bp+80)
	if t != int32(_Tlbrace) {
		x_err(tls, qbe, __ccgo_ts+3013, 0)
	}
	for {
		switch s_nextnl(tls, qbe) {
		default:
			x_err(tls, qbe, __ccgo_ts+3046, libc.VaList(bp+136, int32(qbe.s_tokval.chr)))
			fallthrough
		case int32(_Trbrace):
			goto Done
		case int32(_Tl):
			(*(*_Dat)(unsafe.Pointer(bp + 80))).type1 = int32(_DL)
		case int32(_Tw):
			(*(*_Dat)(unsafe.Pointer(bp + 80))).type1 = int32(_DW)
		case int32(_Th):
			(*(*_Dat)(unsafe.Pointer(bp + 80))).type1 = int32(_DH)
		case int32(_Tb):
			(*(*_Dat)(unsafe.Pointer(bp + 80))).type1 = int32(_DB)
		case int32(_Ts):
			(*(*_Dat)(unsafe.Pointer(bp + 80))).type1 = int32(_DW)
		case int32(_Td):
			(*(*_Dat)(unsafe.Pointer(bp + 80))).type1 = int32(_DL)
		case int32(_Tz):
			(*(*_Dat)(unsafe.Pointer(bp + 80))).type1 = int32(_DZ)
			break
		}
		t = s_nextnl(tls, qbe)
		for cond := true; cond; cond = t == int32(_Tint) || t == int32(_Tflts) || t == int32(_Tfltd) || t == int32(_Tstr) || t == int32(_Tglo) {
			(*(*_Dat)(unsafe.Pointer(bp + 80))).isstr = 0
			(*(*_Dat)(unsafe.Pointer(bp + 80))).isref = 0
			libc.Xmemset(tls, bp+80+24, 0, uint64(16))
			if t == int32(_Tflts) {
				*(*float32)(unsafe.Pointer(bp + 80 + 24)) = qbe.s_tokval.flts
			} else {
				if t == int32(_Tfltd) {
					*(*float64)(unsafe.Pointer(bp + 80 + 24)) = qbe.s_tokval.fltd
				} else {
					if t == int32(_Tint) {
						*(*_int64_t)(unsafe.Pointer(bp + 80 + 24)) = qbe.s_tokval.num
					} else {
						if t == int32(_Tglo) {
							s_parsedatref(tls, qbe, bp+80)
						} else {
							if t == int32(_Tstr) {
								s_parsedatstr(tls, qbe, bp+80)
							} else {
								x_err(tls, qbe, __ccgo_ts+3080, 0)
							}
						}
					}
				}
			}
			(*(*func(*libc.TLS, *QBE, uintptr))(unsafe.Pointer(&struct{ uintptr }{cb})))(tls, qbe, bp+80)
			t = s_nextnl(tls, qbe)
		}
		if t == int32(_Trbrace) {
			break
		}
		if t != int32(_Tcomma) {
			x_err(tls, qbe, __ccgo_ts+2801, 0)
		}
		goto _1
	_1:
	}
Done:
	(*(*_Dat)(unsafe.Pointer(bp + 80))).type1 = int32(_DEnd)
	(*(*func(*libc.TLS, *QBE, uintptr))(unsafe.Pointer(&struct{ uintptr }{cb})))(tls, qbe, bp+80)
}

func s_parselnk(tls *libc.TLS, qbe *QBE, lnk uintptr) (r int32) {
	var haslnk, t, v2 int32
	_, _, _ = haslnk, t, v2
	haslnk = 0
	for {
		v2 = s_nextnl(tls, qbe)
		t = v2
		switch v2 {
		case int32(_Texport):
			(*_Lnk)(unsafe.Pointer(lnk)).export = int8(1)
		case int32(_Tthread):
			(*_Lnk)(unsafe.Pointer(lnk)).thread = int8(1)
		case int32(_Tsection):
			if (*_Lnk)(unsafe.Pointer(lnk)).sec != 0 {
				x_err(tls, qbe, __ccgo_ts+3106, 0)
			}
			if s_next(tls, qbe) != int32(_Tstr) {
				x_err(tls, qbe, __ccgo_ts+3131, 0)
			}
			(*_Lnk)(unsafe.Pointer(lnk)).sec = qbe.s_tokval.str
			if s_peek(tls, qbe) == int32(_Tstr) {
				s_next(tls, qbe)
				(*_Lnk)(unsafe.Pointer(lnk)).secf = qbe.s_tokval.str
			}
		default:
			if t == int32(_Tfunc) && (*_Lnk)(unsafe.Pointer(lnk)).thread != 0 {
				x_err(tls, qbe, __ccgo_ts+3155, 0)
			}
			if haslnk != 0 && t != int32(_Tdata) && t != int32(_Tfunc) {
				x_err(tls, qbe, __ccgo_ts+3189, 0)
			}
			return t
		}
		goto _1
	_1:
		haslnk = int32(1)
	}
	return r
}

func x_parse(tls *libc.TLS, qbe *QBE, f uintptr, path uintptr, dbgfile uintptr, data uintptr, func1 uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var n _uint
	var _ /* lnk at bp+0 */ _Lnk
	_ = n
	s_lexinit(tls, qbe)
	qbe.s_inf = f
	qbe.s_inpath = path
	qbe.s_lnum = int32(1)
	qbe.s_thead = int32(_Txxx)
	qbe.s_ntyp = uint32(0)
	qbe.x_typ = x_vnew(tls, qbe, uint64(0), uint64(112), int32(_PHeap))
	for {
		*(*_Lnk)(unsafe.Pointer(bp)) = _Lnk{}
		switch s_parselnk(tls, qbe, bp) {
		default:
			goto _2
		case int32(_Tdbgfile):
			goto _3
		case int32(_Tfunc):
			goto _4
		case int32(_Tdata):
			goto _5
		case int32(_Ttype):
			goto _6
		case int32(_Teof):
			goto _7
		}
		goto _8
	_2:
		x_err(tls, qbe, __ccgo_ts+3225, 0)
	_3:
		s_expect(tls, qbe, int32(_Tstr))
		(*(*func(*libc.TLS, *QBE, uintptr))(unsafe.Pointer(&struct{ uintptr }{dbgfile})))(tls, qbe, qbe.s_tokval.str)
		goto _8
	_4:
		(*(*func(*libc.TLS, *QBE, uintptr))(unsafe.Pointer(&struct{ uintptr }{func1})))(tls, qbe, s_parsefn(tls, qbe, bp))
		goto _8
	_5:
		s_parsedat(tls, qbe, data, bp)
		goto _8
	_6:
		s_parsetyp(tls, qbe)
		goto _8
	_7:
		n = uint32(0)
	_11:
		if !(n < qbe.s_ntyp) {
			goto _9
		}
		if (*(*_Typ)(unsafe.Pointer(qbe.x_typ + uintptr(n)*112))).nunion != 0 {
			x_vfree(tls, qbe, (*(*_Typ)(unsafe.Pointer(qbe.x_typ + uintptr(n)*112))).fields)
		}
		goto _10
	_10:
		n++
		goto _11
		goto _9
	_9:
		x_vfree(tls, qbe, qbe.x_typ)
		return
	_8:
		goto _1
	_1:
	}
}

func s_printcon(tls *libc.TLS, qbe *QBE, c uintptr, f uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	switch (*_Con)(unsafe.Pointer(c)).type1 {
	case int32(_CUndef):
	case int32(_CAddr):
		if (*_Con)(unsafe.Pointer(c)).sym.type1 == int32(_SThr) {
			libc.Xfprintf(tls, f, __ccgo_ts+3255, 0)
		}
		libc.Xfprintf(tls, f, __ccgo_ts+3263, libc.VaList(bp+8, x_str(tls, qbe, (*_Con)(unsafe.Pointer(c)).sym.id)))
		if *(*_int64_t)(unsafe.Pointer(c + 16)) != 0 {
			libc.Xfprintf(tls, f, __ccgo_ts+3267, libc.VaList(bp+8, *(*_int64_t)(unsafe.Pointer(c + 16))))
		}
	case int32(_CBits):
		if int32((*_Con)(unsafe.Pointer(c)).flt) == int32(1) {
			libc.Xfprintf(tls, f, __ccgo_ts+3272, libc.VaList(bp+8, float64(*(*float32)(unsafe.Pointer(&(*_Con)(unsafe.Pointer(c)).bits)))))
		} else {
			if int32((*_Con)(unsafe.Pointer(c)).flt) == int32(2) {
				libc.Xfprintf(tls, f, __ccgo_ts+3277, libc.VaList(bp+8, *(*float64)(unsafe.Pointer(c + 16))))
			} else {
				libc.Xfprintf(tls, f, __ccgo_ts+3283, libc.VaList(bp+8, *(*_int64_t)(unsafe.Pointer(c + 16))))
			}
		}
		break
	}
}

func x_printref(tls *libc.TLS, qbe *QBE, _r _Ref, fn uintptr, f uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var i, v10, v12, v16, v20, v22, v4, v6 int32
	var m uintptr
	var v1, v14, v15, v18, v19, v2, v3, v8, v9 _Ref
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = i, m, v1, v10, v12, v14, v15, v16, v18, v19, v2, v20, v22, v3, v4, v6, v8, v9
	v1 = *(*_Ref)(unsafe.Pointer(bp))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	switch v6 {
	case int32(_RTmp):
		if int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)) < int32(_Tmp0) {
			libc.Xfprintf(tls, f, __ccgo_ts+3287, libc.VaList(bp+16, int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3))))
		} else {
			libc.Xfprintf(tls, f, __ccgo_ts+3291, libc.VaList(bp+16, (*_Fn)(unsafe.Pointer(fn)).tmp+uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*192))
		}
	case int32(_RCon):
		v8 = *(*_Ref)(unsafe.Pointer(bp))
		v9 = _Ref{
			__ccgo0: uint32(_RCon)&0x7<<0 | libc.Uint32FromInt32(0)&0x1fffffff<<3,
		}
		v10 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0xfffffff8>>3)))
		goto _11
	_11:
		if v10 != 0 {
			libc.Xfprintf(tls, f, __ccgo_ts+3296, 0)
		} else {
			s_printcon(tls, qbe, (*_Fn)(unsafe.Pointer(fn)).con+uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*32, f)
		}
	case int32(_RSlot):
		v12 = int32(int64(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&*(*_Ref)(unsafe.Pointer(bp)))) + 0))&0xfffffff8>>3)))<<libc.Int32FromInt32(3)) >> int32(3)
		goto _13
	_13:
		libc.Xfprintf(tls, f, __ccgo_ts+3302, libc.VaList(bp+16, v12))
	case int32(_RCall):
		libc.Xfprintf(tls, f, __ccgo_ts+3306, libc.VaList(bp+16, int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3))))
	case int32(_RType):
		libc.Xfprintf(tls, f, __ccgo_ts+3311, libc.VaList(bp+16, qbe.x_typ+uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*112))
	case int32(_RMem):
		i = 0
		m = (*_Fn)(unsafe.Pointer(fn)).mem + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*48
		libc.Xfputc(tls, int32('['), f)
		if (*_Mem)(unsafe.Pointer(m)).offset.type1 != int32(_CUndef) {
			s_printcon(tls, qbe, m, f)
			i = int32(1)
		}
		v14 = (*_Mem)(unsafe.Pointer(m)).base
		v15 = _Ref{}
		v16 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v14)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v14)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0))&0xfffffff8>>3)))
		goto _17
	_17:
		if !(v16 != 0) {
			if i != 0 {
				libc.Xfprintf(tls, f, __ccgo_ts+3315, 0)
			}
			x_printref(tls, qbe, (*_Mem)(unsafe.Pointer(m)).base, fn, f)
			i = int32(1)
		}
		v18 = (*_Mem)(unsafe.Pointer(m)).index
		v19 = _Ref{}
		v20 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v18)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v19)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v18)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v19)) + 0))&0xfffffff8>>3)))
		goto _21
	_21:
		if !(v20 != 0) {
			if i != 0 {
				libc.Xfprintf(tls, f, __ccgo_ts+3315, 0)
			}
			libc.Xfprintf(tls, f, __ccgo_ts+3319, libc.VaList(bp+16, (*_Mem)(unsafe.Pointer(m)).scale))
			x_printref(tls, qbe, (*_Mem)(unsafe.Pointer(m)).index, fn, f)
		}
		libc.Xfputc(tls, int32(']'), f)
	case int32(_RInt):
		v22 = int32(int64(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&*(*_Ref)(unsafe.Pointer(bp)))) + 0))&0xfffffff8>>3)))<<libc.Int32FromInt32(3)) >> int32(3)
		goto _23
	_23:
		libc.Xfprintf(tls, f, __ccgo_ts+3325, libc.VaList(bp+16, v22))
		break
	}
}

func x_printfn(tls *libc.TLS, qbe *QBE, fn uintptr, f uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var b, i, p uintptr
	var n _uint
	var v11, v12, v15, v16, v19, v20, v23, v24, v6, v7 _Ref
	var v13, v17, v21, v25, v8 int32
	var v27 bool
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b, i, n, p, v11, v12, v13, v15, v16, v17, v19, v20, v21, v23, v24, v25, v27, v6, v7, v8
	libc.Xfprintf(tls, f, __ccgo_ts+3497, libc.VaList(bp+8, fn+78))
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		libc.Xfprintf(tls, f, __ccgo_ts+3515, libc.VaList(bp+8, b+180))
		p = (*_Blk)(unsafe.Pointer(b)).phi
		for {
			if !(p != 0) {
				break
			}
			libc.Xfprintf(tls, f, __ccgo_ts+3520, 0)
			x_printref(tls, qbe, (*_Phi)(unsafe.Pointer(p)).to, fn, f)
			libc.Xfprintf(tls, f, __ccgo_ts+3522, libc.VaList(bp+8, int32(qbe.s_ktoc[(*_Phi)(unsafe.Pointer(p)).cls])))
			if !((*_Phi)(unsafe.Pointer(p)).narg != 0) {
				libc.X__assert_fail(tls, __ccgo_ts+3532, __ccgo_ts+1475, uint32(1313), uintptr(unsafe.Pointer(&qbe.s___func__14)))
			}
			n = uint32(0)
			for {
				libc.Xfprintf(tls, f, __ccgo_ts+3540, libc.VaList(bp+8, *(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).blk + uintptr(n)*8))+180))
				x_printref(tls, qbe, *(*_Ref)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).arg + uintptr(n)*4)), fn, f)
				if n == (*_Phi)(unsafe.Pointer(p)).narg-uint32(1) {
					libc.Xfprintf(tls, f, __ccgo_ts+113, 0)
					break
				} else {
					libc.Xfprintf(tls, f, __ccgo_ts+3545, 0)
				}
				goto _4
			_4:
				n++
			}
			goto _2
		_2:
			p = (*_Phi)(unsafe.Pointer(p)).link
		}
		i = (*_Blk)(unsafe.Pointer(b)).ins
		for {
			if !(i < (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
				break
			}
			libc.Xfprintf(tls, f, __ccgo_ts+3520, 0)
			v6 = (*_Ins)(unsafe.Pointer(i)).to
			v7 = _Ref{}
			v8 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0xfffffff8>>3)))
			goto _9
		_9:
			if !(v8 != 0) {
				x_printref(tls, qbe, (*_Ins)(unsafe.Pointer(i)).to, fn, f)
				libc.Xfprintf(tls, f, __ccgo_ts+3548, libc.VaList(bp+8, int32(qbe.s_ktoc[int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30))])))
			}
			if !(qbe.x_optab[int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0))].name != 0) {
				libc.X__assert_fail(tls, __ccgo_ts+3554, __ccgo_ts+1475, uint32(1330), uintptr(unsafe.Pointer(&qbe.s___func__14)))
			}
			libc.Xfprintf(tls, f, __ccgo_ts+3572, libc.VaList(bp+8, qbe.x_optab[int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0))].name))
			v11 = (*_Ins)(unsafe.Pointer(i)).to
			v12 = _Ref{}
			v13 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v12)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v12)) + 0))&0xfffffff8>>3)))
			goto _14
		_14:
			if v13 != 0 {
				switch int32(_uint(*(*uint32)(unsafe.Pointer(i + 0)) & 0x3fffffff >> 0)) {
				case int32(_Oarg):
					fallthrough
				case int32(_Oswap):
					fallthrough
				case int32(_Oxcmp):
					fallthrough
				case int32(_Oacmp):
					fallthrough
				case int32(_Oacmn):
					fallthrough
				case int32(_Oafcmp):
					fallthrough
				case int32(_Oxtest):
					fallthrough
				case int32(_Oxdiv):
					fallthrough
				case int32(_Oxidiv):
					libc.Xfputc(tls, int32(qbe.s_ktoc[int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30))]), f)
				}
			}
			v15 = *(*_Ref)(unsafe.Pointer(i + 8))
			v16 = _Ref{}
			v17 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0xfffffff8>>3)))
			goto _18
		_18:
			if !(v17 != 0) {
				libc.Xfprintf(tls, f, __ccgo_ts+3575, 0)
				x_printref(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8)), fn, f)
			}
			v19 = *(*_Ref)(unsafe.Pointer(i + 8 + 1*4))
			v20 = _Ref{}
			v21 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v19)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v20)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v19)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v20)) + 0))&0xfffffff8>>3)))
			goto _22
		_22:
			if !(v21 != 0) {
				libc.Xfprintf(tls, f, __ccgo_ts+3545, 0)
				x_printref(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8 + 1*4)), fn, f)
			}
			libc.Xfprintf(tls, f, __ccgo_ts+113, 0)
			goto _5
		_5:
			i += 16
		}
		switch int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) {
		case int32(_Jret0):
			fallthrough
		case int32(_Jretsb):
			fallthrough
		case int32(_Jretub):
			fallthrough
		case int32(_Jretsh):
			fallthrough
		case int32(_Jretuh):
			fallthrough
		case int32(_Jretw):
			fallthrough
		case int32(_Jretl):
			fallthrough
		case int32(_Jrets):
			fallthrough
		case int32(_Jretd):
			fallthrough
		case int32(_Jretc):
			libc.Xfprintf(tls, f, __ccgo_ts+3577, libc.VaList(bp+8, qbe.s_jtoa[(*_Blk)(unsafe.Pointer(b)).jmp.type1]))
			if v27 = int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) != int32(_Jret0); !v27 {
				v23 = (*_Blk)(unsafe.Pointer(b)).jmp.arg
				v24 = _Ref{}
				v25 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v23)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v24)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v23)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v24)) + 0))&0xfffffff8>>3)))
				goto _26
			_26:
			}
			if v27 || !(v25 != 0) {
				libc.Xfprintf(tls, f, __ccgo_ts+3575, 0)
				x_printref(tls, qbe, (*_Blk)(unsafe.Pointer(b)).jmp.arg, fn, f)
			}
			if int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) == int32(_Jretc) {
				libc.Xfprintf(tls, f, __ccgo_ts+3581, libc.VaList(bp+8, qbe.x_typ+uintptr((*_Fn)(unsafe.Pointer(fn)).retty)*112))
			}
			libc.Xfprintf(tls, f, __ccgo_ts+113, 0)
		case int32(_Jhlt):
			libc.Xfprintf(tls, f, __ccgo_ts+3587, 0)
		case int32(_Jjmp):
			if (*_Blk)(unsafe.Pointer(b)).s1 != (*_Blk)(unsafe.Pointer(b)).link {
				libc.Xfprintf(tls, f, __ccgo_ts+3593, libc.VaList(bp+8, (*_Blk)(unsafe.Pointer(b)).s1+180))
			}
		default:
			libc.Xfprintf(tls, f, __ccgo_ts+3603, libc.VaList(bp+8, qbe.s_jtoa[(*_Blk)(unsafe.Pointer(b)).jmp.type1]))
			if int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) == int32(_Jjnz) {
				x_printref(tls, qbe, (*_Blk)(unsafe.Pointer(b)).jmp.arg, fn, f)
				libc.Xfprintf(tls, f, __ccgo_ts+3545, 0)
			}
			if !((*_Blk)(unsafe.Pointer(b)).s1 != 0 && (*_Blk)(unsafe.Pointer(b)).s2 != 0) {
				libc.X__assert_fail(tls, __ccgo_ts+3608, __ccgo_ts+1475, uint32(1388), uintptr(unsafe.Pointer(&qbe.s___func__14)))
			}
			libc.Xfprintf(tls, f, __ccgo_ts+3623, libc.VaList(bp+8, (*_Blk)(unsafe.Pointer(b)).s1+180, (*_Blk)(unsafe.Pointer(b)).s2+180))
			break
		}
		goto _1
	_1:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	libc.Xfprintf(tls, f, __ccgo_ts+3633, 0)
}

// C documentation
//
//	/* eliminate sub-word abi op
//	 * variants for targets that
//	 * treat char/short/... as
//	 * words with arbitrary high
//	 * bits
//	 */
func x_elimsb(tls *libc.TLS, qbe *QBE, fn uintptr) {
	var b, i uintptr
	_, _ = b, i
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		i = (*_Blk)(unsafe.Pointer(b)).ins
		for {
			if !(i < (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
				break
			}
			if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Oargsb) <= uint32(int32(_Oarguh)-int32(_Oargsb)) {
				libc.SetBitFieldPtr32Uint32(i+0, uint32(_Oarg), 0, 0x3fffffff)
			}
			if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Oparsb) <= uint32(int32(_Oparuh)-int32(_Oparsb)) {
				libc.SetBitFieldPtr32Uint32(i+0, uint32(_Opar), 0, 0x3fffffff)
			}
			goto _2
		_2:
			i += 16
		}
		if uint32((*_Blk)(unsafe.Pointer(b)).jmp.type1)-uint32(_Jretsb) <= uint32(int32(_Jretuh)-int32(_Jretsb)) {
			(*_Blk)(unsafe.Pointer(b)).jmp.type1 = int16(_Jretw)
		}
		goto _1
	_1:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
}

func x_newblk(tls *libc.TLS, qbe *QBE) (r uintptr) {
	var b uintptr
	_ = b
	b = x_alloc(tls, qbe, uint64(264))
	*(*_Blk)(unsafe.Pointer(b)) = qbe.s_z
	return b
}

func x_edgedel(tls *libc.TLS, qbe *QBE, bs uintptr, pbd uintptr) {
	var a _uint
	var bd, p uintptr
	var mult int32
	_, _, _, _ = a, bd, mult, p
	bd = *(*uintptr)(unsafe.Pointer(pbd))
	mult = int32(1) + libc.BoolInt32((*_Blk)(unsafe.Pointer(bs)).s1 == (*_Blk)(unsafe.Pointer(bs)).s2)
	*(*uintptr)(unsafe.Pointer(pbd)) = uintptr(0)
	if !(bd != 0) || mult > int32(1) {
		return
	}
	p = (*_Blk)(unsafe.Pointer(bd)).phi
	for {
		if !(p != 0) {
			break
		}
		a = uint32(0)
		for {
			if !(*(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).blk + uintptr(a)*8)) != bs) {
				break
			}
			if !(a+uint32(1) < (*_Phi)(unsafe.Pointer(p)).narg) {
				libc.X__assert_fail(tls, __ccgo_ts+3636, __ccgo_ts+3648, uint32(29), uintptr(unsafe.Pointer(&qbe.s___func__15)))
			}
			goto _2
		_2:
			a++
		}
		(*_Phi)(unsafe.Pointer(p)).narg--
		libc.Xmemmove(tls, (*_Phi)(unsafe.Pointer(p)).blk+uintptr(a)*8, (*_Phi)(unsafe.Pointer(p)).blk+uintptr(a+uint32(1))*8, uint64(8)*uint64((*_Phi)(unsafe.Pointer(p)).narg-a))
		libc.Xmemmove(tls, (*_Phi)(unsafe.Pointer(p)).arg+uintptr(a)*4, (*_Phi)(unsafe.Pointer(p)).arg+uintptr(a+uint32(1))*4, uint64(4)*uint64((*_Phi)(unsafe.Pointer(p)).narg-a))
		goto _1
	_1:
		p = (*_Phi)(unsafe.Pointer(p)).link
	}
	if (*_Blk)(unsafe.Pointer(bd)).npred != uint32(0) {
		a = uint32(0)
		for {
			if !(*(*uintptr)(unsafe.Pointer((*_Blk)(unsafe.Pointer(bd)).pred + uintptr(a)*8)) != bs) {
				break
			}
			if !(a+uint32(1) < (*_Blk)(unsafe.Pointer(bd)).npred) {
				libc.X__assert_fail(tls, __ccgo_ts+3654, __ccgo_ts+3648, uint32(38), uintptr(unsafe.Pointer(&qbe.s___func__15)))
			}
			goto _4
		_4:
			a++
		}
		(*_Blk)(unsafe.Pointer(bd)).npred--
		libc.Xmemmove(tls, (*_Blk)(unsafe.Pointer(bd)).pred+uintptr(a)*8, (*_Blk)(unsafe.Pointer(bd)).pred+uintptr(a+uint32(1))*8, uint64(8)*uint64((*_Blk)(unsafe.Pointer(bd)).npred-a))
	}
}

func s_addpred(tls *libc.TLS, qbe *QBE, bp uintptr, bc uintptr) {
	var v1 _uint
	var v2 uintptr
	_, _ = v1, v2
	if !((*_Blk)(unsafe.Pointer(bc)).pred != 0) {
		(*_Blk)(unsafe.Pointer(bc)).pred = x_alloc(tls, qbe, uint64((*_Blk)(unsafe.Pointer(bc)).npred)*uint64(8))
		(*_Blk)(unsafe.Pointer(bc)).visit = uint32(0)
	}
	v2 = bc + 60
	v1 = *(*_uint)(unsafe.Pointer(v2))
	*(*_uint)(unsafe.Pointer(v2))++
	*(*uintptr)(unsafe.Pointer((*_Blk)(unsafe.Pointer(bc)).pred + uintptr(v1)*8)) = bp
}

// C documentation
//
//	/* fill predecessors information in blocks */
func x_fillpreds(tls *libc.TLS, qbe *QBE, f uintptr) {
	var b uintptr
	_ = b
	b = (*_Fn)(unsafe.Pointer(f)).start
	for {
		if !(b != 0) {
			break
		}
		(*_Blk)(unsafe.Pointer(b)).npred = uint32(0)
		(*_Blk)(unsafe.Pointer(b)).pred = uintptr(0)
		goto _1
	_1:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	b = (*_Fn)(unsafe.Pointer(f)).start
	for {
		if !(b != 0) {
			break
		}
		if (*_Blk)(unsafe.Pointer(b)).s1 != 0 {
			(*_Blk)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b)).s1)).npred++
		}
		if (*_Blk)(unsafe.Pointer(b)).s2 != 0 && (*_Blk)(unsafe.Pointer(b)).s2 != (*_Blk)(unsafe.Pointer(b)).s1 {
			(*_Blk)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b)).s2)).npred++
		}
		goto _2
	_2:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	b = (*_Fn)(unsafe.Pointer(f)).start
	for {
		if !(b != 0) {
			break
		}
		if (*_Blk)(unsafe.Pointer(b)).s1 != 0 {
			s_addpred(tls, qbe, b, (*_Blk)(unsafe.Pointer(b)).s1)
		}
		if (*_Blk)(unsafe.Pointer(b)).s2 != 0 && (*_Blk)(unsafe.Pointer(b)).s2 != (*_Blk)(unsafe.Pointer(b)).s1 {
			s_addpred(tls, qbe, b, (*_Blk)(unsafe.Pointer(b)).s2)
		}
		goto _3
	_3:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
}

func s_rporec(tls *libc.TLS, qbe *QBE, b uintptr, x _uint) (r int32) {
	var s1, s2 uintptr
	_, _ = s1, s2
	if !(b != 0) || (*_Blk)(unsafe.Pointer(b)).id != -libc.Uint32FromUint32(1) {
		return int32(int32(x))
	}
	(*_Blk)(unsafe.Pointer(b)).id = uint32(1)
	s1 = (*_Blk)(unsafe.Pointer(b)).s1
	s2 = (*_Blk)(unsafe.Pointer(b)).s2
	if s1 != 0 && s2 != 0 && (*_Blk)(unsafe.Pointer(s1)).loop > (*_Blk)(unsafe.Pointer(s2)).loop {
		s1 = (*_Blk)(unsafe.Pointer(b)).s2
		s2 = (*_Blk)(unsafe.Pointer(b)).s1
	}
	x = uint32(s_rporec(tls, qbe, s1, x))
	x = uint32(s_rporec(tls, qbe, s2, x))
	(*_Blk)(unsafe.Pointer(b)).id = x
	if !(x != -libc.Uint32FromUint32(1)) {
		libc.X__assert_fail(tls, __ccgo_ts+3668, __ccgo_ts+3648, uint32(96), uintptr(unsafe.Pointer(&qbe.s___func__16)))
	}
	return int32(x - uint32(1))
}

// C documentation
//
//	/* fill the rpo information */
func x_fillrpo(tls *libc.TLS, qbe *QBE, f uintptr) {
	var b, p, v3 uintptr
	var n _uint
	_, _, _, _ = b, n, p, v3
	b = (*_Fn)(unsafe.Pointer(f)).start
	for {
		if !(b != 0) {
			break
		}
		(*_Blk)(unsafe.Pointer(b)).id = -libc.Uint32FromUint32(1)
		goto _1
	_1:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	n = uint32(int32(1) + s_rporec(tls, qbe, (*_Fn)(unsafe.Pointer(f)).start, (*_Fn)(unsafe.Pointer(f)).nblk-uint32(1)))
	*(*_uint)(unsafe.Pointer(f + 44)) -= n
	(*_Fn)(unsafe.Pointer(f)).rpo = x_alloc(tls, qbe, uint64((*_Fn)(unsafe.Pointer(f)).nblk)*uint64(8))
	p = f
	for {
		v3 = *(*uintptr)(unsafe.Pointer(p))
		b = v3
		if !(v3 != 0) {
			break
		}
		if (*_Blk)(unsafe.Pointer(b)).id == -libc.Uint32FromUint32(1) {
			x_edgedel(tls, qbe, b, b+32)
			x_edgedel(tls, qbe, b, b+40)
			*(*uintptr)(unsafe.Pointer(p)) = (*_Blk)(unsafe.Pointer(b)).link
		} else {
			*(*_uint)(unsafe.Pointer(b + 56)) -= n
			*(*uintptr)(unsafe.Pointer((*_Fn)(unsafe.Pointer(f)).rpo + uintptr((*_Blk)(unsafe.Pointer(b)).id)*8)) = b
			p = b + 48
		}
		goto _2
	_2:
	}
}

/* for dominators computation, read
 * "A Simple, Fast Dominance Algorithm"
 * by K. Cooper, T. Harvey, and K. Kennedy.
 */

func s_inter(tls *libc.TLS, qbe *QBE, b1 uintptr, b2 uintptr) (r uintptr) {
	var bt uintptr
	_ = bt
	if b1 == uintptr(0) {
		return b2
	}
	for b1 != b2 {
		if (*_Blk)(unsafe.Pointer(b1)).id < (*_Blk)(unsafe.Pointer(b2)).id {
			bt = b1
			b1 = b2
			b2 = bt
		}
		for (*_Blk)(unsafe.Pointer(b1)).id > (*_Blk)(unsafe.Pointer(b2)).id {
			b1 = (*_Blk)(unsafe.Pointer(b1)).idom
			if !(b1 != 0) {
				libc.X__assert_fail(tls, __ccgo_ts+3677, __ccgo_ts+3648, uint32(145), uintptr(unsafe.Pointer(&qbe.s___func__17)))
			}
		}
	}
	return b1
}

func x_filldom(tls *libc.TLS, qbe *QBE, fn uintptr) {
	var b, d, v5 uintptr
	var ch int32
	var n, p _uint
	_, _, _, _, _, _ = b, ch, d, n, p, v5
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		(*_Blk)(unsafe.Pointer(b)).idom = uintptr(0)
		(*_Blk)(unsafe.Pointer(b)).dom = uintptr(0)
		(*_Blk)(unsafe.Pointer(b)).dlink = uintptr(0)
		goto _1
	_1:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	for cond := true; cond; cond = ch != 0 {
		ch = 0
		n = uint32(1)
		for {
			if !(n < (*_Fn)(unsafe.Pointer(fn)).nblk) {
				break
			}
			b = *(*uintptr)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).rpo + uintptr(n)*8))
			d = uintptr(0)
			p = uint32(0)
			for {
				if !(p < (*_Blk)(unsafe.Pointer(b)).npred) {
					break
				}
				if (*_Blk)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b)).pred + uintptr(p)*8)))).idom != 0 || *(*uintptr)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b)).pred + uintptr(p)*8)) == (*_Fn)(unsafe.Pointer(fn)).start {
					d = s_inter(tls, qbe, d, *(*uintptr)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b)).pred + uintptr(p)*8)))
				}
				goto _3
			_3:
				p++
			}
			if d != (*_Blk)(unsafe.Pointer(b)).idom {
				ch++
				(*_Blk)(unsafe.Pointer(b)).idom = d
			}
			goto _2
		_2:
			n++
		}
	}
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		v5 = (*_Blk)(unsafe.Pointer(b)).idom
		d = v5
		if v5 != 0 {
			if !(d != b) {
				libc.X__assert_fail(tls, __ccgo_ts+3680, __ccgo_ts+3648, uint32(180), uintptr(unsafe.Pointer(&qbe.s___func__18)))
			}
			(*_Blk)(unsafe.Pointer(b)).dlink = (*_Blk)(unsafe.Pointer(d)).dom
			(*_Blk)(unsafe.Pointer(d)).dom = b
		}
		goto _4
	_4:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
}

func x_sdom(tls *libc.TLS, qbe *QBE, b1 uintptr, b2 uintptr) (r int32) {
	if !(b1 != 0 && b2 != 0) {
		libc.X__assert_fail(tls, __ccgo_ts+3687, __ccgo_ts+3648, uint32(189), uintptr(unsafe.Pointer(&qbe.s___func__19)))
	}
	if b1 == b2 {
		return 0
	}
	for (*_Blk)(unsafe.Pointer(b2)).id > (*_Blk)(unsafe.Pointer(b1)).id {
		b2 = (*_Blk)(unsafe.Pointer(b2)).idom
	}
	return libc.BoolInt32(b1 == b2)
}

func x_dom(tls *libc.TLS, qbe *QBE, b1 uintptr, b2 uintptr) (r int32) {
	return libc.BoolInt32(b1 == b2 || x_sdom(tls, qbe, b1, b2) != 0)
}

func s_addfron(tls *libc.TLS, qbe *QBE, a uintptr, b uintptr) {
	var n, v2, v4 _uint
	var v3, v5 uintptr
	_, _, _, _, _ = n, v2, v3, v4, v5
	n = uint32(0)
	for {
		if !(n < (*_Blk)(unsafe.Pointer(a)).nfron) {
			break
		}
		if *(*uintptr)(unsafe.Pointer((*_Blk)(unsafe.Pointer(a)).fron + uintptr(n)*8)) == b {
			return
		}
		goto _1
	_1:
		n++
	}
	if !((*_Blk)(unsafe.Pointer(a)).nfron != 0) {
		v3 = a + 96
		*(*_uint)(unsafe.Pointer(v3))++
		v2 = *(*_uint)(unsafe.Pointer(v3))
		(*_Blk)(unsafe.Pointer(a)).fron = x_vnew(tls, qbe, uint64(v2), uint64(8), int32(_PFn))
	} else {
		v5 = a + 96
		*(*_uint)(unsafe.Pointer(v5))++
		v4 = *(*_uint)(unsafe.Pointer(v5))
		x_vgrow(tls, qbe, a+88, uint64(v4))
	}
	*(*uintptr)(unsafe.Pointer((*_Blk)(unsafe.Pointer(a)).fron + uintptr((*_Blk)(unsafe.Pointer(a)).nfron-uint32(1))*8)) = b
}

// C documentation
//
//	/* fill the dominance frontier */
func x_fillfron(tls *libc.TLS, qbe *QBE, fn uintptr) {
	var a, b uintptr
	_, _ = a, b
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		(*_Blk)(unsafe.Pointer(b)).nfron = uint32(0)
		goto _1
	_1:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		if (*_Blk)(unsafe.Pointer(b)).s1 != 0 {
			a = b
			for {
				if !!(x_sdom(tls, qbe, a, (*_Blk)(unsafe.Pointer(b)).s1) != 0) {
					break
				}
				s_addfron(tls, qbe, a, (*_Blk)(unsafe.Pointer(b)).s1)
				goto _3
			_3:
				a = (*_Blk)(unsafe.Pointer(a)).idom
			}
		}
		if (*_Blk)(unsafe.Pointer(b)).s2 != 0 {
			a = b
			for {
				if !!(x_sdom(tls, qbe, a, (*_Blk)(unsafe.Pointer(b)).s2) != 0) {
					break
				}
				s_addfron(tls, qbe, a, (*_Blk)(unsafe.Pointer(b)).s2)
				goto _4
			_4:
				a = (*_Blk)(unsafe.Pointer(a)).idom
			}
		}
		goto _2
	_2:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
}

func s_loopmark(tls *libc.TLS, qbe *QBE, hd uintptr, b uintptr, f uintptr) {
	var p _uint
	_ = p
	if (*_Blk)(unsafe.Pointer(b)).id < (*_Blk)(unsafe.Pointer(hd)).id || (*_Blk)(unsafe.Pointer(b)).visit == (*_Blk)(unsafe.Pointer(hd)).id {
		return
	}
	(*_Blk)(unsafe.Pointer(b)).visit = (*_Blk)(unsafe.Pointer(hd)).id
	(*(*func(*libc.TLS, *QBE, uintptr, uintptr))(unsafe.Pointer(&struct{ uintptr }{f})))(tls, qbe, hd, b)
	p = uint32(0)
	for {
		if !(p < (*_Blk)(unsafe.Pointer(b)).npred) {
			break
		}
		s_loopmark(tls, qbe, hd, *(*uintptr)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b)).pred + uintptr(p)*8)), f)
		goto _1
	_1:
		p++
	}
}

func x_loopiter(tls *libc.TLS, qbe *QBE, fn uintptr, f uintptr) {
	var b uintptr
	var n, p _uint
	_, _, _ = b, n, p
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		(*_Blk)(unsafe.Pointer(b)).visit = -libc.Uint32FromUint32(1)
		goto _1
	_1:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	n = uint32(0)
	for {
		if !(n < (*_Fn)(unsafe.Pointer(fn)).nblk) {
			break
		}
		b = *(*uintptr)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).rpo + uintptr(n)*8))
		p = uint32(0)
		for {
			if !(p < (*_Blk)(unsafe.Pointer(b)).npred) {
				break
			}
			if (*_Blk)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b)).pred + uintptr(p)*8)))).id >= n {
				s_loopmark(tls, qbe, b, *(*uintptr)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b)).pred + uintptr(p)*8)), f)
			}
			goto _3
		_3:
			p++
		}
		goto _2
	_2:
		n++
	}
}

func x_multloop(tls *libc.TLS, qbe *QBE, hd uintptr, b uintptr) {
	_ = hd
	*(*int32)(unsafe.Pointer(b + 176)) *= int32(10)
}

func x_fillloop(tls *libc.TLS, qbe *QBE, fn uintptr) {
	var b uintptr
	_ = b
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		(*_Blk)(unsafe.Pointer(b)).loop = int32(1)
		goto _1
	_1:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	x_loopiter(tls, qbe, fn, __ccgo_fp(x_multloop))
}

func s_uffind(tls *libc.TLS, qbe *QBE, pb uintptr, uf uintptr) {
	var pb1 uintptr
	_ = pb1
	pb1 = uf + uintptr((*_Blk)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(pb)))).id)*8
	if *(*uintptr)(unsafe.Pointer(pb1)) != 0 {
		s_uffind(tls, qbe, pb1, uf)
		*(*uintptr)(unsafe.Pointer(pb)) = *(*uintptr)(unsafe.Pointer(pb1))
	}
}

// C documentation
//
//	/* requires rpo and no phis, breaks cfg */
func x_simpljmp(tls *libc.TLS, qbe *QBE, fn uintptr) {
	var b, p, ret, uf, v2, v6 uintptr
	var v1 _uint
	_, _, _, _, _, _, _ = b, p, ret, uf, v1, v2, v6
	ret = x_newblk(tls, qbe)
	v2 = fn + 44
	v1 = *(*_uint)(unsafe.Pointer(v2))
	*(*_uint)(unsafe.Pointer(v2))++
	(*_Blk)(unsafe.Pointer(ret)).id = v1
	(*_Blk)(unsafe.Pointer(ret)).jmp.type1 = int16(_Jret0)
	uf = x_emalloc(tls, qbe, uint64((*_Fn)(unsafe.Pointer(fn)).nblk)*uint64(8))
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		if !!((*_Blk)(unsafe.Pointer(b)).phi != 0) {
			libc.X__assert_fail(tls, __ccgo_ts+3696, __ccgo_ts+3648, uint32(307), uintptr(unsafe.Pointer(&qbe.s___func__20)))
		}
		if int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) == int32(_Jret0) {
			(*_Blk)(unsafe.Pointer(b)).jmp.type1 = int16(_Jjmp)
			(*_Blk)(unsafe.Pointer(b)).s1 = ret
		}
		if (*_Blk)(unsafe.Pointer(b)).nins == uint32(0) {
			if int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) == int32(_Jjmp) {
				s_uffind(tls, qbe, b+32, uf)
				if (*_Blk)(unsafe.Pointer(b)).s1 != b {
					*(*uintptr)(unsafe.Pointer(uf + uintptr((*_Blk)(unsafe.Pointer(b)).id)*8)) = (*_Blk)(unsafe.Pointer(b)).s1
				}
			}
		}
		goto _3
	_3:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	p = fn
	for {
		v6 = *(*uintptr)(unsafe.Pointer(p))
		b = v6
		if !(v6 != 0) {
			break
		}
		if (*_Blk)(unsafe.Pointer(b)).s1 != 0 {
			s_uffind(tls, qbe, b+32, uf)
		}
		if (*_Blk)(unsafe.Pointer(b)).s2 != 0 {
			s_uffind(tls, qbe, b+40, uf)
		}
		if (*_Blk)(unsafe.Pointer(b)).s1 != 0 && (*_Blk)(unsafe.Pointer(b)).s1 == (*_Blk)(unsafe.Pointer(b)).s2 {
			(*_Blk)(unsafe.Pointer(b)).jmp.type1 = int16(_Jjmp)
			(*_Blk)(unsafe.Pointer(b)).s2 = uintptr(0)
		}
		goto _5
	_5:
		p = b + 48
	}
	*(*uintptr)(unsafe.Pointer(p)) = ret
	libc.Xfree(tls, uf)
}

type _Range = struct {
	a int32
	b int32
}

type _Store = struct {
	ip int32
	i  uintptr
}

type _Slot = struct {
	t   int32
	sz  int32
	m   _bits
	l   _bits
	r   _Range
	s   uintptr
	st  uintptr
	nst int32
}

// C documentation
//
//	/* require use, maintains use counts */
func x_promote(tls *libc.TLS, qbe *QBE, fn uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var b, i, l, t, u, ue uintptr
	var k, s, v13, v17, v6, v8 int32
	var v11, v12, v15, v16, v3, v4, v5 _Ref
	var v19 bool
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b, i, k, l, s, t, u, ue, v11, v12, v13, v15, v16, v17, v19, v3, v4, v5, v6, v8
	/* promote uniform stack slots to temporaries */
	b = (*_Fn)(unsafe.Pointer(fn)).start
	i = (*_Blk)(unsafe.Pointer(b)).ins
	for {
		if !(i < (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
			break
		}
		if int32(_Oalloc) > int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) || int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) > int32(_Oalloc1) {
			goto _1
		}
		/* specific to NAlign == 3 */
		v3 = (*_Ins)(unsafe.Pointer(i)).to
		v4 = v3
		v5 = _Ref{}
		v6 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0))&0xfffffff8>>3)))
		goto _7
	_7:
		if v6 != 0 {
			v8 = -int32(1)
			goto _9
		}
		v8 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0)) & 0x7 >> 0))
		goto _9
	_9:
		if !(v8 == int32(_RTmp)) {
			libc.X__assert_fail(tls, __ccgo_ts+3704, __ccgo_ts+3725, uint32(23), uintptr(unsafe.Pointer(&qbe.s___func__21)))
		}
		t = (*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3)))*192
		if (*_Tmp)(unsafe.Pointer(t)).ndef != uint32(1) {
			goto Skip
		}
		k = -int32(1)
		s = -int32(1)
		u = (*_Tmp)(unsafe.Pointer(t)).use
		for {
			if !(u < (*_Tmp)(unsafe.Pointer(t)).use+uintptr((*_Tmp)(unsafe.Pointer(t)).nuse)*16) {
				break
			}
			if (*_Use)(unsafe.Pointer(u)).type1 != int32(_UIns) {
				goto Skip
			}
			l = *(*uintptr)(unsafe.Pointer(u + 8))
			if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(l + 0))&0x3fffffff>>0)))-uint32(_Oloadsb) <= uint32(int32(_Oload)-int32(_Oloadsb)) {
				if s == -int32(1) || s == x_loadsz(tls, qbe, l) {
					s = x_loadsz(tls, qbe, l)
					goto _10
				}
			}
			if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(l + 0))&0x3fffffff>>0)))-uint32(_Ostoreb) <= uint32(int32(_Ostored)-int32(_Ostoreb)) {
				v11 = (*_Ins)(unsafe.Pointer(i)).to
				v12 = *(*_Ref)(unsafe.Pointer(l + 8 + 1*4))
				v13 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v12)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v12)) + 0))&0xfffffff8>>3)))
				goto _14
			_14:
				if v19 = v13 != 0; v19 {
					v15 = (*_Ins)(unsafe.Pointer(i)).to
					v16 = *(*_Ref)(unsafe.Pointer(l + 8))
					v17 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0xfffffff8>>3)))
					goto _18
				_18:
				}
				if v19 && !(v17 != 0) {
					if s == -int32(1) || s == x_storesz(tls, qbe, l) {
						if k == -int32(1) || k == int32(*(*int16)(unsafe.Pointer(uintptr(unsafe.Pointer(&qbe.x_optab)) + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(l + 0))&0x3fffffff>>0)))*32 + 8))) {
							s = x_storesz(tls, qbe, l)
							k = int32(*(*int16)(unsafe.Pointer(uintptr(unsafe.Pointer(&qbe.x_optab)) + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(l + 0))&0x3fffffff>>0)))*32 + 8)))
							goto _10
						}
					}
				}
			}
			goto Skip
			goto _10
		_10:
			u += 16
		}
		/* get rid of the alloc and replace uses */
		*(*_Ins)(unsafe.Pointer(i)) = _Ins{
			__ccgo0: uint32(_Onop) & 0x3fffffff << 0,
		}
		(*_Tmp)(unsafe.Pointer(t)).ndef--
		ue = (*_Tmp)(unsafe.Pointer(t)).use + uintptr((*_Tmp)(unsafe.Pointer(t)).nuse)*16
		u = (*_Tmp)(unsafe.Pointer(t)).use
		for {
			if !(u != ue) {
				break
			}
			l = *(*uintptr)(unsafe.Pointer(u + 8))
			if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(l + 0))&0x3fffffff>>0)))-uint32(_Ostoreb) <= uint32(int32(_Ostored)-int32(_Ostoreb)) {
				libc.SetBitFieldPtr32Uint32(l+0, uint32(uint32(k)), 30, 0xc0000000)
				libc.SetBitFieldPtr32Uint32(l+0, uint32(_Ocopy), 0, 0x3fffffff)
				(*_Ins)(unsafe.Pointer(l)).to = *(*_Ref)(unsafe.Pointer(l + 8 + 1*4))
				*(*_Ref)(unsafe.Pointer(l + 8 + 1*4)) = _Ref{}
				(*_Tmp)(unsafe.Pointer(t)).nuse--
				(*_Tmp)(unsafe.Pointer(t)).ndef++
			} else {
				if k == -int32(1) {
					x_err(tls, qbe, __ccgo_ts+3731, libc.VaList(bp+8, (*_Fn)(unsafe.Pointer(fn)).tmp+uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(l + 8 + 0))&0xfffffff8>>3)))*192))
				}
				/* try to turn loads into copies so we
				 * can eliminate them later */
				switch int32(_uint(*(*uint32)(unsafe.Pointer(l + 0)) & 0x3fffffff >> 0)) {
				case int32(_Oloaduw):
					goto _21
				case int32(_Oloadsw):
					goto _22
				case int32(_Oload):
					goto _23
				default:
					goto _24
				}
				goto _25
			_22:
			_21:
				if k == int32(_Kl) {
					goto Extend
				}
				/* fall through */
			_23:
				if k>>libc.Int32FromInt32(1) != int32(_uint(*(*uint32)(unsafe.Pointer(l + 0))&0xc0000000>>30))>>libc.Int32FromInt32(1) {
					libc.SetBitFieldPtr32Uint32(l+0, uint32(_Ocast), 0, 0x3fffffff)
				} else {
					libc.SetBitFieldPtr32Uint32(l+0, uint32(_Ocopy), 0, 0x3fffffff)
				}
				goto _25
			_24:
			Extend:
				libc.SetBitFieldPtr32Uint32(l+0, uint32(int32(_Oextsb)+(int32(_uint(*(*uint32)(unsafe.Pointer(l + 0))&0x3fffffff>>0))-int32(_Oloadsb))), 0, 0x3fffffff)
				goto _25
			_25:
			}
			goto _20
		_20:
			u += 16
		}
	Skip:
		goto _1
	_1:
		i += 16
	}
	if qbe.x_debug[int32('M')] != 0 {
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+3769, 0)
		x_printfn(tls, qbe, fn, libc.Xstderr)
	}
}

/* [a, b) with 0 <= a */
type _Range1 = struct {
	a int32
	b int32
}

type _Store1 = struct {
	ip int32
	i  uintptr
}

type _Slot1 = struct {
	t           int32
	sz          int32
	m           _bits
	l           _bits
	r           _Range
	s           uintptr
	st          uintptr
	nst         int32
	__ccgo_pad8 [4]byte
}

func s_rin(tls *libc.TLS, qbe *QBE, r _Range, n int32) (r1 int32) {
	return libc.BoolInt32(r.a <= n && n < r.b)
}

func s_rovlap(tls *libc.TLS, qbe *QBE, r0 _Range, r1 _Range) (r int32) {
	return libc.BoolInt32(r0.b != 0 && r1.b != 0 && r0.a < r1.b && r1.a < r0.b)
}

func s_radd(tls *libc.TLS, qbe *QBE, r uintptr, n int32) {
	if !((*_Range)(unsafe.Pointer(r)).b != 0) {
		*(*_Range)(unsafe.Pointer(r)) = _Range{
			a: n,
			b: n + int32(1),
		}
	} else {
		if n < (*_Range)(unsafe.Pointer(r)).a {
			(*_Range)(unsafe.Pointer(r)).a = n
		} else {
			if n >= (*_Range)(unsafe.Pointer(r)).b {
				(*_Range)(unsafe.Pointer(r)).b = n + int32(1)
			}
		}
	}
}

func s_slot(tls *libc.TLS, qbe *QBE, ps uintptr, off uintptr, r _Ref, fn uintptr, sl uintptr) (r1 int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var t uintptr
	var _ /* a at bp+0 */ _Alias
	_ = t
	x_getalias(tls, qbe, bp, r, fn)
	if (*(*_Alias)(unsafe.Pointer(bp))).type1 != int32(_ALoc) {
		return 0
	}
	t = (*_Fn)(unsafe.Pointer(fn)).tmp + uintptr((*(*_Alias)(unsafe.Pointer(bp))).base)*192
	if (*_Tmp)(unsafe.Pointer(t)).visit < 0 {
		return 0
	}
	*(*_int64_t)(unsafe.Pointer(off)) = (*(*_Alias)(unsafe.Pointer(bp))).offset
	*(*uintptr)(unsafe.Pointer(ps)) = sl + uintptr((*_Tmp)(unsafe.Pointer(t)).visit)*56
	return int32(1)
}

func s_load(tls *libc.TLS, qbe *QBE, r _Ref, x _bits, ip int32, fn uintptr, sl uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* off at bp+0 */ _int64_t
	var _ /* s at bp+8 */ uintptr
	if s_slot(tls, qbe, bp+8, bp, r, fn, sl) != 0 {
		*(*_bits)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)) + 16)) |= x << *(*_int64_t)(unsafe.Pointer(bp))
		*(*_bits)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)) + 16)) &= (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).m
		if (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).l != 0 {
			s_radd(tls, qbe, *(*uintptr)(unsafe.Pointer(bp + 8))+24, ip)
		}
	}
}

func s_store(tls *libc.TLS, qbe *QBE, r _Ref, x _bits, ip int32, i uintptr, fn uintptr, sl uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var v1 int32
	var v2 uintptr
	var _ /* off at bp+0 */ _int64_t
	var _ /* s at bp+8 */ uintptr
	_, _ = v1, v2
	if s_slot(tls, qbe, bp+8, bp, r, fn, sl) != 0 {
		if (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).l != 0 {
			s_radd(tls, qbe, *(*uintptr)(unsafe.Pointer(bp + 8))+24, ip)
			*(*_bits)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)) + 16)) &= ^(x << *(*_int64_t)(unsafe.Pointer(bp)))
		} else {
			v2 = *(*uintptr)(unsafe.Pointer(bp + 8)) + 48
			*(*int32)(unsafe.Pointer(v2))++
			v1 = *(*int32)(unsafe.Pointer(v2))
			x_vgrow(tls, qbe, *(*uintptr)(unsafe.Pointer(bp + 8))+40, uint64(v1))
			(*(*_Store)(unsafe.Pointer((*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).st + uintptr((*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).nst-int32(1))*16))).ip = ip
			(*(*_Store)(unsafe.Pointer((*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).st + uintptr((*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).nst-int32(1))*16))).i = i
		}
	}
}

func s_scmp(tls *libc.TLS, qbe *QBE, pa uintptr, pb uintptr) (r int32) {
	var a, b uintptr
	_, _ = a, b
	a = pa
	b = pb
	if (*_Slot)(unsafe.Pointer(a)).sz != (*_Slot)(unsafe.Pointer(b)).sz {
		return (*_Slot)(unsafe.Pointer(b)).sz - (*_Slot)(unsafe.Pointer(a)).sz
	}
	return (*_Slot)(unsafe.Pointer(a)).r.a - (*_Slot)(unsafe.Pointer(b)).r.a
}

func s_maxrpo(tls *libc.TLS, qbe *QBE, hd uintptr, b uintptr) {
	if (*_Blk)(unsafe.Pointer(hd)).loop < int32((*_Blk)(unsafe.Pointer(b)).id) {
		(*_Blk)(unsafe.Pointer(hd)).loop = int32((*_Blk)(unsafe.Pointer(b)).id)
	}
}

func x_coalesce(tls *libc.TLS, qbe *QBE, fn uintptr) {
	bp := tls.Alloc(128)
	defer tls.Free(128)
	var arg, b, br, i, ps, t, ts, u, v32, v34 uintptr
	var freed, fused, total _uint
	var ip, m, n, nbl, nsl, sz, v10, v11, v12, v18, v2, v20, v22, v25, v26, v33, v36, v43, v49, v5, v51, v53, v66, v69, v8 int32
	var x _bits
	var v15, v16, v17, v41, v42, v46, v47, v48, v64, v65 _Ref
	var v24 uint64
	var _ /* bl at bp+56 */ uintptr
	var _ /* off0 at bp+64 */ _int64_t
	var _ /* off1 at bp+72 */ _int64_t
	var _ /* r at bp+0 */ _Range
	var _ /* s at bp+8 */ uintptr
	var _ /* s0 at bp+16 */ uintptr
	var _ /* sl at bp+24 */ uintptr
	var _ /* stk at bp+80 */ uintptr
	var _ /* succ at bp+32 */ [3]uintptr
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = arg, b, br, freed, fused, i, ip, m, n, nbl, nsl, ps, sz, t, total, ts, u, x, v10, v11, v12, v15, v16, v17, v18, v2, v20, v22, v24, v25, v26, v32, v33, v34, v36, v41, v42, v43, v46, v47, v48, v49, v5, v51, v53, v64, v65, v66, v69, v8
	/* minimize the stack usage
	 * by coalescing slots
	 */
	nsl = 0
	*(*uintptr)(unsafe.Pointer(bp + 24)) = x_vnew(tls, qbe, uint64(0), uint64(56), int32(_PHeap))
	n = int32(_Tmp0)
	for {
		if !(n < (*_Fn)(unsafe.Pointer(fn)).ntmp) {
			break
		}
		t = (*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(n)*192
		(*_Tmp)(unsafe.Pointer(t)).visit = -int32(1)
		if (*_Tmp)(unsafe.Pointer(t)).alias.type1 == int32(_ALoc) {
			if (*_Tmp)(unsafe.Pointer(t)).alias.slot == t+144 {
				if (*_Tmp)(unsafe.Pointer(t)).bid == (*_Blk)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).start)).id {
					if *(*int32)(unsafe.Pointer(t + 144 + 16)) != -int32(1) {
						(*_Tmp)(unsafe.Pointer(t)).visit = nsl
						nsl++
						v2 = nsl
						x_vgrow(tls, qbe, bp+24, uint64(v2))
						*(*uintptr)(unsafe.Pointer(bp + 8)) = *(*uintptr)(unsafe.Pointer(bp + 24)) + uintptr(nsl-int32(1))*56
						(*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).t = n
						(*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).sz = *(*int32)(unsafe.Pointer(t + 144 + 16))
						(*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).m = *(*_bits)(unsafe.Pointer(t + 144 + 16 + 8))
						(*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).s = uintptr(0)
						(*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).st = x_vnew(tls, qbe, uint64(0), uint64(16), int32(_PHeap))
						(*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).nst = 0
					}
				}
			}
		}
		goto _1
	_1:
		n++
	}
	/* one-pass liveness analysis */
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		(*_Blk)(unsafe.Pointer(b)).loop = -int32(1)
		goto _3
	_3:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	x_loopiter(tls, qbe, fn, __ccgo_fp(s_maxrpo))
	nbl = 0
	*(*uintptr)(unsafe.Pointer(bp + 56)) = x_vnew(tls, qbe, uint64(0), uint64(8), int32(_PHeap))
	br = x_emalloc(tls, qbe, uint64((*_Fn)(unsafe.Pointer(fn)).nblk)*uint64(8))
	ip = libc.Int32FromInt32(m___INT_MAX__) - libc.Int32FromInt32(1)
	n = int32((*_Fn)(unsafe.Pointer(fn)).nblk - uint32(1))
	for {
		if !(n >= 0) {
			break
		}
		b = *(*uintptr)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).rpo + uintptr(n)*8))
		(*(*[3]uintptr)(unsafe.Pointer(bp + 32)))[0] = (*_Blk)(unsafe.Pointer(b)).s1
		(*(*[3]uintptr)(unsafe.Pointer(bp + 32)))[int32(1)] = (*_Blk)(unsafe.Pointer(b)).s2
		(*(*[3]uintptr)(unsafe.Pointer(bp + 32)))[int32(2)] = uintptr(0)
		v5 = ip
		ip--
		(*(*_Range)(unsafe.Pointer(br + uintptr(n)*8))).b = v5
		*(*uintptr)(unsafe.Pointer(bp + 8)) = *(*uintptr)(unsafe.Pointer(bp + 24))
		for {
			if !(*(*uintptr)(unsafe.Pointer(bp + 8)) < *(*uintptr)(unsafe.Pointer(bp + 24))+uintptr(nsl)*56) {
				break
			}
			(*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).l = uint64(0)
			ps = bp + 32
			for {
				if !(*(*uintptr)(unsafe.Pointer(ps)) != 0) {
					break
				}
				m = int32((*_Blk)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(ps)))).id)
				if m > n && s_rin(tls, qbe, (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).r, (*(*_Range)(unsafe.Pointer(br + uintptr(m)*8))).a) != 0 {
					(*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).l = (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).m
					s_radd(tls, qbe, *(*uintptr)(unsafe.Pointer(bp + 8))+24, ip)
				}
				goto _7
			_7:
				ps += 8
			}
			goto _6
		_6:
			*(*uintptr)(unsafe.Pointer(bp + 8)) += 56
		}
		if int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) == int32(_Jretc) {
			ip--
			v8 = ip
			s_load(tls, qbe, (*_Blk)(unsafe.Pointer(b)).jmp.arg, uint64(-libc.Int32FromInt32(1)), v8, fn, *(*uintptr)(unsafe.Pointer(bp + 24)))
		}
		i = (*_Blk)(unsafe.Pointer(b)).ins + uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16
		for {
			if !(i != (*_Blk)(unsafe.Pointer(b)).ins) {
				break
			}
			i -= 16
			arg = i + 8
			if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oargc) {
				ip--
				v10 = ip
				s_load(tls, qbe, *(*_Ref)(unsafe.Pointer(arg + 1*4)), uint64(-libc.Int32FromInt32(1)), v10, fn, *(*uintptr)(unsafe.Pointer(bp + 24)))
			}
			if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Oloadsb) <= uint32(int32(_Oload)-int32(_Oloadsb)) {
				x = libc.Uint64FromInt32(1)<<x_loadsz(tls, qbe, i) - uint64(1)
				ip--
				v11 = ip
				s_load(tls, qbe, *(*_Ref)(unsafe.Pointer(arg)), x, v11, fn, *(*uintptr)(unsafe.Pointer(bp + 24)))
			}
			if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Ostoreb) <= uint32(int32(_Ostored)-int32(_Ostoreb)) {
				x = libc.Uint64FromInt32(1)<<x_storesz(tls, qbe, i) - uint64(1)
				v12 = ip
				ip--
				s_store(tls, qbe, *(*_Ref)(unsafe.Pointer(arg + 1*4)), x, v12, i, fn, *(*uintptr)(unsafe.Pointer(bp + 24)))
			}
			if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oblit0) {
				if !(int32(_uint(*(*uint32)(unsafe.Pointer(i + libc.UintptrFromInt32(1)*16 + 0))&0x3fffffff>>0)) == int32(_Oblit1)) {
					libc.X__assert_fail(tls, __ccgo_ts+3795, __ccgo_ts+3725, uint32(285), uintptr(unsafe.Pointer(&qbe.s___func__31)))
				}
				v15 = *(*_Ref)(unsafe.Pointer(i + libc.UintptrFromInt32(1)*16 + 8))
				v16 = v15
				v17 = _Ref{}
				v18 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v17)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v17)) + 0))&0xfffffff8>>3)))
				goto _19
			_19:
				if v18 != 0 {
					v20 = -int32(1)
					goto _21
				}
				v20 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0)) & 0x7 >> 0))
				goto _21
			_21:
				if !(v20 == int32(_RInt)) {
					libc.X__assert_fail(tls, __ccgo_ts+3815, __ccgo_ts+3725, uint32(286), uintptr(unsafe.Pointer(&qbe.s___func__31)))
				}
				v22 = int32(int64(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&*(*_Ref)(unsafe.Pointer(i + libc.UintptrFromInt32(1)*16 + 8)))) + 0))&0xfffffff8>>3)))<<libc.Int32FromInt32(3)) >> int32(3)
				goto _23
			_23:
				sz = libc.Xabs(tls, v22)
				if sz >= int32(_NBit) {
					v24 = uint64(-libc.Int32FromInt32(1))
				} else {
					v24 = libc.Uint64FromInt32(1)<<sz - uint64(1)
				}
				x = v24
				v25 = ip
				ip--
				s_store(tls, qbe, *(*_Ref)(unsafe.Pointer(arg + 1*4)), x, v25, i, fn, *(*uintptr)(unsafe.Pointer(bp + 24)))
				s_load(tls, qbe, *(*_Ref)(unsafe.Pointer(arg)), x, ip, fn, *(*uintptr)(unsafe.Pointer(bp + 24)))
				nbl++
				v26 = nbl
				x_vgrow(tls, qbe, bp+56, uint64(v26))
				*(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 56)) + uintptr(nbl-int32(1))*8)) = i
			}
			goto _9
		_9:
		}
		*(*uintptr)(unsafe.Pointer(bp + 8)) = *(*uintptr)(unsafe.Pointer(bp + 24))
		for {
			if !(*(*uintptr)(unsafe.Pointer(bp + 8)) < *(*uintptr)(unsafe.Pointer(bp + 24))+uintptr(nsl)*56) {
				break
			}
			if (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).l != 0 {
				s_radd(tls, qbe, *(*uintptr)(unsafe.Pointer(bp + 8))+24, ip)
				if (*_Blk)(unsafe.Pointer(b)).loop != -int32(1) {
					if !((*_Blk)(unsafe.Pointer(b)).loop > n) {
						libc.X__assert_fail(tls, __ccgo_ts+3844, __ccgo_ts+3725, uint32(299), uintptr(unsafe.Pointer(&qbe.s___func__31)))
					}
					s_radd(tls, qbe, *(*uintptr)(unsafe.Pointer(bp + 8))+24, (*(*_Range)(unsafe.Pointer(br + uintptr((*_Blk)(unsafe.Pointer(b)).loop)*8))).b-int32(1))
				}
			}
			goto _27
		_27:
			*(*uintptr)(unsafe.Pointer(bp + 8)) += 56
		}
		(*(*_Range)(unsafe.Pointer(br + uintptr(n)*8))).a = ip
		goto _4
	_4:
		n--
	}
	libc.Xfree(tls, br)
	/* kill dead stores */
	*(*uintptr)(unsafe.Pointer(bp + 8)) = *(*uintptr)(unsafe.Pointer(bp + 24))
	for {
		if !(*(*uintptr)(unsafe.Pointer(bp + 8)) < *(*uintptr)(unsafe.Pointer(bp + 24))+uintptr(nsl)*56) {
			break
		}
		n = 0
		for {
			if !(n < (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).nst) {
				break
			}
			if !(s_rin(tls, qbe, (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).r, (*(*_Store)(unsafe.Pointer((*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).st + uintptr(n)*16))).ip) != 0) {
				i = (*(*_Store)(unsafe.Pointer((*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).st + uintptr(n)*16))).i
				if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oblit0) {
					*(*_Ins)(unsafe.Pointer(i + libc.UintptrFromInt32(1)*16)) = _Ins{
						__ccgo0: uint32(_Onop) & 0x3fffffff << 0,
					}
				}
				*(*_Ins)(unsafe.Pointer(i)) = _Ins{
					__ccgo0: uint32(_Onop) & 0x3fffffff << 0,
				}
			}
			goto _30
		_30:
			n++
		}
		goto _29
	_29:
		*(*uintptr)(unsafe.Pointer(bp + 8)) += 56
	}
	/* kill slots with an empty live range */
	total = uint32(0)
	freed = uint32(0)
	*(*uintptr)(unsafe.Pointer(bp + 80)) = x_vnew(tls, qbe, uint64(0), uint64(4), int32(_PHeap))
	n = 0
	v32 = *(*uintptr)(unsafe.Pointer(bp + 24))
	*(*uintptr)(unsafe.Pointer(bp + 16)) = v32
	*(*uintptr)(unsafe.Pointer(bp + 8)) = v32
	for {
		if !(*(*uintptr)(unsafe.Pointer(bp + 8)) < *(*uintptr)(unsafe.Pointer(bp + 24))+uintptr(nsl)*56) {
			break
		}
		total += uint32((*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).sz)
		if !((*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).r.b != 0) {
			x_vfree(tls, qbe, (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).st)
			n++
			v33 = n
			x_vgrow(tls, qbe, bp+80, uint64(v33))
			*(*int32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 80)) + uintptr(n-int32(1))*4)) = (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).t
			freed += uint32((*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).sz)
		} else {
			v34 = *(*uintptr)(unsafe.Pointer(bp + 16))
			*(*uintptr)(unsafe.Pointer(bp + 16)) += 56
			*(*_Slot)(unsafe.Pointer(v34)) = *(*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8))))
		}
		goto _31
	_31:
		*(*uintptr)(unsafe.Pointer(bp + 8)) += 56
	}
	nsl = int32((int64(*(*uintptr)(unsafe.Pointer(bp + 16))) - int64(*(*uintptr)(unsafe.Pointer(bp + 24)))) / 56)
	if qbe.x_debug[int32('M')] != 0 {
		libc.Xfputs(tls, __ccgo_ts+3856, libc.Xstderr)
		if n != 0 {
			libc.Xfputs(tls, __ccgo_ts+3877, libc.Xstderr)
			m = 0
			for {
				if !(m < n) {
					break
				}
				libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+3885, libc.VaList(bp+96, (*_Fn)(unsafe.Pointer(fn)).tmp+uintptr(*(*int32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 80)) + uintptr(m)*4)))*192))
				goto _35
			_35:
				m++
			}
			libc.Xfputs(tls, __ccgo_ts+481, libc.Xstderr)
		}
	}
	for {
		v36 = n
		n--
		if !(v36 != 0) {
			break
		}
		t = (*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(*(*int32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 80)) + uintptr(n)*4)))*192
		if !((*_Tmp)(unsafe.Pointer(t)).ndef == uint32(1) && (*_Tmp)(unsafe.Pointer(t)).def != 0) {
			libc.X__assert_fail(tls, __ccgo_ts+3891, __ccgo_ts+3725, uint32(345), uintptr(unsafe.Pointer(&qbe.s___func__31)))
		}
		i = (*_Tmp)(unsafe.Pointer(t)).def
		if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Oloadsb) <= uint32(int32(_Oload)-int32(_Oloadsb)) {
			libc.SetBitFieldPtr32Uint32(i+0, uint32(_Ocopy), 0, 0x3fffffff)
			*(*_Ref)(unsafe.Pointer(i + 8)) = _Ref{
				__ccgo0: uint32(_RCon)&0x7<<0 | libc.Uint32FromInt32(0)&0x1fffffff<<3,
			}
			continue
		}
		*(*_Ins)(unsafe.Pointer(i)) = _Ins{
			__ccgo0: uint32(_Onop) & 0x3fffffff << 0,
		}
		u = (*_Tmp)(unsafe.Pointer(t)).use
		for {
			if !(u < (*_Tmp)(unsafe.Pointer(t)).use+uintptr((*_Tmp)(unsafe.Pointer(t)).nuse)*16) {
				break
			}
			if (*_Use)(unsafe.Pointer(u)).type1 == int32(_UJmp) {
				b = *(*uintptr)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).rpo + uintptr((*_Use)(unsafe.Pointer(u)).bid)*8))
				if !(uint32((*_Blk)(unsafe.Pointer(b)).jmp.type1)-uint32(_Jretw) <= uint32(int32(_Jret0)-int32(_Jretw))) {
					libc.X__assert_fail(tls, __ccgo_ts+3914, __ccgo_ts+3725, uint32(356), uintptr(unsafe.Pointer(&qbe.s___func__31)))
				}
				(*_Blk)(unsafe.Pointer(b)).jmp.type1 = int16(_Jret0)
				(*_Blk)(unsafe.Pointer(b)).jmp.arg = _Ref{}
				goto _38
			}
			if !((*_Use)(unsafe.Pointer(u)).type1 == int32(_UIns)) {
				libc.X__assert_fail(tls, __ccgo_ts+3933, __ccgo_ts+3725, uint32(361), uintptr(unsafe.Pointer(&qbe.s___func__31)))
			}
			i = *(*uintptr)(unsafe.Pointer(u + 8))
			v41 = (*_Ins)(unsafe.Pointer(i)).to
			v42 = _Ref{}
			v43 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v41)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v42)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v41)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v42)) + 0))&0xfffffff8>>3)))
			goto _44
		_44:
			if !(v43 != 0) {
				v46 = (*_Ins)(unsafe.Pointer(i)).to
				v47 = v46
				v48 = _Ref{}
				v49 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v47)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v48)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v47)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v48)) + 0))&0xfffffff8>>3)))
				goto _50
			_50:
				if v49 != 0 {
					v51 = -int32(1)
					goto _52
				}
				v51 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v46)) + 0)) & 0x7 >> 0))
				goto _52
			_52:
				if !(v51 == int32(_RTmp)) {
					libc.X__assert_fail(tls, __ccgo_ts+3704, __ccgo_ts+3725, uint32(364), uintptr(unsafe.Pointer(&qbe.s___func__31)))
				}
				n++
				v53 = n
				x_vgrow(tls, qbe, bp+80, uint64(v53))
				*(*int32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 80)) + uintptr(n-int32(1))*4)) = int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0)) & 0xfffffff8 >> 3))
			} else {
				if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Oarg) <= uint32(int32(_Oargv)-int32(_Oarg)) {
					if !(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oargc)) {
						libc.X__assert_fail(tls, __ccgo_ts+3949, __ccgo_ts+3725, uint32(368), uintptr(unsafe.Pointer(&qbe.s___func__31)))
					}
					*(*_Ref)(unsafe.Pointer(i + 8 + 1*4)) = _Ref{
						__ccgo0: uint32(_RCon)&0x7<<0 | libc.Uint32FromInt32(1)&0x1fffffff<<3,
					} /* crash */
				} else {
					if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oblit0) {
						*(*_Ins)(unsafe.Pointer(i + libc.UintptrFromInt32(1)*16)) = _Ins{
							__ccgo0: uint32(_Onop) & 0x3fffffff << 0,
						}
					}
					*(*_Ins)(unsafe.Pointer(i)) = _Ins{
						__ccgo0: uint32(_Onop) & 0x3fffffff << 0,
					}
				}
			}
			goto _38
		_38:
			u += 16
		}
	}
	x_vfree(tls, qbe, *(*uintptr)(unsafe.Pointer(bp + 80)))
	/* fuse slots by decreasing size */
	qsort(tls, qbe, *(*uintptr)(unsafe.Pointer(bp + 24)), uint64(uint64(nsl)), uint64(56), __ccgo_fp(s_scmp))
	fused = uint32(0)
	n = 0
	for {
		if !(n < nsl) {
			break
		}
		*(*uintptr)(unsafe.Pointer(bp + 16)) = *(*uintptr)(unsafe.Pointer(bp + 24)) + uintptr(n)*56
		if (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 16)))).s != 0 {
			goto _55
		}
		(*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 16)))).s = *(*uintptr)(unsafe.Pointer(bp + 16))
		*(*_Range)(unsafe.Pointer(bp)) = (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 16)))).r
		*(*uintptr)(unsafe.Pointer(bp + 8)) = *(*uintptr)(unsafe.Pointer(bp + 16)) + uintptr(1)*56
		for {
			if !(*(*uintptr)(unsafe.Pointer(bp + 8)) < *(*uintptr)(unsafe.Pointer(bp + 24))+uintptr(nsl)*56) {
				break
			}
			if (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).s != 0 || !((*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).r.b != 0) {
				goto Skip
			}
			if s_rovlap(tls, qbe, *(*_Range)(unsafe.Pointer(bp)), (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).r) != 0 {
				/* O(n); can be approximated
				 * by 'goto Skip;' if need be
				 */
				m = n
				for {
					if !(*(*uintptr)(unsafe.Pointer(bp + 24))+uintptr(m)*56 < *(*uintptr)(unsafe.Pointer(bp + 8))) {
						break
					}
					if (*(*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 24)) + uintptr(m)*56))).s == *(*uintptr)(unsafe.Pointer(bp + 16)) {
						if s_rovlap(tls, qbe, (*(*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 24)) + uintptr(m)*56))).r, (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).r) != 0 {
							goto Skip
						}
					}
					goto _57
				_57:
					m++
				}
			}
			s_radd(tls, qbe, bp, (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).r.a)
			s_radd(tls, qbe, bp, (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).r.b-int32(1))
			(*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).s = *(*uintptr)(unsafe.Pointer(bp + 16))
			fused += uint32((*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).sz)
		Skip:
			goto _56
		_56:
			*(*uintptr)(unsafe.Pointer(bp + 8)) += 56
		}
		goto _55
	_55:
		n++
	}
	/* substitute fused slots */
	*(*uintptr)(unsafe.Pointer(bp + 8)) = *(*uintptr)(unsafe.Pointer(bp + 24))
	for {
		if !(*(*uintptr)(unsafe.Pointer(bp + 8)) < *(*uintptr)(unsafe.Pointer(bp + 24))+uintptr(nsl)*56) {
			break
		}
		t = (*_Fn)(unsafe.Pointer(fn)).tmp + uintptr((*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).t)*192
		/* the visit link is stale,
		 * reset it before the slot()
		 * calls below
		 */
		(*_Tmp)(unsafe.Pointer(t)).visit = int32((int64(*(*uintptr)(unsafe.Pointer(bp + 8))) - int64(*(*uintptr)(unsafe.Pointer(bp + 24)))) / 56)
		if !((*_Tmp)(unsafe.Pointer(t)).ndef == uint32(1) && (*_Tmp)(unsafe.Pointer(t)).def != 0) {
			libc.X__assert_fail(tls, __ccgo_ts+3891, __ccgo_ts+3725, uint32(415), uintptr(unsafe.Pointer(&qbe.s___func__31)))
		}
		if (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).s == *(*uintptr)(unsafe.Pointer(bp + 8)) {
			goto _58
		}
		*(*_Ins)(unsafe.Pointer((*_Tmp)(unsafe.Pointer(t)).def)) = _Ins{
			__ccgo0: uint32(_Onop) & 0x3fffffff << 0,
		}
		ts = (*_Fn)(unsafe.Pointer(fn)).tmp + uintptr((*_Slot)(unsafe.Pointer((*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).s)).t)*192
		if !((*_Tmp)(unsafe.Pointer(t)).bid == (*_Tmp)(unsafe.Pointer(ts)).bid) {
			libc.X__assert_fail(tls, __ccgo_ts+3964, __ccgo_ts+3725, uint32(420), uintptr(unsafe.Pointer(&qbe.s___func__31)))
		}
		if (*_Tmp)(unsafe.Pointer(t)).def < (*_Tmp)(unsafe.Pointer(ts)).def {
			/* make sure the slot we
			 * selected has a def that
			 * dominates its new uses
			 */
			*(*_Ins)(unsafe.Pointer((*_Tmp)(unsafe.Pointer(t)).def)) = *(*_Ins)(unsafe.Pointer((*_Tmp)(unsafe.Pointer(ts)).def))
			*(*_Ins)(unsafe.Pointer((*_Tmp)(unsafe.Pointer(ts)).def)) = _Ins{
				__ccgo0: uint32(_Onop) & 0x3fffffff << 0,
			}
			(*_Tmp)(unsafe.Pointer(ts)).def = (*_Tmp)(unsafe.Pointer(t)).def
		}
		u = (*_Tmp)(unsafe.Pointer(t)).use
		for {
			if !(u < (*_Tmp)(unsafe.Pointer(t)).use+uintptr((*_Tmp)(unsafe.Pointer(t)).nuse)*16) {
				break
			}
			if (*_Use)(unsafe.Pointer(u)).type1 == int32(_UJmp) {
				b = *(*uintptr)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).rpo + uintptr((*_Use)(unsafe.Pointer(u)).bid)*8))
				(*_Blk)(unsafe.Pointer(b)).jmp.arg = _Ref{
					__ccgo0: uint32(_RTmp)&0x7<<0 | uint32((*_Slot)(unsafe.Pointer((*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).s)).t)&0x1fffffff<<3,
				}
				goto _61
			}
			if !((*_Use)(unsafe.Pointer(u)).type1 == int32(_UIns)) {
				libc.X__assert_fail(tls, __ccgo_ts+3933, __ccgo_ts+3725, uint32(436), uintptr(unsafe.Pointer(&qbe.s___func__31)))
			}
			arg = *(*uintptr)(unsafe.Pointer(u + 8)) + 8
			n = 0
			for {
				if !(n < int32(2)) {
					break
				}
				v64 = *(*_Ref)(unsafe.Pointer(arg + uintptr(n)*4))
				v65 = _Ref{
					__ccgo0: uint32(_RTmp)&0x7<<0 | uint32((*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).t)&0x1fffffff<<3,
				}
				v66 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v64)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v65)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v64)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v65)) + 0))&0xfffffff8>>3)))
				goto _67
			_67:
				if v66 != 0 {
					*(*_Ref)(unsafe.Pointer(arg + uintptr(n)*4)) = _Ref{
						__ccgo0: uint32(_RTmp)&0x7<<0 | uint32((*_Slot)(unsafe.Pointer((*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).s)).t)&0x1fffffff<<3,
					}
				}
				goto _63
			_63:
				n++
			}
			goto _61
		_61:
			u += 16
		}
		goto _58
	_58:
		*(*uintptr)(unsafe.Pointer(bp + 8)) += 56
	}
	/* fix newly overlapping blits */
	n = 0
	for {
		if !(n < nbl) {
			break
		}
		i = *(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 56)) + uintptr(n)*8))
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oblit0) {
			if s_slot(tls, qbe, bp+8, bp+64, *(*_Ref)(unsafe.Pointer(i + 8)), fn, *(*uintptr)(unsafe.Pointer(bp + 24))) != 0 {
				if s_slot(tls, qbe, bp+16, bp+72, *(*_Ref)(unsafe.Pointer(i + 8 + 1*4)), fn, *(*uintptr)(unsafe.Pointer(bp + 24))) != 0 {
					if (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).s == (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 16)))).s && *(*_int64_t)(unsafe.Pointer(bp + 64)) < *(*_int64_t)(unsafe.Pointer(bp + 72)) {
						v69 = int32(int64(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&*(*_Ref)(unsafe.Pointer(i + libc.UintptrFromInt32(1)*16 + 8)))) + 0))&0xfffffff8>>3)))<<libc.Int32FromInt32(3)) >> int32(3)
						goto _70
					_70:
						sz = v69
						if !(sz >= 0) {
							libc.X__assert_fail(tls, __ccgo_ts+3982, __ccgo_ts+3725, uint32(452), uintptr(unsafe.Pointer(&qbe.s___func__31)))
						}
						*(*_Ref)(unsafe.Pointer(i + libc.UintptrFromInt32(1)*16 + 8)) = _Ref{
							__ccgo0: uint32(_RInt)&0x7<<0 | uint32(-sz&libc.Int32FromInt32(0x1fffffff))&0x1fffffff<<3,
						}
					}
				}
			}
		}
		goto _68
	_68:
		n++
	}
	x_vfree(tls, qbe, *(*uintptr)(unsafe.Pointer(bp + 56)))
	if qbe.x_debug[int32('M')] != 0 {
		*(*uintptr)(unsafe.Pointer(bp + 16)) = *(*uintptr)(unsafe.Pointer(bp + 24))
		for {
			if !(*(*uintptr)(unsafe.Pointer(bp + 16)) < *(*uintptr)(unsafe.Pointer(bp + 24))+uintptr(nsl)*56) {
				break
			}
			if (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 16)))).s != *(*uintptr)(unsafe.Pointer(bp + 16)) {
				goto _72
			}
			libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+3990, libc.VaList(bp+96, (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 16)))).sz))
			*(*uintptr)(unsafe.Pointer(bp + 8)) = *(*uintptr)(unsafe.Pointer(bp + 16))
			for {
				if !(*(*uintptr)(unsafe.Pointer(bp + 8)) < *(*uintptr)(unsafe.Pointer(bp + 24))+uintptr(nsl)*56) {
					break
				}
				if (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).s != *(*uintptr)(unsafe.Pointer(bp + 16)) {
					goto _73
				}
				libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+3885, libc.VaList(bp+96, (*_Fn)(unsafe.Pointer(fn)).tmp+uintptr((*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).t)*192))
				if (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).r.b != 0 {
					libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+4006, libc.VaList(bp+96, (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).r.a-ip, (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).r.b-ip))
				} else {
					libc.Xfputs(tls, __ccgo_ts+4014, libc.Xstderr)
				}
				goto _73
			_73:
				*(*uintptr)(unsafe.Pointer(bp + 8)) += 56
			}
			libc.Xfputs(tls, __ccgo_ts+481, libc.Xstderr)
			goto _72
		_72:
			*(*uintptr)(unsafe.Pointer(bp + 16)) += 56
		}
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+4017, libc.VaList(bp+96, freed, fused, total))
		x_printfn(tls, qbe, fn, libc.Xstderr)
	}
	*(*uintptr)(unsafe.Pointer(bp + 8)) = *(*uintptr)(unsafe.Pointer(bp + 24))
	for {
		if !(*(*uintptr)(unsafe.Pointer(bp + 8)) < *(*uintptr)(unsafe.Pointer(bp + 24))+uintptr(nsl)*56) {
			break
		}
		x_vfree(tls, qbe, (*_Slot)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 8)))).st)
		goto _74
	_74:
		*(*uintptr)(unsafe.Pointer(bp + 8)) += 56
	}
	x_vfree(tls, qbe, *(*uintptr)(unsafe.Pointer(bp + 24)))
}

func s_adduse(tls *libc.TLS, qbe *QBE, tmp uintptr, ty int32, b uintptr, va uintptr) {
	var ap _va_list
	var n int32
	var u, v2 uintptr
	var v1 _uint
	_, _, _, _, _ = ap, n, u, v1, v2
	if !((*_Tmp)(unsafe.Pointer(tmp)).use != 0) {
		return
	}
	ap = va
	n = int32((*_Tmp)(unsafe.Pointer(tmp)).nuse)
	v2 = tmp + 100
	*(*_uint)(unsafe.Pointer(v2))++
	v1 = *(*_uint)(unsafe.Pointer(v2))
	x_vgrow(tls, qbe, tmp+88, uint64(v1))
	u = (*_Tmp)(unsafe.Pointer(tmp)).use + uintptr(n)*16
	(*_Use)(unsafe.Pointer(u)).type1 = int32(ty)
	(*_Use)(unsafe.Pointer(u)).bid = (*_Blk)(unsafe.Pointer(b)).id
	switch ty {
	case int32(_UPhi):
		*(*uintptr)(unsafe.Pointer(u + 8)) = libc.VaUintptr(&ap)
	case int32(_UIns):
		*(*uintptr)(unsafe.Pointer(u + 8)) = libc.VaUintptr(&ap)
	case int32(_UJmp):
	default:
		x_die_(tls, qbe, __ccgo_ts+4055, __ccgo_ts+4061, 0)
	}
	_ = ap
}

// C documentation
//
//	/* fill usage, width, phi, and class information
//	 * must not change .visit fields
//	 */
func x_filluse(tls *libc.TLS, qbe *QBE, fn uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var a _uint
	var b, i, p, tmp uintptr
	var m, t, tp, w, v10, v16, v18, v23, v29, v31, v37, v39, v44, v46, v8 int32
	var v13, v14, v15, v21, v22, v26, v27, v28, v34, v35, v36, v41, v42, v43, v5, v6, v7 _Ref
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a, b, i, m, p, t, tmp, tp, w, v10, v13, v14, v15, v16, v18, v21, v22, v23, v26, v27, v28, v29, v31, v34, v35, v36, v37, v39, v41, v42, v43, v44, v46, v5, v6, v7, v8
	/* todo, is this the correct file? */
	tmp = (*_Fn)(unsafe.Pointer(fn)).tmp
	t = int32(_Tmp0)
	for {
		if !(t < (*_Fn)(unsafe.Pointer(fn)).ntmp) {
			break
		}
		(*(*_Tmp)(unsafe.Pointer(tmp + uintptr(t)*192))).def = uintptr(0)
		(*(*_Tmp)(unsafe.Pointer(tmp + uintptr(t)*192))).bid = -libc.Uint32FromUint32(1)
		(*(*_Tmp)(unsafe.Pointer(tmp + uintptr(t)*192))).ndef = uint32(0)
		(*(*_Tmp)(unsafe.Pointer(tmp + uintptr(t)*192))).nuse = uint32(0)
		(*(*_Tmp)(unsafe.Pointer(tmp + uintptr(t)*192))).cls = 0
		(*(*_Tmp)(unsafe.Pointer(tmp + uintptr(t)*192))).phi = 0
		(*(*_Tmp)(unsafe.Pointer(tmp + uintptr(t)*192))).width = int32(_WFull)
		if (*(*_Tmp)(unsafe.Pointer(tmp + uintptr(t)*192))).use == uintptr(0) {
			(*(*_Tmp)(unsafe.Pointer(tmp + uintptr(t)*192))).use = x_vnew(tls, qbe, uint64(0), uint64(16), int32(_PFn))
		}
		goto _1
	_1:
		t++
	}
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		p = (*_Blk)(unsafe.Pointer(b)).phi
		for {
			if !(p != 0) {
				break
			}
			v5 = (*_Phi)(unsafe.Pointer(p)).to
			v6 = v5
			v7 = _Ref{}
			v8 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0xfffffff8>>3)))
			goto _9
		_9:
			if v8 != 0 {
				v10 = -int32(1)
				goto _11
			}
			v10 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0)) & 0x7 >> 0))
			goto _11
		_11:
			if !(v10 == int32(_RTmp)) {
				libc.X__assert_fail(tls, __ccgo_ts+4073, __ccgo_ts+4055, uint32(62), uintptr(unsafe.Pointer(&qbe.s___func__22)))
			}
			tp = int32(_uint(*(*uint32)(unsafe.Pointer(p + 0)) & 0xfffffff8 >> 3))
			(*(*_Tmp)(unsafe.Pointer(tmp + uintptr(tp)*192))).bid = (*_Blk)(unsafe.Pointer(b)).id
			(*(*_Tmp)(unsafe.Pointer(tmp + uintptr(tp)*192))).ndef++
			(*(*_Tmp)(unsafe.Pointer(tmp + uintptr(tp)*192))).cls = int16((*_Phi)(unsafe.Pointer(p)).cls)
			tp = x_phicls(tls, qbe, tp, (*_Fn)(unsafe.Pointer(fn)).tmp)
			a = uint32(0)
			for {
				if !(a < (*_Phi)(unsafe.Pointer(p)).narg) {
					break
				}
				v13 = *(*_Ref)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).arg + uintptr(a)*4))
				v14 = v13
				v15 = _Ref{}
				v16 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v14)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v14)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0))&0xfffffff8>>3)))
				goto _17
			_17:
				if v16 != 0 {
					v18 = -int32(1)
					goto _19
				}
				v18 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v13)) + 0)) & 0x7 >> 0))
				goto _19
			_19:
				if v18 == int32(_RTmp) {
					t = int32(_uint(*(*uint32)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).arg + uintptr(a)*4 + 0)) & 0xfffffff8 >> 3))
					s_adduse(tls, qbe, tmp+uintptr(t)*192, int32(_UPhi), b, libc.VaList(bp+8, p))
					t = x_phicls(tls, qbe, t, (*_Fn)(unsafe.Pointer(fn)).tmp)
					if t != tp {
						(*(*_Tmp)(unsafe.Pointer(tmp + uintptr(t)*192))).phi = tp
					}
				}
				goto _12
			_12:
				a++
			}
			goto _3
		_3:
			p = (*_Phi)(unsafe.Pointer(p)).link
		}
		i = (*_Blk)(unsafe.Pointer(b)).ins
		for {
			if !(i < (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
				break
			}
			v21 = (*_Ins)(unsafe.Pointer(i)).to
			v22 = _Ref{}
			v23 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v21)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v22)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v21)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v22)) + 0))&0xfffffff8>>3)))
			goto _24
		_24:
			if !(v23 != 0) {
				v26 = (*_Ins)(unsafe.Pointer(i)).to
				v27 = v26
				v28 = _Ref{}
				v29 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v27)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v28)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v27)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v28)) + 0))&0xfffffff8>>3)))
				goto _30
			_30:
				if v29 != 0 {
					v31 = -int32(1)
					goto _32
				}
				v31 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v26)) + 0)) & 0x7 >> 0))
				goto _32
			_32:
				if !(v31 == int32(_RTmp)) {
					libc.X__assert_fail(tls, __ccgo_ts+3704, __ccgo_ts+4055, uint32(79), uintptr(unsafe.Pointer(&qbe.s___func__22)))
				}
				w = int32(_WFull)
				if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Oparsb) <= uint32(int32(_Oparuh)-int32(_Oparsb)) {
					w = int32(_Wsb) + (int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) - int32(_Oparsb))
				}
				if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Oloadsb) <= uint32(int32(_Oload)-int32(_Oloadsb)) && int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) != int32(_Oload) {
					w = int32(_Wsb) + (int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) - int32(_Oloadsb))
				}
				if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Oextsb) <= uint32(int32(_Oextuw)-int32(_Oextsb)) {
					w = int32(_Wsb) + (int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) - int32(_Oextsb))
				}
				if w == int32(_Wsw) || w == int32(_Wuw) {
					if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)) == int32(_Kw) {
						w = int32(_WFull)
					}
				}
				t = int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0)) & 0xfffffff8 >> 3))
				(*(*_Tmp)(unsafe.Pointer(tmp + uintptr(t)*192))).width = int32(w)
				(*(*_Tmp)(unsafe.Pointer(tmp + uintptr(t)*192))).def = i
				(*(*_Tmp)(unsafe.Pointer(tmp + uintptr(t)*192))).bid = (*_Blk)(unsafe.Pointer(b)).id
				(*(*_Tmp)(unsafe.Pointer(tmp + uintptr(t)*192))).ndef++
				(*(*_Tmp)(unsafe.Pointer(tmp + uintptr(t)*192))).cls = int16(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0)) & 0xc0000000 >> 30)))
			}
			m = 0
			for {
				if !(m < int32(2)) {
					break
				}
				v34 = *(*_Ref)(unsafe.Pointer(i + 8 + uintptr(m)*4))
				v35 = v34
				v36 = _Ref{}
				v37 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v35)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v36)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v35)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v36)) + 0))&0xfffffff8>>3)))
				goto _38
			_38:
				if v37 != 0 {
					v39 = -int32(1)
					goto _40
				}
				v39 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v34)) + 0)) & 0x7 >> 0))
				goto _40
			_40:
				if v39 == int32(_RTmp) {
					t = int32(_uint(*(*uint32)(unsafe.Pointer(i + 8 + uintptr(m)*4 + 0)) & 0xfffffff8 >> 3))
					s_adduse(tls, qbe, tmp+uintptr(t)*192, int32(_UIns), b, libc.VaList(bp+8, i))
				}
				goto _33
			_33:
				m++
			}
			goto _20
		_20:
			i += 16
		}
		v41 = (*_Blk)(unsafe.Pointer(b)).jmp.arg
		v42 = v41
		v43 = _Ref{}
		v44 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v42)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v43)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v42)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v43)) + 0))&0xfffffff8>>3)))
		goto _45
	_45:
		if v44 != 0 {
			v46 = -int32(1)
			goto _47
		}
		v46 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v41)) + 0)) & 0x7 >> 0))
		goto _47
	_47:
		if v46 == int32(_RTmp) {
			s_adduse(tls, qbe, tmp+uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(b + 20 + 4 + 0))&0xfffffff8>>3)))*192, int32(_UJmp), b, 0)
		}
		goto _2
	_2:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
}

func s_refindex(tls *libc.TLS, qbe *QBE, t int32, fn uintptr) (r _Ref) {
	return x_newtmp(tls, qbe, (*_Fn)(unsafe.Pointer(fn)).tmp+uintptr(t)*192, int32((*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(t)*192))).cls), fn)
}

func s_phiins(tls *libc.TLS, qbe *QBE, fn uintptr) {
	bp1 := tls.Alloc(48)
	defer tls.Free(48)
	var a, b, be, blist, bp, i, p, use, v22, v27, v32, v42, v45, v46, v51, v56, v61 uintptr
	var defb, n, v23, v28, v3, v44, v47, v52, v57 _uint
	var nt, ok, t, v12, v16, v20, v25, v30, v35, v39, v49, v54, v59, v8 int32
	var r, v10, v11, v14, v15, v18, v19, v33, v34, v37, v38, v6, v7 _Ref
	var v41 bool
	var _ /* defs at bp+16 */ [1]_BSet
	var _ /* k at bp+32 */ int16
	var _ /* u at bp+0 */ [1]_BSet
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a, b, be, blist, bp, defb, i, n, nt, ok, p, r, t, use, v10, v11, v12, v14, v15, v16, v18, v19, v20, v22, v23, v25, v27, v28, v3, v30, v32, v33, v34, v35, v37, v38, v39, v41, v42, v44, v45, v46, v47, v49, v51, v52, v54, v56, v57, v59, v6, v61, v7, v8
	x_bsinit(tls, qbe, bp1, (*_Fn)(unsafe.Pointer(fn)).nblk)
	x_bsinit(tls, qbe, bp1+16, (*_Fn)(unsafe.Pointer(fn)).nblk)
	blist = x_emalloc(tls, qbe, uint64((*_Fn)(unsafe.Pointer(fn)).nblk)*uint64(8))
	be = blist + uintptr((*_Fn)(unsafe.Pointer(fn)).nblk)*8
	nt = (*_Fn)(unsafe.Pointer(fn)).ntmp
	t = int32(_Tmp0)
	for {
		if !(t < nt) {
			break
		}
		(*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(t)*192))).visit = 0
		if (*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(t)*192))).phi != 0 {
			goto _1
		}
		if (*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(t)*192))).ndef == uint32(1) {
			ok = int32(1)
			defb = (*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(t)*192))).bid
			use = (*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(t)*192))).use
			n = (*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(t)*192))).nuse
			for {
				v3 = n
				n--
				if !(v3 != 0) {
					break
				}
				ok &= libc.BoolInt32((*_Use)(unsafe.Pointer(use)).bid == defb)
				goto _2
			_2:
				use += 16
			}
			if ok != 0 || defb == (*_Blk)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).start)).id {
				goto _1
			}
		}
		x_bszero(tls, qbe, bp1)
		*(*int16)(unsafe.Pointer(bp1 + 32)) = int16(-int32(1))
		bp = be
		b = (*_Fn)(unsafe.Pointer(fn)).start
		for {
			if !(b != 0) {
				break
			}
			(*_Blk)(unsafe.Pointer(b)).visit = uint32(0)
			r = _Ref{}
			i = (*_Blk)(unsafe.Pointer(b)).ins
			for {
				if !(i < (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
					break
				}
				v6 = r
				v7 = _Ref{}
				v8 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0xfffffff8>>3)))
				goto _9
			_9:
				if !(v8 != 0) {
					v10 = *(*_Ref)(unsafe.Pointer(i + 8))
					v11 = _Ref{
						__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(uint32(t))&0x1fffffff<<3,
					}
					v12 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0))&0xfffffff8>>3)))
					goto _13
				_13:
					if v12 != 0 {
						*(*_Ref)(unsafe.Pointer(i + 8)) = r
					}
					v14 = *(*_Ref)(unsafe.Pointer(i + 8 + 1*4))
					v15 = _Ref{
						__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(uint32(t))&0x1fffffff<<3,
					}
					v16 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v14)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v14)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0))&0xfffffff8>>3)))
					goto _17
				_17:
					if v16 != 0 {
						*(*_Ref)(unsafe.Pointer(i + 8 + 1*4)) = r
					}
				}
				v18 = (*_Ins)(unsafe.Pointer(i)).to
				v19 = _Ref{
					__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(uint32(t))&0x1fffffff<<3,
				}
				v20 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v18)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v19)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v18)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v19)) + 0))&0xfffffff8>>3)))
				goto _21
			_21:
				if v20 != 0 {
					v22 = b + 136
					v23 = uint32(uint32(t))
					if !(v23 < (*_BSet)(unsafe.Pointer(v22)).nt*uint32(_NBit)) {
						libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+4094)
					}
					v25 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v22)).t + uintptr(v23/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v23%uint32(_NBit))) != uint64(0))
					goto _26
				_26:
					if !(v25 != 0) {
						r = s_refindex(tls, qbe, t, fn)
						(*_Ins)(unsafe.Pointer(i)).to = r
					} else {
						v27 = bp1
						v28 = (*_Blk)(unsafe.Pointer(b)).id
						if !(v28 < (*_BSet)(unsafe.Pointer(v27)).nt*uint32(_NBit)) {
							libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+4094)
						}
						v30 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v27)).t + uintptr(v28/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v28%uint32(_NBit))) != uint64(0))
						goto _31
					_31:
						if !(v30 != 0) {
							x_bsset(tls, qbe, bp1, (*_Blk)(unsafe.Pointer(b)).id)
							bp -= 8
							v32 = bp
							*(*uintptr)(unsafe.Pointer(v32)) = b
						}
						if x_clsmerge(tls, qbe, bp1+32, int16(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)))) != 0 {
							x_die_(tls, qbe, __ccgo_ts+4055, __ccgo_ts+4101, 0)
						}
					}
				}
				goto _5
			_5:
				i += 16
			}
			v33 = r
			v34 = _Ref{}
			v35 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v33)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v34)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v33)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v34)) + 0))&0xfffffff8>>3)))
			goto _36
		_36:
			if v41 = !(v35 != 0); v41 {
				v37 = (*_Blk)(unsafe.Pointer(b)).jmp.arg
				v38 = _Ref{
					__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(uint32(t))&0x1fffffff<<3,
				}
				v39 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v37)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v38)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v37)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v38)) + 0))&0xfffffff8>>3)))
				goto _40
			_40:
			}
			if v41 && v39 != 0 {
				(*_Blk)(unsafe.Pointer(b)).jmp.arg = r
			}
			goto _4
		_4:
			b = (*_Blk)(unsafe.Pointer(b)).link
		}
		x_bscopy(tls, qbe, bp1+16, bp1)
		for bp != be {
			(*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(t)*192))).visit = t
			v42 = bp
			bp += 8
			b = *(*uintptr)(unsafe.Pointer(v42))
			x_bsclr(tls, qbe, bp1, (*_Blk)(unsafe.Pointer(b)).id)
			n = uint32(0)
			for {
				if !(n < (*_Blk)(unsafe.Pointer(b)).nfron) {
					break
				}
				a = *(*uintptr)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b)).fron + uintptr(n)*8))
				v45 = a + 60
				v44 = *(*_uint)(unsafe.Pointer(v45))
				*(*_uint)(unsafe.Pointer(v45))++
				if v44 == uint32(0) {
					v46 = a + 120
					v47 = uint32(uint32(t))
					if !(v47 < (*_BSet)(unsafe.Pointer(v46)).nt*uint32(_NBit)) {
						libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+4094)
					}
					v49 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v46)).t + uintptr(v47/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v47%uint32(_NBit))) != uint64(0))
					goto _50
				_50:
					if v49 != 0 {
						p = x_alloc(tls, qbe, uint64(40))
						(*_Phi)(unsafe.Pointer(p)).cls = int32(*(*int16)(unsafe.Pointer(bp1 + 32)))
						(*_Phi)(unsafe.Pointer(p)).to = _Ref{
							__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(uint32(t))&0x1fffffff<<3,
						}
						(*_Phi)(unsafe.Pointer(p)).link = (*_Blk)(unsafe.Pointer(a)).phi
						(*_Phi)(unsafe.Pointer(p)).arg = x_vnew(tls, qbe, uint64(0), uint64(4), int32(_PFn))
						(*_Phi)(unsafe.Pointer(p)).blk = x_vnew(tls, qbe, uint64(0), uint64(8), int32(_PFn))
						(*_Blk)(unsafe.Pointer(a)).phi = p
						v51 = bp1 + 16
						v52 = (*_Blk)(unsafe.Pointer(a)).id
						if !(v52 < (*_BSet)(unsafe.Pointer(v51)).nt*uint32(_NBit)) {
							libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+4094)
						}
						v54 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v51)).t + uintptr(v52/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v52%uint32(_NBit))) != uint64(0))
						goto _55
					_55:
						if !(v54 != 0) {
							v56 = bp1
							v57 = (*_Blk)(unsafe.Pointer(a)).id
							if !(v57 < (*_BSet)(unsafe.Pointer(v56)).nt*uint32(_NBit)) {
								libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+4094)
							}
							v59 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v56)).t + uintptr(v57/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v57%uint32(_NBit))) != uint64(0))
							goto _60
						_60:
							if !(v59 != 0) {
								x_bsset(tls, qbe, bp1, (*_Blk)(unsafe.Pointer(a)).id)
								bp -= 8
								v61 = bp
								*(*uintptr)(unsafe.Pointer(v61)) = a
							}
						}
					}
				}
				goto _43
			_43:
				n++
			}
		}
		goto _1
	_1:
		t++
	}
	libc.Xfree(tls, blist)
}

type _Name = struct {
	r  _Ref
	b  uintptr
	up uintptr
}

type _Name1 = struct {
	r  _Ref
	b  uintptr
	up uintptr
}

func s_nnew(tls *libc.TLS, qbe *QBE, r _Ref, b uintptr, up uintptr) (r1 uintptr) {
	var n uintptr
	_ = n
	if qbe.s_namel != 0 {
		n = qbe.s_namel
		qbe.s_namel = (*_Name)(unsafe.Pointer(n)).up
	} else {
		/* could use alloc, here
		 * but namel should be reset
		 */
		n = x_emalloc(tls, qbe, uint64(24))
	}
	(*_Name)(unsafe.Pointer(n)).r = r
	(*_Name)(unsafe.Pointer(n)).b = b
	(*_Name)(unsafe.Pointer(n)).up = up
	return n
}

func s_nfree(tls *libc.TLS, qbe *QBE, n uintptr) {
	(*_Name)(unsafe.Pointer(n)).up = qbe.s_namel
	qbe.s_namel = n
}

func s_rendef(tls *libc.TLS, qbe *QBE, r uintptr, b uintptr, stk uintptr, fn uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var t, v3 int32
	var v1, v2 _Ref
	var _ /* r1 at bp+0 */ _Ref
	_, _, _, _ = t, v1, v2, v3
	t = int32(_uint(*(*uint32)(unsafe.Pointer(r + 0)) & 0xfffffff8 >> 3))
	v1 = *(*_Ref)(unsafe.Pointer(r))
	v2 = _Ref{}
	v3 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)))
	goto _4
_4:
	if v3 != 0 || !((*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(t)*192))).visit != 0) {
		return
	}
	*(*_Ref)(unsafe.Pointer(bp)) = s_refindex(tls, qbe, t, fn)
	(*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*192))).visit = t
	*(*uintptr)(unsafe.Pointer(stk + uintptr(t)*8)) = s_nnew(tls, qbe, *(*_Ref)(unsafe.Pointer(bp)), b, *(*uintptr)(unsafe.Pointer(stk + uintptr(t)*8)))
	*(*_Ref)(unsafe.Pointer(r)) = *(*_Ref)(unsafe.Pointer(bp))
}

func s_getstk(tls *libc.TLS, qbe *QBE, t int32, b uintptr, stk uintptr) (r _Ref) {
	var n, n1 uintptr
	_, _ = n, n1
	n = *(*uintptr)(unsafe.Pointer(stk + uintptr(t)*8))
	for n != 0 && !(x_dom(tls, qbe, (*_Name)(unsafe.Pointer(n)).b, b) != 0) {
		n1 = n
		n = (*_Name)(unsafe.Pointer(n)).up
		s_nfree(tls, qbe, n1)
	}
	*(*uintptr)(unsafe.Pointer(stk + uintptr(t)*8)) = n
	if !(n != 0) {
		/* uh, oh, warn */
		return _Ref{
			__ccgo0: uint32(_RCon)&0x7<<0 | libc.Uint32FromInt32(0)&0x1fffffff<<3,
		}
	} else {
		return (*_Name)(unsafe.Pointer(n)).r
	}
	return r
}

func s_renblk(tls *libc.TLS, qbe *QBE, b uintptr, stk uintptr, fn uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var i, p, ps, s, v18, v20, v24 uintptr
	var m, t, v14, v16, v22, v7, v9 int32
	var v11, v12, v13, v4, v5, v6 _Ref
	var v23 _uint
	var _ /* succ at bp+0 */ [3]uintptr
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = i, m, p, ps, s, t, v11, v12, v13, v14, v16, v18, v20, v22, v23, v24, v4, v5, v6, v7, v9
	p = (*_Blk)(unsafe.Pointer(b)).phi
	for {
		if !(p != 0) {
			break
		}
		s_rendef(tls, qbe, p, b, stk, fn)
		goto _1
	_1:
		p = (*_Phi)(unsafe.Pointer(p)).link
	}
	i = (*_Blk)(unsafe.Pointer(b)).ins
	for {
		if !(i < (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
			break
		}
		m = 0
		for {
			if !(m < int32(2)) {
				break
			}
			t = int32(_uint(*(*uint32)(unsafe.Pointer(i + 8 + uintptr(m)*4 + 0)) & 0xfffffff8 >> 3))
			v4 = *(*_Ref)(unsafe.Pointer(i + 8 + uintptr(m)*4))
			v5 = v4
			v6 = _Ref{}
			v7 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0xfffffff8>>3)))
			goto _8
		_8:
			if v7 != 0 {
				v9 = -int32(1)
				goto _10
			}
			v9 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0)) & 0x7 >> 0))
			goto _10
		_10:
			if v9 == int32(_RTmp) {
				if (*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(t)*192))).visit != 0 {
					*(*_Ref)(unsafe.Pointer(i + 8 + uintptr(m)*4)) = s_getstk(tls, qbe, t, b, stk)
				}
			}
			goto _3
		_3:
			m++
		}
		s_rendef(tls, qbe, i+4, b, stk, fn)
		goto _2
	_2:
		i += 16
	}
	t = int32(_uint(*(*uint32)(unsafe.Pointer(b + 20 + 4 + 0)) & 0xfffffff8 >> 3))
	v11 = (*_Blk)(unsafe.Pointer(b)).jmp.arg
	v12 = v11
	v13 = _Ref{}
	v14 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v12)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v13)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v12)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v13)) + 0))&0xfffffff8>>3)))
	goto _15
_15:
	if v14 != 0 {
		v16 = -int32(1)
		goto _17
	}
	v16 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0)) & 0x7 >> 0))
	goto _17
_17:
	if v16 == int32(_RTmp) {
		if (*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(t)*192))).visit != 0 {
			(*_Blk)(unsafe.Pointer(b)).jmp.arg = s_getstk(tls, qbe, t, b, stk)
		}
	}
	(*(*[3]uintptr)(unsafe.Pointer(bp)))[0] = (*_Blk)(unsafe.Pointer(b)).s1
	if (*_Blk)(unsafe.Pointer(b)).s2 == (*_Blk)(unsafe.Pointer(b)).s1 {
		v18 = uintptr(0)
	} else {
		v18 = (*_Blk)(unsafe.Pointer(b)).s2
	}
	(*(*[3]uintptr)(unsafe.Pointer(bp)))[int32(1)] = v18
	(*(*[3]uintptr)(unsafe.Pointer(bp)))[int32(2)] = uintptr(0)
	ps = bp
	for {
		v20 = *(*uintptr)(unsafe.Pointer(ps))
		s = v20
		if !(v20 != 0) {
			break
		}
		p = (*_Blk)(unsafe.Pointer(s)).phi
		for {
			if !(p != 0) {
				break
			}
			t = int32(_uint(*(*uint32)(unsafe.Pointer(p + 0)) & 0xfffffff8 >> 3))
			v22 = (*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(t)*192))).visit
			t = v22
			if v22 != 0 {
				v24 = p + 24
				v23 = *(*_uint)(unsafe.Pointer(v24))
				*(*_uint)(unsafe.Pointer(v24))++
				m = int32(v23)
				x_vgrow(tls, qbe, p+8, uint64((*_Phi)(unsafe.Pointer(p)).narg))
				x_vgrow(tls, qbe, p+16, uint64((*_Phi)(unsafe.Pointer(p)).narg))
				*(*_Ref)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).arg + uintptr(m)*4)) = s_getstk(tls, qbe, t, b, stk)
				*(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).blk + uintptr(m)*8)) = b
			}
			goto _21
		_21:
			p = (*_Phi)(unsafe.Pointer(p)).link
		}
		goto _19
	_19:
		ps += 8
	}
	s = (*_Blk)(unsafe.Pointer(b)).dom
	for {
		if !(s != 0) {
			break
		}
		s_renblk(tls, qbe, s, stk, fn)
		goto _25
	_25:
		s = (*_Blk)(unsafe.Pointer(s)).dlink
	}
}

// C documentation
//
//	/* require rpo and use */
func x_ssa(tls *libc.TLS, qbe *QBE, fn uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var b, b1, n, stk, v4 uintptr
	var d, nt, v3 int32
	_, _, _, _, _, _, _, _ = b, b1, d, n, nt, stk, v3, v4
	nt = (*_Fn)(unsafe.Pointer(fn)).ntmp
	stk = x_emalloc(tls, qbe, uint64(uint64(nt))*uint64(8))
	d = int32(qbe.x_debug[int32('L')])
	qbe.x_debug[int32('L')] = 0
	x_filldom(tls, qbe, fn)
	if qbe.x_debug[int32('N')] != 0 {
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+4115, 0)
		b1 = (*_Fn)(unsafe.Pointer(fn)).start
		for {
			if !(b1 != 0) {
				break
			}
			if !((*_Blk)(unsafe.Pointer(b1)).dom != 0) {
				goto _1
			}
			libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+4131, libc.VaList(bp+8, b1+180))
			b = (*_Blk)(unsafe.Pointer(b1)).dom
			for {
				if !(b != 0) {
					break
				}
				libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+477, libc.VaList(bp+8, b+180))
				goto _2
			_2:
				b = (*_Blk)(unsafe.Pointer(b)).dlink
			}
			libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+113, 0)
			goto _1
		_1:
			b1 = (*_Blk)(unsafe.Pointer(b1)).link
		}
	}
	x_fillfron(tls, qbe, fn)
	x_filllive(tls, qbe, fn)
	s_phiins(tls, qbe, fn)
	s_renblk(tls, qbe, (*_Fn)(unsafe.Pointer(fn)).start, stk, fn)
	for {
		v3 = nt
		nt--
		if !(v3 != 0) {
			break
		}
		for {
			v4 = *(*uintptr)(unsafe.Pointer(stk + uintptr(nt)*8))
			n = v4
			if !(v4 != 0) {
				break
			}
			*(*uintptr)(unsafe.Pointer(stk + uintptr(nt)*8)) = (*_Name)(unsafe.Pointer(n)).up
			s_nfree(tls, qbe, n)
		}
	}
	qbe.x_debug[int32('L')] = int8(int8(d))
	libc.Xfree(tls, stk)
	if qbe.x_debug[int32('N')] != 0 {
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+4137, 0)
		x_printfn(tls, qbe, fn, libc.Xstderr)
	}
}

func s_phicheck(tls *libc.TLS, qbe *QBE, p uintptr, b uintptr, t _Ref) (r int32) {
	var b1 uintptr
	var n _uint
	var v2, v3 _Ref
	var v4 int32
	_, _, _, _, _ = b1, n, v2, v3, v4
	n = uint32(0)
	for {
		if !(n < (*_Phi)(unsafe.Pointer(p)).narg) {
			break
		}
		v2 = *(*_Ref)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).arg + uintptr(n)*4))
		v3 = t
		v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
		goto _5
	_5:
		if v4 != 0 {
			b1 = *(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).blk + uintptr(n)*8))
			if b1 != b && !(x_sdom(tls, qbe, b, b1) != 0) {
				return int32(1)
			}
		}
		goto _1
	_1:
		n++
	}
	return 0
}

// C documentation
//
//	/* require use and ssa */
func x_ssacheck(tls *libc.TLS, qbe *QBE, fn uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var b, bu, i, p, t, u uintptr
	var v11, v9 int32
	var v6, v7, v8 _Ref
	var _ /* r at bp+0 */ _Ref
	_, _, _, _, _, _, _, _, _, _, _ = b, bu, i, p, t, u, v11, v6, v7, v8, v9
	t = (*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(_Tmp0)*192
	for {
		if !((int64(int64(t))-int64((*_Fn)(unsafe.Pointer(fn)).tmp))/192 < int64((*_Fn)(unsafe.Pointer(fn)).ntmp)) {
			break
		}
		if (*_Tmp)(unsafe.Pointer(t)).ndef > uint32(1) {
			x_err(tls, qbe, __ccgo_ts+4165, libc.VaList(bp+16, t))
		}
		if (*_Tmp)(unsafe.Pointer(t)).nuse > uint32(0) && (*_Tmp)(unsafe.Pointer(t)).ndef == uint32(0) {
			bu = *(*uintptr)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).rpo + uintptr((*(*_Use)(unsafe.Pointer((*_Tmp)(unsafe.Pointer(t)).use))).bid)*8))
			goto Err
		}
		goto _1
	_1:
		t += 192
	}
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		p = (*_Blk)(unsafe.Pointer(b)).phi
		for {
			if !(p != 0) {
				break
			}
			*(*_Ref)(unsafe.Pointer(bp)) = (*_Phi)(unsafe.Pointer(p)).to
			t = (*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*192
			u = (*_Tmp)(unsafe.Pointer(t)).use
			for {
				if !(u < (*_Tmp)(unsafe.Pointer(t)).use+uintptr((*_Tmp)(unsafe.Pointer(t)).nuse)*16) {
					break
				}
				bu = *(*uintptr)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).rpo + uintptr((*_Use)(unsafe.Pointer(u)).bid)*8))
				if (*_Use)(unsafe.Pointer(u)).type1 == int32(_UPhi) {
					if s_phicheck(tls, qbe, *(*uintptr)(unsafe.Pointer(u + 8)), b, *(*_Ref)(unsafe.Pointer(bp))) != 0 {
						goto Err
					}
				} else {
					if bu != b && !(x_sdom(tls, qbe, b, bu) != 0) {
						goto Err
					}
				}
				goto _4
			_4:
				u += 16
			}
			goto _3
		_3:
			p = (*_Phi)(unsafe.Pointer(p)).link
		}
		i = (*_Blk)(unsafe.Pointer(b)).ins
		for {
			if !(i < (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
				break
			}
			v6 = (*_Ins)(unsafe.Pointer(i)).to
			v7 = v6
			v8 = _Ref{}
			v9 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0))&0xfffffff8>>3)))
			goto _10
		_10:
			if v9 != 0 {
				v11 = -int32(1)
				goto _12
			}
			v11 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0)) & 0x7 >> 0))
			goto _12
		_12:
			if v11 != int32(_RTmp) {
				goto _5
			}
			*(*_Ref)(unsafe.Pointer(bp)) = (*_Ins)(unsafe.Pointer(i)).to
			t = (*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*192
			u = (*_Tmp)(unsafe.Pointer(t)).use
			for {
				if !(u < (*_Tmp)(unsafe.Pointer(t)).use+uintptr((*_Tmp)(unsafe.Pointer(t)).nuse)*16) {
					break
				}
				bu = *(*uintptr)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).rpo + uintptr((*_Use)(unsafe.Pointer(u)).bid)*8))
				if (*_Use)(unsafe.Pointer(u)).type1 == int32(_UPhi) {
					if s_phicheck(tls, qbe, *(*uintptr)(unsafe.Pointer(u + 8)), b, *(*_Ref)(unsafe.Pointer(bp))) != 0 {
						goto Err
					}
				} else {
					if bu == b {
						if (*_Use)(unsafe.Pointer(u)).type1 == int32(_UIns) {
							if *(*uintptr)(unsafe.Pointer(u + 8)) <= i {
								goto Err
							}
						}
					} else {
						if !(x_sdom(tls, qbe, b, bu) != 0) {
							goto Err
						}
					}
				}
				goto _13
			_13:
				u += 16
			}
			goto _5
		_5:
			i += 16
		}
		goto _2
	_2:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	return
Err:
	if (*_Tmp)(unsafe.Pointer(t)).visit != 0 {
		x_die_(tls, qbe, __ccgo_ts+4055, __ccgo_ts+4207, libc.VaList(bp+16, t))
	} else {
		x_err(tls, qbe, __ccgo_ts+4235, libc.VaList(bp+16, t, bu+180))
	}
}

func x_getalias(tls *libc.TLS, qbe *QBE, a uintptr, _r _Ref, fn uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var c uintptr
	var v1, v2, v3 _Ref
	var v4, v6 int32
	_, _, _, _, _, _ = c, v1, v2, v3, v4, v6
	v1 = *(*_Ref)(unsafe.Pointer(bp))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	switch v6 {
	default:
		x_die_(tls, qbe, __ccgo_ts+4279, __ccgo_ts+4061, 0)
		fallthrough
	case int32(_RTmp):
		*(*_Alias)(unsafe.Pointer(a)) = (*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*192))).alias
		if (*_Alias)(unsafe.Pointer(a)).type1&int32(1) != 0 {
			(*_Alias)(unsafe.Pointer(a)).type1 = (*_Alias)(unsafe.Pointer((*_Alias)(unsafe.Pointer(a)).slot)).type1
		}
		if !((*_Alias)(unsafe.Pointer(a)).type1 != int32(_ABot)) {
			libc.X__assert_fail(tls, __ccgo_ts+4287, __ccgo_ts+4279, uint32(15), uintptr(unsafe.Pointer(&qbe.s___func__23)))
		}
	case int32(_RCon):
		c = (*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*32
		if (*_Con)(unsafe.Pointer(c)).type1 == int32(_CAddr) {
			(*_Alias)(unsafe.Pointer(a)).type1 = int32(_ASym)
			(*_Alias)(unsafe.Pointer(a)).u.sym = (*_Con)(unsafe.Pointer(c)).sym
		} else {
			(*_Alias)(unsafe.Pointer(a)).type1 = int32(_ACon)
		}
		(*_Alias)(unsafe.Pointer(a)).offset = *(*_int64_t)(unsafe.Pointer(c + 16))
		(*_Alias)(unsafe.Pointer(a)).slot = uintptr(0)
		break
	}
}

func x_alias(tls *libc.TLS, qbe *QBE, p _Ref, op int32, sp int32, q _Ref, sq int32, delta uintptr, fn uintptr) (r int32) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	var ovlap int32
	var _ /* ap at bp+0 */ _Alias
	var _ /* aq at bp+40 */ _Alias
	_ = ovlap
	x_getalias(tls, qbe, bp, p, fn)
	x_getalias(tls, qbe, bp+40, q, fn)
	(*(*_Alias)(unsafe.Pointer(bp))).offset += int64(int64(op))
	/* when delta is meaningful (ovlap == 1),
	 * we do not overflow int because sp and
	 * sq are bounded by 2^28 */
	*(*int32)(unsafe.Pointer(delta)) = int32((*(*_Alias)(unsafe.Pointer(bp))).offset - (*(*_Alias)(unsafe.Pointer(bp + 40))).offset)
	ovlap = libc.BoolInt32((*(*_Alias)(unsafe.Pointer(bp))).offset < (*(*_Alias)(unsafe.Pointer(bp + 40))).offset+int64(int64(sq)) && (*(*_Alias)(unsafe.Pointer(bp + 40))).offset < (*(*_Alias)(unsafe.Pointer(bp))).offset+int64(int64(sp)))
	if (*(*_Alias)(unsafe.Pointer(bp))).type1&int32(1) != 0 && (*(*_Alias)(unsafe.Pointer(bp + 40))).type1&int32(1) != 0 {
		/* if both are offsets of the same
		 * stack slot, they alias iif they
		 * overlap */
		if (*(*_Alias)(unsafe.Pointer(bp))).base == (*(*_Alias)(unsafe.Pointer(bp + 40))).base && ovlap != 0 {
			return int32(_MustAlias)
		}
		return int32(_NoAlias)
	}
	if (*(*_Alias)(unsafe.Pointer(bp))).type1 == int32(_ASym) && (*(*_Alias)(unsafe.Pointer(bp + 40))).type1 == int32(_ASym) {
		/* they conservatively alias if the
		 * symbols are different, or they
		 * alias for sure if they overlap */
		if !(x_symeq(tls, qbe, *(*_Sym)(unsafe.Pointer(bp + 16)), *(*_Sym)(unsafe.Pointer(bp + 40 + 16))) != 0) {
			return int32(_MayAlias)
		}
		if ovlap != 0 {
			return int32(_MustAlias)
		}
		return int32(_NoAlias)
	}
	if (*(*_Alias)(unsafe.Pointer(bp))).type1 == int32(_ACon) && (*(*_Alias)(unsafe.Pointer(bp + 40))).type1 == int32(_ACon) || (*(*_Alias)(unsafe.Pointer(bp))).type1 == (*(*_Alias)(unsafe.Pointer(bp + 40))).type1 && (*(*_Alias)(unsafe.Pointer(bp))).base == (*(*_Alias)(unsafe.Pointer(bp + 40))).base {
		if !((*(*_Alias)(unsafe.Pointer(bp))).type1 == int32(_ACon) || (*(*_Alias)(unsafe.Pointer(bp))).type1 == int32(_AUnk)) {
			libc.X__assert_fail(tls, __ccgo_ts+4303, __ccgo_ts+4279, uint32(67), uintptr(unsafe.Pointer(&qbe.s___func__24)))
		}
		/* if they have the same base, we
		 * can rely on the offsets only */
		if ovlap != 0 {
			return int32(_MustAlias)
		}
		return int32(_NoAlias)
	}
	/* if one of the two is unknown
	 * there may be aliasing unless
	 * the other is provably local */
	if (*(*_Alias)(unsafe.Pointer(bp))).type1 == int32(_AUnk) && (*(*_Alias)(unsafe.Pointer(bp + 40))).type1 != int32(_ALoc) {
		return int32(_MayAlias)
	}
	if (*(*_Alias)(unsafe.Pointer(bp + 40))).type1 == int32(_AUnk) && (*(*_Alias)(unsafe.Pointer(bp))).type1 != int32(_ALoc) {
		return int32(_MayAlias)
	}
	return int32(_NoAlias)
}

func x_escapes(tls *libc.TLS, qbe *QBE, _r _Ref, fn uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var a uintptr
	var v1, v2, v3 _Ref
	var v4, v6 int32
	_, _, _, _, _, _ = a, v1, v2, v3, v4, v6
	v1 = *(*_Ref)(unsafe.Pointer(bp))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	if v6 != int32(_RTmp) {
		return int32(1)
	}
	a = (*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*192 + 144
	return libc.BoolInt32(!((*_Alias)(unsafe.Pointer(a)).type1&libc.Int32FromInt32(1) != 0) || (*_Alias)(unsafe.Pointer((*_Alias)(unsafe.Pointer(a)).slot)).type1 == int32(_AEsc))
}

func s_esc(tls *libc.TLS, qbe *QBE, _r _Ref, fn uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var a uintptr
	var v10, v11, v2, v3, v4, v9 _Ref
	var v12, v14, v5, v7 int32
	_, _, _, _, _, _, _, _, _, _, _ = a, v10, v11, v12, v14, v2, v3, v4, v5, v7, v9
	v2 = *(*_Ref)(unsafe.Pointer(bp))
	v3 = v2
	v4 = _Ref{}
	v5 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0xfffffff8>>3)))
	goto _6
_6:
	if v5 != 0 {
		v7 = -int32(1)
		goto _8
	}
	v7 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0)) & 0x7 >> 0))
	goto _8
_8:
	if !(v7 <= int32(_RType)) {
		libc.X__assert_fail(tls, __ccgo_ts+4338, __ccgo_ts+4279, uint32(102), uintptr(unsafe.Pointer(&qbe.s___func__25)))
	}
	v9 = *(*_Ref)(unsafe.Pointer(bp))
	v10 = v9
	v11 = _Ref{}
	v12 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0))&0xfffffff8>>3)))
	goto _13
_13:
	if v12 != 0 {
		v14 = -int32(1)
		goto _15
	}
	v14 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0)) & 0x7 >> 0))
	goto _15
_15:
	if v14 == int32(_RTmp) {
		a = (*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*192 + 144
		if (*_Alias)(unsafe.Pointer(a)).type1&int32(1) != 0 {
			(*_Alias)(unsafe.Pointer((*_Alias)(unsafe.Pointer(a)).slot)).type1 = int32(_AEsc)
		}
	}
}

func s_store1(tls *libc.TLS, qbe *QBE, _r _Ref, sz int32, fn uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var a uintptr
	var m _bits
	var off _int64_t
	var v1, v2, v3 _Ref
	var v4, v6 int32
	_, _, _, _, _, _, _, _ = a, m, off, v1, v2, v3, v4, v6
	v1 = *(*_Ref)(unsafe.Pointer(bp))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	if v6 == int32(_RTmp) {
		a = (*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*192 + 144
		if (*_Alias)(unsafe.Pointer(a)).slot != 0 {
			if !((*_Alias)(unsafe.Pointer(a)).type1&int32(1) != 0) {
				libc.X__assert_fail(tls, __ccgo_ts+4356, __ccgo_ts+4279, uint32(120), uintptr(unsafe.Pointer(&qbe.s___func__26)))
			}
			off = (*_Alias)(unsafe.Pointer(a)).offset
			if sz >= int32(_NBit) || (off < 0 || off >= int64(_NBit)) {
				m = uint64(-libc.Int32FromInt32(1))
			} else {
				m = (libc.Uint64FromInt32(1)<<sz - uint64(1)) << off
			}
			(*(*struct {
				sz int32
				m  _bits
			})(unsafe.Pointer((*_Alias)(unsafe.Pointer(a)).slot + 16))).m |= m
		}
	}
}

func x_fillalias(tls *libc.TLS, qbe *QBE, fn uintptr) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	var a, b, c, i, p uintptr
	var m, n _uint
	var sz, t, v11, v17, v23, v25, v31, v33, v38, v45, v47, v49, v9 int32
	var x _int64_t
	var v15, v16, v20, v21, v22, v28, v29, v30, v36, v37, v42, v43, v44, v6, v7, v8 _Ref
	var _ /* a0 at bp+0 */ _Alias
	var _ /* a1 at bp+40 */ _Alias
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a, b, c, i, m, n, p, sz, t, x, v11, v15, v16, v17, v20, v21, v22, v23, v25, v28, v29, v30, v31, v33, v36, v37, v38, v42, v43, v44, v45, v47, v49, v6, v7, v8, v9
	t = 0
	for {
		if !(t < (*_Fn)(unsafe.Pointer(fn)).ntmp) {
			break
		}
		(*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(t)*192))).alias.type1 = int32(_ABot)
		goto _1
	_1:
		t++
	}
	n = uint32(0)
	for {
		if !(n < (*_Fn)(unsafe.Pointer(fn)).nblk) {
			break
		}
		b = *(*uintptr)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).rpo + uintptr(n)*8))
		p = (*_Blk)(unsafe.Pointer(b)).phi
		for {
			if !(p != 0) {
				break
			}
			m = uint32(0)
			for {
				if !(m < (*_Phi)(unsafe.Pointer(p)).narg) {
					break
				}
				s_esc(tls, qbe, *(*_Ref)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).arg + uintptr(m)*4)), fn)
				goto _4
			_4:
				m++
			}
			v6 = (*_Phi)(unsafe.Pointer(p)).to
			v7 = v6
			v8 = _Ref{}
			v9 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0))&0xfffffff8>>3)))
			goto _10
		_10:
			if v9 != 0 {
				v11 = -int32(1)
				goto _12
			}
			v11 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0)) & 0x7 >> 0))
			goto _12
		_12:
			if !(v11 == int32(_RTmp)) {
				libc.X__assert_fail(tls, __ccgo_ts+4073, __ccgo_ts+4279, uint32(151), uintptr(unsafe.Pointer(&qbe.s___func__32)))
			}
			a = (*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(p + 0))&0xfffffff8>>3)))*192 + 144
			if !((*_Alias)(unsafe.Pointer(a)).type1 == int32(_ABot)) {
				libc.X__assert_fail(tls, __ccgo_ts+4372, __ccgo_ts+4279, uint32(153), uintptr(unsafe.Pointer(&qbe.s___func__32)))
			}
			(*_Alias)(unsafe.Pointer(a)).type1 = int32(_AUnk)
			(*_Alias)(unsafe.Pointer(a)).base = int32(_uint(*(*uint32)(unsafe.Pointer(p + 0)) & 0xfffffff8 >> 3))
			(*_Alias)(unsafe.Pointer(a)).offset = 0
			(*_Alias)(unsafe.Pointer(a)).slot = uintptr(0)
			goto _3
		_3:
			p = (*_Phi)(unsafe.Pointer(p)).link
		}
		i = (*_Blk)(unsafe.Pointer(b)).ins
		for {
			if !(i < (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
				break
			}
			a = uintptr(0)
			v15 = (*_Ins)(unsafe.Pointer(i)).to
			v16 = _Ref{}
			v17 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0xfffffff8>>3)))
			goto _18
		_18:
			if !(v17 != 0) {
				v20 = (*_Ins)(unsafe.Pointer(i)).to
				v21 = v20
				v22 = _Ref{}
				v23 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v21)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v22)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v21)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v22)) + 0))&0xfffffff8>>3)))
				goto _24
			_24:
				if v23 != 0 {
					v25 = -int32(1)
					goto _26
				}
				v25 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v20)) + 0)) & 0x7 >> 0))
				goto _26
			_26:
				if !(v25 == int32(_RTmp)) {
					libc.X__assert_fail(tls, __ccgo_ts+3704, __ccgo_ts+4279, uint32(162), uintptr(unsafe.Pointer(&qbe.s___func__32)))
				}
				a = (*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3)))*192 + 144
				if !((*_Alias)(unsafe.Pointer(a)).type1 == int32(_ABot)) {
					libc.X__assert_fail(tls, __ccgo_ts+4372, __ccgo_ts+4279, uint32(164), uintptr(unsafe.Pointer(&qbe.s___func__32)))
				}
				if int32(_Oalloc) <= int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) <= int32(_Oalloc1) {
					(*_Alias)(unsafe.Pointer(a)).type1 = int32(_ALoc)
					(*_Alias)(unsafe.Pointer(a)).slot = a
					(*(*struct {
						sz int32
						m  _bits
					})(unsafe.Pointer(a + 16))).sz = -int32(1)
					v28 = *(*_Ref)(unsafe.Pointer(i + 8))
					v29 = v28
					v30 = _Ref{}
					v31 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v29)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v30)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v29)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v30)) + 0))&0xfffffff8>>3)))
					goto _32
				_32:
					if v31 != 0 {
						v33 = -int32(1)
						goto _34
					}
					v33 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v28)) + 0)) & 0x7 >> 0))
					goto _34
				_34:
					if v33 == int32(_RCon) {
						c = (*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 8 + 0))&0xfffffff8>>3)))*32
						x = *(*_int64_t)(unsafe.Pointer(c + 16))
						if (*_Con)(unsafe.Pointer(c)).type1 == int32(_CBits) {
							if 0 <= x && x <= int64(_NBit) {
								(*(*struct {
									sz int32
									m  _bits
								})(unsafe.Pointer(a + 16))).sz = int32(int32(x))
							}
						}
					}
				} else {
					(*_Alias)(unsafe.Pointer(a)).type1 = int32(_AUnk)
					(*_Alias)(unsafe.Pointer(a)).slot = uintptr(0)
				}
				(*_Alias)(unsafe.Pointer(a)).base = int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0)) & 0xfffffff8 >> 3))
				(*_Alias)(unsafe.Pointer(a)).offset = 0
			}
			if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Ocopy) {
				if !(a != 0) {
					libc.X__assert_fail(tls, __ccgo_ts+4388, __ccgo_ts+4279, uint32(184), uintptr(unsafe.Pointer(&qbe.s___func__32)))
				}
				x_getalias(tls, qbe, a, *(*_Ref)(unsafe.Pointer(i + 8)), fn)
			}
			if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oadd) {
				x_getalias(tls, qbe, bp, *(*_Ref)(unsafe.Pointer(i + 8)), fn)
				x_getalias(tls, qbe, bp+40, *(*_Ref)(unsafe.Pointer(i + 8 + 1*4)), fn)
				if (*(*_Alias)(unsafe.Pointer(bp))).type1 == int32(_ACon) {
					*(*_Alias)(unsafe.Pointer(a)) = *(*_Alias)(unsafe.Pointer(bp + 40))
					*(*_int64_t)(unsafe.Pointer(a + 8)) += (*(*_Alias)(unsafe.Pointer(bp))).offset
				} else {
					if (*(*_Alias)(unsafe.Pointer(bp + 40))).type1 == int32(_ACon) {
						*(*_Alias)(unsafe.Pointer(a)) = *(*_Alias)(unsafe.Pointer(bp))
						*(*_int64_t)(unsafe.Pointer(a + 8)) += (*(*_Alias)(unsafe.Pointer(bp + 40))).offset
					}
				}
			}
			v36 = (*_Ins)(unsafe.Pointer(i)).to
			v37 = _Ref{}
			v38 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v36)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v37)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v36)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v37)) + 0))&0xfffffff8>>3)))
			goto _39
		_39:
			if v38 != 0 || (*_Alias)(unsafe.Pointer(a)).type1 == int32(_AUnk) {
				if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) != int32(_Oblit0) {
					if !(uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Oloadsb) <= uint32(int32(_Oload)-int32(_Oloadsb))) {
						s_esc(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8)), fn)
					}
					if !(uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Ostoreb) <= uint32(int32(_Ostored)-int32(_Ostoreb))) {
						if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) != int32(_Oargc) {
							s_esc(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8 + 1*4)), fn)
						}
					}
				}
			}
			if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oblit0) {
				i += 16
				if !(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oblit1)) {
					libc.X__assert_fail(tls, __ccgo_ts+4390, __ccgo_ts+4279, uint32(209), uintptr(unsafe.Pointer(&qbe.s___func__32)))
				}
				v42 = *(*_Ref)(unsafe.Pointer(i + 8))
				v43 = v42
				v44 = _Ref{}
				v45 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v43)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v44)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v43)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v44)) + 0))&0xfffffff8>>3)))
				goto _46
			_46:
				if v45 != 0 {
					v47 = -int32(1)
					goto _48
				}
				v47 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v42)) + 0)) & 0x7 >> 0))
				goto _48
			_48:
				if !(v47 == int32(_RInt)) {
					libc.X__assert_fail(tls, __ccgo_ts+4406, __ccgo_ts+4279, uint32(210), uintptr(unsafe.Pointer(&qbe.s___func__32)))
				}
				v49 = int32(int64(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&*(*_Ref)(unsafe.Pointer(i + 8)))) + 0))&0xfffffff8>>3)))<<libc.Int32FromInt32(3)) >> int32(3)
				goto _50
			_50:
				sz = libc.Xabs(tls, v49)
				s_store1(tls, qbe, *(*_Ref)(unsafe.Pointer(i - libc.UintptrFromInt32(1)*16 + 8 + 1*4)), sz, fn)
			}
			if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Ostoreb) <= uint32(int32(_Ostored)-int32(_Ostoreb)) {
				s_store1(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8 + 1*4)), x_storesz(tls, qbe, i), fn)
			}
			goto _14
		_14:
			i += 16
		}
		if int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) != int32(_Jretc) {
			s_esc(tls, qbe, (*_Blk)(unsafe.Pointer(b)).jmp.arg, fn)
		}
		goto _2
	_2:
		n++
	}
}

type _Loc = struct {
	type1 int32
	off   _uint
	blk   uintptr
}

const _LRoot = 0

const /* right above the original load */
_LLoad = 1

const /* inserting a load is allowed */
_LNoLoad = 2

type _Slice = struct {
	ref _Ref
	off int32
	sz  int16
	cls int16
}

type _Insert = struct {
	__ccgo0 uint32
	bid     _uint
	off     _uint
	new1    struct {
		phi [0]struct {
			m _Slice
			p uintptr
		}
		ins         _Ins
		__ccgo_pad2 [8]byte
	}
}

type _Loc1 = struct {
	type1 int32
	off   _uint
	blk   uintptr
}

type _Slice1 = struct {
	ref _Ref
	off int32
	sz  int16
	cls int16
}

type _Insert1 = struct {
	__ccgo0 uint32
	bid     _uint
	off     _uint
	new1    struct {
		phi [0]struct {
			m _Slice
			p uintptr
		}
		ins         _Ins
		__ccgo_pad2 [8]byte
	}
}

func x_loadsz(tls *libc.TLS, qbe *QBE, l uintptr) (r int32) {
	var v1 int32
	_ = v1
	switch int32(_uint(*(*uint32)(unsafe.Pointer(l + 0)) & 0x3fffffff >> 0)) {
	case int32(_Oloadsb):
		fallthrough
	case int32(_Oloadub):
		return int32(1)
	case int32(_Oloadsh):
		fallthrough
	case int32(_Oloaduh):
		return int32(2)
	case int32(_Oloadsw):
		fallthrough
	case int32(_Oloaduw):
		return int32(4)
	case int32(_Oload):
		if int32(_uint(*(*uint32)(unsafe.Pointer(l + 0))&0xc0000000>>30))&int32(1) != 0 {
			v1 = int32(8)
		} else {
			v1 = int32(4)
		}
		return v1
	}
	x_die_(tls, qbe, __ccgo_ts+4431, __ccgo_ts+4061, 0)
	return r
}

func x_storesz(tls *libc.TLS, qbe *QBE, s uintptr) (r int32) {
	switch int32(_uint(*(*uint32)(unsafe.Pointer(s + 0)) & 0x3fffffff >> 0)) {
	case int32(_Ostoreb):
		return int32(1)
	case int32(_Ostoreh):
		return int32(2)
	case int32(_Ostorew):
		fallthrough
	case int32(_Ostores):
		return int32(4)
	case int32(_Ostorel):
		fallthrough
	case int32(_Ostored):
		return int32(8)
	}
	x_die_(tls, qbe, __ccgo_ts+4431, __ccgo_ts+4061, 0)
	return r
}

func s_iins(tls *libc.TLS, qbe *QBE, cls int32, op int32, a0 _Ref, a1 _Ref, l uintptr) (r _Ref) {
	var ist uintptr
	var v1, v2 _uint
	var v3 _Ref
	_, _, _, _ = ist, v1, v2, v3
	qbe.s_nlog++
	v1 = qbe.s_nlog
	x_vgrow(tls, qbe, uintptr(unsafe.Pointer(&qbe.s_ilog)), uint64(v1))
	ist = qbe.s_ilog + uintptr(qbe.s_nlog-uint32(1))*40
	libc.SetBitFieldPtr32Uint32(ist+0, libc.Uint32FromInt32(0), 0, 0x1)
	v2 = qbe.s_inum
	qbe.s_inum++
	libc.SetBitFieldPtr32Uint32(ist+0, v2, 1, 0xfffffffe)
	(*_Insert)(unsafe.Pointer(ist)).bid = (*_Blk)(unsafe.Pointer((*_Loc)(unsafe.Pointer(l)).blk)).id
	(*_Insert)(unsafe.Pointer(ist)).off = (*_Loc)(unsafe.Pointer(l)).off
	(*_Insert)(unsafe.Pointer(ist)).new1.ins = _Ins{
		__ccgo0: uint32(uint32(op))&0x3fffffff<<0 | uint32(uint32(cls))&0x3<<30,
		to:      _Ref{},
		arg: [2]_Ref{
			0: a0,
			1: a1,
		},
	}
	v3 = x_newtmp(tls, qbe, __ccgo_ts+4438, cls, qbe.s_curf1)
	(*_Insert)(unsafe.Pointer(ist)).new1.ins.to = v3
	return v3
}

func s_cast(tls *libc.TLS, qbe *QBE, r uintptr, cls int32, l uintptr) {
	var cls0, v12, v14, v4, v6 int32
	var v1, v10, v11, v2, v3, v9 _Ref
	_, _, _, _, _, _, _, _, _, _, _ = cls0, v1, v10, v11, v12, v14, v2, v3, v4, v6, v9
	v1 = *(*_Ref)(unsafe.Pointer(r))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	if v6 == int32(_RCon) {
		return
	}
	v9 = *(*_Ref)(unsafe.Pointer(r))
	v10 = v9
	v11 = _Ref{}
	v12 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0))&0xfffffff8>>3)))
	goto _13
_13:
	if v12 != 0 {
		v14 = -int32(1)
		goto _15
	}
	v14 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0)) & 0x7 >> 0))
	goto _15
_15:
	if !(v14 == int32(_RTmp)) {
		libc.X__assert_fail(tls, __ccgo_ts+4441, __ccgo_ts+4431, uint32(91), uintptr(unsafe.Pointer(&qbe.s___func__27)))
	}
	cls0 = int32((*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(qbe.s_curf1)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(r + 0))&0xfffffff8>>3)))*192))).cls)
	if cls0 == cls || cls == int32(_Kw) && cls0 == int32(_Kl) {
		return
	}
	if cls0&int32(1) < cls&int32(1) {
		if cls0 == int32(_Ks) {
			*(*_Ref)(unsafe.Pointer(r)) = s_iins(tls, qbe, int32(_Kw), int32(_Ocast), *(*_Ref)(unsafe.Pointer(r)), _Ref{}, l)
		}
		*(*_Ref)(unsafe.Pointer(r)) = s_iins(tls, qbe, int32(_Kl), int32(_Oextuw), *(*_Ref)(unsafe.Pointer(r)), _Ref{}, l)
		if cls == int32(_Kd) {
			*(*_Ref)(unsafe.Pointer(r)) = s_iins(tls, qbe, int32(_Kd), int32(_Ocast), *(*_Ref)(unsafe.Pointer(r)), _Ref{}, l)
		}
	} else {
		if cls0 == int32(_Kd) && cls != int32(_Kl) {
			*(*_Ref)(unsafe.Pointer(r)) = s_iins(tls, qbe, int32(_Kl), int32(_Ocast), *(*_Ref)(unsafe.Pointer(r)), _Ref{}, l)
		}
		if cls0 != int32(_Kd) || cls != int32(_Kw) {
			*(*_Ref)(unsafe.Pointer(r)) = s_iins(tls, qbe, cls, int32(_Ocast), *(*_Ref)(unsafe.Pointer(r)), _Ref{}, l)
		}
	}
}

func s_mask(tls *libc.TLS, qbe *QBE, cls int32, r uintptr, msk _bits, l uintptr) {
	s_cast(tls, qbe, r, cls, l)
	*(*_Ref)(unsafe.Pointer(r)) = s_iins(tls, qbe, cls, int32(_Oand), *(*_Ref)(unsafe.Pointer(r)), x_getcon(tls, qbe, int64(int64(msk)), qbe.s_curf1), l)
}

func s_load1(tls *libc.TLS, qbe *QBE, sl _Slice, msk _bits, l uintptr) (r _Ref) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	var a uintptr
	var all, cls, ld, v1, v5, v7 int32
	var r1, v2, v3, v4 _Ref
	var _ /* c at bp+40 */ _Con
	var _ /* r at bp+36 */ _Ref
	_, _, _, _, _, _, _, _, _, _, _ = a, all, cls, ld, r1, v1, v2, v3, v4, v5, v7
	*(*[9]int32)(unsafe.Pointer(bp)) = [9]int32{
		1: int32(_Oloadub),
		2: int32(_Oloaduh),
		4: int32(_Oloaduw),
		8: int32(_Oload),
	}
	ld = *(*int32)(unsafe.Pointer(bp + uintptr(sl.sz)*4))
	all = libc.BoolInt32(msk == libc.Uint64FromInt32(1)<<(libc.Int32FromInt32(8)*int32(sl.sz)-libc.Int32FromInt32(1))*uint64(2)-uint64(1))
	if all != 0 {
		cls = int32(sl.cls)
	} else {
		if int32(sl.sz) > int32(4) {
			v1 = int32(_Kl)
		} else {
			v1 = int32(_Kw)
		}
		cls = v1
	}
	*(*_Ref)(unsafe.Pointer(bp + 36)) = sl.ref
	/* sl.ref might not be live here,
	 * but its alias base ref will be
	 * (see killsl() below) */
	v2 = *(*_Ref)(unsafe.Pointer(bp + 36))
	v3 = v2
	v4 = _Ref{}
	v5 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0xfffffff8>>3)))
	goto _6
_6:
	if v5 != 0 {
		v7 = -int32(1)
		goto _8
	}
	v7 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0)) & 0x7 >> 0))
	goto _8
_8:
	if v7 == int32(_RTmp) {
		a = (*_Fn)(unsafe.Pointer(qbe.s_curf1)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 36 + 0))&0xfffffff8>>3)))*192 + 144
		switch (*_Alias)(unsafe.Pointer(a)).type1 {
		default:
			x_die_(tls, qbe, __ccgo_ts+4431, __ccgo_ts+4061, 0)
			fallthrough
		case int32(_ALoc):
			fallthrough
		case int32(_AEsc):
			fallthrough
		case int32(_AUnk):
			*(*_Ref)(unsafe.Pointer(bp + 36)) = _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32((*_Alias)(unsafe.Pointer(a)).base)&0x1fffffff<<3,
			}
			if !((*_Alias)(unsafe.Pointer(a)).offset != 0) {
				break
			}
			r1 = x_getcon(tls, qbe, (*_Alias)(unsafe.Pointer(a)).offset, qbe.s_curf1)
			*(*_Ref)(unsafe.Pointer(bp + 36)) = s_iins(tls, qbe, int32(_Kl), int32(_Oadd), *(*_Ref)(unsafe.Pointer(bp + 36)), r1, l)
		case int32(_ACon):
			fallthrough
		case int32(_ASym):
			libc.Xmemset(tls, bp+40, 0, uint64(32))
			(*(*_Con)(unsafe.Pointer(bp + 40))).type1 = int32(_CAddr)
			(*(*_Con)(unsafe.Pointer(bp + 40))).sym = (*_Alias)(unsafe.Pointer(a)).u.sym
			*(*_int64_t)(unsafe.Pointer(bp + 40 + 16)) = (*_Alias)(unsafe.Pointer(a)).offset
			*(*_Ref)(unsafe.Pointer(bp + 36)) = x_newcon(tls, qbe, bp+40, qbe.s_curf1)
			break
		}
	}
	*(*_Ref)(unsafe.Pointer(bp + 36)) = s_iins(tls, qbe, cls, ld, *(*_Ref)(unsafe.Pointer(bp + 36)), _Ref{}, l)
	if !(all != 0) {
		s_mask(tls, qbe, cls, bp+36, msk, l)
	}
	return *(*_Ref)(unsafe.Pointer(bp + 36))
}

func s_killsl(tls *libc.TLS, qbe *QBE, r _Ref, _sl _Slice) (r1 int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Slice)(unsafe.Pointer(bp)) = _sl
	var a uintptr
	var v1, v2, v3, v8, v9 _Ref
	var v10, v4, v6 int32
	_, _, _, _, _, _, _, _, _ = a, v1, v10, v2, v3, v4, v6, v8, v9
	v1 = (*(*_Slice)(unsafe.Pointer(bp))).ref
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	if v6 != int32(_RTmp) {
		return 0
	}
	a = (*_Fn)(unsafe.Pointer(qbe.s_curf1)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*192 + 144
	switch (*_Alias)(unsafe.Pointer(a)).type1 {
	default:
		x_die_(tls, qbe, __ccgo_ts+4431, __ccgo_ts+4061, 0)
		fallthrough
	case int32(_ALoc):
		fallthrough
	case int32(_AEsc):
		fallthrough
	case int32(_AUnk):
		v8 = _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32((*_Alias)(unsafe.Pointer(a)).base)&0x1fffffff<<3,
		}
		v9 = r
		v10 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0xfffffff8>>3)))
		goto _11
	_11:
		return v10
	case int32(_ACon):
		fallthrough
	case int32(_ASym):
		return 0
	}
	return r1
}

// C documentation
//
//	/* returns a ref containing the contents of the slice
//	 * passed as argument, all the bits set to 0 in the
//	 * mask argument are zeroed in the result;
//	 * the returned ref has an integer class when the
//	 * mask does not cover all the bits of the slice,
//	 * otherwise, it has class sl.cls
//	 * the procedure returns R when it fails */
func s_def(tls *libc.TLS, qbe *QBE, sl _Slice, msk _bits, b uintptr, i uintptr, il uintptr) (r _Ref) {
	bp1 := tls.Alloc(48)
	defer tls.Free(48)
	var bp, ist, p, p17 uintptr
	var cls, cls1, ld, op, sz, v10, v12, v21, v25, v3, v30, v36, v42, v8 int32
	var msk1, msks _bits
	var np, oldl, oldt, v38 _uint
	var r1, v19, v20, v23, v24, v28, v29, v34, v35, v40, v41, v5, v6, v7 _Ref
	var _ /* l at bp+24 */ _Loc
	var _ /* off at bp+12 */ int32
	var _ /* r at bp+16 */ _Ref
	var _ /* sl1 at bp+0 */ _Slice
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bp, cls, cls1, ist, ld, msk1, msks, np, oldl, oldt, op, p, r1, sz, v10, v12, v19, v20, v21, v23, v24, v25, v28, v29, v3, v30, v34, v35, v36, v38, v40, v41, v42, v5, v6, v7, v8, p17
	/* invariants:
	 * -1- b dominates il->blk; so we can use
	 *     temporaries of b in il->blk
	 * -2- if il->type != LNoLoad, then il->blk
	 *     postdominates the original load; so it
	 *     is safe to load in il->blk
	 * -3- if il->type != LNoLoad, then b
	 *     postdominates il->blk (and by 2, the
	 *     original load)
	 */
	if !(x_dom(tls, qbe, b, (*_Loc)(unsafe.Pointer(il)).blk) != 0) {
		libc.X__assert_fail(tls, __ccgo_ts+4459, __ccgo_ts+4431, uint32(217), uintptr(unsafe.Pointer(&qbe.s___func__33)))
	}
	oldl = qbe.s_nlog
	oldt = uint32((*_Fn)(unsafe.Pointer(qbe.s_curf1)).ntmp)
	if !(0 != 0) {
		goto _2
	}
Load:
	(*_Fn)(unsafe.Pointer(qbe.s_curf1)).ntmp = int32(int32(oldt))
	qbe.s_nlog = oldl
	if (*_Loc)(unsafe.Pointer(il)).type1 != int32(_LLoad) {
		return _Ref{}
	}
	return s_load1(tls, qbe, sl, msk, il)
_2:
	if !(i != 0) {
		i = (*_Blk)(unsafe.Pointer(b)).ins + uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16
	}
	if int32(sl.sz) > int32(4) {
		v3 = int32(_Kl)
	} else {
		v3 = int32(_Kw)
	}
	cls = v3
	msks = libc.Uint64FromInt32(1)<<(libc.Int32FromInt32(8)*int32(sl.sz)-libc.Int32FromInt32(1))*libc.Uint64FromInt32(2) - libc.Uint64FromInt32(1)
	for i > (*_Blk)(unsafe.Pointer(b)).ins {
		i -= 16
		if s_killsl(tls, qbe, (*_Ins)(unsafe.Pointer(i)).to, sl) != 0 || int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Ocall) && x_escapes(tls, qbe, sl.ref, qbe.s_curf1) != 0 {
			goto Load
		}
		ld = libc.BoolInt32(uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Oloadsb) <= uint32(int32(_Oload)-int32(_Oloadsb)))
		if ld != 0 {
			sz = x_loadsz(tls, qbe, i)
			r1 = *(*_Ref)(unsafe.Pointer(i + 8))
			*(*_Ref)(unsafe.Pointer(bp1 + 16)) = (*_Ins)(unsafe.Pointer(i)).to
		} else {
			if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Ostoreb) <= uint32(int32(_Ostored)-int32(_Ostoreb)) {
				sz = x_storesz(tls, qbe, i)
				r1 = *(*_Ref)(unsafe.Pointer(i + 8 + 1*4))
				*(*_Ref)(unsafe.Pointer(bp1 + 16)) = *(*_Ref)(unsafe.Pointer(i + 8))
			} else {
				if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oblit1) {
					v5 = *(*_Ref)(unsafe.Pointer(i + 8))
					v6 = v5
					v7 = _Ref{}
					v8 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0xfffffff8>>3)))
					goto _9
				_9:
					if v8 != 0 {
						v10 = -int32(1)
						goto _11
					}
					v10 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0)) & 0x7 >> 0))
					goto _11
				_11:
					if !(v10 == int32(_RInt)) {
						libc.X__assert_fail(tls, __ccgo_ts+4406, __ccgo_ts+4431, uint32(249), uintptr(unsafe.Pointer(&qbe.s___func__33)))
					}
					v12 = int32(int64(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&*(*_Ref)(unsafe.Pointer(i + 8)))) + 0))&0xfffffff8>>3)))<<libc.Int32FromInt32(3)) >> int32(3)
					goto _13
				_13:
					sz = libc.Xabs(tls, v12)
					if !(i > (*_Blk)(unsafe.Pointer(b)).ins) {
						libc.X__assert_fail(tls, __ccgo_ts+4475, __ccgo_ts+4431, uint32(251), uintptr(unsafe.Pointer(&qbe.s___func__33)))
					}
					i -= 16
					if !(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oblit0)) {
						libc.X__assert_fail(tls, __ccgo_ts+4486, __ccgo_ts+4431, uint32(253), uintptr(unsafe.Pointer(&qbe.s___func__33)))
					}
					r1 = *(*_Ref)(unsafe.Pointer(i + 8 + 1*4))
				} else {
					continue
				}
			}
		}
		switch x_alias(tls, qbe, sl.ref, sl.off, int32(sl.sz), r1, sz, bp1+12, qbe.s_curf1) {
		case int32(_MustAlias):
			if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oblit0) {
				*(*_Slice)(unsafe.Pointer(bp1)) = sl
				(*(*_Slice)(unsafe.Pointer(bp1))).ref = *(*_Ref)(unsafe.Pointer(i + 8))
				if *(*int32)(unsafe.Pointer(bp1 + 12)) >= 0 {
					if !(*(*int32)(unsafe.Pointer(bp1 + 12)) < sz) {
						libc.X__assert_fail(tls, __ccgo_ts+4502, __ccgo_ts+4431, uint32(263), uintptr(unsafe.Pointer(&qbe.s___func__33)))
					}
					(*(*_Slice)(unsafe.Pointer(bp1))).off = *(*int32)(unsafe.Pointer(bp1 + 12))
					sz -= *(*int32)(unsafe.Pointer(bp1 + 12))
					*(*int32)(unsafe.Pointer(bp1 + 12)) = 0
				} else {
					(*(*_Slice)(unsafe.Pointer(bp1))).off = 0
					p17 = bp1 + 8
					*(*int16)(unsafe.Pointer(p17)) = int16(int32(*(*int16)(unsafe.Pointer(p17))) + *(*int32)(unsafe.Pointer(bp1 + 12)))
				}
				if sz > int32((*(*_Slice)(unsafe.Pointer(bp1))).sz) {
					sz = int32((*(*_Slice)(unsafe.Pointer(bp1))).sz)
				}
				if !(sz <= int32(8)) {
					libc.X__assert_fail(tls, __ccgo_ts+4511, __ccgo_ts+4431, uint32(273), uintptr(unsafe.Pointer(&qbe.s___func__33)))
				}
				(*(*_Slice)(unsafe.Pointer(bp1))).sz = int16(int16(sz))
			}
			if *(*int32)(unsafe.Pointer(bp1 + 12)) < 0 {
				*(*int32)(unsafe.Pointer(bp1 + 12)) = -*(*int32)(unsafe.Pointer(bp1 + 12))
				msk1 = (libc.Uint64FromInt32(1)<<(libc.Int32FromInt32(8)*sz-libc.Int32FromInt32(1))*uint64(2) - uint64(1)) << (int32(8) * *(*int32)(unsafe.Pointer(bp1 + 12))) & msks
				op = int32(_Oshl)
			} else {
				msk1 = (libc.Uint64FromInt32(1)<<(libc.Int32FromInt32(8)*sz-libc.Int32FromInt32(1))*uint64(2) - uint64(1)) >> (int32(8) * *(*int32)(unsafe.Pointer(bp1 + 12))) & msks
				op = int32(_Oshr)
			}
			if msk1&msk == uint64(0) {
				continue
			}
			if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oblit0) {
				*(*_Ref)(unsafe.Pointer(bp1 + 16)) = s_def(tls, qbe, *(*_Slice)(unsafe.Pointer(bp1)), libc.Uint64FromInt32(1)<<(libc.Int32FromInt32(8)*sz-libc.Int32FromInt32(1))*libc.Uint64FromInt32(2)-libc.Uint64FromInt32(1), b, i, il)
				v19 = *(*_Ref)(unsafe.Pointer(bp1 + 16))
				v20 = _Ref{}
				v21 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v19)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v20)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v19)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v20)) + 0))&0xfffffff8>>3)))
				goto _22
			_22:
				if v21 != 0 {
					goto Load
				}
			}
			if *(*int32)(unsafe.Pointer(bp1 + 12)) != 0 {
				cls1 = cls
				if op == int32(_Oshr) && *(*int32)(unsafe.Pointer(bp1 + 12))+int32(sl.sz) > int32(4) {
					cls1 = int32(_Kl)
				}
				s_cast(tls, qbe, bp1+16, cls1, il)
				r1 = x_getcon(tls, qbe, int64(int32(8)**(*int32)(unsafe.Pointer(bp1 + 12))), qbe.s_curf1)
				*(*_Ref)(unsafe.Pointer(bp1 + 16)) = s_iins(tls, qbe, cls1, op, *(*_Ref)(unsafe.Pointer(bp1 + 16)), r1, il)
			}
			if msk1&msk != msk1 || *(*int32)(unsafe.Pointer(bp1 + 12))+sz < int32(sl.sz) {
				s_mask(tls, qbe, cls, bp1+16, msk1&msk, il)
			}
			if msk & ^msk1 != uint64(0) {
				r1 = s_def(tls, qbe, sl, msk & ^msk1, b, i, il)
				v23 = r1
				v24 = _Ref{}
				v25 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v23)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v24)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v23)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v24)) + 0))&0xfffffff8>>3)))
				goto _26
			_26:
				if v25 != 0 {
					goto Load
				}
				*(*_Ref)(unsafe.Pointer(bp1 + 16)) = s_iins(tls, qbe, cls, int32(_Oor), *(*_Ref)(unsafe.Pointer(bp1 + 16)), r1, il)
			}
			if msk == msks {
				s_cast(tls, qbe, bp1+16, int32(sl.cls), il)
			}
			return *(*_Ref)(unsafe.Pointer(bp1 + 16))
		case int32(_MayAlias):
			if ld != 0 {
				continue
			} else {
				goto Load
			}
			fallthrough
		case int32(_NoAlias):
			continue
		default:
			x_die_(tls, qbe, __ccgo_ts+4431, __ccgo_ts+4061, 0)
		}
	}
	ist = qbe.s_ilog
	for {
		if !(ist < qbe.s_ilog+uintptr(qbe.s_nlog)*40) {
			break
		}
		if int32(_uint(*(*uint32)(unsafe.Pointer(ist + 0))&0x1>>0)) != 0 && (*_Insert)(unsafe.Pointer(ist)).bid == (*_Blk)(unsafe.Pointer(b)).id {
			v28 = (*(*struct {
				m _Slice
				p uintptr
			})(unsafe.Pointer(ist + 16))).m.ref
			v29 = sl.ref
			v30 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v28)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v29)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v28)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v29)) + 0))&0xfffffff8>>3)))
			goto _31
		_31:
			if v30 != 0 {
				if (*(*struct {
					m _Slice
					p uintptr
				})(unsafe.Pointer(ist + 16))).m.off == sl.off {
					if int32((*(*struct {
						m _Slice
						p uintptr
					})(unsafe.Pointer(ist + 16))).m.sz) == int32(sl.sz) {
						*(*_Ref)(unsafe.Pointer(bp1 + 16)) = (*_Phi)(unsafe.Pointer((*(*struct {
							m _Slice
							p uintptr
						})(unsafe.Pointer(ist + 16))).p)).to
						if msk != msks {
							s_mask(tls, qbe, cls, bp1+16, msk, il)
						} else {
							s_cast(tls, qbe, bp1+16, int32(sl.cls), il)
						}
						return *(*_Ref)(unsafe.Pointer(bp1 + 16))
					}
				}
			}
		}
		goto _27
	_27:
		ist += 40
	}
	p = (*_Blk)(unsafe.Pointer(b)).phi
	for {
		if !(p != 0) {
			break
		}
		if s_killsl(tls, qbe, (*_Phi)(unsafe.Pointer(p)).to, sl) != 0 {
			/* scanning predecessors in that
			 * case would be unsafe */
			goto Load
		}
		goto _32
	_32:
		p = (*_Phi)(unsafe.Pointer(p)).link
	}
	if (*_Blk)(unsafe.Pointer(b)).npred == uint32(0) {
		goto Load
	}
	if (*_Blk)(unsafe.Pointer(b)).npred == uint32(1) {
		bp = *(*uintptr)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b)).pred))
		if !((*_Blk)(unsafe.Pointer(bp)).loop >= (*_Blk)(unsafe.Pointer((*_Loc)(unsafe.Pointer(il)).blk)).loop) {
			libc.X__assert_fail(tls, __ccgo_ts+4519, __ccgo_ts+4431, uint32(345), uintptr(unsafe.Pointer(&qbe.s___func__33)))
		}
		*(*_Loc)(unsafe.Pointer(bp1 + 24)) = *(*_Loc)(unsafe.Pointer(il))
		if (*_Blk)(unsafe.Pointer(bp)).s2 != 0 {
			(*(*_Loc)(unsafe.Pointer(bp1 + 24))).type1 = int32(_LNoLoad)
		}
		r1 = s_def(tls, qbe, sl, msk, bp, uintptr(0), bp1+24)
		v34 = r1
		v35 = _Ref{}
		v36 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v34)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v35)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v34)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v35)) + 0))&0xfffffff8>>3)))
		goto _37
	_37:
		if v36 != 0 {
			goto Load
		}
		return r1
	}
	*(*_Ref)(unsafe.Pointer(bp1 + 16)) = x_newtmp(tls, qbe, __ccgo_ts+4438, int32(sl.cls), qbe.s_curf1)
	p = x_alloc(tls, qbe, uint64(40))
	qbe.s_nlog++
	v38 = qbe.s_nlog
	x_vgrow(tls, qbe, uintptr(unsafe.Pointer(&qbe.s_ilog)), uint64(v38))
	ist = qbe.s_ilog + uintptr(qbe.s_nlog-uint32(1))*40
	libc.SetBitFieldPtr32Uint32(ist+0, libc.Uint32FromInt32(1), 0, 0x1)
	(*_Insert)(unsafe.Pointer(ist)).bid = (*_Blk)(unsafe.Pointer(b)).id
	(*(*struct {
		m _Slice
		p uintptr
	})(unsafe.Pointer(ist + 16))).m = sl
	(*(*struct {
		m _Slice
		p uintptr
	})(unsafe.Pointer(ist + 16))).p = p
	(*_Phi)(unsafe.Pointer(p)).to = *(*_Ref)(unsafe.Pointer(bp1 + 16))
	(*_Phi)(unsafe.Pointer(p)).cls = int32(sl.cls)
	(*_Phi)(unsafe.Pointer(p)).narg = (*_Blk)(unsafe.Pointer(b)).npred
	(*_Phi)(unsafe.Pointer(p)).arg = x_vnew(tls, qbe, uint64((*_Phi)(unsafe.Pointer(p)).narg), uint64(4), int32(_PFn))
	(*_Phi)(unsafe.Pointer(p)).blk = x_vnew(tls, qbe, uint64((*_Phi)(unsafe.Pointer(p)).narg), uint64(8), int32(_PFn))
	np = uint32(0)
	for {
		if !(np < (*_Blk)(unsafe.Pointer(b)).npred) {
			break
		}
		bp = *(*uintptr)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b)).pred + uintptr(np)*8))
		if !((*_Blk)(unsafe.Pointer(bp)).s2 != 0) && (*_Loc)(unsafe.Pointer(il)).type1 != int32(_LNoLoad) && (*_Blk)(unsafe.Pointer(bp)).loop < (*_Blk)(unsafe.Pointer((*_Loc)(unsafe.Pointer(il)).blk)).loop {
			(*(*_Loc)(unsafe.Pointer(bp1 + 24))).type1 = int32(_LLoad)
		} else {
			(*(*_Loc)(unsafe.Pointer(bp1 + 24))).type1 = int32(_LNoLoad)
		}
		(*(*_Loc)(unsafe.Pointer(bp1 + 24))).blk = bp
		(*(*_Loc)(unsafe.Pointer(bp1 + 24))).off = (*_Blk)(unsafe.Pointer(bp)).nins
		r1 = s_def(tls, qbe, sl, msks, bp, uintptr(0), bp1+24)
		v40 = r1
		v41 = _Ref{}
		v42 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v40)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v41)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v40)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v41)) + 0))&0xfffffff8>>3)))
		goto _43
	_43:
		if v42 != 0 {
			goto Load
		}
		*(*_Ref)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).arg + uintptr(np)*4)) = r1
		*(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).blk + uintptr(np)*8)) = bp
		goto _39
	_39:
		np++
	}
	if msk != msks {
		s_mask(tls, qbe, cls, bp1+16, msk, il)
	}
	return *(*_Ref)(unsafe.Pointer(bp1 + 16))
}

func s_icmp(tls *libc.TLS, qbe *QBE, pa uintptr, pb uintptr) (r int32) {
	var a, b uintptr
	var c, v1, v2 int32
	_, _, _, _, _ = a, b, c, v1, v2
	a = pa
	b = pb
	v1 = int32((*_Insert)(unsafe.Pointer(a)).bid - (*_Insert)(unsafe.Pointer(b)).bid)
	c = v1
	if v1 != 0 {
		return c
	}
	if int32(_uint(*(*uint32)(unsafe.Pointer(a + 0))&0x1>>0)) != 0 && int32(_uint(*(*uint32)(unsafe.Pointer(b + 0))&0x1>>0)) != 0 {
		return 0
	}
	if int32(_uint(*(*uint32)(unsafe.Pointer(a + 0))&0x1>>0)) != 0 {
		return -int32(1)
	}
	if int32(_uint(*(*uint32)(unsafe.Pointer(b + 0))&0x1>>0)) != 0 {
		return +libc.Int32FromInt32(1)
	}
	v2 = int32((*_Insert)(unsafe.Pointer(a)).off - (*_Insert)(unsafe.Pointer(b)).off)
	c = v2
	if v2 != 0 {
		return c
	}
	return int32(_uint(*(*uint32)(unsafe.Pointer(a + 0))&0xfffffffe>>1)) - int32(_uint(*(*uint32)(unsafe.Pointer(b + 0))&0xfffffffe>>1))
}

// C documentation
//
//	/* require rpo ssa alias */
func x_loadopt(tls *libc.TLS, qbe *QBE, fn uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var b, i, ist, v6 uintptr
	var ext, n, ni, nt, v13, v7 _uint
	var sl _Slice
	var sz, v10 int32
	var v12 bool
	var v8, v9 _Ref
	var _ /* ib at bp+0 */ uintptr
	var _ /* l at bp+8 */ _Loc
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b, ext, i, ist, n, ni, nt, sl, sz, v10, v12, v13, v6, v7, v8, v9
	qbe.s_curf1 = fn
	qbe.s_ilog = x_vnew(tls, qbe, uint64(0), uint64(40), int32(_PHeap))
	qbe.s_nlog = uint32(0)
	qbe.s_inum = uint32(0)
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		i = (*_Blk)(unsafe.Pointer(b)).ins
		for {
			if !(i < (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
				break
			}
			if !(uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Oloadsb) <= uint32(int32(_Oload)-int32(_Oloadsb))) {
				goto _2
			}
			sz = x_loadsz(tls, qbe, i)
			sl = _Slice{
				ref: *(*_Ref)(unsafe.Pointer(i + 8)),
				sz:  int16(int16(sz)),
				cls: int16(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0)) & 0xc0000000 >> 30))),
			}
			*(*_Loc)(unsafe.Pointer(bp + 8)) = _Loc{
				off: uint32((int64(int64(i)) - int64((*_Blk)(unsafe.Pointer(b)).ins)) / 16),
				blk: b,
			}
			*(*_Ref)(unsafe.Pointer(i + 8 + 1*4)) = s_def(tls, qbe, sl, libc.Uint64FromInt32(1)<<(libc.Int32FromInt32(8)*sz-libc.Int32FromInt32(1))*libc.Uint64FromInt32(2)-libc.Uint64FromInt32(1), b, i, bp+8)
			goto _2
		_2:
			i += 16
		}
		goto _1
	_1:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	qsort(tls, qbe, qbe.s_ilog, uint64(uint64(qbe.s_nlog)), uint64(40), __ccgo_fp(s_icmp))
	x_vgrow(tls, qbe, uintptr(unsafe.Pointer(&qbe.s_ilog)), uint64(qbe.s_nlog+uint32(1)))
	(*(*_Insert)(unsafe.Pointer(qbe.s_ilog + uintptr(qbe.s_nlog)*40))).bid = (*_Fn)(unsafe.Pointer(fn)).nblk /* add a sentinel */
	*(*uintptr)(unsafe.Pointer(bp)) = x_vnew(tls, qbe, uint64(0), uint64(16), int32(_PHeap))
	ist = qbe.s_ilog
	n = libc.Uint32FromInt32(0)
	for {
		if !(n < (*_Fn)(unsafe.Pointer(fn)).nblk) {
			break
		}
		b = *(*uintptr)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).rpo + uintptr(n)*8))
		for {
			if !((*_Insert)(unsafe.Pointer(ist)).bid == n && int32(_uint(*(*uint32)(unsafe.Pointer(ist + 0))&0x1>>0)) != 0) {
				break
			}
			(*_Phi)(unsafe.Pointer((*(*struct {
				m _Slice
				p uintptr
			})(unsafe.Pointer(ist + 16))).p)).link = (*_Blk)(unsafe.Pointer(b)).phi
			(*_Blk)(unsafe.Pointer(b)).phi = (*(*struct {
				m _Slice
				p uintptr
			})(unsafe.Pointer(ist + 16))).p
			goto _4
		_4:
			ist += 40
		}
		ni = uint32(0)
		nt = uint32(0)
		for {
			if (*_Insert)(unsafe.Pointer(ist)).bid == n && (*_Insert)(unsafe.Pointer(ist)).off == ni {
				v6 = ist
				ist += 40
				i = v6 + 16
			} else {
				if ni == (*_Blk)(unsafe.Pointer(b)).nins {
					break
				}
				v7 = ni
				ni++
				i = (*_Blk)(unsafe.Pointer(b)).ins + uintptr(v7)*16
				if v12 = uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Oloadsb) <= uint32(int32(_Oload)-int32(_Oloadsb)); v12 {
					v8 = *(*_Ref)(unsafe.Pointer(i + 8 + 1*4))
					v9 = _Ref{}
					v10 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0xfffffff8>>3)))
					goto _11
				_11:
				}
				if v12 && !(v10 != 0) {
					ext = uint32(int32(_Oextsb) + int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) - int32(_Oloadsb))
					switch int32(_uint(*(*uint32)(unsafe.Pointer(i + 0)) & 0x3fffffff >> 0)) {
					default:
						x_die_(tls, qbe, __ccgo_ts+4431, __ccgo_ts+4061, 0)
						fallthrough
					case int32(_Oloadsb):
						fallthrough
					case int32(_Oloadub):
						fallthrough
					case int32(_Oloadsh):
						fallthrough
					case int32(_Oloaduh):
						libc.SetBitFieldPtr32Uint32(i+0, ext, 0, 0x3fffffff)
					case int32(_Oloadsw):
						fallthrough
					case int32(_Oloaduw):
						if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)) == int32(_Kl) {
							libc.SetBitFieldPtr32Uint32(i+0, ext, 0, 0x3fffffff)
							break
						}
						/* fall through */
						fallthrough
					case int32(_Oload):
						libc.SetBitFieldPtr32Uint32(i+0, uint32(_Ocopy), 0, 0x3fffffff)
						break
					}
					*(*_Ref)(unsafe.Pointer(i + 8)) = *(*_Ref)(unsafe.Pointer(i + 8 + 1*4))
					*(*_Ref)(unsafe.Pointer(i + 8 + 1*4)) = _Ref{}
				}
			}
			nt++
			v13 = nt
			x_vgrow(tls, qbe, bp, uint64(v13))
			*(*_Ins)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)) + uintptr(nt-uint32(1))*16)) = *(*_Ins)(unsafe.Pointer(i))
			goto _5
		_5:
		}
		(*_Blk)(unsafe.Pointer(b)).nins = nt
		x_idup(tls, qbe, b+8, *(*uintptr)(unsafe.Pointer(bp)), uint64(uint64(nt)))
		goto _3
	_3:
		n++
	}
	x_vfree(tls, qbe, *(*uintptr)(unsafe.Pointer(bp)))
	x_vfree(tls, qbe, qbe.s_ilog)
	if qbe.x_debug[int32('M')] != 0 {
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+4545, 0)
		x_printfn(tls, qbe, fn, libc.Xstderr)
	}
}

func s_iscon(tls *libc.TLS, qbe *QBE, _r _Ref, bits _int64_t, fn uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var v1, v2, v3 _Ref
	var v4, v6 int32
	_, _, _, _, _ = v1, v2, v3, v4, v6
	v1 = *(*_Ref)(unsafe.Pointer(bp))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	return libc.BoolInt32(v6 == int32(_RCon) && (*(*_Con)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*32))).type1 == int32(_CBits) && *(*_int64_t)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*32 + 16)) == bits)
}

func s_iscopy(tls *libc.TLS, qbe *QBE, i uintptr, _r _Ref, fn uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var b _bits
	var t uintptr
	var v1, v2, v3 _Ref
	var v4, v6 int32
	var v8 bool
	_, _, _, _, _, _, _, _ = b, t, v1, v2, v3, v4, v6, v8
	switch int32(_uint(*(*uint32)(unsafe.Pointer(i + 0)) & 0x3fffffff >> 0)) {
	case int32(_Ocopy):
		return int32(1)
	case int32(_Omul):
		fallthrough
	case int32(_Odiv):
		fallthrough
	case int32(_Oudiv):
		return s_iscon(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8 + 1*4)), int64(1), fn)
	case int32(_Oadd):
		fallthrough
	case int32(_Osub):
		fallthrough
	case int32(_Oor):
		fallthrough
	case int32(_Oxor):
		fallthrough
	case int32(_Osar):
		fallthrough
	case int32(_Oshl):
		fallthrough
	case int32(_Oshr):
		return s_iscon(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8 + 1*4)), 0, fn)
	default:
		break
	}
	if v8 = !(uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Oextsb) <= uint32(int32(_Oextuw)-int32(_Oextsb))); !v8 {
		v1 = *(*_Ref)(unsafe.Pointer(bp))
		v2 = v1
		v3 = _Ref{}
		v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
		goto _5
	_5:
		if v4 != 0 {
			v6 = -int32(1)
			goto _7
		}
		v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
		goto _7
	_7:
	}
	if v8 || v6 != int32(_RTmp) {
		return 0
	}
	if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oextsw) || int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oextuw) {
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)) == int32(_Kw) {
			return int32(1)
		}
	}
	t = (*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*192
	if !(int32((*_Tmp)(unsafe.Pointer(t)).cls)>>int32(1) == 0) {
		libc.X__assert_fail(tls, __ccgo_ts+4573, __ccgo_ts+4592, uint32(51), uintptr(unsafe.Pointer(&qbe.s___func__28)))
	}
	if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)) == int32(_Kl) && int32((*_Tmp)(unsafe.Pointer(t)).cls) == int32(_Kw) {
		return 0
	}
	b = qbe.s_extcpy[(*_Tmp)(unsafe.Pointer(t)).width]
	return libc.BoolInt32(libc.Uint64FromInt32(1)<<(int32(_Wsb)+(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0))-int32(_Oextsb)))&b != uint64(0))
}

func s_copyof(tls *libc.TLS, qbe *QBE, _r _Ref, cpy uintptr) (r _Ref) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var v1, v2, v3, v8, v9 _Ref
	var v10, v4, v6 int32
	var v12 bool
	_, _, _, _, _, _, _, _, _ = v1, v10, v12, v2, v3, v4, v6, v8, v9
	v1 = *(*_Ref)(unsafe.Pointer(bp))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	if v12 = v6 == int32(_RTmp); v12 {
		v8 = *(*_Ref)(unsafe.Pointer(cpy + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*4))
		v9 = _Ref{}
		v10 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0xfffffff8>>3)))
		goto _11
	_11:
	}
	if v12 && !(v10 != 0) {
		return *(*_Ref)(unsafe.Pointer(cpy + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*4))
	}
	return *(*_Ref)(unsafe.Pointer(bp))
}

// C documentation
//
//	/* detects a cluster of phis/copies redundant with 'r';
//	 * the algorithm is inspired by Section 3.2 of "Simple
//	 * and Efficient SSA Construction" by Braun M. et al.
//	 */
func s_phisimpl(tls *libc.TLS, qbe *QBE, p uintptr, r _Ref, cpy uintptr, pstk uintptr, ts uintptr, as uintptr, fn uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var a, nstk, v1, v20, v3 _uint
	var p0, stk, u, u1, v2 uintptr
	var v10, v15, v17, v5 int32
	var v12, v13, v14, v8, v9 _Ref
	var _ /* r1 at bp+60 */ _Ref
	var _ /* t at bp+56 */ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a, nstk, p0, stk, u, u1, v1, v10, v12, v13, v14, v15, v17, v2, v20, v3, v5, v8, v9
	x_bszero(tls, qbe, ts)
	x_bszero(tls, qbe, as)
	*(*_Phi)(unsafe.Pointer(bp)) = _Phi{}
	p0 = bp
	stk = *(*uintptr)(unsafe.Pointer(pstk))
	nstk = uint32(1)
	*(*_Use)(unsafe.Pointer(bp + 40)) = _Use{
		type1: int32(_UPhi),
		u: *(*struct {
			phi [0]uintptr
			ins uintptr
		})(unsafe.Pointer(&struct{ f uintptr }{f: p})),
	}
	*(*uintptr)(unsafe.Pointer(stk)) = bp + 40
	for nstk != 0 {
		nstk--
		v1 = nstk
		u = *(*uintptr)(unsafe.Pointer(stk + uintptr(v1)*8))
		if (*_Use)(unsafe.Pointer(u)).type1 == int32(_UIns) && s_iscopy(tls, qbe, *(*uintptr)(unsafe.Pointer(u + 8)), r, fn) != 0 {
			p = p0
			*(*int32)(unsafe.Pointer(bp + 56)) = int32(_uint(*(*uint32)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(u + 8)) + 4 + 0)) & 0xfffffff8 >> 3))
		} else {
			if (*_Use)(unsafe.Pointer(u)).type1 == int32(_UPhi) {
				p = *(*uintptr)(unsafe.Pointer(u + 8))
				*(*int32)(unsafe.Pointer(bp + 56)) = int32(_uint(*(*uint32)(unsafe.Pointer(p + 0)) & 0xfffffff8 >> 3))
			} else {
				continue
			}
		}
		v2 = ts
		v3 = uint32(*(*int32)(unsafe.Pointer(bp + 56)))
		if !(v3 < (*_BSet)(unsafe.Pointer(v2)).nt*uint32(_NBit)) {
			libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+4599)
		}
		v5 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v2)).t + uintptr(v3/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v3%uint32(_NBit))) != uint64(0))
		goto _6
	_6:
		if v5 != 0 {
			continue
		}
		x_bsset(tls, qbe, ts, uint32(*(*int32)(unsafe.Pointer(bp + 56))))
		a = uint32(0)
		for {
			if !(a < (*_Phi)(unsafe.Pointer(p)).narg) {
				break
			}
			*(*_Ref)(unsafe.Pointer(bp + 60)) = s_copyof(tls, qbe, *(*_Ref)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).arg + uintptr(a)*4)), cpy)
			v8 = *(*_Ref)(unsafe.Pointer(bp + 60))
			v9 = r
			v10 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0xfffffff8>>3)))
			goto _11
		_11:
			if v10 != 0 {
				goto _7
			}
			v12 = *(*_Ref)(unsafe.Pointer(bp + 60))
			v13 = v12
			v14 = _Ref{}
			v15 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v13)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v14)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v13)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v14)) + 0))&0xfffffff8>>3)))
			goto _16
		_16:
			if v15 != 0 {
				v17 = -int32(1)
				goto _18
			}
			v17 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v12)) + 0)) & 0x7 >> 0))
			goto _18
		_18:
			if v17 != int32(_RTmp) {
				return
			}
			x_bsset(tls, qbe, as, uint32(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 60 + 0))&0xfffffff8>>3))))
			goto _7
		_7:
			a++
		}
		u = (*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(*(*int32)(unsafe.Pointer(bp + 56)))*192))).use
		u1 = u + uintptr((*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(*(*int32)(unsafe.Pointer(bp + 56)))*192))).nuse)*16
		x_vgrow(tls, qbe, pstk, uint64(int64(int64(nstk))+(int64(int64(u1))-int64(int64(u)))/16))
		stk = *(*uintptr)(unsafe.Pointer(pstk))
		for {
			if !(u < u1) {
				break
			}
			v20 = nstk
			nstk++
			*(*uintptr)(unsafe.Pointer(stk + uintptr(v20)*8)) = u
			goto _19
		_19:
			u += 16
		}
	}
	x_bsdiff(tls, qbe, as, ts)
	if !(x_bscount(tls, qbe, as) != 0) {
		*(*int32)(unsafe.Pointer(bp + 56)) = 0
		for {
			if !(x_bsiter(tls, qbe, ts, bp+56) != 0) {
				break
			}
			*(*_Ref)(unsafe.Pointer(cpy + uintptr(*(*int32)(unsafe.Pointer(bp + 56)))*4)) = r
			goto _21
		_21:
			*(*int32)(unsafe.Pointer(bp + 56))++
		}
	}
}

func s_subst(tls *libc.TLS, qbe *QBE, pr uintptr, cpy uintptr) {
	var v10, v2, v3, v4, v9 _Ref
	var v11, v5, v7 int32
	var v13 bool
	_, _, _, _, _, _, _, _, _ = v10, v11, v13, v2, v3, v4, v5, v7, v9
	v2 = *(*_Ref)(unsafe.Pointer(pr))
	v3 = v2
	v4 = _Ref{}
	v5 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0xfffffff8>>3)))
	goto _6
_6:
	if v5 != 0 {
		v7 = -int32(1)
		goto _8
	}
	v7 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0)) & 0x7 >> 0))
	goto _8
_8:
	if v13 = v7 != int32(_RTmp); !v13 {
		v9 = *(*_Ref)(unsafe.Pointer(cpy + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(pr + 0))&0xfffffff8>>3)))*4))
		v10 = _Ref{}
		v11 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0xfffffff8>>3)))
		goto _12
	_12:
	}
	if !(v13 || !(v11 != 0)) {
		libc.X__assert_fail(tls, __ccgo_ts+4608, __ccgo_ts+4592, uint32(124), uintptr(unsafe.Pointer(&qbe.s___func__29)))
	}
	*(*_Ref)(unsafe.Pointer(pr)) = s_copyof(tls, qbe, *(*_Ref)(unsafe.Pointer(pr)), cpy)
}

// C documentation
//
//	/* requires use and dom, breaks use */
func x_copy(tls *libc.TLS, qbe *QBE, fn uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var a, eq, n _uint
	var b, cpy, i, p, pp, v61 uintptr
	var r1, v11, v12, v16, v17, v20, v21, v25, v26, v29, v30, v35, v36, v39, v4, v40, v41, v48, v49, v5, v50, v55, v56, v6, v62, v63, v68, v69, v73, v74, v77, v78 _Ref
	var t, v13, v18, v22, v27, v31, v37, v42, v44, v51, v53, v57, v64, v7, v70, v75, v79, v9 int32
	var v24, v33 bool
	var _ /* as at bp+16 */ [1]_BSet
	var _ /* r at bp+40 */ _Ref
	var _ /* stk at bp+32 */ uintptr
	var _ /* ts at bp+0 */ [1]_BSet
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a, b, cpy, eq, i, n, p, pp, r1, t, v11, v12, v13, v16, v17, v18, v20, v21, v22, v24, v25, v26, v27, v29, v30, v31, v33, v35, v36, v37, v39, v4, v40, v41, v42, v44, v48, v49, v5, v50, v51, v53, v55, v56, v57, v6, v61, v62, v63, v64, v68, v69, v7, v70, v73, v74, v75, v77, v78, v79, v9
	x_bsinit(tls, qbe, bp, uint32((*_Fn)(unsafe.Pointer(fn)).ntmp))
	x_bsinit(tls, qbe, bp+16, uint32((*_Fn)(unsafe.Pointer(fn)).ntmp))
	cpy = x_emalloc(tls, qbe, uint64((*_Fn)(unsafe.Pointer(fn)).ntmp)*uint64(4))
	*(*uintptr)(unsafe.Pointer(bp + 32)) = x_vnew(tls, qbe, uint64(10), uint64(8), int32(_PHeap))
	/* 1. build the copy-of map */
	n = uint32(0)
	for {
		if !(n < (*_Fn)(unsafe.Pointer(fn)).nblk) {
			break
		}
		b = *(*uintptr)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).rpo + uintptr(n)*8))
		p = (*_Blk)(unsafe.Pointer(b)).phi
		for {
			if !(p != 0) {
				break
			}
			v4 = (*_Phi)(unsafe.Pointer(p)).to
			v5 = v4
			v6 = _Ref{}
			v7 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0xfffffff8>>3)))
			goto _8
		_8:
			if v7 != 0 {
				v9 = -int32(1)
				goto _10
			}
			v9 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0)) & 0x7 >> 0))
			goto _10
		_10:
			if !(v9 == int32(_RTmp)) {
				libc.X__assert_fail(tls, __ccgo_ts+4073, __ccgo_ts+4592, uint32(150), uintptr(unsafe.Pointer(&qbe.s___func__210)))
			}
			v11 = *(*_Ref)(unsafe.Pointer(cpy + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(p + 0))&0xfffffff8>>3)))*4))
			v12 = _Ref{}
			v13 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v12)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v12)) + 0))&0xfffffff8>>3)))
			goto _14
		_14:
			if !(v13 != 0) {
				goto _2
			}
			eq = uint32(0)
			*(*_Ref)(unsafe.Pointer(bp + 40)) = _Ref{}
			a = uint32(0)
			for {
				if !(a < (*_Phi)(unsafe.Pointer(p)).narg) {
					break
				}
				if (*_Blk)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).blk + uintptr(a)*8)))).id < n {
					r1 = s_copyof(tls, qbe, *(*_Ref)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).arg + uintptr(a)*4)), cpy)
					v16 = *(*_Ref)(unsafe.Pointer(bp + 40))
					v17 = _Ref{}
					v18 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v17)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v17)) + 0))&0xfffffff8>>3)))
					goto _19
				_19:
					if v24 = v18 != 0; !v24 {
						v20 = *(*_Ref)(unsafe.Pointer(bp + 40))
						v21 = _Ref{
							__ccgo0: uint32(_RCon)&0x7<<0 | libc.Uint32FromInt32(0)&0x1fffffff<<3,
						}
						v22 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v20)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v21)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v20)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v21)) + 0))&0xfffffff8>>3)))
						goto _23
					_23:
					}
					if v24 || v22 != 0 {
						*(*_Ref)(unsafe.Pointer(bp + 40)) = r1
					}
					v25 = r1
					v26 = *(*_Ref)(unsafe.Pointer(bp + 40))
					v27 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v25)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v26)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v25)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v26)) + 0))&0xfffffff8>>3)))
					goto _28
				_28:
					if v33 = v27 != 0; !v33 {
						v29 = r1
						v30 = _Ref{
							__ccgo0: uint32(_RCon)&0x7<<0 | libc.Uint32FromInt32(0)&0x1fffffff<<3,
						}
						v31 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v29)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v30)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v29)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v30)) + 0))&0xfffffff8>>3)))
						goto _32
					_32:
					}
					if v33 || v31 != 0 {
						eq++
					}
				}
				goto _15
			_15:
				a++
			}
			v35 = *(*_Ref)(unsafe.Pointer(bp + 40))
			v36 = _Ref{}
			v37 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v35)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v36)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v35)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v36)) + 0))&0xfffffff8>>3)))
			goto _38
		_38:
			if !!(v37 != 0) {
				libc.X__assert_fail(tls, __ccgo_ts+4652, __ccgo_ts+4592, uint32(163), uintptr(unsafe.Pointer(&qbe.s___func__210)))
			}
			v39 = *(*_Ref)(unsafe.Pointer(bp + 40))
			v40 = v39
			v41 = _Ref{}
			v42 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v40)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v41)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v40)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v41)) + 0))&0xfffffff8>>3)))
			goto _43
		_43:
			if v42 != 0 {
				v44 = -int32(1)
				goto _45
			}
			v44 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v39)) + 0)) & 0x7 >> 0))
			goto _45
		_45:
			if v44 == int32(_RTmp) && !(x_dom(tls, qbe, *(*uintptr)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).rpo + uintptr((*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 40 + 0))&0xfffffff8>>3)))*192))).bid)*8)), b) != 0) {
				*(*_Ref)(unsafe.Pointer(cpy + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(p + 0))&0xfffffff8>>3)))*4)) = (*_Phi)(unsafe.Pointer(p)).to
			} else {
				if eq == (*_Phi)(unsafe.Pointer(p)).narg {
					*(*_Ref)(unsafe.Pointer(cpy + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(p + 0))&0xfffffff8>>3)))*4)) = *(*_Ref)(unsafe.Pointer(bp + 40))
				} else {
					*(*_Ref)(unsafe.Pointer(cpy + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(p + 0))&0xfffffff8>>3)))*4)) = (*_Phi)(unsafe.Pointer(p)).to
					s_phisimpl(tls, qbe, p, *(*_Ref)(unsafe.Pointer(bp + 40)), cpy, bp+32, bp, bp+16, fn)
				}
			}
			goto _2
		_2:
			p = (*_Phi)(unsafe.Pointer(p)).link
		}
		i = (*_Blk)(unsafe.Pointer(b)).ins
		for {
			if !(i < (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
				break
			}
			v48 = (*_Ins)(unsafe.Pointer(i)).to
			v49 = v48
			v50 = _Ref{}
			v51 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v49)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v50)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v49)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v50)) + 0))&0xfffffff8>>3)))
			goto _52
		_52:
			if v51 != 0 {
				v53 = -int32(1)
				goto _54
			}
			v53 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v48)) + 0)) & 0x7 >> 0))
			goto _54
		_54:
			if !(v53 <= int32(_RTmp)) {
				libc.X__assert_fail(tls, __ccgo_ts+4663, __ccgo_ts+4592, uint32(175), uintptr(unsafe.Pointer(&qbe.s___func__210)))
			}
			v55 = *(*_Ref)(unsafe.Pointer(cpy + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3)))*4))
			v56 = _Ref{}
			v57 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v55)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v56)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v55)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v56)) + 0))&0xfffffff8>>3)))
			goto _58
		_58:
			if !(v57 != 0) {
				goto _46
			}
			*(*_Ref)(unsafe.Pointer(bp + 40)) = s_copyof(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8)), cpy)
			if s_iscopy(tls, qbe, i, *(*_Ref)(unsafe.Pointer(bp + 40)), fn) != 0 {
				*(*_Ref)(unsafe.Pointer(cpy + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3)))*4)) = *(*_Ref)(unsafe.Pointer(bp + 40))
			} else {
				*(*_Ref)(unsafe.Pointer(cpy + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3)))*4)) = (*_Ins)(unsafe.Pointer(i)).to
			}
			goto _46
		_46:
			i += 16
		}
		goto _1
	_1:
		n++
	}
	/* 2. remove redundant phis/copies
	 * and rewrite their uses */
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		pp = b
		for {
			v61 = *(*uintptr)(unsafe.Pointer(pp))
			p = v61
			if !(v61 != 0) {
				break
			}
			*(*_Ref)(unsafe.Pointer(bp + 40)) = *(*_Ref)(unsafe.Pointer(cpy + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(p + 0))&0xfffffff8>>3)))*4))
			v62 = *(*_Ref)(unsafe.Pointer(bp + 40))
			v63 = (*_Phi)(unsafe.Pointer(p)).to
			v64 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v62)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v63)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v62)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v63)) + 0))&0xfffffff8>>3)))
			goto _65
		_65:
			if !(v64 != 0) {
				*(*uintptr)(unsafe.Pointer(pp)) = (*_Phi)(unsafe.Pointer(p)).link
				goto _60
			}
			a = uint32(0)
			for {
				if !(a < (*_Phi)(unsafe.Pointer(p)).narg) {
					break
				}
				s_subst(tls, qbe, (*_Phi)(unsafe.Pointer(p)).arg+uintptr(a)*4, cpy)
				goto _66
			_66:
				a++
			}
			pp = p + 32
			goto _60
		_60:
		}
		i = (*_Blk)(unsafe.Pointer(b)).ins
		for {
			if !(i < (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
				break
			}
			*(*_Ref)(unsafe.Pointer(bp + 40)) = *(*_Ref)(unsafe.Pointer(cpy + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3)))*4))
			v68 = *(*_Ref)(unsafe.Pointer(bp + 40))
			v69 = (*_Ins)(unsafe.Pointer(i)).to
			v70 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v68)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v69)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v68)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v69)) + 0))&0xfffffff8>>3)))
			goto _71
		_71:
			if !(v70 != 0) {
				*(*_Ins)(unsafe.Pointer(i)) = _Ins{
					__ccgo0: uint32(_Onop) & 0x3fffffff << 0,
				}
				goto _67
			}
			s_subst(tls, qbe, i+8, cpy)
			s_subst(tls, qbe, i+8+1*4, cpy)
			goto _67
		_67:
			i += 16
		}
		s_subst(tls, qbe, b+20+4, cpy)
		goto _59
	_59:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	if qbe.x_debug[int32('C')] != 0 {
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+4684, 0)
		t = int32(_Tmp0)
		for {
			if !(t < (*_Fn)(unsafe.Pointer(fn)).ntmp) {
				break
			}
			v73 = *(*_Ref)(unsafe.Pointer(cpy + uintptr(t)*4))
			v74 = _Ref{}
			v75 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v73)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v74)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v73)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v74)) + 0))&0xfffffff8>>3)))
			goto _76
		_76:
			if v75 != 0 {
				libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+4705, libc.VaList(bp+56, (*_Fn)(unsafe.Pointer(fn)).tmp+uintptr(t)*192))
			} else {
				v77 = *(*_Ref)(unsafe.Pointer(cpy + uintptr(t)*4))
				v78 = _Ref{
					__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(uint32(t))&0x1fffffff<<3,
				}
				v79 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v77)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v78)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v77)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v78)) + 0))&0xfffffff8>>3)))
				goto _80
			_80:
				if !(v79 != 0) {
					libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+4721, libc.VaList(bp+56, (*_Fn)(unsafe.Pointer(fn)).tmp+uintptr(t)*192))
					x_printref(tls, qbe, *(*_Ref)(unsafe.Pointer(cpy + uintptr(t)*4)), fn, libc.Xstderr)
				}
			}
			goto _72
		_72:
			t++
		}
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+4736, 0)
		x_printfn(tls, qbe, fn, libc.Xstderr)
	}
	x_vfree(tls, qbe, *(*uintptr)(unsafe.Pointer(bp + 32)))
	libc.Xfree(tls, cpy)
}

const _Bot = -1

const /* lattice bottom */
_Top = 0

type _Edge = struct {
	dest int32
	dead int32
	work uintptr
}

type _Edge1 = struct {
	dest int32
	dead int32
	work uintptr
}

func s_iscon1(tls *libc.TLS, qbe *QBE, c uintptr, w int32, k _uint64_t) (r int32) {
	if (*_Con)(unsafe.Pointer(c)).type1 != int32(_CBits) {
		return 0
	}
	if w != 0 {
		return libc.BoolInt32(uint64(*(*_int64_t)(unsafe.Pointer(c + 16))) == k)
	} else {
		return libc.BoolInt32(uint32(*(*_int64_t)(unsafe.Pointer(c + 16))) == uint32(uint32(k)))
	}
	return r
}

func s_latval(tls *libc.TLS, qbe *QBE, _r _Ref) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var v1, v2, v3 _Ref
	var v4, v6 int32
	_, _, _, _, _ = v1, v2, v3, v4, v6
	v1 = *(*_Ref)(unsafe.Pointer(bp))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	switch v6 {
	case int32(_RTmp):
		return *(*int32)(unsafe.Pointer(qbe.s_val + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*4))
	case int32(_RCon):
		return int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0)) & 0xfffffff8 >> 3))
	default:
		x_die_(tls, qbe, __ccgo_ts+4765, __ccgo_ts+4061, 0)
	}
	return r
}

func s_latmerge(tls *libc.TLS, qbe *QBE, v int32, m int32) (r int32) {
	var v1, v2 int32
	_, _ = v1, v2
	if m == int32(_Top) {
		v1 = v
	} else {
		if v == int32(_Top) || v == m {
			v2 = m
		} else {
			v2 = int32(_Bot)
		}
		v1 = v2
	}
	return v1
}

func s_update(tls *libc.TLS, qbe *QBE, t int32, m int32, fn uintptr) {
	var tmp uintptr
	var u, v2 _uint
	_, _, _ = tmp, u, v2
	m = s_latmerge(tls, qbe, *(*int32)(unsafe.Pointer(qbe.s_val + uintptr(t)*4)), m)
	if m != *(*int32)(unsafe.Pointer(qbe.s_val + uintptr(t)*4)) {
		tmp = (*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(t)*192
		u = uint32(0)
		for {
			if !(u < (*_Tmp)(unsafe.Pointer(tmp)).nuse) {
				break
			}
			qbe.s_nuse++
			v2 = qbe.s_nuse
			x_vgrow(tls, qbe, uintptr(unsafe.Pointer(&qbe.s_usewrk)), uint64(v2))
			*(*uintptr)(unsafe.Pointer(qbe.s_usewrk + uintptr(qbe.s_nuse-uint32(1))*8)) = (*_Tmp)(unsafe.Pointer(tmp)).use + uintptr(u)*16
			goto _1
		_1:
			u++
		}
		*(*int32)(unsafe.Pointer(qbe.s_val + uintptr(t)*4)) = m
	}
}

func s_deadedge(tls *libc.TLS, qbe *QBE, s int32, d int32) (r int32) {
	var e uintptr
	_ = e
	e = qbe.s_edge + uintptr(s)*32
	if (*(*_Edge)(unsafe.Pointer(e))).dest == d && !((*(*_Edge)(unsafe.Pointer(e))).dead != 0) {
		return 0
	}
	if (*(*_Edge)(unsafe.Pointer(e + 1*16))).dest == d && !((*(*_Edge)(unsafe.Pointer(e + 1*16))).dead != 0) {
		return 0
	}
	return int32(1)
}

func s_visitphi(tls *libc.TLS, qbe *QBE, p uintptr, n int32, fn uintptr) {
	var a _uint
	var v int32
	_, _ = a, v
	v = int32(_Top)
	a = uint32(0)
	for {
		if !(a < (*_Phi)(unsafe.Pointer(p)).narg) {
			break
		}
		if !(s_deadedge(tls, qbe, int32((*_Blk)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).blk + uintptr(a)*8)))).id), n) != 0) {
			v = s_latmerge(tls, qbe, v, s_latval(tls, qbe, *(*_Ref)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).arg + uintptr(a)*4))))
		}
		goto _1
	_1:
		a++
	}
	s_update(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(p + 0))&0xfffffff8>>3)), v, fn)
}

func s_visitins(tls *libc.TLS, qbe *QBE, i uintptr, fn uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var l, r, v, v10, v4, v6 int32
	var v1, v2, v3, v8, v9 _Ref
	_, _, _, _, _, _, _, _, _, _, _ = l, r, v, v1, v10, v2, v3, v4, v6, v8, v9
	v1 = (*_Ins)(unsafe.Pointer(i)).to
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	if v6 != int32(_RTmp) {
		return
	}
	if qbe.x_optab[int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0))].canfold != 0 {
		l = s_latval(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8)))
		v8 = *(*_Ref)(unsafe.Pointer(i + 8 + 1*4))
		v9 = _Ref{}
		v10 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0xfffffff8>>3)))
		goto _11
	_11:
		if !(v10 != 0) {
			r = s_latval(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8 + 1*4)))
		} else {
			*(*_Ref)(unsafe.Pointer(bp)) = _Ref{
				__ccgo0: uint32(_RCon)&0x7<<0 | libc.Uint32FromInt32(1)&0x1fffffff<<3,
			}
			r = int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0)) & 0xfffffff8 >> 3))
		}
		if l == int32(_Bot) || r == int32(_Bot) {
			v = int32(_Bot)
		} else {
			if l == int32(_Top) || r == int32(_Top) {
				v = int32(_Top)
			} else {
				v = s_opfold(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)), int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)), (*_Fn)(unsafe.Pointer(fn)).con+uintptr(l)*32, (*_Fn)(unsafe.Pointer(fn)).con+uintptr(r)*32, fn)
			}
		}
	} else {
		v = int32(_Bot)
	}
	/* fprintf(stderr, "\nvisiting %s (%p)", optab[i->op].name, (void *)i); */
	s_update(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3)), v, fn)
}

func s_visitjmp(tls *libc.TLS, qbe *QBE, b uintptr, n int32, fn uintptr) {
	var l int32
	_ = l
	switch int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) {
	case int32(_Jjnz):
		l = s_latval(tls, qbe, (*_Blk)(unsafe.Pointer(b)).jmp.arg)
		if l == int32(_Bot) {
			(*(*_Edge)(unsafe.Pointer(qbe.s_edge + uintptr(n)*32 + 1*16))).work = qbe.s_flowrk
			(*(*_Edge)(unsafe.Pointer(qbe.s_edge + uintptr(n)*32))).work = qbe.s_edge + uintptr(n)*32 + 1*16
			qbe.s_flowrk = qbe.s_edge + uintptr(n)*32
		} else {
			if s_iscon1(tls, qbe, (*_Fn)(unsafe.Pointer(fn)).con+uintptr(l)*32, 0, uint64(0)) != 0 {
				if !((*(*_Edge)(unsafe.Pointer(qbe.s_edge + uintptr(n)*32))).dead != 0) {
					libc.X__assert_fail(tls, __ccgo_ts+4772, __ccgo_ts+4765, uint32(135), uintptr(unsafe.Pointer(&qbe.s___func__30)))
				}
				(*(*_Edge)(unsafe.Pointer(qbe.s_edge + uintptr(n)*32 + 1*16))).work = qbe.s_flowrk
				qbe.s_flowrk = qbe.s_edge + uintptr(n)*32 + 1*16
			} else {
				if !((*(*_Edge)(unsafe.Pointer(qbe.s_edge + uintptr(n)*32 + 1*16))).dead != 0) {
					libc.X__assert_fail(tls, __ccgo_ts+4788, __ccgo_ts+4765, uint32(140), uintptr(unsafe.Pointer(&qbe.s___func__30)))
				}
				(*(*_Edge)(unsafe.Pointer(qbe.s_edge + uintptr(n)*32))).work = qbe.s_flowrk
				qbe.s_flowrk = qbe.s_edge + uintptr(n)*32
			}
		}
	case int32(_Jjmp):
		(*(*_Edge)(unsafe.Pointer(qbe.s_edge + uintptr(n)*32))).work = qbe.s_flowrk
		qbe.s_flowrk = qbe.s_edge + uintptr(n)*32
	case int32(_Jhlt):
	default:
		if uint32((*_Blk)(unsafe.Pointer(b)).jmp.type1)-uint32(_Jretw) <= uint32(int32(_Jret0)-int32(_Jretw)) {
			break
		}
		x_die_(tls, qbe, __ccgo_ts+4765, __ccgo_ts+4061, 0)
	}
}

func s_initedge(tls *libc.TLS, qbe *QBE, e uintptr, s uintptr) {
	if s != 0 {
		(*_Edge)(unsafe.Pointer(e)).dest = int32((*_Blk)(unsafe.Pointer(s)).id)
	} else {
		(*_Edge)(unsafe.Pointer(e)).dest = -int32(1)
	}
	(*_Edge)(unsafe.Pointer(e)).dead = int32(1)
	(*_Edge)(unsafe.Pointer(e)).work = uintptr(0)
}

func s_renref(tls *libc.TLS, qbe *QBE, r uintptr) (r1 int32) {
	var l, v4, v6, v8 int32
	var v1, v2, v3 _Ref
	_, _, _, _, _, _, _ = l, v1, v2, v3, v4, v6, v8
	v1 = *(*_Ref)(unsafe.Pointer(r))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	if v6 == int32(_RTmp) {
		v8 = *(*int32)(unsafe.Pointer(qbe.s_val + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(r + 0))&0xfffffff8>>3)))*4))
		l = v8
		if v8 != int32(_Bot) {
			*(*_Ref)(unsafe.Pointer(r)) = _Ref{
				__ccgo0: uint32(_RCon)&0x7<<0 | uint32(uint32(l))&0x1fffffff<<3,
			}
			return int32(1)
		}
	}
	return 0
}

// C documentation
//
//	/* require rpo, use, pred */
func x_fold(tls *libc.TLS, qbe *QBE, fn uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var a, n, v7 _uint
	var b, e, i, p, pb, pp, u, v10, v12 uintptr
	var d, t, v18, v23, v25 int32
	var v16, v17, v20, v21, v22 _Ref
	var v27 bool
	var _ /* start at bp+0 */ _Edge
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a, b, d, e, i, n, p, pb, pp, t, u, v10, v12, v16, v17, v18, v20, v21, v22, v23, v25, v27, v7
	qbe.s_val = x_emalloc(tls, qbe, uint64((*_Fn)(unsafe.Pointer(fn)).ntmp)*uint64(4))
	qbe.s_edge = x_emalloc(tls, qbe, uint64((*_Fn)(unsafe.Pointer(fn)).nblk)*uint64(32))
	qbe.s_usewrk = x_vnew(tls, qbe, uint64(0), uint64(8), int32(_PHeap))
	t = 0
	for {
		if !(t < (*_Fn)(unsafe.Pointer(fn)).ntmp) {
			break
		}
		*(*int32)(unsafe.Pointer(qbe.s_val + uintptr(t)*4)) = int32(_Top)
		goto _1
	_1:
		t++
	}
	n = uint32(0)
	for {
		if !(n < (*_Fn)(unsafe.Pointer(fn)).nblk) {
			break
		}
		b = *(*uintptr)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).rpo + uintptr(n)*8))
		(*_Blk)(unsafe.Pointer(b)).visit = uint32(0)
		s_initedge(tls, qbe, qbe.s_edge+uintptr(n)*32, (*_Blk)(unsafe.Pointer(b)).s1)
		s_initedge(tls, qbe, qbe.s_edge+uintptr(n)*32+1*16, (*_Blk)(unsafe.Pointer(b)).s2)
		goto _2
	_2:
		n++
	}
	s_initedge(tls, qbe, bp, (*_Fn)(unsafe.Pointer(fn)).start)
	qbe.s_flowrk = bp
	qbe.s_nuse = uint32(0)
	/* 1. find out constants and dead cfg edges */
	for {
		e = qbe.s_flowrk
		if e != 0 {
			qbe.s_flowrk = (*_Edge)(unsafe.Pointer(e)).work
			(*_Edge)(unsafe.Pointer(e)).work = uintptr(0)
			if (*_Edge)(unsafe.Pointer(e)).dest == -int32(1) || !((*_Edge)(unsafe.Pointer(e)).dead != 0) {
				goto _3
			}
			(*_Edge)(unsafe.Pointer(e)).dead = 0
			n = uint32((*_Edge)(unsafe.Pointer(e)).dest)
			b = *(*uintptr)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).rpo + uintptr(n)*8))
			p = (*_Blk)(unsafe.Pointer(b)).phi
			for {
				if !(p != 0) {
					break
				}
				s_visitphi(tls, qbe, p, int32(int32(n)), fn)
				goto _4
			_4:
				p = (*_Phi)(unsafe.Pointer(p)).link
			}
			if (*_Blk)(unsafe.Pointer(b)).visit == uint32(0) {
				i = (*_Blk)(unsafe.Pointer(b)).ins
				for {
					if !(i < (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
						break
					}
					s_visitins(tls, qbe, i, fn)
					goto _5
				_5:
					i += 16
				}
				s_visitjmp(tls, qbe, b, int32(int32(n)), fn)
			}
			(*_Blk)(unsafe.Pointer(b)).visit++
			if !(int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) != int32(_Jjmp) || !((*(*_Edge)(unsafe.Pointer(qbe.s_edge + uintptr(n)*32))).dead != 0) || qbe.s_flowrk == qbe.s_edge+uintptr(n)*32) {
				libc.X__assert_fail(tls, __ccgo_ts+4804, __ccgo_ts+4765, uint32(229), uintptr(unsafe.Pointer(&qbe.s___func__211)))
			}
		} else {
			if qbe.s_nuse != 0 {
				qbe.s_nuse--
				v7 = qbe.s_nuse
				u = *(*uintptr)(unsafe.Pointer(qbe.s_usewrk + uintptr(v7)*8))
				n = (*_Use)(unsafe.Pointer(u)).bid
				b = *(*uintptr)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).rpo + uintptr(n)*8))
				if (*_Blk)(unsafe.Pointer(b)).visit == uint32(0) {
					goto _3
				}
				switch (*_Use)(unsafe.Pointer(u)).type1 {
				case int32(_UPhi):
					s_visitphi(tls, qbe, *(*uintptr)(unsafe.Pointer(u + 8)), int32((*_Use)(unsafe.Pointer(u)).bid), fn)
				case int32(_UIns):
					s_visitins(tls, qbe, *(*uintptr)(unsafe.Pointer(u + 8)), fn)
				case int32(_UJmp):
					s_visitjmp(tls, qbe, b, int32(int32(n)), fn)
				default:
					x_die_(tls, qbe, __ccgo_ts+4765, __ccgo_ts+4061, 0)
				}
			} else {
				break
			}
		}
		goto _3
	_3:
	}
	if qbe.x_debug[int32('F')] != 0 {
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+4869, 0)
		t = int32(_Tmp0)
		for {
			if !(t < (*_Fn)(unsafe.Pointer(fn)).ntmp) {
				break
			}
			if *(*int32)(unsafe.Pointer(qbe.s_val + uintptr(t)*4)) == int32(_Bot) {
				goto _8
			}
			libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+4887, libc.VaList(bp+24, (*_Fn)(unsafe.Pointer(fn)).tmp+uintptr(t)*192))
			if *(*int32)(unsafe.Pointer(qbe.s_val + uintptr(t)*4)) == int32(_Top) {
				libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+4895, 0)
			} else {
				x_printref(tls, qbe, _Ref{
					__ccgo0: uint32(_RCon)&0x7<<0 | uint32(*(*int32)(unsafe.Pointer(qbe.s_val + uintptr(t)*4)))&0x1fffffff<<3,
				}, fn, libc.Xstderr)
			}
			goto _8
		_8:
			t++
		}
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+4899, 0)
	}
	/* 2. trim dead code, replace constants */
	d = 0
	pb = fn
	for {
		v10 = *(*uintptr)(unsafe.Pointer(pb))
		b = v10
		if !(v10 != 0) {
			break
		}
		if (*_Blk)(unsafe.Pointer(b)).visit == uint32(0) {
			d = int32(1)
			if qbe.x_debug[int32('F')] != 0 {
				libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+4913, libc.VaList(bp+24, b+180))
			}
			x_edgedel(tls, qbe, b, b+32)
			x_edgedel(tls, qbe, b, b+40)
			*(*uintptr)(unsafe.Pointer(pb)) = (*_Blk)(unsafe.Pointer(b)).link
			goto _9
		}
		pp = b
		for {
			v12 = *(*uintptr)(unsafe.Pointer(pp))
			p = v12
			if !(v12 != 0) {
				break
			}
			if *(*int32)(unsafe.Pointer(qbe.s_val + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(p + 0))&0xfffffff8>>3)))*4)) != int32(_Bot) {
				*(*uintptr)(unsafe.Pointer(pp)) = (*_Phi)(unsafe.Pointer(p)).link
			} else {
				a = uint32(0)
				for {
					if !(a < (*_Phi)(unsafe.Pointer(p)).narg) {
						break
					}
					if !(s_deadedge(tls, qbe, int32((*_Blk)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).blk + uintptr(a)*8)))).id), int32((*_Blk)(unsafe.Pointer(b)).id)) != 0) {
						s_renref(tls, qbe, (*_Phi)(unsafe.Pointer(p)).arg+uintptr(a)*4)
					}
					goto _13
				_13:
					a++
				}
				pp = p + 32
			}
			goto _11
		_11:
		}
		i = (*_Blk)(unsafe.Pointer(b)).ins
		for {
			if !(i < (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
				break
			}
			if s_renref(tls, qbe, i+4) != 0 {
				*(*_Ins)(unsafe.Pointer(i)) = _Ins{
					__ccgo0: uint32(_Onop) & 0x3fffffff << 0,
				}
			} else {
				n = uint32(0)
				for {
					if !(n < uint32(2)) {
						break
					}
					s_renref(tls, qbe, i+8+uintptr(n)*4)
					goto _15
				_15:
					n++
				}
				if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Ostoreb) <= uint32(int32(_Ostored)-int32(_Ostoreb)) {
					v16 = *(*_Ref)(unsafe.Pointer(i + 8))
					v17 = _Ref{
						__ccgo0: uint32(_RCon)&0x7<<0 | libc.Uint32FromInt32(0)&0x1fffffff<<3,
					}
					v18 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v17)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v17)) + 0))&0xfffffff8>>3)))
					goto _19
				_19:
					if v18 != 0 {
						*(*_Ins)(unsafe.Pointer(i)) = _Ins{
							__ccgo0: uint32(_Onop) & 0x3fffffff << 0,
						}
					}
				}
			}
			goto _14
		_14:
			i += 16
		}
		s_renref(tls, qbe, b+20+4)
		if v27 = int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) == int32(_Jjnz); v27 {
			v20 = (*_Blk)(unsafe.Pointer(b)).jmp.arg
			v21 = v20
			v22 = _Ref{}
			v23 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v21)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v22)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v21)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v22)) + 0))&0xfffffff8>>3)))
			goto _24
		_24:
			if v23 != 0 {
				v25 = -int32(1)
				goto _26
			}
			v25 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v20)) + 0)) & 0x7 >> 0))
			goto _26
		_26:
		}
		if v27 && v25 == int32(_RCon) {
			if s_iscon1(tls, qbe, (*_Fn)(unsafe.Pointer(fn)).con+uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(b + 20 + 4 + 0))&0xfffffff8>>3)))*32, 0, uint64(0)) != 0 {
				x_edgedel(tls, qbe, b, b+32)
				(*_Blk)(unsafe.Pointer(b)).s1 = (*_Blk)(unsafe.Pointer(b)).s2
				(*_Blk)(unsafe.Pointer(b)).s2 = uintptr(0)
			} else {
				x_edgedel(tls, qbe, b, b+40)
			}
			(*_Blk)(unsafe.Pointer(b)).jmp.type1 = int16(_Jjmp)
			(*_Blk)(unsafe.Pointer(b)).jmp.arg = _Ref{}
		}
		pb = b + 48
		goto _9
	_9:
	}
	if qbe.x_debug[int32('F')] != 0 {
		if !(d != 0) {
			libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+4917, 0)
		}
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+4924, 0)
		x_printfn(tls, qbe, fn, libc.Xstderr)
	}
	libc.Xfree(tls, qbe.s_val)
	libc.Xfree(tls, qbe.s_edge)
	x_vfree(tls, qbe, qbe.s_usewrk)
}

/* boring folding code */

func s_foldint(tls *libc.TLS, qbe *QBE, res uintptr, op int32, w int32, cl uintptr, cr uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var typ int32
	var x _uint64_t
	var v1, v10, v2, v3, v6, v8 int64
	var v11, v4, v5, v7, v9 uint64
	var _ /* l at bp+0 */ struct {
		u  [0]_uint64_t
		fs [0]float32
		fd [0]float64
		s  _int64_t
	}
	var _ /* r at bp+8 */ struct {
		u  [0]_uint64_t
		fs [0]float32
		fd [0]float64
		s  _int64_t
	}
	var _ /* sym at bp+16 */ _Sym
	_, _, _, _, _, _, _, _, _, _, _, _, _ = typ, x, v1, v10, v11, v2, v3, v4, v5, v6, v7, v8, v9
	libc.Xmemset(tls, bp+16, 0, uint64(8))
	typ = int32(_CBits)
	*(*_int64_t)(unsafe.Pointer(bp)) = *(*_int64_t)(unsafe.Pointer(cl + 16))
	*(*_int64_t)(unsafe.Pointer(bp + 8)) = *(*_int64_t)(unsafe.Pointer(cr + 16))
	if op == int32(_Oadd) {
		if (*_Con)(unsafe.Pointer(cl)).type1 == int32(_CAddr) {
			if (*_Con)(unsafe.Pointer(cr)).type1 == int32(_CAddr) {
				return int32(1)
			}
			typ = int32(_CAddr)
			*(*_Sym)(unsafe.Pointer(bp + 16)) = (*_Con)(unsafe.Pointer(cl)).sym
		} else {
			if (*_Con)(unsafe.Pointer(cr)).type1 == int32(_CAddr) {
				typ = int32(_CAddr)
				*(*_Sym)(unsafe.Pointer(bp + 16)) = (*_Con)(unsafe.Pointer(cr)).sym
			}
		}
	} else {
		if op == int32(_Osub) {
			if (*_Con)(unsafe.Pointer(cl)).type1 == int32(_CAddr) {
				if (*_Con)(unsafe.Pointer(cr)).type1 != int32(_CAddr) {
					typ = int32(_CAddr)
					*(*_Sym)(unsafe.Pointer(bp + 16)) = (*_Con)(unsafe.Pointer(cl)).sym
				} else {
					if !(x_symeq(tls, qbe, (*_Con)(unsafe.Pointer(cl)).sym, (*_Con)(unsafe.Pointer(cr)).sym) != 0) {
						return int32(1)
					}
				}
			} else {
				if (*_Con)(unsafe.Pointer(cr)).type1 == int32(_CAddr) {
					return int32(1)
				}
			}
		} else {
			if (*_Con)(unsafe.Pointer(cl)).type1 == int32(_CAddr) || (*_Con)(unsafe.Pointer(cr)).type1 == int32(_CAddr) {
				return int32(1)
			}
		}
	}
	if op == int32(_Odiv) || op == int32(_Orem) || op == int32(_Oudiv) || op == int32(_Ourem) {
		if s_iscon1(tls, qbe, cr, w, uint64(0)) != 0 {
			return int32(1)
		}
		if op == int32(_Odiv) || op == int32(_Orem) {
			if w != 0 {
				v1 = -libc.Int64FromInt64(9223372036854775807) - libc.Int64FromInt32(1)
			} else {
				v1 = int64(-libc.Int32FromInt32(2147483647) - libc.Int32FromInt32(1))
			}
			x = uint64(v1)
			if s_iscon1(tls, qbe, cr, w, uint64(-libc.Int32FromInt32(1))) != 0 {
				if s_iscon1(tls, qbe, cl, w, x) != 0 {
					return int32(1)
				}
			}
		}
	}
	switch op {
	case int32(_Oadd):
		x = *(*_uint64_t)(unsafe.Pointer(bp)) + *(*_uint64_t)(unsafe.Pointer(bp + 8))
	case int32(_Osub):
		x = *(*_uint64_t)(unsafe.Pointer(bp)) - *(*_uint64_t)(unsafe.Pointer(bp + 8))
	case int32(_Oneg):
		x = -*(*_uint64_t)(unsafe.Pointer(bp))
	case int32(_Odiv):
		if w != 0 {
			v2 = *(*_int64_t)(unsafe.Pointer(bp)) / *(*_int64_t)(unsafe.Pointer(bp + 8))
		} else {
			v2 = int64(int32(*(*_int64_t)(unsafe.Pointer(bp))) / int32(*(*_int64_t)(unsafe.Pointer(bp + 8))))
		}
		x = uint64(v2)
	case int32(_Orem):
		if w != 0 {
			v3 = *(*_int64_t)(unsafe.Pointer(bp)) % *(*_int64_t)(unsafe.Pointer(bp + 8))
		} else {
			v3 = int64(int32(*(*_int64_t)(unsafe.Pointer(bp))) % int32(*(*_int64_t)(unsafe.Pointer(bp + 8))))
		}
		x = uint64(v3)
	case int32(_Oudiv):
		if w != 0 {
			v4 = *(*_uint64_t)(unsafe.Pointer(bp)) / *(*_uint64_t)(unsafe.Pointer(bp + 8))
		} else {
			v4 = uint64(uint32(*(*_uint64_t)(unsafe.Pointer(bp))) / uint32(*(*_uint64_t)(unsafe.Pointer(bp + 8))))
		}
		x = v4
	case int32(_Ourem):
		if w != 0 {
			v5 = *(*_uint64_t)(unsafe.Pointer(bp)) % *(*_uint64_t)(unsafe.Pointer(bp + 8))
		} else {
			v5 = uint64(uint32(*(*_uint64_t)(unsafe.Pointer(bp))) % uint32(*(*_uint64_t)(unsafe.Pointer(bp + 8))))
		}
		x = v5
	case int32(_Omul):
		x = *(*_uint64_t)(unsafe.Pointer(bp)) * *(*_uint64_t)(unsafe.Pointer(bp + 8))
	case int32(_Oand):
		x = *(*_uint64_t)(unsafe.Pointer(bp)) & *(*_uint64_t)(unsafe.Pointer(bp + 8))
	case int32(_Oor):
		x = *(*_uint64_t)(unsafe.Pointer(bp)) | *(*_uint64_t)(unsafe.Pointer(bp + 8))
	case int32(_Oxor):
		x = *(*_uint64_t)(unsafe.Pointer(bp)) ^ *(*_uint64_t)(unsafe.Pointer(bp + 8))
	case int32(_Osar):
		if w != 0 {
			v6 = *(*_int64_t)(unsafe.Pointer(bp))
		} else {
			v6 = int64(int32(*(*_int64_t)(unsafe.Pointer(bp))))
		}
		x = uint64(v6 >> (*(*_uint64_t)(unsafe.Pointer(bp + 8)) & uint64(libc.Int32FromInt32(31)|w<<libc.Int32FromInt32(5))))
	case int32(_Oshr):
		if w != 0 {
			v7 = *(*_uint64_t)(unsafe.Pointer(bp))
		} else {
			v7 = uint64(uint32(*(*_uint64_t)(unsafe.Pointer(bp))))
		}
		x = v7 >> (*(*_uint64_t)(unsafe.Pointer(bp + 8)) & uint64(libc.Int32FromInt32(31)|w<<libc.Int32FromInt32(5)))
	case int32(_Oshl):
		x = *(*_uint64_t)(unsafe.Pointer(bp)) << (*(*_uint64_t)(unsafe.Pointer(bp + 8)) & uint64(libc.Int32FromInt32(31)|w<<libc.Int32FromInt32(5)))
	case int32(_Oextsb):
		x = uint64(int8(*(*_uint64_t)(unsafe.Pointer(bp))))
	case int32(_Oextub):
		x = uint64(uint8(*(*_uint64_t)(unsafe.Pointer(bp))))
	case int32(_Oextsh):
		x = uint64(int16(*(*_uint64_t)(unsafe.Pointer(bp))))
	case int32(_Oextuh):
		x = uint64(uint16(*(*_uint64_t)(unsafe.Pointer(bp))))
	case int32(_Oextsw):
		x = uint64(int32(*(*_uint64_t)(unsafe.Pointer(bp))))
	case int32(_Oextuw):
		x = uint64(uint32(*(*_uint64_t)(unsafe.Pointer(bp))))
	case int32(_Ostosi):
		if w != 0 {
			v8 = int64(*(*float32)(unsafe.Pointer(&(*_Con)(unsafe.Pointer(cl)).bits)))
		} else {
			v8 = int64(int32(*(*float32)(unsafe.Pointer(&(*_Con)(unsafe.Pointer(cl)).bits))))
		}
		x = uint64(v8)
	case int32(_Ostoui):
		if w != 0 {
			v9 = uint64(*(*float32)(unsafe.Pointer(&(*_Con)(unsafe.Pointer(cl)).bits)))
		} else {
			v9 = uint64(uint32(*(*float32)(unsafe.Pointer(&(*_Con)(unsafe.Pointer(cl)).bits))))
		}
		x = v9
	case int32(_Odtosi):
		if w != 0 {
			v10 = int64(*(*float64)(unsafe.Pointer(cl + 16)))
		} else {
			v10 = int64(int32(*(*float64)(unsafe.Pointer(cl + 16))))
		}
		x = uint64(v10)
	case int32(_Odtoui):
		if w != 0 {
			v11 = uint64(*(*float64)(unsafe.Pointer(cl + 16)))
		} else {
			v11 = uint64(uint32(*(*float64)(unsafe.Pointer(cl + 16))))
		}
		x = v11
	case int32(_Ocast):
		x = *(*_uint64_t)(unsafe.Pointer(bp))
		if (*_Con)(unsafe.Pointer(cl)).type1 == int32(_CAddr) {
			typ = int32(_CAddr)
			*(*_Sym)(unsafe.Pointer(bp + 16)) = (*_Con)(unsafe.Pointer(cl)).sym
		}
	default:
		if int32(_Ocmpw) <= op && op <= int32(_Ocmpl1) {
			if op <= int32(_Ocmpw1) {
				*(*_uint64_t)(unsafe.Pointer(bp)) = uint64(int32(*(*_uint64_t)(unsafe.Pointer(bp))))
				*(*_uint64_t)(unsafe.Pointer(bp + 8)) = uint64(int32(*(*_uint64_t)(unsafe.Pointer(bp + 8))))
			} else {
				op -= int32(_Ocmpl) - int32(_Ocmpw)
			}
			switch op - int32(_Ocmpw) {
			case int32(_Ciule):
				x = libc.BoolUint64(*(*_uint64_t)(unsafe.Pointer(bp)) <= *(*_uint64_t)(unsafe.Pointer(bp + 8)))
			case int32(_Ciult):
				x = libc.BoolUint64(*(*_uint64_t)(unsafe.Pointer(bp)) < *(*_uint64_t)(unsafe.Pointer(bp + 8)))
			case int32(_Cisle):
				x = libc.BoolUint64(*(*_int64_t)(unsafe.Pointer(bp)) <= *(*_int64_t)(unsafe.Pointer(bp + 8)))
			case int32(_Cislt):
				x = libc.BoolUint64(*(*_int64_t)(unsafe.Pointer(bp)) < *(*_int64_t)(unsafe.Pointer(bp + 8)))
			case int32(_Cisgt):
				x = libc.BoolUint64(*(*_int64_t)(unsafe.Pointer(bp)) > *(*_int64_t)(unsafe.Pointer(bp + 8)))
			case int32(_Cisge):
				x = libc.BoolUint64(*(*_int64_t)(unsafe.Pointer(bp)) >= *(*_int64_t)(unsafe.Pointer(bp + 8)))
			case int32(_Ciugt):
				x = libc.BoolUint64(*(*_uint64_t)(unsafe.Pointer(bp)) > *(*_uint64_t)(unsafe.Pointer(bp + 8)))
			case int32(_Ciuge):
				x = libc.BoolUint64(*(*_uint64_t)(unsafe.Pointer(bp)) >= *(*_uint64_t)(unsafe.Pointer(bp + 8)))
			case int32(_Cieq):
				x = libc.BoolUint64(*(*_uint64_t)(unsafe.Pointer(bp)) == *(*_uint64_t)(unsafe.Pointer(bp + 8)))
			case int32(_Cine):
				x = libc.BoolUint64(*(*_uint64_t)(unsafe.Pointer(bp)) != *(*_uint64_t)(unsafe.Pointer(bp + 8)))
			default:
				x_die_(tls, qbe, __ccgo_ts+4765, __ccgo_ts+4061, 0)
			}
		} else {
			if int32(_Ocmps) <= op && op <= int32(_Ocmps1) {
				switch op - int32(_Ocmps) {
				case int32(_Cfle):
					x = libc.BoolUint64(*(*float32)(unsafe.Pointer(&*(*struct {
						u  [0]_uint64_t
						fs [0]float32
						fd [0]float64
						s  _int64_t
					})(unsafe.Pointer(bp)))) <= *(*float32)(unsafe.Pointer(&*(*struct {
						u  [0]_uint64_t
						fs [0]float32
						fd [0]float64
						s  _int64_t
					})(unsafe.Pointer(bp + 8)))))
				case int32(_Cflt):
					x = libc.BoolUint64(*(*float32)(unsafe.Pointer(&*(*struct {
						u  [0]_uint64_t
						fs [0]float32
						fd [0]float64
						s  _int64_t
					})(unsafe.Pointer(bp)))) < *(*float32)(unsafe.Pointer(&*(*struct {
						u  [0]_uint64_t
						fs [0]float32
						fd [0]float64
						s  _int64_t
					})(unsafe.Pointer(bp + 8)))))
				case int32(_Cfgt):
					x = libc.BoolUint64(*(*float32)(unsafe.Pointer(&*(*struct {
						u  [0]_uint64_t
						fs [0]float32
						fd [0]float64
						s  _int64_t
					})(unsafe.Pointer(bp)))) > *(*float32)(unsafe.Pointer(&*(*struct {
						u  [0]_uint64_t
						fs [0]float32
						fd [0]float64
						s  _int64_t
					})(unsafe.Pointer(bp + 8)))))
				case int32(_Cfge):
					x = libc.BoolUint64(*(*float32)(unsafe.Pointer(&*(*struct {
						u  [0]_uint64_t
						fs [0]float32
						fd [0]float64
						s  _int64_t
					})(unsafe.Pointer(bp)))) >= *(*float32)(unsafe.Pointer(&*(*struct {
						u  [0]_uint64_t
						fs [0]float32
						fd [0]float64
						s  _int64_t
					})(unsafe.Pointer(bp + 8)))))
				case int32(_Cfne):
					x = libc.BoolUint64(*(*float32)(unsafe.Pointer(&*(*struct {
						u  [0]_uint64_t
						fs [0]float32
						fd [0]float64
						s  _int64_t
					})(unsafe.Pointer(bp)))) != *(*float32)(unsafe.Pointer(&*(*struct {
						u  [0]_uint64_t
						fs [0]float32
						fd [0]float64
						s  _int64_t
					})(unsafe.Pointer(bp + 8)))))
				case int32(_Cfeq):
					x = libc.BoolUint64(*(*float32)(unsafe.Pointer(&*(*struct {
						u  [0]_uint64_t
						fs [0]float32
						fd [0]float64
						s  _int64_t
					})(unsafe.Pointer(bp)))) == *(*float32)(unsafe.Pointer(&*(*struct {
						u  [0]_uint64_t
						fs [0]float32
						fd [0]float64
						s  _int64_t
					})(unsafe.Pointer(bp + 8)))))
				case int32(_Cfo):
					x = libc.BoolUint64(*(*float32)(unsafe.Pointer(&*(*struct {
						u  [0]_uint64_t
						fs [0]float32
						fd [0]float64
						s  _int64_t
					})(unsafe.Pointer(bp)))) < *(*float32)(unsafe.Pointer(&*(*struct {
						u  [0]_uint64_t
						fs [0]float32
						fd [0]float64
						s  _int64_t
					})(unsafe.Pointer(bp + 8)))) || *(*float32)(unsafe.Pointer(&*(*struct {
						u  [0]_uint64_t
						fs [0]float32
						fd [0]float64
						s  _int64_t
					})(unsafe.Pointer(bp)))) >= *(*float32)(unsafe.Pointer(&*(*struct {
						u  [0]_uint64_t
						fs [0]float32
						fd [0]float64
						s  _int64_t
					})(unsafe.Pointer(bp + 8)))))
				case int32(_Cfuo):
					x = libc.BoolUint64(!(*(*float32)(unsafe.Pointer(&*(*struct {
						u  [0]_uint64_t
						fs [0]float32
						fd [0]float64
						s  _int64_t
					})(unsafe.Pointer(bp)))) < *(*float32)(unsafe.Pointer(&*(*struct {
						u  [0]_uint64_t
						fs [0]float32
						fd [0]float64
						s  _int64_t
					})(unsafe.Pointer(bp + 8)))) || *(*float32)(unsafe.Pointer(&*(*struct {
						u  [0]_uint64_t
						fs [0]float32
						fd [0]float64
						s  _int64_t
					})(unsafe.Pointer(bp)))) >= *(*float32)(unsafe.Pointer(&*(*struct {
						u  [0]_uint64_t
						fs [0]float32
						fd [0]float64
						s  _int64_t
					})(unsafe.Pointer(bp + 8))))))
				default:
					x_die_(tls, qbe, __ccgo_ts+4765, __ccgo_ts+4061, 0)
				}
			} else {
				if int32(_Ocmpd) <= op && op <= int32(_Ocmpd1) {
					switch op - int32(_Ocmpd) {
					case int32(_Cfle):
						x = libc.BoolUint64(*(*float64)(unsafe.Pointer(bp)) <= *(*float64)(unsafe.Pointer(bp + 8)))
					case int32(_Cflt):
						x = libc.BoolUint64(*(*float64)(unsafe.Pointer(bp)) < *(*float64)(unsafe.Pointer(bp + 8)))
					case int32(_Cfgt):
						x = libc.BoolUint64(*(*float64)(unsafe.Pointer(bp)) > *(*float64)(unsafe.Pointer(bp + 8)))
					case int32(_Cfge):
						x = libc.BoolUint64(*(*float64)(unsafe.Pointer(bp)) >= *(*float64)(unsafe.Pointer(bp + 8)))
					case int32(_Cfne):
						x = libc.BoolUint64(*(*float64)(unsafe.Pointer(bp)) != *(*float64)(unsafe.Pointer(bp + 8)))
					case int32(_Cfeq):
						x = libc.BoolUint64(*(*float64)(unsafe.Pointer(bp)) == *(*float64)(unsafe.Pointer(bp + 8)))
					case int32(_Cfo):
						x = libc.BoolUint64(*(*float64)(unsafe.Pointer(bp)) < *(*float64)(unsafe.Pointer(bp + 8)) || *(*float64)(unsafe.Pointer(bp)) >= *(*float64)(unsafe.Pointer(bp + 8)))
					case int32(_Cfuo):
						x = libc.BoolUint64(!(*(*float64)(unsafe.Pointer(bp)) < *(*float64)(unsafe.Pointer(bp + 8)) || *(*float64)(unsafe.Pointer(bp)) >= *(*float64)(unsafe.Pointer(bp + 8))))
					default:
						x_die_(tls, qbe, __ccgo_ts+4765, __ccgo_ts+4061, 0)
					}
				} else {
					x_die_(tls, qbe, __ccgo_ts+4765, __ccgo_ts+4061, 0)
				}
			}
		}
	}
	*(*_Con)(unsafe.Pointer(res)) = _Con{
		type1: int32(typ),
		sym:   *(*_Sym)(unsafe.Pointer(bp + 16)),
		bits: *(*struct {
			d [0]float64
			s [0]float32
			i _int64_t
		})(unsafe.Pointer(&struct{ f _int64_t }{f: int64(int64(x))})),
	}
	return 0
}

func s_foldflt(tls *libc.TLS, qbe *QBE, res uintptr, op int32, w int32, cl uintptr, cr uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var ld, rd, xd float64
	var ls, rs, xs float32
	_, _, _, _, _, _ = ld, ls, rd, rs, xd, xs
	if (*_Con)(unsafe.Pointer(cl)).type1 != int32(_CBits) || (*_Con)(unsafe.Pointer(cr)).type1 != int32(_CBits) {
		x_err(tls, qbe, __ccgo_ts+4953, libc.VaList(bp+8, qbe.x_optab[op].name))
	}
	*(*_Con)(unsafe.Pointer(res)) = _Con{
		type1: int32(_CBits),
	}
	libc.Xmemset(tls, res+16, 0, uint64(8))
	if w != 0 {
		ld = *(*float64)(unsafe.Pointer(cl + 16))
		rd = *(*float64)(unsafe.Pointer(cr + 16))
		switch op {
		case int32(_Oadd):
			xd = ld + rd
		case int32(_Osub):
			xd = ld - rd
		case int32(_Oneg):
			xd = -ld
		case int32(_Odiv):
			xd = ld / rd
		case int32(_Omul):
			xd = ld * rd
		case int32(_Oswtof):
			xd = float64(int32(*(*_int64_t)(unsafe.Pointer(cl + 16))))
		case int32(_Ouwtof):
			xd = float64(uint32(*(*_int64_t)(unsafe.Pointer(cl + 16))))
		case int32(_Osltof):
			xd = float64(*(*_int64_t)(unsafe.Pointer(cl + 16)))
		case int32(_Oultof):
			xd = float64(uint64(*(*_int64_t)(unsafe.Pointer(cl + 16))))
		case int32(_Oexts):
			xd = float64(*(*float32)(unsafe.Pointer(&(*_Con)(unsafe.Pointer(cl)).bits)))
		case int32(_Ocast):
			xd = ld
		default:
			x_die_(tls, qbe, __ccgo_ts+4765, __ccgo_ts+4061, 0)
		}
		*(*float64)(unsafe.Pointer(res + 16)) = xd
		(*_Con)(unsafe.Pointer(res)).flt = int8(2)
	} else {
		ls = *(*float32)(unsafe.Pointer(&(*_Con)(unsafe.Pointer(cl)).bits))
		rs = *(*float32)(unsafe.Pointer(&(*_Con)(unsafe.Pointer(cr)).bits))
		switch op {
		case int32(_Oadd):
			xs = ls + rs
		case int32(_Osub):
			xs = ls - rs
		case int32(_Oneg):
			xs = -ls
		case int32(_Odiv):
			xs = ls / rs
		case int32(_Omul):
			xs = ls * rs
		case int32(_Oswtof):
			xs = float32(int32(*(*_int64_t)(unsafe.Pointer(cl + 16))))
		case int32(_Ouwtof):
			xs = float32(uint32(*(*_int64_t)(unsafe.Pointer(cl + 16))))
		case int32(_Osltof):
			xs = float32(*(*_int64_t)(unsafe.Pointer(cl + 16)))
		case int32(_Oultof):
			xs = float32(uint64(*(*_int64_t)(unsafe.Pointer(cl + 16))))
		case int32(_Otruncd):
			xs = float32(*(*float64)(unsafe.Pointer(cl + 16)))
		case int32(_Ocast):
			xs = ls
		default:
			x_die_(tls, qbe, __ccgo_ts+4765, __ccgo_ts+4061, 0)
		}
		*(*float32)(unsafe.Pointer(&(*_Con)(unsafe.Pointer(res)).bits)) = xs
		(*_Con)(unsafe.Pointer(res)).flt = int8(1)
	}
}

func s_opfold(tls *libc.TLS, qbe *QBE, op int32, cls int32, cl uintptr, cr uintptr, fn uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var _ /* c at bp+8 */ _Con
	var _ /* r at bp+0 */ _Ref
	if cls == int32(_Kw) || cls == int32(_Kl) {
		if s_foldint(tls, qbe, bp+8, op, libc.BoolInt32(cls == int32(_Kl)), cl, cr) != 0 {
			return int32(_Bot)
		}
	} else {
		s_foldflt(tls, qbe, bp+8, op, libc.BoolInt32(cls == int32(_Kd)), cl, cr)
	}
	if !(cls&libc.Int32FromInt32(1) != 0) {
		*(*_int64_t)(unsafe.Pointer(bp + 8 + 16)) &= libc.Int64FromUint32(0xffffffff)
	}
	*(*_Ref)(unsafe.Pointer(bp)) = x_newcon(tls, qbe, bp+8, fn)
	if !(!(cls == int32(_Ks) || cls == int32(_Kd)) || (*(*_Con)(unsafe.Pointer(bp + 8))).flt != 0) {
		libc.X__assert_fail(tls, __ccgo_ts+4986, __ccgo_ts+4765, uint32(533), uintptr(unsafe.Pointer(&qbe.s___func__34)))
	}
	return int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0)) & 0xfffffff8 >> 3))
}

func s_blit(tls *libc.TLS, qbe *QBE, sd uintptr, sz int32, fn uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var fwd, n, off, v1, v4, v5 int32
	var p uintptr
	var r, r1, ro _Ref
	var _ /* tbl at bp+0 */ [4]struct {
		st   int32
		ld   int32
		cls  int32
		size int32
	}
	_, _, _, _, _, _, _, _, _, _ = fwd, n, off, p, r, r1, ro, v1, v4, v5
	*(*[4]struct {
		st   int32
		ld   int32
		cls  int32
		size int32
	})(unsafe.Pointer(bp)) = [4]struct {
		st   int32
		ld   int32
		cls  int32
		size int32
	}{
		0: {
			st:   int32(_Ostorel),
			ld:   int32(_Oload),
			cls:  int32(_Kl),
			size: int32(8),
		},
		1: {
			st:   int32(_Ostorew),
			ld:   int32(_Oload),
			size: int32(4),
		},
		2: {
			st:   int32(_Ostoreh),
			ld:   int32(_Oloaduh),
			size: int32(2),
		},
		3: {
			st:   int32(_Ostoreb),
			ld:   int32(_Oloadub),
			size: int32(1),
		},
	}
	fwd = libc.BoolInt32(sz >= 0)
	sz = libc.Xabs(tls, sz)
	if fwd != 0 {
		v1 = sz
	} else {
		v1 = 0
	}
	off = v1
	p = bp
	for {
		if !(sz != 0) {
			break
		}
		n = (*struct {
			st   int32
			ld   int32
			cls  int32
			size int32
		})(unsafe.Pointer(p)).size
		for {
			if !(sz >= n) {
				break
			}
			if fwd != 0 {
				v4 = n
			} else {
				v4 = 0
			}
			off -= v4
			r = x_newtmp(tls, qbe, __ccgo_ts+5021, int32(_Kl), fn)
			r1 = x_newtmp(tls, qbe, __ccgo_ts+5021, int32(_Kl), fn)
			ro = x_getcon(tls, qbe, int64(int64(off)), fn)
			x_emit(tls, qbe, (*struct {
				st   int32
				ld   int32
				cls  int32
				size int32
			})(unsafe.Pointer(p)).st, 0, _Ref{}, r, r1)
			x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r1, *(*_Ref)(unsafe.Pointer(sd + 1*4)), ro)
			r1 = x_newtmp(tls, qbe, __ccgo_ts+5021, int32(_Kl), fn)
			x_emit(tls, qbe, (*struct {
				st   int32
				ld   int32
				cls  int32
				size int32
			})(unsafe.Pointer(p)).ld, (*struct {
				st   int32
				ld   int32
				cls  int32
				size int32
			})(unsafe.Pointer(p)).cls, r, r1, _Ref{})
			x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r1, *(*_Ref)(unsafe.Pointer(sd)), ro)
			if fwd != 0 {
				v5 = 0
			} else {
				v5 = n
			}
			off += v5
			goto _3
		_3:
			sz -= n
		}
		goto _2
	_2:
		p += 16
	}
}

func s_ins(tls *libc.TLS, qbe *QBE, pi uintptr, new1 uintptr, b uintptr, fn uintptr) {
	var i uintptr
	var ni _ulong
	var v3 int32
	_, _, _ = i, ni, v3
	i = *(*uintptr)(unsafe.Pointer(pi))
	/* simplify more instructions here;
	 * copy 0 into xor, mul 2^n into shift,
	 * bit rotations, ... */
	switch int32(_uint(*(*uint32)(unsafe.Pointer(i + 0)) & 0x3fffffff >> 0)) {
	case int32(_Oblit1):
		if !(i > (*_Blk)(unsafe.Pointer(b)).ins) {
			libc.X__assert_fail(tls, __ccgo_ts+4475, __ccgo_ts+5025, uint32(45), uintptr(unsafe.Pointer(&qbe.s___func__110)))
		}
		if !(int32(_uint(*(*uint32)(unsafe.Pointer(i - libc.UintptrFromInt32(1)*16 + 0))&0x3fffffff>>0)) == int32(_Oblit0)) {
			libc.X__assert_fail(tls, __ccgo_ts+5033, __ccgo_ts+5025, uint32(46), uintptr(unsafe.Pointer(&qbe.s___func__110)))
		}
		if !(*(*int32)(unsafe.Pointer(new1)) != 0) {
			qbe.x_curi = uintptr(unsafe.Pointer(&qbe.x_insb)) + uintptr(_NIns)*16
			ni = uint64((___predefined_ptrdiff_t((*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) - int64(i+libc.UintptrFromInt32(1)*16)) / 16)
			qbe.x_curi -= uintptr(ni) * 16
			x_icpy(tls, qbe, qbe.x_curi, i+uintptr(1)*16, ni)
			*(*int32)(unsafe.Pointer(new1)) = int32(1)
		}
		v3 = int32(int64(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&*(*_Ref)(unsafe.Pointer(i + 8)))) + 0))&0xfffffff8>>3)))<<libc.Int32FromInt32(3)) >> int32(3)
		goto _4
	_4:
		s_blit(tls, qbe, i-libc.UintptrFromInt32(1)*16+8, v3, fn)
		*(*uintptr)(unsafe.Pointer(pi)) = i - uintptr(1)*16
	default:
		if *(*int32)(unsafe.Pointer(new1)) != 0 {
			x_emiti(tls, qbe, *(*_Ins)(unsafe.Pointer(i)))
		}
		break
	}
}

func x_simpl(tls *libc.TLS, qbe *QBE, fn uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var b uintptr
	var _ /* i at bp+0 */ uintptr
	var _ /* new at bp+8 */ int32
	_ = b
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		*(*int32)(unsafe.Pointer(bp + 8)) = 0
		*(*uintptr)(unsafe.Pointer(bp)) = (*_Blk)(unsafe.Pointer(b)).ins + uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16
		for {
			if !(*(*uintptr)(unsafe.Pointer(bp)) != (*_Blk)(unsafe.Pointer(b)).ins) {
				break
			}
			*(*uintptr)(unsafe.Pointer(bp)) -= 16
			s_ins(tls, qbe, bp, bp+8, b, fn)
			goto _2
		_2:
		}
		if *(*int32)(unsafe.Pointer(bp + 8)) != 0 {
			(*_Blk)(unsafe.Pointer(b)).nins = uint32((___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.x_insb))+uintptr(_NIns)*16) - int64(int64(qbe.x_curi))) / 16)
			x_idup(tls, qbe, b+8, qbe.x_curi, uint64((*_Blk)(unsafe.Pointer(b)).nins))
		}
		goto _1
	_1:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
}

func x_liveon(tls *libc.TLS, qbe *QBE, v uintptr, b uintptr, s uintptr) {
	var a _uint
	var p uintptr
	var v11, v12, v13, v2, v3, v4 _Ref
	var v14, v16, v5, v7 int32
	_, _, _, _, _, _, _, _, _, _, _, _ = a, p, v11, v12, v13, v14, v16, v2, v3, v4, v5, v7
	x_bscopy(tls, qbe, v, s+120)
	p = (*_Blk)(unsafe.Pointer(s)).phi
	for {
		if !(p != 0) {
			break
		}
		v2 = (*_Phi)(unsafe.Pointer(p)).to
		v3 = v2
		v4 = _Ref{}
		v5 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0xfffffff8>>3)))
		goto _6
	_6:
		if v5 != 0 {
			v7 = -int32(1)
			goto _8
		}
		v7 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0)) & 0x7 >> 0))
		goto _8
	_8:
		if v7 == int32(_RTmp) {
			x_bsclr(tls, qbe, v, uint32(int32(_uint(*(*uint32)(unsafe.Pointer(p + 0))&0xfffffff8>>3))))
		}
		goto _1
	_1:
		p = (*_Phi)(unsafe.Pointer(p)).link
	}
	p = (*_Blk)(unsafe.Pointer(s)).phi
	for {
		if !(p != 0) {
			break
		}
		a = uint32(0)
		for {
			if !(a < (*_Phi)(unsafe.Pointer(p)).narg) {
				break
			}
			if *(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).blk + uintptr(a)*8)) == b {
				v11 = *(*_Ref)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).arg + uintptr(a)*4))
				v12 = v11
				v13 = _Ref{}
				v14 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v12)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v13)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v12)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v13)) + 0))&0xfffffff8>>3)))
				goto _15
			_15:
				if v14 != 0 {
					v16 = -int32(1)
					goto _17
				}
				v16 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0)) & 0x7 >> 0))
				goto _17
			_17:
				if v16 == int32(_RTmp) {
					x_bsset(tls, qbe, v, uint32(int32(_uint(*(*uint32)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).arg + uintptr(a)*4 + 0))&0xfffffff8>>3))))
					x_bsset(tls, qbe, b+152, uint32(int32(_uint(*(*uint32)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).arg + uintptr(a)*4 + 0))&0xfffffff8>>3))))
				}
			}
			goto _10
		_10:
			a++
		}
		goto _9
	_9:
		p = (*_Phi)(unsafe.Pointer(p)).link
	}
}

func s_bset(tls *libc.TLS, qbe *QBE, _r _Ref, b uintptr, nlv uintptr, tmp uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var v1, v2, v3 _Ref
	var v11, v4, v6 int32
	var v8 uintptr
	var v9 _uint
	_, _, _, _, _, _, _, _ = v1, v11, v2, v3, v4, v6, v8, v9
	v1 = *(*_Ref)(unsafe.Pointer(bp))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	if v6 != int32(_RTmp) {
		return
	}
	x_bsset(tls, qbe, b+152, uint32(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3))))
	v8 = b + 120
	v9 = uint32(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0)) & 0xfffffff8 >> 3)))
	if !(v9 < (*_BSet)(unsafe.Pointer(v8)).nt*uint32(_NBit)) {
		libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+5053)
	}
	v11 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v8)).t + uintptr(v9/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v9%uint32(_NBit))) != uint64(0))
	goto _12
_12:
	if !(v11 != 0) {
		*(*int32)(unsafe.Pointer(nlv + uintptr(int32((*(*_Tmp)(unsafe.Pointer(tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*192))).cls)>>libc.Int32FromInt32(1))*4))++
		x_bsset(tls, qbe, b+120, uint32(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3))))
	}
}

// C documentation
//
//	/* liveness analysis
//	 * requires rpo computation
//	 */
func x_filllive(tls *libc.TLS, qbe *QBE, f uintptr) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	var b, i, ma, v14, v37 uintptr
	var chg, k, n, v18, v20, v27, v33, v35, v40, v46, v48, v7, v9 int32
	var v15, v16, v17, v25, v26, v30, v31, v32, v4, v43, v44, v45, v5, v6 _Ref
	var v22 bool
	var v38 _uint
	var _ /* m at bp+8 */ [2]int32
	var _ /* nlv at bp+16 */ [2]int32
	var _ /* t at bp+0 */ int32
	var _ /* u at bp+24 */ [1]_BSet
	var _ /* v at bp+40 */ [1]_BSet
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b, chg, i, k, ma, n, v14, v15, v16, v17, v18, v20, v22, v25, v26, v27, v30, v31, v32, v33, v35, v37, v38, v4, v40, v43, v44, v45, v46, v48, v5, v6, v7, v9
	x_bsinit(tls, qbe, bp+24, uint32((*_Fn)(unsafe.Pointer(f)).ntmp))
	x_bsinit(tls, qbe, bp+40, uint32((*_Fn)(unsafe.Pointer(f)).ntmp))
	b = (*_Fn)(unsafe.Pointer(f)).start
	for {
		if !(b != 0) {
			break
		}
		x_bsinit(tls, qbe, b+120, uint32((*_Fn)(unsafe.Pointer(f)).ntmp))
		x_bsinit(tls, qbe, b+136, uint32((*_Fn)(unsafe.Pointer(f)).ntmp))
		x_bsinit(tls, qbe, b+152, uint32((*_Fn)(unsafe.Pointer(f)).ntmp))
		goto _1
	_1:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	chg = int32(1)
Again:
	n = int32((*_Fn)(unsafe.Pointer(f)).nblk - uint32(1))
	for {
		if !(n >= 0) {
			break
		}
		b = *(*uintptr)(unsafe.Pointer((*_Fn)(unsafe.Pointer(f)).rpo + uintptr(n)*8))
		x_bscopy(tls, qbe, bp+24, b+136)
		if (*_Blk)(unsafe.Pointer(b)).s1 != 0 {
			x_liveon(tls, qbe, bp+40, b, (*_Blk)(unsafe.Pointer(b)).s1)
			x_bsunion(tls, qbe, b+136, bp+40)
		}
		if (*_Blk)(unsafe.Pointer(b)).s2 != 0 {
			x_liveon(tls, qbe, bp+40, b, (*_Blk)(unsafe.Pointer(b)).s2)
			x_bsunion(tls, qbe, b+136, bp+40)
		}
		chg |= libc.BoolInt32(!(x_bsequal(tls, qbe, b+136, bp+24) != 0))
		libc.Xmemset(tls, bp+16, 0, uint64(8))
		*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(b + 136)).t)) |= qbe.x_T.rglob
		x_bscopy(tls, qbe, b+120, b+136)
		*(*int32)(unsafe.Pointer(bp)) = 0
		for {
			if !(x_bsiter(tls, qbe, b+120, bp) != 0) {
				break
			}
			(*(*[2]int32)(unsafe.Pointer(bp + 16)))[int32((*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(f)).tmp + uintptr(*(*int32)(unsafe.Pointer(bp)))*192))).cls)>>int32(1)]++
			goto _3
		_3:
			*(*int32)(unsafe.Pointer(bp))++
		}
		v4 = (*_Blk)(unsafe.Pointer(b)).jmp.arg
		v5 = v4
		v6 = _Ref{}
		v7 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0xfffffff8>>3)))
		goto _8
	_8:
		if v7 != 0 {
			v9 = -int32(1)
			goto _10
		}
		v9 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0)) & 0x7 >> 0))
		goto _10
	_10:
		if v9 == int32(_RCall) {
			if !(int32(x_bscount(tls, qbe, b+120)) == qbe.x_T.nrglob && *(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(b + 120)).t)) == qbe.x_T.rglob) {
				libc.X__assert_fail(tls, __ccgo_ts+5058, __ccgo_ts+5116, uint32(76), uintptr(unsafe.Pointer(&qbe.s___func__35)))
			}
			*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(b + 120)).t)) |= (*(*func(*libc.TLS, *QBE, _Ref, uintptr) _bits)(unsafe.Pointer(&struct{ uintptr }{qbe.x_T.retregs})))(tls, qbe, (*_Blk)(unsafe.Pointer(b)).jmp.arg, bp+16)
		} else {
			s_bset(tls, qbe, (*_Blk)(unsafe.Pointer(b)).jmp.arg, b, bp+16, (*_Fn)(unsafe.Pointer(f)).tmp)
		}
		k = 0
		for {
			if !(k < int32(2)) {
				break
			}
			*(*int32)(unsafe.Pointer(b + 168 + uintptr(k)*4)) = (*(*[2]int32)(unsafe.Pointer(bp + 16)))[k]
			goto _12
		_12:
			k++
		}
		i = (*_Blk)(unsafe.Pointer(b)).ins + uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16
		for {
			if !(i != (*_Blk)(unsafe.Pointer(b)).ins) {
				break
			}
			i -= 16
			v14 = i
			if v22 = int32(_uint(*(*uint32)(unsafe.Pointer(v14 + 0))&0x3fffffff>>0)) == int32(_Ocall); v22 {
				v15 = *(*_Ref)(unsafe.Pointer(i + 8 + 1*4))
				v16 = v15
				v17 = _Ref{}
				v18 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v17)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v17)) + 0))&0xfffffff8>>3)))
				goto _19
			_19:
				if v18 != 0 {
					v20 = -int32(1)
					goto _21
				}
				v20 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0)) & 0x7 >> 0))
				goto _21
			_21:
			}
			if v22 && v20 == int32(_RCall) {
				*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(b + 120)).t)) &= ^(*(*func(*libc.TLS, *QBE, _Ref, uintptr) _bits)(unsafe.Pointer(&struct{ uintptr }{qbe.x_T.retregs})))(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8 + 1*4)), bp+8)
				k = 0
				for {
					if !(k < int32(2)) {
						break
					}
					*(*int32)(unsafe.Pointer(bp + 16 + uintptr(k)*4)) -= (*(*[2]int32)(unsafe.Pointer(bp + 8)))[k]
					/* caller-save registers are used
					 * by the callee, in that sense,
					 * right in the middle of the call,
					 * they are live: */
					*(*int32)(unsafe.Pointer(bp + 16 + uintptr(k)*4)) += *(*int32)(unsafe.Pointer(uintptr(unsafe.Pointer(&qbe.x_T)) + 64 + uintptr(k)*4))
					if (*(*[2]int32)(unsafe.Pointer(bp + 16)))[k] > *(*int32)(unsafe.Pointer(b + 168 + uintptr(k)*4)) {
						*(*int32)(unsafe.Pointer(b + 168 + uintptr(k)*4)) = (*(*[2]int32)(unsafe.Pointer(bp + 16)))[k]
					}
					goto _23
				_23:
					k++
				}
				*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(b + 120)).t)) |= (*(*func(*libc.TLS, *QBE, _Ref, uintptr) _bits)(unsafe.Pointer(&struct{ uintptr }{qbe.x_T.argregs})))(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8 + 1*4)), bp+8)
				k = 0
				for {
					if !(k < int32(2)) {
						break
					}
					*(*int32)(unsafe.Pointer(bp + 16 + uintptr(k)*4)) -= *(*int32)(unsafe.Pointer(uintptr(unsafe.Pointer(&qbe.x_T)) + 64 + uintptr(k)*4))
					*(*int32)(unsafe.Pointer(bp + 16 + uintptr(k)*4)) += (*(*[2]int32)(unsafe.Pointer(bp + 8)))[k]
					goto _24
				_24:
					k++
				}
			}
			v25 = (*_Ins)(unsafe.Pointer(i)).to
			v26 = _Ref{}
			v27 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v25)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v26)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v25)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v26)) + 0))&0xfffffff8>>3)))
			goto _28
		_28:
			if !(v27 != 0) {
				v30 = (*_Ins)(unsafe.Pointer(i)).to
				v31 = v30
				v32 = _Ref{}
				v33 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v31)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v32)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v31)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v32)) + 0))&0xfffffff8>>3)))
				goto _34
			_34:
				if v33 != 0 {
					v35 = -int32(1)
					goto _36
				}
				v35 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v30)) + 0)) & 0x7 >> 0))
				goto _36
			_36:
				if !(v35 == int32(_RTmp)) {
					libc.X__assert_fail(tls, __ccgo_ts+3704, __ccgo_ts+5116, uint32(103), uintptr(unsafe.Pointer(&qbe.s___func__35)))
				}
				*(*int32)(unsafe.Pointer(bp)) = int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0)) & 0xfffffff8 >> 3))
				v37 = b + 120
				v38 = uint32(*(*int32)(unsafe.Pointer(bp)))
				if !(v38 < (*_BSet)(unsafe.Pointer(v37)).nt*uint32(_NBit)) {
					libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+5123)
				}
				v40 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v37)).t + uintptr(v38/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v38%uint32(_NBit))) != uint64(0))
				goto _41
			_41:
				if v40 != 0 {
					(*(*[2]int32)(unsafe.Pointer(bp + 16)))[int32((*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(f)).tmp + uintptr(*(*int32)(unsafe.Pointer(bp)))*192))).cls)>>int32(1)]--
				}
				x_bsset(tls, qbe, b+152, uint32(*(*int32)(unsafe.Pointer(bp))))
				x_bsclr(tls, qbe, b+120, uint32(*(*int32)(unsafe.Pointer(bp))))
			}
			k = 0
			for {
				if !(k < int32(2)) {
					break
				}
				v43 = *(*_Ref)(unsafe.Pointer(i + 8 + uintptr(k)*4))
				v44 = v43
				v45 = _Ref{}
				v46 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v44)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v45)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v44)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v45)) + 0))&0xfffffff8>>3)))
				goto _47
			_47:
				if v46 != 0 {
					v48 = -int32(1)
					goto _49
				}
				v48 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v43)) + 0)) & 0x7 >> 0))
				goto _49
			_49:
				switch v48 {
				case int32(_RMem):
					ma = (*_Fn)(unsafe.Pointer(f)).mem + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 8 + uintptr(k)*4 + 0))&0xfffffff8>>3)))*48
					s_bset(tls, qbe, (*_Mem)(unsafe.Pointer(ma)).base, b, bp+16, (*_Fn)(unsafe.Pointer(f)).tmp)
					s_bset(tls, qbe, (*_Mem)(unsafe.Pointer(ma)).index, b, bp+16, (*_Fn)(unsafe.Pointer(f)).tmp)
				default:
					s_bset(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8 + uintptr(k)*4)), b, bp+16, (*_Fn)(unsafe.Pointer(f)).tmp)
					break
				}
				goto _42
			_42:
				k++
			}
			k = 0
			for {
				if !(k < int32(2)) {
					break
				}
				if (*(*[2]int32)(unsafe.Pointer(bp + 16)))[k] > *(*int32)(unsafe.Pointer(b + 168 + uintptr(k)*4)) {
					*(*int32)(unsafe.Pointer(b + 168 + uintptr(k)*4)) = (*(*[2]int32)(unsafe.Pointer(bp + 16)))[k]
				}
				goto _50
			_50:
				k++
			}
			goto _13
		_13:
		}
		goto _2
	_2:
		n--
	}
	if chg != 0 {
		chg = 0
		goto Again
	}
	if qbe.x_debug[int32('L')] != 0 {
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+5132, 0)
		b = (*_Fn)(unsafe.Pointer(f)).start
		for {
			if !(b != 0) {
				break
			}
			libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+5155, libc.VaList(bp+64, b+180))
			x_dumpts(tls, qbe, b+120, (*_Fn)(unsafe.Pointer(f)).tmp, libc.Xstderr)
			libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+5168, 0)
			x_dumpts(tls, qbe, b+136, (*_Fn)(unsafe.Pointer(f)).tmp, libc.Xstderr)
			libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+5186, 0)
			x_dumpts(tls, qbe, b+152, (*_Fn)(unsafe.Pointer(f)).tmp, libc.Xstderr)
			libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+5204, 0)
			libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+5222, libc.VaList(bp+64, *(*int32)(unsafe.Pointer(b + 168)), *(*int32)(unsafe.Pointer(b + 168 + 1*4))))
			goto _51
		_51:
			b = (*_Blk)(unsafe.Pointer(b)).link
		}
	}
}

func s_aggreg(tls *libc.TLS, qbe *QBE, hd uintptr, b uintptr) {
	var k int32
	_ = k
	/* aggregate looping information at
	 * loop headers */
	x_bsunion(tls, qbe, hd+152, b+152)
	k = 0
	for {
		if !(k < int32(2)) {
			break
		}
		if *(*int32)(unsafe.Pointer(b + 168 + uintptr(k)*4)) > *(*int32)(unsafe.Pointer(hd + 168 + uintptr(k)*4)) {
			*(*int32)(unsafe.Pointer(hd + 168 + uintptr(k)*4)) = *(*int32)(unsafe.Pointer(b + 168 + uintptr(k)*4))
		}
		goto _1
	_1:
		k++
	}
}

func s_tmpuse(tls *libc.TLS, qbe *QBE, _r _Ref, use int32, loop int32, fn uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var m, t uintptr
	var v1, v10, v2, v3, v8, v9 _Ref
	var v11, v13, v4, v6 int32
	_, _, _, _, _, _, _, _, _, _, _, _ = m, t, v1, v10, v11, v13, v2, v3, v4, v6, v8, v9
	v1 = *(*_Ref)(unsafe.Pointer(bp))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	if v6 == int32(_RMem) {
		m = (*_Fn)(unsafe.Pointer(fn)).mem + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*48
		s_tmpuse(tls, qbe, (*_Mem)(unsafe.Pointer(m)).base, int32(1), loop, fn)
		s_tmpuse(tls, qbe, (*_Mem)(unsafe.Pointer(m)).index, int32(1), loop, fn)
	} else {
		v8 = *(*_Ref)(unsafe.Pointer(bp))
		v9 = v8
		v10 = _Ref{}
		v11 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0xfffffff8>>3)))
		goto _12
	_12:
		if v11 != 0 {
			v13 = -int32(1)
			goto _14
		}
		v13 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0)) & 0x7 >> 0))
		goto _14
	_14:
		if v13 == int32(_RTmp) && int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)) >= int32(_Tmp0) {
			t = (*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*192
			*(*_uint)(unsafe.Pointer(t + 100)) += uint32(uint32(use))
			*(*_uint)(unsafe.Pointer(t + 96)) += libc.BoolUint32(!(use != 0))
			*(*_uint)(unsafe.Pointer(t + 108)) += uint32(uint32(loop))
		}
	}
}

// C documentation
//
//	/* evaluate spill costs of temporaries,
//	 * this also fills usage information
//	 * requires rpo, preds
//	 */
func x_fillcost(tls *libc.TLS, qbe *QBE, fn uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var a _uint
	var b, i, p, t uintptr
	var n int32
	var v4 uint32
	_, _, _, _, _, _, _ = a, b, i, n, p, t, v4
	x_loopiter(tls, qbe, fn, __ccgo_fp(s_aggreg))
	if qbe.x_debug[int32('S')] != 0 {
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+5229, 0)
		b = (*_Fn)(unsafe.Pointer(fn)).start
		for {
			if !(b != 0) {
				break
			}
			a = uint32(0)
			for {
				if !(a < (*_Blk)(unsafe.Pointer(b)).npred) {
					break
				}
				if (*_Blk)(unsafe.Pointer(b)).id <= (*_Blk)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b)).pred + uintptr(a)*8)))).id {
					break
				}
				goto _2
			_2:
				a++
			}
			if a != (*_Blk)(unsafe.Pointer(b)).npred {
				libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+5251, libc.VaList(bp+8, b+180))
				libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+5258, libc.VaList(bp+8, *(*int32)(unsafe.Pointer(b + 168))))
				libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+5266, libc.VaList(bp+8, *(*int32)(unsafe.Pointer(b + 168 + 1*4))))
				x_dumpts(tls, qbe, b+152, (*_Fn)(unsafe.Pointer(fn)).tmp, libc.Xstderr)
			}
			goto _1
		_1:
			b = (*_Blk)(unsafe.Pointer(b)).link
		}
	}
	t = (*_Fn)(unsafe.Pointer(fn)).tmp
	for {
		if !((int64(int64(t))-int64((*_Fn)(unsafe.Pointer(fn)).tmp))/192 < int64((*_Fn)(unsafe.Pointer(fn)).ntmp)) {
			break
		}
		if (int64(int64(t))-int64((*_Fn)(unsafe.Pointer(fn)).tmp))/192 < int64(_Tmp0) {
			v4 = libc.Uint32FromInt32(m___INT_MAX__)*libc.Uint32FromUint32(2) + libc.Uint32FromUint32(1)
		} else {
			v4 = uint32(0)
		}
		(*_Tmp)(unsafe.Pointer(t)).cost = v4
		(*_Tmp)(unsafe.Pointer(t)).nuse = uint32(0)
		(*_Tmp)(unsafe.Pointer(t)).ndef = uint32(0)
		goto _3
	_3:
		t += 192
	}
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		p = (*_Blk)(unsafe.Pointer(b)).phi
		for {
			if !(p != 0) {
				break
			}
			t = (*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(p + 0))&0xfffffff8>>3)))*192
			s_tmpuse(tls, qbe, (*_Phi)(unsafe.Pointer(p)).to, 0, 0, fn)
			a = uint32(0)
			for {
				if !(a < (*_Phi)(unsafe.Pointer(p)).narg) {
					break
				}
				n = (*_Blk)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).blk + uintptr(a)*8)))).loop
				*(*_uint)(unsafe.Pointer(t + 108)) += uint32(uint32(n))
				s_tmpuse(tls, qbe, *(*_Ref)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).arg + uintptr(a)*4)), int32(1), n, fn)
				goto _7
			_7:
				a++
			}
			goto _6
		_6:
			p = (*_Phi)(unsafe.Pointer(p)).link
		}
		n = (*_Blk)(unsafe.Pointer(b)).loop
		i = (*_Blk)(unsafe.Pointer(b)).ins
		for {
			if !(i < (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
				break
			}
			s_tmpuse(tls, qbe, (*_Ins)(unsafe.Pointer(i)).to, 0, n, fn)
			s_tmpuse(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8)), int32(1), n, fn)
			s_tmpuse(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8 + 1*4)), int32(1), n, fn)
			goto _8
		_8:
			i += 16
		}
		s_tmpuse(tls, qbe, (*_Blk)(unsafe.Pointer(b)).jmp.arg, int32(1), n, fn)
		goto _5
	_5:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	if qbe.x_debug[int32('S')] != 0 {
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+5273, 0)
		n = int32(_Tmp0)
		for {
			if !(n < (*_Fn)(unsafe.Pointer(fn)).ntmp) {
				break
			}
			libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+5290, libc.VaList(bp+8, (*_Fn)(unsafe.Pointer(fn)).tmp+uintptr(n)*192, (*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(n)*192))).cost))
			goto _9
		_9:
			n++
		}
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+113, 0)
	}
}

func s_tcmp0(tls *libc.TLS, qbe *QBE, pa uintptr, pb uintptr) (r int32) {
	var ca, cb _uint
	var v1 int32
	_, _, _ = ca, cb, v1
	ca = (*(*_Tmp)(unsafe.Pointer(qbe.s_tmp + uintptr(*(*int32)(unsafe.Pointer(pa)))*192))).cost
	cb = (*(*_Tmp)(unsafe.Pointer(qbe.s_tmp + uintptr(*(*int32)(unsafe.Pointer(pb)))*192))).cost
	if cb < ca {
		v1 = -int32(1)
	} else {
		v1 = libc.BoolInt32(cb > ca)
	}
	return v1
}

func s_tcmp1(tls *libc.TLS, qbe *QBE, pa uintptr, pb uintptr) (r int32) {
	var c, v11, v4, v9 int32
	var v1, v6 uintptr
	var v2, v7 _uint
	_, _, _, _, _, _, _, _ = c, v1, v11, v2, v4, v6, v7, v9
	v1 = qbe.s_fst
	v2 = uint32(*(*int32)(unsafe.Pointer(pb)))
	if !(v2 < (*_BSet)(unsafe.Pointer(v1)).nt*uint32(_NBit)) {
		libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+5301)
	}
	v4 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v1)).t + uintptr(v2/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v2%uint32(_NBit))) != uint64(0))
	goto _5
_5:
	v6 = qbe.s_fst
	v7 = uint32(*(*int32)(unsafe.Pointer(pa)))
	if !(v7 < (*_BSet)(unsafe.Pointer(v6)).nt*uint32(_NBit)) {
		libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+5301)
	}
	v9 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v6)).t + uintptr(v7/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v7%uint32(_NBit))) != uint64(0))
	goto _10
_10:
	c = v4 - v9
	if c != 0 {
		v11 = c
	} else {
		v11 = s_tcmp0(tls, qbe, pa, pb)
	}
	return v11
}

func s_slot1(tls *libc.TLS, qbe *QBE, t int32) (r _Ref) {
	var s int32
	_ = s
	if !(t >= int32(_Tmp0) && libc.Bool(__ccgo_ts+5307 != 0)) {
		libc.X__assert_fail(tls, __ccgo_ts+5329, __ccgo_ts+5366, uint32(129), uintptr(unsafe.Pointer(&qbe.s___func__36)))
	}
	s = (*(*_Tmp)(unsafe.Pointer(qbe.s_tmp + uintptr(t)*192))).slot
	if s == -int32(1) {
		/* specific to NAlign == 3 */
		/* nice logic to pack stack slots
		 * on demand, there can be only
		 * one hole and slot4 points to it
		 *
		 * invariant: slot4 <= slot8
		 */
		if int32((*(*_Tmp)(unsafe.Pointer(qbe.s_tmp + uintptr(t)*192))).cls)&int32(1) != 0 {
			s = qbe.s_slot8
			if qbe.s_slot4 == qbe.s_slot8 {
				qbe.s_slot4 += int32(2)
			}
			qbe.s_slot8 += int32(2)
		} else {
			s = qbe.s_slot4
			if qbe.s_slot4 == qbe.s_slot8 {
				qbe.s_slot8 += int32(2)
				qbe.s_slot4 += int32(1)
			} else {
				qbe.s_slot4 = qbe.s_slot8
			}
		}
		s += qbe.s_locs
		(*(*_Tmp)(unsafe.Pointer(qbe.s_tmp + uintptr(t)*192))).slot = s
	}
	return _Ref{
		__ccgo0: uint32(_RSlot)&0x7<<0 | uint32(s&libc.Int32FromInt32(0x1fffffff))&0x1fffffff<<3,
	}
}

// C documentation
//
//	/* restricts b to hold at most k
//	 * temporaries, preferring those
//	 * present in f (if given), then
//	 * those with the largest spill
//	 * cost
//	 */
func s_limit(tls *libc.TLS, qbe *QBE, b uintptr, k int32, f uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var i, nt, v2 int32
	var _ /* t at bp+0 */ int32
	_, _, _ = i, nt, v2
	nt = int32(x_bscount(tls, qbe, b))
	if nt <= k {
		return
	}
	if nt > qbe.s_maxt {
		libc.Xfree(tls, qbe.s_tarr)
		qbe.s_tarr = x_emalloc(tls, qbe, uint64(uint64(nt))*uint64(4))
		qbe.s_maxt = nt
	}
	i = 0
	*(*int32)(unsafe.Pointer(bp)) = libc.Int32FromInt32(0)
	for {
		if !(x_bsiter(tls, qbe, b, bp) != 0) {
			break
		}
		x_bsclr(tls, qbe, b, uint32(*(*int32)(unsafe.Pointer(bp))))
		v2 = i
		i++
		*(*int32)(unsafe.Pointer(qbe.s_tarr + uintptr(v2)*4)) = *(*int32)(unsafe.Pointer(bp))
		goto _1
	_1:
		*(*int32)(unsafe.Pointer(bp))++
	}
	if nt > int32(1) {
		if !(f != 0) {
			qsort(tls, qbe, qbe.s_tarr, uint64(uint64(nt)), uint64(4), __ccgo_fp(s_tcmp0))
		} else {
			qbe.s_fst = f
			qsort(tls, qbe, qbe.s_tarr, uint64(uint64(nt)), uint64(4), __ccgo_fp(s_tcmp1))
		}
	}
	i = 0
	for {
		if !(i < k && i < nt) {
			break
		}
		x_bsset(tls, qbe, b, uint32(*(*int32)(unsafe.Pointer(qbe.s_tarr + uintptr(i)*4))))
		goto _3
	_3:
		i++
	}
	for {
		if !(i < nt) {
			break
		}
		s_slot1(tls, qbe, *(*int32)(unsafe.Pointer(qbe.s_tarr + uintptr(i)*4)))
		goto _4
	_4:
		i++
	}
}

// C documentation
//
//	/* spills temporaries to fit the
//	 * target limits using the same
//	 * preferences as limit(); assumes
//	 * that k1 gprs and k2 fprs are
//	 * currently in use
//	 */
func s_limit2(tls *libc.TLS, qbe *QBE, b1 uintptr, k1 int32, k2 int32, f uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* b2 at bp+0 */ [1]_BSet
	x_bsinit(tls, qbe, bp, uint32(uint32(qbe.s_ntmp))) /* todo, free those */
	x_bscopy(tls, qbe, bp, b1)
	x_bsinter(tls, qbe, b1, uintptr(unsafe.Pointer(&qbe.s_mask1)))
	x_bsinter(tls, qbe, bp, uintptr(unsafe.Pointer(&qbe.s_mask1))+1*16)
	s_limit(tls, qbe, b1, qbe.x_T.ngpr-k1, f)
	s_limit(tls, qbe, bp, qbe.x_T.nfpr-k2, f)
	x_bsunion(tls, qbe, b1, bp)
}

func s_sethint(tls *libc.TLS, qbe *QBE, u uintptr, r _bits) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* t at bp+0 */ int32
	*(*int32)(unsafe.Pointer(bp)) = int32(_Tmp0)
	for {
		if !(x_bsiter(tls, qbe, u, bp) != 0) {
			break
		}
		(*(*_Tmp)(unsafe.Pointer(qbe.s_tmp + uintptr(x_phicls(tls, qbe, *(*int32)(unsafe.Pointer(bp)), qbe.s_tmp))*192))).hint.m |= r
		goto _1
	_1:
		*(*int32)(unsafe.Pointer(bp))++
	}
}

// C documentation
//
//	/* reloads temporaries in u that are
//	 * not in v from their slots
//	 */
func s_reloads(tls *libc.TLS, qbe *QBE, u uintptr, v uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var v2 uintptr
	var v3 _uint
	var v5 int32
	var _ /* t at bp+0 */ int32
	_, _, _ = v2, v3, v5
	*(*int32)(unsafe.Pointer(bp)) = int32(_Tmp0)
	for {
		if !(x_bsiter(tls, qbe, u, bp) != 0) {
			break
		}
		v2 = v
		v3 = uint32(*(*int32)(unsafe.Pointer(bp)))
		if !(v3 < (*_BSet)(unsafe.Pointer(v2)).nt*uint32(_NBit)) {
			libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+5374)
		}
		v5 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v2)).t + uintptr(v3/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v3%uint32(_NBit))) != uint64(0))
		goto _6
	_6:
		if !(v5 != 0) {
			x_emit(tls, qbe, int32(_Oload), int32((*(*_Tmp)(unsafe.Pointer(qbe.s_tmp + uintptr(*(*int32)(unsafe.Pointer(bp)))*192))).cls), _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(*(*int32)(unsafe.Pointer(bp)))&0x1fffffff<<3,
			}, s_slot1(tls, qbe, *(*int32)(unsafe.Pointer(bp))), _Ref{})
		}
		goto _1
	_1:
		*(*int32)(unsafe.Pointer(bp))++
	}
}

func s_store2(tls *libc.TLS, qbe *QBE, _r _Ref, s int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	if s != -int32(1) {
		x_emit(tls, qbe, int32(_Ostorew)+int32((*(*_Tmp)(unsafe.Pointer(qbe.s_tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*192))).cls), 0, _Ref{}, *(*_Ref)(unsafe.Pointer(bp)), _Ref{
			__ccgo0: uint32(_RSlot)&0x7<<0 | uint32(s&libc.Int32FromInt32(0x1fffffff))&0x1fffffff<<3,
		})
	}
}

func s_regcpy(tls *libc.TLS, qbe *QBE, i uintptr) (r int32) {
	return libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Ocopy) && x_isreg(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8))) != 0)
}

func s_dopm(tls *libc.TLS, qbe *QBE, b uintptr, i uintptr, v uintptr) (r1 uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var i1, v1, v12, v6 uintptr
	var n, t, v4, v9 int32
	var r _bits
	var v2, v3 _Ref
	var v7 _uint
	var _ /* u at bp+0 */ [1]_BSet
	_, _, _, _, _, _, _, _, _, _, _, _ = i1, n, r, t, v1, v12, v2, v3, v4, v6, v7, v9
	x_bsinit(tls, qbe, bp, uint32(uint32(qbe.s_ntmp))) /* todo, free those */
	/* consecutive copies from
	 * registers need to be handled
	 * as one large instruction
	 *
	 * fixme: there is an assumption
	 * that calls are always followed
	 * by copy instructions here, this
	 * might not be true if previous
	 * passes change
	 */
	i += 16
	v1 = i
	i1 = v1
	for cond := true; cond; cond = i != (*_Blk)(unsafe.Pointer(b)).ins && s_regcpy(tls, qbe, i-uintptr(1)*16) != 0 {
		i -= 16
		t = int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0)) & 0xfffffff8 >> 3))
		v2 = (*_Ins)(unsafe.Pointer(i)).to
		v3 = _Ref{}
		v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
		goto _5
	_5:
		if !(v4 != 0) {
			v6 = v
			v7 = uint32(uint32(t))
			if !(v7 < (*_BSet)(unsafe.Pointer(v6)).nt*uint32(_NBit)) {
				libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+5382)
			}
			v9 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v6)).t + uintptr(v7/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v7%uint32(_NBit))) != uint64(0))
			goto _10
		_10:
			if v9 != 0 {
				x_bsclr(tls, qbe, v, uint32(uint32(t)))
				s_store2(tls, qbe, (*_Ins)(unsafe.Pointer(i)).to, (*(*_Tmp)(unsafe.Pointer(qbe.s_tmp + uintptr(t)*192))).slot)
			}
		}
		x_bsset(tls, qbe, v, uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 8 + 0))&0xfffffff8>>3))))
	}
	x_bscopy(tls, qbe, bp, v)
	if i != (*_Blk)(unsafe.Pointer(b)).ins && int32(_uint(*(*uint32)(unsafe.Pointer(i - libc.UintptrFromInt32(1)*16 + 0))&0x3fffffff>>0)) == int32(_Ocall) {
		*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v)).t)) &= ^(*(*func(*libc.TLS, *QBE, _Ref, uintptr) _bits)(unsafe.Pointer(&struct{ uintptr }{qbe.x_T.retregs})))(tls, qbe, *(*_Ref)(unsafe.Pointer(i - libc.UintptrFromInt32(1)*16 + 8 + 1*4)), uintptr(0))
		s_limit2(tls, qbe, v, *(*int32)(unsafe.Pointer(uintptr(unsafe.Pointer(&qbe.x_T)) + 64)), *(*int32)(unsafe.Pointer(uintptr(unsafe.Pointer(&qbe.x_T)) + 64 + 1*4)), uintptr(0))
		n = 0
		r = libc.Uint64FromInt32(0)
		for {
			if !(*(*int32)(unsafe.Pointer(qbe.x_T.rsave + uintptr(n)*4)) >= 0) {
				break
			}
			r |= libc.Uint64FromInt32(1) << *(*int32)(unsafe.Pointer(qbe.x_T.rsave + uintptr(n)*4))
			goto _11
		_11:
			n++
		}
		*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v)).t)) |= (*(*func(*libc.TLS, *QBE, _Ref, uintptr) _bits)(unsafe.Pointer(&struct{ uintptr }{qbe.x_T.argregs})))(tls, qbe, *(*_Ref)(unsafe.Pointer(i - libc.UintptrFromInt32(1)*16 + 8 + 1*4)), uintptr(0))
	} else {
		s_limit2(tls, qbe, v, 0, 0, uintptr(0))
		r = *(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v)).t))
	}
	s_sethint(tls, qbe, v, r)
	s_reloads(tls, qbe, bp, v)
	for cond := true; cond; cond = i1 != i {
		i1 -= 16
		v12 = i1
		x_emiti(tls, qbe, *(*_Ins)(unsafe.Pointer(v12)))
	}
	return i
}

func s_merge(tls *libc.TLS, qbe *QBE, u uintptr, bu uintptr, v uintptr, bv uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* t at bp+0 */ int32
	if (*_Blk)(unsafe.Pointer(bu)).loop <= (*_Blk)(unsafe.Pointer(bv)).loop {
		x_bsunion(tls, qbe, u, v)
	} else {
		*(*int32)(unsafe.Pointer(bp)) = 0
		for {
			if !(x_bsiter(tls, qbe, v, bp) != 0) {
				break
			}
			if (*(*_Tmp)(unsafe.Pointer(qbe.s_tmp + uintptr(*(*int32)(unsafe.Pointer(bp)))*192))).slot == -int32(1) {
				x_bsset(tls, qbe, u, uint32(*(*int32)(unsafe.Pointer(bp))))
			}
			goto _1
		_1:
			*(*int32)(unsafe.Pointer(bp))++
		}
	}
}

// C documentation
//
//	/* spill code insertion
//	 * requires spill costs, rpo, liveness
//	 *
//	 * Note: this will replace liveness
//	 * information (in, out) with temporaries
//	 * that must be in registers at block
//	 * borders
//	 *
//	 * Be careful with:
//	 * - Ocopy instructions to ensure register
//	 *   constraints
//	 */
func x_spill(tls *libc.TLS, qbe *QBE, fn uintptr) {
	bp1 := tls.Alloc(80)
	defer tls.Free(80)
	var b, bp, hd, i, m, p, s1, s2, v100, v120, v125, v14, v27, v3, v32, v50, v86 uintptr
	var j, k, l, v103, v107, v11, v116, v118, v123, v128, v17, v22, v24, v30, v35, v40, v46, v48, v5, v53, v60, v62, v68, v70, v75, v77, v82, v84, v89, v9, v91, v96, v98 int32
	var lvarg [2]int32
	var n, v101, v121, v126, v15, v28, v33, v51, v87 _uint
	var r _bits
	var v105, v106, v113, v114, v115, v19, v20, v21, v38, v39, v43, v44, v45, v57, v58, v59, v6, v65, v66, v67, v7, v72, v73, v74, v79, v8, v80, v81, v93, v94, v95 _Ref
	var _ /* t at bp+0 */ int32
	var _ /* u at bp+8 */ [1]_BSet
	var _ /* v at bp+24 */ [1]_BSet
	var _ /* w at bp+40 */ [1]_BSet
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b, bp, hd, i, j, k, l, lvarg, m, n, p, r, s1, s2, v100, v101, v103, v105, v106, v107, v11, v113, v114, v115, v116, v118, v120, v121, v123, v125, v126, v128, v14, v15, v17, v19, v20, v21, v22, v24, v27, v28, v3, v30, v32, v33, v35, v38, v39, v40, v43, v44, v45, v46, v48, v5, v50, v51, v53, v57, v58, v59, v6, v60, v62, v65, v66, v67, v68, v7, v70, v72, v73, v74, v75, v77, v79, v8, v80, v81, v82, v84, v86, v87, v89, v9, v91, v93, v94, v95, v96, v98
	qbe.s_tmp = (*_Fn)(unsafe.Pointer(fn)).tmp
	qbe.s_ntmp = (*_Fn)(unsafe.Pointer(fn)).ntmp
	x_bsinit(tls, qbe, bp1+8, uint32(uint32(qbe.s_ntmp)))
	x_bsinit(tls, qbe, bp1+24, uint32(uint32(qbe.s_ntmp)))
	x_bsinit(tls, qbe, bp1+40, uint32(uint32(qbe.s_ntmp)))
	x_bsinit(tls, qbe, uintptr(unsafe.Pointer(&qbe.s_mask1)), uint32(uint32(qbe.s_ntmp)))
	x_bsinit(tls, qbe, uintptr(unsafe.Pointer(&qbe.s_mask1))+1*16, uint32(uint32(qbe.s_ntmp)))
	qbe.s_locs = (*_Fn)(unsafe.Pointer(fn)).slot
	qbe.s_slot4 = 0
	qbe.s_slot8 = 0
	*(*int32)(unsafe.Pointer(bp1)) = 0
	for {
		if !(*(*int32)(unsafe.Pointer(bp1)) < qbe.s_ntmp) {
			break
		}
		k = 0
		if *(*int32)(unsafe.Pointer(bp1)) >= qbe.x_T.fpr0 && *(*int32)(unsafe.Pointer(bp1)) < qbe.x_T.fpr0+qbe.x_T.nfpr {
			k = int32(1)
		}
		if *(*int32)(unsafe.Pointer(bp1)) >= int32(_Tmp0) {
			k = int32((*(*_Tmp)(unsafe.Pointer(qbe.s_tmp + uintptr(*(*int32)(unsafe.Pointer(bp1)))*192))).cls) >> int32(1)
		}
		x_bsset(tls, qbe, uintptr(unsafe.Pointer(&qbe.s_mask1))+uintptr(k)*16, uint32(*(*int32)(unsafe.Pointer(bp1))))
		goto _1
	_1:
		*(*int32)(unsafe.Pointer(bp1))++
	}
	bp = (*_Fn)(unsafe.Pointer(fn)).rpo + uintptr((*_Fn)(unsafe.Pointer(fn)).nblk)*8
	for {
		if !(bp != (*_Fn)(unsafe.Pointer(fn)).rpo) {
			break
		}
		bp -= 8
		v3 = bp
		b = *(*uintptr)(unsafe.Pointer(v3))
		/* invariant: all blocks with bigger rpo got
		 * their in,out updated. */
		/* 1. find temporaries in registers at
		 * the end of the block (put them in v) */
		qbe.x_curi = uintptr(0)
		s1 = (*_Blk)(unsafe.Pointer(b)).s1
		s2 = (*_Blk)(unsafe.Pointer(b)).s2
		hd = uintptr(0)
		if s1 != 0 && (*_Blk)(unsafe.Pointer(s1)).id <= (*_Blk)(unsafe.Pointer(b)).id {
			hd = s1
		}
		if s2 != 0 && (*_Blk)(unsafe.Pointer(s2)).id <= (*_Blk)(unsafe.Pointer(b)).id {
			if !(hd != 0) || (*_Blk)(unsafe.Pointer(s2)).id >= (*_Blk)(unsafe.Pointer(hd)).id {
				hd = s2
			}
		}
		if hd != 0 {
			/* back-edge */
			x_bszero(tls, qbe, bp1+24)
			*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(hd + 152)).t)) |= qbe.x_T.rglob /* don't spill registers */
			k = 0
			for {
				if !(k < int32(2)) {
					break
				}
				if k == 0 {
					v5 = qbe.x_T.ngpr
				} else {
					v5 = qbe.x_T.nfpr
				}
				n = uint32(v5)
				x_bscopy(tls, qbe, bp1+8, b+136)
				x_bsinter(tls, qbe, bp1+8, uintptr(unsafe.Pointer(&qbe.s_mask1))+uintptr(k)*16)
				x_bscopy(tls, qbe, bp1+40, bp1+8)
				x_bsinter(tls, qbe, bp1+8, hd+152)
				x_bsdiff(tls, qbe, bp1+40, hd+152)
				if x_bscount(tls, qbe, bp1+8) < n {
					j = int32(x_bscount(tls, qbe, bp1+40)) /* live through */
					l = *(*int32)(unsafe.Pointer(hd + 168 + uintptr(k)*4))
					s_limit(tls, qbe, bp1+40, int32(n-uint32(l-j)), uintptr(0))
					x_bsunion(tls, qbe, bp1+8, bp1+40)
				} else {
					s_limit(tls, qbe, bp1+8, int32(int32(n)), uintptr(0))
				}
				x_bsunion(tls, qbe, bp1+24, bp1+8)
				goto _4
			_4:
				k++
			}
		} else {
			if s1 != 0 {
				/* avoid reloading temporaries
				 * in the middle of loops */
				x_bszero(tls, qbe, bp1+24)
				x_liveon(tls, qbe, bp1+40, b, s1)
				s_merge(tls, qbe, bp1+24, b, bp1+40, s1)
				if s2 != 0 {
					x_liveon(tls, qbe, bp1+8, b, s2)
					s_merge(tls, qbe, bp1+24, b, bp1+8, s2)
					x_bsinter(tls, qbe, bp1+40, bp1+8)
				}
				s_limit2(tls, qbe, bp1+24, 0, 0, bp1+40)
			} else {
				x_bscopy(tls, qbe, bp1+24, b+136)
				v6 = (*_Blk)(unsafe.Pointer(b)).jmp.arg
				v7 = v6
				v8 = _Ref{}
				v9 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0))&0xfffffff8>>3)))
				goto _10
			_10:
				if v9 != 0 {
					v11 = -int32(1)
					goto _12
				}
				v11 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0)) & 0x7 >> 0))
				goto _12
			_12:
				if v11 == int32(_RCall) {
					*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(bp1 + 24)).t)) |= (*(*func(*libc.TLS, *QBE, _Ref, uintptr) _bits)(unsafe.Pointer(&struct{ uintptr }{qbe.x_T.retregs})))(tls, qbe, (*_Blk)(unsafe.Pointer(b)).jmp.arg, uintptr(0))
				}
			}
		}
		*(*int32)(unsafe.Pointer(bp1)) = int32(_Tmp0)
		for {
			if !(x_bsiter(tls, qbe, b+136, bp1) != 0) {
				break
			}
			v14 = bp1 + 24
			v15 = uint32(*(*int32)(unsafe.Pointer(bp1)))
			if !(v15 < (*_BSet)(unsafe.Pointer(v14)).nt*uint32(_NBit)) {
				libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+5387)
			}
			v17 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v14)).t + uintptr(v15/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v15%uint32(_NBit))) != uint64(0))
			goto _18
		_18:
			if !(v17 != 0) {
				s_slot1(tls, qbe, *(*int32)(unsafe.Pointer(bp1)))
			}
			goto _13
		_13:
			*(*int32)(unsafe.Pointer(bp1))++
		}
		x_bscopy(tls, qbe, b+136, bp1+24)
		/* 2. process the block instructions */
		v19 = (*_Blk)(unsafe.Pointer(b)).jmp.arg
		v20 = v19
		v21 = _Ref{}
		v22 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v20)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v21)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v20)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v21)) + 0))&0xfffffff8>>3)))
		goto _23
	_23:
		if v22 != 0 {
			v24 = -int32(1)
			goto _25
		}
		v24 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v19)) + 0)) & 0x7 >> 0))
		goto _25
	_25:
		if v24 == int32(_RTmp) {
			*(*int32)(unsafe.Pointer(bp1)) = int32(_uint(*(*uint32)(unsafe.Pointer(b + 20 + 4 + 0)) & 0xfffffff8 >> 3))
			if !(int32((*(*_Tmp)(unsafe.Pointer(qbe.s_tmp + uintptr(*(*int32)(unsafe.Pointer(bp1)))*192))).cls)>>int32(1) == 0) {
				libc.X__assert_fail(tls, __ccgo_ts+5393, __ccgo_ts+5366, uint32(417), uintptr(unsafe.Pointer(&qbe.s___func__37)))
			}
			v27 = bp1 + 24
			v28 = uint32(*(*int32)(unsafe.Pointer(bp1)))
			if !(v28 < (*_BSet)(unsafe.Pointer(v27)).nt*uint32(_NBit)) {
				libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+5387)
			}
			v30 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v27)).t + uintptr(v28/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v28%uint32(_NBit))) != uint64(0))
			goto _31
		_31:
			lvarg[0] = v30
			x_bsset(tls, qbe, bp1+24, uint32(*(*int32)(unsafe.Pointer(bp1))))
			x_bscopy(tls, qbe, bp1+8, bp1+24)
			s_limit2(tls, qbe, bp1+24, 0, 0, libc.UintptrFromInt32(0))
			v32 = bp1 + 24
			v33 = uint32(*(*int32)(unsafe.Pointer(bp1)))
			if !(v33 < (*_BSet)(unsafe.Pointer(v32)).nt*uint32(_NBit)) {
				libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+5387)
			}
			v35 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v32)).t + uintptr(v33/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v33%uint32(_NBit))) != uint64(0))
			goto _36
		_36:
			if !(v35 != 0) {
				if !(lvarg[0] != 0) {
					x_bsclr(tls, qbe, bp1+8, uint32(*(*int32)(unsafe.Pointer(bp1))))
				}
				(*_Blk)(unsafe.Pointer(b)).jmp.arg = s_slot1(tls, qbe, *(*int32)(unsafe.Pointer(bp1)))
			}
			s_reloads(tls, qbe, bp1+8, bp1+24)
		}
		qbe.x_curi = uintptr(unsafe.Pointer(&qbe.x_insb)) + uintptr(_NIns)*16
		i = (*_Blk)(unsafe.Pointer(b)).ins + uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16
		for {
			if !(i != (*_Blk)(unsafe.Pointer(b)).ins) {
				break
			}
			i -= 16
			if s_regcpy(tls, qbe, i) != 0 {
				i = s_dopm(tls, qbe, b, i, bp1+24)
				goto _37
			}
			x_bszero(tls, qbe, bp1+40)
			v38 = (*_Ins)(unsafe.Pointer(i)).to
			v39 = _Ref{}
			v40 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v38)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v39)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v38)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v39)) + 0))&0xfffffff8>>3)))
			goto _41
		_41:
			if !(v40 != 0) {
				v43 = (*_Ins)(unsafe.Pointer(i)).to
				v44 = v43
				v45 = _Ref{}
				v46 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v44)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v45)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v44)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v45)) + 0))&0xfffffff8>>3)))
				goto _47
			_47:
				if v46 != 0 {
					v48 = -int32(1)
					goto _49
				}
				v48 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v43)) + 0)) & 0x7 >> 0))
				goto _49
			_49:
				if !(v48 == int32(_RTmp)) {
					libc.X__assert_fail(tls, __ccgo_ts+3704, __ccgo_ts+5366, uint32(438), uintptr(unsafe.Pointer(&qbe.s___func__37)))
				}
				*(*int32)(unsafe.Pointer(bp1)) = int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0)) & 0xfffffff8 >> 3))
				v50 = bp1 + 24
				v51 = uint32(*(*int32)(unsafe.Pointer(bp1)))
				if !(v51 < (*_BSet)(unsafe.Pointer(v50)).nt*uint32(_NBit)) {
					libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+5387)
				}
				v53 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v50)).t + uintptr(v51/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v51%uint32(_NBit))) != uint64(0))
				goto _54
			_54:
				if v53 != 0 {
					x_bsclr(tls, qbe, bp1+24, uint32(*(*int32)(unsafe.Pointer(bp1))))
				} else {
					/* make sure we have a reg
					 * for the result */
					if !(*(*int32)(unsafe.Pointer(bp1)) >= int32(_Tmp0) && libc.Bool(__ccgo_ts+5416 != 0)) {
						libc.X__assert_fail(tls, __ccgo_ts+5425, __ccgo_ts+5366, uint32(445), uintptr(unsafe.Pointer(&qbe.s___func__37)))
					}
					x_bsset(tls, qbe, bp1+24, uint32(*(*int32)(unsafe.Pointer(bp1))))
					x_bsset(tls, qbe, bp1+40, uint32(*(*int32)(unsafe.Pointer(bp1))))
				}
			}
			j = (*(*func(*libc.TLS, *QBE, int32) int32)(unsafe.Pointer(&struct{ uintptr }{qbe.x_T.memargs})))(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))
			n = uint32(0)
			for {
				if !(n < uint32(2)) {
					break
				}
				v57 = *(*_Ref)(unsafe.Pointer(i + 8 + uintptr(n)*4))
				v58 = v57
				v59 = _Ref{}
				v60 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v58)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v59)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v58)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v59)) + 0))&0xfffffff8>>3)))
				goto _61
			_61:
				if v60 != 0 {
					v62 = -int32(1)
					goto _63
				}
				v62 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v57)) + 0)) & 0x7 >> 0))
				goto _63
			_63:
				if v62 == int32(_RMem) {
					j--
				}
				goto _56
			_56:
				n++
			}
			n = uint32(0)
			for {
				if !(n < uint32(2)) {
					break
				}
				v65 = *(*_Ref)(unsafe.Pointer(i + 8 + uintptr(n)*4))
				v66 = v65
				v67 = _Ref{}
				v68 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v66)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v67)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v66)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v67)) + 0))&0xfffffff8>>3)))
				goto _69
			_69:
				if v68 != 0 {
					v70 = -int32(1)
					goto _71
				}
				v70 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v65)) + 0)) & 0x7 >> 0))
				goto _71
			_71:
				switch v70 {
				case int32(_RMem):
					*(*int32)(unsafe.Pointer(bp1)) = int32(_uint(*(*uint32)(unsafe.Pointer(i + 8 + uintptr(n)*4 + 0)) & 0xfffffff8 >> 3))
					m = (*_Fn)(unsafe.Pointer(fn)).mem + uintptr(*(*int32)(unsafe.Pointer(bp1)))*48
					v72 = (*_Mem)(unsafe.Pointer(m)).base
					v73 = v72
					v74 = _Ref{}
					v75 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v73)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v74)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v73)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v74)) + 0))&0xfffffff8>>3)))
					goto _76
				_76:
					if v75 != 0 {
						v77 = -int32(1)
						goto _78
					}
					v77 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v72)) + 0)) & 0x7 >> 0))
					goto _78
				_78:
					if v77 == int32(_RTmp) {
						x_bsset(tls, qbe, bp1+24, uint32(int32(_uint(*(*uint32)(unsafe.Pointer(m + 32 + 0))&0xfffffff8>>3))))
						x_bsset(tls, qbe, bp1+40, uint32(int32(_uint(*(*uint32)(unsafe.Pointer(m + 32 + 0))&0xfffffff8>>3))))
					}
					v79 = (*_Mem)(unsafe.Pointer(m)).index
					v80 = v79
					v81 = _Ref{}
					v82 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v80)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v81)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v80)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v81)) + 0))&0xfffffff8>>3)))
					goto _83
				_83:
					if v82 != 0 {
						v84 = -int32(1)
						goto _85
					}
					v84 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v79)) + 0)) & 0x7 >> 0))
					goto _85
				_85:
					if v84 == int32(_RTmp) {
						x_bsset(tls, qbe, bp1+24, uint32(int32(_uint(*(*uint32)(unsafe.Pointer(m + 36 + 0))&0xfffffff8>>3))))
						x_bsset(tls, qbe, bp1+40, uint32(int32(_uint(*(*uint32)(unsafe.Pointer(m + 36 + 0))&0xfffffff8>>3))))
					}
				case int32(_RTmp):
					*(*int32)(unsafe.Pointer(bp1)) = int32(_uint(*(*uint32)(unsafe.Pointer(i + 8 + uintptr(n)*4 + 0)) & 0xfffffff8 >> 3))
					v86 = bp1 + 24
					v87 = uint32(*(*int32)(unsafe.Pointer(bp1)))
					if !(v87 < (*_BSet)(unsafe.Pointer(v86)).nt*uint32(_NBit)) {
						libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+5387)
					}
					v89 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v86)).t + uintptr(v87/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v87%uint32(_NBit))) != uint64(0))
					goto _90
				_90:
					lvarg[n] = v89
					x_bsset(tls, qbe, bp1+24, uint32(*(*int32)(unsafe.Pointer(bp1))))
					v91 = j
					j--
					if v91 <= 0 {
						x_bsset(tls, qbe, bp1+40, uint32(*(*int32)(unsafe.Pointer(bp1))))
					}
					break
				}
				goto _64
			_64:
				n++
			}
			x_bscopy(tls, qbe, bp1+8, bp1+24)
			s_limit2(tls, qbe, bp1+24, 0, 0, bp1+40)
			n = uint32(0)
			for {
				if !(n < uint32(2)) {
					break
				}
				v93 = *(*_Ref)(unsafe.Pointer(i + 8 + uintptr(n)*4))
				v94 = v93
				v95 = _Ref{}
				v96 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v94)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v95)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v94)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v95)) + 0))&0xfffffff8>>3)))
				goto _97
			_97:
				if v96 != 0 {
					v98 = -int32(1)
					goto _99
				}
				v98 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v93)) + 0)) & 0x7 >> 0))
				goto _99
			_99:
				if v98 == int32(_RTmp) {
					*(*int32)(unsafe.Pointer(bp1)) = int32(_uint(*(*uint32)(unsafe.Pointer(i + 8 + uintptr(n)*4 + 0)) & 0xfffffff8 >> 3))
					v100 = bp1 + 24
					v101 = uint32(*(*int32)(unsafe.Pointer(bp1)))
					if !(v101 < (*_BSet)(unsafe.Pointer(v100)).nt*uint32(_NBit)) {
						libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+5387)
					}
					v103 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v100)).t + uintptr(v101/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v101%uint32(_NBit))) != uint64(0))
					goto _104
				_104:
					if !(v103 != 0) {
						/* do not reload if the
						 * argument is dead
						 */
						if !(lvarg[n] != 0) {
							x_bsclr(tls, qbe, bp1+8, uint32(*(*int32)(unsafe.Pointer(bp1))))
						}
						*(*_Ref)(unsafe.Pointer(i + 8 + uintptr(n)*4)) = s_slot1(tls, qbe, *(*int32)(unsafe.Pointer(bp1)))
					}
				}
				goto _92
			_92:
				n++
			}
			s_reloads(tls, qbe, bp1+8, bp1+24)
			v105 = (*_Ins)(unsafe.Pointer(i)).to
			v106 = _Ref{}
			v107 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v105)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v106)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v105)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v106)) + 0))&0xfffffff8>>3)))
			goto _108
		_108:
			if !(v107 != 0) {
				*(*int32)(unsafe.Pointer(bp1)) = int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0)) & 0xfffffff8 >> 3))
				s_store2(tls, qbe, (*_Ins)(unsafe.Pointer(i)).to, (*(*_Tmp)(unsafe.Pointer(qbe.s_tmp + uintptr(*(*int32)(unsafe.Pointer(bp1)))*192))).slot)
				if *(*int32)(unsafe.Pointer(bp1)) >= int32(_Tmp0) {
					/* in case i->to was a
					 * dead temporary */
					x_bsclr(tls, qbe, bp1+24, uint32(*(*int32)(unsafe.Pointer(bp1))))
				}
			}
			x_emiti(tls, qbe, *(*_Ins)(unsafe.Pointer(i)))
			r = *(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(bp1 + 24)).t)) /* Tmp0 is NBit */
			if r != 0 {
				s_sethint(tls, qbe, bp1+24, r)
			}
			goto _37
		_37:
		}
		if b == (*_Fn)(unsafe.Pointer(fn)).start {
			if !(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(bp1 + 24)).t)) == qbe.x_T.rglob|(*_Fn)(unsafe.Pointer(fn)).reg) {
				libc.X__assert_fail(tls, __ccgo_ts+5449, __ccgo_ts+5366, uint32(505), uintptr(unsafe.Pointer(&qbe.s___func__37)))
			}
		} else {
			if !(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(bp1 + 24)).t)) == qbe.x_T.rglob) {
				libc.X__assert_fail(tls, __ccgo_ts+5480, __ccgo_ts+5366, uint32(507), uintptr(unsafe.Pointer(&qbe.s___func__37)))
			}
		}
		p = (*_Blk)(unsafe.Pointer(b)).phi
		for {
			if !(p != 0) {
				break
			}
			v113 = (*_Phi)(unsafe.Pointer(p)).to
			v114 = v113
			v115 = _Ref{}
			v116 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v114)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v115)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v114)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v115)) + 0))&0xfffffff8>>3)))
			goto _117
		_117:
			if v116 != 0 {
				v118 = -int32(1)
				goto _119
			}
			v118 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v113)) + 0)) & 0x7 >> 0))
			goto _119
		_119:
			if !(v118 == int32(_RTmp)) {
				libc.X__assert_fail(tls, __ccgo_ts+4073, __ccgo_ts+5366, uint32(510), uintptr(unsafe.Pointer(&qbe.s___func__37)))
			}
			*(*int32)(unsafe.Pointer(bp1)) = int32(_uint(*(*uint32)(unsafe.Pointer(p + 0)) & 0xfffffff8 >> 3))
			v120 = bp1 + 24
			v121 = uint32(*(*int32)(unsafe.Pointer(bp1)))
			if !(v121 < (*_BSet)(unsafe.Pointer(v120)).nt*uint32(_NBit)) {
				libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+5387)
			}
			v123 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v120)).t + uintptr(v121/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v121%uint32(_NBit))) != uint64(0))
			goto _124
		_124:
			if v123 != 0 {
				x_bsclr(tls, qbe, bp1+24, uint32(*(*int32)(unsafe.Pointer(bp1))))
				s_store2(tls, qbe, (*_Phi)(unsafe.Pointer(p)).to, (*(*_Tmp)(unsafe.Pointer(qbe.s_tmp + uintptr(*(*int32)(unsafe.Pointer(bp1)))*192))).slot)
			} else {
				v125 = b + 120
				v126 = uint32(*(*int32)(unsafe.Pointer(bp1)))
				if !(v126 < (*_BSet)(unsafe.Pointer(v125)).nt*uint32(_NBit)) {
					libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+5387)
				}
				v128 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v125)).t + uintptr(v126/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v126%uint32(_NBit))) != uint64(0))
				goto _129
			_129:
				if v128 != 0 {
					/* only if the phi is live */
					(*_Phi)(unsafe.Pointer(p)).to = s_slot1(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(p + 0))&0xfffffff8>>3)))
				}
			}
			goto _111
		_111:
			p = (*_Phi)(unsafe.Pointer(p)).link
		}
		x_bscopy(tls, qbe, b+120, bp1+24)
		(*_Blk)(unsafe.Pointer(b)).nins = uint32((___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.x_insb))+uintptr(_NIns)*16) - int64(int64(qbe.x_curi))) / 16)
		x_idup(tls, qbe, b+8, qbe.x_curi, uint64((*_Blk)(unsafe.Pointer(b)).nins))
		goto _2
	_2:
	}
	/* align the locals to a 16 byte boundary */
	/* specific to NAlign == 3 */
	qbe.s_slot8 += qbe.s_slot8 & int32(3)
	*(*int32)(unsafe.Pointer(fn + 72)) += qbe.s_slot8
	if qbe.x_debug[int32('S')] != 0 {
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+5499, 0)
		b = (*_Fn)(unsafe.Pointer(fn)).start
		for {
			if !(b != 0) {
				break
			}
			libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+5522, libc.VaList(bp1+64, b+180, (*_Blk)(unsafe.Pointer(b)).loop))
			x_dumpts(tls, qbe, b+136, (*_Fn)(unsafe.Pointer(fn)).tmp, libc.Xstderr)
			goto _130
		_130:
			b = (*_Blk)(unsafe.Pointer(b)).link
		}
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+5537, 0)
		x_printfn(tls, qbe, fn, libc.Xstderr)
	}
}

type _RMap = struct {
	t [64]int32
	r [64]int32
	w [64]int32
	b [1]_BSet
	n int32
}

type _RMap1 = struct {
	t           [64]int32
	r           [64]int32
	w           [64]int32
	b           [1]_BSet
	n           int32
	__ccgo_pad5 [4]byte
}

func s_hint(tls *libc.TLS, qbe *QBE, t int32) (r uintptr) {
	return qbe.s_tmp1 + uintptr(x_phicls(tls, qbe, t, qbe.s_tmp1))*192 + 120
}

func s_sethint1(tls *libc.TLS, qbe *QBE, t int32, r int32) {
	var p uintptr
	_ = p
	p = qbe.s_tmp1 + uintptr(x_phicls(tls, qbe, t, qbe.s_tmp1))*192
	if (*_Tmp)(unsafe.Pointer(p)).hint.r == -int32(1) || (*_Tmp)(unsafe.Pointer(p)).hint.w > qbe.s_loop {
		(*_Tmp)(unsafe.Pointer(p)).hint.r = r
		(*_Tmp)(unsafe.Pointer(p)).hint.w = qbe.s_loop
		(*(*_Tmp)(unsafe.Pointer(qbe.s_tmp1 + uintptr(t)*192))).visit = -int32(1)
	}
}

func s_rcopy(tls *libc.TLS, qbe *QBE, ma uintptr, mb uintptr) {
	libc.Xmemcpy(tls, ma, mb, uint64(256))
	libc.Xmemcpy(tls, ma+256, mb+256, uint64(256))
	libc.Xmemcpy(tls, ma+512, mb+512, uint64(256))
	x_bscopy(tls, qbe, ma+768, mb+768)
	(*_RMap)(unsafe.Pointer(ma)).n = (*_RMap)(unsafe.Pointer(mb)).n
}

func s_rfind(tls *libc.TLS, qbe *QBE, m uintptr, t int32) (r int32) {
	var i int32
	_ = i
	i = 0
	for {
		if !(i < (*_RMap)(unsafe.Pointer(m)).n) {
			break
		}
		if *(*int32)(unsafe.Pointer(m + uintptr(i)*4)) == t {
			return *(*int32)(unsafe.Pointer(m + 256 + uintptr(i)*4))
		}
		goto _1
	_1:
		i++
	}
	return -int32(1)
}

func s_rref(tls *libc.TLS, qbe *QBE, m uintptr, t int32) (r1 _Ref) {
	var r, s int32
	_, _ = r, s
	r = s_rfind(tls, qbe, m, t)
	if r == -int32(1) {
		s = (*(*_Tmp)(unsafe.Pointer(qbe.s_tmp1 + uintptr(t)*192))).slot
		if !(s != -int32(1) && libc.Bool(__ccgo_ts+5557 != 0)) {
			libc.X__assert_fail(tls, __ccgo_ts+5577, __ccgo_ts+5610, uint32(79), uintptr(unsafe.Pointer(&qbe.s___func__38)))
		}
		return _Ref{
			__ccgo0: uint32(_RSlot)&0x7<<0 | uint32(s&libc.Int32FromInt32(0x1fffffff))&0x1fffffff<<3,
		}
	} else {
		return _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(uint32(r))&0x1fffffff<<3,
		}
	}
	return r1
}

func s_radd1(tls *libc.TLS, qbe *QBE, m uintptr, t int32, r int32) {
	var v10, v4 uintptr
	var v11, v5 _uint
	var v13, v7 int32
	_, _, _, _, _, _ = v10, v11, v13, v4, v5, v7
	if !((t >= int32(_Tmp0) || t == r) && libc.Bool(__ccgo_ts+5617 != 0)) {
		libc.X__assert_fail(tls, __ccgo_ts+5635, __ccgo_ts+5610, uint32(88), uintptr(unsafe.Pointer(&qbe.s___func__111)))
	}
	if !((qbe.x_T.gpr0 <= r && r < qbe.x_T.gpr0+qbe.x_T.ngpr || qbe.x_T.fpr0 <= r && r < qbe.x_T.fpr0+qbe.x_T.nfpr) && libc.Bool(__ccgo_ts+5680 != 0)) {
		libc.X__assert_fail(tls, __ccgo_ts+5697, __ccgo_ts+5610, uint32(89), uintptr(unsafe.Pointer(&qbe.s___func__111)))
	}
	v4 = m + 768
	v5 = uint32(uint32(t))
	if !(v5 < (*_BSet)(unsafe.Pointer(v4)).nt*uint32(_NBit)) {
		libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+5798)
	}
	v7 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v4)).t + uintptr(v5/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v5%uint32(_NBit))) != uint64(0))
	goto _8
_8:
	if !(!(v7 != 0) && libc.Bool(__ccgo_ts+5803 != 0)) {
		libc.X__assert_fail(tls, __ccgo_ts+5825, __ccgo_ts+5610, uint32(92), uintptr(unsafe.Pointer(&qbe.s___func__111)))
	}
	v10 = m + 768
	v11 = uint32(uint32(r))
	if !(v11 < (*_BSet)(unsafe.Pointer(v10)).nt*uint32(_NBit)) {
		libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+5798)
	}
	v13 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v10)).t + uintptr(v11/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v11%uint32(_NBit))) != uint64(0))
	goto _14
_14:
	if !(!(v13 != 0) && libc.Bool(__ccgo_ts+5868 != 0)) {
		libc.X__assert_fail(tls, __ccgo_ts+5895, __ccgo_ts+5610, uint32(93), uintptr(unsafe.Pointer(&qbe.s___func__111)))
	}
	if !((*_RMap)(unsafe.Pointer(m)).n <= qbe.x_T.ngpr+qbe.x_T.nfpr && libc.Bool(__ccgo_ts+5943 != 0)) {
		libc.X__assert_fail(tls, __ccgo_ts+5961, __ccgo_ts+5610, uint32(94), uintptr(unsafe.Pointer(&qbe.s___func__111)))
	}
	x_bsset(tls, qbe, m+768, uint32(uint32(t)))
	x_bsset(tls, qbe, m+768, uint32(uint32(r)))
	*(*int32)(unsafe.Pointer(m + uintptr((*_RMap)(unsafe.Pointer(m)).n)*4)) = t
	*(*int32)(unsafe.Pointer(m + 256 + uintptr((*_RMap)(unsafe.Pointer(m)).n)*4)) = r
	(*_RMap)(unsafe.Pointer(m)).n++
	qbe.s_regu |= libc.Uint64FromInt32(1) << r
}

func s_ralloctry(tls *libc.TLS, qbe *QBE, m uintptr, t int32, try int32) (r2 _Ref) {
	var h, r, r0, r1, v10, v16, v22, v30, v5 int32
	var regs _bits
	var v13, v19, v2, v27, v7 uintptr
	var v14, v20, v28, v3, v8 _uint
	var v18, v24 bool
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = h, r, r0, r1, regs, v10, v13, v14, v16, v18, v19, v2, v20, v22, v24, v27, v28, v3, v30, v5, v7, v8
	if t < int32(_Tmp0) {
		v2 = m + 768
		v3 = uint32(uint32(t))
		if !(v3 < (*_BSet)(unsafe.Pointer(v2)).nt*uint32(_NBit)) {
			libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+6006)
		}
		v5 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v2)).t + uintptr(v3/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v3%uint32(_NBit))) != uint64(0))
		goto _6
	_6:
		if !(v5 != 0) {
			libc.X__assert_fail(tls, __ccgo_ts+6016, __ccgo_ts+5610, uint32(110), uintptr(unsafe.Pointer(&qbe.s___func__112)))
		}
		return _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(uint32(t))&0x1fffffff<<3,
		}
	}
	v7 = m + 768
	v8 = uint32(uint32(t))
	if !(v8 < (*_BSet)(unsafe.Pointer(v7)).nt*uint32(_NBit)) {
		libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+6006)
	}
	v10 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v7)).t + uintptr(v8/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v8%uint32(_NBit))) != uint64(0))
	goto _11
_11:
	if v10 != 0 {
		r = s_rfind(tls, qbe, m, t)
		if !(r != -int32(1)) {
			libc.X__assert_fail(tls, __ccgo_ts+6031, __ccgo_ts+5610, uint32(115), uintptr(unsafe.Pointer(&qbe.s___func__112)))
		}
		return _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(uint32(r))&0x1fffffff<<3,
		}
	}
	r = (*(*_Tmp)(unsafe.Pointer(qbe.s_tmp1 + uintptr(t)*192))).visit
	if v18 = r == -int32(1); !v18 {
		v13 = m + 768
		v14 = uint32(uint32(r))
		if !(v14 < (*_BSet)(unsafe.Pointer(v13)).nt*uint32(_NBit)) {
			libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+6006)
		}
		v16 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v13)).t + uintptr(v14/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v14%uint32(_NBit))) != uint64(0))
		goto _17
	_17:
	}
	if v18 || v16 != 0 {
		r = *(*int32)(unsafe.Pointer(s_hint(tls, qbe, t)))
	}
	if v24 = r == -int32(1); !v24 {
		v19 = m + 768
		v20 = uint32(uint32(r))
		if !(v20 < (*_BSet)(unsafe.Pointer(v19)).nt*uint32(_NBit)) {
			libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+6006)
		}
		v22 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v19)).t + uintptr(v20/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v20%uint32(_NBit))) != uint64(0))
		goto _23
	_23:
	}
	if v24 || v22 != 0 {
		if try != 0 {
			return _Ref{}
		}
		regs = (*(*_Tmp)(unsafe.Pointer(qbe.s_tmp1 + uintptr(x_phicls(tls, qbe, t, qbe.s_tmp1))*192))).hint.m
		regs |= *(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(m + 768)).t))
		if int32((*(*_Tmp)(unsafe.Pointer(qbe.s_tmp1 + uintptr(t)*192))).cls)>>int32(1) == 0 {
			r0 = qbe.x_T.gpr0
			r1 = r0 + qbe.x_T.ngpr
		} else {
			r0 = qbe.x_T.fpr0
			r1 = r0 + qbe.x_T.nfpr
		}
		r = r0
		for {
			if !(r < r1) {
				break
			}
			if !(regs&(libc.Uint64FromInt32(1)<<r) != 0) {
				goto Found
			}
			goto _25
		_25:
			r++
		}
		r = r0
		for {
			if !(r < r1) {
				break
			}
			v27 = m + 768
			v28 = uint32(uint32(r))
			if !(v28 < (*_BSet)(unsafe.Pointer(v27)).nt*uint32(_NBit)) {
				libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+6006)
			}
			v30 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v27)).t + uintptr(v28/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v28%uint32(_NBit))) != uint64(0))
			goto _31
		_31:
			if !(v30 != 0) {
				goto Found
			}
			goto _26
		_26:
			r++
		}
		x_die_(tls, qbe, __ccgo_ts+5610, __ccgo_ts+6039, 0)
	}
Found:
	s_radd1(tls, qbe, m, t, r)
	s_sethint1(tls, qbe, t, r)
	(*(*_Tmp)(unsafe.Pointer(qbe.s_tmp1 + uintptr(t)*192))).visit = r
	h = *(*int32)(unsafe.Pointer(s_hint(tls, qbe, t)))
	if h != -int32(1) && h != r {
		*(*int32)(unsafe.Pointer(m + 512 + uintptr(h)*4)) = t
	}
	return _Ref{
		__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(uint32(r))&0x1fffffff<<3,
	}
}

func s_ralloc(tls *libc.TLS, qbe *QBE, m uintptr, t int32) (r _Ref) {
	return s_ralloctry(tls, qbe, m, t, 0)
}

func s_rfree(tls *libc.TLS, qbe *QBE, m uintptr, t int32) (r1 int32) {
	var i, r, v5 int32
	var v2 uintptr
	var v3 _uint
	_, _, _, _, _ = i, r, v2, v3, v5
	if !(t >= int32(_Tmp0) || !(libc.Uint64FromInt32(1)<<t&qbe.x_T.rglob != 0)) {
		libc.X__assert_fail(tls, __ccgo_ts+6052, __ccgo_ts+5610, uint32(162), uintptr(unsafe.Pointer(&qbe.s___func__113)))
	}
	v2 = m + 768
	v3 = uint32(uint32(t))
	if !(v3 < (*_BSet)(unsafe.Pointer(v2)).nt*uint32(_NBit)) {
		libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+6085)
	}
	v5 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v2)).t + uintptr(v3/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v3%uint32(_NBit))) != uint64(0))
	goto _6
_6:
	if !(v5 != 0) {
		return -int32(1)
	}
	i = 0
	for {
		if !(*(*int32)(unsafe.Pointer(m + uintptr(i)*4)) != t) {
			break
		}
		if !(i+int32(1) < (*_RMap)(unsafe.Pointer(m)).n) {
			libc.X__assert_fail(tls, __ccgo_ts+6091, __ccgo_ts+5610, uint32(166), uintptr(unsafe.Pointer(&qbe.s___func__113)))
		}
		goto _7
	_7:
		i++
	}
	r = *(*int32)(unsafe.Pointer(m + 256 + uintptr(i)*4))
	x_bsclr(tls, qbe, m+768, uint32(uint32(t)))
	x_bsclr(tls, qbe, m+768, uint32(uint32(r)))
	(*_RMap)(unsafe.Pointer(m)).n--
	libc.Xmemmove(tls, m+uintptr(i)*4, m+uintptr(i+int32(1))*4, uint64((*_RMap)(unsafe.Pointer(m)).n-i)*uint64(4))
	libc.Xmemmove(tls, m+256+uintptr(i)*4, m+256+uintptr(i+int32(1))*4, uint64((*_RMap)(unsafe.Pointer(m)).n-i)*uint64(4))
	if !(t >= int32(_Tmp0) || t == r) {
		libc.X__assert_fail(tls, __ccgo_ts+6102, __ccgo_ts+5610, uint32(173), uintptr(unsafe.Pointer(&qbe.s___func__113)))
	}
	return r
}

func s_mdump(tls *libc.TLS, qbe *QBE, m uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var i int32
	_ = i
	i = 0
	for {
		if !(i < (*_RMap)(unsafe.Pointer(m)).n) {
			break
		}
		if *(*int32)(unsafe.Pointer(m + uintptr(i)*4)) >= int32(_Tmp0) {
			libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+6122, libc.VaList(bp+8, qbe.s_tmp1+uintptr(*(*int32)(unsafe.Pointer(m + uintptr(i)*4)))*192, *(*int32)(unsafe.Pointer(m + 256 + uintptr(i)*4))))
		}
		goto _1
	_1:
		i++
	}
	libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+113, 0)
}

func s_pmadd(tls *libc.TLS, qbe *QBE, src _Ref, dst _Ref, k int32) {
	if qbe.s_npm == int32(_Tmp0) {
		x_die_(tls, qbe, __ccgo_ts+5610, __ccgo_ts+6133, 0)
	}
	qbe.s_pm[qbe.s_npm].src = src
	qbe.s_pm[qbe.s_npm].dst = dst
	qbe.s_pm[qbe.s_npm].cls = k
	qbe.s_npm++
}

type _PMStat = int32

const _ToMove = 0

const _Moving = 1

const _Moved = 2

func s_pmrec(tls *libc.TLS, qbe *QBE, status uintptr, i int32, k uintptr) (r int32) {
	var c, j, v11, v3, v9 int32
	var v1, v2, v7, v8 _Ref
	_, _, _, _, _, _, _, _, _ = c, j, v1, v11, v2, v3, v7, v8, v9
	/* note, this routine might emit
	 * too many large instructions
	 */
	v1 = qbe.s_pm[i].src
	v2 = qbe.s_pm[i].dst
	v3 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)))
	goto _4
_4:
	if v3 != 0 {
		*(*_PMStat)(unsafe.Pointer(status + uintptr(i)*4)) = int32(_Moved)
		return -int32(1)
	}
	if !(qbe.s_pm[i].cls>>int32(1) == *(*int32)(unsafe.Pointer(k))>>int32(1)) {
		libc.X__assert_fail(tls, __ccgo_ts+6171, __ccgo_ts+5610, uint32(215), uintptr(unsafe.Pointer(&qbe.s___func__114)))
	}
	*(*int32)(unsafe.Pointer(k)) |= qbe.s_pm[i].cls
	j = 0
	for {
		if !(j < qbe.s_npm) {
			break
		}
		v7 = qbe.s_pm[j].dst
		v8 = qbe.s_pm[i].src
		v9 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0))&0xfffffff8>>3)))
		goto _10
	_10:
		if v9 != 0 {
			break
		}
		goto _6
	_6:
		j++
	}
	if j == qbe.s_npm {
		v11 = int32(_Moved)
	} else {
		v11 = *(*_PMStat)(unsafe.Pointer(status + uintptr(j)*4))
	}
	switch v11 {
	case int32(_Moving):
		c = j /* start of cycle */
		x_emit(tls, qbe, int32(_Oswap), *(*int32)(unsafe.Pointer(k)), _Ref{}, qbe.s_pm[i].src, qbe.s_pm[i].dst)
	case int32(_ToMove):
		*(*_PMStat)(unsafe.Pointer(status + uintptr(i)*4)) = int32(_Moving)
		c = s_pmrec(tls, qbe, status, j, k)
		if c == i {
			c = -int32(1) /* end of cycle */
			break
		}
		if c != -int32(1) {
			x_emit(tls, qbe, int32(_Oswap), *(*int32)(unsafe.Pointer(k)), _Ref{}, qbe.s_pm[i].src, qbe.s_pm[i].dst)
			break
		}
		/* fall through */
		fallthrough
	case int32(_Moved):
		c = -int32(1)
		x_emit(tls, qbe, int32(_Ocopy), qbe.s_pm[i].cls, qbe.s_pm[i].dst, qbe.s_pm[i].src, _Ref{})
	default:
		x_die_(tls, qbe, __ccgo_ts+5610, __ccgo_ts+4061, 0)
	}
	*(*_PMStat)(unsafe.Pointer(status + uintptr(i)*4)) = int32(_Moved)
	return c
}

func s_pmgen(tls *libc.TLS, qbe *QBE) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var i int32
	var status uintptr
	_, _ = i, status
	status = x_alloc(tls, qbe, uint64(uint64(qbe.s_npm))*uint64(4))
	if !(!(qbe.s_npm != 0) || *(*_PMStat)(unsafe.Pointer(status + uintptr(qbe.s_npm-int32(1))*4)) == int32(_ToMove)) {
		libc.X__assert_fail(tls, __ccgo_ts+6201, __ccgo_ts+5610, uint32(256), uintptr(unsafe.Pointer(&qbe.s___func__39)))
	}
	i = 0
	for {
		if !(i < qbe.s_npm) {
			break
		}
		if *(*_PMStat)(unsafe.Pointer(status + uintptr(i)*4)) == int32(_ToMove) {
			*(*[1]int32)(unsafe.Pointer(bp)) = [1]int32{
				0: qbe.s_pm[i].cls,
			}
			s_pmrec(tls, qbe, status, i, bp)
		}
		goto _2
	_2:
		i++
	}
}

func s_move(tls *libc.TLS, qbe *QBE, r int32, _to _Ref, m uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _to
	var n, r1, t, v1, v14, v17, v4, v9 int32
	var v15, v16, v2, v3 _Ref
	var v6 uintptr
	var v7 _uint
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = n, r1, t, v1, v14, v15, v16, v17, v2, v3, v4, v6, v7, v9
	v2 = *(*_Ref)(unsafe.Pointer(bp))
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v1 = -int32(1)
	} else {
		v1 = s_rfree(tls, qbe, m, int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))
	}
	r1 = v1
	v6 = m + 768
	v7 = uint32(uint32(r))
	if !(v7 < (*_BSet)(unsafe.Pointer(v6)).nt*uint32(_NBit)) {
		libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+6233)
	}
	v9 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v6)).t + uintptr(v7/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v7%uint32(_NBit))) != uint64(0))
	goto _10
_10:
	if v9 != 0 {
		/* r is used and not by to */
		if !(r1 != r) {
			libc.X__assert_fail(tls, __ccgo_ts+6238, __ccgo_ts+5610, uint32(270), uintptr(unsafe.Pointer(&qbe.s___func__212)))
		}
		n = 0
		for {
			if !(*(*int32)(unsafe.Pointer(m + 256 + uintptr(n)*4)) != r) {
				break
			}
			if !(n+int32(1) < (*_RMap)(unsafe.Pointer(m)).n) {
				libc.X__assert_fail(tls, __ccgo_ts+6246, __ccgo_ts+5610, uint32(272), uintptr(unsafe.Pointer(&qbe.s___func__212)))
			}
			goto _12
		_12:
			n++
		}
		t = *(*int32)(unsafe.Pointer(m + uintptr(n)*4))
		s_rfree(tls, qbe, m, t)
		x_bsset(tls, qbe, m+768, uint32(uint32(r)))
		s_ralloc(tls, qbe, m, t)
		x_bsclr(tls, qbe, m+768, uint32(uint32(r)))
	}
	v15 = *(*_Ref)(unsafe.Pointer(bp))
	v16 = _Ref{}
	v17 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0xfffffff8>>3)))
	goto _18
_18:
	if v17 != 0 {
		v14 = r
	} else {
		v14 = int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0)) & 0xfffffff8 >> 3))
	}
	t = v14
	s_radd1(tls, qbe, m, t, r)
}

func s_regcpy1(tls *libc.TLS, qbe *QBE, i uintptr) (r int32) {
	return libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Ocopy) && x_isreg(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8))) != 0)
}

func s_dopm1(tls *libc.TLS, qbe *QBE, b uintptr, i uintptr, m uintptr) (r2 uintptr) {
	bp := tls.Alloc(800)
	defer tls.Free(800)
	var def _bits
	var i1, ip, v1 uintptr
	var n, r, r1, s, t, v8 int32
	var v6, v7 _Ref
	var _ /* m0 at bp+0 */ _RMap
	_, _, _, _, _, _, _, _, _, _, _, _ = def, i1, ip, n, r, r1, s, t, v1, v6, v7, v8
	*(*_RMap)(unsafe.Pointer(bp)) = *(*_RMap)(unsafe.Pointer(m)) /* okay since we don't use m0.b */
	(*_BSet)(unsafe.Pointer(bp + 768)).t = uintptr(0)
	i += 16
	v1 = i
	i1 = v1
	for cond := true; cond; cond = i != (*_Blk)(unsafe.Pointer(b)).ins && s_regcpy1(tls, qbe, i-uintptr(1)*16) != 0 {
		i -= 16
		s_move(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(i + 8 + 0))&0xfffffff8>>3)), (*_Ins)(unsafe.Pointer(i)).to, m)
	}
	if !((*(*_RMap)(unsafe.Pointer(bp))).n <= (*_RMap)(unsafe.Pointer(m)).n) {
		libc.X__assert_fail(tls, __ccgo_ts+6257, __ccgo_ts+5610, uint32(304), uintptr(unsafe.Pointer(&qbe.s___func__115)))
	}
	if i != (*_Blk)(unsafe.Pointer(b)).ins && int32(_uint(*(*uint32)(unsafe.Pointer(i - libc.UintptrFromInt32(1)*16 + 0))&0x3fffffff>>0)) == int32(_Ocall) {
		def = (*(*func(*libc.TLS, *QBE, _Ref, uintptr) _bits)(unsafe.Pointer(&struct{ uintptr }{qbe.x_T.retregs})))(tls, qbe, *(*_Ref)(unsafe.Pointer(i - libc.UintptrFromInt32(1)*16 + 8 + 1*4)), uintptr(0)) | qbe.x_T.rglob
		r = 0
		for {
			if !(*(*int32)(unsafe.Pointer(qbe.x_T.rsave + uintptr(r)*4)) >= 0) {
				break
			}
			if !(libc.Uint64FromInt32(1)<<*(*int32)(unsafe.Pointer(qbe.x_T.rsave + uintptr(r)*4))&def != 0) {
				s_move(tls, qbe, *(*int32)(unsafe.Pointer(qbe.x_T.rsave + uintptr(r)*4)), _Ref{}, m)
			}
			goto _3
		_3:
			r++
		}
	}
	qbe.s_npm = 0
	n = libc.Int32FromInt32(0)
	for {
		if !(n < (*_RMap)(unsafe.Pointer(m)).n) {
			break
		}
		t = *(*int32)(unsafe.Pointer(m + uintptr(n)*4))
		s = (*(*_Tmp)(unsafe.Pointer(qbe.s_tmp1 + uintptr(t)*192))).slot
		r1 = *(*int32)(unsafe.Pointer(m + 256 + uintptr(n)*4))
		r = s_rfind(tls, qbe, bp, t)
		if r != -int32(1) {
			s_pmadd(tls, qbe, _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(uint32(r1))&0x1fffffff<<3,
			}, _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(uint32(r))&0x1fffffff<<3,
			}, int32((*(*_Tmp)(unsafe.Pointer(qbe.s_tmp1 + uintptr(t)*192))).cls))
		} else {
			if s != -int32(1) {
				s_pmadd(tls, qbe, _Ref{
					__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(uint32(r1))&0x1fffffff<<3,
				}, _Ref{
					__ccgo0: uint32(_RSlot)&0x7<<0 | uint32(s&libc.Int32FromInt32(0x1fffffff))&0x1fffffff<<3,
				}, int32((*(*_Tmp)(unsafe.Pointer(qbe.s_tmp1 + uintptr(t)*192))).cls))
			}
		}
		goto _4
	_4:
		n++
	}
	ip = i
	for {
		if !(ip < i1) {
			break
		}
		v6 = (*_Ins)(unsafe.Pointer(ip)).to
		v7 = _Ref{}
		v8 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0xfffffff8>>3)))
		goto _9
	_9:
		if !(v8 != 0) {
			s_rfree(tls, qbe, m, int32(_uint(*(*uint32)(unsafe.Pointer(ip + 4 + 0))&0xfffffff8>>3)))
		}
		r = int32(_uint(*(*uint32)(unsafe.Pointer(ip + 8 + 0)) & 0xfffffff8 >> 3))
		if s_rfind(tls, qbe, m, r) == -int32(1) {
			s_radd1(tls, qbe, m, r, r)
		}
		goto _5
	_5:
		ip += 16
	}
	s_pmgen(tls, qbe)
	return i
}

func s_prio1(tls *libc.TLS, qbe *QBE, _r1 _Ref, r2 _Ref) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r1
	/* trivial heuristic to begin with,
	 * later we can use the distance to
	 * the definition instruction
	 */
	_ = r2
	return libc.BoolInt32(*(*int32)(unsafe.Pointer(s_hint(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3))))) != -int32(1))
}

func s_insert(tls *libc.TLS, qbe *QBE, r uintptr, rs uintptr, p int32) {
	var i, v1, v2 int32
	_, _, _ = i, v1, v2
	v1 = p
	i = v1
	*(*uintptr)(unsafe.Pointer(rs + uintptr(v1)*8)) = r
	for {
		v2 = i
		i--
		if !(v2 > 0 && s_prio1(tls, qbe, *(*_Ref)(unsafe.Pointer(r)), *(*_Ref)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(rs + uintptr(i)*8))))) != 0) {
			break
		}
		*(*uintptr)(unsafe.Pointer(rs + uintptr(i+int32(1))*8)) = *(*uintptr)(unsafe.Pointer(rs + uintptr(i)*8))
		*(*uintptr)(unsafe.Pointer(rs + uintptr(i)*8)) = r
	}
}

func s_doblk(tls *libc.TLS, qbe *QBE, b uintptr, cur uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var i, i1, m, v64, v72, v9 uintptr
	var nr, r, rf, rt, t, x, v14, v16, v20, v26, v28, v35, v37, v4, v42, v44, v46, v50, v52, v54, v55, v59, v6, v62, v67, v69, v75, v80 int32
	var rs _bits
	var v1, v11, v12, v13, v18, v19, v2, v23, v24, v25, v3, v32, v33, v34, v39, v40, v41, v47, v48, v49, v57, v58, v78, v79 _Ref
	var v61, v63, v70 bool
	var v65, v73 _uint
	var _ /* ra at bp+0 */ [4]uintptr
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = i, i1, m, nr, r, rf, rs, rt, t, x, v1, v11, v12, v13, v14, v16, v18, v19, v2, v20, v23, v24, v25, v26, v28, v3, v32, v33, v34, v35, v37, v39, v4, v40, v41, v42, v44, v46, v47, v48, v49, v50, v52, v54, v55, v57, v58, v59, v6, v61, v62, v63, v64, v65, v67, v69, v70, v72, v73, v75, v78, v79, v80, v9
	v1 = (*_Blk)(unsafe.Pointer(b)).jmp.arg
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	if v6 == int32(_RTmp) {
		(*_Blk)(unsafe.Pointer(b)).jmp.arg = s_ralloc(tls, qbe, cur, int32(_uint(*(*uint32)(unsafe.Pointer(b + 20 + 4 + 0))&0xfffffff8>>3)))
	}
	qbe.x_curi = uintptr(unsafe.Pointer(&qbe.x_insb)) + uintptr(_NIns)*16
	i1 = (*_Blk)(unsafe.Pointer(b)).ins + uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16
	for {
		if !(i1 != (*_Blk)(unsafe.Pointer(b)).ins) {
			break
		}
		i1 -= 16
		v9 = i1
		x_emiti(tls, qbe, *(*_Ins)(unsafe.Pointer(v9)))
		i = qbe.x_curi
		rf = -int32(1)
		switch int32(_uint(*(*uint32)(unsafe.Pointer(i + 0)) & 0x3fffffff >> 0)) {
		case int32(_Ocall):
			rs = (*(*func(*libc.TLS, *QBE, _Ref, uintptr) _bits)(unsafe.Pointer(&struct{ uintptr }{qbe.x_T.argregs})))(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8 + 1*4)), uintptr(0)) | qbe.x_T.rglob
			r = 0
			for {
				if !(*(*int32)(unsafe.Pointer(qbe.x_T.rsave + uintptr(r)*4)) >= 0) {
					break
				}
				if !(libc.Uint64FromInt32(1)<<*(*int32)(unsafe.Pointer(qbe.x_T.rsave + uintptr(r)*4))&rs != 0) {
					s_rfree(tls, qbe, cur, *(*int32)(unsafe.Pointer(qbe.x_T.rsave + uintptr(r)*4)))
				}
				goto _10
			_10:
				r++
			}
		case int32(_Ocopy):
			if s_regcpy1(tls, qbe, i) != 0 {
				qbe.x_curi += 16
				i1 = s_dopm1(tls, qbe, b, i1, cur)
				qbe.s_stmov = _uint(int64(qbe.s_stmov) + (int64(i+libc.UintptrFromInt32(1)*16)-int64(int64(qbe.x_curi)))/16)
				goto _8
			}
			if x_isreg(tls, qbe, (*_Ins)(unsafe.Pointer(i)).to) != 0 {
				v11 = *(*_Ref)(unsafe.Pointer(i + 8))
				v12 = v11
				v13 = _Ref{}
				v14 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v12)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v13)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v12)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v13)) + 0))&0xfffffff8>>3)))
				goto _15
			_15:
				if v14 != 0 {
					v16 = -int32(1)
					goto _17
				}
				v16 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0)) & 0x7 >> 0))
				goto _17
			_17:
				if v16 == int32(_RTmp) {
					s_sethint1(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(i + 8 + 0))&0xfffffff8>>3)), int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3)))
				}
			}
			/* fall through */
			fallthrough
		default:
			v18 = (*_Ins)(unsafe.Pointer(i)).to
			v19 = _Ref{}
			v20 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v18)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v19)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v18)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v19)) + 0))&0xfffffff8>>3)))
			goto _21
		_21:
			if !(v20 != 0) {
				v23 = (*_Ins)(unsafe.Pointer(i)).to
				v24 = v23
				v25 = _Ref{}
				v26 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v24)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v25)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v24)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v25)) + 0))&0xfffffff8>>3)))
				goto _27
			_27:
				if v26 != 0 {
					v28 = -int32(1)
					goto _29
				}
				v28 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v23)) + 0)) & 0x7 >> 0))
				goto _29
			_29:
				if !(v28 == int32(_RTmp)) {
					libc.X__assert_fail(tls, __ccgo_ts+3704, __ccgo_ts+5610, uint32(391), uintptr(unsafe.Pointer(&qbe.s___func__310)))
				}
				r = int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0)) & 0xfffffff8 >> 3))
				if r < int32(_Tmp0) && libc.Uint64FromInt32(1)<<r&qbe.x_T.rglob != 0 {
					break
				}
				rf = s_rfree(tls, qbe, cur, r)
				if rf == -int32(1) {
					if !!(x_isreg(tls, qbe, (*_Ins)(unsafe.Pointer(i)).to) != 0) {
						libc.X__assert_fail(tls, __ccgo_ts+6270, __ccgo_ts+5610, uint32(397), uintptr(unsafe.Pointer(&qbe.s___func__310)))
					}
					qbe.x_curi += 16
					goto _8
				}
				(*_Ins)(unsafe.Pointer(i)).to = _Ref{
					__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(uint32(rf))&0x1fffffff<<3,
				}
			}
			break
		}
		x = 0
		nr = libc.Int32FromInt32(0)
		for {
			if !(x < int32(2)) {
				break
			}
			v32 = *(*_Ref)(unsafe.Pointer(i + 8 + uintptr(x)*4))
			v33 = v32
			v34 = _Ref{}
			v35 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v33)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v34)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v33)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v34)) + 0))&0xfffffff8>>3)))
			goto _36
		_36:
			if v35 != 0 {
				v37 = -int32(1)
				goto _38
			}
			v37 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v32)) + 0)) & 0x7 >> 0))
			goto _38
		_38:
			switch v37 {
			case int32(_RMem):
				m = qbe.s_mem + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 8 + uintptr(x)*4 + 0))&0xfffffff8>>3)))*48
				v39 = (*_Mem)(unsafe.Pointer(m)).base
				v40 = v39
				v41 = _Ref{}
				v42 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v40)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v41)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v40)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v41)) + 0))&0xfffffff8>>3)))
				goto _43
			_43:
				if v42 != 0 {
					v44 = -int32(1)
					goto _45
				}
				v44 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v39)) + 0)) & 0x7 >> 0))
				goto _45
			_45:
				if v44 == int32(_RTmp) {
					v46 = nr
					nr++
					s_insert(tls, qbe, m+32, bp, v46)
				}
				v47 = (*_Mem)(unsafe.Pointer(m)).index
				v48 = v47
				v49 = _Ref{}
				v50 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v48)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v49)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v48)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v49)) + 0))&0xfffffff8>>3)))
				goto _51
			_51:
				if v50 != 0 {
					v52 = -int32(1)
					goto _53
				}
				v52 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v47)) + 0)) & 0x7 >> 0))
				goto _53
			_53:
				if v52 == int32(_RTmp) {
					v54 = nr
					nr++
					s_insert(tls, qbe, m+36, bp, v54)
				}
			case int32(_RTmp):
				v55 = nr
				nr++
				s_insert(tls, qbe, i+8+uintptr(x)*4, bp, v55)
				break
			}
			goto _31
		_31:
			x++
		}
		r = 0
		for {
			if !(r < nr) {
				break
			}
			*(*_Ref)(unsafe.Pointer((*(*[4]uintptr)(unsafe.Pointer(bp)))[r])) = s_ralloc(tls, qbe, cur, int32(_uint(*(*uint32)(unsafe.Pointer((*(*[4]uintptr)(unsafe.Pointer(bp)))[r] + 0))&0xfffffff8>>3)))
			goto _56
		_56:
			r++
		}
		if v61 = int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Ocopy); v61 {
			v57 = (*_Ins)(unsafe.Pointer(i)).to
			v58 = *(*_Ref)(unsafe.Pointer(i + 8))
			v59 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v57)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v58)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v57)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v58)) + 0))&0xfffffff8>>3)))
			goto _60
		_60:
		}
		if v61 && v59 != 0 {
			qbe.x_curi += 16
		}
		/* try to change the register of a hinted
		 * temporary if rf is available */
		if v63 = rf != -int32(1); v63 {
			v62 = *(*int32)(unsafe.Pointer(cur + 512 + uintptr(rf)*4))
			t = v62
		}
		if v63 && v62 != 0 {
			v64 = cur + 768
			v65 = uint32(uint32(rf))
			if !(v65 < (*_BSet)(unsafe.Pointer(v64)).nt*uint32(_NBit)) {
				libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+6284)
			}
			v67 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v64)).t + uintptr(v65/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v65%uint32(_NBit))) != uint64(0))
			goto _68
		_68:
			if v70 = !(v67 != 0) && *(*int32)(unsafe.Pointer(s_hint(tls, qbe, t))) == rf; v70 {
				v69 = s_rfree(tls, qbe, cur, t)
				rt = v69
			}
			if v70 && v69 != -int32(1) {
				(*(*_Tmp)(unsafe.Pointer(qbe.s_tmp1 + uintptr(t)*192))).visit = -int32(1)
				s_ralloc(tls, qbe, cur, t)
				v72 = cur + 768
				v73 = uint32(uint32(rf))
				if !(v73 < (*_BSet)(unsafe.Pointer(v72)).nt*uint32(_NBit)) {
					libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+6284)
				}
				v75 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v72)).t + uintptr(v73/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v73%uint32(_NBit))) != uint64(0))
				goto _76
			_76:
				if !(v75 != 0) {
					libc.X__assert_fail(tls, __ccgo_ts+6290, __ccgo_ts+5610, uint32(430), uintptr(unsafe.Pointer(&qbe.s___func__310)))
				}
				x_emit(tls, qbe, int32(_Ocopy), int32((*(*_Tmp)(unsafe.Pointer(qbe.s_tmp1 + uintptr(t)*192))).cls), _Ref{
					__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(uint32(rt))&0x1fffffff<<3,
				}, _Ref{
					__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(uint32(rf))&0x1fffffff<<3,
				}, _Ref{})
				qbe.s_stmov += uint32(1)
				*(*int32)(unsafe.Pointer(cur + 512 + uintptr(rf)*4)) = 0
				r = 0
				for {
					if !(r < nr) {
						break
					}
					v78 = *(*_Ref)(unsafe.Pointer((*(*[4]uintptr)(unsafe.Pointer(bp)))[r]))
					v79 = _Ref{
						__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(uint32(rt))&0x1fffffff<<3,
					}
					v80 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v78)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v79)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v78)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v79)) + 0))&0xfffffff8>>3)))
					goto _81
				_81:
					if v80 != 0 {
						*(*_Ref)(unsafe.Pointer((*(*[4]uintptr)(unsafe.Pointer(bp)))[r])) = _Ref{
							__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(uint32(rf))&0x1fffffff<<3,
						}
					}
					goto _77
				_77:
					r++
				}
				/* one could iterate this logic with
				 * the newly freed rt, but in this case
				 * the above loop must be changed */
			}
		}
		goto _8
	_8:
	}
	(*_Blk)(unsafe.Pointer(b)).nins = uint32((___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.x_insb))+uintptr(_NIns)*16) - int64(int64(qbe.x_curi))) / 16)
	x_idup(tls, qbe, b+8, qbe.x_curi, uint64((*_Blk)(unsafe.Pointer(b)).nins))
}

// C documentation
//
//	/* qsort() comparison function to peel
//	 * loop nests from inside out */
func s_carve(tls *libc.TLS, qbe *QBE, a uintptr, b uintptr) (r int32) {
	var ba, bb uintptr
	var v1, v2 int32
	_, _, _, _ = ba, bb, v1, v2
	/* todo, evaluate if this order is really
	 * better than the simple postorder */
	ba = *(*uintptr)(unsafe.Pointer(a))
	bb = *(*uintptr)(unsafe.Pointer(b))
	if (*_Blk)(unsafe.Pointer(ba)).loop == (*_Blk)(unsafe.Pointer(bb)).loop {
		if (*_Blk)(unsafe.Pointer(ba)).id > (*_Blk)(unsafe.Pointer(bb)).id {
			v1 = -int32(1)
		} else {
			v1 = libc.BoolInt32((*_Blk)(unsafe.Pointer(ba)).id < (*_Blk)(unsafe.Pointer(bb)).id)
		}
		return v1
	}
	if (*_Blk)(unsafe.Pointer(ba)).loop > (*_Blk)(unsafe.Pointer(bb)).loop {
		v2 = -int32(1)
	} else {
		v2 = +libc.Int32FromInt32(1)
	}
	return v2
}

// C documentation
//
//	/* comparison function to order temporaries
//	 * for allocation at the end of blocks */
func s_prio2(tls *libc.TLS, qbe *QBE, t1 int32, t2 int32) (r int32) {
	var v1, v2 int32
	_, _ = v1, v2
	if (*(*_Tmp)(unsafe.Pointer(qbe.s_tmp1 + uintptr(t1)*192))).visit^(*(*_Tmp)(unsafe.Pointer(qbe.s_tmp1 + uintptr(t2)*192))).visit < 0 { /* != signs */
		if (*(*_Tmp)(unsafe.Pointer(qbe.s_tmp1 + uintptr(t1)*192))).visit != -int32(1) {
			v1 = +libc.Int32FromInt32(1)
		} else {
			v1 = -int32(1)
		}
		return v1
	}
	if *(*int32)(unsafe.Pointer(s_hint(tls, qbe, t1)))^*(*int32)(unsafe.Pointer(s_hint(tls, qbe, t2))) < 0 {
		if *(*int32)(unsafe.Pointer(s_hint(tls, qbe, t1))) != -int32(1) {
			v2 = +libc.Int32FromInt32(1)
		} else {
			v2 = -int32(1)
		}
		return v2
	}
	return int32((*(*_Tmp)(unsafe.Pointer(qbe.s_tmp1 + uintptr(t1)*192))).cost - (*(*_Tmp)(unsafe.Pointer(qbe.s_tmp1 + uintptr(t2)*192))).cost)
}

// C documentation
//
//	/* register allocation
//	 * depends on rpo, phi, cost, (and obviously spill)
//	 */
func x_rega(tls *libc.TLS, qbe *QBE, fn uintptr) {
	bp1 := tls.Alloc(1904)
	defer tls.Free(1904)
	var b, b1, beg, blist, blk, bp, end, i, m, p, ps, s, v5, v55, v64 uintptr
	var j, x, v11, v13, v17, v18, v26, v28, v3, v35, v37, v39, v45, v47, v49, v52, v58, v70, v72, v77, v79, v85, v87, v94, v96 int32
	var n, u, v56 _uint
	var v10, v23, v24, v25, v32, v33, v34, v42, v43, v44, v67, v68, v69, v74, v75, v76, v8, v82, v83, v84, v9, v91, v92, v93 _Ref
	var v40, v60, v81 bool
	var _ /* cur at bp+288 */ _RMap
	var _ /* dst at bp+1876 */ _Ref
	var _ /* old at bp+1080 */ _RMap
	var _ /* r at bp+28 */ int32
	var _ /* rl at bp+32 */ [64]int32
	var _ /* src at bp+1872 */ _Ref
	var _ /* t at bp+24 */ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b, b1, beg, blist, blk, bp, end, i, j, m, n, p, ps, s, u, x, v10, v11, v13, v17, v18, v23, v24, v25, v26, v28, v3, v32, v33, v34, v35, v37, v39, v40, v42, v43, v44, v45, v47, v49, v5, v52, v55, v56, v58, v60, v64, v67, v68, v69, v70, v72, v74, v75, v76, v77, v79, v8, v81, v82, v83, v84, v85, v87, v9, v91, v92, v93, v94, v96
	/* 1. setup */
	qbe.s_stmov = uint32(0)
	qbe.s_stblk = uint32(0)
	qbe.s_regu = uint64(0)
	qbe.s_tmp1 = (*_Fn)(unsafe.Pointer(fn)).tmp
	qbe.s_mem = (*_Fn)(unsafe.Pointer(fn)).mem
	blk = x_alloc(tls, qbe, uint64((*_Fn)(unsafe.Pointer(fn)).nblk)*uint64(8))
	end = x_alloc(tls, qbe, uint64((*_Fn)(unsafe.Pointer(fn)).nblk)*uint64(792))
	beg = x_alloc(tls, qbe, uint64((*_Fn)(unsafe.Pointer(fn)).nblk)*uint64(792))
	n = uint32(0)
	for {
		if !(n < (*_Fn)(unsafe.Pointer(fn)).nblk) {
			break
		}
		x_bsinit(tls, qbe, end+uintptr(n)*792+768, uint32((*_Fn)(unsafe.Pointer(fn)).ntmp))
		x_bsinit(tls, qbe, beg+uintptr(n)*792+768, uint32((*_Fn)(unsafe.Pointer(fn)).ntmp))
		goto _1
	_1:
		n++
	}
	x_bsinit(tls, qbe, bp1+288+768, uint32((*_Fn)(unsafe.Pointer(fn)).ntmp))
	x_bsinit(tls, qbe, bp1+1080+768, uint32((*_Fn)(unsafe.Pointer(fn)).ntmp))
	qbe.s_loop = int32(m___INT_MAX__)
	*(*int32)(unsafe.Pointer(bp1 + 24)) = 0
	for {
		if !(*(*int32)(unsafe.Pointer(bp1 + 24)) < (*_Fn)(unsafe.Pointer(fn)).ntmp) {
			break
		}
		if *(*int32)(unsafe.Pointer(bp1 + 24)) < int32(_Tmp0) {
			v3 = *(*int32)(unsafe.Pointer(bp1 + 24))
		} else {
			v3 = -int32(1)
		}
		(*(*_Tmp)(unsafe.Pointer(qbe.s_tmp1 + uintptr(*(*int32)(unsafe.Pointer(bp1 + 24)))*192))).hint.r = v3
		(*(*_Tmp)(unsafe.Pointer(qbe.s_tmp1 + uintptr(*(*int32)(unsafe.Pointer(bp1 + 24)))*192))).hint.w = qbe.s_loop
		(*(*_Tmp)(unsafe.Pointer(qbe.s_tmp1 + uintptr(*(*int32)(unsafe.Pointer(bp1 + 24)))*192))).visit = -int32(1)
		goto _2
	_2:
		*(*int32)(unsafe.Pointer(bp1 + 24))++
	}
	bp = blk
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		v5 = bp
		bp += 8
		*(*uintptr)(unsafe.Pointer(v5)) = b
		goto _4
	_4:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	qsort(tls, qbe, blk, uint64((*_Fn)(unsafe.Pointer(fn)).nblk), uint64(8), __ccgo_fp(s_carve))
	b = (*_Fn)(unsafe.Pointer(fn)).start
	i = (*_Blk)(unsafe.Pointer(b)).ins
	for {
		if !(i < (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
			break
		}
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) != int32(_Ocopy) || !(x_isreg(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8))) != 0) {
			break
		} else {
			v8 = (*_Ins)(unsafe.Pointer(i)).to
			v9 = v8
			v10 = _Ref{}
			v11 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0xfffffff8>>3)))
			goto _12
		_12:
			if v11 != 0 {
				v13 = -int32(1)
				goto _14
			}
			v13 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0)) & 0x7 >> 0))
			goto _14
		_14:
			if !(v13 == int32(_RTmp)) {
				libc.X__assert_fail(tls, __ccgo_ts+3704, __ccgo_ts+5610, uint32(517), uintptr(unsafe.Pointer(&qbe.s___func__311)))
			}
			s_sethint1(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3)), int32(_uint(*(*uint32)(unsafe.Pointer(i + 8 + 0))&0xfffffff8>>3)))
		}
		goto _6
	_6:
		i += 16
	}
	/* 2. assign registers */
	bp = blk
	for {
		if !(bp < blk+uintptr((*_Fn)(unsafe.Pointer(fn)).nblk)*8) {
			break
		}
		b = *(*uintptr)(unsafe.Pointer(bp))
		n = (*_Blk)(unsafe.Pointer(b)).id
		qbe.s_loop = (*_Blk)(unsafe.Pointer(b)).loop
		(*(*_RMap)(unsafe.Pointer(bp1 + 288))).n = 0
		x_bszero(tls, qbe, bp1+288+768)
		libc.Xmemset(tls, bp1+288+512, 0, uint64(256))
		x = 0
		*(*int32)(unsafe.Pointer(bp1 + 24)) = int32(_Tmp0)
		for {
			if !(x_bsiter(tls, qbe, b+136, bp1+24) != 0) {
				break
			}
			v17 = x
			x++
			j = v17
			(*(*[64]int32)(unsafe.Pointer(bp1 + 32)))[j] = *(*int32)(unsafe.Pointer(bp1 + 24))
			for {
				v18 = j
				j--
				if !(v18 > 0 && s_prio2(tls, qbe, *(*int32)(unsafe.Pointer(bp1 + 24)), (*(*[64]int32)(unsafe.Pointer(bp1 + 32)))[j]) > 0) {
					break
				}
				(*(*[64]int32)(unsafe.Pointer(bp1 + 32)))[j+int32(1)] = (*(*[64]int32)(unsafe.Pointer(bp1 + 32)))[j]
				(*(*[64]int32)(unsafe.Pointer(bp1 + 32)))[j] = *(*int32)(unsafe.Pointer(bp1 + 24))
			}
			goto _16
		_16:
			*(*int32)(unsafe.Pointer(bp1 + 24))++
		}
		*(*int32)(unsafe.Pointer(bp1 + 28)) = 0
		for {
			if !(x_bsiter(tls, qbe, b+136, bp1+28) != 0 && *(*int32)(unsafe.Pointer(bp1 + 28)) < int32(_Tmp0)) {
				break
			}
			s_radd1(tls, qbe, bp1+288, *(*int32)(unsafe.Pointer(bp1 + 28)), *(*int32)(unsafe.Pointer(bp1 + 28)))
			goto _19
		_19:
			*(*int32)(unsafe.Pointer(bp1 + 28))++
		}
		j = 0
		for {
			if !(j < x) {
				break
			}
			s_ralloctry(tls, qbe, bp1+288, (*(*[64]int32)(unsafe.Pointer(bp1 + 32)))[j], int32(1))
			goto _20
		_20:
			j++
		}
		j = 0
		for {
			if !(j < x) {
				break
			}
			s_ralloc(tls, qbe, bp1+288, (*(*[64]int32)(unsafe.Pointer(bp1 + 32)))[j])
			goto _21
		_21:
			j++
		}
		s_rcopy(tls, qbe, end+uintptr(n)*792, bp1+288)
		s_doblk(tls, qbe, b, bp1+288)
		x_bscopy(tls, qbe, b+120, bp1+288+768)
		p = (*_Blk)(unsafe.Pointer(b)).phi
		for {
			if !(p != 0) {
				break
			}
			v23 = (*_Phi)(unsafe.Pointer(p)).to
			v24 = v23
			v25 = _Ref{}
			v26 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v24)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v25)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v24)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v25)) + 0))&0xfffffff8>>3)))
			goto _27
		_27:
			if v26 != 0 {
				v28 = -int32(1)
				goto _29
			}
			v28 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v23)) + 0)) & 0x7 >> 0))
			goto _29
		_29:
			if v28 == int32(_RTmp) {
				x_bsclr(tls, qbe, b+120, uint32(int32(_uint(*(*uint32)(unsafe.Pointer(p + 0))&0xfffffff8>>3))))
			}
			goto _22
		_22:
			p = (*_Phi)(unsafe.Pointer(p)).link
		}
		s_rcopy(tls, qbe, beg+uintptr(n)*792, bp1+288)
		goto _15
	_15:
		bp += 8
	}
	/* 3. emit copies shared by multiple edges
	 * to the same block */
	s = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(s != 0) {
			break
		}
		if (*_Blk)(unsafe.Pointer(s)).npred <= uint32(1) {
			goto _30
		}
		m = beg + uintptr((*_Blk)(unsafe.Pointer(s)).id)*792
		/* rl maps a register that is live at the
		 * beginning of s to the one used in all
		 * predecessors (if any, -1 otherwise) */
		libc.Xmemset(tls, bp1+32, 0, uint64(256))
		/* to find the register of a phi in a
		 * predecessor, we have to find the
		 * corresponding argument */
		p = (*_Blk)(unsafe.Pointer(s)).phi
		for {
			if !(p != 0) {
				break
			}
			v32 = (*_Phi)(unsafe.Pointer(p)).to
			v33 = v32
			v34 = _Ref{}
			v35 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v33)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v34)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v33)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v34)) + 0))&0xfffffff8>>3)))
			goto _36
		_36:
			if v35 != 0 {
				v37 = -int32(1)
				goto _38
			}
			v37 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v32)) + 0)) & 0x7 >> 0))
			goto _38
		_38:
			if v40 = v37 != int32(_RTmp); !v40 {
				v39 = s_rfind(tls, qbe, m, int32(_uint(*(*uint32)(unsafe.Pointer(p + 0))&0xfffffff8>>3)))
				*(*int32)(unsafe.Pointer(bp1 + 28)) = v39
			}
			if v40 || v39 == -int32(1) {
				goto _31
			}
			u = uint32(0)
			for {
				if !(u < (*_Phi)(unsafe.Pointer(p)).narg) {
					break
				}
				b = *(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).blk + uintptr(u)*8))
				*(*_Ref)(unsafe.Pointer(bp1 + 1872)) = *(*_Ref)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).arg + uintptr(u)*4))
				v42 = *(*_Ref)(unsafe.Pointer(bp1 + 1872))
				v43 = v42
				v44 = _Ref{}
				v45 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v43)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v44)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v43)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v44)) + 0))&0xfffffff8>>3)))
				goto _46
			_46:
				if v45 != 0 {
					v47 = -int32(1)
					goto _48
				}
				v47 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v42)) + 0)) & 0x7 >> 0))
				goto _48
			_48:
				if v47 != int32(_RTmp) {
					goto _41
				}
				x = s_rfind(tls, qbe, end+uintptr((*_Blk)(unsafe.Pointer(b)).id)*792, int32(_uint(*(*uint32)(unsafe.Pointer(bp1 + 1872 + 0))&0xfffffff8>>3)))
				if x == -int32(1) { /* spilled */
					goto _41
				}
				if !((*(*[64]int32)(unsafe.Pointer(bp1 + 32)))[*(*int32)(unsafe.Pointer(bp1 + 28))] != 0) || (*(*[64]int32)(unsafe.Pointer(bp1 + 32)))[*(*int32)(unsafe.Pointer(bp1 + 28))] == x {
					v49 = x
				} else {
					v49 = -int32(1)
				}
				(*(*[64]int32)(unsafe.Pointer(bp1 + 32)))[*(*int32)(unsafe.Pointer(bp1 + 28))] = v49
				goto _41
			_41:
				u++
			}
			if (*(*[64]int32)(unsafe.Pointer(bp1 + 32)))[*(*int32)(unsafe.Pointer(bp1 + 28))] == 0 {
				(*(*[64]int32)(unsafe.Pointer(bp1 + 32)))[*(*int32)(unsafe.Pointer(bp1 + 28))] = -int32(1)
			}
			goto _31
		_31:
			p = (*_Phi)(unsafe.Pointer(p)).link
		}
		/* process non-phis temporaries */
		j = 0
		for {
			if !(j < (*_RMap)(unsafe.Pointer(m)).n) {
				break
			}
			*(*int32)(unsafe.Pointer(bp1 + 24)) = *(*int32)(unsafe.Pointer(m + uintptr(j)*4))
			*(*int32)(unsafe.Pointer(bp1 + 28)) = *(*int32)(unsafe.Pointer(m + 256 + uintptr(j)*4))
			if (*(*[64]int32)(unsafe.Pointer(bp1 + 32)))[*(*int32)(unsafe.Pointer(bp1 + 28))] != 0 || *(*int32)(unsafe.Pointer(bp1 + 24)) < int32(_Tmp0) {
				goto _50
			}
			bp = (*_Blk)(unsafe.Pointer(s)).pred
			for {
				if !(bp < (*_Blk)(unsafe.Pointer(s)).pred+uintptr((*_Blk)(unsafe.Pointer(s)).npred)*8) {
					break
				}
				x = s_rfind(tls, qbe, end+uintptr((*_Blk)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).id)*792, *(*int32)(unsafe.Pointer(bp1 + 24)))
				if x == -int32(1) { /* spilled */
					goto _51
				}
				if !((*(*[64]int32)(unsafe.Pointer(bp1 + 32)))[*(*int32)(unsafe.Pointer(bp1 + 28))] != 0) || (*(*[64]int32)(unsafe.Pointer(bp1 + 32)))[*(*int32)(unsafe.Pointer(bp1 + 28))] == x {
					v52 = x
				} else {
					v52 = -int32(1)
				}
				(*(*[64]int32)(unsafe.Pointer(bp1 + 32)))[*(*int32)(unsafe.Pointer(bp1 + 28))] = v52
				goto _51
			_51:
				bp += 8
			}
			if (*(*[64]int32)(unsafe.Pointer(bp1 + 32)))[*(*int32)(unsafe.Pointer(bp1 + 28))] == 0 {
				(*(*[64]int32)(unsafe.Pointer(bp1 + 32)))[*(*int32)(unsafe.Pointer(bp1 + 28))] = -int32(1)
			}
			goto _50
		_50:
			j++
		}
		qbe.s_npm = 0
		j = 0
		for {
			if !(j < (*_RMap)(unsafe.Pointer(m)).n) {
				break
			}
			*(*int32)(unsafe.Pointer(bp1 + 24)) = *(*int32)(unsafe.Pointer(m + uintptr(j)*4))
			*(*int32)(unsafe.Pointer(bp1 + 28)) = *(*int32)(unsafe.Pointer(m + 256 + uintptr(j)*4))
			x = (*(*[64]int32)(unsafe.Pointer(bp1 + 32)))[*(*int32)(unsafe.Pointer(bp1 + 28))]
			if !(x != 0 || *(*int32)(unsafe.Pointer(bp1 + 24)) < int32(_Tmp0)) {
				libc.X__assert_fail(tls, __ccgo_ts+6308, __ccgo_ts+5610, uint32(606), uintptr(unsafe.Pointer(&qbe.s___func__311)))
			}
			if v60 = x > 0; v60 {
				v55 = m + 768
				v56 = uint32(uint32(x))
				if !(v56 < (*_BSet)(unsafe.Pointer(v55)).nt*uint32(_NBit)) {
					libc.X__assert_fail(tls, __ccgo_ts+2312, __ccgo_ts+2332, uint32(499), __ccgo_ts+6327)
				}
				v58 = libc.BoolInt32(*(*_bits)(unsafe.Pointer((*_BSet)(unsafe.Pointer(v55)).t + uintptr(v56/uint32(_NBit))*8))&(libc.Uint64FromInt32(1)<<(v56%uint32(_NBit))) != uint64(0))
				goto _59
			_59:
			}
			if v60 && !(v58 != 0) {
				s_pmadd(tls, qbe, _Ref{
					__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(uint32(x))&0x1fffffff<<3,
				}, _Ref{
					__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(*(*int32)(unsafe.Pointer(bp1 + 28)))&0x1fffffff<<3,
				}, int32((*(*_Tmp)(unsafe.Pointer(qbe.s_tmp1 + uintptr(*(*int32)(unsafe.Pointer(bp1 + 24)))*192))).cls))
				*(*int32)(unsafe.Pointer(m + 256 + uintptr(j)*4)) = x
				x_bsset(tls, qbe, m+768, uint32(uint32(x)))
			}
			goto _53
		_53:
			j++
		}
		qbe.x_curi = uintptr(unsafe.Pointer(&qbe.x_insb)) + uintptr(_NIns)*16
		s_pmgen(tls, qbe)
		j = int32((___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.x_insb))+uintptr(_NIns)*16) - int64(int64(qbe.x_curi))) / 16)
		if j == 0 {
			goto _30
		}
		qbe.s_stmov += uint32(uint32(j))
		*(*_uint)(unsafe.Pointer(s + 16)) += uint32(uint32(j))
		i = x_alloc(tls, qbe, uint64((*_Blk)(unsafe.Pointer(s)).nins)*uint64(16))
		x_icpy(tls, qbe, x_icpy(tls, qbe, i, qbe.x_curi, uint64(uint64(j))), (*_Blk)(unsafe.Pointer(s)).ins, uint64((*_Blk)(unsafe.Pointer(s)).nins-uint32(uint32(j))))
		(*_Blk)(unsafe.Pointer(s)).ins = i
		goto _30
	_30:
		s = (*_Blk)(unsafe.Pointer(s)).link
	}
	if qbe.x_debug[int32('R')] != 0 {
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+6332, 0)
		n = uint32(0)
		for {
			if !(n < (*_Fn)(unsafe.Pointer(fn)).nblk) {
				break
			}
			b = *(*uintptr)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).rpo + uintptr(n)*8))
			libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+6355, libc.VaList(bp1+1888, b+180))
			s_mdump(tls, qbe, beg+uintptr(n)*792)
			libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+6366, 0)
			s_mdump(tls, qbe, end+uintptr(n)*792)
			goto _61
		_61:
			n++
		}
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+113, 0)
	}
	/* 4. emit remaining copies in new blocks */
	blist = uintptr(0)
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		*(*[3]uintptr)(unsafe.Pointer(bp1)) = [3]uintptr{
			0: b + 32,
			1: b + 40,
		}
		ps = bp1
		for {
			v64 = *(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(ps))))
			s = v64
			if !(v64 != 0) {
				break
			}
			qbe.s_npm = 0
			p = (*_Blk)(unsafe.Pointer(s)).phi
			for {
				if !(p != 0) {
					break
				}
				*(*_Ref)(unsafe.Pointer(bp1 + 1876)) = (*_Phi)(unsafe.Pointer(p)).to
				v67 = *(*_Ref)(unsafe.Pointer(bp1 + 1876))
				v68 = v67
				v69 = _Ref{}
				v70 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v68)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v69)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v68)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v69)) + 0))&0xfffffff8>>3)))
				goto _71
			_71:
				if v70 != 0 {
					v72 = -int32(1)
					goto _73
				}
				v72 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v67)) + 0)) & 0x7 >> 0))
				goto _73
			_73:
				if v81 = v72 == int32(_RSlot); !v81 {
					v74 = *(*_Ref)(unsafe.Pointer(bp1 + 1876))
					v75 = v74
					v76 = _Ref{}
					v77 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v75)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v76)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v75)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v76)) + 0))&0xfffffff8>>3)))
					goto _78
				_78:
					if v77 != 0 {
						v79 = -int32(1)
						goto _80
					}
					v79 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v74)) + 0)) & 0x7 >> 0))
					goto _80
				_80:
				}
				if !(v81 || v79 == int32(_RTmp)) {
					libc.X__assert_fail(tls, __ccgo_ts+6382, __ccgo_ts+5610, uint32(645), uintptr(unsafe.Pointer(&qbe.s___func__311)))
				}
				v82 = *(*_Ref)(unsafe.Pointer(bp1 + 1876))
				v83 = v82
				v84 = _Ref{}
				v85 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v83)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v84)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v83)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v84)) + 0))&0xfffffff8>>3)))
				goto _86
			_86:
				if v85 != 0 {
					v87 = -int32(1)
					goto _88
				}
				v87 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v82)) + 0)) & 0x7 >> 0))
				goto _88
			_88:
				if v87 == int32(_RTmp) {
					*(*int32)(unsafe.Pointer(bp1 + 28)) = s_rfind(tls, qbe, beg+uintptr((*_Blk)(unsafe.Pointer(s)).id)*792, int32(_uint(*(*uint32)(unsafe.Pointer(bp1 + 1876 + 0))&0xfffffff8>>3)))
					if *(*int32)(unsafe.Pointer(bp1 + 28)) == -int32(1) {
						goto _65
					}
					*(*_Ref)(unsafe.Pointer(bp1 + 1876)) = _Ref{
						__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(*(*int32)(unsafe.Pointer(bp1 + 28)))&0x1fffffff<<3,
					}
				}
				u = uint32(0)
				for {
					if !(*(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).blk + uintptr(u)*8)) != b) {
						break
					}
					if !(u+uint32(1) < (*_Phi)(unsafe.Pointer(p)).narg) {
						libc.X__assert_fail(tls, __ccgo_ts+6420, __ccgo_ts+5610, uint32(653), uintptr(unsafe.Pointer(&qbe.s___func__311)))
					}
					goto _89
				_89:
					u++
				}
				*(*_Ref)(unsafe.Pointer(bp1 + 1872)) = *(*_Ref)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).arg + uintptr(u)*4))
				v91 = *(*_Ref)(unsafe.Pointer(bp1 + 1872))
				v92 = v91
				v93 = _Ref{}
				v94 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v92)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v93)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v92)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v93)) + 0))&0xfffffff8>>3)))
				goto _95
			_95:
				if v94 != 0 {
					v96 = -int32(1)
					goto _97
				}
				v96 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v91)) + 0)) & 0x7 >> 0))
				goto _97
			_97:
				if v96 == int32(_RTmp) {
					*(*_Ref)(unsafe.Pointer(bp1 + 1872)) = s_rref(tls, qbe, end+uintptr((*_Blk)(unsafe.Pointer(b)).id)*792, int32(_uint(*(*uint32)(unsafe.Pointer(bp1 + 1872 + 0))&0xfffffff8>>3)))
				}
				s_pmadd(tls, qbe, *(*_Ref)(unsafe.Pointer(bp1 + 1872)), *(*_Ref)(unsafe.Pointer(bp1 + 1876)), (*_Phi)(unsafe.Pointer(p)).cls)
				goto _65
			_65:
				p = (*_Phi)(unsafe.Pointer(p)).link
			}
			*(*int32)(unsafe.Pointer(bp1 + 24)) = int32(_Tmp0)
			for {
				if !(x_bsiter(tls, qbe, s+120, bp1+24) != 0) {
					break
				}
				*(*_Ref)(unsafe.Pointer(bp1 + 1872)) = s_rref(tls, qbe, end+uintptr((*_Blk)(unsafe.Pointer(b)).id)*792, *(*int32)(unsafe.Pointer(bp1 + 24)))
				*(*_Ref)(unsafe.Pointer(bp1 + 1876)) = s_rref(tls, qbe, beg+uintptr((*_Blk)(unsafe.Pointer(s)).id)*792, *(*int32)(unsafe.Pointer(bp1 + 24)))
				s_pmadd(tls, qbe, *(*_Ref)(unsafe.Pointer(bp1 + 1872)), *(*_Ref)(unsafe.Pointer(bp1 + 1876)), int32((*(*_Tmp)(unsafe.Pointer(qbe.s_tmp1 + uintptr(*(*int32)(unsafe.Pointer(bp1 + 24)))*192))).cls))
				goto _98
			_98:
				*(*int32)(unsafe.Pointer(bp1 + 24))++
			}
			qbe.x_curi = uintptr(unsafe.Pointer(&qbe.x_insb)) + uintptr(_NIns)*16
			s_pmgen(tls, qbe)
			if qbe.x_curi == uintptr(unsafe.Pointer(&qbe.x_insb))+uintptr(_NIns)*16 {
				goto _63
			}
			b1 = x_newblk(tls, qbe)
			(*_Blk)(unsafe.Pointer(b1)).loop = ((*_Blk)(unsafe.Pointer(b)).loop + (*_Blk)(unsafe.Pointer(s)).loop) / int32(2)
			(*_Blk)(unsafe.Pointer(b1)).link = blist
			blist = b1
			(*_Fn)(unsafe.Pointer(fn)).nblk++
			x_strf(tls, qbe, b1+180, __ccgo_ts+6434, libc.VaList(bp1+1888, b+180, s+180))
			(*_Blk)(unsafe.Pointer(b1)).nins = uint32((___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.x_insb))+uintptr(_NIns)*16) - int64(int64(qbe.x_curi))) / 16)
			qbe.s_stmov += (*_Blk)(unsafe.Pointer(b1)).nins
			qbe.s_stblk += uint32(1)
			x_idup(tls, qbe, b1+8, qbe.x_curi, uint64((*_Blk)(unsafe.Pointer(b1)).nins))
			(*_Blk)(unsafe.Pointer(b1)).jmp.type1 = int16(_Jjmp)
			(*_Blk)(unsafe.Pointer(b1)).s1 = s
			*(*uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(ps)))) = b1
			goto _63
		_63:
			ps += 8
		}
		if !((*_Blk)(unsafe.Pointer(b)).link != 0) {
			(*_Blk)(unsafe.Pointer(b)).link = blist
			break
		}
		goto _62
	_62:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		(*_Blk)(unsafe.Pointer(b)).phi = uintptr(0)
		goto _99
	_99:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	(*_Fn)(unsafe.Pointer(fn)).reg = qbe.s_regu
	if qbe.x_debug[int32('R')] != 0 {
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+6440, 0)
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+6476, libc.VaList(bp1+1888, qbe.s_stmov))
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+6493, libc.VaList(bp1+1888, qbe.s_stblk))
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+6510, 0)
		x_printfn(tls, qbe, fn, libc.Xstderr)
	}
}

const _SecText = 0

const _SecData = 1

const _SecBss = 2

func x_emitlnk(tls *libc.TLS, qbe *QBE, n uintptr, l uintptr, s int32, f uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var pfx, sfx, v1 uintptr
	_, _, _ = pfx, sfx, v1
	if int32(*(*int8)(unsafe.Pointer(n))) == int32('"') {
		v1 = __ccgo_ts + 6622
	} else {
		v1 = uintptr(unsafe.Pointer(&qbe.x_T)) + 140
	}
	pfx = v1
	sfx = __ccgo_ts + 6622
	if qbe.x_T.apple != 0 && (*_Lnk)(unsafe.Pointer(l)).thread != 0 {
		(*_Lnk)(unsafe.Pointer(l)).sec = __ccgo_ts + 6623
		(*_Lnk)(unsafe.Pointer(l)).secf = __ccgo_ts + 6630
		sfx = __ccgo_ts + 6665
		libc.Xfputs(tls, __ccgo_ts+6675, f)
		libc.Xfprintf(tls, f, __ccgo_ts+6729, libc.VaList(bp+8, pfx, n))
		libc.Xfprintf(tls, f, __ccgo_ts+6736, libc.VaList(bp+8, pfx, n, sfx))
	}
	if (*_Lnk)(unsafe.Pointer(l)).sec != 0 {
		libc.Xfprintf(tls, f, __ccgo_ts+6784, libc.VaList(bp+8, (*_Lnk)(unsafe.Pointer(l)).sec))
		if (*_Lnk)(unsafe.Pointer(l)).secf != 0 {
			libc.Xfprintf(tls, f, __ccgo_ts+6796, libc.VaList(bp+8, (*_Lnk)(unsafe.Pointer(l)).secf))
		}
	} else {
		libc.Xfputs(tls, *(*uintptr)(unsafe.Pointer(uintptr(unsafe.Pointer(&qbe.s_sec)) + libc.BoolUintptr(int32((*_Lnk)(unsafe.Pointer(l)).thread) != 0)*24 + uintptr(s)*8)), f)
	}
	libc.Xfputc(tls, int32('\n'), f)
	if (*_Lnk)(unsafe.Pointer(l)).align != 0 {
		libc.Xfprintf(tls, f, __ccgo_ts+6800, libc.VaList(bp+8, int32((*_Lnk)(unsafe.Pointer(l)).align)))
	}
	if (*_Lnk)(unsafe.Pointer(l)).export != 0 {
		libc.Xfprintf(tls, f, __ccgo_ts+6812, libc.VaList(bp+8, pfx, n))
	}
	libc.Xfprintf(tls, f, __ccgo_ts+6825, libc.VaList(bp+8, pfx, n, sfx))
}

func x_emitfnlnk(tls *libc.TLS, qbe *QBE, n uintptr, l uintptr, f uintptr) {
	x_emitlnk(tls, qbe, n, l, int32(_SecText), f)
}

func x_emitdat(tls *libc.TLS, qbe *QBE, d uintptr, f uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var p, v1 uintptr
	_, _ = p, v1
	switch (*_Dat)(unsafe.Pointer(d)).type1 {
	case int32(_DStart):
		qbe.s_zero = 0
	case int32(_DEnd):
		if qbe.s_zero != int64(-int32(1)) {
			x_emitlnk(tls, qbe, (*_Dat)(unsafe.Pointer(d)).name, (*_Dat)(unsafe.Pointer(d)).lnk, int32(_SecBss), f)
			libc.Xfprintf(tls, f, __ccgo_ts+6862, libc.VaList(bp+8, qbe.s_zero))
		}
	case int32(_DZ):
		if qbe.s_zero != int64(-int32(1)) {
			qbe.s_zero += (*_Dat)(unsafe.Pointer(d)).u.num
		} else {
			libc.Xfprintf(tls, f, __ccgo_ts+6862, libc.VaList(bp+8, (*_Dat)(unsafe.Pointer(d)).u.num))
		}
	default:
		if qbe.s_zero != int64(-int32(1)) {
			x_emitlnk(tls, qbe, (*_Dat)(unsafe.Pointer(d)).name, (*_Dat)(unsafe.Pointer(d)).lnk, int32(_SecData), f)
			if qbe.s_zero > 0 {
				libc.Xfprintf(tls, f, __ccgo_ts+6862, libc.VaList(bp+8, qbe.s_zero))
			}
			qbe.s_zero = int64(-int32(1))
		}
		if (*_Dat)(unsafe.Pointer(d)).isstr != 0 {
			if (*_Dat)(unsafe.Pointer(d)).type1 != int32(_DB) {
				x_err(tls, qbe, __ccgo_ts+6878, 0)
			}
			libc.Xfprintf(tls, f, __ccgo_ts+6919, libc.VaList(bp+8, *(*uintptr)(unsafe.Pointer(&(*_Dat)(unsafe.Pointer(d)).u))))
		} else {
			if (*_Dat)(unsafe.Pointer(d)).isref != 0 {
				if int32(*(*int8)(unsafe.Pointer((*(*struct {
					name uintptr
					off  _int64_t
				})(unsafe.Pointer(d + 24))).name))) == int32('"') {
					v1 = __ccgo_ts + 6622
				} else {
					v1 = uintptr(unsafe.Pointer(&qbe.x_T)) + 140
				}
				p = v1
				libc.Xfprintf(tls, f, __ccgo_ts+6931, libc.VaList(bp+8, qbe.s_dtoa[(*_Dat)(unsafe.Pointer(d)).type1], p, (*(*struct {
					name uintptr
					off  _int64_t
				})(unsafe.Pointer(d + 24))).name, (*(*struct {
					name uintptr
					off  _int64_t
				})(unsafe.Pointer(d + 24))).off))
			} else {
				libc.Xfprintf(tls, f, __ccgo_ts+6944, libc.VaList(bp+8, qbe.s_dtoa[(*_Dat)(unsafe.Pointer(d)).type1], (*_Dat)(unsafe.Pointer(d)).u.num))
			}
		}
		break
	}
}

type _Asmbits = struct {
	bits [16]int8
	size int32
	link uintptr
}

type _Asmbits1 = struct {
	bits [16]int8
	size int32
	link uintptr
}

func x_stashbits(tls *libc.TLS, qbe *QBE, bits uintptr, size int32) (r int32) {
	var b, pb, v3 uintptr
	var i int32
	_, _, _, _ = b, i, pb, v3
	if !(size == int32(4) || size == int32(8) || size == int32(16)) {
		libc.X__assert_fail(tls, __ccgo_ts+6952, __ccgo_ts+6989, uint32(131), uintptr(unsafe.Pointer(&qbe.s___func__40)))
	}
	pb = uintptr(unsafe.Pointer(&qbe.s_stash))
	i = libc.Int32FromInt32(0)
	for {
		v3 = *(*uintptr)(unsafe.Pointer(pb))
		b = v3
		if !(v3 != 0) {
			break
		}
		if size <= (*_Asmbits)(unsafe.Pointer(b)).size {
			if libc.Xmemcmp(tls, bits, b, uint64(uint64(size))) == 0 {
				return i
			}
		}
		goto _2
	_2:
		pb = b + 24
		i++
	}
	b = x_emalloc(tls, qbe, uint64(32))
	libc.Xmemcpy(tls, b, bits, uint64(uint64(size)))
	(*_Asmbits)(unsafe.Pointer(b)).size = size
	(*_Asmbits)(unsafe.Pointer(b)).link = uintptr(0)
	*(*uintptr)(unsafe.Pointer(pb)) = b
	return i
}

func s_emitfin(tls *libc.TLS, qbe *QBE, f uintptr, sec uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var b, p, v4 uintptr
	var d float64
	var i, lg int32
	_, _, _, _, _, _ = b, d, i, lg, p, v4
	if !(qbe.s_stash != 0) {
		return
	}
	libc.Xfprintf(tls, f, __ccgo_ts+6996, 0)
	lg = int32(4)
	for {
		if !(lg >= int32(2)) {
			break
		}
		b = qbe.s_stash
		i = libc.Int32FromInt32(0)
		for {
			if !(b != 0) {
				break
			}
			if (*_Asmbits)(unsafe.Pointer(b)).size == int32(1)<<lg {
				libc.Xfprintf(tls, f, __ccgo_ts+7028, libc.VaList(bp+8, *(*uintptr)(unsafe.Pointer(sec + uintptr(lg-int32(2))*8)), lg, uintptr(unsafe.Pointer(&qbe.x_T))+136, i))
				p = b
				for {
					if !(p < b+uintptr((*_Asmbits)(unsafe.Pointer(b)).size)) {
						break
					}
					libc.Xfprintf(tls, f, __ccgo_ts+7060, libc.VaList(bp+8, *(*_int32_t)(unsafe.Pointer(p))))
					goto _3
				_3:
					p += uintptr(4)
				}
				if lg <= int32(3) {
					if lg == int32(2) {
						d = float64(*(*float32)(unsafe.Pointer(b)))
					} else {
						d = *(*float64)(unsafe.Pointer(b))
					}
					libc.Xfprintf(tls, f, __ccgo_ts+7070, libc.VaList(bp+8, d))
				} else {
					libc.Xfprintf(tls, f, __ccgo_ts+7082, 0)
				}
			}
			goto _2
		_2:
			b = (*_Asmbits)(unsafe.Pointer(b)).link
			i++
		}
		goto _1
	_1:
		lg--
	}
	for {
		v4 = qbe.s_stash
		b = v4
		if !(v4 != 0) {
			break
		}
		qbe.s_stash = (*_Asmbits)(unsafe.Pointer(b)).link
		libc.Xfree(tls, b)
	}
}

func x_elf_emitfin(tls *libc.TLS, qbe *QBE, f uintptr) {
	s_emitfin(tls, qbe, f, uintptr(unsafe.Pointer(&qbe.s_sec1)))
	libc.Xfprintf(tls, f, __ccgo_ts+7093, 0)
}

func x_elf_emitfnfin(tls *libc.TLS, qbe *QBE, fn uintptr, f uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	libc.Xfprintf(tls, f, __ccgo_ts+7132, libc.VaList(bp+8, fn))
	libc.Xfprintf(tls, f, __ccgo_ts+7153, libc.VaList(bp+8, fn, fn))
}

func x_macho_emitfin(tls *libc.TLS, qbe *QBE, f uintptr) {
	s_emitfin(tls, qbe, f, uintptr(unsafe.Pointer(&qbe.s_sec2)))
}

func x_emitdbgfile(tls *libc.TLS, qbe *QBE, fn uintptr, f uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var id _uint32_t
	var n, v2 _uint
	_, _, _ = id, n, v2
	id = x_intern(tls, qbe, fn)
	n = uint32(0)
	for {
		if !(n < qbe.s_nfile) {
			break
		}
		if *(*_uint32_t)(unsafe.Pointer(qbe.s_file + uintptr(n)*4)) == id {
			/* gas requires positive
			 * file numbers */
			qbe.s_curfile = n + uint32(1)
			return
		}
		goto _1
	_1:
		n++
	}
	if !(qbe.s_file != 0) {
		qbe.s_file = x_vnew(tls, qbe, uint64(0), uint64(4), int32(_PHeap))
	}
	qbe.s_nfile++
	v2 = qbe.s_nfile
	x_vgrow(tls, qbe, uintptr(unsafe.Pointer(&qbe.s_file)), uint64(v2))
	*(*_uint32_t)(unsafe.Pointer(qbe.s_file + uintptr(qbe.s_nfile-uint32(1))*4)) = id
	qbe.s_curfile = qbe.s_nfile
	libc.Xfprintf(tls, f, __ccgo_ts+7235, libc.VaList(bp+8, qbe.s_curfile, fn))
}

func x_emitdbgloc(tls *libc.TLS, qbe *QBE, loc _uint, f uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	libc.Xfprintf(tls, f, __ccgo_ts+7248, libc.VaList(bp+8, qbe.s_curfile, loc))
}

type _Amd64Op = struct {
	nmem  int8
	zflag int8
	lflag int8
}

type _Amd64Reg = int32

const _RAX = 1

const _RCX = 2

const _RDX = 3

const _RSI = 4

const _RDI = 5

const _R8 = 6

const _R9 = 7

const _R10 = 8

const _R11 = 9

const _RBX = 10

const _R12 = 11

const _R13 = 12

const _R14 = 13

const _R15 = 14

const _RBP = 15

const _RSP = 16

const _XMM0 = 17

const _XMM1 = 18

const _XMM2 = 19

const _XMM3 = 20

const _XMM4 = 21

const _XMM5 = 22

const _XMM6 = 23

const _XMM7 = 24

const _XMM8 = 25

const _XMM9 = 26

const _XMM10 = 27

const _XMM11 = 28

const _XMM12 = 29

const _XMM13 = 30

const _XMM14 = 31

const _XMM15 = 32

const _NFPR = 15

const _NGPR = 16

const _NGPS = 9

const _NFPS = 15

const _NCLR = 5

type _make_sure_reg_not_tmp = [1]int8

type _Amd64Op1 = struct {
	nmem  int8
	zflag int8
	lflag int8
}

func s_amd64_memargs(tls *libc.TLS, qbe *QBE, op int32) (r int32) {
	return int32(qbe.x_amd64_op[op].nmem)
}

func (qbe *QBE) init1() {
	p := unsafe.Pointer(&qbe.x_T_amd64_sysv)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(x_amd64_sysv_retregs)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(x_amd64_sysv_argregs)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(s_amd64_memargs)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(x_elimsb)
	*(*uintptr)(unsafe.Add(p, 104)) = __ccgo_fp(x_amd64_sysv_abi)
	*(*uintptr)(unsafe.Add(p, 112)) = __ccgo_fp(x_amd64_isel)
	*(*uintptr)(unsafe.Add(p, 120)) = __ccgo_fp(x_amd64_emitfn)
	*(*uintptr)(unsafe.Add(p, 128)) = __ccgo_fp(x_elf_emitfin)
}

func (qbe *QBE) init2() {
	p := unsafe.Pointer(&qbe.x_T_amd64_apple)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(x_amd64_sysv_retregs)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(x_amd64_sysv_argregs)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(s_amd64_memargs)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(x_elimsb)
	*(*uintptr)(unsafe.Add(p, 104)) = __ccgo_fp(x_amd64_sysv_abi)
	*(*uintptr)(unsafe.Add(p, 112)) = __ccgo_fp(x_amd64_isel)
	*(*uintptr)(unsafe.Add(p, 120)) = __ccgo_fp(x_amd64_emitfn)
	*(*uintptr)(unsafe.Add(p, 128)) = __ccgo_fp(x_macho_emitfin)
}

type _AClass = struct {
	type1 uintptr
	inmem int32
	align int32
	size  _uint
	cls   [2]int32
	ref   [2]_Ref
}

type _RAlloc = struct {
	i    _Ins
	link uintptr
}

type _AClass1 = struct {
	type1       uintptr
	inmem       int32
	align       int32
	size        _uint
	cls         [2]int32
	ref         [2]_Ref
	__ccgo_pad6 [4]byte
}

type _RAlloc1 = struct {
	i    _Ins
	link uintptr
}

func s_classify(tls *libc.TLS, qbe *QBE, a uintptr, t uintptr, s _uint) {
	var cls, f uintptr
	var n, s1 _uint
	_, _, _, _ = cls, f, n, s1
	n = uint32(0)
	s1 = s
	for {
		if !(n < (*_Typ)(unsafe.Pointer(t)).nunion) {
			break
		}
		f = (*_Typ)(unsafe.Pointer(t)).fields + uintptr(n)*264
		for {
			if !((*_Field)(unsafe.Pointer(f)).type1 != int32(_FEnd)) {
				break
			}
			if !(s <= uint32(16)) {
				libc.X__assert_fail(tls, __ccgo_ts+7261, __ccgo_ts+7269, uint32(29), uintptr(unsafe.Pointer(&qbe.s___func__41)))
			}
			cls = a + 20 + uintptr(s/uint32(8))*4
			switch (*_Field)(unsafe.Pointer(f)).type1 {
			case int32(_FEnd):
				x_die_(tls, qbe, __ccgo_ts+7269, __ccgo_ts+4061, 0)
				fallthrough
			case int32(_FPad):
				s += (*_Field)(unsafe.Pointer(f)).len1
			case int32(_Fs):
				fallthrough
			case int32(_Fd):
				if *(*int32)(unsafe.Pointer(cls)) == int32(_Kx) {
					*(*int32)(unsafe.Pointer(cls)) = int32(_Kd)
				}
				s += (*_Field)(unsafe.Pointer(f)).len1
			case int32(_Fb):
				fallthrough
			case int32(_Fh):
				fallthrough
			case int32(_Fw):
				fallthrough
			case int32(_Fl):
				*(*int32)(unsafe.Pointer(cls)) = int32(_Kl)
				s += (*_Field)(unsafe.Pointer(f)).len1
			case int32(_FTyp):
				s_classify(tls, qbe, a, qbe.x_typ+uintptr((*_Field)(unsafe.Pointer(f)).len1)*112, s)
				s = _uint(uint64(s) + (*(*_Typ)(unsafe.Pointer(qbe.x_typ + uintptr((*_Field)(unsafe.Pointer(f)).len1)*112))).size)
				break
			}
			goto _2
		_2:
			f += 8
		}
		goto _1
	_1:
		n++
		s = s1
	}
}

func s_typclass(tls *libc.TLS, qbe *QBE, a uintptr, t uintptr) {
	var al, sz _uint
	_, _ = al, sz
	sz = uint32((*_Typ)(unsafe.Pointer(t)).size)
	al = uint32(1) << (*_Typ)(unsafe.Pointer(t)).align
	/* the ABI requires sizes to be rounded
	 * up to the nearest multiple of 8, moreover
	 * it makes it easy load and store structures
	 * in registers
	 */
	if al < uint32(8) {
		al = uint32(8)
	}
	sz = (sz + al - uint32(1)) & -al
	(*_AClass)(unsafe.Pointer(a)).type1 = t
	(*_AClass)(unsafe.Pointer(a)).size = sz
	(*_AClass)(unsafe.Pointer(a)).align = (*_Typ)(unsafe.Pointer(t)).align
	if (*_Typ)(unsafe.Pointer(t)).isdark != 0 || sz > uint32(16) || sz == uint32(0) {
		/* large or unaligned structures are
		 * required to be passed in memory
		 */
		(*_AClass)(unsafe.Pointer(a)).inmem = int32(1)
		return
	}
	*(*int32)(unsafe.Pointer(a + 20)) = int32(_Kx)
	*(*int32)(unsafe.Pointer(a + 20 + 1*4)) = int32(_Kx)
	(*_AClass)(unsafe.Pointer(a)).inmem = 0
	s_classify(tls, qbe, a, t, uint32(0))
}

func s_retr(tls *libc.TLS, qbe *QBE, reg uintptr, aret uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var ca, k, n, v1, v3 int32
	var v4 uintptr
	var _ /* nr at bp+0 */ [2]int32
	_, _, _, _, _, _ = ca, k, n, v1, v3, v4
	v1 = libc.Int32FromInt32(0)
	(*(*[2]int32)(unsafe.Pointer(bp)))[int32(1)] = v1
	(*(*[2]int32)(unsafe.Pointer(bp)))[0] = v1
	ca = 0
	n = 0
	for {
		if !(uint32(uint32(n))*uint32(8) < (*_AClass)(unsafe.Pointer(aret)).size) {
			break
		}
		k = *(*int32)(unsafe.Pointer(aret + 20 + uintptr(n)*4)) >> int32(1)
		v4 = bp + uintptr(k)*4
		v3 = *(*int32)(unsafe.Pointer(v4))
		*(*int32)(unsafe.Pointer(v4))++
		*(*_Ref)(unsafe.Pointer(reg + uintptr(n)*4)) = _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(*(*int32)(unsafe.Pointer(uintptr(unsafe.Pointer(&qbe.s_retreg)) + uintptr(k)*8 + uintptr(v3)*4)))&0x1fffffff<<3,
		}
		ca += int32(1) << (int32(2) * k)
		goto _2
	_2:
		n++
	}
	return ca
}

func s_selret(tls *libc.TLS, qbe *QBE, b uintptr, fn uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var ca, j, k, v5, v7 int32
	var r, r0, v2, v3, v4 _Ref
	var _ /* aret at bp+8 */ _AClass
	var _ /* reg at bp+0 */ [2]_Ref
	_, _, _, _, _, _, _, _, _, _ = ca, j, k, r, r0, v2, v3, v4, v5, v7
	j = int32((*_Blk)(unsafe.Pointer(b)).jmp.type1)
	if !(uint32(j)-uint32(_Jretw) <= uint32(int32(_Jret0)-int32(_Jretw))) || j == int32(_Jret0) {
		return
	}
	r0 = (*_Blk)(unsafe.Pointer(b)).jmp.arg
	(*_Blk)(unsafe.Pointer(b)).jmp.type1 = int16(_Jret0)
	if j == int32(_Jretc) {
		s_typclass(tls, qbe, bp+8, qbe.x_typ+uintptr((*_Fn)(unsafe.Pointer(fn)).retty)*112)
		if (*(*_AClass)(unsafe.Pointer(bp + 8))).inmem != 0 {
			v2 = (*_Fn)(unsafe.Pointer(fn)).retr
			v3 = v2
			v4 = _Ref{}
			v5 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0xfffffff8>>3)))
			goto _6
		_6:
			if v5 != 0 {
				v7 = -int32(1)
				goto _8
			}
			v7 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0)) & 0x7 >> 0))
			goto _8
		_8:
			if !(v7 == int32(_RTmp)) {
				libc.X__assert_fail(tls, __ccgo_ts+7282, __ccgo_ts+7269, uint32(128), uintptr(unsafe.Pointer(&qbe.s___func__213)))
			}
			x_emit(tls, qbe, int32(_Ocopy), int32(_Kl), _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_RAX)&0x1fffffff<<3,
			}, (*_Fn)(unsafe.Pointer(fn)).retr, _Ref{})
			x_emit(tls, qbe, int32(_Oblit1), 0, _Ref{}, _Ref{
				__ccgo0: uint32(_RInt)&0x7<<0 | uint32((*_Typ)(unsafe.Pointer((*(*_AClass)(unsafe.Pointer(bp + 8))).type1)).size&libc.Uint64FromInt32(0x1fffffff))&0x1fffffff<<3,
			}, _Ref{})
			x_emit(tls, qbe, int32(_Oblit0), 0, _Ref{}, r0, (*_Fn)(unsafe.Pointer(fn)).retr)
			ca = int32(1)
		} else {
			ca = s_retr(tls, qbe, bp, bp+8)
			if (*(*_AClass)(unsafe.Pointer(bp + 8))).size > uint32(8) {
				r = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
				x_emit(tls, qbe, int32(_Oload), int32(_Kl), (*(*[2]_Ref)(unsafe.Pointer(bp)))[int32(1)], r, _Ref{})
				x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r, r0, x_getcon(tls, qbe, int64(8), fn))
			}
			x_emit(tls, qbe, int32(_Oload), int32(_Kl), (*(*[2]_Ref)(unsafe.Pointer(bp)))[0], r0, _Ref{})
		}
	} else {
		k = j - int32(_Jretw)
		if k>>int32(1) == 0 {
			x_emit(tls, qbe, int32(_Ocopy), k, _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_RAX)&0x1fffffff<<3,
			}, r0, _Ref{})
			ca = int32(1)
		} else {
			x_emit(tls, qbe, int32(_Ocopy), k, _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_XMM0)&0x1fffffff<<3,
			}, r0, _Ref{})
			ca = libc.Int32FromInt32(1) << libc.Int32FromInt32(2)
		}
	}
	(*_Blk)(unsafe.Pointer(b)).jmp.arg = _Ref{
		__ccgo0: uint32(_RCall)&0x7<<0 | uint32(uint32(ca))&0x1fffffff<<3,
	}
}

func s_argsclass(tls *libc.TLS, qbe *QBE, i0 uintptr, i1 uintptr, ac uintptr, op int32, aret uintptr, env uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var a, i, pn uintptr
	var envc, n, ni, ns, varc, v2 int32
	var _ /* nint at bp+0 */ int32
	var _ /* nsse at bp+4 */ int32
	_, _, _, _, _, _, _, _, _ = a, envc, i, n, ni, ns, pn, varc, v2
	if aret != 0 && (*_AClass)(unsafe.Pointer(aret)).inmem != 0 {
		*(*int32)(unsafe.Pointer(bp)) = int32(5)
	} else {
		*(*int32)(unsafe.Pointer(bp)) = int32(6)
	}
	*(*int32)(unsafe.Pointer(bp + 4)) = int32(8)
	varc = 0
	envc = 0
	i = i0
	a = ac
	for {
		if !(i < i1) {
			break
		}
		switch int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) - op + int32(_Oarg) {
		case int32(_Oarg):
			if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30))>>libc.Int32FromInt32(1) == 0 {
				pn = bp
			} else {
				pn = bp + 4
			}
			if *(*int32)(unsafe.Pointer(pn)) > 0 {
				*(*int32)(unsafe.Pointer(pn))--
				(*_AClass)(unsafe.Pointer(a)).inmem = 0
			} else {
				(*_AClass)(unsafe.Pointer(a)).inmem = int32(2)
			}
			(*_AClass)(unsafe.Pointer(a)).align = int32(3)
			(*_AClass)(unsafe.Pointer(a)).size = uint32(8)
			*(*int32)(unsafe.Pointer(a + 20)) = int32(_uint(*(*uint32)(unsafe.Pointer(i + 0)) & 0xc0000000 >> 30))
		case int32(_Oargc):
			n = int32(_uint(*(*uint32)(unsafe.Pointer(i + 8 + 0)) & 0xfffffff8 >> 3))
			s_typclass(tls, qbe, a, qbe.x_typ+uintptr(n)*112)
			if (*_AClass)(unsafe.Pointer(a)).inmem != 0 {
				goto _1
			}
			v2 = libc.Int32FromInt32(0)
			ns = v2
			ni = v2
			n = 0
			for {
				if !(uint32(uint32(n))*uint32(8) < (*_AClass)(unsafe.Pointer(a)).size) {
					break
				}
				if *(*int32)(unsafe.Pointer(a + 20 + uintptr(n)*4))>>int32(1) == 0 {
					ni++
				} else {
					ns++
				}
				goto _3
			_3:
				n++
			}
			if *(*int32)(unsafe.Pointer(bp)) >= ni && *(*int32)(unsafe.Pointer(bp + 4)) >= ns {
				*(*int32)(unsafe.Pointer(bp)) -= ni
				*(*int32)(unsafe.Pointer(bp + 4)) -= ns
			} else {
				(*_AClass)(unsafe.Pointer(a)).inmem = int32(1)
			}
		case int32(_Oarge):
			envc = int32(1)
			if op == int32(_Opar) {
				*(*_Ref)(unsafe.Pointer(env)) = (*_Ins)(unsafe.Pointer(i)).to
			} else {
				*(*_Ref)(unsafe.Pointer(env)) = *(*_Ref)(unsafe.Pointer(i + 8))
			}
		case int32(_Oargv):
			varc = int32(1)
		default:
			x_die_(tls, qbe, __ccgo_ts+7269, __ccgo_ts+4061, 0)
		}
		goto _1
	_1:
		i += 16
		a += 40
	}
	if varc != 0 && envc != 0 {
		x_err(tls, qbe, __ccgo_ts+7310, 0)
	}
	return (varc|envc)<<int32(12) | (int32(6)-*(*int32)(unsafe.Pointer(bp)))<<int32(4) | (int32(8)-*(*int32)(unsafe.Pointer(bp + 4)))<<int32(8)
}

type _make_sure_sysv_arrays_ok = [1]int8

/* layout of call's second argument (RCall)
 *
 *  29     12    8    4  3  0
 *  |0...00|x|xxxx|xxxx|xx|xx|                  range
 *          |    |    |  |  ` gp regs returned (0..2)
 *          |    |    |  ` sse regs returned   (0..2)
 *          |    |    ` gp regs passed         (0..6)
 *          |    ` sse regs passed             (0..8)
 *          ` 1 if rax is used to pass data    (0..1)
 */

func x_amd64_sysv_retregs(tls *libc.TLS, qbe *QBE, _r _Ref, p uintptr) (r _bits) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var b _bits
	var nf, ni, v5, v7 int32
	var v2, v3, v4 _Ref
	_, _, _, _, _, _, _, _ = b, nf, ni, v2, v3, v4, v5, v7
	v2 = *(*_Ref)(unsafe.Pointer(bp))
	v3 = v2
	v4 = _Ref{}
	v5 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0xfffffff8>>3)))
	goto _6
_6:
	if v5 != 0 {
		v7 = -int32(1)
		goto _8
	}
	v7 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0)) & 0x7 >> 0))
	goto _8
_8:
	if !(v7 == int32(_RCall)) {
		libc.X__assert_fail(tls, __ccgo_ts+7355, __ccgo_ts+7269, uint32(252), uintptr(unsafe.Pointer(&qbe.s___func__214)))
	}
	b = uint64(0)
	ni = int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)) & int32(3)
	nf = int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)) >> libc.Int32FromInt32(2) & int32(3)
	if ni >= int32(1) {
		b |= libc.Uint64FromInt32(1) << int32(_RAX)
	}
	if ni >= int32(2) {
		b |= libc.Uint64FromInt32(1) << int32(_RDX)
	}
	if nf >= int32(1) {
		b |= libc.Uint64FromInt32(1) << int32(_XMM0)
	}
	if nf >= int32(2) {
		b |= libc.Uint64FromInt32(1) << int32(_XMM1)
	}
	if p != 0 {
		*(*int32)(unsafe.Pointer(p)) = ni
		*(*int32)(unsafe.Pointer(p + 1*4)) = nf
	}
	return b
}

func x_amd64_sysv_argregs(tls *libc.TLS, qbe *QBE, _r _Ref, p uintptr) (r _bits) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var b _bits
	var j, nf, ni, ra, v5, v7 int32
	var v11 uint64
	var v2, v3, v4 _Ref
	_, _, _, _, _, _, _, _, _, _, _ = b, j, nf, ni, ra, v11, v2, v3, v4, v5, v7
	v2 = *(*_Ref)(unsafe.Pointer(bp))
	v3 = v2
	v4 = _Ref{}
	v5 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0xfffffff8>>3)))
	goto _6
_6:
	if v5 != 0 {
		v7 = -int32(1)
		goto _8
	}
	v7 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0)) & 0x7 >> 0))
	goto _8
_8:
	if !(v7 == int32(_RCall)) {
		libc.X__assert_fail(tls, __ccgo_ts+7355, __ccgo_ts+7269, uint32(277), uintptr(unsafe.Pointer(&qbe.s___func__215)))
	}
	b = uint64(0)
	ni = int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)) >> libc.Int32FromInt32(4) & int32(15)
	nf = int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)) >> libc.Int32FromInt32(8) & int32(15)
	ra = int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)) >> libc.Int32FromInt32(12) & int32(1)
	j = 0
	for {
		if !(j < ni) {
			break
		}
		b |= libc.Uint64FromInt32(1) << qbe.x_amd64_sysv_rsave[j]
		goto _9
	_9:
		j++
	}
	j = 0
	for {
		if !(j < nf) {
			break
		}
		b |= libc.Uint64FromInt32(1) << (int32(_XMM0) + j)
		goto _10
	_10:
		j++
	}
	if p != 0 {
		*(*int32)(unsafe.Pointer(p)) = ni + ra
		*(*int32)(unsafe.Pointer(p + 1*4)) = nf
	}
	if ra != 0 {
		v11 = libc.Uint64FromInt32(1) << int32(_RAX)
	} else {
		v11 = uint64(0)
	}
	return b | v11
}

func s_rarg(tls *libc.TLS, qbe *QBE, ty int32, ni uintptr, ns uintptr) (r _Ref) {
	var v1, v3 int32
	var v2, v4 uintptr
	_, _, _, _ = v1, v2, v3, v4
	if ty>>int32(1) == 0 {
		v2 = ni
		v1 = *(*int32)(unsafe.Pointer(v2))
		*(*int32)(unsafe.Pointer(v2))++
		return _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(qbe.x_amd64_sysv_rsave[v1])&0x1fffffff<<3,
		}
	} else {
		v4 = ns
		v3 = *(*int32)(unsafe.Pointer(v4))
		*(*int32)(unsafe.Pointer(v4))++
		return _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(int32(_XMM0)+v3)&0x1fffffff<<3,
		}
	}
	return r
}

func s_selcall(tls *libc.TLS, qbe *QBE, fn uintptr, i0 uintptr, i1 uintptr, rap uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var a, ac, i, ra, v14 uintptr
	var al, ca, v11, v17, v19, v22, v24, v3, v9 int32
	var off, stk _uint
	var r, r1, r2, v1, v15, v16, v2, v20, v21, v6, v7, v8 _Ref
	var _ /* aret at bp+0 */ _AClass
	var _ /* env at bp+56 */ _Ref
	var _ /* ni at bp+40 */ int32
	var _ /* ns at bp+44 */ int32
	var _ /* reg at bp+48 */ [2]_Ref
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a, ac, al, ca, i, off, r, r1, r2, ra, stk, v1, v11, v14, v15, v16, v17, v19, v2, v20, v21, v22, v24, v3, v6, v7, v8, v9
	*(*_Ref)(unsafe.Pointer(bp + 56)) = _Ref{}
	ac = x_alloc(tls, qbe, uint64((int64(int64(i1))-int64(int64(i0)))/16)*uint64(40))
	v1 = *(*_Ref)(unsafe.Pointer(i1 + 8 + 1*4))
	v2 = _Ref{}
	v3 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)))
	goto _4
_4:
	if !(v3 != 0) {
		v6 = *(*_Ref)(unsafe.Pointer(i1 + 8 + 1*4))
		v7 = v6
		v8 = _Ref{}
		v9 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0))&0xfffffff8>>3)))
		goto _10
	_10:
		if v9 != 0 {
			v11 = -int32(1)
			goto _12
		}
		v11 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0)) & 0x7 >> 0))
		goto _12
	_12:
		if !(v11 == int32(_RType)) {
			libc.X__assert_fail(tls, __ccgo_ts+7373, __ccgo_ts+7269, uint32(316), uintptr(unsafe.Pointer(&qbe.s___func__216)))
		}
		s_typclass(tls, qbe, bp, qbe.x_typ+uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i1 + 8 + 1*4 + 0))&0xfffffff8>>3)))*112)
		ca = s_argsclass(tls, qbe, i0, i1, ac, int32(_Oarg), bp, bp+56)
	} else {
		ca = s_argsclass(tls, qbe, i0, i1, ac, int32(_Oarg), uintptr(0), bp+56)
	}
	stk = uint32(0)
	a = ac + uintptr((int64(int64(i1))-int64(int64(i0)))/16)*40
	for {
		if !(a > ac) {
			break
		}
		a -= 40
		v14 = a
		if (*_AClass)(unsafe.Pointer(v14)).inmem != 0 {
			if (*_AClass)(unsafe.Pointer(a)).align > int32(4) {
				x_err(tls, qbe, __ccgo_ts+7400, 0)
			}
			stk += (*_AClass)(unsafe.Pointer(a)).size
			if (*_AClass)(unsafe.Pointer(a)).align == int32(4) {
				stk += stk & uint32(15)
			}
		}
		goto _13
	_13:
	}
	stk += stk & uint32(15)
	if stk != 0 {
		r = x_getcon(tls, qbe, -int64(int64(stk)), fn)
		x_emit(tls, qbe, int32(_Osalloc), int32(_Kl), _Ref{}, r, _Ref{})
	}
	v15 = *(*_Ref)(unsafe.Pointer(i1 + 8 + 1*4))
	v16 = _Ref{}
	v17 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0xfffffff8>>3)))
	goto _18
_18:
	if !(v17 != 0) {
		if (*(*_AClass)(unsafe.Pointer(bp))).inmem != 0 {
			/* get the return location from eax
			 * it saves one callee-save reg */
			r1 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
			x_emit(tls, qbe, int32(_Ocopy), int32(_Kl), (*_Ins)(unsafe.Pointer(i1)).to, _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_RAX)&0x1fffffff<<3,
			}, _Ref{})
			ca += int32(1)
		} else {
			/* todo, may read out of bounds.
			 * gcc did this up until 5.2, but
			 * this should still be fixed.
			 */
			if (*(*_AClass)(unsafe.Pointer(bp))).size > uint32(8) {
				r = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
				*(*_Ref)(unsafe.Pointer(bp + 28 + 1*4)) = x_newtmp(tls, qbe, __ccgo_ts+7306, *(*int32)(unsafe.Pointer(bp + 20 + 1*4)), fn)
				x_emit(tls, qbe, int32(_Ostorel), 0, _Ref{}, *(*_Ref)(unsafe.Pointer(bp + 28 + 1*4)), r)
				x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r, (*_Ins)(unsafe.Pointer(i1)).to, x_getcon(tls, qbe, int64(8), fn))
			}
			*(*_Ref)(unsafe.Pointer(bp + 28)) = x_newtmp(tls, qbe, __ccgo_ts+7306, *(*int32)(unsafe.Pointer(bp + 20)), fn)
			x_emit(tls, qbe, int32(_Ostorel), 0, _Ref{}, *(*_Ref)(unsafe.Pointer(bp + 28)), (*_Ins)(unsafe.Pointer(i1)).to)
			ca += s_retr(tls, qbe, bp+48, bp)
			if (*(*_AClass)(unsafe.Pointer(bp))).size > uint32(8) {
				x_emit(tls, qbe, int32(_Ocopy), *(*int32)(unsafe.Pointer(bp + 20 + 1*4)), *(*_Ref)(unsafe.Pointer(bp + 28 + 1*4)), (*(*[2]_Ref)(unsafe.Pointer(bp + 48)))[int32(1)], _Ref{})
			}
			x_emit(tls, qbe, int32(_Ocopy), *(*int32)(unsafe.Pointer(bp + 20)), *(*_Ref)(unsafe.Pointer(bp + 28)), (*(*[2]_Ref)(unsafe.Pointer(bp + 48)))[0], _Ref{})
			r1 = (*_Ins)(unsafe.Pointer(i1)).to
		}
		/* allocate return pad */
		ra = x_alloc(tls, qbe, uint64(24))
		/* specific to NAlign == 3 */
		if (*(*_AClass)(unsafe.Pointer(bp))).align >= int32(2) {
			v19 = (*(*_AClass)(unsafe.Pointer(bp))).align - int32(2)
		} else {
			v19 = 0
		}
		al = v19
		(*_RAlloc)(unsafe.Pointer(ra)).i = _Ins{
			__ccgo0: uint32(int32(_Oalloc)+al)&0x3fffffff<<0 | uint32(_Kl)&0x3<<30,
			to:      r1,
			arg: [2]_Ref{
				0: x_getcon(tls, qbe, int64((*(*_AClass)(unsafe.Pointer(bp))).size), fn),
			},
		}
		(*_RAlloc)(unsafe.Pointer(ra)).link = *(*uintptr)(unsafe.Pointer(rap))
		*(*uintptr)(unsafe.Pointer(rap)) = ra
	} else {
		ra = uintptr(0)
		if int32(_uint(*(*uint32)(unsafe.Pointer(i1 + 0))&0xc0000000>>30))>>libc.Int32FromInt32(1) == 0 {
			x_emit(tls, qbe, int32(_Ocopy), int32(_uint(*(*uint32)(unsafe.Pointer(i1 + 0))&0xc0000000>>30)), (*_Ins)(unsafe.Pointer(i1)).to, _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_RAX)&0x1fffffff<<3,
			}, _Ref{})
			ca += int32(1)
		} else {
			x_emit(tls, qbe, int32(_Ocopy), int32(_uint(*(*uint32)(unsafe.Pointer(i1 + 0))&0xc0000000>>30)), (*_Ins)(unsafe.Pointer(i1)).to, _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_XMM0)&0x1fffffff<<3,
			}, _Ref{})
			ca += libc.Int32FromInt32(1) << libc.Int32FromInt32(2)
		}
	}
	x_emit(tls, qbe, int32(_Ocall), int32(_uint(*(*uint32)(unsafe.Pointer(i1 + 0))&0xc0000000>>30)), _Ref{}, *(*_Ref)(unsafe.Pointer(i1 + 8)), _Ref{
		__ccgo0: uint32(_RCall)&0x7<<0 | uint32(uint32(ca))&0x1fffffff<<3,
	})
	v20 = _Ref{}
	v21 = *(*_Ref)(unsafe.Pointer(bp + 56))
	v22 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v20)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v21)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v20)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v21)) + 0))&0xfffffff8>>3)))
	goto _23
_23:
	if !(v22 != 0) {
		x_emit(tls, qbe, int32(_Ocopy), int32(_Kl), _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_RAX)&0x1fffffff<<3,
		}, *(*_Ref)(unsafe.Pointer(bp + 56)), _Ref{})
	} else {
		if ca>>int32(12)&int32(1) != 0 { /* vararg call */
			x_emit(tls, qbe, int32(_Ocopy), int32(_Kw), _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_RAX)&0x1fffffff<<3,
			}, x_getcon(tls, qbe, int64(ca>>int32(8)&int32(15)), fn), _Ref{})
		}
	}
	v24 = libc.Int32FromInt32(0)
	*(*int32)(unsafe.Pointer(bp + 44)) = v24
	*(*int32)(unsafe.Pointer(bp + 40)) = v24
	if ra != 0 && (*(*_AClass)(unsafe.Pointer(bp))).inmem != 0 {
		x_emit(tls, qbe, int32(_Ocopy), int32(_Kl), s_rarg(tls, qbe, int32(_Kl), bp+40, bp+44), (*_RAlloc)(unsafe.Pointer(ra)).i.to, _Ref{})
	} /* pass hidden argument */
	i = i0
	a = ac
	for {
		if !(i < i1) {
			break
		}
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) >= int32(_Oarge) || (*_AClass)(unsafe.Pointer(a)).inmem != 0 {
			goto _25
		}
		r1 = s_rarg(tls, qbe, *(*int32)(unsafe.Pointer(a + 20)), bp+40, bp+44)
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oargc) {
			if (*_AClass)(unsafe.Pointer(a)).size > uint32(8) {
				r2 = s_rarg(tls, qbe, *(*int32)(unsafe.Pointer(a + 20 + 1*4)), bp+40, bp+44)
				r = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
				x_emit(tls, qbe, int32(_Oload), *(*int32)(unsafe.Pointer(a + 20 + 1*4)), r2, r, _Ref{})
				x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r, *(*_Ref)(unsafe.Pointer(i + 8 + 1*4)), x_getcon(tls, qbe, int64(8), fn))
			}
			x_emit(tls, qbe, int32(_Oload), *(*int32)(unsafe.Pointer(a + 20)), r1, *(*_Ref)(unsafe.Pointer(i + 8 + 1*4)), _Ref{})
		} else {
			x_emit(tls, qbe, int32(_Ocopy), int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)), r1, *(*_Ref)(unsafe.Pointer(i + 8)), _Ref{})
		}
		goto _25
	_25:
		i += 16
		a += 40
	}
	if !(stk != 0) {
		return
	}
	r = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	i = i0
	a = ac
	off = libc.Uint32FromInt32(0)
	for {
		if !(i < i1) {
			break
		}
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) >= int32(_Oarge) || !((*_AClass)(unsafe.Pointer(a)).inmem != 0) {
			goto _26
		}
		r1 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oargc) {
			if (*_AClass)(unsafe.Pointer(a)).align == int32(4) {
				off += off & uint32(15)
			}
			x_emit(tls, qbe, int32(_Oblit1), 0, _Ref{}, _Ref{
				__ccgo0: uint32(_RInt)&0x7<<0 | uint32((*_Typ)(unsafe.Pointer((*_AClass)(unsafe.Pointer(a)).type1)).size&libc.Uint64FromInt32(0x1fffffff))&0x1fffffff<<3,
			}, _Ref{})
			x_emit(tls, qbe, int32(_Oblit0), 0, _Ref{}, *(*_Ref)(unsafe.Pointer(i + 8 + 1*4)), r1)
		} else {
			x_emit(tls, qbe, int32(_Ostorel), 0, _Ref{}, *(*_Ref)(unsafe.Pointer(i + 8)), r1)
		}
		x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r1, r, x_getcon(tls, qbe, int64(int64(off)), fn))
		off += (*_AClass)(unsafe.Pointer(a)).size
		goto _26
	_26:
		i += 16
		a += 40
	}
	x_emit(tls, qbe, int32(_Osalloc), int32(_Kl), r, x_getcon(tls, qbe, int64(int64(stk)), fn), _Ref{})
}

func s_selpar(tls *libc.TLS, qbe *QBE, fn uintptr, i0 uintptr, i1 uintptr) (r1 int32) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var a, ac, i uintptr
	var al, fa, s, v1, v3, v7 int32
	var r, v5, v6 _Ref
	var _ /* aret at bp+0 */ _AClass
	var _ /* env at bp+48 */ _Ref
	var _ /* ni at bp+40 */ int32
	var _ /* ns at bp+44 */ int32
	_, _, _, _, _, _, _, _, _, _, _, _ = a, ac, al, fa, i, r, s, v1, v3, v5, v6, v7
	*(*_Ref)(unsafe.Pointer(bp + 48)) = _Ref{}
	ac = x_alloc(tls, qbe, uint64((int64(int64(i1))-int64(int64(i0)))/16)*uint64(40))
	qbe.x_curi = uintptr(unsafe.Pointer(&qbe.x_insb)) + uintptr(_NIns)*16
	v1 = libc.Int32FromInt32(0)
	*(*int32)(unsafe.Pointer(bp + 44)) = v1
	*(*int32)(unsafe.Pointer(bp + 40)) = v1
	if (*_Fn)(unsafe.Pointer(fn)).retty >= 0 {
		s_typclass(tls, qbe, bp, qbe.x_typ+uintptr((*_Fn)(unsafe.Pointer(fn)).retty)*112)
		fa = s_argsclass(tls, qbe, i0, i1, ac, int32(_Opar), bp, bp+48)
	} else {
		fa = s_argsclass(tls, qbe, i0, i1, ac, int32(_Opar), uintptr(0), bp+48)
	}
	(*_Fn)(unsafe.Pointer(fn)).reg = x_amd64_sysv_argregs(tls, qbe, _Ref{
		__ccgo0: uint32(_RCall)&0x7<<0 | uint32(uint32(fa))&0x1fffffff<<3,
	}, uintptr(0))
	i = i0
	a = ac
	for {
		if !(i < i1) {
			break
		}
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) != int32(_Oparc) || (*_AClass)(unsafe.Pointer(a)).inmem != 0 {
			goto _2
		}
		if (*_AClass)(unsafe.Pointer(a)).size > uint32(8) {
			r = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
			*(*_Ref)(unsafe.Pointer(a + 28 + 1*4)) = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
			x_emit(tls, qbe, int32(_Ostorel), 0, _Ref{}, *(*_Ref)(unsafe.Pointer(a + 28 + 1*4)), r)
			x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r, (*_Ins)(unsafe.Pointer(i)).to, x_getcon(tls, qbe, int64(8), fn))
		}
		*(*_Ref)(unsafe.Pointer(a + 28)) = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
		x_emit(tls, qbe, int32(_Ostorel), 0, _Ref{}, *(*_Ref)(unsafe.Pointer(a + 28)), (*_Ins)(unsafe.Pointer(i)).to)
		/* specific to NAlign == 3 */
		if (*_AClass)(unsafe.Pointer(a)).align >= int32(2) {
			v3 = (*_AClass)(unsafe.Pointer(a)).align - int32(2)
		} else {
			v3 = 0
		}
		al = v3
		x_emit(tls, qbe, int32(_Oalloc)+al, int32(_Kl), (*_Ins)(unsafe.Pointer(i)).to, x_getcon(tls, qbe, int64((*_AClass)(unsafe.Pointer(a)).size), fn), _Ref{})
		goto _2
	_2:
		i += 16
		a += 40
	}
	if (*_Fn)(unsafe.Pointer(fn)).retty >= 0 && (*(*_AClass)(unsafe.Pointer(bp))).inmem != 0 {
		r = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
		x_emit(tls, qbe, int32(_Ocopy), int32(_Kl), r, s_rarg(tls, qbe, int32(_Kl), bp+40, bp+44), _Ref{})
		(*_Fn)(unsafe.Pointer(fn)).retr = r
	}
	i = i0
	a = ac
	s = libc.Int32FromInt32(4)
	for {
		if !(i < i1) {
			break
		}
		switch (*_AClass)(unsafe.Pointer(a)).inmem {
		case int32(1):
			if (*_AClass)(unsafe.Pointer(a)).align > int32(4) {
				x_err(tls, qbe, __ccgo_ts+7400, 0)
			}
			if (*_AClass)(unsafe.Pointer(a)).align == int32(4) {
				s = (s + int32(3)) & -int32(4)
			}
			(*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3)))*192))).slot = -s
			s = int32(uint32(s) + (*_AClass)(unsafe.Pointer(a)).size/libc.Uint32FromInt32(4))
			goto _4
		case int32(2):
			x_emit(tls, qbe, int32(_Oload), int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)), (*_Ins)(unsafe.Pointer(i)).to, _Ref{
				__ccgo0: uint32(_RSlot)&0x7<<0 | uint32(-s&libc.Int32FromInt32(0x1fffffff))&0x1fffffff<<3,
			}, _Ref{})
			s += int32(2)
			goto _4
		}
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Opare) {
			goto _4
		}
		r = s_rarg(tls, qbe, *(*int32)(unsafe.Pointer(a + 20)), bp+40, bp+44)
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oparc) {
			x_emit(tls, qbe, int32(_Ocopy), *(*int32)(unsafe.Pointer(a + 20)), *(*_Ref)(unsafe.Pointer(a + 28)), r, _Ref{})
			if (*_AClass)(unsafe.Pointer(a)).size > uint32(8) {
				r = s_rarg(tls, qbe, *(*int32)(unsafe.Pointer(a + 20 + 1*4)), bp+40, bp+44)
				x_emit(tls, qbe, int32(_Ocopy), *(*int32)(unsafe.Pointer(a + 20 + 1*4)), *(*_Ref)(unsafe.Pointer(a + 28 + 1*4)), r, _Ref{})
			}
		} else {
			x_emit(tls, qbe, int32(_Ocopy), int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)), (*_Ins)(unsafe.Pointer(i)).to, r, _Ref{})
		}
		goto _4
	_4:
		i += 16
		a += 40
	}
	v5 = _Ref{}
	v6 = *(*_Ref)(unsafe.Pointer(bp + 48))
	v7 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0xfffffff8>>3)))
	goto _8
_8:
	if !(v7 != 0) {
		x_emit(tls, qbe, int32(_Ocopy), int32(_Kl), *(*_Ref)(unsafe.Pointer(bp + 48)), _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_RAX)&0x1fffffff<<3,
		}, _Ref{})
	}
	return fa | s*int32(4)<<int32(12)
}

func s_split(tls *libc.TLS, qbe *QBE, fn uintptr, b uintptr) (r uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var bn, v2 uintptr
	var v1 _uint
	_, _, _ = bn, v1, v2
	(*_Fn)(unsafe.Pointer(fn)).nblk++
	bn = x_newblk(tls, qbe)
	(*_Blk)(unsafe.Pointer(bn)).nins = uint32((___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.x_insb))+uintptr(_NIns)*16) - int64(int64(qbe.x_curi))) / 16)
	x_idup(tls, qbe, bn+8, qbe.x_curi, uint64((*_Blk)(unsafe.Pointer(bn)).nins))
	qbe.x_curi = uintptr(unsafe.Pointer(&qbe.x_insb)) + uintptr(_NIns)*16
	v2 = b + 60
	*(*_uint)(unsafe.Pointer(v2))++
	v1 = *(*_uint)(unsafe.Pointer(v2))
	(*_Blk)(unsafe.Pointer(bn)).visit = v1
	x_strf(tls, qbe, bn+180, __ccgo_ts+372, libc.VaList(bp+8, b+180, (*_Blk)(unsafe.Pointer(b)).visit))
	(*_Blk)(unsafe.Pointer(bn)).loop = (*_Blk)(unsafe.Pointer(b)).loop
	(*_Blk)(unsafe.Pointer(bn)).link = (*_Blk)(unsafe.Pointer(b)).link
	(*_Blk)(unsafe.Pointer(b)).link = bn
	return bn
}

func s_chpred(tls *libc.TLS, qbe *QBE, b uintptr, bp uintptr, bp1 uintptr) {
	var a _uint
	var p uintptr
	_, _ = a, p
	p = (*_Blk)(unsafe.Pointer(b)).phi
	for {
		if !(p != 0) {
			break
		}
		a = uint32(0)
		for {
			if !(*(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).blk + uintptr(a)*8)) != bp) {
				break
			}
			if !(a+uint32(1) < (*_Phi)(unsafe.Pointer(p)).narg) {
				libc.X__assert_fail(tls, __ccgo_ts+3636, __ccgo_ts+7269, uint32(530), uintptr(unsafe.Pointer(&qbe.s___func__42)))
			}
			goto _2
		_2:
			a++
		}
		*(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).blk + uintptr(a)*8)) = bp1
		goto _1
	_1:
		p = (*_Phi)(unsafe.Pointer(p)).link
	}
}

func s_selvaarg(tls *libc.TLS, qbe *QBE, fn uintptr, b uintptr, i uintptr) {
	var ap, c, c16, c4, c8, loc, lreg, lstk, nr, r0, r1, v1, v2, v4 _Ref
	var b0, breg, bstk uintptr
	var isint, v3 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ap, b0, breg, bstk, c, c16, c4, c8, isint, loc, lreg, lstk, nr, r0, r1, v1, v2, v3, v4
	c4 = x_getcon(tls, qbe, int64(4), fn)
	c8 = x_getcon(tls, qbe, int64(8), fn)
	c16 = x_getcon(tls, qbe, int64(16), fn)
	ap = *(*_Ref)(unsafe.Pointer(i + 8))
	isint = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30))>>libc.Int32FromInt32(1) == 0)
	/* @b [...]
	       r0 =l add ap, (0 or 4)
	       nr =l loadsw r0
	       r1 =w cultw nr, (48 or 176)
	       jnz r1, @breg, @bstk
	   @breg
	       r0 =l add ap, 16
	       r1 =l loadl r0
	       lreg =l add r1, nr
	       r0 =w add nr, (8 or 16)
	       r1 =l add ap, (0 or 4)
	       storew r0, r1
	   @bstk
	       r0 =l add ap, 8
	       lstk =l loadl r0
	       r1 =l add lstk, 8
	       storel r1, r0
	   @b0
	       %loc =l phi @breg %lreg, @bstk %lstk
	       i->to =(i->cls) load %loc
	*/
	loc = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	x_emit(tls, qbe, int32(_Oload), int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)), (*_Ins)(unsafe.Pointer(i)).to, loc, _Ref{})
	b0 = s_split(tls, qbe, fn, b)
	(*_Blk)(unsafe.Pointer(b0)).jmp = (*_Blk)(unsafe.Pointer(b)).jmp
	(*_Blk)(unsafe.Pointer(b0)).s1 = (*_Blk)(unsafe.Pointer(b)).s1
	(*_Blk)(unsafe.Pointer(b0)).s2 = (*_Blk)(unsafe.Pointer(b)).s2
	if (*_Blk)(unsafe.Pointer(b)).s1 != 0 {
		s_chpred(tls, qbe, (*_Blk)(unsafe.Pointer(b)).s1, b, b0)
	}
	if (*_Blk)(unsafe.Pointer(b)).s2 != 0 && (*_Blk)(unsafe.Pointer(b)).s2 != (*_Blk)(unsafe.Pointer(b)).s1 {
		s_chpred(tls, qbe, (*_Blk)(unsafe.Pointer(b)).s2, b, b0)
	}
	lreg = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	nr = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	r0 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kw), fn)
	r1 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	x_emit(tls, qbe, int32(_Ostorew), int32(_Kw), _Ref{}, r0, r1)
	if isint != 0 {
		v1 = _Ref{
			__ccgo0: uint32(_RCon)&0x7<<0 | libc.Uint32FromInt32(1)&0x1fffffff<<3,
		}
	} else {
		v1 = c4
	}
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r1, ap, v1)
	if isint != 0 {
		v2 = c8
	} else {
		v2 = c16
	}
	x_emit(tls, qbe, int32(_Oadd), int32(_Kw), r0, nr, v2)
	r0 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	r1 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), lreg, r1, nr)
	x_emit(tls, qbe, int32(_Oload), int32(_Kl), r1, r0, _Ref{})
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r0, ap, c16)
	breg = s_split(tls, qbe, fn, b)
	(*_Blk)(unsafe.Pointer(breg)).jmp.type1 = int16(_Jjmp)
	(*_Blk)(unsafe.Pointer(breg)).s1 = b0
	lstk = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	r0 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	r1 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	x_emit(tls, qbe, int32(_Ostorel), int32(_Kw), _Ref{}, r1, r0)
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r1, lstk, c8)
	x_emit(tls, qbe, int32(_Oload), int32(_Kl), lstk, r0, _Ref{})
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r0, ap, c8)
	bstk = s_split(tls, qbe, fn, b)
	(*_Blk)(unsafe.Pointer(bstk)).jmp.type1 = int16(_Jjmp)
	(*_Blk)(unsafe.Pointer(bstk)).s1 = b0
	(*_Blk)(unsafe.Pointer(b0)).phi = x_alloc(tls, qbe, uint64(40))
	*(*_Phi)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b0)).phi)) = _Phi{
		to:   loc,
		arg:  x_vnew(tls, qbe, uint64(2), uint64(4), int32(_PFn)),
		blk:  x_vnew(tls, qbe, uint64(2), uint64(8), int32(_PFn)),
		narg: uint32(2),
		cls:  int32(_Kl),
	}
	*(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b0)).phi)).blk)) = bstk
	*(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b0)).phi)).blk + 1*8)) = breg
	*(*_Ref)(unsafe.Pointer((*_Phi)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b0)).phi)).arg)) = lstk
	*(*_Ref)(unsafe.Pointer((*_Phi)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b0)).phi)).arg + 1*4)) = lreg
	r0 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	r1 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kw), fn)
	(*_Blk)(unsafe.Pointer(b)).jmp.type1 = int16(_Jjnz)
	(*_Blk)(unsafe.Pointer(b)).jmp.arg = r1
	(*_Blk)(unsafe.Pointer(b)).s1 = breg
	(*_Blk)(unsafe.Pointer(b)).s2 = bstk
	if isint != 0 {
		v3 = int32(48)
	} else {
		v3 = int32(176)
	}
	c = x_getcon(tls, qbe, int64(v3), fn)
	x_emit(tls, qbe, int32(_Ocmpw)+int32(_Ciult), int32(_Kw), r1, nr, c)
	x_emit(tls, qbe, int32(_Oloadsw), int32(_Kl), nr, r0, _Ref{})
	if isint != 0 {
		v4 = _Ref{
			__ccgo0: uint32(_RCon)&0x7<<0 | libc.Uint32FromInt32(1)&0x1fffffff<<3,
		}
	} else {
		v4 = c4
	}
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r0, ap, v4)
}

func s_selvastart(tls *libc.TLS, qbe *QBE, fn uintptr, fa int32, ap _Ref) {
	var fp, gp, sp int32
	var r0, r1 _Ref
	_, _, _, _, _ = fp, gp, r0, r1, sp
	gp = fa >> int32(4) & int32(15) * int32(8)
	fp = int32(48) + fa>>int32(8)&int32(15)*int32(16)
	sp = fa >> int32(12)
	r0 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	r1 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	x_emit(tls, qbe, int32(_Ostorel), int32(_Kw), _Ref{}, r1, r0)
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r1, _Ref{
		__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_RBP)&0x1fffffff<<3,
	}, x_getcon(tls, qbe, int64(-int32(176)), fn))
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r0, ap, x_getcon(tls, qbe, int64(16), fn))
	r0 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	r1 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	x_emit(tls, qbe, int32(_Ostorel), int32(_Kw), _Ref{}, r1, r0)
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r1, _Ref{
		__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_RBP)&0x1fffffff<<3,
	}, x_getcon(tls, qbe, int64(int64(sp)), fn))
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r0, ap, x_getcon(tls, qbe, int64(8), fn))
	r0 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	x_emit(tls, qbe, int32(_Ostorew), int32(_Kw), _Ref{}, x_getcon(tls, qbe, int64(int64(fp)), fn), r0)
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r0, ap, x_getcon(tls, qbe, int64(4), fn))
	x_emit(tls, qbe, int32(_Ostorew), int32(_Kw), _Ref{}, x_getcon(tls, qbe, int64(int64(gp)), fn), ap)
}

func x_amd64_sysv_abi(tls *libc.TLS, qbe *QBE, fn uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var b, i, i0, ip, v3, v4, v6 uintptr
	var fa, n int32
	var _ /* ral at bp+0 */ uintptr
	_, _, _, _, _, _, _, _, _ = b, fa, i, i0, ip, n, v3, v4, v6
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		(*_Blk)(unsafe.Pointer(b)).visit = uint32(0)
		goto _1
	_1:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	/* lower parameters */
	b = (*_Fn)(unsafe.Pointer(fn)).start
	i = (*_Blk)(unsafe.Pointer(b)).ins
	for {
		if !(i < (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
			break
		}
		if !(uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Opar) <= uint32(int32(_Opare)-int32(_Opar))) {
			break
		}
		goto _2
	_2:
		i += 16
	}
	fa = s_selpar(tls, qbe, fn, (*_Blk)(unsafe.Pointer(b)).ins, i)
	n = int32(int64((*_Blk)(unsafe.Pointer(b)).nins) - (int64(int64(i))-int64((*_Blk)(unsafe.Pointer(b)).ins))/16 + (___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.x_insb))+uintptr(_NIns)*16)-int64(int64(qbe.x_curi)))/16)
	i0 = x_alloc(tls, qbe, uint64(uint64(n))*uint64(16))
	v3 = i0
	ip = v3
	ip = x_icpy(tls, qbe, v3, qbe.x_curi, uint64((___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.x_insb))+uintptr(_NIns)*16)-int64(int64(qbe.x_curi)))/16))
	ip = x_icpy(tls, qbe, ip, i, uint64((___predefined_ptrdiff_t((*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16)-int64(int64(i)))/16))
	(*_Blk)(unsafe.Pointer(b)).nins = uint32(uint32(n))
	(*_Blk)(unsafe.Pointer(b)).ins = i0
	/* lower calls, returns, and vararg instructions */
	*(*uintptr)(unsafe.Pointer(bp)) = uintptr(0)
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for cond := true; cond; cond = b != (*_Fn)(unsafe.Pointer(fn)).start {
		v4 = (*_Blk)(unsafe.Pointer(b)).link
		b = v4
		if !(v4 != 0) {
			b = (*_Fn)(unsafe.Pointer(fn)).start
		} /* do it last */
		if (*_Blk)(unsafe.Pointer(b)).visit != 0 {
			continue
		}
		qbe.x_curi = uintptr(unsafe.Pointer(&qbe.x_insb)) + uintptr(_NIns)*16
		s_selret(tls, qbe, b, fn)
		i = (*_Blk)(unsafe.Pointer(b)).ins + uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16
		for {
			if !(i != (*_Blk)(unsafe.Pointer(b)).ins) {
				break
			}
			i -= 16
			v6 = i
			switch int32(_uint(*(*uint32)(unsafe.Pointer(v6 + 0)) & 0x3fffffff >> 0)) {
			default:
				goto _7
			case int32(_Ocall):
				goto _8
			case int32(_Ovastart):
				goto _9
			case int32(_Ovaarg):
				goto _10
			case int32(_Oargc):
				goto _11
			case int32(_Oarg):
				goto _12
			}
			goto _13
		_7:
			x_emiti(tls, qbe, *(*_Ins)(unsafe.Pointer(i)))
			goto _13
		_8:
			i0 = i
		_16:
			if !(i0 > (*_Blk)(unsafe.Pointer(b)).ins) {
				goto _14
			}
			if !(uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i0 - libc.UintptrFromInt32(1)*16 + 0))&0x3fffffff>>0)))-uint32(_Oarg) <= uint32(int32(_Oargv)-int32(_Oarg))) {
				goto _14
			}
			goto _15
		_15:
			i0 -= 16
			goto _16
			goto _14
		_14:
			s_selcall(tls, qbe, fn, i0, i, bp)
			i = i0
			goto _13
		_9:
			s_selvastart(tls, qbe, fn, fa, *(*_Ref)(unsafe.Pointer(i + 8)))
			goto _13
		_10:
			s_selvaarg(tls, qbe, fn, b, i)
			goto _13
		_12:
		_11:
			x_die_(tls, qbe, __ccgo_ts+7269, __ccgo_ts+4061, 0)
		_13:
			goto _5
		_5:
		}
		if b == (*_Fn)(unsafe.Pointer(fn)).start {
			for {
				if !(*(*uintptr)(unsafe.Pointer(bp)) != 0) {
					break
				}
				x_emiti(tls, qbe, (*_RAlloc)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).i)
				goto _17
			_17:
				*(*uintptr)(unsafe.Pointer(bp)) = (*_RAlloc)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).link
			}
		}
		(*_Blk)(unsafe.Pointer(b)).nins = uint32((___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.x_insb))+uintptr(_NIns)*16) - int64(int64(qbe.x_curi))) / 16)
		x_idup(tls, qbe, b+8, qbe.x_curi, uint64((*_Blk)(unsafe.Pointer(b)).nins))
	}
	if qbe.x_debug[int32('A')] != 0 {
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+7443, 0)
		x_printfn(tls, qbe, fn, libc.Xstderr)
	}
}

const m_INT32_MAX = 2147483647

/* Copyright (C) 1992-2022 Free Software Foundation, Inc.

This file is part of GCC.

GCC is free software; you can redistribute it and/or modify it under
the terms of the GNU General Public License as published by the Free
Software Foundation; either version 3, or (at your option) any later
version.

GCC is distributed in the hope that it will be useful, but WITHOUT ANY
WARRANTY; without even the implied warranty of MERCHANTABILITY or
FITNESS FOR A PARTICULAR PURPOSE.  See the GNU General Public License
for more details.

Under Section 7 of GPL version 3, you are granted additional
permissions described in the GCC Runtime Library Exception, version
3.1, as published by the Free Software Foundation.

You should have received a copy of the GNU General Public License and
a copy of the GCC Runtime Library Exception along with this program;
see the files COPYING3 and COPYING.RUNTIME respectively.  If not, see
<http://www.gnu.org/licenses/>.  */

/* This administrivia gets added to the beginning of limits.h
   if the system has its own version of limits.h.  */

/* We use _GCC_LIMITS_H_ because we want this not to match
   any macros that the system's limits.h uses for its own purposes.  */

/* For x86_64, do the following:
 *
 * - check that constants are used only in
 *   places allowed
 * - ensure immediates always fit in 32b
 * - expose machine register contraints
 *   on instructions like division.
 * - implement fast locals (the streak of
 *   constant allocX in the first basic block)
 * - recognize complex addressing modes
 *
 * Invariant: the use counts that are used
 *            in sel() must be sound.  This
 *            is not so trivial, maybe the
 *            dce should be moved out...
 */

type _ANum = struct {
	n int8
	l int8
	r int8
	i uintptr
}

type _ANum1 = struct {
	n int8
	l int8
	r int8
	i uintptr
}

func s_noimm(tls *libc.TLS, qbe *QBE, _r _Ref, fn uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var val _int64_t
	var v1, v2, v3 _Ref
	var v4, v6 int32
	_, _, _, _, _, _ = val, v1, v2, v3, v4, v6
	v1 = *(*_Ref)(unsafe.Pointer(bp))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	if v6 != int32(_RCon) {
		return 0
	}
	switch (*(*_Con)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*32))).type1 {
	case int32(_CAddr):
		/* we only support the 'small'
		 * code model of the ABI, this
		 * means that we can always
		 * address data with 32bits
		 */
		return 0
	case int32(_CBits):
		val = *(*_int64_t)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*32 + 16))
		return libc.BoolInt32(val < int64(-libc.Int32FromInt32(2147483647)-libc.Int32FromInt32(1)) || val > int64(libc.Int32FromInt32(m_INT32_MAX)))
	default:
		x_die_(tls, qbe, __ccgo_ts+7467, __ccgo_ts+7480, 0)
	}
	return r
}

func s_rslot(tls *libc.TLS, qbe *QBE, _r _Ref, fn uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var v1, v2, v3 _Ref
	var v4, v6 int32
	_, _, _, _, _ = v1, v2, v3, v4, v6
	v1 = *(*_Ref)(unsafe.Pointer(bp))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	if v6 != int32(_RTmp) {
		return -int32(1)
	}
	return (*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*192))).slot
}

func s_hascon(tls *libc.TLS, qbe *QBE, _r _Ref, pc uintptr, fn uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var v1, v2, v3 _Ref
	var v4, v6 int32
	_, _, _, _, _ = v1, v2, v3, v4, v6
	v1 = *(*_Ref)(unsafe.Pointer(bp))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	switch v6 {
	case int32(_RCon):
		*(*uintptr)(unsafe.Pointer(pc)) = (*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*32
		return int32(1)
	case int32(_RMem):
		*(*uintptr)(unsafe.Pointer(pc)) = (*_Fn)(unsafe.Pointer(fn)).mem + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*48
		return int32(1)
	default:
		return 0
	}
	return r
}

func s_fixarg(tls *libc.TLS, qbe *QBE, r uintptr, k int32, i uintptr, fn uintptr) {
	bp := tls.Alloc(160)
	defer tls.Free(160)
	var m, v12 uintptr
	var n, op, s, v11, v13, v17, v19, v2, v24, v26, v32, v34, v38, v6, v8 int32
	var r1, r2, r3, v1, v14, v15, v16, v21, v22, v23, v29, v3, v30, v31, v36, v37, v4, v5 _Ref
	var v10, v28 bool
	var _ /* a at bp+32 */ _Addr
	var _ /* buf at bp+0 */ [32]int8
	var _ /* c at bp+112 */ uintptr
	var _ /* cc at bp+80 */ _Con
	var _ /* r0 at bp+120 */ _Ref
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = m, n, op, r1, r2, r3, s, v1, v10, v11, v12, v13, v14, v15, v16, v17, v19, v2, v21, v22, v23, v24, v26, v28, v29, v3, v30, v31, v32, v34, v36, v37, v38, v4, v5, v6, v8
	v1 = *(*_Ref)(unsafe.Pointer(r))
	*(*_Ref)(unsafe.Pointer(bp + 120)) = v1
	r1 = v1
	s = s_rslot(tls, qbe, *(*_Ref)(unsafe.Pointer(bp + 120)), fn)
	if i != 0 {
		v2 = int32(_uint(*(*uint32)(unsafe.Pointer(i + 0)) & 0x3fffffff >> 0))
	} else {
		v2 = int32(_Ocopy)
	}
	op = v2
	if v10 = k>>int32(1) == int32(1); v10 {
		v3 = *(*_Ref)(unsafe.Pointer(bp + 120))
		v4 = v3
		v5 = _Ref{}
		v6 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0))&0xfffffff8>>3)))
		goto _7
	_7:
		if v6 != 0 {
			v8 = -int32(1)
			goto _9
		}
		v8 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0)) & 0x7 >> 0))
		goto _9
	_9:
	}
	if v10 && v8 == int32(_RCon) {
		/* load floating points from memory
		 * slots, they can't be used as
		 * immediates
		 */
		r1 = _Ref{
			__ccgo0: uint32(_RMem)&0x7<<0 | uint32((*_Fn)(unsafe.Pointer(fn)).nmem)&0x1fffffff<<3,
		}
		v12 = fn + 40
		*(*int32)(unsafe.Pointer(v12))++
		v11 = *(*int32)(unsafe.Pointer(v12))
		x_vgrow(tls, qbe, fn+24, uint64(v11))
		libc.Xmemset(tls, bp+32, 0, uint64(48))
		(*(*_Addr)(unsafe.Pointer(bp + 32))).offset.type1 = int32(_CAddr)
		if k&int32(1) != 0 {
			v13 = int32(8)
		} else {
			v13 = int32(4)
		}
		n = x_stashbits(tls, qbe, (*_Fn)(unsafe.Pointer(fn)).con+uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 120 + 0))&0xfffffff8>>3)))*32+16, v13)
		libc.Xsprintf(tls, bp, __ccgo_ts+7497, libc.VaList(bp+136, uintptr(unsafe.Pointer(&qbe.x_T))+136, n))
		(*(*_Addr)(unsafe.Pointer(bp + 32))).offset.sym.id = x_intern(tls, qbe, bp)
		*(*_Mem)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).mem + uintptr((*_Fn)(unsafe.Pointer(fn)).nmem-int32(1))*48)) = *(*_Addr)(unsafe.Pointer(bp + 32))
	} else {
		if op != int32(_Ocopy) && k == int32(_Kl) && s_noimm(tls, qbe, *(*_Ref)(unsafe.Pointer(bp + 120)), fn) != 0 {
			/* load constants that do not fit in
			 * a 32bit signed integer into a
			 * long temporary
			 */
			r1 = x_newtmp(tls, qbe, __ccgo_ts+401, int32(_Kl), fn)
			x_emit(tls, qbe, int32(_Ocopy), int32(_Kl), r1, *(*_Ref)(unsafe.Pointer(bp + 120)), _Ref{})
		} else {
			if s != -int32(1) {
				/* load fast locals' addresses into
				 * temporaries right before the
				 * instruction
				 */
				r1 = x_newtmp(tls, qbe, __ccgo_ts+401, int32(_Kl), fn)
				x_emit(tls, qbe, int32(_Oaddr), int32(_Kl), r1, _Ref{
					__ccgo0: uint32(_RSlot)&0x7<<0 | uint32(s&libc.Int32FromInt32(0x1fffffff))&0x1fffffff<<3,
				}, _Ref{})
			} else {
				if qbe.x_T.apple != 0 && s_hascon(tls, qbe, *(*_Ref)(unsafe.Pointer(bp + 120)), bp+112, fn) != 0 && (*_Con)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 112)))).type1 == int32(_CAddr) && (*_Con)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 112)))).sym.type1 == int32(_SThr) {
					r1 = x_newtmp(tls, qbe, __ccgo_ts+401, int32(_Kl), fn)
					if *(*_int64_t)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 112)) + 16)) != 0 {
						r2 = x_newtmp(tls, qbe, __ccgo_ts+401, int32(_Kl), fn)
						*(*_Con)(unsafe.Pointer(bp + 80)) = _Con{
							type1: int32(_CBits),
						}
						*(*_int64_t)(unsafe.Pointer(bp + 80 + 16)) = *(*_int64_t)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 112)) + 16))
						r3 = x_newcon(tls, qbe, bp+80, fn)
						x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r1, r2, r3)
					} else {
						r2 = r1
					}
					x_emit(tls, qbe, int32(_Ocopy), int32(_Kl), r2, _Ref{
						__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_RAX)&0x1fffffff<<3,
					}, _Ref{})
					r2 = x_newtmp(tls, qbe, __ccgo_ts+401, int32(_Kl), fn)
					r3 = x_newtmp(tls, qbe, __ccgo_ts+401, int32(_Kl), fn)
					x_emit(tls, qbe, int32(_Ocall), 0, _Ref{}, r3, _Ref{
						__ccgo0: uint32(_RCall)&0x7<<0 | libc.Uint32FromInt32(17)&0x1fffffff<<3,
					})
					x_emit(tls, qbe, int32(_Ocopy), int32(_Kl), _Ref{
						__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_RDI)&0x1fffffff<<3,
					}, r2, _Ref{})
					x_emit(tls, qbe, int32(_Oload), int32(_Kl), r3, r2, _Ref{})
					*(*_Con)(unsafe.Pointer(bp + 80)) = *(*_Con)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 112))))
					*(*_int64_t)(unsafe.Pointer(bp + 80 + 16)) = 0
					r3 = x_newcon(tls, qbe, bp+80, fn)
					x_emit(tls, qbe, int32(_Oload), int32(_Kl), r2, r3, _Ref{})
					v14 = *(*_Ref)(unsafe.Pointer(bp + 120))
					v15 = v14
					v16 = _Ref{}
					v17 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0xfffffff8>>3)))
					goto _18
				_18:
					if v17 != 0 {
						v19 = -int32(1)
						goto _20
					}
					v19 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v14)) + 0)) & 0x7 >> 0))
					goto _20
				_20:
					if v19 == int32(_RMem) {
						m = (*_Fn)(unsafe.Pointer(fn)).mem + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 120 + 0))&0xfffffff8>>3)))*48
						(*_Addr)(unsafe.Pointer(m)).offset.type1 = int32(_CUndef)
						(*_Addr)(unsafe.Pointer(m)).base = r1
						r1 = *(*_Ref)(unsafe.Pointer(bp + 120))
					}
				} else {
					if v28 = !(uint32(op)-uint32(_Ostoreb) <= uint32(int32(_Ostored)-int32(_Ostoreb)) && r == i+8+1*4) && !(uint32(op)-uint32(_Oloadsb) <= uint32(int32(_Oload)-int32(_Oloadsb))) && op != int32(_Ocall); v28 {
						v21 = *(*_Ref)(unsafe.Pointer(bp + 120))
						v22 = v21
						v23 = _Ref{}
						v24 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v22)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v23)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v22)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v23)) + 0))&0xfffffff8>>3)))
						goto _25
					_25:
						if v24 != 0 {
							v26 = -int32(1)
							goto _27
						}
						v26 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v21)) + 0)) & 0x7 >> 0))
						goto _27
					_27:
					}
					if v28 && v26 == int32(_RCon) && (*(*_Con)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 120 + 0))&0xfffffff8>>3)))*32))).type1 == int32(_CAddr) {
						/* apple as does not support 32-bit
						 * absolute addressing, use a rip-
						 * relative leaq instead
						 */
						r1 = x_newtmp(tls, qbe, __ccgo_ts+401, int32(_Kl), fn)
						x_emit(tls, qbe, int32(_Oaddr), int32(_Kl), r1, *(*_Ref)(unsafe.Pointer(bp + 120)), _Ref{})
					} else {
						v29 = *(*_Ref)(unsafe.Pointer(bp + 120))
						v30 = v29
						v31 = _Ref{}
						v32 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v30)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v31)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v30)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v31)) + 0))&0xfffffff8>>3)))
						goto _33
					_33:
						if v32 != 0 {
							v34 = -int32(1)
							goto _35
						}
						v34 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v29)) + 0)) & 0x7 >> 0))
						goto _35
					_35:
						if v34 == int32(_RMem) {
							/* eliminate memory operands of
							 * the form $foo(%rip, ...)
							 */
							m = (*_Fn)(unsafe.Pointer(fn)).mem + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 120 + 0))&0xfffffff8>>3)))*48
							v36 = (*_Addr)(unsafe.Pointer(m)).base
							v37 = _Ref{}
							v38 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v36)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v37)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v36)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v37)) + 0))&0xfffffff8>>3)))
							goto _39
						_39:
							if v38 != 0 {
								if (*_Addr)(unsafe.Pointer(m)).offset.type1 == int32(_CAddr) {
									*(*_Ref)(unsafe.Pointer(bp + 120)) = x_newtmp(tls, qbe, __ccgo_ts+401, int32(_Kl), fn)
									x_emit(tls, qbe, int32(_Oaddr), int32(_Kl), *(*_Ref)(unsafe.Pointer(bp + 120)), x_newcon(tls, qbe, m, fn), _Ref{})
									(*_Addr)(unsafe.Pointer(m)).offset.type1 = int32(_CUndef)
									(*_Addr)(unsafe.Pointer(m)).base = *(*_Ref)(unsafe.Pointer(bp + 120))
								}
							}
						}
					}
				}
			}
		}
	}
	*(*_Ref)(unsafe.Pointer(r)) = r1
}

func s_seladdr(tls *libc.TLS, qbe *QBE, r uintptr, an uintptr, fn uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var v1, v12, v13, v16, v17, v18, v2, v3, v8, v9 _Ref
	var v10, v14, v19, v21, v24, v4, v6 int32
	var v23 bool
	var v25 uintptr
	var _ /* a at bp+0 */ _Addr
	var _ /* r0 at bp+48 */ _Ref
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = v1, v10, v12, v13, v14, v16, v17, v18, v19, v2, v21, v23, v24, v25, v3, v4, v6, v8, v9
	*(*_Ref)(unsafe.Pointer(bp + 48)) = *(*_Ref)(unsafe.Pointer(r))
	v1 = *(*_Ref)(unsafe.Pointer(bp + 48))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	if v6 == int32(_RTmp) {
		libc.Xmemset(tls, bp, 0, uint64(48))
		if !(s_amatch(tls, qbe, bp, *(*_Ref)(unsafe.Pointer(bp + 48)), int32((*(*_ANum)(unsafe.Pointer(an + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 48 + 0))&0xfffffff8>>3)))*16))).n), an, fn) != 0) {
			return
		}
		v8 = (*(*_Addr)(unsafe.Pointer(bp))).base
		v9 = _Ref{}
		v10 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0xfffffff8>>3)))
		goto _11
	_11:
		if !(v10 != 0) {
			if (*(*_Addr)(unsafe.Pointer(bp))).offset.type1 == int32(_CAddr) {
				/* apple as does not support
				 * $foo(%r0, %r1, M); try to
				 * rewrite it or bail out if
				 * impossible
				 */
				v12 = (*(*_Addr)(unsafe.Pointer(bp))).index
				v13 = _Ref{}
				v14 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v12)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v13)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v12)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v13)) + 0))&0xfffffff8>>3)))
				goto _15
			_15:
				if v23 = !(v14 != 0); !v23 {
					v16 = (*(*_Addr)(unsafe.Pointer(bp))).base
					v17 = v16
					v18 = _Ref{}
					v19 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v17)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v18)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v17)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v18)) + 0))&0xfffffff8>>3)))
					goto _20
				_20:
					if v19 != 0 {
						v21 = -int32(1)
						goto _22
					}
					v21 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0)) & 0x7 >> 0))
					goto _22
				_22:
				}
				if v23 || v21 != int32(_RTmp) {
					return
				} else {
					(*(*_Addr)(unsafe.Pointer(bp))).index = (*(*_Addr)(unsafe.Pointer(bp))).base
					(*(*_Addr)(unsafe.Pointer(bp))).scale = int32(1)
					(*(*_Addr)(unsafe.Pointer(bp))).base = _Ref{}
				}
			}
		}
		x_chuse(tls, qbe, *(*_Ref)(unsafe.Pointer(bp + 48)), -int32(1), fn)
		v25 = fn + 40
		*(*int32)(unsafe.Pointer(v25))++
		v24 = *(*int32)(unsafe.Pointer(v25))
		x_vgrow(tls, qbe, fn+24, uint64(v24))
		*(*_Mem)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).mem + uintptr((*_Fn)(unsafe.Pointer(fn)).nmem-int32(1))*48)) = *(*_Addr)(unsafe.Pointer(bp))
		x_chuse(tls, qbe, (*(*_Addr)(unsafe.Pointer(bp))).base, +libc.Int32FromInt32(1), fn)
		x_chuse(tls, qbe, (*(*_Addr)(unsafe.Pointer(bp))).index, +libc.Int32FromInt32(1), fn)
		*(*_Ref)(unsafe.Pointer(r)) = _Ref{
			__ccgo0: uint32(_RMem)&0x7<<0 | uint32((*_Fn)(unsafe.Pointer(fn)).nmem-libc.Int32FromInt32(1))&0x1fffffff<<3,
		}
	}
}

func s_cmpswap(tls *libc.TLS, qbe *QBE, arg uintptr, op int32) (r int32) {
	var v1, v2, v3 _Ref
	var v4, v6 int32
	_, _, _, _, _ = v1, v2, v3, v4, v6
	switch op {
	case int32(_NCmpI) + int32(_Cflt):
		fallthrough
	case int32(_NCmpI) + int32(_Cfle):
		return int32(1)
	case int32(_NCmpI) + int32(_Cfgt):
		fallthrough
	case int32(_NCmpI) + int32(_Cfge):
		return 0
	}
	v1 = *(*_Ref)(unsafe.Pointer(arg))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	return libc.BoolInt32(v6 == int32(_RCon))
}

func s_selcmp(tls *libc.TLS, qbe *QBE, arg uintptr, k int32, swap int32, fn uintptr) {
	var icmp uintptr
	var r, v1, v2, v3 _Ref
	var v4, v6 int32
	_, _, _, _, _, _, _ = icmp, r, v1, v2, v3, v4, v6
	if swap != 0 {
		r = *(*_Ref)(unsafe.Pointer(arg + 1*4))
		*(*_Ref)(unsafe.Pointer(arg + 1*4)) = *(*_Ref)(unsafe.Pointer(arg))
		*(*_Ref)(unsafe.Pointer(arg)) = r
	}
	x_emit(tls, qbe, int32(_Oxcmp), k, _Ref{}, *(*_Ref)(unsafe.Pointer(arg + 1*4)), *(*_Ref)(unsafe.Pointer(arg)))
	icmp = qbe.x_curi
	v1 = *(*_Ref)(unsafe.Pointer(arg))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	if v6 == int32(_RCon) {
		if !(k != int32(_Kw)) {
			libc.X__assert_fail(tls, __ccgo_ts+7506, __ccgo_ts+7467, uint32(235), uintptr(unsafe.Pointer(&qbe.s___func__217)))
		}
		*(*_Ref)(unsafe.Pointer(icmp + 8 + 1*4)) = x_newtmp(tls, qbe, __ccgo_ts+401, k, fn)
		x_emit(tls, qbe, int32(_Ocopy), k, *(*_Ref)(unsafe.Pointer(icmp + 8 + 1*4)), *(*_Ref)(unsafe.Pointer(arg)), _Ref{})
		s_fixarg(tls, qbe, qbe.x_curi+8, k, qbe.x_curi, fn)
	}
	s_fixarg(tls, qbe, icmp+8, k, icmp, fn)
	s_fixarg(tls, qbe, icmp+8+1*4, k, icmp, fn)
}

func s_sel(tls *libc.TLS, qbe *QBE, _i _Ins, an uintptr, fn uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	*(*_Ins)(unsafe.Pointer(bp)) = _i
	var i0, i1, v73, v82 uintptr
	var j, k, sh, swap, v4, v53, v55, v6, v60, v62, v67, v69, v78, v80 int32
	var r1, v1, v2, v3, v50, v51, v52, v57, v58, v59, v64, v65, v66, v75, v76, v77 _Ref
	var tmp [7]_Ref
	var v83 bool
	var _ /* kc at bp+24 */ int32
	var _ /* r0 at bp+16 */ _Ref
	var _ /* x at bp+20 */ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = i0, i1, j, k, r1, sh, swap, tmp, v1, v2, v3, v4, v50, v51, v52, v53, v55, v57, v58, v59, v6, v60, v62, v64, v65, v66, v67, v69, v73, v75, v76, v77, v78, v80, v82, v83
	v1 = (*(*_Ins)(unsafe.Pointer(bp))).to
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	if v6 == int32(_RTmp) {
		if !(x_isreg(tls, qbe, (*(*_Ins)(unsafe.Pointer(bp))).to) != 0) && !(x_isreg(tls, qbe, *(*_Ref)(unsafe.Pointer(bp + 8))) != 0) && !(x_isreg(tls, qbe, *(*_Ref)(unsafe.Pointer(bp + 8 + 1*4))) != 0) {
			if (*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 4 + 0))&0xfffffff8>>3)))*192))).nuse == uint32(0) {
				x_chuse(tls, qbe, *(*_Ref)(unsafe.Pointer(bp + 8)), -int32(1), fn)
				x_chuse(tls, qbe, *(*_Ref)(unsafe.Pointer(bp + 8 + 1*4)), -int32(1), fn)
				return
			}
		}
	}
	i0 = qbe.x_curi
	k = int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0)) & 0xc0000000 >> 30))
	switch int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0)) & 0x3fffffff >> 0)) {
	case int32(_Ourem):
		goto _8
	case int32(_Oudiv):
		goto _9
	case int32(_Orem):
		goto _10
	case int32(_Odiv):
		goto _11
	case int32(_Oshl):
		goto _12
	case int32(_Oshr):
		goto _13
	case int32(_Osar):
		goto _14
	case int32(_Ouwtof):
		goto _15
	case int32(_Oultof):
		goto _16
	case int32(_Ostoui):
		goto _17
	case int32(_Odtoui):
		goto _18
	case int32(_Onop):
		goto _19
	case int32(_Ostoreb):
		goto _20
	case int32(_Ostoreh):
		goto _21
	case int32(_Ostorew):
		goto _22
	case int32(_Ostorel):
		goto _23
	case int32(_Ostores):
		goto _24
	case int32(_Ostored):
		goto _25
	case int32(_Ocast):
		goto _26
	case int32(_Otruncd):
		goto _27
	case int32(_Oexts):
		goto _28
	case int32(_Osltof):
		goto _29
	case int32(_Oswtof):
		goto _30
	case int32(_Odtosi):
		goto _31
	case int32(_Ostosi):
		goto _32
	case int32(_Oxtest):
		goto _33
	case int32(_Oxor):
		goto _34
	case int32(_Oor):
		goto _35
	case int32(_Oand):
		goto _36
	case int32(_Omul):
		goto _37
	case int32(_Oneg):
		goto _38
	case int32(_Osub):
		goto _39
	case int32(_Oadd):
		goto _40
	case int32(_Ocopy):
		goto _41
	case int32(_Osalloc):
		goto _42
	case int32(_Ocall):
		goto _43
	case int32(_Odbgloc):
		goto _44
	case int32(_Oalloc16):
		goto _45
	case int32(_Oalloc8):
		goto _46
	case int32(_Oalloc4):
		goto _47
	default:
		goto _48
	}
	goto _49
_11:
_10:
_9:
_8:
	if k>>int32(1) == int32(1) {
		goto Emit
	}
	if int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0x3fffffff>>0)) == int32(_Odiv) || int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0x3fffffff>>0)) == int32(_Oudiv) {
		*(*_Ref)(unsafe.Pointer(bp + 16)) = _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_RAX)&0x1fffffff<<3,
		}
		r1 = _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_RDX)&0x1fffffff<<3,
		}
	} else {
		*(*_Ref)(unsafe.Pointer(bp + 16)) = _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_RDX)&0x1fffffff<<3,
		}
		r1 = _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_RAX)&0x1fffffff<<3,
		}
	}
	x_emit(tls, qbe, int32(_Ocopy), k, (*(*_Ins)(unsafe.Pointer(bp))).to, *(*_Ref)(unsafe.Pointer(bp + 16)), _Ref{})
	x_emit(tls, qbe, int32(_Ocopy), k, _Ref{}, r1, _Ref{})
	v50 = *(*_Ref)(unsafe.Pointer(bp + 8 + 1*4))
	v51 = v50
	v52 = _Ref{}
	v53 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v51)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v52)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v51)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v52)) + 0))&0xfffffff8>>3)))
	goto _54
_54:
	if v53 != 0 {
		v55 = -int32(1)
		goto _56
	}
	v55 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v50)) + 0)) & 0x7 >> 0))
	goto _56
_56:
	if v55 == int32(_RCon) {
		/* immediates not allowed for
		 * divisions in x86
		 */
		*(*_Ref)(unsafe.Pointer(bp + 16)) = x_newtmp(tls, qbe, __ccgo_ts+401, k, fn)
	} else {
		*(*_Ref)(unsafe.Pointer(bp + 16)) = *(*_Ref)(unsafe.Pointer(bp + 8 + 1*4))
	}
	if (*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 16 + 0))&0xfffffff8>>3)))*192))).slot != -int32(1) {
		x_err(tls, qbe, __ccgo_ts+7514, libc.VaList(bp+40, (*_Fn)(unsafe.Pointer(fn)).tmp+uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 16 + 0))&0xfffffff8>>3)))*192, qbe.x_optab[int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0x3fffffff>>0))].name))
	}
	if int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0x3fffffff>>0)) == int32(_Odiv) || int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0x3fffffff>>0)) == int32(_Orem) {
		x_emit(tls, qbe, int32(_Oxidiv), k, _Ref{}, *(*_Ref)(unsafe.Pointer(bp + 16)), _Ref{})
		x_emit(tls, qbe, int32(_Osign), k, _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_RDX)&0x1fffffff<<3,
		}, _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_RAX)&0x1fffffff<<3,
		}, _Ref{})
	} else {
		x_emit(tls, qbe, int32(_Oxdiv), k, _Ref{}, *(*_Ref)(unsafe.Pointer(bp + 16)), _Ref{})
		x_emit(tls, qbe, int32(_Ocopy), k, _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_RDX)&0x1fffffff<<3,
		}, _Ref{
			__ccgo0: uint32(_RCon)&0x7<<0 | libc.Uint32FromInt32(1)&0x1fffffff<<3,
		}, _Ref{})
	}
	x_emit(tls, qbe, int32(_Ocopy), k, _Ref{
		__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_RAX)&0x1fffffff<<3,
	}, *(*_Ref)(unsafe.Pointer(bp + 8)), _Ref{})
	s_fixarg(tls, qbe, qbe.x_curi+8, k, qbe.x_curi, fn)
	v57 = *(*_Ref)(unsafe.Pointer(bp + 8 + 1*4))
	v58 = v57
	v59 = _Ref{}
	v60 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v58)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v59)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v58)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v59)) + 0))&0xfffffff8>>3)))
	goto _61
_61:
	if v60 != 0 {
		v62 = -int32(1)
		goto _63
	}
	v62 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v57)) + 0)) & 0x7 >> 0))
	goto _63
_63:
	if v62 == int32(_RCon) {
		x_emit(tls, qbe, int32(_Ocopy), k, *(*_Ref)(unsafe.Pointer(bp + 16)), *(*_Ref)(unsafe.Pointer(bp + 8 + 1*4)), _Ref{})
	}
	goto _49
_14:
_13:
_12:
	*(*_Ref)(unsafe.Pointer(bp + 16)) = *(*_Ref)(unsafe.Pointer(bp + 8 + 1*4))
	v64 = *(*_Ref)(unsafe.Pointer(bp + 16))
	v65 = v64
	v66 = _Ref{}
	v67 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v65)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v66)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v65)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v66)) + 0))&0xfffffff8>>3)))
	goto _68
_68:
	if v67 != 0 {
		v69 = -int32(1)
		goto _70
	}
	v69 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v64)) + 0)) & 0x7 >> 0))
	goto _70
_70:
	if v69 == int32(_RCon) {
		goto Emit
	}
	if (*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 16 + 0))&0xfffffff8>>3)))*192))).slot != -int32(1) {
		x_err(tls, qbe, __ccgo_ts+7514, libc.VaList(bp+40, (*_Fn)(unsafe.Pointer(fn)).tmp+uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 16 + 0))&0xfffffff8>>3)))*192, qbe.x_optab[int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0x3fffffff>>0))].name))
	}
	*(*_Ref)(unsafe.Pointer(bp + 8 + 1*4)) = _Ref{
		__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_RCX)&0x1fffffff<<3,
	}
	x_emit(tls, qbe, int32(_Ocopy), int32(_Kw), _Ref{}, _Ref{
		__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_RCX)&0x1fffffff<<3,
	}, _Ref{})
	x_emiti(tls, qbe, *(*_Ins)(unsafe.Pointer(bp)))
	i1 = qbe.x_curi
	x_emit(tls, qbe, int32(_Ocopy), int32(_Kw), _Ref{
		__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_RCX)&0x1fffffff<<3,
	}, *(*_Ref)(unsafe.Pointer(bp + 16)), _Ref{})
	s_fixarg(tls, qbe, i1+8, x_argcls(tls, qbe, bp, 0), i1, fn)
	goto _49
_15:
	*(*_Ref)(unsafe.Pointer(bp + 16)) = x_newtmp(tls, qbe, __ccgo_ts+7543, int32(_Kl), fn)
	x_emit(tls, qbe, int32(_Osltof), k, (*(*_Ins)(unsafe.Pointer(bp))).to, *(*_Ref)(unsafe.Pointer(bp + 16)), _Ref{})
	x_emit(tls, qbe, int32(_Oextuw), int32(_Kl), *(*_Ref)(unsafe.Pointer(bp + 16)), *(*_Ref)(unsafe.Pointer(bp + 8)), _Ref{})
	s_fixarg(tls, qbe, qbe.x_curi+8, k, qbe.x_curi, fn)
	goto _49
_16:
	/* %mask =l and %arg.0, 1
	 * %isbig =l shr %arg.0, 63
	 * %divided =l shr %arg.0, %isbig
	 * %or =l or %mask, %divided
	 * %float =d sltof %or
	 * %cast =l cast %float
	 * %addend =l shl %isbig, 52
	 * %sum =l add %cast, %addend
	 * %result =d cast %sum
	 */
	*(*_Ref)(unsafe.Pointer(bp + 16)) = x_newtmp(tls, qbe, __ccgo_ts+7543, k, fn)
	if k == int32(_Ks) {
		*(*int32)(unsafe.Pointer(bp + 24)) = int32(_Kw)
		sh = libc.Int32FromInt32(23)
	} else {
		*(*int32)(unsafe.Pointer(bp + 24)) = int32(_Kl)
		sh = libc.Int32FromInt32(52)
	}
	j = 0
	for {
		if !(j < int32(4)) {
			break
		}
		tmp[j] = x_newtmp(tls, qbe, __ccgo_ts+7543, int32(_Kl), fn)
		goto _71
	_71:
		j++
	}
	for {
		if !(j < int32(7)) {
			break
		}
		tmp[j] = x_newtmp(tls, qbe, __ccgo_ts+7543, *(*int32)(unsafe.Pointer(bp + 24)), fn)
		goto _72
	_72:
		j++
	}
	x_emit(tls, qbe, int32(_Ocast), k, (*(*_Ins)(unsafe.Pointer(bp))).to, tmp[int32(6)], _Ref{})
	x_emit(tls, qbe, int32(_Oadd), *(*int32)(unsafe.Pointer(bp + 24)), tmp[int32(6)], tmp[int32(4)], tmp[int32(5)])
	x_emit(tls, qbe, int32(_Oshl), *(*int32)(unsafe.Pointer(bp + 24)), tmp[int32(5)], tmp[int32(1)], x_getcon(tls, qbe, int64(int64(sh)), fn))
	x_emit(tls, qbe, int32(_Ocast), *(*int32)(unsafe.Pointer(bp + 24)), tmp[int32(4)], *(*_Ref)(unsafe.Pointer(bp + 16)), _Ref{})
	x_emit(tls, qbe, int32(_Osltof), k, *(*_Ref)(unsafe.Pointer(bp + 16)), tmp[int32(3)], _Ref{})
	x_emit(tls, qbe, int32(_Oor), int32(_Kl), tmp[int32(3)], tmp[0], tmp[int32(2)])
	x_emit(tls, qbe, int32(_Oshr), int32(_Kl), tmp[int32(2)], *(*_Ref)(unsafe.Pointer(bp + 8)), tmp[int32(1)])
	v73 = qbe.x_curi
	qbe.x_curi += 16
	s_sel(tls, qbe, *(*_Ins)(unsafe.Pointer(v73)), uintptr(0), fn)
	x_emit(tls, qbe, int32(_Oshr), int32(_Kl), tmp[int32(1)], *(*_Ref)(unsafe.Pointer(bp + 8)), x_getcon(tls, qbe, int64(63), fn))
	s_fixarg(tls, qbe, qbe.x_curi+8, int32(_Kl), qbe.x_curi, fn)
	x_emit(tls, qbe, int32(_Oand), int32(_Kl), tmp[0], *(*_Ref)(unsafe.Pointer(bp + 8)), x_getcon(tls, qbe, int64(1), fn))
	s_fixarg(tls, qbe, qbe.x_curi+8, int32(_Kl), qbe.x_curi, fn)
	goto _49
_17:
	libc.SetBitFieldPtr32Uint32(bp+0, uint32(_Ostosi), 0, 0x3fffffff)
	*(*int32)(unsafe.Pointer(bp + 24)) = int32(_Ks)
	tmp[int32(4)] = x_getcon(tls, qbe, libc.Int64FromUint32(0xdf000000), fn)
	goto Oftoui
_18:
	libc.SetBitFieldPtr32Uint32(bp+0, uint32(_Odtosi), 0, 0x3fffffff)
	*(*int32)(unsafe.Pointer(bp + 24)) = int32(_Kd)
	tmp[int32(4)] = x_getcon(tls, qbe, libc.Int64FromUint64(0xc3e0000000000000), fn)
Oftoui:
	if k == int32(_Kw) {
		*(*_Ref)(unsafe.Pointer(bp + 16)) = x_newtmp(tls, qbe, __ccgo_ts+7548, int32(_Kl), fn)
		x_emit(tls, qbe, int32(_Ocopy), int32(_Kw), (*(*_Ins)(unsafe.Pointer(bp))).to, *(*_Ref)(unsafe.Pointer(bp + 16)), _Ref{})
		libc.SetBitFieldPtr32Uint32(bp+0, uint32(_Kl), 30, 0xc0000000)
		(*(*_Ins)(unsafe.Pointer(bp))).to = *(*_Ref)(unsafe.Pointer(bp + 16))
		goto Emit
	}
	/* %try0 =l {s,d}tosi %fp
	 * %mask =l sar %try0, 63
	 *
	 *    mask is all ones if the first
	 *    try was oob, all zeroes o.w.
	 *
	 * %fps ={s,d} sub %fp, (1<<63)
	 * %try1 =l {s,d}tosi %fps
	 *
	 * %tmp =l and %mask, %try1
	 * %res =l or %tmp, %try0
	 */
	*(*_Ref)(unsafe.Pointer(bp + 16)) = x_newtmp(tls, qbe, __ccgo_ts+7548, *(*int32)(unsafe.Pointer(bp + 24)), fn)
	j = 0
	for {
		if !(j < int32(4)) {
			break
		}
		tmp[j] = x_newtmp(tls, qbe, __ccgo_ts+7548, int32(_Kl), fn)
		goto _74
	_74:
		j++
	}
	x_emit(tls, qbe, int32(_Oor), int32(_Kl), (*(*_Ins)(unsafe.Pointer(bp))).to, tmp[0], tmp[int32(3)])
	x_emit(tls, qbe, int32(_Oand), int32(_Kl), tmp[int32(3)], tmp[int32(2)], tmp[int32(1)])
	x_emit(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0x3fffffff>>0)), int32(_Kl), tmp[int32(2)], *(*_Ref)(unsafe.Pointer(bp + 16)), _Ref{})
	x_emit(tls, qbe, int32(_Oadd), *(*int32)(unsafe.Pointer(bp + 24)), *(*_Ref)(unsafe.Pointer(bp + 16)), tmp[int32(4)], *(*_Ref)(unsafe.Pointer(bp + 8)))
	i1 = qbe.x_curi /* fixarg() can change curi */
	s_fixarg(tls, qbe, i1+8, *(*int32)(unsafe.Pointer(bp + 24)), i1, fn)
	s_fixarg(tls, qbe, i1+8+1*4, *(*int32)(unsafe.Pointer(bp + 24)), i1, fn)
	x_emit(tls, qbe, int32(_Osar), int32(_Kl), tmp[int32(1)], tmp[0], x_getcon(tls, qbe, int64(63), fn))
	x_emit(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0x3fffffff>>0)), int32(_Kl), tmp[0], *(*_Ref)(unsafe.Pointer(bp + 8)), _Ref{})
	s_fixarg(tls, qbe, qbe.x_curi+8, int32(_Kl), qbe.x_curi, fn)
	goto _49
_19:
	goto _49
_25:
_24:
_23:
_22:
_21:
_20:
	v75 = *(*_Ref)(unsafe.Pointer(bp + 8))
	v76 = v75
	v77 = _Ref{}
	v78 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v76)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v77)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v76)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v77)) + 0))&0xfffffff8>>3)))
	goto _79
_79:
	if v78 != 0 {
		v80 = -int32(1)
		goto _81
	}
	v80 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v75)) + 0)) & 0x7 >> 0))
	goto _81
_81:
	if v80 == int32(_RCon) {
		if int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0x3fffffff>>0)) == int32(_Ostored) {
			libc.SetBitFieldPtr32Uint32(bp+0, uint32(_Ostorel), 0, 0x3fffffff)
		}
		if int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0x3fffffff>>0)) == int32(_Ostores) {
			libc.SetBitFieldPtr32Uint32(bp+0, uint32(_Ostorew), 0, 0x3fffffff)
		}
	}
	s_seladdr(tls, qbe, bp+8+1*4, an, fn)
	goto Emit
case_Oload:
	s_seladdr(tls, qbe, bp+8, an, fn)
	goto Emit
_44:
_43:
_42:
_41:
_40:
_39:
_38:
_37:
_36:
_35:
_34:
_33:
_32:
_31:
_30:
_29:
_28:
_27:
_26:
case_OExt:
Emit:
	x_emiti(tls, qbe, *(*_Ins)(unsafe.Pointer(bp)))
	i1 = qbe.x_curi /* fixarg() can change curi */
	s_fixarg(tls, qbe, i1+8, x_argcls(tls, qbe, bp, 0), i1, fn)
	s_fixarg(tls, qbe, i1+8+1*4, x_argcls(tls, qbe, bp, int32(1)), i1, fn)
	goto _49
_47:
_46:
_45:
	x_salloc(tls, qbe, (*(*_Ins)(unsafe.Pointer(bp))).to, *(*_Ref)(unsafe.Pointer(bp + 8)), fn)
	goto _49
_48:
	if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0x3fffffff>>0)))-uint32(_Oextsb) <= uint32(int32(_Oextuw)-int32(_Oextsb)) {
		goto case_OExt
	}
	if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0x3fffffff>>0)))-uint32(_Oloadsb) <= uint32(int32(_Oload)-int32(_Oloadsb)) {
		goto case_Oload
	}
	if x_iscmp(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0x3fffffff>>0)), bp+24, bp+20) != 0 {
		switch *(*int32)(unsafe.Pointer(bp + 20)) {
		case int32(_NCmpI) + int32(_Cfeq):
			/* zf is set when operands are
			 * unordered, so we may have to
			 * check pf
			 */
			*(*_Ref)(unsafe.Pointer(bp + 16)) = x_newtmp(tls, qbe, __ccgo_ts+401, int32(_Kw), fn)
			r1 = x_newtmp(tls, qbe, __ccgo_ts+401, int32(_Kw), fn)
			x_emit(tls, qbe, int32(_Oand), int32(_Kw), (*(*_Ins)(unsafe.Pointer(bp))).to, *(*_Ref)(unsafe.Pointer(bp + 16)), r1)
			x_emit(tls, qbe, int32(_Oflagfo), k, r1, _Ref{}, _Ref{})
			(*(*_Ins)(unsafe.Pointer(bp))).to = *(*_Ref)(unsafe.Pointer(bp + 16))
		case int32(_NCmpI) + int32(_Cfne):
			*(*_Ref)(unsafe.Pointer(bp + 16)) = x_newtmp(tls, qbe, __ccgo_ts+401, int32(_Kw), fn)
			r1 = x_newtmp(tls, qbe, __ccgo_ts+401, int32(_Kw), fn)
			x_emit(tls, qbe, int32(_Oor), int32(_Kw), (*(*_Ins)(unsafe.Pointer(bp))).to, *(*_Ref)(unsafe.Pointer(bp + 16)), r1)
			x_emit(tls, qbe, int32(_Oflagfuo), k, r1, _Ref{}, _Ref{})
			(*(*_Ins)(unsafe.Pointer(bp))).to = *(*_Ref)(unsafe.Pointer(bp + 16))
			break
		}
		swap = s_cmpswap(tls, qbe, bp+8, *(*int32)(unsafe.Pointer(bp + 20)))
		if swap != 0 {
			*(*int32)(unsafe.Pointer(bp + 20)) = x_cmpop(tls, qbe, *(*int32)(unsafe.Pointer(bp + 20)))
		}
		x_emit(tls, qbe, int32(_Oflag)+*(*int32)(unsafe.Pointer(bp + 20)), k, (*(*_Ins)(unsafe.Pointer(bp))).to, _Ref{}, _Ref{})
		s_selcmp(tls, qbe, bp+8, *(*int32)(unsafe.Pointer(bp + 24)), swap, fn)
		goto _49
	}
	x_die_(tls, qbe, __ccgo_ts+7467, __ccgo_ts+7553, libc.VaList(bp+40, qbe.x_optab[int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0x3fffffff>>0))].name))
_49:
	for {
		if v83 = i0 > qbe.x_curi; v83 {
			i0 -= 16
			v82 = i0
		}
		if !(v83 && v82 != 0) {
			break
		}
		if !(s_rslot(tls, qbe, *(*_Ref)(unsafe.Pointer(i0 + 8)), fn) == -int32(1)) {
			libc.X__assert_fail(tls, __ccgo_ts+7576, __ccgo_ts+7467, uint32(480), uintptr(unsafe.Pointer(&qbe.s___func__218)))
		}
		if !(s_rslot(tls, qbe, *(*_Ref)(unsafe.Pointer(i0 + 8 + 1*4)), fn) == -int32(1)) {
			libc.X__assert_fail(tls, __ccgo_ts+7604, __ccgo_ts+7467, uint32(481), uintptr(unsafe.Pointer(&qbe.s___func__218)))
		}
	}
}

func s_flagi(tls *libc.TLS, qbe *QBE, i0 uintptr, i uintptr) (r uintptr) {
	for i > i0 {
		i -= 16
		if qbe.x_amd64_op[int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0))].zflag != 0 {
			return i
		}
		if qbe.x_amd64_op[int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0))].lflag != 0 {
			continue
		}
		return uintptr(0)
	}
	return uintptr(0)
}

func s_seljmp(tls *libc.TLS, qbe *QBE, b uintptr, fn uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var fi, t uintptr
	var swap, v12, v18, v20, v25, v27, v34, v36, v6, v8 int32
	var v10, v11, v15, v16, v17, v22, v23, v24, v3, v31, v32, v33, v4, v5 _Ref
	var v14, v29, v30 bool
	var _ /* c at bp+12 */ int32
	var _ /* k at bp+16 */ int32
	var _ /* r at bp+8 */ _Ref
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fi, swap, t, v10, v11, v12, v14, v15, v16, v17, v18, v20, v22, v23, v24, v25, v27, v29, v3, v30, v31, v32, v33, v34, v36, v4, v5, v6, v8
	if int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) == int32(_Jret0) || int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) == int32(_Jjmp) || int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) == int32(_Jhlt) {
		return
	}
	if !(int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) == int32(_Jjnz)) {
		libc.X__assert_fail(tls, __ccgo_ts+7632, __ccgo_ts+7467, uint32(511), uintptr(unsafe.Pointer(&qbe.s___func__219)))
	}
	*(*_Ref)(unsafe.Pointer(bp + 8)) = (*_Blk)(unsafe.Pointer(b)).jmp.arg
	t = (*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 8 + 0))&0xfffffff8>>3)))*192
	(*_Blk)(unsafe.Pointer(b)).jmp.arg = _Ref{}
	v3 = *(*_Ref)(unsafe.Pointer(bp + 8))
	v4 = v3
	v5 = _Ref{}
	v6 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0))&0xfffffff8>>3)))
	goto _7
_7:
	if v6 != 0 {
		v8 = -int32(1)
		goto _9
	}
	v8 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0)) & 0x7 >> 0))
	goto _9
_9:
	if !(v8 == int32(_RTmp)) {
		libc.X__assert_fail(tls, __ccgo_ts+7652, __ccgo_ts+7467, uint32(515), uintptr(unsafe.Pointer(&qbe.s___func__219)))
	}
	if (*_Blk)(unsafe.Pointer(b)).s1 == (*_Blk)(unsafe.Pointer(b)).s2 {
		x_chuse(tls, qbe, *(*_Ref)(unsafe.Pointer(bp + 8)), -int32(1), fn)
		(*_Blk)(unsafe.Pointer(b)).jmp.type1 = int16(_Jjmp)
		(*_Blk)(unsafe.Pointer(b)).s2 = uintptr(0)
		return
	}
	fi = s_flagi(tls, qbe, (*_Blk)(unsafe.Pointer(b)).ins, (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16)
	if v14 = !(fi != 0); !v14 {
		v10 = (*_Ins)(unsafe.Pointer(fi)).to
		v11 = *(*_Ref)(unsafe.Pointer(bp + 8))
		v12 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0))&0xfffffff8>>3)))
		goto _13
	_13:
	}
	if v14 || !(v12 != 0) {
		*(*[2]_Ref)(unsafe.Pointer(bp)) = [2]_Ref{
			0: *(*_Ref)(unsafe.Pointer(bp + 8)),
			1: {
				__ccgo0: uint32(_RCon)&0x7<<0 | libc.Uint32FromInt32(1)&0x1fffffff<<3,
			},
		}
		s_selcmp(tls, qbe, bp, int32(_Kw), 0, fn)
		(*_Blk)(unsafe.Pointer(b)).jmp.type1 = int16(int32(_Jjf) + int32(_Cine))
	} else {
		if x_iscmp(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(fi + 0))&0x3fffffff>>0)), bp+16, bp+12) != 0 && *(*int32)(unsafe.Pointer(bp + 12)) != int32(_NCmpI)+int32(_Cfeq) && *(*int32)(unsafe.Pointer(bp + 12)) != int32(_NCmpI)+int32(_Cfne) {
			swap = s_cmpswap(tls, qbe, fi+8, *(*int32)(unsafe.Pointer(bp + 12)))
			if swap != 0 {
				*(*int32)(unsafe.Pointer(bp + 12)) = x_cmpop(tls, qbe, *(*int32)(unsafe.Pointer(bp + 12)))
			}
			if (*_Tmp)(unsafe.Pointer(t)).nuse == uint32(1) {
				s_selcmp(tls, qbe, fi+8, *(*int32)(unsafe.Pointer(bp + 16)), swap, fn)
				*(*_Ins)(unsafe.Pointer(fi)) = _Ins{
					__ccgo0: uint32(_Onop) & 0x3fffffff << 0,
				}
			}
			(*_Blk)(unsafe.Pointer(b)).jmp.type1 = int16(int32(_Jjf) + *(*int32)(unsafe.Pointer(bp + 12)))
		} else {
			if v30 = int32(_uint(*(*uint32)(unsafe.Pointer(fi + 0))&0x3fffffff>>0)) == int32(_Oand) && (*_Tmp)(unsafe.Pointer(t)).nuse == uint32(1); v30 {
				v15 = *(*_Ref)(unsafe.Pointer(fi + 8))
				v16 = v15
				v17 = _Ref{}
				v18 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v17)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v17)) + 0))&0xfffffff8>>3)))
				goto _19
			_19:
				if v18 != 0 {
					v20 = -int32(1)
					goto _21
				}
				v20 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0)) & 0x7 >> 0))
				goto _21
			_21:
				if v29 = v20 == int32(_RTmp); !v29 {
					v22 = *(*_Ref)(unsafe.Pointer(fi + 8 + 1*4))
					v23 = v22
					v24 = _Ref{}
					v25 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v23)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v24)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v23)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v24)) + 0))&0xfffffff8>>3)))
					goto _26
				_26:
					if v25 != 0 {
						v27 = -int32(1)
						goto _28
					}
					v27 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v22)) + 0)) & 0x7 >> 0))
					goto _28
				_28:
				}
			}
			if v30 && (v29 || v27 == int32(_RTmp)) {
				libc.SetBitFieldPtr32Uint32(fi+0, uint32(_Oxtest), 0, 0x3fffffff)
				(*_Ins)(unsafe.Pointer(fi)).to = _Ref{}
				(*_Blk)(unsafe.Pointer(b)).jmp.type1 = int16(int32(_Jjf) + int32(_Cine))
				v31 = *(*_Ref)(unsafe.Pointer(fi + 8 + 1*4))
				v32 = v31
				v33 = _Ref{}
				v34 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v32)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v33)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v32)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v33)) + 0))&0xfffffff8>>3)))
				goto _35
			_35:
				if v34 != 0 {
					v36 = -int32(1)
					goto _37
				}
				v36 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v31)) + 0)) & 0x7 >> 0))
				goto _37
			_37:
				if v36 == int32(_RCon) {
					*(*_Ref)(unsafe.Pointer(bp + 8)) = *(*_Ref)(unsafe.Pointer(fi + 8 + 1*4))
					*(*_Ref)(unsafe.Pointer(fi + 8 + 1*4)) = *(*_Ref)(unsafe.Pointer(fi + 8))
					*(*_Ref)(unsafe.Pointer(fi + 8)) = *(*_Ref)(unsafe.Pointer(bp + 8))
				}
			} else {
				/* since flags are not tracked in liveness,
				 * the result of the flag-setting instruction
				 * has to be marked as live
				 */
				if (*_Tmp)(unsafe.Pointer(t)).nuse == uint32(1) {
					x_emit(tls, qbe, int32(_Ocopy), int32(_Kw), _Ref{}, *(*_Ref)(unsafe.Pointer(bp + 8)), _Ref{})
				}
				(*_Blk)(unsafe.Pointer(b)).jmp.type1 = int16(int32(_Jjf) + int32(_Cine))
			}
		}
	}
}

func s_aref(tls *libc.TLS, qbe *QBE, _r _Ref, ai uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var v1, v2, v3 _Ref
	var v4, v6 int32
	_, _, _, _, _ = v1, v2, v3, v4, v6
	v1 = *(*_Ref)(unsafe.Pointer(bp))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	switch v6 {
	case int32(_RCon):
		return int32(2)
	case int32(_RTmp):
		return int32((*(*_ANum)(unsafe.Pointer(ai + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*16))).n)
	default:
		x_die_(tls, qbe, __ccgo_ts+7467, __ccgo_ts+7669, 0)
	}
	return r
}

func s_ascale(tls *libc.TLS, qbe *QBE, _r _Ref, con uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var n _int64_t
	var v1, v2, v3 _Ref
	var v4, v6 int32
	_, _, _, _, _, _ = n, v1, v2, v3, v4, v6
	v1 = *(*_Ref)(unsafe.Pointer(bp))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	if v6 != int32(_RCon) {
		return 0
	}
	if (*(*_Con)(unsafe.Pointer(con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*32))).type1 != int32(_CBits) {
		return 0
	}
	n = *(*_int64_t)(unsafe.Pointer(con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*32 + 16))
	return libc.BoolInt32(n == int64(1) || n == int64(2) || n == int64(4) || n == int64(8))
}

func s_anumber(tls *libc.TLS, qbe *QBE, ai uintptr, b uintptr, con uintptr) {
	var a, a1, a2, n1, n2, t1, t2, v10, v11, v12, v13, v14, v15, v16, v17, v18, v5, v7, v9 int32
	var i uintptr
	var v2, v3, v4 _Ref
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a, a1, a2, i, n1, n2, t1, t2, v10, v11, v12, v13, v14, v15, v16, v17, v18, v2, v3, v4, v5, v7, v9
	i = (*_Blk)(unsafe.Pointer(b)).ins
	for {
		if !(i < (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
			break
		}
		v2 = (*_Ins)(unsafe.Pointer(i)).to
		v3 = v2
		v4 = _Ref{}
		v5 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0xfffffff8>>3)))
		goto _6
	_6:
		if v5 != 0 {
			v7 = -int32(1)
			goto _8
		}
		v7 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0)) & 0x7 >> 0))
		goto _8
	_8:
		if v7 == int32(_RTmp) {
			(*(*_ANum)(unsafe.Pointer(ai + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3)))*16))).i = i
		}
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) != int32(_Oadd) && int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) != int32(_Omul) {
			goto _1
		}
		a1 = s_aref(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8)), ai)
		a2 = s_aref(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8 + 1*4)), ai)
		t1 = libc.BoolInt32(a1 != int32(1) && a1 != int32(2))
		t2 = libc.BoolInt32(a2 != int32(1) && a2 != int32(2))
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oadd) {
			v9 = a1
			n1 = v9
			v10 = a2
			n2 = v10
			a = int32(*(*int8)(unsafe.Pointer(uintptr(unsafe.Pointer(&qbe.s_add)) + uintptr(v9)*10 + uintptr(v10))))
			if t1 != 0 && a < int32(*(*int8)(unsafe.Pointer(uintptr(unsafe.Pointer(&qbe.s_add)) + uintptr(a2)))) {
				v11 = libc.Int32FromInt32(0)
				n1 = v11
				v12 = a2
				n2 = v12
				a = int32(*(*int8)(unsafe.Pointer(uintptr(unsafe.Pointer(&qbe.s_add)) + uintptr(v11)*10 + uintptr(v12))))
			}
			if t2 != 0 && a < int32(*(*int8)(unsafe.Pointer(uintptr(unsafe.Pointer(&qbe.s_add)) + uintptr(a1)*10))) {
				v13 = a1
				n1 = v13
				v14 = libc.Int32FromInt32(0)
				n2 = v14
				a = int32(*(*int8)(unsafe.Pointer(uintptr(unsafe.Pointer(&qbe.s_add)) + uintptr(v13)*10 + uintptr(v14))))
			}
			if t1 != 0 && t2 != 0 && a < int32(*(*int8)(unsafe.Pointer(uintptr(unsafe.Pointer(&qbe.s_add))))) {
				v15 = libc.Int32FromInt32(0)
				n1 = v15
				v16 = libc.Int32FromInt32(0)
				n2 = v16
				a = int32(*(*int8)(unsafe.Pointer(uintptr(unsafe.Pointer(&qbe.s_add)) + uintptr(v15)*10 + uintptr(v16))))
			}
		} else {
			v18 = libc.Int32FromInt32(0)
			a = v18
			v17 = v18
			n2 = v17
			n1 = v17
			if s_ascale(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8)), con) != 0 && t2 != 0 {
				a = int32(3)
				n1 = int32(2)
				n2 = libc.Int32FromInt32(0)
			}
			if t1 != 0 && s_ascale(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8 + 1*4)), con) != 0 {
				a = int32(3)
				n1 = 0
				n2 = libc.Int32FromInt32(2)
			}
		}
		(*(*_ANum)(unsafe.Pointer(ai + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3)))*16))).n = int8(int8(a))
		(*(*_ANum)(unsafe.Pointer(ai + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3)))*16))).l = int8(int8(n1))
		(*(*_ANum)(unsafe.Pointer(ai + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3)))*16))).r = int8(int8(n2))
		goto _1
	_1:
		i += 16
	}
}

func s_amatch(tls *libc.TLS, qbe *QBE, a uintptr, _r _Ref, n int32, ai uintptr, fn uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var al, v1, v10, v11, v2, v3, v9 _Ref
	var i uintptr
	var nl, nr, s, t, v12, v14, v4, v6 int32
	var _ /* ar at bp+4 */ _Ref
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = al, i, nl, nr, s, t, v1, v10, v11, v12, v14, v2, v3, v4, v6, v9
	v1 = *(*_Ref)(unsafe.Pointer(bp))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	if v6 == int32(_RCon) {
		if !(x_addcon(tls, qbe, a, (*_Fn)(unsafe.Pointer(fn)).con+uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*32) != 0) {
			x_err(tls, qbe, __ccgo_ts+7700, libc.VaList(bp+16, x_str(tls, qbe, (*_Addr)(unsafe.Pointer(a)).offset.sym.id), x_str(tls, qbe, (*(*_Con)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*32))).sym.id)))
		}
		return int32(1)
	}
	v9 = *(*_Ref)(unsafe.Pointer(bp))
	v10 = v9
	v11 = _Ref{}
	v12 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0))&0xfffffff8>>3)))
	goto _13
_13:
	if v12 != 0 {
		v14 = -int32(1)
		goto _15
	}
	v14 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0)) & 0x7 >> 0))
	goto _15
_15:
	if !(v14 == int32(_RTmp)) {
		libc.X__assert_fail(tls, __ccgo_ts+7652, __ccgo_ts+7467, uint32(660), uintptr(unsafe.Pointer(&qbe.s___func__220)))
	}
	i = (*(*_ANum)(unsafe.Pointer(ai + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*16))).i
	nl = int32((*(*_ANum)(unsafe.Pointer(ai + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*16))).l)
	nr = int32((*(*_ANum)(unsafe.Pointer(ai + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*16))).r)
	if i != 0 {
		if nl > nr {
			al = *(*_Ref)(unsafe.Pointer(i + 8 + 1*4))
			*(*_Ref)(unsafe.Pointer(bp + 4)) = *(*_Ref)(unsafe.Pointer(i + 8))
			t = nl
			nl = nr
			nr = t
		} else {
			al = *(*_Ref)(unsafe.Pointer(i + 8))
			*(*_Ref)(unsafe.Pointer(bp + 4)) = *(*_Ref)(unsafe.Pointer(i + 8 + 1*4))
		}
	}
	switch n {
	case int32(3):
		(*_Addr)(unsafe.Pointer(a)).index = al
		(*_Addr)(unsafe.Pointer(a)).scale = int32(*(*_int64_t)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 4 + 0))&0xfffffff8>>3)))*32 + 16)))
		return 0
	case int32(5):
		switch nr {
		case 0:
			if (*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 4 + 0))&0xfffffff8>>3)))*192))).slot != -int32(1) {
				al = *(*_Ref)(unsafe.Pointer(i + 8 + 1*4))
				*(*_Ref)(unsafe.Pointer(bp + 4)) = *(*_Ref)(unsafe.Pointer(i + 8))
			}
			(*_Addr)(unsafe.Pointer(a)).index = *(*_Ref)(unsafe.Pointer(bp + 4))
			(*_Addr)(unsafe.Pointer(a)).scale = int32(1)
		case int32(3):
			s_amatch(tls, qbe, a, *(*_Ref)(unsafe.Pointer(bp + 4)), nr, ai, fn)
			break
		}
		*(*_Ref)(unsafe.Pointer(bp)) = al
		/* fall through */
		fallthrough
	case 0:
		s = (*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*192))).slot
		if s != -int32(1) {
			*(*_Ref)(unsafe.Pointer(bp)) = _Ref{
				__ccgo0: uint32(_RSlot)&0x7<<0 | uint32(s&libc.Int32FromInt32(0x1fffffff))&0x1fffffff<<3,
			}
		}
		(*_Addr)(unsafe.Pointer(a)).base = *(*_Ref)(unsafe.Pointer(bp))
		return libc.BoolInt32(n != 0 || s != -int32(1))
	case int32(2):
		fallthrough
	case int32(4):
		fallthrough
	case int32(6):
		fallthrough
	case int32(7):
		s_amatch(tls, qbe, a, *(*_Ref)(unsafe.Pointer(bp + 4)), nr, ai, fn)
		s_amatch(tls, qbe, a, al, nl, ai, fn)
		return int32(1)
	default:
		x_die_(tls, qbe, __ccgo_ts+7467, __ccgo_ts+4061, 0)
	}
	return r
}

// C documentation
//
//	/* instruction selection
//	 * requires use counts (as given by parsing)
//	 */
func x_amd64_isel(tls *libc.TLS, qbe *QBE, fn uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var a _uint
	var ainfo, b, i, p, sb, v17, p10 uintptr
	var al, n, v6, v8 int32
	var sz _int64_t
	var v3, v4, v5 _Ref
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a, ainfo, al, b, i, n, p, sb, sz, v17, v3, v4, v5, v6, v8, p10
	/* assign slots to fast allocs */
	b = (*_Fn)(unsafe.Pointer(fn)).start
	/* specific to NAlign == 3 */ /* or change n=4 and sz /= 4 below */
	al = int32(_Oalloc)
	n = libc.Int32FromInt32(4)
	for {
		if !(al <= int32(_Oalloc1)) {
			break
		}
		i = (*_Blk)(unsafe.Pointer(b)).ins
		for {
			if !(i < (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
				break
			}
			if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == al {
				v3 = *(*_Ref)(unsafe.Pointer(i + 8))
				v4 = v3
				v5 = _Ref{}
				v6 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0))&0xfffffff8>>3)))
				goto _7
			_7:
				if v6 != 0 {
					v8 = -int32(1)
					goto _9
				}
				v8 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0)) & 0x7 >> 0))
				goto _9
			_9:
				if v8 != int32(_RCon) {
					break
				}
				sz = *(*_int64_t)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 8 + 0))&0xfffffff8>>3)))*32 + 16))
				if sz < 0 || sz >= int64(libc.Int32FromInt32(m___INT_MAX__)-libc.Int32FromInt32(15)) {
					x_err(tls, qbe, __ccgo_ts+378, libc.VaList(bp+32, sz))
				}
				sz = (sz + int64(int64(n)) - int64(1)) & int64(-n)
				sz /= int64(4)
				if sz > int64(int32(m___INT_MAX__)-(*_Fn)(unsafe.Pointer(fn)).slot) {
					x_die_(tls, qbe, __ccgo_ts+7467, __ccgo_ts+7728, 0)
				}
				(*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3)))*192))).slot = (*_Fn)(unsafe.Pointer(fn)).slot
				p10 = fn + 72
				*(*int32)(unsafe.Pointer(p10)) = int32(int64(*(*int32)(unsafe.Pointer(p10))) + sz)
				*(*_Ins)(unsafe.Pointer(i)) = _Ins{
					__ccgo0: uint32(_Onop) & 0x3fffffff << 0,
				}
			}
			goto _2
		_2:
			i += 16
		}
		goto _1
	_1:
		al++
		n *= int32(2)
	}
	/* process basic blocks */
	n = (*_Fn)(unsafe.Pointer(fn)).ntmp
	ainfo = x_emalloc(tls, qbe, uint64(uint64(n))*uint64(16))
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		qbe.x_curi = uintptr(unsafe.Pointer(&qbe.x_insb)) + uintptr(_NIns)*16
		*(*[3]uintptr)(unsafe.Pointer(bp)) = [3]uintptr{
			0: (*_Blk)(unsafe.Pointer(b)).s1,
			1: (*_Blk)(unsafe.Pointer(b)).s2,
		}
		sb = bp
		for {
			if !(*(*uintptr)(unsafe.Pointer(sb)) != 0) {
				break
			}
			p = (*_Blk)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(sb)))).phi
			for {
				if !(p != 0) {
					break
				}
				a = uint32(0)
				for {
					if !(*(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).blk + uintptr(a)*8)) != b) {
						break
					}
					if !(a+uint32(1) < (*_Phi)(unsafe.Pointer(p)).narg) {
						libc.X__assert_fail(tls, __ccgo_ts+7744, __ccgo_ts+7467, uint32(755), uintptr(unsafe.Pointer(&qbe.s___func__221)))
					}
					goto _14
				_14:
					a++
				}
				s_fixarg(tls, qbe, (*_Phi)(unsafe.Pointer(p)).arg+uintptr(a)*4, (*_Phi)(unsafe.Pointer(p)).cls, uintptr(0), fn)
				goto _13
			_13:
				p = (*_Phi)(unsafe.Pointer(p)).link
			}
			goto _12
		_12:
			sb += 8
		}
		libc.Xmemset(tls, ainfo, 0, uint64(uint64(n))*uint64(16))
		s_anumber(tls, qbe, ainfo, b, (*_Fn)(unsafe.Pointer(fn)).con)
		s_seljmp(tls, qbe, b, fn)
		i = (*_Blk)(unsafe.Pointer(b)).ins + uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16
		for {
			if !(i != (*_Blk)(unsafe.Pointer(b)).ins) {
				break
			}
			i -= 16
			v17 = i
			s_sel(tls, qbe, *(*_Ins)(unsafe.Pointer(v17)), ainfo, fn)
			goto _16
		_16:
		}
		(*_Blk)(unsafe.Pointer(b)).nins = uint32((___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.x_insb))+uintptr(_NIns)*16) - int64(int64(qbe.x_curi))) / 16)
		x_idup(tls, qbe, b+8, qbe.x_curi, uint64((*_Blk)(unsafe.Pointer(b)).nins))
		goto _11
	_11:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	libc.Xfree(tls, ainfo)
	if qbe.x_debug[int32('I')] != 0 {
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+7758, 0)
		x_printfn(tls, qbe, fn, libc.Xstderr)
	}
}

const m_UINT32_MAX = 4294967295

const _SLong = 0

const _SWord = 1

const _SShort = 2

const _SByte = 3

const _Ki = -1

const /* matches Kw and Kl */
_Ka = -2

func s_slot2(tls *libc.TLS, qbe *QBE, r _Ref, fn uintptr) (r1 int32) {
	var s, v1 int32
	_, _ = s, v1
	v1 = int32(int64(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&r)) + 0))&0xfffffff8>>3)))<<libc.Int32FromInt32(3)) >> int32(3)
	goto _2
_2:
	s = v1
	if !(s <= (*_Fn)(unsafe.Pointer(fn)).slot) {
		libc.X__assert_fail(tls, __ccgo_ts+9073, __ccgo_ts+9087, uint32(150), uintptr(unsafe.Pointer(&qbe.s___func__116)))
	}
	/* specific to NAlign == 3 */
	if s < 0 {
		return -int32(4) * s
	} else {
		if (*_Fn)(unsafe.Pointer(fn)).vararg != 0 {
			return -int32(176) + -int32(4)*((*_Fn)(unsafe.Pointer(fn)).slot-s)
		} else {
			return -int32(4) * ((*_Fn)(unsafe.Pointer(fn)).slot - s)
		}
	}
	return r1
}

func s_emitcon(tls *libc.TLS, qbe *QBE, con uintptr, f uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var l, p, v1 uintptr
	_, _, _ = l, p, v1
	switch (*_Con)(unsafe.Pointer(con)).type1 {
	case int32(_CAddr):
		l = x_str(tls, qbe, (*_Con)(unsafe.Pointer(con)).sym.id)
		if int32(*(*int8)(unsafe.Pointer(l))) == int32('"') {
			v1 = __ccgo_ts + 6622
		} else {
			v1 = uintptr(unsafe.Pointer(&qbe.x_T)) + 140
		}
		p = v1
		if (*_Con)(unsafe.Pointer(con)).sym.type1 == int32(_SThr) {
			if qbe.x_T.apple != 0 {
				libc.Xfprintf(tls, f, __ccgo_ts+9100, libc.VaList(bp+8, p, l))
			} else {
				libc.Xfprintf(tls, f, __ccgo_ts+9110, libc.VaList(bp+8, p, l))
			}
		} else {
			libc.Xfprintf(tls, f, __ccgo_ts+9126, libc.VaList(bp+8, p, l))
		}
		if *(*_int64_t)(unsafe.Pointer(con + 16)) != 0 {
			libc.Xfprintf(tls, f, __ccgo_ts+9131, libc.VaList(bp+8, *(*_int64_t)(unsafe.Pointer(con + 16))))
		}
	case int32(_CBits):
		libc.Xfprintf(tls, f, __ccgo_ts+9136, libc.VaList(bp+8, *(*_int64_t)(unsafe.Pointer(con + 16))))
	default:
		x_die_(tls, qbe, __ccgo_ts+9087, __ccgo_ts+4061, 0)
	}
}

func s_regtoa(tls *libc.TLS, qbe *QBE, reg int32, sz int32) (r uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	if !(reg <= int32(_XMM15)) {
		libc.X__assert_fail(tls, __ccgo_ts+9140, __ccgo_ts+9087, uint32(192), uintptr(unsafe.Pointer(&qbe.s___func__43)))
	}
	if reg >= int32(_XMM0) {
		libc.Xsprintf(tls, uintptr(unsafe.Pointer(&qbe.s_buf)), __ccgo_ts+9153, libc.VaList(bp+8, reg-int32(_XMM0)))
		return uintptr(unsafe.Pointer(&qbe.s_buf))
	} else {
		return *(*uintptr)(unsafe.Pointer(uintptr(unsafe.Pointer(&qbe.s_rname)) + uintptr(reg)*32 + uintptr(sz)*8))
	}
	return r
}

func s_getarg(tls *libc.TLS, qbe *QBE, c int8, i uintptr) (r _Ref) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	switch int32(int32(c)) {
	case int32('0'):
		return *(*_Ref)(unsafe.Pointer(i + 8))
	case int32('1'):
		return *(*_Ref)(unsafe.Pointer(i + 8 + 1*4))
	case int32('='):
		return (*_Ins)(unsafe.Pointer(i)).to
	default:
		x_die_(tls, qbe, __ccgo_ts+9087, __ccgo_ts+9159, libc.VaList(bp+8, int32(int32(c))))
	}
	return r
}

func s_emitcopy(tls *libc.TLS, qbe *QBE, r1 _Ref, r2 _Ref, k int32, fn uintptr, f uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* icp at bp+0 */ _Ins
	libc.SetBitFieldPtr32Uint32(bp+0, uint32(_Ocopy), 0, 0x3fffffff)
	*(*_Ref)(unsafe.Pointer(bp + 8)) = r2
	(*(*_Ins)(unsafe.Pointer(bp))).to = r1
	libc.SetBitFieldPtr32Uint32(bp+0, uint32(uint32(k)), 30, 0xc0000000)
	s_emitins(tls, qbe, *(*_Ins)(unsafe.Pointer(bp)), fn, f)
}

func s_emitf(tls *libc.TLS, qbe *QBE, s uintptr, i uintptr, fn uintptr, f uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var c, v15, v17 int8
	var m, v16, v18, v34, v64 uintptr
	var sz, v12, v3, v33, v38, v40, v52, v54, v58, v62, v68, v70, v8 int32
	var v1, v10, v11, v2, v35, v36, v37, v49, v50, v51, v56, v57, v6, v60, v61, v65, v66, v67, v7 _Ref
	var v14 bool
	var _ /* off at bp+8 */ _Con
	var _ /* ref at bp+0 */ _Ref
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c, m, sz, v1, v10, v11, v12, v14, v15, v16, v17, v18, v2, v3, v33, v34, v35, v36, v37, v38, v40, v49, v50, v51, v52, v54, v56, v57, v58, v6, v60, v61, v62, v64, v65, v66, v67, v68, v7, v70, v8
	switch int32(*(*int8)(unsafe.Pointer(s))) {
	case int32('+'):
		v1 = *(*_Ref)(unsafe.Pointer(i + 8 + 1*4))
		v2 = (*_Ins)(unsafe.Pointer(i)).to
		v3 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)))
		goto _4
	_4:
		if v3 != 0 {
			*(*_Ref)(unsafe.Pointer(bp)) = *(*_Ref)(unsafe.Pointer(i + 8))
			*(*_Ref)(unsafe.Pointer(i + 8)) = *(*_Ref)(unsafe.Pointer(i + 8 + 1*4))
			*(*_Ref)(unsafe.Pointer(i + 8 + 1*4)) = *(*_Ref)(unsafe.Pointer(bp))
		}
		/* fall through */
		fallthrough
	case int32('-'):
		v6 = *(*_Ref)(unsafe.Pointer(i + 8 + 1*4))
		v7 = (*_Ins)(unsafe.Pointer(i)).to
		v8 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0xfffffff8>>3)))
		goto _9
	_9:
		if v14 = !(v8 != 0); !v14 {
			v10 = *(*_Ref)(unsafe.Pointer(i + 8))
			v11 = (*_Ins)(unsafe.Pointer(i)).to
			v12 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0))&0xfffffff8>>3)))
			goto _13
		_13:
		}
		if !((v14 || v12 != 0) && libc.Bool(__ccgo_ts+9181 != 0)) {
			libc.X__assert_fail(tls, __ccgo_ts+9209, __ccgo_ts+9087, uint32(248), uintptr(unsafe.Pointer(&qbe.s___func__222)))
		}
		s_emitcopy(tls, qbe, (*_Ins)(unsafe.Pointer(i)).to, *(*_Ref)(unsafe.Pointer(i + 8)), int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)), fn, f)
		s++
		break
	}
	libc.Xfputc(tls, int32('\t'), f)
Next:
	for {
		v16 = s
		s++
		v15 = *(*int8)(unsafe.Pointer(v16))
		c = v15
		if !(int32(v15) != int32('%')) {
			break
		}
		if !(c != 0) {
			libc.Xfputc(tls, int32('\n'), f)
			return
		} else {
			libc.Xfputc(tls, int32(int32(c)), f)
		}
	}
	v18 = s
	s++
	v17 = *(*int8)(unsafe.Pointer(v18))
	c = v17
	switch int32(v17) {
	case int32('%'):
		goto _19
	case int32('k'):
		goto _20
	case int32('='):
		goto _21
	case int32('1'):
		goto _22
	case int32('0'):
		goto _23
	case int32('S'):
		goto _24
	case int32('D'):
		goto _25
	case int32('L'):
		goto _26
	case int32('W'):
		goto _27
	case int32('H'):
		goto _28
	case int32('B'):
		goto _29
	case int32('M'):
		goto _30
	default:
		goto _31
	}
	goto _32
_19:
	libc.Xfputc(tls, int32('%'), f)
	goto _32
_20:
	libc.Xfputs(tls, uintptr(unsafe.Pointer(&qbe.s_clstoa))+uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)))*3, f)
	goto _32
_23:
_22:
_21:
	if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30))&int32(1) != 0 {
		v33 = int32(_SLong)
	} else {
		v33 = int32(_SWord)
	}
	sz = v33
	s--
	goto Ref
_25:
_24:
	sz = int32(_SLong) /* does not matter for floats */
Ref:
	v34 = s
	s++
	c = *(*int8)(unsafe.Pointer(v34))
	*(*_Ref)(unsafe.Pointer(bp)) = s_getarg(tls, qbe, c, i)
	v35 = *(*_Ref)(unsafe.Pointer(bp))
	v36 = v35
	v37 = _Ref{}
	v38 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v36)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v37)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v36)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v37)) + 0))&0xfffffff8>>3)))
	goto _39
_39:
	if v38 != 0 {
		v40 = -int32(1)
		goto _41
	}
	v40 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v35)) + 0)) & 0x7 >> 0))
	goto _41
_41:
	switch v40 {
	case int32(_RTmp):
		goto _42
	case int32(_RSlot):
		goto _43
	case int32(_RMem):
		goto _44
	case int32(_RCon):
		goto _45
	default:
		goto _46
	}
	goto _47
_42:
	if !(x_isreg(tls, qbe, *(*_Ref)(unsafe.Pointer(bp))) != 0) {
		libc.X__assert_fail(tls, __ccgo_ts+9292, __ccgo_ts+9087, uint32(284), uintptr(unsafe.Pointer(&qbe.s___func__222)))
	}
	libc.Xfprintf(tls, f, __ccgo_ts+3291, libc.VaList(bp+48, s_regtoa(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)), sz)))
	goto _47
_43:
	libc.Xfprintf(tls, f, __ccgo_ts+9303, libc.VaList(bp+48, s_slot2(tls, qbe, *(*_Ref)(unsafe.Pointer(bp)), fn)))
	goto _47
_44:
Mem:
	m = (*_Fn)(unsafe.Pointer(fn)).mem + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*48
	v49 = (*_Mem)(unsafe.Pointer(m)).base
	v50 = v49
	v51 = _Ref{}
	v52 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v50)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v51)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v50)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v51)) + 0))&0xfffffff8>>3)))
	goto _53
_53:
	if v52 != 0 {
		v54 = -int32(1)
		goto _55
	}
	v54 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v49)) + 0)) & 0x7 >> 0))
	goto _55
_55:
	if v54 == int32(_RSlot) {
		(*(*_Con)(unsafe.Pointer(bp + 8))).type1 = int32(_CBits)
		*(*_int64_t)(unsafe.Pointer(bp + 8 + 16)) = int64(s_slot2(tls, qbe, (*_Mem)(unsafe.Pointer(m)).base, fn))
		x_addcon(tls, qbe, m, bp+8)
		(*_Mem)(unsafe.Pointer(m)).base = _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_RBP)&0x1fffffff<<3,
		}
	}
	if (*_Mem)(unsafe.Pointer(m)).offset.type1 != int32(_CUndef) {
		s_emitcon(tls, qbe, m, f)
	}
	libc.Xfputc(tls, int32('('), f)
	v56 = (*_Mem)(unsafe.Pointer(m)).base
	v57 = _Ref{}
	v58 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v56)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v57)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v56)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v57)) + 0))&0xfffffff8>>3)))
	goto _59
_59:
	if !(v58 != 0) {
		libc.Xfprintf(tls, f, __ccgo_ts+3291, libc.VaList(bp+48, s_regtoa(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(m + 32 + 0))&0xfffffff8>>3)), int32(_SLong))))
	} else {
		if (*_Mem)(unsafe.Pointer(m)).offset.type1 == int32(_CAddr) {
			libc.Xfprintf(tls, f, __ccgo_ts+9313, 0)
		}
	}
	v60 = (*_Mem)(unsafe.Pointer(m)).index
	v61 = _Ref{}
	v62 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v60)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v61)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v60)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v61)) + 0))&0xfffffff8>>3)))
	goto _63
_63:
	if !(v62 != 0) {
		libc.Xfprintf(tls, f, __ccgo_ts+9319, libc.VaList(bp+48, s_regtoa(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(m + 36 + 0))&0xfffffff8>>3)), int32(_SLong)), (*_Mem)(unsafe.Pointer(m)).scale))
	}
	libc.Xfputc(tls, int32(')'), f)
	goto _47
_45:
	libc.Xfputc(tls, int32('$'), f)
	s_emitcon(tls, qbe, (*_Fn)(unsafe.Pointer(fn)).con+uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*32, f)
	goto _47
_46:
	x_die_(tls, qbe, __ccgo_ts+9087, __ccgo_ts+4061, 0)
_47:
	goto _32
_26:
	sz = int32(_SLong)
	goto Ref
_27:
	sz = int32(_SWord)
	goto Ref
_28:
	sz = int32(_SShort)
	goto Ref
_29:
	sz = int32(_SByte)
	goto Ref
_30:
	v64 = s
	s++
	c = *(*int8)(unsafe.Pointer(v64))
	*(*_Ref)(unsafe.Pointer(bp)) = s_getarg(tls, qbe, c, i)
	v65 = *(*_Ref)(unsafe.Pointer(bp))
	v66 = v65
	v67 = _Ref{}
	v68 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v66)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v67)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v66)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v67)) + 0))&0xfffffff8>>3)))
	goto _69
_69:
	if v68 != 0 {
		v70 = -int32(1)
		goto _71
	}
	v70 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v65)) + 0)) & 0x7 >> 0))
	goto _71
_71:
	switch v70 {
	case int32(_RMem):
		goto Mem
	case int32(_RSlot):
		libc.Xfprintf(tls, f, __ccgo_ts+9303, libc.VaList(bp+48, s_slot2(tls, qbe, *(*_Ref)(unsafe.Pointer(bp)), fn)))
	case int32(_RCon):
		*(*_Con)(unsafe.Pointer(bp + 8)) = *(*_Con)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*32))
		s_emitcon(tls, qbe, bp+8, f)
		if (*(*_Con)(unsafe.Pointer(bp + 8))).type1 == int32(_CAddr) {
			if (*(*_Con)(unsafe.Pointer(bp + 8))).sym.type1 != int32(_SThr) || qbe.x_T.apple != 0 {
				libc.Xfprintf(tls, f, __ccgo_ts+9330, 0)
			}
		}
	case int32(_RTmp):
		if !(x_isreg(tls, qbe, *(*_Ref)(unsafe.Pointer(bp))) != 0) {
			libc.X__assert_fail(tls, __ccgo_ts+9292, __ccgo_ts+9087, uint32(350), uintptr(unsafe.Pointer(&qbe.s___func__222)))
		}
		libc.Xfprintf(tls, f, __ccgo_ts+9338, libc.VaList(bp+48, s_regtoa(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)), int32(_SLong))))
	default:
		x_die_(tls, qbe, __ccgo_ts+9087, __ccgo_ts+4061, 0)
	}
	goto _32
_31:
	x_die_(tls, qbe, __ccgo_ts+9087, __ccgo_ts+9345, libc.VaList(bp+48, int32(int32(c))))
_32:
	goto Next
}

var __ccgo_init_1 = [4]_uint32_t{
	0: uint32(0x80000000),
}

var __ccgo_init_2 = [2]_uint64_t{
	0: uint64(0x8000000000000000),
}

func s_emitins(tls *libc.TLS, qbe *QBE, _i _Ins, fn uintptr, f uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	*(*_Ins)(unsafe.Pointer(bp)) = _i
	var con, sym, v107 uintptr
	var ineg _Ins
	var o, t0, v101, v103, v111, v113, v117, v18, v20, v25, v27, v33, v35, v40, v44, v49, v53, v59, v61, v65, v69, v74, v79, v81, v86, v88, v93, v95, v97 int32
	var r, v100, v108, v109, v110, v115, v116, v15, v16, v17, v22, v23, v24, v30, v31, v32, v38, v39, v42, v43, v47, v48, v51, v52, v56, v57, v58, v63, v64, v67, v68, v72, v73, v76, v77, v78, v83, v84, v85, v90, v91, v92, v98, v99 _Ref
	var val _int64_t
	var v105, v29, v37, v46, v71 bool
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = con, ineg, o, r, sym, t0, val, v100, v101, v103, v105, v107, v108, v109, v110, v111, v113, v115, v116, v117, v15, v16, v17, v18, v20, v22, v23, v24, v25, v27, v29, v30, v31, v32, v33, v35, v37, v38, v39, v40, v42, v43, v44, v46, v47, v48, v49, v51, v52, v53, v56, v57, v58, v59, v61, v63, v64, v65, v67, v68, v69, v71, v72, v73, v74, v76, v77, v78, v79, v81, v83, v84, v85, v86, v88, v90, v91, v92, v93, v95, v97, v98, v99
	switch int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0)) & 0x3fffffff >> 0)) {
	default:
		goto _1
	case int32(_Onop):
		goto _2
	case int32(_Omul):
		goto _3
	case int32(_Osub):
		goto _4
	case int32(_Oneg):
		goto _5
	case int32(_Odiv):
		goto _6
	case int32(_Ocopy):
		goto _7
	case int32(_Oaddr):
		goto _8
	case int32(_Ocall):
		goto _9
	case int32(_Osalloc):
		goto _10
	case int32(_Oswap):
		goto _11
	case int32(_Odbgloc):
		goto _12
	}
	goto _13
_1:
Table:
	/* most instructions are just pulled out of
	 * the table omap[], some special cases are
	 * detailed below */
	o = 0
	for {
		/* this linear search should really be a binary
		 * search */
		if int32(qbe.s_omap[o].op) == int32(_NOp) {
			x_die_(tls, qbe, __ccgo_ts+9087, __ccgo_ts+9375, libc.VaList(bp+24, qbe.x_optab[int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0x3fffffff>>0))].name, int32(*(*int8)(unsafe.Pointer(__ccgo_ts + 9395 + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xc0000000>>30))))))))
		}
		if int32(qbe.s_omap[o].op) == int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0x3fffffff>>0)) {
			if int32(qbe.s_omap[o].cls) == int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xc0000000>>30)) || int32(qbe.s_omap[o].cls) == int32(_Ki) && int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xc0000000>>30))>>libc.Int32FromInt32(1) == 0 || int32(qbe.s_omap[o].cls) == int32(_Ka) {
				break
			}
		}
		goto _14
	_14:
		o++
	}
	s_emitf(tls, qbe, qbe.s_omap[o].asm, bp, fn, f)
	goto _13
_2:
	/* just do nothing for nops, they are inserted
	 * by some passes */
	goto _13
_3:
	/* here, we try to use the 3-addresss form
	 * of multiplication when possible */
	v15 = *(*_Ref)(unsafe.Pointer(bp + 8 + 1*4))
	v16 = v15
	v17 = _Ref{}
	v18 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v17)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v17)) + 0))&0xfffffff8>>3)))
	goto _19
_19:
	if v18 != 0 {
		v20 = -int32(1)
		goto _21
	}
	v20 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0)) & 0x7 >> 0))
	goto _21
_21:
	if v20 == int32(_RCon) {
		r = *(*_Ref)(unsafe.Pointer(bp + 8))
		*(*_Ref)(unsafe.Pointer(bp + 8)) = *(*_Ref)(unsafe.Pointer(bp + 8 + 1*4))
		*(*_Ref)(unsafe.Pointer(bp + 8 + 1*4)) = r
	}
	if v29 = int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xc0000000>>30))>>libc.Int32FromInt32(1) == 0; v29 {
		v22 = *(*_Ref)(unsafe.Pointer(bp + 8))
		v23 = v22
		v24 = _Ref{}
		v25 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v23)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v24)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v23)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v24)) + 0))&0xfffffff8>>3)))
		goto _26
	_26:
		if v25 != 0 {
			v27 = -int32(1)
			goto _28
		}
		v27 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v22)) + 0)) & 0x7 >> 0))
		goto _28
	_28:
	}
	if v37 = v29 && v27 == int32(_RCon); v37 {
		v30 = *(*_Ref)(unsafe.Pointer(bp + 8 + 1*4))
		v31 = v30
		v32 = _Ref{}
		v33 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v31)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v32)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v31)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v32)) + 0))&0xfffffff8>>3)))
		goto _34
	_34:
		if v33 != 0 {
			v35 = -int32(1)
			goto _36
		}
		v35 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v30)) + 0)) & 0x7 >> 0))
		goto _36
	_36:
	}
	if v37 && v35 == int32(_RTmp) {
		s_emitf(tls, qbe, __ccgo_ts+9400, bp, fn, f)
		goto _13
	}
	goto Table
_4:
	/* we have to use the negation trick to handle
	 * some 3-address subtractions */
	v38 = (*(*_Ins)(unsafe.Pointer(bp))).to
	v39 = *(*_Ref)(unsafe.Pointer(bp + 8 + 1*4))
	v40 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v38)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v39)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v38)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v39)) + 0))&0xfffffff8>>3)))
	goto _41
_41:
	if v46 = v40 != 0; v46 {
		v42 = *(*_Ref)(unsafe.Pointer(bp + 8))
		v43 = (*(*_Ins)(unsafe.Pointer(bp))).to
		v44 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v42)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v43)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v42)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v43)) + 0))&0xfffffff8>>3)))
		goto _45
	_45:
	}
	if v46 && !(v44 != 0) {
		ineg = _Ins{
			__ccgo0: uint32(_Oneg)&0x3fffffff<<0 | uint32(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xc0000000>>30)))&0x3<<30,
			to:      (*(*_Ins)(unsafe.Pointer(bp))).to,
			arg: [2]_Ref{
				0: (*(*_Ins)(unsafe.Pointer(bp))).to,
			},
		}
		s_emitins(tls, qbe, ineg, fn, f)
		s_emitf(tls, qbe, __ccgo_ts+9418, bp, fn, f)
		goto _13
	}
	goto Table
_5:
	v47 = (*(*_Ins)(unsafe.Pointer(bp))).to
	v48 = *(*_Ref)(unsafe.Pointer(bp + 8))
	v49 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v47)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v48)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v47)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v48)) + 0))&0xfffffff8>>3)))
	goto _50
_50:
	if !(v49 != 0) {
		s_emitf(tls, qbe, __ccgo_ts+9431, bp, fn, f)
	}
	if int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xc0000000>>30))>>libc.Int32FromInt32(1) == 0 {
		s_emitf(tls, qbe, __ccgo_ts+9444, bp, fn, f)
	} else {
		libc.Xfprintf(tls, f, __ccgo_ts+9453, libc.VaList(bp+24, int32(*(*int8)(unsafe.Pointer(__ccgo_ts + 9482 + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xc0000000>>30)))))), uintptr(unsafe.Pointer(&qbe.x_T))+136, x_stashbits(tls, qbe, qbe.s_negmask[int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xc0000000>>30))], int32(16)), s_regtoa(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(bp + 4 + 0))&0xfffffff8>>3)), int32(_SLong))))
	}
	goto _13
_6:
	/* use xmm15 to adjust the instruction when the
	 * conversion to 2-address in emitf() would fail */
	v51 = (*(*_Ins)(unsafe.Pointer(bp))).to
	v52 = *(*_Ref)(unsafe.Pointer(bp + 8 + 1*4))
	v53 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v51)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v52)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v51)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v52)) + 0))&0xfffffff8>>3)))
	goto _54
_54:
	if v53 != 0 {
		*(*_Ref)(unsafe.Pointer(bp + 8 + 1*4)) = _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(int32(_XMM0)+libc.Int32FromInt32(15))&0x1fffffff<<3,
		}
		s_emitf(tls, qbe, __ccgo_ts+9487, bp, fn, f)
		s_emitf(tls, qbe, __ccgo_ts+9431, bp, fn, f)
		*(*_Ref)(unsafe.Pointer(bp + 8)) = (*(*_Ins)(unsafe.Pointer(bp))).to
	}
	goto Table
_7:
	/* copies are used for many things; see my note
	 * to understand how to load big constants:
	 * https://c9x.me/notes/2015-09-19.html */
	v56 = (*(*_Ins)(unsafe.Pointer(bp))).to
	v57 = v56
	v58 = _Ref{}
	v59 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v57)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v58)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v57)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v58)) + 0))&0xfffffff8>>3)))
	goto _60
_60:
	if v59 != 0 {
		v61 = -int32(1)
		goto _62
	}
	v61 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v56)) + 0)) & 0x7 >> 0))
	goto _62
_62:
	if !(v61 != int32(_RMem)) {
		libc.X__assert_fail(tls, __ccgo_ts+9500, __ccgo_ts+9087, uint32(455), uintptr(unsafe.Pointer(&qbe.s___func__223)))
	}
	v63 = (*(*_Ins)(unsafe.Pointer(bp))).to
	v64 = _Ref{}
	v65 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v63)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v64)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v63)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v64)) + 0))&0xfffffff8>>3)))
	goto _66
_66:
	if v71 = v65 != 0; !v71 {
		v67 = *(*_Ref)(unsafe.Pointer(bp + 8))
		v68 = _Ref{}
		v69 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v67)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v68)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v67)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v68)) + 0))&0xfffffff8>>3)))
		goto _70
	_70:
	}
	if v71 || v69 != 0 {
		goto _13
	}
	v72 = (*(*_Ins)(unsafe.Pointer(bp))).to
	v73 = *(*_Ref)(unsafe.Pointer(bp + 8))
	v74 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v72)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v73)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v72)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v73)) + 0))&0xfffffff8>>3)))
	goto _75
_75:
	if v74 != 0 {
		goto _13
	}
	v76 = *(*_Ref)(unsafe.Pointer(bp + 8))
	v77 = v76
	v78 = _Ref{}
	v79 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v77)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v78)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v77)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v78)) + 0))&0xfffffff8>>3)))
	goto _80
_80:
	if v79 != 0 {
		v81 = -int32(1)
		goto _82
	}
	v81 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v76)) + 0)) & 0x7 >> 0))
	goto _82
_82:
	t0 = v81
	if int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xc0000000>>30)) == int32(_Kl) && t0 == int32(_RCon) && (*(*_Con)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 8 + 0))&0xfffffff8>>3)))*32))).type1 == int32(_CBits) {
		val = *(*_int64_t)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 8 + 0))&0xfffffff8>>3)))*32 + 16))
		if x_isreg(tls, qbe, (*(*_Ins)(unsafe.Pointer(bp))).to) != 0 {
			if val >= 0 && val <= int64(libc.Uint32FromUint32(4294967295)) {
				s_emitf(tls, qbe, __ccgo_ts+8172, bp, fn, f)
				goto _13
			}
		}
		v83 = (*(*_Ins)(unsafe.Pointer(bp))).to
		v84 = v83
		v85 = _Ref{}
		v86 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v84)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v85)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v84)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v85)) + 0))&0xfffffff8>>3)))
		goto _87
	_87:
		if v86 != 0 {
			v88 = -int32(1)
			goto _89
		}
		v88 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v83)) + 0)) & 0x7 >> 0))
		goto _89
	_89:
		if v88 == int32(_RSlot) {
			if val < int64(-libc.Int32FromInt32(2147483647)-libc.Int32FromInt32(1)) || val > int64(libc.Int32FromInt32(m_INT32_MAX)) {
				s_emitf(tls, qbe, __ccgo_ts+9520, bp, fn, f)
				s_emitf(tls, qbe, __ccgo_ts+9532, bp, fn, f)
				goto _13
			}
		}
	}
	if x_isreg(tls, qbe, (*(*_Ins)(unsafe.Pointer(bp))).to) != 0 && t0 == int32(_RCon) && (*(*_Con)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 8 + 0))&0xfffffff8>>3)))*32))).type1 == int32(_CAddr) {
		s_emitf(tls, qbe, __ccgo_ts+8382, bp, fn, f)
		goto _13
	}
	v90 = (*(*_Ins)(unsafe.Pointer(bp))).to
	v91 = v90
	v92 = _Ref{}
	v93 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v91)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v92)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v91)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v92)) + 0))&0xfffffff8>>3)))
	goto _94
_94:
	if v93 != 0 {
		v95 = -int32(1)
		goto _96
	}
	v95 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v90)) + 0)) & 0x7 >> 0))
	goto _96
_96:
	if v95 == int32(_RSlot) && (t0 == int32(_RSlot) || t0 == int32(_RMem)) {
		if int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xc0000000>>30))&int32(1) != 0 {
			v97 = int32(_Kd)
		} else {
			v97 = int32(_Ks)
		}
		libc.SetBitFieldPtr32Uint32(bp+0, uint32(v97), 30, 0xc0000000)
		*(*_Ref)(unsafe.Pointer(bp + 8 + 1*4)) = _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(int32(_XMM0)+libc.Int32FromInt32(15))&0x1fffffff<<3,
		}
		s_emitf(tls, qbe, __ccgo_ts+9550, bp, fn, f)
		s_emitf(tls, qbe, __ccgo_ts+9563, bp, fn, f)
		goto _13
	}
	/* conveniently, the assembler knows if it
	 * should use movabsq when reading movq */
	s_emitf(tls, qbe, __ccgo_ts+9431, bp, fn, f)
	goto _13
_8:
	if v105 = !(qbe.x_T.apple != 0); v105 {
		v98 = *(*_Ref)(unsafe.Pointer(bp + 8))
		v99 = v98
		v100 = _Ref{}
		v101 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v99)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v100)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v99)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v100)) + 0))&0xfffffff8>>3)))
		goto _102
	_102:
		if v101 != 0 {
			v103 = -int32(1)
			goto _104
		}
		v103 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v98)) + 0)) & 0x7 >> 0))
		goto _104
	_104:
	}
	if v105 && v103 == int32(_RCon) && (*(*_Con)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 8 + 0))&0xfffffff8>>3)))*32))).sym.type1 == int32(_SThr) {
		/* derive the symbol address from the TCB
		 * address at offset 0 of %fs */
		if !(x_isreg(tls, qbe, (*(*_Ins)(unsafe.Pointer(bp))).to) != 0) {
			libc.X__assert_fail(tls, __ccgo_ts+9576, __ccgo_ts+9087, uint32(501), uintptr(unsafe.Pointer(&qbe.s___func__223)))
		}
		con = (*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 8 + 0))&0xfffffff8>>3)))*32
		sym = x_str(tls, qbe, (*_Con)(unsafe.Pointer(con)).sym.id)
		s_emitf(tls, qbe, __ccgo_ts+9588, bp, fn, f)
		if int32(*(*int8)(unsafe.Pointer(sym))) == int32('"') {
			v107 = __ccgo_ts + 6622
		} else {
			v107 = uintptr(unsafe.Pointer(&qbe.x_T)) + 140
		}
		libc.Xfprintf(tls, f, __ccgo_ts+9605, libc.VaList(bp+24, v107, sym))
		if *(*_int64_t)(unsafe.Pointer(con + 16)) != 0 {
			libc.Xfprintf(tls, f, __ccgo_ts+9131, libc.VaList(bp+24, *(*_int64_t)(unsafe.Pointer(con + 16))))
		}
		libc.Xfprintf(tls, f, __ccgo_ts+9622, libc.VaList(bp+24, s_regtoa(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(bp + 4 + 0))&0xfffffff8>>3)), int32(_SLong)), s_regtoa(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(bp + 4 + 0))&0xfffffff8>>3)), int32(_SLong))))
		goto _13
	}
	goto Table
_9:
	/* calls simply have a weird syntax in AT&T
	 * assembly... */
	v108 = *(*_Ref)(unsafe.Pointer(bp + 8))
	v109 = v108
	v110 = _Ref{}
	v111 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v109)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v110)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v109)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v110)) + 0))&0xfffffff8>>3)))
	goto _112
_112:
	if v111 != 0 {
		v113 = -int32(1)
		goto _114
	}
	v113 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v108)) + 0)) & 0x7 >> 0))
	goto _114
_114:
	switch v113 {
	case int32(_RCon):
		libc.Xfprintf(tls, f, __ccgo_ts+9636, 0)
		s_emitcon(tls, qbe, (*_Fn)(unsafe.Pointer(fn)).con+uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 8 + 0))&0xfffffff8>>3)))*32, f)
		libc.Xfprintf(tls, f, __ccgo_ts+113, 0)
	case int32(_RTmp):
		s_emitf(tls, qbe, __ccgo_ts+9644, bp, fn, f)
	default:
		x_die_(tls, qbe, __ccgo_ts+9087, __ccgo_ts+9655, 0)
	}
	goto _13
_10:
	/* there is no good reason why this is here
	 * maybe we should split Osalloc in 2 different
	 * instructions depending on the result
	 */
	s_emitf(tls, qbe, __ccgo_ts+9677, bp, fn, f)
	v115 = (*(*_Ins)(unsafe.Pointer(bp))).to
	v116 = _Ref{}
	v117 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v115)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v116)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v115)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v116)) + 0))&0xfffffff8>>3)))
	goto _118
_118:
	if !(v117 != 0) {
		s_emitcopy(tls, qbe, (*(*_Ins)(unsafe.Pointer(bp))).to, _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_RSP)&0x1fffffff<<3,
		}, int32(_Kl), fn, f)
	}
	goto _13
_11:
	if int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xc0000000>>30))>>libc.Int32FromInt32(1) == 0 {
		goto Table
	}
	/* for floats, there is no swap instruction
	 * so we use xmm15 as a temporary
	 */
	s_emitcopy(tls, qbe, _Ref{
		__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(int32(_XMM0)+libc.Int32FromInt32(15))&0x1fffffff<<3,
	}, *(*_Ref)(unsafe.Pointer(bp + 8)), int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xc0000000>>30)), fn, f)
	s_emitcopy(tls, qbe, *(*_Ref)(unsafe.Pointer(bp + 8)), *(*_Ref)(unsafe.Pointer(bp + 8 + 1*4)), int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xc0000000>>30)), fn, f)
	s_emitcopy(tls, qbe, *(*_Ref)(unsafe.Pointer(bp + 8 + 1*4)), _Ref{
		__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(int32(_XMM0)+libc.Int32FromInt32(15))&0x1fffffff<<3,
	}, int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xc0000000>>30)), fn, f)
	goto _13
_12:
	x_emitdbgloc(tls, qbe, uint32(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 8 + 0))&0xfffffff8>>3))), f)
	goto _13
_13:
}

func s_framesz(tls *libc.TLS, qbe *QBE, fn uintptr) (r _uint64_t) {
	var f, i, o _uint64_t
	_, _, _ = f, i, o
	/* specific to NAlign == 3 */
	i = uint64(0)
	o = libc.Uint64FromInt32(0)
	for {
		if !(i < uint64(_NCLR)) {
			break
		}
		o = _uint64_t(uint64(o) ^ libc.Uint64FromInt32(1)&((*_Fn)(unsafe.Pointer(fn)).reg>>qbe.x_amd64_sysv_rclob[i]))
		goto _1
	_1:
		i++
	}
	f = uint64((*_Fn)(unsafe.Pointer(fn)).slot)
	f = (f + uint64(3)) & uint64(-libc.Int32FromInt32(4))
	return uint64(4)*f + uint64(8)*o + uint64(int32(176)*int32((*_Fn)(unsafe.Pointer(fn)).vararg))
}

func x_amd64_emitfn(tls *libc.TLS, qbe *QBE, fn uintptr, f uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var b, i, r, s, v12 uintptr
	var c, lbl, n, o int32
	var fs _uint64_t
	var _ /* itmp at bp+0 */ _Ins
	_, _, _, _, _, _, _, _, _, _ = b, c, fs, i, lbl, n, o, r, s, v12
	x_emitfnlnk(tls, qbe, fn+78, fn+160, f)
	libc.Xfputs(tls, __ccgo_ts+9715, f)
	fs = s_framesz(tls, qbe, fn)
	if fs != 0 {
		libc.Xfprintf(tls, f, __ccgo_ts+9745, libc.VaList(bp+24, fs))
	}
	if (*_Fn)(unsafe.Pointer(fn)).vararg != 0 {
		o = -int32(176)
		r = uintptr(unsafe.Pointer(&qbe.x_amd64_sysv_rsave))
		for {
			if !(r < uintptr(unsafe.Pointer(&qbe.x_amd64_sysv_rsave))+6*4) {
				break
			}
			libc.Xfprintf(tls, f, __ccgo_ts+9764, libc.VaList(bp+24, *(*uintptr)(unsafe.Pointer(uintptr(unsafe.Pointer(&qbe.s_rname)) + uintptr(*(*int32)(unsafe.Pointer(r)))*32)), o))
			goto _1
		_1:
			r += 4
			o += int32(8)
		}
		n = 0
		for {
			if !(n < int32(8)) {
				break
			}
			libc.Xfprintf(tls, f, __ccgo_ts+9787, libc.VaList(bp+24, n, o))
			goto _2
		_2:
			n++
			o += int32(16)
		}
	}
	r = uintptr(unsafe.Pointer(&qbe.x_amd64_sysv_rclob))
	for {
		if !(r < uintptr(unsafe.Pointer(&qbe.x_amd64_sysv_rclob))+uintptr(_NCLR)*4) {
			break
		}
		if (*_Fn)(unsafe.Pointer(fn)).reg&(libc.Uint64FromInt32(1)<<*(*int32)(unsafe.Pointer(r))) != 0 {
			*(*_Ref)(unsafe.Pointer(bp + 8)) = _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(*(*int32)(unsafe.Pointer(r)))&0x1fffffff<<3,
			}
			s_emitf(tls, qbe, __ccgo_ts+9815, bp, fn, f)
			fs += uint64(8)
		}
		goto _3
	_3:
		r += 4
	}
	lbl = 0
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		if lbl != 0 || (*_Blk)(unsafe.Pointer(b)).npred > uint32(1) {
			libc.Xfprintf(tls, f, __ccgo_ts+9825, libc.VaList(bp+24, uintptr(unsafe.Pointer(&qbe.x_T))+136, uint32(uint32(qbe.s_id0))+(*_Blk)(unsafe.Pointer(b)).id))
		}
		i = (*_Blk)(unsafe.Pointer(b)).ins
		for {
			if !(i != (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
				break
			}
			s_emitins(tls, qbe, *(*_Ins)(unsafe.Pointer(i)), fn, f)
			goto _5
		_5:
			i += 16
		}
		lbl = int32(1)
		switch int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) {
		case int32(_Jhlt):
			goto _6
		case int32(_Jret0):
			goto _7
		case int32(_Jjmp):
			goto _8
		default:
			goto _9
		}
		goto _10
	_6:
		libc.Xfprintf(tls, f, __ccgo_ts+9834, 0)
		goto _10
	_7:
		if (*_Fn)(unsafe.Pointer(fn)).dynalloc != 0 {
			libc.Xfprintf(tls, f, __ccgo_ts+9840, libc.VaList(bp+24, fs))
		}
		r = uintptr(unsafe.Pointer(&qbe.x_amd64_sysv_rclob)) + uintptr(_NCLR)*4
		for {
			if !(r > uintptr(unsafe.Pointer(&qbe.x_amd64_sysv_rclob))) {
				break
			}
			r -= 4
			v12 = r
			if (*_Fn)(unsafe.Pointer(fn)).reg&(libc.Uint64FromInt32(1)<<*(*int32)(unsafe.Pointer(v12))) != 0 {
				*(*_Ref)(unsafe.Pointer(bp + 8)) = _Ref{
					__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(*(*int32)(unsafe.Pointer(r)))&0x1fffffff<<3,
				}
				s_emitf(tls, qbe, __ccgo_ts+9878, bp, fn, f)
			}
			goto _11
		_11:
		}
		libc.Xfprintf(tls, f, __ccgo_ts+9887, 0)
		goto _10
	_8:
	Jmp:
		if (*_Blk)(unsafe.Pointer(b)).s1 != (*_Blk)(unsafe.Pointer(b)).link {
			libc.Xfprintf(tls, f, __ccgo_ts+9900, libc.VaList(bp+24, uintptr(unsafe.Pointer(&qbe.x_T))+136, uint32(uint32(qbe.s_id0))+(*_Blk)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b)).s1)).id))
		} else {
			lbl = 0
		}
		goto _10
	_9:
		c = int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) - int32(_Jjf)
		if 0 <= c && c <= int32(_NCmp) {
			if (*_Blk)(unsafe.Pointer(b)).link == (*_Blk)(unsafe.Pointer(b)).s2 {
				s = (*_Blk)(unsafe.Pointer(b)).s1
				(*_Blk)(unsafe.Pointer(b)).s1 = (*_Blk)(unsafe.Pointer(b)).s2
				(*_Blk)(unsafe.Pointer(b)).s2 = s
			} else {
				c = x_cmpneg(tls, qbe, c)
			}
			libc.Xfprintf(tls, f, __ccgo_ts+9913, libc.VaList(bp+24, qbe.s_ctoa[c], uintptr(unsafe.Pointer(&qbe.x_T))+136, uint32(uint32(qbe.s_id0))+(*_Blk)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b)).s2)).id))
			goto Jmp
		}
		x_die_(tls, qbe, __ccgo_ts+9087, __ccgo_ts+9926, libc.VaList(bp+24, int32((*_Blk)(unsafe.Pointer(b)).jmp.type1)))
	_10:
		goto _4
	_4:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	qbe.s_id0 = int32(uint32(qbe.s_id0) + (*_Fn)(unsafe.Pointer(fn)).nblk)
	if !(qbe.x_T.apple != 0) {
		x_elf_emitfnfin(tls, qbe, fn+78, f)
	}
}

type _Arm64Reg = int32

const _R0 = 1

const _R1 = 2

const _R2 = 3

const _R3 = 4

const _R4 = 5

const _R5 = 6

const _R6 = 7

const _R7 = 8

const _R81 = 9

const _R91 = 10

const _R101 = 11

const _R111 = 12

const _R121 = 13

const _R131 = 14

const _R141 = 15

const _R151 = 16

const _IP0 = 17

const _IP1 = 18

const _R18 = 19

const _R19 = 20

const _R20 = 21

const _R21 = 22

const _R22 = 23

const _R23 = 24

const _R24 = 25

const _R25 = 26

const _R26 = 27

const _R27 = 28

const _R28 = 29

const _FP = 30

const _LR = 31

const _SP = 32

const _V0 = 33

const _V1 = 34

const _V2 = 35

const _V3 = 36

const _V4 = 37

const _V5 = 38

const _V6 = 39

const _V7 = 40

const _V8 = 41

const _V9 = 42

const _V10 = 43

const _V11 = 44

const _V12 = 45

const _V13 = 46

const _V14 = 47

const _V15 = 48

const _V16 = 49

const _V17 = 50

const _V18 = 51

const _V19 = 52

const _V20 = 53

const _V21 = 54

const _V22 = 55

const _V23 = 56

const _V24 = 57

const _V25 = 58

const _V26 = 59

const _V27 = 60

const _V28 = 61

const _V29 = 62

const _V30 = 63

const _NFPR1 = 31

const _NGPR1 = 32

const _NGPS1 = 20

const _NFPS1 = 23

const _NCLR1 = 18

func s_arm64_memargs(tls *libc.TLS, qbe *QBE, op int32) (r int32) {
	_ = op
	return 0
}

func (qbe *QBE) init3() {
	p := unsafe.Pointer(&qbe.x_T_arm64)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(x_arm64_retregs)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(x_arm64_argregs)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(s_arm64_memargs)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(x_elimsb)
	*(*uintptr)(unsafe.Add(p, 104)) = __ccgo_fp(x_arm64_abi)
	*(*uintptr)(unsafe.Add(p, 112)) = __ccgo_fp(x_arm64_isel)
	*(*uintptr)(unsafe.Add(p, 120)) = __ccgo_fp(x_arm64_emitfn)
	*(*uintptr)(unsafe.Add(p, 128)) = __ccgo_fp(x_elf_emitfin)
}

func (qbe *QBE) init4() {
	p := unsafe.Pointer(&qbe.x_T_arm64_apple)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(x_arm64_retregs)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(x_arm64_argregs)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(s_arm64_memargs)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(x_apple_extsb)
	*(*uintptr)(unsafe.Add(p, 104)) = __ccgo_fp(x_arm64_abi)
	*(*uintptr)(unsafe.Add(p, 112)) = __ccgo_fp(x_arm64_isel)
	*(*uintptr)(unsafe.Add(p, 120)) = __ccgo_fp(x_arm64_emitfn)
	*(*uintptr)(unsafe.Add(p, 128)) = __ccgo_fp(x_macho_emitfin)
}

type _make_sure_globals_are_not_arguments = [1]int8

type _make_sure_arrays_size_ok = [1]int8

type _Class = struct {
	class int8
	ishfa int8
	hfa   struct {
		base int8
		size _uchar
	}
	size  _uint
	align _uint
	t     uintptr
	nreg  _uchar
	ngp   _uchar
	nfp   _uchar
	reg   [4]int32
	cls   [4]int32
}

type _Insl = struct {
	i    _Ins
	link uintptr
}

type _Params = struct {
	ngp _uint
	nfp _uint
	stk _uint
}

const _Cstk = 1

const /* pass on the stack */
_Cptr = 2

type _Class1 = struct {
	class int8
	ishfa int8
	hfa   struct {
		base int8
		size _uchar
	}
	size         _uint
	align        _uint
	t            uintptr
	nreg         _uchar
	ngp          _uchar
	nfp          _uchar
	reg          [4]int32
	cls          [4]int32
	__ccgo_pad11 [4]byte
}

type _Insl1 = struct {
	i    _Ins
	link uintptr
}

type _Params1 = struct {
	ngp _uint
	nfp _uint
	stk _uint
}

/* layout of call's second argument (RCall)
 *
 *         13
 *  29   14 |    9    5   2  0
 *  |0.00|x|x|xxxx|xxxx|xxx|xx|                  range
 *        | |    |    |   |  ` gp regs returned (0..2)
 *        | |    |    |   ` fp regs returned    (0..4)
 *        | |    |    ` gp regs passed          (0..8)
 *        | |     ` fp regs passed              (0..8)
 *        | ` indirect result register x8 used  (0..1)
 *        ` env pointer passed in x9            (0..1)
 */

func s_isfloatv(tls *libc.TLS, qbe *QBE, t uintptr, cls uintptr) (r int32) {
	var f uintptr
	var n _uint
	_, _ = f, n
	n = uint32(0)
	for {
		if !(n < (*_Typ)(unsafe.Pointer(t)).nunion) {
			break
		}
		f = (*_Typ)(unsafe.Pointer(t)).fields + uintptr(n)*264
		for {
			if !((*_Field)(unsafe.Pointer(f)).type1 != int32(_FEnd)) {
				break
			}
			switch (*_Field)(unsafe.Pointer(f)).type1 {
			case int32(_Fs):
				if int32(*(*int8)(unsafe.Pointer(cls))) == int32(_Kd) {
					return 0
				}
				*(*int8)(unsafe.Pointer(cls)) = int8(_Ks)
			case int32(_Fd):
				if int32(*(*int8)(unsafe.Pointer(cls))) == int32(_Ks) {
					return 0
				}
				*(*int8)(unsafe.Pointer(cls)) = int8(_Kd)
			case int32(_FTyp):
				if s_isfloatv(tls, qbe, qbe.x_typ+uintptr((*_Field)(unsafe.Pointer(f)).len1)*112, cls) != 0 {
					break
				}
				/* fall through */
				fallthrough
			default:
				return 0
			}
			goto _2
		_2:
			f += 8
		}
		goto _1
	_1:
		n++
	}
	return int32(1)
}

func s_typclass1(tls *libc.TLS, qbe *QBE, c uintptr, t uintptr, gp uintptr, fp uintptr) {
	var n _uint
	var sz _uint64_t
	var v2 int32
	var v4, v6, p1 uintptr
	_, _, _, _, _, _ = n, sz, v2, v4, v6, p1
	sz = ((*_Typ)(unsafe.Pointer(t)).size + uint64(7)) & uint64(-libc.Int32FromInt32(8))
	(*_Class)(unsafe.Pointer(c)).t = t
	(*_Class)(unsafe.Pointer(c)).class = 0
	(*_Class)(unsafe.Pointer(c)).ngp = uint8(0)
	(*_Class)(unsafe.Pointer(c)).nfp = uint8(0)
	(*_Class)(unsafe.Pointer(c)).align = uint32(8)
	if (*_Typ)(unsafe.Pointer(t)).align > int32(3) {
		x_err(tls, qbe, __ccgo_ts+9944, 0)
	}
	if (*_Typ)(unsafe.Pointer(t)).isdark != 0 || sz > uint64(16) || sz == uint64(0) {
		/* large structs are replaced by a
		 * pointer to some caller-allocated
		 * memory */
		p1 = c
		*(*int8)(unsafe.Pointer(p1)) = int8(int32(*(*int8)(unsafe.Pointer(p1))) | int32(_Cptr))
		(*_Class)(unsafe.Pointer(c)).size = uint32(8)
		(*_Class)(unsafe.Pointer(c)).ngp = uint8(1)
		*(*int32)(unsafe.Pointer(c + 28)) = *(*int32)(unsafe.Pointer(gp))
		*(*int32)(unsafe.Pointer(c + 44)) = int32(_Kl)
		return
	}
	(*_Class)(unsafe.Pointer(c)).size = uint32(uint32(sz))
	(*_Class)(unsafe.Pointer(c)).hfa.base = int8(_Kx)
	(*_Class)(unsafe.Pointer(c)).ishfa = int8(s_isfloatv(tls, qbe, t, c+2))
	if int32((*_Class)(unsafe.Pointer(c)).hfa.base)&int32(1) != 0 {
		v2 = int32(8)
	} else {
		v2 = int32(4)
	}
	(*_Class)(unsafe.Pointer(c)).hfa.size = uint8((*_Typ)(unsafe.Pointer(t)).size / uint64(v2))
	if (*_Class)(unsafe.Pointer(c)).ishfa != 0 {
		n = uint32(0)
		for {
			if !(n < uint32((*_Class)(unsafe.Pointer(c)).hfa.size)) {
				break
			}
			v4 = fp
			fp += 4
			*(*int32)(unsafe.Pointer(c + 28 + uintptr(n)*4)) = *(*int32)(unsafe.Pointer(v4))
			*(*int32)(unsafe.Pointer(c + 44 + uintptr(n)*4)) = int32((*_Class)(unsafe.Pointer(c)).hfa.base)
			goto _3
		_3:
			n++
			(*_Class)(unsafe.Pointer(c)).nfp++
		}
	} else {
		n = uint32(0)
		for {
			if !(uint64(uint64(n)) < sz/uint64(8)) {
				break
			}
			v6 = gp
			gp += 4
			*(*int32)(unsafe.Pointer(c + 28 + uintptr(n)*4)) = *(*int32)(unsafe.Pointer(v6))
			*(*int32)(unsafe.Pointer(c + 44 + uintptr(n)*4)) = int32(_Kl)
			goto _5
		_5:
			n++
			(*_Class)(unsafe.Pointer(c)).ngp++
		}
	}
	(*_Class)(unsafe.Pointer(c)).nreg = uint8(uint8(n))
}

func s_sttmps(tls *libc.TLS, qbe *QBE, tmp uintptr, cls uintptr, nreg _uint, mem _Ref, fn uintptr) {
	var n _uint
	var off _uint64_t
	var r _Ref
	var v3 int32
	_, _, _, _ = n, off, r, v3
	if !(nreg <= uint32(4)) {
		libc.X__assert_fail(tls, __ccgo_ts+9987, __ccgo_ts+9997, uint32(144), uintptr(unsafe.Pointer(&qbe.s___func__44)))
	}
	off = uint64(0)
	n = uint32(0)
	for {
		if !(n < nreg) {
			break
		}
		*(*_Ref)(unsafe.Pointer(tmp + uintptr(n)*4)) = x_newtmp(tls, qbe, __ccgo_ts+7306, *(*int32)(unsafe.Pointer(cls + uintptr(n)*4)), fn)
		r = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
		x_emit(tls, qbe, qbe.s_store3[*(*int32)(unsafe.Pointer(cls + uintptr(n)*4))], 0, _Ref{}, *(*_Ref)(unsafe.Pointer(tmp + uintptr(n)*4)), r)
		x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r, mem, x_getcon(tls, qbe, int64(int64(off)), fn))
		if *(*int32)(unsafe.Pointer(cls + uintptr(n)*4))&int32(1) != 0 {
			v3 = int32(8)
		} else {
			v3 = int32(4)
		}
		off += uint64(v3)
		goto _2
	_2:
		n++
	}
}

// C documentation
//
//	/* todo, may read out of bounds */
func s_ldregs(tls *libc.TLS, qbe *QBE, reg uintptr, cls uintptr, n int32, mem _Ref, fn uintptr) {
	var i, v2 int32
	var off _uint64_t
	var r _Ref
	_, _, _, _ = i, off, r, v2
	off = uint64(0)
	i = 0
	for {
		if !(i < n) {
			break
		}
		r = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
		x_emit(tls, qbe, int32(_Oload), *(*int32)(unsafe.Pointer(cls + uintptr(i)*4)), _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(*(*int32)(unsafe.Pointer(reg + uintptr(i)*4)))&0x1fffffff<<3,
		}, r, _Ref{})
		x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r, mem, x_getcon(tls, qbe, int64(int64(off)), fn))
		if *(*int32)(unsafe.Pointer(cls + uintptr(i)*4))&int32(1) != 0 {
			v2 = int32(8)
		} else {
			v2 = int32(4)
		}
		off += uint64(v2)
		goto _1
	_1:
		i++
	}
}

func s_selret1(tls *libc.TLS, qbe *QBE, b uintptr, fn uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var cty, j, k, v5, v7 int32
	var r, v2, v3, v4 _Ref
	var _ /* cr at bp+0 */ _Class
	_, _, _, _, _, _, _, _, _ = cty, j, k, r, v2, v3, v4, v5, v7
	j = int32((*_Blk)(unsafe.Pointer(b)).jmp.type1)
	if !(uint32(j)-uint32(_Jretw) <= uint32(int32(_Jret0)-int32(_Jretw))) || j == int32(_Jret0) {
		return
	}
	r = (*_Blk)(unsafe.Pointer(b)).jmp.arg
	(*_Blk)(unsafe.Pointer(b)).jmp.type1 = int16(_Jret0)
	if j == int32(_Jretc) {
		s_typclass1(tls, qbe, bp, qbe.x_typ+uintptr((*_Fn)(unsafe.Pointer(fn)).retty)*112, uintptr(unsafe.Pointer(&qbe.s_gpreg)), uintptr(unsafe.Pointer(&qbe.s_fpreg)))
		if int32((*(*_Class)(unsafe.Pointer(bp))).class)&int32(_Cptr) != 0 {
			v2 = (*_Fn)(unsafe.Pointer(fn)).retr
			v3 = v2
			v4 = _Ref{}
			v5 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0xfffffff8>>3)))
			goto _6
		_6:
			if v5 != 0 {
				v7 = -int32(1)
				goto _8
			}
			v7 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0)) & 0x7 >> 0))
			goto _8
		_8:
			if !(v7 == int32(_RTmp)) {
				libc.X__assert_fail(tls, __ccgo_ts+7282, __ccgo_ts+9997, uint32(190), uintptr(unsafe.Pointer(&qbe.s___func__224)))
			}
			x_emit(tls, qbe, int32(_Oblit1), 0, _Ref{}, _Ref{
				__ccgo0: uint32(_RInt)&0x7<<0 | uint32((*_Typ)(unsafe.Pointer((*(*_Class)(unsafe.Pointer(bp))).t)).size&libc.Uint64FromInt32(0x1fffffff))&0x1fffffff<<3,
			}, _Ref{})
			x_emit(tls, qbe, int32(_Oblit0), 0, _Ref{}, r, (*_Fn)(unsafe.Pointer(fn)).retr)
			cty = 0
		} else {
			s_ldregs(tls, qbe, bp+28, bp+44, int32((*(*_Class)(unsafe.Pointer(bp))).nreg), r, fn)
			cty = int32((*(*_Class)(unsafe.Pointer(bp))).nfp)<<int32(2) | int32((*(*_Class)(unsafe.Pointer(bp))).ngp)
		}
	} else {
		k = j - int32(_Jretw)
		if k>>int32(1) == 0 {
			x_emit(tls, qbe, int32(_Ocopy), k, _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_R0)&0x1fffffff<<3,
			}, r, _Ref{})
			cty = int32(1)
		} else {
			x_emit(tls, qbe, int32(_Ocopy), k, _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_V0)&0x1fffffff<<3,
			}, r, _Ref{})
			cty = libc.Int32FromInt32(1) << libc.Int32FromInt32(2)
		}
	}
	(*_Blk)(unsafe.Pointer(b)).jmp.arg = _Ref{
		__ccgo0: uint32(_RCall)&0x7<<0 | uint32(uint32(cty))&0x1fffffff<<3,
	}
}

func s_argsclass1(tls *libc.TLS, qbe *QBE, i0 uintptr, i1 uintptr, carg uintptr) (r int32) {
	var c, fp, gp, i, v20, v21, p19, p22, p23 uintptr
	var envc, nfp, ngp, va int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = c, envc, fp, gp, i, nfp, ngp, va, v20, v21, p19, p22, p23
	va = 0
	envc = 0
	gp = uintptr(unsafe.Pointer(&qbe.s_gpreg))
	fp = uintptr(unsafe.Pointer(&qbe.s_fpreg))
	ngp = int32(8)
	nfp = int32(8)
	i = i0
	c = carg
	for {
		if !(i < i1) {
			break
		}
		switch int32(_uint(*(*uint32)(unsafe.Pointer(i + 0)) & 0x3fffffff >> 0)) {
		case int32(_Oparub):
			goto _2
		case int32(_Oparsb):
			goto _3
		case int32(_Oargub):
			goto _4
		case int32(_Oargsb):
			goto _5
		case int32(_Oparuh):
			goto _6
		case int32(_Oparsh):
			goto _7
		case int32(_Oarguh):
			goto _8
		case int32(_Oargsh):
			goto _9
		case int32(_Oarg):
			goto _10
		case int32(_Opar):
			goto _11
		case int32(_Oargc):
			goto _12
		case int32(_Oparc):
			goto _13
		case int32(_Oarge):
			goto _14
		case int32(_Opare):
			goto _15
		case int32(_Oargv):
			goto _16
		default:
			goto _17
		}
		goto _18
	_5:
	_4:
	_3:
	_2:
		(*_Class)(unsafe.Pointer(c)).size = uint32(1)
		goto Scalar
	_9:
	_8:
	_7:
	_6:
		(*_Class)(unsafe.Pointer(c)).size = uint32(2)
		goto Scalar
	_11:
	_10:
		(*_Class)(unsafe.Pointer(c)).size = uint32(8)
		if qbe.x_T.apple != 0 && !(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30))&libc.Int32FromInt32(1) != 0) {
			(*_Class)(unsafe.Pointer(c)).size = uint32(4)
		}
	Scalar:
		(*_Class)(unsafe.Pointer(c)).align = (*_Class)(unsafe.Pointer(c)).size
		*(*int32)(unsafe.Pointer(c + 44)) = int32(_uint(*(*uint32)(unsafe.Pointer(i + 0)) & 0xc0000000 >> 30))
		if va != 0 {
			p19 = c
			*(*int8)(unsafe.Pointer(p19)) = int8(int32(*(*int8)(unsafe.Pointer(p19))) | int32(_Cstk))
			(*_Class)(unsafe.Pointer(c)).size = uint32(8)
			(*_Class)(unsafe.Pointer(c)).align = uint32(8)
			goto _18
		}
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30))>>libc.Int32FromInt32(1) == 0 && ngp > 0 {
			ngp--
			v20 = gp
			gp += 4
			*(*int32)(unsafe.Pointer(c + 28)) = *(*int32)(unsafe.Pointer(v20))
			goto _18
		}
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30))>>libc.Int32FromInt32(1) == int32(1) && nfp > 0 {
			nfp--
			v21 = fp
			fp += 4
			*(*int32)(unsafe.Pointer(c + 28)) = *(*int32)(unsafe.Pointer(v21))
			goto _18
		}
		p22 = c
		*(*int8)(unsafe.Pointer(p22)) = int8(int32(*(*int8)(unsafe.Pointer(p22))) | int32(_Cstk))
		goto _18
	_13:
	_12:
		s_typclass1(tls, qbe, c, qbe.x_typ+uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 8 + 0))&0xfffffff8>>3)))*112, gp, fp)
		if int32((*_Class)(unsafe.Pointer(c)).ngp) <= ngp {
			if int32((*_Class)(unsafe.Pointer(c)).nfp) <= nfp {
				ngp -= int32((*_Class)(unsafe.Pointer(c)).ngp)
				nfp -= int32((*_Class)(unsafe.Pointer(c)).nfp)
				gp += uintptr((*_Class)(unsafe.Pointer(c)).ngp) * 4
				fp += uintptr((*_Class)(unsafe.Pointer(c)).nfp) * 4
				goto _18
			} else {
				nfp = 0
			}
		} else {
			ngp = 0
		}
		p23 = c
		*(*int8)(unsafe.Pointer(p23)) = int8(int32(*(*int8)(unsafe.Pointer(p23))) | int32(_Cstk))
		goto _18
	_15:
	_14:
		*(*int32)(unsafe.Pointer(c + 28)) = int32(_R91)
		*(*int32)(unsafe.Pointer(c + 44)) = int32(_Kl)
		envc = int32(1)
		goto _18
	_16:
		va = libc.BoolInt32(int32(qbe.x_T.apple) != 0)
		goto _18
	_17:
		x_die_(tls, qbe, __ccgo_ts+9997, __ccgo_ts+4061, 0)
	_18:
		goto _1
	_1:
		i += 16
		c += 64
	}
	return int32(int64(envc<<int32(14)) | (int64(int64(gp))-___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.s_gpreg))))/4<<int32(5) | (int64(int64(fp))-___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.s_fpreg))))/4<<int32(9))
}

func x_arm64_retregs(tls *libc.TLS, qbe *QBE, _r _Ref, p uintptr) (r _bits) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var b _bits
	var nfp, ngp, v10, v5, v7, v9 int32
	var v2, v3, v4 _Ref
	_, _, _, _, _, _, _, _, _, _ = b, nfp, ngp, v10, v2, v3, v4, v5, v7, v9
	v2 = *(*_Ref)(unsafe.Pointer(bp))
	v3 = v2
	v4 = _Ref{}
	v5 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0xfffffff8>>3)))
	goto _6
_6:
	if v5 != 0 {
		v7 = -int32(1)
		goto _8
	}
	v7 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0)) & 0x7 >> 0))
	goto _8
_8:
	if !(v7 == int32(_RCall)) {
		libc.X__assert_fail(tls, __ccgo_ts+7355, __ccgo_ts+9997, uint32(303), uintptr(unsafe.Pointer(&qbe.s___func__225)))
	}
	ngp = int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)) & int32(3)
	nfp = int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)) >> libc.Int32FromInt32(2) & int32(7)
	if p != 0 {
		*(*int32)(unsafe.Pointer(p)) = ngp
		*(*int32)(unsafe.Pointer(p + 1*4)) = nfp
	}
	b = uint64(0)
	for {
		v9 = ngp
		ngp--
		if !(v9 != 0) {
			break
		}
		b |= libc.Uint64FromInt32(1) << (int32(_R0) + ngp)
	}
	for {
		v10 = nfp
		nfp--
		if !(v10 != 0) {
			break
		}
		b |= libc.Uint64FromInt32(1) << (int32(_V0) + nfp)
	}
	return b
}

func x_arm64_argregs(tls *libc.TLS, qbe *QBE, _r _Ref, p uintptr) (r _bits) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var b _bits
	var nfp, ngp, x8, x9, v10, v5, v7, v9 int32
	var v2, v3, v4 _Ref
	_, _, _, _, _, _, _, _, _, _, _, _ = b, nfp, ngp, x8, x9, v10, v2, v3, v4, v5, v7, v9
	v2 = *(*_Ref)(unsafe.Pointer(bp))
	v3 = v2
	v4 = _Ref{}
	v5 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0xfffffff8>>3)))
	goto _6
_6:
	if v5 != 0 {
		v7 = -int32(1)
		goto _8
	}
	v7 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0)) & 0x7 >> 0))
	goto _8
_8:
	if !(v7 == int32(_RCall)) {
		libc.X__assert_fail(tls, __ccgo_ts+7355, __ccgo_ts+9997, uint32(324), uintptr(unsafe.Pointer(&qbe.s___func__226)))
	}
	ngp = int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)) >> libc.Int32FromInt32(5) & int32(15)
	nfp = int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)) >> libc.Int32FromInt32(9) & int32(15)
	x8 = int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)) >> libc.Int32FromInt32(13) & int32(1)
	x9 = int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)) >> libc.Int32FromInt32(14) & int32(1)
	if p != 0 {
		*(*int32)(unsafe.Pointer(p)) = ngp + x8 + x9
		*(*int32)(unsafe.Pointer(p + 1*4)) = nfp
	}
	b = uint64(0)
	for {
		v9 = ngp
		ngp--
		if !(v9 != 0) {
			break
		}
		b |= libc.Uint64FromInt32(1) << (int32(_R0) + ngp)
	}
	for {
		v10 = nfp
		nfp--
		if !(v10 != 0) {
			break
		}
		b |= libc.Uint64FromInt32(1) << (int32(_V0) + nfp)
	}
	return b | uint64(uint64(x8))<<int32(_R81) | uint64(uint64(x9))<<int32(_R91)
}

func s_stkblob(tls *libc.TLS, qbe *QBE, r _Ref, c uintptr, fn uintptr, ilp uintptr) {
	var al int32
	var il uintptr
	var sz _uint64_t
	var v1 uint64
	_, _, _, _ = al, il, sz, v1
	il = x_alloc(tls, qbe, uint64(24))
	al = (*_Typ)(unsafe.Pointer((*_Class)(unsafe.Pointer(c)).t)).align - int32(2) /* NAlign == 3 */
	if al < 0 {
		al = 0
	}
	if int32((*_Class)(unsafe.Pointer(c)).class)&int32(_Cptr) != 0 {
		v1 = (*_Typ)(unsafe.Pointer((*_Class)(unsafe.Pointer(c)).t)).size
	} else {
		v1 = uint64((*_Class)(unsafe.Pointer(c)).size)
	}
	sz = v1
	(*_Insl)(unsafe.Pointer(il)).i = _Ins{
		__ccgo0: uint32(int32(_Oalloc)+al)&0x3fffffff<<0 | uint32(_Kl)&0x3<<30,
		to:      r,
		arg: [2]_Ref{
			0: x_getcon(tls, qbe, int64(int64(sz)), fn),
		},
	}
	(*_Insl)(unsafe.Pointer(il)).link = *(*uintptr)(unsafe.Pointer(ilp))
	*(*uintptr)(unsafe.Pointer(ilp)) = il
}

func s_align(tls *libc.TLS, qbe *QBE, x _uint, al _uint) (r _uint) {
	return (x + al - uint32(1)) & -al
}

func s_selcall1(tls *libc.TLS, qbe *QBE, fn uintptr, i0 uintptr, i1 uintptr, ilp uintptr) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	var c, ca, i uintptr
	var cty, op, v4 int32
	var n, off, stk _uint
	var r, rstk, v2, v3 _Ref
	var _ /* cr at bp+0 */ _Class
	var _ /* tmp at bp+64 */ [4]_Ref
	_, _, _, _, _, _, _, _, _, _, _, _, _ = c, ca, cty, i, n, off, op, r, rstk, stk, v2, v3, v4
	ca = x_alloc(tls, qbe, uint64((int64(int64(i1))-int64(int64(i0)))/16)*uint64(64))
	cty = s_argsclass1(tls, qbe, i0, i1, ca)
	stk = uint32(0)
	i = i0
	c = ca
	for {
		if !(i < i1) {
			break
		}
		if int32((*_Class)(unsafe.Pointer(c)).class)&int32(_Cptr) != 0 {
			*(*_Ref)(unsafe.Pointer(i + 8)) = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
			s_stkblob(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8)), c, fn, ilp)
			libc.SetBitFieldPtr32Uint32(i+0, uint32(_Oarg), 0, 0x3fffffff)
		}
		if int32((*_Class)(unsafe.Pointer(c)).class)&int32(_Cstk) != 0 {
			stk = s_align(tls, qbe, stk, (*_Class)(unsafe.Pointer(c)).align)
			stk += (*_Class)(unsafe.Pointer(c)).size
		}
		goto _1
	_1:
		i += 16
		c += 64
	}
	stk = s_align(tls, qbe, stk, uint32(16))
	rstk = x_getcon(tls, qbe, int64(int64(stk)), fn)
	if stk != 0 {
		x_emit(tls, qbe, int32(_Oadd), int32(_Kl), _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_SP)&0x1fffffff<<3,
		}, _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_SP)&0x1fffffff<<3,
		}, rstk)
	}
	v2 = *(*_Ref)(unsafe.Pointer(i1 + 8 + 1*4))
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if !(v4 != 0) {
		s_typclass1(tls, qbe, bp, qbe.x_typ+uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i1 + 8 + 1*4 + 0))&0xfffffff8>>3)))*112, uintptr(unsafe.Pointer(&qbe.s_gpreg)), uintptr(unsafe.Pointer(&qbe.s_fpreg)))
		s_stkblob(tls, qbe, (*_Ins)(unsafe.Pointer(i1)).to, bp, fn, ilp)
		cty |= int32((*(*_Class)(unsafe.Pointer(bp))).nfp)<<int32(2) | int32((*(*_Class)(unsafe.Pointer(bp))).ngp)
		if int32((*(*_Class)(unsafe.Pointer(bp))).class)&int32(_Cptr) != 0 {
			/* spill & rega expect calls to be
			 * followed by copies from regs,
			 * so we emit a dummy
			 */
			cty |= libc.Int32FromInt32(1)<<libc.Int32FromInt32(13) | libc.Int32FromInt32(1)
			x_emit(tls, qbe, int32(_Ocopy), int32(_Kw), _Ref{}, _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_R0)&0x1fffffff<<3,
			}, _Ref{})
		} else {
			s_sttmps(tls, qbe, bp+64, bp+44, uint32((*(*_Class)(unsafe.Pointer(bp))).nreg), (*_Ins)(unsafe.Pointer(i1)).to, fn)
			n = uint32(0)
			for {
				if !(n < uint32((*(*_Class)(unsafe.Pointer(bp))).nreg)) {
					break
				}
				r = _Ref{
					__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(*(*int32)(unsafe.Pointer(bp + 28 + uintptr(n)*4)))&0x1fffffff<<3,
				}
				x_emit(tls, qbe, int32(_Ocopy), *(*int32)(unsafe.Pointer(bp + 44 + uintptr(n)*4)), (*(*[4]_Ref)(unsafe.Pointer(bp + 64)))[n], r, _Ref{})
				goto _6
			_6:
				n++
			}
		}
	} else {
		if int32(_uint(*(*uint32)(unsafe.Pointer(i1 + 0))&0xc0000000>>30))>>libc.Int32FromInt32(1) == 0 {
			x_emit(tls, qbe, int32(_Ocopy), int32(_uint(*(*uint32)(unsafe.Pointer(i1 + 0))&0xc0000000>>30)), (*_Ins)(unsafe.Pointer(i1)).to, _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_R0)&0x1fffffff<<3,
			}, _Ref{})
			cty |= int32(1)
		} else {
			x_emit(tls, qbe, int32(_Ocopy), int32(_uint(*(*uint32)(unsafe.Pointer(i1 + 0))&0xc0000000>>30)), (*_Ins)(unsafe.Pointer(i1)).to, _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_V0)&0x1fffffff<<3,
			}, _Ref{})
			cty |= libc.Int32FromInt32(1) << libc.Int32FromInt32(2)
		}
	}
	x_emit(tls, qbe, int32(_Ocall), 0, _Ref{}, *(*_Ref)(unsafe.Pointer(i1 + 8)), _Ref{
		__ccgo0: uint32(_RCall)&0x7<<0 | uint32(uint32(cty))&0x1fffffff<<3,
	})
	if cty&(libc.Int32FromInt32(1)<<libc.Int32FromInt32(13)) != 0 {
		/* struct return argument */
		x_emit(tls, qbe, int32(_Ocopy), int32(_Kl), _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_R81)&0x1fffffff<<3,
		}, (*_Ins)(unsafe.Pointer(i1)).to, _Ref{})
	}
	i = i0
	c = ca
	for {
		if !(i < i1) {
			break
		}
		if int32((*_Class)(unsafe.Pointer(c)).class)&int32(_Cstk) != 0 {
			goto _7
		}
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oarg) || int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oarge) {
			x_emit(tls, qbe, int32(_Ocopy), *(*int32)(unsafe.Pointer(c + 44)), _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(*(*int32)(unsafe.Pointer(c + 28)))&0x1fffffff<<3,
			}, *(*_Ref)(unsafe.Pointer(i + 8)), _Ref{})
		}
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oargc) {
			s_ldregs(tls, qbe, c+28, c+44, int32((*_Class)(unsafe.Pointer(c)).nreg), *(*_Ref)(unsafe.Pointer(i + 8 + 1*4)), fn)
		}
		goto _7
	_7:
		i += 16
		c += 64
	}
	/* populate the stack */
	off = uint32(0)
	i = i0
	c = ca
	for {
		if !(i < i1) {
			break
		}
		if int32((*_Class)(unsafe.Pointer(c)).class)&int32(_Cstk) == 0 {
			goto _8
		}
		off = s_align(tls, qbe, off, (*_Class)(unsafe.Pointer(c)).align)
		r = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oarg) || uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Oargsb) <= uint32(int32(_Oarguh)-int32(_Oargsb)) {
			switch (*_Class)(unsafe.Pointer(c)).size {
			case uint32(1):
				op = int32(_Ostoreb)
			case uint32(2):
				op = int32(_Ostoreh)
			case uint32(4):
				fallthrough
			case uint32(8):
				op = qbe.s_store3[*(*int32)(unsafe.Pointer(c + 44))]
			default:
				x_die_(tls, qbe, __ccgo_ts+9997, __ccgo_ts+4061, 0)
			}
			x_emit(tls, qbe, op, 0, _Ref{}, *(*_Ref)(unsafe.Pointer(i + 8)), r)
		} else {
			if !(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oargc)) {
				libc.X__assert_fail(tls, __ccgo_ts+3949, __ccgo_ts+9997, uint32(453), uintptr(unsafe.Pointer(&qbe.s___func__117)))
			}
			x_emit(tls, qbe, int32(_Oblit1), 0, _Ref{}, _Ref{
				__ccgo0: uint32(_RInt)&0x7<<0 | (*_Class)(unsafe.Pointer(c)).size&libc.Uint32FromInt32(0x1fffffff)&0x1fffffff<<3,
			}, _Ref{})
			x_emit(tls, qbe, int32(_Oblit0), 0, _Ref{}, *(*_Ref)(unsafe.Pointer(i + 8 + 1*4)), r)
		}
		x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r, _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_SP)&0x1fffffff<<3,
		}, x_getcon(tls, qbe, int64(int64(off)), fn))
		off += (*_Class)(unsafe.Pointer(c)).size
		goto _8
	_8:
		i += 16
		c += 64
	}
	if stk != 0 {
		x_emit(tls, qbe, int32(_Osub), int32(_Kl), _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_SP)&0x1fffffff<<3,
		}, _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_SP)&0x1fffffff<<3,
		}, rstk)
	}
	i = i0
	c = ca
	for {
		if !(i < i1) {
			break
		}
		if int32((*_Class)(unsafe.Pointer(c)).class)&int32(_Cptr) != 0 {
			x_emit(tls, qbe, int32(_Oblit1), 0, _Ref{}, _Ref{
				__ccgo0: uint32(_RInt)&0x7<<0 | uint32((*_Typ)(unsafe.Pointer((*_Class)(unsafe.Pointer(c)).t)).size&libc.Uint64FromInt32(0x1fffffff))&0x1fffffff<<3,
			}, _Ref{})
			x_emit(tls, qbe, int32(_Oblit0), 0, _Ref{}, *(*_Ref)(unsafe.Pointer(i + 8 + 1*4)), *(*_Ref)(unsafe.Pointer(i + 8)))
		}
		goto _10
	_10:
		i += 16
		c += 64
	}
}

func s_selpar1(tls *libc.TLS, qbe *QBE, fn uintptr, i0 uintptr, i1 uintptr) (r1 _Params) {
	bp := tls.Alloc(144)
	defer tls.Free(144)
	var c, ca, i, t, v5 uintptr
	var cty, n, op int32
	var off _uint
	var r _Ref
	var _ /* cr at bp+0 */ _Class
	var _ /* il at bp+64 */ uintptr
	var _ /* tmp at bp+72 */ [16]_Ref
	_, _, _, _, _, _, _, _, _, _ = c, ca, cty, i, n, off, op, r, t, v5
	ca = x_alloc(tls, qbe, uint64((int64(int64(i1))-int64(int64(i0)))/16)*uint64(64))
	qbe.x_curi = uintptr(unsafe.Pointer(&qbe.x_insb)) + uintptr(_NIns)*16
	cty = s_argsclass1(tls, qbe, i0, i1, ca)
	(*_Fn)(unsafe.Pointer(fn)).reg = x_arm64_argregs(tls, qbe, _Ref{
		__ccgo0: uint32(_RCall)&0x7<<0 | uint32(uint32(cty))&0x1fffffff<<3,
	}, uintptr(0))
	*(*uintptr)(unsafe.Pointer(bp + 64)) = uintptr(0)
	t = bp + 72
	i = i0
	c = ca
	for {
		if !(i < i1) {
			break
		}
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) != int32(_Oparc) || int32((*_Class)(unsafe.Pointer(c)).class)&(int32(_Cptr)|int32(_Cstk)) != 0 {
			goto _1
		}
		s_sttmps(tls, qbe, t, c+44, uint32((*_Class)(unsafe.Pointer(c)).nreg), (*_Ins)(unsafe.Pointer(i)).to, fn)
		s_stkblob(tls, qbe, (*_Ins)(unsafe.Pointer(i)).to, c, fn, bp+64)
		t += uintptr((*_Class)(unsafe.Pointer(c)).nreg) * 4
		goto _1
	_1:
		i += 16
		c += 64
	}
	for {
		if !(*(*uintptr)(unsafe.Pointer(bp + 64)) != 0) {
			break
		}
		x_emiti(tls, qbe, (*_Insl)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 64)))).i)
		goto _2
	_2:
		*(*uintptr)(unsafe.Pointer(bp + 64)) = (*_Insl)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 64)))).link
	}
	if (*_Fn)(unsafe.Pointer(fn)).retty >= 0 {
		s_typclass1(tls, qbe, bp, qbe.x_typ+uintptr((*_Fn)(unsafe.Pointer(fn)).retty)*112, uintptr(unsafe.Pointer(&qbe.s_gpreg)), uintptr(unsafe.Pointer(&qbe.s_fpreg)))
		if int32((*(*_Class)(unsafe.Pointer(bp))).class)&int32(_Cptr) != 0 {
			(*_Fn)(unsafe.Pointer(fn)).retr = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
			x_emit(tls, qbe, int32(_Ocopy), int32(_Kl), (*_Fn)(unsafe.Pointer(fn)).retr, _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_R81)&0x1fffffff<<3,
			}, _Ref{})
			*(*_bits)(unsafe.Pointer(fn + 64)) |= libc.Uint64FromInt32(1) << int32(_R81)
		}
	}
	t = bp + 72
	off = uint32(0)
	i = i0
	c = ca
	for {
		if !(i < i1) {
			break
		}
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oparc) && !(int32((*_Class)(unsafe.Pointer(c)).class)&int32(_Cptr) != 0) {
			if int32((*_Class)(unsafe.Pointer(c)).class)&int32(_Cstk) != 0 {
				off = s_align(tls, qbe, off, (*_Class)(unsafe.Pointer(c)).align)
				(*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3)))*192))).slot = int32(-(off + libc.Uint32FromInt32(2)))
				off += (*_Class)(unsafe.Pointer(c)).size
			} else {
				n = 0
				for {
					if !(n < int32((*_Class)(unsafe.Pointer(c)).nreg)) {
						break
					}
					r = _Ref{
						__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(*(*int32)(unsafe.Pointer(c + 28 + uintptr(n)*4)))&0x1fffffff<<3,
					}
					v5 = t
					t += 4
					x_emit(tls, qbe, int32(_Ocopy), *(*int32)(unsafe.Pointer(c + 44 + uintptr(n)*4)), *(*_Ref)(unsafe.Pointer(v5)), r, _Ref{})
					goto _4
				_4:
					n++
				}
			}
		} else {
			if int32((*_Class)(unsafe.Pointer(c)).class)&int32(_Cstk) != 0 {
				off = s_align(tls, qbe, off, (*_Class)(unsafe.Pointer(c)).align)
				if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Oparsb) <= uint32(int32(_Oparuh)-int32(_Oparsb)) {
					op = int32(_Oloadsb) + (int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) - int32(_Oparsb))
				} else {
					op = int32(_Oload)
				}
				x_emit(tls, qbe, op, *(*int32)(unsafe.Pointer(c + 44)), (*_Ins)(unsafe.Pointer(i)).to, _Ref{
					__ccgo0: uint32(_RSlot)&0x7<<0 | -(off+libc.Uint32FromInt32(2))&libc.Uint32FromInt32(0x1fffffff)&0x1fffffff<<3,
				}, _Ref{})
				off += (*_Class)(unsafe.Pointer(c)).size
			} else {
				x_emit(tls, qbe, int32(_Ocopy), *(*int32)(unsafe.Pointer(c + 44)), (*_Ins)(unsafe.Pointer(i)).to, _Ref{
					__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(*(*int32)(unsafe.Pointer(c + 28)))&0x1fffffff<<3,
				}, _Ref{})
			}
		}
		goto _3
	_3:
		i += 16
		c += 64
	}
	return _Params{
		ngp: uint32(cty >> int32(5) & int32(15)),
		nfp: uint32(cty >> int32(9) & int32(15)),
		stk: s_align(tls, qbe, off, uint32(8)),
	}
}

func s_split1(tls *libc.TLS, qbe *QBE, fn uintptr, b uintptr) (r uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var bn, v2 uintptr
	var v1 _uint
	_, _, _ = bn, v1, v2
	(*_Fn)(unsafe.Pointer(fn)).nblk++
	bn = x_newblk(tls, qbe)
	(*_Blk)(unsafe.Pointer(bn)).nins = uint32((___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.x_insb))+uintptr(_NIns)*16) - int64(int64(qbe.x_curi))) / 16)
	x_idup(tls, qbe, bn+8, qbe.x_curi, uint64((*_Blk)(unsafe.Pointer(bn)).nins))
	qbe.x_curi = uintptr(unsafe.Pointer(&qbe.x_insb)) + uintptr(_NIns)*16
	v2 = b + 60
	*(*_uint)(unsafe.Pointer(v2))++
	v1 = *(*_uint)(unsafe.Pointer(v2))
	(*_Blk)(unsafe.Pointer(bn)).visit = v1
	x_strf(tls, qbe, bn+180, __ccgo_ts+372, libc.VaList(bp+8, b+180, (*_Blk)(unsafe.Pointer(b)).visit))
	(*_Blk)(unsafe.Pointer(bn)).loop = (*_Blk)(unsafe.Pointer(b)).loop
	(*_Blk)(unsafe.Pointer(bn)).link = (*_Blk)(unsafe.Pointer(b)).link
	(*_Blk)(unsafe.Pointer(b)).link = bn
	return bn
}

func s_chpred1(tls *libc.TLS, qbe *QBE, b uintptr, bp uintptr, bp1 uintptr) {
	var a _uint
	var p uintptr
	_, _ = a, p
	p = (*_Blk)(unsafe.Pointer(b)).phi
	for {
		if !(p != 0) {
			break
		}
		a = uint32(0)
		for {
			if !(*(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).blk + uintptr(a)*8)) != bp) {
				break
			}
			if !(a+uint32(1) < (*_Phi)(unsafe.Pointer(p)).narg) {
				libc.X__assert_fail(tls, __ccgo_ts+3636, __ccgo_ts+9997, uint32(565), uintptr(unsafe.Pointer(&qbe.s___func__45)))
			}
			goto _2
		_2:
			a++
		}
		*(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).blk + uintptr(a)*8)) = bp1
		goto _1
	_1:
		p = (*_Phi)(unsafe.Pointer(p)).link
	}
}

func s_apple_selvaarg(tls *libc.TLS, qbe *QBE, fn uintptr, b uintptr, i uintptr) {
	var ap, c8, stk, stk8 _Ref
	_, _, _, _ = ap, c8, stk, stk8
	_ = b
	c8 = x_getcon(tls, qbe, int64(8), fn)
	ap = *(*_Ref)(unsafe.Pointer(i + 8))
	stk8 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	stk = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	x_emit(tls, qbe, int32(_Ostorel), 0, _Ref{}, stk8, ap)
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), stk8, stk, c8)
	x_emit(tls, qbe, int32(_Oload), int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)), (*_Ins)(unsafe.Pointer(i)).to, stk, _Ref{})
	x_emit(tls, qbe, int32(_Oload), int32(_Kl), stk, ap, _Ref{})
}

func s_arm64_selvaarg(tls *libc.TLS, qbe *QBE, fn uintptr, b uintptr, i uintptr) {
	var ap, c16, c24, c28, c8, loc, lreg, lstk, nr, r0, r1, v1, v2, v3, v4 _Ref
	var b0, breg, bstk uintptr
	var isgp int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ap, b0, breg, bstk, c16, c24, c28, c8, isgp, loc, lreg, lstk, nr, r0, r1, v1, v2, v3, v4
	c8 = x_getcon(tls, qbe, int64(8), fn)
	c16 = x_getcon(tls, qbe, int64(16), fn)
	c24 = x_getcon(tls, qbe, int64(24), fn)
	c28 = x_getcon(tls, qbe, int64(28), fn)
	ap = *(*_Ref)(unsafe.Pointer(i + 8))
	isgp = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30))>>libc.Int32FromInt32(1) == 0)
	/* @b [...]
	       r0 =l add ap, (24 or 28)
	       nr =l loadsw r0
	       r1 =w csltw nr, 0
	       jnz r1, @breg, @bstk
	   @breg
	       r0 =l add ap, (8 or 16)
	       r1 =l loadl r0
	       lreg =l add r1, nr
	       r0 =w add nr, (8 or 16)
	       r1 =l add ap, (24 or 28)
	       storew r0, r1
	   @bstk
	       lstk =l loadl ap
	       r0 =l add lstk, 8
	       storel r0, ap
	   @b0
	       %loc =l phi @breg %lreg, @bstk %lstk
	       i->to =(i->cls) load %loc
	*/
	loc = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	x_emit(tls, qbe, int32(_Oload), int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)), (*_Ins)(unsafe.Pointer(i)).to, loc, _Ref{})
	b0 = s_split1(tls, qbe, fn, b)
	(*_Blk)(unsafe.Pointer(b0)).jmp = (*_Blk)(unsafe.Pointer(b)).jmp
	(*_Blk)(unsafe.Pointer(b0)).s1 = (*_Blk)(unsafe.Pointer(b)).s1
	(*_Blk)(unsafe.Pointer(b0)).s2 = (*_Blk)(unsafe.Pointer(b)).s2
	if (*_Blk)(unsafe.Pointer(b)).s1 != 0 {
		s_chpred1(tls, qbe, (*_Blk)(unsafe.Pointer(b)).s1, b, b0)
	}
	if (*_Blk)(unsafe.Pointer(b)).s2 != 0 && (*_Blk)(unsafe.Pointer(b)).s2 != (*_Blk)(unsafe.Pointer(b)).s1 {
		s_chpred1(tls, qbe, (*_Blk)(unsafe.Pointer(b)).s2, b, b0)
	}
	lreg = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	nr = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	r0 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kw), fn)
	r1 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	x_emit(tls, qbe, int32(_Ostorew), int32(_Kw), _Ref{}, r0, r1)
	if isgp != 0 {
		v1 = c24
	} else {
		v1 = c28
	}
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r1, ap, v1)
	if isgp != 0 {
		v2 = c8
	} else {
		v2 = c16
	}
	x_emit(tls, qbe, int32(_Oadd), int32(_Kw), r0, nr, v2)
	r0 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	r1 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), lreg, r1, nr)
	x_emit(tls, qbe, int32(_Oload), int32(_Kl), r1, r0, _Ref{})
	if isgp != 0 {
		v3 = c8
	} else {
		v3 = c16
	}
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r0, ap, v3)
	breg = s_split1(tls, qbe, fn, b)
	(*_Blk)(unsafe.Pointer(breg)).jmp.type1 = int16(_Jjmp)
	(*_Blk)(unsafe.Pointer(breg)).s1 = b0
	lstk = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	r0 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	x_emit(tls, qbe, int32(_Ostorel), int32(_Kw), _Ref{}, r0, ap)
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r0, lstk, c8)
	x_emit(tls, qbe, int32(_Oload), int32(_Kl), lstk, ap, _Ref{})
	bstk = s_split1(tls, qbe, fn, b)
	(*_Blk)(unsafe.Pointer(bstk)).jmp.type1 = int16(_Jjmp)
	(*_Blk)(unsafe.Pointer(bstk)).s1 = b0
	(*_Blk)(unsafe.Pointer(b0)).phi = x_alloc(tls, qbe, uint64(40))
	*(*_Phi)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b0)).phi)) = _Phi{
		to:   loc,
		arg:  x_vnew(tls, qbe, uint64(2), uint64(4), int32(_PFn)),
		blk:  x_vnew(tls, qbe, uint64(2), uint64(8), int32(_PFn)),
		narg: uint32(2),
		cls:  int32(_Kl),
	}
	*(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b0)).phi)).blk)) = bstk
	*(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b0)).phi)).blk + 1*8)) = breg
	*(*_Ref)(unsafe.Pointer((*_Phi)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b0)).phi)).arg)) = lstk
	*(*_Ref)(unsafe.Pointer((*_Phi)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b0)).phi)).arg + 1*4)) = lreg
	r0 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	r1 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kw), fn)
	(*_Blk)(unsafe.Pointer(b)).jmp.type1 = int16(_Jjnz)
	(*_Blk)(unsafe.Pointer(b)).jmp.arg = r1
	(*_Blk)(unsafe.Pointer(b)).s1 = breg
	(*_Blk)(unsafe.Pointer(b)).s2 = bstk
	x_emit(tls, qbe, int32(_Ocmpw)+int32(_Cislt), int32(_Kw), r1, nr, _Ref{
		__ccgo0: uint32(_RCon)&0x7<<0 | libc.Uint32FromInt32(1)&0x1fffffff<<3,
	})
	x_emit(tls, qbe, int32(_Oloadsw), int32(_Kl), nr, r0, _Ref{})
	if isgp != 0 {
		v4 = c24
	} else {
		v4 = c28
	}
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r0, ap, v4)
}

func s_apple_selvastart(tls *libc.TLS, qbe *QBE, fn uintptr, p _Params, ap _Ref) {
	var arg, off, stk _Ref
	_, _, _ = arg, off, stk
	off = x_getcon(tls, qbe, int64(p.stk), fn)
	stk = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	arg = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	x_emit(tls, qbe, int32(_Ostorel), 0, _Ref{}, arg, ap)
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), arg, stk, off)
	x_emit(tls, qbe, int32(_Oaddr), int32(_Kl), stk, _Ref{
		__ccgo0: uint32(_RSlot)&0x7<<0 | uint32(-libc.Int32FromInt32(1)&libc.Int32FromInt32(0x1fffffff))&0x1fffffff<<3,
	}, _Ref{})
}

func s_arm64_selvastart(tls *libc.TLS, qbe *QBE, fn uintptr, p _Params, ap _Ref) {
	var r0, r1, rsave _Ref
	_, _, _ = r0, r1, rsave
	rsave = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	r0 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	x_emit(tls, qbe, int32(_Ostorel), int32(_Kw), _Ref{}, r0, ap)
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r0, rsave, x_getcon(tls, qbe, int64(p.stk+uint32(192)), fn))
	r0 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	r1 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	x_emit(tls, qbe, int32(_Ostorel), int32(_Kw), _Ref{}, r1, r0)
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r1, rsave, x_getcon(tls, qbe, int64(64), fn))
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r0, ap, x_getcon(tls, qbe, int64(8), fn))
	r0 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	r1 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	x_emit(tls, qbe, int32(_Ostorel), int32(_Kw), _Ref{}, r1, r0)
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r1, rsave, x_getcon(tls, qbe, int64(192), fn))
	x_emit(tls, qbe, int32(_Oaddr), int32(_Kl), rsave, _Ref{
		__ccgo0: uint32(_RSlot)&0x7<<0 | uint32(-libc.Int32FromInt32(1)&libc.Int32FromInt32(0x1fffffff))&0x1fffffff<<3,
	}, _Ref{})
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r0, ap, x_getcon(tls, qbe, int64(16), fn))
	r0 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	x_emit(tls, qbe, int32(_Ostorew), int32(_Kw), _Ref{}, x_getcon(tls, qbe, int64((p.ngp-uint32(8))*uint32(8)), fn), r0)
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r0, ap, x_getcon(tls, qbe, int64(24), fn))
	r0 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	x_emit(tls, qbe, int32(_Ostorew), int32(_Kw), _Ref{}, x_getcon(tls, qbe, int64((p.nfp-uint32(8))*uint32(16)), fn), r0)
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r0, ap, x_getcon(tls, qbe, int64(28), fn))
}

func x_arm64_abi(tls *libc.TLS, qbe *QBE, fn uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var b, i, i0, ip, v3, v4, v6 uintptr
	var n int32
	var p _Params
	var _ /* il at bp+0 */ uintptr
	_, _, _, _, _, _, _, _, _ = b, i, i0, ip, n, p, v3, v4, v6
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		(*_Blk)(unsafe.Pointer(b)).visit = uint32(0)
		goto _1
	_1:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	/* lower parameters */
	b = (*_Fn)(unsafe.Pointer(fn)).start
	i = (*_Blk)(unsafe.Pointer(b)).ins
	for {
		if !(i < (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
			break
		}
		if !(uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Opar) <= uint32(int32(_Opare)-int32(_Opar))) {
			break
		}
		goto _2
	_2:
		i += 16
	}
	p = s_selpar1(tls, qbe, fn, (*_Blk)(unsafe.Pointer(b)).ins, i)
	n = int32(int64((*_Blk)(unsafe.Pointer(b)).nins) - (int64(int64(i))-int64((*_Blk)(unsafe.Pointer(b)).ins))/16 + (___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.x_insb))+uintptr(_NIns)*16)-int64(int64(qbe.x_curi)))/16)
	i0 = x_alloc(tls, qbe, uint64(uint64(n))*uint64(16))
	v3 = i0
	ip = v3
	ip = x_icpy(tls, qbe, v3, qbe.x_curi, uint64((___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.x_insb))+uintptr(_NIns)*16)-int64(int64(qbe.x_curi)))/16))
	ip = x_icpy(tls, qbe, ip, i, uint64((___predefined_ptrdiff_t((*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16)-int64(int64(i)))/16))
	(*_Blk)(unsafe.Pointer(b)).nins = uint32(uint32(n))
	(*_Blk)(unsafe.Pointer(b)).ins = i0
	/* lower calls, returns, and vararg instructions */
	*(*uintptr)(unsafe.Pointer(bp)) = uintptr(0)
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for cond := true; cond; cond = b != (*_Fn)(unsafe.Pointer(fn)).start {
		v4 = (*_Blk)(unsafe.Pointer(b)).link
		b = v4
		if !(v4 != 0) {
			b = (*_Fn)(unsafe.Pointer(fn)).start
		} /* do it last */
		if (*_Blk)(unsafe.Pointer(b)).visit != 0 {
			continue
		}
		qbe.x_curi = uintptr(unsafe.Pointer(&qbe.x_insb)) + uintptr(_NIns)*16
		s_selret1(tls, qbe, b, fn)
		i = (*_Blk)(unsafe.Pointer(b)).ins + uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16
		for {
			if !(i != (*_Blk)(unsafe.Pointer(b)).ins) {
				break
			}
			i -= 16
			v6 = i
			switch int32(_uint(*(*uint32)(unsafe.Pointer(v6 + 0)) & 0x3fffffff >> 0)) {
			default:
				goto _7
			case int32(_Ocall):
				goto _8
			case int32(_Ovastart):
				goto _9
			case int32(_Ovaarg):
				goto _10
			case int32(_Oargc):
				goto _11
			case int32(_Oarg):
				goto _12
			}
			goto _13
		_7:
			x_emiti(tls, qbe, *(*_Ins)(unsafe.Pointer(i)))
			goto _13
		_8:
			i0 = i
		_16:
			if !(i0 > (*_Blk)(unsafe.Pointer(b)).ins) {
				goto _14
			}
			if !(uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i0 - libc.UintptrFromInt32(1)*16 + 0))&0x3fffffff>>0)))-uint32(_Oarg) <= uint32(int32(_Oargv)-int32(_Oarg))) {
				goto _14
			}
			goto _15
		_15:
			i0 -= 16
			goto _16
			goto _14
		_14:
			s_selcall1(tls, qbe, fn, i0, i, bp)
			i = i0
			goto _13
		_9:
			if qbe.x_T.apple != 0 {
				s_apple_selvastart(tls, qbe, fn, p, *(*_Ref)(unsafe.Pointer(i + 8)))
			} else {
				s_arm64_selvastart(tls, qbe, fn, p, *(*_Ref)(unsafe.Pointer(i + 8)))
			}
			goto _13
		_10:
			if qbe.x_T.apple != 0 {
				s_apple_selvaarg(tls, qbe, fn, b, i)
			} else {
				s_arm64_selvaarg(tls, qbe, fn, b, i)
			}
			goto _13
		_12:
		_11:
			x_die_(tls, qbe, __ccgo_ts+9997, __ccgo_ts+4061, 0)
		_13:
			goto _5
		_5:
		}
		if b == (*_Fn)(unsafe.Pointer(fn)).start {
			for {
				if !(*(*uintptr)(unsafe.Pointer(bp)) != 0) {
					break
				}
				x_emiti(tls, qbe, (*_Insl)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).i)
				goto _17
			_17:
				*(*uintptr)(unsafe.Pointer(bp)) = (*_Insl)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).link
			}
		}
		(*_Blk)(unsafe.Pointer(b)).nins = uint32((___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.x_insb))+uintptr(_NIns)*16) - int64(int64(qbe.x_curi))) / 16)
		x_idup(tls, qbe, b+8, qbe.x_curi, uint64((*_Blk)(unsafe.Pointer(b)).nins))
	}
	if qbe.x_debug[int32('A')] != 0 {
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+7443, 0)
		x_printfn(tls, qbe, fn, libc.Xstderr)
	}
}

// C documentation
//
//	/* abi0 for apple target; introduces
//	 * necessary sign extensions in calls
//	 * and returns
//	 */
func x_apple_extsb(tls *libc.TLS, qbe *QBE, fn uintptr) {
	var b, i, i0, i1, v3, v5, v7, v9 uintptr
	var j, op int32
	var r _Ref
	_, _, _, _, _, _, _, _, _, _, _ = b, i, i0, i1, j, op, r, v3, v5, v7, v9
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		qbe.x_curi = uintptr(unsafe.Pointer(&qbe.x_insb)) + uintptr(_NIns)*16
		j = int32((*_Blk)(unsafe.Pointer(b)).jmp.type1)
		if uint32(j)-uint32(_Jretsb) <= uint32(int32(_Jretuh)-int32(_Jretsb)) {
			r = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kw), fn)
			op = int32(_Oextsb) + (j - int32(_Jretsb))
			x_emit(tls, qbe, op, int32(_Kw), r, (*_Blk)(unsafe.Pointer(b)).jmp.arg, _Ref{})
			(*_Blk)(unsafe.Pointer(b)).jmp.arg = r
			(*_Blk)(unsafe.Pointer(b)).jmp.type1 = int16(_Jretw)
		}
		i = (*_Blk)(unsafe.Pointer(b)).ins + uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16
		for {
			if !(i > (*_Blk)(unsafe.Pointer(b)).ins) {
				break
			}
			i -= 16
			v3 = i
			x_emiti(tls, qbe, *(*_Ins)(unsafe.Pointer(v3)))
			if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) != int32(_Ocall) {
				goto _2
			}
			v5 = i
			i1 = v5
			i0 = v5
			for {
				if !(i0 > (*_Blk)(unsafe.Pointer(b)).ins) {
					break
				}
				if !(uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i0 - libc.UintptrFromInt32(1)*16 + 0))&0x3fffffff>>0)))-uint32(_Oarg) <= uint32(int32(_Oargv)-int32(_Oarg))) {
					break
				}
				goto _4
			_4:
				i0 -= 16
			}
			i = i1
			for {
				if !(i > i0) {
					break
				}
				i -= 16
				v7 = i
				x_emiti(tls, qbe, *(*_Ins)(unsafe.Pointer(v7)))
				if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Oargsb) <= uint32(int32(_Oarguh)-int32(_Oargsb)) {
					(*_Ins)(unsafe.Pointer(i)).to = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
					*(*_Ref)(unsafe.Pointer(qbe.x_curi + 8)) = (*_Ins)(unsafe.Pointer(i)).to
				}
				goto _6
			_6:
			}
			i = i1
			for {
				if !(i > i0) {
					break
				}
				i -= 16
				v9 = i
				if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(v9 + 0))&0x3fffffff>>0)))-uint32(_Oargsb) <= uint32(int32(_Oarguh)-int32(_Oargsb)) {
					op = int32(_Oextsb) + (int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) - int32(_Oargsb))
					x_emit(tls, qbe, op, int32(_Kw), (*_Ins)(unsafe.Pointer(i)).to, *(*_Ref)(unsafe.Pointer(i + 8)), _Ref{})
				}
				goto _8
			_8:
			}
			goto _2
		_2:
		}
		(*_Blk)(unsafe.Pointer(b)).nins = uint32((___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.x_insb))+uintptr(_NIns)*16) - int64(int64(qbe.x_curi))) / 16)
		x_idup(tls, qbe, b+8, qbe.x_curi, uint64((*_Blk)(unsafe.Pointer(b)).nins))
		goto _1
	_1:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	if qbe.x_debug[int32('A')] != 0 {
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+10009, 0)
		x_printfn(tls, qbe, fn, libc.Xstderr)
	}
}

type _Imm = int32

const _Iother = 0

const _Iplo12 = 1

const _Iphi12 = 2

const _Iplo24 = 3

const _Inlo12 = 4

const _Inhi12 = 5

const _Inlo24 = 6

func s_imm(tls *libc.TLS, qbe *QBE, c uintptr, k int32, pn uintptr) (r _Imm) {
	var i int32
	var n _int64_t
	_, _ = i, n
	if (*_Con)(unsafe.Pointer(c)).type1 != int32(_CBits) {
		return int32(_Iother)
	}
	n = *(*_int64_t)(unsafe.Pointer(c + 16))
	if k == int32(_Kw) {
		n = int64(int32(int32(n)))
	}
	i = int32(_Iplo12)
	if n < 0 {
		i = int32(_Inlo12)
		n = -n
	}
	*(*_int64_t)(unsafe.Pointer(pn)) = n
	if n&int64(0x000fff) == n {
		return int32(i)
	}
	if n&int64(0xfff000) == n {
		return i + int32(1)
	}
	if n&int64(0xffffff) == n {
		return i + int32(2)
	}
	return int32(_Iother)
}

func x_arm64_logimm(tls *libc.TLS, qbe *QBE, x _uint64_t, k int32) (r int32) {
	var n _uint64_t
	_ = n
	if k == int32(_Kw) {
		x = x&uint64(0xffffffff) | x<<int32(32)
	}
	if x&uint64(1) != 0 {
		x = ^x
	}
	if x == uint64(0) {
		return 0
	}
	if x == uint64(0xaaaaaaaaaaaaaaaa) {
		return int32(1)
	}
	n = x & uint64(0xf)
	if uint64(0x1111111111111111)*n == x {
		goto Check
	}
	n = x & uint64(0xff)
	if uint64(0x0101010101010101)*n == x {
		goto Check
	}
	n = x & uint64(0xffff)
	if uint64(0x0001000100010001)*n == x {
		goto Check
	}
	n = x & uint64(0xffffffff)
	if uint64(0x0000000100000001)*n == x {
		goto Check
	}
	n = x
Check:
	return libc.BoolInt32(n&(n+n&-n) == uint64(0))
	return r
}

func s_fixarg1(tls *libc.TLS, qbe *QBE, pr uintptr, k int32, phi int32, fn uintptr) {
	bp := tls.Alloc(96)
	defer tls.Free(96)
	var c, v10 uintptr
	var n, s, v4, v6, v8, v9 int32
	var r1, r2, r3, v1, v2, v3 _Ref
	var _ /* buf at bp+0 */ [32]int8
	var _ /* cc at bp+32 */ _Con
	var _ /* r0 at bp+64 */ _Ref
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = c, n, r1, r2, r3, s, v1, v10, v2, v3, v4, v6, v8, v9
	*(*_Ref)(unsafe.Pointer(bp + 64)) = *(*_Ref)(unsafe.Pointer(pr))
	v1 = *(*_Ref)(unsafe.Pointer(bp + 64))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	switch v6 {
	case int32(_RCon):
		c = (*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 64 + 0))&0xfffffff8>>3)))*32
		if qbe.x_T.apple != 0 && (*_Con)(unsafe.Pointer(c)).type1 == int32(_CAddr) && (*_Con)(unsafe.Pointer(c)).sym.type1 == int32(_SThr) {
			r1 = x_newtmp(tls, qbe, __ccgo_ts+401, int32(_Kl), fn)
			*(*_Ref)(unsafe.Pointer(pr)) = r1
			if *(*_int64_t)(unsafe.Pointer(c + 16)) != 0 {
				r2 = x_newtmp(tls, qbe, __ccgo_ts+401, int32(_Kl), fn)
				*(*_Con)(unsafe.Pointer(bp + 32)) = _Con{
					type1: int32(_CBits),
				}
				*(*_int64_t)(unsafe.Pointer(bp + 32 + 16)) = *(*_int64_t)(unsafe.Pointer(c + 16))
				r3 = x_newcon(tls, qbe, bp+32, fn)
				x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r1, r2, r3)
				r1 = r2
			}
			x_emit(tls, qbe, int32(_Ocopy), int32(_Kl), r1, _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_R0)&0x1fffffff<<3,
			}, _Ref{})
			r1 = x_newtmp(tls, qbe, __ccgo_ts+401, int32(_Kl), fn)
			r2 = x_newtmp(tls, qbe, __ccgo_ts+401, int32(_Kl), fn)
			x_emit(tls, qbe, int32(_Ocall), 0, _Ref{}, r1, _Ref{
				__ccgo0: uint32(_RCall)&0x7<<0 | libc.Uint32FromInt32(33)&0x1fffffff<<3,
			})
			x_emit(tls, qbe, int32(_Ocopy), int32(_Kl), _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_R0)&0x1fffffff<<3,
			}, r2, _Ref{})
			x_emit(tls, qbe, int32(_Oload), int32(_Kl), r1, r2, _Ref{})
			*(*_Con)(unsafe.Pointer(bp + 32)) = *(*_Con)(unsafe.Pointer(c))
			*(*_int64_t)(unsafe.Pointer(bp + 32 + 16)) = 0
			r3 = x_newcon(tls, qbe, bp+32, fn)
			x_emit(tls, qbe, int32(_Ocopy), int32(_Kl), r2, r3, _Ref{})
			break
		}
		if k>>int32(1) == 0 && phi != 0 {
			return
		}
		r1 = x_newtmp(tls, qbe, __ccgo_ts+401, k, fn)
		if k>>int32(1) == 0 {
			x_emit(tls, qbe, int32(_Ocopy), k, r1, *(*_Ref)(unsafe.Pointer(bp + 64)), _Ref{})
		} else {
			if k&int32(1) != 0 {
				v8 = int32(8)
			} else {
				v8 = int32(4)
			}
			n = x_stashbits(tls, qbe, c+16, v8)
			v10 = fn + 36
			*(*int32)(unsafe.Pointer(v10))++
			v9 = *(*int32)(unsafe.Pointer(v10))
			x_vgrow(tls, qbe, fn+16, uint64(v9))
			c = (*_Fn)(unsafe.Pointer(fn)).con + uintptr((*_Fn)(unsafe.Pointer(fn)).ncon-int32(1))*32
			libc.Xsprintf(tls, bp, __ccgo_ts+7497, libc.VaList(bp+80, uintptr(unsafe.Pointer(&qbe.x_T))+136, n))
			*(*_Con)(unsafe.Pointer(c)) = _Con{
				type1: int32(_CAddr),
			}
			(*_Con)(unsafe.Pointer(c)).sym.id = x_intern(tls, qbe, bp)
			r2 = x_newtmp(tls, qbe, __ccgo_ts+401, int32(_Kl), fn)
			x_emit(tls, qbe, int32(_Oload), k, r1, r2, _Ref{})
			x_emit(tls, qbe, int32(_Ocopy), int32(_Kl), r2, _Ref{
				__ccgo0: uint32(_RCon)&0x7<<0 | uint32((int64(int64(c))-int64((*_Fn)(unsafe.Pointer(fn)).con))/32)&0x1fffffff<<3,
			}, _Ref{})
		}
		*(*_Ref)(unsafe.Pointer(pr)) = r1
	case int32(_RTmp):
		s = (*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 64 + 0))&0xfffffff8>>3)))*192))).slot
		if s == -int32(1) {
			break
		}
		r1 = x_newtmp(tls, qbe, __ccgo_ts+401, int32(_Kl), fn)
		x_emit(tls, qbe, int32(_Oaddr), int32(_Kl), r1, _Ref{
			__ccgo0: uint32(_RSlot)&0x7<<0 | uint32(s&libc.Int32FromInt32(0x1fffffff))&0x1fffffff<<3,
		}, _Ref{})
		*(*_Ref)(unsafe.Pointer(pr)) = r1
		break
	}
}

func s_selcmp1(tls *libc.TLS, qbe *QBE, arg uintptr, k int32, fn uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var c, iarg uintptr
	var cmp, fix, swap, v11, v13, v4, v6 int32
	var v1, v10, v2, v3, v8, v9 _Ref
	var _ /* n at bp+8 */ _int64_t
	var _ /* r at bp+0 */ _Ref
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c, cmp, fix, iarg, swap, v1, v10, v11, v13, v2, v3, v4, v6, v8, v9
	if k>>int32(1) == int32(1) {
		x_emit(tls, qbe, int32(_Oafcmp), k, _Ref{}, *(*_Ref)(unsafe.Pointer(arg)), *(*_Ref)(unsafe.Pointer(arg + 1*4)))
		iarg = qbe.x_curi + 8
		s_fixarg1(tls, qbe, iarg, k, 0, fn)
		s_fixarg1(tls, qbe, iarg+1*4, k, 0, fn)
		return 0
	}
	v1 = *(*_Ref)(unsafe.Pointer(arg))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	swap = libc.BoolInt32(v6 == int32(_RCon))
	if swap != 0 {
		*(*_Ref)(unsafe.Pointer(bp)) = *(*_Ref)(unsafe.Pointer(arg + 1*4))
		*(*_Ref)(unsafe.Pointer(arg + 1*4)) = *(*_Ref)(unsafe.Pointer(arg))
		*(*_Ref)(unsafe.Pointer(arg)) = *(*_Ref)(unsafe.Pointer(bp))
	}
	fix = int32(1)
	cmp = int32(_Oacmp)
	*(*_Ref)(unsafe.Pointer(bp)) = *(*_Ref)(unsafe.Pointer(arg + 1*4))
	v8 = *(*_Ref)(unsafe.Pointer(bp))
	v9 = v8
	v10 = _Ref{}
	v11 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0xfffffff8>>3)))
	goto _12
_12:
	if v11 != 0 {
		v13 = -int32(1)
		goto _14
	}
	v13 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0)) & 0x7 >> 0))
	goto _14
_14:
	if v13 == int32(_RCon) {
		c = (*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*32
		switch s_imm(tls, qbe, c, k, bp+8) {
		default:
		case int32(_Iplo12):
			fallthrough
		case int32(_Iphi12):
			fix = 0
		case int32(_Inlo12):
			fallthrough
		case int32(_Inhi12):
			cmp = int32(_Oacmn)
			*(*_Ref)(unsafe.Pointer(bp)) = x_getcon(tls, qbe, *(*_int64_t)(unsafe.Pointer(bp + 8)), fn)
			fix = 0
			break
		}
	}
	x_emit(tls, qbe, cmp, k, _Ref{}, *(*_Ref)(unsafe.Pointer(arg)), *(*_Ref)(unsafe.Pointer(bp)))
	iarg = qbe.x_curi + 8
	s_fixarg1(tls, qbe, iarg, k, 0, fn)
	if fix != 0 {
		s_fixarg1(tls, qbe, iarg+1*4, k, 0, fn)
	}
	return swap
}

func s_callable(tls *libc.TLS, qbe *QBE, _r _Ref, fn uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var c uintptr
	var v1, v10, v2, v3, v8, v9 _Ref
	var v11, v13, v4, v6 int32
	_, _, _, _, _, _, _, _, _, _, _ = c, v1, v10, v11, v13, v2, v3, v4, v6, v8, v9
	v1 = *(*_Ref)(unsafe.Pointer(bp))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	if v6 == int32(_RTmp) {
		return int32(1)
	}
	v8 = *(*_Ref)(unsafe.Pointer(bp))
	v9 = v8
	v10 = _Ref{}
	v11 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0xfffffff8>>3)))
	goto _12
_12:
	if v11 != 0 {
		v13 = -int32(1)
		goto _14
	}
	v13 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0)) & 0x7 >> 0))
	goto _14
_14:
	if v13 == int32(_RCon) {
		c = (*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*32
		if (*_Con)(unsafe.Pointer(c)).type1 == int32(_CAddr) {
			if *(*_int64_t)(unsafe.Pointer(c + 16)) == 0 {
				return int32(1)
			}
		}
	}
	return 0
}

func s_sel1(tls *libc.TLS, qbe *QBE, _i _Ins, fn uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	*(*_Ins)(unsafe.Pointer(bp)) = _i
	var i0, iarg uintptr
	var _ /* cc at bp+20 */ int32
	var _ /* ck at bp+16 */ int32
	_, _ = i0, iarg
	if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0x3fffffff>>0)))-uint32(_Oalloc) <= uint32(int32(_Oalloc1)-int32(_Oalloc)) {
		i0 = qbe.x_curi - uintptr(1)*16
		x_salloc(tls, qbe, (*(*_Ins)(unsafe.Pointer(bp))).to, *(*_Ref)(unsafe.Pointer(bp + 8)), fn)
		s_fixarg1(tls, qbe, i0+8, int32(_Kl), 0, fn)
		return
	}
	if x_iscmp(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0x3fffffff>>0)), bp+16, bp+20) != 0 {
		x_emit(tls, qbe, int32(_Oflag), int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xc0000000>>30)), (*(*_Ins)(unsafe.Pointer(bp))).to, _Ref{}, _Ref{})
		i0 = qbe.x_curi
		if s_selcmp1(tls, qbe, bp+8, *(*int32)(unsafe.Pointer(bp + 16)), fn) != 0 {
			libc.AssignBitFieldPtr32Int32(i0+0, int32(int32(int32(_uint(*(*uint32)(unsafe.Pointer(i0 + 0))&0x3fffffff>>0)))+int32(x_cmpop(tls, qbe, *(*int32)(unsafe.Pointer(bp + 20))))), 30, 0, 0x3fffffff)
		} else {
			libc.AssignBitFieldPtr32Int32(i0+0, int32(int32(int32(_uint(*(*uint32)(unsafe.Pointer(i0 + 0))&0x3fffffff>>0)))+int32(*(*int32)(unsafe.Pointer(bp + 20)))), 30, 0, 0x3fffffff)
		}
		return
	}
	if int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0x3fffffff>>0)) == int32(_Ocall) {
		if s_callable(tls, qbe, *(*_Ref)(unsafe.Pointer(bp + 8)), fn) != 0 {
			x_emiti(tls, qbe, *(*_Ins)(unsafe.Pointer(bp)))
			return
		}
	}
	if int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0x3fffffff>>0)) != int32(_Onop) {
		x_emiti(tls, qbe, *(*_Ins)(unsafe.Pointer(bp)))
		iarg = qbe.x_curi + 8 /* fixarg() can change curi */
		s_fixarg1(tls, qbe, iarg, x_argcls(tls, qbe, bp, 0), 0, fn)
		s_fixarg1(tls, qbe, iarg+1*4, x_argcls(tls, qbe, bp, int32(1)), 0, fn)
	}
}

func s_seljmp1(tls *libc.TLS, qbe *QBE, b uintptr, fn uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var i, ir, v2 uintptr
	var use, v5 int32
	var v3, v4 _Ref
	var _ /* cc at bp+16 */ int32
	var _ /* ck at bp+12 */ int32
	var _ /* r at bp+8 */ _Ref
	_, _, _, _, _, _, _ = i, ir, use, v2, v3, v4, v5
	if int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) == int32(_Jret0) || int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) == int32(_Jjmp) || int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) == int32(_Jhlt) {
		return
	}
	if !(int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) == int32(_Jjnz)) {
		libc.X__assert_fail(tls, __ccgo_ts+7632, __ccgo_ts+10034, uint32(246), uintptr(unsafe.Pointer(&qbe.s___func__118)))
	}
	*(*_Ref)(unsafe.Pointer(bp + 8)) = (*_Blk)(unsafe.Pointer(b)).jmp.arg
	use = -int32(1)
	(*_Blk)(unsafe.Pointer(b)).jmp.arg = _Ref{}
	ir = uintptr(0)
	i = (*_Blk)(unsafe.Pointer(b)).ins + uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16
	for i > (*_Blk)(unsafe.Pointer(b)).ins {
		i -= 16
		v2 = i
		v3 = (*_Ins)(unsafe.Pointer(v2)).to
		v4 = *(*_Ref)(unsafe.Pointer(bp + 8))
		v5 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0xfffffff8>>3)))
		goto _6
	_6:
		if v5 != 0 {
			use = int32((*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 8 + 0))&0xfffffff8>>3)))*192))).nuse)
			ir = i
			break
		}
	}
	if ir != 0 && use == int32(1) && x_iscmp(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(ir + 0))&0x3fffffff>>0)), bp+12, bp+16) != 0 {
		if s_selcmp1(tls, qbe, ir+8, *(*int32)(unsafe.Pointer(bp + 12)), fn) != 0 {
			*(*int32)(unsafe.Pointer(bp + 16)) = x_cmpop(tls, qbe, *(*int32)(unsafe.Pointer(bp + 16)))
		}
		(*_Blk)(unsafe.Pointer(b)).jmp.type1 = int16(int32(_Jjf) + *(*int32)(unsafe.Pointer(bp + 16)))
		*(*_Ins)(unsafe.Pointer(ir)) = _Ins{
			__ccgo0: uint32(_Onop) & 0x3fffffff << 0,
		}
	} else {
		*(*[2]_Ref)(unsafe.Pointer(bp)) = [2]_Ref{
			0: *(*_Ref)(unsafe.Pointer(bp + 8)),
			1: {
				__ccgo0: uint32(_RCon)&0x7<<0 | libc.Uint32FromInt32(1)&0x1fffffff<<3,
			},
		}
		s_selcmp1(tls, qbe, bp, int32(_Kw), fn)
		(*_Blk)(unsafe.Pointer(b)).jmp.type1 = int16(_Jjfine)
	}
}

func x_arm64_isel(tls *libc.TLS, qbe *QBE, fn uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var al, n _uint
	var b, i, p, sb, v17, p10 uintptr
	var sz _int64_t
	var v3, v4, v5 _Ref
	var v6, v8 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = al, b, i, n, p, sb, sz, v17, v3, v4, v5, v6, v8, p10
	/* assign slots to fast allocs */
	b = (*_Fn)(unsafe.Pointer(fn)).start
	/* specific to NAlign == 3 */ /* or change n=4 and sz /= 4 below */
	al = uint32(_Oalloc)
	n = libc.Uint32FromInt32(4)
	for {
		if !(al <= uint32(_Oalloc1)) {
			break
		}
		i = (*_Blk)(unsafe.Pointer(b)).ins
		for {
			if !(i < (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
				break
			}
			if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0))) == al {
				v3 = *(*_Ref)(unsafe.Pointer(i + 8))
				v4 = v3
				v5 = _Ref{}
				v6 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0))&0xfffffff8>>3)))
				goto _7
			_7:
				if v6 != 0 {
					v8 = -int32(1)
					goto _9
				}
				v8 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0)) & 0x7 >> 0))
				goto _9
			_9:
				if v8 != int32(_RCon) {
					break
				}
				sz = *(*_int64_t)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 8 + 0))&0xfffffff8>>3)))*32 + 16))
				if sz < 0 || sz >= int64(libc.Int32FromInt32(m___INT_MAX__)-libc.Int32FromInt32(15)) {
					x_err(tls, qbe, __ccgo_ts+378, libc.VaList(bp+32, sz))
				}
				sz = (sz + int64(int64(n)) - int64(1)) & int64(-n)
				sz /= int64(4)
				(*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3)))*192))).slot = (*_Fn)(unsafe.Pointer(fn)).slot
				p10 = fn + 72
				*(*int32)(unsafe.Pointer(p10)) = int32(int64(*(*int32)(unsafe.Pointer(p10))) + sz)
				*(*_Ins)(unsafe.Pointer(i)) = _Ins{
					__ccgo0: uint32(_Onop) & 0x3fffffff << 0,
				}
			}
			goto _2
		_2:
			i += 16
		}
		goto _1
	_1:
		al++
		n *= uint32(2)
	}
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		qbe.x_curi = uintptr(unsafe.Pointer(&qbe.x_insb)) + uintptr(_NIns)*16
		*(*[3]uintptr)(unsafe.Pointer(bp)) = [3]uintptr{
			0: (*_Blk)(unsafe.Pointer(b)).s1,
			1: (*_Blk)(unsafe.Pointer(b)).s2,
		}
		sb = bp
		for {
			if !(*(*uintptr)(unsafe.Pointer(sb)) != 0) {
				break
			}
			p = (*_Blk)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(sb)))).phi
			for {
				if !(p != 0) {
					break
				}
				n = uint32(0)
				for {
					if !(*(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).blk + uintptr(n)*8)) != b) {
						break
					}
					if !(n+uint32(1) < (*_Phi)(unsafe.Pointer(p)).narg) {
						libc.X__assert_fail(tls, __ccgo_ts+10047, __ccgo_ts+10034, uint32(303), uintptr(unsafe.Pointer(&qbe.s___func__227)))
					}
					goto _14
				_14:
					n++
				}
				s_fixarg1(tls, qbe, (*_Phi)(unsafe.Pointer(p)).arg+uintptr(n)*4, (*_Phi)(unsafe.Pointer(p)).cls, int32(1), fn)
				goto _13
			_13:
				p = (*_Phi)(unsafe.Pointer(p)).link
			}
			goto _12
		_12:
			sb += 8
		}
		s_seljmp1(tls, qbe, b, fn)
		i = (*_Blk)(unsafe.Pointer(b)).ins + uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16
		for {
			if !(i != (*_Blk)(unsafe.Pointer(b)).ins) {
				break
			}
			i -= 16
			v17 = i
			s_sel1(tls, qbe, *(*_Ins)(unsafe.Pointer(v17)), fn)
			goto _16
		_16:
		}
		(*_Blk)(unsafe.Pointer(b)).nins = uint32((___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.x_insb))+uintptr(_NIns)*16) - int64(int64(qbe.x_curi))) / 16)
		x_idup(tls, qbe, b+8, qbe.x_curi, uint64((*_Blk)(unsafe.Pointer(b)).nins))
		goto _11
	_11:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	if qbe.x_debug[int32('I')] != 0 {
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+7758, 0)
		x_printfn(tls, qbe, fn, libc.Xstderr)
	}
}

type _E = struct {
	f       uintptr
	fn      uintptr
	frame   _uint64_t
	padding _uint
}

type _E1 = struct {
	f           uintptr
	fn          uintptr
	frame       _uint64_t
	padding     _uint
	__ccgo_pad4 [4]byte
}

func s_rname1(tls *libc.TLS, qbe *QBE, r int32, k int32) (r1 uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	if r == int32(_SP) {
		if !(k == int32(_Kl)) {
			libc.X__assert_fail(tls, __ccgo_ts+11134, __ccgo_ts+11142, uint32(118), uintptr(unsafe.Pointer(&qbe.s___func__46)))
		}
		libc.Xsprintf(tls, uintptr(unsafe.Pointer(&qbe.s_buf1)), __ccgo_ts+9066, 0)
	} else {
		if int32(_R0) <= r && r <= int32(_LR) {
			switch k {
			default:
				x_die_(tls, qbe, __ccgo_ts+11142, __ccgo_ts+11155, 0)
				fallthrough
			case int32(_Kw):
				libc.Xsprintf(tls, uintptr(unsafe.Pointer(&qbe.s_buf1)), __ccgo_ts+11169, libc.VaList(bp+8, r-int32(_R0)))
			case int32(_Kx):
				fallthrough
			case int32(_Kl):
				libc.Xsprintf(tls, uintptr(unsafe.Pointer(&qbe.s_buf1)), __ccgo_ts+11173, libc.VaList(bp+8, r-int32(_R0)))
				break
			}
		} else {
			if int32(_V0) <= r && r <= int32(_V30) {
				switch k {
				default:
					x_die_(tls, qbe, __ccgo_ts+11142, __ccgo_ts+11155, 0)
					fallthrough
				case int32(_Ks):
					libc.Xsprintf(tls, uintptr(unsafe.Pointer(&qbe.s_buf1)), __ccgo_ts+11177, libc.VaList(bp+8, r-int32(_V0)))
				case int32(_Kx):
					fallthrough
				case int32(_Kd):
					libc.Xsprintf(tls, uintptr(unsafe.Pointer(&qbe.s_buf1)), __ccgo_ts+11181, libc.VaList(bp+8, r-int32(_V0)))
					break
				}
			} else {
				x_die_(tls, qbe, __ccgo_ts+11142, __ccgo_ts+5680, 0)
			}
		}
	}
	return uintptr(unsafe.Pointer(&qbe.s_buf1))
}

func s_slot3(tls *libc.TLS, qbe *QBE, r _Ref, e uintptr) (r1 _uint64_t) {
	var s, v1 int32
	_, _ = s, v1
	v1 = int32(int64(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&r)) + 0))&0xfffffff8>>3)))<<libc.Int32FromInt32(3)) >> int32(3)
	goto _2
_2:
	s = v1
	if s == -int32(1) {
		return uint64(16) + (*_E)(unsafe.Pointer(e)).frame
	}
	if s < 0 {
		if (*_Fn)(unsafe.Pointer((*_E)(unsafe.Pointer(e)).fn)).vararg != 0 && !(qbe.x_T.apple != 0) {
			return uint64(16) + (*_E)(unsafe.Pointer(e)).frame + uint64(192) - uint64(s+libc.Int32FromInt32(2))
		} else {
			return uint64(16) + (*_E)(unsafe.Pointer(e)).frame - uint64(s+libc.Int32FromInt32(2))
		}
	} else {
		return uint64(uint32(16) + (*_E)(unsafe.Pointer(e)).padding + uint32(int32(4)*s))
	}
	return r1
}

func s_emitf1(tls *libc.TLS, qbe *QBE, s uintptr, i uintptr, e uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var c, k, v12, v14, v2, v24, v26, v4 int32
	var n, sp _uint
	var pc, v18, v3, v5, v6 uintptr
	var v10, v11, v20, v21, v22, v23, v7, v9 _Ref
	var _ /* r at bp+0 */ _Ref
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c, k, n, pc, sp, v10, v11, v12, v14, v18, v2, v20, v21, v22, v23, v24, v26, v3, v4, v5, v6, v7, v9
	libc.Xfputc(tls, int32('\t'), (*_E)(unsafe.Pointer(e)).f)
	sp = uint32(0)
	for {
		k = int32(_uint(*(*uint32)(unsafe.Pointer(i + 0)) & 0xc0000000 >> 30))
		for {
			v3 = s
			s++
			v2 = int32(*(*int8)(unsafe.Pointer(v3)))
			c = v2
			if !(v2 != int32('%')) {
				break
			}
			if c == int32(' ') && !(sp != 0) {
				libc.Xfputc(tls, int32('\t'), (*_E)(unsafe.Pointer(e)).f)
				sp = uint32(1)
			} else {
				if !(c != 0) {
					libc.Xfputc(tls, int32('\n'), (*_E)(unsafe.Pointer(e)).f)
					return
				} else {
					libc.Xfputc(tls, c, (*_E)(unsafe.Pointer(e)).f)
				}
			}
		}
	Switch:
		v5 = s
		s++
		v4 = int32(*(*int8)(unsafe.Pointer(v5)))
		c = v4
		switch v4 {
		default:
			x_die_(tls, qbe, __ccgo_ts+11142, __ccgo_ts+11185, 0)
			fallthrough
		case int32('W'):
			k = int32(_Kw)
			goto Switch
		case int32('L'):
			k = int32(_Kl)
			goto Switch
		case int32('S'):
			k = int32(_Ks)
			goto Switch
		case int32('D'):
			k = int32(_Kd)
			goto Switch
		case int32('?'):
			if k>>int32(1) == 0 {
				libc.Xfputs(tls, s_rname1(tls, qbe, int32(_R18), k), (*_E)(unsafe.Pointer(e)).f)
			} else {
				if k == int32(_Ks) {
					v6 = __ccgo_ts + 11200
				} else {
					v6 = __ccgo_ts + 11204
				}
				libc.Xfputs(tls, v6, (*_E)(unsafe.Pointer(e)).f)
			}
		case int32('='):
			fallthrough
		case int32('0'):
			if c == int32('=') {
				v7 = (*_Ins)(unsafe.Pointer(i)).to
			} else {
				v7 = *(*_Ref)(unsafe.Pointer(i + 8))
			}
			*(*_Ref)(unsafe.Pointer(bp)) = v7
			if !(x_isreg(tls, qbe, *(*_Ref)(unsafe.Pointer(bp))) != 0) {
				libc.X__assert_fail(tls, __ccgo_ts+11208, __ccgo_ts+11142, uint32(204), uintptr(unsafe.Pointer(&qbe.s___func__228)))
			}
			libc.Xfputs(tls, s_rname1(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)), k), (*_E)(unsafe.Pointer(e)).f)
		case int32('1'):
			*(*_Ref)(unsafe.Pointer(bp)) = *(*_Ref)(unsafe.Pointer(i + 8 + 1*4))
			v9 = *(*_Ref)(unsafe.Pointer(bp))
			v10 = v9
			v11 = _Ref{}
			v12 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0))&0xfffffff8>>3)))
			goto _13
		_13:
			if v12 != 0 {
				v14 = -int32(1)
				goto _15
			}
			v14 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0)) & 0x7 >> 0))
			goto _15
		_15:
			switch v14 {
			default:
				x_die_(tls, qbe, __ccgo_ts+11142, __ccgo_ts+11217, 0)
				fallthrough
			case int32(_RTmp):
				if !(x_isreg(tls, qbe, *(*_Ref)(unsafe.Pointer(bp))) != 0) {
					libc.X__assert_fail(tls, __ccgo_ts+11208, __ccgo_ts+11142, uint32(213), uintptr(unsafe.Pointer(&qbe.s___func__228)))
				}
				libc.Xfputs(tls, s_rname1(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)), k), (*_E)(unsafe.Pointer(e)).f)
			case int32(_RCon):
				pc = (*_Fn)(unsafe.Pointer((*_E)(unsafe.Pointer(e)).fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*32
				n = uint32(*(*_int64_t)(unsafe.Pointer(pc + 16)))
				if !((*_Con)(unsafe.Pointer(pc)).type1 == int32(_CBits)) {
					libc.X__assert_fail(tls, __ccgo_ts+11241, __ccgo_ts+11142, uint32(219), uintptr(unsafe.Pointer(&qbe.s___func__228)))
				}
				if n&uint32(0xfff000) != 0 {
					libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+11259, libc.VaList(bp+16, n>>int32(12)))
				} else {
					libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+11272, libc.VaList(bp+16, n))
				}
				break
			}
		case int32('M'):
			v18 = s
			s++
			c = int32(*(*int8)(unsafe.Pointer(v18)))
			if !(c == int32('0') || c == int32('1') || c == int32('=')) {
				libc.X__assert_fail(tls, __ccgo_ts+11276, __ccgo_ts+11142, uint32(229), uintptr(unsafe.Pointer(&qbe.s___func__228)))
			}
			if c == int32('=') {
				v20 = (*_Ins)(unsafe.Pointer(i)).to
			} else {
				v20 = *(*_Ref)(unsafe.Pointer(i + 8 + uintptr(c-int32('0'))*4))
			}
			*(*_Ref)(unsafe.Pointer(bp)) = v20
			v21 = *(*_Ref)(unsafe.Pointer(bp))
			v22 = v21
			v23 = _Ref{}
			v24 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v22)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v23)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v22)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v23)) + 0))&0xfffffff8>>3)))
			goto _25
		_25:
			if v24 != 0 {
				v26 = -int32(1)
				goto _27
			}
			v26 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v21)) + 0)) & 0x7 >> 0))
			goto _27
		_27:
			switch v26 {
			default:
				x_die_(tls, qbe, __ccgo_ts+11142, __ccgo_ts+11309, 0)
				fallthrough
			case int32(_RTmp):
				if !(x_isreg(tls, qbe, *(*_Ref)(unsafe.Pointer(bp))) != 0) {
					libc.X__assert_fail(tls, __ccgo_ts+11208, __ccgo_ts+11142, uint32(235), uintptr(unsafe.Pointer(&qbe.s___func__228)))
				}
				libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+11340, libc.VaList(bp+16, s_rname1(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)), int32(_Kl))))
			case int32(_RSlot):
				libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+11345, libc.VaList(bp+16, s_slot3(tls, qbe, *(*_Ref)(unsafe.Pointer(bp)), e)))
				break
			}
			break
		}
		goto _1
	_1:
	}
}

func s_loadaddr(tls *libc.TLS, qbe *QBE, c uintptr, rn uintptr, e uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var l, p, s, v1 uintptr
	_, _, _, _ = l, p, s, v1
	switch (*_Con)(unsafe.Pointer(c)).sym.type1 {
	default:
		x_die_(tls, qbe, __ccgo_ts+11142, __ccgo_ts+4061, 0)
		fallthrough
	case int32(_SGlo):
		if qbe.x_T.apple != 0 {
			s = __ccgo_ts + 11356
		} else {
			s = __ccgo_ts + 11396
		}
	case int32(_SThr):
		if qbe.x_T.apple != 0 {
			s = __ccgo_ts + 11430
		} else {
			s = __ccgo_ts + 11478
		}
		break
	}
	l = x_str(tls, qbe, (*_Con)(unsafe.Pointer(c)).sym.id)
	if int32(*(*int8)(unsafe.Pointer(l))) == int32('"') {
		v1 = __ccgo_ts + 6622
	} else {
		v1 = uintptr(unsafe.Pointer(&qbe.x_T)) + 140
	}
	p = v1
	for {
		if !(*(*int8)(unsafe.Pointer(s)) != 0) {
			break
		}
		switch int32(*(*int8)(unsafe.Pointer(s))) {
		default:
			libc.Xfputc(tls, int32(*(*int8)(unsafe.Pointer(s))), (*_E)(unsafe.Pointer(e)).f)
		case int32('R'):
			libc.Xfputs(tls, rn, (*_E)(unsafe.Pointer(e)).f)
		case int32('S'):
			libc.Xfputs(tls, p, (*_E)(unsafe.Pointer(e)).f)
			libc.Xfputs(tls, l, (*_E)(unsafe.Pointer(e)).f)
		case int32('O'):
			if *(*_int64_t)(unsafe.Pointer(c + 16)) != 0 {
				/* todo, handle large offsets */
				libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+11563, libc.VaList(bp+8, *(*_int64_t)(unsafe.Pointer(c + 16))))
			}
			break
		}
		goto _2
	_2:
		s++
	}
}

func s_loadcon(tls *libc.TLS, qbe *QBE, c uintptr, r int32, k int32, e uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var n _int64_t
	var rn uintptr
	var sh, w int32
	_, _, _, _ = n, rn, sh, w
	w = k & int32(1)
	rn = s_rname1(tls, qbe, r, k)
	n = *(*_int64_t)(unsafe.Pointer(c + 16))
	if (*_Con)(unsafe.Pointer(c)).type1 == int32(_CAddr) {
		s_loadaddr(tls, qbe, c, rn, e)
		return
	}
	if !((*_Con)(unsafe.Pointer(c)).type1 == int32(_CBits)) {
		libc.X__assert_fail(tls, __ccgo_ts+11568, __ccgo_ts+11142, uint32(310), uintptr(unsafe.Pointer(&qbe.s___func__47)))
	}
	if !(w != 0) {
		n = int64(int32(int32(n)))
	}
	if n|int64(0xffff) == int64(-int32(1)) || x_arm64_logimm(tls, qbe, uint64(uint64(n)), k) != 0 {
		libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+11585, libc.VaList(bp+8, rn, n))
	} else {
		libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+11600, libc.VaList(bp+8, rn, int32(n&libc.Int64FromInt32(0xffff))))
		sh = int32(16)
		for {
			n >>= int64(16)
			if !(n != 0) {
				break
			}
			if !(w != 0) && sh == int32(32) || sh == int32(64) {
				break
			}
			libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+11614, libc.VaList(bp+8, rn, uint32(n&libc.Int64FromInt32(0xffff)), sh))
			goto _2
		_2:
			sh += int32(16)
		}
	}
}

func s_fixarg2(tls *libc.TLS, qbe *QBE, pr uintptr, sz int32, e uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var i uintptr
	var r, v1, v2, v3 _Ref
	var s _uint64_t
	var v4, v6 int32
	_, _, _, _, _, _, _, _ = i, r, s, v1, v2, v3, v4, v6
	r = *(*_Ref)(unsafe.Pointer(pr))
	v1 = r
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	if v6 == int32(_RSlot) {
		s = s_slot3(tls, qbe, r, e)
		if s > uint64(uint32(uint32(sz))*uint32(4095)) {
			*(*_Ins)(unsafe.Pointer(bp)) = _Ins{
				__ccgo0: uint32(_Oaddr)&0x3fffffff<<0 | uint32(_Kl)&0x3<<30,
				to: _Ref{
					__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_IP0)&0x1fffffff<<3,
				},
				arg: [2]_Ref{
					0: r,
				},
			}
			i = bp
			s_emitins1(tls, qbe, i, e)
			*(*_Ref)(unsafe.Pointer(pr)) = _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_IP0)&0x1fffffff<<3,
			}
		}
	}
}

func s_emitins1(tls *libc.TLS, qbe *QBE, i uintptr, e uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var c, l, p, rn, v45 uintptr
	var o, v12, v17, v19, v25, v27, v34, v36, v41, v43, v48 int32
	var r, v10, v11, v14, v15, v16, v22, v23, v24, v31, v32, v33, v38, v39, v40, v46, v47 _Ref
	var s _uint64_t
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c, l, o, p, r, rn, s, v10, v11, v12, v14, v15, v16, v17, v19, v22, v23, v24, v25, v27, v31, v32, v33, v34, v36, v38, v39, v40, v41, v43, v45, v46, v47, v48
	switch int32(_uint(*(*uint32)(unsafe.Pointer(i + 0)) & 0x3fffffff >> 0)) {
	default:
		goto _1
	case int32(_Onop):
		goto _2
	case int32(_Ocopy):
		goto _3
	case int32(_Oaddr):
		goto _4
	case int32(_Ocall):
		goto _5
	case int32(_Osalloc):
		goto _6
	case int32(_Odbgloc):
		goto _7
	}
	goto _8
_1:
	if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Oloadsb) <= uint32(int32(_Oload)-int32(_Oloadsb)) {
		s_fixarg2(tls, qbe, i+8, x_loadsz(tls, qbe, i), e)
	}
	if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Ostoreb) <= uint32(int32(_Ostored)-int32(_Ostoreb)) {
		s_fixarg2(tls, qbe, i+8+1*4, x_storesz(tls, qbe, i), e)
	}
Table:
	/* most instructions are just pulled out of
	 * the table omap[], some special cases are
	 * detailed below */
	o = 0
	for {
		/* this linear search should really be a binary
		 * search */
		if int32(qbe.s_omap1[o].op) == int32(_NOp) {
			x_die_(tls, qbe, __ccgo_ts+11142, __ccgo_ts+9375, libc.VaList(bp+8, qbe.x_optab[int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0))].name, int32(*(*int8)(unsafe.Pointer(__ccgo_ts + 9395 + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30))))))))
		}
		if int32(qbe.s_omap1[o].op) == int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) {
			if int32(qbe.s_omap1[o].cls) == int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)) || int32(qbe.s_omap1[o].cls) == int32(_Ka) || int32(qbe.s_omap1[o].cls) == int32(_Ki) && int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30))>>libc.Int32FromInt32(1) == 0 {
				break
			}
		}
		goto _9
	_9:
		o++
	}
	s_emitf1(tls, qbe, qbe.s_omap1[o].asm, i, e)
	goto _8
_2:
	goto _8
_3:
	v10 = (*_Ins)(unsafe.Pointer(i)).to
	v11 = *(*_Ref)(unsafe.Pointer(i + 8))
	v12 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0))&0xfffffff8>>3)))
	goto _13
_13:
	if v12 != 0 {
		goto _8
	}
	v14 = (*_Ins)(unsafe.Pointer(i)).to
	v15 = v14
	v16 = _Ref{}
	v17 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0xfffffff8>>3)))
	goto _18
_18:
	if v17 != 0 {
		v19 = -int32(1)
		goto _20
	}
	v19 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v14)) + 0)) & 0x7 >> 0))
	goto _20
_20:
	if v19 == int32(_RSlot) {
		r = (*_Ins)(unsafe.Pointer(i)).to
		if !(x_isreg(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8))) != 0) {
			(*_Ins)(unsafe.Pointer(i)).to = _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_R18)&0x1fffffff<<3,
			}
			s_emitins1(tls, qbe, i, e)
			*(*_Ref)(unsafe.Pointer(i + 8)) = (*_Ins)(unsafe.Pointer(i)).to
		}
		libc.SetBitFieldPtr32Uint32(i+0, uint32(int32(_Ostorew)+int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30))), 0, 0x3fffffff)
		libc.SetBitFieldPtr32Uint32(i+0, uint32(_Kw), 30, 0xc0000000)
		*(*_Ref)(unsafe.Pointer(i + 8 + 1*4)) = r
		s_emitins1(tls, qbe, i, e)
		goto _8
	}
	if !(x_isreg(tls, qbe, (*_Ins)(unsafe.Pointer(i)).to) != 0) {
		libc.X__assert_fail(tls, __ccgo_ts+11640, __ccgo_ts+11142, uint32(397), uintptr(unsafe.Pointer(&qbe.s___func__229)))
	}
	v22 = *(*_Ref)(unsafe.Pointer(i + 8))
	v23 = v22
	v24 = _Ref{}
	v25 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v23)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v24)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v23)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v24)) + 0))&0xfffffff8>>3)))
	goto _26
_26:
	if v25 != 0 {
		v27 = -int32(1)
		goto _28
	}
	v27 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v22)) + 0)) & 0x7 >> 0))
	goto _28
_28:
	switch v27 {
	case int32(_RCon):
		c = (*_Fn)(unsafe.Pointer((*_E)(unsafe.Pointer(e)).fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 8 + 0))&0xfffffff8>>3)))*32
		s_loadcon(tls, qbe, c, int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3)), int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)), e)
	case int32(_RSlot):
		libc.SetBitFieldPtr32Uint32(i+0, uint32(_Oload), 0, 0x3fffffff)
		s_emitins1(tls, qbe, i, e)
	default:
		if !(int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3)) != int32(_R18)) {
			libc.X__assert_fail(tls, __ccgo_ts+11653, __ccgo_ts+11142, uint32(408), uintptr(unsafe.Pointer(&qbe.s___func__229)))
		}
		goto Table
	}
	goto _8
_4:
	v31 = *(*_Ref)(unsafe.Pointer(i + 8))
	v32 = v31
	v33 = _Ref{}
	v34 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v32)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v33)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v32)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v33)) + 0))&0xfffffff8>>3)))
	goto _35
_35:
	if v34 != 0 {
		v36 = -int32(1)
		goto _37
	}
	v36 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v31)) + 0)) & 0x7 >> 0))
	goto _37
_37:
	if !(v36 == int32(_RSlot)) {
		libc.X__assert_fail(tls, __ccgo_ts+11670, __ccgo_ts+11142, uint32(413), uintptr(unsafe.Pointer(&qbe.s___func__229)))
	}
	rn = s_rname1(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3)), int32(_Kl))
	s = s_slot3(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8)), e)
	if s <= uint64(4095) {
		libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+11696, libc.VaList(bp+8, rn, s))
	} else {
		if s <= uint64(65535) {
			libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+11716, libc.VaList(bp+8, rn, s, rn, rn))
		} else {
			libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+11748, libc.VaList(bp+8, rn, s&uint64(0xFFFF), rn, s>>int32(16), rn, rn))
		}
	}
	goto _8
_5:
	v38 = *(*_Ref)(unsafe.Pointer(i + 8))
	v39 = v38
	v40 = _Ref{}
	v41 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v39)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v40)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v39)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v40)) + 0))&0xfffffff8>>3)))
	goto _42
_42:
	if v41 != 0 {
		v43 = -int32(1)
		goto _44
	}
	v43 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v38)) + 0)) & 0x7 >> 0))
	goto _44
_44:
	if v43 != int32(_RCon) {
		goto Table
	}
	c = (*_Fn)(unsafe.Pointer((*_E)(unsafe.Pointer(e)).fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 8 + 0))&0xfffffff8>>3)))*32
	if (*_Con)(unsafe.Pointer(c)).type1 != int32(_CAddr) || (*_Con)(unsafe.Pointer(c)).sym.type1 != int32(_SGlo) || *(*_int64_t)(unsafe.Pointer(c + 16)) != 0 {
		x_die_(tls, qbe, __ccgo_ts+11142, __ccgo_ts+9655, 0)
	}
	l = x_str(tls, qbe, (*_Con)(unsafe.Pointer(c)).sym.id)
	if int32(*(*int8)(unsafe.Pointer(l))) == int32('"') {
		v45 = __ccgo_ts + 6622
	} else {
		v45 = uintptr(unsafe.Pointer(&qbe.x_T)) + 140
	}
	p = v45
	libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+11804, libc.VaList(bp+8, p, l))
	goto _8
_6:
	s_emitf1(tls, qbe, __ccgo_ts+11814, i, e)
	v46 = (*_Ins)(unsafe.Pointer(i)).to
	v47 = _Ref{}
	v48 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v46)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v47)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v46)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v47)) + 0))&0xfffffff8>>3)))
	goto _49
_49:
	if !(v48 != 0) {
		s_emitf1(tls, qbe, __ccgo_ts+11829, i, e)
	}
	goto _8
_7:
	x_emitdbgloc(tls, qbe, uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 8 + 0))&0xfffffff8>>3))), (*_E)(unsafe.Pointer(e)).f)
	goto _8
_8:
}

func s_framelayout(tls *libc.TLS, qbe *QBE, e uintptr) {
	var f _uint64_t
	var o _uint
	var r uintptr
	_, _, _ = f, o, r
	o = uint32(0)
	r = uintptr(unsafe.Pointer(&qbe.x_arm64_rclob))
	for {
		if !(*(*int32)(unsafe.Pointer(r)) >= 0) {
			break
		}
		o = _uint(uint64(o) + libc.Uint64FromInt32(1)&((*_Fn)(unsafe.Pointer((*_E)(unsafe.Pointer(e)).fn)).reg>>*(*int32)(unsafe.Pointer(r))))
		goto _1
	_1:
		r += 4
	}
	f = uint64((*_Fn)(unsafe.Pointer((*_E)(unsafe.Pointer(e)).fn)).slot)
	f = (f + uint64(3)) & uint64(-libc.Int32FromInt32(4))
	o += o & uint32(1)
	(*_E)(unsafe.Pointer(e)).padding = uint32(uint64(4) * (f - uint64((*_Fn)(unsafe.Pointer((*_E)(unsafe.Pointer(e)).fn)).slot)))
	(*_E)(unsafe.Pointer(e)).frame = uint64(4)*f + uint64(uint32(8)*o)
}

/*

  Stack-frame layout:

  +=============+
  | varargs     |
  |  save area  |
  +-------------+
  | callee-save |  ^
  |  registers  |  |
  +-------------+  |
  |    ...      |  |
  | spill slots |  |
  |    ...      |  | e->frame
  +-------------+  |
  |    ...      |  |
  |   locals    |  |
  |    ...      |  |
  +-------------+  |
  | e->padding  |  v
  +-------------+
  |  saved x29  |
  |  saved x30  |
  +=============+ <- x29

*/

func x_arm64_emitfn(tls *libc.TLS, qbe *QBE, fn uintptr, out uintptr) {
	bp := tls.Alloc(96)
	defer tls.Free(96)
	var b, e, i, r, t uintptr
	var c, lbl, n, s, v13, v4 int32
	var o _uint64_t
	_, _, _, _, _, _, _, _, _, _, _, _ = b, c, e, i, lbl, n, o, r, s, t, v13, v4
	*(*_E)(unsafe.Pointer(bp)) = _E{
		f:  out,
		fn: fn,
	}
	e = bp
	if qbe.x_T.apple != 0 {
		(*_Fn)(unsafe.Pointer((*_E)(unsafe.Pointer(e)).fn)).lnk.align = int8(4)
	}
	x_emitfnlnk(tls, qbe, (*_E)(unsafe.Pointer(e)).fn+78, (*_E)(unsafe.Pointer(e)).fn+160, (*_E)(unsafe.Pointer(e)).f)
	s_framelayout(tls, qbe, e)
	if (*_Fn)(unsafe.Pointer((*_E)(unsafe.Pointer(e)).fn)).vararg != 0 && !(qbe.x_T.apple != 0) {
		n = int32(7)
		for {
			if !(n >= 0) {
				break
			}
			libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+11873, libc.VaList(bp+72, n))
			goto _1
		_1:
			n--
		}
		n = int32(7)
		for {
			if !(n >= 0) {
				break
			}
			libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+11895, libc.VaList(bp+72, n-int32(1), n))
			goto _2
		_2:
			n -= int32(2)
		}
	}
	if (*_E)(unsafe.Pointer(e)).frame+uint64(16) <= uint64(512) {
		libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+11922, libc.VaList(bp+72, (*_E)(unsafe.Pointer(e)).frame+uint64(16)))
	} else {
		if (*_E)(unsafe.Pointer(e)).frame <= uint64(4095) {
			libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+11950, libc.VaList(bp+72, (*_E)(unsafe.Pointer(e)).frame))
		} else {
			if (*_E)(unsafe.Pointer(e)).frame <= uint64(65535) {
				libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+11995, libc.VaList(bp+72, (*_E)(unsafe.Pointer(e)).frame))
			} else {
				libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+12054, libc.VaList(bp+72, (*_E)(unsafe.Pointer(e)).frame&uint64(0xFFFF), (*_E)(unsafe.Pointer(e)).frame>>int32(16)))
			}
		}
	}
	libc.Xfputs(tls, __ccgo_ts+12138, (*_E)(unsafe.Pointer(e)).f)
	s = int32(((*_E)(unsafe.Pointer(e)).frame - uint64((*_E)(unsafe.Pointer(e)).padding)) / uint64(4))
	r = uintptr(unsafe.Pointer(&qbe.x_arm64_rclob))
	for {
		if !(*(*int32)(unsafe.Pointer(r)) >= 0) {
			break
		}
		if (*_Fn)(unsafe.Pointer((*_E)(unsafe.Pointer(e)).fn)).reg&(libc.Uint64FromInt32(1)<<*(*int32)(unsafe.Pointer(r))) != 0 {
			s -= int32(2)
			*(*_Ins)(unsafe.Pointer(bp + 32)) = _Ins{
				arg: [2]_Ref{
					0: {
						__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(*(*int32)(unsafe.Pointer(r)))&0x1fffffff<<3,
					},
					1: {
						__ccgo0: uint32(_RSlot)&0x7<<0 | uint32(s&libc.Int32FromInt32(0x1fffffff))&0x1fffffff<<3,
					},
				},
			}
			i = bp + 32
			if *(*int32)(unsafe.Pointer(r)) >= int32(_V0) {
				v4 = int32(_Ostored)
			} else {
				v4 = int32(_Ostorel)
			}
			libc.SetBitFieldPtr32Uint32(i+0, uint32(v4), 0, 0x3fffffff)
			s_emitins1(tls, qbe, i, e)
		}
		goto _3
	_3:
		r += 4
	}
	lbl = 0
	b = (*_Fn)(unsafe.Pointer((*_E)(unsafe.Pointer(e)).fn)).start
	for {
		if !(b != 0) {
			break
		}
		if lbl != 0 || (*_Blk)(unsafe.Pointer(b)).npred > uint32(1) {
			libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+12152, libc.VaList(bp+72, uintptr(unsafe.Pointer(&qbe.x_T))+136, uint32(uint32(qbe.s_id01))+(*_Blk)(unsafe.Pointer(b)).id))
		}
		i = (*_Blk)(unsafe.Pointer(b)).ins
		for {
			if !(i != (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
				break
			}
			s_emitins1(tls, qbe, i, e)
			goto _6
		_6:
			i += 16
		}
		lbl = int32(1)
		switch int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) {
		case int32(_Jhlt):
			goto _7
		case int32(_Jret0):
			goto _8
		case int32(_Jjmp):
			goto _9
		default:
			goto _10
		}
		goto _11
	_7:
		libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+12159, 0)
		goto _11
	_8:
		s = int32(((*_E)(unsafe.Pointer(e)).frame - uint64((*_E)(unsafe.Pointer(e)).padding)) / uint64(4))
		r = uintptr(unsafe.Pointer(&qbe.x_arm64_rclob))
		for {
			if !(*(*int32)(unsafe.Pointer(r)) >= 0) {
				break
			}
			if (*_Fn)(unsafe.Pointer((*_E)(unsafe.Pointer(e)).fn)).reg&(libc.Uint64FromInt32(1)<<*(*int32)(unsafe.Pointer(r))) != 0 {
				s -= int32(2)
				*(*_Ins)(unsafe.Pointer(bp + 48)) = _Ins{
					__ccgo0: uint32(_Oload)&0x3fffffff<<0 | libc.Uint32FromInt32(0)&0x3<<30,
					to: _Ref{
						__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(*(*int32)(unsafe.Pointer(r)))&0x1fffffff<<3,
					},
					arg: [2]_Ref{
						0: {
							__ccgo0: uint32(_RSlot)&0x7<<0 | uint32(s&libc.Int32FromInt32(0x1fffffff))&0x1fffffff<<3,
						},
					},
				}
				i = bp + 48
				if *(*int32)(unsafe.Pointer(r)) >= int32(_V0) {
					v13 = int32(_Kd)
				} else {
					v13 = int32(_Kl)
				}
				libc.SetBitFieldPtr32Uint32(i+0, uint32(v13), 30, 0xc0000000)
				s_emitins1(tls, qbe, i, e)
			}
			goto _12
		_12:
			r += 4
		}
		if (*_Fn)(unsafe.Pointer((*_E)(unsafe.Pointer(e)).fn)).dynalloc != 0 {
			libc.Xfputs(tls, __ccgo_ts+12171, (*_E)(unsafe.Pointer(e)).f)
		}
		o = (*_E)(unsafe.Pointer(e)).frame + uint64(16)
		if (*_Fn)(unsafe.Pointer((*_E)(unsafe.Pointer(e)).fn)).vararg != 0 && !(qbe.x_T.apple != 0) {
			o += uint64(192)
		}
		if o <= uint64(504) {
			libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+12185, libc.VaList(bp+72, o))
		} else {
			if o-uint64(16) <= uint64(4095) {
				libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+12211, libc.VaList(bp+72, o-uint64(16)))
			} else {
				if o-uint64(16) <= uint64(65535) {
					libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+12254, libc.VaList(bp+72, o-uint64(16)))
				} else {
					libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+12311, libc.VaList(bp+72, (o-uint64(16))&uint64(0xFFFF), (o-uint64(16))>>int32(16)))
				}
			}
		}
		libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+12393, 0)
		goto _11
	_9:
	Jmp:
		if (*_Blk)(unsafe.Pointer(b)).s1 != (*_Blk)(unsafe.Pointer(b)).link {
			libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+12399, libc.VaList(bp+72, uintptr(unsafe.Pointer(&qbe.x_T))+136, uint32(uint32(qbe.s_id01))+(*_Blk)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b)).s1)).id))
		} else {
			lbl = 0
		}
		goto _11
	_10:
		c = int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) - int32(_Jjf)
		if c < 0 || c > int32(_NCmp) {
			x_die_(tls, qbe, __ccgo_ts+11142, __ccgo_ts+9926, libc.VaList(bp+72, int32((*_Blk)(unsafe.Pointer(b)).jmp.type1)))
		}
		if (*_Blk)(unsafe.Pointer(b)).link == (*_Blk)(unsafe.Pointer(b)).s2 {
			t = (*_Blk)(unsafe.Pointer(b)).s1
			(*_Blk)(unsafe.Pointer(b)).s1 = (*_Blk)(unsafe.Pointer(b)).s2
			(*_Blk)(unsafe.Pointer(b)).s2 = t
		} else {
			c = x_cmpneg(tls, qbe, c)
		}
		libc.Xfprintf(tls, (*_E)(unsafe.Pointer(e)).f, __ccgo_ts+12408, libc.VaList(bp+72, qbe.s_ctoa1[c], uintptr(unsafe.Pointer(&qbe.x_T))+136, uint32(uint32(qbe.s_id01))+(*_Blk)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b)).s2)).id))
		goto Jmp
	_11:
		goto _5
	_5:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	qbe.s_id01 = int32(uint32(qbe.s_id01) + (*_Fn)(unsafe.Pointer((*_E)(unsafe.Pointer(e)).fn)).nblk)
	if !(qbe.x_T.apple != 0) {
		x_elf_emitfnfin(tls, qbe, fn+78, out)
	}
}

type _Rv64Op = struct {
	imm int8
}

type _Rv64Reg = int32

const _T0 = 1

const _T1 = 2

const _T2 = 3

const _T3 = 4

const _T4 = 5

const _T5 = 6

const _A0 = 7

const _A1 = 8

const _A2 = 9

const _A3 = 10

const _A4 = 11

const _A5 = 12

const _A6 = 13

const _A7 = 14

const _S1 = 15

const _S2 = 16

const _S3 = 17

const _S4 = 18

const _S5 = 19

const _S6 = 20

const _S7 = 21

const _S8 = 22

const _S9 = 23

const _S10 = 24

const _S11 = 25

const _FP1 = 26

const _SP1 = 27

const _GP = 28

const _TP = 29

const _RA = 30

const _FT0 = 31

const _FT1 = 32

const _FT2 = 33

const _FT3 = 34

const _FT4 = 35

const _FT5 = 36

const _FT6 = 37

const _FT7 = 38

const _FT8 = 39

const _FT9 = 40

const _FT10 = 41

const _FA0 = 42

const _FA1 = 43

const _FA2 = 44

const _FA3 = 45

const _FA4 = 46

const _FA5 = 47

const _FA6 = 48

const _FA7 = 49

const _FS0 = 50

const _FS1 = 51

const _FS2 = 52

const _FS3 = 53

const _FS4 = 54

const _FS5 = 55

const _FS6 = 56

const _FS7 = 57

const _FS8 = 58

const _FS9 = 59

const _FS10 = 60

const _FS11 = 61

const _T6 = 62

const _FT11 = 63

const _NGPR2 = 30

const _NGPS2 = 14

const _NFPS2 = 19

const _NCLR2 = 23

type _Rv64Op1 = struct {
	imm int8
}

func s_rv64_memargs(tls *libc.TLS, qbe *QBE, op int32) (r int32) {
	_ = op
	return 0
}

func (qbe *QBE) init5() {
	p := unsafe.Pointer(&qbe.x_T_rv64)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(x_rv64_retregs)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(x_rv64_argregs)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(s_rv64_memargs)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(x_elimsb)
	*(*uintptr)(unsafe.Add(p, 104)) = __ccgo_fp(x_rv64_abi)
	*(*uintptr)(unsafe.Add(p, 112)) = __ccgo_fp(x_rv64_isel)
	*(*uintptr)(unsafe.Add(p, 120)) = __ccgo_fp(x_rv64_emitfn)
	*(*uintptr)(unsafe.Add(p, 128)) = __ccgo_fp(x_elf_emitfin)
}

type _make_sure_rsave_size_ok = [1]int8

type _make_sure_rclob_size_ok = [1]int8

/* the risc-v lp64d abi */

type _Class2 = struct {
	class int8
	type1 uintptr
	reg   [2]int32
	cls   [2]int32
	off   [2]int32
	ngp   int8
	nfp   int8
	nreg  int8
}

type _Params2 = struct {
	ngp int32
	nfp int32
	stk int32
}

const _Cptr1 = 1

const /* replaced by a pointer */
_Cstk11 = 2

const /* pass first XLEN on the stack */
_Cstk2 = 4

const /* pass second XLEN on the stack */
_Cstk1 = 6

const _Cfpint = 8

type _Class3 = struct {
	class       int8
	type1       uintptr
	reg         [2]int32
	cls         [2]int32
	off         [2]int32
	ngp         int8
	nfp         int8
	nreg        int8
	__ccgo_pad8 [5]byte
}

type _Params3 = struct {
	ngp int32
	nfp int32
	stk int32
}

/* layout of call's second argument (RCall)
 *
 *  29   12    8    4  2  0
 *  |0.00|x|xxxx|xxxx|xx|xx|                  range
 *        |   |    |  |  ` gp regs returned (0..2)
 *        |   |    |  ` fp regs returned    (0..2)
 *        |   |    ` gp regs passed         (0..8)
 *        |    ` fp regs passed             (0..8)
 *        ` env pointer passed in t5        (0..1)
 */

func x_rv64_retregs(tls *libc.TLS, qbe *QBE, _r _Ref, p uintptr) (r _bits) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var b _bits
	var nfp, ngp, v10, v5, v7, v9 int32
	var v2, v3, v4 _Ref
	_, _, _, _, _, _, _, _, _, _ = b, nfp, ngp, v10, v2, v3, v4, v5, v7, v9
	v2 = *(*_Ref)(unsafe.Pointer(bp))
	v3 = v2
	v4 = _Ref{}
	v5 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0xfffffff8>>3)))
	goto _6
_6:
	if v5 != 0 {
		v7 = -int32(1)
		goto _8
	}
	v7 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0)) & 0x7 >> 0))
	goto _8
_8:
	if !(v7 == int32(_RCall)) {
		libc.X__assert_fail(tls, __ccgo_ts+7355, __ccgo_ts+12419, uint32(59), uintptr(unsafe.Pointer(&qbe.s___func__230)))
	}
	ngp = int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)) & int32(3)
	nfp = int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)) >> libc.Int32FromInt32(2) & int32(3)
	if p != 0 {
		*(*int32)(unsafe.Pointer(p)) = ngp
		*(*int32)(unsafe.Pointer(p + 1*4)) = nfp
	}
	b = uint64(0)
	for {
		v9 = ngp
		ngp--
		if !(v9 != 0) {
			break
		}
		b |= libc.Uint64FromInt32(1) << (int32(_A0) + ngp)
	}
	for {
		v10 = nfp
		nfp--
		if !(v10 != 0) {
			break
		}
		b |= libc.Uint64FromInt32(1) << (int32(_FA0) + nfp)
	}
	return b
}

func x_rv64_argregs(tls *libc.TLS, qbe *QBE, _r _Ref, p uintptr) (r _bits) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ref)(unsafe.Pointer(bp)) = _r
	var b _bits
	var nfp, ngp, t5, v10, v5, v7, v9 int32
	var v2, v3, v4 _Ref
	_, _, _, _, _, _, _, _, _, _, _ = b, nfp, ngp, t5, v10, v2, v3, v4, v5, v7, v9
	v2 = *(*_Ref)(unsafe.Pointer(bp))
	v3 = v2
	v4 = _Ref{}
	v5 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0xfffffff8>>3)))
	goto _6
_6:
	if v5 != 0 {
		v7 = -int32(1)
		goto _8
	}
	v7 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0)) & 0x7 >> 0))
	goto _8
_8:
	if !(v7 == int32(_RCall)) {
		libc.X__assert_fail(tls, __ccgo_ts+7355, __ccgo_ts+12419, uint32(80), uintptr(unsafe.Pointer(&qbe.s___func__231)))
	}
	ngp = int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)) >> libc.Int32FromInt32(4) & int32(15)
	nfp = int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)) >> libc.Int32FromInt32(8) & int32(15)
	t5 = int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)) >> libc.Int32FromInt32(12) & int32(1)
	if p != 0 {
		*(*int32)(unsafe.Pointer(p)) = ngp + t5
		*(*int32)(unsafe.Pointer(p + 1*4)) = nfp
	}
	b = uint64(0)
	for {
		v9 = ngp
		ngp--
		if !(v9 != 0) {
			break
		}
		b |= libc.Uint64FromInt32(1) << (int32(_A0) + ngp)
	}
	for {
		v10 = nfp
		nfp--
		if !(v10 != 0) {
			break
		}
		b |= libc.Uint64FromInt32(1) << (int32(_FA0) + nfp)
	}
	return b | uint64(uint64(t5))<<int32(_T5)
}

func s_fpstruct(tls *libc.TLS, qbe *QBE, t uintptr, off int32, c uintptr) (r int32) {
	var f uintptr
	var n int32
	_, _ = f, n
	if (*_Typ)(unsafe.Pointer(t)).isunion != 0 {
		return -int32(1)
	}
	f = (*_Typ)(unsafe.Pointer(t)).fields
	for {
		if !((*_Field)(unsafe.Pointer(f)).type1 != int32(_FEnd)) {
			break
		}
		if (*_Field)(unsafe.Pointer(f)).type1 == int32(_FPad) {
			off = int32(uint32(off) + (*_Field)(unsafe.Pointer(f)).len1)
		} else {
			if (*_Field)(unsafe.Pointer(f)).type1 == int32(_FTyp) {
				if s_fpstruct(tls, qbe, qbe.x_typ+uintptr((*_Field)(unsafe.Pointer(f)).len1)*112, off, c) == -int32(1) {
					return -int32(1)
				}
			} else {
				n = int32((*_Class2)(unsafe.Pointer(c)).nfp) + int32((*_Class2)(unsafe.Pointer(c)).ngp)
				if n == int32(2) {
					return -int32(1)
				}
				switch (*_Field)(unsafe.Pointer(f)).type1 {
				default:
					x_die_(tls, qbe, __ccgo_ts+12419, __ccgo_ts+4061, 0)
					fallthrough
				case int32(_Fb):
					fallthrough
				case int32(_Fh):
					fallthrough
				case int32(_Fw):
					*(*int32)(unsafe.Pointer(c + 24 + uintptr(n)*4)) = int32(_Kw)
					(*_Class2)(unsafe.Pointer(c)).ngp++
				case int32(_Fl):
					*(*int32)(unsafe.Pointer(c + 24 + uintptr(n)*4)) = int32(_Kl)
					(*_Class2)(unsafe.Pointer(c)).ngp++
				case int32(_Fs):
					*(*int32)(unsafe.Pointer(c + 24 + uintptr(n)*4)) = int32(_Ks)
					(*_Class2)(unsafe.Pointer(c)).nfp++
				case int32(_Fd):
					*(*int32)(unsafe.Pointer(c + 24 + uintptr(n)*4)) = int32(_Kd)
					(*_Class2)(unsafe.Pointer(c)).nfp++
					break
				}
				*(*int32)(unsafe.Pointer(c + 32 + uintptr(n)*4)) = off
				off = int32(uint32(off) + (*_Field)(unsafe.Pointer(f)).len1)
			}
		}
		goto _1
	_1:
		f += 8
	}
	return int32((*_Class2)(unsafe.Pointer(c)).nfp)
}

func s_typclass2(tls *libc.TLS, qbe *QBE, c uintptr, t uintptr, fpabi int32, gp uintptr, fp uintptr) {
	var i int32
	var n _uint
	var v4, v5, p1 uintptr
	_, _, _, _, _ = i, n, v4, v5, p1
	(*_Class2)(unsafe.Pointer(c)).type1 = t
	(*_Class2)(unsafe.Pointer(c)).class = 0
	(*_Class2)(unsafe.Pointer(c)).ngp = 0
	(*_Class2)(unsafe.Pointer(c)).nfp = 0
	if (*_Typ)(unsafe.Pointer(t)).align > int32(4) {
		x_err(tls, qbe, __ccgo_ts+12430, 0)
	}
	if (*_Typ)(unsafe.Pointer(t)).isdark != 0 || (*_Typ)(unsafe.Pointer(t)).size > uint64(16) || (*_Typ)(unsafe.Pointer(t)).size == uint64(0) {
		/* large structs are replaced by a
		 * pointer to some caller-allocated
		 * memory
		 */
		p1 = c
		*(*int8)(unsafe.Pointer(p1)) = int8(int32(*(*int8)(unsafe.Pointer(p1))) | int32(_Cptr1))
		*(*int32)(unsafe.Pointer(c + 24)) = int32(_Kl)
		*(*int32)(unsafe.Pointer(c + 32)) = 0
		(*_Class2)(unsafe.Pointer(c)).ngp = int8(1)
	} else {
		if !(fpabi != 0) || s_fpstruct(tls, qbe, t, 0, c) <= 0 {
			n = uint32(0)
			for {
				if !(uint64(uint32(8)*n) < (*_Typ)(unsafe.Pointer(t)).size) {
					break
				}
				*(*int32)(unsafe.Pointer(c + 24 + uintptr(n)*4)) = int32(_Kl)
				*(*int32)(unsafe.Pointer(c + 32 + uintptr(n)*4)) = int32(uint32(8) * n)
				goto _2
			_2:
				n++
			}
			(*_Class2)(unsafe.Pointer(c)).nfp = 0
			(*_Class2)(unsafe.Pointer(c)).ngp = int8(int8(n))
		}
	}
	(*_Class2)(unsafe.Pointer(c)).nreg = int8(int32((*_Class2)(unsafe.Pointer(c)).nfp) + int32((*_Class2)(unsafe.Pointer(c)).ngp))
	i = 0
	for {
		if !(i < int32((*_Class2)(unsafe.Pointer(c)).nreg)) {
			break
		}
		if *(*int32)(unsafe.Pointer(c + 24 + uintptr(i)*4))>>int32(1) == 0 {
			v4 = gp
			gp += 4
			*(*int32)(unsafe.Pointer(c + 16 + uintptr(i)*4)) = *(*int32)(unsafe.Pointer(v4))
		} else {
			v5 = fp
			fp += 4
			*(*int32)(unsafe.Pointer(c + 16 + uintptr(i)*4)) = *(*int32)(unsafe.Pointer(v5))
		}
		goto _3
	_3:
		i++
	}
}

func s_sttmps1(tls *libc.TLS, qbe *QBE, tmp uintptr, ntmp int32, c uintptr, mem _Ref, fn uintptr) {
	var i int32
	var r _Ref
	_, _ = i, r
	if !(ntmp > 0) {
		libc.X__assert_fail(tls, __ccgo_ts+12474, __ccgo_ts+12419, uint32(183), uintptr(unsafe.Pointer(&qbe.s___func__48)))
	}
	if !(ntmp <= int32(2)) {
		libc.X__assert_fail(tls, __ccgo_ts+12483, __ccgo_ts+12419, uint32(184), uintptr(unsafe.Pointer(&qbe.s___func__48)))
	}
	i = 0
	for {
		if !(i < ntmp) {
			break
		}
		*(*_Ref)(unsafe.Pointer(tmp + uintptr(i)*4)) = x_newtmp(tls, qbe, __ccgo_ts+7306, *(*int32)(unsafe.Pointer(c + 24 + uintptr(i)*4)), fn)
		r = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
		x_emit(tls, qbe, qbe.s_st[*(*int32)(unsafe.Pointer(c + 24 + uintptr(i)*4))], 0, _Ref{}, *(*_Ref)(unsafe.Pointer(tmp + uintptr(i)*4)), r)
		x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r, mem, x_getcon(tls, qbe, int64(*(*int32)(unsafe.Pointer(c + 32 + uintptr(i)*4))), fn))
		goto _3
	_3:
		i++
	}
}

func s_ldregs1(tls *libc.TLS, qbe *QBE, c uintptr, mem _Ref, fn uintptr) {
	var i int32
	var r _Ref
	_, _ = i, r
	i = 0
	for {
		if !(i < int32((*_Class2)(unsafe.Pointer(c)).nreg)) {
			break
		}
		r = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
		x_emit(tls, qbe, int32(_Oload), *(*int32)(unsafe.Pointer(c + 24 + uintptr(i)*4)), _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(*(*int32)(unsafe.Pointer(c + 16 + uintptr(i)*4)))&0x1fffffff<<3,
		}, r, _Ref{})
		x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r, mem, x_getcon(tls, qbe, int64(*(*int32)(unsafe.Pointer(c + 32 + uintptr(i)*4))), fn))
		goto _1
	_1:
		i++
	}
}

func s_selret2(tls *libc.TLS, qbe *QBE, b uintptr, fn uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var cty, j, k, v5, v7 int32
	var r, v2, v3, v4 _Ref
	var _ /* cr at bp+0 */ _Class2
	_, _, _, _, _, _, _, _, _ = cty, j, k, r, v2, v3, v4, v5, v7
	j = int32((*_Blk)(unsafe.Pointer(b)).jmp.type1)
	if !(uint32(j)-uint32(_Jretw) <= uint32(int32(_Jret0)-int32(_Jretw))) || j == int32(_Jret0) {
		return
	}
	r = (*_Blk)(unsafe.Pointer(b)).jmp.arg
	(*_Blk)(unsafe.Pointer(b)).jmp.type1 = int16(_Jret0)
	if j == int32(_Jretc) {
		s_typclass2(tls, qbe, bp, qbe.x_typ+uintptr((*_Fn)(unsafe.Pointer(fn)).retty)*112, int32(1), uintptr(unsafe.Pointer(&qbe.s_gpreg1)), uintptr(unsafe.Pointer(&qbe.s_fpreg1)))
		if int32((*(*_Class2)(unsafe.Pointer(bp))).class)&int32(_Cptr1) != 0 {
			v2 = (*_Fn)(unsafe.Pointer(fn)).retr
			v3 = v2
			v4 = _Ref{}
			v5 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0xfffffff8>>3)))
			goto _6
		_6:
			if v5 != 0 {
				v7 = -int32(1)
				goto _8
			}
			v7 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0)) & 0x7 >> 0))
			goto _8
		_8:
			if !(v7 == int32(_RTmp)) {
				libc.X__assert_fail(tls, __ccgo_ts+7282, __ccgo_ts+12419, uint32(224), uintptr(unsafe.Pointer(&qbe.s___func__232)))
			}
			x_emit(tls, qbe, int32(_Oblit1), 0, _Ref{}, _Ref{
				__ccgo0: uint32(_RInt)&0x7<<0 | uint32((*_Typ)(unsafe.Pointer((*(*_Class2)(unsafe.Pointer(bp))).type1)).size&libc.Uint64FromInt32(0x1fffffff))&0x1fffffff<<3,
			}, _Ref{})
			x_emit(tls, qbe, int32(_Oblit0), 0, _Ref{}, r, (*_Fn)(unsafe.Pointer(fn)).retr)
			cty = 0
		} else {
			s_ldregs1(tls, qbe, bp, r, fn)
			cty = int32((*(*_Class2)(unsafe.Pointer(bp))).nfp)<<int32(2) | int32((*(*_Class2)(unsafe.Pointer(bp))).ngp)
		}
	} else {
		k = j - int32(_Jretw)
		if k>>int32(1) == 0 {
			x_emit(tls, qbe, int32(_Ocopy), k, _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_A0)&0x1fffffff<<3,
			}, r, _Ref{})
			cty = int32(1)
		} else {
			x_emit(tls, qbe, int32(_Ocopy), k, _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_FA0)&0x1fffffff<<3,
			}, r, _Ref{})
			cty = libc.Int32FromInt32(1) << libc.Int32FromInt32(2)
		}
	}
	(*_Blk)(unsafe.Pointer(b)).jmp.arg = _Ref{
		__ccgo0: uint32(_RCall)&0x7<<0 | uint32(uint32(cty))&0x1fffffff<<3,
	}
}

func s_argsclass2(tls *libc.TLS, qbe *QBE, i0 uintptr, i1 uintptr, carg uintptr, retptr int32) (r int32) {
	var c, fp, gp, i, t, v2, v4, p10, p11, p3, p5, p9 uintptr
	var envc, nfp, ngp, vararg int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c, envc, fp, gp, i, nfp, ngp, t, vararg, v2, v4, p10, p11, p3, p5, p9
	gp = uintptr(unsafe.Pointer(&qbe.s_gpreg1))
	fp = uintptr(unsafe.Pointer(&qbe.s_fpreg1))
	ngp = int32(8)
	nfp = int32(8)
	vararg = 0
	envc = 0
	if retptr != 0 {
		gp += 4
		ngp--
	}
	i = i0
	c = carg
	for {
		if !(i < i1) {
			break
		}
		switch int32(_uint(*(*uint32)(unsafe.Pointer(i + 0)) & 0x3fffffff >> 0)) {
		case int32(_Opar):
			fallthrough
		case int32(_Oarg):
			*(*int32)(unsafe.Pointer(c + 24)) = int32(_uint(*(*uint32)(unsafe.Pointer(i + 0)) & 0xc0000000 >> 30))
			if !(vararg != 0) && int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30))>>libc.Int32FromInt32(1) == int32(1) && nfp > 0 {
				nfp--
				v2 = fp
				fp += 4
				*(*int32)(unsafe.Pointer(c + 16)) = *(*int32)(unsafe.Pointer(v2))
			} else {
				if ngp > 0 {
					if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30))>>libc.Int32FromInt32(1) == int32(1) {
						p3 = c
						*(*int8)(unsafe.Pointer(p3)) = int8(int32(*(*int8)(unsafe.Pointer(p3))) | int32(_Cfpint))
					}
					ngp--
					v4 = gp
					gp += 4
					*(*int32)(unsafe.Pointer(c + 16)) = *(*int32)(unsafe.Pointer(v4))
				} else {
					p5 = c
					*(*int8)(unsafe.Pointer(p5)) = int8(int32(*(*int8)(unsafe.Pointer(p5))) | int32(_Cstk11))
				}
			}
		case int32(_Oargv):
			vararg = int32(1)
		case int32(_Oparc):
			fallthrough
		case int32(_Oargc):
			t = qbe.x_typ + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 8 + 0))&0xfffffff8>>3)))*112
			s_typclass2(tls, qbe, c, t, int32(1), gp, fp)
			if int32((*_Class2)(unsafe.Pointer(c)).nfp) > 0 {
				if int32((*_Class2)(unsafe.Pointer(c)).nfp) >= nfp || int32((*_Class2)(unsafe.Pointer(c)).ngp) >= ngp {
					s_typclass2(tls, qbe, c, t, 0, gp, fp)
				}
			}
			if !(int32((*_Class2)(unsafe.Pointer(c)).nfp) <= nfp) {
				libc.X__assert_fail(tls, __ccgo_ts+12493, __ccgo_ts+12419, uint32(290), uintptr(unsafe.Pointer(&qbe.s___func__49)))
			}
			if int32((*_Class2)(unsafe.Pointer(c)).ngp) <= ngp {
				ngp -= int32((*_Class2)(unsafe.Pointer(c)).ngp)
				nfp -= int32((*_Class2)(unsafe.Pointer(c)).nfp)
				gp += uintptr((*_Class2)(unsafe.Pointer(c)).ngp) * 4
				fp += uintptr((*_Class2)(unsafe.Pointer(c)).nfp) * 4
			} else {
				if ngp > 0 {
					if !(int32((*_Class2)(unsafe.Pointer(c)).ngp) == int32(2)) {
						libc.X__assert_fail(tls, __ccgo_ts+12507, __ccgo_ts+12419, uint32(297), uintptr(unsafe.Pointer(&qbe.s___func__49)))
					}
					if !(int32((*_Class2)(unsafe.Pointer(c)).class) == 0) {
						libc.X__assert_fail(tls, __ccgo_ts+12519, __ccgo_ts+12419, uint32(298), uintptr(unsafe.Pointer(&qbe.s___func__49)))
					}
					p9 = c
					*(*int8)(unsafe.Pointer(p9)) = int8(int32(*(*int8)(unsafe.Pointer(p9))) | int32(_Cstk2))
					(*_Class2)(unsafe.Pointer(c)).nreg = int8(1)
					ngp--
					gp += 4
				} else {
					p10 = c
					*(*int8)(unsafe.Pointer(p10)) = int8(int32(*(*int8)(unsafe.Pointer(p10))) | int32(_Cstk11))
					if int32((*_Class2)(unsafe.Pointer(c)).nreg) > int32(1) {
						p11 = c
						*(*int8)(unsafe.Pointer(p11)) = int8(int32(*(*int8)(unsafe.Pointer(p11))) | int32(_Cstk2))
					}
					(*_Class2)(unsafe.Pointer(c)).nreg = 0
				}
			}
		case int32(_Opare):
			fallthrough
		case int32(_Oarge):
			*(*int32)(unsafe.Pointer(c + 16)) = int32(_T5)
			*(*int32)(unsafe.Pointer(c + 24)) = int32(_Kl)
			envc = int32(1)
			break
		}
		goto _1
	_1:
		i += 16
		c += 48
	}
	return int32(int64(envc<<int32(12)) | (int64(int64(gp))-___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.s_gpreg1))))/4<<int32(4) | (int64(int64(fp))-___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.s_fpreg1))))/4<<int32(8))
}

func s_stkblob1(tls *libc.TLS, qbe *QBE, r _Ref, t uintptr, fn uintptr, ilp uintptr) {
	var al int32
	var il uintptr
	var sz _uint64_t
	_, _, _ = al, il, sz
	il = x_alloc(tls, qbe, uint64(24))
	al = (*_Typ)(unsafe.Pointer(t)).align - int32(2) /* specific to NAlign == 3 */
	if al < 0 {
		al = 0
	}
	sz = ((*_Typ)(unsafe.Pointer(t)).size + uint64(7)) & uint64(^libc.Int32FromInt32(7))
	(*_Insl)(unsafe.Pointer(il)).i = _Ins{
		__ccgo0: uint32(int32(_Oalloc)+al)&0x3fffffff<<0 | uint32(_Kl)&0x3<<30,
		to:      r,
		arg: [2]_Ref{
			0: x_getcon(tls, qbe, int64(int64(sz)), fn),
		},
	}
	(*_Insl)(unsafe.Pointer(il)).link = *(*uintptr)(unsafe.Pointer(ilp))
	*(*uintptr)(unsafe.Pointer(ilp)) = il
}

func s_selcall2(tls *libc.TLS, qbe *QBE, fn uintptr, i0 uintptr, i1 uintptr, ilp uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var c, ca, i uintptr
	var cty, j, k, v12, v14, v3, v8 int32
	var off, stk _uint64_t
	var r1, r2, v1, v2, v6, v7 _Ref
	var _ /* cr at bp+0 */ _Class2
	var _ /* r at bp+48 */ _Ref
	var _ /* tmp at bp+56 */ [2]_Ref
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c, ca, cty, i, j, k, off, r1, r2, stk, v1, v12, v14, v2, v3, v6, v7, v8
	ca = x_alloc(tls, qbe, uint64((int64(int64(i1))-int64(int64(i0)))/16)*uint64(48))
	(*(*_Class2)(unsafe.Pointer(bp))).class = 0
	v1 = *(*_Ref)(unsafe.Pointer(i1 + 8 + 1*4))
	v2 = _Ref{}
	v3 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)))
	goto _4
_4:
	if !(v3 != 0) {
		s_typclass2(tls, qbe, bp, qbe.x_typ+uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i1 + 8 + 1*4 + 0))&0xfffffff8>>3)))*112, int32(1), uintptr(unsafe.Pointer(&qbe.s_gpreg1)), uintptr(unsafe.Pointer(&qbe.s_fpreg1)))
	}
	cty = s_argsclass2(tls, qbe, i0, i1, ca, int32((*(*_Class2)(unsafe.Pointer(bp))).class)&int32(_Cptr1))
	stk = uint64(0)
	i = i0
	c = ca
	for {
		if !(i < i1) {
			break
		}
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oargv) {
			goto _5
		}
		if int32((*_Class2)(unsafe.Pointer(c)).class)&int32(_Cptr1) != 0 {
			*(*_Ref)(unsafe.Pointer(i + 8)) = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
			s_stkblob1(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8)), (*_Class2)(unsafe.Pointer(c)).type1, fn, ilp)
			libc.SetBitFieldPtr32Uint32(i+0, uint32(_Oarg), 0, 0x3fffffff)
		}
		if int32((*_Class2)(unsafe.Pointer(c)).class)&int32(_Cstk11) != 0 {
			stk += uint64(8)
		}
		if int32((*_Class2)(unsafe.Pointer(c)).class)&int32(_Cstk2) != 0 {
			stk += uint64(8)
		}
		goto _5
	_5:
		i += 16
		c += 48
	}
	stk += stk & uint64(15)
	if stk != 0 {
		x_emit(tls, qbe, int32(_Osalloc), int32(_Kl), _Ref{}, x_getcon(tls, qbe, int64(-stk), fn), _Ref{})
	}
	v6 = *(*_Ref)(unsafe.Pointer(i1 + 8 + 1*4))
	v7 = _Ref{}
	v8 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v6)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v7)) + 0))&0xfffffff8>>3)))
	goto _9
_9:
	if !(v8 != 0) {
		s_stkblob1(tls, qbe, (*_Ins)(unsafe.Pointer(i1)).to, (*(*_Class2)(unsafe.Pointer(bp))).type1, fn, ilp)
		cty |= int32((*(*_Class2)(unsafe.Pointer(bp))).nfp)<<int32(2) | int32((*(*_Class2)(unsafe.Pointer(bp))).ngp)
		if int32((*(*_Class2)(unsafe.Pointer(bp))).class)&int32(_Cptr1) != 0 {
			/* spill & rega expect calls to be
			 * followed by copies from regs,
			 * so we emit a dummy
			 */
			x_emit(tls, qbe, int32(_Ocopy), int32(_Kw), _Ref{}, _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_A0)&0x1fffffff<<3,
			}, _Ref{})
		} else {
			s_sttmps1(tls, qbe, bp+56, int32((*(*_Class2)(unsafe.Pointer(bp))).nreg), bp, (*_Ins)(unsafe.Pointer(i1)).to, fn)
			j = 0
			for {
				if !(j < int32((*(*_Class2)(unsafe.Pointer(bp))).nreg)) {
					break
				}
				*(*_Ref)(unsafe.Pointer(bp + 48)) = _Ref{
					__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(*(*int32)(unsafe.Pointer(bp + 16 + uintptr(j)*4)))&0x1fffffff<<3,
				}
				x_emit(tls, qbe, int32(_Ocopy), *(*int32)(unsafe.Pointer(bp + 24 + uintptr(j)*4)), (*(*[2]_Ref)(unsafe.Pointer(bp + 56)))[j], *(*_Ref)(unsafe.Pointer(bp + 48)), _Ref{})
				goto _10
			_10:
				j++
			}
		}
	} else {
		if int32(_uint(*(*uint32)(unsafe.Pointer(i1 + 0))&0xc0000000>>30))>>libc.Int32FromInt32(1) == 0 {
			x_emit(tls, qbe, int32(_Ocopy), int32(_uint(*(*uint32)(unsafe.Pointer(i1 + 0))&0xc0000000>>30)), (*_Ins)(unsafe.Pointer(i1)).to, _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_A0)&0x1fffffff<<3,
			}, _Ref{})
			cty |= int32(1)
		} else {
			x_emit(tls, qbe, int32(_Ocopy), int32(_uint(*(*uint32)(unsafe.Pointer(i1 + 0))&0xc0000000>>30)), (*_Ins)(unsafe.Pointer(i1)).to, _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_FA0)&0x1fffffff<<3,
			}, _Ref{})
			cty |= libc.Int32FromInt32(1) << libc.Int32FromInt32(2)
		}
	}
	x_emit(tls, qbe, int32(_Ocall), 0, _Ref{}, *(*_Ref)(unsafe.Pointer(i1 + 8)), _Ref{
		__ccgo0: uint32(_RCall)&0x7<<0 | uint32(uint32(cty))&0x1fffffff<<3,
	})
	if int32((*(*_Class2)(unsafe.Pointer(bp))).class)&int32(_Cptr1) != 0 {
		/* struct return argument */
		x_emit(tls, qbe, int32(_Ocopy), int32(_Kl), _Ref{
			__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_A0)&0x1fffffff<<3,
		}, (*_Ins)(unsafe.Pointer(i1)).to, _Ref{})
	}
	/* move arguments into registers */
	i = i0
	c = ca
	for {
		if !(i < i1) {
			break
		}
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oargv) || int32((*_Class2)(unsafe.Pointer(c)).class)&int32(_Cstk11) != 0 {
			goto _11
		}
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oargc) {
			s_ldregs1(tls, qbe, c, *(*_Ref)(unsafe.Pointer(i + 8 + 1*4)), fn)
		} else {
			if int32((*_Class2)(unsafe.Pointer(c)).class)&int32(_Cfpint) != 0 {
				if *(*int32)(unsafe.Pointer(c + 24))&int32(1) != 0 {
					v12 = int32(_Kl)
				} else {
					v12 = int32(_Kw)
				}
				k = v12
				*(*_Ref)(unsafe.Pointer(bp + 48)) = x_newtmp(tls, qbe, __ccgo_ts+7306, k, fn)
				x_emit(tls, qbe, int32(_Ocopy), k, _Ref{
					__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(*(*int32)(unsafe.Pointer(c + 16)))&0x1fffffff<<3,
				}, *(*_Ref)(unsafe.Pointer(bp + 48)), _Ref{})
				*(*int32)(unsafe.Pointer(c + 16)) = int32(_uint(*(*uint32)(unsafe.Pointer(bp + 48 + 0)) & 0xfffffff8 >> 3))
			} else {
				x_emit(tls, qbe, int32(_Ocopy), *(*int32)(unsafe.Pointer(c + 24)), _Ref{
					__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(*(*int32)(unsafe.Pointer(c + 16)))&0x1fffffff<<3,
				}, *(*_Ref)(unsafe.Pointer(i + 8)), _Ref{})
			}
		}
		goto _11
	_11:
		i += 16
		c += 48
	}
	i = i0
	c = ca
	for {
		if !(i < i1) {
			break
		}
		if int32((*_Class2)(unsafe.Pointer(c)).class)&int32(_Cfpint) != 0 {
			if *(*int32)(unsafe.Pointer(c + 24))&int32(1) != 0 {
				v14 = int32(_Kl)
			} else {
				v14 = int32(_Kw)
			}
			k = v14
			x_emit(tls, qbe, int32(_Ocast), k, _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(*(*int32)(unsafe.Pointer(c + 16)))&0x1fffffff<<3,
			}, *(*_Ref)(unsafe.Pointer(i + 8)), _Ref{})
		}
		if int32((*_Class2)(unsafe.Pointer(c)).class)&int32(_Cptr1) != 0 {
			x_emit(tls, qbe, int32(_Oblit1), 0, _Ref{}, _Ref{
				__ccgo0: uint32(_RInt)&0x7<<0 | uint32((*_Typ)(unsafe.Pointer((*_Class2)(unsafe.Pointer(c)).type1)).size&libc.Uint64FromInt32(0x1fffffff))&0x1fffffff<<3,
			}, _Ref{})
			x_emit(tls, qbe, int32(_Oblit0), 0, _Ref{}, *(*_Ref)(unsafe.Pointer(i + 8 + 1*4)), *(*_Ref)(unsafe.Pointer(i + 8)))
		}
		goto _13
	_13:
		i += 16
		c += 48
	}
	if !(stk != 0) {
		return
	}
	/* populate the stack */
	off = uint64(0)
	*(*_Ref)(unsafe.Pointer(bp + 48)) = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	i = i0
	c = ca
	for {
		if !(i < i1) {
			break
		}
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oargv) || !(int32((*_Class2)(unsafe.Pointer(c)).class)&int32(_Cstk1) != 0) {
			goto _15
		}
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oarg) {
			r1 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
			x_emit(tls, qbe, int32(_Ostorew)+int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)), int32(_Kw), _Ref{}, *(*_Ref)(unsafe.Pointer(i + 8)), r1)
			if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)) == int32(_Kw) {
				/* TODO: we only need this sign
				 * extension for l temps passed
				 * as w arguments
				 * (see rv64/isel.c:fixarg)
				 */
				libc.SetBitFieldPtr32Uint32(qbe.x_curi+0, uint32(_Ostorel), 0, 0x3fffffff)
				*(*_Ref)(unsafe.Pointer(qbe.x_curi + 8)) = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
				x_emit(tls, qbe, int32(_Oextsw), int32(_Kl), *(*_Ref)(unsafe.Pointer(qbe.x_curi + 8)), *(*_Ref)(unsafe.Pointer(i + 8)), _Ref{})
			}
			x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r1, *(*_Ref)(unsafe.Pointer(bp + 48)), x_getcon(tls, qbe, int64(int64(off)), fn))
			off += uint64(8)
		}
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oargc) {
			if int32((*_Class2)(unsafe.Pointer(c)).class)&int32(_Cstk11) != 0 {
				r1 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
				r2 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
				x_emit(tls, qbe, int32(_Ostorel), 0, _Ref{}, r2, r1)
				x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r1, *(*_Ref)(unsafe.Pointer(bp + 48)), x_getcon(tls, qbe, int64(int64(off)), fn))
				x_emit(tls, qbe, int32(_Oload), int32(_Kl), r2, *(*_Ref)(unsafe.Pointer(i + 8 + 1*4)), _Ref{})
				off += uint64(8)
			}
			if int32((*_Class2)(unsafe.Pointer(c)).class)&int32(_Cstk2) != 0 {
				r1 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
				r2 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
				x_emit(tls, qbe, int32(_Ostorel), 0, _Ref{}, r2, r1)
				x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r1, *(*_Ref)(unsafe.Pointer(bp + 48)), x_getcon(tls, qbe, int64(int64(off)), fn))
				r1 = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
				x_emit(tls, qbe, int32(_Oload), int32(_Kl), r2, r1, _Ref{})
				x_emit(tls, qbe, int32(_Oadd), int32(_Kl), r1, *(*_Ref)(unsafe.Pointer(i + 8 + 1*4)), x_getcon(tls, qbe, int64(8), fn))
				off += uint64(8)
			}
		}
		goto _15
	_15:
		i += 16
		c += 48
	}
	x_emit(tls, qbe, int32(_Osalloc), int32(_Kl), *(*_Ref)(unsafe.Pointer(bp + 48)), x_getcon(tls, qbe, int64(int64(stk)), fn), _Ref{})
}

func s_selpar2(tls *libc.TLS, qbe *QBE, fn uintptr, i0 uintptr, i1 uintptr) (r1 _Params2) {
	bp := tls.Alloc(128)
	defer tls.Free(128)
	var c, ca, i, t, v8 uintptr
	var cty, j, k, nt, s, v2, v6 int32
	var r _Ref
	var _ /* cr at bp+0 */ _Class2
	var _ /* il at bp+48 */ uintptr
	var _ /* tmp at bp+56 */ [17]_Ref
	_, _, _, _, _, _, _, _, _, _, _, _, _ = c, ca, cty, i, j, k, nt, r, s, t, v2, v6, v8
	ca = x_alloc(tls, qbe, uint64((int64(int64(i1))-int64(int64(i0)))/16)*uint64(48))
	(*(*_Class2)(unsafe.Pointer(bp))).class = 0
	qbe.x_curi = uintptr(unsafe.Pointer(&qbe.x_insb)) + uintptr(_NIns)*16
	if (*_Fn)(unsafe.Pointer(fn)).retty >= 0 {
		s_typclass2(tls, qbe, bp, qbe.x_typ+uintptr((*_Fn)(unsafe.Pointer(fn)).retty)*112, int32(1), uintptr(unsafe.Pointer(&qbe.s_gpreg1)), uintptr(unsafe.Pointer(&qbe.s_fpreg1)))
		if int32((*(*_Class2)(unsafe.Pointer(bp))).class)&int32(_Cptr1) != 0 {
			(*_Fn)(unsafe.Pointer(fn)).retr = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
			x_emit(tls, qbe, int32(_Ocopy), int32(_Kl), (*_Fn)(unsafe.Pointer(fn)).retr, _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_A0)&0x1fffffff<<3,
			}, _Ref{})
		}
	}
	cty = s_argsclass2(tls, qbe, i0, i1, ca, int32((*(*_Class2)(unsafe.Pointer(bp))).class)&int32(_Cptr1))
	(*_Fn)(unsafe.Pointer(fn)).reg = x_rv64_argregs(tls, qbe, _Ref{
		__ccgo0: uint32(_RCall)&0x7<<0 | uint32(uint32(cty))&0x1fffffff<<3,
	}, uintptr(0))
	*(*uintptr)(unsafe.Pointer(bp + 48)) = uintptr(0)
	t = bp + 56
	i = i0
	c = ca
	for {
		if !(i < i1) {
			break
		}
		if int32((*_Class2)(unsafe.Pointer(c)).class)&int32(_Cfpint) != 0 {
			r = (*_Ins)(unsafe.Pointer(i)).to
			k = *(*int32)(unsafe.Pointer(c + 24))
			if k&int32(1) != 0 {
				v2 = int32(_Kl)
			} else {
				v2 = int32(_Kw)
			}
			*(*int32)(unsafe.Pointer(c + 24)) = v2
			(*_Ins)(unsafe.Pointer(i)).to = x_newtmp(tls, qbe, __ccgo_ts+7306, k, fn)
			x_emit(tls, qbe, int32(_Ocast), k, r, (*_Ins)(unsafe.Pointer(i)).to, _Ref{})
		}
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oparc) {
			if !(int32((*_Class2)(unsafe.Pointer(c)).class)&int32(_Cptr1) != 0) {
				if int32((*_Class2)(unsafe.Pointer(c)).nreg) != 0 {
					nt = int32((*_Class2)(unsafe.Pointer(c)).nreg)
					if int32((*_Class2)(unsafe.Pointer(c)).class)&int32(_Cstk2) != 0 {
						*(*int32)(unsafe.Pointer(c + 24 + 1*4)) = int32(_Kl)
						*(*int32)(unsafe.Pointer(c + 32 + 1*4)) = int32(8)
						if !(nt == int32(1)) {
							libc.X__assert_fail(tls, __ccgo_ts+12533, __ccgo_ts+12419, uint32(519), uintptr(unsafe.Pointer(&qbe.s___func__50)))
						}
						nt = int32(2)
					}
					s_sttmps1(tls, qbe, t, nt, c, (*_Ins)(unsafe.Pointer(i)).to, fn)
					s_stkblob1(tls, qbe, (*_Ins)(unsafe.Pointer(i)).to, (*_Class2)(unsafe.Pointer(c)).type1, fn, bp+48)
					t += uintptr(nt) * 4
				}
			}
		}
		goto _1
	_1:
		i += 16
		c += 48
	}
	for {
		if !(*(*uintptr)(unsafe.Pointer(bp + 48)) != 0) {
			break
		}
		x_emiti(tls, qbe, (*_Insl)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 48)))).i)
		goto _4
	_4:
		*(*uintptr)(unsafe.Pointer(bp + 48)) = (*_Insl)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp + 48)))).link
	}
	t = bp + 56
	s = int32(2) + int32(8)*int32((*_Fn)(unsafe.Pointer(fn)).vararg)
	i = i0
	c = ca
	for {
		if !(i < i1) {
			break
		}
		if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == int32(_Oparc) && !(int32((*_Class2)(unsafe.Pointer(c)).class)&int32(_Cptr1) != 0) {
			if int32((*_Class2)(unsafe.Pointer(c)).nreg) == 0 {
				(*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3)))*192))).slot = -s
				if int32((*_Class2)(unsafe.Pointer(c)).class)&int32(_Cstk2) != 0 {
					v6 = int32(2)
				} else {
					v6 = int32(1)
				}
				s += v6
				goto _5
			}
			j = 0
			for {
				if !(j < int32((*_Class2)(unsafe.Pointer(c)).nreg)) {
					break
				}
				r = _Ref{
					__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(*(*int32)(unsafe.Pointer(c + 16 + uintptr(j)*4)))&0x1fffffff<<3,
				}
				v8 = t
				t += 4
				x_emit(tls, qbe, int32(_Ocopy), *(*int32)(unsafe.Pointer(c + 24 + uintptr(j)*4)), *(*_Ref)(unsafe.Pointer(v8)), r, _Ref{})
				goto _7
			_7:
				j++
			}
			if int32((*_Class2)(unsafe.Pointer(c)).class)&int32(_Cstk2) != 0 {
				x_emit(tls, qbe, int32(_Oload), int32(_Kl), *(*_Ref)(unsafe.Pointer(t)), _Ref{
					__ccgo0: uint32(_RSlot)&0x7<<0 | uint32(-s&libc.Int32FromInt32(0x1fffffff))&0x1fffffff<<3,
				}, _Ref{})
				t += 4
				s++
			}
		} else {
			if int32((*_Class2)(unsafe.Pointer(c)).class)&int32(_Cstk11) != 0 {
				x_emit(tls, qbe, int32(_Oload), *(*int32)(unsafe.Pointer(c + 24)), (*_Ins)(unsafe.Pointer(i)).to, _Ref{
					__ccgo0: uint32(_RSlot)&0x7<<0 | uint32(-s&libc.Int32FromInt32(0x1fffffff))&0x1fffffff<<3,
				}, _Ref{})
				s++
			} else {
				x_emit(tls, qbe, int32(_Ocopy), *(*int32)(unsafe.Pointer(c + 24)), (*_Ins)(unsafe.Pointer(i)).to, _Ref{
					__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(*(*int32)(unsafe.Pointer(c + 16)))&0x1fffffff<<3,
				}, _Ref{})
			}
		}
		goto _5
	_5:
		i += 16
		c += 48
	}
	return _Params2{
		ngp: cty >> int32(4) & int32(15),
		nfp: cty >> int32(8) & int32(15),
		stk: s,
	}
}

func s_selvaarg1(tls *libc.TLS, qbe *QBE, fn uintptr, i uintptr) {
	var loc, newloc _Ref
	_, _ = loc, newloc
	loc = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	newloc = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	x_emit(tls, qbe, int32(_Ostorel), int32(_Kw), _Ref{}, newloc, *(*_Ref)(unsafe.Pointer(i + 8)))
	x_emit(tls, qbe, int32(_Oadd), int32(_Kl), newloc, loc, x_getcon(tls, qbe, int64(8), fn))
	x_emit(tls, qbe, int32(_Oload), int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)), (*_Ins)(unsafe.Pointer(i)).to, loc, _Ref{})
	x_emit(tls, qbe, int32(_Oload), int32(_Kl), loc, *(*_Ref)(unsafe.Pointer(i + 8)), _Ref{})
}

func s_selvastart1(tls *libc.TLS, qbe *QBE, fn uintptr, p _Params2, ap _Ref) {
	var rsave _Ref
	var s, v1 int32
	_, _, _ = rsave, s, v1
	rsave = x_newtmp(tls, qbe, __ccgo_ts+7306, int32(_Kl), fn)
	x_emit(tls, qbe, int32(_Ostorel), int32(_Kw), _Ref{}, rsave, ap)
	if p.stk > int32(2)+int32(8)*int32((*_Fn)(unsafe.Pointer(fn)).vararg) {
		v1 = p.stk
	} else {
		v1 = int32(2) + p.ngp
	}
	s = v1
	x_emit(tls, qbe, int32(_Oaddr), int32(_Kl), rsave, _Ref{
		__ccgo0: uint32(_RSlot)&0x7<<0 | uint32(-s&libc.Int32FromInt32(0x1fffffff))&0x1fffffff<<3,
	}, _Ref{})
}

func x_rv64_abi(tls *libc.TLS, qbe *QBE, fn uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var b, i, i0, ip, v3, v4, v6 uintptr
	var n int32
	var p _Params2
	var _ /* il at bp+0 */ uintptr
	_, _, _, _, _, _, _, _, _ = b, i, i0, ip, n, p, v3, v4, v6
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		(*_Blk)(unsafe.Pointer(b)).visit = uint32(0)
		goto _1
	_1:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	/* lower parameters */
	b = (*_Fn)(unsafe.Pointer(fn)).start
	i = (*_Blk)(unsafe.Pointer(b)).ins
	for {
		if !(i < (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
			break
		}
		if !(uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Opar) <= uint32(int32(_Opare)-int32(_Opar))) {
			break
		}
		goto _2
	_2:
		i += 16
	}
	p = s_selpar2(tls, qbe, fn, (*_Blk)(unsafe.Pointer(b)).ins, i)
	n = int32(int64((*_Blk)(unsafe.Pointer(b)).nins) - (int64(int64(i))-int64((*_Blk)(unsafe.Pointer(b)).ins))/16 + (___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.x_insb))+uintptr(_NIns)*16)-int64(int64(qbe.x_curi)))/16)
	i0 = x_alloc(tls, qbe, uint64(uint64(n))*uint64(16))
	v3 = i0
	ip = v3
	ip = x_icpy(tls, qbe, v3, qbe.x_curi, uint64((___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.x_insb))+uintptr(_NIns)*16)-int64(int64(qbe.x_curi)))/16))
	ip = x_icpy(tls, qbe, ip, i, uint64((___predefined_ptrdiff_t((*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16)-int64(int64(i)))/16))
	(*_Blk)(unsafe.Pointer(b)).nins = uint32(uint32(n))
	(*_Blk)(unsafe.Pointer(b)).ins = i0
	/* lower calls, returns, and vararg instructions */
	*(*uintptr)(unsafe.Pointer(bp)) = uintptr(0)
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for cond := true; cond; cond = b != (*_Fn)(unsafe.Pointer(fn)).start {
		v4 = (*_Blk)(unsafe.Pointer(b)).link
		b = v4
		if !(v4 != 0) {
			b = (*_Fn)(unsafe.Pointer(fn)).start
		} /* do it last */
		if (*_Blk)(unsafe.Pointer(b)).visit != 0 {
			continue
		}
		qbe.x_curi = uintptr(unsafe.Pointer(&qbe.x_insb)) + uintptr(_NIns)*16
		s_selret2(tls, qbe, b, fn)
		i = (*_Blk)(unsafe.Pointer(b)).ins + uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16
		for {
			if !(i != (*_Blk)(unsafe.Pointer(b)).ins) {
				break
			}
			i -= 16
			v6 = i
			switch int32(_uint(*(*uint32)(unsafe.Pointer(v6 + 0)) & 0x3fffffff >> 0)) {
			default:
				goto _7
			case int32(_Ocall):
				goto _8
			case int32(_Ovastart):
				goto _9
			case int32(_Ovaarg):
				goto _10
			case int32(_Oargc):
				goto _11
			case int32(_Oarg):
				goto _12
			}
			goto _13
		_7:
			x_emiti(tls, qbe, *(*_Ins)(unsafe.Pointer(i)))
			goto _13
		_8:
			i0 = i
		_16:
			if !(i0 > (*_Blk)(unsafe.Pointer(b)).ins) {
				goto _14
			}
			if !(uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i0 - libc.UintptrFromInt32(1)*16 + 0))&0x3fffffff>>0)))-uint32(_Oarg) <= uint32(int32(_Oargv)-int32(_Oarg))) {
				goto _14
			}
			goto _15
		_15:
			i0 -= 16
			goto _16
			goto _14
		_14:
			s_selcall2(tls, qbe, fn, i0, i, bp)
			i = i0
			goto _13
		_9:
			s_selvastart1(tls, qbe, fn, p, *(*_Ref)(unsafe.Pointer(i + 8)))
			goto _13
		_10:
			s_selvaarg1(tls, qbe, fn, i)
			goto _13
		_12:
		_11:
			x_die_(tls, qbe, __ccgo_ts+12419, __ccgo_ts+4061, 0)
		_13:
			goto _5
		_5:
		}
		if b == (*_Fn)(unsafe.Pointer(fn)).start {
			for {
				if !(*(*uintptr)(unsafe.Pointer(bp)) != 0) {
					break
				}
				x_emiti(tls, qbe, (*_Insl)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).i)
				goto _17
			_17:
				*(*uintptr)(unsafe.Pointer(bp)) = (*_Insl)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(bp)))).link
			}
		}
		(*_Blk)(unsafe.Pointer(b)).nins = uint32((___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.x_insb))+uintptr(_NIns)*16) - int64(int64(qbe.x_curi))) / 16)
		x_idup(tls, qbe, b+8, qbe.x_curi, uint64((*_Blk)(unsafe.Pointer(b)).nins))
	}
	if qbe.x_debug[int32('A')] != 0 {
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+7443, 0)
		x_printfn(tls, qbe, fn, libc.Xstderr)
	}
}

func s_memarg(tls *libc.TLS, qbe *QBE, r uintptr, op int32, i uintptr) (r1 int32) {
	if uint32(op)-uint32(_Oloadsb) <= uint32(int32(_Oload)-int32(_Oloadsb)) || op == int32(_Ocall) {
		return libc.BoolInt32(r == i+8)
	}
	if uint32(op)-uint32(_Ostoreb) <= uint32(int32(_Ostored)-int32(_Ostoreb)) {
		return libc.BoolInt32(r == i+8+1*4)
	}
	return 0
}

func s_immarg(tls *libc.TLS, qbe *QBE, r uintptr, op int32, i uintptr) (r1 int32) {
	return libc.BoolInt32(qbe.x_rv64_op[op].imm != 0 && r == i+8+1*4)
}

func s_fixarg3(tls *libc.TLS, qbe *QBE, r uintptr, k int32, i uintptr, fn uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var c, v13 uintptr
	var n, op, s, v11, v12, v2, v6, v8 int32
	var r1, v1, v3, v4, v5 _Ref
	var _ /* buf at bp+0 */ [32]int8
	var _ /* r0 at bp+32 */ _Ref
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c, n, op, r1, s, v1, v11, v12, v13, v2, v3, v4, v5, v6, v8
	v1 = *(*_Ref)(unsafe.Pointer(r))
	r1 = v1
	*(*_Ref)(unsafe.Pointer(bp + 32)) = v1
	if i != 0 {
		v2 = int32(_uint(*(*uint32)(unsafe.Pointer(i + 0)) & 0x3fffffff >> 0))
	} else {
		v2 = int32(_Ocopy)
	}
	op = v2
	v3 = *(*_Ref)(unsafe.Pointer(bp + 32))
	v4 = v3
	v5 = _Ref{}
	v6 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0))&0xfffffff8>>3)))
	goto _7
_7:
	if v6 != 0 {
		v8 = -int32(1)
		goto _9
	}
	v8 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0)) & 0x7 >> 0))
	goto _9
_9:
	switch v8 {
	case int32(_RCon):
		c = (*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 32 + 0))&0xfffffff8>>3)))*32
		if (*_Con)(unsafe.Pointer(c)).type1 == int32(_CAddr) && s_memarg(tls, qbe, r, op, i) != 0 {
			break
		}
		if (*_Con)(unsafe.Pointer(c)).type1 == int32(_CBits) && s_immarg(tls, qbe, r, op, i) != 0 {
			if int64(-int32(2048)) <= *(*_int64_t)(unsafe.Pointer(c + 16)) && *(*_int64_t)(unsafe.Pointer(c + 16)) < int64(2048) {
				break
			}
		}
		r1 = x_newtmp(tls, qbe, __ccgo_ts+401, k, fn)
		if k>>int32(1) == int32(1) {
			/* load floating points from memory
			 * slots, they can't be used as
			 * immediates
			 */
			if !((*_Con)(unsafe.Pointer(c)).type1 == int32(_CBits)) {
				libc.X__assert_fail(tls, __ccgo_ts+11568, __ccgo_ts+12541, uint32(43), uintptr(unsafe.Pointer(&qbe.s___func__233)))
			}
			if k&int32(1) != 0 {
				v11 = int32(8)
			} else {
				v11 = int32(4)
			}
			n = x_stashbits(tls, qbe, c+16, v11)
			v13 = fn + 36
			*(*int32)(unsafe.Pointer(v13))++
			v12 = *(*int32)(unsafe.Pointer(v13))
			x_vgrow(tls, qbe, fn+16, uint64(v12))
			c = (*_Fn)(unsafe.Pointer(fn)).con + uintptr((*_Fn)(unsafe.Pointer(fn)).ncon-int32(1))*32
			libc.Xsprintf(tls, bp, __ccgo_ts+7497, libc.VaList(bp+48, uintptr(unsafe.Pointer(&qbe.x_T))+136, n))
			*(*_Con)(unsafe.Pointer(c)) = _Con{
				type1: int32(_CAddr),
			}
			(*_Con)(unsafe.Pointer(c)).sym.id = x_intern(tls, qbe, bp)
			x_emit(tls, qbe, int32(_Oload), k, r1, _Ref{
				__ccgo0: uint32(_RCon)&0x7<<0 | uint32((int64(int64(c))-int64((*_Fn)(unsafe.Pointer(fn)).con))/32)&0x1fffffff<<3,
			}, _Ref{})
			break
		}
		x_emit(tls, qbe, int32(_Ocopy), k, r1, *(*_Ref)(unsafe.Pointer(bp + 32)), _Ref{})
	case int32(_RTmp):
		if x_isreg(tls, qbe, *(*_Ref)(unsafe.Pointer(bp + 32))) != 0 {
			break
		}
		s = (*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 32 + 0))&0xfffffff8>>3)))*192))).slot
		if s != -int32(1) {
			/* aggregate passed by value on
			 * stack, or fast local address,
			 * replace with slot if we can
			 */
			if s_memarg(tls, qbe, r, op, i) != 0 {
				r1 = _Ref{
					__ccgo0: uint32(_RSlot)&0x7<<0 | uint32(s&libc.Int32FromInt32(0x1fffffff))&0x1fffffff<<3,
				}
				break
			}
			r1 = x_newtmp(tls, qbe, __ccgo_ts+401, k, fn)
			x_emit(tls, qbe, int32(_Oaddr), k, r1, _Ref{
				__ccgo0: uint32(_RSlot)&0x7<<0 | uint32(s&libc.Int32FromInt32(0x1fffffff))&0x1fffffff<<3,
			}, _Ref{})
			break
		}
		if k == int32(_Kw) && int32((*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 32 + 0))&0xfffffff8>>3)))*192))).cls) == int32(_Kl) {
			/* TODO: this sign extension isn't needed
			 * for 32-bit arithmetic instructions
			 */
			r1 = x_newtmp(tls, qbe, __ccgo_ts+401, k, fn)
			x_emit(tls, qbe, int32(_Oextsw), int32(_Kl), r1, *(*_Ref)(unsafe.Pointer(bp + 32)), _Ref{})
		} else {
			if !(k == int32((*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 32 + 0))&0xfffffff8>>3)))*192))).cls)) {
				libc.X__assert_fail(tls, __ccgo_ts+12553, __ccgo_ts+12541, uint32(79), uintptr(unsafe.Pointer(&qbe.s___func__233)))
			}
		}
		break
	}
	*(*_Ref)(unsafe.Pointer(r)) = r1
}

func s_negate(tls *libc.TLS, qbe *QBE, pr uintptr, fn uintptr) {
	var r _Ref
	_ = r
	r = x_newtmp(tls, qbe, __ccgo_ts+401, int32(_Kw), fn)
	x_emit(tls, qbe, int32(_Oxor), int32(_Kw), *(*_Ref)(unsafe.Pointer(pr)), r, x_getcon(tls, qbe, int64(1), fn))
	*(*_Ref)(unsafe.Pointer(pr)) = r
}

func s_selcmp2(tls *libc.TLS, qbe *QBE, _i _Ins, k int32, op int32, fn uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*_Ins)(unsafe.Pointer(bp)) = _i
	var icmp uintptr
	var neg, sign, swap, v1, v2, v3 int32
	var r, r0, r1 _Ref
	_, _, _, _, _, _, _, _, _, _ = icmp, neg, r, r0, r1, sign, swap, v1, v2, v3
	switch op {
	case int32(_Cieq):
		r = x_newtmp(tls, qbe, __ccgo_ts+401, k, fn)
		x_emit(tls, qbe, int32(_Oreqz), int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xc0000000>>30)), (*(*_Ins)(unsafe.Pointer(bp))).to, r, _Ref{})
		x_emit(tls, qbe, int32(_Oxor), k, r, *(*_Ref)(unsafe.Pointer(bp + 8)), *(*_Ref)(unsafe.Pointer(bp + 8 + 1*4)))
		icmp = qbe.x_curi
		s_fixarg3(tls, qbe, icmp+8, k, icmp, fn)
		s_fixarg3(tls, qbe, icmp+8+1*4, k, icmp, fn)
		return
	case int32(_Cine):
		r = x_newtmp(tls, qbe, __ccgo_ts+401, k, fn)
		x_emit(tls, qbe, int32(_Ornez), int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xc0000000>>30)), (*(*_Ins)(unsafe.Pointer(bp))).to, r, _Ref{})
		x_emit(tls, qbe, int32(_Oxor), k, r, *(*_Ref)(unsafe.Pointer(bp + 8)), *(*_Ref)(unsafe.Pointer(bp + 8 + 1*4)))
		icmp = qbe.x_curi
		s_fixarg3(tls, qbe, icmp+8, k, icmp, fn)
		s_fixarg3(tls, qbe, icmp+8+1*4, k, icmp, fn)
		return
	case int32(_Cisge):
		sign = int32(1)
		swap = 0
		neg = libc.Int32FromInt32(1)
	case int32(_Cisgt):
		sign = int32(1)
		swap = int32(1)
		neg = libc.Int32FromInt32(0)
	case int32(_Cisle):
		sign = int32(1)
		swap = int32(1)
		neg = libc.Int32FromInt32(1)
	case int32(_Cislt):
		sign = int32(1)
		swap = 0
		neg = libc.Int32FromInt32(0)
	case int32(_Ciuge):
		sign = 0
		swap = 0
		neg = libc.Int32FromInt32(1)
	case int32(_Ciugt):
		sign = 0
		swap = int32(1)
		neg = libc.Int32FromInt32(0)
	case int32(_Ciule):
		sign = 0
		swap = int32(1)
		neg = libc.Int32FromInt32(1)
	case int32(_Ciult):
		sign = 0
		swap = 0
		neg = libc.Int32FromInt32(0)
	case int32(_NCmpI) + int32(_Cfeq):
		fallthrough
	case int32(_NCmpI) + int32(_Cfge):
		fallthrough
	case int32(_NCmpI) + int32(_Cfgt):
		fallthrough
	case int32(_NCmpI) + int32(_Cfle):
		fallthrough
	case int32(_NCmpI) + int32(_Cflt):
		swap = 0
		neg = libc.Int32FromInt32(0)
	case int32(_NCmpI) + int32(_Cfuo):
		s_negate(tls, qbe, bp+4, fn)
		/* fall through */
		fallthrough
	case int32(_NCmpI) + int32(_Cfo):
		r0 = x_newtmp(tls, qbe, __ccgo_ts+401, int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xc0000000>>30)), fn)
		r1 = x_newtmp(tls, qbe, __ccgo_ts+401, int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xc0000000>>30)), fn)
		x_emit(tls, qbe, int32(_Oand), int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xc0000000>>30)), (*(*_Ins)(unsafe.Pointer(bp))).to, r0, r1)
		if k&int32(1) != 0 {
			v1 = int32(_Oceqd)
		} else {
			v1 = int32(_Oceqs)
		}
		op = v1
		x_emit(tls, qbe, op, int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xc0000000>>30)), r0, *(*_Ref)(unsafe.Pointer(bp + 8)), *(*_Ref)(unsafe.Pointer(bp + 8)))
		icmp = qbe.x_curi
		s_fixarg3(tls, qbe, icmp+8, k, icmp, fn)
		s_fixarg3(tls, qbe, icmp+8+1*4, k, icmp, fn)
		x_emit(tls, qbe, op, int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xc0000000>>30)), r1, *(*_Ref)(unsafe.Pointer(bp + 8 + 1*4)), *(*_Ref)(unsafe.Pointer(bp + 8 + 1*4)))
		icmp = qbe.x_curi
		s_fixarg3(tls, qbe, icmp+8, k, icmp, fn)
		s_fixarg3(tls, qbe, icmp+8+1*4, k, icmp, fn)
		return
	case int32(_NCmpI) + int32(_Cfne):
		swap = 0
		neg = libc.Int32FromInt32(1)
		if k&int32(1) != 0 {
			v2 = int32(_Oceqd)
		} else {
			v2 = int32(_Oceqs)
		}
		libc.SetBitFieldPtr32Uint32(bp+0, uint32(v2), 0, 0x3fffffff)
	default:
		libc.X__assert_fail(tls, __ccgo_ts+12578, __ccgo_ts+12541, uint32(157), uintptr(unsafe.Pointer(&qbe.s___func__51)))
	}
	if op < int32(_NCmpI) {
		if sign != 0 {
			v3 = int32(_Ocsltl)
		} else {
			v3 = int32(_Ocultl)
		}
		libc.SetBitFieldPtr32Uint32(bp+0, uint32(v3), 0, 0x3fffffff)
	}
	if swap != 0 {
		r = *(*_Ref)(unsafe.Pointer(bp + 8))
		*(*_Ref)(unsafe.Pointer(bp + 8)) = *(*_Ref)(unsafe.Pointer(bp + 8 + 1*4))
		*(*_Ref)(unsafe.Pointer(bp + 8 + 1*4)) = r
	}
	if neg != 0 {
		s_negate(tls, qbe, bp+4, fn)
	}
	x_emiti(tls, qbe, *(*_Ins)(unsafe.Pointer(bp)))
	icmp = qbe.x_curi
	s_fixarg3(tls, qbe, icmp+8, k, icmp, fn)
	s_fixarg3(tls, qbe, icmp+8+1*4, k, icmp, fn)
}

func s_sel2(tls *libc.TLS, qbe *QBE, _i _Ins, fn uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	*(*_Ins)(unsafe.Pointer(bp)) = _i
	var i0 uintptr
	var _ /* cc at bp+20 */ int32
	var _ /* ck at bp+16 */ int32
	_ = i0
	if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0x3fffffff>>0)))-uint32(_Oalloc) <= uint32(int32(_Oalloc1)-int32(_Oalloc)) {
		i0 = qbe.x_curi - uintptr(1)*16
		x_salloc(tls, qbe, (*(*_Ins)(unsafe.Pointer(bp))).to, *(*_Ref)(unsafe.Pointer(bp + 8)), fn)
		s_fixarg3(tls, qbe, i0+8, int32(_Kl), i0, fn)
		return
	}
	if x_iscmp(tls, qbe, int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0x3fffffff>>0)), bp+16, bp+20) != 0 {
		s_selcmp2(tls, qbe, *(*_Ins)(unsafe.Pointer(bp)), *(*int32)(unsafe.Pointer(bp + 16)), *(*int32)(unsafe.Pointer(bp + 20)), fn)
		return
	}
	if int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0x3fffffff>>0)) != int32(_Onop) {
		x_emiti(tls, qbe, *(*_Ins)(unsafe.Pointer(bp)))
		i0 = qbe.x_curi /* fixarg() can change curi */
		s_fixarg3(tls, qbe, i0+8, x_argcls(tls, qbe, bp, 0), i0, fn)
		s_fixarg3(tls, qbe, i0+8+1*4, x_argcls(tls, qbe, bp, int32(1)), i0, fn)
	}
}

func s_seljmp2(tls *libc.TLS, qbe *QBE, b uintptr, fn uintptr) {
	/* TODO: replace cmp+jnz with beq/bne/blt[u]/bge[u] */
	if int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) == int32(_Jjnz) {
		s_fixarg3(tls, qbe, b+20+4, int32(_Kw), uintptr(0), fn)
	}
}

func x_rv64_isel(tls *libc.TLS, qbe *QBE, fn uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var al, v6, v8 int32
	var b, i, p, sb, v17, p10 uintptr
	var n _uint
	var sz _int64_t
	var v3, v4, v5 _Ref
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = al, b, i, n, p, sb, sz, v17, v3, v4, v5, v6, v8, p10
	/* assign slots to fast allocs */
	b = (*_Fn)(unsafe.Pointer(fn)).start
	/* specific to NAlign == 3 */ /* or change n=4 and sz /= 4 below */
	al = int32(_Oalloc)
	n = libc.Uint32FromInt32(4)
	for {
		if !(al <= int32(_Oalloc1)) {
			break
		}
		i = (*_Blk)(unsafe.Pointer(b)).ins
		for {
			if !(i < (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
				break
			}
			if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) == al {
				v3 = *(*_Ref)(unsafe.Pointer(i + 8))
				v4 = v3
				v5 = _Ref{}
				v6 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v4)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v5)) + 0))&0xfffffff8>>3)))
				goto _7
			_7:
				if v6 != 0 {
					v8 = -int32(1)
					goto _9
				}
				v8 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0)) & 0x7 >> 0))
				goto _9
			_9:
				if v8 != int32(_RCon) {
					break
				}
				sz = *(*_int64_t)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 8 + 0))&0xfffffff8>>3)))*32 + 16))
				if sz < 0 || sz >= int64(libc.Int32FromInt32(m___INT_MAX__)-libc.Int32FromInt32(15)) {
					x_err(tls, qbe, __ccgo_ts+378, libc.VaList(bp+32, sz))
				}
				sz = (sz + int64(int64(n)) - int64(1)) & int64(-n)
				sz /= int64(4)
				if sz > int64(int32(m___INT_MAX__)-(*_Fn)(unsafe.Pointer(fn)).slot) {
					x_die_(tls, qbe, __ccgo_ts+12541, __ccgo_ts+7728, 0)
				}
				(*(*_Tmp)(unsafe.Pointer((*_Fn)(unsafe.Pointer(fn)).tmp + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3)))*192))).slot = (*_Fn)(unsafe.Pointer(fn)).slot
				p10 = fn + 72
				*(*int32)(unsafe.Pointer(p10)) = int32(int64(*(*int32)(unsafe.Pointer(p10))) + sz)
				*(*_Ins)(unsafe.Pointer(i)) = _Ins{
					__ccgo0: uint32(_Onop) & 0x3fffffff << 0,
				}
			}
			goto _2
		_2:
			i += 16
		}
		goto _1
	_1:
		al++
		n *= uint32(2)
	}
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		qbe.x_curi = uintptr(unsafe.Pointer(&qbe.x_insb)) + uintptr(_NIns)*16
		*(*[3]uintptr)(unsafe.Pointer(bp)) = [3]uintptr{
			0: (*_Blk)(unsafe.Pointer(b)).s1,
			1: (*_Blk)(unsafe.Pointer(b)).s2,
		}
		sb = bp
		for {
			if !(*(*uintptr)(unsafe.Pointer(sb)) != 0) {
				break
			}
			p = (*_Blk)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(sb)))).phi
			for {
				if !(p != 0) {
					break
				}
				n = uint32(0)
				for {
					if !(*(*uintptr)(unsafe.Pointer((*_Phi)(unsafe.Pointer(p)).blk + uintptr(n)*8)) != b) {
						break
					}
					if !(n+uint32(1) < (*_Phi)(unsafe.Pointer(p)).narg) {
						libc.X__assert_fail(tls, __ccgo_ts+10047, __ccgo_ts+12541, uint32(241), uintptr(unsafe.Pointer(&qbe.s___func__234)))
					}
					goto _14
				_14:
					n++
				}
				s_fixarg3(tls, qbe, (*_Phi)(unsafe.Pointer(p)).arg+uintptr(n)*4, (*_Phi)(unsafe.Pointer(p)).cls, uintptr(0), fn)
				goto _13
			_13:
				p = (*_Phi)(unsafe.Pointer(p)).link
			}
			goto _12
		_12:
			sb += 8
		}
		s_seljmp2(tls, qbe, b, fn)
		i = (*_Blk)(unsafe.Pointer(b)).ins + uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16
		for {
			if !(i != (*_Blk)(unsafe.Pointer(b)).ins) {
				break
			}
			i -= 16
			v17 = i
			s_sel2(tls, qbe, *(*_Ins)(unsafe.Pointer(v17)), fn)
			goto _16
		_16:
		}
		(*_Blk)(unsafe.Pointer(b)).nins = uint32((___predefined_ptrdiff_t(uintptr(unsafe.Pointer(&qbe.x_insb))+uintptr(_NIns)*16) - int64(int64(qbe.x_curi))) / 16)
		x_idup(tls, qbe, b+8, qbe.x_curi, uint64((*_Blk)(unsafe.Pointer(b)).nins))
		goto _11
	_11:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	if qbe.x_debug[int32('I')] != 0 {
		libc.Xfprintf(tls, libc.Xstderr, __ccgo_ts+7758, 0)
		x_printfn(tls, qbe, fn, libc.Xstderr)
	}
}

func s_slot5(tls *libc.TLS, qbe *QBE, r _Ref, fn uintptr) (r1 _int64_t) {
	var s, v1 int32
	_, _ = s, v1
	v1 = int32(int64(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&r)) + 0))&0xfffffff8>>3)))<<libc.Int32FromInt32(3)) >> int32(3)
	goto _2
_2:
	s = v1
	if !(s <= (*_Fn)(unsafe.Pointer(fn)).slot) {
		libc.X__assert_fail(tls, __ccgo_ts+9073, __ccgo_ts+14071, uint32(124), uintptr(unsafe.Pointer(&qbe.s___func__119)))
	}
	if s < 0 {
		return int64(int32(8) * -s)
	} else {
		return int64(-int32(4) * ((*_Fn)(unsafe.Pointer(fn)).slot - s))
	}
	return r1
}

func s_emitaddr(tls *libc.TLS, qbe *QBE, c uintptr, f uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	if !((*_Con)(unsafe.Pointer(c)).sym.type1 == int32(_SGlo)) {
		libc.X__assert_fail(tls, __ccgo_ts+14083, __ccgo_ts+14071, uint32(134), uintptr(unsafe.Pointer(&qbe.s___func__52)))
	}
	libc.Xfputs(tls, x_str(tls, qbe, (*_Con)(unsafe.Pointer(c)).sym.id), f)
	if *(*_int64_t)(unsafe.Pointer(c + 16)) != 0 {
		libc.Xfprintf(tls, f, __ccgo_ts+11563, libc.VaList(bp+8, *(*_int64_t)(unsafe.Pointer(c + 16))))
	}
}

func s_emitf2(tls *libc.TLS, qbe *QBE, s uintptr, i uintptr, fn uintptr, f uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var c, k, v11, v13, v2, v23, v25, v4 int32
	var offset _int64_t
	var pc, v18, v3, v5 uintptr
	var v10, v20, v21, v22, v6, v8, v9 _Ref
	var _ /* r at bp+0 */ _Ref
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c, k, offset, pc, v10, v11, v13, v18, v2, v20, v21, v22, v23, v25, v3, v4, v5, v6, v8, v9
	libc.Xfputc(tls, int32('\t'), f)
	for {
		k = int32(_uint(*(*uint32)(unsafe.Pointer(i + 0)) & 0xc0000000 >> 30))
		for {
			v3 = s
			s++
			v2 = int32(*(*int8)(unsafe.Pointer(v3)))
			c = v2
			if !(v2 != int32('%')) {
				break
			}
			if !(c != 0) {
				libc.Xfputc(tls, int32('\n'), f)
				return
			} else {
				libc.Xfputc(tls, c, f)
			}
		}
		v5 = s
		s++
		v4 = int32(*(*int8)(unsafe.Pointer(v5)))
		c = v4
		switch v4 {
		default:
			x_die_(tls, qbe, __ccgo_ts+14071, __ccgo_ts+11185, 0)
			fallthrough
		case int32('?'):
			if k>>int32(1) == 0 {
				libc.Xfputs(tls, __ccgo_ts+14063, f)
			} else {
				libc.Xfputs(tls, __ccgo_ts+14066, f)
			}
		case int32('k'):
			if int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)) != int32(_Kl) {
				libc.Xfputc(tls, int32(qbe.s_clschr[int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30))]), f)
			}
		case int32('='):
			fallthrough
		case int32('0'):
			if c == int32('=') {
				v6 = (*_Ins)(unsafe.Pointer(i)).to
			} else {
				v6 = *(*_Ref)(unsafe.Pointer(i + 8))
			}
			*(*_Ref)(unsafe.Pointer(bp)) = v6
			if !(x_isreg(tls, qbe, *(*_Ref)(unsafe.Pointer(bp))) != 0) {
				libc.X__assert_fail(tls, __ccgo_ts+11208, __ccgo_ts+14071, uint32(174), uintptr(unsafe.Pointer(&qbe.s___func__235)))
			}
			libc.Xfputs(tls, qbe.s_rname2[int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3))], f)
		case int32('1'):
			*(*_Ref)(unsafe.Pointer(bp)) = *(*_Ref)(unsafe.Pointer(i + 8 + 1*4))
			v8 = *(*_Ref)(unsafe.Pointer(bp))
			v9 = v8
			v10 = _Ref{}
			v11 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0xfffffff8>>3)))
			goto _12
		_12:
			if v11 != 0 {
				v13 = -int32(1)
				goto _14
			}
			v13 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0)) & 0x7 >> 0))
			goto _14
		_14:
			switch v13 {
			default:
				x_die_(tls, qbe, __ccgo_ts+14071, __ccgo_ts+11217, 0)
				fallthrough
			case int32(_RTmp):
				if !(x_isreg(tls, qbe, *(*_Ref)(unsafe.Pointer(bp))) != 0) {
					libc.X__assert_fail(tls, __ccgo_ts+11208, __ccgo_ts+14071, uint32(183), uintptr(unsafe.Pointer(&qbe.s___func__235)))
				}
				libc.Xfputs(tls, qbe.s_rname2[int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3))], f)
			case int32(_RCon):
				pc = (*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*32
				if !((*_Con)(unsafe.Pointer(pc)).type1 == int32(_CBits)) {
					libc.X__assert_fail(tls, __ccgo_ts+11241, __ccgo_ts+14071, uint32(188), uintptr(unsafe.Pointer(&qbe.s___func__235)))
				}
				if !(*(*_int64_t)(unsafe.Pointer(pc + 16)) >= int64(-int32(2048)) && *(*_int64_t)(unsafe.Pointer(pc + 16)) < int64(2048)) {
					libc.X__assert_fail(tls, __ccgo_ts+14103, __ccgo_ts+14071, uint32(189), uintptr(unsafe.Pointer(&qbe.s___func__235)))
				}
				libc.Xfprintf(tls, f, __ccgo_ts+3325, libc.VaList(bp+16, int32(*(*_int64_t)(unsafe.Pointer(pc + 16)))))
				break
			}
		case int32('M'):
			v18 = s
			s++
			c = int32(*(*int8)(unsafe.Pointer(v18)))
			if !(c == int32('0') || c == int32('1')) {
				libc.X__assert_fail(tls, __ccgo_ts+14144, __ccgo_ts+14071, uint32(196), uintptr(unsafe.Pointer(&qbe.s___func__235)))
			}
			*(*_Ref)(unsafe.Pointer(bp)) = *(*_Ref)(unsafe.Pointer(i + 8 + uintptr(c-int32('0'))*4))
			v20 = *(*_Ref)(unsafe.Pointer(bp))
			v21 = v20
			v22 = _Ref{}
			v23 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v21)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v22)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v21)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v22)) + 0))&0xfffffff8>>3)))
			goto _24
		_24:
			if v23 != 0 {
				v25 = -int32(1)
				goto _26
			}
			v25 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v20)) + 0)) & 0x7 >> 0))
			goto _26
		_26:
			switch v25 {
			default:
				x_die_(tls, qbe, __ccgo_ts+14071, __ccgo_ts+14165, 0)
				fallthrough
			case int32(_RTmp):
				libc.Xfprintf(tls, f, __ccgo_ts+14190, libc.VaList(bp+16, qbe.s_rname2[int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3))]))
			case int32(_RCon):
				pc = (*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*32
				if !((*_Con)(unsafe.Pointer(pc)).type1 == int32(_CAddr)) {
					libc.X__assert_fail(tls, __ccgo_ts+14196, __ccgo_ts+14071, uint32(206), uintptr(unsafe.Pointer(&qbe.s___func__235)))
				}
				s_emitaddr(tls, qbe, pc, f)
				if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Ostoreb) <= uint32(int32(_Ostored)-int32(_Ostoreb)) || uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Oloadsb) <= uint32(int32(_Oload)-int32(_Oloadsb)) && int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30))>>libc.Int32FromInt32(1) == int32(1) {
					/* store (and float load)
					 * pseudo-instructions need a
					 * temporary register in which to
					 * load the address
					 */
					libc.Xfprintf(tls, f, __ccgo_ts+14214, 0)
				}
			case int32(_RSlot):
				offset = s_slot5(tls, qbe, *(*_Ref)(unsafe.Pointer(bp)), fn)
				if !(offset >= int64(-int32(2048)) && offset <= int64(2047)) {
					libc.X__assert_fail(tls, __ccgo_ts+14219, __ccgo_ts+14071, uint32(220), uintptr(unsafe.Pointer(&qbe.s___func__235)))
				}
				libc.Xfprintf(tls, f, __ccgo_ts+14253, libc.VaList(bp+16, int32(int32(offset))))
				break
			}
			break
		}
		goto _1
	_1:
	}
}

func s_loadaddr1(tls *libc.TLS, qbe *QBE, c uintptr, rn uintptr, f uintptr) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	var _ /* off at bp+0 */ [32]int8
	if (*_Con)(unsafe.Pointer(c)).sym.type1 == int32(_SThr) {
		if *(*_int64_t)(unsafe.Pointer(c + 16)) != 0 {
			libc.Xsprintf(tls, bp, __ccgo_ts+11563, libc.VaList(bp+40, *(*_int64_t)(unsafe.Pointer(c + 16))))
		} else {
			(*(*[32]int8)(unsafe.Pointer(bp)))[0] = 0
		}
		libc.Xfprintf(tls, f, __ccgo_ts+14260, libc.VaList(bp+40, rn, x_str(tls, qbe, (*_Con)(unsafe.Pointer(c)).sym.id), bp))
		libc.Xfprintf(tls, f, __ccgo_ts+14287, libc.VaList(bp+40, rn, rn, x_str(tls, qbe, (*_Con)(unsafe.Pointer(c)).sym.id), bp))
		libc.Xfprintf(tls, f, __ccgo_ts+14323, libc.VaList(bp+40, rn, rn, x_str(tls, qbe, (*_Con)(unsafe.Pointer(c)).sym.id), bp))
	} else {
		libc.Xfprintf(tls, f, __ccgo_ts+14355, libc.VaList(bp+40, rn))
		s_emitaddr(tls, qbe, c, f)
		libc.Xfputc(tls, int32('\n'), f)
	}
}

func s_loadcon1(tls *libc.TLS, qbe *QBE, c uintptr, r int32, k int32, f uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var n _int64_t
	var rn uintptr
	_, _ = n, rn
	rn = qbe.s_rname2[r]
	switch (*_Con)(unsafe.Pointer(c)).type1 {
	case int32(_CAddr):
		s_loadaddr1(tls, qbe, c, rn, f)
	case int32(_CBits):
		n = *(*_int64_t)(unsafe.Pointer(c + 16))
		if !(k&libc.Int32FromInt32(1) != 0) {
			n = int64(int32(int32(n)))
		}
		libc.Xfprintf(tls, f, __ccgo_ts+14364, libc.VaList(bp+8, rn, n))
	default:
		x_die_(tls, qbe, __ccgo_ts+14071, __ccgo_ts+7480, 0)
	}
}

func s_fixmem(tls *libc.TLS, qbe *QBE, pr uintptr, fn uintptr, f uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var c uintptr
	var s _int64_t
	var v1, v10, v2, v3, v8, v9 _Ref
	var v11, v13, v4, v6 int32
	var _ /* r at bp+0 */ _Ref
	_, _, _, _, _, _, _, _, _, _, _, _ = c, s, v1, v10, v11, v13, v2, v3, v4, v6, v8, v9
	*(*_Ref)(unsafe.Pointer(bp)) = *(*_Ref)(unsafe.Pointer(pr))
	v1 = *(*_Ref)(unsafe.Pointer(bp))
	v2 = v1
	v3 = _Ref{}
	v4 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v2)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v3)) + 0))&0xfffffff8>>3)))
	goto _5
_5:
	if v4 != 0 {
		v6 = -int32(1)
		goto _7
	}
	v6 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v1)) + 0)) & 0x7 >> 0))
	goto _7
_7:
	if v6 == int32(_RCon) {
		c = (*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(bp + 0))&0xfffffff8>>3)))*32
		if (*_Con)(unsafe.Pointer(c)).type1 == int32(_CAddr) {
			if (*_Con)(unsafe.Pointer(c)).sym.type1 == int32(_SThr) {
				s_loadcon1(tls, qbe, c, int32(_T6), int32(_Kl), f)
				*(*_Ref)(unsafe.Pointer(pr)) = _Ref{
					__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_T6)&0x1fffffff<<3,
				}
			}
		}
	}
	v8 = *(*_Ref)(unsafe.Pointer(bp))
	v9 = v8
	v10 = _Ref{}
	v11 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v9)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0xfffffff8>>3)))
	goto _12
_12:
	if v11 != 0 {
		v13 = -int32(1)
		goto _14
	}
	v13 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v8)) + 0)) & 0x7 >> 0))
	goto _14
_14:
	if v13 == int32(_RSlot) {
		s = s_slot5(tls, qbe, *(*_Ref)(unsafe.Pointer(bp)), fn)
		if s < int64(-int32(2048)) || s > int64(2047) {
			libc.Xfprintf(tls, f, __ccgo_ts+14377, libc.VaList(bp+16, s))
			libc.Xfprintf(tls, f, __ccgo_ts+14390, 0)
			*(*_Ref)(unsafe.Pointer(pr)) = _Ref{
				__ccgo0: uint32(_RTmp)&0x7<<0 | uint32(_T6)&0x1fffffff<<3,
			}
		}
	}
}

func s_emitins2(tls *libc.TLS, qbe *QBE, i uintptr, fn uintptr, f uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var con, rn uintptr
	var o, v12, v17, v19, v24, v26, v33, v35, v42, v44, v49, v51, v59 int32
	var s _int64_t
	var v10, v11, v14, v15, v16, v21, v22, v23, v30, v31, v32, v39, v40, v41, v46, v47, v48, v57, v58 _Ref
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = con, o, rn, s, v10, v11, v12, v14, v15, v16, v17, v19, v21, v22, v23, v24, v26, v30, v31, v32, v33, v35, v39, v40, v41, v42, v44, v46, v47, v48, v49, v51, v57, v58, v59
	switch int32(_uint(*(*uint32)(unsafe.Pointer(i + 0)) & 0x3fffffff >> 0)) {
	default:
		goto _1
	case int32(_Ocopy):
		goto _2
	case int32(_Onop):
		goto _3
	case int32(_Oaddr):
		goto _4
	case int32(_Ocall):
		goto _5
	case int32(_Osalloc):
		goto _6
	case int32(_Odbgloc):
		goto _7
	}
	goto _8
_1:
	if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Oloadsb) <= uint32(int32(_Oload)-int32(_Oloadsb)) {
		s_fixmem(tls, qbe, i+8, fn, f)
	} else {
		if uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)))-uint32(_Ostoreb) <= uint32(int32(_Ostored)-int32(_Ostoreb)) {
			s_fixmem(tls, qbe, i+8+1*4, fn, f)
		}
	}
Table:
	/* most instructions are just pulled out of
	 * the table omap[], some special cases are
	 * detailed below */
	o = 0
	for {
		/* this linear search should really be a binary
		 * search */
		if int32(qbe.s_omap2[o].op) == int32(_NOp) {
			x_die_(tls, qbe, __ccgo_ts+14071, __ccgo_ts+9375, libc.VaList(bp+8, qbe.x_optab[int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0))].name, int32(*(*int8)(unsafe.Pointer(__ccgo_ts + 9395 + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30))))))))
		}
		if int32(qbe.s_omap2[o].op) == int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0x3fffffff>>0)) {
			if int32(qbe.s_omap2[o].cls) == int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)) || int32(qbe.s_omap2[o].cls) == int32(_Ka) || int32(qbe.s_omap2[o].cls) == int32(_Ki) && int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30))>>libc.Int32FromInt32(1) == 0 {
				break
			}
		}
		goto _9
	_9:
		o++
	}
	s_emitf2(tls, qbe, qbe.s_omap2[o].asm, i, fn, f)
	goto _8
_2:
	v10 = (*_Ins)(unsafe.Pointer(i)).to
	v11 = *(*_Ref)(unsafe.Pointer(i + 8))
	v12 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v10)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v11)) + 0))&0xfffffff8>>3)))
	goto _13
_13:
	if v12 != 0 {
		goto _8
	}
	v14 = (*_Ins)(unsafe.Pointer(i)).to
	v15 = v14
	v16 = _Ref{}
	v17 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v15)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v16)) + 0))&0xfffffff8>>3)))
	goto _18
_18:
	if v17 != 0 {
		v19 = -int32(1)
		goto _20
	}
	v19 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v14)) + 0)) & 0x7 >> 0))
	goto _20
_20:
	if v19 == int32(_RSlot) {
		v21 = *(*_Ref)(unsafe.Pointer(i + 8))
		v22 = v21
		v23 = _Ref{}
		v24 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v22)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v23)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v22)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v23)) + 0))&0xfffffff8>>3)))
		goto _25
	_25:
		if v24 != 0 {
			v26 = -int32(1)
			goto _27
		}
		v26 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v21)) + 0)) & 0x7 >> 0))
		goto _27
	_27:
		switch v26 {
		case int32(_RSlot):
			fallthrough
		case int32(_RCon):
			x_die_(tls, qbe, __ccgo_ts+14071, __ccgo_ts+14407, 0)
		default:
			if !(x_isreg(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8))) != 0) {
				libc.X__assert_fail(tls, __ccgo_ts+14421, __ccgo_ts+14071, uint32(341), uintptr(unsafe.Pointer(&qbe.s___func__236)))
			}
			*(*_Ref)(unsafe.Pointer(i + 8 + 1*4)) = (*_Ins)(unsafe.Pointer(i)).to
			(*_Ins)(unsafe.Pointer(i)).to = _Ref{}
			switch int32(_uint(*(*uint32)(unsafe.Pointer(i + 0)) & 0xc0000000 >> 30)) {
			case int32(_Kw):
				libc.SetBitFieldPtr32Uint32(i+0, uint32(_Ostorew), 0, 0x3fffffff)
			case int32(_Kl):
				libc.SetBitFieldPtr32Uint32(i+0, uint32(_Ostorel), 0, 0x3fffffff)
			case int32(_Ks):
				libc.SetBitFieldPtr32Uint32(i+0, uint32(_Ostores), 0, 0x3fffffff)
			case int32(_Kd):
				libc.SetBitFieldPtr32Uint32(i+0, uint32(_Ostored), 0, 0x3fffffff)
				break
			}
			s_fixmem(tls, qbe, i+8+1*4, fn, f)
			goto Table
		}
		goto _8
	}
	if !(x_isreg(tls, qbe, (*_Ins)(unsafe.Pointer(i)).to) != 0) {
		libc.X__assert_fail(tls, __ccgo_ts+11640, __ccgo_ts+14071, uint32(355), uintptr(unsafe.Pointer(&qbe.s___func__236)))
	}
	v30 = *(*_Ref)(unsafe.Pointer(i + 8))
	v31 = v30
	v32 = _Ref{}
	v33 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v31)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v32)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v31)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v32)) + 0))&0xfffffff8>>3)))
	goto _34
_34:
	if v33 != 0 {
		v35 = -int32(1)
		goto _36
	}
	v35 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v30)) + 0)) & 0x7 >> 0))
	goto _36
_36:
	switch v35 {
	case int32(_RCon):
		s_loadcon1(tls, qbe, (*_Fn)(unsafe.Pointer(fn)).con+uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 8 + 0))&0xfffffff8>>3)))*32, int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3)), int32(_uint(*(*uint32)(unsafe.Pointer(i + 0))&0xc0000000>>30)), f)
	case int32(_RSlot):
		libc.SetBitFieldPtr32Uint32(i+0, uint32(_Oload), 0, 0x3fffffff)
		s_fixmem(tls, qbe, i+8, fn, f)
		goto Table
	default:
		if !(x_isreg(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8))) != 0) {
			libc.X__assert_fail(tls, __ccgo_ts+14421, __ccgo_ts+14071, uint32(365), uintptr(unsafe.Pointer(&qbe.s___func__236)))
		}
		goto Table
	}
	goto _8
_3:
	goto _8
_4:
	v39 = *(*_Ref)(unsafe.Pointer(i + 8))
	v40 = v39
	v41 = _Ref{}
	v42 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v40)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v41)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v40)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v41)) + 0))&0xfffffff8>>3)))
	goto _43
_43:
	if v42 != 0 {
		v44 = -int32(1)
		goto _45
	}
	v44 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v39)) + 0)) & 0x7 >> 0))
	goto _45
_45:
	if !(v44 == int32(_RSlot)) {
		libc.X__assert_fail(tls, __ccgo_ts+11670, __ccgo_ts+14071, uint32(372), uintptr(unsafe.Pointer(&qbe.s___func__236)))
	}
	rn = qbe.s_rname2[int32(_uint(*(*uint32)(unsafe.Pointer(i + 4 + 0))&0xfffffff8>>3))]
	s = s_slot5(tls, qbe, *(*_Ref)(unsafe.Pointer(i + 8)), fn)
	if -s < int64(2048) {
		libc.Xfprintf(tls, f, __ccgo_ts+14438, libc.VaList(bp+8, rn, s))
	} else {
		libc.Xfprintf(tls, f, __ccgo_ts+14456, libc.VaList(bp+8, rn, s, rn, rn))
	}
	goto _8
_5:
	v46 = *(*_Ref)(unsafe.Pointer(i + 8))
	v47 = v46
	v48 = _Ref{}
	v49 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v47)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v48)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v47)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v48)) + 0))&0xfffffff8>>3)))
	goto _50
_50:
	if v49 != 0 {
		v51 = -int32(1)
		goto _52
	}
	v51 = int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v46)) + 0)) & 0x7 >> 0))
	goto _52
_52:
	switch v51 {
	case int32(_RCon):
		goto _53
	case int32(_RTmp):
		goto _54
	default:
		goto _55
	}
	goto _56
_53:
	con = (*_Fn)(unsafe.Pointer(fn)).con + uintptr(int32(_uint(*(*uint32)(unsafe.Pointer(i + 8 + 0))&0xfffffff8>>3)))*32
	if (*_Con)(unsafe.Pointer(con)).type1 != int32(_CAddr) || (*_Con)(unsafe.Pointer(con)).sym.type1 != int32(_SGlo) || *(*_int64_t)(unsafe.Pointer(con + 16)) != 0 {
		goto Invalid
	}
	libc.Xfprintf(tls, f, __ccgo_ts+14485, libc.VaList(bp+8, x_str(tls, qbe, (*_Con)(unsafe.Pointer(con)).sym.id)))
	goto _56
_54:
	s_emitf2(tls, qbe, __ccgo_ts+13839, i, fn, f)
	goto _56
_55:
Invalid:
	x_die_(tls, qbe, __ccgo_ts+14071, __ccgo_ts+9655, 0)
_56:
	goto _8
_6:
	s_emitf2(tls, qbe, __ccgo_ts+11814, i, fn, f)
	v57 = (*_Ins)(unsafe.Pointer(i)).to
	v58 = _Ref{}
	v59 = libc.BoolInt32(int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v57)) + 0))&0x7>>0)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v58)) + 0))&0x7>>0)) && int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v57)) + 0))&0xfffffff8>>3)) == int32(_uint(*(*uint32)(unsafe.Pointer(uintptr(unsafe.Pointer(&v58)) + 0))&0xfffffff8>>3)))
	goto _60
_60:
	if !(v59 != 0) {
		s_emitf2(tls, qbe, __ccgo_ts+14495, i, fn, f)
	}
	goto _8
_7:
	x_emitdbgloc(tls, qbe, uint32(int32(_uint(*(*uint32)(unsafe.Pointer(i + 8 + 0))&0xfffffff8>>3))), f)
	goto _8
_8:
}

/*

  Stack-frame layout:

  +=============+
  | varargs     |
  |  save area  |
  +-------------+
  |  saved ra   |
  |  saved fp   |
  +-------------+ <- fp
  |    ...      |
  | spill slots |
  |    ...      |
  +-------------+
  |    ...      |
  |   locals    |
  |    ...      |
  +-------------+
  |   padding   |
  +-------------+
  | callee-save |
  |  registers  |
  +=============+

*/

func x_rv64_emitfn(tls *libc.TLS, qbe *QBE, fn uintptr, f uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var b, i, pr, s, v13, v15, v4 uintptr
	var frame, lbl, neg, off, r int32
	_, _, _, _, _, _, _, _, _, _, _, _ = b, frame, i, lbl, neg, off, pr, r, s, v13, v15, v4
	x_emitfnlnk(tls, qbe, fn+78, fn+160, f)
	if (*_Fn)(unsafe.Pointer(fn)).vararg != 0 {
		/* TODO: only need space for registers
		 * unused by named arguments
		 */
		libc.Xfprintf(tls, f, __ccgo_ts+14505, 0)
		r = int32(_A0)
		for {
			if !(r <= int32(_A7)) {
				break
			}
			libc.Xfprintf(tls, f, __ccgo_ts+14523, libc.VaList(bp+8, qbe.s_rname2[r], int32(8)*(r-int32(_A0))))
			goto _1
		_1:
			r++
		}
	}
	libc.Xfprintf(tls, f, __ccgo_ts+14539, 0)
	libc.Xfprintf(tls, f, __ccgo_ts+14556, 0)
	libc.Xfprintf(tls, f, __ccgo_ts+14572, 0)
	frame = (int32(16) + int32(4)*(*_Fn)(unsafe.Pointer(fn)).slot + int32(15)) & ^libc.Int32FromInt32(15)
	pr = uintptr(unsafe.Pointer(&qbe.x_rv64_rclob))
	for {
		if !(*(*int32)(unsafe.Pointer(pr)) >= 0) {
			break
		}
		if (*_Fn)(unsafe.Pointer(fn)).reg&(libc.Uint64FromInt32(1)<<*(*int32)(unsafe.Pointer(pr))) != 0 {
			frame += int32(8)
		}
		goto _2
	_2:
		pr += 4
	}
	frame = (frame + int32(15)) & ^libc.Int32FromInt32(15)
	if frame <= int32(2048) {
		libc.Xfprintf(tls, f, __ccgo_ts+14590, libc.VaList(bp+8, frame))
	} else {
		libc.Xfprintf(tls, f, __ccgo_ts+14608, libc.VaList(bp+8, frame))
	}
	pr = uintptr(unsafe.Pointer(&qbe.x_rv64_rclob))
	off = libc.Int32FromInt32(0)
	for {
		if !(*(*int32)(unsafe.Pointer(pr)) >= 0) {
			break
		}
		if (*_Fn)(unsafe.Pointer(fn)).reg&(libc.Uint64FromInt32(1)<<*(*int32)(unsafe.Pointer(pr))) != 0 {
			if *(*int32)(unsafe.Pointer(pr)) < int32(_FT0) {
				v4 = __ccgo_ts + 14636
			} else {
				v4 = __ccgo_ts + 14639
			}
			libc.Xfprintf(tls, f, __ccgo_ts+14643, libc.VaList(bp+8, v4, qbe.s_rname2[*(*int32)(unsafe.Pointer(pr))], off))
			off += int32(8)
		}
		goto _3
	_3:
		pr += 4
	}
	lbl = 0
	b = (*_Fn)(unsafe.Pointer(fn)).start
	for {
		if !(b != 0) {
			break
		}
		if lbl != 0 || (*_Blk)(unsafe.Pointer(b)).npred > uint32(1) {
			libc.Xfprintf(tls, f, __ccgo_ts+14659, libc.VaList(bp+8, uint32(uint32(qbe.s_id02))+(*_Blk)(unsafe.Pointer(b)).id))
		}
		i = (*_Blk)(unsafe.Pointer(b)).ins
		for {
			if !(i != (*_Blk)(unsafe.Pointer(b)).ins+uintptr((*_Blk)(unsafe.Pointer(b)).nins)*16) {
				break
			}
			s_emitins2(tls, qbe, i, fn, f)
			goto _6
		_6:
			i += 16
		}
		lbl = int32(1)
		switch int32((*_Blk)(unsafe.Pointer(b)).jmp.type1) {
		case int32(_Jhlt):
			goto _7
		case int32(_Jret0):
			goto _8
		case int32(_Jjmp):
			goto _9
		case int32(_Jjnz):
			goto _10
		}
		goto _11
	_7:
		libc.Xfprintf(tls, f, __ccgo_ts+14666, 0)
		goto _11
	_8:
		if (*_Fn)(unsafe.Pointer(fn)).dynalloc != 0 {
			if frame-int32(16) <= int32(2048) {
				libc.Xfprintf(tls, f, __ccgo_ts+14675, libc.VaList(bp+8, frame-int32(16)))
			} else {
				libc.Xfprintf(tls, f, __ccgo_ts+14693, libc.VaList(bp+8, frame-int32(16)))
			}
		}
		pr = uintptr(unsafe.Pointer(&qbe.x_rv64_rclob))
		off = libc.Int32FromInt32(0)
		for {
			if !(*(*int32)(unsafe.Pointer(pr)) >= 0) {
				break
			}
			if (*_Fn)(unsafe.Pointer(fn)).reg&(libc.Uint64FromInt32(1)<<*(*int32)(unsafe.Pointer(pr))) != 0 {
				if *(*int32)(unsafe.Pointer(pr)) < int32(_FT0) {
					v13 = __ccgo_ts + 4438
				} else {
					v13 = __ccgo_ts + 14721
				}
				libc.Xfprintf(tls, f, __ccgo_ts+14643, libc.VaList(bp+8, v13, qbe.s_rname2[*(*int32)(unsafe.Pointer(pr))], off))
				off += int32(8)
			}
			goto _12
		_12:
			pr += 4
		}
		libc.Xfprintf(tls, f, __ccgo_ts+14725, libc.VaList(bp+8, int32(16)+int32((*_Fn)(unsafe.Pointer(fn)).vararg)*int32(64)))
		goto _11
	_9:
	Jmp:
		if (*_Blk)(unsafe.Pointer(b)).s1 != (*_Blk)(unsafe.Pointer(b)).link {
			libc.Xfprintf(tls, f, __ccgo_ts+14775, libc.VaList(bp+8, uint32(uint32(qbe.s_id02))+(*_Blk)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b)).s1)).id))
		} else {
			lbl = 0
		}
		goto _11
	_10:
		neg = 0
		if (*_Blk)(unsafe.Pointer(b)).link == (*_Blk)(unsafe.Pointer(b)).s2 {
			s = (*_Blk)(unsafe.Pointer(b)).s1
			(*_Blk)(unsafe.Pointer(b)).s1 = (*_Blk)(unsafe.Pointer(b)).s2
			(*_Blk)(unsafe.Pointer(b)).s2 = s
			neg = int32(1)
		}
		if !(x_isreg(tls, qbe, (*_Blk)(unsafe.Pointer(b)).jmp.arg) != 0) {
			libc.X__assert_fail(tls, __ccgo_ts+14784, __ccgo_ts+14071, uint32(552), uintptr(unsafe.Pointer(&qbe.s___func__53)))
		}
		if neg != 0 {
			v15 = __ccgo_ts + 11843
		} else {
			v15 = __ccgo_ts + 11840
		}
		libc.Xfprintf(tls, f, __ccgo_ts+14802, libc.VaList(bp+8, v15, qbe.s_rname2[int32(_uint(*(*uint32)(unsafe.Pointer(b + 20 + 4 + 0))&0xfffffff8>>3))], uint32(uint32(qbe.s_id02))+(*_Blk)(unsafe.Pointer((*_Blk)(unsafe.Pointer(b)).s2)).id))
		goto Jmp
	_11:
		goto _5
	_5:
		b = (*_Blk)(unsafe.Pointer(b)).link
	}
	qbe.s_id02 = int32(uint32(qbe.s_id02) + (*_Fn)(unsafe.Pointer(fn)).nblk)
	x_elf_emitfnfin(tls, qbe, fn+78, f)
}

func __ccgo_fp(f interface{}) uintptr {
	type iface [2]uintptr
	return (*iface)(unsafe.Pointer(&f))[1]
}

var __ccgo_ts = (*reflect.StringHeader)(unsafe.Pointer(&__ccgo_ts1)).Data

var __ccgo_ts1 = "/* end data */\n\n\x00**** Function %s ****\x00\n> After parsing:\n\x00fn->rpo[0] == fn->start\x00main.c\x00/* end function %s */\n\n\x00\n\x00w\x00cannot open output '%s'\n\x00unknown target '%s'\n\x00r\x00cannot open input '%s'\n\x00%s: dying: \x00util.c\x00emalloc, out of memory\x00v->mag == VMag\x00v+1 && v->mag == VMag\x00interning table overflow\x00id>>IBits < itbl[id&IMask].nstr\x00emit, too many instructions\x000 <= c && c < NCmp\x00%s.%d\x00invalid alloc size %ld\x00isel\x00unlikely alloc argument %%%s for %%%s\x00elt < bsmax(bs)\x00a->nt == b->nt\x00[\x00 %s\x00 ]\n\x00add\x00sub\x00neg\x00div\x00rem\x00udiv\x00urem\x00mul\x00and\x00or\x00xor\x00sar\x00shr\x00shl\x00ceqw\x00cnew\x00csgew\x00csgtw\x00cslew\x00csltw\x00cugew\x00cugtw\x00culew\x00cultw\x00ceql\x00cnel\x00csgel\x00csgtl\x00cslel\x00csltl\x00cugel\x00cugtl\x00culel\x00cultl\x00ceqs\x00cges\x00cgts\x00cles\x00clts\x00cnes\x00cos\x00cuos\x00ceqd\x00cged\x00cgtd\x00cled\x00cltd\x00cned\x00cod\x00cuod\x00storeb\x00storeh\x00storew\x00storel\x00stores\x00stored\x00loadsb\x00loadub\x00loadsh\x00loaduh\x00loadsw\x00loaduw\x00load\x00extsb\x00extub\x00extsh\x00extuh\x00extsw\x00extuw\x00exts\x00truncd\x00stosi\x00stoui\x00dtosi\x00dtoui\x00swtof\x00uwtof\x00sltof\x00ultof\x00cast\x00alloc4\x00alloc8\x00alloc16\x00vaarg\x00vastart\x00copy\x00dbgloc\x00nop\x00addr\x00blit0\x00blit1\x00swap\x00sign\x00salloc\x00xidiv\x00xdiv\x00xcmp\x00xtest\x00acmp\x00acmn\x00afcmp\x00reqz\x00rnez\x00par\x00parsb\x00parub\x00parsh\x00paruh\x00parc\x00pare\x00arg\x00argsb\x00argub\x00argsh\x00arguh\x00argc\x00arge\x00argv\x00call\x00flagieq\x00flagine\x00flagisge\x00flagisgt\x00flagisle\x00flagislt\x00flagiuge\x00flagiugt\x00flagiule\x00flagiult\x00flagfeq\x00flagfge\x00flagfgt\x00flagfle\x00flagflt\x00flagfne\x00flagfo\x00flagfuo\x00loadw\x00loadl\x00loads\x00loadd\x00alloc1\x00alloc2\x00blit\x00env\x00phi\x00jmp\x00jnz\x00ret\x00hlt\x00export\x00thread\x00function\x00type\x00data\x00section\x00align\x00dbgfile\x00l\x00sh\x00uh\x00h\x00sb\x00ub\x00b\x00d\x00s\x00z\x00...\x00qbe:%s:%d: \x00lexh[h] == Txxx\x00parse.c\x00_%f\x00_%lf\x00unterminated string\x00invalid character %c (%d)\x00identifier too long\x00unknown keyword %s\x00label\x00=\x00,\x00(\x00)\x00{\x00}\x00newline\x00??\x00%s expected, got %s instead\x00undefined type :%s\x00invalid class specifier\x00too many instructions\x00no parameters allowed after '...'\x00only one '...' allowed\x00only one environment allowed\x00invalid argument\x00invalid function parameter\x00label or } expected\x00label, instruction or jump expected\x00multiple definitions of block @%s\x00invalid return value\x00invalid argument for jnz jump\x00invalid jump to the start block\x00line number too big\x00cannot use vastart in non-variadic function\x00size class must be w, l, s, or d\x00too many arguments\x00invalid instruction argument\x00, or end of line expected\x00unexpected phi instruction\x00blit size must be constant\x00invalid blit size\x00invalid instruction\x00temporary %%%s is assigned with multiple types\x00elt < bs->nt * NBit\x00all.h\x00typecheck\x00multiple entries for @%s in phi %%%s\x00invalid type for operand %%%s in phi %%%s\x00predecessors not matched in phi %%%s\x00invalid instruction type in %s\x00second\x00first\x00no %s operand expected in %s\x00missing %s operand in %s\x00invalid type for %s operand %%%s in %s\x00invalid type for jump argument %%%s in block @%s\x00block @%s is used undefined\x00function name expected\x00function body must start with {\x00empty function\x00last block misses jump\x00invalid type member specifier\x00, or } expected\x00type name and then = expected\x00alignment expected\x00type body must start with {\x00dark types need alignment\x00} expected\x00invalid union member\x00invalid token after offset in ref\x00data name, then = expected\x00expected data contents in { .. }\x00invalid size specifier %c in data\x00constant literal expected\x00only one section allowed\x00section \"name\" expected\x00only data may have thread linkage\x00only data and function have linkage\x00top-level definition expected\x00thread \x00$%s\x00%+li\x00s_%f\x00d_%lf\x00%li\x00R%d\x00%%%s\x00UNDEF\x00S%d\x00%04x\x00:%s\x00 + \x00%d * \x00%d\x00retw\x00retl\x00rets\x00retd\x00retsb\x00retub\x00retsh\x00retuh\x00retc\x00ret0\x00jfieq\x00jfine\x00jfisge\x00jfisgt\x00jfisle\x00jfislt\x00jfiuge\x00jfiugt\x00jfiule\x00jfiult\x00jffeq\x00jffge\x00jffgt\x00jffle\x00jfflt\x00jffne\x00jffo\x00jffuo\x00function $%s() {\n\x00@%s\n\x00\t\x00 =%c phi \x00p->narg\x00@%s \x00, \x00 =%c \x00optab[i->op].name\x00%s\x00 \x00\t%s\x00, :%s\x00\thlt\n\x00\tjmp @%s\n\x00\t%s \x00b->s1 && b->s2\x00@%s, @%s\n\x00}\n\x00a+1<p->narg\x00cfg.c\x00a+1<bd->npred\x00x != -1u\x00b1\x00d != b\x00b1 && b2\x00!b->phi\x00rtype(i->to) == RTmp\x00mem.c\x00slot %%%s is read but never stored to\x00\n> After slot promotion:\n\x00(i+1)->op == Oblit1\x00rtype((i+1)->arg[0]) == RInt\x00b->loop > n\x00\n> Slot coalescing:\n\x00\tkill [\x00 %%%s\x00t->ndef == 1 && t->def\x00isret(b->jmp.type)\x00u->type == UIns\x00i->op == Oargc\x00t->bid == ts->bid\x00sz >= 0\x00\tfuse (% 3db) [\x00[%d,%d)\x00{}\x00\tsums %u/%u/%u (killed/fused/total)\n\n\x00ssa.c\x00unreachable\x00rtype(p->to) == RTmp\x00phiins\x00invalid input\x00\n> Dominators:\n\x00%10s:\x00\n> After SSA construction:\n\x00ssa temporary %%%s defined more than once\x00%%%s violates ssa invariant\x00ssa temporary %%%s is used undefined in @%s\x00alias.c\x00a->type != ABot\x00ap.type == ACon || ap.type == AUnk\x00rtype(r) <= RType\x00astack(a->type)\x00a->type == ABot\x00a\x00i->op == Oblit1\x00rtype(i->arg[0]) == RInt\x00load.c\x00ld\x00rtype(*r) == RTmp\x00dom(b, il->blk)\x00i > b->ins\x00i->op == Oblit0\x00off < sz\x00sz <= 8\x00bp->loop >= il->blk->loop\x00\n> After load elimination:\n\x00KBASE(t->cls) == 0\x00copy.c\x00phisimpl\x00rtype(*pr) != RTmp || !req(cpy[pr->val], R)\x00!req(r, R)\x00rtype(i->to) <= RTmp\x00\n> Copy information:\x00\n%10s not seen!\x00\n%10s copy of \x00\n\n> After copy elimination:\n\x00fold.c\x00edge[n][0].dead\x00edge[n][1].dead\x00b->jmp.type != Jjmp || !edge[n][0].dead || flowrk == &edge[n][0]\x00\n> SCCP findings:\x00\n%10s: \x00Top\x00\n dead code: \x00%s \x00(none)\x00\n\n> After constant folding:\n\x00invalid address operand for '%s'\x00!(cls == Ks || cls == Kd) || c.flt\x00blt\x00simpl.c\x00(i-1)->op == Oblit0\x00bset\x00(int)bscount(b->in) == T.nrglob && b->in->t[0] == T.rglob\x00live.c\x00filllive\x00\n> Liveness analysis:\n\x00\t%-10sin:   \x00\t          out:  \x00\t          gen:  \x00\t          live: \x00%d %d\n\x00\n> Loop information:\n\x00\t%-10s\x00 (% 3d \x00% 3d) \x00\n> Spill costs:\n\x00\t%-10s %d\n\x00tcmp1\x00cannot spill register\x00t >= Tmp0 && \"cannot spill register\"\x00spill.c\x00reloads\x00dopm\x00spill\x00KBASE(tmp[t].cls) == 0\x00dead reg\x00t >= Tmp0 && \"dead reg\"\x00v->t[0] == (T.rglob | fn->reg)\x00v->t[0] == T.rglob\x00\n> Block information:\n\x00\t%-10s (% 5d) \x00\n> After spilling:\n\x00should have spilled\x00s != -1 && \"should have spilled\"\x00rega.c\x00invalid temporary\x00(t >= Tmp0 || t == r) && \"invalid temporary\"\x00invalid register\x00((T.gpr0 <= r && r < T.gpr0 + T.ngpr) || (T.fpr0 <= r && r < T.fpr0 + T.nfpr)) && \"invalid register\"\x00radd\x00temporary has mapping\x00!bshas(m->b, t) && \"temporary has mapping\"\x00register already allocated\x00!bshas(m->b, r) && \"register already allocated\"\x00too many mappings\x00m->n <= T.ngpr+T.nfpr && \"too many mappings\"\x00ralloctry\x00bshas(m->b, t)\x00r != -1\x00no more regs\x00t >= Tmp0 || !(BIT(t) & T.rglob)\x00rfree\x00i+1 < m->n\x00t >= Tmp0 || t == r\x00 (%s, R%d)\x00cannot have more moves than registers\x00KBASE(pm[i].cls) == KBASE(*k)\x00!npm || status[npm-1] == ToMove\x00move\x00r1 != r\x00n+1 < m->n\x00m0.n <= m->n\x00!isreg(i->to)\x00doblk\x00bshas(cur->b, rf)\x00x != 0 || t < Tmp0\x00rega\x00\n> Register mappings:\n\x00\t%-10s beg\x00\t           end\x00rtype(dst)==RSlot || rtype(dst)==RTmp\x00u+1 < p->narg\x00%s_%s\x00\n> Register allocation statistics:\n\x00\tnew moves:  %d\n\x00\tnew blocks: %d\n\x00\n> After register allocation:\n\x00.text\x00.data\x00.bss\x00.abort \"unreachable\"\x00.section .tdata,\"awT\"\x00.section .tbss,\"awT\"\x00\x00__DATA\x00__thread_data,thread_local_regular\x00$tlv$init\x00.section __DATA,__thread_vars,thread_local_variables\n\x00%s%s:\n\x00\t.quad __tlv_bootstrap\n\t.quad 0\n\t.quad %s%s%s\n\n\x00.section %s\x00,%s\x00.balign %d\n\x00.globl %s%s\n\x00%s%s%s:\n\x00\t.byte\x00\t.short\x00\t.int\x00\t.quad\x00\t.fill %ld,1,0\n\x00strings only supported for 'b' currently\x00\t.ascii %s\n\x00%s %s%s%+ld\n\x00%s %ld\n\x00size == 4 || size == 8 || size == 16\x00emit.c\x00/* floating point constants */\n\x00.section %s\n.p2align %d\n%sfp%d:\x00\n\t.int %d\x00 /* %f */\n\n\x00\n\n\x00.rodata\x00.section .note.GNU-stack,\"\",@progbits\n\x00.type %s, @function\n\x00.size %s, .-%s\n\x00__TEXT,__literal4,4byte_literals\x00__TEXT,__literal8,8byte_literals\x00.file %u %s\n\x00\t.loc %u %u\n\x00s <= 16\x00amd64/sysv.c\x00rtype(fn->retr) == RTmp\x00abi\x00sysv abi does not support variadic env calls\x00rtype(r) == RCall\x00rtype(i1->arg[1]) == RType\x00sysv abi requires alignments of 16 or less\x00\n> After ABI lowering:\n\x00amd64/isel.c\x00invalid constant\x00\"%sfp%d\"\x00k != Kw\x00unlikely argument %%%s in %s\x00utof\x00ftou\x00unknown instruction %s\x00rslot(i0->arg[0], fn) == -1\x00rslot(i0->arg[1], fn) == -1\x00b->jmp.type == Jjnz\x00rtype(r) == RTmp\x00constant or temporary expected\x00unlikely sum of $%s and $%s\x00alloc too large\x00a+1 < p->narg\x00\n> After instruction selection:\n\x00+add%k %1, %=\x00-sub%k %1, %=\x00+and%k %1, %=\x00+or%k %1, %=\x00+xor%k %1, %=\x00-sar%k %B1, %=\x00-shr%k %B1, %=\x00-shl%k %B1, %=\x00+imul%k %1, %=\x00+mulss %1, %=\x00+mulsd %1, %=\x00-div%k %1, %=\x00movq %L0, %M1\x00movl %W0, %M1\x00movw %H0, %M1\x00movb %B0, %M1\x00movss %S0, %M1\x00movsd %D0, %M1\x00mov%k %M0, %=\x00movslq %M0, %L=\x00movl %M0, %W=\x00movsw%k %M0, %=\x00movzw%k %M0, %=\x00movsb%k %M0, %=\x00movzb%k %M0, %=\x00movslq %W0, %L=\x00movl %W0, %W=\x00movsw%k %H0, %=\x00movzw%k %H0, %=\x00movsb%k %B0, %=\x00movzb%k %B0, %=\x00cvtss2sd %0, %=\x00cvtsd2ss %0, %=\x00cvttss2si%k %0, %=\x00cvttsd2si%k %0, %=\x00cvtsi2%k %W0, %=\x00cvtsi2%k %L0, %=\x00movq %D0, %L=\x00movq %L0, %D=\x00lea%k %M0, %=\x00xchg%k %0, %1\x00cqto\x00div%k %0\x00idiv%k %0\x00ucomiss %S0, %S1\x00ucomisd %D0, %D1\x00cmp%k %0, %1\x00test%k %0, %1\x00setbe %B=\n\tmovzb%k %B=, %=\x00setb %B=\n\tmovzb%k %B=, %=\x00setle %B=\n\tmovzb%k %B=, %=\x00setl %B=\n\tmovzb%k %B=, %=\x00setg %B=\n\tmovzb%k %B=, %=\x00setge %B=\n\tmovzb%k %B=, %=\x00seta %B=\n\tmovzb%k %B=, %=\x00setae %B=\n\tmovzb%k %B=, %=\x00setz %B=\n\tmovzb%k %B=, %=\x00setnz %B=\n\tmovzb%k %B=, %=\x00setnp %B=\n\tmovzb%k %B=, %=\x00setp %B=\n\tmovzb%k %B=, %=\x00rax\x00eax\x00ax\x00al\x00rcx\x00ecx\x00cx\x00cl\x00rdx\x00edx\x00dx\x00dl\x00rsi\x00esi\x00si\x00sil\x00rdi\x00edi\x00di\x00dil\x00r8\x00r8d\x00r8w\x00r8b\x00r9\x00r9d\x00r9w\x00r9b\x00r10\x00r10d\x00r10w\x00r10b\x00r11\x00r11d\x00r11w\x00r11b\x00rbx\x00ebx\x00bx\x00bl\x00r12\x00r12d\x00r12w\x00r12b\x00r13\x00r13d\x00r13w\x00r13b\x00r14\x00r14d\x00r14w\x00r14b\x00r15\x00r15d\x00r15w\x00r15b\x00rbp\x00ebp\x00bp\x00bpl\x00rsp\x00esp\x00sp\x00spl\x00s <= fn->slot\x00amd64/emit.c\x00%s%s@TLVP\x00%%fs:%s%s@tpoff\x00%s%s\x00%+ld\x00%ld\x00reg <= XMM15\x00xmm%d\x00invalid arg letter %c\x00cannot convert to 2-address\x00(!req(i->arg[1], i->to) || req(i->arg[0], i->to)) && \"cannot convert to 2-address\"\x00isreg(ref)\x00%d(%%rbp)\x00%%rip\x00, %%%s, %d\x00(%%rip)\x00(%%%s)\x00invalid format specifier %%%c\x00no match for %s(%c)\x00wlsd\x00imul%k %0, %1, %=\x00add%k %0, %=\x00mov%k %0, %=\x00neg%k %=\x00\txorp%c %sfp%d(%%rip), %%%s\n\x00xxsd\x00mov%k %=, %1\x00rtype(i.to) != RMem\x00movl %0, %=\x00movl %0>>32, 4+%=\x00mov%k %0, %1\x00mov%k %1, %=\x00isreg(i.to)\x00movq %%fs:0, %L=\x00\tleaq %s%s@tpoff\x00(%%%s), %%%s\n\x00\tcallq \x00callq *%L0\x00invalid call argument\x00subq %L0, %%rsp\x00nz\x00ge\x00g\x00le\x00ae\x00be\x00np\x00p\x00\tpushq %rbp\n\tmovq %rsp, %rbp\n\x00\tsubq $%lu, %%rsp\n\x00\tmovq %%%s, %d(%%rbp)\n\x00\tmovaps %%xmm%d, %d(%%rbp)\n\x00pushq %L0\x00%sbb%d:\n\x00\tud2\n\x00\tmovq %%rbp, %%rsp\n\tsubq $%lu, %%rsp\n\x00popq %L0\x00\tleave\n\tret\n\x00\tjmp %sbb%d\n\x00\tj%s %sbb%d\n\x00unhandled jump %d\x00alignments larger than 8 are not supported\x00nreg <= 4\x00arm64/abi.c\x00\n> After Apple pre-ABI:\n\x00arm64/isel.c\x00n+1 < p->narg\x00add %=, %0, %1\x00fadd %=, %0, %1\x00sub %=, %0, %1\x00fsub %=, %0, %1\x00neg %=, %0\x00fneg %=, %0\x00and %=, %0, %1\x00orr %=, %0, %1\x00eor %=, %0, %1\x00asr %=, %0, %1\x00lsr %=, %0, %1\x00lsl %=, %0, %1\x00mul %=, %0, %1\x00fmul %=, %0, %1\x00sdiv %=, %0, %1\x00fdiv %=, %0, %1\x00udiv %=, %0, %1\x00sdiv %?, %0, %1\n\tmsub\t%=, %?, %1, %0\x00udiv %?, %0, %1\n\tmsub\t%=, %?, %1, %0\x00mov %=, %0\x00fmov %=, %0\x00mov %?, %0\n\tmov\t%0, %1\n\tmov\t%1, %?\x00fmov %?, %0\n\tfmov\t%0, %1\n\tfmov\t%1, %?\x00strb %W0, %M1\x00strh %W0, %M1\x00str %W0, %M1\x00str %L0, %M1\x00str %S0, %M1\x00str %D0, %M1\x00ldrsb %=, %M0\x00ldrb %W=, %M0\x00ldrsh %=, %M0\x00ldrh %W=, %M0\x00ldr %=, %M0\x00ldrsw %=, %M0\x00ldr %W=, %M0\x00sxtb %=, %W0\x00uxtb %W=, %W0\x00sxth %=, %W0\x00uxth %W=, %W0\x00sxtw %L=, %W0\x00mov %W=, %W0\x00fcvt %=, %S0\x00fcvt %=, %D0\x00fmov %=, %S0\x00fmov %=, %D0\x00fmov %=, %W0\x00fmov %=, %L0\x00fcvtzs %=, %S0\x00fcvtzu %=, %S0\x00fcvtzs %=, %D0\x00fcvtzu %=, %D0\x00scvtf %=, %W0\x00ucvtf %=, %W0\x00scvtf %=, %L0\x00ucvtf %=, %L0\x00blr %L0\x00cmp %0, %1\x00cmn %0, %1\x00fcmpe %0, %1\x00cset %=, eq\x00cset %=, ne\x00cset %=, ge\x00cset %=, gt\x00cset %=, le\x00cset %=, lt\x00cset %=, cs\x00cset %=, hi\x00cset %=, ls\x00cset %=, cc\x00cset %=, mi\x00cset %=, vc\x00cset %=, vs\x00k == Kl\x00arm64/emit.c\x00invalid class\x00w%d\x00x%d\x00s%d\x00d%d\x00invalid escape\x00s31\x00d31\x00isreg(r)\x00invalid second argument\x00pc->type == CBits\x00#%u, lsl #12\x00#%u\x00c == '0' || c == '1' || c == '='\x00todo (arm emit): unhandled ref\x00[%s]\x00[x29, %lu]\x00\tadrp\tR, S@pageO\n\tadd\tR, R, S@pageoffO\n\x00\tadrp\tR, SO\n\tadd\tR, R, #:lo12:SO\n\x00\tadrp\tR, S@tlvppage\n\tldr\tR, [R, S@tlvppageoff]\n\x00\tmrs\tR, tpidr_el0\n\tadd\tR, R, #:tprel_hi12:SO, lsl #12\n\tadd\tR, R, #:tprel_lo12_nc:SO\n\x00+%li\x00c->type == CBits\x00\tmov\t%s, #%li\n\x00\tmov\t%s, #%d\n\x00\tmovk\t%s, #0x%x, lsl #%d\n\x00isreg(i->to)\x00i->to.val != R18\x00rtype(i->arg[0]) == RSlot\x00\tadd\t%s, x29, #%lu\n\x00\tmov\t%s, #%lu\n\tadd\t%s, x29, %s\n\x00\tmov\t%s, #%lu\n\tmovk\t%s, #%lu, lsl #16\n\tadd\t%s, x29, %s\n\x00\tbl\t%s%s\n\x00sub sp, sp, %0\x00mov %=, sp\x00eq\x00ne\x00gt\x00lt\x00cs\x00hi\x00ls\x00cc\x00mi\x00vc\x00vs\x00\tstr\tq%d, [sp, -16]!\n\x00\tstp\tx%d, x%d, [sp, -16]!\n\x00\tstp\tx29, x30, [sp, -%lu]!\n\x00\tsub\tsp, sp, #%lu\n\tstp\tx29, x30, [sp, -16]!\n\x00\tmov\tx16, #%lu\n\tsub\tsp, sp, x16\n\tstp\tx29, x30, [sp, -16]!\n\x00\tmov\tx16, #%lu\n\tmovk\tx16, #%lu, lsl #16\n\tsub\tsp, sp, x16\n\tstp\tx29, x30, [sp, -16]!\n\x00\tmov\tx29, sp\n\x00%s%d:\n\x00\tbrk\t#1000\n\x00\tmov sp, x29\n\x00\tldp\tx29, x30, [sp], %lu\n\x00\tldp\tx29, x30, [sp], 16\n\tadd\tsp, sp, #%lu\n\x00\tldp\tx29, x30, [sp], 16\n\tmov\tx16, #%lu\n\tadd\tsp, sp, x16\n\x00\tldp\tx29, x30, [sp], 16\n\tmov\tx16, #%lu\n\tmovk\tx16, #%lu, lsl #16\n\tadd\tsp, sp, x16\n\x00\tret\n\x00\tb\t%s%d\n\x00\tb%s\t%s%d\n\x00rv64/abi.c\x00alignments larger than 16 are not supported\x00ntmp > 0\x00ntmp <= 2\x00c->nfp <= nfp\x00c->ngp == 2\x00c->class == 0\x00nt == 1\x00rv64/isel.c\x00k == fn->tmp[r0.val].cls\x000 && \"unknown comparison\"\x00add%k %=, %0, %1\x00fadd.%k %=, %0, %1\x00sub%k %=, %0, %1\x00fsub.%k %=, %0, %1\x00neg%k %=, %0\x00fneg.%k %=, %0\x00div%k %=, %0, %1\x00fdiv.%k %=, %0, %1\x00rem%k %=, %0, %1\x00rem %=, %0, %1\x00divu%k %=, %0, %1\x00remu%k %=, %0, %1\x00mul%k %=, %0, %1\x00fmul.%k %=, %0, %1\x00or %=, %0, %1\x00xor %=, %0, %1\x00sra%k %=, %0, %1\x00srl%k %=, %0, %1\x00sll%k %=, %0, %1\x00slt %=, %0, %1\x00sltu %=, %0, %1\x00feq.s %=, %0, %1\x00fge.s %=, %0, %1\x00fgt.s %=, %0, %1\x00fle.s %=, %0, %1\x00flt.s %=, %0, %1\x00feq.d %=, %0, %1\x00fge.d %=, %0, %1\x00fgt.d %=, %0, %1\x00fle.d %=, %0, %1\x00flt.d %=, %0, %1\x00sb %0, %M1\x00sh %0, %M1\x00sw %0, %M1\x00sd %0, %M1\x00fsw %0, %M1\x00fsd %0, %M1\x00lb %=, %M0\x00lbu %=, %M0\x00lh %=, %M0\x00lhu %=, %M0\x00lw %=, %M0\x00lwu %=, %M0\x00ld %=, %M0\x00flw %=, %M0\x00fld %=, %M0\x00sext.b %=, %0\x00zext.b %=, %0\x00sext.h %=, %0\x00zext.h %=, %0\x00sext.w %=, %0\x00zext.w %=, %0\x00fcvt.s.d %=, %0\x00fcvt.d.s %=, %0\x00fcvt.w.s %=, %0, rtz\x00fcvt.l.s %=, %0, rtz\x00fcvt.wu.s %=, %0, rtz\x00fcvt.lu.s %=, %0, rtz\x00fcvt.w.d %=, %0, rtz\x00fcvt.l.d %=, %0, rtz\x00fcvt.wu.d %=, %0, rtz\x00fcvt.lu.d %=, %0, rtz\x00fcvt.%k.w %=, %0\x00fcvt.%k.wu %=, %0\x00fcvt.%k.l %=, %0\x00fcvt.%k.lu %=, %0\x00fmv.x.w %=, %0\x00fmv.x.d %=, %0\x00fmv.w.x %=, %0\x00fmv.d.x %=, %0\x00mv %=, %0\x00fmv.%k %=, %0\x00mv %?, %0\n\tmv %0, %1\n\tmv %1, %?\x00fmv.%k %?, %0\n\tfmv.%k %0, %1\n\tfmv.%k %1, %?\x00seqz %=, %0\x00snez %=, %0\x00jalr %0\x00t0\x00t1\x00t2\x00t3\x00t4\x00t5\x00a0\x00a1\x00a2\x00a3\x00a4\x00a5\x00a6\x00a7\x00s1\x00s2\x00s3\x00s4\x00s5\x00s6\x00s7\x00s8\x00s9\x00s10\x00s11\x00fp\x00gp\x00tp\x00ra\x00ft0\x00ft1\x00ft2\x00ft3\x00ft4\x00ft5\x00ft6\x00ft7\x00ft8\x00ft9\x00ft10\x00fa0\x00fa1\x00fa2\x00fa3\x00fa4\x00fa5\x00fa6\x00fa7\x00fs0\x00fs1\x00fs2\x00fs3\x00fs4\x00fs5\x00fs6\x00fs7\x00fs8\x00fs9\x00fs10\x00fs11\x00t6\x00ft11\x00rv64/emit.c\x00c->sym.type == SGlo\x00pc->bits.i >= -2048 && pc->bits.i < 2048\x00c == '0' || c == '1'\x00invalid address argument\x000(%s)\x00pc->type == CAddr\x00, t6\x00offset >= -2048 && offset <= 2047\x00%d(fp)\x00\tlui %s, %%tprel_hi(%s)%s\n\x00\tadd %s, %s, tp, %%tprel_add(%s)%s\n\x00\taddi %s, %s, %%tprel_lo(%s)%s\n\x00\tla %s, \x00\tli %s, %li\n\x00\tli t6, %ld\n\x00\tadd t6, fp, t6\n\x00unimplemented\x00isreg(i->arg[0])\x00\tadd %s, fp, %ld\n\x00\tli %s, %ld\n\tadd %s, fp, %s\n\x00\tcall %s\n\x00mv %=, sp\x00\tadd sp, sp, -64\n\x00\tsd %s, %d(sp)\n\x00\tsd fp, -16(sp)\n\x00\tsd ra, -8(sp)\n\x00\tadd fp, sp, -16\n\x00\tadd sp, sp, -%d\n\x00\tli t6, %d\n\tsub sp, sp, t6\n\x00sd\x00fsd\x00\t%s %s, %d(sp)\n\x00.L%d:\n\x00\tebreak\n\x00\tadd sp, fp, -%d\n\x00\tli t6, %d\n\tsub sp, fp, t6\n\x00fld\x00\tadd sp, fp, %d\n\tld ra, 8(fp)\n\tld fp, 0(fp)\n\tret\n\x00\tj .L%d\n\x00isreg(b->jmp.arg)\x00\tb%sz %s, .L%d\n\x00"

type QBE struct {
	s___func__    [5]int8
	s___func__1   [6]int8
	s___func__10  [8]int8
	s___func__11  [7]int8
	s___func__110 [4]int8
	s___func__111 [5]int8
	s___func__112 [10]int8
	s___func__113 [6]int8
	s___func__114 [6]int8
	s___func__115 [5]int8
	s___func__116 [5]int8
	s___func__117 [8]int8
	s___func__118 [7]int8
	s___func__119 [5]int8
	s___func__12  [8]int8
	s___func__13  [8]int8
	s___func__14  [8]int8
	s___func__15  [8]int8
	s___func__16  [7]int8
	s___func__17  [6]int8
	s___func__18  [8]int8
	s___func__19  [5]int8
	s___func__2   [6]int8
	s___func__20  [9]int8
	s___func__21  [8]int8
	s___func__210 [5]int8
	s___func__211 [5]int8
	s___func__212 [5]int8
	s___func__213 [7]int8
	s___func__214 [19]int8
	s___func__215 [19]int8
	s___func__216 [8]int8
	s___func__217 [7]int8
	s___func__218 [4]int8
	s___func__219 [7]int8
	s___func__22  [8]int8
	s___func__220 [7]int8
	s___func__221 [11]int8
	s___func__222 [6]int8
	s___func__223 [8]int8
	s___func__224 [7]int8
	s___func__225 [14]int8
	s___func__226 [14]int8
	s___func__227 [11]int8
	s___func__228 [6]int8
	s___func__229 [8]int8
	s___func__23  [9]int8
	s___func__230 [13]int8
	s___func__231 [13]int8
	s___func__232 [7]int8
	s___func__233 [7]int8
	s___func__234 [10]int8
	s___func__235 [6]int8
	s___func__236 [8]int8
	s___func__24  [6]int8
	s___func__25  [4]int8
	s___func__26  [6]int8
	s___func__27  [5]int8
	s___func__28  [7]int8
	s___func__29  [6]int8
	s___func__3   [4]int8
	s___func__30  [9]int8
	s___func__31  [9]int8
	s___func__310 [6]int8
	s___func__311 [5]int8
	s___func__32  [10]int8
	s___func__33  [4]int8
	s___func__34  [7]int8
	s___func__35  [9]int8
	s___func__36  [5]int8
	s___func__37  [6]int8
	s___func__38  [5]int8
	s___func__39  [6]int8
	s___func__4   [7]int8
	s___func__40  [10]int8
	s___func__41  [9]int8
	s___func__42  [7]int8
	s___func__43  [7]int8
	s___func__44  [7]int8
	s___func__45  [7]int8
	s___func__46  [6]int8
	s___func__47  [8]int8
	s___func__48  [7]int8
	s___func__49  [10]int8
	s___func__5   [6]int8
	s___func__50  [7]int8
	s___func__51  [7]int8
	s___func__52  [9]int8
	s___func__53  [12]int8
	s___func__6   [6]int8
	s___func__7   [6]int8
	s___func__8   [7]int8
	s___func__9   [8]int8
	s_add         [10][10]int8
	s_blink       uintptr
	s_blkh        [8192]uintptr
	s_buf         [6]int8
	s_buf1        [4]int8
	s_clschr      [4]int8
	s_clstoa      [4][3]int8
	s_cmptab      [18][2]int32
	s_ctoa        [18]uintptr
	s_ctoa1       [18]uintptr
	s_curb        uintptr
	s_curf        uintptr
	s_curf1       uintptr
	s_curfile     _uint
	s_dbg         int32
	s_done        int32
	s_dtoa        [6]uintptr
	s_edge        uintptr
	s_extcpy      [7]_bits
	s_file        uintptr
	s_flowrk      uintptr
	s_fpreg       [12]int32
	s_fpreg1      [10]int32
	s_fst         uintptr
	s_gpreg       [12]int32
	s_gpreg1      [10]int32
	s_id0         int32
	s_id01        int32
	s_id02        int32
	s_ilog        uintptr
	s_inf         uintptr
	s_inpath      uintptr
	s_inum        _uint
	s_itbl        [4096]_Bucket
	s_jtoa        [32]uintptr
	s_ktoc        [5]int8
	s_kwmap       [139]uintptr
	s_lexh        [512]_uchar
	s_lnum        int32
	s_locs        int32
	s_loop        int32
	s_mask1       [2][1]_BSet
	s_maxt        int32
	s_mem         uintptr
	s_n           int32
	s_namel       uintptr
	s_nblk        int32
	s_negmask     [4]uintptr
	s_nfile       _uint
	s_nlog        _uint
	s_npm         int32
	s_nptr        int32
	s_ntmp        int32
	s_ntyp        _uint
	s_nuse        _uint
	s_omap        [69]struct {
		op  int16
		cls int16
		asm uintptr
	}
	s_omap1 [80]struct {
		op  int16
		cls int16
		asm uintptr
	}
	s_omap2 [81]struct {
		op  int16
		cls int16
		asm uintptr
	}
	s_outf  uintptr
	s_plink uintptr
	s_pm    [64]struct {
		src _Ref
		dst _Ref
		cls int32
	}
	s_pool   uintptr
	s_ptr    [256]uintptr
	s_rcls   int32
	s_regu   _bits
	s_retreg [2][2]int32
	s_rname  [17][4]uintptr
	s_rname2 [64]uintptr
	s_sec    [2][3]uintptr
	s_sec1   [3]uintptr
	s_sec2   [3]uintptr
	s_slot4  int32
	s_slot8  int32
	s_st     [4]int32
	s_stash  uintptr
	s_stblk  _uint
	s_stmov  _uint
	s_store3 [4]int32
	s_tarr   uintptr
	s_thead  int32
	s_tlist  [6]uintptr
	s_tmp    uintptr
	s_tmp1   uintptr
	s_tmph   [16384]int32
	s_tok    [80]int8
	s_tokval struct {
		chr  int8
		fltd float64
		flts float32
		num  _int64_t
		str  uintptr
	}
	s_ttoa             [139]uintptr
	s_usewrk           uintptr
	s_val              uintptr
	s_z                _Blk
	s_zero             _int64_t
	x_T                _Target
	x_T_amd64_apple    _Target
	x_T_amd64_sysv     _Target
	x_T_arm64          _Target
	x_T_arm64_apple    _Target
	x_T_rv64           _Target
	x_amd64_op         [138]_Amd64Op
	x_amd64_sysv_rclob [6]int32
	x_amd64_sysv_rsave [25]int32
	x_arm64_rclob      [19]int32
	x_arm64_rsave      [44]int32
	x_curi             uintptr
	x_debug            [91]int8
	x_insb             [1048576]_Ins
	x_optab            [138]_Op
	x_rv64_op          [138]_Rv64Op
	x_rv64_rclob       [24]int32
	x_rv64_rsave       [34]int32
	x_typ              uintptr
}

func newQBE() (qbe *QBE) {
	qbe = &QBE{}
	qbe.s___func__ = [5]int8{'f', 'u', 'n', 'c'}
	qbe.s___func__1 = [6]int8{'v', 'f', 'r', 'e', 'e'}
	qbe.s___func__10 = [8]int8{'b', 's', 'i', 'n', 't', 'e', 'r'}
	qbe.s___func__11 = [7]int8{'b', 's', 'd', 'i', 'f', 'f'}
	qbe.s___func__110 = [4]int8{'i', 'n', 's'}
	qbe.s___func__111 = [5]int8{'r', 'a', 'd', 'd'}
	qbe.s___func__112 = [10]int8{'r', 'a', 'l', 'l', 'o', 'c', 't', 'r', 'y'}
	qbe.s___func__113 = [6]int8{'r', 'f', 'r', 'e', 'e'}
	qbe.s___func__114 = [6]int8{'p', 'm', 'r', 'e', 'c'}
	qbe.s___func__115 = [5]int8{'d', 'o', 'p', 'm'}
	qbe.s___func__116 = [5]int8{'s', 'l', 'o', 't'}
	qbe.s___func__117 = [8]int8{'s', 'e', 'l', 'c', 'a', 'l', 'l'}
	qbe.s___func__118 = [7]int8{'s', 'e', 'l', 'j', 'm', 'p'}
	qbe.s___func__119 = [5]int8{'s', 'l', 'o', 't'}
	qbe.s___func__12 = [8]int8{'b', 's', 'e', 'q', 'u', 'a', 'l'}
	qbe.s___func__13 = [8]int8{'l', 'e', 'x', 'i', 'n', 'i', 't'}
	qbe.s___func__14 = [8]int8{'p', 'r', 'i', 'n', 't', 'f', 'n'}
	qbe.s___func__15 = [8]int8{'e', 'd', 'g', 'e', 'd', 'e', 'l'}
	qbe.s___func__16 = [7]int8{'r', 'p', 'o', 'r', 'e', 'c'}
	qbe.s___func__17 = [6]int8{'i', 'n', 't', 'e', 'r'}
	qbe.s___func__18 = [8]int8{'f', 'i', 'l', 'l', 'd', 'o', 'm'}
	qbe.s___func__19 = [5]int8{'s', 'd', 'o', 'm'}
	qbe.s___func__2 = [6]int8{'v', 'g', 'r', 'o', 'w'}
	qbe.s___func__20 = [9]int8{'s', 'i', 'm', 'p', 'l', 'j', 'm', 'p'}
	qbe.s___func__21 = [8]int8{'p', 'r', 'o', 'm', 'o', 't', 'e'}
	qbe.s___func__210 = [5]int8{'c', 'o', 'p', 'y'}
	qbe.s___func__211 = [5]int8{'f', 'o', 'l', 'd'}
	qbe.s___func__212 = [5]int8{'m', 'o', 'v', 'e'}
	qbe.s___func__213 = [7]int8{'s', 'e', 'l', 'r', 'e', 't'}
	qbe.s___func__214 = [19]int8{'a', 'm', 'd', '6', '4', '_', 's', 'y', 's', 'v', '_', 'r', 'e', 't', 'r', 'e', 'g', 's'}
	qbe.s___func__215 = [19]int8{'a', 'm', 'd', '6', '4', '_', 's', 'y', 's', 'v', '_', 'a', 'r', 'g', 'r', 'e', 'g', 's'}
	qbe.s___func__216 = [8]int8{'s', 'e', 'l', 'c', 'a', 'l', 'l'}
	qbe.s___func__217 = [7]int8{'s', 'e', 'l', 'c', 'm', 'p'}
	qbe.s___func__218 = [4]int8{'s', 'e', 'l'}
	qbe.s___func__219 = [7]int8{'s', 'e', 'l', 'j', 'm', 'p'}
	qbe.s___func__22 = [8]int8{'f', 'i', 'l', 'l', 'u', 's', 'e'}
	qbe.s___func__220 = [7]int8{'a', 'm', 'a', 't', 'c', 'h'}
	qbe.s___func__221 = [11]int8{'a', 'm', 'd', '6', '4', '_', 'i', 's', 'e', 'l'}
	qbe.s___func__222 = [6]int8{'e', 'm', 'i', 't', 'f'}
	qbe.s___func__223 = [8]int8{'e', 'm', 'i', 't', 'i', 'n', 's'}
	qbe.s___func__224 = [7]int8{'s', 'e', 'l', 'r', 'e', 't'}
	qbe.s___func__225 = [14]int8{'a', 'r', 'm', '6', '4', '_', 'r', 'e', 't', 'r', 'e', 'g', 's'}
	qbe.s___func__226 = [14]int8{'a', 'r', 'm', '6', '4', '_', 'a', 'r', 'g', 'r', 'e', 'g', 's'}
	qbe.s___func__227 = [11]int8{'a', 'r', 'm', '6', '4', '_', 'i', 's', 'e', 'l'}
	qbe.s___func__228 = [6]int8{'e', 'm', 'i', 't', 'f'}
	qbe.s___func__229 = [8]int8{'e', 'm', 'i', 't', 'i', 'n', 's'}
	qbe.s___func__23 = [9]int8{'g', 'e', 't', 'a', 'l', 'i', 'a', 's'}
	qbe.s___func__230 = [13]int8{'r', 'v', '6', '4', '_', 'r', 'e', 't', 'r', 'e', 'g', 's'}
	qbe.s___func__231 = [13]int8{'r', 'v', '6', '4', '_', 'a', 'r', 'g', 'r', 'e', 'g', 's'}
	qbe.s___func__232 = [7]int8{'s', 'e', 'l', 'r', 'e', 't'}
	qbe.s___func__233 = [7]int8{'f', 'i', 'x', 'a', 'r', 'g'}
	qbe.s___func__234 = [10]int8{'r', 'v', '6', '4', '_', 'i', 's', 'e', 'l'}
	qbe.s___func__235 = [6]int8{'e', 'm', 'i', 't', 'f'}
	qbe.s___func__236 = [8]int8{'e', 'm', 'i', 't', 'i', 'n', 's'}
	qbe.s___func__24 = [6]int8{'a', 'l', 'i', 'a', 's'}
	qbe.s___func__25 = [4]int8{'e', 's', 'c'}
	qbe.s___func__26 = [6]int8{'s', 't', 'o', 'r', 'e'}
	qbe.s___func__27 = [5]int8{'c', 'a', 's', 't'}
	qbe.s___func__28 = [7]int8{'i', 's', 'c', 'o', 'p', 'y'}
	qbe.s___func__29 = [6]int8{'s', 'u', 'b', 's', 't'}
	qbe.s___func__3 = [4]int8{'s', 't', 'r'}
	qbe.s___func__30 = [9]int8{'v', 'i', 's', 'i', 't', 'j', 'm', 'p'}
	qbe.s___func__31 = [9]int8{'c', 'o', 'a', 'l', 'e', 's', 'c', 'e'}
	qbe.s___func__310 = [6]int8{'d', 'o', 'b', 'l', 'k'}
	qbe.s___func__311 = [5]int8{'r', 'e', 'g', 'a'}
	qbe.s___func__32 = [10]int8{'f', 'i', 'l', 'l', 'a', 'l', 'i', 'a', 's'}
	qbe.s___func__33 = [4]int8{'d', 'e', 'f'}
	qbe.s___func__34 = [7]int8{'o', 'p', 'f', 'o', 'l', 'd'}
	qbe.s___func__35 = [9]int8{'f', 'i', 'l', 'l', 'l', 'i', 'v', 'e'}
	qbe.s___func__36 = [5]int8{'s', 'l', 'o', 't'}
	qbe.s___func__37 = [6]int8{'s', 'p', 'i', 'l', 'l'}
	qbe.s___func__38 = [5]int8{'r', 'r', 'e', 'f'}
	qbe.s___func__39 = [6]int8{'p', 'm', 'g', 'e', 'n'}
	qbe.s___func__4 = [7]int8{'c', 'm', 'p', 'n', 'e', 'g'}
	qbe.s___func__40 = [10]int8{'s', 't', 'a', 's', 'h', 'b', 'i', 't', 's'}
	qbe.s___func__41 = [9]int8{'c', 'l', 'a', 's', 's', 'i', 'f', 'y'}
	qbe.s___func__42 = [7]int8{'c', 'h', 'p', 'r', 'e', 'd'}
	qbe.s___func__43 = [7]int8{'r', 'e', 'g', 't', 'o', 'a'}
	qbe.s___func__44 = [7]int8{'s', 't', 't', 'm', 'p', 's'}
	qbe.s___func__45 = [7]int8{'c', 'h', 'p', 'r', 'e', 'd'}
	qbe.s___func__46 = [6]int8{'r', 'n', 'a', 'm', 'e'}
	qbe.s___func__47 = [8]int8{'l', 'o', 'a', 'd', 'c', 'o', 'n'}
	qbe.s___func__48 = [7]int8{'s', 't', 't', 'm', 'p', 's'}
	qbe.s___func__49 = [10]int8{'a', 'r', 'g', 's', 'c', 'l', 'a', 's', 's'}
	qbe.s___func__5 = [6]int8{'c', 'm', 'p', 'o', 'p'}
	qbe.s___func__50 = [7]int8{'s', 'e', 'l', 'p', 'a', 'r'}
	qbe.s___func__51 = [7]int8{'s', 'e', 'l', 'c', 'm', 'p'}
	qbe.s___func__52 = [9]int8{'e', 'm', 'i', 't', 'a', 'd', 'd', 'r'}
	qbe.s___func__53 = [12]int8{'r', 'v', '6', '4', '_', 'e', 'm', 'i', 't', 'f', 'n'}
	qbe.s___func__6 = [6]int8{'b', 's', 's', 'e', 't'}
	qbe.s___func__7 = [6]int8{'b', 's', 'c', 'l', 'r'}
	qbe.s___func__8 = [7]int8{'b', 's', 'c', 'o', 'p', 'y'}
	qbe.s___func__9 = [8]int8{'b', 's', 'u', 'n', 'i', 'o', 'n'}
	qbe.s_add = [10][10]int8{
		0: {
			0: int8(5),
			2: int8(4),
			3: int8(5),
			6: int8(7),
		},
		2: {
			0: int8(4),
			3: int8(6),
			4: int8(4),
			5: int8(7),
			6: int8(6),
			7: int8(7),
		},
		3: {
			0: int8(5),
			2: int8(6),
			4: int8(7),
		},
		4: {
			2: int8(4),
			3: int8(7),
		},
		5: {
			2: int8(7),
		},
		6: {
			0: int8(7),
			2: int8(6),
		},
		7: {
			2: int8(7),
		},
	}
	qbe.s_clschr = [4]int8{
		0: int8('w'),
		1: int8('l'),
		2: int8('s'),
		3: int8('d'),
	}
	qbe.s_clstoa = [4][3]int8{
		0: {'l'},
		1: {'q'},
		2: {'s', 's'},
		3: {'s', 'd'},
	}
	qbe.s_cmptab = [18][2]int32{
		0: {
			0: int32(_Cine),
		},
		1: {
			1: int32(_Cine),
		},
		2: {
			0: int32(_Cislt),
			1: int32(_Cisle),
		},
		3: {
			0: int32(_Cisle),
			1: int32(_Cislt),
		},
		4: {
			0: int32(_Cisgt),
			1: int32(_Cisge),
		},
		5: {
			0: int32(_Cisge),
			1: int32(_Cisgt),
		},
		6: {
			0: int32(_Ciult),
			1: int32(_Ciule),
		},
		7: {
			0: int32(_Ciule),
			1: int32(_Ciult),
		},
		8: {
			0: int32(_Ciugt),
			1: int32(_Ciuge),
		},
		9: {
			0: int32(_Ciuge),
			1: int32(_Ciugt),
		},
		10: {
			0: int32(_NCmpI) + int32(_Cfne),
			1: int32(_NCmpI) + int32(_Cfeq),
		},
		11: {
			0: int32(_NCmpI) + int32(_Cflt),
			1: int32(_NCmpI) + int32(_Cfle),
		},
		12: {
			0: int32(_NCmpI) + int32(_Cfle),
			1: int32(_NCmpI) + int32(_Cflt),
		},
		13: {
			0: int32(_NCmpI) + int32(_Cfgt),
			1: int32(_NCmpI) + int32(_Cfge),
		},
		14: {
			0: int32(_NCmpI) + int32(_Cfge),
			1: int32(_NCmpI) + int32(_Cfgt),
		},
		15: {
			0: int32(_NCmpI) + int32(_Cfeq),
			1: int32(_NCmpI) + int32(_Cfne),
		},
		16: {
			0: int32(_NCmpI) + int32(_Cfuo),
			1: int32(_NCmpI) + int32(_Cfo),
		},
		17: {
			0: int32(_NCmpI) + int32(_Cfo),
			1: int32(_NCmpI) + int32(_Cfuo),
		},
	}
	qbe.s_ctoa = [18]uintptr{
		0:  __ccgo_ts + 1441,
		1:  __ccgo_ts + 9693,
		2:  __ccgo_ts + 9696,
		3:  __ccgo_ts + 9699,
		4:  __ccgo_ts + 9701,
		5:  __ccgo_ts + 1419,
		6:  __ccgo_ts + 9704,
		7:  __ccgo_ts + 4388,
		8:  __ccgo_ts + 9707,
		9:  __ccgo_ts + 1435,
		10: __ccgo_ts + 1441,
		11: __ccgo_ts + 9704,
		12: __ccgo_ts + 4388,
		13: __ccgo_ts + 9707,
		14: __ccgo_ts + 1435,
		15: __ccgo_ts + 9693,
		16: __ccgo_ts + 9710,
		17: __ccgo_ts + 9713,
	}
	qbe.s_ctoa1 = [18]uintptr{
		0:  __ccgo_ts + 11840,
		1:  __ccgo_ts + 11843,
		2:  __ccgo_ts + 9696,
		3:  __ccgo_ts + 11846,
		4:  __ccgo_ts + 9701,
		5:  __ccgo_ts + 11849,
		6:  __ccgo_ts + 11852,
		7:  __ccgo_ts + 11855,
		8:  __ccgo_ts + 11858,
		9:  __ccgo_ts + 11861,
		10: __ccgo_ts + 11840,
		11: __ccgo_ts + 9696,
		12: __ccgo_ts + 11846,
		13: __ccgo_ts + 11858,
		14: __ccgo_ts + 11864,
		15: __ccgo_ts + 11843,
		16: __ccgo_ts + 11867,
		17: __ccgo_ts + 11870,
	}
	qbe.s_dtoa = [6]uintptr{
		2: __ccgo_ts + 6834,
		3: __ccgo_ts + 6841,
		4: __ccgo_ts + 6849,
		5: __ccgo_ts + 6855,
	}
	qbe.s_extcpy = [7]_bits{
		1: libc.Uint64FromInt32(1)<<int32(_Wsb) | libc.Uint64FromInt32(1)<<int32(_Wsh) | libc.Uint64FromInt32(1)<<int32(_Wsw),
		2: libc.Uint64FromInt32(1)<<int32(_Wub) | libc.Uint64FromInt32(1)<<int32(_Wuh) | libc.Uint64FromInt32(1)<<int32(_Wuw),
		3: libc.Uint64FromInt32(1)<<int32(_Wsh) | libc.Uint64FromInt32(1)<<int32(_Wsw),
		4: libc.Uint64FromInt32(1)<<int32(_Wuh) | libc.Uint64FromInt32(1)<<int32(_Wuw),
		5: libc.Uint64FromInt32(1) << int32(_Wsw),
		6: libc.Uint64FromInt32(1) << int32(_Wuw),
	}
	qbe.s_fpreg = [12]int32{
		0: int32(_V0),
		1: int32(_V1),
		2: int32(_V2),
		3: int32(_V3),
		4: int32(_V4),
		5: int32(_V5),
		6: int32(_V6),
		7: int32(_V7),
	}
	qbe.s_fpreg1 = [10]int32{
		0: int32(_FA0),
		1: int32(_FA1),
		2: int32(_FA2),
		3: int32(_FA3),
		4: int32(_FA4),
		5: int32(_FA5),
		6: int32(_FA6),
		7: int32(_FA7),
	}
	qbe.s_gpreg = [12]int32{
		0: int32(_R0),
		1: int32(_R1),
		2: int32(_R2),
		3: int32(_R3),
		4: int32(_R4),
		5: int32(_R5),
		6: int32(_R6),
		7: int32(_R7),
	}
	qbe.s_gpreg1 = [10]int32{
		0: int32(_A0),
		1: int32(_A1),
		2: int32(_A2),
		3: int32(_A3),
		4: int32(_A4),
		5: int32(_A5),
		6: int32(_A6),
		7: int32(_A7),
	}
	qbe.s_jtoa = [32]uintptr{
		1:  __ccgo_ts + 3328,
		2:  __ccgo_ts + 3333,
		3:  __ccgo_ts + 3338,
		4:  __ccgo_ts + 3343,
		5:  __ccgo_ts + 3348,
		6:  __ccgo_ts + 3354,
		7:  __ccgo_ts + 3360,
		8:  __ccgo_ts + 3366,
		9:  __ccgo_ts + 3372,
		10: __ccgo_ts + 3377,
		11: __ccgo_ts + 1348,
		12: __ccgo_ts + 1352,
		13: __ccgo_ts + 3382,
		14: __ccgo_ts + 3388,
		15: __ccgo_ts + 3394,
		16: __ccgo_ts + 3401,
		17: __ccgo_ts + 3408,
		18: __ccgo_ts + 3415,
		19: __ccgo_ts + 3422,
		20: __ccgo_ts + 3429,
		21: __ccgo_ts + 3436,
		22: __ccgo_ts + 3443,
		23: __ccgo_ts + 3450,
		24: __ccgo_ts + 3456,
		25: __ccgo_ts + 3462,
		26: __ccgo_ts + 3468,
		27: __ccgo_ts + 3474,
		28: __ccgo_ts + 3480,
		29: __ccgo_ts + 3486,
		30: __ccgo_ts + 3491,
		31: __ccgo_ts + 1360,
	}
	qbe.s_ktoc = [5]int8{'w', 'l', 's', 'd'}
	qbe.s_kwmap = [139]uintptr{
		88:  __ccgo_ts + 1297,
		89:  __ccgo_ts + 1303,
		90:  __ccgo_ts + 1309,
		91:  __ccgo_ts + 1315,
		92:  __ccgo_ts + 1321,
		93:  __ccgo_ts + 1328,
		94:  __ccgo_ts + 1335,
		95:  __ccgo_ts + 1141,
		96:  __ccgo_ts + 1340,
		97:  __ccgo_ts + 1344,
		98:  __ccgo_ts + 1348,
		99:  __ccgo_ts + 1352,
		100: __ccgo_ts + 1356,
		101: __ccgo_ts + 1360,
		102: __ccgo_ts + 1364,
		103: __ccgo_ts + 1371,
		104: __ccgo_ts + 1378,
		105: __ccgo_ts + 1387,
		106: __ccgo_ts + 1392,
		107: __ccgo_ts + 1397,
		108: __ccgo_ts + 1405,
		109: __ccgo_ts + 1411,
		110: __ccgo_ts + 1419,
		111: __ccgo_ts + 115,
		112: __ccgo_ts + 1421,
		113: __ccgo_ts + 1424,
		114: __ccgo_ts + 1427,
		115: __ccgo_ts + 1429,
		116: __ccgo_ts + 1432,
		117: __ccgo_ts + 1435,
		118: __ccgo_ts + 1437,
		119: __ccgo_ts + 1439,
		120: __ccgo_ts + 1441,
		137: __ccgo_ts + 1443,
	}
	qbe.s_negmask = [4]uintptr{
		2: uintptr(unsafe.Pointer(&__ccgo_init_1)),
		3: uintptr(unsafe.Pointer(&__ccgo_init_2)),
	}
	qbe.s_nptr = int32(1)
	qbe.s_omap = [69]struct {
		op  int16
		cls int16
		asm uintptr
	}{
		0: {
			op:  int16(_Oadd),
			cls: int16(_Ka),
			asm: __ccgo_ts + 7791,
		},
		1: {
			op:  int16(_Osub),
			cls: int16(_Ka),
			asm: __ccgo_ts + 7805,
		},
		2: {
			op:  int16(_Oand),
			cls: int16(_Ki),
			asm: __ccgo_ts + 7819,
		},
		3: {
			op:  int16(_Oor),
			cls: int16(_Ki),
			asm: __ccgo_ts + 7833,
		},
		4: {
			op:  int16(_Oxor),
			cls: int16(_Ki),
			asm: __ccgo_ts + 7846,
		},
		5: {
			op:  int16(_Osar),
			cls: int16(_Ki),
			asm: __ccgo_ts + 7860,
		},
		6: {
			op:  int16(_Oshr),
			cls: int16(_Ki),
			asm: __ccgo_ts + 7875,
		},
		7: {
			op:  int16(_Oshl),
			cls: int16(_Ki),
			asm: __ccgo_ts + 7890,
		},
		8: {
			op:  int16(_Omul),
			cls: int16(_Ki),
			asm: __ccgo_ts + 7905,
		},
		9: {
			op:  int16(_Omul),
			cls: int16(_Ks),
			asm: __ccgo_ts + 7920,
		},
		10: {
			op:  int16(_Omul),
			cls: int16(_Kd),
			asm: __ccgo_ts + 7934,
		},
		11: {
			op:  int16(_Odiv),
			cls: int16(_Ka),
			asm: __ccgo_ts + 7948,
		},
		12: {
			op:  int16(_Ostorel),
			cls: int16(_Ka),
			asm: __ccgo_ts + 7962,
		},
		13: {
			op:  int16(_Ostorew),
			cls: int16(_Ka),
			asm: __ccgo_ts + 7976,
		},
		14: {
			op:  int16(_Ostoreh),
			cls: int16(_Ka),
			asm: __ccgo_ts + 7990,
		},
		15: {
			op:  int16(_Ostoreb),
			cls: int16(_Ka),
			asm: __ccgo_ts + 8004,
		},
		16: {
			op:  int16(_Ostores),
			cls: int16(_Ka),
			asm: __ccgo_ts + 8018,
		},
		17: {
			op:  int16(_Ostored),
			cls: int16(_Ka),
			asm: __ccgo_ts + 8033,
		},
		18: {
			op:  int16(_Oload),
			cls: int16(_Ka),
			asm: __ccgo_ts + 8048,
		},
		19: {
			op:  int16(_Oloadsw),
			cls: int16(_Kl),
			asm: __ccgo_ts + 8062,
		},
		20: {
			op:  int16(_Oloadsw),
			asm: __ccgo_ts + 8078,
		},
		21: {
			op:  int16(_Oloaduw),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8078,
		},
		22: {
			op:  int16(_Oloadsh),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8092,
		},
		23: {
			op:  int16(_Oloaduh),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8108,
		},
		24: {
			op:  int16(_Oloadsb),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8124,
		},
		25: {
			op:  int16(_Oloadub),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8140,
		},
		26: {
			op:  int16(_Oextsw),
			cls: int16(_Kl),
			asm: __ccgo_ts + 8156,
		},
		27: {
			op:  int16(_Oextuw),
			cls: int16(_Kl),
			asm: __ccgo_ts + 8172,
		},
		28: {
			op:  int16(_Oextsh),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8186,
		},
		29: {
			op:  int16(_Oextuh),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8202,
		},
		30: {
			op:  int16(_Oextsb),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8218,
		},
		31: {
			op:  int16(_Oextub),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8234,
		},
		32: {
			op:  int16(_Oexts),
			cls: int16(_Kd),
			asm: __ccgo_ts + 8250,
		},
		33: {
			op:  int16(_Otruncd),
			cls: int16(_Ks),
			asm: __ccgo_ts + 8266,
		},
		34: {
			op:  int16(_Ostosi),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8282,
		},
		35: {
			op:  int16(_Odtosi),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8301,
		},
		36: {
			op:  int16(_Oswtof),
			cls: int16(_Ka),
			asm: __ccgo_ts + 8320,
		},
		37: {
			op:  int16(_Osltof),
			cls: int16(_Ka),
			asm: __ccgo_ts + 8337,
		},
		38: {
			op:  int16(_Ocast),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8354,
		},
		39: {
			op:  int16(_Ocast),
			cls: int16(_Ka),
			asm: __ccgo_ts + 8368,
		},
		40: {
			op:  int16(_Oaddr),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8382,
		},
		41: {
			op:  int16(_Oswap),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8396,
		},
		42: {
			op:  int16(_Osign),
			cls: int16(_Kl),
			asm: __ccgo_ts + 8410,
		},
		43: {
			op:  int16(_Osign),
			asm: __ccgo_ts + 717,
		},
		44: {
			op:  int16(_Oxdiv),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8415,
		},
		45: {
			op:  int16(_Oxidiv),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8424,
		},
		46: {
			op:  int16(_Oxcmp),
			cls: int16(_Ks),
			asm: __ccgo_ts + 8434,
		},
		47: {
			op:  int16(_Oxcmp),
			cls: int16(_Kd),
			asm: __ccgo_ts + 8451,
		},
		48: {
			op:  int16(_Oxcmp),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8468,
		},
		49: {
			op:  int16(_Oxtest),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8481,
		},
		50: {
			op:  int16(int32(_Oflag) + int32(_Ciule)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8495,
		},
		51: {
			op:  int16(int32(_Oflag) + int32(_Ciult)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8522,
		},
		52: {
			op:  int16(int32(_Oflag) + int32(_Cisle)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8548,
		},
		53: {
			op:  int16(int32(_Oflag) + int32(_Cislt)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8575,
		},
		54: {
			op:  int16(int32(_Oflag) + int32(_Cisgt)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8601,
		},
		55: {
			op:  int16(int32(_Oflag) + int32(_Cisge)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8627,
		},
		56: {
			op:  int16(int32(_Oflag) + int32(_Ciugt)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8654,
		},
		57: {
			op:  int16(int32(_Oflag) + int32(_Ciuge)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8680,
		},
		58: {
			op:  int16(int32(_Oflag) + int32(_Cieq)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8707,
		},
		59: {
			op:  int16(int32(_Oflag) + int32(_Cine)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8733,
		},
		60: {
			op:  int16(int32(_Oflag) + int32(_NCmpI) + int32(_Cfle)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8495,
		},
		61: {
			op:  int16(int32(_Oflag) + int32(_NCmpI) + int32(_Cflt)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8522,
		},
		62: {
			op:  int16(int32(_Oflag) + int32(_NCmpI) + int32(_Cfgt)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8654,
		},
		63: {
			op:  int16(int32(_Oflag) + int32(_NCmpI) + int32(_Cfge)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8680,
		},
		64: {
			op:  int16(int32(_Oflag) + int32(_NCmpI) + int32(_Cfeq)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8707,
		},
		65: {
			op:  int16(int32(_Oflag) + int32(_NCmpI) + int32(_Cfne)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8733,
		},
		66: {
			op:  int16(int32(_Oflag) + int32(_NCmpI) + int32(_Cfo)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8760,
		},
		67: {
			op:  int16(int32(_Oflag) + int32(_NCmpI) + int32(_Cfuo)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 8787,
		},
		68: {
			op: int16(_NOp),
		},
	}
	qbe.s_omap1 = [80]struct {
		op  int16
		cls int16
		asm uintptr
	}{
		0: {
			op:  int16(_Oadd),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10061,
		},
		1: {
			op:  int16(_Oadd),
			cls: int16(_Ka),
			asm: __ccgo_ts + 10076,
		},
		2: {
			op:  int16(_Osub),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10092,
		},
		3: {
			op:  int16(_Osub),
			cls: int16(_Ka),
			asm: __ccgo_ts + 10107,
		},
		4: {
			op:  int16(_Oneg),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10123,
		},
		5: {
			op:  int16(_Oneg),
			cls: int16(_Ka),
			asm: __ccgo_ts + 10134,
		},
		6: {
			op:  int16(_Oand),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10146,
		},
		7: {
			op:  int16(_Oor),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10161,
		},
		8: {
			op:  int16(_Oxor),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10176,
		},
		9: {
			op:  int16(_Osar),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10191,
		},
		10: {
			op:  int16(_Oshr),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10206,
		},
		11: {
			op:  int16(_Oshl),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10221,
		},
		12: {
			op:  int16(_Omul),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10236,
		},
		13: {
			op:  int16(_Omul),
			cls: int16(_Ka),
			asm: __ccgo_ts + 10251,
		},
		14: {
			op:  int16(_Odiv),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10267,
		},
		15: {
			op:  int16(_Odiv),
			cls: int16(_Ka),
			asm: __ccgo_ts + 10283,
		},
		16: {
			op:  int16(_Oudiv),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10299,
		},
		17: {
			op:  int16(_Orem),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10315,
		},
		18: {
			op:  int16(_Ourem),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10352,
		},
		19: {
			op:  int16(_Ocopy),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10389,
		},
		20: {
			op:  int16(_Ocopy),
			cls: int16(_Ka),
			asm: __ccgo_ts + 10400,
		},
		21: {
			op:  int16(_Oswap),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10412,
		},
		22: {
			op:  int16(_Oswap),
			cls: int16(_Ka),
			asm: __ccgo_ts + 10447,
		},
		23: {
			op:  int16(_Ostoreb),
			asm: __ccgo_ts + 10485,
		},
		24: {
			op:  int16(_Ostoreh),
			asm: __ccgo_ts + 10499,
		},
		25: {
			op:  int16(_Ostorew),
			asm: __ccgo_ts + 10513,
		},
		26: {
			op:  int16(_Ostorel),
			asm: __ccgo_ts + 10526,
		},
		27: {
			op:  int16(_Ostores),
			asm: __ccgo_ts + 10539,
		},
		28: {
			op:  int16(_Ostored),
			asm: __ccgo_ts + 10552,
		},
		29: {
			op:  int16(_Oloadsb),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10565,
		},
		30: {
			op:  int16(_Oloadub),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10579,
		},
		31: {
			op:  int16(_Oloadsh),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10593,
		},
		32: {
			op:  int16(_Oloaduh),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10607,
		},
		33: {
			op:  int16(_Oloadsw),
			asm: __ccgo_ts + 10621,
		},
		34: {
			op:  int16(_Oloadsw),
			cls: int16(_Kl),
			asm: __ccgo_ts + 10633,
		},
		35: {
			op:  int16(_Oloaduw),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10647,
		},
		36: {
			op:  int16(_Oload),
			cls: int16(_Ka),
			asm: __ccgo_ts + 10621,
		},
		37: {
			op:  int16(_Oextsb),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10660,
		},
		38: {
			op:  int16(_Oextub),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10673,
		},
		39: {
			op:  int16(_Oextsh),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10687,
		},
		40: {
			op:  int16(_Oextuh),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10700,
		},
		41: {
			op:  int16(_Oextsw),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10714,
		},
		42: {
			op:  int16(_Oextuw),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10728,
		},
		43: {
			op:  int16(_Oexts),
			cls: int16(_Kd),
			asm: __ccgo_ts + 10741,
		},
		44: {
			op:  int16(_Otruncd),
			cls: int16(_Ks),
			asm: __ccgo_ts + 10754,
		},
		45: {
			op:  int16(_Ocast),
			asm: __ccgo_ts + 10767,
		},
		46: {
			op:  int16(_Ocast),
			cls: int16(_Kl),
			asm: __ccgo_ts + 10780,
		},
		47: {
			op:  int16(_Ocast),
			cls: int16(_Ks),
			asm: __ccgo_ts + 10793,
		},
		48: {
			op:  int16(_Ocast),
			cls: int16(_Kd),
			asm: __ccgo_ts + 10806,
		},
		49: {
			op:  int16(_Ostosi),
			cls: int16(_Ka),
			asm: __ccgo_ts + 10819,
		},
		50: {
			op:  int16(_Ostoui),
			cls: int16(_Ka),
			asm: __ccgo_ts + 10834,
		},
		51: {
			op:  int16(_Odtosi),
			cls: int16(_Ka),
			asm: __ccgo_ts + 10849,
		},
		52: {
			op:  int16(_Odtoui),
			cls: int16(_Ka),
			asm: __ccgo_ts + 10864,
		},
		53: {
			op:  int16(_Oswtof),
			cls: int16(_Ka),
			asm: __ccgo_ts + 10879,
		},
		54: {
			op:  int16(_Ouwtof),
			cls: int16(_Ka),
			asm: __ccgo_ts + 10893,
		},
		55: {
			op:  int16(_Osltof),
			cls: int16(_Ka),
			asm: __ccgo_ts + 10907,
		},
		56: {
			op:  int16(_Oultof),
			cls: int16(_Ka),
			asm: __ccgo_ts + 10921,
		},
		57: {
			op:  int16(_Ocall),
			asm: __ccgo_ts + 10935,
		},
		58: {
			op:  int16(_Oacmp),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10943,
		},
		59: {
			op:  int16(_Oacmn),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10954,
		},
		60: {
			op:  int16(_Oafcmp),
			cls: int16(_Ka),
			asm: __ccgo_ts + 10965,
		},
		61: {
			op:  int16(int32(_Oflag) + int32(_Cieq)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10978,
		},
		62: {
			op:  int16(int32(_Oflag) + int32(_Cine)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10990,
		},
		63: {
			op:  int16(int32(_Oflag) + int32(_Cisge)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 11002,
		},
		64: {
			op:  int16(int32(_Oflag) + int32(_Cisgt)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 11014,
		},
		65: {
			op:  int16(int32(_Oflag) + int32(_Cisle)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 11026,
		},
		66: {
			op:  int16(int32(_Oflag) + int32(_Cislt)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 11038,
		},
		67: {
			op:  int16(int32(_Oflag) + int32(_Ciuge)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 11050,
		},
		68: {
			op:  int16(int32(_Oflag) + int32(_Ciugt)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 11062,
		},
		69: {
			op:  int16(int32(_Oflag) + int32(_Ciule)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 11074,
		},
		70: {
			op:  int16(int32(_Oflag) + int32(_Ciult)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 11086,
		},
		71: {
			op:  int16(int32(_Oflag) + int32(_NCmpI) + int32(_Cfeq)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10978,
		},
		72: {
			op:  int16(int32(_Oflag) + int32(_NCmpI) + int32(_Cfge)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 11002,
		},
		73: {
			op:  int16(int32(_Oflag) + int32(_NCmpI) + int32(_Cfgt)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 11014,
		},
		74: {
			op:  int16(int32(_Oflag) + int32(_NCmpI) + int32(_Cfle)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 11074,
		},
		75: {
			op:  int16(int32(_Oflag) + int32(_NCmpI) + int32(_Cflt)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 11098,
		},
		76: {
			op:  int16(int32(_Oflag) + int32(_NCmpI) + int32(_Cfne)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10990,
		},
		77: {
			op:  int16(int32(_Oflag) + int32(_NCmpI) + int32(_Cfo)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 11110,
		},
		78: {
			op:  int16(int32(_Oflag) + int32(_NCmpI) + int32(_Cfuo)),
			cls: int16(_Ki),
			asm: __ccgo_ts + 11122,
		},
		79: {
			op: int16(_NOp),
		},
	}
	qbe.s_omap2 = [81]struct {
		op  int16
		cls int16
		asm uintptr
	}{
		0: {
			op:  int16(_Oadd),
			cls: int16(_Ki),
			asm: __ccgo_ts + 12604,
		},
		1: {
			op:  int16(_Oadd),
			cls: int16(_Ka),
			asm: __ccgo_ts + 12621,
		},
		2: {
			op:  int16(_Osub),
			cls: int16(_Ki),
			asm: __ccgo_ts + 12640,
		},
		3: {
			op:  int16(_Osub),
			cls: int16(_Ka),
			asm: __ccgo_ts + 12657,
		},
		4: {
			op:  int16(_Oneg),
			cls: int16(_Ki),
			asm: __ccgo_ts + 12676,
		},
		5: {
			op:  int16(_Oneg),
			cls: int16(_Ka),
			asm: __ccgo_ts + 12689,
		},
		6: {
			op:  int16(_Odiv),
			cls: int16(_Ki),
			asm: __ccgo_ts + 12704,
		},
		7: {
			op:  int16(_Odiv),
			cls: int16(_Ka),
			asm: __ccgo_ts + 12721,
		},
		8: {
			op:  int16(_Orem),
			cls: int16(_Ki),
			asm: __ccgo_ts + 12740,
		},
		9: {
			op:  int16(_Orem),
			cls: int16(_Kl),
			asm: __ccgo_ts + 12757,
		},
		10: {
			op:  int16(_Oudiv),
			cls: int16(_Ki),
			asm: __ccgo_ts + 12772,
		},
		11: {
			op:  int16(_Ourem),
			cls: int16(_Ki),
			asm: __ccgo_ts + 12790,
		},
		12: {
			op:  int16(_Omul),
			cls: int16(_Ki),
			asm: __ccgo_ts + 12808,
		},
		13: {
			op:  int16(_Omul),
			cls: int16(_Ka),
			asm: __ccgo_ts + 12825,
		},
		14: {
			op:  int16(_Oand),
			cls: int16(_Ki),
			asm: __ccgo_ts + 10146,
		},
		15: {
			op:  int16(_Oor),
			cls: int16(_Ki),
			asm: __ccgo_ts + 12844,
		},
		16: {
			op:  int16(_Oxor),
			cls: int16(_Ki),
			asm: __ccgo_ts + 12858,
		},
		17: {
			op:  int16(_Osar),
			cls: int16(_Ki),
			asm: __ccgo_ts + 12873,
		},
		18: {
			op:  int16(_Oshr),
			cls: int16(_Ki),
			asm: __ccgo_ts + 12890,
		},
		19: {
			op:  int16(_Oshl),
			cls: int16(_Ki),
			asm: __ccgo_ts + 12907,
		},
		20: {
			op:  int16(_Ocsltl),
			cls: int16(_Ki),
			asm: __ccgo_ts + 12924,
		},
		21: {
			op:  int16(_Ocultl),
			cls: int16(_Ki),
			asm: __ccgo_ts + 12939,
		},
		22: {
			op:  int16(_Oceqs),
			cls: int16(_Ki),
			asm: __ccgo_ts + 12955,
		},
		23: {
			op:  int16(_Ocges),
			cls: int16(_Ki),
			asm: __ccgo_ts + 12972,
		},
		24: {
			op:  int16(_Ocgts),
			cls: int16(_Ki),
			asm: __ccgo_ts + 12989,
		},
		25: {
			op:  int16(_Ocles),
			cls: int16(_Ki),
			asm: __ccgo_ts + 13006,
		},
		26: {
			op:  int16(_Oclts),
			cls: int16(_Ki),
			asm: __ccgo_ts + 13023,
		},
		27: {
			op:  int16(_Oceqd),
			cls: int16(_Ki),
			asm: __ccgo_ts + 13040,
		},
		28: {
			op:  int16(_Ocged),
			cls: int16(_Ki),
			asm: __ccgo_ts + 13057,
		},
		29: {
			op:  int16(_Ocgtd),
			cls: int16(_Ki),
			asm: __ccgo_ts + 13074,
		},
		30: {
			op:  int16(_Ocled),
			cls: int16(_Ki),
			asm: __ccgo_ts + 13091,
		},
		31: {
			op:  int16(_Ocltd),
			cls: int16(_Ki),
			asm: __ccgo_ts + 13108,
		},
		32: {
			op:  int16(_Ostoreb),
			asm: __ccgo_ts + 13125,
		},
		33: {
			op:  int16(_Ostoreh),
			asm: __ccgo_ts + 13136,
		},
		34: {
			op:  int16(_Ostorew),
			asm: __ccgo_ts + 13147,
		},
		35: {
			op:  int16(_Ostorel),
			cls: int16(_Ki),
			asm: __ccgo_ts + 13158,
		},
		36: {
			op:  int16(_Ostores),
			asm: __ccgo_ts + 13169,
		},
		37: {
			op:  int16(_Ostored),
			asm: __ccgo_ts + 13181,
		},
		38: {
			op:  int16(_Oloadsb),
			cls: int16(_Ki),
			asm: __ccgo_ts + 13193,
		},
		39: {
			op:  int16(_Oloadub),
			cls: int16(_Ki),
			asm: __ccgo_ts + 13204,
		},
		40: {
			op:  int16(_Oloadsh),
			cls: int16(_Ki),
			asm: __ccgo_ts + 13216,
		},
		41: {
			op:  int16(_Oloaduh),
			cls: int16(_Ki),
			asm: __ccgo_ts + 13227,
		},
		42: {
			op:  int16(_Oloadsw),
			cls: int16(_Ki),
			asm: __ccgo_ts + 13239,
		},
		43: {
			op:  int16(_Oloaduw),
			asm: __ccgo_ts + 13239,
		},
		44: {
			op:  int16(_Oloaduw),
			cls: int16(_Kl),
			asm: __ccgo_ts + 13250,
		},
		45: {
			op:  int16(_Oload),
			asm: __ccgo_ts + 13239,
		},
		46: {
			op:  int16(_Oload),
			cls: int16(_Kl),
			asm: __ccgo_ts + 13262,
		},
		47: {
			op:  int16(_Oload),
			cls: int16(_Ks),
			asm: __ccgo_ts + 13273,
		},
		48: {
			op:  int16(_Oload),
			cls: int16(_Kd),
			asm: __ccgo_ts + 13285,
		},
		49: {
			op:  int16(_Oextsb),
			cls: int16(_Ki),
			asm: __ccgo_ts + 13297,
		},
		50: {
			op:  int16(_Oextub),
			cls: int16(_Ki),
			asm: __ccgo_ts + 13311,
		},
		51: {
			op:  int16(_Oextsh),
			cls: int16(_Ki),
			asm: __ccgo_ts + 13325,
		},
		52: {
			op:  int16(_Oextuh),
			cls: int16(_Ki),
			asm: __ccgo_ts + 13339,
		},
		53: {
			op:  int16(_Oextsw),
			cls: int16(_Kl),
			asm: __ccgo_ts + 13353,
		},
		54: {
			op:  int16(_Oextuw),
			cls: int16(_Kl),
			asm: __ccgo_ts + 13367,
		},
		55: {
			op:  int16(_Otruncd),
			cls: int16(_Ks),
			asm: __ccgo_ts + 13381,
		},
		56: {
			op:  int16(_Oexts),
			cls: int16(_Kd),
			asm: __ccgo_ts + 13397,
		},
		57: {
			op:  int16(_Ostosi),
			asm: __ccgo_ts + 13413,
		},
		58: {
			op:  int16(_Ostosi),
			cls: int16(_Kl),
			asm: __ccgo_ts + 13434,
		},
		59: {
			op:  int16(_Ostoui),
			asm: __ccgo_ts + 13455,
		},
		60: {
			op:  int16(_Ostoui),
			cls: int16(_Kl),
			asm: __ccgo_ts + 13477,
		},
		61: {
			op:  int16(_Odtosi),
			asm: __ccgo_ts + 13499,
		},
		62: {
			op:  int16(_Odtosi),
			cls: int16(_Kl),
			asm: __ccgo_ts + 13520,
		},
		63: {
			op:  int16(_Odtoui),
			asm: __ccgo_ts + 13541,
		},
		64: {
			op:  int16(_Odtoui),
			cls: int16(_Kl),
			asm: __ccgo_ts + 13563,
		},
		65: {
			op:  int16(_Oswtof),
			cls: int16(_Ka),
			asm: __ccgo_ts + 13585,
		},
		66: {
			op:  int16(_Ouwtof),
			cls: int16(_Ka),
			asm: __ccgo_ts + 13602,
		},
		67: {
			op:  int16(_Osltof),
			cls: int16(_Ka),
			asm: __ccgo_ts + 13620,
		},
		68: {
			op:  int16(_Oultof),
			cls: int16(_Ka),
			asm: __ccgo_ts + 13637,
		},
		69: {
			op:  int16(_Ocast),
			asm: __ccgo_ts + 13655,
		},
		70: {
			op:  int16(_Ocast),
			cls: int16(_Kl),
			asm: __ccgo_ts + 13670,
		},
		71: {
			op:  int16(_Ocast),
			cls: int16(_Ks),
			asm: __ccgo_ts + 13685,
		},
		72: {
			op:  int16(_Ocast),
			cls: int16(_Kd),
			asm: __ccgo_ts + 13700,
		},
		73: {
			op:  int16(_Ocopy),
			cls: int16(_Ki),
			asm: __ccgo_ts + 13715,
		},
		74: {
			op:  int16(_Ocopy),
			cls: int16(_Ka),
			asm: __ccgo_ts + 13725,
		},
		75: {
			op:  int16(_Oswap),
			cls: int16(_Ki),
			asm: __ccgo_ts + 13739,
		},
		76: {
			op:  int16(_Oswap),
			cls: int16(_Ka),
			asm: __ccgo_ts + 13771,
		},
		77: {
			op:  int16(_Oreqz),
			cls: int16(_Ki),
			asm: __ccgo_ts + 13815,
		},
		78: {
			op:  int16(_Ornez),
			cls: int16(_Ki),
			asm: __ccgo_ts + 13827,
		},
		79: {
			op:  int16(_Ocall),
			asm: __ccgo_ts + 13839,
		},
		80: {
			op: int16(_NOp),
		},
	}
	qbe.s_pool = uintptr(unsafe.Pointer(&qbe.s_ptr))
	qbe.s_retreg = [2][2]int32{
		0: {
			0: int32(_RAX),
			1: int32(_RDX),
		},
		1: {
			0: int32(_XMM0),
			1: int32(_XMM0) + libc.Int32FromInt32(1),
		},
	}
	qbe.s_rname = [17][4]uintptr{
		1: {
			0: __ccgo_ts + 8813,
			1: __ccgo_ts + 8817,
			2: __ccgo_ts + 8821,
			3: __ccgo_ts + 8824,
		},
		2: {
			0: __ccgo_ts + 8827,
			1: __ccgo_ts + 8831,
			2: __ccgo_ts + 8835,
			3: __ccgo_ts + 8838,
		},
		3: {
			0: __ccgo_ts + 8841,
			1: __ccgo_ts + 8845,
			2: __ccgo_ts + 8849,
			3: __ccgo_ts + 8852,
		},
		4: {
			0: __ccgo_ts + 8855,
			1: __ccgo_ts + 8859,
			2: __ccgo_ts + 8863,
			3: __ccgo_ts + 8866,
		},
		5: {
			0: __ccgo_ts + 8870,
			1: __ccgo_ts + 8874,
			2: __ccgo_ts + 8878,
			3: __ccgo_ts + 8881,
		},
		6: {
			0: __ccgo_ts + 8885,
			1: __ccgo_ts + 8888,
			2: __ccgo_ts + 8892,
			3: __ccgo_ts + 8896,
		},
		7: {
			0: __ccgo_ts + 8900,
			1: __ccgo_ts + 8903,
			2: __ccgo_ts + 8907,
			3: __ccgo_ts + 8911,
		},
		8: {
			0: __ccgo_ts + 8915,
			1: __ccgo_ts + 8919,
			2: __ccgo_ts + 8924,
			3: __ccgo_ts + 8929,
		},
		9: {
			0: __ccgo_ts + 8934,
			1: __ccgo_ts + 8938,
			2: __ccgo_ts + 8943,
			3: __ccgo_ts + 8948,
		},
		10: {
			0: __ccgo_ts + 8953,
			1: __ccgo_ts + 8957,
			2: __ccgo_ts + 8961,
			3: __ccgo_ts + 8964,
		},
		11: {
			0: __ccgo_ts + 8967,
			1: __ccgo_ts + 8971,
			2: __ccgo_ts + 8976,
			3: __ccgo_ts + 8981,
		},
		12: {
			0: __ccgo_ts + 8986,
			1: __ccgo_ts + 8990,
			2: __ccgo_ts + 8995,
			3: __ccgo_ts + 9000,
		},
		13: {
			0: __ccgo_ts + 9005,
			1: __ccgo_ts + 9009,
			2: __ccgo_ts + 9014,
			3: __ccgo_ts + 9019,
		},
		14: {
			0: __ccgo_ts + 9024,
			1: __ccgo_ts + 9028,
			2: __ccgo_ts + 9033,
			3: __ccgo_ts + 9038,
		},
		15: {
			0: __ccgo_ts + 9043,
			1: __ccgo_ts + 9047,
			2: __ccgo_ts + 9051,
			3: __ccgo_ts + 9054,
		},
		16: {
			0: __ccgo_ts + 9058,
			1: __ccgo_ts + 9062,
			2: __ccgo_ts + 9066,
			3: __ccgo_ts + 9069,
		},
	}
	qbe.s_rname2 = [64]uintptr{
		1:  __ccgo_ts + 13847,
		2:  __ccgo_ts + 13850,
		3:  __ccgo_ts + 13853,
		4:  __ccgo_ts + 13856,
		5:  __ccgo_ts + 13859,
		6:  __ccgo_ts + 13862,
		7:  __ccgo_ts + 13865,
		8:  __ccgo_ts + 13868,
		9:  __ccgo_ts + 13871,
		10: __ccgo_ts + 13874,
		11: __ccgo_ts + 13877,
		12: __ccgo_ts + 13880,
		13: __ccgo_ts + 13883,
		14: __ccgo_ts + 13886,
		15: __ccgo_ts + 13889,
		16: __ccgo_ts + 13892,
		17: __ccgo_ts + 13895,
		18: __ccgo_ts + 13898,
		19: __ccgo_ts + 13901,
		20: __ccgo_ts + 13904,
		21: __ccgo_ts + 13907,
		22: __ccgo_ts + 13910,
		23: __ccgo_ts + 13913,
		24: __ccgo_ts + 13916,
		25: __ccgo_ts + 13920,
		26: __ccgo_ts + 13924,
		27: __ccgo_ts + 9066,
		28: __ccgo_ts + 13927,
		29: __ccgo_ts + 13930,
		30: __ccgo_ts + 13933,
		31: __ccgo_ts + 13936,
		32: __ccgo_ts + 13940,
		33: __ccgo_ts + 13944,
		34: __ccgo_ts + 13948,
		35: __ccgo_ts + 13952,
		36: __ccgo_ts + 13956,
		37: __ccgo_ts + 13960,
		38: __ccgo_ts + 13964,
		39: __ccgo_ts + 13968,
		40: __ccgo_ts + 13972,
		41: __ccgo_ts + 13976,
		42: __ccgo_ts + 13981,
		43: __ccgo_ts + 13985,
		44: __ccgo_ts + 13989,
		45: __ccgo_ts + 13993,
		46: __ccgo_ts + 13997,
		47: __ccgo_ts + 14001,
		48: __ccgo_ts + 14005,
		49: __ccgo_ts + 14009,
		50: __ccgo_ts + 14013,
		51: __ccgo_ts + 14017,
		52: __ccgo_ts + 14021,
		53: __ccgo_ts + 14025,
		54: __ccgo_ts + 14029,
		55: __ccgo_ts + 14033,
		56: __ccgo_ts + 14037,
		57: __ccgo_ts + 14041,
		58: __ccgo_ts + 14045,
		59: __ccgo_ts + 14049,
		60: __ccgo_ts + 14053,
		61: __ccgo_ts + 14058,
		62: __ccgo_ts + 14063,
		63: __ccgo_ts + 14066,
	}
	qbe.s_sec = [2][3]uintptr{
		0: {
			0: __ccgo_ts + 6541,
			1: __ccgo_ts + 6547,
			2: __ccgo_ts + 6553,
		},
		1: {
			0: __ccgo_ts + 6558,
			1: __ccgo_ts + 6579,
			2: __ccgo_ts + 6601,
		},
	}
	qbe.s_sec1 = [3]uintptr{
		0: __ccgo_ts + 7085,
		1: __ccgo_ts + 7085,
		2: __ccgo_ts + 7085,
	}
	qbe.s_sec2 = [3]uintptr{
		0: __ccgo_ts + 7169,
		1: __ccgo_ts + 7202,
		2: __ccgo_ts + 6558,
	}
	qbe.s_st = [4]int32{
		0: int32(_Ostorew),
		1: int32(_Ostorel),
		2: int32(_Ostores),
		3: int32(_Ostored),
	}
	qbe.s_store3 = [4]int32{
		0: int32(_Ostorew),
		1: int32(_Ostorel),
		2: int32(_Ostores),
		3: int32(_Ostored),
	}
	qbe.s_tlist = [6]uintptr{
		0: uintptr(unsafe.Pointer(&qbe.x_T_amd64_sysv)),
		1: uintptr(unsafe.Pointer(&qbe.x_T_amd64_apple)),
		2: uintptr(unsafe.Pointer(&qbe.x_T_arm64)),
		3: uintptr(unsafe.Pointer(&qbe.x_T_arm64_apple)),
		4: uintptr(unsafe.Pointer(&qbe.x_T_rv64)),
	}
	qbe.s_ttoa = [139]uintptr{
		125: __ccgo_ts + 1577,
		130: __ccgo_ts + 1583,
		131: __ccgo_ts + 1585,
		132: __ccgo_ts + 1587,
		133: __ccgo_ts + 1589,
		134: __ccgo_ts + 1591,
		135: __ccgo_ts + 1593,
		136: __ccgo_ts + 1595,
	}
	qbe.x_T_amd64_apple = _Target{
		name:   [16]int8{'a', 'm', 'd', '6', '4', '_', 'a', 'p', 'p', 'l', 'e'},
		apple:  int8(1),
		gpr0:   int32(_RAX),
		ngpr:   int32(_NGPR),
		fpr0:   int32(_XMM0),
		nfpr:   int32(_NFPR),
		rglob:  libc.Uint64FromInt32(1)<<int32(_RBP) | libc.Uint64FromInt32(1)<<int32(_RSP),
		nrglob: int32(2),
		rsave:  uintptr(unsafe.Pointer(&qbe.x_amd64_sysv_rsave)),
		nrsave: [2]int32{
			0: int32(_NGPS),
			1: int32(_NFPS),
		},
		asloc: [4]int8{'L'},
		assym: [4]int8{'_'},
	}
	qbe.x_T_amd64_sysv = _Target{
		name:   [16]int8{'a', 'm', 'd', '6', '4', '_', 's', 'y', 's', 'v'},
		gpr0:   int32(_RAX),
		ngpr:   int32(_NGPR),
		fpr0:   int32(_XMM0),
		nfpr:   int32(_NFPR),
		rglob:  libc.Uint64FromInt32(1)<<int32(_RBP) | libc.Uint64FromInt32(1)<<int32(_RSP),
		nrglob: int32(2),
		rsave:  uintptr(unsafe.Pointer(&qbe.x_amd64_sysv_rsave)),
		nrsave: [2]int32{
			0: int32(_NGPS),
			1: int32(_NFPS),
		},
		asloc: [4]int8{'.', 'L'},
	}
	qbe.x_T_arm64 = _Target{
		name:   [16]int8{'a', 'r', 'm', '6', '4'},
		gpr0:   int32(_R0),
		ngpr:   int32(_NGPR1),
		fpr0:   int32(_V0),
		nfpr:   int32(_NFPR1),
		rglob:  libc.Uint64FromInt32(1)<<int32(_FP) | libc.Uint64FromInt32(1)<<int32(_SP) | libc.Uint64FromInt32(1)<<int32(_R18),
		nrglob: int32(3),
		rsave:  uintptr(unsafe.Pointer(&qbe.x_arm64_rsave)),
		nrsave: [2]int32{
			0: int32(_NGPS1),
			1: int32(_NFPS1),
		},
		asloc: [4]int8{'.', 'L'},
	}
	qbe.x_T_arm64_apple = _Target{
		name:   [16]int8{'a', 'r', 'm', '6', '4', '_', 'a', 'p', 'p', 'l', 'e'},
		apple:  int8(1),
		gpr0:   int32(_R0),
		ngpr:   int32(_NGPR1),
		fpr0:   int32(_V0),
		nfpr:   int32(_NFPR1),
		rglob:  libc.Uint64FromInt32(1)<<int32(_FP) | libc.Uint64FromInt32(1)<<int32(_SP) | libc.Uint64FromInt32(1)<<int32(_R18),
		nrglob: int32(3),
		rsave:  uintptr(unsafe.Pointer(&qbe.x_arm64_rsave)),
		nrsave: [2]int32{
			0: int32(_NGPS1),
			1: int32(_NFPS1),
		},
		asloc: [4]int8{'L'},
		assym: [4]int8{'_'},
	}
	qbe.x_T_rv64 = _Target{
		name:   [16]int8{'r', 'v', '6', '4'},
		gpr0:   int32(_T0),
		ngpr:   int32(_NGPR2),
		fpr0:   int32(_FT0),
		nfpr:   int32(_NFPR1),
		rglob:  libc.Uint64FromInt32(1)<<int32(_FP1) | libc.Uint64FromInt32(1)<<int32(_SP1) | libc.Uint64FromInt32(1)<<int32(_GP) | libc.Uint64FromInt32(1)<<int32(_TP) | libc.Uint64FromInt32(1)<<int32(_RA),
		nrglob: int32(5),
		rsave:  uintptr(unsafe.Pointer(&qbe.x_rv64_rsave)),
		nrsave: [2]int32{
			0: int32(_NGPS2),
			1: int32(_NFPS2),
		},
		asloc: [4]int8{'.', 'L'},
	}
	qbe.x_amd64_op = [138]_Amd64Op{
		1: {
			nmem:  int8(2),
			zflag: int8(1),
		},
		2: {
			nmem:  int8(2),
			zflag: int8(1),
		},
		3: {
			nmem:  int8(1),
			zflag: int8(1),
		},
		8: {
			nmem: int8(2),
		},
		9: {
			nmem:  int8(2),
			zflag: int8(1),
		},
		10: {
			nmem:  int8(2),
			zflag: int8(1),
		},
		11: {
			nmem:  int8(2),
			zflag: int8(1),
		},
		12: {
			nmem:  int8(1),
			zflag: int8(1),
		},
		13: {
			nmem:  int8(1),
			zflag: int8(1),
		},
		14: {
			nmem:  int8(1),
			zflag: int8(1),
		},
		15: {
			zflag: int8(1),
		},
		16: {
			zflag: int8(1),
		},
		17: {
			zflag: int8(1),
		},
		18: {
			zflag: int8(1),
		},
		19: {
			zflag: int8(1),
		},
		20: {
			zflag: int8(1),
		},
		21: {
			zflag: int8(1),
		},
		22: {
			zflag: int8(1),
		},
		23: {
			zflag: int8(1),
		},
		24: {
			zflag: int8(1),
		},
		25: {
			zflag: int8(1),
		},
		26: {
			zflag: int8(1),
		},
		27: {
			zflag: int8(1),
		},
		28: {
			zflag: int8(1),
		},
		29: {
			zflag: int8(1),
		},
		30: {
			zflag: int8(1),
		},
		31: {
			zflag: int8(1),
		},
		32: {
			zflag: int8(1),
		},
		33: {
			zflag: int8(1),
		},
		34: {
			zflag: int8(1),
		},
		35: {
			zflag: int8(1),
		},
		36: {
			zflag: int8(1),
		},
		37: {
			zflag: int8(1),
		},
		38: {
			zflag: int8(1),
		},
		39: {
			zflag: int8(1),
		},
		40: {
			zflag: int8(1),
		},
		41: {
			zflag: int8(1),
		},
		42: {
			zflag: int8(1),
		},
		43: {
			zflag: int8(1),
		},
		44: {
			zflag: int8(1),
		},
		45: {
			zflag: int8(1),
		},
		46: {
			zflag: int8(1),
		},
		47: {
			zflag: int8(1),
		},
		48: {
			zflag: int8(1),
		},
		49: {
			zflag: int8(1),
		},
		50: {
			zflag: int8(1),
		},
		51: {
			lflag: int8(1),
		},
		52: {
			lflag: int8(1),
		},
		53: {
			lflag: int8(1),
		},
		54: {
			lflag: int8(1),
		},
		55: {
			lflag: int8(1),
		},
		56: {
			lflag: int8(1),
		},
		57: {
			lflag: int8(1),
		},
		58: {
			lflag: int8(1),
		},
		59: {
			lflag: int8(1),
		},
		60: {
			lflag: int8(1),
		},
		61: {
			lflag: int8(1),
		},
		62: {
			lflag: int8(1),
		},
		63: {
			lflag: int8(1),
		},
		64: {
			lflag: int8(1),
		},
		65: {
			lflag: int8(1),
		},
		66: {
			lflag: int8(1),
		},
		67: {
			lflag: int8(1),
		},
		68: {
			lflag: int8(1),
		},
		69: {
			lflag: int8(1),
		},
		70: {
			lflag: int8(1),
		},
		71: {
			lflag: int8(1),
		},
		72: {
			lflag: int8(1),
		},
		73: {
			lflag: int8(1),
		},
		74: {
			lflag: int8(1),
		},
		75: {
			lflag: int8(1),
		},
		76: {
			lflag: int8(1),
		},
		77: {
			lflag: int8(1),
		},
		78: {
			lflag: int8(1),
		},
		79: {
			lflag: int8(1),
		},
		80: {
			lflag: int8(1),
		},
		86: {
			lflag: int8(1),
		},
		87: {
			lflag: int8(1),
		},
		88: {
			lflag: int8(1),
		},
		89: {
			lflag: int8(1),
		},
		90: {
			zflag: int8(1),
		},
		91: {
			zflag: int8(1),
		},
		92: {
			nmem: int8(1),
		},
		95: {
			nmem: int8(1),
		},
		96: {
			nmem: int8(1),
		},
		97: {
			nmem:  int8(1),
			zflag: int8(1),
		},
		98: {
			nmem:  int8(1),
			zflag: int8(1),
		},
		120: {
			lflag: int8(1),
		},
		121: {
			lflag: int8(1),
		},
		122: {
			lflag: int8(1),
		},
		123: {
			lflag: int8(1),
		},
		124: {
			lflag: int8(1),
		},
		125: {
			lflag: int8(1),
		},
		126: {
			lflag: int8(1),
		},
		127: {
			lflag: int8(1),
		},
		128: {
			lflag: int8(1),
		},
		129: {
			lflag: int8(1),
		},
		130: {
			lflag: int8(1),
		},
		131: {
			lflag: int8(1),
		},
		132: {
			lflag: int8(1),
		},
		133: {
			lflag: int8(1),
		},
		134: {
			lflag: int8(1),
		},
		135: {
			lflag: int8(1),
		},
		136: {
			lflag: int8(1),
		},
		137: {
			lflag: int8(1),
		},
	}
	qbe.x_amd64_sysv_rclob = [6]int32{
		0: int32(_RBX),
		1: int32(_R12),
		2: int32(_R13),
		3: int32(_R14),
		4: int32(_R15),
		5: -int32(1),
	}
	qbe.x_amd64_sysv_rsave = [25]int32{
		0:  int32(_RDI),
		1:  int32(_RSI),
		2:  int32(_RDX),
		3:  int32(_RCX),
		4:  int32(_R8),
		5:  int32(_R9),
		6:  int32(_R10),
		7:  int32(_R11),
		8:  int32(_RAX),
		9:  int32(_XMM0),
		10: int32(_XMM1),
		11: int32(_XMM2),
		12: int32(_XMM3),
		13: int32(_XMM4),
		14: int32(_XMM5),
		15: int32(_XMM6),
		16: int32(_XMM7),
		17: int32(_XMM8),
		18: int32(_XMM9),
		19: int32(_XMM10),
		20: int32(_XMM11),
		21: int32(_XMM12),
		22: int32(_XMM13),
		23: int32(_XMM14),
		24: -int32(1),
	}
	qbe.x_arm64_rclob = [19]int32{
		0:  int32(_R19),
		1:  int32(_R20),
		2:  int32(_R21),
		3:  int32(_R22),
		4:  int32(_R23),
		5:  int32(_R24),
		6:  int32(_R25),
		7:  int32(_R26),
		8:  int32(_R27),
		9:  int32(_R28),
		10: int32(_V8),
		11: int32(_V9),
		12: int32(_V10),
		13: int32(_V11),
		14: int32(_V12),
		15: int32(_V13),
		16: int32(_V14),
		17: int32(_V15),
		18: -int32(1),
	}
	qbe.x_arm64_rsave = [44]int32{
		0:  int32(_R0),
		1:  int32(_R1),
		2:  int32(_R2),
		3:  int32(_R3),
		4:  int32(_R4),
		5:  int32(_R5),
		6:  int32(_R6),
		7:  int32(_R7),
		8:  int32(_R81),
		9:  int32(_R91),
		10: int32(_R101),
		11: int32(_R111),
		12: int32(_R121),
		13: int32(_R131),
		14: int32(_R141),
		15: int32(_R151),
		16: int32(_IP0),
		17: int32(_IP1),
		18: int32(_R18),
		19: int32(_LR),
		20: int32(_V0),
		21: int32(_V1),
		22: int32(_V2),
		23: int32(_V3),
		24: int32(_V4),
		25: int32(_V5),
		26: int32(_V6),
		27: int32(_V7),
		28: int32(_V16),
		29: int32(_V17),
		30: int32(_V18),
		31: int32(_V19),
		32: int32(_V20),
		33: int32(_V21),
		34: int32(_V22),
		35: int32(_V23),
		36: int32(_V24),
		37: int32(_V25),
		38: int32(_V26),
		39: int32(_V27),
		40: int32(_V28),
		41: int32(_V29),
		42: int32(_V30),
		43: -int32(1),
	}
	qbe.x_debug = [91]int8{}
	qbe.x_optab = [138]_Op{
		1: {
			name: __ccgo_ts + 485,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ks),
					3: int16(_Kd),
				},
				1: {
					1: int16(_Kl),
					2: int16(_Ks),
					3: int16(_Kd),
				},
			},
			canfold: int32(1),
		},
		2: {
			name: __ccgo_ts + 489,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ks),
					3: int16(_Kd),
				},
				1: {
					1: int16(_Kl),
					2: int16(_Ks),
					3: int16(_Kd),
				},
			},
			canfold: int32(1),
		},
		3: {
			name: __ccgo_ts + 493,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ks),
					3: int16(_Kd),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
			},
			canfold: int32(1),
		},
		4: {
			name: __ccgo_ts + 497,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ks),
					3: int16(_Kd),
				},
				1: {
					1: int16(_Kl),
					2: int16(_Ks),
					3: int16(_Kd),
				},
			},
			canfold: int32(1),
		},
		5: {
			name: __ccgo_ts + 501,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		6: {
			name: __ccgo_ts + 505,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		7: {
			name: __ccgo_ts + 510,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		8: {
			name: __ccgo_ts + 515,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ks),
					3: int16(_Kd),
				},
				1: {
					1: int16(_Kl),
					2: int16(_Ks),
					3: int16(_Kd),
				},
			},
			canfold: int32(1),
		},
		9: {
			name: __ccgo_ts + 519,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		10: {
			name: __ccgo_ts + 523,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		11: {
			name: __ccgo_ts + 526,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		12: {
			name: __ccgo_ts + 530,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		13: {
			name: __ccgo_ts + 534,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		14: {
			name: __ccgo_ts + 538,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		15: {
			name: __ccgo_ts + 542,
			argcls: [2][4]int16{
				0: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		16: {
			name: __ccgo_ts + 547,
			argcls: [2][4]int16{
				0: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		17: {
			name: __ccgo_ts + 552,
			argcls: [2][4]int16{
				0: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		18: {
			name: __ccgo_ts + 558,
			argcls: [2][4]int16{
				0: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		19: {
			name: __ccgo_ts + 564,
			argcls: [2][4]int16{
				0: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		20: {
			name: __ccgo_ts + 570,
			argcls: [2][4]int16{
				0: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		21: {
			name: __ccgo_ts + 576,
			argcls: [2][4]int16{
				0: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		22: {
			name: __ccgo_ts + 582,
			argcls: [2][4]int16{
				0: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		23: {
			name: __ccgo_ts + 588,
			argcls: [2][4]int16{
				0: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		24: {
			name: __ccgo_ts + 594,
			argcls: [2][4]int16{
				0: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		25: {
			name: __ccgo_ts + 600,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kl),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kl),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		26: {
			name: __ccgo_ts + 605,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kl),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kl),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		27: {
			name: __ccgo_ts + 610,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kl),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kl),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		28: {
			name: __ccgo_ts + 616,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kl),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kl),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		29: {
			name: __ccgo_ts + 622,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kl),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kl),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		30: {
			name: __ccgo_ts + 628,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kl),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kl),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		31: {
			name: __ccgo_ts + 634,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kl),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kl),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		32: {
			name: __ccgo_ts + 640,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kl),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kl),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		33: {
			name: __ccgo_ts + 646,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kl),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kl),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		34: {
			name: __ccgo_ts + 652,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kl),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kl),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		35: {
			name: __ccgo_ts + 658,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ks),
					1: int16(_Ks),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Ks),
					1: int16(_Ks),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		36: {
			name: __ccgo_ts + 663,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ks),
					1: int16(_Ks),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Ks),
					1: int16(_Ks),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		37: {
			name: __ccgo_ts + 668,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ks),
					1: int16(_Ks),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Ks),
					1: int16(_Ks),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		38: {
			name: __ccgo_ts + 673,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ks),
					1: int16(_Ks),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Ks),
					1: int16(_Ks),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		39: {
			name: __ccgo_ts + 678,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ks),
					1: int16(_Ks),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Ks),
					1: int16(_Ks),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		40: {
			name: __ccgo_ts + 683,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ks),
					1: int16(_Ks),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Ks),
					1: int16(_Ks),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		41: {
			name: __ccgo_ts + 688,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ks),
					1: int16(_Ks),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Ks),
					1: int16(_Ks),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		42: {
			name: __ccgo_ts + 692,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ks),
					1: int16(_Ks),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Ks),
					1: int16(_Ks),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		43: {
			name: __ccgo_ts + 697,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kd),
					1: int16(_Kd),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kd),
					1: int16(_Kd),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		44: {
			name: __ccgo_ts + 702,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kd),
					1: int16(_Kd),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kd),
					1: int16(_Kd),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		45: {
			name: __ccgo_ts + 707,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kd),
					1: int16(_Kd),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kd),
					1: int16(_Kd),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		46: {
			name: __ccgo_ts + 712,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kd),
					1: int16(_Kd),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kd),
					1: int16(_Kd),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		47: {
			name: __ccgo_ts + 717,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kd),
					1: int16(_Kd),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kd),
					1: int16(_Kd),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		48: {
			name: __ccgo_ts + 722,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kd),
					1: int16(_Kd),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kd),
					1: int16(_Kd),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		49: {
			name: __ccgo_ts + 727,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kd),
					1: int16(_Kd),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kd),
					1: int16(_Kd),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		50: {
			name: __ccgo_ts + 731,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kd),
					1: int16(_Kd),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kd),
					1: int16(_Kd),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		51: {
			name: __ccgo_ts + 736,
			argcls: [2][4]int16{
				0: {
					1: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Km),
					1: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		52: {
			name: __ccgo_ts + 743,
			argcls: [2][4]int16{
				0: {
					1: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Km),
					1: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		53: {
			name: __ccgo_ts + 750,
			argcls: [2][4]int16{
				0: {
					1: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Km),
					1: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		54: {
			name: __ccgo_ts + 757,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kl),
					1: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Km),
					1: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		55: {
			name: __ccgo_ts + 764,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ks),
					1: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Km),
					1: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		56: {
			name: __ccgo_ts + 771,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kd),
					1: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Km),
					1: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		57: {
			name: __ccgo_ts + 778,
			argcls: [2][4]int16{
				0: {
					0: int16(_Km),
					1: int16(_Km),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		58: {
			name: __ccgo_ts + 785,
			argcls: [2][4]int16{
				0: {
					0: int16(_Km),
					1: int16(_Km),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		59: {
			name: __ccgo_ts + 792,
			argcls: [2][4]int16{
				0: {
					0: int16(_Km),
					1: int16(_Km),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		60: {
			name: __ccgo_ts + 799,
			argcls: [2][4]int16{
				0: {
					0: int16(_Km),
					1: int16(_Km),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		61: {
			name: __ccgo_ts + 806,
			argcls: [2][4]int16{
				0: {
					0: int16(_Km),
					1: int16(_Km),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		62: {
			name: __ccgo_ts + 813,
			argcls: [2][4]int16{
				0: {
					0: int16(_Km),
					1: int16(_Km),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		63: {
			name: __ccgo_ts + 820,
			argcls: [2][4]int16{
				0: {
					0: int16(_Km),
					1: int16(_Km),
					2: int16(_Km),
					3: int16(_Km),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
			},
		},
		64: {
			name: __ccgo_ts + 825,
			argcls: [2][4]int16{
				0: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		65: {
			name: __ccgo_ts + 831,
			argcls: [2][4]int16{
				0: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		66: {
			name: __ccgo_ts + 837,
			argcls: [2][4]int16{
				0: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		67: {
			name: __ccgo_ts + 843,
			argcls: [2][4]int16{
				0: {
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		68: {
			name: __ccgo_ts + 849,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Ke),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		69: {
			name: __ccgo_ts + 855,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Ke),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		70: {
			name: __ccgo_ts + 861,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ke),
					1: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ks),
				},
				1: {
					0: int16(_Ke),
					1: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Kx),
				},
			},
			canfold: int32(1),
		},
		71: {
			name: __ccgo_ts + 866,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ke),
					1: int16(_Ke),
					2: int16(_Kd),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Ke),
					1: int16(_Ke),
					2: int16(_Kx),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		72: {
			name: __ccgo_ts + 873,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ks),
					1: int16(_Ks),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		73: {
			name: __ccgo_ts + 879,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ks),
					1: int16(_Ks),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		74: {
			name: __ccgo_ts + 885,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kd),
					1: int16(_Kd),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		75: {
			name: __ccgo_ts + 891,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kd),
					1: int16(_Kd),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
			canfold: int32(1),
		},
		76: {
			name: __ccgo_ts + 897,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ke),
					1: int16(_Ke),
				},
				1: {
					0: int16(_Ke),
					1: int16(_Ke),
					2: int16(_Kx),
					3: int16(_Kx),
				},
			},
			canfold: int32(1),
		},
		77: {
			name: __ccgo_ts + 903,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ke),
					1: int16(_Ke),
				},
				1: {
					0: int16(_Ke),
					1: int16(_Ke),
					2: int16(_Kx),
					3: int16(_Kx),
				},
			},
			canfold: int32(1),
		},
		78: {
			name: __ccgo_ts + 909,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ke),
					1: int16(_Ke),
					2: int16(_Kl),
					3: int16(_Kl),
				},
				1: {
					0: int16(_Ke),
					1: int16(_Ke),
					2: int16(_Kx),
					3: int16(_Kx),
				},
			},
			canfold: int32(1),
		},
		79: {
			name: __ccgo_ts + 915,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ke),
					1: int16(_Ke),
					2: int16(_Kl),
					3: int16(_Kl),
				},
				1: {
					0: int16(_Ke),
					1: int16(_Ke),
					2: int16(_Kx),
					3: int16(_Kx),
				},
			},
			canfold: int32(1),
		},
		80: {
			name: __ccgo_ts + 921,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ks),
					1: int16(_Kd),
					3: int16(_Kl),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
			},
			canfold: int32(1),
		},
		81: {
			name: __ccgo_ts + 926,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ke),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Ke),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		82: {
			name: __ccgo_ts + 933,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ke),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Ke),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		83: {
			name: __ccgo_ts + 940,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ke),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Ke),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		84: {
			name: __ccgo_ts + 948,
			argcls: [2][4]int16{
				0: {
					0: int16(_Km),
					1: int16(_Km),
					2: int16(_Km),
					3: int16(_Km),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
			},
		},
		85: {
			name: __ccgo_ts + 954,
			argcls: [2][4]int16{
				0: {
					0: int16(_Km),
					1: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		86: {
			name: __ccgo_ts + 962,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ks),
					3: int16(_Kd),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
			},
		},
		87: {
			name: __ccgo_ts + 967,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ks),
					3: int16(_Kd),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
			},
		},
		88: {
			name: __ccgo_ts + 974,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
			},
		},
		89: {
			name: __ccgo_ts + 978,
			argcls: [2][4]int16{
				0: {
					0: int16(_Km),
					1: int16(_Km),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		90: {
			name: __ccgo_ts + 983,
			argcls: [2][4]int16{
				0: {
					0: int16(_Km),
					1: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Km),
					1: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		91: {
			name: __ccgo_ts + 989,
			argcls: [2][4]int16{
				0: {
					1: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		92: {
			name: __ccgo_ts + 995,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ks),
					3: int16(_Kd),
				},
				1: {
					1: int16(_Kl),
					2: int16(_Ks),
					3: int16(_Kd),
				},
			},
		},
		93: {
			name: __ccgo_ts + 1000,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		94: {
			name: __ccgo_ts + 1005,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ke),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Ke),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		95: {
			name: __ccgo_ts + 1012,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		96: {
			name: __ccgo_ts + 1018,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		97: {
			name: __ccgo_ts + 1023,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ks),
					3: int16(_Kd),
				},
				1: {
					1: int16(_Kl),
					2: int16(_Ks),
					3: int16(_Kd),
				},
			},
		},
		98: {
			name: __ccgo_ts + 1028,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		99: {
			name: __ccgo_ts + 1034,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		100: {
			name: __ccgo_ts + 1039,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		101: {
			name: __ccgo_ts + 1044,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ke),
					1: int16(_Ke),
					2: int16(_Ks),
					3: int16(_Kd),
				},
				1: {
					0: int16(_Ke),
					1: int16(_Ke),
					2: int16(_Ks),
					3: int16(_Kd),
				},
			},
		},
		102: {
			name: __ccgo_ts + 1050,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		103: {
			name: __ccgo_ts + 1055,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		104: {
			name: __ccgo_ts + 1060,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
			},
		},
		105: {
			name: __ccgo_ts + 1064,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
			},
		},
		106: {
			name: __ccgo_ts + 1070,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
			},
		},
		107: {
			name: __ccgo_ts + 1076,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
			},
		},
		108: {
			name: __ccgo_ts + 1082,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
			},
		},
		109: {
			name: __ccgo_ts + 1088,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ke),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Ke),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		110: {
			name: __ccgo_ts + 1093,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ke),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Ke),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		111: {
			name: __ccgo_ts + 1098,
			argcls: [2][4]int16{
				0: {
					1: int16(_Kl),
					2: int16(_Ks),
					3: int16(_Kd),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
			},
		},
		112: {
			name: __ccgo_ts + 1102,
			argcls: [2][4]int16{
				0: {
					1: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
			},
		},
		113: {
			name: __ccgo_ts + 1108,
			argcls: [2][4]int16{
				0: {
					1: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
			},
		},
		114: {
			name: __ccgo_ts + 1114,
			argcls: [2][4]int16{
				0: {
					1: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
			},
		},
		115: {
			name: __ccgo_ts + 1120,
			argcls: [2][4]int16{
				0: {
					1: int16(_Ke),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
			},
		},
		116: {
			name: __ccgo_ts + 1126,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ke),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Ke),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		117: {
			name: __ccgo_ts + 1131,
			argcls: [2][4]int16{
				0: {
					0: int16(_Ke),
					1: int16(_Kl),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Ke),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		118: {
			name: __ccgo_ts + 1136,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
			},
		},
		119: {
			name: __ccgo_ts + 1141,
			argcls: [2][4]int16{
				0: {
					0: int16(_Km),
					1: int16(_Km),
					2: int16(_Km),
					3: int16(_Km),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Kx),
					3: int16(_Kx),
				},
			},
		},
		120: {
			name: __ccgo_ts + 1146,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		121: {
			name: __ccgo_ts + 1154,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		122: {
			name: __ccgo_ts + 1162,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		123: {
			name: __ccgo_ts + 1171,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		124: {
			name: __ccgo_ts + 1180,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		125: {
			name: __ccgo_ts + 1189,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		126: {
			name: __ccgo_ts + 1198,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		127: {
			name: __ccgo_ts + 1207,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		128: {
			name: __ccgo_ts + 1216,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		129: {
			name: __ccgo_ts + 1225,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		130: {
			name: __ccgo_ts + 1234,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		131: {
			name: __ccgo_ts + 1242,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		132: {
			name: __ccgo_ts + 1250,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		133: {
			name: __ccgo_ts + 1258,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		134: {
			name: __ccgo_ts + 1266,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		135: {
			name: __ccgo_ts + 1274,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		136: {
			name: __ccgo_ts + 1282,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
		137: {
			name: __ccgo_ts + 1289,
			argcls: [2][4]int16{
				0: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
				1: {
					0: int16(_Kx),
					1: int16(_Kx),
					2: int16(_Ke),
					3: int16(_Ke),
				},
			},
		},
	}
	qbe.x_rv64_op = [138]_Rv64Op{
		1: {
			imm: int8(1),
		},
		9: {
			imm: int8(1),
		},
		10: {
			imm: int8(1),
		},
		11: {
			imm: int8(1),
		},
		12: {
			imm: int8(1),
		},
		13: {
			imm: int8(1),
		},
		14: {
			imm: int8(1),
		},
		20: {
			imm: int8(1),
		},
		24: {
			imm: int8(1),
		},
		30: {
			imm: int8(1),
		},
		34: {
			imm: int8(1),
		},
	}
	qbe.x_rv64_rclob = [24]int32{
		0:  int32(_S1),
		1:  int32(_S2),
		2:  int32(_S3),
		3:  int32(_S4),
		4:  int32(_S5),
		5:  int32(_S6),
		6:  int32(_S7),
		7:  int32(_S8),
		8:  int32(_S9),
		9:  int32(_S10),
		10: int32(_S11),
		11: int32(_FS0),
		12: int32(_FS1),
		13: int32(_FS2),
		14: int32(_FS3),
		15: int32(_FS4),
		16: int32(_FS5),
		17: int32(_FS6),
		18: int32(_FS7),
		19: int32(_FS8),
		20: int32(_FS9),
		21: int32(_FS10),
		22: int32(_FS11),
		23: -int32(1),
	}
	qbe.x_rv64_rsave = [34]int32{
		0:  int32(_T0),
		1:  int32(_T1),
		2:  int32(_T2),
		3:  int32(_T3),
		4:  int32(_T4),
		5:  int32(_T5),
		6:  int32(_A0),
		7:  int32(_A1),
		8:  int32(_A2),
		9:  int32(_A3),
		10: int32(_A4),
		11: int32(_A5),
		12: int32(_A6),
		13: int32(_A7),
		14: int32(_FA0),
		15: int32(_FA1),
		16: int32(_FA2),
		17: int32(_FA3),
		18: int32(_FA4),
		19: int32(_FA5),
		20: int32(_FA6),
		21: int32(_FA7),
		22: int32(_FT0),
		23: int32(_FT1),
		24: int32(_FT2),
		25: int32(_FT3),
		26: int32(_FT4),
		27: int32(_FT5),
		28: int32(_FT6),
		29: int32(_FT7),
		30: int32(_FT8),
		31: int32(_FT9),
		32: int32(_FT10),
		33: -int32(1),
	}
	qbe.init1()
	qbe.init2()
	qbe.init3()
	qbe.init4()
	qbe.init5()
	return qbe
}
