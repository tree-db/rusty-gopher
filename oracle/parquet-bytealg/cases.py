from pathlib import Path
from random import Random
import sys

w=Path(sys.argv[1])
def rows():
    all_bytes=bytes(range(256))
    for b in range(256):
        yield None,b,0,0,0
        yield b'',b,0,0,0
        d=all_bytes+bytes([b])*73+all_bytes[::-1]
        yield d,b,1,390,len(d)-2
        yield d,b,0,len(d),len(d)
    r=Random(3300)
    for n in (1,2,3,7,8,9,15,16,17,31,32,33,63,64,65,127,128,129,255,256,257,
              511,512,513,1023,1024,1025,4095,4096,4097,65_537):
        for b in (0,127,128,255):
            d=r.randbytes(n)
            yield d,b,0,n,n
            yield bytes([b])*n,b,0,n//2,n
            yield d,b,n//3,n//2,n-1
            yield d,b,n,n,n
    for _ in range(1400):
        n=r.randrange(800)
        lo=r.randrange(n+1)
        hi=r.randrange(lo,n+1)
        max_=r.randrange(hi,n+1)
        yield r.randbytes(n),r.randrange(256),lo,hi,max_

with (w/"cases").open("w") as tape, (w/"expected").open("w") as out:
    for original,b,lo,hi,max_ in rows():
        token="-" if original is None else "x"+original.hex()
        d=original or b""
        pattern=bytes([b])
        view=d[lo:hi]
        after=d[:lo]+pattern*(hi-lo)+d[hi:]
        print(token,b,lo,hi,max_,file=tape)
        print(d.count(pattern),view.count(pattern),after.count(pattern),hi-lo,hi-lo,max_-lo,
              str(original is None).lower(),"x"+after.hex(),file=out)
