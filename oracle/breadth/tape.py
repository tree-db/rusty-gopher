from random import Random

r = Random(438)
fixed = [b"", b"\x00", bytes(range(256))] + [bytes([j]) for j in range(256)]
sizes = list(range(129)) * 21 + [255, 256, 257, 1023, 1024, 4096]
for i, data in enumerate(fixed + [r.randbytes(n) for n in sizes]):
    x = (0, 2**64 - 1, 2**63, r.getrandbits(64))[i % 4]
    y = (0, 2**64 - 1, 1, r.getrandbits(64))[(i // 4) % 4]
    print(x, y, data.hex(), sep="\t")
