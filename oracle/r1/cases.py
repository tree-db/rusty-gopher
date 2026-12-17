from itertools import product
from random import Random
import struct
import sys

def bits(f):
    return int.from_bytes(struct.pack(">d", f), "big")

inf = float("inf")
nan = float("nan")
tiny = float.fromhex("0x0.0000000000001p-1022")
normal = float.fromhex("0x1p-1022")
special = [
    (0., 0.), (-0., 0.), (0., -0.), (-0., -0.), (1., -1.), (-1., 1.),
    (-2., -1.), (-1., 0.), (0., 1.), (1., 2.), (-inf, inf),
    (1., inf), (-inf, -1.), (inf, inf), (-inf, -inf),
    (nan, 1.), (0., nan), (tiny, normal),
]
points = [0., -0., -1., 1., tiny, -tiny, inf, -inf, nan, 1e-15, -1e-15, -1e20]
rng = Random(27319)
with open(sys.argv[1], "w") as out:
    for i, (x, y) in enumerate(product(special, repeat=2)):
        fields = (*x, *y, points[i % len(points)], points[(i + 5) % len(points)])
        out.write(" ".join(f"{bits(f):016x}" for f in fields) + "\n")
    for i in range(4096):
        if i % 2:
            vals = [rng.getrandbits(64) for _ in range(6)]
        else:
            left = [rng.randint(-100, 100) / 16 for j in range(2)]
            right = [rng.randint(-100, 100) / 16 for j in range(2)]
            if i % 8:
                left.sort()
                right.sort()
            if i % 16 == 4:
                right = left.copy()
            point = left[i // 2 % 2] if i % 6 else rng.randint(-100, 100) / 16
            vals = [bits(f) for f in (*left, *right, point, (i % 17 - 8) / 16)]
        out.write(" ".join(f"{v:016x}" for v in vals) + "\n")
