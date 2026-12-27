#!/usr/bin/env python3
"""Retained original File native reference -> fresh bounded Rust hybrid.
No original Go source compiler/native/writer reexecution in this continuation.
"""
import argparse
import copy
import hashlib
import io
import json
import os
from pathlib import Path, PurePosixPath
import re
import shutil
import stat
import subprocess
import struct
import zlib
import tempfile
import zipfile

NATIVE_HEAD="bfb139a19f8c6d53bbf65d66189a6cd43dba1b9f"
NATIVE_TREE="d01e26047d4d7aa5be20af16f16f42987f5a30ef"
NATIVE=(18001985664,27913,"52e81dd20cdb94a025f0426ced5ba852db2978230686ea0298327c848067969d")
NATIVE_RESULT_SHA="6483c0b0771636e7df786d2951ddae91d70d91b11cf22dbe41d0ddad0c965d99"
NATIVE_PLAN={"bytes":20549,"sha256":"c0a7887bbeb00ee2f211d171f4929586ae0c53caff438cd73cf264f10ef2565a"}
NATIVE_STDOUT={"bytes":493826,"sha256":"ebd384aaf4df7dd985f2b6ff9354d9a00dc823d683de9f14862aa2dbe0920fcf"}
NATIVE_SCRIPT="scripts/verify/qualify-treedb-valuelog-file-summary-read-native-reference.py"
NATIVE_SCRIPT_BLOB="eb8510a12a3491d13abec4197e02d6cea8a43c8a"
DECODER_HEAD="6f8a2ddef653b5923f474cffc67757ad07bc3a37"
DECODER_REL="docs/evidence/treedb-valuelog-summary-decoder-2026-12-27"
DECODER_PINS={
  "decoder/decoder-fragment.json": [
    238744,
    "4c258d52a6488cd622bfdaec6eaab3618d0bacc7f9751b8add366f26385e9a03"
  ],
  "decoder/decoder.rs": [
    44850,
    "39ad113f0dbd44e46706d92e9034c6e6863398adf773f4769a9c5eea0862488a"
  ],
  "decoder/go_callable.rs": [
    4908,
    "c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90"
  ],
  "decoder/go_fmt_scalar.rs": [
    77657,
    "4062d482d4a9953328e8ea13237871a3b87ceb3bddfc32afe29a3c3a258a897c"
  ],
  "decoder/go_interface.rs": [
    21738,
    "eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a"
  ],
  "decoder/go_interface_std.rs": [
    27581,
    "8539d18acc30ee3c24755a7226fb1a6b1487a903f87783f80df5ec790c75e3e5"
  ],
  "decoder/go_memory.rs": [
    29410,
    "5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"
  ],
  "decoder/go_memory_types.rs": [
    1538,
    "da1287e232fe9c314a6415939b6ce4411d10ad3493209d5c1933fc524c4e3925"
  ],
  "decoder/go_root_observation_abi.rs": [
    380,
    "cab64351b602bb6fbf4b5c615a91f193193460cc900d1c7bb6b70046ec6be9ae"
  ],
  "decoder/lib.rs": [
    186,
    "b2c710a59b48b4ac2216b6bb477da0fe6e5d567968ff5a4a1fa9a2ca697a4524"
  ],
  "driver/main.rs": [
    6988,
    "13dbf23004ad21b19c392370135045bf018b55ab72775c18f8a1c1277ce545b7"
  ],
  "reset/alias-map.json": [
    2278,
    "9f1947d0200db4264f989f6bc84d08396c65cf7126df301d53ce4ec3ffe36fa1"
  ],
  "reset/lib.rs": [
    598,
    "54b7b4514c9ac2796570e10c6b86133d8fa68479c7d49bdcfe35863b8e0e805a"
  ],
  "reset/old-types.rs": [
    1369,
    "853b355f5fefd96c29a4775043601b856c7d22f3ee1eae2985f10140c367232e"
  ],
  "reset/reset-fragment.json": [
    15364,
    "a016ed51214ff0e017225377376576964762ae653c60c31ef121dfe4fc2cc85a"
  ],
  "reset/reset.rs": [
    3620,
    "7b2a01baffa47683106905f9b09b38a646e475f3f467c3cb03493aabb3bf736f"
  ]
}
STRIP_HEAD="321bdad62f95aa1163ecdb1ae3f61ad9f1cbe922"
STRIP_REL="testdata/typed_ir/treedb_readonly_vlog_generated_strip"
STRIP_PINS={
 "endian-read-fragment.json":[184447,"98ace95d3393050c225a12e5128b25325963e659eff4e6036627a8eae75912d1"],
 "method.rs":[9013,"832e5dafd99133ce5078745021896f1541b03c285976ce84e293d78a2c954b40"],
 "go_memory_types.rs":[82,"d55f942bc32dc99a9f8659001dbfbe5ef20050f4fadeb5ba48d2bd36ab56f2e1"],
 **{name:DECODER_PINS["decoder/"+name] for name in ("go_memory.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs")}
}
RUNTIME_NAMES=("go_memory.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs")
SPLIT_HEAD="c6d2d1d3dbe4a37835fe312677cbe91f94c0d443"
SPLIT_DURABLE_HEAD="4e79de27e54e0ffb251e9569861d6437887b572e"
SPLIT_DURABLE_REL="docs/evidence/treedb-valuelog-summary-split-2026-12-27"
SPLIT_PROVENANCE_PIN=[7332,"ea0eabcd4549719400bdb4859876d002d1e829a5f7e27e17e953f7b0ed575218"]
SPLIT=(18001893127,1599540,"1639499f5feeb3ab2da8349fea863f0fa0ba687bac916fdf71e430ed5e9eca31")
SPLIT_RESULT_SHA="d756382e4a1793000dd65d9d87d5d0a3c14d3ad76291d9aff4b4ad8d3fbbbf74"
SPLIT_DIAG={"bytes":10120346,"sha256":"dd29aec70f4d52ea5a33bc453e11f9fac65b47d645be8f5c5f7e909ba267aea6"}
SPLIT_SOURCE_PINS={
  "go_callable.rs": [
    4908,
    "c762a4579af4355b5392d1b4ba2e1aa5988bc5bfdd454cc69955a17d41544a90"
  ],
  "go_fmt_scalar.rs": [
    77657,
    "4062d482d4a9953328e8ea13237871a3b87ceb3bddfc32afe29a3c3a258a897c"
  ],
  "go_interface.rs": [
    21738,
    "eff8c93f03585f9ab54bbb17414e7659bb4145c8df1ea8c3514c06166db5639a"
  ],
  "go_interface_std.rs": [
    27581,
    "8539d18acc30ee3c24755a7226fb1a6b1487a903f87783f80df5ec790c75e3e5"
  ],
  "go_memory.rs": [
    29410,
    "5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"
  ],
  "go_root_observation_abi.rs": [
    237,
    "1fda83be3143cbe9f8892e04217d0cbe8dec6b67d6d97bd0e75e182b8ebbe142"
  ],
  "split-fragment.json": [
    175714,
    "1369674da5ab1529955fcab7ead1b79eb3cc2c2ae5646c60a9d4f58af5725d11"
  ],
  "split.rs": [
    4561,
    "12fd9e0bb88d02118961d3fd589dfa2bbd193e5e73f7f197d8342f275949833b"
  ]
}
def need(ok,why):
    if not ok:raise ValueError(why)
def sha(raw):return hashlib.sha256(raw).hexdigest()
def pin(raw):return {"bytes":len(raw),"sha256":sha(raw)}
def git_blob(raw):return hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
def physical(path):
    p=Path(path);need(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"different exact physical source/artifact")
    return p
def put(p,raw):
    p.parent.mkdir(parents=True,exist_ok=True)
    with p.open("xb") as f:f.write(raw)

def native_definitions(repo):
    p=physical(repo/NATIVE_SCRIPT);raw=p.read_bytes();need(git_blob(raw)==NATIVE_SCRIPT_BLOB,"different prior native exact definitions")
    ns={"__name__":"retained_native_file_definitions","__file__":str(p)}
    exec(compile(raw,str(p),"exec"),ns,ns)
    return ns

def native_oracle(path):
    p=physical(path);raw=p.read_bytes();need(len(raw)==NATIVE[1] and sha(raw)==NATIVE[2],"different exact retained native oracle ZIP")
    names={"RESULT.json","PLAN.json",*{tag+"."+ext for tag in ("profile","cache","native-build","native") for ext in ("stdout","stderr")}}
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        infos=z.infolist();need(len(infos)==len(names) and {x.filename for x in infos}==names,"different exact native oracle ZIP member roster")
        out={};total=0
        for x in infos:
            n=x.filename;q=PurePosixPath(n);mode=x.external_attr>>16
            need(not q.is_absolute() and ".." not in q.parts and "\\" not in n and not x.flag_bits&1 and not x.is_dir() and stat.S_IFMT(mode) in (0,stat.S_IFREG) and 0<=x.file_size<=2<<20,"different regular bounded native retained member")
            total+=x.file_size;need(total<=8<<20,"different bounded native retained total")
            out[n]=z.read(x);need(len(out[n])==x.file_size,"different actual native member extent")
    need(sha(out["RESULT.json"])==NATIVE_RESULT_SHA and pin(out["PLAN.json"])==NATIVE_PLAN and pin(out["native.stdout"])==NATIVE_STDOUT and not out["native.stderr"],"different actual retained native source/transcript pins")
    r=json.loads(out["RESULT.json"])
    need(r["schema"]=="rg-original-file-summary-native-readonly-api/v1" and r["outcome"]=="actual_original_file_summary_native_reference_only" and
         r["one_native_probe_process"] is True and r["actual_original_file_method_calls"]==90 and r["source_compiler_reexecuted"] is False and
         r["original_writer_reexecuted"] is False and r["full_original_application_executed"] is False and r["encrypted_branch_executed"] is False and
         r["persisted_database_modified"] is False and r["rust_built_or_executed"] is False and r["execution"]=={"status":0,"stdout":NATIVE_STDOUT,"stderr":pin(b"")} and
         r["observations"]=={"actual_mmap_hits":22,"actual_successes":36,"cross_lane_checksum_fresh_equal":True,"rows":90,"transcript":NATIVE_STDOUT},
         "different exact retained actual native execution scope")
    for tag,key in (("profile","profile"),("cache","cache"),("native-build","build")):
        q=r["toolchain"][key]
        need(q=={"status":0,"stdout":pin(out[tag+".stdout"]),"stderr":pin(out[tag+".stderr"])},"different actual prior native build stage stream custody")
    return r,out

