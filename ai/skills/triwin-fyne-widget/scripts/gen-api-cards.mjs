#!/usr/bin/env node
// gen-api-cards.mjs — 从 TriwinFyneWidget 源码重生成组件 API 卡片（维护侧）
// 零第三方依赖，Node ≥ 18。用法：
//   node gen-api-cards.mjs --lib /path/to/TriwinFyneWidget
// 输出到 references/api/<编号>-<Name>.md 与 references/api/model.json。
import { readFileSync, readdirSync, writeFileSync, mkdirSync } from 'node:fs';
import { join, basename } from 'node:path';

function parseArgs() {
  const args = process.argv.slice(2);
  const lib = args[args.indexOf('--lib') + 1];
  if (!lib) {
    console.error('用法: node gen-api-cards.mjs --lib <组件库目录>');
    process.exit(2);
  }
  return lib;
}

// 从 ui/*.go 抽取 Options 结构体字段。
function extractOptions(lib) {
  const dir = join(lib, 'ui');
  const out = {};
  for (const name of readdirSync(dir)) {
    if (!name.endsWith('.go') || name.endsWith('_test.go')) continue;
    const src = readFileSync(join(dir, name), 'utf8');
    const re = /type\s+(Cy\w+Options|B\d\d\w+Options)\s+struct\s*\{([\s\S]*?)\n\}/g;
    let m;
    while ((m = re.exec(src)) !== null) {
      const typeName = m[1];
      const body = m[2];
      const fields = [];
      for (const line of body.split('\n')) {
        const fm = line.match(/^\s*([A-Z]\w*)\s+([^`\n]+?)(\s*\/\/.*)?$/);
        if (fm) fields.push({ name: fm[1], type: fm[2].trim(), comment: (fm[3] || '').trim() });
      }
      out[typeName] = { file: name, fields };
    }
  }
  return out;
}

function componentMeta(typeName) {
  // 编号与中文名映射（与组件库分层一致）。
  const m = {
    CyThemeOptions: ['C01', 'CyTheme'], CyIconOptions: ['C02', 'CyIcon'],
    CyKioskShellOptions: ['C03', 'CyKioskShell'], CyRatioGridLayoutOptions: ['C04', 'CyRatioGridLayout'],
    CyCardOptions: ['C05', 'CyCard'], CyDividerOptions: ['C06', 'CyDivider'],
    CyTopBarOptions: ['C07', 'CyTopBar'], CyAutoStatusPillOptions: ['C08', 'CyAutoStatusPill'],
    CyStatusTagOptions: ['C09', 'CyStatusTag'], CyStatTileOptions: ['C10', 'CyStatTile'],
    CyProgressBarOptions: ['C11', 'CyProgressBar'], CyDescriptionGridOptions: ['C12', 'CyDescriptionGrid'],
    CyDescriptionListOptions: ['C13', 'CyDescriptionList'], CyEmptyOptions: ['C14', 'CyEmpty'],
    CyAlertOptions: ['C15', 'CyAlert'], CyDataTableOptions: ['C16', 'CyDataTable'],
    CyAvatarOptions: ['C17', 'CyAvatar'], CyQrCodeOptions: ['C18', 'CyQrCode'],
    CyButtonOptions: ['C19', 'CyButton'], CyIconButtonOptions: ['C20', 'CyIconButton'],
    CyChipGroupOptions: ['C21', 'CyChipGroup'], CySegmentedTabsOptions: ['C22', 'CySegmentedTabs'],
    CyOptionCardGroupOptions: ['C23', 'CyOptionCardGroup'], CyOptionButtonGroupOptions: ['C24', 'CyOptionButtonGroup'],
    CyInputOptions: ['C25', 'CyInput'], CySelectOptions: ['C26', 'CySelect'],
    CySwitchOptions: ['C27', 'CySwitch'], CyDateTriggerOptions: ['C28', 'CyDateTrigger'],
    CyFormOptions: ['C29', 'CyForm'], CyOverlayHostOptions: ['C30', 'CyOverlayHost'],
    CyDialogOptions: ['C31', 'CyDialog'], CyConfirmDialogOptions: ['C32', 'CyConfirmDialog'],
    CyChoiceOptions: ['C33', 'CyChoiceDialog'], CyCalendarOptions: ['C34', 'CyCalendarPicker'],
    CyToastHostOptions: ['C35', 'CyToastHost'],
    B01LoginOptions: ['B01', 'LoginView'], B02SelfCheckOptions: ['B02', 'SelfCheckDialog'],
    B03TasksOptions: ['B03', 'TasksView'], B04DeviceOptions: ['B04', 'DeviceView'],
    B05SettingsOptions: ['B05', 'SettingsView'], B06LogsOptions: ['B06', 'LogsView'],
    B07DetailOptions: ['B07', 'DetailDialog'], B08HelpOptions: ['B08', 'HelpDialog'],
  };
  return m[typeName] || [typeName, typeName.replace(/Options$/, '')];
}

// 无 Options 结构体、使用位置参数构造的组件（补录，保证 43 张卡片齐全）。
const POSITIONAL = {
  C02: { name: 'CyIcon', ctor: 'NewCyIcon', sig: 'NewCyIcon(name string, size float32, c color.Color) *CyIcon', note: '图标名、尺寸（px）、颜色；未知图标名回退 info。' },
  C06: { name: 'CyDivider', ctor: 'NewCyDivider', sig: 'NewCyDivider(vertical bool, thickness float32) *CyDivider', note: '是否竖向、线宽（1–2px）。' },
  C09: { name: 'CyStatusTag', ctor: 'NewCyStatusTag', sig: 'NewCyStatusTag(status string) *CyStatusTag', note: '状态键（16 种）；传空串进入自定义模式，用 SetLabel/SetTone/SetSize 覆盖。' },
};

function main() {
  const lib = parseArgs();
  const all = extractOptions(lib);
  const apiDir = join(process.cwd(), 'references', 'api');
  mkdirSync(apiDir, { recursive: true });
  const model = {};
  for (const [typeName, info] of Object.entries(all)) {
    const [id, name] = componentMeta(typeName);
    const card = `# ${id} ${name} — API 卡片\n\n> 生成自 \`ui/${info.file}\` 的 \`${typeName}\`。构造：\`ui.New${name}(ui.${typeName}{...})\`。\n\n| 字段 | 类型 | 说明 |\n|---|---|---|\n`;
    const rows = info.fields
      .map((f) => `| ${f.name} | \`${f.type}\` | ${f.comment.replace('//', '').trim()} |`)
      .join('\n');
    writeFileSync(join(apiDir, `${id}-${name}.md`), card + rows + '\n');
    model[typeName] = { id, name, ctor: `New${name}`, fields: info.fields };
  }
  for (const [id, p] of Object.entries(POSITIONAL)) {
    const card = `# ${id} ${p.name} — API 卡片\n\n> 位置参数构造，无 Options 结构体。\n\n\`\`\`go\nfunc ${p.sig}\n\`\`\`\n\n${p.note}\n`;
    writeFileSync(join(apiDir, `${id}-${p.name}.md`), card);
    model[`pos:${id}`] = { id, name: p.name, ctor: p.ctor, signature: p.sig, fields: [] };
  }
  writeFileSync(join(apiDir, 'model.json'), JSON.stringify(model, null, 2) + '\n');
  console.log(`已生成 ${Object.keys(model).length} 张 API 卡片到 ${apiDir}`);
}

main();
