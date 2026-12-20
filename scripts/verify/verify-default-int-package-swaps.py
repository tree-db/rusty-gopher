#!/usr/bin/env python3
"""Qualify exact stock simassign and typed package-slot controls without Go in Rust's path."""
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile

compiler = Path(sys.argv[1]).resolve()
env = dict(os.environ, GOENV='off', GOWORK='off', GOFLAGS='', GOEXPERIMENT='',
           GOTOOLCHAIN='local', GOPROXY='off', GOSUMDB='off', CGO_ENABLED='0',
           GOOS='linux', GOARCH='amd64', GOAMD64='v1', GOTRACEBACK='none')
env.pop('GOCOMPILEDEBUG', None)

def run(args, cwd=None, scope=env, status=0):
    p = subprocess.run([str(x) for x in args], cwd=cwd, env=scope, capture_output=True, timeout=90)
    if status is not None:
        assert p.returncode == status, (args, p.returncode, p.stdout[-600:], p.stderr[-600:])
    return p

if not __debug__:
    raise SystemExit('requires Python assertions')
assert run(['go', 'version']).stdout == b'go version go1.26.3 linux/amd64\n'
assert run(['rustc', '--version']).stdout.startswith(b'rustc 1.93.1 ')
original = Path(run(['go', 'env', 'GOROOT']).stdout.decode().strip()) / 'test/simassign.go'
assert hashlib.sha256(original.read_bytes()).hexdigest() == '8fab62919c08e3d5b51ff8cc8c0c57207253982201dae98672cb6345d4c0392d'

live = '''package main
var a, b, trace int
func l()int{ trace = trace*10+1; return a+1 }
func r()int{ trace = trace*10+2; return a+2 }
func swap(x,y int)(int,int){ return y,x }
func main(){
 a,b = 7,3
 a,a = l(),r()
 println(a,b,trace)
 a,b = swap(swap(a,b))
 println(a,b,trace)
 {
  a,b := 1,2
  a,b = b,a
  println(a,b)
 }
 println(a,b)
}
'''
alias = '''package main
var a,b int
func main(){ p:=&a; a,b=b,a; *p=7; println(a,b) }
'''
concurrent = '''package main
var a,b int
func main(){ go func(){}(); a,b=b,a; println(a,b) }
'''
mixed = '''package main
var a,b int
func main(){ x:=1; a,x=x,a; println(a,x,b) }
'''
readcall = '''package main
var a,b int
func f()int { a=9; return 3 }
func main(){ a=1; a,b=a,f(); println(a,b) }
'''
trapcall = '''package main
var a,b int
func f()int { panic("function first") }
func main(){ a,b=1,2; var d int; a,b=1/d+f(),0 }
'''
zero_div = '''package main
var a,b int
func main(){ a,b=1/b,2 }
'''
zero_rem = '''package main
var a,b int
func main(){ a,b=1%b,2 }
'''
zero_compound = '''package main
var a,b int
func main(){ a,b=1,2; n,d:=3,0; n%=d; println(n) }
'''
nonzero = '''package main
var a,b int
const two int = 2
func main(){
 a,b=9,1
 n:=a
 a,b=n/two,n%two
 println(a,b)
 n=-9223372036854775808
 a,b=n / -1,n % -1
 println(a,b)
}
'''
terminal = '''package main
var a,b int
func main(){ a,b=2,3; panic("line\\nnext\\n") }
'''

def specimen(body):
    return 'package main\nvar a,b int\nfunc main(){'+body+'}\n'

bounded_hazards = {
    'negative-shift': (specimen('a,b=1,-1; a,b=a<<b,0'),
                       b'panic: runtime error: negative shift amount\n', 'a proved nonnegative shift count'),
    'negative-compound-shift': (specimen('a,b=1,2; n,k:=3,-1; n>>=k; println(n)'),
                                b'panic: runtime error: negative shift amount\n', 'a proved nonnegative shift count'),
    'array-index': (specimen('a,b=1,2; x:=[2]int{1,2}; a,b=x[b],0'),
                    b'panic: runtime error: index out of range [2] with length 2\n', 'a statically bounded array or constant-string index'),
    'slice-index': (specimen('a,b=1,2; x:=[]int{1,2}; a,b=x[b],0'),
                    b'panic: runtime error: index out of range [2] with length 2\n', 'a statically bounded array or constant-string index'),
    'string-index': (specimen('a,b=1,2; x:="ab"; a,b=int(x[b]),0'),
                     b'panic: runtime error: index out of range [2] with length 2\n', 'a statically bounded array or constant-string index'),
    'slice-bound': (specimen('a,b=1,3; x:=[]int{1,2}; a,b=len(x[:b]),0'),
                    b'panic: runtime error: slice bounds out of range [:3] with capacity 2\n', 'no slicing'),
    'nil-pointer': (specimen('a,b=1,2; var p *int; a,b=*p,0'),
                    b'panic: runtime error: invalid memory address or nil pointer dereference\n', 'no pointer dereference'),
    'negative-make': (specimen('a,b=1,-1; a,b=len(make([]int,b)),0'),
                      b'panic: runtime error: makeslice: len out of range\n', 'supported scalar builtins'),
    'parenthesized-len': (specimen('a,b=1,2; s:="ab"; a,b=(len)(s),0; println(a,b)'),
                          b'2 0\n', 'unparenthesized builtin calls'),
}
shift_bounds = specimen("""
 const count int = 2
 a,b=3,-9
 n:=uint(1)
 a,b=a<<count,b>>n
 println(a,b)
 n=uint(100)
 a,b=a<<n,b>>n
 println(a,b)
 k:=7
 n=uint(3)
 k<<=n
 println(k)
""")
static_access = specimen(r"""
 a,b=1,2
 x:=[2]int{17,21}
 x[0] = b
 a,b=x[0]+x[1],int("\xffa"[0])
 println(a,b)
 s:="é"
 a,b=len(s),0
 println(a,b)
""")
shadow_len = """package main
var a,b int
func len(v int)int{return v+5}
func main(){ a,b=1,2; a,b=(len)(b),0; println(a,b) }
"""

