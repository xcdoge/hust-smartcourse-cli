#!/usr/bin/env node
// 发版前查版本现状：远端 tag / release 与本地的差异，并给出下一个版本号
//
//   node tools/version-state.mjs
//
// 规则：远端已有的版本号不能再改指向（已经发出去就收不回）。
import { execSync } from 'node:child_process';

const REPO = 'xcdoge/hust-smartcourse-cli';
const API = `https://api.github.com/repos/${REPO}`;

const cmp = (a, b) => {
  const pa = a.replace(/^v/, '').split('.').map(Number);
  const pb = b.replace(/^v/, '').split('.').map(Number);
  for (let i = 0; i < 3; i++) if (pa[i] !== pb[i]) return pa[i] - pb[i];
  return 0;
};

async function api(path) {
  let lastErr;
  for (let i = 0; i < 3; i++) {
    try {
      const res = await fetch(API + path, {
        headers: { 'user-agent': 'hsc-version-state', accept: 'application/vnd.github+json' },
        signal: AbortSignal.timeout(20000),
      });
      if (!res.ok) throw new Error(`GitHub API ${path} -> HTTP ${res.status}`);
      return await res.json();
    } catch (e) {
      lastErr = e;
      await new Promise((r) => setTimeout(r, 800 * (i + 1)));
    }
  }
  throw new Error(`连不上 GitHub（${lastErr?.message || lastErr}），检查代理或稍后再试`);
}

const localTags = execSync('git tag -l', { encoding: 'utf8' })
  .split('\n')
  .map((s) => s.trim())
  .filter(Boolean);

const remoteTagList = await api('/tags?per_page=100');
const remoteTags = remoteTagList.map((t) => t.name);
// GitHub 的 /tags 直接给出解引用后的 commit sha，不用再逐个查 ref/tags
const remoteCommit = new Map(remoteTagList.map((t) => [t.name, t.commit.sha.slice(0, 7)]));
const releases = new Map((await api('/releases?per_page=100')).map((r) => [r.tag_name, r.assets.length]));

console.log(`仓库 ${REPO}`);
console.log(`本地 tag: ${localTags.sort(cmp).join(', ') || '(无)'}`);
console.log(`远端 tag: ${remoteTags.sort(cmp).join(', ') || '(无)'}`);
console.log();

let bad = 0;
for (const name of remoteTags.sort(cmp)) {
  const rt = remoteCommit.get(name) || '?';
  let lt = '';
  try {
    lt = execSync(`git rev-list -n1 ${name}`, { encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'] }).trim().slice(0, 7);
  } catch {}
  const assets = releases.has(name) ? `${releases.get(name)} 个附件` : '无 release';
  if (!lt) {
    console.log(`  ${name.padEnd(8)} 远端 ${rt}（${assets}）  本地没有 → 先 git fetch --tags`);
    bad++;
  } else if (lt !== rt) {
    console.log(`  ${name.padEnd(8)} 远端 ${rt}（${assets}） 本地 ${lt} ← 不一致，本地应还原到远端`);
    bad++;
  }
}

const all = [...new Set([...localTags, ...remoteTags])].sort(cmp);
if (all.length) {
  const last = all[all.length - 1].replace(/^v/, '').split('.').map(Number);
  console.log(`\n最新版本 ${all[all.length - 1]}，发布新版本请用 v${last[0]}.${last[1]}.${last[2] + 1}`);
  console.log(`minor 位冻结在 ${last[0]}.${last[1]}，只递增补丁位；破坏性改动才升到 ${last[0]}.${last[1] + 1}.0。`);
  console.log('远端已发布的版本号一律不能再改指向，新改动请开新号。');
}
if (bad === 0) console.log('\n本地与远端一致');
process.exit(bad === 0 ? 0 : 1);
