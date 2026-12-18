import random

prng = random.Random(23)
edge = [
    b'', b'ID', b'id', b'I_D', b'DAB45194-42CC-4106-AB9F-2447FA4D35C2', b'Aa',
    b'JSONData', b'API2Response', b'GZIP', b'foo.bar-baz_12', b'_ ..-__ ',
    ' Id 　'.encode(), '  Alias '.encode(), b'\xff\x00-Id\xfe',
    b'\xc0\xff\xfe\xf4\x90\xff\x80', b'\x00', b'\x00\x00', 'a '.encode(),
]
for i in range(4096):
    if i < len(edge):
        val = edge[i]
    else:
        alphabet = b'AbcXYZid G_1%!+..-42' if i % 2 == 0 else bytes(range(256))
        val = bytes(prng.choice(alphabet) for _ in range(prng.randrange(385 if i % 64 == 0 else 82)))
    print(i, val.hex() or '_', prng.randrange(256), prng.randrange(256), i % 2)
