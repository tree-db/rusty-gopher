import random
import sys

def emit(out, data, start):
    print(data.hex() or "-", start, file=out)

r = random.Random(0x11CEFEED)
with open(sys.argv[1], "w", encoding="ascii", newline="\n") as out:
    for c in range(256):
        for pos in range(32):
            emit(out, b"x" * pos + bytes([c]) + b"y" * 30, pos - 1)
    for _ in range(8192):
        n = r.randrange(1017)
        data = bytearray(r.randrange(32, 256) for _ in range(n))
        for j in range(7):
            if n and r.randrange(2):
                data[r.randrange(n)] = r.choice([0, 31, 32, 34, 92, 255])
        emit(out, data, r.randrange(-5, n + 6))
