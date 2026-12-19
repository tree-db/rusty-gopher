import csv,os,pathlib,random,re,shutil,statistics,subprocess,sys
p,w=map(pathlib.Path,sys.argv[1:])
def cmd(a,cwd=None):
    return subprocess.check_output(list(map(str,a)),cwd=cwd,text=True).strip()
paths={}
for lane in ('base','after'):
    target=w/lane
    (target/'src/bin').mkdir()
    shutil.copyfile(p/'driver.rs.in', target/'src/bin/compare.rs')
    with (target/'Cargo.toml').open('a') as f:f.write('\n[features]\ncount-alloc = []\n')
    for k,args in [('time',[]),('alloc',['--features','count-alloc'])]:
        cmd(['cargo','build','--offline','--locked','--quiet','--release','--bin','compare',*args],target)
        b=w/(lane+'-'+k); shutil.copyfile(target/'target/release/compare',b);b.chmod(0o755);paths[lane,k]=b
src=w/'upstream/levenshtein-v102'; go=src/'cmd/probe';go.mkdir(parents=True)
shutil.copyfile(p/'driver.go.in',go/'main.go')
cmd(['go','build','-p=1','-o',w/'go-native','./cmd/probe'],src)
paths['go','time']=paths['go','alloc']=w/'go-native'
lanes=['base','after','go']; rows=[]
configs=[('tiny',4,4,110000),('32',32,32,6500),('128',128,128,500),('256',256,256,140),('skew',12,1024,700),('skew-swap',1024,12,700),('raw',128,128,500),('unicode',90,110,800),('equal',128,128,2000000),('empty',0,128,350000)]
rng=random.Random(7793)
for case,a,b,calls in configs:
    lines=[]
    for j in range(96):
        x=bytes(97+(j*5+i*7)%26 for i in range(a))
        y=bytes(65 if (i+j)%7==0 else 97+(j*5+i*7)%26 for i in range(b))
        if case=='equal':y=x
        if case=='raw':
            x=bytes(255 if (i+j)%3==0 else v for i,v in enumerate(x))
            y=bytes(128 if (i+j)%4==0 else v for i,v in enumerate(y))
        if case=='unicode':
            x=''.join(['Ω','好','A','😁'][(v+j)%4] for v in x).encode()
            y=''.join(['Ω','好','A','😁'][(v+j)%4] for v in y).encode()
        lines.append(x.hex()+' '+y.hex())
    f=p/(case+'.hex');f.write_text('\n'.join(lines)+'\n')
    if len(rows)==0:
        os.sched_setaffinity(0,{min(os.sched_getaffinity(0))});os.environ['GOMAXPROCS']='1'
    times={k:[] for k in lanes};allocs={k:[] for k in lanes};order=lanes[:];rng.shuffle(order)
    for measure, rounds, n in [('time',8,calls),('alloc',2,min(calls,512))]:
        seen=set()
        for j in range(-1,rounds):
            order1=order[j%3:]+order[:j%3]
            if j//3%2:order1=order1[::-1]
            for k,lane in enumerate(order1):
                value,checksum=map(int,cmd([paths[lane,measure],f,n,measure]).split());seen.add(checksum)
                if j>=0:
                    rows.append([case,measure,n,j,k,lane,value,checksum]);(times if measure=='time' else allocs)[lane].append(value/n)
        assert len(seen)==1,(case,measure,seen)
    print(case,*[f'{l}={statistics.median(times[l]):.1f}ns/{statistics.median(allocs[l]):.2f}a/{statistics.median(a/b for a,b in zip(times[l],times["base"])):.3f}' for l in lanes],flush=True)
with (p/'raw.csv').open('w') as f:
    a=csv.writer(f,lineterminator='\n');a.writerow(['case','measure','calls','round','position','lane','value','checksum']);a.writerows(rows)
