import sys
from pathlib import Path
sequences=[b'',b'plain',b'a=0Ab=09c', b'a \t\r\nb=\r\nc\n',b'a=\nb',b'a= \t\r\nb',b'trail \t',b'a=G0suffix\n',b'\xff=ff\x80\0\r\n',b'=',b'a=0',b'ending\r',b'\r\n\n',b'a'*137+b' =3D\r\n',b'Q'*4200+b'\r\n', bytes(range(256)),b'after=\tX\n']
rows=[(mode,n,seq) for mode in ('read','text','binary') for n in (1,9,129) for seq in sequences]
Path(sys.argv[1]).write_text(''.join(f'{m}\t{n}\t{s.hex()}\n' for m,n,s in rows))
