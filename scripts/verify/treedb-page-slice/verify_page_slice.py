#!/usr/bin/env python3
"""Mode 'all': four unchanged TreeDB superblock roots plus independent wire, append, and freelist checks.
Mode 'controls': upstream-independent Go differential and fresh-spread order controls.
Writes only to caller-specified, previously nonexistent, private run directory.
Requires pinned Go 1.26.3 linux/amd64, Git, Cargo/rustc/cc available at build time.
"""
import argparse, hashlib, json, os, pathlib, re, shutil, subprocess
if not __debug__:
    raise SystemExit('qualification requires Python assertions enabled')
P=pathlib.Path
ap=argparse.ArgumentParser()
ap.add_argument('--binary',required=True,type=P)
ap.add_argument('--compiler-head',required=True)
ap.add_argument('--treedb',type=P)
ap.add_argument('--out',required=True,type=P)
ap.add_argument('--mode',choices=['all','controls'],default='all')
ap.add_argument('--heap',action='store_true',help='Additionally run full original suite in pinned heap mode; any non-success is an error, not a pass.')
a=ap.parse_args()
a.binary=a.binary.resolve(); w=a.out.resolve(); w.mkdir(mode=0o700,parents=False,exist_ok=False)
td='22da88099fea4148bbf2580222b52508132bce8b'
ev=w/'evidence'; ev.mkdir(); rows=[]
names=['TestMetaPageBodyAppliedCommandLSNRoundTrip','TestMetaPageBodyFullLegacyDecodeIgnoresReservedAppliedCommandLSNBytes','TestMetaPageBodyLegacyDecodeDefaultsAppliedCommandLSN','TestMetaPageBodyCommandWALV1DecodeDefaultsMaxEntryRevision']
hashes={'freelist.go':'12261534a504caff795eb36ae9e2e117250ee41d','meta.go':'223268e9b3f0fc4a05efdb1152504c077996d31b','meta_command_wal_test.go':'d2efcb41728301c90c3bdb03a4a10fc96735f704'}
def digest(p): return hashlib.sha256(p.read_bytes()).hexdigest()
env=os.environ.copy()
env.update(GOTOOLCHAIN='local',GOPROXY='off',CARGO_INCREMENTAL='0',GOMAXPROCS='1',
           GOWORK='off',GOAMD64='v1',GOEXPERIMENT='',GOCOMPILEDEBUG='')
# Keep compiler arguments (e.g. append-profile GOGCFLAGS) owned by the public CLI.
env.pop('GOFLAGS',None)
def command(tag,cmd,*,cwd=None,allow=False,e=None):
    r=subprocess.run(list(map(str,cmd)),cwd=cwd,env=(env if e is None else e),stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=180)
    (ev/(tag+'.stdout')).write_bytes(r.stdout); (ev/(tag+'.stderr')).write_bytes(r.stderr)
    if not allow and r.returncode: raise SystemExit(f'{tag} failed ({r.returncode}): {r.stderr[-600:]!r}')
    return r
def commitrows(label,**kw):
    rows.append(dict(label=label,**kw))
    (ev/'results.json').write_text(json.dumps(rows,indent=2)+'\n')
