#!/usr/bin/env python3
"""Build two exact Go→Rust compiler trees, run existing benchmark drivers, or audit receipts."""
import argparse
import csv
import hashlib
import json
import math
import os
from pathlib import Path
import re
import shutil
import stat
import subprocess
import sys
import tarfile
import tempfile

sys.path.insert(0, str(Path(__file__).resolve().parent))
import check_paired as paired

LANES = ('before', 'after')
PGX_APPEND_RAW_COLUMNS = ['mode','width','batch','capacity','round','position','lane','ops','total','checksum']
def need(ok, message):
    if not ok:
        raise ValueError(message)

def load(path):
    return json.loads(path.read_text())

def store(path, data):
    path.write_text(json.dumps(data, indent=2, sort_keys=True) + '\n')

def sha(path):
    with path.open('rb') as f:
        return hashlib.file_digest(f, 'sha256').hexdigest()

def hx(value, n):
    return isinstance(value, str) and re.fullmatch('[0-9a-f]{' + str(n) + '}', value)

def validate(p):
    need(isinstance(p,dict) and p.get('schema')=='rusty-gopher-sweep/v1', 'unknown sweep plan')
    for lane in LANES:
        e=p.get(lane)
        need(isinstance(e,dict) and all(hx(e.get(k),40) for k in ('commit','tree')), 'expected full Git commit/tree')
        surrogates=e.get('source_surrogates',[])
        need(isinstance(surrogates,list) and all(hx(k,40) for k in surrogates) and e['commit'] not in surrogates,'invalid surrogate list')
    need(p['before']['commit']!=p['after']['commit'] and p['before']['tree']!=p['after']['tree'], 'identical compiler commits or trees')
    n=p.get('rounds')
    need(type(n) is int and n>=6 and n%6==0, 'rounds must cover complete six-order blocks')
    need(all(isinstance(p.get(k),str) and p[k] for k in ('go','rust')), 'missing toolchain versions')
    pair=p.get('compiler_sha256')
    if pair is not None:
        need(isinstance(pair,dict) and set(pair)==set(LANES) and all(hx(pair[k],64) for k in LANES) and pair['before']!=pair['after'],'invalid reference compiler digests')
    cases=p.get('cases')
    need(isinstance(cases,dict) and cases,'declare benchmark workload grids')
    for name, d in cases.items():
        need(re.fullmatch(r'[a-z0-9]+(?:-[a-z0-9]+)*',name) and isinstance(d,dict),'invalid benchmark directory')
        if 'generated_sha256' in d:
            g=d['generated_sha256']
            need(isinstance(g,dict) and set(g)==set(LANES) and all(hx(g[k],64) for k in LANES),'invalid generated source digests')
        mf=d.get('manifest')
        need(isinstance(mf,str) and re.fullmatch(r'[A-Za-z0-9_./-]+',mf) and not mf.startswith('/') and '..' not in Path(mf).parts,'invalid input manifest path')
        if d.get('format')=='pgx-append':
            need(type(d.get('calls')) is int and d['calls']>=1000 and hx(d.get('input'),64),
                 'invalid pgx plan: expected at least 1000 calls and a pinned input digest')
        else:
            scale=d.get('scale')
            need(d.get('format')=='app-plan' and type(scale) in (float,int) and math.isfinite(scale) and scale>0, 'invalid app plan')
            need(isinstance(d.get('input'),dict) and len(d['input'])==1 and all(hx(v,64) for v in d['input'].values()),'missing app input hashes')
    return p

def git_args(repo, *args):
    return ['git','--no-replace-objects','-C',str(repo),*args]

def git(repo, *args):
    return subprocess.check_output(git_args(repo,*args))

def object_present(repo, ref):
    result=subprocess.run(git_args(repo,'cat-file','-t',ref),stdout=subprocess.PIPE,stderr=subprocess.DEVNULL,text=True)
    if result.returncode!=0:
        return False
    need(result.stdout.strip()=='commit','source witness is not a raw Git commit object: '+ref)
    return True

def identity_note(repo, expected, local):
    canonical=expected['commit']; tree=expected['tree']
    need(git(repo,'cat-file','-t',tree).decode().strip()=='tree','missing pinned source tree object')
    seen={ref for ref in {canonical,local} if object_present(repo,ref)}
    need(seen,'missing source witness')
    for ref in seen:
        content=git(repo,'rev-parse','--verify',ref+'^{tree}').decode().strip()
        need(content==tree,'commit has a different source tree: '+ref)
    if canonical in seen:
        note='canonical commit object verified; tree '+tree
        if local!=canonical and local not in seen:
            need(local in expected.get('source_surrogates',[]),'unknown absent source surrogate')
            note+='; recorded build surrogate '+local+' is pinned by plan, not verified by this clone'
        return note
    need(local!=canonical and local in seen,'unverified source surrogate')
    return f'pinned tree {tree} verified via local surrogate {local}; canonical label {canonical} not verified by this clone'

