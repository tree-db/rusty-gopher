from pathlib import Path
import itertools,os,random,statistics,sys,subprocess
p=Path(sys.argv[1])
binaries=Path(sys.argv[2])
allowed=sorted(os.sched_getaffinity(0))
cpu=int(os.environ.get('VARINT_BENCH_CPU',allowed[0]))
assert cpu in allowed
os.sched_setaffinity(0,{cpu})
(p/'cpu.txt').write_text(str(cpu)+'\n')
with (p/'paired-actual.tsv').open('w') as f:
 print('shape\tround\tposition\tlane\tcalls\tns\tchecksum',file=f)
 for k in 'one two five nine short nonminimal overflow offset stream1 stream5'.split():
  obs={a:[] for a in ('go','before','after')}; sums=set(); n=700000 if k.startswith('stream') else 1600000
  orders=list(itertools.permutations(obs)); rng=random.Random('varint-actual:'+k)
  for rnd in range(-1,18):
   if rnd>=0 and rnd%6==0:rng.shuffle(orders)
   for pos,lane in enumerate(orders[rnd%6]):
    t,cs=map(int,subprocess.check_output([binaries/('actual-'+lane),k,str(n)],text=True,env=dict(os.environ,GOMAXPROCS='1')).split())
    sums.add(cs)
    if rnd>=0:
     print(k,rnd,pos,lane,n,t,cs,sep='\t',file=f)
     obs[lane].append(t/n)
  assert len(sums)==1,k
  q=[a/b for a,b in zip(obs['after'],obs['before'])]
  print(k,*[round(statistics.median(v),2) for v in obs.values()],round(statistics.median(q),3),sum(x<1 for x in q),flush=True)
