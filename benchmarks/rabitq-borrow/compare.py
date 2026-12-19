"""Actual current-base compiler output vs exact-base old output and native Go."""
import argparse, csv, hashlib, itertools, os, pathlib, statistics, subprocess
cli = argparse.ArgumentParser(description=__doc__)
for name in ("go", "old", "new", "out"):
    cli.add_argument("--" + name, type=pathlib.Path, required=True)
cli.add_argument("--cpu", type=int, required=True)
cli.add_argument("--sampler", type=pathlib.Path)
args = cli.parse_args()
src = {label: binary.resolve(strict=True) for label, binary in [
    ("go-noinline", args.go), ("rust-current", args.old), ("rust-candidate", args.new)]}
sampler = args.sampler.resolve(strict=True) if args.sampler else None
out = args.out
out.mkdir(parents=True, exist_ok=False)
env=dict(os.environ)
env.pop('LD_PRELOAD',None)
env.update(GOMAXPROCS='1',LC_ALL='C',GODEBUG='')
def call(arm,case,n,sample=False):
    e=dict(env)
    if sample: e['LD_PRELOAD']=str(sampler)
    r=subprocess.run(['taskset','-c',str(args.cpu),str(src[arm]),case,str(n),'time'],env=e,check=True,text=True,capture_output=True)
    b=r.stdout.strip().split()
    if len(b)!=13 or b[:2]!=[case,str(n)] or r.stderr and not sample:
        raise SystemExit(f'bad {arm} {case} evidence {r.stdout!r} {r.stderr!r}')
    return b,r
def raw(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()
orders=list(itertools.permutations(src))
cases={'score128':40000,'score1536':3500,'chain16':20000}
with (out/'variants.sha256').open('x') as f:
    for lane,b in src.items(): f.write(f'{raw(b)}  {lane}\n')
with (out/'triples.csv').open('x',newline='') as f,(out/'summary.csv').open('x',newline='') as q:
    w=csv.writer(f, lineterminator="\n"); y=csv.writer(q, lineterminator="\n")
    w.writerow(['case','iterations','round','order','variant','code_dimension','code_count','one_score_bits','sum_bits',
                'qdp_inv_bits','weight_sum_bits','code_hex','query_bits_hex','ns','alloc_events','alloc_bytes'])
    y.writerow(['case','rounds','go_median_ns','old_rust_median_ns','actual_median_ns','median_paired_actual_old','actual_faster_rounds'])
    for case,n in cases.items():
        want=call('go-noinline',case,n)[0][:10]
        observations={arm:[] for arm in src}
        for arm in src:
            warm,_=call(arm,case,n)
            if warm[:10]!=want:
                raise SystemExit(f'warm-up output mismatch: {arm} {case}')
        for round in range(18):
            for slot,arm in enumerate(orders[round%len(orders)]):
                b,_=call(arm,case,n)
                if b[:10]!=want:
                    raise SystemExit(f'timed output mismatch: {arm} {case} round {round}')
                w.writerow([*b[:2],round,slot,arm,*b[2:]])
                observations[arm].append(int(b[10])/n)
            f.flush()
        ratios=[b/a for a,b in zip(observations['rust-current'],observations['rust-candidate'])]
        vals=[
          case,18,*(f"{statistics.median(observations[x]):.3f}" for x in src),f'{statistics.median(ratios):.6f}',sum(x<1 for x in ratios)]
        y.writerow(vals);q.flush()
        print(*vals,flush=True)
        if case=='score128' and sampler is not None:
            sn=max(n,int(1.4e9/statistics.median(observations['rust-candidate'])))
            b,r=call('rust-candidate',case,sn,sample=True)
            go,_=call('go-noinline',case,sn)
            if b[:10]!=go[:10]:
                raise SystemExit(f'sampled score output mismatch: {case}')
            if not r.stderr.startswith('method ') or len(r.stderr.splitlines())<=1:
                raise SystemExit(f'missing sampled CPU evidence: {case}')
            (out/'score128.actual.pcs').write_text(r.stderr)
            (out/'score128.actual-profile-witness').write_text('actual '+r.stdout+'go '+' '.join(go)+'\n')
