import random
from pathlib import Path
import sys
rng=random.Random(20261218)
edge=[b'',b' ',b'\x00',b'\xff',b'11',b'z'*4096,b'\x00'*120,b'\xff'*200,'Åa林🍍'.encode(),bytes(range(256))]
dec=[b'',b'999',b'-2a',b'0002\0',b'18446744073709551616a',b'18446744073709551619a',
     b'9223372036854775808a',b'9223372036854775807',b'12345',b'2\xff1\xfe',b'14%0@1x']
alpha=[x for x in range(256) if not ord('0')<=x<=ord('9')]
with Path(sys.argv[1]).open('w') as f:
    for i in range(3072):
        j=i//2
        if i%2==0:
            data=edge[j] if j<len(edge) else b''.join(bytes([rng.randrange(256)])*(rng.randrange(1,20)) for _ in range(j%23))
            mode='E'
        else:
            data=dec[j] if j<len(dec) else b''.join(str(rng.randrange(12)).encode()+bytes([rng.choice(alpha)]) for _ in range(j%23))
            mode='D'
        print(mode,data.hex() or '-',file=f)
