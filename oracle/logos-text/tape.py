"""Deterministic, binary-exact text inputs; no decoder in the generator."""
import itertools
import random
import sys

r = random.Random(41807336)
edge = [b"", b"abc", b"\x00", b"\xff", b"\xef\xbf\xbd", b"\xf4\x8f\xbf\xbf",
        b"\xf4\x90\x80\x80", b"\xc0\x80", b"\xed\xa0\x80", b"\xf0\x9f\x8c",
        b"\xe2\x82", b"\xe2(\xa1", b"\x80\x81\xbf", "🌍".encode(), "你好".encode(),
        b"r"*48+b"\xff\xffz", b"\x80" + b"a"*64, "éa".encode()]
limits = [-2**63,-17,-1,0,1,2,3,4,13,2**63-1]

def cell(s):
    return s.hex() if s else "-"

def row(s, suffix, n):
    print(cell(s), cell(suffix), n, sep="\t")

for s, suffix, n in itertools.product(edge, edge, limits):
    row(s, suffix, n)
for i in range(65536):
    s = i.to_bytes(2, "big")
    suffix = [s, s[1:], s[:1], b"", b"\xff"][i%5]
    row(s, suffix, [-1,0,1,2,3][i%5])
for k in range(8000):
    s = (b"a"*r.randrange(1,50) if k%3==0 else b"") + r.randbytes(r.randrange(0,140))
    suffix = s[r.randrange(len(s)+1):] if k%2 else r.randbytes(r.randrange(0,8))
    row(s, suffix, r.randrange(-5,80))
