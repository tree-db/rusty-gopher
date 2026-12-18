import random

r = random.Random(11)
values = [0, 1, 2, 0x8000000000000000, 0x7ff0000000000000, 0xfff0000000000000, 0x7ff8000000000001]
values += [r.getrandbits(64) for _ in range(100000)]
for value in values:
    print(f"{value:016x}")
