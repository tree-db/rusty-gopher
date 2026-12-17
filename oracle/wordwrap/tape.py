from itertools import product
from random import Random

r = Random(9195289)
s = [
    b"", b"foo bar baz", b"a \t  b\tc", b"zzzzzzzzzzz", b"\n\n  no words \n",
    "Déjà\u00a0vu 嵐語 かな".encode(),
    bytes.fromhex("ff 80 20 e2 98 83 20 e2 20 f0 9f 92 20 ed a0 80 0a 3f"),
    "".join(chr(x) for x in [0x20,0x85,0xa0,0x1680,*range(0x2000,0x200d),0x2028,0x2029,0x202f,0x205f,0x3000,0xfeff]).encode(),
    b" ".join([b"a"*1024, b"\t", b"b"*128, b"\n", b"c"*257]),
]
widths = [0,1,3,4,6,11,16,65536,2**64-1]
for b,width in product(s,widths):
    print(b.hex() or "-",width)
alphabet = [
    b" ",b"\t",b"\n",b"\r",b"NUL\0",b"c",b"long-word",b"\xff",b"\xe2\x98",
    "λ".encode()," ".encode(),"≠".encode(),"山".encode(),"🪼".encode(),
    "\u00a0".encode(),"\u2028".encode(),"\u202f".encode(),"\u3000".encode(),
]
for i in range(2048):
    if i % 5 == 0:
        b=bytes(r.randrange(256) for _ in range(r.randrange(310)))
    elif i % 5 == 1:
        b=bytes(r.choice(b"x aaz -\t\r\n\0") for _ in range(r.randrange(201)))
    else:
        b=b"".join(r.choice(alphabet) for _ in range(r.randrange(160)))
    width=r.choice(widths) if i%3==0 else r.randrange(120)
    print(b.hex() or "-",width)
