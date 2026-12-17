GO ?= go
PKG := ./...

.PHONY: fmt fmt-check vet test check build-example run clean

fmt:
	$(GO) fmt $(PKG)

fmt-check:
	@test -z "$$(gofmt -l .)" || (echo "gofmt needs to be run on:" && gofmt -l . && exit 1)

vet:
	$(GO) vet $(PKG)

test:
	$(GO) test $(PKG)

# 提交前完整校验
check: fmt-check vet test

build-example:
	$(GO) build -o bin/showcase ./examples/showcase

run:
	$(GO) run ./examples/showcase

clean:
	rm -rf bin
