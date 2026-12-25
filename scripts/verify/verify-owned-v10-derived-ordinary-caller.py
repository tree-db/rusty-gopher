#!/usr/bin/env python3
"""Actual generated ordinary derived owned-resource caller qualification.

The unchanged original Go observer already ran natively once. Retain
its independently verified native transcript and raw custody; do not
materialize/run the old binary. Generate the actual checked ordinary
caller, child interface and source error roots, use only the explicit
hand resource operation asset, and execute actual Go-free Cargo D/R.
"""
import argparse,hashlib,json,os,re,shutil,stat,subprocess,sys,time,zipfile
from pathlib import Path,PurePosixPath

FIXTURE="testdata/typed_ir/neutral_owned_resource"
SOURCE_PINS={
 "go.mod":"16ac40bcf4b22ef058ddcc5390c0f0173a56b655e2cd88235a49fbf70165c2ca",
 "roster/roster.go":"89cae21dae43a7f84eadb3c46f2c232fc2d8364a90ee4ddb3f4aea296852d3e3",
 "roster/cursor.go":"3209bb3e588f398bac3befe7ea7b1d586ee3fd26c03fd1378f68609a5fdac5d6",
 "cmd/probe/main.go":"0282e0ff132f10230e0ba8b5ca2ddf9d7a5c57937fea360652c1781f857a1765"
}
HAND_SOURCE="testdata/typed_ir/neutral_owned_resource/derived_ordinary/hand_operations.rs"
HAND_SHA="9821f46dcc1683fbf91633cb2716a3d90567f32a6bdf2a1196e439718f8353a6"
GO_PIN=(15434598,"d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65")
RUST_PIN=(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d")
CARGO_PIN=(40754960,"6bbe4f5601b419b69ec2001b5e64c997770f620e1493ad7007b78e505457796f")
NATIVE_ZIP=(1143992,"a65c2934e884b41c67c00231a881b0377454e8dc33ab7ad432a9a817cd5b4b71")
NATIVE_BINARY=(1856335,"48d25eb84a97e6114cd2a6104f464be5d82f32e44d25a788351e3b66413d8edb")
NATIVE_STATUS=(275,"4d4774acce076fdcd7f94404c84592b9d4b08c9bb38ce0e1a1ec138964d8e1f6")
NATIVE_SOURCE=(3296,"7930bade7df2b315ec791027be0217ae4a0b26e9a194ff3d795ec9e5cdb3c1ec")
NATIVE_STDERR=(448,"33b35e9b1b680067eb148ccfd6c03815a16fc23417dbf6307ddbdec32019f255")
EXPECTED=b"""disabled true true false
nil-owner true true
owners true true true false
first true true 2 17 18
fresh true 17 false
empty-missing true true 0 true true true true false true
cursors true true true false true
view true true 17
copy true 2 8 17 18 true
next true true true 0 true 17
seek true true 19
cursor-miss true false true true true
retired true true true true true true
close-cursor true true true
independent true 29 true
root-identity false
"""
PKG="example.com/rosterprobe/roster"
RESOURCE_ID="go.resource/v1:"+PKG+"#Roster"
CHILD_ID="go.resource/v1:"+PKG+"#RosterCursor"
INTERFACE=PKG+"#Cursor"
def parent_id(name):
    return "go.func/v1:"+PKG+"#Open" if name=="Open" else "go.method/v1:"+PKG+"#Roster."+name
def child_id(name):return "go.method/v1:"+PKG+"#RosterCursor."+name
CONTRACTS=[
 (parent_id("Open"),"owner","Open","construct_owned","open_fields",None),
 (parent_id("Read"),"owner","Read","read_owned","read",None),
 (parent_id("Has"),"owner","Has","read_owned","has",None),
 (parent_id("Cursor"),"owner","Cursor","derive_owned_interface","derive",None),
 (parent_id("Close"),"owner","Close","retire_idempotent","close",None),
 (child_id("Read"),"child","Read","read_owned","cursor_read",parent_id("Read")),
 (child_id("Has"),"child","Has","read_owned","cursor_has",parent_id("Has")),
 (child_id("Next"),"child","Next","write_error","next",None),
 (child_id("Seek"),"child","Seek","write_error","seek",None),
 (child_id("View"),"child","View","read_view","cursor_view",None),
 (child_id("Copy"),"child","Copy","generated_method","",None),
 (child_id("Close"),"child","Close","retire_idempotent","close_cursor",None)
]
EXPECTED_DECLARATIONS={
  "go.func/v1:example.com/rosterprobe/roster#Open": {
    "go_file": "roster/roster.go",
    "go_sha256": "89cae21dae43a7f84eadb3c46f2c232fc2d8364a90ee4ddb3f4aea296852d3e3",
    "declaration_sha256": "57c28935ba422c79248f1e80e303518494eb710a31e030813af479a4d4e28130",
    "body_sha256": "2d438ad683193f471e5b66e38c5e8c3741e874998f6ab360620d6000cae1bcfb",
    "role": "function",
    "function": "Open",
    "line": 18,
    "column": 6,
    "generic": False
  },
  "go.method/v1:example.com/rosterprobe/roster#Roster.Read": {
    "go_file": "roster/roster.go",
    "go_sha256": "89cae21dae43a7f84eadb3c46f2c232fc2d8364a90ee4ddb3f4aea296852d3e3",
    "declaration_sha256": "a1b348dc9c028d4818a243bedd38a578f3eca2c7fc76cc2f777ef38a69cb437e",
    "body_sha256": "dad0d999396671b942f963ea00ec49aa7480f0ee13b20f101cc610c48ff236e1",
    "role": "method",
    "function": "Read",
    "line": 25,
    "column": 18,
    "generic": False,
    "pointer": True
  },
  "go.method/v1:example.com/rosterprobe/roster#Roster.Has": {
    "go_file": "roster/roster.go",
    "go_sha256": "89cae21dae43a7f84eadb3c46f2c232fc2d8364a90ee4ddb3f4aea296852d3e3",
    "declaration_sha256": "01a84e77845e3d500e2ae7d54f8a2b764678366d77ddff1cc8741d37f8e65df5",
    "body_sha256": "61bed5b70a0398ba701e9547acd2450d3a310cdece05309f327b4ab31c235cf2",
    "role": "method",
    "function": "Has",
    "line": 38,
    "column": 18,
    "generic": False,
    "pointer": True
  },
  "go.method/v1:example.com/rosterprobe/roster#Roster.Cursor": {
    "go_file": "roster/roster.go",
    "go_sha256": "89cae21dae43a7f84eadb3c46f2c232fc2d8364a90ee4ddb3f4aea296852d3e3",
    "declaration_sha256": "fa081857c40eac19cc767734ed601709976081cbacbae687ea56d52a14cc1d33",
    "body_sha256": "6b11726fe81cc2d2eac3256a8877fea3f0c5f672f65b4014d310c4097f591724",
    "role": "method",
    "function": "Cursor",
    "line": 45,
    "column": 18,
    "generic": False,
    "pointer": True
  },
  "go.method/v1:example.com/rosterprobe/roster#Roster.Close": {
    "go_file": "roster/roster.go",
    "go_sha256": "89cae21dae43a7f84eadb3c46f2c232fc2d8364a90ee4ddb3f4aea296852d3e3",
    "declaration_sha256": "40cf5cf3371e172a424f094cb762f4e55f8d546b10041113375f9a609a12a6fd",
    "body_sha256": "1610e3fffdecdc354a5a40317f9d534a617e51326281a4d3c875ffbfc67bab92",
    "role": "method",
    "function": "Close",
    "line": 52,
    "column": 18,
    "generic": False,
    "pointer": True
  },
  "go.method/v1:example.com/rosterprobe/roster#RosterCursor.Read": {
    "go_file": "roster/cursor.go",
    "go_sha256": "3209bb3e588f398bac3befe7ea7b1d586ee3fd26c03fd1378f68609a5fdac5d6",
    "declaration_sha256": "183f74c1d7e00ac038c22bf544fd6c988b1bb09a955e56a7316fd006ccc9791a",
    "body_sha256": "a47bd98b21e6a200c5fce7317e6452d1be8142e5a1066c45350ef9390aea7e43",
    "role": "method",
    "function": "Read",
    "line": 19,
    "column": 24,
    "generic": False,
    "pointer": True
  },
  "go.method/v1:example.com/rosterprobe/roster#RosterCursor.Has": {
    "go_file": "roster/cursor.go",
    "go_sha256": "3209bb3e588f398bac3befe7ea7b1d586ee3fd26c03fd1378f68609a5fdac5d6",
    "declaration_sha256": "c9724bc0a35258721db8d6185ea32b7315b63bea14c6c7c4f8300d0529034cca",
    "body_sha256": "cd5f0ae101fd0142da4864afe51362c6f706b8634921c2d0c37469931e5eefc0",
    "role": "method",
    "function": "Has",
    "line": 26,
    "column": 24,
    "generic": False,
    "pointer": True
  },
  "go.method/v1:example.com/rosterprobe/roster#RosterCursor.View": {
    "go_file": "roster/cursor.go",
    "go_sha256": "3209bb3e588f398bac3befe7ea7b1d586ee3fd26c03fd1378f68609a5fdac5d6",
    "declaration_sha256": "46e2e79c883f03acfd89bb5734ef1db6cd05d37afc09880c8ca35ac2025a8b84",
    "body_sha256": "32663775dfdd27c6fc86002e6dc3fe3217790ed1fc659b5cf3673e754750a8c6",
    "role": "method",
    "function": "View",
    "line": 50,
    "column": 24,
    "generic": False,
    "pointer": True
  },
  "go.method/v1:example.com/rosterprobe/roster#RosterCursor.Copy": {
    "go_file": "roster/cursor.go",
    "go_sha256": "3209bb3e588f398bac3befe7ea7b1d586ee3fd26c03fd1378f68609a5fdac5d6",
    "declaration_sha256": "b8ee2045dc7a29c07581990241746d5f7cf63d53c7f224a445b6a68e6cd20ce2",
    "body_sha256": "28a9488857512734d6e80cd6c7434d61c2d3b96a4af55d9ebcb1b0717064c6ac",
    "role": "method",
    "function": "Copy",
    "line": 61,
    "column": 24,
    "generic": False,
    "pointer": True
  },
  "go.method/v1:example.com/rosterprobe/roster#RosterCursor.Next": {
    "go_file": "roster/cursor.go",
    "go_sha256": "3209bb3e588f398bac3befe7ea7b1d586ee3fd26c03fd1378f68609a5fdac5d6",
    "declaration_sha256": "e39ac7c4f9a329912e089d0b900221c5dda03bfc8a804a08fdfb46ab19e4e8f1",
    "body_sha256": "529588dc30372ec9d9ad847f851cd13c6777957970fd7e6a4238733bdd8c6256",
    "role": "method",
    "function": "Next",
    "line": 33,
    "column": 24,
    "generic": False,
    "pointer": True
  },
  "go.method/v1:example.com/rosterprobe/roster#RosterCursor.Seek": {
    "go_file": "roster/cursor.go",
    "go_sha256": "3209bb3e588f398bac3befe7ea7b1d586ee3fd26c03fd1378f68609a5fdac5d6",
    "declaration_sha256": "f470e783d69caa7539e001bee6df9b70e0525f505f0215378c890df925147adc",
    "body_sha256": "4bb646af2191fb877ae36c7158d21ea6f40c5986f3efa140ee92763c5c0259e0",
    "role": "method",
    "function": "Seek",
    "line": 41,
    "column": 24,
    "generic": False,
    "pointer": True
  },
  "go.method/v1:example.com/rosterprobe/roster#RosterCursor.Close": {
    "go_file": "roster/cursor.go",
    "go_sha256": "3209bb3e588f398bac3befe7ea7b1d586ee3fd26c03fd1378f68609a5fdac5d6",
    "declaration_sha256": "8a92157a58db4a3df71ea484b85f6399b0a1242949f38db8a519dd819b14f8d5",
    "body_sha256": "fc26457deb232dbe180cb9ca73ff94c4105b84f48ac9834593a2d8a6bd47383e",
    "role": "method",
    "function": "Close",
    "line": 72,
    "column": 24,
    "generic": False,
    "pointer": True
  }
}

OWNER_SOURCE={"package":PKG,"type":"Roster","go_file":"roster/roster.go","go_sha256":SOURCE_PINS["roster/roster.go"],
 "type_sha256":"e3c4cf28853e3b8cc1f737ed1d935c535bd1a203b423415c81332afb4f118e48",
 "rust_file":"hand_operations.rs","rust_sha256":HAND_SHA,"state":"Roster"}
CHILD_SOURCE={"package":PKG,"type":"RosterCursor","go_file":"roster/cursor.go","go_sha256":SOURCE_PINS["roster/cursor.go"],
 "type_sha256":"7abb01bac6294d211641da16849fb174b7518ca7701229c59e3e3b53e527723a","state":"Cursor"}
ERROR_ROOTS=[
 {"variable":"ErrClosed","go_file":"roster/roster.go","go_sha256":SOURCE_PINS["roster/roster.go"],
  "declaration_sha256":"6731ce37e64ea2cf453a52fd4af6d7a5843f919684e074993bd3fa4b8e53028d",
  "rhs_sha256":"142ee38726657a08064601a90e2b206560b36bbf99170c12cb4dd527f10d6ee9"},
 {"variable":"ErrDisabled","go_file":"roster/roster.go","go_sha256":SOURCE_PINS["roster/roster.go"],
  "declaration_sha256":"a0f1a9cce768aa89bb3d7633ade45bc32df91544f0bc41009452aaa973434dd9",
  "rhs_sha256":"db8d743d74315afa49e8258e4a75002b1ede367e05fdee3694f87d825c64a71f"}
]
RUNTIME={
 "src/go_native_local_resource.rs":"47b0e19f3a8ca0276c5713be08cb271084aed383da28060a404a210c55a07ebc",
 "src/go_native_readonly_snapshot.rs":"378137f4b0780812167dc20ccd6f0db79b604065f3b61bf88e9299bfb1f9825d",
 "src/go_native_owned_resource_lifecycle.rs":"2a1b3de98e23bd4043a544bb13f6a99c70c244fb5003ac2fb35e7e0b2d695678",
 "src/go_native_derived_copy.rs":"aad5ea7869489d398005c25105fcf10d4ab6eca410a188adb0450850cc26fa87"
}
WRAPPER_ORDER=[child_id(x) for x in ("Read","Has","Next","Seek","View","Close")]+[parent_id(x) for x in ("Open","Read","Has","Cursor","Close")]
WRAPPERS={decl:"src/manual_adapter_"+str(j+1)+".rs" for j,decl in enumerate(WRAPPER_ORDER)}
PHASE="initial";PROOF=None
def req(ok,msg):
    if not ok:raise ValueError(msg)
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def raw(p,expected=None):
    req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),
        "different physical exact source/input "+str(p))
    b=p.read_bytes()
    if expected is not None:req((len(b),sha(b))==expected,"different exact physical binary "+str(p))
    return b
