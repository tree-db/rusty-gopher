#!/usr/bin/env python3
"""A corrected hand-only amendment, preserving the independent historical failure."""
import argparse, copy, hashlib, json, os, runpy, sys
from pathlib import Path

OLD_PACKET = "00ce7c43cc36fe616002efa7cc26deb04c45bdb31d66f381c36beea3504d2826"
OLD_RUNNER = "27ead8c4b4cd60d0ec640f61e16e5f23243804fdd9890fb3154186e476953dd7"
AMENDMENT = "b3ed7d1f2d16ef5148c9defb34cb185f0365a85023cc34e2ad85934cab47c1e1"

def sha(b):
    return hashlib.sha256(b).hexdigest()
def need(ok, why):
    if not ok:
        raise ValueError(why)

def main():
    ap=argparse.ArgumentParser()
    for k in ("repository","compiler","out"):
        ap.add_argument("--"+k,required=True,type=Path)
    a=ap.parse_args()
    repo=a.repository
    need(sys.platform=="linux" and os.uname().machine=="x86_64" and repo.resolve(strict=True)==repo,
         "different approved ordinary host/repository")
    runner=repo/"scripts/verify/qualify-typed-ir-independent-maintenance.py"
    packet=repo/"testdata/typed_ir/independent_manual_maintenance_v1/locked-source.json"
    amendment=repo/"testdata/typed_ir/independent_manual_maintenance_v1/case2-amendment.json"
    raw=packet.read_bytes()
    change_raw=amendment.read_bytes()
    need(sha(raw)==OLD_PACKET and sha(runner.read_bytes())==OLD_RUNNER and sha(change_raw)==AMENDMENT,
         "historical packet, runner or amendment differs")
    locked=json.loads(raw); change=json.loads(change_raw)
    need(len(locked["cases"])==2 and change["case_index"]==1 and change["original_packet_sha256"]==OLD_PACKET,
         "different frozen selected case")
    old=locked["cases"][1]
    corrected=copy.deepcopy(old)
    path=change["file"]
    mpath=old["manifestPath"]
    need(old["id"]==change["declaration"] and path==old["manualPath"],
         "different amended owner")
    hand=old["manualEdit"][path]
    old_line=change["old_line"]+"\n"; new_line=change["new_line"]+"\n"
    need(hand.count(old_line)==1 and sha(hand.encode())==change["old_sha256"],"different original faulty hand")
    corrected["manualEdit"][path]=hand.replace(old_line,new_line,1)
    need(sha(corrected["manualEdit"][path].encode())==change["new_sha256"],"different corrected hand")
    old_manifest=old["manualEdit"][mpath]
    need(old_manifest.count(change["old_sha256"])==1 and
         json.loads(old_manifest)["adapters"][0]["rust_sha256"]==change["old_sha256"],"different old hand pin")
    corrected["manualEdit"][mpath]=old_manifest.replace(change["old_sha256"],change["new_sha256"],1)
    reverse=copy.deepcopy(corrected)
    reverse["manualEdit"][path]=reverse["manualEdit"][path].replace(new_line,old_line,1)
    reverse["manualEdit"][mpath]=reverse["manualEdit"][mpath].replace(change["new_sha256"],change["old_sha256"],1)
    need(reverse==old and {k for k in old["manualEdit"] if old["manualEdit"][k]!=corrected["manualEdit"][k]}=={path,mpath},
         "amendment changed more than the hand literal and its digest")
    held=runpy.run_path(str(runner),run_name="held_original_independent_maintenance")
    d=repo/"scripts/verify"
    nd=held["helper"](d/"capture-treedb-page-native-baseline.py",held["NATIVE_SHA"],"held_native")
    author=held["helper"](d/"verify-typed-ir.py",held["AUTHOR_SHA"],"held_author")
    manual=held["helper"](d/"verify-typed-ir-manual.py",held["MANUAL_SHA"],"held_manual")
    lifecycle=held["helper"](d/"qualify-typed-ir-manual-regeneration.py",held["LIFECYCLE_SHA"],"held_lifecycle")
    compiler=nd.regular(a.compiler); cp=nd.record(compiler); pp=nd.record(packet)
    need(a.out.is_absolute() and a.out.parent.resolve(strict=True)==a.out.parent
         and not os.path.lexists(a.out) and repo not in a.out.parents,"invalid isolated proof")
    a.out.mkdir(mode=0o700)
    nd.emit(a.out/"LOCKED-SOURCE.json",raw)
    nd.emit(a.out/"AMENDMENT.json",change_raw)
    nd.emit_json(a.out/"AMENDED-CASE.json",corrected)
    results=held["case"](nd,author,manual,lifecycle,corrected,a.out/"case-2-amended",compiler,cp,packet,pp)
    need(sha(packet.read_bytes())==OLD_PACKET and sha(runner.read_bytes())==OLD_RUNNER and sha(amendment.read_bytes())==AMENDMENT,
         "historical packet/runner/amendment changed during proof")
    nd.emit_json(a.out/"RESULT.json",{"schema":"independent-maintenance-v1-corrected-hand/v1","status":"PASS",
        "original_case_historical_result":"FAIL; retained original run 51647811318 artifact 17793278466",
        "amendment_sha256":AMENDMENT,"original_packet_sha256":OLD_PACKET,"compiler":cp,
        "actual_corrected_cases":1,"native_oracles":2,"actual_go_free_rust_runs":10,"corrected_case":results})

if __name__=="__main__":
    main()
