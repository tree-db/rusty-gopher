#!/usr/bin/env python3
"""Actual four original leaf-log pages -> stored ValuePtrs -> all 597 rows.
Pure reuse of exact #976 retained source/vendor/host custody only; new
Go-free Rust path reads actual stored pointers, not synthesized value pointers.
Four leaf record inputs are physical-record-derived, not selected-root references.
"""
import argparse, hashlib, io, json, os, shutil, stat, subprocess, sys, types, zipfile, zlib
from pathlib import Path

PRIOR_DRIVER_SHA="15c2d46498c62d14f3d488bea235c8307d23ba9c601d9b3d7b2fd594609405e0"
VLOG_ZIP=(219607,"63621216c3124c04dc7be236c19da230637e836d4bb4dd1af83790075ceb8334")
VLOG_OUTPUT=(677720,"2f20e2a0353779710df7dfd890e0194ef31f953f01f9077719551495008187be")
REFERENCE=(316975,"7225013b1b75a151eb10541c787c5aeda1ab2cf8b60720bd5f305d9c814bbedd")
LEAF_HEADERS={
 0:(0,0xf044,160,0x2deab519),
 3590:(0,0xf044,160,0x7b1bf428),
 6668:(0,0xf044,159,0x56970588),
 9727:(0,0xf044,118,0xc047c327)}
NEW_SOURCES={
 "testdata/typed_ir/treedb_readonly_vlog_owned_read/vlog_read.rs":"aab45b27bb64b904ce8ba6befccfdb2480b983d244d6bb23141a14113152bee1",
 "testdata/typed_ir/treedb_readonly_stored_leaf_read/leaf_read.rs":"9f8456d00e5cf54c23610f31387c527fe74d52ca78f79136b71cb53c50271120",
 "testdata/typed_ir/treedb_readonly_stored_leaf_read/main.rs":"a81180f83e1512a23a7c7d385150cf583d2f77df681ee575002ee2fa34929f15"}
PHASE="initial";PROOF=None;nd=None

def req(ok,msg):
    if not ok:raise ValueError(msg)
def sha(v):return hashlib.sha256(v).hexdigest()
def pin(v):return {"bytes":len(v),"sha256":sha(v)}
def raw(p):
    req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),
        "different physical input "+str(p));return p.read_bytes()
def helper(path):
    source=raw(path);req(sha(source)==PRIOR_DRIVER_SHA,"different exact prior composed custody helper")
    module=types.ModuleType("retained_vlog_custody_only");module.__file__=str(path)
    exec(compile(source,str(path),"exec"),module.__dict__)
    return module

def retained_reference(a,proof):
    with zipfile.ZipFile(io.BytesIO(nd.regular(a.codec_artifact,nd.CODEC_ZIP))) as z:
        rows=nd.archive_rows(z,1028)
        ref=nd.member(z,rows,"retained/expected-reference.tsv",REFERENCE)
    nd.write(proof/"retained-writer-reference.tsv",ref)
    lines=ref.splitlines();req(len(lines)==598 and lines[0]==b"TREEDB_ORIGINAL_597_REFERENCE_V1\t597",
        "different exact independent writer reference")
    expected={}
    for line in lines[1:]:
        k,v,nil=line.split(b"\t");key=bytes.fromhex(k.decode());value=bytes.fromhex(v.decode())
        req(nil==b"0" and key not in expected,"different prior reference nil/key roster");expected[key]=value
    req(len(expected)==597 and list(expected)==sorted(expected),"different actual writer reference keys")
    return expected

def physical_pointers(root,proof):
    result=[];pointers=["ORIGINAL597_RECORD_DERIVED_LEAF_PTRS_V1\t4"]
    value_records={}
    for kind,name in zip(("value","leaf"),nd.RAW_LOGS):
        b=nd.regular(root/name,nd.RAW_LOGS[name]);off=0;count=0
        while off<len(b):
            req(off+20<=len(b),"truncated actual frozen record header")
            n=int.from_bytes(b[off+16:off+20],"little");end=off+20+n
            req(n>0 and end<=len(b) and b[off+4:off+6]==b"\x01\x01"
                and zlib.crc32(b[off+4:end])==int.from_bytes(b[off:off+4],"little"),
                "different actual original frozen log CRC")
            body=b[off+20:end]
            req(len(body)>=28 and body[0]==body[2]==1 and body[4:12]==bytes(8)
                and body[3]==(3 if kind=="value" else 5),"different actual original grouped record schema")
            length=16+n;req(length<=0x007fffff,"different actual grouped length hint bound")
            if kind=="leaf":
                req(off in LEAF_HEADERS,"different actual physical leaf record offsets")
                pointers.append(f"{off}\t{0xff800001}\t{0x40000000|length}")
                result.append(off)
            else:value_records[off]=length
            off=end;count+=1
        req(count==(300 if kind=="value" else 4),"different actual original record census")
    req(result==list(LEAF_HEADERS) and len(value_records)==300,"different actual ordered leaf records")
    path=proof/"record-derived-leaf-ptrs.tsv";nd.write(path,("\n".join(pointers)+"\n").encode())
    return path,value_records

