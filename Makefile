# make builds pfm for this machine. make dist builds every platform into dist/.
PLATFORMS = darwin/arm64 darwin/amd64 linux/arm64 linux/amd64 windows/arm64 windows/amd64

pfm:
	go build

test:
	go test ./...

dist:
	rm -rf dist
	for t in $(PLATFORMS); do \
		os=$${t%/*}; arch=$${t#*/}; \
		name=pfm-$$(echo $$os | sed s/darwin/macos/)-$$arch; \
		[ $$os = windows ] && name=$$name.exe; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -ldflags '-s -w' -o dist/$$name; \
	done

.PHONY: pfm test dist
