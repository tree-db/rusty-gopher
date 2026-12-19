#!/usr/bin/env python3
"""Check matched cells, checksums, round order, batch units and medians."""
import collections,csv,itertools,json,statistics,sys
from pathlib import Path
if not __debug__:
    raise SystemExit("paired verifier requires active assertions")
p=Path(sys.argv[1]); g=collections.defaultdict(dict)
for row in csv.DictReader((p/'raw.csv').open()):
    key=(row['mode'],*(int(row[k]) for k in ('width','batch','capacity','round')))
    assert row['lane'] not in g[key]
    g[key][row['lane']]=row
assert len(g)==12*(18+3)
summary={(r['mode'],*(int(r[k]) for k in ('width','batch','capacity'))):r for r in csv.DictReader((p/'summary.csv').open())}
assert len(summary)==24
rows=[]
for c in sorted({k[1:4] for k in g}):
    width,batch,capacity=c
    assert width in (2,4,8) and batch in (1,16) and capacity in (0,width*batch)
    assert len([key for key in g if key[1:4]==c])==21
    def vector(mode,k):
        rounds=18 if mode=='time' else 3
        return [float(g[(mode,*c,r)][k]['total'])/int(g[(mode,*c,r)][k]['ops']) for r in range(rounds)]
    lanes=('go','before','after')
    for mode,n in [('time',18),('alloc',3)]:
        orders=collections.Counter()
        for r in range(n):
            block=g[(mode,*c,r)]
            assert set(block)==set(lanes) and len({block[k]['checksum'] for k in lanes})==1
            assert set(x['position'] for x in block.values())=={'0','1','2'}
            expected=max(1000,300000//batch) if mode=='time' else 10000
            assert {int(x['ops']) for x in block.values()}=={expected}
            orders[tuple(sorted(block,key=lambda k:int(block[k]['position'])))]+=1
        if mode=='time':
            assert orders==collections.Counter({o:3 for o in itertools.permutations(lanes)}),orders
        for lane in lanes:
            assert round(statistics.median(vector(mode,lane)),3)==float(summary[(mode,*c)][lane])
    paired=[a/b for a,b in zip(vector('time','before'),vector('time','after'),strict=True)]
    go_gaps=[a/b for a,b in zip(vector('time','after'),vector('time','go'),strict=True)]
    alloc=[statistics.median(vector('alloc',lane)) for lane in lanes]
    times=[statistics.median(vector('time',k)) for k in lanes]
    rows.append(dict(width=width,batch=batch,spare=capacity,ns_per_batch=times,
                     alloc_per_batch=alloc,paired_old_over_new=statistics.median(paired),
                     paired_old_over_new_min=min(paired),paired_old_over_new_max=max(paired),
                     rounds_new_faster=sum(x>1 for x in paired),go_gap_paired_median=statistics.median(go_gaps)))
report={'lanes':lanes,'rounds':18,'alloc_rounds':3,'pair_blocks':len(g),'raw_records':len(g)*3,
        'protocol':'Same Go1.26.3 and Rust1.93.1 pins and original harness except Go executable build without -trimpath. Median ns/batch, not per append.',
        'alloc_semantics':'Go runtime ReadMemStats Mallocs delta; Rust allocation/zeroed/reallocation request counts, not number of bytes copied.',
        'rows':rows}
print(json.dumps(report,indent=2))
