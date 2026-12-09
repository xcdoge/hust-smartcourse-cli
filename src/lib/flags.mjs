// 未知选项校验：拼错的 --speeed=3 不能被静默忽略，否则看起来像"没生效"。
// 表里只列各脚本接受的选项；-h / --help 一律放行。

const ALLOWED = {
  'login.mjs': ['--qr', '-q', '--pw', '-p', '--password', '--force', '-f'],
  'login-qr.mjs': ['--force', '-f'],
  'login-pw.mjs': ['--manual', '--code', '--phone-code', '--force', '-f', '--save'],
  'logout.mjs': ['--all', '-a'],
  'cred.mjs': ['--types'],
  'config.mjs': [],
  'init.mjs': ['--no-scan', '--refresh', '-r'],
  'course.mjs': [],
  'scan.mjs': [],
  'play.mjs': ['--all', '--id', '--objectid', '--jobid', '--speed', '--tick', '--limit', '--dry', '--mute', '--force', '--jump', '--max'],
  'doc.mjs': ['--all', '--id'],
  'quiz.mjs': ['--id', '--only', '--no-cache', '--clear'],
  'solve.mjs': ['--only', '--no-cache', '--types'],
  'probe-session.mjs': [],
  'import-cookies.mjs': ['--check'],
};

/** 校验 argv（不含 node 与脚本路径），返回错误信息或空字符串 */
export function flagError(scriptName, argv) {
  const allowed = ALLOWED[scriptName];
  if (!allowed) return '';
  for (const a of argv) {
    if (!a.startsWith('-') || a === '-') continue;
    if (a === '-h' || a === '--help') continue;
    const name = a.includes('=') ? a.slice(0, a.indexOf('=')) : a;
    if (!allowed.includes(name)) {
      return `未知选项 "${a}"，执行 node src/${scriptName} --help 查看用法`;
    }
  }
  return '';
}

/** 有未知选项就打印错误并退出 */
export function requireKnownFlags(scriptName, argv = process.argv.slice(2)) {
  const err = flagError(scriptName, argv);
  if (err) {
    console.error('hsc: ' + err);
    process.exit(1);
  }
}
