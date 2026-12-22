"""Independent byte-order and scratch-window corpus for the TreeDB sorter."""
from itertools import product
from random import Random

def corpus():
    rng=Random(459377)
    cases=[]
    for n,kind in product((0,1,2,23,24,25,26,50,129,257),(0,1,2,3)):
        if kind==0: keys=[bytes([x%256]) for x in range(n)][::-1]
        if kind==1: keys=[[b'',b'\x00',b'\x00\x00',b'\x00\xff',b'\xff',b'\xff\x00'][rng.randrange(6)] for _ in range(n)]
        if kind==2: keys=[b'P'*80+bytes([rng.randrange(256),rng.randrange(256)]) for _ in range(n)]
        if kind==3: keys=[rng.randbytes(rng.randrange(10)) for _ in range(n)]
        # capacities for both scratch growth and scratch reuse, including nonzero offset
        for delta in (-1,0,3):
            cases.append((2,max(0,n+delta),keys))
    # Every bucket plus terminal, deep-prefix siblings with shared suffixes
    cases.extend([(1,300,[bytes([x]) for x in range(256)][::-1]+[b'',b'\x00\xff',b'\xff\x00']),
                  (3,170,[b'a'*i for i in range(1,129)][::-1]+[b'a'*140+bytes([i]) for i in range(40)][::-1]),
                  (0,0,[]), (0,0,[b''])])
    return tapes(cases)


def duplicate_fallback():
    # Skip 80 equal bytes, then partition: 63 mixed duplicate keys take
    # bucket 'a' and one distinct sentinel takes 'b'. The oversized 'a'
    # bucket recurses above depth 64, causing the pinned pdqSort fallback.
    prefix = b"Q" * 80
    keys = [prefix + b"a" + bytes([(3*i + 2) % 7]) for i in range(63)]
    keys.insert(11, prefix + b"b\x00")
    tape, expected = tapes([(2, 70, keys)])
    stable_tags = sorted(range(len(keys)), key=keys.__getitem__)
    return tape, expected, keys, stable_tags


def tapes(cases):
    tape,expected=[],[]
    def val(x): return x.hex() or "-"
    for skip,cap,keys in cases:
        n=len(keys);tape.append(' '.join([str(skip),str(cap),*[val(k) for k in keys]]))
        newcap = n if n>24 and cap<n else cap
        initlen=min(cap,3)
        newlen=0 if n>24 else initlen
        retained = [0 if n>24 and cap>=n and skip<=i<skip+n else 1 for i in range(skip+cap)]
        fresh=[0]*newcap if n>24 and cap<n else retained[skip:]
        expected.append(' '.join([str(newlen),str(newcap),''.join(map(str,retained)) or '-', ''.join(map(str,fresh)) or '-',
                                   *[val(k) for k in sorted(keys)]]))
    return ("\n".join(tape)+"\n").encode(), ("\n".join(expected)+"\n").encode()
