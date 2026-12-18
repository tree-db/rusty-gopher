"""Longer rerun of short-node/duplicate controls using the unchanged built binaries."""
import argparse,hashlib,importlib.util,json,os,subprocess
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__);p.add_argument('--run',type=Path,required=True);p.add_argument('--out',type=Path,required=True);a=p.parse_args()
r=a.run.resolve();out=a.out.resolve();out.mkdir(exist_ok=False)
spec=importlib.util.spec_from_file_location('paired_processes',Path(__file__).resolve().parent.parent/'tools'/'paired_processes.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
bins={(x,y):r/('go' if x=='go' else x+'-'+y) for x in ('go','before','after') for y in ('time','alloc')}
base=json.loads((r/'environment.json').read_text());cpu=base['cpu']
if cpu not in os.sched_getaffinity(0):raise SystemExit('original CPU not available')
meta=dict(base,rounds=24,binaries={f'{x}-{y}':hashlib.sha256(path.read_bytes()).hexdigest() for (x,y),path in bins.items()})
(out/'environment.json').write_text(json.dumps(meta,indent=2)+'\n')
m.measure(out,cpu,'rendezvous',{'hot-8':(2400000,512),'hot-128':(400000,512),'dup-128':(27000,512)},24,bins,lambda args:subprocess.check_output(list(map(str,args)),text=True))
