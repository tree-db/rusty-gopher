"""Independent decoded-sequence oracle using Python's strict scalars and a DP grid."""
from pathlib import Path
import sys


def read_one(s):
    if s == b"-":
        return b""
    return bytes.fromhex(s.decode("ascii"))


def go_runes(s):
    at = 0
    result = []
    while at < len(s):
        # Test increasing strict UTF-8 prefixes of just this scalar.
        # Unlike bytes.decode(errors="replace"), a malformed Go rune
        # consumes exactly one original input byte.
        for width in range(1, min(4, len(s)-at) + 1):
            try:
                c = s[at:at + width].decode("utf-8", errors="strict")
            except UnicodeDecodeError:
                continue
            if len(c) == 1:
                result.append(ord(c))
                at += width
                break
        else:
            result.append(0xFFFD)
            at += 1
    return result


def distance(a, b):
    # A full rectangular recurrence independent of the one-row Go code.
    m = [[0] * (len(b) + 1) for _ in range(len(a) + 1)]
    for i in range(len(a) + 1):
        m[i][0] = i
    for j in range(len(b) + 1):
        m[0][j] = j
    for i, x in enumerate(a, 1):
        for j, y in enumerate(b, 1):
            m[i][j] = min(m[i-1][j] + 1, m[i][j-1] + 1, m[i-1][j-1] + (x != y))
    return m[-1][-1]


r = Path(sys.argv[1])
cases = [set(), set()]
for k, (split, n) in enumerate([("nominal", 66320), ("heldout", 2048)]):
    xs = (r / (split + ".cases")).read_bytes().splitlines()
    result = (r / (split + ".go")).read_bytes().splitlines()
    cases[k].update(xs)
    assert len(xs) == len(result) == len(cases[k]) == n
    for row, answer in zip(xs, result):
        a, b = (go_runes(read_one(raw)) for raw in row.split())
        expected = distance(a, b)
        assert answer == f"{expected} {expected}".encode(), (row, answer, expected)
assert not cases[0] & cases[1]
