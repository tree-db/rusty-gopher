#!/usr/bin/env python3
"""Identical paired inputs for Go and Rust string-range performance/correctness."""
import argparse,csv,hashlib,itertools,json,os,pathlib,re,shutil,statistics,struct,subprocess
P=pathlib.Path(__file__).resolve().parent
args=argparse.ArgumentParser(description=__doc__)
for k in ('before','after','out'): args.add_argument('--'+k,required=True,type=pathlib.Path)
args.add_argument('--offsets-only',type=pathlib.Path,help='optional compiler from the index-only iterator commit for attribution')
args.add_argument('--rounds',type=int,default=8)
args.add_argument('--calls',type=int,default=300000)
args.add_argument('--cpu',type=int,default=min(os.sched_getaffinity(0)))
a=args.parse_args()
if a.rounds<3 or a.calls<1000 or a.cpu not in os.sched_getaffinity(0): args.error('need at least 3 rounds, 1000 calls, and one allowed CPU')
w=a.out.resolve();w.mkdir(exist_ok=False)
env=dict(os.environ,GOENV='off',GOFLAGS='',GOWORK='off',GOEXPERIMENT='',GOAMD64='v1',CGO_ENABLED='0',GOMAXPROCS='1',GOTOOLCHAIN='local',GOPROXY='off',GOSUMDB='off',CARGO_INCREMENTAL='0',CARGO_BUILD_JOBS='1')
for k in ('RUSTFLAGS','CARGO_ENCODED_RUSTFLAGS','CARGO_TARGET_DIR','GODEBUG','GOCOMPILEDEBUG'): env.pop(k,None)
def run(cmd,cwd=w):
    return subprocess.check_output([str(v) for v in cmd],env=env,cwd=cwd)
def sha(b):return hashlib.sha256(b).hexdigest()
def putpairs(name,pairs):
    b=bytearray()
    for x,y in pairs: b+=struct.pack('<HH',len(x),len(y))+x+y
    f=w/name;f.write_bytes(b);return f
src=w/'go';src.mkdir();org=P.parent.parent/'upstream/smetrics-39c47d93'
manifest=(org/'SHA256SUMS').read_bytes()
if sha(manifest)!='61d32886fe08dff7c556f7b0b8bf3227a3c0db6ab980791c99e860467c1f69ac': raise SystemExit('unknown smetrics manifest')
for line in manifest.decode().splitlines():
    digest,rel=line.split('  ',1);data=(org/rel).read_bytes()
    if sha(data)!=digest:raise SystemExit('source mismatch: '+rel)
    p=src/rel;p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(data);p.chmod(0o444)
cmd=src/'cmd/rgbench';cmd.mkdir(parents=True);shutil.copyfile(P/'main.go.in',cmd/'main.go')
go=run(['go','version']).decode().strip();rust=run(['rustc','--version']).decode().strip()
if ' go1.26.3 linux/amd64' not in go or rust.split()[1]!='1.93.1':raise SystemExit('requires Go1.26.3 linux/amd64, Rust1.93.1')
run(['go','build','-p','1','-trimpath','-buildvcs=false','-gcflags=all=-d=variablemakethreshold=0','-o',w/'go-bin','./cmd/rgbench'],src)
bins={'go':w/'go-bin'};ids={}
lanes=('before','offsets_only','after') if a.offsets_only else ('before','after')
for k in lanes:
    c=getattr(a,k).resolve();ids[k]=sha(c.read_bytes());out=w/k
    run([c,'translate','--source',src,'--package','.','--tests','omit','--postprocess','none','--append-profile','go1.26.3-linux-amd64-v1-heap','--out',out])
    mod,=re.findall(r'pub mod (p_[0-9a-f]+)',(out/'src/lib.rs').read_text())
    (out/'src/bin').mkdir();(out/'src/bin/paired.rs').write_text((P/'main.rs.in').read_text().replace('MODULE',mod))
    run(['cargo','build','--release','--locked','--offline','--bin','paired'],out)
    bins[k]=w/(k+'-bin');shutil.copyfile(out/'target/release/paired',bins[k]);bins[k].chmod(0o755)
    shutil.rmtree(out/'target')
