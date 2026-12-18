import random
import struct
import sys

rng = random.Random(360367)
special = (0, 0x8000000000000000, 1, 0x8000000000000001, 0x7fefffffffffffff,
           0xffefffffffffffff, 0x7ff8000000000011, 0x7ff8000000000022,
           0x7ff0000000000000, 0xfff0000000000000)


def bits(value):
    return struct.unpack('<Q', struct.pack('<d', value))[0]


with open(sys.argv[1], 'w', encoding='ascii') as f:
    for case in range(4096):
        if case < 96:
            n = (-1, 0, 1, 2, 3, 7, 31, 32, 33, 64, 95, 127)[case % 12]
            threshold = (-3, -1, 0, 1, 2, 3, max(0, n - 1), n + 1)[case // 12]
        else:
            n = rng.randrange(0, 257) if case < 3072 else rng.randrange(257, 769)
            threshold = rng.choice((0, 1, 2, 3, n, n + 1, rng.randrange(0, n + 2)))
        off, extra = rng.randrange(5), rng.randrange(9)
        values = [case, n, threshold, off, extra]
        for i in range(max(0, n)):
            pattern = case % 7
            x = bits(float(i))
            if pattern == 0:
                y = bits(float(i))
            elif pattern == 1:
                y = 0
            elif pattern == 2:
                y = bits(float(rng.randrange(-4096, 4097)) / 1024)
            elif pattern == 3:
                y = special[(i + case) % len(special)]
            elif pattern == 4:
                y = bits(((-1) ** (i % 2)) * (1e145 + i * 1e133))
            elif pattern == 5:
                y = bits(float((i // 8) % 7))
            else:
                x = bits(1e12 + (i % 23) / 1024)
                y = bits(float((i % 13) ** 2) / 32)
            values.extend((x, y))
        print(*values, file=f)
