from pathlib import Path
import random
import sys
rng=random.Random(126302)
with Path(sys.argv[1]).open('w') as f:
    for i in range(4096):
        op=i%7
        mode=(i//7)%3
        nr=i//21
        off=0 if mode<2 else nr%11
        if nr<30:
            n = nr%6
            growth = nr//6
        else:
            n = rng.randrange(256)
            growth = rng.randrange(28)
        cap=n+growth if mode==2 else 0
        n=n if mode==2 else 0
        words=[0,1,255,256,32767,32768,65535,2147483647,2147483648,4294967295,1<<63,(1<<64)-1]
        word=words[nr%len(words)] if nr<64 else rng.getrandbits(64)
        raw=bytes(rng.randrange(256) for _ in range(cap+off))
        print(op,mode,off,n,cap,word,raw.hex() or '-',file=f)
