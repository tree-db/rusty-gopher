import random

rng = random.Random(294281)
atoms = [
    b"", b"\x00", b"\x7f", b"\x80", b"\xff", b"\xc0\x80",
    b"\xc1\xbf", b"\xc2", b"\xc2\xa9", b"\xdf\xbf",
    b"\xe0\x9f\xbf", b"\xe0\xa0\x80", b"\xed\x9f\xbf", b"\xed\xa0\x80",
    b"\xef\xbf\xbd", b"\xf0\x8f\xbf\xbf", b"\xf0\x90\x80\x80",
    b"\xf0\x9f\x92", b"\xf4\x8f\xbf\xbf", b"\xf4\x90\x80\x80",
    b"\xf5\x80\x80\x80", "Ⅻα﷽😃\u2008".encode(),
]

def row(s, lo, hi):
    print(f"{s.hex()}:{lo}:{hi}")

for s in atoms:
    for a in (s, b"<" + s + b">", b"\xf0\x90\x80" + s + b"\xaa"):
        for lo in range(len(a) + 1):
            for hi in range(lo, len(a) + 1):
                row(a, lo, hi)
for b in range(256):
    row(bytes([b]), 0, 1)
    row(bytes([0, b, 0xff]), 1, 3)
for i in range(8192):
    s = (
        b"".join(rng.choice(atoms) for _ in range(rng.randrange(20)))
        if i % 2 else rng.randbytes(rng.randrange(64))
    )
    lo = rng.randrange(len(s) + 1)
    row(s, lo, rng.randrange(lo, len(s) + 1))
