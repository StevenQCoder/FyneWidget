#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""组件文档自检。

用法：
    python3 _tools/check.py

校验项（见 00-文档规范与模板.md §8）：
1. 文件齐全：43×2 组件文档 + 7 分层 README + 根 README + 规范 + docs/README。
2. 章节结构：使用说明 1–8（含 5.1–5.4 子节）、开发文档 1–10，标题齐全且顺序正确。
3. 相对链接全部可达。
4. 开发文档 §10 非空；未列附录 A 的构造在文档中带【待确认】。
5. 表格列数一致（排除转义的 \\|，跳过代码块）；代码围栏成对。
6. 无残留占位/草稿痕迹（规范文档本身除外）。
7. B 层：使用说明 5.1 含「建议」参数表；开发文档 §4 标注【待确认】。
"""
import os
import re
import sys
import importlib

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(HERE)                 # .../fyne-components
REPO_ROOT = os.path.dirname(ROOT)            # 仓库根
NAV_README = os.path.join(REPO_ROOT, 'docs', 'README.md')
sys.path.insert(0, HERE)

import gen  # noqa: E402

USAGE_SECTIONS = [
    '## 1. 组件定位', '## 2. 适用场景', '## 3. 基础用法', '## 4. 典型用法',
    '## 5. 属性 / 事件 / 插槽 / 方法', '## 6. 定制项', '## 7. 注意事项', '## 8. 延伸阅读',
]
USAGE_SUBS = ['### 5.1 属性（参数）', '### 5.2 事件', '### 5.3 插槽（组合位）', '### 5.4 方法']
DEV_SECTIONS = [
    '## 1. 职责与边界', '## 2. 目录结构', '## 3. 依赖边界', '## 4. 接口设计',
    '## 5. 状态与交互逻辑', '## 6. 样式规范', '## 7. 可访问性', '## 8. 测试用例',
    '## 9. 验收标准', '## 10. 待确认与风险',
]
BAD_WORDS = ['TODO', 'FIXME', '待补充', '草稿', '待完善', '此处省略']

errors = []
warns = []


def err(path, msg):
    errors.append(f'{os.path.relpath(path, REPO_ROOT)}: {msg}')


def warn(path, msg):
    warns.append(f'{os.path.relpath(path, REPO_ROOT)}: {msg}')


def read(path):
    with open(path, encoding='utf-8') as f:
        return f.read()


def strip_code(text):
    """返回 (去掉代码块围栏内容的行列表, 围栏是否成对)。"""
    out, in_code, fences = [], False, 0
    for ln in text.split('\n'):
        if ln.lstrip().startswith('```'):
            fences += 1
            in_code = not in_code
            out.append(None)  # 围栏行不参与表格检查
            continue
        out.append(None if in_code else ln)
    return out, (fences % 2 == 0)


def check_sections(path, text, sections, subs=None):
    lines = text.split('\n')
    pos = -1
    for h in sections:
        try:
            i = lines.index(h)
        except ValueError:
            err(path, f'缺少章节标题「{h}」')
            continue
        if i < pos:
            err(path, f'章节顺序错误「{h}」')
        pos = i
    if subs:
        try:
            i0 = lines.index(sections[4])
            i1 = lines.index(sections[5])
        except ValueError:
            return
        block = lines[i0:i1]
        last = -1
        for s in subs:
            if s not in block:
                err(path, f'缺少子节「{s}」')
            else:
                j = block.index(s)
                if j < last:
                    err(path, f'子节顺序错误「{s}」')
                last = j


def check_table(path, lines):
    i, n = 0, len(lines)
    while i < n:
        ln = lines[i]
        if ln is not None and ln.startswith('|'):
            j = i
            rows = []
            while j < n and lines[j] is not None and lines[j].startswith('|'):
                rows.append(lines[j])
                j += 1
            if len(rows) >= 2:
                def ncol(r):
                    r2 = r.replace('\\|', '\x00')
                    return r2.count('|') - 1
                head = ncol(rows[0])
                if not re.match(r'^\|(?:\s*:?-+:?\s*\|)+$', rows[1].strip()):
                    err(path, f'第 {i + 2} 行：表格缺少分隔行或分隔行格式错误')
                for k, r in enumerate(rows):
                    c = ncol(r)
                    if k == 1:
                        continue
                    if c != head:
                        err(path, f'第 {i + k + 1} 行：表格列数 {c} 与表头 {head} 不一致：{r[:60]}…')
            i = j
        else:
            i += 1


def check_links(path, lines):
    for idx, ln in enumerate(lines):
        if ln is None:
            continue
        for m in re.finditer(r'\[[^\]]*\]\(([^)]+)\)', ln):
            target = m.group(1).strip()
            if target.startswith(('http://', 'https://', 'mailto:', '#')):
                continue
            target = target.split('#', 1)[0]
            if not target:
                continue
            if target.startswith('/'):
                err(path, f'第 {idx + 1} 行：使用了绝对路径链接 {target}')
                continue
            full = os.path.normpath(os.path.join(os.path.dirname(path), target))
            if not os.path.exists(full):
                err(path, f'第 {idx + 1} 行：链接目标不存在 {target}')


def check_one(path):
    text = read(path)
    lines, ok = strip_code(text)
    if not ok:
        err(path, '代码围栏未成对闭合')
    check_table(path, lines)
    check_links(path, lines)
    return text


def collect_all_md():
    out = []
    for dirpath, dirnames, filenames in os.walk(ROOT):
        if os.path.basename(dirpath) == '_tools':
            continue
        for fn in filenames:
            if fn.endswith('.md'):
                out.append(os.path.join(dirpath, fn))
    out.append(NAV_README)
    return sorted(set(out))


def main():
    spec_ok = os.path.exists(gen.SPEC_PATH)
    if spec_ok:
        secs = gen.load_spec()
        ctors, _methods = gen.load_appendix()
    else:
        warn(gen.REPO_ROOT, f'缺少唯一事实源规格书 {gen.SPEC_FILE}（探测路径：{", ".join(gen._SPEC_CANDIDATES)}）；'
                            '跳过「附录 A 构造器冻结」校验，且文档中的规格书链接将不可达')
        secs, ctors = {}, {}
    comps = gen.load_data()
    if len(comps) != 43:
        err(ROOT, f'组件数应为 43，实际 {len(comps)}')

    # 1. 文件齐全
    expected = [os.path.join(ROOT, 'README.md'),
                os.path.join(ROOT, '00-文档规范与模板.md'),
                NAV_README]
    layer_dirs = set()
    for key, (lno, lzh, ldir, lrange, ldesc) in gen.LAYERS.items():
        layer_dirs.add(ldir)
        expected.append(os.path.join(ROOT, ldir, 'README.md'))
    for c in comps:
        _, _, ldir, _, _ = gen.LAYERS[c['layer']]
        uf = os.path.join(ROOT, ldir, f'{c["id"]}-{c["name"]}-使用说明.md')
        df = os.path.join(ROOT, ldir, f'{c["id"]}-{c["name"]}-开发文档.md')
        expected += [uf, df]
    for p in expected:
        if not os.path.exists(p):
            err(p, '缺少预期文件')

    # 实际组件文档是否有多余（不在索引中的 md）
    allowed = set(os.path.normpath(p) for p in expected)
    for p in collect_all_md():
        if os.path.normpath(p) not in allowed:
            err(p, '存在未被索引的多余 Markdown 文件')

    # 2–7 逐组件
    for c in comps:
        cid, name = c['id'], c['name']
        _, _, ldir, _, _ = gen.LAYERS[c['layer']]
        uf = os.path.join(ROOT, ldir, f'{cid}-{name}-使用说明.md')
        df = os.path.join(ROOT, ldir, f'{cid}-{name}-开发文档.md')
        if not (os.path.exists(uf) and os.path.exists(df)):
            continue

        ut = check_one(uf)
        dt = check_one(df)
        check_sections(uf, ut, USAGE_SECTIONS, USAGE_SUBS)
        check_sections(df, dt, DEV_SECTIONS)

        # 标题应含编号与组件名
        for p, t, kind in ((uf, ut, '使用说明'), (df, dt, '开发文档')):
            first = t.split('\n', 1)[0]
            if not first.startswith(f'# {cid} · {name} ') or not first.endswith(f'— {kind}'):
                err(p, f'首行标题不符合「# {cid} · {name} 中文名 — {kind}」：{first}')

        # 4. §10 非空
        m = re.search(r'## 10\. 待确认与风险\n(.*)$', dt, re.S)
        if not m or len(m.group(1).strip()) < 10:
            err(df, '§10 待确认与风险 为空')
        if m:
            body = m.group(1)
            if ('|' not in body) and ('无组件级待确认项' not in body):
                err(df, '§10 既无待确认表格也无「无组件级待确认项」说明句')

        # 未列附录 A 的构造应带【待确认】（需规格书才能解析附录 A）
        if c['layer'] != 'business' and spec_ok:
            ctor_name = 'New' + name
            sec = re.search(r'## 4\. 接口设计\n(.*?)\n## 5\.', dt, re.S)
            api = sec.group(1) if sec else ''
            if ctor_name not in ctors:
                if '【待确认】' not in api and '待确认' not in api:
                    err(df, f'构造 {ctor_name} 未列入附录 A，但 §4 未标注待确认')
            if ('【待确认】' in api) and m and ('|' not in body):
                err(df, '§4 有【待确认】但 §10 未列出待确认表')
        elif c['layer'] == 'business':
            sec4 = re.search(r'## 4\. 接口设计\n(.*?)\n## 5\.', dt, re.S)
            if not sec4 or '【待确认】' not in sec4.group(1):
                err(df, 'B 层 §4 未标注【待确认】')
            m51 = re.search(r'### 5\.1 属性（参数）\n(.*?)\n### 5\.2', ut, re.S)
            if not m51 or '建议' not in m51.group(1):
                err(uf, 'B 层 5.1 缺少「建议」构造参数表')

        # 测试用例编号连续且 ≥4 条
        tcs = re.findall(r'\| `TC-' + re.escape(cid) + r'-(\d+)` \|', dt)
        if len(tcs) < 4:
            err(df, f'测试用例少于 4 条（实际 {len(tcs)}）')
        elif tcs != [f'{i:02d}' for i in range(1, len(tcs) + 1)]:
            err(df, f'测试用例编号不连续：{tcs}')

    # 6. 占位/草稿痕迹（规范文档本身除外）
    for p in collect_all_md():
        if os.path.basename(p) == '00-文档规范与模板.md':
            continue
        t = read(p)
        lines, _ = strip_code(t)
        plain = '\n'.join(x for x in lines if x is not None)
        plain = re.sub(r'`[^`]*`', '', plain)   # 行内代码中的 Go 复合字面量不算模板占位符
        for w in BAD_WORDS:
            if w in plain:
                err(p, f'检测到占位/草稿痕迹「{w}」')
        if re.search(r'TBD(?!-\d)', plain):
            err(p, '检测到未关闭的 TBD 占位（README 待确认编号 TBD-NN 除外）')
        if '{{' in plain or '}}' in plain:
            err(p, '检测到模板占位符「{{」/「}}」')
        if '？？' in plain or '??' in plain:
            err(p, '检测到疑似未清理的问号占位「？？/??」')

    # 索引 README 链接与标题
    for key, (lno, lzh, ldir, lrange, ldesc) in gen.LAYERS.items():
        p = os.path.join(ROOT, ldir, 'README.md')
        if os.path.exists(p):
            t = check_one(p)
            first = t.split('\n', 1)[0]
            if first != f'# {lno} {lzh}（`{ldir}`）':
                err(p, f'分层 README 标题不规范：{first}')
    for p in (os.path.join(ROOT, 'README.md'), NAV_README):
        if os.path.exists(p):
            check_one(p)

    total = len(expected)
    if warns:
        for w in warns:
            print('WARN:', w)
    if errors:
        print(f'FAILED: {len(errors)} 个问题（检查 {total} 个预期文件）')
        for e in errors[:80]:
            print(' -', e)
        if len(errors) > 80:
            print(f' … 其余 {len(errors) - 80} 条省略')
        sys.exit(1)
    print(f'OK: {total} 个文件全部通过自检（结构 / 链接 / 表格 / 围栏 / 待确认 / 占位）')


if __name__ == '__main__':
    main()
