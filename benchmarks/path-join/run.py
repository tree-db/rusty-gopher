#!/usr/bin/env python3
"""Stock path.Join on one immutable snapshot with the stock package import path."""
import argparse,hashlib,json,os,re,shutil,subprocess,tempfile,sys
from pathlib import Path
here=Path(__file__).resolve().parent; tools=here.parent/'tools'
sys.path.insert(0,str(tools));from paired_processes import measure
plan=json.loads((here/'verification-plan.json').read_text())
sha=lambda b:hashlib.sha256(b).hexdigest()
p=argparse.ArgumentParser()
for k in ['before','after','out']:p.add_argument('--'+k,type=Path,required=True)
p.add_argument('--rounds',type=int,default=12);p.add_argument('--cpu',type=int,default=min(os.sched_getaffinity(0)))
a=p.parse_args()
if a.rounds<3 or a.cpu not in os.sched_getaffinity(0):p.error('allowed CPU, >=3 rounds required')
out=a.out.resolve();out.mkdir(exist_ok=False)
env=dict(os.environ,GOENV='off',GOTOOLCHAIN='local',GOWORK='off',GOFLAGS='',GOEXPERIMENT='',GOAMD64='v1',CGO_ENABLED='0',GOMAXPROCS='1',GOPROXY='off',CARGO_INCREMENTAL='0',CARGO_BUILD_JOBS='1')
for k in ('GODEBUG','GOCOMPILEDEBUG','RUSTFLAGS','CARGO_ENCODED_RUSTFLAGS','CARGO_TARGET_DIR'):env.pop(k,None)
def run(args,cwd=out):return subprocess.check_output(list(map(str,args)),cwd=cwd,env=env,text=True).strip()
go=run(['go','version']);rust=run(['rustc','--version'])
if 'go1.26.3 linux/amd64' not in go or rust.split()[1]!='1.93.1':raise SystemExit('requires pinned Go and Rust')
gr=Path(run(['go','env','GOROOT'])).resolve()
manifest=(here/'SHA256SUMS').read_bytes()
if sha(manifest)!=plan['source_manifest']:raise SystemExit('unexpected manifest')
with tempfile.TemporaryDirectory() as td:
 t=Path(td);g=t/'goroot';stage=g/'src/path';stage.mkdir(parents=True)
 for old,new,skip in [(gr,g,{'src'}),(gr/'src',g/'src',{'path'})]:
  for x in old.iterdir():
   if x.name not in skip:(new/x.name).symlink_to(x,target_is_directory=x.is_dir())
 for line in manifest.decode().splitlines():
  h,name=line.split('  ',1);b=(gr/'src/path'/name).read_bytes()
  if sha(b)!=h:raise ValueError(name)
  f=stage/name;f.write_bytes(b);f.chmod(0o444)
 for x in (gr/'src/path').iterdir():
  if x.is_dir():(stage/x.name).symlink_to(x,target_is_directory=True)
 env['GOROOT']=str(g)
 if Path(run(['go','list','-f','{{.Dir}}','path'])).resolve()!=stage.resolve():raise RuntimeError('wrong source for Go')
 shutil.copyfile(here/'main.go.in',t/'main.go')
 run(['go','build','-p','1','-buildvcs=false','-gcflags=all=-d=variablemakethreshold=0','-o',t/'go-bin',t/'main.go'],t)
 bins={('go',m):t/'go-bin' for m in ('time','alloc')};ids={}
 for k,c in [('before',a.before.resolve()),('after',a.after.resolve())]:
  ids[k]=sha(c.read_bytes());r=out/k
  run([c,'translate','--source',g/'src','--package','./path','--stock-stdlib','--tests','omit','--append-profile','go1.26.3-linux-amd64-v1-heap','--postprocess','none','--out',r])
  mod,=re.findall(r'pub mod (p_[0-9a-f]+)',(r/'src/lib.rs').read_text())
  (r/'src/bin').mkdir();(r/'src/bin/paired.rs').write_text((tools/'count_alloc.rs.in').read_text()+(here/'main.rs.in').read_text().replace('MODULE',mod))
  with (r/'Cargo.toml').open('a') as f:f.write('\n[features]\ncount-alloc=[]\n')
  env['CARGO_TARGET_DIR']=str(t/(k+'target'))
  for mode in ('time','alloc'):
   run(['cargo','build','--quiet','--offline','--locked','--release','--bin','paired',*(['--features','count-alloc'] if mode=='alloc' else [])],r)
   b=t/(k+'-'+mode);shutil.copy2(Path(env['CARGO_TARGET_DIR'])/'release/paired',b);bins[k,mode]=b
 if sha(bins['before','time'].read_bytes())==sha(bins['after','time'].read_bytes()):raise SystemExit('identical artifacts')
 measure(out,a.cpu,plan['app'],{k:(v,plan['count_calls']) for k,v in plan['time_calls'].items()},a.rounds,bins,run)
(out/'environment.json').write_text(json.dumps(dict(cpu=a.cpu,model=next(l.split(':',1)[1].strip() for l in Path('/proc/cpuinfo').read_text().splitlines() if l.startswith('model name')),go=go,rust=rust,rounds=a.rounds,scale=1.0,manifests={plan['app']:plan['source_manifest']},compiler_sha256=ids),indent=2)+'\n')
