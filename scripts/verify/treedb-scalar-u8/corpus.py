"""Reference tape and exact integer score; no TreeDB or generated code here."""
import random


def corpus():
    rng = random.Random(560)
    cases = [(bytes([x]), bytes([x, 255 - x, (73*x + 19) % 256])) for x in range(256)]
    for n in (1, 2, 3, 7, 8, 15, 16, 17, 31, 32, 33, 63, 64, 65, 127, 128, 129, 257):
        low, high = bytes(n), bytes([255]) * n
        cases.extend(((low, low * 3), (high, high * 3), (low, high * 3)))
        cases.extend((rng.randbytes(n), rng.randbytes(3*n)) for _ in range(24))

    def dot(a, b):
        # Expanded expression; not the producer's multiply of centered values.
        return 4*sum(x*y for x, y in zip(a, b)) - 510*(sum(a) + sum(b)) + 65025*len(a)

    inputs, outputs = [], []
    for q, packed in cases:
        n = len(q)
        r0, r2 = packed[:n], packed[2*n:3*n]
        result = (2*q[0]-255, 2*q[-1]-255, 2*sum(q)-255*n,
                  dot(q, r0), dot(q, r2), dot(q, r0), dot(q, r2))
        outputs.append(" ".join(map(str, result)))
        inputs.append(q.hex() + ":" + packed.hex())
    return ("\n".join(inputs) + "\n").encode(), ("\n".join(outputs) + "\n").encode()
