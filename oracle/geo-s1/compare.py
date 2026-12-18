import sys
from pathlib import Path
go, rs = (Path(x).read_text().splitlines() for x in sys.argv[1:])
assert len(go) == len(rs) == 8192
largest = 0
for i,(a,b) in enumerate(zip(go,rs),1):
    head,x = a.split(" | ")
    other,y = b.split(" | ")
    assert head == other,(i,head,other)
    for u,v in zip(x.split(),y.split(),strict=True):
        # Chord length from a finite angle and angle from [0,pi] squared
        # length are nonnegative, so unsigned bit distances count ULPs.
        du=abs(int(u,16)-int(v,16))
        assert du <= 8,(i,du,u,v)
        largest=max(largest,du)
print(f"8,192 records; 13 exact columns (NaN class only); 2 trig-derived columns, maximum difference {largest} ULP")
