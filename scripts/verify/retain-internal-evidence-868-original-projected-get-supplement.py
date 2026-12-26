#!/usr/bin/env python3
"""Exact private #868 supplement. Reuse the already reviewed archive safety and
authenticated draft transport unchanged. Never create, publish or tag a release,
extract an archive, run source, or replay native/compiler/Rust workloads."""
import argparse
import importlib.util
import json
import os
import sys
from pathlib import Path

spec=importlib.util.spec_from_file_location("retention_base",Path(__file__).with_name("retain-internal-evidence-868.py"))
base=importlib.util.module_from_spec(spec)
spec.loader.exec_module(base)
need=base.need
sha=base.sha
canonical=base.canonical
RID=base.EXACT_DRAFT_ID
STATUS_NAME="original-projected-get-runtime-supplement-intent.json"
MEMBERS_NAME="original-projected-get-runtime-supplement-members.json"
RECEIPT_NAME="original-projected-get-runtime-supplement-receipt.json"
INTENT_SHA="e6e7be892634c8471957b24cac4339a80fb2a8728cea07b3428347e189ea6ca1"
PHASE="initial"

def read_intent(path):
    raw=path.read_bytes()
    need(sha(raw)==INTENT_SHA,"different exact supplement intent")
    m=json.loads(raw)
    need(m["schema"]=="rusty-gopher-internal-original-projected-get-evidence-supplement/v1" and m["repository"]==base.REPO and m["issue"]==868 and m["draft_id"]==RID,"different supplement destination")
    old=m["prior_assets"];requested=m["original_artifacts"]
    need(len(old)==len({x["id"] for x in old})==len({x["name"] for x in old})==37 and len(requested)==2 and {x["artifact_id"] for x in requested}=={17891632358,17892195777} and sum(x["bytes"] for x in requested)==195299963,"different exact supplement/prior roster")
    need(all(base.valid_hex(x["sha256"]) and x["bytes"]>0 for x in old+requested),"invalid pinned asset")
    return m

def exact_draft(assets):
    r=base.draft_info(RID)
    rows={x["name"]:x for x in r["assets"]}
    need(len(rows)==len(r["assets"])==len(assets) and set(rows)=={a["name"] for a in assets},"unexpected exact existing draft asset roster")
    for pin in assets:
        a=rows[pin["name"]]
        need(a["id"]==pin["id"] and a["size"]==pin["bytes"] and a["digest"]=="sha256:"+pin["sha256"] and a["state"]=="uploaded","different authenticated draft asset identity")
    return rows

def prior_privacy(old,work):
    # Reauthenticate the existing harmless status and exact prior receipt.
    # Previous original archives are not downloaded again.
    rows=exact_draft(old)
    for name in ("intent.json","receipt.json","observer-runtime-supplement-intent.json","observer-runtime-supplement-receipt.json","regenerated-observer-runtime-supplement-intent.json","regenerated-observer-runtime-supplement-receipt.json","integrated-observer-runtime-supplement-intent.json","integrated-observer-runtime-supplement-receipt.json","projected-has-neutral-runtime-supplement-intent.json","projected-has-neutral-runtime-supplement-receipt.json","original-projected-has-runtime-supplement-intent.json","original-projected-has-runtime-supplement-receipt.json"):
        pin=next(a for a in old if a["name"]==name)
        base.asset_private(RID,rows[name])
        base.read_asset(pin,work/("old-"+name))
        base.asset_private(RID,rows[name])
    exact_draft(old)

def status_bytes(m,excluded):
    rows=[dict(row,scan_status=("blocked_no_upload" if row["artifact_id"] in excluded else "passed_bounded_independent_archive_privacy_pattern_scan")) for row in m["original_artifacts"]]
    return canonical({"schema":"rusty-gopher-internal-original-projected-get-supplement-harmless-status/v1","repository":base.REPO,"issue":868,"draft_id":RID,"intent_sha256":INTENT_SHA,"original_artifacts":rows,"semantic_privacy_certification":False})