def reproduce_inputs(ns,writer,stage,private,r,out):
    leaf,physical_rows=ns["writer_records"](Path(writer));rows,inventory=ns["plan_inputs"](stage,private,leaf,physical_rows)
    need((stage/"PLAN.json").read_bytes()==out["PLAN.json"] and physical_rows==r["physical_original_records"] and inventory==r["synthetic_input_pins"],"different exact re-created immutable native input roster/plan")
    need(ns["verify_native"](rows,out["native.stdout"])==r["observations"],"different exact native independent plan/routing oracle")
    return rows,inventory

def github_source(root,commit,relative,pins):
    q=Path(root);need(q.is_absolute() and q.resolve(strict=True)==q and q.is_dir(),"different pinned source root")
    # Fresh read-only source custody only; no checkout execution.
    def git(*args):
        x=subprocess.run(["git","--no-replace-objects","-C",str(q),*args],capture_output=True,check=False)
        need(x.returncode==0 and not x.stderr,"different pinned source git response")
        return x.stdout
    need(git("rev-parse","HEAD").strip().decode()==commit and git("status","--porcelain=v1","--untracked-files=all")==b"","different clean durable source commit")
    out={}
    for name,(n,h) in pins.items():
        raw=physical(q/relative/name).read_bytes()
        need(pin(raw)=={"bytes":n,"sha256":h} and git("rev-parse","HEAD:"+relative+"/"+name).strip().decode()==git_blob(raw),"different exact durable source bytes: "+name)
        out[name]=raw
    return out

def common_assets(decoder,strip,split):
    for name in RUNTIME_NAMES:
        need(decoder["decoder/"+name]==strip[name]==split[name],"different shared generated runtime asset: "+name)
    dr=json.loads(decoder["decoder/decoder-fragment.json"]);rr=json.loads(decoder["reset/reset-fragment.json"]);sr=json.loads(strip["endian-read-fragment.json"])
    need(dr["rust_symbol"]=="s_1_g_decodeLeafValuePtrSummary" and dr["rust_sha256"]==sha(decoder["decoder/decoder.rs"]) and dr["rust_types_sha256"]==sha(decoder["decoder/go_memory_types.rs"]) and dr["cut_trait_sha256"]==sha(decoder["decoder/go_root_observation_abi.rs"]) and
         rr["rust_symbol"]=="s_1_g_Reset" and rr["rust_sha256"]==sha(decoder["reset/reset.rs"]) and rr["rust_types_sha256"]==sha(decoder["reset/old-types.rs"]) and
         sr["rust_symbol"]=="s_1_g_stripFrameSummaryTrailerBytes" and sr["rust_sha256"]==sha(strip["method.rs"]) and sr["rust_types_sha256"]==sha(strip["go_memory_types.rs"]),
         "different actual generated source/ABI receipt custody")
    need(all(x["startup_authority"] is False and x["application_authority"] is False for x in (dr,rr,sr)),"different generated private fragment authority")
    # Split receipt independently verified only after actual C emitted source.
    return dr,rr,sr

def verify_depinfo(path,output,sources,externs=()):
    # The compiler is invoked with explicit absolute source and extern
    # paths and canonical crate-name/out-dir output. Authenticate its
    # actual make-style dependency evidence; no extra compile/run.
    raw=physical(path).read_bytes()
    need(0<len(raw)<=256<<10,"different bounded actual Rust dep-info")
    text=raw.decode("utf-8").replace("\\\n"," ")
    source_set={physical(x) for x in sources};extern_set={physical(x) for x in externs}
    output=physical(output);allowed_targets=source_set|extern_set|{path,output}
    def resolve(token):
        need(token and "\\" not in token and not token.startswith("#"),"unregistered Rust dep-info token")
        p=Path(token);p=p if p.is_absolute() else path.parent/p
        return p.resolve(strict=True)
    observed=set();seen_outputs=set();seen_extern=set();first_rule=None
    for line in text.splitlines():
        if not line.strip():continue
        left,sep,right=line.partition(":")
        need(sep==":" and left.strip(),"different actual Rust dep-info row")
        target_tokens=left.split();targets={resolve(x) for x in target_tokens}
        need(len(targets)==len(target_tokens) and targets and targets<=allowed_targets,"different actual Rust dep-info output/source target")
        dep_tokens=right.split();dep={resolve(x) for x in dep_tokens}
        need(len(dep)==len(dep_tokens),"duplicate actual Rust dep-info prerequisite")
        if not dep:
            need(targets<=source_set|extern_set,"unexpected empty actual Rust build target")
            continue
        need(targets<={path,output} and not (targets&seen_outputs) and source_set<=dep<=source_set|extern_set,
             "different exact actual Rust compilation source prerequisites")
        if first_rule is None:first_rule=dep
        need(dep==first_rule,"different actual output/dep-info prerequisite rules")
        observed|=dep;seen_outputs|=targets;seen_extern|=(dep&extern_set)
    need(seen_outputs=={path,output} and source_set<=observed<=source_set|extern_set,
         "missing actual generated crate link/source dep-info")
    return {"bytes":len(raw),"sha256":sha(raw),"target":output.name,
            "sources":sorted(x.name for x in source_set),"externs_seen":sorted(x.name for x in seen_extern),
            "externs_explicit":sorted(x.name for x in extern_set)}

def linker_path(private):
    tools={};p=private/"linker-tools";p.mkdir()
    for name in ("cc","ld","as","gcc","ar","nm","ranlib","strip","objcopy"):
        found=shutil.which(name)
        if found is None and name not in ("cc","ld","as"):continue
        need(found is not None,"missing actual linker tool: "+name)
        actual=physical(Path(found).resolve(strict=True))
        need(os.access(actual,os.X_OK),"different actual linker executable")
        (p/name).symlink_to(actual)
        tools[name]={"path":str(actual),**pin(actual.read_bytes())}
    need(shutil.which("go",path=str(p)) is None and all(shutil.which(name,path=str(p))==str(p/name) for name in ("cc","ld","as")),"different Go-free direct Rust linker PATH")
    return p,tools

def run(args,cwd,env,timeout):
    return subprocess.run([str(x) for x in args],cwd=cwd,env=env,check=False,capture_output=True,timeout=timeout)
def save(stage,name,result):
    put(stage/(name+".stdout"),result.stdout);put(stage/(name+".stderr"),result.stderr)
    return {"status":result.returncode,"stdout":pin(result.stdout),"stderr":pin(result.stderr)}
def execute_record(stage,name,args,cwd,env,timeout):
    req=(json.dumps({"argv":[str(x) for x in args],"cwd":str(cwd),"environment":env},sort_keys=True,separators=(",",":"))+"\n").encode()
    put(stage/(name+".request.json"),req)
    result=run(args,cwd,env,timeout)
    return result,{"request":pin(req),**save(stage,name,result)}
def plan_cases(rows,private):
    need(len(rows)==90,"different exact native plan count")
    out=[]
    for r in rows:
        # JSON strings here are known ASCII and fixed physical labels/path,
        # not arbitrary source interpolation.
        need(set(r)=={"label","path","offset","hint","grouped","mmap","verify","destination","expect_class","expect_found","expect_mmap_hit"} and
             re.fullmatch(r"[a-zA-Z0-9_/-]+",r["label"]) is not None and
             (r["path"]=="" or re.fullmatch(r"input/[a-z-]+[.]log",r["path"]) is not None) and
             r["destination"] in ("nil","fresh","reuse","seed") and r["expect_class"] in ("nil","corrupt","eof","nil-file-fresh","nil-dst-fresh") and
             type(r["offset"]) is int and 0<=r["offset"]<=65536 and type(r["hint"]) is int and 0<=r["hint"]<=65536 and
             all(type(r[k]) is bool for k in ("grouped","mmap","verify","expect_found","expect_mmap_hit")),"different bounded authenticated case row")
        requests=[]
        if r["path"] and not r["mmap"] and r["grouped"] and r["offset"]>=4:
            start=r["offset"]-4;requests=[(start,32)]
            raw=physical(private/r["path"]).read_bytes()
            suffix=r["label"].rsplit("/",1)[-1]
            # Exact source path joins: header/flag/hint/frame/early EOF stop
            # after header; only selected valid/read-delimiter cases reach
            # trailer length, and only nonzero bounded widths reach trailer.
            # These are independent expected logical hand ReadAt requests,
            # not a claim of directly observed native syscall offsets.
            if r["expect_found"] or suffix in ("actual-nil-dst","synthetic-zero-trailer","synthetic-wide-trailer","synthetic-bad-inner-crc"):
                end=start+20+int.from_bytes(raw[start+16:start+20],"little")
                need(4<=end<=len(raw),"different exact independent delimiter extent")
                requests.append((end-4,4))
                if suffix not in ("synthetic-zero-trailer","synthetic-wide-trailer"):
                    width=int.from_bytes(raw[end-4:end],"little")
                    need(0<width<=end-4,"different exact independent trailer extent")
                    requests.append((end-4-width,width))
        request_rust="&["+",".join("("+str(a)+","+str(b)+")" for a,b in requests)+"]"
        out.append("Case{label:"+json.dumps(r["label"])+",path:"+json.dumps(r["path"])+",offset:"+str(r["offset"])+",hint:"+str(r["hint"])+
                   ",grouped:"+str(r["grouped"]).lower()+",mmap:"+str(r["mmap"]).lower()+",verify:"+str(r["verify"]).lower()+",dst:"+json.dumps(r["destination"])+
                   ",cls:"+json.dumps(r["expect_class"])+",found:"+str(r["expect_found"]).lower()+",hit:"+str(r["expect_mmap_hit"]).lower()+",requests:"+request_rust+"},")
    return "\n".join(out)

