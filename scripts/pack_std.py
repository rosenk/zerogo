#!/usr/bin/env python3
"""Pack std/**/*.go into gostd/std.bin (ZGST binary archive) for single-exe embedding.

Evaluates Go `//go:build` constraints and `*_GOOS` / `*_GOARCH` filename suffixes for
ZeroGo's linux/amd64 purego target (Go 1.27.5).
"""
import os
import re
import struct

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
STD_DIR = os.path.join(ROOT, "std")
OUT_FILE = os.path.join(ROOT, "gostd", "std.bin")

ACTIVE_TAGS = {"linux", "amd64", "unix", "purego", "zerogo"} | {
    f"go1.{m}" for m in range(1, 28)
}
KNOWN_GOOS = {
    "linux", "windows", "darwin", "freebsd", "openbsd", "netbsd", "dragonfly",
    "solaris", "illumos", "aix", "plan9", "js", "wasip1", "android", "ios", "hurd",
}
KNOWN_GOARCH = {
    "amd64", "arm64", "386", "arm", "wasm", "ppc64", "ppc64le", "riscv64",
    "s390x", "mips", "mipsle", "mips64", "mips64le", "loong64",
}

TOKEN_RE = re.compile(r"\s*(&&|\|\||!|\(|\)|[A-Za-z0-9_.]+)")


def eval_build_expr(expr: str) -> bool:
    tokens = TOKEN_RE.findall(expr)
    pos = 0

    def parse_or() -> bool:
        nonlocal pos
        v = parse_and()
        while pos < len(tokens) and tokens[pos] == "||":
            pos += 1
            rhs = parse_and()
            v = v or rhs
        return v

    def parse_and() -> bool:
        nonlocal pos
        v = parse_unary()
        while pos < len(tokens) and tokens[pos] == "&&":
            pos += 1
            rhs = parse_unary()
            v = v and rhs
        return v

    def parse_unary() -> bool:
        nonlocal pos
        if pos >= len(tokens):
            return False
        t = tokens[pos]
        if t == "!":
            pos += 1
            return not parse_unary()
        if t == "(":
            pos += 1
            v = parse_or()
            if pos < len(tokens) and tokens[pos] == ")":
                pos += 1
            return v
        pos += 1
        return t in ACTIVE_TAGS

    return parse_or()


def matches_filename(fn: str) -> bool:
    stem = fn[:-3] if fn.endswith(".go") else fn
    parts = stem.split("_")
    if len(parts) < 2:
        return True
    last = parts[-1]
    if last in KNOWN_GOARCH:
        if last != "amd64":
            return False
        if len(parts) >= 3 and parts[-2] in KNOWN_GOOS and parts[-2] != "linux":
            return False
        return True
    if last in KNOWN_GOOS:
        return last == "linux"
    return True


def matches_build_tags(fn: str, data: bytes) -> bool:
    if not matches_filename(fn):
        return False
    for raw_line in data.splitlines()[:256]:
        line = raw_line.strip()
        if not line:
            continue
        if line.startswith(b"//"):
            if line.startswith(b"//go:build ") or line.startswith(b"//go:build\t"):
                expr = line[10:].decode("utf-8", errors="ignore").strip()
                if not eval_build_expr(expr):
                    return False
            continue
        if line.startswith(b"/*"):
            continue
        break
    return True


entries = []
skipped = 0
for dirpath, dirnames, filenames in os.walk(STD_DIR):
    dirnames.sort()
    for fn in sorted(filenames):
        if not fn.endswith(".go") or fn.endswith("_test.go"):
            continue
        full = os.path.join(dirpath, fn)
        with open(full, "rb") as f:
            data = f.read()
        if not matches_build_tags(fn, data):
            skipped += 1
            continue
        rel = os.path.relpath(full, STD_DIR).replace(os.sep, "/")
        entries.append((rel.encode("utf-8"), data))

entries.sort(key=lambda x: x[0])

os.makedirs(os.path.dirname(OUT_FILE), exist_ok=True)
with open(OUT_FILE, "wb") as out:
    out.write(b"ZGST")
    out.write(struct.pack("<I", len(entries)))
    for path_b, data_b in entries:
        out.write(struct.pack("<I", len(path_b)))
        out.write(path_b)
        out.write(struct.pack("<I", len(data_b)))
        out.write(data_b)

total_bytes = os.path.getsize(OUT_FILE)
print(f"pack_std: packed {len(entries)} Go stdlib files (skipped {skipped} by build tags) into {OUT_FILE} ({total_bytes} bytes)")