def write(p,b):
    p.parent.mkdir(parents=True,exist_ok=True)
    with p.open("xb") as f:f.write(b)
def emit(p,v):write(p,(json.dumps(v,indent=2,sort_keys=True)+"\n").encode())
def census(root):
    result={}
    for p in sorted(root.rglob("*")):
        req(not p.is_symlink(),"unexpected source symlink")
        if p.is_dir():continue
        result[p.relative_to(root).as_posix()]=pin(raw(p))
    return result
def freeze(root):
    for p in root.rglob("*"):p.chmod(stat.S_IMODE(p.stat().st_mode)&~0o222)
    root.chmod(stat.S_IMODE(root.stat().st_mode)&~0o222)
def run(proof,tag,argv,cwd,env,timeout=180):
    argv=[str(x) for x in argv]
    emit(proof/(tag+".request.json"),{"argv":argv,"cwd":str(cwd),"environment":env})
    start=time.monotonic_ns()
    try:r=subprocess.run(argv,cwd=cwd,env=env,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=False,timeout=timeout)
    except subprocess.TimeoutExpired as exc:
        write(proof/(tag+".stdout"),exc.stdout or b"");write(proof/(tag+".stderr"),exc.stderr or b"")
        emit(proof/(tag+".status.json"),{"timed_out":True});raise
    write(proof/(tag+".stdout"),r.stdout);write(proof/(tag+".stderr"),r.stderr)
    emit(proof/(tag+".status.json"),{"exit":r.returncode,"elapsed_ns":time.monotonic_ns()-start,
        "stdout":pin(r.stdout),"stderr":pin(r.stderr)})
    req(r.returncode==0,"failed actual process "+tag)
    return r.stdout,r.stderr


