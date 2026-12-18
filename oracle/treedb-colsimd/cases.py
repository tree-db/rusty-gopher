import random
import struct

rng = random.Random(0x6F6C53494D44)
sizes = [0, 1, 2, 3, 4, 7, 11, 15, 16, 17, 31, 32, 33, 63, 64, 65, 127, 128, 129, 255, 256, 257, 513]
mask = (1 << 64) - 1
for i in range(2048):
    n = [0, 1, 3, 9, 17, 65][i % 6]
    cases = (0, mask, 1 << (i % 64), 0xAAAAAAAAAAAAAAAA, 0x5555555555555555)
    a = [cases[(i+j) % len(cases)] if j % 3 == 0 else rng.getrandbits(64) for j in range(n)]
    b = [cases[(i*3+j) % len(cases)] if j % 3 == 0 else rng.getrandbits(64) for j in range(n)]
    lim = [0, 1, 63, 64, 65, n*64+3, n*64-1, n*64, -1][(i // 6) % 9]
    raw = bytearray(rng.choice([0, 1, 0xFE, 0xFF, rng.getrandbits(8)]) for _ in range(sizes[i % len(sizes)]))
    if (i % 11 == 0) and len(raw) >= 8:
        raw[:8] = struct.pack("<q", (-2**63, 2**63-1, -86_400_000_001, 86_399_999_999)[(i // 11) % 4])
    target = int.from_bytes(raw[:4], 'little') if i % 2 == 0 else rng.getrandbits(32)
    print(i, b''.join(struct.pack('<Q',v) for v in a).hex(), b''.join(struct.pack('<Q',v) for v in b).hex(),
          raw.hex(), target, lim, i % 4, i % 5, sep='\t')