def prior_composed(a,proof,source_pins):
    with zipfile.ZipFile(io.BytesIO(nd.regular(a.vlog_artifact,VLOG_ZIP))) as z:
        rows=nd.archive_rows(z,65)
        result=nd.member(z,rows,"RESULT.json")
        src=nd.member(z,rows,"ACTUAL-COMPOSITION-SOURCE.json")
        old=json.loads(result);prior=json.loads(src)
        debug=nd.member(z,rows,"debug-actual-owned-vlog-read.stdout",VLOG_OUTPUT)
        release=nd.member(z,rows,"release-actual-owned-vlog-read.stdout",VLOG_OUTPUT)
        req(old["status"]=="PASS" and old["provider_grant"] is False and old["native_execution"] is False
            and old["full_public_reader"] is False and old["stored_leaf_pointer_inputs"] is False
            and old["physical_record_derived_pointer_count"]==304
            and nd.pair(debug)==VLOG_OUTPUT and debug==release
            and all(nd.checkpin(debug,p["actual_owned_read_output"]) for p in old["profiles"]),
            "different actual prior composed output")
        req(all(prior["source_paths"].get(k)==v for k,v in source_pins.items()),
            "different actual prior exact composition source pins")
    nd.write(proof/"retained-vlog/RESULT.json",result);nd.write(proof/"retained-vlog/ACTUAL-COMPOSITION-SOURCE.json",src)
    nd.write(proof/"retained-vlog/actual-owned-vlog-read.stdout",debug)
    modes={1:{},0:{}}
    for line in debug.splitlines():
        verify,kind,offset,h=line.split(b"\t")
        if kind==b"leaf":
            table=modes[int(verify)];off=int(offset);req(off not in table,"duplicate actual prior leaf page")
            table[off]=bytes.fromhex(h.decode())
    req(modes[1]==modes[0] and list(modes[1])==list(LEAF_HEADERS),"different actual prior ordered leaf output")
    return modes[1]