def source_record(expected, actual):
    return dict(commit=expected['commit'],tree=expected['tree'],actual_commit=actual,
                witness='canonical-commit' if actual==expected['commit'] else 'local-tree-surrogate')

def pinned(repo, expected, supplied=None):
    ref=supplied or expected['commit']
    need(hx(ref,40),'source override must be a full commit SHA')
    actual=git(repo,'rev-parse','--verify',ref+'^{commit}').decode().strip()
    tree=git(repo,'rev-parse','--verify',actual+'^{tree}').decode().strip()
    need(actual==ref and tree==expected['tree'],f'wrong source tree for {ref}: {tree}')
    identity_note(repo,expected,actual)
    return source_record(expected,actual)

def plain_path(raw, *, new=False):
    # Do not resolve() a dangling link or remove ".." through one before checking.
    need('..' not in raw.parts,'parent traversal in chosen output path')
    path=raw.absolute()
    parts=list(reversed(path.parents))+[path]
    for entry in parts:
        if new and entry==path:
            need(not os.path.lexists(entry),'requested output already exists')
        else:
            need(stat.S_ISDIR(entry.lstat().st_mode),'symlink or non-directory on chosen output path')
    return path

def read_plan_at(repo,p,app,receipt):
    if p['cases'][app]['format']=='pgx-append':
        # The legacy auditor can infer several benchmark formats. This suite
        # expects its fixed 24-condition pgx grid, not whatever the CSV names.
        with (receipt/'raw.csv').open(newline='',encoding='utf-8') as f:
            columns=next(csv.reader(f,strict=True),[])
        need(columns==PGX_APPEND_RAW_COLUMNS,app+': pgx-append receipt dimensions/units')
        return None
    path='benchmarks/'+app+'/verification-plan.json'
    plan=json.loads(git(repo,'show',p['after']['tree']+':'+path))
    need(isinstance(plan,dict),app+': pinned app verification plan must be a JSON object')
    return plan

def checked_meta(plan, receipt, prov, name):
    inp=plan['cases'][name]
    need(receipt.get('compiler_sha256')==prov['compiler_sha256'],name+': mixed compiler pair')
    for k in ('go','rust','rounds'):
        need(receipt.get(k)==plan[k],name+': wrong '+k)
    need(type(receipt.get('cpu')) is int and receipt['cpu']==prov['cpu'],name+': CPU mismatch')
    model=receipt.get('cpu_description') if inp['format']=='pgx-append' else receipt.get('model')
    need(isinstance(model,str) and model and model==prov.get('model'),name+': CPU model mismatch')
    if inp['format']=='pgx-append':
        need(receipt.get('go_input_manifest')==inp['input'] and receipt.get('calls')==inp['calls'],name+': wrong Go source/calls')
    else:
        need(receipt.get('manifests')==inp['input'] and receipt.get('scale')==inp['scale'],name+': wrong Go source/scale')

def regular_files(root, omit_cargo_target=False):
    need(root.is_dir() and not root.is_symlink(),'invalid snapshot root')
    found={}
    def fail(exc):
        raise exc
    for dirname, dirs, files in os.walk(root,topdown=True,onerror=fail):
        directory=Path(dirname)
        for name in dirs:
            need(stat.S_ISDIR((directory/name).lstat().st_mode),'symlink in captured snapshot')
        for name in files:
            path=directory/name
            need(stat.S_ISREG(path.lstat().st_mode),'non-regular entry in captured snapshot')
            rel=path.relative_to(root)
            if not (omit_cargo_target and len(rel.parts)>1 and rel.parts[0]=='target'):
                found[rel.as_posix()]=path
    return found

def copy_snapshot(src,dst,omit_cargo_target):
    regular_files(src,omit_cargo_target)
    def ignore(directory,names):
        return {'target'} if omit_cargo_target and Path(directory)==src and (src/'target').is_dir() else set()
    shutil.copytree(src,dst,symlinks=True,ignore=ignore)

def generated_digest(root):
    digest=hashlib.sha256()
    for rel,path in sorted(regular_files(root,True).items()):
        rb=rel.encode()
        digest.update(len(rb).to_bytes(8,'big')+rb+bytes.fromhex(sha(path)))
    return digest.hexdigest()

