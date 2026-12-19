"""Filesystem-independent, byte-exact UTF-8 cleanup and boundary inputs."""
from itertools import product
import random

edges = [
    b"", b"a", b"\0", b"\xff", b"\x80", b"\xbf", b"\xc0\xaf", b"\xc1\x81",
    b"\xed\xa0\x80", b"\xf4\x90\x80\x80", b"\xe2\x82", b"\xf0\x9f\x8c",
    b"\xe2(\xa1", b"\xff\xef\xbf\xbd\xff", b"\xff\0\xff",
    b"\xff\xfe\xfc\x80\xe1\x80\xff", b"\xffa\xc0\x80b\xe2\x82",
    b"\xf4\x8f\xbf\xbf", b"\xed\x9f\xbf", b"\xf0\x90\x80\x80",
    b"x"*33+b"\xff"+b"y"*113+b"\xc0\x80", b"\xff"+b"a"*92,
    "\ufffd".encode(), "你好🌍a".encode(), "e\u0301".encode(), b"a"*4096,
]
replacements = [
    b"", b"?", "\ufffd".encode(), b"\0X", b"\xc0\x80", b"\xffZ\xf3", "é🌿".encode(),
]

def fmt(x):
    return x.hex() if x else "-"

def row(a, repl, b):
    print(fmt(a), fmt(repl), b, sep="\t")

for i, (a,repl) in enumerate(product(edges,replacements)):
    row(a, repl, i%256)
for b in range(256):
    # RuneStart must be qualified on all bytes independently of decoder validity.
    row(b"valid", b"\xff", b)
for x in range(65536):
    row(x.to_bytes(2,"big"),replacements[x%len(replacements)],x%256)
r = random.Random(367554944)
for x in range(10000):
    a = (b"x"*r.randrange(1,72) if x%4==0 else b"") + r.randbytes(r.randrange(0,160))
    replacement = r.choice(replacements) if x%2 else r.randbytes(r.randrange(0,16))
    row(a,replacement,r.randrange(256))