def compile_and_run(stage,private,rustc,groups,expected):
    # Every actual compile invokes the same pinned direct rustc executable;
    # no Cargo, config inference, package resolution, Go, or source compiler.
    link,tools=linker_path(private)
    home=private/"rust-home";home.mkdir();tmp=private/"rust-tmp";tmp.mkdir()
    env={"PATH":str(link),"HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC"}
    version,v=execute_record(stage,"rust-version",[rustc,"--version","--verbose"],private,env,30)
    need(version.returncode==0 and not version.stderr and version.stdout.startswith(b"rustc 1.93.1 ") and b"host: x86_64-unknown-linux-gnu" in version.stdout,"different actual direct Rust toolchain")
    roots={}
    for name,files in groups.items():
        root=private/(name+"-source");root.mkdir();roots[name]=root
        for path,raw in files.items():put(root/path,raw)
    dependencies={"decoder":(),"reset":("decoder",),"strip":("decoder",),"split":("decoder",),"driver":("decoder","reset","strip","split")}
    crate_names={"decoder":"decoder_types_runtime","reset":"reset_adapter","strip":"strip_adapter","split":"split_adapter","driver":"driver"}
    compile_sources={
        "decoder":{"lib.rs","decoder.rs","go_memory_types.rs","go_root_observation_abi.rs",*RUNTIME_NAMES},
        "reset":{"lib.rs","reset.rs"},
        "strip":{"lib.rs","method.rs","go_memory_types.rs"},
        "split":{"lib.rs","split.rs","go_root_observation_abi.rs"},
        "driver":{"main.rs","file_adapter.rs","summary_abi.rs"},
    }
    builds={};runs={};deps={};binaries={};dep_specs={};actual_calls={};output_paths={}
    for label,opt in (("debug","0"),("release","3")):
        d=private/("rust-"+label);d.mkdir()
        outputs={}
        common=[rustc,"--edition=2021","-C","opt-level="+opt]
        for role in ("decoder","reset","strip","split","driver"):
            name=crate_names[role];entry="main.rs" if role=="driver" else "lib.rs"
            p=d/(name if role=="driver" else "lib"+name+".rlib")
            key=label+"-"+role
            args=[*common,"--crate-name",name,"--emit=link,dep-info","--out-dir",d]
            if role!="driver":args.append("--crate-type=rlib")
            externs=[]
            for dep in dependencies[role]:
                prior=outputs[dep];externs.append(prior);args.extend(["--extern",crate_names[dep]+"="+str(prior)])
            if externs:args.extend(["-L","dependency="+str(d)])
            args.append(roots[role]/entry)
            need(not p.exists() and not (d/(name+".d")).exists(),"different fresh direct Rust compilation target")
            build,builds[key]=execute_record(stage,"build-"+key,args,d,env,180);need(build.returncode==0,"actual generated Rust direct compile refused "+key)
            binaries[key]=pin(physical(p).read_bytes());outputs[role]=p;output_paths[key]=p
            dep=d/(name+".d");dep_specs[key]=(dep,p,[roots[role]/q for q in sorted(compile_sources[role])],externs)
            deps[key]=verify_depinfo(*dep_specs[key]);put(stage/(key+".d"),dep.read_bytes())
        exe=outputs["driver"];calls_path=stage/(label+"-calls.json");result,runs[label]=execute_record(stage,"run-"+label,[exe,calls_path],private,env,120)
        need(result.returncode==0 and not result.stderr and result.stdout==expected,"different actual bounded File hybrid native parity "+label)
        raw=physical(calls_path).read_bytes();actual=json.loads(raw)
        need(actual=={"split":26,"strip":26,"decode":44,"reset":36,"inner_crc":40,"decoder_new_error":4,"logical_positional_requests":88},"different exact observed generated call/actual logical IO census "+label)
        actual_calls[label]={"observed":actual,"receipt":pin(raw)}
    need(all(verify_depinfo(*spec)==deps[k] for k,spec in dep_specs.items()) and all(pin(physical(path).read_bytes())==binaries[k] for k,path in output_paths.items()),"different exact linked Rust source/binary evidence after runtime")
    need(all((link/name).resolve(strict=True)==Path(row["path"]) and pin(physical(row["path"]).read_bytes())=={k:row[k] for k in ("bytes","sha256")} for name,row in tools.items()),"different Go-free linker tool custody after runtime")
    for role,files in groups.items():
        for path,raw in files.items():need(physical(roots[role]/path).read_bytes()==raw,"different unchanged exact generated/caller source bytes")
    return {"version":v,"linker_tools":tools,"builds":builds,"runs":runs,"direct_rustc_dep_info":deps,"binaries":binaries,"actual_generated_call_and_io_census":actual_calls}

def record_owner(row):
    # Checked record JSON omits the owner for anonymous underlying
    # struct records only. Never infer an owner for a missing named type.
    name=row.get("go_type")
    need(isinstance(name,str) and bool(name),"different exact checked record type")
    if "go_owner" not in row:
        need(name.startswith("struct{") and name.endswith("}"),"missing checked owner on named record")
        return ""
    owner=row["go_owner"]
    need(isinstance(owner,str) and bool(owner) and name.startswith(owner+"."),"different exact checked named record owner")
    return owner

def verify_shared_aliases(decoder,dr,rr):
    old={x["rust_name"]:x for x in rr["records"]};new={x["rust_name"]:x for x in dr["records"]}
    aliases=json.loads(decoder["reset/alias-map.json"])
    need(len(aliases)==6 and len(old)==6 and len({x["old_rust_name"] for x in aliases})==len({x["new_rust_name"] for x in aliases})==6,
         "different complete actual Reset nominal alias roster")
    mapping={x["old_rust_name"]:x["new_rust_name"] for x in aliases}
    need(set(mapping)==set(old),"different exact all original Reset record aliases")
    def normalized(t):
        def field(m):
            key=m.group(1);need(key in mapping,"different unproved Reset field reference")
            return "crate::go_memory_types::"+mapping[key]
        return re.sub(r"crate::go_memory_types::(Record_[0-9]+)",field,t)
    for a in aliases:
        l=old[a["old_rust_name"]];r=new[a["new_rust_name"]]
        need((record_owner(l),l["go_type"],l["rust_sha256"])==(a["go_owner"],a["go_type"],a["old_record_sha256"]) and
             (record_owner(r),r["go_type"],r["rust_sha256"])==(a["go_owner"],a["go_type"],a["new_record_sha256"]) and len(l["fields"])==len(r["fields"]),
             "different exact Go checked nominal/underlying alias identity")
        for x,y in zip(l["fields"],r["fields"]):
            need({**x,"rust_type":normalized(x["rust_type"])}==y,"different exact checked field ordinal/name/type alias")
    summary="*treedb.dev/internal/valuelog.LeafFrameValuePtrSummary";err={"go_type":"error","rust_type":"crate::go_interface::InterfaceValue"}
    need(rr["receiver"]["go_type"]==summary and rr["params"]==rr["results"]==[] and dr["params"]==[
           {"go_type":"uint8","rust_type":"u8"},{"go_type":"[]byte","rust_type":"crate::go_memory::Slice<u8>"},
           {"go_type":summary,"rust_type":normalized(rr["receiver"]["rust_type"])}] and dr["results"]==[err] and dr["caller_error_abi"]==err and
         rr["receiver"]["rust_type"]=="crate::go_memory::Ptr<crate::go_memory_types::Record_3>" and mapping["Record_3"]=="Record_5",
         "different actual shared typed generated root/receiver ABI")
    lib=decoder["reset/lib.rs"].decode()
    for k,v in mapping.items():
        need(lib.count("pub type "+k+" = decoder_types_runtime::go_memory_types::"+v+";")==1,"different actual exact Reset alias source")
    return aliases

def owner_controls(decoder,dr,rr):
    # The actual retained anonymous records above are the positive
    # omitempty cases. Named owner erasure must still fail independently.
    adverse=copy.deepcopy(rr);named=next(x for x in adverse["records"] if x["rust_name"]=="Record_3")
    need("go_owner" in named,"different actual named owner control")
    del named["go_owner"]
    try:verify_shared_aliases(decoder,dr,adverse)
    except ValueError as e:need(str(e)=="missing checked owner on named record","different named alias owner negative")
    else:raise ValueError("missing named Reset owner accepted")
    adverse=copy.deepcopy(dr);named=next(x for x in adverse["records"] if x["rust_name"]=="Record_5")
    need("go_owner" in named,"different actual named stable ABI owner control")
    del named["go_owner"]
    try:stable_summary_abi(adverse)
    except ValueError as e:need(str(e)=="missing checked owner on named record","different named facade owner negative")
    else:raise ValueError("missing named decoder owner accepted")
    return {"missing_named_reset_owner_refused":True,"missing_named_decoder_owner_refused":True}

