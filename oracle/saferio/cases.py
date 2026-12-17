"""Deterministic independent corpus; large reads stay near chunk boundaries."""
from itertools import product

CHUNK = 10 << 20
UINT_MAX = (1 << 64) - 1
INT_MAX = (1 << 63) - 1


def rows():
    # Boundary rows ensure every error source participates, including a new error
    # whose displayed string matches EOF and reads with data AND error together.
    for op, n, available, mode in product(
        ("R", "F"), (0, 1, 2, 6), (0, 1, 2, 5, 6, 7),
        ("plain", "eof", "unexpected", "lookalike", "fault", "zero"),
    ):
        yield op, n, available, 2, mode, 133
    for n, available, off, mode in product(
        (0, 1, 2, 9), (0, 1, 2, 9), (-1, 0, 1, 2, 9, 100),
        ("plain", "eof", "lookalike", "fault"),
    ):
        yield "A", n, available, off, mode, 250

    # Independent seeded rows; Python library RNG/version is not part of the pin.
    state = 0x79520EA75AFE
    def pick(limit):
        nonlocal state
        state = (state * 6364136223846793005 + 1442695040888963407) & UINT_MAX
        return (state >> 32) % limit

    modes = ("plain", "eof", "unexpected", "lookalike", "fault", "zero")
    for i in range(1300):
        n, available, salt = pick(241), pick(241), pick(256)
        if i % 3 != 2:
            yield ("R" if i % 3 == 0 else "F"), n, available, 1 + pick(129), modes[pick(len(modes))], salt
        else:
            off = pick(350) - 20
            yield "A", n, available, off, modes[pick(len(modes) - 1)], salt

    # Only these rows may allocate > a chunk. Even 2^62 requests see at most a
    # chunk and a scripted short read, rather than allocating their requested n.
    for n, available, step, mode in (
        (CHUNK - 1, CHUNK - 1, 3 << 20, "plain"),
        (CHUNK, CHUNK, CHUNK, "eof"),
        (CHUNK + 1, CHUNK + 1, CHUNK, "fault"),
        (2 * CHUNK + 17, 2 * CHUNK + 17, CHUNK, "plain"),
        (CHUNK + 1, 0, CHUNK, "plain"),
        (CHUNK + 1, CHUNK, CHUNK, "plain"),
        (CHUNK + 11, CHUNK + 2, CHUNK, "eof"),
        (CHUNK + 11, CHUNK + 2, CHUNK, "lookalike"),
        (1 << 62, 7, CHUNK, "fault"),
        (INT_MAX, 7, CHUNK, "plain"),
        (1 << 63, 7, CHUNK, "plain"),
        (UINT_MAX, 7, CHUNK, "plain"),
    ):
        yield "R", n, available, step, mode, 251
    for n, available, off, mode in (
        (CHUNK - 1, CHUNK + 17, 17, "plain"),
        (CHUNK, CHUNK + 17, 17, "plain"),
        (CHUNK + 1, CHUNK + 18, 17, "plain"),
        (CHUNK + 1, CHUNK + 18, 17, "eof"),
        (2 * CHUNK + 17, 2 * CHUNK + 300, 257, "plain"),
        (CHUNK + 1, CHUNK + 17, 17, "plain"),
        (CHUNK + 11, CHUNK + 19, 17, "lookalike"),
        (CHUNK + 2, 0, INT_MAX - 2, "wrap"),
        (1 << 62, 7, 0, "fault"),
        (1 << 63, 7, 0, "plain"),
        (UINT_MAX, 7, 0, "plain"),
    ):
        yield "A", n, available, off, mode, 254

    # Reader aliases, section offsets, and no-cursor-movement on ReaderAt.
    for seed in range(87):
        yield "B", seed
    yield ("N",)
    # No allocation: include type-size zero, single oversized element,
    # multiplication overflow, and values rejected by Go int conversion.
    sizes = {0, 1, 2, 3, 4, 5, 7, 8, 15, 16, 24, 32, 63, 64, 95, 127, 128,
             CHUNK - 1, CHUNK, CHUNK + 1, INT_MAX, 1 << 63, UINT_MAX}
    counts = {0, 1, 2, 3, 10, 97, CHUNK - 1, CHUNK, CHUNK + 1, (1 << 31) - 1,
              1 << 31, (1 << 32) + 1, 1 << 62, INT_MAX, 1 << 63, UINT_MAX}
    for size in sorted(sizes):
        edges = counts if size == 0 else counts | {
            max(0, min(UINT_MAX, q + delta))
            for q in (UINT_MAX // size, CHUNK // size) for delta in (-1, 0, 1)
        }
        for n in sorted(edges):
            yield "C", size, n
    for i in range(4096):
        # Exercise both small, valid products and overflow on large sizes.
        scale = (1, 1, 1 << 12, 1 << 30)[i % 4]
        yield "C", pick(1 << 32) * scale, pick(1 << 32) * scale


def abi_rows():
    counts = {0, 1, 2, 3, 10, 1 << 62, INT_MAX, 1 << 63, UINT_MAX}
    # Expected amd64 Go width is used solely to generate boundary INPUTS.
    # Both executables compute the answers from their own code.
    widths = (1, 8, 8, 0, 0, 2, 16, 24, 8, 16, 16, 32, 24, 1, 16, 16, 16, 8, 8)
    for typ, width in enumerate(widths):
        edges = counts if width == 0 else counts | {
            max(0, min(UINT_MAX, q + delta))
            for q in (UINT_MAX // width, CHUNK // width) for delta in (-1, 0, 1)
        }
        for n in sorted(edges):
            yield typ, n


if __name__ == "__main__":
    import sys
    if sys.argv[1:] == ["--abi"]:
        data = abi_rows()
    elif not sys.argv[1:]:
        data = rows()
    else:
        raise SystemExit("usage: cases.py [--abi]")
    for row in data:
        print(*row)
