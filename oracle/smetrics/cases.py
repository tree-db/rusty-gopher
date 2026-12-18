from pathlib import Path
from random import Random
import sys

r=Random(0x39c47d93)
def raw(n):
    return bytes(r.randrange(256) for _ in range(n))
def hx(x):
    return x.hex() or '-'
seeds=[b'',b'A',b'RASH',b'POTTATO',b'ABCDE',b'\x00',b'\x80',b'\xff',
       b'\xef\xbf\xbd',b'\xe2\x88',b'\xed\xa0\x80',b'\xf0\x9f\x92\xa9',
       'Hawaiʻi'.encode(), 'Ångström'.encode(), 'Καλημέρα'.encode(), b'\x00ABC\xff']
rows=[]
for i in range(4096):
    if i<len(seeds)**2:
        a,b=seeds[i//len(seeds)],seeds[i%len(seeds)]
    elif i%4==0:
        a=raw(i%33);b=a
    elif i%4==1:
        a,b=raw(r.randrange(34)),raw(r.randrange(34))
    elif i%4==2:
        a=raw(r.randrange(1,36))
        j=r.randrange(len(a))
        b=a[:j]+bytes((r.randrange(256),))+a[j+1:]
    else:
        a=seeds[r.randrange(len(seeds))]
        b=seeds[r.randrange(len(seeds))]+raw(r.randrange(12))
    ic,dc,sc=r.randrange(1,5),r.randrange(1,5),r.randrange(1,7)
    rows.append(f'{hx(a)} {hx(b)} {ic} {dc} {sc} {i%7-1}')
Path(sys.argv[1]).write_text('\n'.join(rows)+'\n',encoding='ascii')
