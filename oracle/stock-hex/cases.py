from collections import Counter
from pathlib import Path
import random
import sys

rng = random.Random(0x48200B)
rows = []

def add(kind, *data):
    rows.append("|".join([kind] + [x.hex() if isinstance(x, bytes) else str(x) for x in data]))

for n in [-2**63, -2**63 + 1, -7, -1, 0, 1, 2, 7, 2**62, 2**63 - 1]:
    add("N", n)
for byte in range(256):
    b = bytes([byte])
    add("E", byte)
    add("B", b, b"0" + b, byte & 1)
    add("B", b, b + b"A", (byte + 1) & 1)
for n in [0, 1, 2, 3, 15, 16, 17, 31, 32, 33, 255, 256, 257, 511, 512, 513, 1023, 1024, 1025, 2051]:
    b = rng.randbytes(n)
    good = b.hex().encode()
    upper = good.upper()
    for mode in (0, 1):
        add("B", b, good, mode)
        add("B", b, upper + b"A", mode)
        add("B", b, upper + b"\x00", mode)
    for stride in (1, 13, 511, 1024):
        add("S", b, upper, stride, 0, stride & 1)
    add("S", b, good + b"A", 21, 0, 1)
    add("S", b, good + b"\xFF", 23, 0, 0)
    for fail in (1, 2):
        add("S", b, good[:3] + b"g1", 2, fail, 1)
for i in range(128):
    b = rng.randbytes(rng.randrange(64))
    add("B", b, rng.randbytes(rng.randrange(64)), i & 1)
# Boundary cases sometimes coincide (e.g. an empty uppercase string).
# Count unique cases instead of silently inflating the denominator.
rows = list(dict.fromkeys(rows))
Path(sys.argv[1]).write_text("".join(x + "\n" for x in rows))
counts = Counter(x.split("|", 1)[0] for x in rows)
print(len(rows), *(f"{k}={counts[k]}" for k in sorted(counts)))
