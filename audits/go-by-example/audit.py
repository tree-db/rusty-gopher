import argparse, hashlib, json, os, re, shutil, signal, subprocess, sys
from pathlib import Path, PurePosixPath
from time import monotonic

ap=argparse.ArgumentParser()
ap.add_argument('mode',choices=('admit','verify'))
ap.add_argument('compiler',type=Path)
ap.add_argument('label')
ap.add_argument('--profile', choices=('default','heap'),default='default')
ap.add_argument('--only')
ap.add_argument('--batch-native', action='store_true',
    help='isolated batch: exact dual native command verification, removes its copied Go module')
a=ap.parse_args()
if not __debug__:
    ap.error('run without optimization: replay checks require Python assertions')
if a.batch_native and (not a.only or not re.fullmatch(r'[a-z0-9-]+',a.only)):
    ap.error('isolated batch requires one lesson')
assert re.fullmatch(r'[a-z0-9-]+',a.label)
root=Path(__file__).resolve().parent
if a.batch_native and (a.label!='batch' or not root.name.startswith('.case-') or
                       not (root/'batch-isolated-case').is_file()):
    ap.error('isolated batch must be launched by replay.py')
source=root/'upstream'
fingerprint=lambda b:hashlib.sha256(b).hexdigest()
manifest=json.loads((root/'source-index.json').read_text())
auxiliary=json.loads((root/'auxiliary-index.json').read_text())
assert len(manifest)==85
suite=root/(a.label+'-'+a.profile)
suite.mkdir(exist_ok=True)
scratch=suite/'scratch'
scratch.mkdir(exist_ok=True)
report=suite/('admission.jsonl' if a.mode=='admit' else 'native.jsonl')
go=Path(shutil.which('go')).resolve()
# Keep the rustc argv[0] spelling for rustup's multicall proxy. The
# sysroot query runs with the user's toolchain environment; the actual
# compiler inside that sysroot then runs in the isolated no-Go PATH.
rust_wrapper=shutil.which('rustc')
if rust_wrapper is None:
    sys.exit('rustc is required on PATH')
rust=Path(subprocess.check_output([rust_wrapper,'--print','sysroot'],text=True,env={**os.environ,'RUSTUP_AUTO_INSTALL':'0'}).strip())/'bin/rustc'
assert rust.is_file()
baseenv={k:v for k,v in os.environ.items() if k in ('PATH','HOME','TMPDIR','GOCACHE','GOCACHEPROG','GOMODCACHE','LD_LIBRARY_PATH','GOGC','GOMEMLIMIT','CGO_ENABLED')}
baseenv.update(GOENV='off',GOWORK='off',GOFLAGS='',GOEXPERIMENT='',GOTOOLCHAIN='local',GONOSUMDB='*',GOSUMDB='off',GOPROXY='off',GOMAXPROCS='1',GOOS='linux',GOARCH='amd64',GOAMD64='v1',CGO_ENABLED='0',GOTELEMETRY='off',TMPDIR=str(scratch))
nativeenv={'HOME':str(scratch),'PATH':str(root/'native-tools'),'TMPDIR':str(scratch),'TZ':'UTC','LANG':'C.UTF-8','GOMAXPROCS':'1'}
assert not shutil.which('go',path=nativeenv['PATH']), 'Go unexpectedly present in native run PATH'
private_rust_env=dict(nativeenv)
if 'LD_LIBRARY_PATH' in os.environ: private_rust_env['LD_LIBRARY_PATH']=os.environ['LD_LIBRARY_PATH']
def invoke(cmd,env,cwd,timeout=35):
    t=monotonic()
    p=subprocess.Popen([str(s) for s in cmd],cwd=cwd,env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE,stdin=subprocess.DEVNULL,start_new_session=True)
    try:
        o,e=p.communicate(timeout=timeout)
        return p.returncode,o,e,round(monotonic()-t,2)
    except subprocess.TimeoutExpired:
        try: os.killpg(p.pid,signal.SIGKILL)
        except ProcessLookupError: pass
        o,e=p.communicate()
        return 124,o,e,round(monotonic()-t,2)
def sanitize(b):
    return b.replace(str(root).encode(),b'$AUDIT').decode('utf-8',errors='replace').strip()
def row_diagnostic(o,e):
    for line in (e+b'\n'+o).splitlines():
        try: x=json.loads(line)
        except (json.JSONDecodeError,UnicodeDecodeError): continue
        if isinstance(x,dict) and 'code' in x and 'detail' in x:
            return {k:x[k] for k in ('code','path','line','column','detail') if k in x}
    return {'detail':sanitize(e or o)[0:1200]}
