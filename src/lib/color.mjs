// 终端着色：是终端就上色，管道/重定向自动关掉
const use = !!process.stdout.isTTY;

const wrap = (code) => (s) => (use && s ? `\x1b[${code}m${s}\x1b[0m` : String(s));

export const red = wrap(31);
export const green = wrap(32);
export const yellow = wrap(33);
export const cyan = wrap(36);
export const brightCyan = wrap('1;96');
export const magenta = wrap(35);
export const bold = wrap(1);
export const dim = wrap(2);

// 仿 zhs 的进度条：[####      ] 99.5%
export function progressBar(cur, total, width = 24) {
  const w = width > 0 ? width : 24;
  if (!(total > 0)) return dim('[') + dim(' '.repeat(w)) + dim('] ') + '0.0%';
  let p = cur / total;
  if (p > 1) p = 1;
  if (p < 0) p = 0;
  const filled = Math.floor(w * p);
  const pct = (p * 100).toFixed(1) + '%';
  return (
    dim('[') + cyan('#'.repeat(filled)) + dim(' '.repeat(w - filled)) + dim('] ') + (p >= 1 ? green(pct) : pct)
  );
}

// stamp 运行时输出的时间前缀 [HH:MM:SS]（绿色，与 Go 版一致）
const pad = (n) => String(n).padStart(2, '0');
export function stamp() {
  const d = new Date();
  return green(`[${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}]`);
}

// logln 带时间戳的行输出；表格、帮助文本仍用 console.log
export function logln(...args) {
  console.log(stamp() + ' ' + args.join(' '));
}
