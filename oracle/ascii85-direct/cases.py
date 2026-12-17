#!/usr/bin/env python3
from base64 import a85encode
from itertools import product
from random import Random

def emit(op, backing, source, slo, shi, dlo, dhi, flush):
    print(op, backing.hex(), "shared" if source is None else source.hex(), slo, shi, dlo, dhi, flush)

rng = Random(0xA55185)
data = bytes(rng.randrange(256) for _ in range(127))
dst = bytes([0xF0])*196
# Go Encode writes all five bytes of a block before reading that source block.
# Check its actual alias/trap behavior, not hypothetical in-place encoding.
for n, dstart, dsize, shared in product((0,1,2,3,4,5,7,8,12,15,16,17,29,30,31,32,63), (0,2,5,16,32), (0,1,4,5,6,8,42,140), (False,True)):
    init = data+dst if shared else dst
    src = None if shared else data
    start = 0 if n%2==0 else 3
    emit("E", init, src, start, start+n, dstart, dstart+dsize, 1)
# Normal, malformed, zero-truncated and whitespace-rich decoder source data.
texts = [b"z", b"!z", b"z ", b"!", b"!!", b"~~~", b"!!!!!", b"uuuuu", b"UUUUU",
         b"zzzz", b"\x00 z\r\n", b"zz!", b"????\x80", b"vzz", b"\xff\xff", b" \t",
         a85encode(data), a85encode(bytes(48)), a85encode(bytes(31)),
         b"A\tU\n7\rG\ny-98abc", b"!!!!# \n\tzz\xff"]
for txt, length, dstart, dsize, shared, flush in product(texts, (0,1,2,3,4,5,6,7,8,33,300),
                                                        (0,3,16), (0,1,3,4,5,8,35,140), (False,True), (0,1)):
    text = b"A"+txt
    init = text+dst if shared else dst
    src = None if shared else text
    emit("D",init,src,1,1+min(length,len(txt)),dstart,dstart+dsize,flush)
# Extra random byte payloads with one data/dst alias arrangement per trial.
for i in range(2048):
    text = bytes(rng.randrange(256) for _ in range(1+rng.randrange(50)))
    piece = a85encode(text) if i%3==0 else text
    shared = i%2==0
    op = "D" if i%3!=2 else "E"
    start = rng.randrange(len(piece))
    size = rng.randrange(128)
    begin = rng.randrange(30)
    emit(op, piece+dst if shared else dst, None if shared else piece, start, len(piece), begin, begin+size, i%2)