def reference_rows(pages,value_records,expected):
    rows=[]
    for offset,page in pages.items():
        pid=int.from_bytes(page[:8],"little");checksum=int.from_bytes(page[8:12],"little")
        flags=int.from_bytes(page[12:14],"little");count=int.from_bytes(page[14:16],"little")
        req(len(page)==4096 and (pid,flags,count,checksum)==LEAF_HEADERS[offset]
            and zlib.crc32(page[:8]+bytes(4)+page[12:])==checksum,
            "different exact prior physical expanded leaf identity")
        u16=lambda off:int.from_bytes(page[off:off+2],"little")
        val_dir=16+count*2;flags_dir=val_dir+count*2;prefix_dir=flags_dir+count
        rev_dir=prefix_dir+count*2;header_end=rev_dir+count*8;key_base=u16(16)
        req(header_end<=key_base<=4096,"different original leaf directory extent")
        prev=b""
        for ix in range(count):
            kb=u16(16+ix*2);ke=u16(16+(ix+1)*2) if ix+1<count else 4096
            prefix=u16(prefix_dir+ix*2)
            req(key_base<=kb<=ke<=4096 and prefix<=len(prev) and (ix%16!=0 or prefix==0),
                "different original prefixV2 key range/restart")
            key=prev[:prefix]+page[kb:ke]
            req(ix==0 or key>prev,"different actual ascending key order within leaf")
            prev=key
            vb=u16(val_dir+ix*2);ve=u16(val_dir+(ix+1)*2) if ix+1<count else key_base
            req(header_end<=vb<=ve<=key_base,"different actual stored value range")
            f=page[flags_dir+ix];revision=int.from_bytes(page[rev_dir+ix*8:rev_dir+(ix+1)*8],"little")
            if f&2:
                kind="tombstone";ptr_fields=("-","-","-");value=b""
                req(key not in expected,"unexpected actual tombstone among live oracle keys")
            elif f&1:
                kind="ptr";q=page[vb:ve];req(len(q)==12,"different exact original packed stored ValuePtr")
                po,pl,pf=(int.from_bytes(q[i:i+4],"little") for i in (0,4,8))
                # Exactly actual physical stored pointer fields, no canonical
                # reconstruction for value entries. Source k1 physical record
                # hint may be absent (zero), never replace it by expected length.
                req(pf==0x80000001 and po>=4 and po-4 in value_records and pl&0x40000000!=0
                    and pl&0xbf800000==0 and (pl&0x007fffff) in (0,value_records[po-4]),
                    "different exact stored value pointer physical record/hint")
                ptr_fields=(str(po),str(pl),str(pf))
                req(key in expected,"unexpected actual stored value key")
                value=expected[key]
            else:
                kind="inline";ptr_fields=("-","-","-");value=page[vb:ve]
                req(expected.get(key)==value,"actual inline bytes differ from independent writer")
            rows.append((offset,pid,flags,count,checksum,ix,f,revision,key,kind,ptr_fields,value))
    live=[r for r in rows if r[9]!="tombstone"]
    values={r[8]:r[11] for r in live}
    req(len(rows)==len(live)==len(values)==len(expected)==597 and values==expected,
        "different all597 physical leaf logical source roster")
    ptrs=[r for r in rows if r[9]=="ptr"]
    inline=[r for r in rows if r[9]=="inline"]
    req(len(ptrs)==298 and len(inline)==299 and sum(not r[11] for r in inline)==149,
        "different actual stored pointer/inline/empty census")
    output=[]
    for verify in (1,0):
        for off,pid,flags,count,crc,ix,row_flags,rev,key,kind,ptr_fields,val in rows:
            parts=[str(x) for x in (verify,off,pid,flags,count,crc,ix,row_flags,rev)]
            parts+=[key.hex(),kind,*ptr_fields,val.hex()]
            output.append("\t".join(parts))
    transcript=("\n".join(output)+"\n").encode()
    facts={"physical_leaf_records":4,"physical_entry_rows":597,"actual_live_stored_value_ptr_rows":len(ptrs),
        "actual_distinct_stored_value_ptrs":len({x[10] for x in ptrs}),"actual_inline_rows":len(inline),
        "actual_nonnil_empty_inline_rows":sum(not r[11] for r in inline),"actual_tombstones":0,
        "observed_global_physical_leaf_key_order_ascending":[r[8] for r in rows]==sorted(expected),
        "root_selected_order_proved":False,"stored_pointer_inputs":True,"independent_writer_raw_all_597":True,
        "expected_output":pin(transcript),"prior_expanded_page_pins":{str(o):pin(p) for o,p in pages.items()}}
    return transcript,facts