def both(x,y):return [(x,y),(y,x)]
# Exhaust every 1-/2-byte first string, perturb the final byte to distinguish
# byte-by-byte zip from Go rune offsets, and test both directions separately.
def corpus():
    yield from both(b'',b'');yield from both(b'a',b'bb')
    for i in range(256):
        x=bytes([i]);yield from both(x,bytes([i^127]))
        for j in range(256):yield from both(bytes([i,j]),bytes([i,j^128]))
    for x in ['é','界','🙂','𐀀','�','\u0800','\u07ff','\U0010ffff']:
        b=x.encode()
        for j in range(len(b)):
            for z in (0,0x41,0x80,0xc1,0xff):
                y=bytearray(b);y[j]=z;yield from both(b,bytes(y))
    for x,y in [(b'\xc3\xa9',b'\xc3A'),(b'\xc3\xa9',b'\xc3\xaa'),(b'\xed\xa0\x80',b'\xed\x90\x80'),(b'\xf4\x90\x80\x80',b'\xf4\x8f\x80\x80')]:yield from both(x,y)
f=putpairs('oracle.bin',corpus());ref=run([bins['go'],f,0])
if len(ref.splitlines())!=131846 or sha(ref)!='88525d27d897616268af8932e1fac1620ed24d5ab419e680ce1fa56577f76484':raise SystemExit('unexpected Go oracle')
for k in lanes:
    if run([bins[k],f,0])!=ref:raise SystemExit('oracle mismatch: '+k)
print('exact Go/Rust individual Hamming outputs:',len(ref.splitlines()),sha(ref),flush=True)
def make(kind,n,rev):
    pairs=[]
    for j in range(256):
        if kind=='ascii':unit=bytes((97+(j+i)%26 for i in range(13)))
        elif kind=='utf8':unit=('é界🙂'+chr(97+j%26)).encode() # never cut a valid rune
        else:unit=bytes([0xff,0x80,0xc3,0x41,0xed,0xa0,0x80,97+j%26])
        x=(unit*(n//len(unit))+b'x'*(n%len(unit)))
        y=bytearray(x)
        for ix in range(j%7,n,7):
            if kind=='utf8': # swap ASCII or valid terminal continuation, preserving encoding
                if y[ix]<128:y[ix]=65
                elif 0x80<=y[ix]<=0xbf and (ix+1==n or not 0x80<=y[ix+1]<=0xbf):y[ix]^=1
            else:y[ix]^=13
        pairs.append((bytes(y),x) if rev else (x,bytes(y)))
    return putpairs(f'{kind}-{n}-{rev}.bin',pairs)
os.sched_setaffinity(0,{a.cpu})
# Each lane occupies each position once per four-round block; the next
# block reverses the base order. Three lanes instead use all six orders.
names=list(bins)
orders=list(itertools.permutations(names)) if len(names)==3 else [seed[i:]+seed[:i] for seed in (names,names[::-1]) for i in range(len(names))]
with (w/'raw.csv').open('w',newline='') as raw,(w/'summary.csv').open('w',newline='') as summ:
    log=csv.writer(raw,lineterminator='\n');stats=csv.writer(summ,lineterminator='\n')
    log.writerow(['kind','bytes','reversed','round','position','lane','calls','elapsed_ns','checksum'])
    stats.writerow(['kind','bytes','reversed',*bins])
    for kind,n,rev in itertools.product(('ascii','utf8','invalid'),(16,128),(False,True)):
        f=make(kind,n,rev);data={k:[] for k in bins};expected=None
        for i in range(-1,a.rounds):
            for pos,k in enumerate(orders[i%len(orders)]):
                t,s=map(int,run([bins[k],f,a.calls]).split())
                if expected is None:expected=s
                if expected!=s:raise SystemExit('timed checksum mismatch')
                if i>=0:
                    data[k].append(t/a.calls);log.writerow([kind,n,rev,i,pos,k,a.calls,t,s])
        med=[round(statistics.median(data[k]),3) for k in bins];stats.writerow([kind,n,rev,*med]);raw.flush();summ.flush();print(kind,n,rev,*med,flush=True)
(w/'environment.json').write_text(json.dumps(dict(cpu=a.cpu,model=next(l.split(':',1)[1].strip() for l in pathlib.Path('/proc/cpuinfo').read_text().splitlines() if l.startswith('model name')),rounds=a.rounds,calls=a.calls,go=go,rust=rust,compiler_sha256=ids,source_manifest_sha256=sha(manifest),oracle_rows=len(ref.splitlines()),oracle_sha256=sha(ref)),indent=2)+'\n')
