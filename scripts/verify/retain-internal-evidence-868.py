#!/usr/bin/env python3
"""Archive only the exact #868 artifact allowlist into an unpublished same-repo draft.

No native/compiler/application execution, raw public artifact, source acquisition,
release publication, or tag creation. A separate read-back mode authenticates every
retained original ZIP and complete member inventory after upload.
"""
import argparse, codecs, gzip, hashlib, http.client, io, json, os, re, stat, sys, tarfile, tempfile, zipfile
from pathlib import Path, PurePosixPath
from urllib.error import HTTPError
from urllib.parse import quote, urlparse
from urllib.request import HTTPRedirectHandler, ProxyHandler, Request, build_opener

REPO="tree-db/rusty-gopher"
API="https://api.github.com/repos/"+REPO
TAG="internal-evidence-868-20261225"
TARGET="d965fa3222a3319c6bfcc3c224ca3599a00aca16"
EXACT_DRAFT_ID=497705681
EXACT_DRAFT_BROWSER_SLUG="untagged-1a08e7bbe4a8ffba10a4"
EXACT_HARMLESS_ASSET={"id":942666237,"name":"intent.json","bytes":5069,"sha256":"8bd0aec01a236f30c73021464e180b695148cccb798245fef5166f9bcd5f3076"}
INTENT_SHA="42dee068447480afc8100932a764e9bd43e8ce98dca10bf28ab2c29a002dd43e"
# Independently actual original ZIP metadata census could not finish:
# exact malformed recognized nested ZIP after 54 nested archives/5859 members.
# Do not download/upload this known blocked exact original again here.
PREBLOCKED={
 17777774358:{"bytes":89017249,"sha256":"a8a51576fb2b7d9991801fb9d03103ec2cf2663c3d79b595ef449c0125a7f7e1",
   "safe_detail":"independent bounded exact archive metadata census found malformed recognized nested ZIP (BadZipFile) after 54 nested archives and 5859 members; whole original archive blocked, no upload"},
 17786006252:{"bytes":24301719,"sha256":"98526e09e491caea09a9dc6388c9a299a06afaa3d01abe02f7dca84eb9e59216",
   "safe_detail":"actual prior independent credential-like pattern aws_access_key; member_path_sha256=a07e677da627d61506e51ab28cdb501e25b6a2d878489c8fcfbd42b1e238625c member_sha256=abead20ee1a6365efd78dd8c07057e965cc123886842439544e05ca166b7fc62; whole original archive blocked, no value or upload"},
 17787352416:{"bytes":329166554,"sha256":"bfc92bcf04f90637639aca717d5bbc1121219644cffecc9dd60e767fb283ffdb",
   "safe_detail":"actual prior unsafe archive member path sha256=0188ef69cf868d3feaa796f161e2bbcf9edf74ba6fe07aaa3b79dad70e939561; whole original archive blocked, no upload"},
 17789030735:{"bytes":145068479,"sha256":"ade0ef622e2746470bc417706f65ed79051207891e533f4a724b21c0e32c0a02",
   "safe_detail":"actual prior exact original archive scanner exception zlib.error; whole original archive unverified and blocked, no upload"},
}
BRANCH="generic/evidence-868-draft-retention"
MAX_MEMBER=512*1024*1024
MAX_EXPANDED=8*1024*1024*1024
MAX_NESTED=4
CHUNK=1024*1024
USER_AGENT="rusty-gopher-internal-evidence-retention"
PHASE="initial"
TOKEN=os.environ.get("EVIDENCE_TOKEN","")
HEADERS={"User-Agent":USER_AGENT,"X-GitHub-Api-Version":"2022-11-28"}
class Stop(Exception):pass
def need(ok,why):
    if not ok:raise Stop(why)
def sha(data):return hashlib.sha256(data).hexdigest()
def canonical(value):return (json.dumps(value,sort_keys=True,separators=(",",":"),ensure_ascii=True)+"\n").encode()
def file_pin(path):
    need(path.is_file() and not path.is_symlink(),"nonregular exact archive")
    h=hashlib.sha256();n=0
    with path.open("rb") as f:
        for chunk in iter(lambda:f.read(CHUNK),b""):
            h.update(chunk);n+=len(chunk)
    return n,h.hexdigest()
def exact_pin(path,row):
    return file_pin(path)==(row["bytes"],row["sha256"])
def write_new(path,body):
    with path.open("xb") as f:f.write(body)
    return path