with tempfile.TemporaryDirectory() as tmp:
    work = Path(tmp)
    tools, home, empty = (work / x for x in ('tools', 'home', 'empty'))
    for d in (tools, home, empty):
        d.mkdir()
    sysbin = Path(run(['rustc', '--print', 'sysroot']).stdout.decode().strip()) / 'bin'
    for x in ('cargo', 'rustc', 'rustdoc'):
        (tools / x).symlink_to(sysbin / x)
    for x in ('cc', 'gcc', 'as', 'ar', 'ld'):
        (tools / x).symlink_to(shutil.which(x))
    assert not shutil.which('go', path=str(tools))
    rust = dict(PATH=str(tools), HOME=str(home), CARGO_INCREMENTAL='0',
                CARGO_PROFILE_DEV_DEBUG='0', RUSTFLAGS='-Awarnings')
    for name, src, accept, expected in (
        ('original', original.read_text(), True, (0, b'', b'')),
        ('live', live, True, (0, b'', b'9 3 12\n9 3 12\n2 1\n9 3\n')),
        ('terminal', terminal, True, (2, b'', b'panic: line\n\tnext\n\t\n')),
        ('alias', alias, False, (0, b'', b'7 0\n')),
        ('concurrent', concurrent, False, (0, b'', b'0 0\n')),
        ('mixed', mixed, False, (0, b'', b'1 0 0\n')),
        ('readcall', readcall, False, None),
        ('trapcall', trapcall, False, (2, b'', b'panic: function first\n')),
        ('zero-div', zero_div, False, (2, b'', b'panic: runtime error: integer divide by zero\n')),
        ('zero-rem', zero_rem, False, (2, b'', b'panic: runtime error: integer divide by zero\n')),
        ('zero-compound', zero_compound, False, (2, b'', b'panic: runtime error: integer divide by zero\n')),
        ('known-nonzero', nonzero, True, (0, b'', b'4 1\n-9223372036854775808 0\n')),
        ('known-shifts', shift_bounds, True, (0, b'', b'12 -5\n0 -1\n56\n')),
        ('static-access', static_access, True, (0, b'', b'23 255\n2 0\n')),
        ('shadowed-len', shadow_len, True, (0, b'', b'7 0\n')),
        *((name, src, False, (0 if name == 'parenthesized-len' else 2, b'', err))
          for name, (src, err, _) in bounded_hazards.items()),
    ):
        source, crate = (work / (name + suffix) for suffix in ('-go', '-rust'))
        source.mkdir()
        (source/'go.mod').write_text('module example.invalid/scalar-package-swap\n\ngo 1.26.3\n')
        path = source / ('simassign.go' if name == 'original' else 'main.go')
        if name == 'original':
            shutil.copyfile(original, path)
        else:
            path.write_text(src)
        exe = work / 'reference'
        run(['go','build','-p','1','-o',exe,'.'],cwd=source)
        native = run([exe], status=None)
        exe.unlink()
        if name == 'nil-pointer':
            assert native.returncode == 2 and not native.stdout
            assert re.fullmatch(re.escape(expected[2]) +
                                rb'\[signal SIGSEGV: segmentation violation code=0x1 addr=0x0 pc=0x[0-9a-f]+\]\n',
                                native.stderr), native
        elif expected:
            assert (native.returncode,native.stdout,native.stderr)==expected,(name,native)
        else:
            assert native.returncode == 0 and not native.stdout
        cmd=[compiler,'translate','--source',source,'--package','.','--tests','omit','--postprocess','none']
        result = run(cmd+['--out',crate],status=None)
        if not accept:
            assert result.returncode == 2 and not os.path.lexists(crate) and not result.stdout,(name,result)
            diag=json.loads(result.stderr)
            assert diag['code']=='unsupported', (name,diag)
            if name == 'readcall':
                assert 'separate mutable package or pointer reads from sibling calls' in diag['detail']
            if name == 'trapcall':
                assert 'plain int package slots mix calls with potentially trapping operands' in diag['detail']
            if name.startswith('zero-'):
                assert diag['detail']=='plain int package slots require a proved nonzero integer divisor'
            if name in bounded_hazards:
                assert diag['detail']=='plain int package slots require '+bounded_hazards[name][2],(name,diag)
            print(name,'native accepted, translation refused atomically:',diag['detail'])
            continue
        assert result.returncode == 0,(name,result.stderr)
        if name == 'original':
            opt = work/'closed-opt-in-refusal'
            r=run(cmd+['--closed-package-init','--out',opt],status=2)
            assert not os.path.lexists(opt) and b'requires an actual pointer-valued package variable' in r.stderr
        shutil.rmtree(source)
        for profile in ('debug','release'):
            args=['cargo','build','--offline','--locked','--message-format=json']
            if profile=='release':
                args += ['--release']
            events=list(map(json.loads,run(args,cwd=crate,scope=rust).stdout.splitlines()))
            exe,=[x['executable'] for x in events if x.get('executable')]
            got=run([exe],cwd=empty,scope={'PATH':str(empty),'GOTRACEBACK':'none'},status=native.returncode)
            assert (got.stdout,got.stderr)==(native.stdout,native.stderr),(name,profile,got)
            print(name,profile,'matches native Go status and raw split streams')
