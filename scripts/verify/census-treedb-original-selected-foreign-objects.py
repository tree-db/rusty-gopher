#!/usr/bin/env python3
"""Read-only actual original selected Go assembly object census.

Both inputs are retained exact original evidence. No original module
restoration, source selection, Go application build/run, translator,
Rust, DB or foreign admission. Only pinned SDK metadata tool setup and
nm on authenticated retained Go object members. Symbol surface is not
relocation, startup-effect, reachability, or provider proof.
"""
import argparse
import collections
import hashlib
import json
import os
from pathlib import Path
import re
import resource
import shutil
import stat
import subprocess
import sys
import zipfile

NATIVE=(73612657,"ceb5af461c62d5996dee7e213cd7f70a7bc7052dc9bc23a5e1f185a450155ba4",4428)
SOURCE_REPORT=(27102614,"2f841d99ac075abee4ac502afb02cadd3b7ba1a0a38af491c1f5d6e945ec72f0",42)
SOURCE_SNAPSHOT=(1287008,"4c54a81fcee0541bd7c3370e18612f46bad9f4fc711890f193bb06208d9a000b")
SELECTION=(451632,"8aba354fae323cc064e5412209baa97b306155bad2fd2dbc2bd5c7b64562a5ef")
REPORT=(32075140,"69edd5bed13e68db0166270f9185742acd64bc11e22bd86aad55a44169e0de62")
REPORT_PREFIX="treedb-original597-full-readonly-archive-diagnostic-proof/"
SDK={
"src/cmd/go/internal/tool/tool.go":"8cf8cbcfb6c3ae5d726aa3b0b65afd6bbb7a2f9e141650fd7b7b5eff0c95219d",
"src/cmd/go/internal/cache/cache.go":"22da4896758772a443d90dd148719866d20e811bfefd3668597eae083b6f39b2",
"src/cmd/go/internal/work/buildid.go":"6de8324513d2a5f9f629e8ae7ede623d1e87ef7b826fd1441265fc845a256555",
"src/cmd/go/internal/work/gc.go":"7b91523777a11587412b7d4e35f965d771ca7bde60ca6d65d54206171544819f",
"src/cmd/nm/nm.go":"9c7815859dfd1607556177a1f649004dd69068dffdecd1e9b2825e09d6a22484",
"src/cmd/internal/objfile/goobj.go":"5411305140a7f5cd3f61f826d1b6fbbab155db6c94fd263a7ecf1a570e80dc04",
"src/cmd/internal/objabi/path.go":"ff1e056f2f2b3aa1f757bf7be3da769f1f5241da65438e5ebb9f65a6716c8343",
"src/cmd/internal/archive/archive.go":"7e7a3af16eef5c6140145f245ae21147b42a462def4d6e043a74b54710a083a1",
"src/cmd/internal/objabi/util.go":"65dc4ce3e609b52ff9aa3e7456bed6d6bd2989260ec04e30ac80832c7a3f9455",
}

def req(ok,msg):
    if not ok:raise RuntimeError(msg)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def record(raw):return {"bytes":len(raw),"sha256":sha(raw)}
def file_sha(path):
    req(path.is_absolute() and path.resolve(strict=True)==path and stat.S_ISREG(path.lstat().st_mode),"noncanonical retained input")
    with path.open("rb") as f:return hashlib.file_digest(f,"sha256").hexdigest()
def write(path,data):
    path.parent.mkdir(parents=True,exist_ok=True)
    with path.open("xb") as f:f.write(data)
def emit(path,value):
    write(path,(json.dumps(value,indent=2,sort_keys=True)+"\n").encode())

