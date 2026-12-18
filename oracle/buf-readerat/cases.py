"""Deterministic tape; two disjoint streams of 4,096 state transitions."""
import random
import sys

rng = random.Random(int(sys.argv[1]))
for state in range(16):
    mode = state % 4
    sz = [-3, 0, 4, 5, 7, 8, 13, 25][state // 2]
    length, start, section = (9 + state * 7, state % 9, 4 + state * 3)
    if state == 0:
        length = 0
    print('new', mode, sz, length, start, section, rng.randrange(256))
    base = max(sz, 4)
    end = section if mode == 1 else length
    for run in range(256):
        last = 0 if run == 0 else off
        if run % 7 == 2 and length:
            print('mut', rng.randrange(length), rng.randrange(256))
        if run < 12:
            off = [0, 0, 1, base-1, base, base, base+1, end-1, end, end+1, -1, -(base+1)][run]
            n = [1, 2, base, 2, 1, base+3, 5, 3, 2, 1, 0, base+1][run]
        else:
            off = rng.choice([last, ((last + 1 + (1<<63)) % (1<<64)) - (1<<63), 0, base-1, base, end-1, end, end+1, (1<<63)-1, -(1<<63), rng.randrange(-base, end+base+1)])
            n = rng.randrange(0, 2 * base + 3)
        print('read', state, run, off, n)
