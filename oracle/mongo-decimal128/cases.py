from pathlib import Path
import hashlib
import json
import sys

out = Path(sys.argv[1])
out.mkdir(parents=True, exist_ok=False)
MASK = (1 << 64) - 1
MIN, MAX = -6176, 6111


def normal(sign, coeff, exp):
    assert sign in (0, 1) and 0 <= coeff < 10**34 and MIN <= exp <= MAX
    return (sign << 63) | ((exp - MIN) << 49) | (coeff >> 64), coeff & MASK


def hashed(salt, n):
    for i in range(n):
        bits = hashlib.sha256(f"mongo-v2.6.0/{salt}/{i}".encode()).digest()
        yield int.from_bytes(bits[:8], "big"), int.from_bytes(bits[8:16], "big")


def key(bits):
    return "%016x %016x" % bits


anchors = {
    normal(0, 0, 0): "0",
    normal(1, 0, 0): "-0",
    normal(0, 0, MIN): "0E-6176",
    normal(1, 0, MAX): "-0E+6111",
    normal(0, 1, MIN): "1E-6176",
    normal(1, 1, MAX): "-1E+6111",
    normal(0, 123, -2): "1.23",
    normal(1, 123, -2): "-1.23",
    (0x7800000000000000, 0): "Infinity",
    (0xF800000000000000, MASK): "-Infinity",
    (0x7C00000000000000, 0): "NaN",
    (0xFFFFFFFFFFFFFFFF, MASK): "NaN",
}
coeffs = {0, 1, 9, 10, 100, 1050, 123400}
for place in range(1, 35):
    coeffs.update(v for v in (10**place - 1, 10**place, 10**place + 1) if v < 10**34)
exponents = {MIN, MIN + 1, -500, -35, -34, -33, *range(-10, 11),
             33, 34, 35, 500, MAX - 1, MAX}
canonical = {normal(s, c, e) for s in (0, 1) for c in coeffs for e in exponents}
patterns = {0, 1, 9, 10, MASK, MASK - 1, 1 << 63, (1 << 63) - 1}
stratified = {
    ((sign << 63) | (combo << 58) | (high & ((1 << 58) - 1)), low)
    for sign in (0, 1) for combo in range(32) for high in patterns for low in patterns
}
nominal = canonical | stratified | set(anchors) | set(hashed("nominal-raw", 8192))
holdout_valid = {
    normal(hi >> 63, ((hi << 64) | lo) % 10**34, MIN + lo % (MAX - MIN + 1))
    for hi, lo in hashed("holdout-canonical", 1024)
}
held = (holdout_valid | set(hashed("holdout-raw", 2048))) - nominal
assert len(held) == 3072 and not (held & nominal)
assert len(anchors) == 12 and set(anchors) <= nominal
for label, cases in (("nominal", nominal), ("heldout", held)):
    (out / f"{label}.cases").write_text("".join(f"{key(pair)}\n" for pair in sorted(cases)))
(out / "anchors.want").write_text("".join(f"{key(pair)} {text}\n" for pair, text in sorted(anchors.items())))
print(json.dumps({"nominal": len(nominal), "heldout": len(held), "known_anchors": len(anchors),
                  "canonical_nominal": len(canonical), "raw_stratified": len(stratified)}, sort_keys=True))
