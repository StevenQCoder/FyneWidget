#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""scripts/version_sync.py 的单元测试。

运行：python3 -m unittest discover -s scripts -p 'test_*.py' -v
"""
from __future__ import annotations

import os
import shutil
import stat
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

SCRIPT_DIR = Path(__file__).resolve().parent
REPO_ROOT = SCRIPT_DIR.parent
SCRIPT = SCRIPT_DIR / "version_sync.py"
sys.path.insert(0, str(SCRIPT_DIR))

import version_sync as vs  # noqa: E402

MANAGED_FILES = sorted(
    {track.source.path for track in vs.TRACKS}
    | {target.path for track in vs.TRACKS for target in track.targets}
)


def read_exact(path: Path) -> str:
    with open(path, "r", encoding="utf-8", newline="") as f:
        return f.read()


class VersionSyncTests(unittest.TestCase):
    maxDiff = None

    def setUp(self) -> None:
        self._tmp = tempfile.TemporaryDirectory()
        self.root = Path(self._tmp.name)
        for rel in MANAGED_FILES:
            src = REPO_ROOT / rel
            dst = self.root / rel
            dst.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(src, dst)

    def tearDown(self) -> None:
        self._tmp.cleanup()

    def run_cli(self, command: str) -> subprocess.CompletedProcess[str]:
        return subprocess.run(
            [sys.executable, str(SCRIPT), command, "--root", str(self.root)],
            capture_output=True,
            text=True,
            check=False,
        )

    def read(self, rel: str) -> str:
        return read_exact(self.root / rel)

    def write(self, rel: str, text: str) -> None:
        with open(self.root / rel, "w", encoding="utf-8", newline="") as f:
            f.write(text)

    def snapshot(self) -> dict[str, bytes]:
        return {rel: (self.root / rel).read_bytes() for rel in MANAGED_FILES}

    def test_repository_is_consistent(self) -> None:
        result = vs.scan(REPO_ROOT)
        self.assertEqual(result.errors, [])
        self.assertEqual(result.findings, [])

        proc = self.run_cli("check")
        self.assertEqual(proc.returncode, 0, proc.stdout + proc.stderr)
        self.assertIn("OK: 版本号一致", proc.stdout)
        self.assertIn("4 个版本源", proc.stdout)

    def test_check_reports_mismatch_and_fix_is_idempotent(self) -> None:
        before = self.snapshot()
        readme = self.read("README.md")
        mutated = readme.replace("Fyne-v2.8.5-blue", "Fyne-v2.8.4-blue")
        self.assertNotEqual(readme, mutated)
        self.write("README.md", mutated)

        check = self.run_cli("check")
        self.assertEqual(check.returncode, 1, check.stdout + check.stderr)
        self.assertIn("不一致: [fyne] README.md:", check.stdout)
        self.assertIn("当前 v2.8.4，期望 v2.8.5", check.stdout)

        fix = self.run_cli("fix")
        self.assertEqual(fix.returncode, 0, fix.stdout + fix.stderr)
        self.assertIn("修正: [fyne] README.md:", fix.stdout)
        self.assertIn("完成：已修正 1 处版本号不一致", fix.stdout)
        self.assertEqual(self.snapshot(), before)

        again = self.run_cli("fix")
        self.assertEqual(again.returncode, 0, again.stdout + again.stderr)
        self.assertIn("无需修改：所有版本号一致", again.stdout)
        self.assertEqual(self.snapshot(), before)

    def test_project_version_bump_syncs_only_project_targets(self) -> None:
        originals = {rel: read_exact(REPO_ROOT / rel) for rel in MANAGED_FILES}
        package_mode = stat.S_IMODE((self.root / "scripts/package.sh").stat().st_mode)

        makefile = self.read("Makefile")
        self.assertEqual(makefile.count("VERSION       ?= v0.1.0"), 1)
        self.write("Makefile", makefile.replace("VERSION       ?= v0.1.0", "VERSION       ?= v0.2.0"))

        check = self.run_cli("check")
        self.assertEqual(check.returncode, 1, check.stdout + check.stderr)
        self.assertIn("期望 v0.2.0", check.stdout)
        self.assertIn("共发现 5 处版本号不一致", check.stdout)

        fix = self.run_cli("fix")
        self.assertEqual(fix.returncode, 0, fix.stdout + fix.stderr)
        self.assertIn("已修正 5 处版本号不一致", fix.stdout)

        expected_package = originals["scripts/package.sh"].replace("v0.1.0", "v0.2.0")
        self.assertEqual(self.read("scripts/package.sh"), expected_package)
        self.assertIn('BUNDLE_ID="com.triwin.triwinfywidget.preview"', self.read("scripts/package.sh"))
        self.assertEqual(stat.S_IMODE((self.root / "scripts/package.sh").stat().st_mode), package_mode)

        docs = self.read("docs/preview-build.md")
        expected_docs = (
            originals["docs/preview-build.md"]
            .replace("preview-linux-amd64-v0.1.0.tar.gz", "preview-linux-amd64-v0.2.0.tar.gz")
            .replace("preview-windows-amd64-v0.1.0.zip", "preview-windows-amd64-v0.2.0.zip")
        )
        self.assertEqual(docs, expected_docs)
        self.assertIn("make package VERSION=v1.2.3", docs)
        self.assertIn("Go ≥ 1.26", docs)

        template = self.read(".github/ISSUE_TEMPLATE/bug_report.yml")
        self.assertEqual(
            template,
            originals[".github/ISSUE_TEMPLATE/bug_report.yml"].replace(
                "v0.1.0 或 commit hash", "v0.2.0 或 commit hash"
            ),
        )
        self.assertIn("Fyne v2.8.5", template)

        self.assertEqual(self.read("README.md"), originals["README.md"])
        self.assertIn("@v0.0.0", self.read("README.md"))
        self.assertEqual(
            self.read("Makefile"),
            originals["Makefile"].replace("VERSION       ?= v0.1.0", "VERSION       ?= v0.2.0"),
        )

    def test_go_and_fyne_bump_from_go_mod(self) -> None:
        originals = {rel: read_exact(REPO_ROOT / rel) for rel in MANAGED_FILES}
        go_mod = self.read("go.mod")
        updated = go_mod.replace("go 1.26.0", "go 1.27.3").replace(
            "fyne.io/fyne/v2 v2.8.5", "fyne.io/fyne/v2 v2.9.1"
        )
        self.write("go.mod", updated)

        check = self.run_cli("check")
        self.assertEqual(check.returncode, 1, check.stdout + check.stderr)
        self.assertIn("当前 1.26，期望 1.27.3", check.stdout)
        self.assertIn("期望 v2.9.1", check.stdout)
        self.assertIn("共发现 16 处版本号不一致", check.stdout)

        fix = self.run_cli("fix")
        self.assertEqual(fix.returncode, 0, fix.stdout + fix.stderr)
        self.assertIn("已修正 16 处版本号不一致", fix.stdout)

        readme = self.read("README.md")
        self.assertIn("Go-1.27.3%2B-00ADD8", readme)
        self.assertIn("Fyne-v2.9.1-blue", readme)
        self.assertIn("- Go 1.27.3 及以上", readme)
        self.assertIn("- Fyne v2.9.1（`go.mod` 声明，组件使用 `CardRadius` 等 v2.8 API）", readme)
        self.assertIn("Fyne v2.8.x", readme)

        contributing = self.read("CONTRIBUTING.md")
        self.assertIn("- Go 1.27.3 及以上（`go.mod` 声明 `go 1.27.3`）", contributing)
        self.assertIn("- Fyne v2.9.1（由 `go.mod` 锁定）", contributing)

        docs = self.read("docs/preview-build.md")
        self.assertIn("- **语言**：Go ≥ 1.27.3（`go.mod` 声明 `go 1.27.3`）", docs)
        self.assertIn("- **GUI 框架**：Fyne `fyne.io/fyne/v2 v2.9.1`", docs)

        quick_start = self.read("site/guide/quick-start.md")
        self.assertIn("| Go | ≥ 1.27.3 |", quick_start)
        self.assertIn("| Fyne | v2.9.1（`go.mod` 已声明", quick_start)

        template = self.read(".github/ISSUE_TEMPLATE/bug_report.yml")
        self.assertIn("macOS 15 / Go 1.27.3 / Fyne v2.9.1 / 1920×1080", template)

        preview = self.read("examples/preview/previews_b.go")
        self.assertIn('Label: "Go 版本", Value: "go1.27.3"', preview)
        self.assertIn('Label: "Fyne 版本", Value: "v2.9.1"', preview)
        self.assertIn('Label: "CUPS 版本", Value: "2.4.2"', preview)
        self.assertIn('Label: "GTK 版本", Value: "3.24.41"', preview)

        expected_go_mod = originals["go.mod"].replace("go 1.26.0", "go 1.27.3").replace(
            "fyne.io/fyne/v2 v2.8.5", "fyne.io/fyne/v2 v2.9.1"
        )
        self.assertEqual(self.read("go.mod"), expected_go_mod)
        self.assertIn("golang.org/x/image v0.49.0", self.read("go.mod"))

    def test_mcp_version_source_syncs_generator_and_catalog(self) -> None:
        main_go = self.read("ai/mcp/main.go")
        self.write("ai/mcp/main.go", main_go.replace('serverVersion = "1.0.0"', 'serverVersion = "1.2.3"'))
        before = self.snapshot()

        fix = self.run_cli("fix")
        self.assertEqual(fix.returncode, 0, fix.stdout + fix.stderr)
        self.assertIn("已修正 2 处版本号不一致", fix.stdout)
        self.assertIn("version: '1.2.3'", self.read("ai/mcp/data/build-data.mjs"))
        catalog = self.read("ai/mcp/data/components.json")
        self.assertTrue(catalog.startswith('{\n  "version": "1.2.3",\n  "count": 43,'))
        self.assertIn('"name": "LoginView"', catalog)

        changed = [rel for rel in MANAGED_FILES if self.snapshot()[rel] != before[rel]]
        self.assertEqual(
            changed, ["ai/mcp/data/build-data.mjs", "ai/mcp/data/components.json"]
        )

    def test_rule_failure_aborts_without_writing(self) -> None:
        readme = self.read("README.md")
        self.write(
            "README.md",
            readme.replace("- Fyne v2.8.5（", "- Fyne 框架（"),
        )
        preview = self.read("examples/preview/previews_b.go")
        self.write(
            "examples/preview/previews_b.go",
            preview.replace('Label: "Fyne 版本", Value: "v2.8.5"', 'Label: "Fyne 版本", Value: "v2.0.0"'),
        )
        before = self.snapshot()

        check = self.run_cli("check")
        self.assertEqual(check.returncode, 2, check.stdout + check.stderr)
        self.assertIn("规则错误:", check.stderr)
        self.assertIn("同步位置 [fyne]", check.stderr)

        fix = self.run_cli("fix")
        self.assertEqual(fix.returncode, 2, fix.stdout + fix.stderr)
        self.assertIn("已中止：未修改任何文件。", fix.stderr)
        self.assertEqual(self.snapshot(), before)

    def test_fix_preserves_crlf_and_only_changes_version_tokens(self) -> None:
        original_readme = read_exact(REPO_ROOT / "README.md")
        crlf = original_readme.replace("\n", "\r\n")
        stale = crlf.replace("Fyne-v2.8.5-blue", "Fyne-v2.8.4-blue").replace(
            "Go-1.26%2B-00ADD8", "Go-1.22%2B-00ADD8"
        )
        (self.root / "README.md").write_bytes(stale.encode("utf-8"))

        fix = self.run_cli("fix")
        self.assertEqual(fix.returncode, 0, fix.stdout + fix.stderr)
        data = (self.root / "README.md").read_bytes()
        self.assertEqual(data, crlf.encode("utf-8"))
        self.assertNotIn(b"\n", data.replace(b"\r\n", b""))

    def test_missing_managed_file_is_rule_error(self) -> None:
        (self.root / "scripts/package.sh").unlink()
        proc = self.run_cli("check")
        self.assertEqual(proc.returncode, 2, proc.stdout + proc.stderr)
        self.assertIn("scripts/package.sh: 文件不存在", proc.stderr)


if __name__ == "__main__":
    unittest.main()
