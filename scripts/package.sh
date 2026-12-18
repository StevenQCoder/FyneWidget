#!/usr/bin/env bash
# 跨平台预览程序打包脚本：把 bin/ 下已构建的可执行文件封装为各平台可分发的安装包。
#
# 用法: ./scripts/package.sh <os> <arch> [version]
#   os    : darwin | linux | windows
#   arch  : amd64  | arm64
#   version: 版本号（默认 v0.1.0，写入包名与 Info.plist）
#
# 产物（dist/）:
#   darwin  -> TriwinFyneWidget Preview.app
#   linux   -> preview-linux-<arch>-<version>.tar.gz
#   windows -> preview-windows-<arch>-<version>.zip
set -euo pipefail

APP_NAME="preview"
APP_TITLE="TriwinFyneWidget Preview"
BUNDLE_ID="com.triwin.triwinfywidget.preview"
OS="${1:?用法: package.sh <os> <arch> [version]}"
ARCH="${2:?用法: package.sh <os> <arch> [version]}"
VERSION="${3:-v0.1.0}"

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
BIN="$ROOT/bin"
DIST="$ROOT/dist"

EXE=""
[ "$OS" = "windows" ] && EXE=".exe"

SRC="$BIN/${APP_NAME}-${OS}-${ARCH}${EXE}"
[ -f "$SRC" ] || {
  echo "缺少可执行文件: $SRC（先运行 make build-${OS}-${ARCH}）" >&2
  exit 1
}

mkdir -p "$DIST"

case "$OS" in
  darwin)
    APP="$DIST/${APP_TITLE}.app"
    rm -rf "$APP"
    mkdir -p "$APP/Contents/MacOS"
    cp "$SRC" "$APP/Contents/MacOS/$APP_NAME"
    chmod +x "$APP/Contents/MacOS/$APP_NAME"
    cat > "$APP/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleName</key><string>${APP_TITLE}</string>
	<key>CFBundleDisplayName</key><string>${APP_TITLE}</string>
	<key>CFBundleIdentifier</key><string>${BUNDLE_ID}</string>
	<key>CFBundleVersion</key><string>${VERSION}</string>
	<key>CFBundleShortVersionString</key><string>${VERSION}</string>
	<key>CFBundleExecutable</key><string>${APP_NAME}</string>
	<key>CFBundlePackageType</key><string>APPL</string>
	<key>NSHighResolutionCapable</key><true/>
</dict>
</plist>
EOF
    # 本地分发用 ad-hoc 签名，规避 Gatekeeper 对未签名应用的拦截（无签名环境则跳过）
    if command -v codesign >/dev/null 2>&1; then
      codesign --force --sign - "$APP" >/dev/null 2>&1 || true
    fi
    echo "✓ $APP"
    ;;
  linux)
    TARBALL="$DIST/${APP_NAME}-${OS}-${ARCH}-${VERSION}.tar.gz"
    STAGE="$DIST/${APP_NAME}-${OS}-${ARCH}"
    rm -rf "$STAGE"
    mkdir -p "$STAGE"
    cp "$SRC" "$STAGE/$APP_NAME"
    chmod +x "$STAGE/$APP_NAME"
    tar -czf "$TARBALL" -C "$DIST" "$(basename "$STAGE")"
    rm -rf "$STAGE"
    echo "✓ $TARBALL"
    ;;
  windows)
    ZIP="$DIST/${APP_NAME}-${OS}-${ARCH}-${VERSION}.zip"
    command -v zip >/dev/null 2>&1 || { echo "缺少 zip 命令（Windows 打包需要）" >&2; exit 1; }
    cp "$SRC" "$DIST/${APP_NAME}.exe"
    (cd "$DIST" && zip -q -r "$(basename "$ZIP")" "${APP_NAME}.exe")
    rm -f "$DIST/${APP_NAME}.exe"
    echo "✓ $ZIP"
    ;;
  *)
    echo "不支持的 OS: $OS（支持 darwin|linux|windows）" >&2
    exit 1
    ;;
esac
