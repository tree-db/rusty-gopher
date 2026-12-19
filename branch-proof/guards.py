import json, os, pathlib, subprocess, sys, shutil
from pathlib import Path
w, cli = (Path(a).resolve() for a in sys.argv[1:])
def run(*args, **kw):
 return subprocess.run(args, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True, **kw)
prefix='package q\nfunc E[T any](p bool,a,b T)T{if p{return a};return b}\nfunc L[T any](p bool,a,b func()T)T{if p{return a()};return b()}\n'
cases={
 "captured-variable":(prefix+'func F(x int)int{return L(true,func()int{return x},func()int{return 2})}', 'selector thunk return'),
 "function-variable":(prefix+'func F(x func()int)int{return L(true,x,x)}','func() int'),
 "slice-value":(prefix+'func F(x []int)[]int{return E(true,x,x)}','admitted concrete scalar'),
 "different-constraint":('package q\nfunc F[T comparable](p bool,a,b T)T{if p{return a};return b}', 'generic'),
 "unrelated-generic":('package q\nfunc F[T any](a T)T{return a}', 'generic'),
 "generic-as-value":(prefix+'func F()int{ x:=E[int];return x(true,1,2) }','generic'),
 "paren-builtin-arg":(prefix+"func F(s string)int{return E(true,(len)(s),9)}","parenthesized builtin"),
 "paren-builtin-helper":(prefix+"func A(s string)int{return ((len))(s)}\nfunc F(s string)int{return E(true,A(s),9)}","parenthesized builtin"),
 "paren-builtin-cap":(prefix+"func F(s []int)int{return E(true,(((cap)))(s),9)}","parenthesized builtin"),
 "eager-operand-order":(prefix+"func A()int{return 2}\nfunc F(s []int)int{return E(true,s[0],A())}", "trapping operands"),
 "capacity-observation":(prefix+'func F(s string)int{return E(true,cap([]byte(s)),1)}','cap'),
}
for k,(src,pat) in cases.items():
 root=w/('negative-'+k); root.mkdir(exist_ok=True);(root/'go.mod').write_text('module example.org/q\ngo 1.26\n');(root/'q.go').write_text(src+'\n')
 if k=='paren-builtin-helper':
  cut=src.index('func A(s string)'); (root/'q.go').write_text(src[:cut]); (root/'helper.go').write_text('package q\n'+src[cut:]+'\n')
 out=root/'rust'; r=run(str(cli),'translate','--source',str(root),'--out',str(out))
 assert r.returncode == 2 and not out.exists(),(k,r.returncode,r.stdout,out.exists())
 diag=json.loads(r.stdout.strip().splitlines()[-1]);assert diag['code']=='unsupported' and pat in diag['detail'].lower(),(k,diag)
 print(k,diag['detail'],flush=True)
gold=w/'repeat';dst=w/'mutant-eager-lazy';shutil.copytree(gold,dst,ignore=shutil.ignore_patterns('target'))
p=dst/'src/ported/ifelse.rs'; s=p.read_text(); a='if x0 { x1() } else { x2() }'; assert s.count(a)==1
p.write_text(s.replace(a,'let a = x1(); let b = x2(); if x0 { a } else { b }'))
env=dict(PATH=str(w/'tools'),HOME=str(w/'empty-home'),CARGO_HOME=str(w/'empty-home'/'cargo'),RUSTFLAGS='-Awarnings',CARGO_BUILD_JOBS='1',CARGO_INCREMENTAL='0')
r=run(str(w/'tools/cargo'),'test','-q','--offline','--manifest-path',str(dst/'Cargo.toml'),env=env); (w/'mutant.log').write_text(r.stdout)
assert r.returncode != 0 and '1 passed; 1 failed' in r.stdout and 'LazyIf should not call else function' in r.stdout and 'LazyIf should not call then function' in r.stdout,r.stdout
print('unchanged original catches both laziness violations, unaffected eager test still passes')
