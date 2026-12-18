import random

rng = random.Random(520116741)
edges = [
    b"", b"0", b"00", b"019", b"9", b"18446744073709551614", b"18446744073709551615",
    b"18446744073709551616", b"184467440737095516150o", b"18446744073709551615x",
    b"18446744073709551616\xff", b"18446744073709551615\xff", b"00018446744073709551616\x00",
    b"9"*128+b"x", b"0"*128+b"9", b"+1", b"-0", b" 1", b"1 ", b"1_2",
    b"0x10", b"1\n", b"\xff", b"\xe2\x82", b"\xc0\x80", b"\x80", b"\x00", b"\x01",
    b"a11", b"2021-02", "😀5𝄞2".encode(), "８１".encode(), "é2".encode(),
]
def h(b):
    return b.hex() or "-"
def natural(x):
    return rng.choice([
        x, b"v"+x+b"_7",
        b"0"*rng.randrange(0,12)+str(rng.randrange(10**26)).encode()+x,
        rng.randbytes(rng.randrange(1,14))+x,
    ])
for b in edges:
    print("P",h(b))
for a in edges:
    for b in edges:
        print("C",h(a),h(b))
for i in range(8192):
    if i % 5 == 0:
        b=rng.choice(edges)
    elif i % 5 == 1:
        b=str((1<<64)-1+rng.randrange(-1024,1025)).encode() + rng.choice([b"",b"x",b"9",b"\xff"])
    elif i % 5 == 2:
        b=b"0"*rng.randrange(1,96)+str(rng.randrange(10**28)).encode()
    elif i % 5 == 3:
        b=rng.randbytes(rng.randrange(0,33))
    else:
        b=str(rng.randrange(10**19)).encode()
    print("P",h(b))
    x,y=natural(rng.choice(edges)),natural(rng.choice(edges))
    print("C",h(x),h(y))