def stable_summary_abi(dr):
    wanted={"Summary":("treedb.dev/internal/valuelog","treedb.dev/internal/valuelog.LeafFrameValuePtrSummary"),
            "Entry":("treedb.dev/internal/valuelog","treedb.dev/internal/valuelog.LeafFrameValuePtrEntry"),
            "ValuePtr":("treedb.dev/engine/page","treedb.dev/engine/page.ValuePtr")}
    lines=["// Authenticated stable hand boundary. Transient generated record IDs are confined to this linkage module.",
           "pub use decoder_types_runtime::go_memory::{Ptr,Slice};",
           "pub use decoder_types_runtime::go_interface::InterfaceValue;"]
    for stable,identity in wanted.items():
        rows=[x for x in dr["records"] if (record_owner(x),x["go_type"])==identity]
        need(len(rows)==1 and re.fullmatch(r"Record_[0-9]+",rows[0]["rust_name"]),"different exact stable checked nominal identity")
        lines.append("pub type "+stable+" = decoder_types_runtime::go_memory_types::"+rows[0]["rust_name"]+";")
    return ("\n".join(lines)+"\n").encode()

def actual_trailer_logical(leaf,record):
    # Direct independent bounded parse of the exact previously authenticated
    # original summary format, no Go/native or generated decoder execution.
    start=record["offset"];end=start+record["record_bytes"];body=leaf[start+20:end];k=record["k"]
    need(k==1 and len(body)>4 and body[2]==k,"different exact selected authentic frame k")
    extent=struct.unpack_from("<I",body,len(body)-4)[0];plain=body[-4-extent:-4]
    need(pin(plain)==record["trailer"] and len(plain)>=8 and plain[0]==1 and zlib.crc32(plain[:-4])==struct.unpack_from("<I",plain,len(plain)-4)[0],
         "different authentic summary trailer bytes/CRC")
    end=len(plain)-4;entry_count=plain[1];distinct_count=struct.unpack_from("<H",plain,2)[0];off=4
    need(0<entry_count<=k and distinct_count>0 and off+4*distinct_count<=end,"different authentic summary counts")
    ids=list(struct.unpack_from("<"+"I"*distinct_count,plain,off));off+=4*distinct_count
    need(all(x&0x80000000 for x in ids) and all(a<b for a,b in zip(ids,ids[1:])),"different authentic ordered distinct file IDs")
    entries=[];arena=[];prev=-1
    for _ in range(entry_count):
        need(off+3<=end,"different authentic entry header extent")
        sub=plain[off];cnt=struct.unpack_from("<H",plain,off+1)[0];off+=3
        need(prev<sub<k and cnt>0 and off+cnt*14<=end,"different authentic ordered subindex/count/extent")
        prev=sub;ptrs=[]
        for _ in range(cnt):
            idx,offset,length=struct.unpack_from("<HQI",plain,off);off+=14
            need(idx<len(ids),"different authentic file index")
            ptrs.append({"Offset":offset,"Length":length,"FileID":ids[idx]})
        entries.append({"SubIndex":sub,"Ptrs":ptrs});arena.extend(ptrs)
    need(off==end and len(entries)==entry_count and len(ids)==distinct_count,"different complete authentic logical summary extent")
    return {"K":k,"IDs":ids,"Entries":entries,"Arena":arena}

def observed_logical(s):
    need(isinstance(s,dict) and set(s)=={"Nil","K","IDs","Entries","Arena"} and s["Nil"] is False and type(s["K"]) is int and s["K"]==1,"different retained successful native summary role")
    def rows(d):
        need(isinstance(d,dict) and set(d)=={"Nil","Len","Cap","Rows"} and d["Nil"] is False and
             type(d["Len"]) is int and type(d["Cap"]) is int and isinstance(d["Rows"],list) and d["Len"]==len(d["Rows"]) and 0<=d["Len"]<=d["Cap"],
             "different retained native descriptor row census")
        return d["Rows"]
    def pointers(d):
        out=rows(d)
        need(all(isinstance(x,dict) and set(x)=={"Offset","Length","FileID"} and all(type(x[n]) is int and 0<=x[n]<(1<<(64 if n=="Offset" else 32)) for n in x) for x in out),
             "different retained native pointer row shape")
        return out
    ids=rows(s["IDs"]);need(all(type(x) is int and 0<=x<1<<32 for x in ids),"different retained native ID row shape")
    entries=[]
    for row in rows(s["Entries"]):
        need(isinstance(row,dict) and set(row)=={"SubIndex","Ptrs"} and type(row["SubIndex"]) is int and 0<=row["SubIndex"]<=255,"different retained native entry row")
        entries.append({"SubIndex":row["SubIndex"],"Ptrs":pointers(row["Ptrs"])})
    return {"K":s["K"],"IDs":ids,"Entries":entries,"Arena":pointers(s["Arena"])}

def verify_native_logical(rows,actual,expected,physical_rows):
    need(len(rows)==len(actual)==90,"different exact retained native case extent")
    by_offset={r["caller_constructed_pointer_offset"]:(i,r) for i,r in enumerate(physical_rows)}
    counts={"fresh":0,"reuse":0,"omitted":0}
    for plan,row in zip(rows,actual):
        need(plan["label"]==row["Label"] and row["Found"] is plan["expect_found"],"different exact retained native case identity")
        if not row["Found"]:continue
        need(plan["path"]=="input/authentic.log" and plan["grouped"] is True and plan["offset"] in by_offset,"different retained authentic successful pointer")
        i,record=by_offset[plan["offset"]]
        if plan["label"].endswith("/actual-omitted-hint"):
            role="omitted";need(i==0 and plan["hint"]==0,"different exact omitted hint case")
        else:
            m=re.search(r"/actual-([0-3])/(fresh|reuse)$",plan["label"]);need(m is not None and int(m.group(1))==i and plan["hint"]==record["caller_constructed_grouped_length_hint"],"different exact hinted source case")
            role=m.group(2)
        counts[role]+=1
        need(observed_logical(row["After"])==expected[i],"different exact retained native logical summary: "+role)
    need(counts=={"fresh":16,"reuse":16,"omitted":4},"different complete exact native successful comparison roster")
    return counts

def native_logical_proof(private,prior,rows,out):
    leaf=physical(private/"input/authentic.log").read_bytes();records=prior["physical_original_records"]
    expected=[actual_trailer_logical(leaf,r) for r in records]
    actual=[json.loads(x) for x in out["native.stdout"].splitlines()]
    counts=verify_native_logical(rows,actual,expected,records)
    def adverse(role,mutate):
        copied=copy.deepcopy(actual)
        row=next(x for x in copied if x["Found"] and (x["Label"].endswith("/"+role) if role in ("fresh","reuse") else x["Label"].endswith("/actual-omitted-hint")))
        mutate(row["After"])
        try:verify_native_logical(rows,copied,expected,records)
        except ValueError as e:need(str(e)=="different exact retained native logical summary: "+role,"different exact logical negative boundary")
        else:raise ValueError("incorrect native summary logical control accepted")
        return True
    def stale_reuse(s):s["IDs"]["Rows"][0]^=1
    def wrong_omitted(s):s["Entries"]["Rows"][0]["Ptrs"]["Rows"][0]["Length"]^=1
    def empty_fresh(s):s["IDs"]["Rows"]=[];s["IDs"]["Len"]=0
    return {"actual_success_rows":sum(counts.values()),"role_counts":counts,"logical_scope_excludes_capacity_but_raw_transcript_includes_it":True,
            "physical_records":[{"record_offset":r["offset"],"ids":len(v["IDs"]),"entries":len(v["Entries"]),"pointers":len(v["Arena"]),
             "logical_sha256":sha(json.dumps(v,sort_keys=True,separators=(",",":")).encode())} for r,v in zip(records,expected)],
            "copied_controls":{"stale_reused_id":adverse("reuse",stale_reuse),"wrong_omitted_hint_pointer":adverse("omitted",wrong_omitted),"wrong_fresh_distinct_count":adverse("fresh",empty_fresh)}}

