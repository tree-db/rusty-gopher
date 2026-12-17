import random
r = random.Random(20261217)
def enc(x):
    return "-" if x is None else x.hex()
cases = [
 (None,None,None,1),(b"",b"",b"",3),(b"  ",b"",b"",3),
 (b"  a b  ",b"X",b" ",3),(b" A\r\nb\tc ",b"X",b" ",3),
 (b"\xC2\xA0a\xE3\x80\x80\n",b"\xff",b"\n",1),
 (b"\xff\xe2\x82\xf4\x90\x80\x80\xed\xa0\x80\n",b"X",b"",2),
 (b"a,,b,cd,",b"AB",b",",5),(b"aaa",b"",b"a",1),
 (b"\xE2\x82\xAC\xf4\x8f\xbf\xbf",b"X",b"",2),
 (b"\xef\xbf\xbd\xff",b"\xff\xfe",b"\xff",5),
 (b"   single\n\nword and other ",b"",b" ",7),
]
alphabet = b"abcdd     \r\n\t,!*\x00\xff\xfe\xe2\x82\xac"
seps = [None,b"",b" ",b"\n",b",",b"aa",b"\xff",b"\xc2\xa0",b"\x00"]
for i in range(210):
    raw = bytes(r.choice(alphabet) for _ in range(i%121))
    prefix = bytes(r.choice(alphabet) for _ in range(i%9))
    if i%25==0:
        raw=b"\xf0\x9f\x90\x88"+raw+b"\xc2\xa0"
    cases.append((raw,prefix,r.choice(seps),1+r.randrange(63)))
for data,prefix,sep,limit in cases:
    print(enc(data),enc(prefix),enc(sep),limit)
