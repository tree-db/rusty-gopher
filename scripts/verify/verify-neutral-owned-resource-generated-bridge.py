#!/usr/bin/env python3
"""Actual compiler-emitted neutral owned-resource wrapper subset qualification.
No original native replay, no generated ordinary caller, Go interface boxing
or root initialization authority claimed. The declared eight wrappers are
compiled and run with a separately handwritten whole witness and hand body.
"""
import argparse, hashlib, json, os, re, shutil, stat, subprocess, sys, time, zipfile
from pathlib import Path

SOURCES={
  "internal/compiler/runtime/go_native_owned_resource_lifecycle.rs": [
    "2a1b3de98e23bd4043a544bb13f6a99c70c244fb5003ac2fb35e7e0b2d695678",
    "runtime"
  ],
  "testdata/typed_ir/neutral_owned_resource/go.mod": [
    "16ac40bcf4b22ef058ddcc5390c0f0173a56b655e2cd88235a49fbf70165c2ca",
    "original_go"
  ],
  "testdata/typed_ir/neutral_owned_resource/roster/roster.go": [
    "89cae21dae43a7f84eadb3c46f2c232fc2d8364a90ee4ddb3f4aea296852d3e3",
    "original_go"
  ],
  "testdata/typed_ir/neutral_owned_resource/roster/cursor.go": [
    "3209bb3e588f398bac3befe7ea7b1d586ee3fd26c03fd1378f68609a5fdac5d6",
    "original_go"
  ],
  "testdata/typed_ir/neutral_owned_resource/cmd/probe/main.go": [
    "0282e0ff132f10230e0ba8b5ca2ddf9d7a5c57937fea360652c1781f857a1765",
    "original_go"
  ],
  "internal/compiler/runtime/go_memory.rs": [
    "996f4daefea2a27b565920eb9d21f172a0ae46d55a6a660c54e17841d127bd79",
    "retained_runtime"
  ],
  "internal/compiler/runtime/go_native_local_resource.rs": [
    "47b0e19f3a8ca0276c5713be08cb271084aed383da28060a404a210c55a07ebc",
    "retained_runtime"
  ],
  "internal/compiler/runtime/go_native_readonly_snapshot.rs": [
    "378137f4b0780812167dc20ccd6f0db79b604065f3b61bf88e9299bfb1f9825d",
    "retained_runtime"
  ],
  "testdata/typed_ir/neutral_owned_resource/generated_wrapper/hand_operations.rs": [
    "6de88cdd6facf3f84da479c54faf70f0a3369bdcb066611bbe386b27c4fc811e",
    "hand_operations"
  ],
  "testdata/typed_ir/neutral_owned_resource/generated_wrapper/main.rs": [
    "b607c82e5fc32c4d7db65ff2d5b7f8505139adb9d659b5c06221f73c8ed9459e",
    "hand_witness"
  ]
}
FIXTURE="testdata/typed_ir/neutral_owned_resource"
GO_PIN=(15434598,"d68b7abbc40d0844f673f6cf06ae3cded225c50437c6454fa37ef178d079fe65")
RUST_PIN=(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d")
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


# Exact checked compiler receipt rows are substituted from the independently
# reviewed compiler test contract before publication.
EXPECTED_CONTRACTS={
  "go.func/v1:example.com/rosterprobe/roster#Open": {
    "mode": "construct_owned",
    "wrapper": "open",
    "hand": "open"
  },
  "go.method/v1:example.com/rosterprobe/roster#Roster.Read": {
    "mode": "read_owned",
    "wrapper": "read",
    "hand": "read"
  },
  "go.method/v1:example.com/rosterprobe/roster#Roster.Has": {
    "mode": "read_owned",
    "wrapper": "has",
    "hand": "has"
  },
  "go.method/v1:example.com/rosterprobe/roster#Roster.Cursor": {
    "mode": "derive_owned_interface",
    "wrapper": "cursor",
    "hand": "derive"
  },
  "go.method/v1:example.com/rosterprobe/roster#Roster.Close": {
    "mode": "retire_idempotent",
    "wrapper": "close",
    "hand": "close"
  },
  "go.method/v1:example.com/rosterprobe/roster#RosterCursor.Read": {
    "mode": "read_owned"
  },
  "go.method/v1:example.com/rosterprobe/roster#RosterCursor.Has": {
    "mode": "read_owned"
  },
  "go.method/v1:example.com/rosterprobe/roster#RosterCursor.View": {
    "mode": "read_view"
  },
  "go.method/v1:example.com/rosterprobe/roster#RosterCursor.Copy": {
    "mode": "generated_method"
  },
  "go.method/v1:example.com/rosterprobe/roster#RosterCursor.Next": {
    "mode": "write_error",
    "wrapper": "next",
    "hand": "next"
  },
  "go.method/v1:example.com/rosterprobe/roster#RosterCursor.Seek": {
    "mode": "write_error",
    "wrapper": "seek",
    "hand": "seek"
  },
  "go.method/v1:example.com/rosterprobe/roster#RosterCursor.Close": {
    "mode": "retire_idempotent",
    "wrapper": "close_cursor",
    "hand": "close_cursor"
  }
}
EXPECTED_EMITTED=[
  "go.func/v1:example.com/rosterprobe/roster#Open",
  "go.method/v1:example.com/rosterprobe/roster#Roster.Read",
  "go.method/v1:example.com/rosterprobe/roster#Roster.Has",
  "go.method/v1:example.com/rosterprobe/roster#Roster.Cursor",
  "go.method/v1:example.com/rosterprobe/roster#Roster.Close",
  "go.method/v1:example.com/rosterprobe/roster#RosterCursor.Next",
  "go.method/v1:example.com/rosterprobe/roster#RosterCursor.Seek",
  "go.method/v1:example.com/rosterprobe/roster#RosterCursor.Close"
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
EXPECTED_ROOTS=[
  "example.com/rosterprobe/roster#ErrClosed",
  "example.com/rosterprobe/roster#ErrDisabled"
]

def main():
    global PHASE,PROOF
    p=argparse.ArgumentParser()
    p.add_argument("--repository",type=Path,required=True)
    p.add_argument("--evidence",type=Path,required=True)
    p.add_argument("--retained-native",type=Path,required=True)
    a=p.parse_args();repo=a.repository.resolve(strict=True);proof=a.evidence
    req(sys.platform=="linux" and os.uname().machine=="x86_64" and proof.is_absolute()
        and proof.parent.resolve(strict=True)==proof.parent and not proof.exists()
        and repo not in proof.parents,"different exact fresh Linux proof scope")
    proof.mkdir();PROOF=proof;work=proof.with_name(proof.name+"-work");work.mkdir()
    g=work/"go-fixture";g.mkdir();r=work/"rust";r.mkdir()
    emit_dir=work/"generated";emit_dir.mkdir()
    PHASE="exact_current_source_and_prior_native"
    data={p:raw(repo/p) for p in SOURCES}
    req(all(sha(data[p])==SOURCES[p][0] for p in data),"different exact current source/hand asset bytes")
    for name,(digest,role) in SOURCES.items():
        if role=="original_go":write(g/name[len(FIXTURE)+1:],data[name])
        else:write(r/Path(name).name,data[name])
    before=census(g);hand_before=census(r)
    freeze(g)
    raw(a.retained_native,NATIVE_ZIP)
    with zipfile.ZipFile(a.retained_native) as z:
        rows=z.infolist();names=[i.filename for i in rows]
        req(len(names)==len(set(names))==45 and all(not i.is_dir() and not i.flag_bits&1
            and stat.S_IFMT(i.external_attr>>16) in (0,stat.S_IFREG) and "/" not in i.filename for i in rows),
            "different exact prior native proof archive scope")
        for name,expected in (("native-run.status.json",NATIVE_STATUS),("EXACT-SOURCE-OWNERSHIP.json",NATIVE_SOURCE),
                              ("native-run.stderr",NATIVE_STDERR)):
            b=z.read(name);req((len(b),sha(b))==expected,"different retained raw member "+name)
            write(proof/"retained"/name,b)
        status=json.loads(raw(proof/"retained/native-run.status.json"))
        source=json.loads(raw(proof/"retained/EXACT-SOURCE-OWNERSHIP.json"))
        out=z.read("native-run.stdout");err=raw(proof/"retained/native-run.stderr")
        req(status["exit"]==0 and status["stdout"]==pin(out) and status["stderr"]==pin(err)
            and out==b"" and err==EXPECTED and len(err.splitlines())==16,
            "different retained actual neutral native transcript")
        req(source["actual_go_source"]==before,"different original Go fixture in native source custody")
        native=z.read("native-neutral-executable")
        req((len(native),sha(native))==NATIVE_BINARY,"different retained native binary")
        native_pin=pin(native);del native
        write(proof/"retained/native-run.stdout",out)
    emit(proof/"SOURCE-OWNERSHIP.json",{"source":before,"hand_and_runtime":hand_before,
        "repo_sources":{p:{"role":role,**pin(data[p])} for p,(_,role) in SOURCES.items()},
        "native_archive":pin(raw(a.retained_native)),"native_binary":native_pin,
        "native_replayed":False,"native_materialized":False})
    PHASE="actual_selected_compiler_source_wrapper_emission"
    go=Path(shutil.which("go") or "").resolve(strict=True);raw(go,GO_PIN)
    rustup=Path(shutil.which("rustup") or "").resolve(strict=True)
    rust=Path(run(proof,"rustc-path",[rustup,"which","rustc"],work,
        {"PATH":"/usr/bin:/bin","HOME":os.environ["HOME"],"RUSTUP_TOOLCHAIN":"1.93.1"})[0].decode().strip()).resolve(strict=True)
    raw(rust,RUST_PIN)
    tools=work/"rust-tools";tools.mkdir();empty=work/"empty";empty.mkdir();home=work/"home";home.mkdir()
    tmp=work/"tmp";tmp.mkdir();gcache=work/"go-cache";gcache.mkdir();gopath=work/"go-path";gopath.mkdir()
    modcache=work/"module-cache";modcache.mkdir()
    for n in ("rustc","cc","gcc","ar","as","ld"):
        physical=rust if n=="rustc" else Path(shutil.which(n) or "").resolve(strict=True)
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
        else "" if k=="GOENV" else go_env[k]) for k in keys),"different actual compiler Go profile")
    compiler_env=dict(go_env,RUSTY_GOPHER_OWNED_BRIDGE_SOURCE=str(g),RUSTY_GOPHER_OWNED_BRIDGE_EVIDENCE=str(emit_dir))
    # This executes the compiler test entrypoint only. The selected original
    # Go fixture is typechecked, never built or run in this qualification.
    run(proof,"actual-compiler-wrapper-emission",[go,"test","-buildvcs=false","-count=1","./internal/compiler",
        "-run","^TestTypedIROwnedLifecycleActualNeutralBridgeArtifact$"],repo,compiler_env,timeout=300)
    req(set(p.name for p in emit_dir.iterdir())=={"generated_resource.rs","wrapper-receipt.json"},
        "different actual emitted wrapper asset scope")
    generated=raw(emit_dir/"generated_resource.rs");receipt_bytes=raw(emit_dir/"wrapper-receipt.json")
    receipt=json.loads(receipt_bytes)
    req(receipt["schema"]=="go2rust-owned-resource-wrapper-candidate/v1" and
        receipt["ordinary_caller_emitted"] is False and receipt["interface_emitted"] is False and
        receipt["root_initialization_emitted"] is False,"different compiler wrapper authority boundary")
    req(receipt["rust_sha256"]==sha(generated),"different exact actual generated Rust digest")
    req(receipt["source_sha256"]=={name:row["sha256"] for name,row in before.items()},
        "different exact actual checked source roster")
    req(receipt["source_error_roots"]==EXPECTED_ROOTS and receipt["emitted_declarations"]==EXPECTED_EMITTED,
        "different actual checked source error/emitted declaration roster")
    contracts=receipt["checked_contracts"]
    req(len(contracts)==len({c["declaration"]["id"] for c in contracts})==12 and
        {c["declaration"]["id"]:{k:v for k,v in c.items() if k not in ("declaration","abi_sha256")} for c in contracts}
        == EXPECTED_CONTRACTS and all(re.fullmatch("[0-9a-f]{64}",c["abi_sha256"]) for c in contracts),
        "different actual checked declaration/ABI operation dispositions")
    req([c["declaration"]["id"] for c in contracts]==list(EXPECTED_CONTRACTS),
        "different actual checked original declaration order")
    for c in contracts:
        row=c["declaration"];exact=EXPECTED_DECLARATIONS[row["id"]]
        req(all(row.get(k)==v for k,v in exact.items()) and row["package"]=="example.com/rosterprobe/roster"
            and row["go_file_version"].startswith("go1.26") and bool(row["go_signature"]),
            "different actual checked physical original declaration "+row["id"])
    write(proof/"generated_resource.rs",generated);write(proof/"wrapper-receipt.json",receipt_bytes)
    req(census(g)==before and census(r)==hand_before,"source or hand assets changed during compiler wrapper emission")
    write(r/"generated_resource.rs",generated)
    linked_before=census(r);req(len(linked_before)==7,"different actual seven-file Rust build input scope")
    freeze(r)
    PHASE="actual_go_free_generated_wrapper_debug_release"
    rust_env={"PATH":str(tools),"HOME":str(home),"TMPDIR":str(tmp),"RUSTUP_TOOLCHAIN":"1.93.1","LC_ALL":"C","TZ":"UTC"}
    run_env=dict(rust_env,PATH=str(empty))
    req(not shutil.which("go",path=rust_env["PATH"]) and not shutil.which("go",path=run_env["PATH"]),"unexpected Go on Rust PATH")
    run(proof,"rustc-version",[rust,"--version","--verbose"],work,rust_env)
    profiles=[]
    for mode in ("debug","release"):
        flags=["-C","opt-level=3"] if mode=="release" else ["-C","opt-level=0"]
        exe=work/(mode+"-generated-probe");dep=proof/(mode+"-executable.d")
        run(proof,mode+"-build",[rust,"--edition=2021",*flags,r/"main.rs",
            "--emit=dep-info="+str(dep)+",link="+str(exe)],work,rust_env)
        dep_raw=raw(dep);rules=[line for line in dep_raw.decode().splitlines() if line.startswith(str(exe)+": ")]
        req(len(rules)==1 and {str(r/n) for n in linked_before}==set(rules[0].split(": ",1)[1].split()),
            "different actual linked generated+hand/runtime source roster")
        ep=pin(raw(exe));actual_out,actual_err=run(proof,mode+"-probe",[exe],work,run_env)
        req(actual_out==out and actual_err==err and pin(raw(exe))==ep,
            "different actual generated-wrapper/retained native transcript")
        write(proof/(mode+"-generated-probe"),raw(exe))
        req(census(g)==before and census(r)==linked_before and all(raw(repo/p)==data[p] for p in data)
            and raw(emit_dir/"generated_resource.rs")==generated and raw(emit_dir/"wrapper-receipt.json")==receipt_bytes
            and pin(raw(a.retained_native))=={"bytes":NATIVE_ZIP[0],"sha256":NATIVE_ZIP[1]},
            "different retained original/hand/generated source after actual build")
        profiles.append({"mode":mode,"actual_linked_sources":7,"dep":pin(dep_raw),"binary":ep,
            "stdout":pin(actual_out),"stderr":pin(actual_err)})
    emit(proof/"RESULT.json",{"schema":"generic-neutral-generated-resource-wrapper-subset/v1","status":"PASS",
        "compiler_generated_wrapper_count":8,"actual_checked_declaration_count":12,
        "actual_source_error_root_roles":EXPECTED_ROOTS,"generated_rust":pin(generated),"receipt":pin(receipt_bytes),
        "actual_linked_source":linked_before,"profiles":profiles,"native_replayed":False,"native_materialized":False,
        "retained_native_stderr":pin(err),"actual_transcript_lines":16,"ordinary_go_caller_generated":False,
        "source_error_identity_resolution_fixture_only":True,"interface_boxing_fixture_only":True,
        "child_Read_Has_View_Copy_witness_only":True,"compiler_regeneration_ledger_claim":False,
        "original_TreeDB_execution":False})
    print("PASS actual eight compiler-generated neutral wrappers, separate hand witness and exact prior native transcript in both Rust modes")

if __name__=="__main__":
    try:main()
    except (OSError,ValueError,KeyError,TypeError,IndexError,AttributeError,RuntimeError,subprocess.TimeoutExpired) as e:
        if PROOF is not None:emit(PROOF/"STOP.json",{"phase":PHASE,"reason":str(e),"native_replayed":False,"ordinary_caller_generated":False})
        print("STOP: "+str(e),file=sys.stderr);raise SystemExit(1)