def run_native(tag,crate,roots,*,profiles=('debug','release'),mutation=None):
    for profile in profiles:
        q=f'{tag}-{profile}'
        args=['cargo','test','--no-run','--lib','--offline','--locked','--message-format=json']
        if profile=='release': args+=['--release']
        # Keep a deliberately mutated crate from sharing any Cargo build
        # products with the successful replay or the other mutant.
        build_env=env if mutation is None else dict(env,CARGO_TARGET_DIR=str(w/(tag+'-cargo')))
        out=command(q+'-build',args,cwd=crate,e=build_env)
        events=[json.loads(x) for x in out.stdout.splitlines() if x]
        bins=[j['executable'] for j in events if j.get('reason')=='compiler-artifact' and j.get('executable') and j.get('profile',{}).get('test')]
        assert len(bins)==1,(q,bins)
        nop=w/'empty-path'; nop.mkdir(exist_ok=True)
        ee=dict(env,PATH=str(nop)); ee.pop('GOROOT',None); ee.pop('GOPATH',None)
        assert not shutil.which('go',path=ee['PATH'])
        listing=command(q+'-list',[bins[0],'--list','--format','terse'],cwd=crate,e=ee)
        actual=[x.split(': test')[0].rsplit('::',1)[-1] for x in listing.stdout.decode().splitlines() if x.endswith(': test')]
        assert set(actual)=={'g_'+s for s in roots} and len(actual)==len(roots),(q,actual,roots)
        result=command(q+'-run',[bins[0],'--test-threads','1'],cwd=crate,e=ee,allow=mutation is not None)
        co=result.stdout.decode()
        if mutation is None:
            assert f'test result: ok. {len(roots)} passed; 0 failed; 0 ignored;' in co,q
            commitrows(q,status='native-tests-pass',roots=roots,go_in_runtime_path=False)
            continue
        observed=[(symbol.rsplit('::',1)[-1],status)
                  for symbol,status in re.findall(r'^test (\S+) \.\.\. (ok|FAILED)$',co,re.M)]
        expected={'g_'+name:('FAILED' if name in wire_roots else 'ok') for name in roots}
        assert result.returncode==101 and len(observed)==len(roots) and dict(observed)==expected,(q,result.returncode,observed)
        assert 'test result: FAILED. 1 passed; 2 failed; 0 ignored;' in co,q
        assert mutation['encoded_failure'] in co and 'literal dual-marker record did not decode' in co,q
        commitrows(q,status='wrong-marker-detected',
                   passed=[names[0]],failed=wire_roots,go_in_runtime_path=False,**mutation)
def new_module(path,module='treedb.dev'):
    path.mkdir(parents=True); (path/'go.mod').write_text('module '+module+'\n\ngo 1.26\n')
def verify_manifest(tag, dest, src, files):
    doc=json.loads((dest/'go2rust-manifest.json').read_text())
    assert doc['schema']=='go2rust-manifest/v1', (tag,doc['schema'])
    entries=doc['files']
    assert len(entries)==len(files) and {row['go'] for row in entries}==set(files), (tag,entries,files)
    assert len({row['rust'] for row in entries})==len(entries), (tag,entries)
    checked=[]
    for entry in entries:
        rel=entry['go']
        expected_role='test' if rel.endswith('_test.go') else 'production'
        assert entry['role']==expected_role and entry['package']=='treedb.dev/engine/page', (tag,entry)
        assert entry['sha256']==digest(src/rel), (tag,entry)
        rust=(dest/entry['rust']).resolve()
        assert rust.is_relative_to(dest) and rust.is_file() and rust.suffix=='.rs', (tag,entry)
        assert rust.read_bytes().startswith(b'// Generated by go2rust. Do not edit.\n'), (tag,entry)
        checked.append(entry)
    commitrows(tag+'-mapping',status='exact-file-counterparts',files=checked)

def verify_stock_spread(tag, dest, expected):
    assert not (dest/'go2rust-append-profile.json').exists(), (tag,'used explicit heap mode')
    raw=(dest/'go2rust-default-byte-spread.json').read_bytes()
    receipt=json.loads(raw)
    assert receipt['go_profile']=='go1.26.3-linux-amd64-v1-default', (tag,receipt)
    sites=receipt['sites']
    actual=sorted((x['go'],x['line'],x['column']) for x in sites)
    assert actual==sorted(expected), (tag,actual,expected)
    got_digests=receipt['go_source_sha256']
    required={'cmd/compile/internal/walk/assign.go','cmd/compile/internal/walk/builtin.go',
              'cmd/compile/internal/slice/slice.go','runtime/slice.go','runtime/msize.go',
              'runtime/malloc.go','internal/runtime/gc/sizeclasses.go','internal/runtime/gc/malloc.go',
              'cmd/compile/internal/ssagen/ssa.go','cmd/compile/internal/base/flag.go'}
    assert set(got_digests)==required, (tag,'wrong stock source provenance',got_digests)
    root=P(command(tag+'-goroot',['go','env','GOROOT']).stdout.decode().strip())/'src'
    for file in sorted(required):
        assert got_digests[file]==digest(root/file), (tag,'mismatched stock source',file)
    commitrows(tag+'-stock-spread-proof',status='verified-default-stock-spread',
               profile=receipt['go_profile'],sites=sites,receipt_sha256=hashlib.sha256(raw).hexdigest())
