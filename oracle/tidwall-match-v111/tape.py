"""Generate deterministic short raw-byte and Unicode matcher observations."""
import random
import sys
from pathlib import Path

rng = random.Random(0x4D41544348)
pool = [
    b"", b"?", b"*", b"**", b"*x", b"a*b", b"a*b*c*d", b"a**b??", b"\\",
    b"\\*", b"*\\?", b"**\\*a", b"?", b"????", b"?", b"abc", b"a", b"abc/def",
    b"a/b*", b"aba", b"[a-z]", bytes(range(8)), b"a\0b", b"\xff", b"\xf0\x9f",
    b"\xc0\x80", b"a\xffb", b"\xf0\x80\x80\x80", b"\xed\xa0\x80", b"\xe2\x82",
    b"a\x80\xc2", b"\xfe/a", b"\r\n", b"*?/", b"/abc", b"\\\0",
]
pool.extend(s.encode() for s in (
    "αβγ", "あい", "*β?", "🌋", "?🌋*", "é", "e\u0301", "�", "界*", "界\u0000",
    "abあ/界", "🙂🙂", "*🙂?", "α\\*",
))
pool = list(dict.fromkeys(pool))
rows = [(txt, pat, lim) for txt in pool for pat in pool for lim in (-1, 0, 1, 2, 5)]
chunks = [b"a", b"b", b"!", b"\x00", b"\\", b"?", b"*", b"/", b"\xff", "猫".encode(), "🐱".encode()]
def words(n):
    return b"".join(rng.choice(chunks) for _ in range(n))
for i in range(9000):
    length = rng.randrange(13)
    txt = words(length) if i % 3 else rng.randbytes(length)
    pat = words(rng.randrange(11)) if i % 7 else rng.randbytes(rng.randrange(11))
    rows.append((txt, pat, rng.choice((-1, 0, 1, 2, 5, 10))))
with Path(sys.argv[1]).open("w") as out:
    for a, b, n in rows:
        print(a.hex() or "-", b.hex() or "-", n, file=out)
print(len(rows))
