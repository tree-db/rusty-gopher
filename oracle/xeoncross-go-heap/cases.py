from pathlib import Path
import random
import sys

rng=random.Random(0x424F555448)
extremes=[-2**63,2**63-1,-1,0,1,2,-2,31,-31,7,7,7,0,0]
with Path(sys.argv[1]).open('w') as out:
    for row in range(512):
        mode=2 if row%29==0 else (0 if row%7==0 else 1)
        off=row%5
        reserve=row%21
        line=[row,mode,off,reserve]
        # 32 operations: early empty pops, ties, extremes, growth,
        # resizing from reserved/offset backings, and interleaved pops.
        for step in range(32):
            op = 0 if step<2 or rng.randrange(5)<2 else 1
            value=extremes[(row+step)%len(extremes)] if row<88 or step<11 else rng.randrange(-2**63,2**63)
            line += [op,value]
        print(*line,file=out)
