import itertools,random
vals=[b"",b"a",b"\n",b"X\nY",b"Y\nX",b"a\n\n\na",b"\xff",b"\xc0\xc0\n\x00",b"\r\n",b"+hi\n-hey"]
for a,b in itertools.product(vals,repeat=2):
    for f,g in itertools.product(range(3),repeat=2):
        print(a.hex(),b.hex(),f,g,sep="|")
rng=random.Random(226179)
chars=[b"a",b"b",b"c",b"\n",b"\x00",b"\x80",b"\xff",b"\n",b" ",b"\r",b"\xf0\x9f\x8f\x84"]
for i in range(4096):
    a=b''.join(rng.choice(chars) for _ in range(rng.randrange(80)))
    b=(a[rng.randrange(len(a)+1):] if rng.randrange(3)==0 else b'')+b''.join(rng.choice(chars) for _ in range(rng.randrange(80)))
    print(a.hex(),b.hex(),rng.randrange(3),rng.randrange(3),sep="|")
