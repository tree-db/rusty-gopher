#!/usr/bin/env python3
"""Compare one pinned Go source with Rust from two named compiler binaries."""
import argparse, csv, hashlib, itertools, json, os, pathlib, re, shutil, statistics
import subprocess, sys

P = pathlib.Path(__file__).resolve().parent
ROOT = P.parent.parent
parser = argparse.ArgumentParser(description=__doc__)
for arg in ('before', 'after', 'out'):
    parser.add_argument('--' + arg, required=True, type=pathlib.Path)
parser.add_argument('--rounds', default=7, type=int)
parser.add_argument('--calls', default=300_000, type=int,
                    help='target individual appends per timed process (minimum 1000 batches)')
parser.add_argument('--signed', action='store_true', help='measure the signed forwarding writers with the same bit patterns')
parser.add_argument('--check-spare', action='store_true', help='require zero candidate allocation events in all preallocated batches; no timing gate')
parser.add_argument('--cpu', default=min(os.sched_getaffinity(0)), type=int)
args = parser.parse_args()
if args.rounds < 3 or args.calls < 1000 or args.cpu not in os.sched_getaffinity(0):
    parser.error('at least 3 rounds, 1000 calls, and an allowed CPU required')
w = args.out.resolve()
w.mkdir(exist_ok=False)
env = dict(os.environ, GOENV='off', GOWORK='off', GOFLAGS='', GOEXPERIMENT='',
           CGO_ENABLED='0', GOOS='linux', GOARCH='amd64', GOAMD64='v1',
           GOTOOLCHAIN='local', GOMAXPROCS='1', GOPROXY='off', GOSUMDB='off',
           CARGO_INCREMENTAL='0', CARGO_BUILD_JOBS='1')
for key in ('GODEBUG','GOCOMPILEDEBUG','RUSTFLAGS','CARGO_ENCODED_RUSTFLAGS','CARGO_TARGET_DIR'):
    env.pop(key, None)
def run(argv, cwd=w):
    return subprocess.check_output([str(a) for a in argv], cwd=cwd, env=env, text=True).strip()
def digest(path): return hashlib.sha256(path.read_bytes()).hexdigest()
go, rust = run(['go','version']), run(['rustc','--version'])
if ' go1.26.3 linux/amd64' not in go or rust.split()[1] != '1.93.1':
    sys.exit('requires Go 1.26.3 linux/amd64 and Rust 1.93.1')
# Read each pinned input exactly once, validate the captured bytes, and
# give all three compilers this same isolated source root. Never translate
# from the mutable repository after making the Go copy.
origin = ROOT/'upstream/jackc-pgx-pgio-e2af963'
manifest = (origin/'SHA256SUMS').read_bytes()
if hashlib.sha256(manifest).hexdigest() != '6b5e83a8a8c3341bfafe608d8499964ac24de31ac90f583188c97cccaf2717f3':
    sys.exit('unexpected pgx input manifest')
src = w/'go'
src.mkdir()
(src/'SHA256SUMS').write_bytes(manifest)
for line in manifest.decode('ascii').splitlines():
    expected, rel = line.split('  ',1)
    data = (origin/rel).read_bytes()
    if hashlib.sha256(data).hexdigest() != expected:
        sys.exit(f'pgx input mismatch: {rel}')
    target = src/rel
    target.parent.mkdir(parents=True,exist_ok=True)
    target.write_bytes(data)
cmd = src/'cmd/append-bench'; cmd.mkdir(parents=True)
go_source = (P/'main.go.in').read_text()
if args.signed:
    go_source = (go_source.replace('AppendUint', 'AppendInt').replace('uint16(x)', 'int16(x)')
                 .replace('uint32(x)', 'int32(x)').replace('AppendInt64(b, x)', 'AppendInt64(b, int64(x))'))
(cmd/'main.go').write_text(go_source)
for item in src.rglob('*'):
    if item.is_file(): item.chmod(0o444)