def driver_inputs(repo,p,name,d):
    base=p['after']['tree']+':benchmarks/'
    legacy=p['cases'][name]['format']=='pgx-append'
    go=d/('go/cmd/append-bench/main.go' if legacy else 'source/cmd/bench/main.go')
    need(go.read_bytes()==git(repo,'show',base+name+'/main.go.in'),name+': Go benchmark driver differs')
    template=git(repo,'show',base+name+'/main.rs.in')
    prefix=b'' if legacy else git(repo,'show',base+'tools/count_alloc.rs.in')
    for lane in LANES:
        crate=d/lane
        mods=re.findall(rb'pub mod (p_[0-9a-f]+)',(crate/'src/lib.rs').read_bytes())
        need(len(mods)==1,name+': ambiguous Rust package module')
        want=prefix+template.replace(b'MODULE',mods[0])
        need((crate/'src/bin/paired.rs').read_bytes()==want,name+': '+lane+' Rust benchmark driver differs')

def verify_input(repo,p,name,d):
    case=p['cases'][name]; meta=case['input']
    wanted=meta if isinstance(meta,str) else next(iter(meta.values()))
    raw=git(repo,'show',p['after']['tree']+':'+case['manifest'])
    need(hashlib.sha256(raw).hexdigest()==wanted,name+': stale input manifest')
    src=d/('go' if case['format']=='pgx-append' else 'source')
    need(src.is_dir() and not src.is_symlink(),name+': invalid initial source snapshot')
    files=regular_files(src)
    legacy=case['format']=='pgx-append'
    expected={'cmd/append-bench/main.go','SHA256SUMS'} if legacy else {'cmd/bench/main.go'}
    if legacy:
        need((src/'SHA256SUMS').read_bytes()==raw,name+': copied manifest differs')
    for line in raw.decode('utf-8').splitlines():
        digest,rel=line.split(None,1)
        need(hx(digest,64) and not Path(rel).is_absolute() and '..' not in Path(rel).parts,name+': invalid input manifest')
        need(rel not in expected,name+': duplicate or overlapping input member')
        expected.add(rel)
        path=src/rel
        need(path.is_file() and path.resolve().is_relative_to(src.resolve()) and sha(path)==digest,name+': actual Go source differs: '+rel)
    need(set(files)==expected,name+': extra or missing original source files')

def audit(repo, plan_path, out):
    out=plain_path(out)
    require_file=out/'provenance.json'
    need(stat.S_ISREG(require_file.lstat().st_mode),'non-regular provenance')
    root=out/'receipts';plain_path(root);regular_files(root)
    p=validate(load(plan_path)); v=load(require_file)
    need(v.get('plan_sha256')==sha(plan_path),'untrusted or changed suite plan')
    for k in LANES:
        e=v.get('sources',{}).get(k,{})
        actual=e.get('actual_commit')
        need(hx(actual,40) and e==source_record(p[k],actual),k+': stale source metadata')
        identity_note(repo,p[k],actual)
    pair=v.get('compiler_sha256',{})
    need(set(pair)==set(LANES) and all(hx(pair[k],64) for k in LANES) and pair['before']!=pair['after'],'invalid compiler digests')
    if 'compiler_sha256' in p:
        need(pair==p['compiler_sha256'],'stale compiler build vs trusted plan')
    need(type(v.get('cpu')) is int and v['cpu']>=0,'invalid pinned CPU')
    dirs={d.name for d in (out/'receipts').iterdir() if d.is_dir()}
    need(dirs==set(p['cases']),'missing or unexpected benchmark receipts')
    result={}
    for name in p['cases']:
        d=out/'receipts'/name
        checked_meta(p,load(d/'environment.json'),v,name)
        verify_input(repo,p,name,d)
        driver_inputs(repo,p,name,d)
        actual={k:generated_digest(d/k) for k in LANES}
        need(actual==v.get('generated_sha256',{}).get(name),name+': generated source tree differs')
        if 'generated_sha256' in p['cases'][name]:
            need(actual==p['cases'][name]['generated_sha256'],name+': generated source disagrees with trusted plan')
        effects=[]
        count,rows=paired.audit(d,plan=read_plan_at(repo,p,name,d),effects=effects)
        result[name]={'conditions':count, 'samples':rows, 'effects':effects}
    return result

def extract(repo,tree,dest):
    dest.mkdir()
    archive=dest.parent/(dest.name+'.tar')
    with archive.open('wb') as f:
        subprocess.run(git_args(repo,'archive','--format=tar',tree),stdout=f,check=True)
    with tarfile.open(archive) as tar:
        need(all(m.isdir() or m.isfile() for m in tar),'snapshot contains an unsupported link or special entry')
        tar.extractall(dest,filter='data')
    archive.unlink()

def compiler_build_command(source, output):
    # The literal -gcflags is in the executable's Go build info. Preserve the
    # exact recipe of the archived root compilers, even when the runner moved.
    split = (not (source/'main.go').is_file() and (source/'cli.go').is_file()
             and (source/'internal/compiler/main.go').is_file())
    package = 'example.invalid/go2rust' + ('/...' if split else '')
    return ['go','build','-p','1','-trimpath','-buildvcs=false',
            '-gcflags='+package+'=-l','-o',output,'.']


