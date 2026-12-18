import math
import random
import struct
import sys

def bits(f):
    return int.from_bytes(struct.pack(">d", f), "big")

r = random.Random(0xa11cee)
boundary = [-math.pi,-math.pi/2,-0.0,0.0,math.pi/2,math.pi]
edges = [0,1,2,0x7ffffffffffff,0x10000000000000,0x7fefffffffffffff,0x7ff0000000000000,0x7ff8000000000001,0x7ff0000000000001]
edges += [x|(1<<63) for x in edges]
with open(sys.argv[1],"w",encoding="ascii",newline="\n") as f:
    for i in range(8192):
        a = edges[i] if i < len(edges) else r.getrandbits(64)
        n = min(i, len(boundary)**3)
        x,y,z = (boundary[(n//(len(boundary)**k))%len(boundary)] for k in (0,1,2)) if i<len(boundary)**3 else (r.uniform(-math.pi,math.pi) for _ in range(3))
        print(f"{a:016x} {bits(x):016x} {bits(y):016x} {bits(z):016x}",file=f)
