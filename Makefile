GO ?= go

.PHONY: build cli desktop run tidy vet test clean

build: cli desktop

cli:
	$(GO) build -o bin/nayuta ./cmd/nayuta

desktop:
	$(GO) build -o bin/nayuta-spike ./app

run:
	$(GO) run ./app

tidy:
	$(GO) mod tidy

vet:
	$(GO) vet ./...

test:
	$(GO) test ./...

clean:
	rm -rf bin