def split_artifact(path):
    p=physical(path);raw=p.read_bytes()
    need(len(raw)==SPLIT[1] and sha(raw)==SPLIT[2],"different exact retained generated Split artifact ZIP")
    roots={"RESULT.json","diagnostics.json",*{tag+"."+ext for tag in ("profile","cache","go-list","translate") for ext in ("stdout","stderr")}}
    wanted=roots|{"fragment-assets/"+n for n in SPLIT_SOURCE_PINS}
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        infos=z.infolist();need(len(infos)<=len(wanted)+1,"different exact retained Split ZIP roster")
        by={};total=0;out={}
        for x in infos:
            n=x.filename;q=PurePosixPath(n);mode=x.external_attr>>16
            need(n and n not in by and not q.is_absolute() and ".." not in q.parts and "\\" not in n and not x.flag_bits&1 and 0<=x.file_size<=16<<20,"different regular bounded retained Split ZIP member")
            if x.is_dir():need(n=="fragment-assets/" and stat.S_IFMT(mode) in (0,stat.S_IFDIR),"different Split ZIP directory")
            else:need(n in wanted and stat.S_IFMT(mode) in (0,stat.S_IFREG),"different Split ZIP file")
            by[n]=x;total+=x.file_size;need(total<=32<<20,"different bounded retained Split archive total")
            if not x.is_dir():out[n]=z.read(x);need(len(out[n])==x.file_size,"different exact Split ZIP member extent")
        need(set(out)==wanted,"different exact Split archive file roster")
    need(sha(out["RESULT.json"])==SPLIT_RESULT_SHA and pin(out["diagnostics.json"])==SPLIT_DIAG,"different exact retained Split result/diagnostics")
    data={n:out["fragment-assets/"+n] for n in SPLIT_SOURCE_PINS}
    for n,(size,digest) in SPLIT_SOURCE_PINS.items():need(pin(data[n])=={"bytes":size,"sha256":digest},"different generated Split asset: "+n)
    result=json.loads(out["RESULT.json"]);diag=json.loads(out["diagnostics.json"]);sr=json.loads(data["split-fragment.json"])
    need(result["schema"]=="rg-fresh-original-valuelog-summary-split-root-fragment/v1" and result["outcome"]=="original_summary_split_tuple_private_root_fragment_rendered_no_execution" and
         result["native_original_executed"] is False and result["rust_application_built_or_executed"] is False and result["compiler_stage"]=="source" and
         result["diagnostics_bytes"]==SPLIT_DIAG["bytes"] and result["diagnostics_sha256"]==SPLIT_DIAG["sha256"],
         "different prior actual Split source-only outcome")
    summary=result["archive_admission"]["focused_source_calls"];fragment=summary["root_fragment"]
    checked=diag["archive_source_admission"]["diagnostic_checked_source"]["focused_source_calls"];obs=checked["root_observation"]
    need(diag["schema"]=="go2rust-typed-ir-diagnostics/v1" and diag["stage"]=="source" and diag["status"]=="failed" and diag["graph_state"]=="not_built" and diag["functions"]==[] and
         checked["complete_root_cut_census"] is True and obs["status"]=="local_ir_observed" and obs["fragment"]["status"]=="fragment_rendered" and obs["fragment"]["receipt"]==sr and
         summary["complete"] is True and summary["root_observation"]["verified_cfg"] is True and fragment["status"]=="fragment_rendered" and
         fragment["generated_files"]=={n:pin(raw) for n,raw in data.items()} and fragment["manifest_sha256"]==sha(data["split-fragment.json"]) and
         fragment["rust_sha256"]==sha(data["split.rs"]) and fragment["cut_trait_sha256"]==sha(data["go_root_observation_abi.rs"]) and
         bool(fragment["receipt_controls"]) and all(x is True for x in fragment["receipt_controls"].values()),
         "different exact prior checked Split root/rendered receipt join")
    need(sr["schema"]=="go2rust-focused-root-observation-fragment/v1" and sr["rust_symbol"]=="s_1_g_splitFrameSummaryTrailer" and sr["rust_fragment"].encode()==data["split.rs"] and
         sr["cut_trait_rust"].encode()==data["go_root_observation_abi.rs"] and sr["rust_types"]=="" and sr["rust_types_sha256"]==sha(b"") and sr["records"]==[] and
         sr["mutable_formal_index"]==-1 and sr["caller_error_source"]=="ErrCorrupt" and sr["caller_error_parameter"]=="_g_observed_caller_error" and sr["caller_error_loads"]==1 and
         all(sr[k] is False for k in ("startup_authority","application_authority","provider_authority","cut_implementation_authority","execution_authority")),
         "different exact generated Split root/caller-owned error authority")
    files={x["path"]:x for x in sr["runtime_sources"]}
    need(len(files)==len(sr["runtime_sources"])==len(RUNTIME_NAMES) and set(files)==set(RUNTIME_NAMES),"different complete generated Split runtime asset roster")
    for n,row in files.items():need(row["sha256"]==sha(data[n]) and row["source"].encode()==data[n],"different actual generated Split embedded runtime source")
    return sr,data,{"result_sha256":SPLIT_RESULT_SHA,"diagnostics":SPLIT_DIAG,"root_fragment":fragment}

def join_split_strip(split,strip):
    def abi(g,r):return {"go_type":g,"rust_type":r}
    sl=abi("[]byte","crate::go_memory::Slice<u8>");u8=abi("byte","u8");err=abi("error","crate::go_interface::InterfaceValue")
    need(split["params"]==[sl,abi("int","i64"),u8] and split["results"]==[sl,sl,err] and strip["params"]==[sl,u8] and strip["results"]==[sl,sl,err] and
         split["caller_error_abi"]==strip["caller_error_abi"]==err and strip["caller_error_parameter"]=="_g_focused_caller_error",
         "different exact Split/Strip tuple caller ABI")
    cuts=split["cuts"];need(len(cuts)==1,"different actual direct Split cut roster")
    c=cuts[0];need(c["rust_name"]=="cut_g_stripFrameSummaryTrailerBytes_e25a218b35a242c3" and c["declaration"]==strip["declaration"] and
         c["stable_cut_key"]==strip["declaration"]["id"] and c["source"]["target"]==c["stable_cut_key"] and c["calls"]==1 and c["params"]==strip["params"] and c["results"]==strip["results"] and
         c["needs_independent_implementation"] is True and c.get("receiver") is None,
         "different exact actual direct generated Strip source/identity/tuple cut join")
    return {"stable_cut_key":c["stable_cut_key"],"exact_checked_declaration":c["declaration"],"rust_name":c["rust_name"],"params":c["params"],"results":c["results"],"caller_error_stable_selected_scope":True}

