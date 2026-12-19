#!/usr/bin/env python3
"""Negative-check a COPY of a real complete extracted sweep; never modify input."""
import argparse
from pathlib import Path
import shutil
import sys
import tempfile
sys.path.insert(0,str(Path(__file__).resolve().parent))
import sweep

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
            if f.name=='effects.json': sweep.store(f,{})
            elif f.name=='provenance.json':
                p=sweep.load(f);p['sources']['before']['witness']='invalid';sweep.store(f,p)
            else:f.write_bytes(contents+b'\n// unrelated benchmark work\n')
            rejects(verify);f.write_bytes(contents)
        verify()
    print('Real-archive source, drivers, symlinks, provenance, effects negatives rejected; original unchanged.')

if __name__=='__main__':
    ap=argparse.ArgumentParser(description=__doc__)
    for k in ('repo','plan','out'):ap.add_argument('--'+k,required=True,type=Path)
    a=ap.parse_args();check(a.repo,a.plan,a.out)
