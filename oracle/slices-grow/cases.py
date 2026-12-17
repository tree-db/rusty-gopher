import random

r = random.Random(20261217)
for ty in range(8):
    for n in (0, 1, 3, 16, 64, 256, 513, 1023):
        print(ty, -1, 0, 0, 0, n)
        print(ty, 0, 0, 0, 0, n)
    widths = (1, 1, 2, 4, 8, 16, 1, 8)
    width = widths[ty]
    for at in (7, 15, 16, 17, 31, 32, 33, 63, 64, 65, 127, 128, 129, 255, 256, 257, 511, 512, 513, 769, 1023, 1024, 1025, 2047, 2048, 2049, 8191//width, 8192//width, 8193//width, 32767//width, 32768//width, 32769//width):
        for n in (0, 1, at//2, at//2+1, at, at+1, at*3):
            print(ty, at+14, 4, (at+1)//2, at, n)
    for _ in range(171):
        at = r.randrange(256)
        length = r.randrange(at+1)
        offset = r.randrange(25)
        plus = r.choice((0, at-length, at-length+1, r.randrange(567)))
        print(ty, offset+at+r.randrange(11), offset, length, at, plus)
