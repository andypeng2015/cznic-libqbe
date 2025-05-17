// Copyright 2023 The libpqbe-go Authors. All rights reserved.
// Use of the source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build ignore
// +build ignore

package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"modernc.org/cc/v4"
	ccgo "modernc.org/ccgo/v4/lib"
	util "modernc.org/fileutil/ccgo"
	"modernc.org/gc/v3"
)

const (
	archivePath = untaredPath + ".tar.gz"
	untaredPath = "c9x.me"
)

var (
	ccArgs = []string{
		"--prefix-enumerator=_",
		"--prefix-external=x_",
		"--prefix-macro=m_",
		"--prefix-static-internal=s_",
		"--prefix-static-none=s_",
		"--prefix-tagged-enum=_",
		"--prefix-tagged-struct=_",
		"--prefix-tagged-union=_",
		"--prefix-typename=_",
		"--prefix-undefined=_",
		"-DNDEBUG",
		"-D__CCGO__",
		"-extended-errors",
		"-ignore-link-errors",
		"-import", "io,runtime",
	}
	dev     = os.Getenv("GO_GENERATE_DEV") != ""
	gmake   = "make"
	goos    = runtime.GOOS
	goarch  = runtime.GOARCH
	gsed    = "sed"
	j       = strconv.Itoa(runtime.GOMAXPROCS(-1))
	leader  = target == "linux/amd64"
	target  = fmt.Sprintf("%s/%s", goos, goarch)
	targets = []string{
		"amd64_apple",
		//TODO "amd64_goabi0",
		"amd64_sysv",
		"arm64",
		"arm64_apple",
		"rv64",
	}
	tmp = "tmp"
)

func fail(rc int, msg string, args ...any) {
	fmt.Fprintln(os.Stderr, strings.TrimSpace(fmt.Sprintf(msg, args...)))
	os.Exit(rc)
}

func main() {
	if ccgo.IsExecEnv() {
		if err := ccgo.NewTask(goos, goarch, os.Args, os.Stdout, os.Stderr, nil).Main(); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
		return
	}

	if dev {
		ccArgs = append(
			ccArgs,
			"-absolute-paths",
			"-keep-object-files",
			"-positions",
		)
	}
	wd, err := os.Getwd()
	if err != nil {
		fail(1, "%v", err)
	}

	if wd, err = filepath.Abs(wd); err != nil {
		fail(1, "%v", err)
	}

	tmp = filepath.Join(wd, tmp)
	removeAll(tmp)
	mkdirAll(tmp)
	untar(archivePath, tmp)
	qbe := filepath.Join(tmp, untaredPath, "qbe")
	shell("sh", "-c", fmt.Sprintf("cp -v %s LICENSE-QBE", filepath.Join(qbe, "LICENSE")))
	shell("cp", "-v", "internal/patch/qbe.diff", qbe)
	git("-C", qbe, "init")
	git("-C", qbe, "apply", "-v", "qbe.diff")
	result := fmt.Sprintf("ccgo_%s_%s.go", goos, goarch)
	if s := cc.LongDouble64Flag(goos, goarch); s != "" {
		ccArgs = append(ccArgs, s)
	}
	switch fmt.Sprintf("%s/%s", goos, goarch) {
	case "linux/amd64":
		ccExec(append(ccArgs, "-exec", "make", "-C", qbe, "clean", "check", "-j", j))
	default:
		ccExec(append(ccArgs, "-exec", "make", "-C", qbe, "qbe", "-j", j))
	}

	if leader {
		tests := filepath.Join(wd, "internal", "test")
		removeAll(tests)
		mkdirAll(tests)
		filepath.Walk(filepath.Join(qbe, "test"), func(path string, info fs.FileInfo, err error) error {
			if err != nil {
				fail(1, "%s\n", err)
			}

			if info.IsDir() || !strings.HasSuffix(path, ".ssa") {
				return nil
			}

			dir, nm := filepath.Split(path)
			dir = tests
			if err := os.MkdirAll(dir, 0770); err != nil {
				fail(1, "%s\n", err)
			}

			util.MustCopyFile(false, filepath.Join(dir, nm), path, nil)
			return nil
		})
	}

	shell("cp", "-v", filepath.Join(qbe, "qbe.go"), result)
	shell(gsed, "-i.bak",
		"-e", `s/(\*(\*func(\*libc\.TLS/(*(*func(*libc.TLS, *_QBE/g`,
		"-e", `s/libc\.Start/\/\/ libc.Start/`,
		"-e", `s/package main/package libqbe/`,
		"-e", `s/libc\.Xqsort(tls/qsort(tls, qbe/g`,
		"-e", `s/libc\.Xcalloc(tls/calloc(tls, qbe/g`,
		"-e", `s/libc\.Xfree(tls/free(tls, qbe/g`,
		"-e", `s/libc\.Xfgetc(tls/fgetc(tls, qbe/g`,
		"-e", `s/libc\.Xfprintf(tls/fprintf(tls, qbe/g`,
		"-e", `s/libc\.Xfputc(tls/fputc(tls, qbe/g`,
		"-e", `s/libc\.Xfputs(tls/fputs(tls, qbe/g`,
		"-e", `s/libc\.Xfscanf(tls/fscanf(tls, qbe/g`,
		"-e", `s/libc\.Xungetc(tls/ungetc(tls, qbe/g`,
		"-e", `s/_fscanf(tls/fscanf(tls, qbe/g`,
		result)
	main2lib(result)
	genTestData(qbe)
}

