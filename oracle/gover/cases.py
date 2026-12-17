import random

r = random.Random(48424)
base = [b'', b'1', b'1.20', b'1.21', b'1.21.0', b'1.21alpha1', b'1.21beta1',
        b'1.21rc', b'1.21rc1', b'1.21rc2', b'1.21rc10', b'1.21.1', b'go1.21',
        b'1.21.1rc1', b'01.21', b'1.021', b'1.21\x00', b'\xff',
        b'1.' + b'9' * 512 + b'rc1024', b'0', b'000', b'1234567890']
for x in base:
    for y in base:
        print(x.hex(), y.hex(), sep=';')
for i in range(4096):
    major = str(r.randint(0, 12)).encode()
    minor = str(r.randint(0, 50)).encode()
    suffix = r.choice([b'', b'.0', b'rc1', b'alpha', b'beta9', b'.11', b'.01', b'rc01', b'-dirty', b'\x00', b'\xff'])
    x = major + b'.' + minor + suffix
    y = r.choice(base + [x, major + b'.' + minor, major + b'.' + minor + b'rc1'])
    if i % 13 == 0:
        x = bytes(r.randrange(256) for _ in range(i % 23))
    print(x.hex(), y.hex(), sep=';')