STRIP_LIB="// Authored linkage only. Exact generated strip method.rs and\n// go_memory_types.rs are copied at their separately authenticated hashes;\n// every runtime module below is byte-equal between strip and decoder source\n// receipts and is linked from the common decoder crate rather than forked.\n#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]\nextern crate decoder_types_runtime;\npub use decoder_types_runtime::{go_memory,go_callable,go_interface,go_interface_std,go_fmt_scalar};\npub mod go_memory_types;\npub mod method;\n".encode()
SPLIT_LIB="// Authored common-runtime linkage only. Exact generated split.rs and trait\n// are retained unmodified. No nominal type module exists in this receipt.\n#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]\nextern crate decoder_types_runtime;\npub use decoder_types_runtime::{go_memory,go_callable,go_interface,go_interface_std,go_fmt_scalar};\npub mod go_root_observation_abi;\npub mod split;\n".encode()
FILE_ADAPTER="// Authored bounded function-level File I/O adapter, not generated File code.\n// Selected sealed read-only local fixture only. The generated split and decoder\n// are injected at their stable typed function boundary. No crypto provider.\nuse std::fs::File;\nuse std::io;\nuse std::os::fd::AsRawFd;\nuse std::os::unix::fs::FileExt;\nuse std::path::Path;\nuse std::ffi::c_void;\nuse std::cell::RefCell;\nuse crate::summary_abi::{Ptr,Slice,Summary,InterfaceValue};\n\nconst MAX_FILE:usize=65536;\nconst HEADER:usize=20;\nconst FRAME:usize=12;\nconst CRC_PREFIX:u64=4;\nconst GROUPED:u32=0x40000000;\nconst GROUPED_HINT:u32=0x007fffff;\nconst FRAME_SUMMARY:u8=4;\nconst FRAME_ENCRYPTED:u8=2;\nconst PROT_READ:i32=1;\nconst MAP_PRIVATE:i32=2;\n\nunsafe extern \"C\"{\n    fn mmap(addr:*mut c_void,len:usize,prot:i32,flags:i32,fd:i32,offset:i64)->*mut c_void;\n    fn munmap(addr:*mut c_void,len:usize)->i32;\n}\nstruct ReadMap{ptr:*mut c_void,len:usize}\nimpl ReadMap{\n    fn new(file:&File,len:usize)->io::Result<Self>{\n        if len==0||len>MAX_FILE{return Err(io::Error::other(\"unqualified mapping extent\"))}\n        // Linux amd64 bounded read-only private mapping of this exact owned\n        // immutable fixture file. No writes, remaps or independently reopened fd.\n        let ptr=unsafe{mmap(std::ptr::null_mut(),len,PROT_READ,MAP_PRIVATE,file.as_raw_fd(),0)};\n        if ptr as isize == -1{return Err(io::Error::last_os_error())}\n        if ptr.is_null(){let _=unsafe{munmap(ptr,len)};return Err(io::Error::other(\"unqualified null mapping address\"))}\n        Ok(Self{ptr,len})\n    }\n    fn bytes(&self)->&[u8]{unsafe{std::slice::from_raw_parts(self.ptr.cast(),self.len)}}\n}\nimpl Drop for ReadMap{fn drop(&mut self){assert_eq!(unsafe{munmap(self.ptr,self.len)},0)}}\npub struct OwnedReadFile{map:Option<ReadMap>,file:File,len:usize,requests:RefCell<Vec<(usize,usize)>>}\nimpl OwnedReadFile{\n    pub fn open(path:&Path,mapped:bool)->io::Result<Self>{\n        let file=File::open(path)?;let meta=file.metadata()?;\n        if !meta.file_type().is_file()||meta.len()>MAX_FILE as u64{return Err(io::Error::other(\"unqualified readonly File fixture\"))}\n        let len=meta.len() as usize;let map=if mapped{Some(ReadMap::new(&file,len)?)}else{None};\n        Ok(Self{map,file,len,requests:RefCell::new(Vec::new())})\n    }\n    pub fn positional_requests(&self)->Vec<(usize,usize)>{self.requests.borrow().clone()}\n    fn map_range(&self,lo:usize,hi:usize)->Option<&[u8]>{\n        if lo>hi||hi>self.len{return None}\n        self.map.as_ref()?.bytes().get(lo..hi)\n    }\n    fn read_at(&self,at:usize,count:usize)->Result<Vec<u8>,HandFault>{\n        if count>MAX_FILE||at.checked_add(count).is_none(){return Err(HandFault::OutsideScope)}\n        // Exact original positional reads. A short actual read is EOF; do\n        // not manufacture bytes or reopen the file.\n        self.requests.borrow_mut().push((at,count));\n        let mut out=vec![0;count];let mut i=0;\n        while i<count{\n            match self.file.read_at(&mut out[i..],(at+i) as u64){\n                Ok(0)=>return Err(HandFault::Eof),\n                Ok(n)=>i+=n,\n                Err(e) if e.kind()==io::ErrorKind::Interrupted=>continue,\n                Err(_)=>return Err(HandFault::OutsideScope),\n            }\n        }\n        Ok(out)\n    }\n}\n#[derive(Clone,Copy)]pub struct ConstructedPointer{pub offset:u64,pub length:u32}\n#[derive(Clone,Copy)]pub enum HandFault{Corrupt,Eof,OutsideScope}\npub trait SummaryCodec{\n    fn corrupt(&self)->InterfaceValue;\n    fn eof(&self)->InterfaceValue;\n    fn new_error(&self,text:&[u8])->InterfaceValue;\n    fn split(&self,body:Slice<u8>,prefix:i64,flags:u8)->(Slice<u8>,Slice<u8>,InterfaceValue);\n    fn decode(&self,k:u8,plain:Slice<u8>,dst:Ptr<Summary>)->InterfaceValue;\n}\npub struct ReadObservation{pub found:bool,pub error:InterfaceValue,pub mmap_hits:u64}\nfn done(found:bool,error:InterfaceValue,mmap_hits:u64)->ReadObservation{ReadObservation{found,error,mmap_hits}}\nfn fail(c:&impl SummaryCodec,why:HandFault)->ReadObservation{\n    match why{HandFault::Corrupt=>done(false,c.corrupt(),0),HandFault::Eof=>done(false,c.eof(),0),HandFault::OutsideScope=>panic!(\"outside selected sealed original File fixture scope\")}\n}\nfn header(h:&[u8],hint:usize)->Result<Option<usize>,HandFault>{\n    if h.len()!=HEADER||h[4]!=1{return Err(HandFault::Corrupt)}\n    if h[5]&1==0{return Ok(None)}\n    let n=u32::from_le_bytes(h[16..20].try_into().unwrap()) as usize;\n    // Larger sizes are deliberately outside this exact bounded evidence\n    // profile, not a general original MaxRecordSize implementation.\n    if n>MAX_FILE-HEADER{return Err(HandFault::OutsideScope)}\n    if hint!=0&&hint!=HEADER-4+n{return Err(HandFault::Corrupt)}\n    if n<FRAME{return Err(HandFault::Corrupt)}\n    Ok(Some(n))\n}\nfn frame(f:&[u8])->Result<Option<(u8,u8,usize)>,HandFault>{\n    if f.len()<FRAME||f[0]!=1||f[2]==0{return Err(HandFault::Corrupt)}\n    let (flags,k)=(f[1],f[2]);\n    if flags&FRAME_SUMMARY==0{return Ok(None)}\n    // Explicitly no encryption path or crypto provider grant.\n    // Only supported original unencrypted summary records enter decoding.\n    if flags&FRAME_ENCRYPTED!=0{return Err(HandFault::OutsideScope)}\n    let prefix=FRAME+usize::from(k)*8+(usize::from(k)+1)*4;\n    Ok(Some((flags,k,prefix)))\n}\nfn decode(c:&impl SummaryCodec,k:u8,env:Slice<u8>,dst:Ptr<Summary>,hits:u64)->ReadObservation{\n    let err=c.decode(k,env,dst);done(err.is_nil(),err,hits)\n}\npub fn read_summary(c:&impl SummaryCodec,file:Option<&OwnedReadFile>,ptr:ConstructedPointer,_verify_crc:bool,dst:Ptr<Summary>)->ReadObservation{\n    // Exact original API intentionally ignores verifyCRC here. The\n    // generated decoder checks the inner summary CRC; no outer CRC grant.\n    let file=match file{Some(f)=>f,None=>return done(false,c.new_error(b\"valuelog: nil file\"),0)};\n    if ptr.length&GROUPED==0||ptr.offset<CRC_PREFIX{return done(false,InterfaceValue::default(),0)}\n    let start=match usize::try_from(ptr.offset-CRC_PREFIX){Ok(v)=>v,Err(_)=>panic!(\"outside selected pointer extent\")};\n    let hint=(ptr.length&GROUPED_HINT) as usize;\n    let header_end=start.checked_add(HEADER).expect(\"outside selected pointer extent\");\n    // Original hinted mmap initial range or header-only if hint omitted.\n    // This proof fixture is immutable; no refresh/barrier or remap authority.\n    let initial_end=if hint==0{header_end}else{std::cmp::max(header_end, start.checked_add(4+hint).expect(\"outside selected pointer extent\"))};\n    if file.map_range(start,initial_end).is_some(){\n        let h=file.map_range(start,header_end).unwrap();\n        let n=match header(h,hint){Ok(Some(n))=>n,Ok(None)=>return done(false,InterfaceValue::default(),0),Err(e)=>return fail(c,e)};\n        let end=header_end.checked_add(n).expect(\"outside selected pointer extent\");\n        if let Some(body)=file.map_range(header_end,end){\n            let (flags,k,prefix)=match frame(body){Ok(Some(v))=>v,Ok(None)=>return done(false,InterfaceValue::default(),0),Err(e)=>return fail(c,e)};\n            if prefix>body.len(){return fail(c,HandFault::Corrupt)}\n            // The original mmap path calls precisely split(root) rather\n            // than handwritten strip/delimiter arithmetic. Copy bytes into\n            // the admitted Go slice runtime at this explicit I/O boundary;\n            // do not claim a zero-copy mmap-backed Go descriptor.\n            let (_payload,env,err)=c.split(Slice::literal(body.to_vec()),prefix as i64,flags);\n            if !err.is_nil(){return done(false,err,0)}\n            return decode(c,k,env,dst,1)\n        }\n    }\n    // Original ReadAt lane first samples record + frame header from the\n    // same owned fd, then reads the delimiter, then exactly the envelope.\n    let hdr=match file.read_at(start,HEADER+FRAME){Ok(v)=>v,Err(e)=>return fail(c,e)};\n    let n=match header(&hdr[..HEADER],hint){Ok(Some(n))=>n,Ok(None)=>return done(false,InterfaceValue::default(),0),Err(e)=>return fail(c,e)};\n    let (_flags,k,prefix)=match frame(&hdr[HEADER..]){Ok(Some(v))=>v,Ok(None)=>return done(false,InterfaceValue::default(),0),Err(e)=>return fail(c,e)};\n    if prefix+4>n{return fail(c,HandFault::Corrupt)}\n    let end=header_end.checked_add(n).expect(\"outside selected pointer extent\");\n    let delimiter=match file.read_at(end-4,4){Ok(v)=>v,Err(e)=>return fail(c,e)};\n    let width=u32::from_le_bytes(delimiter.try_into().unwrap()) as usize;\n    if width==0||width.checked_add(4).map_or(true,|v|v>n-prefix){return fail(c,HandFault::Corrupt)}\n    let env=match file.read_at(end-4-width,width){Ok(v)=>v,Err(e)=>return fail(c,e)};\n    decode(c,k,Slice::literal(env),dst,0)\n}\n".encode()
DRIVER_TEMPLATE="#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]\nextern crate decoder_types_runtime;\nextern crate reset_adapter;\nextern crate strip_adapter;\nextern crate split_adapter;\nmod file_adapter;\nmod summary_abi;\nuse file_adapter::{SummaryCodec,ConstructedPointer,OwnedReadFile};\nuse decoder_types_runtime::{decoder,go_root_observation_abi::RootCuts};\nuse summary_abi::{Slice,Ptr,Summary,Entry,ValuePtr,InterfaceValue};\nuse decoder_types_runtime::go_interface::{BoxBuilder,EqualityFault,TypeInfo,TypeKey,MethodKey};\nuse std::{cell::{Cell,RefCell},rc::Rc,path::Path,collections::BTreeMap,io::Write};\ntype Marker=Rc<Vec<u8>>;\nconst ERROR_TYPE:TypeInfo=TypeInfo{key:TypeKey(0x52474401),name:\"*errors.errorString\",comparable:true};\nconst ERROR:MethodKey=MethodKey(0x52474402);\nfn error_value(text:&[u8])->InterfaceValue{\n    BoxBuilder::new(ERROR_TYPE,Rc::new(text.to_vec()),&[ERROR])\n       .method(ERROR,|v:&Marker,():()|v.as_ref().clone())\n       .comparable(|a,b|Ok::<bool,EqualityFault>(Rc::ptr_eq(a,b)))\n       .key_validator(|_|Ok::<(),EqualityFault>(())).finish()\n}\nfn error_text(v:&InterfaceValue)->String{\n    String::from_utf8(v.bind_method::<(),Vec<u8>>(ERROR).unwrap().call(())).unwrap()\n}\nthread_local!{static SPLIT_CALLS:Cell<u64>=const{Cell::new(0)};static STRIP_CALLS:Cell<u64>=const{Cell::new(0)};static DECODE_CALLS:Cell<u64>=const{Cell::new(0)};static RESET_CALLS:Cell<u64>=const{Cell::new(0)};static CRC_CALLS:Cell<u64>=const{Cell::new(0)};static DECODER_NEW_CALLS:Cell<u64>=const{Cell::new(0)};}\nfn bump(k:&'static std::thread::LocalKey<Cell<u64>>){k.with(|v|v.set(v.get()+1))}\nfn count(k:&'static std::thread::LocalKey<Cell<u64>>)->u64{k.with(Cell::get)}\nstruct DecoderCuts;\nimpl RootCuts for DecoderCuts{\n fn cut_g_New_f0a5b47be176530d(arg0:Vec<u8>)->InterfaceValue{bump(&DECODER_NEW_CALLS);error_value(&arg0)}\n fn cut_g_IsValueLogFileID_07ed25fb6190342a(arg0:u32)->bool{arg0&0x80000000!=0}\n fn cut_g_Checksum_cc3471f5aee664c0(arg0:Slice<u8>)->u32{\n    bump(&CRC_CALLS);\n    let mut crc=0xffff_ffffu32;\n    for i in 0..arg0.len(){\n      crc^=u32::from(arg0.get(i));for _ in 0..8{crc=if crc&1!=0{(crc>>1)^0xedb8_8320}else{crc>>1};}\n    }!crc\n }\n fn cut_g_Reset_fe1c0d8322a4883e(receiver:Ptr<Summary>){bump(&RESET_CALLS);reset_adapter::method::s_1_g_Reset(receiver)}\n}\nthread_local!{static CORRUPT:RefCell<Option<InterfaceValue>>=const{RefCell::new(None)};}\nfn caller_corrupt()->InterfaceValue{CORRUPT.with(|cell|cell.borrow().as_ref().expect(\"explicit stable caller sentinel\").clone())}\nstruct SplitCuts;\nimpl split_adapter::go_root_observation_abi::RootCuts for SplitCuts{\n    fn cut_g_stripFrameSummaryTrailerBytes_e25a218b35a242c3(arg0:Slice<u8>,arg1:u8)->(Slice<u8>,Slice<u8>,InterfaceValue){\n        bump(&STRIP_CALLS);\n        strip_adapter::method::s_1_g_stripFrameSummaryTrailerBytes(arg0,arg1,caller_corrupt())\n    }\n}\nstruct Codec{corrupt:InterfaceValue,eof:InterfaceValue}\nimpl SummaryCodec for Codec{\n    fn corrupt(&self)->InterfaceValue{self.corrupt.clone()}\n    fn eof(&self)->InterfaceValue{self.eof.clone()}\n    fn new_error(&self,text:&[u8])->InterfaceValue{error_value(text)}\n    fn split(&self,body:Slice<u8>,prefix:i64,flags:u8)->(Slice<u8>,Slice<u8>,InterfaceValue){\n        // The caller-owned source error is stable for this bounded call.\n        // No hidden global initialization or general mutation authority.\n        bump(&SPLIT_CALLS);\n        CORRUPT.with(|cell|{let old=cell.replace(Some(self.corrupt.clone()));assert!(old.is_none())});\n        let result=split_adapter::split::s_1_g_splitFrameSummaryTrailer::<SplitCuts>(body,prefix,flags,self.corrupt.clone());\n        CORRUPT.with(|cell|{assert!(cell.replace(None).is_some())});\n        result\n    }\n    fn decode(&self,k:u8,plain:Slice<u8>,dst:Ptr<Summary>)->InterfaceValue{\n        bump(&DECODE_CALLS);\n        decoder::s_1_g_decodeLeafValuePtrSummary::<DecoderCuts>(k,plain,dst,self.corrupt.clone())\n    }\n}\nfn pointer(o:u64,n:u32,f:u32)->ValuePtr{ValuePtr{f_0_g_Offset:o,f_1_g_Length:n,f_2_g_FileID:f}}\nfn entry(sub:u8,p:Slice<ValuePtr>)->Entry{Entry{f_0_g_SubIndex:sub,f_1_g_Ptrs:p}}\nfn seed()->Ptr<Summary>{\n    Ptr::new(Summary{f_0_g_K:19,f_1_g_DistinctFileIDs:Slice::literal(vec![9,11]),\n        f_2_g_Entries:Slice::literal(vec![entry(7,Slice::literal(vec![pointer(5,6,7)]))]),\n        f_3_g_ptrArena:Slice::literal(vec![pointer(8,9,10)])})\n}\nfn fmt_ptr(v:&ValuePtr)->String{format!(\"{{\\\"Offset\\\":{},\\\"Length\\\":{},\\\"FileID\\\":{}}}\",v.f_0_g_Offset,v.f_1_g_Length,v.f_2_g_FileID)}\nfn desc<T:Clone+'static>(s:&Slice<T>,show:impl Fn(&T)->String)->String{\n    let rows=(0..s.len()).map(|i|show(&s.get(i))).collect::<Vec<_>>().join(\",\");\n    format!(\"{{\\\"Nil\\\":{},\\\"Len\\\":{},\\\"Cap\\\":{},\\\"Rows\\\":[{}]}}\",s.is_nil(),s.len(),s.cap(),rows)\n}\nfn fmt_entry(v:&Entry)->String{format!(\"{{\\\"SubIndex\\\":{},\\\"Ptrs\\\":{}}}\",v.f_0_g_SubIndex,desc(&v.f_1_g_Ptrs,fmt_ptr))}\nfn state(p:&Ptr<Summary>)->String{\n    if p.is_nil(){\n        return \"{\\\"Nil\\\":true,\\\"K\\\":0,\\\"IDs\\\":{\\\"Nil\\\":false,\\\"Len\\\":0,\\\"Cap\\\":0,\\\"Rows\\\":null},\\\"Entries\\\":{\\\"Nil\\\":false,\\\"Len\\\":0,\\\"Cap\\\":0,\\\"Rows\\\":null},\\\"Arena\\\":{\\\"Nil\\\":false,\\\"Len\\\":0,\\\"Cap\\\":0,\\\"Rows\\\":null}}\".into()\n    }\n    let s=p.deref_place().load();\n    format!(\"{{\\\"Nil\\\":false,\\\"K\\\":{},\\\"IDs\\\":{},\\\"Entries\\\":{},\\\"Arena\\\":{}}}\",s.f_0_g_K,desc(&s.f_1_g_DistinctFileIDs,|v|v.to_string()),desc(&s.f_2_g_Entries,fmt_entry),desc(&s.f_3_g_ptrArena,fmt_ptr))\n}\nfn quoted(s:&str)->String{\n    // Exact bounded plan labels and known original error texts are ASCII.\n    // This is not a general JSON escaping implementation.\n    assert!(s.bytes().all(|b|(0x20..0x7f).contains(&b)&&b!=b'\"'&&b!=b'\\\\'));\n    format!(\"\\\"{}\\\"\",s)\n}\nfn error_class(c:&Codec,e:&InterfaceValue)->(&'static str,String){\n    if e.is_nil(){return(\"nil\",String::new())}\n    let text=error_text(e);\n    if e.go_equal(&c.corrupt).unwrap(){return(\"corrupt\",text)}\n    if e.go_equal(&c.eof).unwrap(){return(\"eof\",text)}\n    match text.as_str(){\n        \"valuelog: nil file\"=>(\"nil-file-fresh\",text),\n        \"valuelog: nil summary dst\"=>(\"nil-dst-fresh\",text),\n        _=>panic!(\"unqualified hybrid error class\")\n    }\n}\nstruct Case{label:&'static str,path:&'static str,offset:u64,hint:u32,grouped:bool,mmap:bool,verify:bool,dst:&'static str,cls:&'static str,found:bool,hit:bool,requests:&'static [(usize,usize)]}\nconst CASES:&[Case]=&[\n@EXACT_AUTHENTICATED_PLAN_CASES@\n];\nfn main(){\n    assert_eq!(CASES.len(),90);\n    let args=std::env::args_os().collect::<Vec<_>>();assert_eq!(args.len(),2);\n    let mut actual_requests=0usize;\n    let c=Codec{corrupt:error_value(b\"valuelog: corrupt record\"),eof:error_value(b\"EOF\")};\n    let persistent=Ptr::new(Summary::default());let mut previous_fresh:BTreeMap<&'static str,InterfaceValue>=BTreeMap::new();\n    for row in CASES{\n        let file=if row.path.is_empty(){None}else{Some(OwnedReadFile::open(Path::new(row.path),row.mmap).unwrap())};\n        let dst=match row.dst{\"nil\"=>Ptr::default(),\"fresh\"=>Ptr::new(Summary::default()),\"reuse\"=>persistent.clone(),\"seed\"=>seed(),_=>panic!(\"different explicit destination\")};\n        let before=state(&dst);\n        let ptr=ConstructedPointer{offset:row.offset,length:row.hint|if row.grouped{0x40000000}else{0}};\n        let out=file_adapter::read_summary(&c,file.as_ref(),ptr,row.verify,dst.clone());\n        let (class,text)=error_class(&c,&out.error);\n        if class==\"nil-file-fresh\"||class==\"nil-dst-fresh\"{\n            if let Some(old)=previous_fresh.insert(class,out.error.clone()){assert!(!old.go_equal(&out.error).unwrap())}\n        }\n        assert!(out.found==row.found&&class==row.cls&&out.mmap_hits==(row.hit as u64));\n        let requests=file.as_ref().map_or_else(Vec::new,OwnedReadFile::positional_requests);assert_eq!(requests.as_slice(),row.requests);actual_requests+=requests.len();\n        let after=state(&dst);\n        println!(\"{{\\\"Label\\\":{},\\\"Found\\\":{},\\\"ErrorClass\\\":{},\\\"ErrorText\\\":{},\\\"MmapHits\\\":{},\\\"Before\\\":{},\\\"After\\\":{}}}\",quoted(row.label),out.found,quoted(class),quoted(&text),out.mmap_hits,before,after);\n    }\n    let counts=(count(&SPLIT_CALLS),count(&STRIP_CALLS),count(&DECODE_CALLS),count(&RESET_CALLS),count(&CRC_CALLS),count(&DECODER_NEW_CALLS));\n    assert_eq!(counts,(26,26,44,36,40,4));assert_eq!(actual_requests,88);\n    let mut proof=std::fs::OpenOptions::new().write(true).create_new(true).open(&args[1]).unwrap();\n    writeln!(&mut proof,\"{{\\\"split\\\":{},\\\"strip\\\":{},\\\"decode\\\":{},\\\"reset\\\":{},\\\"inner_crc\\\":{},\\\"decoder_new_error\\\":{},\\\"logical_positional_requests\\\":{}}}\",counts.0,counts.1,counts.2,counts.3,counts.4,counts.5,actual_requests).unwrap();\n}\n"

