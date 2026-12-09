// 统一登录入口
//   node src/login.mjs            扫码（默认）
//   node src/login.mjs --qr       扫码
//   node src/login.mjs --pw       账号密码
//   node src/login.mjs --pw --manual [--code=NNNN]
import path from 'node:path';
import { spawnSync } from 'node:child_process';
import { maybeHelp } from './lib/help.mjs';
import { requireKnownFlags } from './lib/flags.mjs';

maybeHelp('login');
requireKnownFlags('login.mjs');

const args = process.argv.slice(2);
const pw = args.includes('--pw') || args.includes('-p') || args.includes('--password');
const qr = args.includes('--qr') || args.includes('-q');

if (pw && qr) {
  console.error('hsc: --pw 与 --qr 只能选择一个');
  process.exit(1);
}

// 先探一次会话，仍然有效就不用重扫
if (!args.includes('--force') && !args.includes('-f')) {
  const probe = spawnSync(process.execPath, [path.join(import.meta.dirname, 'probe-session.mjs')], { stdio: 'ignore' });
  if (probe.status === 0) {
    console.log('已登录，会话仍然有效，无需重新登录');
    console.log('需要强制重新登录时加 --force');
    process.exit(0);
  }
}

const script = pw ? 'login-pw.mjs' : 'login-qr.mjs';
const r = spawnSync(process.execPath, [path.join(import.meta.dirname, script), ...args], { stdio: 'inherit' });
process.exit(r.status ?? 0);