def translate(tag,src,pkg,roots,*,omit=(),heap=False,refusal=None,files=(),stock_sites=()):
    dest=w/(tag+'-crate')
    args=[a.binary,'translate','--source',src,'--package',pkg,'--out',dest,'--rust-layout','legacy','--tests','unit-examples','--postprocess','none']
    for x in omit: args+=['--omit-unit-root',x]
    if heap: args+=['--append-profile','go1.26.3-linux-amd64-v1-heap']
    r=command(tag+'-translate',args,allow=True)
    if r.returncode!=0:
        if r.returncode!=2 or refusal is None or dest.exists(): raise SystemExit(f'{tag}: atomic typed refusal required, exit={r.returncode}, output={dest.exists()}: {r.stderr[-700:]!r}')
        ds=[]
        for line in (r.stderr+b'\n'+r.stdout).splitlines():
            try: d=json.loads(line)
            except (ValueError,TypeError): continue
            if isinstance(d,dict) and 'code' in d: ds.append(d)
        if len(ds)!=1 or not refusal(ds[0]): raise SystemExit(f'{tag}: unrecognized diagnostic: {ds}')
        commitrows(tag,status='explicit-refusal-no-output',diagnostic=ds[0]);return
    if files: verify_manifest(tag,dest,src,files)
    if stock_sites: verify_stock_spread(tag,dest,stock_sites)
    run_native(tag,dest,roots)
    return dest
def fixture_refused(name, d):
    if d.get('code')!='unsupported':
        return False
    at=(d.get('path'),d.get('line'),d.get('detail'))
    if name=='cross-file':
        return at==('other.go',2,'global writes are not lowered') and d.get('column')==14
    # These shapes may be refused at the attempted alias or the previously
    # optimizable reader. No errors from a different source line are expected.
    alias_line={'escaped-view':2,'copy-destination':2,'shadow-copy':3,
                'nonstandard-equal':4,'bounded-view':2}[name]
    return at in {
        ('source.go',4,'reslicing requires supported slice'),
        ('source.go',3,'package global is not an admitted scalar, constant array or ordered read-only table'),
        ('other.go',alias_line,'reslicing requires supported slice'),
    }
def page_source(tag, names):
    source=w/'original-slices'/tag; new_module(source)
    folder=source/'engine/page'; folder.mkdir(parents=True)
    for name in names:
        content=command('fetch-'+tag+'-'+name,['git','-C',a.treedb,'show',f'{td}:engine/page/{name}']).stdout
        assert hashlib.sha1(f'blob {len(content)}\0'.encode()+content).hexdigest()==hashes[name],name
        (folder/name).write_bytes(content)
    return source,folder
def verify_go(tag, source, roots):
    result=command(tag+'-go',['go','test','-count=1','-v','./engine/page'],cwd=source)
    actual=[x.split()[2] for x in result.stdout.decode().splitlines() if x.startswith('--- PASS: ')]
    assert sorted(actual)==sorted(roots), (tag,actual,roots)
    commitrows(tag+'-go',status='native-go-tests-pass',roots=roots)