def source_only_bundle(stage,groups,proof):
    # Only new stable hand/driver/linkage files. Generated assets are
    # referenced by exact pinned source/manifest hashes, not duplicated.
    new={"driver/"+n:v for n,v in groups["driver"].items()}
    new["strip/lib.rs"]=groups["strip"]["lib.rs"];new["split/lib.rs"]=groups["split"]["lib.rs"]
    need(set(new)=={"driver/main.rs","driver/file_adapter.rs","driver/summary_abi.rs","strip/lib.rs","split/lib.rs"},"different exact new File source-only bundle")
    files={};total=0
    for name,raw in sorted(new.items()):
        total+=len(raw);need(0<len(raw)<=128<<10 and total<=256<<10,"different bounded generated/hand source-only bundle extent")
        files[name]={**pin(raw),"source":raw.decode("utf-8")}
    manifest={"schema":"rg-file-summary-hybrid-public-source-linkage/v1","raw_database_preserved":False,"raw_native_transcript_preserved":False,"raw_rust_transcript_preserved":False,"raw_zip_preserved":False,
              "decoder_head":DECODER_HEAD,"strip_head":STRIP_HEAD,"split_source_head":SPLIT_HEAD,"split_durable_source_head":SPLIT_DURABLE_HEAD,"split_durable_source_path":SPLIT_DURABLE_REL,"native_reference_head":NATIVE_HEAD,"files":files,
              "compiled_source_pins":proof["source_groups"]}
    raw=(json.dumps(manifest,sort_keys=True,separators=(",",":"))+"\n").encode()
    need(0<len(raw)<=512<<10,"different bounded public source-only manifest")
    put(stage/"public-source-bundle.json",raw)
    return {"manifest":pin(raw),"file_count":len(files),"raw_database_preserved":False,"raw_native_transcript_preserved":False,"raw_rust_transcript_preserved":False,"raw_zip_preserved":False}