def strict_json(b):
    def object_from_pairs(pairs):
        obj={}
        for k,v in pairs:
            req(k not in obj,"duplicate JSON object key "+k)
            obj[k]=v
        return obj
    return json.loads(b,object_pairs_hook=object_from_pairs)


def check_manifest(raw_bytes):
    m=strict_json(raw_bytes)
    req(set(m)=={"schema","resource","child","adapters","error_roots"} and m["schema"]=="go2rust-manual-adapters/v10"
        and m["resource"]==OWNER_SOURCE and m["child"]==CHILD_SOURCE
        and {r["variable"]:r for r in m["error_roots"]}=={r["variable"]:r for r in ERROR_ROOTS} and len(m["error_roots"])==2,
        "different exact checked parent/child/root manifest")
    rows=m["adapters"]
    req(len(rows)==len({x["id"] for x in rows})==12 and [x["id"] for x in rows]==[row[0] for row in CONTRACTS],
        "different exact source contract manifest roster")
    for source,expected in zip(rows,CONTRACTS):
        identity,owner,name,mode,hand,delegate=expected;decl=EXPECTED_DECLARATIONS[identity]
        expect={"id":identity,"owner":owner,"function":name,"mode":mode,"hand":hand,
                "go_file":decl["go_file"],"go_sha256":decl["go_sha256"],
                "declaration_sha256":decl["declaration_sha256"],"body_sha256":decl["body_sha256"]}
        if delegate is not None:expect.update(delegate=delegate,delegate_fields=["index"])
        req({k:v for k,v in source.items() if k!="abi_sha256"}==expect
            and re.fullmatch("[0-9a-f]{64}",source["abi_sha256"]),"different actual source/ABI operation "+identity)
    return m

