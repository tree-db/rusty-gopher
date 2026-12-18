import random

rng = random.Random(0x5354524C495445)
lengths = [0, 1, 2, 3, 7, 15, 30, 31, 32, 33, 62, 63, 64, 65, 127, 128, 129, 255, 257, 511]
special = [
    (b"", b""), (b"", b"a"), (b"\x00\xff\xc0", b"\xff"), (b"\xc0\x80\xef\xbf\xbd", b"\x80"),
    (b"ababababababa", b"aba"), (b"a" * 80 + b"b", b"a" * 32 + b"b"),
    (b"a" * 350 + b"b", b"a" * 64 + b"b"), (b"a" * 357, b"a" * 64 + b"b"),
    (b"abc" * 256 + b"abcd", b"abcd"),
]
# These different six-byte strings are a verified 32-bit polynomial collision.
left = bytes.fromhex("e0abfc85d590")
right = bytes.fromhex("9b4b9b8f4aa1")
def hash32(s):
    v = 0
    for x in s:
        v = (v * 16_777_619 + x) & 0xffff_ffff
    return v
assert left != right and hash32(left) == hash32(right)
special += [(left+right, right), (right[::-1]+left[::-1], right[::-1])]
for i in range(4096):
    data_len = lengths[i % len(lengths)]
    long = rng.randbytes(data_len) if i % 3 else bytes(rng.choice(b"AAB\xff\x00") for _ in range(data_len))
    n = lengths[(i // 7) % len(lengths)]
    off = rng.randrange(len(long)+1)
    needle = long[off:off+n] if i % 4 else rng.randbytes(n)
    if i < len(special):
        long, needle = special[i]
    prefix = long[:n] if i % 2 else rng.randbytes(min(n, 37))
    suffix = long[-n:] if n and i % 5 else rng.randbytes(min(n, 12))
    target = long[off % len(long)] if long and i % 2 else rng.randrange(256)
    print(i, long.hex(), needle.hex(), prefix.hex(), suffix.hex(), target, sep="\t")