def main():
    global PHASE,PROOF,nd
    p=argparse.ArgumentParser()
    for n in ("repository","codec-artifact","read-artifact","vlog-artifact","evidence"):p.add_argument("--"+n,type=Path,required=True)
    a=p.parse_args();repo=a.repository.resolve(strict=True);proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and proof.parent==proof.parent.resolve()
        and not proof.exists() and repo not in proof.parents,"different fresh pinned Linux scope")
    proof.mkdir();PROOF=proof;work=proof.with_name(proof.name+"-work");work.mkdir()
    PHASE="exact_prior_Rust_dependency_and_composed_leaf_source_custody"
    nd=helper(repo/"scripts/verify/qualify-treedb-original597-vlog-owned-read.py")
    root,minsrc,min_before,vendor,vendor_before,retained=nd.codec_custody(a,proof,work)
    independent=retained_reference(a,proof)
    sources={k:v for k,v in nd.SOURCES.items() if not k.endswith("/main.rs")}
    req(NEW_SOURCES["testdata/typed_ir/treedb_readonly_vlog_owned_read/vlog_read.rs"]==sources["testdata/typed_ir/treedb_readonly_vlog_owned_read/vlog_read.rs"],
        "different actual prior VLog read source")
    selected=dict(sources,**NEW_SOURCES)
    data={n:raw(repo/n) for n in selected}
    req(all(sha(data[n])==v for n,v in selected.items()),"different exact prior/new leaf data-path source")
    combined=data["internal/compiler/runtime/go_native_local_inventory.rs"]+data["internal/compiler/runtime/go_native_local_inventory_read.rs"]
    nd.host_rejoin(a,proof,combined)
    pages=prior_composed(a,proof,sources)
    inp,value_records=physical_pointers(root,proof)
    expected,facts=reference_rows(pages,value_records,independent)
    nd.emit(proof/"ACTUAL-PRIOR-LEAF-STORED-POINTER-ORACLE.json",facts)
    PHASE="actual_exact_leaf_source_and_pinned_offline_Rust_tools"
    crate=work/"stored-probe";src=crate/"src";src.mkdir(parents=True)
    nd.write(src/"go_memory.rs",data["internal/compiler/runtime/go_memory.rs"])
    nd.write(src/"go_native_local_inventory.rs",combined)
    nd.write(src/"codec.rs",data["testdata/typed_ir/treedb_readonly_codec_dict0/codec.rs"])
    nd.write(src/"vlog_read.rs",data["testdata/typed_ir/treedb_readonly_vlog_owned_read/vlog_read.rs"])
    nd.write(src/"leaf_read.rs",data["testdata/typed_ir/treedb_readonly_stored_leaf_read/leaf_read.rs"])
    nd.write(src/"main.rs",data["testdata/typed_ir/treedb_readonly_stored_leaf_read/main.rs"])
    manifest=retained["Cargo.toml"].replace(b"[dependencies]\n",b"autobins = false\n[dependencies]\n",1)
    manifest+=b'\n[[bin]]\nname = "treedb-readonly-stored-leaf-probe"\npath = "src/main.rs"\n'
    nd.write(crate/"Cargo.toml",manifest);nd.write(crate/"Cargo.lock",retained["Cargo.lock"])
    crate_before=nd.census(crate)
    nd.emit(proof/"ACTUAL-STORED-LEAF-SOURCE.json",{"source_paths":selected,"actual_build_sources":crate_before,
        "prior_lock":pin(retained["Cargo.lock"]),"provider_grant":False})
    rustup=Path(shutil.which("rustup") or "").resolve(strict=True)
    base={"PATH":"/usr/bin:/bin","HOME":os.environ["HOME"],"RUSTUP_TOOLCHAIN":"1.93.1","LC_ALL":"C","TZ":"UTC"}
    rust=Path(nd.run(proof,"rustc-path",[rustup,"which","rustc"],work,base)[0].decode().strip()).resolve(strict=True)
    cargo=Path(nd.run(proof,"cargo-path",[rustup,"which","cargo"],work,base)[0].decode().strip()).resolve(strict=True)
    nd.regular(rust,nd.TOOL["rustc"]);nd.regular(cargo,nd.TOOL["cargo"])
    tools=work/"tools";tools.mkdir();empty=work/"empty";empty.mkdir();home=work/"home";home.mkdir()
    cargo_home=work/"offline-cargo";cargo_home.mkdir();tmp=work/"tmp";tmp.mkdir();target=work/"target"
    for name in ("cargo","rustc","rustdoc","cc","gcc","ar","as","ld","ranlib","strip","pkg-config","sh","uname"):
        ex=rust.parent/name if name in ("cargo","rustc","rustdoc") else Path(shutil.which(name) or "")
        ex=ex.resolve(strict=True);req(ex.is_file() and os.access(ex,os.X_OK),"missing pinned build tool")
        (tools/name).symlink_to(ex)
    config='[source.crates-io]\nreplace-with = "vendored-sources"\n[source.vendored-sources]\ndirectory = '+json.dumps(str(vendor))+'\n[net]\noffline = true\n'
    nd.write(cargo_home/"config.toml",config.encode());nd.write(proof/"CARGO-OFFLINE-CONFIG.toml",config.encode())
    env={"PATH":str(tools),"HOME":str(home),"CARGO_HOME":str(cargo_home),"RUSTC":str(rust),"TMPDIR":str(tmp),
        "LC_ALL":"C","TZ":"UTC","RUSTUP_TOOLCHAIN":"1.93.1","CARGO_TARGET_DIR":str(target),"CARGO_NET_OFFLINE":"true"}
    run_env=dict(env,PATH=str(empty))
    req(not shutil.which("go",path=env["PATH"]) and not shutil.which("go",path=run_env["PATH"]),"unexpected Go")
    nd.run(proof,"rustc-version",[rust,"--version","--verbose"],work,env)
    nd.run(proof,"cargo-version",[cargo,"--version","--verbose"],work,env)
    meta=nd.run(proof,"cargo-metadata",[cargo,"metadata","--locked","--offline","--format-version","1"],crate,env)[0]
    key=lambda x:(x["name"],x["version"],x["source"],x["license"])
    actual=json.loads(meta)["packages"];prior=json.loads(retained["CARGO-ACTUAL-LICENSES.json"])
    req(len(actual)==len(prior)==14 and {key(x) for x in actual}=={key(x) for x in prior},
        "different exact retained locked dependency/license identities")
    PHASE="actual_all597_stored_pointer_and_inline_read_Rust_D_R_both_checksum_flags"
    profiles=[]
    for mode in ("debug","release"):
        flags=["--release"] if mode=="release" else []
        t,_=nd.run(proof,mode+"-stored-leaf-tests",[cargo,"test","--offline","--locked",*flags,"stored_leaf_tests"],crate,env)
        req(b"2 passed; 0 failed" in t,"different actual focused leaf layout test result")
        out,_=nd.run(proof,mode+"-build",[cargo,"build","--offline","--locked","--message-format=json-render-diagnostics",*flags],crate,env)
        exe=target/mode/"treedb-readonly-stored-leaf-probe"
        arts=[json.loads(line) for line in out.splitlines()]
        bins=[x for x in arts if x.get("reason")=="compiler-artifact" and x.get("executable")==str(exe)]
        req(len(bins)==1 and bins[0]["manifest_path"]==str(crate/"Cargo.toml")
            and bins[0]["target"]["src_path"]==str(src/"main.rs"),"different actual stored-leaf binary")
        dep=target/mode/"treedb-readonly-stored-leaf-probe.d";dep_raw=raw(dep);nd.write(proof/(mode+"-executable.d"),dep_raw)
        rules=[line for line in dep_raw.decode().splitlines() if line.startswith(str(exe)+": ")]
        req(len(rules)==1 and {str(src/n) for n in ("go_memory.rs","go_native_local_inventory.rs","codec.rs","vlog_read.rs","leaf_read.rs","main.rs")}
            <=set(rules[0].split(": ",1)[1].split()),"different actual stored-leaf executable prerequisites")
        binary=pin(raw(exe))
        out,err=nd.run(proof,mode+"-actual-stored-leaf-read",[exe,root,inp],work,run_env)
        req(out==expected and err==b"physical leaf rows 1194 stored value pointer reads 596 tombstones 0\n",
            "actual Rust logical rows/stored pointers/physical metadata differ from independent all597 oracle")
        req(nd.census(crate)==crate_before and nd.census(minsrc)==min_before and nd.census(vendor)==vendor_before
            and pin(raw(exe))==binary and nd.pair(b"".join(nd.regular(root/n,p) for n,p in nd.RAW_LOGS.items()))==nd.RAW_CONCAT,
            "different actual immutable source/dependency/input")
        profiles.append({"mode":mode,"binary":binary,"executable_dep_info":pin(dep_raw),"actual_output":pin(out),
            "actual_physical_leaf_rows":1194,"actual_stored_value_ptr_reads":596,"checksum_settings":[True,False]})
    nd.emit(proof/"RESULT.json",{"schema":"original597-actual-stored-leaf-and-owned-values/v1","status":"PASS",
        "profiles":profiles,"actual_independent_597_key_value_oracle":facts,"root_selection":False,
        "database_open":False,"full_public_reader":False,"provider_grant":False,"native_execution":False,
        "new_dependency_acquisition":False})
    print("PASS all597 original physical leaf keys/raw values, 298 actual stored value pointers and 299 inline rows in both checksum flags and Rust modes")
if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,
            subprocess.TimeoutExpired,zipfile.BadZipFile) as e:
        if PROOF is not None and nd is not None:nd.emit(PROOF/"STOP.json",{"phase":PHASE,"reason":str(e),"native_execution":False})
        print("STOP: "+str(e),file=sys.stderr);raise SystemExit(1)
