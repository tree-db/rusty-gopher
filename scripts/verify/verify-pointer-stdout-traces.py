"""Check independent captures after native replay of the pinned example and control.

Each directory holds go.0.stdout through go.7.stdout plus debug/release.stdout,
corresponding .stderr and .exit files. Never compare virtual addresses across
processes. Keep the Go position of address fields and all other bytes exact.
"""
import argparse
from pathlib import Path
import re

CONTROL_GO = b'''package main
import "fmt"
func main() {
 a := 9
 b := 9
 p := &a
 same := p
 var nilp *int
 fmt.Println("slots", &a, p, same, &b, nilp)
 *same = 0
 fmt.Println("after", p, &b, a, b, nilp)
}
'''
HEX = rb'(0x[1-9a-f][0-9a-f]*)'

def shape(data, control):
    if not control:
        rows = data.splitlines(keepends=True)
        expected=[b'initial: 1\n', b'zeroval: 1\n', b'zeroptr: 0\n',
                  b'pointer: <address>\n', b'value at *p: 42\n', b'value at *p: 0\n']
        if len(rows)!=len(expected) or not re.fullmatch(rb'pointer: '+HEX+rb'\n',rows[3]):
            raise ValueError(f'bad original address output: {data!r}')
        rows[3]=expected[3]
        if rows!=expected:
            raise ValueError(f'nonaddress Go example output changed: {data!r}')
        return
    pat=(rb'slots '+HEX+rb' '+HEX+rb' '+HEX+rb' '+HEX+rb' <nil>\n'
         rb'after '+HEX+rb' '+HEX+rb' 0 9 <nil>\n')
    m=re.fullmatch(pat,data)
    if not m:
        raise ValueError(f'bad control output: {data!r}')
    a,p,alias,b,after_a,after_b=m.groups()
    if not a==p==alias==after_a or a==b or b!=after_b:
        raise ValueError(f'Go pointer equivalence relation changed: {data!r}')

def main():
    ap=argparse.ArgumentParser(description=__doc__)
    ap.add_argument('captures',type=Path,nargs='?')
    ap.add_argument('--emit-control',action='store_true')
    args=ap.parse_args()
    if args.emit_control:
        import sys
        sys.stdout.buffer.write(CONTROL_GO)
        return
    if args.captures is None:
        ap.error('captures directory required')
    for folder,control in [('pointers',False),('identity-control',True)]:
        for case in [f'go.{i}' for i in range(8)]+['debug','release']:
            path=args.captures/folder/case
            if Path(str(path)+'.stderr').read_bytes() or Path(str(path)+'.exit').read_bytes()!=b'0\n':
                raise ValueError(f'{path}: nonempty stderr or nonzero exit')
            shape(Path(str(path)+'.stdout').read_bytes(),control)
    print('Go and both Rust profiles agree on literal output and observable int pointer identity')

if __name__=='__main__':
    main()
