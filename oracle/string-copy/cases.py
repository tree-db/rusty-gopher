"""No Go or Rust in this oracle. Compare the whole backing and both maps."""
from pathlib import Path
import random
import sys

rng = random.Random(130812)
tape, expected = map(Path, sys.argv[1:])
tests, results = [], []
i = 0
for size, standard in [
    (32, b"ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"),
    (64, b"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"),
]:
    available = [a for a in range(256) if a not in (10, 13)]
    alphabets = [standard, bytes(available[-size:])]
    for row in range(256):
        seq = bytearray(rng.sample(available, size))
        if row % 8 == 1:
            seq[rng.randrange(size)] = 10
        elif row % 8 == 2:
            seq[rng.randrange(size)] = 13
        elif row % 8 == 3:
            seq[-1] = seq[0]
        elif row % 8 == 4:
            seq.pop()
        elif row % 8 == 5:
            seq.append(255)
        alphabets.append(bytes(seq))
    alphabets.append(b"")
    for alphabet in alphabets:
        i += 1
        key = f"C{size} {i}"
        tests.append(f"{key} {alphabet.hex() or '-'}")
        table = bytearray([255] * 256)
        error = ""
        if len(alphabet) != size:
            error = f"encoding alphabet is not {size}-bytes long"
        else:
            for j, b in enumerate(alphabet):
                if b in (10, 13):
                    error = "encoding alphabet contains newline character"
                    break
                if table[b] != 255:
                    error = "encoding alphabet includes duplicate symbols"
                    break
                table[b] = j
        answer = f"PANIC {error}" if error else f"OK {alphabet.hex()} {table.hex()} 61 false"
        results.append(f"{key} {answer}")

sizes = (0, 1, 2, 3, 4, 7, 31, 32, 33, 63, 64, 65, 127, 255, 256, 257, 1024)
texts = (b"", b"A", "€𐐷é".encode(), b"\xf0\x80\x80\x00\xff\xc0", b"\x00a\x00z")
literal = b"\x00\xc0\xff" + "e\u0301\U0001f9ea".encode()
for j in range(2048):
    i += 1
    key = f"W {i}"
    mode = "DNVL"[j % 4]
    data = bytearray(rng.randbytes(rng.choice(sizes))) if j % 21 else bytearray()
    nil = j % 21 == 0
    start = rng.randrange(len(data) + 1)
    limit = rng.randrange(start, len(data) + 1)
    end = rng.randrange(start, limit + 1)
    text = rng.choice(texts) if j % 3 else rng.randbytes(rng.choice(sizes))
    lo = rng.randrange(len(text) + 1)
    hi = rng.randrange(lo, len(text) + 1)
    tests.append(f"{key} {mode} {'nil' if nil else data.hex() or '-'} "
                 f"{start} {end} {limit} {text.hex() or '-'} {lo} {hi}")
    wanted = literal if mode == "L" else text[lo:hi]
    count = min(len(wanted), end - start)
    data[start:start + count] = wanted[:count]
    results.append(f"{key} {count} {end-start} {limit-start} {str(nil).lower()} "
                   f"{data.hex() or '-'}")
tape.write_text("\n".join(tests) + "\n")
expected.write_text("\n".join(results) + "\n")
print(len(results))
