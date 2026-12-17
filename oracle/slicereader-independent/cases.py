"""Input generator for an independent Go/Rust API replay, no random dependency."""
from itertools import product

IMIN, IMAX = -(1 << 63), (1 << 63) - 1


def row(raw, ro, lo, hi, max_, ops):
    if isinstance(raw, bytes):
        raw = raw.hex() or "_"
    return " ".join(map(str, (raw, ro, lo, hi, max_, *ops)))


def cases():
    # Seek all three origins plus unsupported modes, saturating the domains
    # and checking signed arithmetic/rollback, with nil and shortened backing.
    raw = b"abcdefghijk"
    for ro, whence, off in product((0, 1), (-8, -1, 0, 1, 2, 3, IMAX),
                                   (IMIN, -13, -5, -1, 0, 1, 3, 7, 8, 12, IMAX)):
        yield row(raw, ro, 2, 9, 11,
                  ("S:4:0", f"S:{off}:{whence}", "8", "S:0:1",
                   "R:3", ".S:-2:2", ".R:4", "S:0:0", "T:2"))

    # Only the fixed-width multi-byte and string slices can read up to cap
    # beyond current len. ReadUint8 and ULEB index by len. After a panic or a
    # capacity-only read, probe the same pointer again with a zero/short read.
    raw = bytes((0, 255, 129, 127, 64, 192, 254, 128, 96, 7, 0, 1, 47, 17, 14))
    for ro, hi, at, op in product((0, 1), (4, 6, 11), range(8),
                                   ("8", "32", "64", "V", "T:0", "T:1",
                                    "T:7", "T:-1", f"T:{IMAX}", "R:0", "R:16")):
        yield row(raw, ro, 2, hi, 13,
                  (f"S:{at}:0", op, "R:0", ".8", "S:0:1", "S:0:2", "T:2"))

    # All offsets up to len, with overlapping dst ahead/behind/exactly equal
    # to source, zero dst, dst outside the current Reader view, and short reads.
    raw = bytes(range(12))
    for ro, at, dst0, dst1 in product((0, 1), range(7), (0, 2, 4, 6, 8, 10), (0, 3, 7, 12)):
        if dst1 >= dst0:
            yield row(raw, ro, 2, 8, 11,
                      (f"S:{at}:0", f"A:{dst0}:{dst1}", "R:3", ".R:7",
                       "S:0:0", "T:4", ".32", "S:-1:2", "8"))

    # Success/truncation/trailing raw bytes for ULEB. Values crossing shift=64
    # never use Rust's count-modulo shifts, and bounds panic advances only by
    # bytes actually consumed.
    for ro, rep, byte, tail in product((0, 1), range(17), (128, 129, 255), (-1, 0, 1, 127)):
        payload = bytes([byte]) * rep
        if tail >= 0:
            payload += bytes((tail, 255, 8))
        yield row(payload, ro, 0, len(payload), len(payload),
                  ("V", "S:0:1", "V", "S:0:0", "R:3", ".V", "S:0:2", "R:0"))

    for ro, raw, bounds in product((0, 1), ("-", "_", b"\x80\xff\x00"), ((0, 0, 0),)):
        yield row(raw, ro, *bounds,
                  ("8", "32", "64", "V", "R:0", "T:0", "T:1", "T:-1",
                   "A:0:0", "S:0:0", "S:0:1", "S:0:2", f"S:{IMIN}:2"))

    # Mixed valid and invalid operations, with a second independent cursor and
    # deterministic generation. Safe for the readonly path: a string is
    # observed and released within its command before later writes.
    rng = 0x3CFD9405646A42
    def pick(n):
        nonlocal rng
        rng = (rng * 6364136223846793005 + 1442695040888963407) & ((1 << 64) - 1)
        return (rng >> 29) % n

    for k in range(1280):
        n = pick(82)
        raw = bytes(pick(256) for i in range(n))
        lo = pick(n + 1)
        hi = lo + pick(n - lo + 1)
        mx = hi + pick(n - hi + 1)
        ops = []
        for j in range(20):
            target = "." if pick(3) == 0 else ""
            mode = pick(9)
            off = pick(n + 16) - 8
            a = pick(n + 1)
            b = a + pick(n - a + 1)
            op = ("8", "32", "64", "V", f"T:{off}", f"R:{pick(16)}",
                  f"S:{off}:{pick(5)-1}", f"A:{a}:{b}", f"M:{a}:{pick(256)}" if n and a < n else "Q")[mode]
            ops.append(target + op)
        yield row(raw, k % 2, lo, hi, mx, ops)


if __name__ == "__main__":
    for c in cases():
        print(c)
