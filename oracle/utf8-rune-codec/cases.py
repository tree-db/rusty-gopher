from random import Random

rng = Random(2603)
def decode(data):
    print("D", data.hex() if data else "-")

decode(b"")
print("N")
for a in range(256):
    decode(bytes([a]))
    for b in range(256):
        decode(bytes([a, b]))

# Complete/truncated Unicode boundaries and suffixes preceded by unrelated
# malformed bytes; long continuation tails must stay bounded.
for x in [0, 0x7f, 0x80, 0x7ff, 0x800, 0xd7ff, 0xe000, 0xfffd, 0xfffe, 0xffff, 0x10000, 0x1f600, 0x10ffff]:
    data = chr(x).encode()
    for i in range(len(data) + 1):
        for head in [b"", b"\x80" * 18, b"\xff\xc2", b"ascii\0"]:
            decode(head + data[:i])
for _ in range(1500):
    data = rng.randbytes(rng.randrange(1, 28))
    decode(data)
    rune = rng.randrange(0x110000)
    if not 0xd800 <= rune <= 0xdfff:
        decode(data + chr(rune).encode())
for x in [-(1 << 31), -1, 0, 0x7f, 0x80, 0x7ff, 0x800, 0xd7ff, 0xd800, 0xdfff, 0xe000, 0xfffd, 0xffff, 0x10000, 0x1f600, 0x10ffff, 0x110000, (1 << 31)-1]:
    for n in range(5):
        for off in [0, 2, 3]:
            print("E", x, off, n)
for _ in range(3000):
    print("E", rng.randrange(-300, 0x120000), rng.randrange(4), rng.randrange(5))
