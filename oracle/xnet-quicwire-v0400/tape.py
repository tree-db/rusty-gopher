"""Format-boundary and ordinary seeded serialization cases."""
import random
import sys
from pathlib import Path

rng = random.Random(0x51554943)
edges = (0, 1, 62, 63, 64, 65, 16382, 16383, 16384, 16385,
         (1<<30)-2, (1<<30)-1, 1<<30, (1<<30)+1, (1<<62)-2, (1<<62)-1)
rows = [(v, b"tag", bytes(range(i)), j)
        for v in edges for i in (0, 1, 3, 4, 7, 8, 63, 64, 255) for j in (0, 1, 7, 8)]
for i in range(4096-len(rows)):
    rows.append((rng.getrandbits((6,14,30,62)[i%4]),
                 rng.randbytes(rng.randrange(11)),
                 rng.randbytes(rng.randrange(256)),
                 rng.randrange(18)))
assert len(rows)==4096
with Path(sys.argv[1]).open("w") as f:
    for v,p,b,c in rows:
        print(v,p.hex() or "-",b.hex() or "-",c,file=f)
