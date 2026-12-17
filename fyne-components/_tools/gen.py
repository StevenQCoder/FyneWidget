#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""生成 fyne-components 组件文档（每个组件：使用说明 + 开发文档 + 索引）。

用法：
    python3 _tools/gen.py

约定：
- 组件参数表、「状态变化」「实现要点」「布局约束」等原文直接取自
  ../FyneV2-组件需求规格说明书.md（单一事实源），不在数据文件重复抄写；
- 各组件补充内容（定位、示例、测试用例、验收标准等）放在 _tools/data_*.py；
- 附录 A 中已冻结的构造函数/方法签名由脚本解析后写入「接口设计」，不手抄。
"""
import os
import re
import sys
import importlib
from collections import OrderedDict, defaultdict

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(HERE)                       # .../fyne-components
REPO_ROOT = os.path.dirname(ROOT)                  # 仓库根（TriwinFyneWidget）
DOCS_NAV_DIR = os.path.join(REPO_ROOT, 'docs')     # 文档导航 README 输出目录（不覆盖仓库根 README）
SPEC_FILE = 'FyneV2-组件需求规格说明书.md'
# 规格书按「环境变量 → 仓库根 → docs/」顺序探测；缺失时在 load_spec() 给出明确报错
_SPEC_CANDIDATES = [p for p in (
    os.environ.get('FYNE_SPEC'),
    os.path.join(REPO_ROOT, SPEC_FILE),
    os.path.join(DOCS_NAV_DIR, SPEC_FILE),
) if p]
SPEC_PATH = next((p for p in _SPEC_CANDIDATES if os.path.exists(p)), _SPEC_CANDIDATES[0] if _SPEC_CANDIDATES else SPEC_FILE)

VERSION = 'v1.0'
DOC_DATE = '2026-12-17'
DOC_STATE = '开发基线（评审通过后冻结）'

LAYERS = OrderedDict([
    ('basic',      ('01', '基础',      '01-basic',            'C01–C02',
                    '主题与图标：全应用的视觉与语义底座，不承载业务数据。')),
    ('layout',     ('02', '布局',      '02-layout',           'C03–C06',
                    '外壳、加权网格、卡片与分割线：负责单屏结构、分区与层级。')),
    ('navigation', ('03', '导航',      '03-navigation',       'C07–C08',
                    '顶栏与自动运行状态胶囊：全局导航、运行指示与自检入口。')),
    ('display',    ('04', '数据展示',  '04-data-display',     'C09–C18',
                    '状态标签、统计块、进度条、键值网格/列表、空态、提示条、表格、头像、二维码等只读展示组件。')),
    ('form',       ('05', '交互与表单', '05-interaction-form', 'C19–C29',
                    '按钮、选项组、输入框、下拉、开关、日期触发器与表单容器等交互录入组件。')),
    ('feedback',   ('06', '反馈与弹层', '06-feedback-overlay', 'C30–C35',
                    '叠层宿主、对话框、确认/选择弹窗、触摸日历与 Toast 通知。')),
    ('business',   ('07', '业务复合',  '07-business',         'B01–B08',
                    '业务复合视图（B 层）：按规格 §6 装配蓝图把 C 组件拼装为完整页面或业务弹层。')),
])

# 规格 §5 中存在动态字段、但附录 A 未冻结 setter 的组件（自动追加到「待确认」）
NO_SETTER = ['C14', 'C18', 'C20', 'C21', 'C23', 'C24', 'C32', 'C33']


# --------------------------------------------------------------------------
# 规格解析
# --------------------------------------------------------------------------
def load_spec():
    if not os.path.exists(SPEC_PATH):
        raise SystemExit(
            f'缺少唯一事实源规格书：{SPEC_FILE}\n'
            f'已探测路径：{", ".join(_SPEC_CANDIDATES)}\n'
            f'请将规格书放到仓库根目录（推荐）或 docs/，或用环境变量 FYNE_SPEC 指定路径。'
        )
    txt = open(SPEC_PATH, encoding='utf-8').read()
    s5 = txt[txt.index('\n## 5.'):txt.index('\n## 6.')]
    secs = {}
    for ch in re.split(r'\n(?=### )', s5):
        m = re.match(r'### (C\d+)\b', ch)
        if not m:
            continue
        cid = m.group(1)
        heading = ch.split('\n', 1)[0][4:].strip()
        bullets, order = {}, []
        label, buf = None, []
        for line in ch.split('\n')[1:]:
            mm = re.match(r'^- \*\*([^*]+)\*\*[：:]?(.*)$', line)
            if mm:
                if label is not None:
                    bullets[label] = '\n'.join(buf).strip()
                label = mm.group(1).strip()
                order.append(label)
                buf = [mm.group(2).strip()]
            elif label is not None:
                buf.append(line)
        if label is not None:
            bullets[label] = '\n'.join(buf).strip()
        for k, v in list(bullets.items()):
            bullets[k] = dedent_lists(v)
        secs[cid] = dict(cid=cid, heading=heading, bullets=bullets, order=order)
    return secs


def dedent_lists(s):
    """把规格原文中 1–3 空格缩进的列表项（如 C25 实现要点 1.–8.、C31 子条目）顶格，避免 Markdown 列表错位。
    仅调整行首空白，不改动文字。"""
    return re.sub(r'(?m)^ {1,3}(?=(?:\d+\.|-)\s)', '', s)


def load_appendix():
    if not os.path.exists(SPEC_PATH):
        raise SystemExit(f'缺少唯一事实源规格书：{SPEC_FILE}（无法解析附录 A）')
    txt = open(SPEC_PATH, encoding='utf-8').read()
    ap = txt[txt.index('## 附录 A'):txt.index('## 附录 B')]
    block = re.search(r'```go\n(.*?)\n```', ap, re.S).group(1)
    ctors, methods = {}, defaultdict(list)
    for line in block.split('\n'):
        s = line.strip()
        m = re.match(r'^(func NewCy\w+\(.*)$', s)
        if m:
            nm = re.match(r'func (NewCy\w+)\(', s).group(1)
            ctors[nm] = s
            continue
        m = re.match(r'^(func \((\w+) \*(\w+)\) \w+\(.*)$', s)
        if m and m.group(3).startswith('Cy'):
            methods[m.group(3)].append(s)
    return ctors, methods


def pick(sec, prefix):
    """取以 prefix 开头的第一个 bullet（返回 label, text）。"""
    if not sec:
        return None, None
    for label in sec['order']:
        if label.startswith(prefix):
            return label, sec['bullets'][label]
    return None, None


def one_line(s):
    """把多行引用压成单行（用于表格单元格）。"""
    return re.sub(r'\s+', ' ', (s or '').strip()).replace('|', '\\|')


def short_zh(sec, name):
    if not sec:
        return ''
    h = sec['heading']                      # C01 CyTheme 主题（设计令牌）
    z = re.sub(r'^C\d+\s+' + re.escape(name) + r'\s*', '', h).strip()
    return z or h


def zh_plain(zh):
    return re.sub(r'（[^（）]*）\s*$', '', zh).strip() or zh


# --------------------------------------------------------------------------
# 数据装载
# --------------------------------------------------------------------------
def load_data():
    sys.path.insert(0, HERE)
    comps = []
    for mod in ['data_basic', 'data_layout', 'data_navigation', 'data_display',
                'data_form', 'data_feedback', 'data_business']:
        try:
            m = importlib.import_module(mod)
        except ModuleNotFoundError:
            continue
        comps.extend(m.DATA)
    seen = set()
    for c in comps:
        if c['id'] in seen:
            raise SystemExit('重复组件编号: ' + c['id'])
        seen.add(c['id'])
    return comps


# --------------------------------------------------------------------------
# 文档片段
# --------------------------------------------------------------------------
def meta_table(d, sec, c, kind):
    cid, name = d['id'], d['name']
    zh = c['zh']
    lno, lzh, ldir, lrange, _ = LAYERS[d['layer']]
    usage_file = f'{cid}-{name}-使用说明.md'
    dev_file = f'{cid}-{name}-开发文档.md'
    if kind == 'usage':
        other = f'[组件开发文档](./{dev_file})'
        dtype = '使用说明（Usage）'
    else:
        other = f'[使用说明](./{usage_file})'
        dtype = '开发文档（Development）'
    spec_ref = f'规格书 {VERSION} §5 {cid}' if d['layer'] != 'business' else f'规格书 {VERSION} §6 装配（B 层）'
    rows = [
        ('文档类型', dtype, '组件编号', f'`{cid}`'),
        ('组件名称', f'`{name}`（{zh_plain(zh)}）', '所属分层', f'{lno} {lzh}（`{ldir}`）'),
        ('对应 Element Plus', d['ep'], '实现文件', f'`ui/{d["file"]}`'),
        ('规格基线', spec_ref, '文档版本', f'{VERSION}（{DOC_DATE}）'),
        ('关联文档', other, '文档状态', DOC_STATE),
    ]
    out = ['| 项 | 值 | 项 | 值 |', '|---|---|---|---|']
    for a, b, c2, d2 in rows:
        out.append(f'| {a} | {b} | {c2} | {d2} |')
    return '\n'.join(out)


def cell(x):
    """表格单元格：转义未转义的竖线，保证列数稳定。"""
    return str(x).replace('|', '\\|') if '\\|' not in str(x) else str(x)


def md_table(headers, rows):
    out = ['| ' + ' | '.join(cell(h) for h in headers) + ' |', '|' + '---|' * len(headers)]
    for r in rows:
        out.append('| ' + ' | '.join(cell(x) for x in r) + ' |')
    return '\n'.join(out)


def api_block(d, sec, ctors, methods):
    """返回 (api_markdown, method_rows, frozen_flag)。"""
    cid, name = d['id'], d['name']
    lines = []
    ctor_name = 'New' + name
    frozen = True
    if d['layer'] == 'business':
        lines.append(d.get('api_hand', '').strip())
        return '\n'.join(lines).strip(), [], False
    if ctor_name in ctors:
        lines.append(ctors[ctor_name])
    else:
        frozen = False
        lines.append(f'// 附录 A 未列出该构造函数；按统一命名规则应为（待确认）：')
        lines.append(f'func New{name}(o {name}Options) *{name}')
    for m in methods.get(name, []):
        lines.append(m)
    extra = (d.get('api_extra') or '').strip()
    if extra:
        lines.append(extra)
    # 方法表
    rows = []
    for ln in lines:
        m = re.match(r'^func \(\w+ \*(\w+)\) (\w+)\(([^)]*)\)\s*(.*)$', ln.strip())
        if not m:
            continue
        rest = m.group(4).strip()
        desc = ''
        if '//' in rest:
            rest, desc = rest.split('//', 1)
            desc = desc.strip()
        sig = f'{m.group(2)}({m.group(3).strip()})'
        if rest:
            sig += ' ' + rest
        rows.append((f'`{sig}`', desc or '—', '已冻结（附录 A）' if ln in methods.get(name, []) else '规格 §5 已列出；签名待冻结【待确认】'))
    for nm, desc in d.get('methods_extra', []):
        if nm.strip().startswith('`Refresh()'):
            rows.append((nm, desc, '继承 `widget.BaseWidget`（无需附录 A 冻结）'))
        else:
            rows.append((nm, desc, '规格 §5 已列出；签名待冻结【待确认】'))
    return '\n'.join(lines).strip(), rows, frozen


def method_rows_usage(rows):
    if not rows:
        return '— | 无额外公开方法；仅继承 `widget.BaseWidget` 的 `Refresh()`、`MinSize()` 等基础能力。 | —'
    return '\n'.join(f'{a} | {b} | {c}' for a, b, c in rows)


def slots_markdown(d):
    slots = d.get('slots')
    if not slots:
        return '本组件为叶子组件，无子内容组合位（Fyne 无插槽机制；文本/图标均在组件内部绘制）。'
    return md_table(['组合位（等价插槽）', '类型', '说明'], slots)


def events_markdown(d):
    ev = d.get('events')
    if not ev:
        return md_table(['事件（回调字段）', '类型', '触发时机与行为'],
                        [('—', '—', '本组件不抛出事件；交互由父容器（C19/C30 等）或组合位承载。')])
    return md_table(['事件（回调字段）', '类型', '触发时机与行为'], ev)


def bullets(items):
    return '\n'.join('- ' + x for x in items)


def code(s):
    return '```go\n' + s.strip('\n') + '\n```'


def a11y_bullets(d):
    if d.get('interactive', True):
        base = [
            '触摸目标：本组件可点击区域 ≥44×44 px；关键确认类按钮高 ≥52 px（规格 §1.4 量化基线）。',
            '相邻可点击目标间距 ≥8 px，热区不重叠、不依赖 hover/长按/双击。',
            '对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。',
            '读屏语义：无可见文字的按钮必须设置 `A11yLabel`，内容为动作结果（如「暂停无人值守自动运行」）。',
        ]
    else:
        base = [
            '只读展示：不主动拦截触摸；若内部含可点行/按钮（如 C16 行、C20 重打），该元素热区 ≥44×44 px 且与其他热区间距 ≥8 px。',
            '状态表达：颜色 + 文字/数字/图标双编码，不单靠颜色区分（规格 §1.4）。',
            '对比度：正文与背景 ≥4.5:1（统一取 §1.3 令牌即满足）。',
            '读屏语义：按「标题 → 主值 → 辅助说明」的阅读顺序组织文本；整块语义由 `A11yLabel` 或卡片标题提供。',
        ]
    return bullets(base + d.get('a11y', []))


def tbd_rows(d, frozen):
    rows = [(i + 1, a, b) for i, (a, b) in enumerate(d.get('tbd', []))]
    if not rows and frozen:
        return None
    out = list(rows)
    n = len(out)
    if not frozen and d['layer'] != 'business':
        has_ctor = any(('附录 A' in a and '构造' in a) or ('New' + d['name'] in a and '附录 A' in a) for _, a, _ in out)
        if not has_ctor:
            n += 1
            out.append((n, '构造函数/选项类型名未列入附录 A（`New' + d['name'] + '` 按命名规则补齐）',
                        '开发前先在规格附录 A 补录并冻结；实现按 `New' + d['name'] + '(o ' + d['name'] + 'Options) *' + d['name'] + '` 预留'))
        else:
            n = max(i for i, _, _ in out)
    if d['id'] in NO_SETTER and not any('setter' in a for _, a, _ in out):
        n = max(i for i, _, _ in out) + 1
        out.append((n, '动态字段的 setter 未冻结', '默认由 Controller 重建实例或 `Refresh()` 刷新；如需 `SetValue/SetChecked` 等，先更新附录 A'))
    if d.get('layer') == 'business':
        n = max(i for i, _, _ in out) + 1
        out.append((n, 'B 层对外 Go 接口（构造函数名/选项字段）未在规格书冻结',
                    '本文接口为按 §6 装配蓝图的建议签名，仅供评审；开发前须由接口评审确认后回填规格书'))
    if d.get('extra_tbd_note'):
        n = max(i for i, _, _ in out) + 1
        out.append((n, d['extra_tbd_note'][0], d['extra_tbd_note'][1]))
    if not out:
        return None
    return md_table(['#', '待确认事项', '当前处理 / 关闭条件'], out)


# --------------------------------------------------------------------------
# 使用说明
# --------------------------------------------------------------------------
def usage_doc(d, sec, ctors, methods):
    cid, name = d['id'], d['name']
    zh = short_zh(sec, name) if sec else d.get('zh', '')
    c = dict(zh=zh)
    lno, lzh, ldir, lrange, _ = LAYERS[d['layer']]
    dev_file = f'{cid}-{name}-开发文档.md'

    L = []
    L.append(f'# {cid} · {name} {zh} — 使用说明')
    L.append('')
    L.append(meta_table(d, sec, c, 'usage'))
    L.append('')
    L.append(f'> 规格基线：[{SPEC_FILE}](../../{SPEC_FILE}) {VERSION}。本文中 `【待确认】` 标记表示该条目尚未在规格/附录 A 中冻结，'
             f'开发前必须确认，不构成既定契约；其余内容与规格书同源，不得擅自改写。')
    L.append('')

    # 1 组件定位
    L.append('## 1. 组件定位')
    L.append('')
    L.append(d['pos'].strip())
    L.append('')
    _, ep_text = pick(sec, 'Element Plus 推演依据')
    if ep_text:
        L.append(f'**与 Element Plus 的对应（规格 §5 推演依据）**：{one_line(ep_text)}')
        L.append('')

    # 2 适用场景
    L.append('## 2. 适用场景')
    L.append('')
    _, sc = pick(sec, '适用场景')
    if sc:
        parts = [x.strip(' 。') for x in re.split(r'[；;\n]', sc) if x.strip(' 。')]
        L.append('规格 §5 列明的适用场景：')
        L.append('')
        L.append('\n'.join(f'- {p}' for p in parts))
        L.append('')
    if d.get('scenes'):
        L.append(md_table(['典型场景', '说明'], d['scenes']))
        L.append('')

    # 3 基础用法
    L.append('## 3. 基础用法')
    L.append('')
    L.append(code(d['base']))
    L.append('')
    if d.get('base_note'):
        L.append(d['base_note'].strip())
        L.append('')

    # 4 典型用法
    L.append('## 4. 典型用法')
    L.append('')
    if d.get('typical'):
        L.append(md_table(['场景（DEMO 出处）', '关键配置 / 说明'], d['typical']))
        L.append('')
    if d.get('typical_code'):
        L.append(code(d['typical_code']))
        L.append('')

    # 5 API
    api_md, mrows, frozen = api_block(d, sec, ctors, methods)
    L.append('## 5. 属性 / 事件 / 插槽 / 方法')
    L.append('')
    if d['layer'] == 'business':
        L.append('> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。B 层无规格 §5 参数表，5.1 为按 §6 装配蓝图的**建议构造参数**（【待确认】），其余口径以规格 §6 蓝图为准。')
    else:
        L.append('> Fyne v2 没有 Vue 式「插槽」，等价能力以**组合位字段**（如 `Body` / `Footer` / `HeaderTools`）承载；下文 5.3 统一以「插槽（组合位）」列出。参数表下方的类型、默认值与取值范围与规格 §5 逐字一致。')
    L.append('')
    L.append('### 5.1 属性（参数）')
    L.append('')
    plabel, ptext = pick(sec, '参数')
    if ptext:
        L.append(f'**{plabel}**')
        L.append('')
        L.append(ptext)
        L.append('')
    elif d.get('params_md'):
        L.append(d['params_md'].strip())
        L.append('')
    else:
        L.append('本组件无独立参数表；其能力由 5.3 组合位与 5.2 事件表达。')
        L.append('')

    L.append('### 5.2 事件')
    L.append('')
    L.append(events_markdown(d))
    L.append('')

    L.append('### 5.3 插槽（组合位）')
    L.append('')
    L.append(slots_markdown(d))
    L.append('')

    L.append('### 5.4 方法')
    L.append('')
    if mrows or d.get('layer') != 'business':
        L.append('| 方法 | 说明 | 签名状态 |')
        L.append('|---|---|---|')
        if mrows:
            for r in mrows:
                L.append('| ' + ' | '.join(cell(x) for x in r) + ' |')
        else:
            L.append('| — | 无额外公开方法；通过构造参数注入，更新由 Controller 重建或调用 `Refresh()` | — |')
    else:
        L.append('B 层复合视图：无对外方法；通过构造参数注入数据与回调（见 5.1 与开发文档 §4）。')
    L.append('')

    # 6 定制项
    L.append('## 6. 定制项')
    L.append('')
    if d.get('custom'):
        L.append(md_table(['定制维度', '入口', '效果 / 约束'], d['custom']))
    else:
        L.append('无组件级定制开关；颜色/字体/圆角/尺寸随 `C01 CyTheme` 令牌，个别尺寸以参数覆盖见 5.1。')
    L.append('')

    # 7 注意事项
    L.append('## 7. 注意事项')
    L.append('')
    L.append(bullets(d.get('notes', [])))
    L.append('')

    # 8 延伸阅读
    L.append('## 8. 延伸阅读')
    L.append('')
    L.append(f'- 组件开发文档：[{dev_file}](./{dev_file})')
    spec_anchor = f'§5 {cid}' if d['layer'] != 'business' else '§6 装配蓝图与 §3.2 动作表'
    L.append(f'- 规格依据：`{SPEC_FILE}` {spec_anchor}' + (f'；DEMO 锚点：{d["demo"]}' if d.get('demo') else ''))
    L.append('- 文档规范与模板：[00-文档规范与模板.md](../00-文档规范与模板.md) · 总览：[README.md](../README.md)')
    L.append('')
    return '\n'.join(L)


# --------------------------------------------------------------------------
# 开发文档
# --------------------------------------------------------------------------
def dev_doc(d, sec, ctors, methods):
    cid, name = d['id'], d['name']
    zh = short_zh(sec, name) if sec else d.get('zh', '')
    c = dict(zh=zh)
    lno, lzh, ldir, lrange, _ = LAYERS[d['layer']]
    usage_file = f'{cid}-{name}-使用说明.md'
    stem = d['file'][:-3]
    api_md, mrows, frozen = api_block(d, sec, ctors, methods)

    L = []
    L.append(f'# {cid} · {name} {zh} — 开发文档')
    L.append('')
    L.append(meta_table(d, sec, c, 'dev'))
    L.append('')
    src_note = '同源规格 §6 装配蓝图' if d['layer'] == 'business' else '同源规格 §5'
    L.append(f'> 本文是 {cid} `{name}` 的开发契约：接口、状态、样式、可访问性、测试与验收。'
             f'参数默认值/取值以[使用说明 §5.1](./{usage_file})（{src_note}）为准；`【待确认】` 条目未冻结，不得当作既定接口实现。')
    L.append('')

    # 1 职责与边界
    L.append('## 1. 职责与边界')
    L.append('')
    L.append(f'**职责**：{d["pos"].strip()}')
    L.append('')
    if d['layer'] == 'business':
        nb = [
            '不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数注入，交互只通过回调向外抛出（规格 §1.2）。',
            '不发起网络、文件、打印等 I/O；不直接读写配置、日志或业务数据（由 Controller 处理）。',
        ] + d.get('boundary', [])
    else:
        nb = [
            '不持有业务状态、不读写全局 `store`；数据由 Controller 通过构造参数或 `Set*` 注入，交互只通过回调向外抛出（规格 §1.2）。',
            '不发起网络、文件、打印等 I/O；不装配页面（页面装配属 §6 的 B 层）。',
        ] + d.get('boundary', [])
    L.append('**不负责**：')
    L.append('')
    L.append(bullets(nb))
    L.append('')
    L.append(f'**优先级**：{d.get("priority", "P0")} · **复杂度来源**：{d.get("complexity", "见 §5 实现要点")} · **DEMO 锚点**：{d.get("demo", "见规格 §5 使用说明")}')
    L.append('')

    # 2 目录结构
    L.append('## 2. 目录结构')
    L.append('')
    L.append('```text')
    L.append('<包根>/                     # 包名 ui（规格附录 A）；包路径（如 internal/ui）待仓库初始化确认【待确认】')
    def pad(nm, width=20):
        return nm + ' ' * max(1, width - len(nm))
    L.append(f'├── {pad(d["file"])} # {cid} 实现：{d.get("file_note", "类型、Options、Renderer、交互逻辑")}')
    L.append(f'├── {pad(stem + "_test.go")} # {cid} 测试：TC-{cid}-xx + 可选黄金截图')
    for fn, note in d.get('extra_files', []):
        L.append(f'├── {pad(fn)} # {note}')
    L.append('└── …（同包其余组件文件见 00-文档规范与模板 §2）')
    L.append('```')
    L.append('')
    L.append(md_table(['文件', '必需', '内容'],
                      [[f'`ui/{d["file"]}`', '是', d.get('file_note', '组件实现（含私有 renderer / 布局计算）')],
                       [f'`ui/{stem}_test.go`', '是', '§8 测试用例的自动化实现；触摸命中与状态变化用测试驱动事件']]
                      + [[f'`{fn}`', '按需', note] for fn, note in d.get('extra_files', [])]))
    L.append('')
    L.append('> 包内共享基元（`cySurface`、`cyTextBlock`、`cyModalSurface`、`cyRow` 等，规格 §7.2 R1）放同包独立文件，文件名实现阶段确定【待确认】。'
             '本组件不得另起包名、不得拆到子包；不得直接引用页面/控制器包。')
    L.append('')

    # 3 依赖边界
    L.append('## 3. 依赖边界')
    L.append('')
    L.append(md_table(['允许依赖', '禁止依赖'],
                      [[d['allow'], d['deny']]]))
    L.append('')
    if d.get('deps_note'):
        L.append(d['deps_note'].strip())
        L.append('')

    # 4 接口设计
    L.append('## 4. 接口设计')
    L.append('')
    if d['layer'] == 'business':
        L.append('> B 层对外接口未在规格书冻结：以下为按 §6 装配蓝图给出的**建议签名**，标注 `【待确认】`，评审通过并回填规格书后方可作为契约实现。')
        L.append('')
    L.append(code(api_md))
    L.append('')
    L.append(f'- 参数契约：字段名、类型、默认值与取值范围见[使用说明 §5.1](./{usage_file})（同源规格 §5 参数表）；实现不得增删字段或改默认值。')
    L.append('- 枚举取值：以字符串字面量表达（如 `"primary"`、`"mini"`、`"danger"`），只接受参数表「可选值/范围」列出的值；越界输入按默认值处理并记调试日志，不 panic。')
    L.append('- 线程与生命周期：构造与所有 `Set*`/`Refresh` 只在主线程调用（后台结果经 `fyne.CurrentApp().Driver().RunOnMain` 回投，规格 §1.2）；组件不自行创建长期 goroutine。')
    if d.get('api_note'):
        L.append('- ' + d['api_note'].strip())
    L.append('')

    # 5 状态与交互逻辑
    L.append('## 5. 状态与交互逻辑')
    L.append('')
    _, st = pick(sec, '状态变化')
    if st:
        L.append('**规格口径（§5 状态变化，原文）**：')
        L.append('')
        L.append(st)
        L.append('')
    if d.get('state'):
        L.append('**实现约束（组件内部状态机 / 命中与事件顺序）**：')
        L.append('')
        L.append(bullets(d['state']))
        L.append('')
    if not st and not d.get('state'):
        L.append('无内部状态：显示完全由构造参数决定，更新时由 Controller 重新注入或重建实例。')
        L.append('')
    _, impl = pick(sec, '实现要点')
    if impl:
        L.append('**实现要点（规格 §5 原文，开发依据）**：')
        L.append('')
        L.append(impl)
        L.append('')

    # 6 样式规范
    L.append('## 6. 样式规范')
    L.append('')
    L.append(bullets(d.get('style', []) + ['颜色、字体、字号、圆角、间距一律取自 `C01 CyTheme` 的 §1.3 令牌；确需组件私有色值时必须来源于规格 §5 参数表，并集中声明为包内常量，禁止散落硬编码。']))
    L.append('')
    _, layout = pick(sec, '布局约束')
    if layout:
        L.append('**布局约束（规格 §5 原文）**：')
        L.append('')
        L.append(layout)
        L.append('')

    # 7 可访问性
    L.append('## 7. 可访问性')
    L.append('')
    L.append(a11y_bullets(d))
    L.append('')

    # 8 测试用例
    L.append('## 8. 测试用例')
    L.append('')
    tests = d.get('tests', [])
    trows = []
    for i, t in enumerate(tests, 1):
        typ, step, exp = t
        trows.append((f'`TC-{cid}-{i:02d}`', typ, step, exp))
    L.append(md_table(['编号', '类型', '步骤（Given → When → Then）', '期望结果'], trows))
    L.append('')
    L.append('> 所有用例在 1920×1080 与 1366×768 两档各执行一次；涉及主线程约束的用例以 `-race` 运行；视觉类用例对照规格 §1.3 令牌逐值断言（允许 §1.5 列明的近似项）。')
    L.append('')

    # 9 验收标准
    L.append('## 9. 验收标准')
    L.append('')
    acc = ['[' + ' ] ' + x for x in d.get('accept', [])]
    acc.append('[ ] 通过 `go test ./ui/...`、`go vet ./ui/...`；无数据竞争告警；测试用例全部通过。')
    acc.append(f'[ ] 与规格书 {VERSION} {("§5 " + cid) if d["layer"] != "business" else "§6 装配蓝图"} 逐条对照无口径差异（参数、状态、文案、尺寸、层级）。')
    L.append('\n'.join(acc))
    L.append('')

    # 10 待确认与风险
    L.append('## 10. 待确认与风险')
    L.append('')
    tr = tbd_rows(d, frozen)
    if tr:
        L.append(tr)
    else:
        L.append('无组件级待确认项；通用待确认项（Q1–Q6、命名归一化 TBD-01 等）见 [README.md](../README.md) 的「待确认清单」。')
    L.append('')
    return '\n'.join(L)


# --------------------------------------------------------------------------
# 索引
# --------------------------------------------------------------------------
def layer_readme(layer, comps, secs):
    lno, lzh, ldir, lrange, ldesc = LAYERS[layer]
    lst = [c for c in comps if c['layer'] == layer]
    L = [f'# {lno} {lzh}（`{ldir}`）', '', ldesc, '',
         f'- 组件范围：{lrange}，共 {len(lst)} 个，每个组件含「使用说明」与「开发文档」两份。',
         '- 次级索引：[返回组件文档总览](../README.md) · [文档规范](../00-文档规范与模板.md)', '',
         '| 编号 | 组件 | 名称 | Element Plus 对应 | 使用说明 | 开发文档 |', '|---|---|---|---|---|---|']
    for c in lst:
        zh = zh_plain(short_zh(secs.get(c['id']), c['name'])) if secs.get(c['id']) else c.get('zh', '')
        L.append(f'| `{c["id"]}` | `{c["name"]}` | {zh} | {c["ep"]} | '
                 f'[使用说明](./{c["id"]}-{c["name"]}-使用说明.md) | [开发文档](./{c["id"]}-{c["name"]}-开发文档.md) |')
    L.append('')
    return '\n'.join(L)


def root_readme(comps, secs):
    L = []
    L.append(f'# Fyne v2 组件文档（`fyne-components/`）— 总览')
    L.append('')
    L.append(f'> 版本 {VERSION} · {DOC_DATE} · 基线：[{SPEC_FILE}](../{SPEC_FILE}) v1.0（2026-12-17）· Fyne v2.5.x / Go 1.22+ / Ubuntu 22.04 · 15.6" 触摸工控机（1920×1080、1366×768）。')
    L.append('')
    L.append('本目录把规格书第 4～6 章的 43 个组件（35 个 `C*` 组件 + 8 个 `B*` 业务复合视图）按**既有分层**展开为两类文档：')
    L.append('')
    L.append('| 文档类型 | 面向 | 回答的问题 | 统一结构 |')
    L.append('|---|---|---|---|')
    L.append('| **使用说明** `*-使用说明.md` | 业务/页面开发、评审、测试 | 它是什么、何时用、怎么用、有哪些属性/事件/插槽/方法、能改什么、要注意什么 | 组件定位 → 适用场景 → 基础用法 → 典型用法 → 属性/事件/插槽/方法 → 定制项 → 注意事项 → 延伸阅读 |')
    L.append('| **开发文档** `*-开发文档.md` | 组件开发、测试、架构 | 怎么实现、依赖什么、接口与状态、样式与可访问性、怎么测、怎样算验收通过 | 职责与边界 → 目录结构 → 依赖边界 → 接口设计 → 状态与交互逻辑 → 样式规范 → 可访问性 → 测试用例 → 验收标准 → 待确认与风险 |')
    L.append('')
    L.append('> 写作与修订约定见 [00-文档规范与模板.md](./00-文档规范与模板.md)。**后续组件开发严格以本目录文档 + 规格书为唯一依据**；二者不一致时按规格书执行并回改文档（00-规范 §7）。')
    L.append('')
    L.append('## 1. 分层导航')
    L.append('')
    L.append('| 分层 | 目录 | 编号范围 | 组件数 | 层说明 |')
    L.append('|---|---|---|---|---|')
    for key, (lno, lzh, ldir, lrange, ldesc) in LAYERS.items():
        n = len([c for c in comps if c['layer'] == key])
        L.append(f'| {lno} {lzh} | [`{ldir}/`](./{ldir}/README.md) | {lrange} | {n} | {ldesc} |')
    L.append('')
    L.append('## 2. 组件索引（43 项）')
    L.append('')
    L.append('| 编号 | 组件 | 中文名 | 分层 | Element Plus 对应 | 优先级 | 使用说明 | 开发文档 |')
    L.append('|---|---|---|---|---|---|---|---|')
    for c in comps:
        lno, lzh, ldir, _, _ = LAYERS[c['layer']]
        sec = secs.get(c['id'])
        zh = zh_plain(short_zh(sec, c['name'])) if sec else c.get('zh', '')
        L.append(f'| `{c["id"]}` | `{c["name"]}` | {zh} | {lno} {lzh} | {c["ep"]} | {c.get("priority", "P0")} | '
                 f'[使用说明](./{ldir}/{c["id"]}-{c["name"]}-使用说明.md) | [开发文档](./{ldir}/{c["id"]}-{c["name"]}-开发文档.md) |')
    L.append('')
    L.append('## 3. 命名与书写约定（摘要）')
    L.append('')
    L.append('- **接口写法统一**：构造函数一律 `ui.NewCy<Name>(o ui.Cy<Name>Options) *Cy<Name>` 或 `NewCy<Name>(o Cy<Name>Options)`（同包写法，附录 A 口径）；枚举以字符串字面量传入（如 `Kind:"primary"`、`Size:"lg"`）。')
    L.append('- **命名归一化（TBD-01）**：规格 §5「使用说明」行的简写（如 `cy.NewCard(cy.CardOptions{…})`、`ProgressOpts`、`cy.NewDivider("vertical", 18, barLine)`）在本目录统一为附录 A 写法（`CyCardOptions` / `CyProgressBarOptions` / `NewCyDivider(vertical, thickness)`）；仅统一命名与参数位置，未新增能力。TBD-01 已确认，结论见 [00-文档规范与模板.md](./00-文档规范与模板.md) §9.1。')
    L.append('- **插槽**：Fyne 无插槽，文档中的「插槽（组合位）」指 `Options` 中类型为 `fyne.CanvasObject` 的字段（`Body` / `Footer` / `HeaderTools` / `Content` 等）。')
    L.append('- **未冻结接口**：B 层构造、C21–C24 构造、以及规格 §5 提到但附录 A 未冻结的 `Set*` 方法，文中一律带 `【待确认】`；实现前须先补录附录 A。')
    L.append('- **不虚构能力**：凡 Fyne v2.5 原生不具备的能力（模态、Toast、Switch、日历、富行表格等）均按规格 §1.5 的自定义/组合路径书写，文档不出现 DOM/CSS/JS 专属 API。')
    L.append('')
    L.append('## 4. 待确认清单（已确认，结论见规范 §9）')
    L.append('')
    L.append('> 全局 6 项与各组件共 112 项组件级待确认已于 2026-12-17 逐项确认，结论见 [00-文档规范与模板.md](./00-文档规范与模板.md) §9（机器可读登记：`_tools/confirmations.py`）。下表保留原始登记；「当前处理」即确认结论，规格书同步与文档重生成时按 §9 关闭文内 `【待确认】` 标注。')
    L.append('')
    L.append('| 编号 | 事项 | 影响 | 当前处理 | 状态 |')
    L.append('|---|---|---|---|---|')
    L.append('| TBD-01 | 命名归一化最终确认（§5 简写 → 附录 A 写法；C21–C24 等未列构造、`Options` 类型名补录附录 A） | 所有组件接口签名 | 本目录已统一写法并在相关开发文档 §10 逐项标注 | 已确认（§9.1） |')
    L.append('| TBD-02 | Go 包路径（如 `internal/ui` 或 `pkg/ui`）与模块名；共享基元文件名 | 目录结构、import 路径 | 文档写「`<包根>/`，包名 `ui`」 | 已确认（§9.1） |')
    L.append('| TBD-03 | 规格 §5 提到但附录 A 未冻结的方法签名（`SetTitle`、`SetState`、`SetValue`、`SetRows` 等） | 组件动态更新 API | 文档标注 `规格 §5 已列出；签名待冻结【待确认】`；无 setter 的组件默认重建/`Refresh()` | 已确认（§9.1） |')
    L.append('| TBD-04 | 图标资源（32 个 SVG）与字体的 `go:embed` 文件组织、字体子集范围（规格 Q2） | C01/C02 构建体积与许可 | 文档不写死资源路径，仅声明「go:embed，名称实现阶段确定」 | 已确认（§9.1） |')
    L.append('| TBD-05 | B 层 8 个复合视图的对外 Go 接口（构造函数名/选项字段/回调命名） | B01–B08 集成方式 | 文档给出按 §6 蓝图的建议签名，逐篇标注【待确认】 | 已确认（§9.1） |')
    L.append('| TBD-06 | 规格 Q1–Q6（真实后端接入、字体与 OFL 合规、日志分页、工控机 OpenGL 帧率、是否新增断点、演示入口是否隐藏） | 范围/合规/性能 | 沿用规格 §7.5 结论；组件层不依赖未就绪能力 | 已确认（§9.1） |')
    L.append('')
    L.append('> 以上待确认项均已确认（见 [00-文档规范与模板.md](./00-文档规范与模板.md) §9）。后续按流程同步规格书附录 A 与 §5/§6 文案，再改 `_tools/data_*.py` 并重新生成本目录（`python3 _tools/gen.py`），最后跑自检（`python3 _tools/check.py`）。')
    L.append('')
    L.append('## 5. 文档统计与维护')
    L.append('')
    n_c = len([c for c in comps if c['layer'] != 'business'])
    L.append(f'- 组件：{len(comps)} 个（C 层 {n_c} 个 + B 层 {len(comps) - n_c} 个）；文档：{len(comps) * 2} 篇组件文档 + 1 篇规范 + 1 篇总览 + 7 篇分层索引。')
    L.append('- 生成方式：`python3 _tools/gen.py`（数据在 `_tools/data_*.py`，参数表等原文实时取自规格书 §5）。修改文档请改数据/模板后重新生成，不手改生成物。')
    L.append('- 自检：`python3 _tools/check.py` 校验文件齐全、互链可达、无残留占位、表格列数一致。')
    L.append('')
    return '\n'.join(L)


def docs_readme():
    """docs/README.md：文档导航（链接相对 docs/ 目录）。"""
    return '\n'.join([
        '# TriwinFyneWidget · 文档导航',
        '',
        '> **三处文档分工**（单一职责，避免重叠检索）：`docs/`（本文档）= 总导航；`fyne-components/` = 开发契约（规格书 v1.0 展开）；`site/` = 使用者文档（组件定位、参数表、SVG 效果图、集成指南）。',
        '',
        '| 文档 | 说明 | 什么时候看 |',
        '|---|---|---|',
        f'| [FyneV2-组件需求规格说明书.md](../{SPEC_FILE}) | 需求与设计基线（v1.0，2026-12-17）：总体说明 → DEMO 拆解 → 映射 → 组件清单 → 组件规格 → 装配蓝图与验收 → 实施风险与附录 | 先读；**唯一事实源** |',
        '| [fyne-components/README.md](../fyne-components/README.md) | 组件文档总览：分层索引、43 组件双文档入口、命名约定、待确认清单 | 找某个组件的用法或开发契约 |',
        '| [fyne-components/00-文档规范与模板.md](../fyne-components/00-文档规范与模板.md) | 两类文档的统一结构、写作规则、命名归一化、修订流程与确认结论 | 写/改组件文档前 |',
        '| [site/guide/quick-start.md](../site/guide/quick-start.md) | 业务项目集成：引入、主题、语言、三步接入清单与常见示例 | 接入组件库 / 上手 |',
        '| [site/guide/i18n.md](../site/guide/i18n.md) | 多语言机制：`SetLocale` / `CurrentLocale` / 内置文案覆盖范围 / 扩展新语言 | 切换或扩展语言 |',
        '| [site/guide/theme.md](../site/guide/theme.md) | 主题与设计令牌：`CyTheme` / `CyPalette` / 断点 / 字号与紧凑 | 定制主题与令牌 |',
        '| [site/components/README.md](../site/components/README.md) | 43 组件说明 + SVG 效果图索引 | 查组件定位与参数 |',
        '',
        '## 使用顺序（按角色）',
        '',
        '| 角色 | 路径 |',
        '|---|---|',
        '| 页面/业务开发 | 规格 §3 映射 → 组件「使用说明」→（必要时）规格 §5 原文 → 规格 §6 装配蓝图 |',
        '| 组件开发 | 组件「开发文档」→ 组件「使用说明」参数表 → 规格 §1.5 能力边界 / §5 实现要点 → 附录 A 接口骨架 |',
        '| 测试/验收 | 组件「开发文档」§8 测试用例与 §9 验收标准 → 规格 §6.10 A1–A35 验收点 |',
        '| 评审 | 规格 §1.1 的 1:1 五项判定 → 各组件 §9 验收标准 → `fyne-components/README.md` §4 待确认清单（结论见 `00-文档规范与模板.md` §9） |',
        '',
        '> DEMO 基线文件为外部参考工程（不在本仓库内），本文档不复制其源码，只引用行号与口径。',
        '',
    ])


# --------------------------------------------------------------------------
# 主流程
# --------------------------------------------------------------------------
def main():
    secs = load_spec()
    ctors, methods = load_appendix()
    comps = load_data()
    written = []

    def w(path, text):
        os.makedirs(os.path.dirname(path), exist_ok=True)
        with open(path, 'w', encoding='utf-8') as f:
            f.write(text if text.endswith('\n') else text + '\n')
        written.append(path)

    for d in comps:
        sec = secs.get(d['id'])
        if d['layer'] != 'business' and not sec:
            raise SystemExit(f'规格 §5 缺少 {d["id"]} 段落')
        _, lzh, ldir, _, _ = LAYERS[d['layer']]
        folder = os.path.join(ROOT, ldir)
        w(os.path.join(folder, f'{d["id"]}-{d["name"]}-使用说明.md'), usage_doc(d, sec, ctors, methods))
        w(os.path.join(folder, f'{d["id"]}-{d["name"]}-开发文档.md'), dev_doc(d, sec, ctors, methods))

    for key, (lno, lzh, ldir, lrange, ldesc) in LAYERS.items():
        w(os.path.join(ROOT, ldir, 'README.md'), layer_readme(key, comps, secs))

    w(os.path.join(ROOT, 'README.md'), root_readme(comps, secs))
    w(os.path.join(DOCS_NAV_DIR, 'README.md'), docs_readme())

    print(f'generated {len(written)} files')
    for p in written:
        print(' -', os.path.relpath(p, REPO_ROOT))


if __name__ == '__main__':
    main()
