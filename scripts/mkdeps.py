#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""把 opensingbox 的 OpenWrt 依赖闭包收进一个 zip，用于离线安装。

用法：
  python3 scripts/mkdeps.py --fmt ipk --release 24.10.5 --target x86 --subtarget 64 \
      --arch x86_64 --out out --pkg out/opensingbox_0.1.0-1_x86_64.ipk

  python3 scripts/mkdeps.py --fmt apk --release 25.12.7 --target x86 --subtarget 64 \
      --arch x86_64 --out out --pkg out/opensingbox-0.1.0-r1.apk

产物：
  <out>/opensingbox-deps-<fmt>-<arch>.zip
    ├── install.sh                  离线安装脚本（在路由器上跑）
    ├── manifest.txt                清单：包名 版本 说明
    ├── opensingbox_*.ipk / .apk    本体（给了 --pkg 才有）
    └── deps/*.ipk / *.apk          依赖闭包

两条实现路线：
  ipk：官方 Packages 索引是纯文本，自己解析依赖并逐个下载（不需要任何 OpenWrt 工具）。
       是 gzip 压缩的索引也认（会自动解）。
  apk：索引 packages.adb 是 apk-tools 3 的二进制 ADB，没法手解析，所以必须用 apk 命令
       自己算闭包（apk fetch --recursive）。CI 里用 SDK 的 host apk；本地跑请先把它放进 PATH：
         export PATH=$SDK/staging_dir/host/bin:$PATH
"""

import argparse
import gzip
import io
import os
import shutil
import subprocess
import sys
import urllib.error
import urllib.request
import zipfile

DEFAULT_BASE = "https://downloads.openwrt.org"
# 包管理器自己的 feed 目录（不同版本有的目录不存在，404 直接跳过）
FEEDS = ["base", "packages", "luci", "routing", "telephony"]

# 这些包属于固件本身，不该塞进离线包：
#   kernel —— kmod-* 依赖 kernel (= 6.6.x-1-xxxx)，但路由器上本来就有，带上反而会撞版本
#   libc   —— 换掉系统 libc 是危险的，已装就满足
SKIP = {"kernel", "libc", "libgcc", "libgcc1"}

# 虚拟包（Provides）有多个实现时优先选谁。opkg 按索引顺序随便挑一个，
# 但 tc-tiny / tc-bpf 缺少 htb 队列，装了限速就废；所以这里钉死完整版。
PROVIDER_PREF = {
    "tc": ["tc-full"],
    "nftables": ["nftables-json"],
}

DEFAULT_DEPS = [
    "ca-bundle",
    "kmod-tun",
    "ip-full",
    "nftables",
    "tc",
    "kmod-ifb",
    "kmod-sched-core",
]


def log(msg):
    print(msg, flush=True)


def fetch(url, timeout=60):
    req = urllib.request.Request(url, headers={"User-Agent": "opensingbox-mkdeps/1"})
    with urllib.request.urlopen(req, timeout=timeout) as r:
        return r.read()


def fetch_optional(url):
    try:
        return fetch(url)
    except urllib.error.HTTPError as e:
        if e.code == 404:
            return None
        raise
    except urllib.error.URLError as e:
        log(f"  ! 取不到 {url}：{e}")
        return None


def clean_dep(token):
    """'libc (>= 1.2)' -> 'libc'；'nftables:json' -> 'nftables'"""
    t = token.strip()
    if not t or t.startswith("@"):
        return None
    t = t.split("(")[0].split(":")[0].strip()
    return t or None


def parse_packages_index(text, feed_url):
    """解析 opkg 的 Packages 文本索引，返回 {包名: {...}}"""
    out = {}
    stanza = {}
    for line in text.splitlines():
        if not line.strip():
            if "Package" in stanza:
                name = stanza["Package"]
                stanza["_url"] = feed_url
                out[name] = stanza
            stanza = {}
            continue
        if line[0] in " \t":  # Description 的续行
            continue
        if ":" not in line:
            continue
        k, v = line.split(":", 1)
        stanza[k.strip()] = v.strip()
    if "Package" in stanza:
        name = stanza["Package"]
        stanza["_url"] = feed_url
        out[name] = stanza
    return out


def discover_kmods(base, rel, target, subtarget, explicit=None):
    """kmod-* 在 kmods/<内核版本-1-哈希>/ 子目录里，版本目录名要实时发现。

    目录名形如 6.6.119-1-484466e2719a743506c36b4bb2103582，换固件就变，
    所以先请求目录列表（HTML）取第一个；取不到就用 --kmods 指定的。
    """
    if explicit:
        return explicit
    url = f"{base}/releases/{rel}/targets/{target}/{subtarget}/kmods/"
    html = fetch_optional(url)
    if not html:
        return None
    import re
    m = re.search(r'href="(\d[^"]*?)/"', html.decode("utf-8", "replace"))
    return m.group(1) if m else None


def idx_ipk(base, rel, target, subtarget, arch, kmods=None):
    """下全部索引并合并成一张表，同时建 Provides 索引"""
    urls = [f"{base}/releases/{rel}/targets/{target}/{subtarget}/packages/Packages"]
    urls += [f"{base}/releases/{rel}/packages/{arch}/{f}/Packages" for f in FEEDS]
    if kmods:
        urls.append(f"{base}/releases/{rel}/targets/{target}/{subtarget}/kmods/{kmods}/Packages")
    else:
        log("  ! 没找到 kmods 目录，内核模块（kmod-tun / kmod-ifb / kmod-sched-core）会缺")

    table, provides, sizes = {}, {}, {}
    for u in urls:
        raw = fetch_optional(u)
        if raw is None:
            continue
        if raw[:2] == b"\x1f\x8b":  # 有的版本索引是 .gz
            raw = gzip.decompress(raw)
        text = raw.decode("utf-8", "replace")
        parsed = parse_packages_index(text, u.rsplit("/", 1)[0])
        if not parsed:
            continue
        log(f"  索引 {u.split('/releases/')[-1]}：{len(parsed)} 个包")
        for name, st in parsed.items():
            table.setdefault(name, st)
            sizes[name] = int(st.get("Size") or 0)
            for p in (st.get("Provides") or "").split(","):
                p = clean_dep(p)
                if not p:
                    continue
                cur = provides.get(p)
                if cur is None or name in PROVIDER_PREF.get(p, []):
                    provides[p] = name
    return table, provides


def closure_ipk(table, provides, roots):
    seen, order, missing = set(), [], set()
    queue = list(roots)
    while queue:
        name = queue.pop(0)
        if name in seen or name in SKIP:
            continue
        st = table.get(name)
        if st is None:
            real = provides.get(name)
            if real and real not in seen:
                st = table.get(real)
                name = real
            if st is None:
                missing.add(name)
                continue
        seen.add(name)
        order.append(name)
        for d in (st.get("Depends") or "").split(","):
            d = clean_dep(d)
            if d and d not in seen:
                queue.append(d)
    return order, missing


def download_ipk(table, order, outdir):
    os.makedirs(outdir, exist_ok=True)
    total = 0
    for name in order:
        st = table[name]
        fn = st.get("Filename")
        if not fn:
            log(f"  ! {name} 没有 Filename 字段，跳过")
            continue
        fn = fn.lstrip("./")
        url = st["_url"].rstrip("/") + "/" + os.path.basename(fn)
        dst = os.path.join(outdir, os.path.basename(fn))
        if not os.path.exists(dst):
            data = fetch(url, timeout=120)
            with open(dst, "wb") as f:
                f.write(data)
        total += os.path.getsize(dst)
        log(f"  + {os.path.basename(dst):<44} {os.path.getsize(dst)//1024:>6} KB")
    return total


def run(cmd):
    log("  $ " + " ".join(cmd))
    subprocess.run(cmd, check=True)


def closure_apk(base, rel, target, subtarget, arch, roots, outdir, kmods=None):
    """apk 索引是二进制 ADB，交给 apk fetch --recursive 算闭包"""
    if not shutil.which("apk"):
        log("错误：找不到 apk 命令。apk 格式的索引没法手解析，必须用 apk-tools 3。")
        log("      CI 里用 SDK 的 host apk：export PATH=$SDK/staging_dir/host/bin:$PATH")
        sys.exit(2)

    # apk-tools 3 的 repository 要直接指向 packages.adb 这个文件
    # （给目录它会自己往下拼 /<arch>/APKINDEX.tar.gz，那是 apk 2 的老习惯，25.12 上必然 404）
    repos = [
        f"{base}/releases/{rel}/targets/{target}/{subtarget}/packages/packages.adb",
        f"{base}/releases/{rel}/packages/{arch}/base/packages.adb",
        f"{base}/releases/{rel}/packages/{arch}/packages/packages.adb",
        f"{base}/releases/{rel}/packages/{arch}/luci/packages.adb",
        f"{base}/releases/{rel}/packages/{arch}/routing/packages.adb",
        f"{base}/releases/{rel}/packages/{arch}/telephony/packages.adb",
        f"{base}/releases/{rel}/packages/{arch}/video/packages.adb",
    ]
    if kmods:
        repos.append(f"{base}/releases/{rel}/targets/{target}/{subtarget}/kmods/{kmods}/packages.adb")
    else:
        log("  ! 没找到 kmods 目录，内核模块（kmod-tun / kmod-ifb / kmod-sched-core）会缺")
    os.makedirs(outdir, exist_ok=True)

    # apk-tools 3 的全局选项要放在子命令前面
    base_cmd = ["apk", "--arch", arch, "--allow-untrusted", "--no-cache"]
    for r in repos:
        base_cmd += ["--repository", r]

    cmd = base_cmd + ["fetch", "--recursive", "--output", outdir] + list(roots)
    run(cmd)

    # 清掉不该带的（apk fetch 会按依赖拉，一般不会拉到 kernel，保险起见过滤）
    for fn in os.listdir(outdir):
        for bad in SKIP:
            if fn.startswith(bad + "-") or fn == bad:
                os.remove(os.path.join(outdir, fn))
                log(f"  - 去掉 {fn}（固件自带）")
    return sum(os.path.getsize(os.path.join(outdir, f)) for f in os.listdir(outdir))


INSTALL_IPK = """#!/bin/sh
# opensingbox 离线安装（.ipk / opkg）
set -e
cd "$(dirname "$0")"

echo "==> 先装依赖"
opkg install --force-reinstall deps/*.ipk

echo "==> 再装面板"
if ls opensingbox_*.ipk >/dev/null 2>&1; then
	opkg install --force-reinstall opensingbox_*.ipk
else
	echo "（本包里没有 opensingbox 本体，只装了依赖）"
fi

echo "==> 完成，访问 http://<路由器IP>:3323"
echo "    首次进面板会自动下载 sing-box / mihomo 内核（约 1-2 分钟）"
"""

INSTALL_APK = """#!/bin/sh
# opensingbox 离线安装（.apk / apk-tools 3）
set -e
cd "$(dirname "$0")"

echo "==> 装依赖"
apk add --allow-untrusted deps/*.apk

echo "==> 装面板"
if ls opensingbox-*.apk >/dev/null 2>&1; then
	apk add --allow-untrusted opensingbox-*.apk
else
	echo "（本包里没有 opensingbox 本体，只装了依赖）"
fi

echo "==> 完成，访问 http://<路由器IP>:3323"
"""


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--fmt", required=True, choices=["ipk", "apk"])
    ap.add_argument("--release", required=True, help="固件版本，如 24.10.5 / 25.12.7")
    ap.add_argument("--target", required=True, help="如 x86 / armsr")
    ap.add_argument("--subtarget", required=True, help="如 64 / armv8")
    ap.add_argument("--arch", required=True, help="包架构，如 x86_64 / aarch64_generic")
    ap.add_argument("--out", required=True, help="输出目录")
    ap.add_argument("--pkg", default=None, help="opensingbox 本体（可选）")
    ap.add_argument("--mirror", default=os.environ.get("OPENSINGBOX_MIRROR", DEFAULT_BASE),
                    help="下载站前缀，默认 https://downloads.openwrt.org")
    ap.add_argument("--deps", default=",".join(DEFAULT_DEPS),
                    help="入口依赖，逗号分隔（默认取 openwrt/Makefile 里那串）")
    ap.add_argument("--kmods", default=None,
                    help="内核模块目录名（如 6.6.119-1-484466e...），默认自动发现")
    args = ap.parse_args()

    base = args.mirror.rstrip("/")
    roots = []
    for d in args.deps.split(","):
        d = d.strip()
        if not d:
            continue
        # 虚拟名换真实名：apk 的 solver 会挑 tc-tiny（没 htb）、nftables-nojson，
        # 拿它们做限速/规则会缺能力，这里直接点名完整版
        roots.extend(PROVIDER_PREF.get(d, [d]))
    outdir = os.path.abspath(args.out)
    depsdir = os.path.join(outdir, "deps")
    os.makedirs(depsdir, exist_ok=True)

    log(f"== {args.fmt} / OpenWrt {args.release} / {args.target}-{args.subtarget} / {args.arch}")
    log(f"== 入口依赖：{' '.join(roots)}")

    kmods = discover_kmods(base, args.release, args.target, args.subtarget, args.kmods)
    if kmods:
        log(f"== 内核模块目录：{kmods}")

    if args.fmt == "ipk":
        table, provides = idx_ipk(base, args.release, args.target, args.subtarget, args.arch, kmods)
        if not table:
            log("错误：一个索引都没下来，检查 --release / --target / --subtarget / --arch / --mirror")
            sys.exit(1)
        order, missing = closure_ipk(table, provides, roots)
        if missing:
            log(f"  ! 这些依赖在索引里找不到，已跳过：{' '.join(sorted(missing))}")
        log(f"== 闭包 {len(order)} 个包，开始下载")
        size = download_ipk(table, order, depsdir)
        entries = [(table[n]["Package"], table[n].get("Version", "?"),
                    table[n].get("Description", "").strip()) for n in order]
    else:
        size = closure_apk(base, args.release, args.target, args.subtarget,
                           args.arch, roots, depsdir, kmods)
        entries = [(fn, "", "") for fn in sorted(os.listdir(depsdir))]

    # 本体拷进 zip 根目录
    pkgname = None
    if args.pkg and os.path.exists(args.pkg):
        pkgname = os.path.basename(args.pkg)
        dst = os.path.join(outdir, pkgname)
        # --pkg 就在 --out 里时源和目标同一个文件，shutil.copy2 会抛 SameFileError
        if os.path.abspath(dst) != os.path.abspath(args.pkg):
            shutil.copy2(args.pkg, dst)
        log(f"== 本体 {pkgname}")
    elif args.pkg:
        log(f"  ! 找不到 {args.pkg}，zip 里只放依赖")

    # install.sh
    inst = INSTALL_IPK if args.fmt == "ipk" else INSTALL_APK
    with open(os.path.join(outdir, "install.sh"), "w", newline="\n") as f:
        f.write(inst)
    os.chmod(os.path.join(outdir, "install.sh"), 0o755)

    # manifest
    lines = [f"opensingbox 离线依赖包",
             f"格式: {args.fmt}  固件: OpenWrt {args.release}  target: {args.target}/{args.subtarget}  架构: {args.arch}",
             f"依赖包数: {len(os.listdir(depsdir))}  依赖体积: {size//1024//1024} MB",
             ""]
    if pkgname:
        lines.append(f"[本体] {pkgname}")
    lines.append("[依赖]")
    for name, ver, desc in entries:
        lines.append(f"  {name:<28} {ver:<22} {desc[:60]}")
    with open(os.path.join(outdir, "manifest.txt"), "w", newline="\n") as f:
        f.write("\n".join(lines) + "\n")

    # 打 zip
    zip_path = os.path.join(outdir, f"opensingbox-deps-{args.fmt}-{args.arch}.zip")
    if os.path.exists(zip_path):
        os.remove(zip_path)
    with zipfile.ZipFile(zip_path, "w", zipfile.ZIP_DEFLATED, compresslevel=6) as z:
        z.write(os.path.join(outdir, "install.sh"), "install.sh")
        z.write(os.path.join(outdir, "manifest.txt"), "manifest.txt")
        if pkgname:
            z.write(os.path.join(outdir, pkgname), pkgname)
        for fn in sorted(os.listdir(depsdir)):
            z.write(os.path.join(depsdir, fn), "deps/" + fn)

    log(f"== 产物 {zip_path}  {os.path.getsize(zip_path)//1024} KB")


if __name__ == "__main__":
    main()
