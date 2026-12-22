"""Integer reference, independent of the translated loop and its native integer widths."""
from itertools import product


def corpus():
    cases = [(1, a, 0, 1, b, 0) for a, b in product(range(-128, 128), repeat=2)]
    # -1 is a nil slice, 0 a nonnil empty slice. Positive unequal lengths
    # exercise trimming in both orders; poison tails are nonuniform.
    for n, m in ((-1,-1), (-1,0), (0,-1), (0,0), (-1,33), (47,-1),
                 (0,66), (14,0), (1,99), (97,1), (257,513), (513,257),
                 (65536,65537), (65537,65536), (131075,131075)):
        for a, step, b, inc in ((-119,37,111,53), (17,-1,99,-5), (-128,1,127,-1)):
            cases.append((n,a,step,m,b,inc))
    for a,b in ((-128,-128), (-128,127), (127,127)):
        # Target the last signed-32 representable sum and both neighbors.
        n = (2**31 - int(a*b > 0)) // abs(a*b)
        for k in (n-1,n,n+1,n+2,2*n+5):
            cases.append((k,a,0,k,b,0))
    assert len(set(cases)) == len(cases)
    expected = []
    for n,a,s,m,b,t in cases:
        k = max(0,min(n,m))
        def signed(x):
            return (x+128)%256-128
        if k == 1:
            total = a*b
        elif not s and not t:
            total = k*a*b
        else:
            period = [signed(a+i*s)*signed(b+i*t) for i in range(256)]
            turns, extra = divmod(k,256)
            total = turns*sum(period) + sum(period[:extra])
        expected.append(total)
    inputs = ''.join(' '.join(map(str,row))+'\n' for row in cases).encode()
    outputs = ''.join(str(v)+'\n' for v in expected).encode()
    return inputs, outputs, sum(not -2**31 <= v < 2**31 for v in expected)