def export_bundle(out):
    import base64
    p=physical(out/"RESULT.json");r=json.loads(p.read_bytes())
    need(r["outcome"]=="actual_original_file_native_retained_generated_hybrid_rust_parity" and r["native_reexecuted"] is False and r["source_compiler_reexecuted"] is False,"different successful source-only export scope")
    raw=physical(out/"public-source-bundle.json").read_bytes();m=json.loads(raw)
    need(pin(raw)==r["public_source_bundle"]["manifest"] and len(raw)<=512<<10 and m["schema"]=="rg-file-summary-hybrid-public-source-linkage/v1" and
         len(m["files"])==r["public_source_bundle"]["file_count"]==5 and all(m[k] is False for k in ("raw_database_preserved","raw_native_transcript_preserved","raw_rust_transcript_preserved","raw_zip_preserved")),
         "different actual bounded successful source-only export")
    for name,row in m["files"].items():need(pin(row["source"].encode())=={"bytes":row["bytes"],"sha256":row["sha256"]},"different exact source-only export member")
    print(json.dumps({"retained_public_source_bundle":{"schema":"rg-retained-public-fragment-bundle/v1","encoding":"base64","manifest_bytes":len(raw),"manifest_sha256":sha(raw),"chunk_bytes":3072,"chunks":(len(raw)+3071)//3072}},sort_keys=True),flush=True)
    for i in range(0,len(raw),3072):
        chunk=raw[i:i+3072];print(json.dumps({"retained_public_source_chunk":{"offset":i,"bytes":len(chunk),"sha256":sha(chunk),"base64":base64.b64encode(chunk).decode("ascii")}},sort_keys=True),flush=True)

def main():
    p=argparse.ArgumentParser()
    for name in ("native","writer","split","decoder-source","strip-source","split-source","rustc","out"):p.add_argument("--"+name,required=True)
    a=p.parse_args();repo=Path(__file__).resolve(strict=True).parents[2]
    out=Path(a.out);need(out.is_absolute() and out.parent.resolve(strict=True)==out.parent and not out.exists() and not out.is_symlink(),"different fresh bounded proof output")
    stage=Path(tempfile.mkdtemp(prefix=".file-summary-hybrid-proof-",dir=out.parent));private=Path(tempfile.mkdtemp(prefix=".file-summary-hybrid-private-",dir=out.parent))
    scope={"native_reexecuted":False,"original_writer_reexecuted":False,"source_compiler_reexecuted":False,"full_original_application_executed":False,"encrypted_branch_executed":False,"persisted_database_modified":False,"native_syscall_offsets_independently_observed":False,"zero_copy_mmap_go_descriptor_claim":False}
    try:
        prior,retained=native_oracle(Path(a.native));ns=native_definitions(repo)
        rows,inventory=reproduce_inputs(ns,Path(a.writer),stage,private,prior,retained)
        logical=native_logical_proof(private,prior,rows,retained)
        logical_raw=(json.dumps(logical,indent=2,sort_keys=True)+"\n").encode()
        put(stage/"native-logical-proof.json",logical_raw)
        print(json.dumps({"retained_native_logical_proof":logical,"receipt":pin(logical_raw)},sort_keys=True),flush=True)
        split,sf,splitproof=split_artifact(Path(a.split))
        sg=github_source(Path(a.split_source),SPLIT_DURABLE_HEAD,SPLIT_DURABLE_REL,{**SPLIT_SOURCE_PINS,"PROVENANCE.json":SPLIT_PROVENANCE_PIN})
        need({n:sg[n] for n in SPLIT_SOURCE_PINS}==sf,"different exact durable Split Git versus authenticated prior artifact source bytes")
        sp=json.loads(sg["PROVENANCE.json"]);candidate=sp["source_candidate"]
        need(sp.get("schema")=="rg-original-valuelog-split-generated-source-custody/v1" and candidate["head"]==SPLIT_HEAD and candidate["result_sha256"]==SPLIT_RESULT_SHA and
             candidate["diagnostics"]==SPLIT_DIAG and candidate["artifact"]=={"id":SPLIT[0],"bytes":SPLIT[1],"sha256":SPLIT[2]} and
             sp["original"]["declaration"]==split["declaration"] and sp["generated"]["cut"]==split["cuts"][0],
             "different exact durable Split source provenance receipt")
        sf={n:sg[n] for n in SPLIT_SOURCE_PINS}
        df=github_source(Path(a.decoder_source),DECODER_HEAD,DECODER_REL,DECODER_PINS)
        st=github_source(Path(a.strip_source),STRIP_HEAD,STRIP_REL,STRIP_PINS)
        dr,rr,sr=common_assets(df,st,sf);aliases=verify_shared_aliases(df,dr,rr);owner_adverse=owner_controls(df,dr,rr);cut_join=join_split_strip(split,sr)
        driver=DRIVER_TEMPLATE
        need(driver.count("@EXACT_AUTHENTICATED_PLAN_CASES@")==1,"different exact native plan driver seam")
        driver=driver.replace("@EXACT_AUTHENTICATED_PLAN_CASES@",plan_cases(rows,private))
        need("@" not in driver,"different unresolved typed source/plan ABI")
        groups={
          "decoder":{name.split("/",1)[1]:raw for name,raw in df.items() if name.startswith("decoder/")},
          "reset":{name.split("/",1)[1]:raw for name,raw in df.items() if name.startswith("reset/")},
          "strip":{"lib.rs":STRIP_LIB,"method.rs":st["method.rs"],"go_memory_types.rs":st["go_memory_types.rs"],"endian-read-fragment.json":st["endian-read-fragment.json"]},
          "split":{"lib.rs":SPLIT_LIB,"split.rs":sf["split.rs"],"go_root_observation_abi.rs":sf["go_root_observation_abi.rs"],"split-fragment.json":sf["split-fragment.json"]},
          "driver":{"main.rs":driver.encode(),"file_adapter.rs":FILE_ADAPTER,"summary_abi.rs":stable_summary_abi(dr)}
        }
        proof={"schema":"rg-original-file-summary-retained-native-generated-hybrid-rust/v1","outcome":"incomplete","native_reference_head":NATIVE_HEAD,"native_reference_result_sha256":NATIVE_RESULT_SHA,
               "native_oracle":{"artifact":{"id":NATIVE[0],"bytes":NATIVE[1],"sha256":NATIVE[2]},"plan":NATIVE_PLAN,"stdout":NATIVE_STDOUT,"observations":prior["observations"],"independent_logical_trailer_comparison":logical},
               "actual_original_physical_records":prior["physical_original_records"],"original_pointer_values_caller_constructed":True,"reconstructed_immutable_inputs":inventory,
               "split_source_proof":splitproof,"split_durable_source":{"head":SPLIT_DURABLE_HEAD,"path":SPLIT_DURABLE_REL,"exact_artifact_equal":True,"provenance":pin(sg["PROVENANCE.json"])},"split_cut_join":cut_join,"decoder_source_head":DECODER_HEAD,"strip_source_head":STRIP_HEAD,"split_source_head":SPLIT_HEAD,
               "reset_nominal_aliases":aliases,"named_owner_controls":owner_adverse,"source_groups":{role:{n:pin(raw) for n,raw in files.items()} for role,files in groups.items()},
               "caller_cuts":{"crc":"independent IEEE bit recurrence, no accelerated original execution","page":"checked IsValueLogFileID source mask","error":"caller-owned stable singleton and fresh error identities","reset":"exact generated Reset through verified nominal aliases","strip":"exact generated Strip through verified direct Split cut"},
               "hand_boundary":"bounded sealed local File owned fd mmap/ReadAt/header and delimiter I/O; copied mmap body into common Go Slice; generated Split/Strip and Decoder/Reset",**scope}
        proof["rust"]=compile_and_run(stage,private,physical(Path(a.rustc)),groups,retained["native.stdout"])
        need({p.name:pin(physical(p).read_bytes()) for p in (private/"input").iterdir()}==inventory,"different immutable physical selected inputs after Rust parity")
        proof["outcome"]="actual_original_file_native_retained_generated_hybrid_rust_parity"
        proof["public_source_bundle"]=source_only_bundle(stage,groups,proof)
        put(stage/"RESULT.json",(json.dumps(proof,indent=2,sort_keys=True)+"\n").encode())
        result_sha=sha((stage/"RESULT.json").read_bytes());stage.rename(out)
        print(json.dumps({"result_sha256":result_sha,**proof},sort_keys=True),flush=True)
        export_bundle(out)
    except Exception as e:
        refused={"outcome":"actual_file_summary_hybrid_refused","first_reason":str(e),**scope}
        if stage.exists():
            if not (stage/"RESULT.json").exists():put(stage/"RESULT.json",(json.dumps(refused,sort_keys=True)+"\n").encode())
            if not out.exists():stage.rename(out)
        print(json.dumps(refused,sort_keys=True),flush=True);raise
    finally:
        if stage.exists():shutil.rmtree(stage)
if __name__=="__main__":main()
