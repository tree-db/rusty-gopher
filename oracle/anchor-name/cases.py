import random, sys
from pathlib import Path
out, mutant = map(Path, sys.argv[1:])
r = random.Random(7013)
known = set()
cases = [b'', b'\x00', b'\xffa\xfe', b'\xc0\xaf\xf8\xff', b'    ', b'a---b\r\nC', b'_four___five_', b'a\x00bb',
         b'\xed\xa0\x80\xf4\x90\x80\x80', b'a\xe2\x82', b'x' * 4096 + b'\xffY']
key = ['²', 'Ⅷ', '①', '\u037a', '\u0345', 'İ', 'K', '𐐀', ' 世界 ', 'Ɓ----Å', 'cafe\u0301', '\ufffd', '½ ঔ ! ५', '\U0002ebf0']
cases += [x.encode() for x in key]
for i in range(256):
    cases.extend((bytes([i]), bytes([i, 0x00, 0xff, 0x5a, i])))
for i in range(4096):
    b = r.randbytes(r.randrange(1, 190))
    # Independent invalid bytes and valid scalars both appear within strings;
    # this is not the exhaustive single-character test again.
    if i & 1:
        j = len(b) // 2
        b = b[:j] + key[i % len(key)].encode() + b[j:]
    cases.append(b)
with out.open('w') as f:
    for b in cases:
        if b not in known:
            known.add(b)
            f.write((b.hex() or '-') + '\n')
mutant.write_text('c2b2\n')
print(f'{len(known)} mixed raw-byte/string rows')