class Retained:
    def __init__(self,path,pin):
        size,digest,count=pin
        req(path.stat().st_size==size and file_sha(path)==digest,"different exact retained whole artifact")
        self.z=zipfile.ZipFile(path)
        rows=self.z.infolist();self.info={r.filename:r for r in rows}
        req(len(rows)==len(self.info)==count,"different exact retained ZIP roster")
    def read(self,name,pin=None,max_bytes=128<<20):
        row=self.info[name]
        req(not row.is_dir() and stat.S_IFMT(row.external_attr>>16) in (0,stat.S_IFREG)
            and not row.flag_bits&1 and row.file_size<=max_bytes,"different bounded prior member:"+name)
        raw=self.z.read(row)
        req(len(raw)==row.file_size and (pin is None or (len(raw),sha(raw))==pin),"different actual prior member bytes:"+name)
        return raw
    def content(self,digest,size=None):
        req(re.fullmatch(r"[0-9a-f]{64}",digest) is not None,"noncanonical retained content address")
        raw=self.read("native-selected-content/"+digest)
        req(sha(raw)==digest and (size is None or len(raw)==size),"different actual original content address")
        return raw

def row_stream(raw):
    decoder=json.JSONDecoder();s=raw.decode();at=0;rows={}
    while at<len(s):
        while at<len(s) and s[at].isspace():at+=1
        if at==len(s):break
        row,at=decoder.raw_decode(s,at);key=row["ImportPath"]
        req(key not in rows,"duplicate actual original package selection");rows[key]=row
    return rows

def ar_members(raw):
    req(raw.startswith(b"!<arch>\n") and len(raw)<=128<<20,"different original selected export archive")
    at=8;rows=[]
    while at<len(raw):
        req(len(rows)<1024 and len(raw)-at>=60,"bounded actual Go archive member metadata")
        h=raw[at:at+60];at+=60
        req(h[58:60]==b"`\n","different actual Go archive member header")
        name=h[:16].decode("utf-8","strict").rstrip(" ");size_text=h[48:58].decode().rstrip(" ")
        req(name and "/" not in name and "\\" not in name and re.fullmatch(r"[0-9]+",size_text),"different actual Go archive member name/size")
        n=int(size_text);req(n>0 and at+n<=len(raw),"different actual Go archive member extent")
        offset=at;data=raw[at:at+n];at+=n
        rows.append({"name":name,"offset":offset,**record(data)})
        if n&1:
            req(raw[at:at+1]==b"\0","different actual Go archive pad");at+=1
    req(at==len(raw),"different complete actual Go archive extent")
    return rows

def member_name(asm):
    req(asm.endswith(".s") and Path(asm).name==asm,"different actual selected assembly basename")
    return (asm[:-2]+".o").encode()[:16].decode("utf-8","strict")

def obj_prefix(owner):
    raw=owner.encode();last=raw.rfind(b"/")
    return "".join("%%%02x"%c if c<=32 or c in (37,34) or c>=127 or c==46 and i>last else chr(c) for i,c in enumerate(raw))

def bounded_process(proof,tag,args,cwd,env,timeout=45,limit=8<<20):
    argv=[str(x) for x in args];emit(proof/(tag+".request.json"),{"argv":argv,"cwd":str(cwd)})
    def bounded():resource.setrlimit(resource.RLIMIT_FSIZE,(limit,limit))
    out=proof/(tag+".stdout");err=proof/(tag+".stderr")
    out.parent.mkdir(parents=True,exist_ok=True)
    with out.open("xb") as stdout,err.open("xb") as stderr:
        try:
            r=subprocess.run(argv,cwd=cwd,env=env,stdin=subprocess.DEVNULL,stdout=stdout,stderr=stderr,
                             timeout=timeout,check=False,preexec_fn=bounded)
            status={"exit":r.returncode}
        except subprocess.TimeoutExpired:status={"timed_out":True}
    stdout=out.read_bytes();stderr=err.read_bytes()
    req(len(stdout)<=limit and len(stderr)<=limit,"different bounded metadata streams")
    status.update({"stdout":record(stdout),"stderr":record(stderr)});emit(proof/(tag+".status.json"),status)
    return stdout,stderr,status

