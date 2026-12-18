"""Fixed disjoint corpus for the unchanged Go natural ordering API."""
import sys

MASK = (1 << 64) - 1
rng = 0x173F99C88349D177


def rnd():
    global rng
    rng ^= (rng << 13) & MASK
    rng ^= rng >> 7
    rng ^= (rng << 17) & MASK
    return rng


def row(a, b):
    print(a.hex() or "-", b.hex() or "-")


def nominal():
    for a in range(256):
        for b in range(256):
            row(bytes([a]), bytes([b]))
    examples = [
        b"", b"\x00\x00", b"\xff\x00", b"\xc0\x80", b"0A", b"00A",
        b"\x811", b"1\xff", b"a0", b"a00", b"a1", b"a01", b"aaaa",
        b"aa2", b"aa10", b"\xe1\x80",
    ]
    for i in range(64):
        examples.append(b"shared-" + b"0" * (i % 8) +
                        str(i // 8).encode() + b"\xff-" + bytes([i // 8]))
    for a in examples:
        for b in examples:
            row(a, b)


def heldout():
    for i in range(2048):
        # A unique non-nominal prefix, often followed by long equal or
        # differing numeric runs that cannot fit any machine integer.
        p = b"H\x00" + i.to_bytes(2, "big") + b"/"
        digits = bytes(48 + (rnd() % 10) for _ in range(18 + (rnd() % 1024)))
        zeros = b"0" * (rnd() % 37)
        suffix = bytes(rnd() & 255 for _ in range(1 + (rnd() % 12)))
        a = p + zeros + digits + suffix
        mode = i % 8
        if mode == 0:
            b = a
        elif mode == 1:
            b = p + b"0" + zeros + digits + suffix
        elif mode == 2:
            b = p + zeros + digits + b"7" + suffix
        elif mode == 3:
            b = p + zeros + digits[:len(digits) - 1] + b"1" + suffix
        elif mode == 4:
            b = p + zeros + digits + suffix[:-1]
        elif mode == 5:
            b = p + zeros + digits + bytes([rnd() & 255]) + suffix
        elif mode == 6:
            b = p + b"\x80" + a[len(p):]
        else:
            b = b"\x00" + a
        if rnd() & 1:
            a, b = b, a
        row(a, b)


if sys.argv[1:] == ["nominal"]:
    nominal()
elif sys.argv[1:] == ["heldout"]:
    heldout()
else:
    raise SystemExit("expected nominal or heldout")