def valid_hex(s):return isinstance(s,str) and re.fullmatch(r"[0-9a-f]{64}",s) is not None

class NoRedirect(HTTPRedirectHandler):
    def redirect_request(self,*args,**kwargs):return None
OPENER=build_opener(ProxyHandler({}),NoRedirect)
def url_scope(url,kind):
    p=urlparse(url)
    need(p.scheme=="https" and not p.username and not p.password and p.port in (None,443) and not p.fragment,
        "refused redirect or destination shape")
    host=p.hostname or ""
    if kind=="api":need(host=="api.github.com" and p.path.startswith("/repos/"+REPO+"/"),"refused API scope")
    elif kind=="browser":need(host=="github.com" and p.path.startswith("/"+REPO+"/"),"refused browser scope")
    elif kind=="blob":
        need(host in ("release-assets.githubusercontent.com","objects.githubusercontent.com","actions.githubusercontent.com")
            or host.endswith(".blob.core.windows.net") or host.endswith(".actions.githubusercontent.com"),"refused redirected storage host")
    else:raise Stop("unknown URL scope")
    return p

def request(url,auth=True,accept="application/vnd.github+json",method="GET",body=None,kind="api"):
    url_scope(url,kind)
    headers=dict(HEADERS,Accept=accept)
    if auth:
        need(kind=="api" and len(TOKEN)>10,"missing scoped authenticated API token")
        headers["Authorization"]="Bearer "+TOKEN
    if body is not None:headers["Content-Type"]="application/json"
    try:return OPENER.open(Request(url,data=body,headers=headers,method=method),timeout=180)
    except HTTPError as e:return e

def json_request(path,method="GET",obj=None,expected=200):
    with request(API+path,method=method,body=canonical(obj) if obj is not None else None) as r:
        need(r.status==expected,"unexpected repository API status "+str(r.status))
        data=r.read(8*1024*1024+1)
        need(len(data)<=8*1024*1024,"oversize repository metadata")
        value=json.loads(data)
        need(isinstance(value,(dict,list)),"unexpected repository metadata shape")
        return value

def expect_denied(url,kind,auth=False,accept="application/vnd.github+json"):
    with request(url,auth=auth,accept=accept,kind=kind) as r:
        need(r.status in (403,404) and r.headers.get("X-RateLimit-Remaining")!="0" and not r.headers.get("Retry-After"),
            "restricted draft check did not independently deny direct access ("+str(r.status)+")")

def no_tag():
    with request(API+"/git/ref/tags/"+quote(TAG,safe="")) as r:
        need(r.status==404,"a real Git tag exists or could not be ruled out")

def download(url,path,expected,compare=None,api_accept="application/octet-stream"):
    # Never forward the bearer credential through the signed blob redirect.
    first=request(url,accept=api_accept)
    try:
        if first.status in (302,303,307,308):
            signed=first.headers.get("Location","");url_scope(signed,"blob")
            first.close();first=request(signed,auth=False,accept="application/octet-stream",kind="blob")
        need(first.status==200,"unexpected exact archive/asset download status "+str(first.status))
        n=0;h=hashlib.sha256()
        old=compare.open("rb") if compare is not None else None
        try:
            with path.open("xb") as out:
                for data in iter(lambda:first.read(CHUNK),b""):
                    n+=len(data)
                    need(n<=expected["bytes"],"download exceeded exact pinned bytes")
                    h.update(data);out.write(data)
                    if old is not None:need(old.read(len(data))==data,"authenticated asset read-back byte mismatch")
            if old is not None:need(old.read(1)==b"","authenticated asset read-back truncated")
        finally:
            if old is not None:old.close()
        need((n,h.hexdigest())==(expected["bytes"],expected["sha256"]),"downloaded exact pinned byte/SHA mismatch")
    finally:first.close()

