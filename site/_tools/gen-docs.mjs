#!/usr/bin/env node
// gen-docs.mjs — 从 ai/mcp/data/components.json 生成组件文档站与 SVG 效果图。
// 用法：node site/_tools/gen-docs.mjs（在仓库根执行）
import { readFileSync, writeFileSync, mkdirSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..', '..');
const comps = JSON.parse(readFileSync(join(root, 'ai', 'mcp', 'data', 'components.json'), 'utf8')).components;
const compDir = join(root, 'site', 'components');
const imgDir = join(compDir, 'images');
mkdirSync(imgDir, { recursive: true });

// ---- 设计令牌（与 ui/cy_tokens.go 一致）----
const T = {
  bg: '#f4f6fa', surface: '#ffffff', border: '#e5e9f0', borderStrong: '#d6dce6',
  text: '#1a2434', text2: '#5b6879', text3: '#8d99aa',
  primary: '#2563eb', primarySoft: '#eaf1ff', primaryBorder: '#a9c3f5',
  done: '#16a34a', doneBg: '#e8f7ed', blocked: '#dc2626', blockedBg: '#fdecec',
  priority: '#d97706', priorityBg: '#fff4e4', queued: '#64748b', queuedBg: '#f0f3f8',
  bar: '#111a2b',
};

function esc(s) { return String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;'); }
function svg(w, h, body) { return `<svg xmlns="http://www.w3.org/2000/svg" width="${w}" height="${h}" viewBox="0 0 ${w} ${h}" font-family="'Noto Sans SC','PingFang SC',sans-serif">${body}</svg>\n`; }
function r(x, y, w, h, fill, extra = '') { return `<rect x="${x}" y="${y}" width="${w}" height="${h}" fill="${fill}" ${extra}/>`; }
function t(x, y, s, color, txt, extra = '') { return `<text x="${x}" y="${y}" font-size="${s}" fill="${color}" ${extra}>${esc(txt)}</text>`; }
function c(cx, cy, rad, fill) { return `<circle cx="${cx}" cy="${cy}" r="${rad}" fill="${fill}"/>`; }
function round(x, y, w, h, rx, fill, stroke) {
  const st = stroke && stroke !== 'transparent' ? ` stroke="${stroke}" stroke-width="1"` : '';
  return `<rect x="${x}" y="${y}" width="${w}" height="${h}" rx="${rx}" fill="${fill}"${st}/>`;
}
function bar(x, y, w, h, rx, fill) { return `<rect x="${x}" y="${y}" width="${w}" height="${h}" rx="${rx}" fill="${fill}"/>`; }

// ---- 组件分类模板：返回默认 SVG 及（可选）按枚举变体生成的 SVG ----
// 每个模板签名：(comp) => [{file, body}]
function buttonSVG(kind, text) {
  const map = { primary: T.primary, ghost: 'transparent', danger: T.blocked, success: T.done, warn: T.priority, block: T.bar, top: T.priority };
  const fill = map[kind] || T.primary;
  const txt = kind === 'ghost' || kind === 'plain' ? T.text : '#ffffff';
  let body = r(0, 0, 200, 120, T.bg);
  body += kind === 'ghost' ? round(10, 40, 180, 44, 9, 'transparent', T.borderStrong, 1) : round(10, 40, 180, 44, 9, fill);
  body += t(100, 68, 15, txt, text, 'text-anchor="middle"');
  return svg(200, 120, body);
}

const templates = {
  C01: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + round(20, 30, 160, 60, 12, T.surface, T.border) + t(100, 55, 13, T.primary, '主题 CyTheme', 'text-anchor="middle"') + t(100, 74, 11, T.text3, '颜色 · 字体 · 断点令牌', 'text-anchor="middle"')) }],
  C02: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + t(100, 66, 32, T.primary, '◆', 'text-anchor="middle"') + t(100, 100, 11, T.text3, '矢量图标 24×24', 'text-anchor="middle"')) }],
  C03: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + r(0, 0, 200, 24, T.bar) + r(0, 24, 200, 96, T.surface)) }],
  C04: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + round(10, 10, 86, 100, 8, T.surface, T.border) + round(104, 10, 86, 100, 8, T.surface, T.border)) }],
  C05: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + round(15, 12, 170, 96, 12, T.surface, T.border) + r(15, 12, 170, 30, T.primarySoft) + t(27, 31, 12, T.text, '卡片标题', '') ) }],
  C06: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + r(20, 58, 160, 2, T.border)) }],
  C07: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + r(0, 0, 200, 34, T.bar) + t(12, 22, 12, '#fff', '云印控制台') + c(180, 17, 7, T.done)) }],
  C08: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + round(30, 38, 140, 44, 22, T.doneBg, T.done, 1) + c(52, 60, 8, T.done) + t(68, 65, 13, T.text, '无人值守 · 自动运行中')) }],
  C09: () => {
    const tones = [['running', T.primary, T.primarySoft, '打印中'], ['done', T.done, T.doneBg, '已打印'], ['blocked', T.blocked, T.blockedBg, '已拦截']];
    return tones.map(([k, fg, bg, label], i) => ({ file: `tone-${k}.svg`, body: svg(200, 120, r(0, 0, 200, 120, T.bg) + round(60, 44, 80, 32, 16, bg, 'transparent') + c(76, 60, 4, fg) + t(88, 65, 12, fg, label)) }));
  },
  C10: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + round(15, 15, 170, 90, 12, T.surface, T.border) + t(27, 42, 12, T.text2, '发货') + t(27, 78, 26, T.text, '21')) }],
  C11: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + t(20, 40, 12, T.text2, '进度 45%') + r(20, 52, 160, 12, 6, T.border) + r(20, 52, 72, 12, 6, T.primary)) }],
  C12: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + round(15, 12, 170, 96, 10, T.surface, T.border) + t(27, 34, 11, T.text3, '设备厂商') + t(100, 34, 11, T.text, 'EPSON') + t(27, 58, 11, T.text3, '固件版本') + t(100, 58, 11, T.text, '1.2.3')) }],
  C13: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + t(20, 32, 11, T.text3, '识别设备') + t(100, 32, 11, T.text, 'EPSON LQ-630KII') + r(20, 44, 160, 1, T.border) + t(20, 66, 11, T.text3, '运行模式') + t(100, 66, 11, T.priority, '手动模式')) }],
  C14: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + t(100, 50, 30, T.text3, '◇', 'text-anchor="middle"') + t(100, 80, 13, T.text2, '暂无数据', 'text-anchor="middle"')) }],
  C15: () => {
    const types = [['info', T.primarySoft, T.primary, '提示'], ['warn', T.priorityBg, T.priority, '警告'], ['error', T.blockedBg, T.blocked, '错误']];
    return types.map(([k, bg, fg, label]) => ({ file: `type-${k}.svg`, body: svg(200, 120, r(0, 0, 200, 120, T.bg) + round(15, 30, 170, 56, 10, bg, fg, 1) + c(30, 44, 5, fg) + t(42, 48, 13, T.text, label) + t(42, 68, 11, T.text2, '提示条描述')) }));
  },
  C16: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + round(15, 12, 170, 96, 8, T.surface, T.border) + r(15, 12, 170, 24, T.primarySoft) + t(27, 28, 11, T.text, '列头') + r(15, 50, 170, 1, T.border) + r(15, 72, 170, 1, T.border) + t(27, 66, 11, T.text2, '数据行')) }],
  C17: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + c(100, 58, 30, T.primarySoft) + t(100, 68, 22, T.primary, '张', 'text-anchor="middle"')) }],
  C18: () => { const cells = [0, 1, 2, 3, 4, 5].flatMap((y) => [0, 1, 2, 3, 4, 5].map((x) => ((x * 7 + y * 13) % 5 < 3 ? round(70 + x * 10, 15 + y * 10, 10, 10, 2, T.text, 'transparent') : ''))).join(''); return [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + cells) }]; },
  C19: () => { const kinds = ['primary', 'ghost', 'danger', 'success', 'warn', 'block', 'top']; return kinds.map((k) => ({ file: `kind-${k}.svg`, body: buttonSVG(k, '按钮') })); },
  C20: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + c(100, 58, 26, T.primarySoft) + t(100, 68, 22, T.primary, '◐', 'text-anchor="middle"')) }],
  C21: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + round(20, 40, 48, 36, 18, T.primary, 'transparent') + t(44, 63, 12, '#fff', 'A') + round(76, 40, 48, 36, 18, T.surface, T.border, 1) + t(100, 63, 12, T.text2, 'B') + round(132, 40, 48, 36, 18, T.surface, T.border, 1) + t(156, 63, 12, T.text2, 'C')) }],
  C22: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + round(20, 40, 160, 36, 8, T.surface, T.border) + round(20, 40, 80, 36, 8, T.primary, 'transparent') + t(60, 63, 12, '#fff', '标签一') + t(140, 63, 12, T.text2, '标签二')) }],
  C23: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + round(15, 20, 80, 80, 10, T.primarySoft, T.primary, 1) + t(30, 48, 13, T.primary, 'SSE') + t(30, 66, 10, T.text3, '默认') + round(105, 20, 80, 80, 10, T.surface, T.border, 1) + t(120, 48, 13, T.text2, 'MQTT') + t(120, 66, 10, T.text3, '二期')) }],
  C24: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + round(20, 40, 50, 36, 8, T.primary, 'transparent') + t(45, 63, 12, '#fff', '甲') + round(75, 40, 50, 36, 8, T.surface, T.border, 1) + t(100, 63, 12, T.text2, '乙') + round(130, 40, 50, 36, 8, T.surface, T.border, 1) + t(155, 63, 12, T.text2, '丙')) }],
  C25: () => { const states = [['default', T.borderStrong, '输入内容'], ['focus', T.primary, '输入内容'], ['error', T.blocked, '地址无效']]; return states.map(([k, bc, ph]) => ({ file: `state-${k}.svg`, body: svg(200, 120, r(0, 0, 200, 120, T.bg) + t(20, 30, 12, T.text, '任务地址') + round(20, 40, 160, 44, 8, T.surface, bc, 1) + t(32, 67, 13, T.text3, ph) + (k === 'error' ? t(20, 104, 11, T.blocked, '请填写任务地址') : '')) })); },
  C26: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + t(20, 30, 12, T.text, '打印机') + round(20, 40, 160, 44, 8, T.surface, T.borderStrong, 1) + t(32, 67, 13, T.text3, '请选择') + t(168, 67, 13, T.text3, '▾')) }],
  C27: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + r(50, 44, 100, 32, 16, T.primary) + c(134, 60, 14, '#fff')) }],
  C28: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + round(20, 40, 160, 44, 8, T.surface, T.borderStrong, 1) + t(32, 67, 13, T.text, '2026-12-18') + t(168, 67, 15, T.text3, '▦')) }],
  C29: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + t(20, 28, 12, T.text, '任务地址') + round(20, 36, 160, 32, 6, T.surface, T.borderStrong, 1) + t(20, 92, 12, T.text, '凭据') + round(20, 100, 160, 32, 6, T.surface, T.borderStrong, 1)) }],
  C30: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + r(0, 0, 200, 120, 'rgba(9,15,28,0.58)') + round(45, 30, 110, 60, 12, T.surface, T.border)) }],
  C31: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, 'rgba(9,15,28,0.58)') + round(40, 22, 120, 76, 12, T.surface, T.border) + r(40, 22, 120, 24, T.primarySoft) + t(52, 38, 12, T.text, '标题')) }],
  C32: () => { const kinds = [['primary', T.primary, '确认'], ['danger', T.blocked, '确认删除'], ['success', T.done, '确认']]; return kinds.map(([k, fg, label]) => ({ file: `kind-${k}.svg`, body: svg(200, 120, r(0, 0, 200, 120, 'rgba(9,15,28,0.58)') + round(40, 22, 120, 76, 12, T.surface, T.border) + t(100, 44, 13, T.text, '确认操作？', 'text-anchor="middle"') + round(90, 74, 30, 14, 7, 'transparent', T.borderStrong, 1) + round(125, 74, 30, 14, 7, fg, 'transparent') + t(140, 84, 10, '#fff', label)) })); },
  C33: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, 'rgba(9,15,28,0.58)') + round(40, 18, 120, 84, 12, T.surface, T.border) + round(48, 26, 104, 22, 6, T.primarySoft, 'transparent') + t(56, 41, 11, T.primary, '选项 A') + t(56, 66, 11, T.text2, '选项 B') + t(56, 90, 11, T.text2, '选项 C')) }],
  C34: () => { let g = ''; for (let r2 = 0; r2 < 6; r2++) for (let c2 = 0; c2 < 7; c2++) g += t(25 + c2 * 22, 45 + r2 * 15, 11, T.text2, String(1 + r2 * 7 + c2)); return [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + t(100, 22, 13, T.text, '2026 年 12 月', 'text-anchor="middle"') + g + round(25 + 2 * 22 - 8, 32, 16, 14, 4, T.primary, 'transparent')) }]; },
  C35: () => [{ file: 'default.svg', body: svg(200, 120, r(0, 0, 200, 120, T.bg) + round(90, 14, 100, 34, 8, T.surface, T.border) + t(100, 35, 11, T.text, '保存成功') + round(90, 56, 100, 34, 8, T.surface, T.border) + t(100, 77, 11, T.text2, '任务已接收')) }],
};