def archive(m,work,output):
    global PHASE
    old=m["prior_assets"];requested=m["original_artifacts"]
    PHASE="authenticate_originals_scan_before_any_new_asset"
    exact_draft(old)
    base.metadata(m)
    scans=[];blocked=[]
    for row in requested:
        p=work/base.asset_name(row)
        base.download(base.API+"/actions/artifacts/"+str(row["artifact_id"])+"/zip",p,row,api_accept="application/vnd.github+json")
        try:
            scans.append(base.inspect_archive(p,row))
        except Exception as e:
            # Fail closed for the entire exact archive. No extraction,
            # special path relaxation, reserialization, or secret value log.
            detail="bounded_archive_or_privacy_refusal" if isinstance(e,base.Stop) else "scanner_exception_"+type(e).__module__+"."+type(e).__name__
            blocked.append({"artifact_id":row["artifact_id"],"bytes":row["bytes"],"sha256":row["sha256"],"status":"blocked_no_upload","safe_detail":detail})
            p.unlink()
            print("BLOCKED supplement artifact",row["artifact_id"],detail,flush=True)
            continue
        print("Verified exact supplement artifact",row["artifact_id"],"bytes",row["bytes"],"members",scans[-1]["member_count"],flush=True)
    approved={x["artifact_id"] for x in scans};excluded={x["artifact_id"] for x in blocked}
    need(len(approved)==len(scans) and len(excluded)==len(blocked) and not approved&excluded and approved|excluded=={x["artifact_id"] for x in requested},"incomplete exact safe/blocked partition")
    need(len(approved)==2 and not blocked,"one or both exact requested archives unsafe; no upload")
    PHASE="authenticate_existing_draft_and_new_harmless_status"
    prior_privacy(old,work)
    status=base.write_new(work/STATUS_NAME,status_bytes(m,excluded))
    status_pin={"bytes":status.stat().st_size,"sha256":sha(status.read_bytes())}
    status_asset=base.upload(RID,STATUS_NAME,status,status_pin)
    assets=[status_asset]
    rows=exact_draft(old+assets)
    base.asset_private(RID,rows[STATUS_NAME])
    base.read_asset(status_asset,work/"new-status-readback.json",status)
    base.asset_private(RID,rows[STATUS_NAME])
    PHASE="upload_only_scanned_exact_supplementary_originals"
    for row in requested:
        if row["artifact_id"] not in approved:continue
        exact_draft(old+assets)
        p=work/base.asset_name(row)
        need(base.exact_pin(p,row),"different pre-scanned original")
        a=base.upload(RID,p.name,p,row);assets.append(a)
        restored=work/(p.name+".readback")
        base.read_asset(a,restored,p);restored.unlink()
        exact_draft(old+assets)
        print("Authenticated exact supplementary read-back",row["artifact_id"],"bytes",row["bytes"],flush=True)
    PHASE="record_supplement_member_custody_and_receipt"
    members_raw=canonical({"schema":"rusty-gopher-internal-original-projected-get-supplement-members/v1","intent_sha256":INTENT_SHA,"original_archives":scans,"blocked_original_archives":blocked})
    members=base.write_new(work/MEMBERS_NAME,members_raw)
    ma=base.upload(RID,MEMBERS_NAME,members,{"bytes":len(members_raw),"sha256":sha(members_raw)});assets.append(ma)
    base.read_asset(ma,work/"members.readback.json",members)
    exact_draft(old+assets)
    receipt={"schema":"rusty-gopher-internal-original-projected-get-supplement-receipt/v1","draft_id":RID,"draft":True,"tag_created":False,"intent_sha256":INTENT_SHA,"prior_assets":old,"assets":assets,"blocked":blocked,"original_zip_count":len(scans),"original_zip_bytes":sum(x["bytes"] for x in requested if x["artifact_id"] in approved),"native_reexecution":False,"archived_original_exact_bytes_read_back":True,"semantic_privacy_certification":False}
    raw=canonical(receipt);p=base.write_new(work/RECEIPT_NAME,raw)
    fa=base.upload(RID,RECEIPT_NAME,p,{"bytes":len(raw),"sha256":sha(raw)})
    base.read_asset(fa,work/"receipt.readback.json",p)
    exact_draft(old+assets+[fa])
    with output.open("a") as f:
        f.write("receipt_id="+str(fa["id"])+"\nreceipt_bytes="+str(fa["bytes"])+"\nreceipt_sha256="+fa["sha256"]+"\n")
    print("Exact unpublished #868 supplement uploaded",len(scans),"blocked",len(blocked),flush=True)

