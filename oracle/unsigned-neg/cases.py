"""Independent arithmetic oracle; exhaustive on 8 and 16 bits."""
from pathlib import Path
import sys


def wide_values(width):
    bound = 1 << width
    mask = bound - 1
    values = {0, mask, mask - 1}
    for bit in range(width):
        p = 1 << bit
        values.update((p - 1, p, p + 1, mask ^ p))
    state = 0x6A09E667F3BCC909
    for order in range(4096):
        # Include large odd numbers and long nonzero runs of low zeros.
        state = (state * 6364136223846793005 + 1442695040888963407) % (1 << 64)
        values.add((state << (order % width)) % bound)
    return sorted(values)


def trailing(n, width):
    if n == 0:
        return width
    k = 0
    while n % 2 == 0:
        n //= 2
        k += 1
    return k


tape, expected = map(Path, sys.argv[1:])
total = 0
with tape.open("w", encoding="ascii", newline="\n") as t, \
     expected.open("w", encoding="ascii", newline="\n") as e:
    for tag in (8, 16, 32, 64, 0):
        width = tag or 64
        values = range(1 << width) if width in (8, 16) else wide_values(width)
        for x in values:
            t.write(f"{tag} {x}\n")
            e.write(f"{tag} {x} {(-x) % (1 << width)} {trailing(x, width)}\n")
            total += 1
print(total)