# High-confidence credential-like signatures, not a promise of arbitrary
# semantic secret detection. Opaque, explicitly authorized CI source/export/
# binary data remains provenance-bound. Never print matched data or paths.
PATTERNS=[
 ("github_credential",re.compile(rb"(?<![A-Za-z0-9_])(?:gh[pousr]_[A-Za-z0-9]{36,}|github_pat_[A-Za-z0-9_]{60,})(?![A-Za-z0-9_])")),
 ("private_key",re.compile(rb"-----BEGIN (?:RSA |EC |DSA |OPENSSH |ENCRYPTED )?PRIVATE KEY-----")),
 ("aws_access_key",re.compile(rb"(?<![A-Z0-9])(?:AKIA|ASIA)[A-Z0-9]{16}(?![A-Z0-9])")),
 ("service_secret",re.compile(rb"(?i)(?:openai_api_key|github_token|gh_token|aws_secret_access_key|slack_bot_token|google_application_credentials|ssh_private_key)[\x22\x27]?\s*[:=]\s*[\x22\x27][^\s\x22\x27]{20,200}[\x22\x27]")),
 ("slack_token",re.compile(rb"(?<![A-Za-z0-9])xox[baprs]-[0-9A-Za-z-]{20,}")),
 ("credentialed_url",re.compile(rb"https?://[A-Za-z0-9_.%+-]{2,60}:[A-Za-z0-9_.%+-]{16,120}@[^\s/]+")),
]
PRIVATE_PATHS={".git",".ssh",".aws",".netrc",".npmrc",".pypirc",".env","id_rsa","id_ed25519","credentials.json","service-account.json"}
def path_ok(name,directory=False):
    if directory:name=name.rstrip("/")
    p=PurePosixPath(name)
    need(name not in ("",".","..") and not name.startswith("/") and "/".join(p.parts)==name
        and not any(c in name for c in (chr(0),chr(92),chr(10),chr(13),":")) and all(x not in ("",".","..") for x in p.parts),
        "unsafe archive member path sha256="+sha(name.encode("utf-8","surrogatepass")))
    need(all(x.lower() not in PRIVATE_PATHS for x in p.parts),"potential private credential path sha256="+sha(name.encode("utf-8")))
    return name

def safe_problem(row,chain,category,member_digest):
    return "privacy scan refused artifact="+str(row["artifact_id"])+" member_path_sha256="+sha(chain.encode("utf-8"))+" member_sha256="+member_digest+" category="+category

def stream_member(reader,name,row,chain,state,depth,expected=None):
    need(depth<=MAX_NESTED and state["members"]<300000,"nested archive/member budget exceeded")
    state["members"]+=1;state["max_depth"]=max(state["max_depth"],depth)
    h=hashlib.sha256();count=0;prefix=b"";tail=b"";matched=set();text_ok=True;decoder=codecs.getincrementaldecoder("utf-8")("strict");spool=tempfile.SpooledTemporaryFile(max_size=8*1024*1024,mode="w+b")
    try:
        for block in iter(lambda:reader.read(CHUNK),b""):
            count+=len(block);state["expanded_bytes"]+=len(block)
            need(count<=MAX_MEMBER and state["expanded_bytes"]<=MAX_EXPANDED,"archive expanded byte budget exceeded")
            h.update(block);spool.write(block)
            if text_ok:
                if b"\x00" in block:text_ok=False
                else:
                    try:decoder.decode(block,final=False)
                    except UnicodeDecodeError:text_ok=False
            if len(prefix)<512:prefix=(prefix+block)[:512]
            data=tail+block
            for label,pattern in PATTERNS:
                if pattern.search(data):matched.add(label)
            tail=data[-512:]
        if text_ok:
            try:decoder.decode(b"",final=True)
            except UnicodeDecodeError:text_ok=False
        digest=h.hexdigest()
        if expected is not None:need(count==expected,"archive physical member size mismatch")
        if matched:
            raise Stop(safe_problem(row,chain,",".join(sorted(matched)),digest))
        meta={"path":name,"bytes":count,"sha256":digest}
        # Recognize nested regular archives by data, not extension alone.
        # All paths and member bytes are bounded, no archive extraction.
        nested=prefix.startswith((b"PK\x03\x04",b"PK\x05\x06",b"PK\x07\x08")) or prefix.startswith(b"\x1f\x8b") or prefix[257:262]==b"ustar"
        if nested:
            need(depth<MAX_NESTED,"nested archive depth exceeded")
            spool.seek(0)
            if prefix.startswith(b"PK"):
                scan_zip(spool,row,chain,state,depth+1,top=False)
            else:
                # gzip is authorized only as actual tar, or one bounded
                # separately scanned gzip payload. Never invoke an archive helper.
                try:
                    with tarfile.open(fileobj=spool,mode="r:*") as t:
                        items=set()
                        for item in t:
                            if item.isdir() and item.name in (".","./"):continue
                            try:n=path_ok(item.name,item.isdir())
                            except Stop as e:raise Stop("artifact="+str(row["artifact_id"])+" "+str(e))
                            need(n not in items,"duplicate nested tar member")
                            items.add(n)
                            if item.isdir():continue
                            need(item.isreg() and 0<=item.size<=MAX_MEMBER,"nonregular nested tar member")
                            with t.extractfile(item) as reader:
                                stream_member(reader,n,row,chain+"!"+n,state,depth+1,item.size)
                except tarfile.ReadError:
                    need(prefix.startswith(b"\x1f\x8b"),"unrecognized typed tar archive")
                    spool.seek(0)
                    with gzip.GzipFile(fileobj=spool,mode="rb") as reader:
                        stream_member(reader,"gzip-payload",row,chain+"!gzip-payload",state,depth+1)
            state["nested_archives"]+=1
        elif not text_ok or prefix.startswith((b"\x7fELF",b"!<arch>")):
            state["opaque_members"]+=1
        else:state["ordinary_members"]+=1
        return meta
    finally:spool.close()

