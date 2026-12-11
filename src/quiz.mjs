// 章节测验：抓题 + 自动作答 + 交卷
//   node src/quiz.mjs dump        抓所有未完成测验的题目 -> state/quizzes.json / state/quiz-readable.txt
//   node src/quiz.mjs submit      读取 state/answers.json 并逐份交卷
//   node src/quiz.mjs submit --only=<index>   只交某一份
import fs from 'node:fs';
import { CookieJar, follow } from './lib/http.mjs';
import { SMART_ORIGIN, COOKIES, STATE, COURSE_ID, CLAZZ_ID, CPI, requireTarget, stateFile} from './lib/const.mjs';
import { braceMatch } from './lib/brace.mjs';
import { parseQuiz } from './lib/quiz-parse.mjs';


// --id=N：先切课程再重放自身（const.mjs 在 import 时读 target，必须换进程）
import { maybeHelp } from './lib/help.mjs';
import {bold, cyan, dim, green, magenta, red, yellow, logln} from './lib/color.mjs';
maybeHelp('quiz');
requireKnownFlags('quiz.mjs');

const __idArg = process.argv.slice(2).find((a) => a.startsWith('--id='));
if (__idArg) {
  const { switchCourse } = await import('./lib/courses.mjs');
  await switchCourse(Number(__idArg.slice(5)));
  const { spawnSync } = await import('node:child_process');
  const rest = process.argv.slice(2).filter((a) => !a.startsWith('--id='));
  const r = spawnSync(process.execPath, [process.argv[1], ...rest], { stdio: 'inherit' });
  process.exit(r.status ?? 0);
}


const UA =
  'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36';
export const BROWSER_HEADERS = {
  'user-agent': UA,
  accept: 'text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8',
  'accept-language': 'zh-CN,zh;q=0.9',
  'sec-fetch-dest': 'iframe',
  'sec-fetch-mode': 'navigate',
  'sec-fetch-site': 'same-origin',
  'upgrade-insecure-requests': '1',
};

const argv = Object.fromEntries(
  process.argv.slice(2).map((a) => {
    const [k, v = 'true'] = a.replace(/^--/, '').split('=');
    return [k, v];
  })
);
const mode = process.argv[2];

// 登录态与课程快照按需加载：solve 不需要它们，import 时不该因为文件缺失而崩
const jar = new CookieJar();
let _loaded = false;
function ensureSession() {
  if (_loaded) return;
  if (!fs.existsSync(COOKIES)) throw new Error('未登录，先执行 node src/login.mjs');
  jar.load(JSON.parse(fs.readFileSync(COOKIES, 'utf8')));
  _loaded = true;
}
let _course = null;

function getCourse() {
  if (_course) return _course;
  if (!fs.existsSync(stateFile('course.json'))) throw new Error('缺少 state/course.json，先执行 node src/course.mjs');
  _course = JSON.parse(fs.readFileSync(stateFile('course.json'), 'utf8'));
  // 快照可能是另一门课的（切课后没重抓），拿它抓题/交卷会一直 403
  const snapId = _course?.target?.courseId || '';
  if (snapId && COURSE_ID && String(snapId) !== String(COURSE_ID)) {
    throw new Error(`课程快照属于另一门课（courseId ${snapId}），请先执行 node src/course.mjs`);
  }
  return _course;
}
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

function abs(url) {
  return url.startsWith('http') ? url : SMART_ORIGIN + (url.startsWith('/') ? url : '/' + url);
}

async function getText(url, referer) {
  const r = await fetch(abs(url), {
    headers: { ...BROWSER_HEADERS, cookie: jar.header(abs(url)), ...(referer ? { referer } : {}) },
    redirect: 'follow',
  });
  return { status: r.status, text: await r.text(), url: r.url };
}

