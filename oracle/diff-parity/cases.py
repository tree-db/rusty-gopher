import random
rng=random.Random(810529241)
def he(x): return '-' if x is None else x.hex()
diffs=[(a,b) for a in [None,b'',b'\n',b'\x00\xff',b'a\r\n',b'a\n',b'a\nb'] for b in [None,b'',b'\n',b'\x00\xff',b'a\r\n',b'a\n',b'a\nb']]
for i in range(2048):
    old=[rng.choice([b'a\n',b'b\n',b'\x00\xff\n',b'',b'\n',b'a\r\n',f"{i}.{n}\n".encode()]) for n in range(rng.randrange(85))]
    new=old.copy()
    for n in range(rng.randrange(13)):
        j=rng.randrange(len(new)+1)
        op=rng.randrange(4)
        if op==0 and j<len(new): del new[j]
        elif op==1 and j+1<len(new): new[j],new[j+1]=new[j+1],new[j]
        elif op==2: new[j:j]=[b'\n',f"added{i}:{n}\n".encode()]
        else: new[j:j+1]=[b'\xa0\r\x00\n']
    a,b=b''.join(old),b''.join(new)
    if i%5==0: a=a.removesuffix(b'\n')
    if i%6==0: b=b.removesuffix(b'\n')
    diffs.append((a,b))
for a,b in diffs: print('d',he(a),he(b),sep='\t')
examples=[None,b'',b'\n',b'-- a --\n',b'-- a --',b'-- \x00\xff --\r\nb\x01x',
 b'not a true -- lone -- marker\n',b'-- a --\n-- a --\nx\n',b'-- \xe2\x80\xa8 --\r\n-- \xc2\xa0 --\n']
for i in range(512):
    names=[b'a',b'a ',b'',b'\r',b'\xc2\xa0A\t',b'/nested/file',b'x--y',b'\x00\xff',b'../outside']
    payloads=[b'\n',b'no-final-line',b'-- malformed-\n',b'-- b -- loose\n',b'\r\n\r\n',b'\xff\x00\ta']
    records=b'\n'.join(rng.choice(payloads) for _ in range(rng.randrange(5)))
    for j in range(rng.randrange(11)):
        n=rng.choice(names)
        ending=rng.choice([b'\n',b'\r\n',b'\n',b''])
        body=rng.choice(payloads)*rng.randrange(4)
        records+=b'\n-- '+n+b' --'+ending+body
    examples.append(records)
for a in examples: print('t',he(a),sep='\t')
