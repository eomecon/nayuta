XGO ?= xgo
# mygo installs into $(go env GOPATH)/bin, which is often not on PATH.
MYGO ?= $(shell command -v mygo 2>/dev/null || echo "$$(go env GOPATH 2>/dev/null)/bin/mygo")

.PHONY: build cli desktop dist test check tidy clean

build: cli desktop

cli:
	$(XGO) build -o bin/nayuta ./cmd/nayuta

desktop:
	$(XGO) build -o bin/nayuta-spike ./app

# dist pre-generates xgo_autogen.go because mygo build drives the plain
# go toolchain, which reads only the generated files; GOROOT is dropped
# because a stale gvm GOROOT breaks the go toolchain mix.
dist:
	env -u GOROOT $(XGO) go ./app ./internal/...
	cd app && env -u GOROOT $(MYGO) build -skip-notarize

test:
	$(XGO) test ./internal/...

check:
	$(XGO) go -t ./...

tidy:
	$(XGO) mod tidy

clean:
	rm -rf bin
	$(XGO) clean