function margOf(html) {
  const m = html.match(/mArg\s*=\s*\{/);
  if (!m) return null;
  const s = html.indexOf('{', m.index);
  const e = braceMatch(html, s);
  if (e < 0) return null;
  try {
    return JSON.parse(html.slice(s, e + 1));
  } catch {
    return null;
  }
}

async function ktokenOf(chapterId) {
  const url =
    `${SMART_ORIGIN}/mooc-ans/knowledge/cards?clazzid=${CLAZZ_ID}&courseid=${getCourse().courseId}` +
    `&knowledgeid=${chapterId}&num=0&ut=s&cpi=${CPI}&v=2025-0424-1038-4&mooc2=1&isMicroCourse=false&editorPreview=0&crossId=`;
  const { text } = await getText(url);
  return margOf(text)?.defaults?.ktoken || '';
}

async function utEnc() {
  const ch = getCourse().chapters[0];
  const url =
    `${SMART_ORIGIN}/mycourse/studentstudy?chapterId=${ch.knowledgeId}&courseId=${getCourse().courseId}` +
    `&clazzid=${CLAZZ_ID}&cpi=${CPI}&enc=${getCourse().studyEnc}&mooc2=1&hidetype=0`;
  const { text } = await getText(url);
  return (text.match(/utEnc\s*=\s*"([0-9a-f]{32})"/) || [])[1] || '';
}

function workUrl(w, ktoken, ut) {
  const q =
    'api=1&workId=' + w.workId + '&jobid=' + encodeURIComponent(w.jobid) + '&originJobId=' + encodeURIComponent(w.jobid) +
    '&needRedirect=true&skipHeader=true&knowledgeid=' + w.chapterId + '&ktoken=' + ktoken + '&cpi=' + CPI +
    '&ut=s&clazzId=' + CLAZZ_ID + '&type=&enc=' + w.enc + '&utenc=' + ut + '&mooc2=1&courseid=' + getCourse().courseId;
  return `${SMART_ORIGIN}/mooc-ans/api/work?${q}`;
}

// ---------------- dump ----------------
async function peek(idx) {
  const ut = await utEnc();
  const w = getCourse().works[Math.min(idx, getCourse().works.length - 1)];
  const kt = await ktokenOf(w.chapterId);
  const { status, text } = await getText(workUrl(w, kt, ut), `${SMART_ORIGIN}/ananas/modules/work/index.html?v=1`);
  const f = stateFile('quiz-page-' + idx + '.html');
  fs.writeFileSync(f, text);
  logln('HTTP', status, '写入', f, text.length, '字节 |', w.title);
}

async function dump() {
  const ut = await utEnc();
  logln('utEnc =', ut ? ut.slice(0, 8) + '…' : '未拿到');
  const works = getCourse().works || [];
  const out = [];
  for (let i = 0; i < works.length; i++) {
    const w = works[i];
    const kt = await ktokenOf(w.chapterId);
    const pageUrl = workUrl(w, kt, ut);
    const { status, text } = await getText(pageUrl, `${SMART_ORIGIN}/ananas/modules/work/index.html?v=1`);
    if (status !== 200) {
      logln(`${i + 1}/${works.length} HTTP${status} ${w.title}`);
      continue;
    }
    const title = (text.match(/<title>([^<]*)<\/title>/) || [])[1] || '';
    if (/已批阅|查看作业/.test(title)) {
      logln(`${i + 1}/${works.length} 已提交，跳过 ${w.title.slice(0, 20)}`);
      continue;
    }
    const questions = parseQuiz(text);
    const formTag = (text.match(/<form[^>]*id="form1"[^>]*>/i) || text.match(/<form[^>]*name="form1"[^>]*>/i) || [])[0] || '';
    const action = (formTag.match(/action="([^"]+)"/i) || [])[1] || '';
    const hidden = {};
    for (const hm of text.matchAll(/<input[^>]*type="hidden"[^>]*>/g)) {
      const nm = (hm[0].match(/name="([^"]+)"/) || [])[1];
      const vl = (hm[0].match(/value="([^"]*)"/) || [])[1] ?? '';
      if (nm) hidden[nm] = vl.replace(/&amp;/g, '&');
    }
    out.push({ index: out.length, work: w, action, pageUrl, hidden, questions });
    if (title.trim() === '500' || text.length < 3000) {
      logln(`${i + 1}/${works.length} 平台返回错误页（标题 ${title.trim() || '空'}，${text.length} 字节），跳过 ${w.title.slice(0, 20)}`);
      continue;
    }
    logln(`${i + 1}/${works.length} ${questions.length} 题 ${w.title.slice(0, 24)}`);
    await sleep(200);
  }
  fs.writeFileSync(stateFile('quizzes.json'), JSON.stringify(out, null, 2));
  // 可读版
  const lines = [];
  for (const q of out) {
    lines.push(`\n===== [${q.index}] ${q.work.title}（${q.questions.length}题）=====`);
    for (const x of q.questions) {
      lines.push(`\n${x.stem}  [${x.typeLabel} qid=${x.qid} ${x.score}分]`);
      x.options.forEach((o) => lines.push(`  ${o.value}. ${o.text}`));
    }
  }
  fs.writeFileSync(stateFile('quiz-readable.txt'), lines.join('\n'));
  logln(`共 ${out.length} 份未完成测验，题目总数 ${out.reduce((a, q) => a + q.questions.length, 0)}`);
  console.log('已写 state/quiz/quizzes.json / state/quiz/quiz-readable.txt');
}

// ---------------- submit ----------------
async function submit() {
  const quizzes = JSON.parse(fs.readFileSync(stateFile('quizzes.json'), 'utf8'));
  const answersFile = stateFile('answers.json');
  if (!fs.existsSync(answersFile)) {
    logln('缺少 state/quiz/answers.json，格式：{"<index>": {"<qid>": "A"}}');
    return;
  }
  const answers = JSON.parse(fs.readFileSync(answersFile, 'utf8'));
  const only = argv.only !== undefined ? Number(argv.only) : null;
  const dry = argv.dry !== undefined || process.argv.includes('--dry');
  const targets = only === null ? quizzes : quizzes.filter((q) => q.index === only);
  const results = [];
  let dryCount = 0;
  let dryQ = 0;
  let dryBlank = 0;
  for (const q of targets) {
    const ans = answers[q.index] || answers[String(q.index)];
    if (!ans || Object.keys(ans).length === 0) {
      logln(`[${q.index}] 没有可作答题，跳过 ${q.work.title}`);
      results.push({ index: q.index, ok: false, reason: '无答案' });
      continue;
    }
    if (dry) {
      let filled = 0;
      let missing = 0;
      let shown = 0;
      logln(`[${q.index}] ${q.work.title}  题目 ${q.questions.length}`);
      for (const x of q.questions) {
        const v = ans[x.qid] ?? ans[String(x.qid)];
        const text = Array.isArray(v) ? v.join(' | ') : v === undefined || v === null ? '' : String(v);
        if (!text) {
          missing++;
          continue;
        }
        filled++;
        if (shown < 20) {
          logln(`    ${x.qid}  ${String(x.typeLabel || '').slice(0, 6)}  ${text.slice(0, 60)}`);
          shown++;
        }
      }
      if (filled > shown) logln(`    其余 ${filled - shown} 题略`);
      logln(`    已答 ${filled}，未答 ${missing}`);
      dryCount++;
      dryQ += filled;
      dryBlank += missing;
      continue;
    }
    // 交出前先调 /work/validate（浏览器同款），拿 submitted enc
    let vEnc = '';
    try {
      const vu =
        `${SMART_ORIGIN}/mooc-ans/work/validate?classId=${CLAZZ_ID}&courseId=${getCourse().courseId}` +
        `&knowledgeId=${q.work.chapterId}&cpi=${CPI}`;
      const vr = await fetch(vu, {
        headers: { ...BROWSER_HEADERS, cookie: jar.header(vu), referer: q.pageUrl, 'x-requested-with': 'XMLHttpRequest' },
      });
      const vt = await vr.text();
      let vj = null;
      try { vj = JSON.parse(vt); } catch {}
      if (vj && vj.status === 1) { logln(`[${q.index}] 账号异常，跳过`); continue; }
      vEnc = Array.isArray(vj) ? String(vj[0] ?? '') : '';
    } catch {}

    const body = new URLSearchParams();
    for (const [k, v] of Object.entries(q.hidden)) body.set(k, v);
    body.set('enc', vEnc);
    body.set('pyFlag', '');
    body.set('answerwqbid', q.questions.map((x) => x.qid).filter(Boolean).join(',') + ',');
    let filled = 0;
    for (const x of q.questions) {
      const v = ans[x.qid] ?? ans[String(x.qid)];
      if (v === undefined || v === null || v === '') continue;
      // 填空题（answertype=2）：浏览器端把每空内容拼成
      //   [{"content":"...","name":"1"},{"content":"...","name":"2"}]
      // 再写进 #answer<qid>；单写文本会导致「我的答案」空白、得 0 分
      if (x.qtype === 2 || x.typeLabel.includes('填空')) {
        const parts = Array.isArray(v) ? v : String(v).split(/\|\|/);
        const arr = parts.map((c, i) => ({ content: String(c), name: String(i + 1) }));
        body.set('answer' + x.qid, JSON.stringify(arr));
        parts.forEach((c, i) => body.set('answerEditor' + x.qid + (i + 1), String(c)));
      } else {
        body.set('answer' + x.qid, Array.isArray(v) ? v.join('') : String(v));
      }
      // 关键：answertype 必须沿用页面里的隐藏域（填空=2、单选=0、多选=1、判断=3），
      // 不能用自己的题型推断覆盖，否则服务端会按错误题型解析答案
      if (!body.has('answertype' + x.qid)) body.set('answertype' + x.qid, String(x.qtype));
      filled++;
    }
    // 页面的 form action 有三种形态，必须落到 /mooc-ans/work/ 而不是 /mooc-ans/api/
    // （后者是 404：练习题给的是相对地址 addStudentWorkNewWeb?...，按页面路径解析会拼错）
    let url;
    if (!q.action) url = `${SMART_ORIGIN}/mooc-ans/work/addStudentWorkNewWeb`;
    else if (q.action.startsWith('addStudentWorkNewWeb')) url = `${SMART_ORIGIN}/mooc-ans/work/${q.action}`;
    else if (q.action.includes('/mooc-ans/api/addStudentWorkNewWeb'))
      url = new URL(q.action.replace('/mooc-ans/api/addStudentWorkNewWeb', '/mooc-ans/work/addStudentWorkNewWeb'), q.pageUrl).toString();
    else url = new URL(q.action, q.pageUrl || SMART_ORIGIN).toString();
    url += '&ua=pc&formType=post&saveStatus=1&pos=&version=1';
    let resp;
    try {
      const r = await fetch(url, {
        method: 'POST',
        headers: {
          ...BROWSER_HEADERS,
          cookie: jar.header(url),
          'content-type': 'application/x-www-form-urlencoded; charset=UTF-8',
          'x-requested-with': 'XMLHttpRequest',
          referer: q.pageUrl || `${SMART_ORIGIN}/ananas/modules/work/index.html?v=1`,
          origin: SMART_ORIGIN,
        },
        body: body.toString(),
      });
      const text = await r.text();
      let data = null;
      try {
        data = JSON.parse(text);
      } catch {}
      resp = { status: r.status, data, text: text.slice(0, 200) };
    } catch (e) {
      resp = { status: -1, err: String(e).slice(0, 120) };
    }
    const ok = resp.data?.status === true;
    if (!resp.data && /^\s*</.test(resp.text || '')) {
      const t = ((resp.text || '').match(/<title>([^<]*)<\/title>/) || [])[1] || '无标题';
      const why = /查看作业|已提交|已批阅/.test(resp.text) ? '作业已提交过，不能重复提交' : `平台返回 HTML 错误页（标题 ${t.trim()}）`;
      logln(`[${q.index}] ${red('提交失败')}：${why}`);
    } else if (ok) {
      logln(`[${q.index}] ${filled}/${q.questions.length} 题  ${green('已提交')}`);
    } else {
      const why = resp.data?.msg || resp.data?.error || (resp.data ? '服务端返回 status=false' : `HTTP ${resp.status}`);
      logln(`[${q.index}] ${red('提交失败')}：${why}`);
    }
    results.push({ index: q.index, ok, filled, resp });
    await sleep(1500);
  }
  if (dry) {
    if (dryCount === 0) logln('没有可提交的测验，quizzes.json 中无未完成项');
    else logln(`预演完成：${dryCount} 份测验，已答 ${dryQ} 题，未答 ${dryBlank} 题；去掉 --dry 即可提交`);
    return;
  }
  fs.writeFileSync(stateFile('quiz-submit-result.json'), JSON.stringify(results, null, 2));
  logln(`提交 ${results.filter((r) => r.ok).length}/${results.length} 成功`);
}

import path from 'node:path';
import { pathToFileURL } from 'node:url';
import { requireKnownFlags } from './lib/flags.mjs';
const isMain = process.argv[1] && pathToFileURL(process.argv[1]).href === import.meta.url;
if (isMain) {
  if (mode === 'dump') { requireTarget(); ensureSession(); await dump(); }
  else if (mode === 'submit') { requireTarget(); ensureSession(); await submit(); }
  else if (mode === 'peek') { requireTarget(); ensureSession(); await peek(Number(argv.only || 0)); }
  else if (mode === 'bank') {
    const { loadBank, saveBank, BANK_FILE_PATH } = await import('./lib/bank.mjs');
    if (argv.clear !== undefined || process.argv.includes('--clear') || process.argv.includes('-c')) {
      saveBank({});
      logln('题库缓存已清空');
    } else {
      const b = loadBank();
      const n = Object.keys(b).length;
      if (!n) {
        logln('题库为空，执行 node src/quiz.mjs solve 会自动积累');
      } else {
        const count = {};
        for (const e of Object.values(b)) count[e.kind] = (count[e.kind] || 0) + 1;
        logln(`题库共 ${n} 题  ${BANK_FILE_PATH}`);
        for (const k of ['choice', 'multi', 'judge', 'fill', 'essay']) {
          if (count[k]) console.log(`  ${k.padEnd(7)} ${count[k]}`);
        }
        console.log('');
        console.log('清空: node src/quiz.mjs bank --clear    跳过缓存: node src/quiz.mjs solve --no-cache');
      }
    }
  }
  else if (mode === 'solve') {
    const { runSolve } = await import('./solve.mjs');
    try {
      await runSolve();
    } catch (e) {
      console.error('hsc:', e.message || e);
      process.exit(1);
    }
  } else {
    const { HELP } = await import('./lib/help.mjs');
    console.log(HELP.quiz);
  }
}
