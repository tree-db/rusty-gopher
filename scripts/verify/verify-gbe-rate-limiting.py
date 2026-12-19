#!/usr/bin/env python3
"""Run stock Go and actual Go-free debug/release Rust. Timestamps must be sampled, not byte-identical."""
import calendar,hashlib,json,os,pathlib,re,shutil,subprocess,sys,tempfile,time
P=pathlib.Path
R=P(__file__).resolve().parents[2]
ORIG=(R/'evidence/gobyexample-rate-limiting/rate-limiting.go').read_bytes()
assert hashlib.sha256(ORIG).hexdigest()=='7595f131cf5a02bee5e3ff53798a78dd73bab7c5d6c571905d5de136a837dd66'
EXE=P(sys.argv[1]).resolve(); OUT=P(sys.argv[2]).resolve();OUT.mkdir(exist_ok=True,parents=True)
HOLD=b'''package main
import (f "fmt"; t "time")
func main(){
 bucket:=make(chan t.Time,2); for range 1 {bucket<-t.Now()}; go func(){for stamp:=range t.Tick(50*t.Millisecond){bucket<-stamp}}()
 jobs:=make(chan int,6);for id:=1;id<=4;id++{jobs<-id};close(jobs)
 for id:=range jobs {<-bucket;f.Println("second",id,t.Now())}
}
'''
BUFFER=b'''package main
import ("fmt"; "time")
func main(){
 jobs:=make(chan int,3);for i:=1;i<=2;i++{jobs<-i};close(jobs)
 tokens:=make(chan time.Time,2);for range 2 {tokens<-time.Now()};for v:=range jobs {<-tokens;fmt.Println("ready",v,time.Now())}
}
'''
MOD='module example.invalid/ratelimit\n\ngo 1.26\n'
ROW=re.compile(rb'([^\s]+) (\d+) (\d{4}-\d\d-\d\d \d\d:\d\d:\d\d)(?:\.(\d{1,9}))? \+0000 UTC m=\+(\d+)\.(\d{9})')
run=lambda args,**k: subprocess.run([str(v) for v in args],check=True,**k)
def valid(stdout,before,after,label,nums,mins):
 rows=stdout.splitlines();assert len(rows)==len(nums) and stdout.endswith(b'\n');stamps=[];walls=[]
 for i,row in enumerate(rows):
  m=ROW.fullmatch(row);assert m and m[1]==label and int(m[2])==nums[i],row
  wall=calendar.timegm(time.strptime(m[3].decode(),'%Y-%m-%d %H:%M:%S'))*10**9+int((m[4] or b'0').ljust(9,b'0')); mono=int(m[5])*10**9+int(m[6]);assert before<=wall<=after,(wall,before,after);assert mono>=int(mins[i]*1e6)-2_000_000,(mono,mins[i]);stamps.append(mono);walls.append(wall)
 assert stamps==sorted(stamps)
 drift=max(abs((walls[i]-walls[0])-(stamps[i]-stamps[0])) for i in range(len(nums)))
 return stamps,drift
results={}
for name,src,label,nums,mins in [('original',ORIG,b'request',[1,2,3,4,5]*2,[200,400,600,800,1000,1000,1000,1000,1200,1400]),('burst-first',HOLD,b'second',[1,2,3,4],[0,50,100,150]),('prefilled-only',BUFFER,b'ready',[1,2],[0,0])]:
 d=OUT/name;d.mkdir();g=d/'go';g.mkdir();(g/'main.go').write_bytes(src);(g/'go.mod').write_text(MOD);dest=d/'rust';ref=d/'go-bin';run(['go','build','-buildvcs=false','-o',ref,'.'],cwd=g);run([EXE,'translate','--source',g,'--out',dest,'--package','.','--tests','omit','--postprocess','none']);pins=json.loads((dest/'go2rust-rate-limit.json').read_text())['go_source_sha256']
 goroot=P(run(['go','env','GOROOT'],capture_output=True,text=True).stdout.strip());assert set(pins)=={'runtime/time_linux_amd64.s','time/time.go'}
 for path,sha in pins.items():assert hashlib.sha256((goroot/'src'/path).read_bytes()).hexdigest()==sha
 native=[]
 for profile in ['debug','release']:
  target=d/'target';env={**os.environ,'CARGO_TARGET_DIR':str(target)};flags=['--release'] if profile=='release' else []; manifest=['--manifest-path',dest/'Cargo.toml'];run(['cargo','build','--offline','-q',*manifest,*flags],env=env);native.append(target/profile/'go2rust-output')
  if name=='original':
   p=run(['cargo','test','--offline','-q',*manifest,*flags,'rate_time_tests::a_preemption_gap_belongs_only_to_the_later_monotonic_read'],env=env,capture_output=True)
   assert b'1 passed' in p.stdout,p.stdout
 result={};assert shutil.which('go',path='/nonexistent') is None
 for who,exe in zip(['go','rust_debug','rust_release'],[ref,*native]):
  a=time.time_ns();ts=time.monotonic_ns();p=run([exe],cwd=d,env={'PATH':'/nonexistent','TZ':'UTC'},capture_output=True,timeout=10);elapsed=time.monotonic_ns()-ts;b=time.time_ns();assert not p.stderr
  st,drift=valid(p.stdout,a,b,label,nums,mins)
  if name=='original':assert st[8]-st[4]>=198_000_000 and st[9]-st[4]>=398_000_000,('no paced refill',st)
  # Observational only: a genuine scheduler pause legitimately breaks either bound.
  result[who]={'elapsed_ns':elapsed,'monotonic_ms':[round(x/1e6,3) for x in st],
      'idle_smoke_clock_drift_under_5ms':drift<5_000_000,
      'idle_smoke_burst_span_under_100ms':st[7]-st[4]<100_000_000 if name=='original' else None}
 results[name]=result
# Reject changed effects/deadlock/nonpositive timers/reading token values instead of discarding.
for name,a,b,src in [('visible-token',b'<-tokens;fmt.Println',b'stamp:=<-tokens;_ = stamp;fmt.Println',BUFFER),('insufficient',b'for range 2',b'for range 1',BUFFER),('not-refill',b'bucket<-stamp',b'_ = stamp',HOLD),('overfill',b'make(chan time.Time,2)',b'make(chan time.Time,1)',BUFFER),('modified-output',b'fmt.Println("ready",v,time.Now())',b'fmt.Println("ready",v+1,time.Now())',BUFFER),('zero-period',b'50*t.Millisecond',b'0*t.Millisecond',HOLD)]:
 assert src.count(a)==1;d=OUT/name;d.mkdir();(d/'main.go').write_bytes(src.replace(a,b));(d/'go.mod').write_text(MOD);dest=d/'rust'
 run(['go','build','-buildvcs=false','-o',d/'go-valid','.'],cwd=d)
 p=subprocess.run([str(EXE),'translate','--source',str(d),'--package','.','--tests','omit','--out',str(dest),'--postprocess','none'],capture_output=True)
 assert p.returncode==2 and not os.path.lexists(dest),(name,p.returncode,p.stderr)
 diag=json.loads(p.stderr.strip());assert diag['code']=='unsupported',(name,diag)
 results[name]={'valid_go':True,'translator_exit':p.returncode,'no_output_path':True,'diagnostic':diag['detail']}
(OUT/'results.json').write_text(json.dumps(results,indent=2)+'\n');print(json.dumps(results))