def verify(m,work,receipt_pin):
    global PHASE
    PHASE="independent_authenticated_supplement_get_only"
    old=m["prior_assets"];requested={x["artifact_id"]:x for x in m["original_artifacts"]}
    r=base.draft_info(RID)
    a=[x for x in r["assets"] if x["name"]==RECEIPT_NAME]
    need(len(a)==1 and a[0]["id"]==receipt_pin["id"] and a[0]["size"]==receipt_pin["bytes"] and a[0]["digest"]=="sha256:"+receipt_pin["sha256"],"different supplementary receipt")
    base.asset_private(RID,a[0])
    base.read_asset(receipt_pin,work/RECEIPT_NAME)
    receipt=json.loads((work/RECEIPT_NAME).read_bytes())
    need(receipt["schema"]=="rusty-gopher-internal-original-projected-get-supplement-receipt/v1" and receipt["draft_id"]==RID and receipt["draft"] is True and receipt["tag_created"] is False and receipt["intent_sha256"]==INTENT_SHA and receipt["prior_assets"]==old and receipt["native_reexecution"] is False and receipt["archived_original_exact_bytes_read_back"] is True and receipt["semantic_privacy_certification"] is False,"different supplement receipt scope")
    blocked=receipt["blocked"];excluded={x["artifact_id"] for x in blocked}
    need(not blocked and len(excluded)==len(blocked) and excluded<=set(requested) and all(x["status"]=="blocked_no_upload" and x["safe_detail"] and x["bytes"]==requested[x["artifact_id"]]["bytes"] and x["sha256"]==requested[x["artifact_id"]]["sha256"] for x in blocked),"different blocked supplement scope")
    expected={base.asset_name(row):row for k,row in requested.items() if k not in excluded}
    assets={x["name"]:x for x in receipt["assets"]}
    need(expected and len(assets)==len(receipt["assets"])==len(expected)+2 and set(assets)==set(expected)|{STATUS_NAME,MEMBERS_NAME} and receipt["original_zip_count"]==len(expected) and receipt["original_zip_bytes"]==sum(x["bytes"] for x in expected.values()),"different exact supplement asset roster")
    rows=exact_draft(old+receipt["assets"]+[receipt_pin])
    for name in ("intent.json","receipt.json","observer-runtime-supplement-intent.json","observer-runtime-supplement-receipt.json","regenerated-observer-runtime-supplement-intent.json","regenerated-observer-runtime-supplement-receipt.json","integrated-observer-runtime-supplement-intent.json","integrated-observer-runtime-supplement-receipt.json","projected-has-neutral-runtime-supplement-intent.json","projected-has-neutral-runtime-supplement-receipt.json","original-projected-has-runtime-supplement-intent.json","original-projected-has-runtime-supplement-receipt.json"):
        base.asset_private(RID,rows[name])
    for name,a in assets.items():
        base.asset_private(RID,rows[name])
    base.read_asset(assets[STATUS_NAME],work/STATUS_NAME)
    need((work/STATUS_NAME).read_bytes()==status_bytes(m,excluded),"different harmless supplement status")
    base.read_asset(assets[MEMBERS_NAME],work/MEMBERS_NAME)
    members=json.loads((work/MEMBERS_NAME).read_bytes())
    need(members["schema"]=="rusty-gopher-internal-original-projected-get-supplement-members/v1" and members["intent_sha256"]==INTENT_SHA and members["blocked_original_archives"]==blocked,"different supplement member manifest")
    prior={x["artifact_id"]:x for x in members["original_archives"]}
    need(len(prior)==len(members["original_archives"])==len(expected),"different scan roster")
    for name,row in expected.items():
        a=assets[name]
        need(a["bytes"]==row["bytes"] and a["sha256"]==row["sha256"],"different original pin")
        p=work/name
        base.read_asset(a,p)
        need(base.inspect_archive(p,row)==prior[row["artifact_id"]],"different independent exact member scan")
        p.unlink()
        print("Independent exact supplement byte/member read-back",row["artifact_id"],"bytes",row["bytes"],flush=True)
    exact_draft(old+receipt["assets"]+[receipt_pin])
    base.expect_denied(base.API+"/releases/"+str(RID),"api")
    print("PARTIAL #868 supplement" if blocked else "PASS #868 supplement","private draft",RID,"exact archives",len(expected),"bytes",receipt["original_zip_bytes"],"blocked",len(blocked),"unpublished; no native replay",flush=True)

