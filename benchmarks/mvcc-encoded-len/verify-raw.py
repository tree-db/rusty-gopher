"""Audit the generic receipt and independently derive actual EncodedLen sums."""
import argparse
import csv
import hashlib
import json
import re
import subprocess
import sys
from pathlib import Path

here = Path(__file__).resolve().parent
a = argparse.ArgumentParser(description=__doc__)
a.add_argument("receipt", type=Path)
a = a.parse_args()
receipt = a.receipt.resolve(strict=True)
subprocess.run(
    [sys.executable, "-I", str(here.parent / "tools/check_paired.py"), "--paired-effects",
     "--app-plan", str(here / "verification-plan.json"), str(receipt)], check=True,
)

def hits(n, period, residue):
    return (n + period - 1 - residue) // period

def scores(case):
    if case in {"nil", "empty"}:
        return [19] * 64
    pat, size = case.split("-")
    n = int(size)
    if pat == "heavy":
        zeroes = [n - hits(n, 4, (-3*j) % 4) for j in range(64)]
    elif pat in {"light", "tiny"}:
        zeroes = [hits(n, 257, (-17*j) % 257) for j in range(64)]
    else:
        raise SystemExit("unknown case: " + case)
    # The fixed 19 bytes are the original namespace, terminator and timestamp.
    return [19+n+z for z in zeroes]

checks = {}
with (receipt / "raw.csv").open(newline="") as raw:
    for row in csv.DictReader(raw):
        k = (row["case"], int(row["calls"]))
        if k not in checks:
            pattern = scores(k[0])
            full, rest = divmod(k[1], len(pattern))
            checks[k] = full * sum(pattern) + sum(pattern[:rest])
        if int(row["checksum"]) != checks[k]:
            raise SystemExit(f"incorrect EncodedLen result: {row}")
before, after = (receipt / lane for lane in ("before", "after"))
def digests(root):
    return {p.relative_to(root).as_posix():hashlib.sha256(p.read_bytes()).hexdigest()
            for p in root.rglob("*") if p.is_file()}
old, new = digests(before), digests(after)
leaf = "src/ported/internal/mvcckey/codec.rs"
if old.keys() != new.keys() or {p for p in old if old[p] != new[p]} != {leaf}:
    raise SystemExit("unexpected production delta; separate attribution run required")

def functions(p):
    data = p.read_bytes()
    spans = list(re.finditer(rb"(?m)^pub fn (g_[A-Za-z0-9_]+)\(", data))
    return {m.group(1):data[m.start():spans[i+1].start() if i+1<len(spans) else len(data)]
            for i,m in enumerate(spans)}

x, y = functions(before / leaf), functions(after / leaf)
if x.keys() != y.keys() or {k for k in x if x[k] != y[k]} != {b"g_EncodedLen", b"g_escapedPrefixLen"}:
    raise SystemExit("unexpected changed MVCC procedures")
if b"bytes.iter().filter(|&&b| b == 0u8).count()" not in y[b"g_EncodedLen"]:
    raise SystemExit("public timed endpoint is not using the proposed lowering")
print(f"PASS independent checksums for {len(checks)} case/call cells; exactly two codec procedures changed")