def span_source(data,file,span,digest):
    req(set(span)=={"File","Start","End"} and type(span["File"])is int and span["File"]>0
        and file in data and 0<=span["Start"]<span["End"]<=len(data[file]),
        "different actual physical source span")
    value=data[file][span["Start"]:span["End"]]
    req(sha(value)==digest,"different actual physical source region hash")
    return value

def check_receipts(out,manifest,manifest_bytes,physical,data):
    file_manifest=strict_json(raw(out/"go2rust-manifest.json"))
    expected_files={
        "roster/roster.go":{"go":"roster/roster.go","rust":"src/go/roster/roster.rs","package":PKG,
            "role":"production","sha256":SOURCE_PINS["roster/roster.go"]},
        "roster/cursor.go":{"go":"roster/cursor.go","rust":"src/go/roster/cursor.rs","package":PKG,
            "role":"production","sha256":SOURCE_PINS["roster/cursor.go"]},
        "cmd/probe/main.go":{"go":"cmd/probe/main.go","rust":"src/go/cmd/probe/main.rs","package":"example.com/rosterprobe/cmd/probe",
            "role":"production","sha256":SOURCE_PINS["cmd/probe/main.go"]}
    }
    req(file_manifest["schema"]=="go2rust-manifest/v1" and file_manifest["backend"]=="typed-ir"
        and len(file_manifest["files"])==3 and {x["go"]:x for x in file_manifest["files"]}==expected_files and not file_manifest.get("not_selected"),
        "different actual three generated original source counterparts")
    ir=strict_json(raw(out/"go2rust-typed-ir.json"))
    req(ir["schema"]=="go2rust-typed-ir/v1" and ir["backend"]=="typed-ir" and ir["legacy_fallback"] is False
        and ir["files"]==3 and ir["packages"]==2 and ir["original_test_roots"]==0 and ir["functions"]>=12 and ir["operations"]>=1,
        "different actual generated ordinary typed IR scope")
    receipt=strict_json(raw(out/"go2rust-manual-adapters.json"))
    req(receipt["schema"]=="go2rust-manual-adapters/receipt-v9" and receipt["manifest_path"]=="adapters.json"
        and receipt["manifest_sha256"]==sha(manifest_bytes) and receipt["manual_bodies"]==11
        and receipt["manual_wrapper_operations"]>0 and receipt["generated_operations"]>0 and receipt["generated_package_initializers"]>0,
        "different actual ordinary source-owned derived receipt")
    owned=receipt["owned_resource"]
    req(owned["id"]==RESOURCE_ID and owned["source"]==OWNER_SOURCE and owned["hand_path"]=="src/hand_operations.rs"
        and owned["hand_sha256"]==HAND_SHA==physical["src/hand_operations.rs"]["sha256"]
        and owned["root_module_path"]=="src/generated_resource.rs" and owned["root_module_sha256"]==physical["src/generated_resource.rs"]["sha256"]
        and owned["runtime_sha256"]==RUNTIME and all(physical[name]["sha256"]==digest for name,digest in RUNTIME.items())
        and not owned.get("ordinary_forwarding"),"different generated parent/hand/runtime/root scope")
    roots=owned["error_roots"]
    req(len(roots)==len({r["id"] for r in roots})==2 and {r["id"]:r["source"] for r in roots}
        =={PKG+"#"+r["variable"]:r for r in ERROR_ROOTS} and len({r["symbol"] for r in roots})==2
        and all(type(r["symbol"])is int and r["symbol"]>0 for r in roots),"different actual generated initialized error identities")
    by_spec={r["id"]:r for r in manifest["adapters"]}
    rows=receipt["adapters"];by_decl={r["declaration_id"]:r for r in rows}
    req(len(rows)==len(by_decl)==11 and set(by_decl)==set(WRAPPERS)
        and {name for name in physical if re.fullmatch(r"src/manual_adapter_[0-9]+\.rs",name)}==set(WRAPPERS.values()),
        "different exact eleven per-declaration wrapper files")
    req(len({r["instance"] for r in rows})==11 and len({r["symbol"] for r in rows})==11
        and all(type(r["instance"])is int and r["instance"]>0 and type(r["symbol"])is int and r["symbol"]>0 for r in rows),
        "different actual distinct wrapper instance/symbol roster")
    for identity,row in by_decl.items():
        source=by_spec[identity]
        req(row["go_file"]==source["go_file"] and row["go_sha256"]==source["go_sha256"] and row["go_package"]==PKG
            and row["declaration_sha256"]==source["declaration_sha256"] and row["body_sha256"]==source["body_sha256"]
            and row["owned_abi_sha256"]==source["abi_sha256"] and row["owned_operation"]==source["mode"]
            and row["hand_symbol"]==source["hand"] and row["operation_owner"]==source["owner"]
            and row["function"]==source["function"] and bool(row["go_signature"]) and row["role"]=="manual"
            and row["owned_resource_id"]==RESOURCE_ID and row["source_path"]=="src/hand_operations.rs"
            and row["input_rust_file"]=="hand_operations.rs" and row["rust_sha256"]==HAND_SHA
            and row["wrapper_path"]==WRAPPERS[identity] and row["wrapper_sha256"]==physical[row["wrapper_path"]]["sha256"]
            and row["original_rust"]==expected_files[source["go_file"]]["rust"] and not row.get("visible_byte_input"),
            "different actual source operation/wrapper/ABI link "+identity)
        if "delegate" in source:
            proof=row["delegated_read"]
            req(proof["derive_declaration"]==parent_id("Cursor") and proof["parent_declaration"]==source["delegate"]
                and proof["child_declaration"]==identity and proof["abi_sha256"]==source["abi_sha256"]
                and proof["parent_field"]=="parent" and proof["parent_field_index"]==0 and proof["child_closed_field"]=="closed"
                and proof["child_closed_field_index"]==2 and proof["parent_closed_field"]=="closed" and proof["parent_closed_field_index"]==1
                and proof["source_error_root"]==PKG+"#ErrClosed" and proof["go_file"]=="roster/cursor.go"
                and proof["go_sha256"]==SOURCE_PINS["roster/cursor.go"] and len(proof["fields"])==1 and
                proof["fields"][0]["name"]=="index" and proof["fields"][0]["child_field_index"]==1,
                "different actual delegated parent source contract")
            req(span_source(data,proof["go_file"],proof["call"],proof["call_sha256"])==("c.parent."+source["function"]+"(c.index)").encode(),
                "different exact delegated parent call")
            arg=proof["fields"][0]
            req(span_source(data,proof["go_file"],arg["source"],arg["source_sha256"])==b"c.index","different exact delegated argument")
        else:req(not row.get("delegated_read"),"unexpected delegate operation")
    child=owned["derived"]
    req(child["id"]==CHILD_ID and child["source"]==CHILD_SOURCE and child["interface"]==INTERFACE
        and child["derive_declaration"]==parent_id("Cursor") and child["parent_field"]=="parent"
        and type(child["actual_child_pointer_type"])is int and child["actual_child_pointer_type"]>0,
        "different actual derived child/interface resource proof")
    methods=child["actual_methods"];method_map={x["declaration"]:x for x in methods}
    req(len(methods)==len(method_map)==7 and set(method_map)=={child_id(x) for x in ("Read","Has","Next","Seek","View","Copy","Close")}
        and len({x["method"] for x in methods})==len({x["symbol"] for x in methods})==len({x["instance"] for x in methods})==7
        and all(type(x[k])is int and x[k]>0 for x in methods for k in ("method","symbol","instance")),
        "different actual complete concrete dynamic method set")
    for identity,m in method_map.items():
        if identity!=child_id("Copy"):
            row=by_decl[identity]
            req(m["symbol"]==row["symbol"] and m["instance"]==row["instance"],"dispatch not exact selected concrete hand bridge")
    generated=child["generated_method"];spec=by_spec[child_id("Copy")]
    req(generated=={"declaration":child_id("Copy"),"go_file":"roster/cursor.go","go_sha256":spec["go_sha256"],
        "declaration_sha256":spec["declaration_sha256"],"body_sha256":spec["body_sha256"],"abi_sha256":spec["abi_sha256"],
        "original_rust":"src/go/roster/cursor.rs","original_rust_sha256":physical["src/go/roster/cursor.rs"]["sha256"]},
        "Copy must retain actual original generated source counterpart, not a manual adapter")
    main=data["cmd/probe/main.go"]
    expected_calls={}
    for match in re.finditer(rb"\b(?:c|d|cAlias)\.(Read|Has|Next|Seek|View|Copy|Close)\([^)]*\)",main):
        expected_calls[(match.start(),match.end())]=child_id(match.group(1).decode())
    calls=child["actual_calls"]
    req(len(calls)==len(expected_calls)==14,"different actual selected interface call inventory")
    for site in calls:
        file=site["go_file"];span=site["source"];identity=site["target_declaration"]
        req(file=="cmd/probe/main.go" and expected_calls.pop((span["Start"],span["End"]),None)==identity,
            "different actual source dynamic call site")
        span_source(data,file,span,site["source_sha256"])
        m=method_map[identity]
        req(site["method"]==m["method"] and site["target_symbol"]==m["symbol"]
            and site["caller_instance"]>0 and site["block"]>0 and site["instruction"]>=0,"different actual dynamic dispatch binding")
    req(not expected_calls,"missing actual dynamic call")
    assertions=child["actual_assertions"]
    req(len(assertions)==1 and assertions[0]["go_file"]=="cmd/probe/main.go","different actual child comma-ok assertion")
    ass=assertions[0]
    req(span_source(data,ass["go_file"],ass["source"],ass["source_sha256"])==b"c.(*roster.RosterCursor)"
        and ass["caller_instance"]>0 and ass["block"]>0 and ass["instruction"]>=0,
        "different actual checked child concrete assertion")
    sv=child["source_transient_views"];iv=child["actual_transient_view_ir"]
    req(sv["view_declaration"]==child_id("View") and sv["generated_copy_declaration"]==child_id("Copy")
        and len(sv["views"])==2 and len(sv["copies"])==1,"different checked source transient consumer roster")
    expected_views={("cmd/probe/main.go","c.View()"),("roster/cursor.go","c.View()")}
    kinds={}
    for site in sv["views"]:
        file=site["go_file"]
        req(site["go_sha256"]==SOURCE_PINS[file] and site["concrete_declaration"]==child_id("View"),"different source view identity")
        call=span_source(data,file,site["call"],site["call_sha256"]).decode()
        req((file,call) in expected_views,"unexpected actual source view seed");expected_views.remove((file,call))
        for use in site["uses"]:
            span_source(data,file,use["span"],use["sha256"]);span_source(data,file,use["consumer"],use["consumer_sha256"])
            kinds[use["kind"]]=kinds.get(use["kind"],0)+1
    req(not expected_views and kinds=={"nil_test":2,"byte_read":1,"independent_copy_out":1},"different exact checked transient uses")
    cs=sv["copies"][0];file=cs["go_file"]
    req(file=="cmd/probe/main.go" and cs["go_sha256"]==SOURCE_PINS[file] and cs["destination_capacity"]==8
        and span_source(data,file,cs["call"],cs["call_sha256"])==b"c.Copy(dst)"
        and span_source(data,file,cs["allocation"],cs["allocation_sha256"])==b"make([]byte, 0, 8)"
        and len(cs["local_alias_windows"])==1,"different actual independent copy destination source")
    window=cs["local_alias_windows"][0]
    req(window["bound_mask"]==2 and window["constant_bounds"]==[8]
        and span_source(data,file,window["slice_span"],window["slice_sha256"])==b"dst[:8]",
        "different actual exact destination alias window")
    req(iv["Views"]==2 and iv["Copies"]==1 and iv["LocalViewSlots"]==2 and iv["ScalarObservations"]==3
        and iv["IndependentCopies"]==1 and iv["ViewLoads"]>=4,"different final actual IR transient consumer proof")
    bound=iv["copy_bound"];append_site=iv["copy_append"]
    req(iv["copy_growth_policy"]=="checked-source-no-growth-runtime-fenced"
        and bound["constructor"]==parent_id("Open") and bound["row_field"]=="rows" and bound["parent_field"]=="parent"
        and bound["max_view_bytes"]==2 and bound["min_destination_capacity"]==8 and bound["requires_runtime_no_growth"] is True,
        "different actual source and IR bounded Copy growth policy")
    req(span_source(data,"roster/roster.go",bound["constructor_literal"],bound["constructor_literal_sha256"])
        ==b"[][]byte{{opts.Seed, opts.Seed + 1}, {}, {opts.Seed + 2}}",
        "different exact source constructor row bound")
    ids={bound["constructor_literal"]["File"]:"roster/roster.go",append_site["span"]["File"]:"roster/cursor.go"}
    row_refs=[]
    for span in bound["row_read_sites"]:
        req(set(span)=={"File","Start","End"} and span["File"] in ids and 0<=span["Start"]<span["End"]<=len(data[ids[span["File"]]]),
            "different actual checked row reference span")
        row_refs.append(data[ids[span["File"]]][span["Start"]:span["End"]])
    req(sorted(row_refs)==sorted([b"r.rows",b"r.rows",b"r.rows",b"c.parent.rows",b"c.parent.rows"]),
        "different complete source outer row reference census")
    span=append_site["span"]
    req(append_site["instance"]==method_map[child_id("Copy")]["instance"] and append_site["block"]>0 and append_site["instruction"]>=0
        and data["roster/cursor.go"][span["Start"]:span["End"]]==b"append(dst[:0], v...)",
        "different actual generated Copy append site")
    counterpart=raw(out/"src/go/roster/cursor.rs")
    req(counterpart.count(b"crate::go_native_derived_copy::checked_copy(")==1
        and re.search(rb"crate::go_native_derived_copy::checked_copy\([^\n]+, 2i64, 8i64\)",counterpart),
        "missing exact generated bounded Copy no-growth runtime call")
    required={"src/main.rs","src/generated_resource.rs","src/hand_operations.rs"}|set(RUNTIME)|set(WRAPPERS.values())|{x["rust"] for x in expected_files.values()}
    req(required<=set(physical),"missing actual original generated caller/counterparts/shared hand and derived wrappers")
    return required,receipt

