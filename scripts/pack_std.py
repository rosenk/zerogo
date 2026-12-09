#!/usr/bin/env python3
"""Pack std/**/*.go into gostd/std.bin (ZGST binary archive) for single-exe embedding."""
import os
import struct
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
STD_DIR = os.path.join(ROOT, "std")
OUT_FILE = os.path.join(ROOT, "gostd", "std.bin")

entries = []
for dirpath, dirnames, filenames in os.walk(STD_DIR):
    dirnames.sort()
    for fn in sorted(filenames):
        if not fn.endswith(".go") or fn.endswith("_test.go"):
            continue
        full = os.path.join(dirpath, fn)
        rel = os.path.relpath(full, STD_DIR).replace(os.sep, "/")
        with open(full, "rb") as f:
            data = f.read()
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
print(f"pack_std: packed {len(entries)} Go stdlib files into {OUT_FILE} ({total_bytes} bytes)")
