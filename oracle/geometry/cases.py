import math
import random
import struct
import sys
from fractions import Fraction

r = random.Random(973881)
rows = []
for _ in range(2048):
    rows.append(tuple(math.ldexp(r.randint(-2**24, 2**24), r.randint(-24, 24)) for _ in range(4)))
for _ in range(512):
    x, y = (float(r.randint(1, 2**24)) for _ in range(2))
    scale = math.ldexp(1, r.randint(-15, 15))
    for s in (0, -1, 1):
        d = y * scale
        if s:
            d = math.nextafter(d, math.copysign(math.inf, s))
        rows.append((x, y, x * scale, d))
        rows.append((-x, y, -x * scale, d))
with open(sys.argv[1], "w", encoding="ascii") as inp, open(sys.argv[2], "w", encoding="ascii") as ref:
    for row in rows:
        inp.write(" ".join(str(struct.unpack(">Q", struct.pack(">d", x))[0]) for x in row) + "\n")
        a, b, c, d = map(Fraction, row)
        det = a*d-b*c
        ref.write(str((det > 0)-(det < 0)) + "\n")