def resolve_nm(proof):
    work=proof/"metadata-tool";work.mkdir();home=work/"home";home.mkdir();cache=work/"cache";cache.mkdir();tmp=work/"tmp";tmp.mkdir();gopath=work/"gopath";gopath.mkdir();modcache=work/"modcache";modcache.mkdir()
    go=Path(shutil.which("go") or "").resolve(strict=True);root=go.parent.parent
    for rel,digest in SDK.items():req(file_sha(root/rel)==digest,"different selected SDK physical source pin:"+rel)
    go_sha=file_sha(go)
    env={"PATH":str(root/"bin")+":/usr/bin:/bin","HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC",
         "GOENV":"off","GOWORK":"off","GOTOOLCHAIN":"local","GO111MODULE":"","GOROOT":str(root),
         "GOPATH":str(gopath),"GOMODCACHE":str(modcache),"GOCACHE":str(cache),"GOCACHEPROG":"","GOOS":"linux","GOARCH":"amd64",
         "GOAMD64":"v1","CGO_ENABLED":"0","GOEXPERIMENT":"","GOFLAGS":"","GODEBUG":"","GOFIPS140":"off","GOPROXY":"off",
         "GOSUMDB":"off","GONOPROXY":"none","GOVCS":"*:off","GOTELEMETRY":"off"}
    version,stderr,status=bounded_process(proof,"go-sdk-version",[go,"version"],work,env)
    req(status.get("exit")==0 and not stderr and version==b"go version go1.26.3 linux/amd64\n","different actual pinned SDK version")
    telemetry,telemetry_err,telemetry_status=bounded_process(proof,"go-sdk-telemetry-off",[go,"telemetry","off"],work,env)
    req(telemetry_status.get("exit")==0 and not telemetry and not telemetry_err,"different isolated SDK telemetry setup")
    output,stderr,status=bounded_process(proof,"go-sdk-nm-resolve",[go,"tool","-n","nm"],work,env,timeout=180,limit=64<<20)
    req(status.get("exit")==0 and not stderr and output.endswith(b"\n") and output.count(b"\n")==1,"different actual builtin nm path")
    nm=Path(output[:-1].decode("utf-8","strict"));digest=file_sha(nm)
    expected=root/"pkg/tool/linux_amd64/nm"
    if nm!=expected:
        req(nm==cache/digest[:2]/(digest+"-d")/"nm" and list(nm.parent.iterdir())==[nm],"different actual selected content-addressed builtin nm")
    req(file_sha(go)==go_sha,"changed actual SDK metadata driver")
    return nm,digest,work,env,{"go_driver_sha256":go_sha,"nm_sha256":digest,"sdk_source_sha256":SDK,
                                "resolution":record(output),"sdk_only_tool_setup":True}

def classify_nm(data,owner,declared):
    prefix=obj_prefix(owner)+".";rows=[];defs=set();matched=set();counts=collections.Counter()
    text_count=0
    if not data.endswith(b"\n"):return [],set(),{"invalid_nm_stream":1},False
    for line in data.decode("utf-8","strict").splitlines():
        if line.startswith("         U "):
            name=line[len("         U "):];kind="undefined_observed"
            row={"code":"U","name":name,"class":kind}
        else:
            fields=line.split()
            if len(fields)!=3 or not re.fullmatch(r"[0-9a-fA-F]+",fields[0]):
                kind="unparsed";row={"raw_line":line,"class":kind}
            else:
                _,code,name=fields
                if name in defs:kind="duplicate_definition"
                elif code in ("t","r","d","b") and name.endswith("<1>"):kind="object_static"
                elif code=="T" and name.startswith(prefix):
                    leaf=name[len(prefix):];target="go.func/v1:"+owner+"#"+leaf
                    if target in declared and leaf not in ("init","main","_"):
                        kind="exact_own_receiverless_bodyless_text";matched.add(target);text_count+=1
                    else:kind="unbound_own_text"
                elif code in ("R","D","B") and name.startswith(prefix):kind="own_global_data"
                elif code in ("T","R","D","B"):kind="cross_owner_or_global_definition"
                else:kind="unknown_named_kind"
                defs.add(name)
                row={"code":code,"name":name,"class":kind}
                if kind=="exact_own_receiverless_bodyless_text":row["declaration"]=target
        rows.append(row);counts[kind]+=1
    allowed={"undefined_observed","object_static","exact_own_receiverless_bodyless_text"}
    return rows,matched,dict(counts),text_count>0 and set(counts)<=allowed

