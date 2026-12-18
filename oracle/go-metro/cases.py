"""Deterministic GoMetro production differential input, no third-party imports."""
import argparse
import sys

MASK=(1<<64)-1
SEEDS=(0,1,MASK,1<<63,0x0123456789ABCDEF,0xD6D018F5)
state=0x51d34bdbe7a98701
def rnd():
    global state
    state ^= (state << 13) & MASK
    state ^= state >> 7
    state ^= (state << 17) & MASK
    return state

def emit(kind, seed, prefix, active, tail):
    payload=prefix+active+tail
    sys.stdout.write(f"{kind} {seed:016x} {len(prefix)} {len(active)} {payload.hex() or '-'}\n")

p=argparse.ArgumentParser()
p.add_argument('split',choices=['nominal','heldout'])
a=p.parse_args()
if a.split=='nominal':
    for seed in SEEDS:
        emit('N',seed,b'',b'',b'')
        emit('E',seed,b'',b'',b'')
        for n in list(range(258))+[511,512,513,1023,1024,1025,2047,4096]:
            for off in (0,1,3,7,15):
                prefix=bytes((0x9b-i)&255 for i in range(off))
                tail=b'\xe7\x00\x5a\xff\xa3\x01\xd8\x80\x73'
                # Independently vary endian alignment, short branches,
                # raw invalid UTF-8, and both high/low seed bits.
                mode=(n+off+seed)%4
                if mode==0: data=bytes(n)
                elif mode==1: data=b'\xff'*n
                elif mode==2: data=bytes((n*11+off*7+i*31)&255 for i in range(n))
                else: data=bytes(rnd()&255 for _ in range(n))
                emit('V',seed,prefix,data,tail)
else:
    for _ in range(2048):
        seed=rnd()
        n=1+(rnd()%1536)
        off=rnd()%33
        pre=bytes(rnd()&255 for _ in range(off))
        data=bytes(rnd()&255 for _ in range(n))
        tail=bytes(rnd()&255 for _ in range(1+(rnd()%31)))
        emit('V',seed,pre,data,tail)
