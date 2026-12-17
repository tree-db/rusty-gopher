"""Byte-oriented stream. Hex avoids losing NULs, tabs, and bad UTF-8."""
import itertools

# Exhaust the small grammar, not just the 22 helpful upstream examples.
alphabet = b"a '\"\t\r\n\\\xff"
samples = [bytes(t) for k in range(5) for t in itertools.product(alphabet, repeat=k)]
samples.extend([
    "Ω α".encode(), "🦊\u200b🐈".encode(), "\u00a0".encode(),
    b"\xc0\x80\n\xed\xa0\x80", b"\x00 \v \f", b"'already'next",
    b"done ok 'bad", b"\" 'x' \"", b"'foo\\'bar'", b"a b c d e",
    b" ".join([b"x"] * 513), b"'long " + b"x" * 4097 + b"'",
])
samples.extend(bytes([i]) for i in range(256))
for s in dict.fromkeys(samples):
    print("S:" + s.hex())
    print("F:" + s.hex())
# '-' nil; '+' non-nil empty; ':' followed by one or more hex fields.
print("J-")
print("J+")
args = [
    b"", b"a", b"b c", b"'", b'"', b"""'" """, b"\\", b"\t", b"\n",
    b"\x00", b"\xff", "π".encode(), b"\xed\xa0\x80", b"\v", b'""',
]
for n in range(1, 4):
    for values in itertools.product(args, repeat=n):
        print("J:" + ",".join(x.hex() for x in values))
for i in range(256):
    print("J:" + (b'\'"' + bytes([i])).hex())
print("J:" + ("\'\"\u200b💡\u00a0".encode()).hex())
print("N")
