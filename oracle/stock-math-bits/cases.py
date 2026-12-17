"""Independent all-entrypoint integer and panic expectations from Python arithmetic."""
import collections
import json
from pathlib import Path
import random
import sys

tape_path, report_path, counts_path = map(Path, sys.argv[1:])
rng = random.Random(0x91B8E5B1)
counts = collections.Counter()


def unsigned(width):
    return (1 << width) - 1


def value_pool(width):
    limit = 1 << width
    if width == 8:
        return list(range(limit))
    values = {0, 1, limit - 1, limit - 2, limit // 2, limit // 2 - 1}
    for i in range(width):
        p = 1 << i
        values.update((p - 1, p, p + 1, p ^ (limit - 1)))
    values |= {rng.getrandbits(width) for _ in range(768)}
    return sorted(values)


def properties(width, v, k):
    order = k % width
    reverse_bits = int(f"{v:0{width}b}"[::-1], 2)
    reverse_bytes = int.from_bytes(v.to_bytes(width // 8, "little"), "big") if width != 8 else 0
    trailing = len(f"{v:b}") - len(f"{v:b}".rstrip("0")) if v else width
    rotate = ((v << order) | (v >> (width - order))) & unsigned(width)
    return (
        width - v.bit_length(), trailing, f"{v:b}".count("1"),
        rotate, reverse_bits, reverse_bytes, v.bit_length(),
    )


def panic(message):
    counts['panic:' + message] += 1
    return (f"panic|runtime.errorString|runtime error: {message}|ABC",)


def divided(op, width, hi, lo, divisor):
    if not divisor:
        return panic("integer divide by zero")
    q, r = divmod((hi << width) | lo, divisor)
    if op == "D" and q > unsigned(width):
        return panic("integer overflow")
    return (f"ok|{0 if op == 'R' else q}|{r}|ABCZ",)


with tape_path.open("w", encoding="ascii", newline="\n") as tape, \
     report_path.open("w", encoding="ascii", newline="\n") as out:
    out.write("uint-size 64\n")

    def add(op, tag, x, y, z, result):
        prefix = f"{op} {tag} {x} {y} {z}"
        tape.write(prefix + "\n")
        out.write(prefix + " " + " ".join(map(str, result)) + "\n")
        counts[f"{op}:{tag}"] += 1

    for tag in (8, 16, 32, 64, 0):
        w = tag or 64
        for x in value_pool(w):
            for k in (0, 1, -1, w, -w, w * 7 + 3, -98763, -(1 << 63), (1 << 63) - 1):
                add("U", tag, x, k & unsigned(64), 0, properties(w, x, k))

    for tag in (32, 64, 0):
        w = tag or 64
        mask = unsigned(w)
        boundaries = (0, 1, 2, 3, mask // 2, mask // 2 + 1, mask - 1, mask)
        pairs = [(x, y) for x in boundaries for y in boundaries]
        pairs += [(rng.getrandbits(w), rng.getrandbits(w)) for _ in range(900)]
        for index, (x, y) in enumerate(pairs):
            b = index % 2
            aug = x + y + b
            sub = x - y - b
            add("A", tag, x, y, b, (aug & mask, aug >> w, sub & mask, int(sub < 0)))
            add("M", tag, x, y, 0, ((x * y) >> w, (x * y) & mask))
        triples = [(x, lo, y) for x in boundaries for lo in boundaries for y in boundaries]
        for i in range(1200):
            y = rng.getrandbits(w)
            x = (y - 1, y, y + 1, 0, rng.getrandbits(w))[i % 5] & mask
            triples.append((x, rng.getrandbits(w), y))
        for x, lo, y in triples:
            for op in ("D", "R"):
                add(op, tag, x, lo, y, divided(op, w, x, lo, y))
stats = dict(sorted(counts.items()))
stats["total_records"] = sum(v for k, v in stats.items() if not k.startswith("panic"))
counts_path.write_text(json.dumps(stats, indent=2) + "\n")
print(stats["total_records"])
