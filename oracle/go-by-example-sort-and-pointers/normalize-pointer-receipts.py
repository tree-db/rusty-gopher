import hashlib,json,re,runpy,shutil,sys
from pathlib import Path
src,dst,validator=map(Path,sys.argv[1:])
shape=runpy.run_path(str(validator))['shape']
summary=json.loads((src/'summary.json').read_text())
raw={}
for f in sorted(src.rglob('*')):
    q=f.relative_to(src)
    if not f.is_file() or f.is_symlink() or any(x in q.parts for x in ('go','native-tools')):
        continue
    d=dst/q
    d.parent.mkdir(parents=True,exist_ok=True)
    if f.suffix=='.stdout':
        text=f.read_bytes()
        control=q.parts[0]=='identity-control'
        shape(text,control)
        names={}
        def replace(m):
            return names.setdefault(m[0],f'<slot-{len(names)+1}>'.encode())
        stable=re.sub(rb'0x[1-9a-f][0-9a-f]*',replace,text)
        assert stable!=text and len(names)==(2 if control else 1)
        raw[q.as_posix()]=dict(raw_stdout_sha256=hashlib.sha256(text).hexdigest(),
                              normalized_sha256=hashlib.sha256(stable).hexdigest(),unique_live_slots=len(names))
        d.write_bytes(stable)
    else:
        shutil.copyfile(f,d)
assert len(raw)==20
(dst/'raw-stdout-hashes.json').write_text(json.dumps(raw,indent=2,sort_keys=True)+'\n')
for n in ('pointers','identity-control'):
    q=sorted((dst/n).glob('*.stdout'))
    assert len(q)==10 and len({p.read_bytes() for p in q})==1
assert sum('both native Rust' in r['status'] for r in summary['results'])==2
print('Verified raw address relations before normalization; 20 raw hashes, 20 stable normalized captures.')
