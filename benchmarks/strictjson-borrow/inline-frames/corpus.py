import itertools,json,random,sys
r=random.Random(int(sys.argv[1],0) if len(sys.argv)>1 else 0x413)
alphabet=b'{}[],:0-1ntf" \t'
for n in range(5):
    for raw in itertools.product(alphabet,repeat=n):
        print(bytes(raw).hex())
def node(depth):
    if not depth or r.randrange(4)==0:
        return r.choice([0,15,-1,None,False,True,"some",'"\\',r'\uD800',"\u30a1\n","\U0001F600",r.uniform(-99999.99,9999.99)])
    if r.randrange(2):
        return [node(depth-1) for _ in range(r.randrange(4))]
    return {r.choice(['a','key','ꞌ','quote"','space '])+str(i):node(depth-1) for i in range(r.randrange(4))}
for _ in range(12000):
    b=json.dumps(node(r.randrange(1,9)),ensure_ascii=bool(r.randrange(2)),separators=(',',':')).encode()
    print(b.hex())
    k=r.randrange(len(b)+1)
    v=r.randrange(256)
    print((b[:k]+bytes([v])+b[k:]).hex())
    print((b[:k]+b[k+1:]).hex())
def deep(n, leaf=b'true'):
    starts=[r.choice([b'[',b'{"a":',b'[{},[],"s",']) for _ in range(n)]
    return b''.join(starts)+leaf+b''.join(b']' if t.startswith(b'[') else b'}' for t in reversed(starts))
for n in (0,1,14,15,16,17,18,31,32,33,63,64,65,9998,9999,10000,10001,10002):
    for atom in (b'true',b'[]',b'{}',b'["\\uD800"]',b'["\\uD83D\\uDE00"]',b'"\xff"',b'01',b'"a\\u11qq"',b'5e--1'):
        b=deep(n,atom)
        for sample in (b,b[:-1],b+b')',b'['+b+b','+b+b']',b'{"l":'+b+b',"r":'+b+b'}'):
            print(sample.hex())
