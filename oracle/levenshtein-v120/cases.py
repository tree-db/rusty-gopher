import random
import sys
r = random.Random(108117)
short = [b'',b'a',b'ab',b'aa',b'\xc0\xaf',b'\xed\xa0\x80',b'\x80',b'\xfe',b'\xf0\x9f\x98',b'\x00',
         '猫a海'.encode(),'猫b海'.encode(),'a\u0301'.encode(),'á'.encode(),'α🙂β'.encode()]
rows = [(a,b) for a in short for b in short]
for n in [1,2,15,16,30,31,32,33,64,128,65534,65535,65536,65537]:
    rows += [(b'a'*n,b'b'),(b'b',b'a'*n),(b'a'+b'x'*n,b'b'+b'x'*n)]
for _ in range(4096-len(rows)):
    pre=r.choice(short)*r.randrange(0,5)
    suf=r.choice(short)*r.randrange(0,5)
    a=pre+r.randbytes(r.randrange(0,41))+suf
    b=pre+r.randbytes(r.randrange(0,41))+suf
    rows.append((a,b))
with open(sys.argv[1],'w',encoding='ascii') as f:
    for a,b in rows: print(a.hex() or '-',b.hex() or '-',file=f)
