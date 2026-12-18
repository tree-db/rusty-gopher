from pathlib import Path
import random,sys
p = Path(sys.argv[1])
rng = random.Random(314159)
enc = lambda s: s.hex() or '-'
versions = [
  b'', b'v1', b'v1.2', b'v1.2.3', b'v0.0.0', b'v01.0.0', b'v1.2.3-01', b'v1.2.3-0',
  b'v1.2.3-rc.1+meta', b'v1.2.3-rc.2+001', b'v1.2.3+001', b'v1.2.3-',
  b'v1.2.3-alpha.2', b'v1.2.3-alpha.11', b'v1.2.3-alpha!', b'v1.2.3\0', b'v1.\xff.3',
  b'v'+b'9'*87+b'.0.0', b'v'+b'8'*86+b'.0.0', b'v1.2.3-'+b'9'*60, b'v1.2.3-'+b'8'*61,
]
for _ in range(348):
    a,b,c = (rng.randrange(25) for _ in range(3))
    s = f'v{a}.{b}.{c}'.encode()+rng.choice([b'', b'-rc.0', b'.3', b'-a.5', b'+build.3', b'\xff', b'-beta'])
    versions.append(s)
with (p/'semver.rows').open('w') as f:
    for i in range(4096):
        a = versions[i%len(versions)]
        b = rng.choice(versions)
        tail = [a,b]+[rng.choice(versions) for _ in range(i%39)]
        print(*map(enc, tail),file=f)
with (p/'trace.rows').open('w') as f:
    for i in range(512):
        n = [0,1,2,11,12,13,15,19,20,21,49,50,51,72,98,100,121,253,389,513][i%20]
        mode=(i//20)%8
        seq = [rng.randrange(9) for _ in range(n)] if mode==0 else list(range(n))
        if mode==2: seq.reverse()
        if mode==3 and n: seq=seq[1:]+seq[:1]
        if mode==4: rng.shuffle(seq)
        if mode==5: seq=[7]*n
        if mode==6: seq=[x%3 for x in seq]
        if mode==7 and n: seq[n//2]=n+1
        print(i%3==0 and 1 or 0, *(k*256+j%256 for j,k in enumerate(seq)), file=f)