// B 层与其余组件用通用页面/弹层占位。
function genericPage(title) {
  return svg(200, 120, r(0, 0, 200, 120, T.bg) + r(0, 0, 200, 24, T.bar) + t(12, 16, 11, '#fff', title) + round(12, 34, 80, 74, 8, T.surface, T.border) + round(100, 34, 88, 74, 8, T.surface, T.border));
}
const B_TITLES = { B01: '登录', B02: '自检', B03: '任务页', B04: '设备页', B05: '设置页', B06: '日志页', B07: '详情', B08: '帮助' };

function renderSVGs(comp) {
  const id = comp.id;
  const mk = templates[id];
  if (mk) return mk(comp);
  return [{ file: 'default.svg', body: genericPage(B_TITLES[id] || comp.name) }];
}

// ---- 生成组件页 ----
function usageCode(comp) {
  if (comp.signature) return `ui.${comp.signature.split('(')[0].trim()}`;
  const fields = comp.fields || [];
  const sample = fields.slice(0, 3).map((f) => `\t${f.name}: /* ${f.type} */,`).join('\n');
  return `ui.${comp.ctor}(ui.${comp.optionsType || comp.ctor + 'Options'}{\n${sample}\n\t})`;
}

const indexRows = [];
for (const comp of comps) {
  const id = comp.id;
  const name = comp.name;
  const svgs = renderSVGs(comp);
  const imgTags = svgs.map((s) => {
    writeFileSync(join(imgDir, `${id}-${s.file}`), s.body);
    const label = s.file.replace(/\.svg$/, '').replace(/-/g, ' ');
    return `![${name} ${label}](${id}-${s.file})`;
  }).join('\n\n');

  const fieldRows = (comp.fields || []).map((f) => {
    const en = (f.enum || []).map((e) => `\`${e}\``).join(' / ') || '—';
    return `| ${f.name} | \`${f.type}\` | ${en} |`;
  }).join('\n');

  const ctor = comp.signature ? `\`func ${comp.signature}\`` : `\`ui.${comp.ctor}(ui.${comp.optionsType}{...})\``;

  const page = `# ${id} ${name}\n\n> ${comp.layer} · ${comp.description}\n\n## 定位\n\n${comp.description}\n\n## 基础用法\n\n\`\`\`go\n${usageCode(comp)}\n\`\`\`\n\n## 构造签名\n\n${ctor}\n\n## 参数\n\n${fieldRows ? `| 字段 | 类型 | 可选值 |\n|---|---|---|\n${fieldRows}\n` : '该组件使用位置参数构造，无 Options 字段。\n'}\n## 效果演示\n\n${imgTags}\n\n> 效果图为 SVG 示意（令牌配色），非运行时截图；实际渲染以组件库为准。\n`;

  writeFileSync(join(compDir, `${id}-${name}.md`), page);
  indexRows.push(`| ${id} | [${name}](./${id}-${name}.md) | ${comp.layer} | ${comp.description} |`);
}