wire_roots=['TestMetaPageBodyWireMarkerBytes','TestMetaPageBodyDecodeLiteralWireMarkers']
def marker_wire_oracle(meta_files):
    source,folder=page_source('superblock-marker',meta_files)
    fixture='meta_marker_wire_test.go'
    shutil.copyfile(P(__file__).with_name(fixture+'.in'),folder/fixture)
    # Preserve all original Go roots, plus the two independent wire tests.
    # Rust runs the same original round-trip alongside the new wire oracle.
    verify_go('superblock-marker',source,names+wire_roots)
    rust_roots=names[:1]+wire_roots
    crate=translate('superblock-marker',source,'./engine/page',rust_roots,
                    omit=names[1:],files=['engine/page/'+x for x in meta_files+[fixture]])
    manifest=json.loads((crate/'go2rust-manifest.json').read_text())
    [rust]=[entry['rust'] for entry in manifest['files'] if entry['go']=='engine/page/meta.go']
    assert (crate/rust).resolve().is_relative_to(crate)
    clean=digest(crate/rust)
    # Each mutant alters precisely one byte in one shared generated marker.
    # Each mutant makes the two markers identical, as in the review witness.
    # The production encoder and decoder still agree with each other.
    # The legacy round-trip must pass; both independent wire tests must fail.
    mutants=[
        ('command-wal','g_metaCommandWALV1Magic',87,82,'encoded command-WAL wire marker differs'),
        ('revision','g_metaRevisionV1Magic',82,87,'encoded revision wire marker differs'),
    ]
    for key,symbol,good,bad,diagnostic in mutants:
        tag='marker-mutation-'+key
        candidate=w/(tag+'-crate')
        shutil.copytree(crate,candidate,ignore=shutil.ignore_patterns('target'))
        prod=candidate/rust
        assert digest(prod)==clean
        payload=prod.read_text()
        lines=payload.splitlines(keepends=True)
        [i]=[j for j,line in enumerate(lines) if 'pub static '+symbol+':' in line]
        before=f'_ga[5]=({good}u8);'
        after=f'_ga[5]=({bad}u8);'
        assert lines[i].count(before)==1 and after not in lines[i],(symbol,lines[i])
        lines[i]=lines[i].replace(before,after)
        changed=''.join(lines)
        assert len(changed)==len(payload) and sum(a!=b for a,b in zip(changed,payload))==1,key
        prod.write_text(changed)
        run_native(tag,candidate,rust_roots,profiles=('debug',),mutation={
            'rust_file':rust,'symbol':symbol,'marker_byte_index':5,'from_byte':good,'to_byte':bad,
            'original_sha256':clean,'mutated_sha256':digest(prod),'encoded_failure':diagnostic,
        })
        assert digest(crate/rust)==clean
def verify_append_witness():
    source=w/'witness-slice'; new_module(source)
    folder=source/'engine/page'; folder.mkdir(parents=True)
    files=['fresh_nil_append.go','fresh_nil_append_test.go']
    for name in files:
        shutil.copyfile(P(__file__).with_name(name+'.in'),folder/name)
    roots=['TestFreshNilAppendByteViews']
    verify_go('fresh-nil-append',source,roots)
    logical='engine/page/fresh_nil_append.go'
    translate('fresh-nil-append',source,'./engine/page',roots,
              files=['engine/page/'+name for name in files],
              stock_sites=[(logical,4,7),(logical,8,7)])

def main_inputs():
    if a.treedb is None: raise SystemExit('--treedb required for all')
    meta_files=['meta.go','meta_command_wal_test.go']
    source,_=page_source('superblock',meta_files)
    files=['engine/page/'+x for x in meta_files]
    verify_go('superblock',source,names)
    # Keep all four original roots in one mandatory default-stock Rust crate.
    # A translation refusal or a partial test selection is no longer accepted.
    original='engine/page/meta_command_wal_test.go'
    translate('superblock-default-all',source,'./engine/page',names,files=files,
              stock_sites=[(original,40,14),(original,61,9),(original,79,14)])
    marker_wire_oracle(meta_files)
    verify_append_witness()
    if a.heap: translate('superblock-pinned-heap-all',source,'./engine/page',names,heap=True,files=files)
    source,folder=page_source('freelist',['freelist.go'])
    shutil.copyfile(P(__file__).with_name('freelist_port_test.go.in'),folder/'freelist_port_test.go')
    roots=['TestFreelistDurableBytes']
    verify_go('freelist',source,roots)
    # No inheritance of combined-package failure: this distinct slice must
    # genuinely pass. Keep any refusal as a failure with the exact diagnostic,
    # never as native coverage.
    translate('freelist-oracle',source,'./engine/page',roots,
              files=['engine/page/freelist.go','engine/page/freelist_port_test.go'])
