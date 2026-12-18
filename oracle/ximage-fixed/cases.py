import itertools
from random import Random
from sys import argv

values = [-(1<<63), -(1<<63)+1, -(1<<31), -(1<<31)-1, -(1<<31)+1,
    -4097,-4096,-4095,-129,-65,-64,-63,-2,-1,0,1,2,63,64,65,129,4095,4096,
    4097,(1<<31)-1,1<<31,(1<<31)+1,(1<<63)-2,(1<<63)-1]
mode = argv[1]
if mode == 'nominal':
    for a,b in itertools.product(values,repeat=2):
        print(a,b,b,a,a,b,b,a)
    for a in range(-4097,4098,7):
        print(a,a+7,2,3,10,12,9,(a%25)-12)
    # Deliberately overlap, abut, contain and invert rectangles.
    for a,b,c,d in ((0,0,0,0),(0,0,1,1),(0,2,1,3),(-4,-3,4,5),(1,1,0,0)):
        print(a,b,c,d,4,5,6,-1)
elif mode == 'heldout':
    r=Random(0x8383604)
    for k in range(3000):
        if k % 4:
            print(*(r.randrange(-(1<<63),1<<63) for _ in range(8)))
        else:
            print(*(r.randrange(-9000,9001) for _ in range(8)))
else:
    raise SystemExit('unknown corpus')
