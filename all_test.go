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
	"runtime"
	"strings"
	"testing"
	"unsafe"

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
	rc := m.Run()
	os.Exit(rc)
}

func Test0(t *testing.T) {
	t.Logf("using C compiler: %s", cc)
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

		out, err := test0(tls, temp, path)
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

func test0(tls *libc.TLS, temp, path string) (out []byte, err error) {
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
	if rc := x_main(tls, q, 1, argv, cOfn, 0); rc != 0 {
		return nil, fmt.Errorf("compiling %s: FAIL rc=%v", path, rc)
	}

	bin := filepath.Join(temp, "a.out")
	os.Remove(bin)
	if out, err = exec.Command(cc, "-o", bin, ofn).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("compiling %s: out=%s FAIL err=%v", ofn, out, err)
	}

	return exec.Command(bin).CombinedOutput()
}