def main():
    p=argparse.ArgumentParser(description=__doc__)
    for key in ("native-artifact","source-report-artifact","out"):p.add_argument("--"+key,required=True,type=Path)
    a=p.parse_args();proof=a.out
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent
        and not os.path.lexists(proof),"different fresh pinned assembly census workspace")
    proof.mkdir()
    native=Retained(a.native_artifact,NATIVE);diagnostic=Retained(a.source_report_artifact,SOURCE_REPORT)
    native_result=native.read("RESULT.json",(3137,"ab82476918ceb697a789b0d9d21898e93b87a6427cfd6f8e97484b1f976948d1"))
    result=json.loads(native_result)
    req(result["status"]=="PASS" and result["actual_native_full_reader_run_count"]==1 and result["actual_database_open"] is True
        and result["rust_translation"] is False and result["actual_selected_packages"]==168 and result["actual_source_content_objects"]==3063,
        "different exact original native reference receipt")
    write(proof/"retained-native-result.json",native_result)
    snap_raw=native.read("reader-proof/source.json",SOURCE_SNAPSHOT);selection_raw=native.read("reader-proof/selection.stdout",SELECTION)
    report_raw=diagnostic.read(REPORT_PREFIX+"diagnostics.json",REPORT)
    req(diagnostic.read(REPORT_PREFIX+"retained/reader-proof/source.json",SOURCE_SNAPSHOT)==snap_raw
        and diagnostic.read(REPORT_PREFIX+"retained/reader-proof/selection.stdout",SELECTION)==selection_raw,
        "different exact prior original source snapshot and checked-report selection")
    write(proof/"retained-source.json",snap_raw);write(proof/"retained-selection.json.txt",selection_raw)
    original=json.loads(snap_raw);listed=row_stream(selection_raw);by_package={x["path"]:x for x in original["packages"]}
    req(len(listed)==len(by_package)==168 and set(listed)==set(by_package),"different actual original source package graph")
    report=json.loads(report_raw);nested=report["archive_source_admission"]["diagnostic_checked_source"]
    req(nested["diagnostic_roster_complete"] and nested["typechecked_packages"]==54 and len(nested["packages"])==54 and nested["checked_declarations"]==4415
        and nested["bodyless_declarations"]==299 and report["graph_state"]=="not_built" and not report.get("functions") and not report.get("override_candidates"),
        "different prior checked source-only declaration graph")
    bodyless={}
    for package in nested["packages"]:
        owner=package["package"]
        for row in package["declarations"]:
            if row["status"]!="bodyless_source_checked_unprobed":continue
            req(row["id"] not in bodyless and row["role"]=="bodyless" and not row.get("body_sha256"),"different original bodyless declaration identity")
            module=listed[owner]["Module"]
            def logical_source(f):
                if module.get("Main"):
                    return str(Path(f["physical"]).relative_to(Path(original["root"])))
                suffix=owner.removeprefix(module["Path"]).lstrip("/")
                return "/".join(x for x in ("@modules",module["Path"]+"@"+module["Version"],suffix,f["name"]) if x)
            matches=[f for f in by_package[owner]["files"] if f["role"]=="go" and f["sha256"]==row["go_sha256"] and logical_source(f)==row["go_file"]]
            req(len(matches)==1,"different original bodyless physical source owner")
            physical=matches[0]
            raw=native.content(physical["sha256"],physical["bytes"]);lo,hi=row["go_start"],row["go_end"]
            req(0<=lo<hi<=len(raw) and sha(raw[lo:hi])==row["declaration_sha256"],"different original actual bodyless declaration slice")
            bodyless[row["id"]]=dict(row,actual_source_owner=owner)
    req(len(bodyless)==299,"different whole original bodyless roster");emit(proof/"bodyless-original-source-roster.json",bodyless)
    roots=nested["startup_roots"];calls=nested["source_calls"]
    req(roots["complete"] and roots["variable_initializer_count"]==384 and roots["explicit_init_function_count"]==8
        and calls["complete"] and len(calls["sites"])==39209,"different prior physical startup/call inventory")
    by_region=collections.defaultdict(list)
    for site in calls["sites"]:by_region[site["owner"]].append(site)
    def bodyless_potential(roots):
        seen=set();pending=list(roots);sites=set();unknown=0;targets=set()
        while pending:
            owner=pending.pop()
            if owner in seen:continue
            seen.add(owner)
            for site in by_region[owner]:
                target=site.get("target")
                if target in bodyless:
                    key=(site["go_file"],site["go_start"],site["go_end"],target)
                    sites.add(key);targets.add(target)
                elif target and site["kind"] in ("direct_function","direct_method"):pending.append(target)
                elif site["kind"] not in ("builtin","conversion"):unknown+=1
        return {"syntactic_bodyless_sites":sorted(sites),"syntactic_bodyless_targets":sorted(targets),"unresolved_or_opaque_sites":unknown,
                "runtime_reachability_proved":False}
    source_roots=[v["owner"] for p in roots["packages"] for v in (p.get("variable_initializers") or [])]+[i for p in roots["packages"] for i in (p.get("explicit_init_functions") or [])]
    startup=bodyless_potential(source_roots);entry=bodyless_potential([roots["command_entry"]])
    emit(proof/"prior-source-syntactic-foreign-projection.json",{"startup":startup,"entry":entry,"actual_original_source_roots":392})
    nm,nm_sha,work,env,sdk=resolve_nm(proof);emit(proof/"sdk-metadata-reader.json",sdk)
    owners=sorted(k for k,v in listed.items() if not v.get("Standard",False) and v.get("SFiles"))
    req(len(owners)==20,"different exact original nonstandard selected assembly owner count")
    reports=[];total_bytes=0
    for j,owner in enumerate(owners):
        row=listed[owner];prior=by_package[owner]
        info=proof/"assembly"/("%02d"%j);info.mkdir(parents=True)
        observed={"owner":owner,"module_main":bool(row["Module"].get("Main")),"actual_selected_sfiles":row["SFiles"],
                  "export_sha256":prior["export_sha256"],"bodyless_source_ids":sorted(k for k,v in bodyless.items() if v["actual_source_owner"]==owner),
                  "source_members":[],"objects":[],"unprobed_reasons":[]}
        reports.append(observed)
        try:
            req(prior["export_path"]==row["Export"] and row.get("BuildID") and prior["export_sha256"],"different actual original Go export ownership")
            cached=native.content(prior["export_sha256"]);total_bytes+=len(cached);req(total_bytes<=512<<20,"selected export aggregate bound")
            observed["archive"]=record(cached)
            member_rows=ar_members(cached);observed["archive_members"]=member_rows
            expected_names={}
            for file in row["SFiles"]:
                f=next((x for x in prior["files"] if x["role"]=="assembly" and x["name"]==file),None)
                req(f is not None,"different actual selected original assembly source inventory")
                data=native.content(f["sha256"],f["bytes"]);write(info/("source-"+file),data)
                name=member_name(file)
                observed["source_members"].append({"name":file,"object_member":name,**record(data)})
                expected_names.setdefault(name,[]).append(file)
            actual_by_name=collections.defaultdict(list)
            for member in member_rows:actual_by_name[member["name"]].append(member)
            if set(actual_by_name)!=set(expected_names)|{"__.PKGDEF","_go_.o"} or any(len(v)!=1 for v in actual_by_name.values()) or any(len(v)!=1 for v in expected_names.values()):
                observed["unprobed_reasons"].append("different complete assembly object member roster or truncated collision")
            matched=set();definition_names=set();counts=collections.Counter();all_candidate=True
            declared={k for k in observed["bodyless_source_ids"] if k.startswith("go.func/v1:"+owner+"#")}
            for ix,(name,files) in enumerate(sorted(expected_names.items())):
                choices=actual_by_name.get(name,[])
                if len(choices)!=1 or len(files)!=1:
                    all_candidate=False;continue
                item=choices[0];raw=cached[item["offset"]:item["offset"]+item["bytes"]]
                req(record(raw)=={"bytes":item["bytes"],"sha256":item["sha256"]},"different actual retained object extent")
                target=info/("object-%03d.o"%ix);write(target,raw);x={"member":name,"source":files[0],"object":record(raw)}
                observed["objects"].append(x)
                marker=raw.find(b"\n!\n")
                if len(raw)>32<<20 or not raw.startswith(b"go object linux amd64 go1.26.3 GOAMD64=v1 X:") or not 0<=marker<=4096:
                    x["unprobed"]="unproved bounded selected Go object header";all_candidate=False;continue
                req(file_sha(nm)==nm_sha,"changed actual pinned metadata reader")
                stdout,stderr,status=bounded_process(info,"object-%03d-nm"%ix,[nm,"-sort","name",target],work,env)
                x["nm_status"]=status
                if status.get("exit")!=0 or stderr:
                    x["unprobed"]="actual Go metadata reader refused";all_candidate=False;continue
                rows,owned,values,candidate=classify_nm(stdout,owner,declared)
                x["named_symbols"]=rows;x["classes"]=values;x["first_text_surface_candidate"]=candidate
                for symbol in rows:
                    if symbol.get("class")=="exact_own_receiverless_bodyless_text":
                        name_key=symbol["name"]
                        if name_key in definition_names:all_candidate=False
                        definition_names.add(name_key)
                matched.update(owned);counts.update(values);all_candidate=all_candidate and candidate
            observed["matched_exact_receiverless_bodyless"]=sorted(matched)
            observed["unmatched_bodyless_source_ids"]=sorted(set(observed["bodyless_source_ids"])-matched)
            observed["actual_named_symbol_classes"]=dict(counts)
            observed["first_profile_symbol_surface_candidate"]=bool(all_candidate and not observed["unprobed_reasons"] and
                len(observed["objects"])==len(expected_names) and matched==set(observed["bodyless_source_ids"]))
            observed["prior_syntactic_startup_bodyless_ids"]=sorted(set(observed["bodyless_source_ids"])&set(startup["syntactic_bodyless_targets"]))
            observed["first_explicit_donor_profile_location_candidate"]=not observed["module_main"]
        except (OSError,RuntimeError,ValueError,KeyError,TypeError,IndexError,UnicodeError) as exc:
            observed["unprobed_reasons"].append(str(exc))
            observed["first_profile_symbol_surface_candidate"]=False
        emit(info/"owner.json",observed)
    req(file_sha(nm)==nm_sha,"actual metadata reader changed")
    totals=collections.Counter()
    for row in reports:totals.update(row.get("actual_named_symbol_classes",{}))
    summary={"schema":"rg-original-selected-foreign-object-symbol-census/v1","actual_selected_source_packages":168,"actual_nonstandard_assembly_owners":len(owners),
             "all_owner_rows_present":len(reports)==len(owners),"owner_assembly_member_count":sum(len(x["actual_selected_sfiles"]) for x in reports),
             "owners_with_unprobed_reasons":[x["owner"] for x in reports if x["unprobed_reasons"]],
             "first_profile_symbol_surface_candidates":[x["owner"] for x in reports if x["first_profile_symbol_surface_candidate"]],
             "first_profile_donor_symbol_surface_candidates":[x["owner"] for x in reports if x["first_profile_symbol_surface_candidate"] and not x["module_main"]],
             "actual_named_symbol_classes":dict(totals),"aggregate_export_bytes_read":total_bytes,"prior_bodyless_source_declarations":len(bodyless),
             "prior_startup_syntactic_bodyless_targets":len(startup["syntactic_bodyless_targets"]),
             "original_app_compiled":False,"original_app_executed":False,"translator_execution":False,"rust_execution":False,"source_restore":False,
             "provider_grant":False,"native_linkage_grant":False,"startup_effect_or_runtime_reachability_proved":False,
             "limits":"Named symbol surface only. No relocation/undefined execution/implicit startup or no-observer authority. A candidate is not admitted, and unprobed owners retain exact reasons."}
    emit(proof/"RESULT.json",summary);print("ACTUAL_ORIGINAL_FOREIGN_OBJECT_CENSUS",json.dumps(summary,sort_keys=True))
    native.z.close();diagnostic.z.close()

if __name__=="__main__":main()
