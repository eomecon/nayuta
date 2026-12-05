XGO ?= xgo
# mygo runs through the tool directive in go.mod, so no PATH setup is
# needed; GOROOT is dropped because a stale gvm GOROOT breaks the go
# toolchain mix.
MYGO ?= env -u GOROOT go tool mygo

.PHONY: build cli desktop dist test check tidy clean

build: cli desktop

cli:
	$(XGO) build -o bin/nayuta ./cmd/nayuta

desktop:
	$(XGO) build -o bin/nayuta-spike ./app

# dist pre-generates xgo_autogen.go because mygo build drives the plain
# go toolchain, which reads only the generated files.
dist:
	env -u GOROOT $(XGO) go ./app ./internal/...
	cd app && $(MYGO) build -skip-notarize

test:
	$(XGO) test ./internal/...

check:
	$(XGO) go -t ./...

tidy:
	$(XGO) mod tidy

clean:
	rm -rf bin
	$(XGO) clean
