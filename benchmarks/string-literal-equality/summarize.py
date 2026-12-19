#!/usr/bin/env python3
"""Recompute per-case metrics from paired processes; never a timing gate."""
import argparse,csv,json
from collections import defaultdict
from pathlib import Path
from statistics import median

EXPECTED = {
    'go-glob': ({'base', 'after', 'go'}, {'mixed','positive','long','literal','literal-miss','star','empty','empty-no','raw'}),
    'go-version': ({'base', 'after'}, {'valid','invalid','lang','lang-invalid','compare','compare-mixed'}),
}

def compute(root, name):
    lanes, cases = EXPECTED[name]
    columns = ['case','measure','calls','round','position','lane','value','checksum']
    sample = defaultdict(dict)
    with (root/name/'raw.csv').open(newline='') as stream:
        reader = csv.DictReader(stream)
        if reader.fieldnames != columns:
            raise ValueError(f'unrecognized columns of {name}')
        for row in reader:
            case, measure, lane = (row[k] for k in ('case','measure','lane'))
            count, rnd, position, value, checksum = (int(row[k]) for k in columns[2:5]+columns[6:])
            rounds = 8 if measure=='time' else 2
            if case not in cases or measure not in {'time','alloc'} or lane not in lanes:
                raise ValueError('unexpected workload, measurement kind, or lane')
            if count<=0 or rnd not in range(rounds) or position not in range(len(lanes)) or value < (1 if measure=='time' else 0):
                raise ValueError('invalid process datum')
            group=sample[case,measure,rnd]
            if lane in group:
                raise ValueError('duplicate process datum')
            group[lane]=(count,position,value,checksum)
    for key, group in sample.items():
        if set(group)!=lanes or len({v[1] for v in group.values()})!=len(lanes) or len({(v[0],v[3]) for v in group.values()})!=1:
            raise ValueError(f'bad paired processes or checksum for {key}')
    results={}
    p=lambda x:round(x,6)
    for case in sorted(cases):
        items={}
        for measure,rounds in [('time',8),('alloc',2)]:
            groups=[sample[case,measure,rnd] for rnd in range(rounds)]
            if any(set(g)!=lanes for g in groups) or len({v[0] for g in groups for v in g.values()})!=1:
                raise ValueError(f'missing case or inconsistent calls: {case}/{measure}')
            values={ln:[g[ln][2]/g[ln][0] for g in groups] for ln in sorted(lanes)}
            out={'medians':{ln:p(median(v)) for ln,v in values.items()}}
            if measure=='time':
                pairs=[a/b for a,b in zip(values['after'],values['base'])]
                out.update(paired_ratio=p(median(pairs)), faster_rounds=sum(v<1 for v in pairs), rounds=rounds)
            items[measure]=out
        results[case]=items
    return {'process_rows':sum(len(g) for g in sample.values()),'cases':results}

def main():
    pa=argparse.ArgumentParser(description=__doc__)
    pa.add_argument('--check',action='store_true')
    d=pa.parse_args()
    root=Path(__file__).resolve().parent
    out={n:compute(root,n) for n in EXPECTED}
    text=json.dumps(out,indent=2,sort_keys=True)+'\n'
    if d.check:
        if (root/'effects.json').read_text()!=text:
            raise SystemExit('saved effects do not match paired samples')
        print(f"Verified {sum(v['process_rows'] for v in out.values())} process rows in 15 cases.")
    else:print(text,end='')

if __name__=='__main__':main()
