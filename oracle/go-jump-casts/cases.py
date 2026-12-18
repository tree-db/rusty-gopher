"""Generate independently seeded case streams plus a bit/integer-only cast oracle."""
from pathlib import Path
import random
import sys

where=Path(sys.argv[1])
I64MIN=-(1<<63)
I64MAX=(1<<63)-1
U64MAX=(1<<64)-1
MANT=(1<<52)-1

def uint_float_bits(n):
    sign = 0
    if n<0:
        sign=1<<63
        n=-n
    if not n:
        return sign
    shift = n.bit_length()-1-52
    if shift<=0:
        mantissa=n<<(-shift)
    else:
        mantissa,remainder=divmod(n,1<<shift)
        half=1<<(shift-1)
        if remainder>half or remainder==half and mantissa%2:
            mantissa+=1
        if mantissa==1<<53:
            mantissa>>=1
            shift+=1
    return sign|((shift+52+1023)<<52)|(mantissa&MANT)

def signed_from_binary64(bits,width):
    sign = bits>>63
    exp = (bits>>52)&2047
    minval=-(1<<(width-1))
    if exp==2047:
        return minval
    if exp<1023:
        return 0
    m=(1<<52)|(bits&MANT)
    displacement=exp-1023-52
    val=(m<<displacement) if displacement>=0 else (m>>(-displacement))
    if sign:
        val=-val
    return val if minval<=val<-minval else minval

def cast_expected(record):
    kind,val=record
    if kind=="F":
        a=signed_from_binary64(val,64)
        return f"{a} {signed_from_binary64(val,32)} {a}"
    return f"{uint_float_bits(val):016x}"

def cast_edge_cases():
    for power in (0,1,24,31,32,52,53,54,62,63,64):
        for off in range(-13,14):
            n=(1<<power)+off
            for k in (n,-n):
                if I64MIN<=k<=I64MAX:
                    yield "S",k
            if 0<=n<=U64MAX:
                yield "U",n
        base=(1023+power)<<52
        for off in range(-13,14):
            for sign in (0,1<<63):
                yield "F",sign|(base+off)
    for sign in (0,1<<63):
        for k in (0,1,2,MANT,1<<52,(2046<<52)|MANT,2047<<52,(2047<<52)+1,(2047<<52)+(1<<51),U64MAX^(1<<63)):
            yield "F",sign|k
    yield "U",0
    yield "U",U64MAX
    yield "S",I64MIN
    yield "S",I64MAX
    yield "S",0

def write_cast(kind,rows):
    with (where/f"casts-{kind}.cases").open("w") as data, (where/f"casts-{kind}.want").open("w") as want:
        for k,v in rows:
            cell=str(v) if k=="S" else f"{v:016x}"
            print(k,cell,file=data)
            print(cast_expected((k,v)),file=want)

def random_cast(seed,count):
    rng=random.Random(seed)
    for _ in range(count):
        yield "S",rng.randrange(I64MIN,I64MAX+1)
        yield "U",rng.getrandbits(64)
        yield "F",rng.getrandbits(64)
        # Scramble significands near both failure thresholds rather than
        # mostly sampling exponents irrelevant to the truncation boundary.
        p=rng.choice((30,31,32,62,63,64))
        sign=rng.choice((0,1<<63))
        yield "F",sign|(((1023+p)<<52)+rng.randrange(-65536,65537))

nominal=sorted(set(cast_edge_cases())|set(random_cast(0x48530243,1800)))
held=sorted(set(random_cast(0x97F313A3,1010))-set(nominal))
assert len(held)>4000
write_cast("nominal",nominal)
write_cast("heldout",held)

rng=random.Random(0xB0A4E1)
count_anchors=(I64MIN,-100,0,1,2,3,7,15,16,17,31,32,33,100,257,1024,8192,100001,(1<<30),2147483647)
key_anchors=(0,1,2,3,0xDEADBEEF,0x0DDC0FFEEBADF00D,0x8000000000000000,U64MAX)
jump=set((k,n) for k in key_anchors for n in count_anchors)
for _ in range(8192):
    key=rng.getrandbits(64)
    n=rng.randrange(1,(1<<rng.randrange(2,32)))
    jump.add((key,n))
rng=random.Random(0xB72F1244)
jump_hold={(rng.getrandbits(64),rng.randrange(1,2147483648)) for _ in range(1536)}-jump
for name,rows in (("nominal",jump),("heldout",jump_hold)):
    with (where/f"jump-{name}.cases").open("w") as out:
        for k,n in sorted(rows):
            print(f"{k:016x}",n,file=out)
