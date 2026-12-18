from pathlib import Path
from itertools import zip_longest
import sys

MASK = (1 << 64) - 1

def values(seed):
    while True:
        seed = (seed + 0x9E3779B97F4A7C15) & MASK
        z = ((seed ^ (seed >> 30)) * 0xBF58476D1CE4E5B9) & MASK
        z = ((z ^ (z >> 27)) * 0x94D049BB133111EB) & MASK
        yield z ^ (z >> 31)

def emit():
    rng = values(0xD6E8FEB86659FD93)
    sizes = (1,2,3,5,7,8,9,15,16,17,24,31,32,33,63,64,65,79,80,95,96,127,128,255,256,511,512)
    near = sorted({0, 1, MASK, MASK-1, MASK-2}
        | {x for k in range(1,10) for x in range((1<<(7*k))-2, (1<<(7*k))+3)})
    corpus = list(range(16384)) + near + [next(rng) for _ in range(4096)]
    heldout = values(0x243F6A8885A308D3)
    corpus += [next(heldout) for _ in range(4096)]
    for i, value in enumerate(corpus):
        if i % 15 == 0:
            print(i, 1, 0, 0, 0, 0, value)
        elif i % 15 == 1:
            print(i, 0, 0, 0, 0, 0, value)
        else:
            c = sizes[next(rng) % (len(sizes) if i >= 16384 else 18)]
            start = next(rng) % min(c, 8)
            span = c - start
            width = max(1, (value.bit_length()+6)//7)
            if i % 3 == 0:
                # Reallocation after writing some (but not all) bytes.
                ls = min(span, max(0, span - width + (1 if width > 1 else 0)))
                avail = span
            elif i % 3 == 1:
                # Right-capped window with spare bytes beyond the cap.
                avail = next(rng) % (span+1)
                ls = next(rng) % (avail+1)
            else:
                avail = span
                ls = next(rng) % (span+1)
            print(i,0,c,start,ls,start+avail,value)

def verify(tape, observed):
    sizes, counts = set(), [0,0,0,0,0]
    for row, got in zip_longest(Path(tape).read_text().splitlines(), Path(observed).read_text().splitlines()):
        assert row is not None and got is not None
        i,nil,size,start,length,limit,v = map(int, row.split())
        index,reported_nil,got_len,cap,out,back,marked,marked_back = got.split('|')
        out,back,marked,marked_back = map(bytes.fromhex, (out,back,marked,marked_back))
        got_len, cap = int(got_len),int(cap)
        width=max(1,(v.bit_length()+6)//7)
        orig=bytes((i*31+j*73)&255 for j in range(size))
        encoded=out[length:]
        assert int(index)==i and (reported_nil=='true')==bool(nil)
        assert got_len==len(out)==length+width and cap>=got_len
        assert out[:length]==orig[start:start+length]
        assert all(x&0x80 for x in encoded[:-1]) and encoded[-1]<0x80
        assert sum((x&0x7f)*(128**k) for k,x in enumerate(encoded))==v
        fit=min(width,limit-start-length)
        expected_back=bytearray(orig)
        expected_back[start+length:start+length+fit]=encoded[:fit]
        assert back==expected_back
        final=bytearray(out)
        if length:
            expected_back[start+length-1]^=0xa5
            if fit==width:
                final[length-1]^=0xa5
        final[length]^=0x5a
        if fit==width:
            expected_back[start+length]^=0x5a
        assert marked==final and marked_back==expected_back
        sizes.add(width)
        counts[0]+=1
        counts[1]+=fit==width
        counts[2]+=fit==0
        counts[3]+=0<fit<width
        counts[4]+=nil
    assert sizes==set(range(1,11)) and counts[0]==24626 and all(counts)
    print("rows=%d in_place=%d immediate_growth=%d partial_before_growth=%d nil_input=%d widths=1..10" % tuple(counts))

if len(sys.argv)==1:
    emit()
else:
    verify(*sys.argv[1:])
