import csv,itertools,os,statistics,subprocess,sys
from pathlib import Path
p,d=map(Path,sys.argv[1:]); env={**os.environ,"GOMAXPROCS":"1"}
lanes={"Go":d/"go","Rust #343":d/"after-time","Rust word prototype":p/"wordscan-time"}
cases={"long-late":(100000,1),"long-absent":(100000,0),"long-overlap":(100000,0),"long":(250000,.75),"mixed":(1000000,.75)}
def run(lane,case,n,expected):
    out=subprocess.check_output(["taskset","-c","8",str(lanes[lane]),case,str(n),"time"],env=env,text=True)
    ns,chk=map(int,out.split()); assert chk==expected,(lane,case,chk,expected)
    return ns,chk
with (p/"wordscan-paired.csv").open("w") as fd:
    w=csv.writer(fd, lineterminator="\n"); w.writerow(["case","rep","order","lane","calls","wall_ns","checksum"])
    for case,(n,m) in cases.items():
        for lane in lanes: run(lane,case,4000,int(4000*m))
        for r,order in enumerate(list(itertools.permutations(lanes))*2,1):
            for i,lane in enumerate(order):
                wall,chk=run(lane,case,n,int(n*m)); w.writerow([case,r,i+1,lane,n,wall,chk])
        fd.flush()
        print(case,"complete",flush=True)
with (p/"wordscan-paired.csv").open() as fd: rows=list(csv.DictReader(fd))
print("case,Go ns,#343 ns,prototype ns,old/new paired median,prototype wins")
for case in cases:
    vals=[{q["rep"]:int(q["wall_ns"])/int(q["calls"]) for q in rows if q["case"]==case and q["lane"]==lane} for lane in lanes]
    _,before,after=vals
    print(case,*[round(statistics.median(v.values()),3) for v in vals],round(statistics.median(before[k]/after[k] for k in before),3),sum(before[k]>after[k] for k in before),sep=",")
