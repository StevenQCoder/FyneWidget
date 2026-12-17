GO ?= go
PKG := ./...

.PHONY: fmt fmt-check vet test check preview build-preview clean docs-gen docs-check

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

# ui 组件库预览（全 43 组件）
preview:
	$(GO) run ./examples/preview

build-preview:
	$(GO) build -o bin/preview ./examples/preview

clean:
	rm -rf bin

# fyne-components 组件文档生成与自检（依赖仓库根或 docs/ 下的规格书）
docs-gen:
	cd fyne-components && python3 _tools/gen.py

docs-check:
	cd fyne-components && python3 _tools/check.py
