import random
rng = random.Random(472093)
lo,hi=-(1<<63),(1<<63)-1
for k in [lo,lo+1,-6,-1,0,1,6,hi-1,hi]:
    for e in [k, min(k+1,hi)]:
        for x in [lo,-1,0,1,hi]:
            print(3, k,e)
            print(4, x,k)
            print(2,x,x)
for a in range(16):
    for b in range(a,16):
        print(0,0,0)
        print(1,a,b)
        for x in range(0,16,3):
            print(4,x, a)
for j in range(16000):
    if j % 97 == 0:
        print(0,0,0)
    op=rng.choice((1,1,1,2,2,4))
    a=rng.randrange(1050)
    if j%3==0:
        b=rng.randrange(1050)
    else:
        b=a+rng.randrange(-6,7)
    print(op,a,max(0,b))