def scan_zip(file,row,chain,state,depth=0,top=True):
    result=[];names=set()
    with zipfile.ZipFile(file) as z:
        for x in z.infolist():
            try:n=path_ok(x.filename,x.is_dir())
            except Stop as e:raise Stop("artifact="+str(row["artifact_id"])+" "+str(e))
            need(n not in names,"duplicate ZIP member")
            names.add(n)
            need(not x.flag_bits&1,"encrypted ZIP member")
            if x.is_dir():
                need(not top,"unexpected original GitHub artifact directory marker")
                continue
            need(stat.S_IFMT(x.external_attr>>16) in (0,stat.S_IFREG) and 0<=x.file_size<=MAX_MEMBER,
                "nonregular ZIP member")
            with z.open(x) as reader:
                meta=stream_member(reader,n,row,chain+"!"+n,state,depth,x.file_size)
            if top:result.append(meta)
    if top:
        need(result and len(result)==len(names),"empty/incomplete exact original raw member inventory")
    return sorted(result,key=lambda x:x["path"])

def inspect_archive(path,row):
    state={"members":0,"expanded_bytes":0,"nested_archives":0,"opaque_members":0,"ordinary_members":0,"max_depth":0}
    with path.open("rb") as f:members=scan_zip(f,row,str(row["artifact_id"]),state)
    return {"artifact_id":row["artifact_id"],"member_count":len(members),"members":members,"privacy_scan":state,
        "semantic_privacy_certification":False,"opaque_scope":"explicitly authorized exact CI source/export/binary provenance; pattern-scan only"}

def metadata(intent):
    for row in intent["original_artifacts"]:
        p=json_request("/actions/runs/"+str(row["run_id"])+"/artifacts?per_page=100")
        a=[x for x in p.get("artifacts",[]) if x.get("id")==row["artifact_id"]]
        need(len(a)==1,"missing exact prior artifact metadata")
        a=a[0]
        need(a["name"]==row["name"] and a["size_in_bytes"]==row["bytes"] and a["digest"]=="sha256:"+row["sha256"]
            and a["expired"] is False and a["expires_at"]==row["expires_at"] and a["workflow_run"]["id"]==row["run_id"]
            and a["workflow_run"]["head_sha"]==row["head_sha"],"different authenticated artifact metadata")

def draft_info(rid):
    need(rid==EXACT_DRAFT_ID,"different exact authorized existing draft identity")
    r=json_request("/releases/"+str(rid))
    need(r["id"]==rid and r["draft"] is True and r["prerelease"] is False and r["published_at"] is None
        and r["tag_name"]==TAG and r["target_commitish"]==TARGET
        and r["url"]==API+"/releases/"+str(rid)
        and r["html_url"]=="https://github.com/"+REPO+"/releases/tag/"+EXACT_DRAFT_BROWSER_SLUG and r["upload_url"]=="https://uploads.github.com/repos/"+REPO+"/releases/"+str(rid)+"/assets{?name,label}",
        "not exact authorized unpublished evidence draft")
    no_tag();return r

def asset_private(rid,asset):
    ident=asset["id"];name=asset["name"]
    browser="https://github.com/"+REPO+"/releases/download/"+quote(EXACT_DRAFT_BROWSER_SLUG,safe="")+"/"+quote(name,safe="")
    need(asset["browser_download_url"]==browser,"different draft asset browser scope")
    expect_denied(API+"/releases/"+str(rid),"api")
    expect_denied("https://github.com/"+REPO+"/releases/tag/"+EXACT_DRAFT_BROWSER_SLUG,"browser")
    expect_denied(API+"/releases/assets/"+str(ident),"api",accept="application/octet-stream")
    expect_denied(browser,"browser",accept="application/octet-stream")

