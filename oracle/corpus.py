import itertools
import random
import sys
r = random.Random(912658)
special = [
 b'', b'0', b'01', b'-', b'-0', b'+1', b'0x1', b'1_2', b'FFFF', b'10000', b'10000x',
 b'ffffffffffffffffffffffff', b'\xff', b'\xc2\x85', b'\xef\xbf\xbd',
 b'"\xff"', b'"\\ud800"', b'"\\udc00"', b'"\\ud800\\ud800"', b'"\\ud83d\\ude00"', b'"\\\\ud800"',
 b'"\\u00ff"', b'"\\uZ000"', b'"\\u123"', b'"\\v"', b'"\x00"', b'"\x1f"', b'"\x7f"',
 b'{"a":1,"a":2}', b'1e99999999', b'[]{}', b'[1,]', b'{":":4,}', b'{"":0}',
 b'1e', b'.0', b'0.', b'\xef\xbb\xbfnull', b'\x0cnull', b'\t\r\nnull ',
 ]
case_rows = list(special)
for n in [1, 64, 9999, 10000, 10001]:
 case_rows.extend([b'['*n+b'0'+b']'*n, b'{"x":'*n+b'0'+b'}'*n])
tokens=[b'[', b']', b'{', b'}', b',', b':', b'null', b'false', b'true', b'-', b'1', b'0', b'+', b'.', b'e', b'"x"', b'"\\ud801"', b'"\xff"', b' ']
for _ in range(3000):
 case_rows.append(b''.join(r.choices(tokens,k=r.randint(1,16))))
 case_rows.append(bytes(r.randrange(256) for _ in range(r.randint(0,24))))
 seed=r.choice(special)
 at=r.randrange(len(seed)+1)
 case_rows.append(seed[:at]+bytes([r.randrange(256)])+seed[at+1:])
for row in case_rows:
 print(row.hex())
