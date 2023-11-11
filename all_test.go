// Copyright 2023 The libqbe-go Authors. All rights reserved.
// Use of the source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package libqbe // import "modernc.org/libqbe"

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"unsafe"

	"github.com/pmezard/go-difflib/difflib"
	cc4 "modernc.org/cc/v4"
	_ "modernc.org/ccgo/v3/lib"
	_ "modernc.org/ccgo/v4/lib"
	_ "modernc.org/gc/v3"
	"modernc.org/libc"
	"modernc.org/libc/stdlib"
)

var (
	goos       = runtime.GOOS
	goarch     = runtime.GOARCH
	gomaxprocs = runtime.GOMAXPROCS(-1)
	cc         string
	re         *regexp.Regexp

	oRE  = flag.String("re", "", "")
	oTrc = flag.Bool("trc", false, "")
)

func init() {
	cfg, err := cc4.NewConfig(goos, goarch)
	if err != nil {
		panic(err)
	}

	cc = cfg.CC
}

func TestMain(m *testing.M) {
	flag.Parse()
	if s := *oRE; s != "" {
		re = regexp.MustCompile(s)
	}
	rc := m.Run()
	os.Exit(rc)
}

func Test0(t *testing.T) {
	t.Logf("using C compiler at %s", cc)
	temp := t.TempDir()
	tls := libc.NewTLS()

	defer tls.Close()

	err := filepath.WalkDir(filepath.Join("testdata"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() || !strings.HasSuffix(path, ".ssa") {
			return nil
		}

		out, err := test0(tls, temp, path, "", nil)
		if err != nil {
			t.Error(err)
			return nil
		}

		t.Logf("%s", out)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func test0(tls *libc.TLS, temp, path, driver string, args []string) (out []byte, err error) {
	ofn := filepath.Join(temp, "out.s")
	cOfn, err := libc.CString(ofn)
	if cOfn == 0 || err != nil {
		return nil, fmt.Errorf("OOM: err=%v", err)
	}

	defer libc.Xfree(tls, cOfn)

	cPath, err := libc.CString(path)
	if cPath == 0 || err != nil {
		return nil, fmt.Errorf("OOM: err=%v", err)
	}

	defer libc.Xfree(tls, cPath)

	argv := libc.Xcalloc(tls, 2, stdlib.Size_t(unsafe.Sizeof(uintptr(0))))
	*(*uintptr)(unsafe.Pointer(argv)) = cPath
	q := newQBE()
	// q.s_dbg = 1
	// q.x_debug['P'] = 1 /* parsing */
	// q.x_debug['M'] = 1 /* memory optimization */
	// q.x_debug['N'] = 1 /* ssa construction */
	// q.x_debug['C'] = 1 /* copy elimination */
	// q.x_debug['F'] = 1 /* constant folding */
	// q.x_debug['A'] = 1 /* abi lowering */
	// q.x_debug['I'] = 1 /* instruction selection */
	// q.x_debug['L'] = 1 /* liveness */
	// q.x_debug['S'] = 1 /* spilling */
	// q.x_debug['R'] = 1 /* reg. allocation */
	if err := q.main(tls, 1, argv, cOfn, 0); err != nil {
		return nil, fmt.Errorf("FAIL err=%v", err)
	}

	bin := filepath.Join(temp, "a.out")
	os.Remove(bin)
	compileArgs := []string{"-o", bin, ofn}
	if driver != "" {
		compileArgs = append(compileArgs, driver)
	}
	if out, err = exec.Command(cc, compileArgs...).CombinedOutput(); err != nil {
		s, _ := os.ReadFile(ofn)
		var d []byte
		if driver != "" {
			d, _ = os.ReadFile(driver)
		}
		return nil, fmt.Errorf("compiling %s:\n---- %s\n%s\n---- %s\n%s\n----\nout=%s FAIL err=%v", ofn, ofn, s, driver, d, out, err)
	}

	return exec.Command(bin, args...).CombinedOutput()
}

func TestExec(t *testing.T) {
	t.Logf("using C compiler at %s", cc)
	tempDir := t.TempDir()
	tls := libc.NewTLS()
	blacklist := map[string]struct{}{
		//TODO
		"abi8.ssa":   {},
		"double.ssa": {},
		"mandel.ssa": {},
		"puts10.ssa": {},
	}
	var files, ok int
	dir := filepath.Join("internal", "test")
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		base := filepath.Base(path)

		if info.IsDir() || strings.HasPrefix(base, "_") {
			return nil
		}

		switch {
		case re != nil:
			if !re.MatchString(path) {
				return nil
			}
		default:
			if _, ok := blacklist[base]; ok {
				return nil
			}
		}

		files++
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		switch filepath.Ext(path) {
		case ".ssa":
			if *oTrc {
				fmt.Printf("%s\n", path)
			}

			driver, want := extractDriverAndOutput(b)
			// trc("driver=%s", driver)
			// trc("want=%s", want)
			driverPath := filepath.Join(tempDir, "driver.c")
			switch {
			case len(driver) == 0:
				driverPath = ""
			default:
				if err := os.WriteFile(driverPath, []byte(driver), 0660); err != nil {
					t.Logf("driver=%s", driver)
					return fmt.Errorf("failed to write driver.c: %v", err)
				}
			}

			out, err := test0(tls, tempDir, path, driverPath, []string{"a", "b", "c"})
			if err != nil {
				t.Error(err)
				return nil
			}

			// trc("out=%s", out)
			if len(out) != 0 && len(want) == 0 {
				t.Errorf("%s: unexpected output: %s", path, out)
				return nil
			}

			if len(want) != 0 {
				g, e := string(out), want
				g = strings.ReplaceAll(g, "\r", "")
				e = strings.ReplaceAll(e, "\r", "")
				switch {
				case strings.Contains(e, " #\n"):
					a := strings.Split(e, "\n")
					for i, v := range a {
						a[i] = v[:len(v)-1]
					}
					e = strings.Join(a, "\n")
				}
				if strings.HasSuffix(g, "\n") {
					g = g[:len(g)-1]
				}
				if g != e {
					diff := difflib.UnifiedDiff{
						A:        difflib.SplitLines(e),
						B:        difflib.SplitLines(g),
						FromFile: path + ".expect",
						ToFile:   path + ".got",
						Context:  3,
					}
					text, _ := difflib.GetUnifiedDiffString(diff)
					t.Errorf("%v: output differs:\n%s\n---- x.c\n%s", path, text, out)
					return nil
				}
			}

			ok++
			return nil
		}
		return nil
	})
	t.Logf("files %v, ok %v", files, ok)
	if err != nil {
		t.Fatal(err)
	}
}

func extractDriverAndOutput(b []byte) (d, o string) {
	a := strings.Split(strings.TrimSpace(string(b)), "\n")
	var driver, output []string
	var p *[]string
	for _, line := range a {
		if !strings.HasPrefix(line, "#") {
			continue
		}

		switch {
		case strings.HasPrefix(line, "# >>> driver"):
			p = &driver
		case strings.HasPrefix(line, "# >>> output"):
			p = &output
		case strings.HasPrefix(line, "# <<<"):
			p = nil
		default:
			if p != nil {
				*p = append(*p, line[2:])
			}
		}
	}
	return strings.Join(driver, "\n"), strings.Join(output, "\n")
}