// ---- 索引页 ----
const index = `# 组件文档\n\nTriwinFyneWidget 组件库共 43 个组件（35 个 C 组件 + 8 个 B 业务复合视图）。每个组件页含定位、基础用法、构造签名、参数表与 SVG 效果图。\n\n| 编号 | 组件 | 分层 | 说明 |\n|---|---|---|---|\n${indexRows.join('\n')}\n`;

writeFileSync(join(compDir, 'README.md'), index);

// ---- 站点首页 ----
const home = `# TriwinFyneWidget 组件库文档\n\n> 基于 Fyne v2 的可复用桌面端 UI 组件库 · 43 个组件 · 默认中文 · 支持多语言。\n\n## 指南\n\n- [快速开始 / 业务项目集成](./guide/quick-start.md)\n- [多语言支持](./guide/i18n.md)\n- [主题与设计令牌](./guide/theme.md)\n\n## 组件\n\n- [组件索引](./components/README.md)（43 个组件的完整 API 与 SVG 效果图）\n\n## AI 能力\n\n- \`llms.txt\`（仓库根）\n- [Agent Skills 技能包](../ai/skills/triwin-fyne-widget/SKILL.md)\n- [MCP 服务器](../ai/mcp/README.md)\n`;
writeFileSync(join(root, 'site', 'README.md'), home);

console.log(`已生成 ${comps.length} 个组件页 + ${indexRows.length} 条索引 + SVG 效果图`);