def upload(rid,name,path,pin):
    before=draft_info(rid)
    need(all(x["name"]!=name for x in before["assets"]),"refuse overwrite or duplicate draft asset")
    need(exact_pin(path,pin),"different local original archive before upload")
    conn=http.client.HTTPSConnection("uploads.github.com",timeout=900)
    try:
        endpoint="/repos/"+REPO+"/releases/"+str(rid)+"/assets?name="+quote(name,safe="")
        with path.open("rb") as f:
            conn.request("POST",endpoint,body=f,headers=dict(HEADERS,Authorization="Bearer "+TOKEN,
                Accept="application/vnd.github+json",**{"Content-Type":"application/octet-stream","Content-Length":str(pin["bytes"])}))
        response=conn.getresponse()
        need(response.status==201,"draft asset upload failed status "+str(response.status))
        data=response.read(2*1024*1024+1);need(len(data)<=2*1024*1024,"unexpected draft asset metadata size")
        a=json.loads(data)
    finally:conn.close()
    after=draft_info(rid)
    entries=[x for x in after["assets"] if x["name"]==name]
    need(len(entries)==1 and entries[0]["id"]==a["id"] and a["name"]==name and a["size"]==pin["bytes"] and a["state"]=="uploaded"
        and a.get("digest") in (None,"sha256:"+pin["sha256"]),"different authenticated newly uploaded exact draft asset")
    asset_private(rid,a)
    return {"id":a["id"],"name":name,"bytes":pin["bytes"],"sha256":pin["sha256"]}

def read_asset(asset,dst,local=None):
    download(API+"/releases/assets/"+str(asset["id"]),dst,asset,compare=local)
    need(exact_pin(dst,asset),"authenticated draft read-back mismatch")

def validate_intent(path):
    raw=path.read_bytes();need(sha(raw)==INTENT_SHA,"different reviewed exact archive intent")
    m=json.loads(raw)
    need(m["schema"]=="rusty-gopher-internal-evidence-retention-intent/v1" and m["repository"]==REPO and m["issue"]==868,
        "different reviewed exact repository/issue scope")
    rows=m["original_artifacts"];ids={x["artifact_id"] for x in rows}
    need(len(rows)==len(ids)==14 and sum(x["bytes"] for x in rows)==834285023
        and all(valid_hex(x["sha256"]) and 0<x["bytes"]<2*1024*1024*1024 for x in rows),
        "different exact pinned artifact roster")
    return raw,m

def asset_name(row):return "actions-artifact-"+str(row["artifact_id"])+".zip"
def harmless_status_manifest(intent,blocked_ids):
    # Harmless metadata only: exact intended archive IDs/digests and actual
    # passed/skipped status; no member paths, source bytes or scan details.
    rows=[dict(row,scan_status=("blocked_no_upload" if row["artifact_id"] in blocked_ids else "passed_bounded_independent_archive_privacy_pattern_scan"))
        for row in intent["original_artifacts"]]
    return canonical({"schema":"rusty-gopher-internal-harmless-archive-status/v1","repository":REPO,"issue":868,
        "original_intent_sha256":INTENT_SHA,"original_artifacts":rows,"semantic_privacy_certification":False})

