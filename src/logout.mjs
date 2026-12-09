// 退出登录
//   node src/logout.mjs          只清登录态（cookie），保留加密凭据
//   node src/logout.mjs --all    连凭据一起清掉
import fs from 'node:fs';
import path from 'node:path';
import { CookieJar, follow } from './lib/http.mjs';
import { stateFile } from './lib/const.mjs';

// 不 import const.mjs —— 退出登录不应该依赖课程配置存在
import { maybeHelp } from './lib/help.mjs';
import { logln } from './lib/color.mjs';
import { requireKnownFlags } from './lib/flags.mjs';
maybeHelp('logout');
requireKnownFlags('logout.mjs');

const ROOT = path.resolve(import.meta.dirname, '..');
const STATE = path.join(ROOT, 'state');
const COOKIES = stateFile('cookies.json');

const all = process.argv.includes('--all') || process.argv.includes('-a');
const CAS = 'https://pass.hust.edu.cn/cas';

function remove(p) {
  if (!fs.existsSync(p)) return false;
  try {
    fs.rmSync(p);
    return true;
  } catch {
    return false;
  }
}

// 1. 有会话就通知 CAS 注销
try {
  const jar = new CookieJar();
  jar.load(JSON.parse(fs.readFileSync(COOKIES, 'utf8')));
  if (jar.toJSON && Object.keys(jar.toJSON()).length > 0) {
    const r = await follow(`${CAS}/logout`, jar);
    logln(`已通知 CAS 注销（HTTP ${r.res.status}）`);
  }
} catch {
  // 没有 cookie 文件就跳过
}

// 2. 删除本地登录态
const removed = [];
for (const [name, p] of [
  ['cookies.json', COOKIES],
  ['visitor.json', stateFile('visitor.json')],
]) {
  if (remove(p)) removed.push(name);
}

// 3. --all 连凭据一起清
if (all) {
  for (const [name, p] of [
    ['cred.enc.json', stateFile('cred.enc.json')],
    ['cred.txt', stateFile('cred.txt')],
  ]) {
    if (remove(p)) removed.push(name);
  }
}

if (removed.length === 0) {
  logln('无登录态可清除');
} else {
  logln(`已清除：${removed.join(', ')}`);
  if (!all) console.log('  加密凭据仍保留，清除时加 --all');
}