def append(out,obj):
    out.write(json.dumps(obj,sort_keys=True,ensure_ascii=False)+'\n');out.flush()
    print(obj['id'],obj['status'],obj.get('stage',''),obj.get('diagnostic',{}).get('detail',''),flush=True)
def map_for(slug,dir,go_path,asset_paths):
    raw=go_path.read_bytes()
    assert hashlib.sha1(b'blob '+str(len(raw)).encode()+b'\0'+raw).hexdigest()==by_id[slug]['sha']
    dir.mkdir(parents=True,exist_ok=True)
    inp=dir/go_path.name
    if inp.exists(): assert inp.read_bytes()==raw
    else: inp.write_bytes(raw)
    (dir/'go.mod').write_text(f'module example.invalid/gobyexample/{slug}\n\ngo 1.26.3\n')
    for rel, data in asset_paths.items():
        f=dir/rel
        f.parent.mkdir(parents=True,exist_ok=True)
        f.write_bytes(data)
    return raw


def package_assets(primary, auxiliary_rows, upstream):
    package = PurePosixPath(primary).parent
    assets = {}
    for row in auxiliary_rows:
        name = PurePosixPath(row['path'])
        if package not in name.parents:
            continue
        assert not name.is_absolute() and '..' not in name.parts and name.as_posix() == row['path']
        local = upstream / name
        assert local.is_file() and local.resolve(strict=True) == local
        size = row['size']
        assert isinstance(size, int) and 0 <= size <= 1024 * 1024
        with local.open('rb') as handle:
            data = handle.read(size + 1)
        assert len(data) == size
        oid = hashlib.sha1(b'blob ' + str(size).encode() + b'\0' + data).hexdigest()
        rel = name.relative_to(package)
        assert oid == row['sha'] and rel not in assets and name.as_posix() != primary
        assets[rel] = data
    return assets
def verify_batch_command(info, gp, out, gbin, rbin, rlib, assets):
    # Go oracle and then the two native executables. No original modules are
    # left inside the isolated case once Rust is compiled or run.
    gargs=[go,'build']
    if a.profile=='heap': gargs+=['-gcflags=all=-d=variablemakethreshold=0']
    gcmd=gargs+['-p','1','-buildvcs=false','-trimpath','-ldflags=-s -w','-o',gbin,'.']
    rc,o,e,_=invoke(gcmd[:2]+['-n','-x']+gcmd[2:],baseenv,gp,timeout=55)
    planned=re.findall(rb'/compile[^\n]* -p (\S+)',e+o)
    if rc or any(pkg!=b'main' for pkg in planned):
        return dict(info,status='oracle-cache-preflight-failed',stage='go',
                    planned_packages=[p.decode(errors='replace') for p in planned],
                    diagnostic=row_diagnostic(o,e),exit=rc)
    rc,o,e,_=invoke(gcmd,baseenv,gp,timeout=55)
    if rc:
        return dict(info,status='go-reference-build-failed',stage='go',
                    diagnostic=row_diagnostic(o,e),exit=rc)
    raw=invoke([gbin],nativeenv,scratch,timeout=8)
    shutil.rmtree(gp)
    # Retire only the named private inputs, not arbitrary files that may
    # have appeared beside them. Even extra directories stop Rust replay.
    original = source / PurePosixPath(info['go_path']).parent
    assert original == source / 'examples' / info['id'] and original.resolve(strict=True) == original
    owned = [source / info['go_path'], *(original / rel for rel in assets)]
    directories = {parent for path in owned for parent in path.parents
                   if parent == original or original in parent.parents}
    assert all(path.is_file() and path.resolve(strict=True) == path for path in owned)
    for path in owned:
        path.unlink()
    for parent in sorted(directories, key=lambda p: (-len(p.parts), p.as_posix())):
        parent.rmdir()
    assert not original.exists() and not gp.exists()
    (scratch/'go.stdout').write_bytes(raw[1])
    (scratch/'go.stderr').write_bytes(raw[2])
    gbin.unlink()
    def outcome(r):
        return {'exit':r[0], 'stdout_sha256':fingerprint(r[1]), 'stderr_sha256':fingerprint(r[2])}
    info['outcomes']={'go':outcome(raw)}
    generated={f.relative_to(out).as_posix():fingerprint(f.read_bytes())
               for f in sorted(out.rglob('*')) if f.is_file()}
    info['generated_sha256']=generated
    rsargs=[rust,'--edition=2021','-Awarnings','-C','debuginfo=0','-C','strip=symbols',
            '--crate-name','go2rust_output']
    differences=[]
    for name,opts in (('debug',['-C','opt-level=0','-C','debug-assertions=yes','-C','overflow-checks=yes']),
                      ('release',['-C','opt-level=3','-C','debug-assertions=no','-C','overflow-checks=no'])):
        if (out/'src/lib.rs').is_file():
            rc,o,e,_=invoke(rsargs+opts+['--crate-type','rlib',out/'src/lib.rs','-o',rlib],
                            private_rust_env,scratch)
            if rc:
                return dict(info,status='native-rust-build-failed',stage=name+'-lib',
                            diagnostic=row_diagnostic(o,e),exit=rc)
        extra=['--extern','go2rust_output='+str(rlib)] if rlib.is_file() else []
        rc,o,e,_=invoke(rsargs+opts+extra+[out/'src/main.rs','-o',rbin],private_rust_env,scratch)
        if rc:
            return dict(info,status='native-rust-build-failed',stage=name,
                        diagnostic=row_diagnostic(o,e),exit=rc)
        result=invoke([rbin],nativeenv,scratch,timeout=8)
        (scratch/(name+'.stdout')).write_bytes(result[1])
        (scratch/(name+'.stderr')).write_bytes(result[2])
        info['outcomes'][name]=outcome(result)
        if raw[:3] != result[:3] or raw[0] != 0:
            differences.append(name)
        rbin.unlink()
        if rlib.is_file():
            rlib.unlink()
    if differences:
        return dict(info,status='runtime-difference',stage='runtime',differing_profiles=differences)
    return dict(info,status='verified',stage='runtime')
