#!/usr/bin/env python3
"""Negative-check a COPY of a real complete extracted sweep; never modify input."""
import argparse
import csv
import itertools
from pathlib import Path
import shutil
import stat
import sys
import tempfile
sys.path.insert(0,str(Path(__file__).resolve().parent))
import sweep

def check_pgx_receipt_format(repo, plan, out):
    # Keep the source, driver digests and provenance real, but substitute a
    # different internally valid benchmark grid, including its effect ledger.
    for name, spec in sweep.load(plan)['cases'].items():
        if spec['format']!='pgx-append':
            continue
        d=out/'receipts'/name
        raw,summary,ledger=d/'raw.csv',d/'summary.csv',out/'effects.json'
        original={f:f.read_bytes() for f in (raw,summary,ledger)}
        try:
            meta=sweep.load(d/'environment.json')
            dims=('kind','bytes','reversed'); lanes=('go','before','after')
            orders=list(itertools.permutations(lanes))
            with raw.open('w',newline='') as rf, summary.open('w',newline='') as sf:
                rows,medians=csv.writer(rf),csv.writer(sf)
                rows.writerow([*dims,'round','position','lane','calls','elapsed_ns','checksum'])
                medians.writerow([*dims,*lanes])
                cases=itertools.product(('ascii','utf8','invalid'),('16','128'),('False','True'))
                for case in cases:
                    for rnd in range(meta['rounds']):
                        for pos,lane in enumerate(orders[rnd%len(orders)]):
                            rows.writerow([*case,rnd,pos,lane,meta['calls'],11*meta['calls'],622])
                    medians.writerow([*case,11,11,11])
            effects=[]
            conditions,samples=sweep.paired.audit(d,effects=effects)
            report=sweep.load(ledger)
            report[name]={'conditions':conditions,'samples':samples,'effects':effects}
            sweep.store(ledger,report)
            try:
                sweep.verified(repo,plan,out)
            except ValueError as e:
                if str(e)!=name+': pgx-append receipt dimensions/units':
                    raise
            else:
                raise AssertionError('pgx-append accepted valid string-range receipts')
        finally:
            for f,contents in original.items():
                f.write_bytes(contents)


def check(repo, plan, archive):
    sweep.verified(repo,plan,archive)
    with tempfile.TemporaryDirectory(prefix='sweep-negative-') as t:
        root=Path(t); out=root/'copy';out.mkdir()
        shutil.copytree(archive/'receipts',out/'receipts')
        for n in ('effects.json','provenance.json'): shutil.copyfile(archive/n,out/n)
        def rejects(f):
            try:f()
            except (ValueError,OSError):return
            raise AssertionError('modified archive passed')
        def verify():return sweep.verified(repo,plan,out)
        verify()
        d=sorted((out/'receipts').iterdir())[0];save=root/'outside';d.rename(save);d.symlink_to(save,target_is_directory=True)
        rejects(verify);d.unlink();save.rename(d)
        (d/'before/target').symlink_to(root/'absent');rejects(verify);(d/'before/target').unlink()
        rootlink=root/'new-out';rootlink.symlink_to(root/'missing');rejects(lambda:sweep.plain_path(rootlink,new=True))
        src=d/('go' if (d/'go').is_dir() else 'source')
        extra=src/'unrecorded.go';extra.write_text('package extra\n');rejects(verify);extra.unlink()
        for f in (next(src.glob('cmd/*/main.go')),d/'before/src/bin/paired.rs',d/'after/src/bin/paired.rs',out/'effects.json',out/'provenance.json'):
            contents=f.read_bytes()
            f.chmod(stat.S_IMODE(f.stat().st_mode) | stat.S_IWUSR)
            if f.name=='effects.json': sweep.store(f,{})
            elif f.name=='provenance.json':
                p=sweep.load(f);p['sources']['before']['witness']='invalid';sweep.store(f,p)
            else:f.write_bytes(contents+b'\n// unrelated benchmark work\n')
            rejects(verify);f.write_bytes(contents)
        check_pgx_receipt_format(repo,plan,out)
        verify()
    print('Real-archive source, drivers, symlinks, provenance, effects and workload-format negatives rejected; original unchanged.')

if __name__=='__main__':
    ap=argparse.ArgumentParser(description=__doc__)
    for k in ('repo','plan','out'):ap.add_argument('--'+k,required=True,type=Path)
    a=ap.parse_args();check(a.repo,a.plan,a.out)
