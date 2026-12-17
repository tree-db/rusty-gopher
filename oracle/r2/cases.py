import math
import struct
import sys

def bits(v):
    return struct.unpack('>Q', struct.pack('>d', v))[0]

edge = [
    0, 0x8000000000000000, 1, 0x8000000000000001, 2,
    0x000fffffffffffff, 0x0010000000000000, 0x0010000000000001,
    bits(3.0), bits(-4.0), bits(1e-300), bits(-1e300),
    0x7fdfffffffffffff, 0x7feffffffffffffe, 0x7fefffffffffffff,
    0xffefffffffffffff, 0x7ff0000000000000, 0xfff0000000000000,
    0x7ff8000000000001, 0xfff8000000000002, 0x7ff0000000000001,
]
h = 0xe7d73402eae4ce6a
def word():
    global h
    h ^= (h << 13) & ((1 << 64)-1)
    h ^= h >> 7
    h ^= (h << 17) & ((1 << 64)-1)
    return h

with open(sys.argv[1], 'w', encoding='ascii') as stream:
    def line(op, terms=()):
        print(op, *(f'{v:016x}' for v in terms), file=stream)
    for x in edge:
        for y in edge:
            line('P', [x, y, bits(3), bits(-5)])
    # Equal exponent, vastly different exponents, and negative signs.
    for exp in range(-1071, 1022, 7):
        x, y = math.ldexp(3.0, exp), math.ldexp(4.0, exp)
        line('P', [bits(x), bits(y), bits(-y), bits(x)])
        line('P', [bits(y), bits(x / 4), bits(y / 2), bits(-x)])
    for _ in range(4096):
        line('P', [word() for _ in range(4)])
    # Rectangles include degenerate/boundary cases and round nonbinary decimals.
    line('Z')
    for coords in [[0,0,0,0,0,0],[-0.0,-0.0,0,0,-0.0,0],
                   [0,0,1,1,1,0],[-1,-1,-1,2,1,-1],[.1,.2,.3,.4,.1,.4]]:
        line('R', map(bits, coords))
    for _ in range(4096):
        line('R', [bits((word() % 20001-10000)/77) for _ in range(6)])
