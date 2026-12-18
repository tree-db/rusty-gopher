"""Deterministic disjoint raw Go string pairs for the unchanged v1.0.2 API."""
import sys

MASK = (1 << 64) - 1
rng = 0xAC6F19359428FD79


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
    atoms = [
        b"", b"\x00\x00", b"\x00a", b"a\x00", b"aa", b"aA", b"abc",
        b"\xc0\x80", b"\xe2\x82", b"\xf4\x90\x80\x80", b"\xed\xa0\x80",
        b"\xef\xbf\xbd", b"\xff\xff", b"ab\x7f",
        "café".encode(), "cafe\u0301".encode(), "Κύπρος".encode(),
        "สวัสดี".encode(), "𐍈".encode(), "🎉".encode(), "👩‍💻".encode(),
        "👩‍🦱".encode(), "日本".encode(), "།མ།".encode(),
        b"a" * 31, b"a" * 32, b"a" * 33, b"b" * 65,
    ]
    for a in atoms:
        for b in atoms:
            row(a, b)


def heldout():
    chunks = [
        b"\x00", b"\x80", b"\xff", b"\xe2\x82", b"\xed\xa0\x80",
        b"\xf0\x80\x80\x80", "é".encode(), "e\u0301".encode(),
        "雪".encode(), "🔭".encode(), b"z", b"ABC",
    ]
    for i in range(2048):
        # Unique frame plus mixed valid, malformed, and truncated runs.
        prefix = b"H\x00" + i.to_bytes(2, "big") + b":"
        segments = [chunks[rnd() % len(chunks)] for _ in range(1 + rnd() % 38)]
        a = prefix + b"".join(segments)
        mode = i % 6
        if mode == 0:
            b = a
        elif mode == 1:
            b = prefix + b"".join(segments[:-1])
        elif mode == 2:
            b = prefix + b"".join(reversed(segments))
        elif mode == 3:
            b = a + b"\xff\xff"
        elif mode == 4:
            b = prefix + bytes(rnd() & 255 for _ in range(1 + rnd() % 17))
        else:
            b = b"\xff" + a
        if rnd() & 1:
            a, b = b, a
        row(a, b)


if sys.argv[1:] == ["nominal"]:
    nominal()
elif sys.argv[1:] == ["heldout"]:
    heldout()
else:
    raise SystemExit("expected nominal or heldout")