func genTestData(makeRoot string) {
	if target != "linux/amd64" {
		return
	}

	qbe := filepath.Join(makeRoot, "qbe")
	for _, target := range targets {
		fmt.Printf("target=%s\n", target)
		oDir := filepath.Join("testdata", target)
		removeAll(oDir)
		mkdirAll(oDir)
		m, err := filepath.Glob(filepath.Join("internal", "test", "*.ssa"))
		if err != nil {
			fail(1, "glob *.ssa: err=%v", err)
		}

		for _, in := range m {
			out := filepath.Join(oDir, filepath.Base(in)+".s")
			shell(qbe, "-t", target, "-o", out, in)
		}
	}
}

func shell(cmd string, args ...string) {
	if out, err := util.Shell(nil, cmd, args...); err != nil {
		fail(1, "err=%v out=%s", err, out)
	}
}

func untar(src, dest string) {
	shell("tar", "xf", src, "-C", dest)
}

func removeAll(path string) {
	if err := os.RemoveAll(path); err != nil && !os.IsNotExist(err) {
		fail(1, "%v", err)
	}
}

func mkdirAll(path string) {
	if err := os.MkdirAll(path, 0770); err != nil {
		fail(1, "%v", err)
	}
}

func git(args ...string) {
	shell("git", args...)
}

func ccExec(args []string) {
	if err := ccgo.NewTask(goos, goarch, append([]string{"ccgo"}, args...), os.Stdout, os.Stderr, nil).Exec(); err != nil {
		fail(1, "%v", err)
	}
}

