import random

fields = [0,1,2,3,0x000fffffffffffff,0x0010000000000000,0x0020000000000000,
          0x3fe0000000000000,0x3ff0000000000000,0x4000000000000000,
          0x4018000000000000,0x7fefffffffffffff,0x7ff0000000000000,
          0x7ff8000000000001]
fields += [x | (1 << 63) for x in fields]
r = random.Random(17)
for a in fields:
    for b in fields:
        print(f"{a:016x} {b:016x}")
for _ in range(32768):
    print(f"{r.getrandbits(64):016x} {r.getrandbits(64):016x}")
