GO ?= go
PKG := ./...

# ---- 跨平台预览程序 ----
APP_NAME      := preview
BIN_DIR       := bin
DIST_DIR      := dist
MAIN_PKG      := ./examples/preview
VERSION       ?= v0.1.0
LDFLAGS       := -s -w
WIN_LDFLAGS   := -s -w -H windowsgui
PACKAGE_SCRIPT := scripts/package.sh

# 目标平台（默认 = 当前系统；交叉构建时命令行覆盖）
GOOS_TARGET   ?= $(shell go env GOOS)
GOARCH_TARGET ?= $(shell go env GOARCH)
CC_TARGET     ?= x86_64-w64-mingw32-gcc
EXE           := $(if $(filter windows,$(GOOS_TARGET)),.exe,)
OUT           := $(BIN_DIR)/$(APP_NAME)-$(GOOS_TARGET)-$(GOARCH_TARGET)$(EXE)

.PHONY: fmt fmt-check vet test check preview run build build-darwin-arm64 build-darwin-amd64 build-linux-amd64 build-windows-amd64 build-all package package-darwin package-linux package-windows package-all clean docs-gen docs-check version-check version-fix version-test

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

# 统一启动入口：任意平台一键运行（需本机 Go 工具链，详见 docs/preview-build.md）
preview run:
	$(GO) run $(MAIN_PKG)

# 构建当前平台可执行文件（bin/ 下，直接执行）
build:
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=1 GOOS=$(GOOS_TARGET) GOARCH=$(GOARCH_TARGET) $(if $(filter windows,$(GOOS_TARGET)),CC=$(CC_TARGET),) $(GO) build -trimpath -ldflags "$(if $(filter windows,$(GOOS_TARGET)),$(WIN_LDFLAGS),$(LDFLAGS))" -o $(OUT) $(MAIN_PKG)
	@echo "✓ $(OUT)"

# 指定平台交叉构建（非本机平台需安装对应交叉工具链，见 docs/preview-build.md）
build-darwin-arm64:
	@$(MAKE) build GOOS_TARGET=darwin GOARCH_TARGET=arm64
build-darwin-amd64:
	@$(MAKE) build GOOS_TARGET=darwin GOARCH_TARGET=amd64
build-linux-amd64:
	@$(MAKE) build GOOS_TARGET=linux GOARCH_TARGET=amd64
build-windows-amd64:
	@$(MAKE) build GOOS_TARGET=windows GOARCH_TARGET=amd64

build-all: build-darwin-arm64 build-darwin-amd64 build-linux-amd64 build-windows-amd64

# 封装为各平台可分发的安装包（dist/）
package: build
	@$(PACKAGE_SCRIPT) $(GOOS_TARGET) $(GOARCH_TARGET) $(VERSION)

package-darwin:
	@$(MAKE) build-darwin-arm64
	@$(PACKAGE_SCRIPT) darwin arm64 $(VERSION)
package-linux:
	@$(MAKE) build-linux-amd64
	@$(PACKAGE_SCRIPT) linux amd64 $(VERSION)
package-windows:
	@$(MAKE) build-windows-amd64
	@$(PACKAGE_SCRIPT) windows amd64 $(VERSION)

package-all: package-darwin package-linux package-windows

clean:
	rm -rf $(BIN_DIR) $(DIST_DIR)

# fyne-components 组件文档生成与自检（依赖仓库根或 docs/ 下的规格书）
docs-gen:
	cd fyne-components && python3 _tools/gen.py

docs-check:
	cd fyne-components && python3 _tools/check.py

# 版本号一致性检测与同步（规则见 docs/version-rules.md）
version-check:
	python3 scripts/version_sync.py check

version-fix:
	python3 scripts/version_sync.py fix

version-test:
	python3 -m unittest discover -s scripts -p 'test_*.py'
