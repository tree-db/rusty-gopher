import itertools,random
from pathlib import Path
import sys
rng=random.Random(0x8f7)
raw={b''}
raw.update(bytes([i]) for i in range(256))
raw.update(bytes(p) for p in itertools.product(range(256),repeat=2))
critical=[b'\xc0\x80',b'\xc2\x80',b'\xdf\xbf',b'\xe0\x9f\xbf',b'\xe0\xa0\x80',b'\xed\x9f\xbf',b'\xed\xa0\x80',b'\xef\xbf\xbd',b'\xf0\x8f\xbf\xbf',b'\xf0\x90\x80\x80',b'\xf4\x8f\xbf\xbf',b'\xf4\x90\x80\x80',b'\xf5\x80\x80\x80',b'\xff',b'\x80']
for n in (0,1,7,8,9,15,16,17,23,24,25,31,32,33,55,60,63,64,65,95,96,97,127,128,129):
    raw.add(b'A'*n)
    for case in critical:
        for k in range(1,len(case)+1):
            raw.add(b'A'*n+case[:k]); raw.add(case[:k]+b'A'*n); raw.add(b'A'*n+case[:k]+b'A'*64)
for _ in range(1200):
    raw.add(rng.randbytes(rng.randrange(3,129)))
    r=rng.randrange(0x110000)
    if not 0xd800<=r<=0xdfff:
        raw.add(b'A'*rng.randrange(100)+chr(r).encode()+b'B'*rng.randrange(100))
runes=set(range(-4,257))|{-2**31,2**31-1}
for r in (0x7f,0x80,0x7ff,0x800,0xd7ff,0xd800,0xdfff,0xe000,0xffff,0x10000,0x10ffff,0x110000):
    runes.update(range(r-3,r+4))
runes.update(rng.randrange(-0x10000,0x112000) for _ in range(400))
with Path(sys.argv[1]).open('w',encoding='ascii') as f:
    for p in sorted(raw): print('B',p.hex(),file=f)
    print('B -',file=f)
    for r in sorted(runes):
        for c in (-1,2,3,4,6,8): print('R',r,c,file=f)
    for r,n in [(65,0),(128,1),(0x800,2),(0x10000,3),(-1,2),(0xd800,1)]:
        print('P',r,n,file=f)
print(f'nominal bytes={len(raw)+1} runes×capacity={len(runes)*6} short-write=6 total={len(raw)+7+len(runes)*6}')
# Frozen disjoint hold-out, drawn with a different seed and longer windows.
seen=set(Path(sys.argv[1]).read_text().splitlines()); h=set(); hold=random.Random(0xA11F_7F26)
for i in range(2304):
    n=hold.randrange(4,257); k=hold.randrange(n)
    p=bytearray(hold.choices(range(128), k=n))
    if i%3==0: p[k:k+1]=hold.randbytes(hold.randrange(1,9))
    if i%3==1: p[k:k+1]=hold.choice(critical)
    if i%3==2: p[k:k+1]=hold.choice('¥éह🙂𐀀�').encode()
    h.add('B '+p.hex())
for i in range(912):
    r=[hold.randrange(0x110000),hold.randrange(-2**31,2**31),hold.randrange(0xd600,0xe202)][i%3]
    h.add(f'R {r} {hold.choice((-1,2,3,4,5,6,7,8))}')
h-=seen
with Path(sys.argv[2]).open('w',encoding='ascii') as f:
    for row in sorted(h): print(row,file=f)
print(f'held-out bytes={sum(x[0]=="B" for x in h)} runes×capacity={sum(x[0]=="R" for x in h)} total={len(h)} (disjoint)')
