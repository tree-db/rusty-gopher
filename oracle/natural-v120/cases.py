# Raw byte order, signed natural order, malformed UTF-8, leading zeros and
# values where the exact upstream int subtraction wraps. Not a benchmark.
import random

rng = random.Random(37186571)

def emit(a, b):
    print(a.hex() or "_", b.hex() or "_")

for a in range(256):
    for b in range(256):
        emit(bytes([a]), bytes([b]))
edges = [
    b"", b"a", b"ab", b"1", b"2", b"09", b"0001", b"000000000000000000000009",
    b"-100", b"+020", b"9223372036854775807", b"9223372036854775808",
    b"18446744073709551615", b"18446744073709551616", b"99999999999999999999",
    b"H01Z", b"H1Z", b"H1a02z", b"H01a2z", b"0a", b"0a0", b"9xx",
    b"\xff001", b"\x80\x00", b"\xc0\xaf12", "π10".encode(), "🦀03".encode(),
]
for a in edges:
    for b in edges:
        emit(a, b)

def raw(n):
    return bytes(rng.getrandbits(8) for _ in range(n))

for i in range(8192):
    anchor = edges[rng.randrange(len(edges))]
    if i % 2 == 0:
        a = anchor + raw(rng.randrange(14)) + str(rng.getrandbits(i % 70)).encode()
        b = anchor + raw(rng.randrange(14)) + str(rng.getrandbits((i * 3) % 70)).encode()
    else:
        a = raw(rng.randrange(65))
        b = a[:rng.randrange(len(a) + 1)] + rng.choice(edges) + raw(rng.randrange(7))
    emit(a, b)
