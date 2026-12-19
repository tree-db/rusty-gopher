import csv,pathlib,random,os,statistics,shutil,subprocess,sys
p,w=map(pathlib.Path,sys.argv[1:])
def call(a,cwd=None):
    return subprocess.check_output(list(map(str,a)),cwd=cwd,text=True).strip()
paths={}
for lane in ('base','after'):
    target=w/lane
    (target/'src/bin').mkdir()
    shutil.copyfile(p/'driver.rs.in',target/'src/bin/paired.rs')
    with (target/'Cargo.toml').open('a') as f:f.write('\n[features]\ncount-alloc = []\n')
    for mode in ('time','alloc'):
        flags=['--features','count-alloc'] if mode=='alloc' else []
        call(['cargo','build','--offline','--locked','--quiet','--release','--bin','paired',*flags],target)
        exe=w/(lane+'-'+mode);shutil.copyfile(target/'target/release/paired',exe);exe.chmod(0o755);paths[lane,mode]=exe
original=w/'upstream/go-glob-51a8f68'; cmd=original/'cmd/glob-bench';cmd.mkdir(parents=True);shutil.copyfile(p/'driver.go.in',cmd/'main.go')
call(['go','build','-p=1','-o',w/'go-native','./cmd/glob-bench'],original)
paths['go','time']=paths['go','alloc']=w/'go-native'
rng=random.Random(37483); lanes=['base','after','go']; rows=[]
os.sched_setaffinity(0,{min(os.sched_getaffinity(0))});os.environ['GOMAXPROCS']='1'
for case,n in [('mixed',90000),('positive',90000),('long',10000),('literal',250000),('literal-miss',250000),('star',500000),('empty',500000),('empty-no',500000),('raw',100000)]:
    t={k:[] for k in lanes};a={k:[] for k in lanes};order=lanes.copy();rng.shuffle(order)
    for mode,count,rounds in [('time',n,8),('alloc',512,2)]:
        out=set()
        for rnd in range(-1,rounds):
            names=order[rnd%3:]+order[:rnd%3]
            if rnd//3%2:names=names[::-1]
            for j,lane in enumerate(names):
                val,check=map(int,call([paths[lane,mode],case,count,mode]).split());out.add(check)
                if rnd>=0:
                    (t if mode=='time' else a)[lane].append(val/count)
                    rows.append([case,mode,count,rnd,j,lane,val,check])
        assert len(out)==1,(case,mode,out)
    print(case,*[(k,round(statistics.median(t[k]),2),round(statistics.median(a[k]),2),round(statistics.median(x/y for x,y in zip(t[k],t['base'])),3),sum(x<y for x,y in zip(t[k],t['base']))) for k in lanes],flush=True)
with (p/'raw.csv').open('w') as f:
    c=csv.writer(f,lineterminator='\n');c.writerow(['case','measure','calls','round','position','lane','value','checksum']);c.writerows(rows)