def run_retention(intent_path,work,output):
    global PHASE
    raw,intent=validate_intent(intent_path)
    work.mkdir(mode=0o700);metadata(intent)
    PHASE="exact_original_archive_download_and_private_content_scan_before_any_draft"
    scans=[];blocked=[]
    for row in intent["original_artifacts"]:
        if row["artifact_id"] in PREBLOCKED:
            known=PREBLOCKED[row["artifact_id"]]
            need(row["bytes"]==known["bytes"] and row["sha256"]==known["sha256"],"different exact independently blocked archive identity")
            blocked.append({"artifact_id":row["artifact_id"],"bytes":row["bytes"],"sha256":row["sha256"],
                "status":"blocked_privacy_or_archive_metadata_no_upload","safe_detail":known["safe_detail"]})
            print("BLOCKED original artifact",row["artifact_id"],known["safe_detail"],flush=True);continue
        p=work/asset_name(row)
        download(API+"/actions/artifacts/"+str(row["artifact_id"])+"/zip",p,row,api_accept="application/vnd.github+json")
        try:scans.append(inspect_archive(p,row))
        except Exception as e:
            # A real unknown metadata/path/privacy ambiguity excludes this
            # entire exact raw original archive, not only an individual name.
            # Other authorized archives still undergo complete independent
            # validation. Never repack or upload the refused archive.
            detail=str(e) if isinstance(e,Stop) else "unverified archive scanner exception "+type(e).__module__+"."+type(e).__name__
            blocked.append({"artifact_id":row["artifact_id"],"bytes":row["bytes"],"sha256":row["sha256"],
                "status":"blocked_privacy_or_archive_metadata_no_upload","safe_detail":detail})
            print("BLOCKED original artifact",row["artifact_id"],detail,flush=True)
            p.unlink();continue
        print("Verified exact artifact",row["artifact_id"],"bytes",row["bytes"],"members",scans[-1]["member_count"],flush=True)
    approved={x["artifact_id"] for x in scans};excluded={x["artifact_id"] for x in blocked}
    need(approved and len(approved)==len(scans) and len(excluded)==len(blocked) and not approved&excluded
        and approved|excluded=={x["artifact_id"] for x in intent["original_artifacts"]},
        "empty or incomplete independent safe/blocked archive partition")
    # The sole exact existing draft was created in the prior actual
    # qualification. Only its harmless metadata asset was uploaded; the
    # GitHub-generated untagged browser path differed from the predicted
    # tag-name route. Never create another draft, overwrite, or publish.
    PHASE="authenticate_existing_exact_unpublished_draft_and_harmless_status_before_raw"
    no_tag()
    identified=[x for x in json_request("/releases?per_page=100") if x.get("tag_name")==TAG]
    need(len(identified)==1 and identified[0]["id"]==EXACT_DRAFT_ID,"different exact existing restricted evidence draft")
    rid=EXACT_DRAFT_ID;r=draft_info(rid)
    need(len(r["assets"])==1 and r["assets"][0]["id"]==EXACT_HARMLESS_ASSET["id"]
        and r["assets"][0]["name"]==EXACT_HARMLESS_ASSET["name"]
        and r["assets"][0]["size"]==EXACT_HARMLESS_ASSET["bytes"]
        and r["assets"][0]["digest"]=="sha256:"+EXACT_HARMLESS_ASSET["sha256"]
        and r["assets"][0]["state"]=="uploaded","different sole exact previously uploaded harmless status asset; no raw authorized")
    status_raw=harmless_status_manifest(intent,excluded)
    harmless=write_new(work/"intent.json",status_raw)
    intent_asset=EXACT_HARMLESS_ASSET
    need(exact_pin(harmless,intent_asset),"independently re-scanned exact original status partition differs from prior harmless asset")
    # Use the actual same-repo draft-specific untagged URL, fixed from the
    # authenticated prior metadata. Both anonymous API and browser paths
    # must deny access; never upload raw before both checks and exact byte readback.
    harmless_meta=json_request("/releases/assets/"+str(intent_asset["id"]))
    asset_private(rid,harmless_meta)
    read_asset(intent_asset,work/"intent.readback.json",harmless)
    asset_private(rid,harmless_meta);draft_info(rid)
    print("Authenticated exact prior harmless draft status and anonymous API/browser denial verified; raw scope may proceed",flush=True)
    PHASE="upload_already_scanned_exact_original_zip_assets_and_authenticated_byte_readback"
    assets=[intent_asset]
    by_id={x["artifact_id"]:x for x in scans}
    for row in intent["original_artifacts"]:
        if row["artifact_id"] in excluded:continue
        p=work/asset_name(row)
        need(exact_pin(p,row) and row["artifact_id"] in by_id,"different pre-scanned archive before upload")
        a=upload(rid,p.name,p,row);assets.append(a)
        restored=work/(p.name+".readback");read_asset(a,restored,p);restored.unlink()
        print("Authenticated draft byte read-back verified original artifact",row["artifact_id"],"bytes",row["bytes"],flush=True)
    members_doc={"schema":"rusty-gopher-internal-exact-member-custody/v1","intent_sha256":INTENT_SHA,"original_archives":scans,"blocked_original_archives":blocked}
    members_raw=canonical(members_doc);members_path=write_new(work/"members.json",members_raw)
    ma=upload(rid,"members.json",members_path,{"bytes":len(members_raw),"sha256":sha(members_raw)});assets.append(ma)
    read_asset(ma,work/"members.readback.json",members_path)
    final={"schema":"rusty-gopher-internal-draft-retention-receipt/v1","draft_id":rid,"draft":True,"tag_created":False,"resumed_exact_prior_harmless_manifest":True,
        "intent_sha256":INTENT_SHA,"assets":assets,"original_zip_count":len(scans),
        "original_zip_bytes":sum(x["bytes"] for x in intent["original_artifacts"] if x["artifact_id"] in approved),
        "requested_original_zip_count":len(intent["original_artifacts"]),
        "requested_original_zip_bytes":sum(x["bytes"] for x in intent["original_artifacts"]),
        "blocked_original_archives":blocked,"all_requested_archives_retained":not blocked,
        "archived_original_exact_bytes_read_back":True,"native_reexecution":False}
    r=draft_info(rid)
    need({(x["id"],x["name"]) for x in r["assets"]}=={(x["id"],x["name"]) for x in assets} and len(r["assets"])==len(assets),
        "unexpected unpublished draft asset roster")
    final_raw=canonical(final);write_new(work/"receipt.json",final_raw)
    # Small receipt is returned only through workflow output metadata,
    # not a public artifact. Persist same full receipt in the draft.
    fa=upload(rid,"receipt.json",work/"receipt.json",{"bytes":len(final_raw),"sha256":sha(final_raw)})
    read_asset(fa,work/"receipt.readback.json",work/"receipt.json")
    final_draft=draft_info(rid)
    all_assets=assets+[fa]
    need(len(final_draft["assets"])==len(all_assets) and {(x["id"],x["name"],x["size"]) for x in final_draft["assets"]}
        =={(x["id"],x["name"],x["bytes"]) for x in all_assets},"different final restricted draft receipt and asset roster")
    with output.open("a") as f:
        f.write("draft_id="+str(rid)+"\nreceipt_id="+str(fa["id"])+"\nreceipt_bytes="+str(fa["bytes"])+"\nreceipt_sha256="+fa["sha256"]+"\n")
    print("Verified unpublished draft evidence receipt",rid,"exact original archives",len(scans),"blocked not uploaded",len(blocked),flush=True)