base='''package controls
import "bytes"
var marker=[4]byte{0,1,0xff,3}
func Is(s []byte) bool { return bytes.Equal(s,marker[:]) }
'''
cases={
'cross-file':('''package controls
func Touch(){marker[0]=71}''','Touch(); if !Is([]byte{71,1,255,3}) {t.Fatal("write lost across files")}'),
'escaped-view':('''package controls
func View() []byte {return marker[:]}''','s:=View(); s[0]=8; if !Is([]byte{8,1,255,3}) {t.Fatal("escaped alias lost")}'),
'copy-destination':('''package controls
func Touch(s []byte) {copy(marker[:],s)}''','Touch([]byte{7,6});if !Is([]byte{7,6,255,3}) {t.Fatal("copy did not mutate backing")}'),
'shadow-copy':('''package controls
func copy(dst,src []byte) int {src[0]=91;return 1}
func Touch() {copy(nil,marker[:])}''','Touch();if !Is([]byte{91,1,255,3}) {t.Fatal("shadowed copy did not retain mutation")}'),
'nonstandard-equal':('''package controls
type Checker struct{}
func (c Checker) Equal(a,b []byte) bool {b[1]=72;return true}
func Touch(){var c Checker; c.Equal(nil,marker[:])}''','Touch();if !Is([]byte{0,72,255,3}) {t.Fatal("wrong Equal identity")}'),
'bounded-view':('''package controls
func Middle() []byte {return marker[1:3]}''','s:=Middle();s[0]=55;if !Is([]byte{0,55,255,3}) {t.Fatal("bounded alias lost")}')}
def controls():
    for name,(other,body) in cases.items():
        src=w/('negative-'+name);new_module(src,'example.org/arrayguard')
        (src/'source.go').write_text(base);(src/'other.go').write_text(other+'\n')
        (src/'guard_test.go').write_text('package controls\nimport "testing"\nfunc TestGuard(t *testing.T){'+body+'}\n')
        r=command(name+'-go',['go','test','-count=1','-v','.'],cwd=src)
        assert '--- PASS: TestGuard ' in r.stdout.decode()
        translate(name,src,'.',['TestGuard'],refusal=lambda d: fixture_refused(name,d))
def fresh_spread_order_controls():
    header = 'package main\nimport "fmt"\n'
    fresh = 'func f(s []byte) int { x := append([]byte(nil), s...); fmt.Println("called"); return len(x) }\n'
    samples = {
        'direct': header + 'func called(n int) int {fmt.Println("called"); return n}\n'
                  + 'func main(){ var s []byte; x:=append([]byte(nil),s...); var d int; _=1/d+called(len(x)) }\n',
        'helper': header + fresh + 'func main(){ var d int; _=1/d+f(nil) }\n',
        'sequenced': header + fresh
                    + 'func main(){ n:=f([]byte{0,255}); d:=2; fmt.Println(6/d+n) }\n',
    }
    for kind, go_source in samples.items():
        tag = 'fresh-order-' + kind
        src=w/(tag+'-source'); new_module(src,'example.org/freshorder')
        (src/'main.go').write_text(go_source)
        go_bin=w/(tag+'-go')
        command(tag+'-go-build',['go','build','-p','1','-o',go_bin,'.'],cwd=src)
        native=command(tag+'-go',[go_bin],cwd=src,allow=True,e=dict(env,GOTRACEBACK='none'))
        go_bin.unlink()
        dest=w/(tag+'-crate')
        tr=command(tag+'-translate',[a.binary,'translate','--source',src,'--package','.',
                                    '--tests','omit','--postprocess','none','--out',dest],allow=True)
        if kind != 'sequenced':
            assert (native.returncode,native.stdout,native.stderr)==(
                2,b'called\n',b'panic: runtime error: integer divide by zero\n'),kind
            diag=json.loads(tr.stderr)
            assert tr.returncode==2 and not tr.stdout and not os.path.lexists(dest),kind
            assert diag['code']=='unsupported' and diag['detail']==(
                'typed nil byte append graph mixes calls with potentially trapping operands'),diag
            commitrows(tag,status='native-side-effect-before-trap-and-atomic-refusal',diagnostic=diag)
            continue
        assert (native.returncode,native.stdout,native.stderr)==(0,b'called\n5\n',b''),kind
        assert tr.returncode==0 and not (dest/'go2rust-append-profile.json').exists(),tr.stderr
        verify_stock_spread(tag,dest,[('main.go',3,29)])
        for profile in ('debug','release'):
            q=tag+'-'+profile
            cmd=['cargo','build','--offline','--locked','--message-format=json']
            if profile=='release': cmd+=['--release']
            built=command(q+'-build',cmd,cwd=dest)
            files=[j['executable'] for j in map(json.loads,built.stdout.splitlines()) if j.get('executable')]
            assert len(files)==1,files
            nop=w/'empty-path';nop.mkdir(exist_ok=True)
            isolated=dict(env,PATH=str(nop));isolated.pop('GOROOT',None);isolated.pop('GOPATH',None)
            assert not shutil.which('go',path=isolated['PATH'])
            run=command(q+'-run',[files[0]],cwd=dest,e=isolated)
            assert (run.returncode,run.stdout,run.stderr)==(native.returncode,native.stdout,native.stderr)
            commitrows(q,status='native-matched',go_in_runtime_path=False)


