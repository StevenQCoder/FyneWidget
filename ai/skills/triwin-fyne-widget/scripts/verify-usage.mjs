#!/usr/bin/env node
// verify-usage.mjs — TriwinFyneWidget 用法校验（写后门禁）
// 零第三方依赖，Node ≥ 18。用法：
//   node verify-usage.mjs <file.go|dir>
//   node verify-usage.mjs <file.go> --json
// 退出码：0 = 无违规（warning 不失败），1 = 有 error。
import { readFileSync, readdirSync, statSync } from 'node:fs';
import { join, extname } from 'node:path';

const CY_PREFIX = /ui\.NewCy[A-Z]/;
const B_PREFIX = /ui\.NewB\d\d[A-Z]/;

// 已知的 ui 包构造器前缀白名单（用于识别是否是组件库调用）。
const KNOWN_CTOR = /ui\.New(Cy[A-Z][A-Za-z0-9]*|B\d\d[A-Za-z0-9]*)\s*\(/g;

// 违规检测器：每个返回 {sev:'error'|'warning', msg} 或 null。
const rules = [
  {
    id: 'hardcoded-color',
    test(line) {
      if (/color\.(NRGBA|RGBA|Alpha)\{/.test(line)) {
        return { sev: 'error', msg: '禁止硬编码色值，改用 ui.TokenColor(ui.<Token>)' };
      }
      if (/#[0-9a-fA-F]{3,8}\b/.test(line)) {
        return { sev: 'error', msg: '禁止硬编码十六进制色值，改用 ui.TokenColor(ui.<Token>)' };
      }
      return null;
    },
  },
  {
    id: 'legacy-import',
    test(line) {
      if (/TriwinFyneWidget\/(theme|widget|print-manager)/.test(line)) {
        return { sev: 'warning', msg: '疑似使用旧组件库路径 theme/widget，新组件请用 .../ui' };
      }
      return null;
    },
  },
  {
    id: 'direct-net-io',
    test(line) {
      if (/\b(http|net\/http|os\.Open|os\.Create|io\.)\b/.test(line)) {
        return { sev: 'warning', msg: '组件层不应接网络/文件 I/O；数据经参数或 Set* 注入' };
      }
      return null;
    },
  },
];

function collectFiles(target) {
  const st = statSync(target);
  if (st.isFile()) return [target];
  const out = [];
  for (const name of readdirSync(target)) {
    const p = join(target, name);
    if (statSync(p).isDirectory()) out.push(...collectFiles(p));
    else if (extname(p) === '.go' && !name.endsWith('_test.go')) out.push(p);
  }
  return out;
}

function verifyFile(file) {
  const lines = readFileSync(file, 'utf8').split('\n');
  const issues = [];
  let sawCtor = false;
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i];
    for (const r of rules) {
      const hit = r.test(line);
      if (hit) issues.push({ file, line: i + 1, rule: r.id, sev: hit.sev, msg: hit.msg });
    }
    if (CY_PREFIX.test(line) || B_PREFIX.test(line)) sawCtor = true;
  }
  // 若文件里出现 ui.NewCy* / ui.NewB* 但构造器名不在已知集合，报 error（提示可能臆造组件名）。
  const text = lines.join('\n');
  for (const m of text.matchAll(KNOWN_CTOR)) {
    const name = m[1];
    // 组件名合法性：Cy 后必须是大写字母开头的已知组件（此处只做粗略前缀校验，精确清单见 api/model.json）。
    if (!/^(Cy(Theme|Icon|KioskShell|RatioGridLayout|Card|Divider|TopBar|AutoStatusPill|StatusTag|StatTile|ProgressBar|DescriptionGrid|DescriptionList|Empty|Alert|DataTable|Avatar|QrCode|Button|IconButton|ChipGroup|SegmentedTabs|OptionCardGroup|OptionButtonGroup|Input|Select|Switch|DateTrigger|Form|OverlayHost|Dialog|ConfirmDialog|ChoiceDialog|CalendarPicker|ToastHost)|B0[1-8](LoginView|SelfCheckDialog|TasksView|DeviceView|SettingsView|LogsView|DetailDialog|HelpDialog))$/.test(name)) {
      issues.push({ file, line: 0, rule: 'unknown-ctor', sev: 'error', msg: `未知组件构造器 ui.New${name}(...)，请查 API 卡片确认组件名` });
    }
  }
  return { file, sawCtor, issues };
}

function main() {
  const args = process.argv.slice(2);
  const json = args.includes('--json');
  const targets = args.filter((a) => !a.startsWith('--'));
  if (targets.length === 0) {
    console.error('用法: node verify-usage.mjs <file.go|dir> [--json]');
    process.exit(2);
  }
  const all = [];
  for (const t of targets) {
    for (const f of collectFiles(t)) all.push(verifyFile(f));
  }
  const errors = [];
  const warnings = [];
  for (const r of all) {
    for (const i of r.issues) (i.sev === 'error' ? errors : warnings).push(i);
  }
  if (json) {
    console.log(JSON.stringify({ errors, warnings }, null, 2));
  } else {
    for (const w of warnings) console.log(`WARN  ${w.file}:${w.line}  [${w.rule}] ${w.msg}`);
    for (const e of errors) console.log(`ERROR ${e.file}:${e.line}  [${e.rule}] ${e.msg}`);
    const summary = `检查 ${all.length} 个文件：${errors.length} error，${warnings.length} warning`;
    console.log(summary);
  }
  process.exit(errors.length === 0 ? 0 : 1);
}

main();
