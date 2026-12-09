#!/usr/bin/env python3
"""打源码包：顶层目录固定为 hust-smartcourse-cli-<版本>。

用法:
    python tools/pack.py 1.5.4

排除 .git / state / dist / node_modules / *.exe / *.log。
"""
import os
import sys
import zipfile

def main() -> int:
    if len(sys.argv) != 2:
        print("用法: python tools/pack.py <版本号>")
        return 1
    ver = sys.argv[1]
    root = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
    top = f"hust-smartcourse-cli-{ver}"
    out = os.path.join(root, "dist", f"{top}.zip")
    skip_dirs = {".git", "state", "dist", "node_modules"}

    os.makedirs(os.path.dirname(out), exist_ok=True)
    if os.path.exists(out):
        os.remove(out)

    count = 0
    with zipfile.ZipFile(out, "w", zipfile.ZIP_DEFLATED) as z:
        for dp, dn, fn in os.walk(root):
            dn[:] = [d for d in dn if d not in skip_dirs]
            for f in fn:
                if f.endswith((".exe", ".log")):
                    continue
                full = os.path.join(dp, f)
                rel = os.path.relpath(full, root)
                z.write(full, f"{top}/{rel}")
                count += 1
    print(f"已生成 {out}（{count} 个文件，{os.path.getsize(out) / 1024:.1f} KB）")
    return 0

if __name__ == "__main__":
    sys.exit(main())