def run_independent_readback(intent_path,work,rid,receipt_id,receipt_bytes,receipt_sha):
    global PHASE
    PHASE="independent_authenticated_draft_and_complete_original_archive_readback"
    raw,intent=validate_intent(intent_path);work.mkdir(mode=0o700)
    r=draft_info(rid);receipt_pin={"id":receipt_id,"name":"receipt.json","bytes":receipt_bytes,"sha256":receipt_sha}
    need(valid_hex(receipt_sha) and 0<receipt_bytes<=128*1024,"invalid exact retained draft receipt pin")
    read_asset(receipt_pin,work/"receipt.json");receipt=json.loads((work/"receipt.json").read_bytes())
    need(receipt["schema"]=="rusty-gopher-internal-draft-retention-receipt/v1" and receipt["draft_id"]==rid
        and receipt["draft"] is True and receipt["tag_created"] is False and receipt["resumed_exact_prior_harmless_manifest"] is True and receipt["intent_sha256"]==INTENT_SHA
        and receipt["requested_original_zip_count"]==len(intent["original_artifacts"]) and receipt["native_reexecution"] is False
        and receipt["requested_original_zip_bytes"]==sum(x["bytes"] for x in intent["original_artifacts"])
        and receipt["archived_original_exact_bytes_read_back"] is True,
        "different private retention receipt")
    intended={x["artifact_id"]:x for x in intent["original_artifacts"]}
    blocked=receipt["blocked_original_archives"];excluded={x["artifact_id"] for x in blocked}
    need(len(excluded)==len(blocked) and excluded<=set(intended) and all(x["status"]=="blocked_privacy_or_archive_metadata_no_upload"
        and x["safe_detail"] and x["bytes"]==intended[x["artifact_id"]]["bytes"] and x["sha256"]==intended[x["artifact_id"]]["sha256"] for x in blocked)
        and receipt["all_requested_archives_retained"] is (not blocked),
        "different exact explicitly blocked original archive subset")
    need(set(PREBLOCKED)<=excluded and all(any(x["artifact_id"]==ident and x["safe_detail"]==known["safe_detail"] for x in blocked)
        for ident,known in PREBLOCKED.items()),"different exact previously independently blocked archive")
    expected={asset_name(row):row for row in intent["original_artifacts"] if row["artifact_id"] not in excluded}
    need(expected and receipt["original_zip_count"]==len(expected) and receipt["original_zip_bytes"]==sum(x["bytes"] for x in expected.values()),
        "different exact independently archived safe subset totals")
    assets={x["name"]:x for x in receipt["assets"]}
    need(len(assets)==len(receipt["assets"])==len(expected)+2 and set(assets)==set(expected)|{"intent.json","members.json"},
        "different exact retained receipt asset roster")
    need(assets["intent.json"]==EXACT_HARMLESS_ASSET,"different exact previously uploaded harmless status asset in receipt")
    actual={a["name"]:a for a in r["assets"]}
    need(len(actual)==len(r["assets"])==len(assets)+1 and set(actual)==set(assets)|{"receipt.json"} and actual["receipt.json"]["id"]==receipt_id,
        "different exact actual unpublished draft asset roster")
    for name,a in assets.items():
        need(actual[name]["id"]==a["id"] and actual[name]["size"]==a["bytes"] and actual[name]["state"]=="uploaded",
            "different authenticated draft asset metadata")
        asset_private(rid,actual[name])
    asset_private(rid,actual["receipt.json"])
    read_asset(assets["intent.json"],work/"intent.json")
    need((work/"intent.json").read_bytes()==harmless_status_manifest(intent,excluded),"different retained harmless exact passed/skipped intent metadata")
    read_asset(assets["members.json"],work/"members.json")
    members=json.loads((work/"members.json").read_bytes());need(members["schema"]=="rusty-gopher-internal-exact-member-custody/v1" and members["intent_sha256"]==INTENT_SHA and members["blocked_original_archives"]==blocked,"different private member custody and blocked archive subset")
    prior={x["artifact_id"]:x for x in members["original_archives"]}
    need(len(prior)==len(members["original_archives"])==len(expected),"different original archive member census")
    for name,row in expected.items():
        a=assets[name];need(a["bytes"]==row["bytes"] and a["sha256"]==row["sha256"],"different exact independent archive pin")
        p=work/name;read_asset(a,p)
        # Read back every original ZIP and independently repeat full member identity and bounded pattern scan.
        observed=inspect_archive(p,row)
        need(observed==prior[row["artifact_id"]],"different independent exact original archive members after draft storage")
        p.unlink()
        print("Independent authenticated exact byte/member read-back",row["artifact_id"],"bytes",row["bytes"],"members",observed["member_count"],flush=True)
    draft_info(rid);expect_denied(API+"/releases/"+str(rid),"api")
    print("PARTIAL #868" if blocked else "PASS #868","exact private draft retention read-back",rid,"original archives",len(expected),"bytes",sum(x["bytes"] for x in expected.values()),"blocked not uploaded",len(blocked),"unpublished; no native replay",flush=True)

