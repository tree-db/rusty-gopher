#!/usr/bin/env python3
"""Deterministic external inputs, not a second UTF-16 implementation."""
import json
import sys
from pathlib import Path

path, report = map(Path, sys.argv[1:])
counts = {}
rng = 0x555281
def next32():
    global rng
    rng = (1664525 * rng + 1013904223) & 0xffffffff
    return rng

def signed(x):
    return (x ^ 0x80000000) - 0x80000000

lo, hi = -(1 << 31), (1 << 31) - 1
critical = sorted({
    center + delta
    for center in (lo, 0, 0xd800, 0xdc00, 0xe000, 0xfffd, 0xffff, 0x10000, 0x10ffff, hi)
    for delta in (-1, 0, 1) if lo <= center + delta <= hi
})

with path.open("w", encoding="ascii") as w:
    def emit(op, *args):
        counts[op] = counts.get(op, 0) + 1
        print(op, *args, file=w)

    for r in range(65536):
        emit("S", r)
    for r in critical:
        emit("S", r)
    for _ in range(4096):
        emit("S", signed(next32()))
        emit("S", 0x10000 + next32() % 0x100000)

    for a in critical:
        for b in critical:
            emit("P", a, b)
    for _ in range(4096):
        emit("P", 0xd800 + (next32() >> 10) % 1024, 0xdc00 + (next32() >> 10) % 1024)
        emit("P", next32() >> 16, next32() >> 16)

    emit("E", 0)
    emit("D", 0)
    for n in (0, 1, 2, 3, 4, 15, 16, 63, 64, 65, 66, 127, 128, 129, 255, 256, 257, 512):
        emit("E", 1, *([0x110000] * n))
        emit("E", 1, *([0x12345] * n))
        emit("E", 1, *(critical[next32() % len(critical)] for _ in range(n)))
        emit("D", 1, *([0xd800, 0xdc00] * (n//2) + [0xd800] * (n%2)))
        emit("D", 1, *([0xdfff] * n))
        emit("D", 1, *(next32() >> 16 for _ in range(n)))

    for r in critical:
        emit("A", -1, 0, 0, 0, r)
        for offset in (0, 1, 3):
            for avail in (0, 1, 2, 4, 7, 8, 9, 15, 16, 17, 63, 64, 65, 255, 256, 257):
                for used in sorted({0, max(avail-1, 0), avail}):
                    emit("A", offset + avail + 2, offset, used, avail, r)
        emit("A", 0, 0, 0, 0, r)
report.write_text(json.dumps({**counts, "total": sum(counts.values())}, sort_keys=True) + "\n")
print(sum(counts.values()))
