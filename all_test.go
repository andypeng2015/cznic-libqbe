// Copyright 2023 The libqbe-go Authors. All rights reserved.
// Use of the source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package libqbe // import "modernc.org/libqbe"

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"unsafe"

	_ "modernc.org/ccgo/v3/lib"
	_ "modernc.org/ccgo/v4/lib"
	_ "modernc.org/gc/v3"
	"modernc.org/libc"
	"modernc.org/libc/stdlib"
)

var (
	oXTags     = flag.String("xtags", "", "passed as -tags to go build of tests") //TODO
	goos       = runtime.GOOS
	goarch     = runtime.GOARCH
	gomaxprocs = runtime.GOMAXPROCS(-1)
)

func TestMain(m *testing.M) {
	flag.Parse()
	rc := m.Run()
	os.Exit(rc)
}

func Test0(t *testing.T) {
	t.Skip("need ungetc")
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

		return test0(t, tls, temp, path)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func test0(t *testing.T, tls *libc.TLS, temp, path string) error {
	ofn := filepath.Join(temp, "out.s")
	cOfn, err := libc.CString(ofn)
	if cOfn == 0 || err != nil {
		return fmt.Errorf("OOM: err=%v", err)
	}

	defer libc.Xfree(tls, cOfn)

	cPath, err := libc.CString(path)
	if cPath == 0 || err != nil {
		return fmt.Errorf("OOM: err=%v", err)
	}

	defer libc.Xfree(tls, cPath)

	argv := libc.Xcalloc(tls, 2, stdlib.Size_t(unsafe.Sizeof(uintptr(0))))
	*(*uintptr)(unsafe.Pointer(argv)) = cPath
	q := newQBE()
	rc := q.x_main(tls, 1, argv, cOfn, 0)
	trc("rc=%v", rc)
	return nil
}
