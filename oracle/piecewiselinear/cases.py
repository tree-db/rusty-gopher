import math
from pathlib import Path
import random
import struct
import sys

p = Path(sys.argv[1])
r = random.Random(0x425827193019)
def bits(x):
    return int.from_bytes(struct.pack('>d',x),'big')
def token(x):
    return f'{bits(x):016x}'
def from_bits(x):
    return struct.unpack('>d',x.to_bytes(8,'big'))[0]
def number():
    if r.randrange(4)==0:
        return r.randint(-200000,200000)/256
    return math.ldexp(r.randint(-2**23,2**23),r.randrange(-330,330))
def probes():
    values=(0.,-0.,5e-324,-5e-324,1.0,-1.0,float('inf'),float('-inf'),float('nan'))
    for i in range(8192):
        n = (0,1,2,3,4,6,12,24,48)[i%9]
        xs = sorted(number() for _ in range(n))
        if i%11==0 and n>1:
            xs[1]=xs[0]
        ys = [number() for _ in xs]
        z = (r.choice(xs) if xs and i%4==0 else number())
        lo,hi=(number(),number())
        if i%6==0:
            lo,hi=(r.choice(values),r.choice(values))
        if i%9==8:
            z=r.choice(values)
        yield ' '.join((str(n), *(token(x) for x in (*xs,*ys,z,lo,hi)), str(i%13)))
def decimals():
    # Every binary exponent near both tails of its significand range,
    # decimal display switch boundaries, and a large unfitted raw-bit tape.
    xs=[]
    for e in range(2048):
        for m in (0,1,2,3,0x5555555555555,0xaaaaaaaaaaaaa,(1<<52)-2,(1<<52)-1):
            for sign in (0,1<<63):
                xs.append(sign|(e<<52)|m)
    for e in range(-322,308):
        b=bits(10.0**e)
        for k in range(-2,3):
            for sign in (0,1<<63):
                xs.append(sign|(b+k))
    for scale in (-9,-5,-4,-1,0,1,2,5,6,9,14,16,21):
        for j in range(40):
            b=bits((2*j+1)*0.125*10**scale)
            for k in (-1,0,1):
                xs.extend((b+k, (1<<63)|(b+k)))
    while len(xs)<131072:
        xs.append(r.getrandbits(64))
    assert len(xs)==131072
    for v in xs:
        yield f'{v:016x}'
(p/'api.inputs').write_text('\n'.join(probes())+'\n',encoding='ascii')
(p/'decimal.inputs').write_text('\n'.join(decimals())+'\n',encoding='ascii')