def main():
    p=argparse.ArgumentParser()
    p.add_argument("mode",choices=("archive","verify"));p.add_argument("--intent",type=Path,required=True);p.add_argument("--work",type=Path,required=True)
    p.add_argument("--output",type=Path);p.add_argument("--draft-id",type=int);p.add_argument("--receipt-id",type=int);p.add_argument("--receipt-bytes",type=int);p.add_argument("--receipt-sha")
    a=p.parse_args()
    need(os.environ.get("GITHUB_REPOSITORY")==REPO and os.environ.get("GITHUB_REF_NAME")==BRANCH
        and os.environ.get("GITHUB_EVENT_NAME")=="push" and len(TOKEN)>10,"different exact authorized repository/branch action")
    need(a.work.is_absolute() and a.work.parent.resolve(strict=True)==a.work.parent and not a.work.exists(),"different fresh internal evidence directory")
    if a.mode=="archive":
        need(a.output is not None and a.output.is_file(),"missing exact workflow output path")
        run_retention(a.intent,a.work,a.output)
    else:
        need(all(isinstance(x,int) and x>0 for x in (a.draft_id,a.receipt_id,a.receipt_bytes)) and valid_hex(a.receipt_sha),"missing exact draft receipt output")
        run_independent_readback(a.intent,a.work,a.draft_id,a.receipt_id,a.receipt_bytes,a.receipt_sha)
if __name__=="__main__":
    try:main()
    except Stop as e:
        print("STOP internal evidence retention:",PHASE,str(e),file=sys.stderr);sys.exit(1)
    except Exception as e:
        # Never print API response bodies, signed download URLs, tokens,
        # potentially sensitive member names, or matched source bytes.
        print("STOP internal evidence retention:",PHASE,type(e).__name__,file=sys.stderr);sys.exit(1)