def fresh_spread_compatibility_controls():
    # These ordinary programs succeed in stock Go. The default-spread
    # qualifier must not silently accept a Rust bounds or compile failure.
    source_group=w/'fresh-compat-sources'
    diagnostics={
        'prefix-capacity': (4,10,'dynamic string-to-byte conversion may expose unmodeled slice capacity '
            'in a graph using typed nil byte append; use make([]byte, len(s)) and copy(dst, []byte(s)) for explicit capacity'),
        'parens-len': (6,12,'parenthesized builtin is not lowered with typed nil byte append: len'),
    }
    samples={
        'prefix-capacity': ('package main\nimport "fmt"\nfunc sample(s string, n int) int {\n    a := []byte(s)\n    a[0] = 42\n    b := append([]byte(nil), a[:n]...)\n    return len(b)\n}\nfunc main() { fmt.Println(sample("abc", 4)) }\n',b'4\n'),
        'parens-len': ('package main\nimport "fmt"\nfunc sample() int {\n    a := []byte{1,2,3}\n    b := append([]byte(nil), a...)\n    return (len)(b)\n}\nfunc main() { fmt.Println(sample()) }\n',b'3\n'),
    }
    for name,(code,out) in samples.items():
        src=source_group/name
        new_module(src,'example.org/freshguards')
        (src/'main.go').write_text(code)
        tag='fresh-compat-'+name
        go=command(tag+'-go',['go','run','.'],cwd=src)
        assert (go.returncode,go.stdout,go.stderr)==(0,out,b''),name
        dest=w/(tag+'-crate')
        tr=command(tag+'-translate',[a.binary,'translate','--source',src,'--package','.',
                                    '--tests','omit','--postprocess','none','--out',dest],allow=True)
        line,col,detail=diagnostics[name]
        want=dict(code='unsupported',path='main.go',line=line,column=col,detail=detail)
        assert tr.returncode==2 and not tr.stdout and not os.path.lexists(dest),name
        assert json.loads(tr.stderr)==want,(name,tr.stderr,want)
        commitrows(tag,status='native-go-pass-and-exact-atomic-refusal',go_stdout=go.stdout.decode(),
                   diagnostic=want,source_sha256=digest(src/'main.go'))

ver=command('go-version',['go','version']).stdout.decode().strip()
if 'go1.26.3 linux/amd64' not in ver: raise SystemExit('expected Go 1.26.3 linux/amd64: '+ver)
commitrows('provenance',compiler_head=a.compiler_head,binary_sha256=digest(a.binary),treedb=td,go=ver,
           verifier_sha256=digest(P(__file__)),rustc=command('rustc-version',['rustc','-Vv']).stdout.decode().strip(), cargo=command('cargo-version',['cargo','-V']).stdout.decode().strip(),source_blobs=hashes,
           source_groups={'superblock':['meta.go','meta_command_wal_test.go'],
                          'superblock-marker':['meta.go','meta_command_wal_test.go','meta_marker_wire_test.go (custom oracle)'],
                          'freelist':['freelist.go','freelist_port_test.go (custom oracle)'],
                          'append-witness':['fresh_nil_append.go','fresh_nil_append_test.go (custom oracle)']})
if a.mode=='all': main_inputs()
controls()
fresh_spread_order_controls()
fresh_spread_compatibility_controls()
print(json.dumps(rows,indent=2))
