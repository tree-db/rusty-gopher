import pathlib, random, struct, sys
def enc(n):
    b=bytearray()
    while n>127:
        b.append((n&127)|128)
        n >>= 7
    b.append(n)
    return bytes(b)
rng=random.Random(0xB17C04)
edges=[0,1,(1<<63)-1,1<<63,(1<<64)-1]
for k in range(1,64):
    edges.extend([(1<<k)-1,1<<k,(1<<k)+1])
tape=bytearray()
for i in range(8192):
    n=edges[i] if i<len(edges) else rng.getrandbits(64)
    shape=i%8
    if shape==0:b=enc(n)
    elif shape==1:b=bytes([(n&127)|128,0])
    elif shape==2:b=b'\x81'*(i%10)
    elif shape==3:b=b'\x80'*9 + bytes([i%256,123,45])
    elif shape==4:b=enc(n)+b'\x01\x07\x00'
    elif shape==5:b=bytes(rng.randrange(256) for _ in range(i%21))
    elif shape==6:b=b'\xff'*9 + bytes([1+(i%3)])
    else:b=enc(n >> 1)[:i%10]
    tape.extend(struct.pack("<QB",n,len(b)))
    tape.extend(b)
pathlib.Path(sys.argv[1]).write_bytes(tape)