by_id={Path(r['path']).parent.name:r for r in manifest}
assert len(by_id)==85
safe=set()
if (root/'safe-run.txt').exists():
    safe={x.split('#')[0].strip() for x in (root/'safe-run.txt').read_text().splitlines()}-{''}
if a.batch_native:
    allowed={tuple(line.split()) for line in (root/'batch-safe-run.txt').read_text().splitlines()
             if line.strip() and not line.lstrip().startswith('#')}
    if (a.profile,a.only) not in allowed:
        ap.error('lesson is not in the checked-in pure batch allowlist for this profile')
prior={}
if a.mode=='verify':
    prior={r['id']:r for r in map(json.loads,(suite/'admission.jsonl').read_text().splitlines())}
picked=set(a.only.split(',')) if a.only else set(by_id)
with report.open('w') as records:
    for slug,desc in sorted(by_id.items()):
        if slug not in picked or a.mode=='verify' and (slug not in prior or prior[slug]['status']!='admitted'):
            continue
        go_path=source/desc['path']
        gp=suite/'modules'/slug
        out=suite/'generated'/slug
        assets=package_assets(desc['path'],auxiliary,source)
        if a.mode=='admit':
            raw=map_for(slug,gp,go_path,assets)
        else:
            raw=(gp/go_path.name).read_bytes()
            assert all((gp/rel).read_bytes() == data for rel,data in assets.items())
        if len(raw)!=desc['size'] or hashlib.sha1(b'blob '+str(len(raw)).encode()+b'\0'+raw).hexdigest()!=desc['sha']:
            sys.exit(f'{slug}: Go source does not match the pinned Git blob')
        is_test=go_path.name.endswith('_test.go')
        info={'id':slug,'go_path':desc['path'],'git_blob':desc['sha'],'go_sha256':fingerprint(raw),'profile':a.profile}
        if a.mode=='admit':
            assert not os.path.lexists(out)
            out.parent.mkdir(exist_ok=True)
            cmd=[a.compiler.resolve(),'translate','--source',gp,'--package','.','--tests','unit-examples' if is_test else 'omit','--postprocess','none','--out',out]
            if a.profile=='heap': cmd+=['--append-profile','go1.26.3-linux-amd64-v1-heap']
            rc,o,e,secs=invoke(cmd,baseenv,gp)
            info.update(exit=rc,seconds=secs)
            if rc==0:
                try:
                    doc=json.loads((out/'go2rust-manifest.json').read_text())
                    assert len(doc['files'])==1 and doc['files'][0]['go']==go_path.name and doc['files'][0]['sha256']==info['go_sha256']
                    assert (out/doc['files'][0]['rust']).is_file()
                    info.update(status='admitted',rust=doc['files'][0]['rust'])
                except (AssertionError,ValueError,FileNotFoundError) as ex:
                    info.update(status='output-contract-failure',diagnostic={'detail':str(ex)})
            elif os.path.lexists(out):
                info.update(status='partial-output',diagnostic=row_diagnostic(o,e))
            else:
                why=row_diagnostic(o,e)
                msg=why.get('detail','').lower()
                infra=rc in (124,137,-9) or any(s in msg for s in ('no space left','insufficient space','gocacheprog','failed to contact','resource temporarily unavailable','out of memory'))
                refusal=rc==2 and isinstance(why.get('code'),str) and bool(why['code'])
                status='infrastructure' if infra else ('refused' if refusal else 'compiler-failure')
                info.update(status=status,diagnostic=why)
            append(records,info);continue
        assert out.is_dir()
        try:
            rsfiles=[f for f in ('main.rs','lib.rs') if (out/'src'/f).is_file()]
            if is_test:
                assert rsfiles==['lib.rs'],rsfiles
                rsfile='lib.rs'
            else:
                assert 'main.rs' in rsfiles,rsfiles
                rsfile='main.rs'
        except AssertionError as ex:
            append(records,dict(info,status='unmapped-build-shape',diagnostic={'detail':str(ex)}));continue
        gbin=scratch/'reference'; rbin=scratch/'rust-result'; rlib=scratch/'libgo2rust_output.rlib'
        try:
            if a.batch_native:
                assert not is_test and 'main.rs' in rsfiles
                append(records,verify_batch_command(info,gp,out,gbin,rbin,rlib,assets))
                continue
            rsargs=[rust,'--edition=2021','-Awarnings','-C','debuginfo=0','-C','strip=symbols','--crate-name','go2rust_output']
            if not is_test and 'lib.rs' in rsfiles:
                rc,o,e,t=invoke(rsargs+['--crate-type','rlib',out/'src/lib.rs','-o',rlib],private_rust_env,scratch)
                if rc!=0:
                    append(records,dict(info,status='native-rust-build-failed',stage='rust-lib',exit=rc,diagnostic=row_diagnostic(o,e)));continue
            if rlib.exists(): rsargs+=['--extern','go2rust_output='+str(rlib)]
            if is_test: rsargs+=['--test']
            rc,o,e,t=invoke(rsargs+[out/'src'/rsfile,'-o',rbin],private_rust_env,scratch)
            if rc!=0:
                append(records,dict(info,status='native-rust-build-failed',stage='rust',exit=rc,diagnostic=row_diagnostic(o,e)));continue
            gargs=[go,'test','-c'] if is_test else [go,'build']
            if a.profile=='heap': gargs+=['-gcflags=all=-d=variablemakethreshold=0']
            rc,o,e,t=invoke(gargs+['-p','1','-buildvcs=false','-trimpath','-ldflags=-s -w','-o',gbin,'.'],baseenv,gp,timeout=55)
            if rc!=0:
                append(records,dict(info,status='go-reference-build-failed',stage='go',exit=rc,diagnostic=row_diagnostic(o,e)));continue
            if slug not in safe:
                append(records,dict(info,status='both-build-not-run',stage='runtime'));continue
            argv=[]; g_extra=['-test.v'] if is_test else argv; r_extra=['--test-threads=1'] if is_test else argv
            gray=invoke([gbin,*g_extra],nativeenv,scratch,timeout=8)
            rusty=invoke([rbin,*r_extra],nativeenv,scratch,timeout=8)
            if is_test:
                roots_go=sorted(re.findall(rb'^--- PASS: ([A-Za-z0-9_]+) ',gray[1],re.M))
                roots_rust=sorted(re.findall(rb'^test \S*::g_([A-Za-z0-9_]+) \.\.\. ok$',rusty[1],re.M))
                match=gray[0]==rusty[0]==0 and roots_go==roots_rust and len(roots_go)>0
                info.update(go_tests=[s.decode() for s in roots_go],rust_tests=[s.decode() for s in roots_rust])
            else:
                match=gray[0]==rusty[0]==0 and gray[1:3]==rusty[1:3]
            info.update(status='verified' if match else 'runtime-difference',go_exit=gray[0],rust_exit=rusty[0],go_stdout_sha256=fingerprint(gray[1]),rust_stdout_sha256=fingerprint(rusty[1]))
            if not match:
                info.update(go_output=sanitize(gray[1]+gray[2])[:1400],rust_output=sanitize(rusty[1]+rusty[2])[:1400])
            append(records,info)
        finally:
            for f in (gbin,rbin,rlib):
                if f.is_file():f.unlink()