def run(a,p):
    repo=a.repo.resolve(); out=plain_path(a.out,new=True)
    sources={k:pinned(repo,p[k],getattr(a,k+'_source')) for k in LANES}
    need(a.cpu in os.sched_getaffinity(0),'CPU unavailable')
    env=dict(os.environ,GOENV='off',GOWORK='off',GOFLAGS='',GOEXPERIMENT='',GOPROXY='off',GOTOOLCHAIN='local',CARGO_INCREMENTAL='0')
    for cmd,k in ((['go','version'],'go'),(['rustc','--version'],'rust')):
        need(subprocess.check_output(cmd,env=env,text=True).strip()==p[k],'wrong '+k+' toolchain')
    out.mkdir(exist_ok=False)
    (out/'receipts').mkdir()
    # Keep all generated projects/Go snapshots in out. No targets or executables
    # are necessary to check stored numbers. Logs stay available even on failure.
    with tempfile.TemporaryDirectory(prefix='rg-sweep-') as scratch:
        t=Path(scratch); exes={};roots={}
        for lane in LANES:
            roots[lane]=t/(lane+'-source');extract(repo,sources[lane]['tree'],roots[lane])
            exes[lane]=t/(lane+'-compiler')
            subprocess.run(compiler_build_command(roots[lane],exes[lane]),cwd=roots[lane],env=env,check=True)
        model=next(line.split(':',1)[1].strip() for line in Path('/proc/cpuinfo').read_text().splitlines() if line.startswith('model name'))
        prov=dict(plan_sha256=sha(a.plan),sources=sources,cpu=a.cpu,model=model,compiler_sha256={k:sha(v) for k,v in exes.items()})
        if 'compiler_sha256' in p:
            need(prov['compiler_sha256']==p['compiler_sha256'],'rebuilt compiler differs from trusted plan; freeze a new plan for a different build')
        store(out/'provenance.json',prov)
        for name,c in p['cases'].items():
            d=t/name
            args=['--calls',str(c['calls'])] if c['format']=='pgx-append' else ['--scale',str(c['scale'])]
            cmd=[sys.executable,'-IB',roots['after']/'benchmarks'/name/'run.py','--before',exes['before'],'--after',exes['after'],'--out',d,'--rounds',str(p['rounds']),'--cpu',str(a.cpu),*args]
            with (out/(name+'.log')).open('w') as log:
                subprocess.run(cmd,env=env,stdout=log,stderr=subprocess.STDOUT,check=True)
            dest=out/'receipts'/name;dest.mkdir()
            for file in ('environment.json','raw.csv','summary.csv'):
                shutil.copyfile(d/file,dest/file)
            for sub in ('before','after','go','source'):
                if (d/sub).is_dir():
                    copy_snapshot(d/sub,dest/sub,sub in LANES)
            prov.setdefault('generated_sha256',{})[name]={k:generated_digest(dest/k) for k in LANES}
            store(out/'provenance.json',prov)
            # Remove only this runner's ephemeral binaries after copying sources.
            shutil.rmtree(d)
    result=audit(repo,a.plan,out)
    store(out/'effects.json',result)
    return result

def verified(repo, plan_path, out):
    result=audit(repo,plan_path,out)
    need(stat.S_ISREG((out/'effects.json').lstat().st_mode),'non-regular effects ledger')
    need(load(out/'effects.json')==result,'persisted effects differ from recomputed results')
    return result

def main():
    ap=argparse.ArgumentParser(description=__doc__)
    ap.add_argument('mode',choices=('run','verify'))
    ap.add_argument('--repo',required=True,type=Path)
    ap.add_argument('--plan',required=True,type=Path)
    ap.add_argument('--out',required=True,type=Path)
    ap.add_argument('--before-source');ap.add_argument('--after-source')
    ap.add_argument('--cpu',type=int,default=min(os.sched_getaffinity(0)))
    a=ap.parse_args()
    try:
        p=validate(load(a.plan))
        if a.mode=='run':
            result=run(a,p)
        else:
            result=verified(a.repo,a.plan,a.out)
        meta=load(a.out/'provenance.json')
        for k in LANES:
            print(k+': '+identity_note(a.repo,p[k],meta['sources'][k]['actual_commit']))
        print(f'Verified {len(result)} workloads; {sum(v["samples"] for v in result.values())} individual process measurements. No cross-workload score.')
    except (ValueError,KeyError,TypeError,OSError,csv.Error,subprocess.CalledProcessError) as e:
        print(str(e),file=sys.stderr);return 1
    return 0

if __name__=='__main__':
    sys.exit(main())
