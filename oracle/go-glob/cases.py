import itertools
import random

alphabet=(b"a",b"b",b"*",b"\x00",b"\xff")
words=[b"".join(x) for n in range(4) for x in itertools.product(alphabet,repeat=n)]
for left in words:
    for right in words:
        print("G",left.hex(),right.hex(),sep="\t")

focused=[(b"",b""),(b"",b"x"),(b"x",b""),(b"x",b"x"),(b"x",b"long"),
    (b"x,,y,",b","),(b"abababa",b"aba"),(b"aaaaa",b"aa"),(b"a\x00b\x00",b"\x00"),
    (b"\xc2\xa2",b""),(b"\xc2\xa2",b"\xa2"),(b"\xe2\x82",b""),
    (b"\xe0\x80\x80\xef\xbf\xbd\xff\xfe",b""),(b"\xf4\x90\x80\x80\x00",b""),
    (b"\xef\xbf\xbd\xff\xfe",b"\xff"),(b"\x00\x00",b""),
    ("abc😹終😹".encode(),"😹".encode())]
for left,right in focused:
    print("P",left.hex(),right.hex(),sep="\t")
rng=random.Random(0x6436C6F62)
for i in range(4096):
    test=bytes(rng.randrange(256) for _ in range(rng.randrange(49)))
    mode=i%4
    if mode==0: sep=b""
    elif mode==1: sep=test[rng.randrange(len(test)+1):]
    elif mode==2: sep=bytes([rng.choice(test)]) if test else b"\x00"
    else: sep=bytes(rng.randrange(256) for _ in range(2+rng.randrange(7)))
    print("P",test.hex(),sep.hex(),sep="\t")
