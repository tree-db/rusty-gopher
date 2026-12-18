#!/usr/bin/env python3
"""Deterministic targeted inputs, not the frozen stdlib holdout."""
import itertools
import random

randomizer = random.Random(0x1C5_0D5E)
i64 = [-(1 << 63), -(1 << 63) + 1, -23, -2, -1, 0, 1, 2, 4, 231, (1 << 63) - 1]
u64 = [0, 1, 2, 4, 22, (1 << 32) - 1, 1 << 32, (1 << 63) - 1, 1 << 63, (1 << 64) - 2, (1 << 64) - 1]
raw = [b'', b'\0', b'\0\xff', b'A', b'A\0', b'a', b'a\0', b'a\x80', b'\x7f', b'\x80', b'\xbf',
       b'\xc0', b'\xc3\x28', b'\xc3\xa0', b'\xed\xa0\x80', b'\xef\xbf\xbd', b'\xf4\x8f\xbf\xbf', b'\xff']
# Rows ordered by Go cmp.Less except arbitrary NaN payload order and signed zeros.
fp = [0x7ff0000000000001, 0xfff800000000001b, 0x7ff8000000000000, 0xfff8000000000000,
      0xfff0000000000000, 0xffefffffffffffff, 0xbff0000000000000, 0x8000000000000001,
      0x8000000000000000, 0x0000000000000000, 0x0000000000000001, 0x3ff0000000000000,
      0x7fefffffffffffff, 0x7ff0000000000000]
def print_case(kind, how, target, data, encode):
    print(kind, how, encode(target), *(encode(x) for x in data))

for kind, pool, encode in (
    ('i', i64, str), ('u', u64, str), ('s', raw, lambda b: b.hex() or '_'),
    ('f', fp, lambda bits: f'{bits:016x}'),
):
    for how in ('nil','empty'):
        for target in pool:
            print_case(kind, how, target, [], encode)
    for target, a, b in itertools.product(pool, repeat=3):
        print_case(kind, 'values', target, [a,b], encode)
    for target in pool:
        print_case(kind,'values',target,pool,encode)
        print_case(kind,'values',target,list(reversed(pool)),encode)
        print_case(kind,'values',target,[target]*19,encode)
    order = {item: n for n, item in enumerate(pool)}
    for j in range(400):
        data = randomizer.choices(pool, k=randomizer.choice((1, 3, 15, 32, 65, 128)))
        if j % 2 == 0:
            data.sort(key=order.__getitem__)
        print_case(kind,'values',randomizer.choice(pool),data,encode)
print('a')
print('fake')
