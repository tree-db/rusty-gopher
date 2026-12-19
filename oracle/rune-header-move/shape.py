#!/usr/bin/env python3
"""For actual native output packages, require the measured one-line change and no drift."""
import argparse
from pathlib import Path

BODY="src/ported/unicode/utf16/utf16.rs"
CLONE=b"g_buf = ((g_buf).clone()).append_borrowed_values(&[g_ar], 4, false);"
MOVE=b"g_buf = g_buf.append_borrowed_values(&[g_ar], 4, false);"

def need(ok,message):
    if not ok: raise SystemExit(message)

def snapshot(root):
    need(root.is_dir() and not root.is_symlink(),f"not a fresh crate: {root}")
    result={}
    for p in sorted(root.rglob("*")):
        n=p.relative_to(root).as_posix()
        need(not p.is_symlink() and (p.is_dir() or p.is_file()),f"not a normal member {p}")
        if p.is_file() and not n.startswith("target/"):
            result[n]=p.read_bytes()
    return result

if __name__=="__main__":
    args=argparse.ArgumentParser(description=__doc__)
    for package in ("utf16","anchor","colsimd","bare","fixture"):
        for endpoint in ("before","after"):
            args.add_argument(f"--{package}-{endpoint}",type=Path,required=True)
    x=args.parse_args()
    a,b=map(snapshot,(x.utf16_before,x.utf16_after))
    need(a.keys()==b.keys(), "stock UTF16 file-set drift")
    need({k for k in a if a[k]!=b[k]}=={BODY},"unexpected stock UTF16 changed file set")
    need(a[BODY].count(CLONE)==1 and b[BODY]==a[BODY].replace(CLONE,MOVE,1),"stock UTF16 changed beyond the exact scratch line")
    need(snapshot(x.anchor_before)==snapshot(x.anchor_after),"anchor-name should be fully unchanged")
    need(snapshot(x.colsimd_before)==snapshot(x.colsimd_after),"colsimd purego should be fully unchanged")
    bare_before,bare_after=map(snapshot,(x.bare_before,x.bare_after))
    need(bare_before==bare_after,"bare stock hex crate should be fully unchanged")
    runtime=bare_before.get("src/go_slice.rs", b"")
    need(b"fn append_values(mut self,values:Vec<T>" in runtime and
         b"fn append_borrowed_values(" not in runtime and b"fn grow_borrowed_values(" not in runtime,
         "the bare control is not a Vec-only append runtime")
    fixture_before,fixture_after=map(snapshot,(x.fixture_before,x.fixture_after))
    body="src/ported/ops.rs"
    need(fixture_before.keys()==fixture_after.keys(),"fixture file set drift")
    need({k for k in fixture_before if fixture_before[k]!=fixture_after[k]}=={body},
         "expected only the same-binding fixture assignment body to change")
    old_fixture=fixture_before[body]
    mark=b"g_dst = ((g_dst).clone()).append_borrowed_values(&[g_v], 4, false);"
    moved=b"g_dst = g_dst.append_borrowed_values(&[g_v], 4, false);"
    need(old_fixture.count(mark)==2 and old_fixture.replace(mark,moved)==fixture_after[body],
         "expected two same-local moves and no change to different-target, self-read or call RHS")
    print("stock Decode matches measured scratch; two fixture moves; all remaining stock/anchor/colsimd/hex and fixture files byte-identical")
