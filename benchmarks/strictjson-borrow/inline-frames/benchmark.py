"""Paired strictjson check using two exact generated crates from the actual compiler."""
import csv,os,pathlib,random,shutil,statistics,subprocess,sys
e,w=map(pathlib.Path,sys.argv[1:])
def cmd(a,cwd=None):
    return subprocess.check_output(list(map(str,a)),cwd=cwd,stderr=subprocess.PIPE,text=True).strip()
paths={}
for lane in ('base','after'):
    target=w/lane
    (target/'src/bin').mkdir(exist_ok=True)
    shutil.copyfile(e/'driver.rs.in', target/'src/bin/probe.rs')
    with (target/'Cargo.toml').open('a') as f:
        f.write('\n[features]\ncount-alloc = []\n')
    for flag in ([],['--features','count-alloc']):
        suffix='alloc' if flag else 'time'
        try:cmd(['cargo','build','--release','--offline','--locked','--quiet','--bin','probe',*flag],target)
        except subprocess.CalledProcessError as err:print(err.stderr);raise
        b=w/(lane+'-'+suffix);shutil.copyfile(target/'target/release/probe',b);b.chmod(0o755)
        paths[lane,suffix]=b
go = w/'original/cmd/frameprobe'
go.mkdir(parents=True)
shutil.copyfile(e/'driver.go.in',go/'main.go')
try:cmd(['go','build','-p=1','-o',w/'go-native','./cmd/frameprobe'],w/'original')
except subprocess.CalledProcessError as err:print(err.stderr);raise
paths['go','alloc']=paths['go','time']=w/'go-native'
def nested(d): return b'{"a":['*(d//2)+b'['*(d%2)+b'0'+b']'*(d%2)+b']}'*(d//2)
cases=[
 ('lit',b'true',True,100000),('string',b'"hi"',True,100000),('tiny-object',b'{"x":"y","n":1}',True,100000),
 ('tiny-array',b'[[-1,1e9],false,null,{}]',True,90000),('wide',b'['+b','.join([b'{"k":"r","n":17}']*96)+b']',True,3500),
 ('escaped',b'["a\\tb","\\uD83D\\uDE00"]',True,65000),
 ('small-error',b'{"x":]',False,85000),('early-syntax',b'!'+b'X'*4096,False,85000),
 ('invalid-utf8',b'"\xff"',False,100000),('depth15',nested(15),True,24000),('depth16',nested(16),True,24000),
 ('depth17',nested(17),True,24000),('depth40',nested(40),True,12000),('depth10000',nested(10000),True,80),
 ('depth10001',nested(10001),False,80),('missing-close',nested(40)[:-1],False,12000)]
(e/'inputs').mkdir(exist_ok=True)
for case,data,ok,n in cases:(e/'inputs'/case).write_bytes(data)
os.sched_setaffinity(0,{min(os.sched_getaffinity(0))});os.environ['GOMAXPROCS']='1'
lanes=['go','base','after']; rows=[]; rng=random.Random(514822)
for case,b,ok,iters in cases:
    src=e/'inputs'/case; matches=set(); samples={lane:[] for lane in lanes}; counts={lane:[] for lane in lanes}
    order=lanes[:];rng.shuffle(order)
    for measure,rr in [('time',8),('alloc',2)]:
        calls=iters if measure=='time' else min(4096,iters)
        for i in range(-1,rr):
            current=order[i%3:]+order[:i%3]
            if i//3%2:current=current[::-1]
            for j,lane in enumerate(current):
                value,check=map(int,cmd([paths[lane,measure],src,calls,measure]).split())
                assert check==(2 if ok else 1)*calls,(case,lane,check)
                if i>=0:
                    rows.append([case,measure,calls,i,j,lane,value,check])
                    (samples if measure=='time' else counts)[lane].append(value/calls)
    print(case,*[f'{l}={statistics.median(samples[l]):.1f}ns/{statistics.median(counts[l]):.2f}a/median-ratio-{statistics.median(x/y for x,y in zip(samples[l],samples["base"])):.3f}' for l in lanes],flush=True)
with (e/'raw.csv').open('w') as f:
    c=csv.writer(f,lineterminator='\n');c.writerow(['case','measure','calls','round','position','lane','value','checksum']);c.writerows(rows)
