"""Add independent lexical and ASCII glob oracles, plus adversarial raw-byte parity."""
from pathlib import Path
import collections
import json
import random
import re
import sys

original_tape, original_out, tape, expect, counts_file = map(Path, sys.argv[1:])
cases = original_tape.read_text().splitlines()
want = original_out.read_text().splitlines()
assert len(cases) == len(want)
original = len(cases)
counts = collections.Counter()
rng = random.Random(0x2F51A7D)


def wire(raw):
    return raw.hex() or "-"


def boolean(value):
    return "true" if value else "false"


def add(op, args, result):
    cases.append(" ".join([op] + [wire(x) for x in args]))
    want.append(result)
    counts[op] += 1


def clean(path):
    rooted = path.startswith(b"/")
    kept = []
    for word in path.split(b"/"):
        if word in (b"", b"."):
            continue
        if word == b"..":
            if kept and kept[-1] != b"..":
                kept.pop()
            elif not rooted:
                kept.append(word)
        else:
            kept.append(word)
    return ((b"/" if rooted else b"") + b"/".join(kept)) or b"."


def checks(p):
    i = p.rfind(b"/") + 1
    d, f = p[:i], p[i:]
    last = f.rfind(b".")
    ext = b"" if last < 0 else f[last:]
    tail = p.rstrip(b"/").rsplit(b"/", 1)[-1]
    base = tail or (b"/" if p else b".")
    add("C", [p], wire(clean(p)))
    add("S", [p], wire(d) + " " + wire(f))
    add("E", [p], wire(ext))
    add("B", [p], wire(base))
    add("A", [p], boolean(p.startswith(b"/")))
    add("D", [p], wire(clean(d)))


for p in (b"", b"/", b"////", b".", b"..", b"../../../../", b"/../../..",
          b"a//b/c///", b"/\xff/\0/../end", b"../\xf0\x80/.hidden",
          b"///" + b"x/../" * 1000 + b"y",
          b"/" + b"\xff\0." * 4096, b"/" + b"/" * 4000):
    checks(p)
base_parts = [b"", b"..", b".", b"foo", b".bar", b"name.", b"a.b", b"\0", b"\xff", "π".encode(), "🗺".encode(), b"a\\b", b" \t"]
for i in range(1500):
    parts = [rng.choice(base_parts) if rng.randrange(3) else rng.randbytes(rng.randrange(1,12))
             for _ in range(rng.randrange(1,11))]
    # Sometimes path strings contain invalid bytes, edges of a valid UTF-8
    # sequence, NUL, a backslash, or repeated separators.
    p = b"/" * rng.randrange(4) + (b"/" * rng.randrange(1,4)).join(parts)
    if i % 2 == 0:
        p += b"/" * rng.randrange(4)
    checks(p)
    n = rng.randrange(len(parts)+1)
    items = parts[:n]
    formed = b"/".join(x for x in items if x)
    add("J", items, wire(clean(formed) if formed else b""))

for items in ([], [b""], [b"",b"",b""], [b"////"], [b"/",b".."], [b".",b"",b"./"], [b"\\", b"../\xff"]):
    formed = b"/".join(x for x in items if x)
    add("J", items, wire(clean(formed) if formed else b""))

atoms = [
    (b"a", b"a"), (b"b", b"b"), (b"/", b"/"),
    (b"*", b"[^/]*"), (b"?", b"[^/]"), (b"[a-c]", b"[a-c]"),
    (b"[^c/]", b"[^c/]"), (b"\\*", br"\*"), (b"\\[", br"\["),
]
for _ in range(3500):
    q = [rng.choice(atoms) for _ in range(rng.randrange(0,11))]
    pat = b"".join(x[0] for x in q)
    expr = b"".join(x[1] for x in q)
    name = bytes(rng.choice(b"abc//*[") for _ in range(rng.randrange(0,11)))
    add("M", [pat,name], boolean(re.fullmatch(expr, name) is not None)+" none")

bad_prefixes = (b"[", b"[]", b"[a-]", b"\\", b"[^\xff]", b"[a-b-c]")
for p in bad_prefixes:
    for name in (b"", b"a", b"/", b"\xff\xfe", "αβ".encode()):
        add("M", [p,name], "false sentinel")
# The full malformed/multi-byte combination follows the stock Go matcher
# as oracle; unlike the ASCII subset, Python regex is not an authority here.
raw_atoms = tuple(x[0] for x in atoms) + bad_prefixes + (b"[^c]", b"\xf0\x80", b"\xff", b"\0", "☺".encode(), "α".encode(), "🗺".encode())
# Preserve a pinned behavior that is not equivalent to simple regex backtracking.
add("M", [b"*b[^c]*", b"[bacab/ab*"], "false none")
for _ in range(4200):
    p = b"".join(rng.choice(raw_atoms) for _ in range(rng.randrange(0,13)))
    n = b"".join(rng.choice(raw_atoms) for _ in range(rng.randrange(0,12)))
    add("M", [p,n], "?")

tape.write_text("\n".join(cases)+"\n", encoding="ascii")
expect.write_text("\n".join(want)+"\n", encoding="ascii")
report = {
    "stock_original_table_rows": original,
    "independent_expected_rows": sum(x != "?" for x in want),
    "total_rows": len(cases),
    "additional_rows_by_operation": dict(sorted(counts.items())),
}
counts_file.write_text(json.dumps(report, indent=2)+"\n")
print(len(cases))
