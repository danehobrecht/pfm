# make builds pfm for this machine. make audit runs every check.
# make dist builds pfm for every platform into dist/, and dist/web/ for the web page.

# pfm also turns on the git hook in .githooks/, which runs make audit before each commit.
pfm:
	go build
	@git config core.hooksPath .githooks || true

# audit takes about 10 seconds: no Go file longer than MAX_LINES, golangci-lint
# with the limits in .golangci.yml, go vet on the web page's part, and the tests. Split a file that is too long
# into smaller ones that each do one thing. The first run builds golangci-lint.
MAX_LINES = 300
audit:
	@wc -l *.go | awk '$$2 != "total" && $$1 > $(MAX_LINES) { print $$2 ": " $$1 " lines, over $(MAX_LINES)"; bad = 1 } END { exit bad }'
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run
	GOOS=js GOARCH=wasm go vet .
	go test ./...

PLATFORMS = darwin/arm64 darwin/amd64 linux/arm64 linux/amd64 windows/arm64 windows/amd64
dist:
	rm -rf dist
	for t in $(PLATFORMS); do \
		os=$${t%/*}; arch=$${t#*/}; \
		name=pfm-$$(echo $$os | sed s/darwin/macos/)-$$arch; \
		[ $$os = windows ] && name=$$name.exe; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags '-s -w' -o dist/$$name || exit 1; \
	done
	mkdir dist/web
	GOOS=js GOARCH=wasm go build -trimpath -ldflags '-s -w' -o dist/web/pfm.wasm
	gzip -9 dist/web/pfm.wasm
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" dist/web/

.PHONY: pfm audit dist