func main2lib(fn string) {
	b, err := os.ReadFile(fn)
	if err != nil {
		fail(1, "%v", err)
	}

	ast, err := gc.ParseFile(fn, b)
	if err != nil {
		fail(1, "%v", err)
	}

	buf := bytes.NewBuffer(nil)
	w := func(s string, args ...interface{}) {
		fmt.Fprintf(buf, s, args...)
	}

	src := ast.SourceFile
	w("%s\n", src.PackageClause.Source(true))
	if src.ImportDeclList != nil {
		w("%s\n", src.ImportDeclList.Source(true))
	}

	vars := map[*gc.VarDeclNode]string{}
	xvars := map[string]*gc.VarDeclNode{}
	funcs := map[string]struct{}{}
	initFuncs := map[string]*gc.FunctionDeclNode{}
	initNum := 0
	for l := src.TopLevelDeclList; l != nil; l = l.List {
		switch x := l.TopLevelDecl.(type) {
		case *gc.FunctionDeclNode:
			switch nm := x.FunctionName.IDENT.Src(); {
			case nm == "__ccgo_fp":
				// nop
			case nm == "main":
				// nop
			case nm == "init":
				// nop
			default:
				funcs[nm] = struct{}{}
			}
		}
	}
	var a []string
	for l := src.TopLevelDeclList; l != nil; l = l.List {
		switch x := l.TopLevelDecl.(type) {
		case *gc.VarDeclNode:
			if x.LPAREN.IsValid() {
				w("%s\n\n", x.Source(true))
				break
			}

			switch y := x.VarSpec.(type) {
			case *gc.VarSpecNode:
				nm := y.IDENT.Src()
				if !strings.HasPrefix(nm, "x_") && !strings.HasPrefix(nm, "s_") {
					w("%s\n\n", x.Source(true))
					break
				}

				vars[x] = nm
				xvars[nm] = x
			default:
				w("%s\n\n", x.Source(true))
			}
		case *gc.ConstDeclNode:
			w("%s\n\n", x.Source(true))
		case *gc.TypeDeclNode:
			w("%s\n\n", x.Source(true))
		case *gc.FunctionDeclNode:
			switch nm := x.FunctionName.IDENT.Src(); {
			case nm == "__ccgo_fp":
				w("%s\n\n", x.Source(true))
				continue
			case nm == "main":
				// nop
			case nm == "init":
				s := x.Source(true)
				initNum++
				nm := fmt.Sprintf("%s%v", nm, initNum)
				initFuncs[nm] = x
				ix := strings.Index(s, "func init")
				// func init
				head := s[:ix]
				tail := s[ix+9:]
				tail = rename(tail, funcs)
				w("%sfunc (qbe *_QBE) init%v%s\n\n", head, initNum, tail)
			default:
				s := x.Source(true)
				ix := strings.Index(s, "{")
				// func foo(tls *libc.TLS... {
				head := s[:ix]
				head = strings.Replace(head, "(tls *libc.TLS", "(tls *libc.TLS, qbe *_QBE", 1)
				tail := s[ix:]
				tail = rename(tail, funcs)
				w("%s%s\n\n", head, tail)

			}
		default:
			fail(1, "%T", x)
		}
	}

	w("\n\ntype _QBE struct{\n")
	w("mallocs map[uintptr]struct{}\n")
	w("stderr io.Writer\n")
	w("r io.ByteScanner\n")
	w("w io.Writer\n")
	a = a[:0]
	for k := range xvars {
		a = append(a, k)
	}
	slices.Sort(a)
	initializers := map[string]gc.Node{}
	for _, nm := range a {
		vd := xvars[nm]
		vs := vd.VarSpec.(*gc.VarSpecNode)
		switch {
		case vs.TypeNode != nil:
			w("%s %s\n", nm, vs.TypeNode.Source(true))
			if vs.ExpressionList != nil {
				fail(1, "TODO")
			}
		default:
			switch x := vs.ExpressionList.Expression.(type) {
			case *gc.CompositeLitNode:
				initializers[nm] = x
				w("%s %s\n", nm, x.LiteralType.Source(true))
			case *gc.PrimaryExprNode:
				initializers[nm] = x
				w("%s %s\n", nm, primaryExprType(x))
			case *gc.OperandNode:
				if x.OperandName != nil {
					initializers[nm] = x
					w("%s %s\n", nm, x.OperandName.Source(true))
					break
				}

				if x.TypeArgs != nil {
					fail(1, "%T\n%s", x, x.Source(true))
				}

				if x.LiteralValue != nil {
					fail(1, "%T\n%s", x, x.Source(true))
				}

				fail(1, "TODO")
			default:
				fail(1, "%T\n%s", x, x.Source(true))
			}

		}
	}
	w("}\n\n")
	w("func newQBE(pinner *runtime.Pinner) (qbe *_QBE) {\n")
	w("qbe = &_QBE{mallocs: map[uintptr]struct{}{}}\n")
	w("pinner.Pin(qbe)\n")
	a = a[:0]
	for k := range initializers {
		a = append(a, k)
	}
	slices.Sort(a)
	for _, nm := range a {
		w("qbe.%s = %s\n", nm, rename(initializers[nm].Source(true), funcs))
	}
	a = a[:0]
	for k := range initFuncs {
		a = append(a, k)
	}
	slices.Sort(a)
	for _, nm := range a {
		w("qbe.%s()\n", nm)
	}
	w("return qbe")
	w("}\n")

	if err := os.WriteFile(fn, buf.Bytes(), 0660); err != nil {
		fail(1, "%v", err)
	}

	shell(gsed, "-i.bak",
		"-e", `s/x_err(tls/_err(tls/g`,
		"-e", `s/func _err(/func x_err(/g`,
		"-e", `s/x_die_(tls/_die_(tls/g`,
		"-e", `s/func _die_(/func x_die_(/g`,
		fn)
}

var (
	re  = regexp.MustCompile(`\b[sx]_[a-zA-Z0-9_]+\b`)
	re2 = regexp.MustCompile(`\b[sx]_[a-zA-Z0-9_]+\b\(tls`)
	re3 = regexp.MustCompile(`}\)\)\)\(tls\b`)
)

func rename(s string, funcs map[string]struct{}) string {
	s = re.ReplaceAllStringFunc(s, func(s string) string {
		if _, ok := funcs[s]; !ok {
			return "qbe." + s
		}

		return s
	})
	s = re2.ReplaceAllStringFunc(s, func(s string) string {
		return s + ", qbe"
	})
	return re3.ReplaceAllStringFunc(s, func(s string) string {
		return s + ", qbe"
	})
}

func primaryExprType(n *gc.PrimaryExprNode) string {
	if n.Postfix != nil {
		return n.PrimaryExpr.Source(true)
	}

	switch x := n.PrimaryExpr.(type) {
	default:
		fail(1, "%T", x)
	}
	panic("unrechable")
}
