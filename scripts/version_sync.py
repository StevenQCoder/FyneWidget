#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""项目版本号一致性检测与同步工具。

用法：
    python3 scripts/version_sync.py check [--root PATH]
    python3 scripts/version_sync.py fix   [--root PATH]

规则说明见 docs/version-rules.md。核心约束：
- 每个版本维度只有一个事实源（配置文件 / 包管理文件 / 源码常量）；
- 目标位置使用带命名分组 version 的精确正则，每条规则必须且只能命中 1 处；
- 只替换 version 分组覆盖的字符，不改动周围文本、格式与其他配置项；
- 先完整校验全部规则，再原子写回；任何规则失效时退出码为 2 且不修改任何文件。
"""
from __future__ import annotations

import argparse
import os
import re
import stat
import sys
import tempfile
from dataclasses import dataclass
from pathlib import Path
from typing import Iterable

SEMVER = r"\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.-]+)?"
VSEMVER = r"v" + SEMVER
GOVER = r"\d+\.\d+(?:\.\d+)?"


@dataclass(frozen=True)
class SourceSpec:
    path: str
    pattern: re.Pattern[str]
    description: str


@dataclass(frozen=True)
class TargetSpec:
    path: str
    pattern: re.Pattern[str]
    form: str
    description: str
    count: int = 1


@dataclass(frozen=True)
class Track:
    name: str
    title: str
    source: SourceSpec
    targets: tuple[TargetSpec, ...]


def _compile(pattern: str) -> re.Pattern[str]:
    return re.compile(pattern, re.MULTILINE)


TRACKS: tuple[Track, ...] = (
    Track(
        name="project",
        title="组件库发布版本",
        source=SourceSpec(
            path="Makefile",
            pattern=_compile(r"^VERSION[ \t]*\?=[ \t]*(?P<version>" + VSEMVER + r")[ \t]*\r?$"),
            description="Makefile 中的默认 VERSION 变量（可被命令行覆盖）",
        ),
        targets=(
            TargetSpec(
                path="scripts/package.sh",
                pattern=_compile(r"^(#   version: 版本号（默认 )(?P<version>" + VSEMVER + r")(，写入包名与 Info\.plist）)[ \t]*\r?$"),
                form="exact",
                description="打包脚本默认版本注释",
            ),
            TargetSpec(
                path="scripts/package.sh",
                pattern=_compile(r'^(VERSION="\$\{3:-)(?P<version>' + VSEMVER + r')(\}")[ \t]*\r?$'),
                form="exact",
                description="打包脚本第三参数缺省回退版本",
            ),
            TargetSpec(
                path="docs/preview-build.md",
                pattern=_compile(r"(dist/preview-linux-amd64-)(?P<version>" + VSEMVER + r")(\.tar\.gz)"),
                form="exact",
                description="Linux 打包产物示例名",
            ),
            TargetSpec(
                path="docs/preview-build.md",
                pattern=_compile(r"(dist/preview-windows-amd64-)(?P<version>" + VSEMVER + r")(\.zip)"),
                form="exact",
                description="Windows 打包产物示例名",
            ),
            TargetSpec(
                path=".github/ISSUE_TEMPLATE/bug_report.yml",
                pattern=_compile(r"^(\s*placeholder:\s*)(?P<version>" + VSEMVER + r")(\s+或 commit hash)[ \t]*\r?$"),
                form="exact",
                description="Issue 模板组件库版本占位示例",
            ),
        ),
    ),
    Track(
        name="go",
        title="Go 工具链最低版本",
        source=SourceSpec(
            path="go.mod",
            pattern=_compile(r"^go[ \t]+(?P<version>" + GOVER + r")[ \t]*\r?$"),
            description="根模块 go.mod 的 go 指令",
        ),
        targets=(
            TargetSpec(
                path="README.md",
                pattern=_compile(r"(Go-)(?P<version>" + GOVER + r")(%2B-)"),
                form="go_min",
                description="README Go 徽章（URL 编码 + 号）",
            ),
            TargetSpec(
                path="README.md",
                pattern=_compile(r"(?m)^(- Go )(?P<version>" + GOVER + r")( 及以上)[ \t]*\r?$"),
                form="go_min",
                description="README 环境要求条目",
            ),
            TargetSpec(
                path="CONTRIBUTING.md",
                pattern=_compile(r"^(\s*-\s*Go\s+)(?P<version>" + GOVER + r")(\s+及以上（)"),
                form="go_min",
                description="CONTRIBUTING 最低 Go 版本",
            ),
            TargetSpec(
                path="CONTRIBUTING.md",
                pattern=_compile(r"(`go\.mod` 声明 `go )(?P<version>" + GOVER + r")(`）)"),
                form="go_full",
                description="CONTRIBUTING 引用的 go.mod 声明版本",
            ),
            TargetSpec(
                path="docs/preview-build.md",
                pattern=_compile(r"(- \*\*语言\*\*：Go ≥ )(?P<version>" + GOVER + r")(（)"),
                form="go_min",
                description="预览构建文档最低 Go 版本",
            ),
            TargetSpec(
                path="docs/preview-build.md",
                pattern=_compile(r"(`go\.mod` 声明 `go )(?P<version>" + GOVER + r")(`）)"),
                form="go_full",
                description="预览构建文档引用的 go.mod 声明版本",
            ),
            TargetSpec(
                path="site/guide/quick-start.md",
                pattern=_compile(r"^(\| Go \| ≥ )(?P<version>" + GOVER + r")( \|)[ \t]*\r?$"),
                form="go_min",
                description="文档站快速开始环境要求表",
            ),
            TargetSpec(
                path=".github/ISSUE_TEMPLATE/bug_report.yml",
                pattern=_compile(r"(/ Go )(?P<version>" + GOVER + r")( / Fyne )"),
                form="go_min",
                description="Issue 模板运行环境 Go 版本占位示例",
            ),
            TargetSpec(
                path="examples/preview/previews_b.go",
                pattern=_compile(r'(Label:\s*"Go 版本",\s*Value:\s*"go)(?P<version>' + GOVER + r')(")'),
                form="go_full",
                description="预览页运行环境信息 Go 版本展示值",
            ),
        ),
    ),
    Track(
        name="fyne",
        title="Fyne 依赖版本",
        source=SourceSpec(
            path="go.mod",
            pattern=_compile(r"^[ \t]*fyne\.io/fyne/v2[ \t]+(?P<version>" + VSEMVER + r")(?:[ \t]+//.*)?[ \t]*\r?$"),
            description="根模块 go.mod 中 fyne.io/fyne/v2 依赖版本",
        ),
        targets=(
            TargetSpec(
                path="README.md",
                pattern=_compile(r"(Fyne-)(?P<version>" + VSEMVER + r")(-blue)"),
                form="exact",
                description="README Fyne 徽章",
            ),
            TargetSpec(
                path="README.md",
                pattern=_compile(r"^(\s*-\s*Fyne\s+)(?P<version>" + VSEMVER + r")(\s*（`go\.mod` 声明)"),
                form="exact",
                description="README 环境要求条目",
            ),
            TargetSpec(
                path="CONTRIBUTING.md",
                pattern=_compile(r"^(\s*-\s*Fyne\s+)(?P<version>" + VSEMVER + r")(\s*（由 `go\.mod` 锁定）)"),
                form="exact",
                description="CONTRIBUTING 环境要求条目",
            ),
            TargetSpec(
                path="docs/preview-build.md",
                pattern=_compile(r"(- \*\*GUI 框架\*\*：Fyne `fyne\.io/fyne/v2 )(?P<version>" + VSEMVER + r")(`)"),
                form="exact",
                description="预览构建文档依赖列表",
            ),
            TargetSpec(
                path="site/guide/quick-start.md",
                pattern=_compile(r"^(\| Fyne \| )(?P<version>" + VSEMVER + r")(（`go\.mod` 已声明)"),
                form="exact",
                description="文档站快速开始环境要求表",
            ),
            TargetSpec(
                path=".github/ISSUE_TEMPLATE/bug_report.yml",
                pattern=_compile(r"(/ Fyne )(?P<version>" + VSEMVER + r")( / 1920×1080)"),
                form="exact",
                description="Issue 模板运行环境 Fyne 版本占位示例",
            ),
            TargetSpec(
                path="examples/preview/previews_b.go",
                pattern=_compile(r'(Label:\s*"Fyne 版本",\s*Value:\s*")(?P<version>' + VSEMVER + r')(")'),
                form="exact",
                description="预览页运行环境信息 Fyne 版本展示值",
            ),
        ),
    ),
    Track(
        name="mcp",
        title="MCP 服务器版本",
        source=SourceSpec(
            path="ai/mcp/main.go",
            pattern=_compile(r'^\tserverVersion\s*=\s*"(?P<version>' + SEMVER + r')"[ \t]*\r?$'),
            description="MCP 服务器 serverVersion 常量",
        ),
        targets=(
            TargetSpec(
                path="ai/mcp/data/build-data.mjs",
                pattern=_compile(r"(version:\s*')(?P<version>" + SEMVER + r")(')"),
                form="exact",
                description="MCP 组件数据生成脚本写入的版本",
            ),
            TargetSpec(
                path="ai/mcp/data/components.json",
                pattern=_compile(r'^(  "version": ")(?P<version>' + SEMVER + r')(",[ \t]*\r?)$'),
                form="exact",
                description="MCP 组件数据顶层 version 字段",
            ),
        ),
    ),
)


def go_forms(raw: str) -> dict[str, str]:
    parts = raw.split(".")
    if len(parts) == 2:
        full = raw + ".0"
        minimum = raw
    else:
        full = raw
        minimum = f"{parts[0]}.{parts[1]}" if parts[2] == "0" else raw
    return {
        "min": minimum,
        "full": full,
        "badge": minimum + "%2B",
        "prefixed": "go" + full,
    }


def resolve_expected(track: str, form: str, raw: str) -> str:
    if form == "exact":
        return raw
    if track != "go":
        raise ValueError(f"未知格式 {form!r}（版本维度 {track}）")
    forms = go_forms(raw)
    if form == "go_min":
        return forms["min"]
    if form == "go_full":
        return forms["full"]
    if form == "go_prefixed":
        return forms["prefixed"]
    if form == "go_badge":
        return forms["badge"]
    raise ValueError(f"未知格式 {form!r}")


@dataclass(frozen=True)
class Edit:
    track: str
    file: str
    line: int
    start: int
    end: int
    old: str
    new: str
    description: str


@dataclass(frozen=True)
class Finding:
    track: str
    file: str
    line: int
    old: str
    new: str
    description: str

    def render(self) -> str:
        return (
            f"[{self.track}] {self.file}:{self.line}: "
            f"当前 {self.old}，期望 {self.new}（{self.description}）"
        )


@dataclass
class ScanResult:
    errors: list[str]
    findings: list[Finding]
    edits: dict[str, list[Edit]]
    checked_targets: int


def read_text(path: Path) -> str:
    with open(path, "r", encoding="utf-8", newline="") as f:
        return f.read()


def line_number(text: str, offset: int) -> int:
    return text.count("\n", 0, offset) + 1


def load_text(root: Path, rel: str, errors: list[str]) -> str | None:
    path = root / rel
    if not path.is_file():
        errors.append(f"{rel}: 文件不存在")
        return None
    try:
        return read_text(path)
    except (OSError, UnicodeDecodeError) as exc:
        errors.append(f"{rel}: 无法读取 UTF-8 文本（{exc}）")
        return None


def scan(root: Path, tracks: Iterable[Track] = TRACKS) -> ScanResult:
    errors: list[str] = []
    findings: list[Finding] = []
    edits: dict[str, list[Edit]] = {}
    checked_targets = 0
    file_cache: dict[str, str | None] = {}

    def get_text(rel: str) -> str | None:
        if rel not in file_cache:
            file_cache[rel] = load_text(root, rel, errors)
        return file_cache[rel]

    for track in tracks:
        source_text = get_text(track.source.path)
        if source_text is None:
            continue
        matches = list(track.source.pattern.finditer(source_text))
        if len(matches) != 1:
            errors.append(
                f"{track.source.path}: 版本源 [{track.name}] 命中 {len(matches)} 处，期望恰好 1 处"
            )
            continue
        raw = matches[0].group("version")
        if not raw:
            errors.append(f"{track.source.path}: 版本源 [{track.name}] 的 version 分组为空")
            continue

        for target in track.targets:
            checked_targets += 1
            text = get_text(target.path)
            if text is None:
                continue
            target_matches = list(target.pattern.finditer(text))
            if len(target_matches) != target.count:
                errors.append(
                    f"{target.path}: 同步位置 [{track.name}] {target.description} "
                    f"命中 {len(target_matches)} 处，期望 {target.count} 处"
                )
                continue
            try:
                expected = resolve_expected(track.name, target.form, raw)
            except ValueError as exc:
                errors.append(f"{target.path}: {exc}")
                continue
            for m in target_matches:
                start, end = m.span("version")
                old = text[start:end]
                if old == expected:
                    continue
                line = line_number(text, start)
                finding = Finding(track.name, target.path, line, old, expected, target.description)
                findings.append(finding)
                edits.setdefault(target.path, []).append(
                    Edit(track.name, target.path, line, start, end, old, expected, target.description)
                )

    for rel, file_edits in edits.items():
        ordered = sorted(file_edits, key=lambda e: e.start)
        for prev, cur in zip(ordered, ordered[1:]):
            if prev.end > cur.start:
                errors.append(
                    f"{rel}:{cur.line}: 同步规则区间重叠（{prev.description} 与 {cur.description}）"
                )

    return ScanResult(errors=errors, findings=findings, edits=edits, checked_targets=checked_targets)


def apply_text(text: str, edits: list[Edit]) -> str:
    result = text
    for edit in sorted(edits, key=lambda e: e.start, reverse=True):
        if result[edit.start:edit.end] != edit.old:
            raise RuntimeError(
                f"{edit.file}:{edit.line}: 原文已变更，拒绝覆盖（期望 {edit.old!r}，实际 {result[edit.start:edit.end]!r}）"
            )
        result = result[:edit.start] + edit.new + result[edit.end:]
    return result


def atomic_write(path: Path, text: str) -> None:
    mode = stat.S_IMODE(path.stat().st_mode)
    fd, tmp_name = tempfile.mkstemp(prefix=f".{path.name}.", suffix=".tmp", dir=str(path.parent))
    try:
        with os.fdopen(fd, "w", encoding="utf-8", newline="") as f:
            f.write(text)
            f.flush()
            os.fsync(f.fileno())
        os.chmod(tmp_name, mode)
        os.replace(tmp_name, path)
    except BaseException:
        try:
            os.unlink(tmp_name)
        except OSError:
            pass
        raise


def print_errors(errors: list[str]) -> None:
    for err in errors:
        print(f"规则错误: {err}", file=sys.stderr)


def cmd_check(root: Path) -> int:
    result = scan(root)
    if result.errors:
        print_errors(result.errors)
        return 2
    if result.findings:
        for finding in result.findings:
            print(f"不一致: {finding.render()}")
        print(f"共发现 {len(result.findings)} 处版本号不一致。运行 `python3 scripts/version_sync.py fix` 同步。")
        return 1
    print(
        f"OK: 版本号一致（{len(TRACKS)} 个版本源，"
        f"{result.checked_targets} 个同步位置）"
    )
    return 0


def cmd_fix(root: Path) -> int:
    result = scan(root)
    if result.errors:
        print_errors(result.errors)
        print("已中止：未修改任何文件。", file=sys.stderr)
        return 2
    if not result.findings:
        print("无需修改：所有版本号一致。")
        return 0

    pending: list[tuple[str, str]] = []
    for rel in sorted(result.edits):
        path = root / rel
        try:
            original = read_text(path)
            updated = apply_text(original, result.edits[rel])
        except (OSError, UnicodeDecodeError, RuntimeError) as exc:
            print(f"规则错误: {rel}: {exc}", file=sys.stderr)
            print("已中止：未修改任何文件。", file=sys.stderr)
            return 2
        pending.append((rel, updated))

    for rel, updated in pending:
        atomic_write(root / rel, updated)

    for finding in result.findings:
        print(f"修正: {finding.render()}")

    verify = scan(root)
    if verify.errors or verify.findings:
        for err in verify.errors:
            print(f"规则错误: {err}", file=sys.stderr)
        for finding in verify.findings:
            print(f"复检不一致: {finding.render()}", file=sys.stderr)
        return 2
    print(f"完成：已修正 {len(result.findings)} 处版本号不一致。")
    return 0


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="检测并同步项目内各版本号出现位置")
    parser.add_argument(
        "command",
        nargs="?",
        default="check",
        choices=("check", "fix"),
        help="check 只检测；fix 按事实源同步修正（默认 check）",
    )
    parser.add_argument(
        "--root",
        default=str(Path(__file__).resolve().parent.parent),
        help="仓库根目录（默认脚本上级目录）",
    )
    args = parser.parse_args(argv)
    root = Path(args.root).resolve()
    if not root.is_dir():
        print(f"规则错误: 根目录不存在: {root}", file=sys.stderr)
        return 2
    if args.command == "fix":
        return cmd_fix(root)
    return cmd_check(root)


if __name__ == "__main__":
    sys.exit(main())
