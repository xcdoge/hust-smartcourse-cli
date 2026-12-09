// 终端着色：只在真终端启用，尊重 NO_COLOR，可用 HSC_COLOR 强制
const mode = String(process.env.HSC_COLOR || '').toLowerCase();
let use = false;
if (mode === 'always' || mode === '1' || mode === 'true') use = true;
else if (mode === 'never' || mode === '0' || mode === 'false') use = false;
else use = !!process.stdout.isTTY && !process.env.NO_COLOR;

const wrap = (code) => (s) => (use && s ? `\x1b[${code}m${s}\x1b[0m` : String(s));

export const red = wrap(31);
export const green = wrap(32);
export const yellow = wrap(33);
export const cyan = wrap(36);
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