compilers = {k:getattr(args,k).resolve() for k in ('before','after')}
meta = {'go':go,'rust':rust, 'cpu':args.cpu,'rounds':args.rounds,'calls':args.calls,
        'cpu_description':next((l.split(':',1)[1].strip() for l in pathlib.Path('/proc/cpuinfo').read_text().splitlines() if l.startswith('model name')),None),
        'go_input_manifest':digest(src/'SHA256SUMS'), 'signed':args.signed, 'compiler_sha256':{k:digest(v) for k,v in compilers.items()}}
for label, compiler in compilers.items():
    crate = w/label
    run([compiler,'translate','--source',src,'--package','./internal/pgio',
         '--append-profile','go1.26.3-linux-amd64-v1-heap','--tests','omit','--postprocess','none','--out',crate])
    module, = re.findall(r'pub mod (p_[0-9a-f]+)',(crate/'src/lib.rs').read_text())
    (crate/'src/bin').mkdir()
    rust_source = (P/'main.rs.in').read_text().replace('MODULE',module)
    if args.signed:
        rust_source = (rust_source.replace('g_AppendUint', 'g_AppendInt').replace('x as u16', 'x as i16')
                       .replace('x as u32', 'x as i32').replace('g_AppendInt64(b, x)', 'g_AppendInt64(b, x as i64)'))
    (crate/'src/bin/paired.rs').write_text(rust_source)
    with (crate/'Cargo.toml').open('a') as f: f.write('\n[features]\ncount-alloc = []\n')
    for mode in ('time','alloc'):
        features = ['--features','count-alloc'] if mode == 'alloc' else []
        run(['cargo','build','-q','--offline','--release','--bin','paired',*features],crate)
        shutil.copy2(crate/'target/release/paired', w/(label+'-'+mode))
    shutil.rmtree(crate/'target') # Our own rebuildable target only.
run(['go','build','-p','1','-trimpath','-buildvcs=false','-gcflags=all=-d=variablemakethreshold=0',
     '-o',w/'go-bench','./cmd/append-bench'],src)
run(['sha256sum','-c','SHA256SUMS'],src)
(w/'environment.json').write_text(json.dumps(meta,indent=2)+'\n')
os.sched_setaffinity(0,{args.cpu})
labels = ('go','before','after')
with (w/'raw.csv').open('w',newline='') as raw, (w/'summary.csv').open('w',newline='') as summary:
    rawout, stats = csv.writer(raw,lineterminator='\n'), csv.writer(summary,lineterminator='\n')
    rawout.writerow(['mode','width','batch','capacity','round','position','lane','ops','total','checksum'])
    stats.writerow(['mode','width','batch','capacity',*labels])
    for width, batch in itertools.product((2,4,8),(1,16)):
        for cap in (width*batch,0):
            for mode in ('time','alloc'):
                n = max(1000, args.calls//batch) if mode=='time' else 10_000
                rounds = args.rounds if mode=='time' else 3
                data = {k:[] for k in labels}
                # Discard an entire warm-up round, then counterbalance all six orders.
                orders = list(itertools.permutations(labels))
                for i in range(-1,rounds):
                    triples = []
                    for pos,k in enumerate(orders[(i+6)%6]):
                        exe = 'go-bench' if k=='go' else k+'-'+mode
                        result = run([w/exe,width,batch,cap,n,*([mode] if k=='go' else [])]).split()
                        total, checksum = map(int,result)
                        triples.append(checksum)
                        if i>=0:
                            rawout.writerow([mode,width,batch,cap,i,pos,k,n,total,checksum])
                            data[k].append(total/n)
                    if len(set(triples))!=1: raise RuntimeError(('checksum mismatch',width,batch,cap,triples))
                medians=[round(statistics.median(data[k]),3) for k in labels]
                if args.check_spare and mode=='alloc' and cap and any(data['after']):
                    raise RuntimeError(('candidate allocated with spare space',width,batch,data['after']))
                print(mode,width,batch,cap,*medians,flush=True)
                stats.writerow([mode,width,batch,cap,*medians]); raw.flush(); summary.flush()