def main():
    p=argparse.ArgumentParser()
    p.add_argument("mode",choices=("archive","verify"));p.add_argument("--intent",type=Path,required=True);p.add_argument("--work",type=Path,required=True);p.add_argument("--output",type=Path)
    p.add_argument("--receipt-id",type=int);p.add_argument("--receipt-bytes",type=int);p.add_argument("--receipt-sha")
    a=p.parse_args()
    need(os.environ.get("GITHUB_REPOSITORY")==base.REPO and os.environ.get("GITHUB_REF_NAME")==base.BRANCH and os.environ.get("GITHUB_EVENT_NAME")=="push" and len(base.TOKEN)>10,"different exact isolated repository/branch")
    need(a.work.is_absolute() and a.work.parent.resolve(strict=True)==a.work.parent and not a.work.exists(),"different fresh work directory")
    a.work.mkdir(mode=0o700);m=read_intent(a.intent)
    if a.mode=="archive":
        need(a.output is not None and a.output.is_file(),"missing workflow output")
        archive(m,a.work,a.output)
    else:
        need(isinstance(a.receipt_id,int) and a.receipt_id>0 and isinstance(a.receipt_bytes,int) and 0<a.receipt_bytes<128*1024 and base.valid_hex(a.receipt_sha),"invalid receipt pin")
        verify(m,a.work,{"id":a.receipt_id,"name":RECEIPT_NAME,"bytes":a.receipt_bytes,"sha256":a.receipt_sha})

if __name__=="__main__":
    try:main()
    except base.Stop as exc:
        reason=str(exc)
        allowed={"different supplementary receipt","different supplement receipt scope","different blocked supplement scope","different exact supplement asset roster","different authenticated draft asset identity","unexpected exact existing draft asset roster","different harmless supplement status","different supplement member manifest","different scan roster","different original pin","different independent exact member scan","different exact authorized existing draft identity","not exact authorized unpublished evidence draft","a real Git tag exists or could not be ruled out","different draft asset browser scope","downloaded exact pinned byte/SHA mismatch","authenticated draft read-back mismatch"}
        import re
        numeric=re.fullmatch(r"(?:restricted draft check did not independently deny direct access \([0-9]{3}\)|unexpected exact archive/asset download status [0-9]{3}|unexpected repository API status [0-9]{3})",reason)
        detail=reason if reason in allowed or numeric else "unclassified refusal digest "+sha(reason.encode())
        print("STOP private original projected Get evidence supplement",PHASE,detail,file=sys.stderr);sys.exit(1)
    except Exception as e:
        print("STOP private observer evidence supplement",PHASE,type(e).__module__+"."+type(e).__name__,file=sys.stderr);sys.exit(1)