def main():
    global PHASE,PROOF
    parser=argparse.ArgumentParser();parser.add_argument("--repository",type=Path,required=True)
    parser.add_argument("--evidence",type=Path,required=True);parser.add_argument("--retained-native",type=Path,required=True)
    parser.add_argument("--retained-attempt",type=Path,required=True)
    a=parser.parse_args();repo=a.repository.resolve(strict=True);proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and proof.is_absolute() and proof.parent.resolve(strict=True)==proof.parent
        and not proof.exists() and repo not in proof.parents,"different fresh pinned Linux scope")
    proof.mkdir();PROOF=proof;work=proof.with_name(proof.name+"-work");work.mkdir()
    PHASE="exact_original_source_and_retained_native_custody"
    source={path:raw(repo/FIXTURE/path) for path in SOURCE_PINS}
    req(all(sha(body)==SOURCE_PINS[path] for path,body in source.items()),"different pinned original source")
    hand=raw(repo/HAND_SOURCE);req(sha(hand)==HAND_SHA,"different explicit handwritten operation asset")
    g=work/"go";g.mkdir()
    for name,body in source.items():write(g/name,body)
    before=census(g);write(g/"hand_operations.rs",hand)
    for child in (g/"roster",g/"cmd"):freeze(child)
    (g/"go.mod").chmod(0o444);(g/"hand_operations.rs").chmod(0o444)
    raw(a.retained_native,NATIVE_ZIP)
    with zipfile.ZipFile(a.retained_native) as z:
        rows=z.infolist();names=[i.filename for i in rows]
        req(len(names)==len(set(names))==45 and all(not i.is_dir() and not i.flag_bits&1
            and stat.S_IFMT(i.external_attr>>16) in (0,stat.S_IFREG) and "/" not in i.filename for i in rows),
            "different exact prior native proof archive scope")
        for name,expected in (("native-run.status.json",NATIVE_STATUS),("EXACT-SOURCE-OWNERSHIP.json",NATIVE_SOURCE),("native-run.stderr",NATIVE_STDERR)):
            value=z.read(name);req((len(value),sha(value))==expected,"different retained prior raw member "+name)
            write(proof/"retained"/name,value)
        status=strict_json(raw(proof/"retained/native-run.status.json"));custody=strict_json(raw(proof/"retained/EXACT-SOURCE-OWNERSHIP.json"))
        native_out=z.read("native-run.stdout");native_err=raw(proof/"retained/native-run.stderr")
        req(status["exit"]==0 and status["stdout"]==pin(native_out) and status["stderr"]==pin(native_err)
            and native_out==b"" and native_err==EXPECTED and len(native_err.splitlines())==16 and custody["actual_go_source"]==before,
            "different exact retained native/source transcript")
        native=z.read("native-neutral-executable");req((len(native),sha(native))==NATIVE_BINARY,"different retained native binary")
        native_pin=pin(native);del native
        write(proof/"retained/native-run.stdout",native_out)
    emit(proof/"SOURCE-OWNERSHIP.json",{"actual_go_source":before,"hand_operation_source":pin(hand),"retained_native":native_pin,"native_replayed":False,"native_materialized":False})
    PHASE="actual_compiler_tools_and_manifest"
    go=Path(shutil.which("go") or "").resolve(strict=True);raw(go,GO_PIN)
    rustup=Path(shutil.which("rustup") or "").resolve(strict=True)
    launch={"PATH":"/usr/bin:/bin","HOME":os.environ["HOME"],"RUSTUP_TOOLCHAIN":"1.93.1"}
    rust=Path(run(proof,"rustc-path",[rustup,"which","rustc"],work,launch)[0].decode().strip()).resolve(strict=True)
    cargo=Path(run(proof,"cargo-path",[rustup,"which","cargo"],work,launch)[0].decode().strip()).resolve(strict=True)
    raw(rust,RUST_PIN);raw(cargo,CARGO_PIN)
    tools=work/"rust-tools";tools.mkdir();empty=work/"empty";empty.mkdir();home=work/"home";home.mkdir()
    tmp=work/"tmp";tmp.mkdir();gcache=work/"go-cache";gcache.mkdir();gopath=work/"go-path";gopath.mkdir()
    modcache=work/"module-cache";modcache.mkdir();cargo_home=work/"cargo-home";cargo_home.mkdir()
    target=work/"cargo-target";target.mkdir()
    for n in ("cargo","rustc","rustdoc","cc","gcc","ar","as","ld","ranlib","strip"):
        physical=rust.parent/n if n in ("cargo","rustc","rustdoc") else Path(shutil.which(n) or "").resolve(strict=True)
        req(physical.is_file() and os.access(physical,os.X_OK),"missing actual Rust build tool "+n)
        (tools/n).symlink_to(physical)
    go_env={"PATH":str(go.parent)+":/usr/bin:/bin","HOME":str(home),"TMPDIR":str(tmp),
        "GOPATH":str(gopath),"GOMODCACHE":str(modcache),"GOCACHE":str(gcache),
        "GOTOOLCHAIN":"local","GOENV":"off","GOWORK":"off","GOFLAGS":"","GOOS":"linux","GOARCH":"amd64",
        "GOAMD64":"v1","CGO_ENABLED":"0","GOMAXPROCS":"2","GOTELEMETRY":"off","GOEXPERIMENT":"",
        "GODEBUG":"","GOFIPS140":"off","GOCACHEPROG":"","GOPROXY":"off","GONOPROXY":"none","GOSUMDB":"off","GOVCS":"*:off",
        "LC_ALL":"C","TZ":"UTC"}
    run(proof,"go-telemetry-off",[go,"telemetry","off"],repo,go_env)
    keys=sorted(k for k in go_env if (k.startswith("GO") and k!="GOMAXPROCS") or k=="CGO_ENABLED")+["GOVERSION","GOROOT"]
    observed=json.loads(run(proof,"go-effective-env",[go,"env","-json",*keys],repo,go_env)[0])
    req(all(observed[k]==("go1.26.3" if k=="GOVERSION" else str(go.parent.parent) if k=="GOROOT"
        else "" if k=="GOENV" else go_env[k]) for k in keys),"different actual Go profile")
    rust_env={"PATH":str(tools),"HOME":str(home),"TMPDIR":str(tmp),"RUSTUP_TOOLCHAIN":"1.93.1",
        "RUSTC":str(rust),"CARGO_HOME":str(cargo_home),"CARGO_TARGET_DIR":str(target),
        "CARGO_NET_OFFLINE":"true","LC_ALL":"C","TZ":"UTC"}
    run_env=dict(rust_env,PATH=str(empty))
    req(not shutil.which("go",path=rust_env["PATH"]) and not shutil.which("go",path=run_env["PATH"]),"unexpected Go on Rust PATH")
    run(proof,"rustc-version",[rust,"--version","--verbose"],work,rust_env)
    run(proof,"cargo-version",[cargo,"--version","--verbose"],work,rust_env)

    manifest_path=g/"adapters.json"
    # The previous actual author succeeded. Rejoin its exact physical output and
    # raw first refusal without re-running the author or old native.
    raw(a.retained_attempt,(16382,"4eb199dc6046f01823390f128fe8bd73220c94b2fc4090aac01d01f536775fa7"))
    with zipfile.ZipFile(a.retained_attempt) as z:
        entries=z.infolist();names=[x.filename for x in entries]
        req(len(names)==len(set(names))==44 and all(not x.is_dir() and not x.flag_bits&1
            and stat.S_IFMT(x.external_attr>>16) in (0,stat.S_IFREG)
            and not PurePosixPath(x.filename).is_absolute() and ".." not in PurePosixPath(x.filename).parts for x in entries),
            "different exact earlier actual qualification archive scope")
        for name,expected in (
        ("SOURCE-OWNERSHIP.json",(893,"5a381be177bd2d8ade3b2e816ddeb4907d58e1edcbc413e5ebd38ad545771635")),
        ("STOP.json",(131,"202829da0c0fcbb62bfc527e3cb60a1b65ce561268d16547b88cf47e1a6dfad2")),
        ("ACTUAL-COMPILER.json",(104,"b1d5ac3fbe960491f65a36230dfe868f8a5c82acd890efc19835c6ee8b86d030")),
        ("actual-checked-v10-manifest-author.request.json",(1398,"8315a999e91b515623c2706085e7ea4a304829fb6cb8088031ce50c8fd9fdb92")),
        ("actual-checked-v10-manifest-author.status.json",(278,"ba0cd5f317f0cf23c2e9b5b6df607c58a7a3eea3ee465779389a260d5ca59cf5")),
        ("actual-checked-v10-manifest-author.stderr",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
        ("actual-checked-v10-manifest-author.stdout",(54,"27f824a5753c9ad937db6a2008ca02a3e0a49059d2c0016ff4c3dd601387fe27")),
        ("actual-ordinary-translate.request.json",(1547,"590d341026f598bd7db1694db87326f43673ca17e50419713da4fafac28df67b")),
        ("actual-ordinary-translate.status.json",(276,"db62ff18f65e90baf0b14f7d15039a318468b441058996ac47c4755fa4e4c8f0")),
        ("actual-ordinary-translate.stderr",(108,"5cac6c742dab4a8f609d6c54292e7b066731f48295318c1c9901ea05f32c1f7c")),
        ("actual-ordinary-translate.stdout",(0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")),
        ("adapters.json",(8889,"6b74828ebcece19ee81f6a7c38c6a760a3f18b37b46eb9230d4bea98b761be11")),
        ):
            body=z.read(name);req((len(body),sha(body))==expected,"different exact retained qualification member "+name)
            write(proof/"retained-attempt"/name,body)
    previous=proof/"retained-attempt"
    req(raw(previous/"SOURCE-OWNERSHIP.json")==raw(proof/"SOURCE-OWNERSHIP.json"),"different exact prior original source/hand/native ownership")
    for tag,expected_exit in (("actual-checked-v10-manifest-author",0),("actual-ordinary-translate",2)):
        status=strict_json(raw(previous/(tag+".status.json")))
        req(status["exit"]==expected_exit and status["stdout"]==pin(raw(previous/(tag+".stdout")))
            and status["stderr"]==pin(raw(previous/(tag+".stderr"))),"different prior actual process custody")
    manifest_bytes=raw(previous/"adapters.json");manifest=check_manifest(manifest_bytes);write(manifest_path,manifest_bytes)
    write(proof/"adapters.json",manifest_bytes)
    freeze(g);frozen=census(g)
    req({name:row for name,row in frozen.items() if name not in ("adapters.json","hand_operations.rs")}==before
        and raw(g/"hand_operations.rs")==hand,"original typed author mutated original source/hand asset")
    compiler=work/"go2rust";run(proof,"compiler-build",[go,"build","-trimpath","-buildvcs=false","-o",compiler,"."],repo,go_env,timeout=300)
    compiler_pin=pin(raw(compiler));emit(proof/"ACTUAL-COMPILER.json",compiler_pin)
    PHASE="actual_ordinary_generated_derived_interface_caller"
    out=proof/"generated";run(proof,"actual-ordinary-translate",[compiler,"translate","--backend","typed-ir","--source",g,
        "--package","./cmd/probe","--tests","omit","--postprocess","none","--manual-adapters",manifest_path,"--out",out],
        work,dict(go_env,PATH=str(go.parent)+":"+str(tools)+":/usr/bin:/bin"),timeout=300)
    physical=census(out)
    req("Cargo.toml" in physical and "Cargo.lock" in physical,"missing actual locked generated Cargo crate")
    required,receipt=check_receipts(out,manifest,manifest_bytes,physical,source)
    emit(proof/"GENERATED-PHYSICAL-CENSUS.json",physical);req(census(g)==frozen and pin(raw(compiler))==compiler_pin,"source or compiler changed")
    freeze(out)
    PHASE="actual_go_free_generated_derived_debug_release"
    meta=strict_json(run(proof,"cargo-metadata",[cargo,"metadata","--offline","--locked","--format-version","1"],out,rust_env)[0])
    req(len(meta["packages"])==len(meta["workspace_members"])==1,"unexpected external dependency in neutral derived output")
    bins=[t for t in meta["packages"][0]["targets"] if t["kind"]==["bin"]];req(len(bins)==1,"different generated binary target")
    units,_=run(proof,"actual-generated-bounded-copy-units",[cargo,"test","--offline","--locked","go_native_derived_copy::tests::"],out,rust_env,timeout=300)
    req(b"2 passed; 0 failed" in units and b"exact_non_growing_copy_preserves_destination_and_empty_identity ... ok" in units
        and b"out_of_bound_or_growth_refuses_before_destination_write ... ok" in units,
        "missing actual generated helper no-growth/rejection tests")
    name=bins[0]["name"];profiles=[]
    for mode in ("debug","release"):
        flags=["--release"] if mode=="release" else []
        build,_=run(proof,mode+"-cargo-build",[cargo,"build","--offline","--locked","--message-format=json-render-diagnostics",*flags],out,rust_env,timeout=300)
        records=[strict_json(line) for line in build.splitlines() if line.startswith(b"{")]
        matches=[x for x in records if x.get("reason")=="compiler-artifact" and x.get("executable") and x["target"]["kind"]==["bin"] and x["target"]["name"]==name]
        req(len(matches)==1 and any(x.get("reason")=="build-finished" and x.get("success") for x in records),"different actual Cargo generated target")
        exe=Path(matches[0]["executable"]).resolve(strict=True)
        req(exe==target/mode/name and Path(matches[0]["manifest_path"])==out/"Cargo.toml","different actual executable target")
        dep=raw(target/mode/(name+".d"));rules=[x for x in dep.decode().splitlines() if x.startswith(str(exe)+": ")]
        req(len(rules)==1,"missing unique actual executable dependency rule")
        deps=rules[0].split(": ",1)[1].split();req(len(deps)==len(set(deps)),"duplicate actual executable dependency")
        linked={}
        for source_name in sorted(deps):
            path=Path(source_name)
            if path.suffix!=".rs":continue
            req(path.is_absolute() and out in path.parents and path.resolve(strict=True)==path,"outside actual generated Rust source")
            rel=path.relative_to(out).as_posix()
            req(rel in physical and pin(raw(path))==physical[rel],"different actual linked source digest")
            linked[rel]=physical[rel]
        req(required<=set(linked),"missing actual original caller/counterparts/hand/derived wrapper physical link")
        emit(proof/(mode+"-ACTUAL-LINKED-RUST-SOURCE.json"),linked);write(proof/(mode+"-executable.d"),dep)
        ep=pin(raw(exe));stdout,stderr=run(proof,mode+"-application",[exe],work,run_env)
        req(stdout==native_out and stderr==native_err and pin(raw(exe))==ep and census(out)==physical and census(g)==frozen,
            "different actual ordinary generated derived caller behavior or source")
        write(proof/(mode+"-application"),raw(exe))
        profiles.append({"mode":mode,"binary":ep,"dep":pin(dep),"actual_linked_rust_source":linked,"stdout":pin(stdout),"stderr":pin(stderr)})
    req(profiles[0]["actual_linked_rust_source"]==profiles[1]["actual_linked_rust_source"] and
        all(raw(repo/FIXTURE/path)==body for path,body in source.items()) and raw(repo/HAND_SOURCE)==hand and pin(raw(compiler))==compiler_pin,
        "different actual D/R generated source/prior custody")
    emit(proof/"RESULT.json",{"schema":"actual-v10-owned-derived-ordinary-caller/v1","status":"PASS","compiler":compiler_pin,
        "native":native_pin,"native_replayed":False,"native_materialized":False,"manifest_author_replayed":False,"manifest_author_retained":pin(manifest_bytes),"native_stderr":pin(native_err),"actual_transcript_lines":16,
        "actual_generated_ordinary_go_caller":True,"actual_generated_interface":True,"source_error_root_identity":True,
        "generated_copy_method":True,"manual_wrappers":11,"declared_contracts":12,"dynamic_methods":7,"dynamic_calls":14,
        "profiles":profiles,"original_TreeDB_execution":False})
    print("PASS actual ordinary generated derived owner/child caller with exact retained native and Go-free debug/release")

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,subprocess.TimeoutExpired) as e:
        if PROOF is not None:emit(PROOF/"STOP.json",{"phase":PHASE,"reason":str(e)})
        print("STOP: "+str(e),file=sys.stderr);raise SystemExit(1)
