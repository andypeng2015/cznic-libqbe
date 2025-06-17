# Copyright 2023 The libqbe-go Authors. All rights reserved.
# Use of the source code is governed by a BSD-style
# license that can be found in the LICENSE file.

.PHONY:	all build_all_targets clean dev edit editor generate nuke test work install

all: editor
	golint 2>&1
	staticcheck 2>&1

build_all_targets:
	./build_all_targets.sh
	echo done

clean:
	rm -f log-* cpu.test mem.test *.out go.work* ~/bin/qbe
	make -C c9x.me/qbe/ clean
	go clean

edit:
	@touch log
	@if [ -f "Session.vim" ]; then gvim -S & else gvim -p Makefile c9x.me/qbe/Makefile go.mod builder.json all_test.go generator.go libqbe.go goabi0.go c9x.me/qbe/amd64/goabi0.c & fi

editor:
	gofmt -l -s -w .
	go test -c -o /dev/null
	go build -v -o /dev/null
	go build -o /dev/null generator*.go

generate:
	GO_GENERATE_DIR=$(DIR) go run generator*.go || true
	go build -v
	gofmt -l -s -w *.go
	git status

install:
	rm -f ~/bin/qbe
	make -C c9x.me/qbe PREFIX=$$HOME install

dev:
	echo -n > /tmp/ccgo.log
	GO_GENERATE_DEV=1 go run generator*.go || true
	grep 'TRC\|TODO\|ERRORF\|FAIL' /tmp/ccgo.log || true
	go build -v
	gofmt -l -s -w *.go
	git status

nuke: clean
	rm -rf ./tmp/

test:
	go test -v -timeout 24h

work:
	rm -f go.work*
	go work init
	go work use .
