#!/usr/bin/env python3
"""Fresh compile-only actual original Valid source counterpart and explicit owner.

No original native executable, database, old artifact, generated application,
test executable or Rust application is executed. The private compile-only
link harness references the generated caller through the separately bound
hand owner/child source ABI. This is not active original startup/owner authority.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import stat
import subprocess
import tomllib
import tempfile
import types

MINLZ="46b55a4e86b79c6a11a69af23345277524996004"
MINLZ_TREE="b6980d45264f6c9950c6780bcb576e6d26f6fa07"
ORIGINAL="go.method/v1:treedb.dev/internal/tree#Iterator.Valid"
SOURCE_MANIFEST="8a42bf8f6b0f618e31ce8d55f83a2aa4ed0ed7236080c8c46e3d2a11df7ffecb"
ORIGINAL_ABI="16a8c9fff26d13865e341647dc24549660047c15ba9ba875f63639374685180f"
GENERATED_ABI="4069f6678f503993263aeb346fffca804d63dfad5a1c87b2ff2662b978839f05"
SNAPSHOT_ABI="77f2184ac7c62693e1796e71d47c5cb00e906f8fdbe1092ef0cdbda1e9a2b238"
RUST_PATH="src/go/internal/tree/iterator.rs"
HAND_MODULES=("hand_operations","reader","vlog_read","codec","leaf_read","root_read","root_v1","go_native_local_inventory")
# Independent current checked producer pins: the complete generated module
# was separately measured in the first actual fresh compile and live pair;
# all eight candidate modules are independently pinned in the source author.
VALID_GENERATED=(1332,"a78359fcc869a172c97b0e244c2ffa4aba8289ea2e08fff85656bc91cb9e86c7")
HAND_SOURCE_PINS={
    "hand_operations":"3d9b8255f50a5ea18aa3b2c1017b217ab6cc8cc12ab49847c5174640b738dc9d",
    "reader":"95b03f2ce25c453dfb27e84231ad77c0a91e823b02ef03e48e6b6cf7aae615a7",
    "vlog_read":"05fd498359d174cd3f2d2fba3f45d5d6dceb1bf20288f6d0f3b3898157340a9b",
    "go_native_local_inventory":"ddce459b8edfb6ee41828bed2c9c48b370a6cc86524d46bb90f6891d4156c40f",
    "codec":"15a2277e8537a34915a109bec97e27c6ab3991b9bd92aa014e2f771cf1c1c527",
    "leaf_read":"9f8456d00e5cf54c23610f31387c527fe74d52ca78f79136b71cb53c50271120",
    "root_read":"4c0e22db5c70b71a33d25033cf083a1cf36ae6091ca14d84382f440f4ef3fc9e",
    "root_v1":"874f0d340a9a60aa23e560934755a3cdd720866f644f0cf8fbb864e3184633c1",
}
RUNTIME_ROWS={
 "go_memory":"9a2453b43cde07f10468294e8a01f75e20b13665",
 "go_native_local_resource":"ec1e8ee8efc1bfbda054396a132e7d4d598c3833",
 "go_native_readonly_snapshot":"cb449d6d9a6697972693ff1506b6d0e2eff6c10e",
 "go_native_owned_resource_lifecycle":"293d2953ddad194f7c169d1ced90ee0e56d6495d",
}
REGISTRY_NAMES={"zstd","zstd-safe","zstd-sys","cc","pkg-config","libc","jobserver","getrandom","cfg-if",
 "r-efi","wasip2","wit-bindgen","find-msvc-tools","shlex","sha2","block-buffer","cpufeatures",
 "crypto-common","digest","generic-array","typenum","version_check","serde_json","serde","serde_core",
 "serde_derive","itoa","memchr","ryu","proc-macro2","quote","syn","unicode-ident"}
ROOT_NAME="original-valid-source-counterpart-compile"

def require(ok,reason):
    if not ok: raise ValueError(reason)
def toml_string(value):
    # JSON and TOML basic-string escapes overlap for ASCII. Keep Unicode
    # scalar values literal, rather than JSON's invalid surrogate pairs,
    # and escape DEL (a raw TOML basic-string control character).
    require(isinstance(value,str) and not any(0xD800<=ord(c)<=0xDFFF for c in value),"unrepresentable TOML path")
    quoted=json.dumps(value,ensure_ascii=False).replace("\x7f","\\u007f")
    require(tomllib.loads("value = "+quoted)["value"]==value,"different TOML path roundtrip")
    return quoted
def check_toml_paths():
    samples=("/tmp/plain","/tmp/quote\"slash\\tab\t","/tmp/non-BMP-😀","/tmp/del\x7f")
    for value in samples:
        quoted=toml_string(value)
        require(tomllib.loads("path = "+quoted)["path"]==value,"TOML path regression")
    try:toml_string("invalid\ud800")
    except ValueError:pass
    else:raise ValueError("accepted invalid TOML surrogate path")
def sha(b): return hashlib.sha256(b).hexdigest()
def pin(b): return (len(b),sha(b))
def check_component_pin(data,expected,label):
    require(sha(data)==expected,"different independently pinned component source: "+label)
def check_authored_manifest(raw,authored,expected):
    check_component_pin(raw,expected,"authored manifest bytes")
    require(json.loads(raw)==authored,"different actual authored manifest object and serialized source bytes")
def check_independent_overlay_file(name,raw):
    if name==RUST_PATH:
        require(len(raw)==VALID_GENERATED[0],"different independent generated counterpart size")
        check_component_pin(raw,VALID_GENERATED[1],name)
    elif name!="Cargo.library.template.toml":
        require(name.startswith("src/") and name.endswith(".rs"),"different independent hand path")
        module=name[4:-3]
        require(module in HAND_SOURCE_PINS,"missing independent candidate hand pin "+name)
        check_component_pin(raw,HAND_SOURCE_PINS[module],name)
def check_standalone_custody():
    # Pure controls only: no original Go source, database or Rust/compiler
    # invocation. Test actual retained source candidate bytes and the
    # digest join independently of caller-supplied metadata.
    repo=Path(__file__).resolve().parents[2]
    data=repo/"testdata/typed_ir";runtime=repo/"internal/compiler/runtime"
    projected=data/"treedb_readonly_original_projected_get"
    component=data/"treedb_original_iterator_valid_component"
    removed=b"pub(crate) fn valid(_:&Database,c:&Cursor)->Outcome<bool,RootRole>{\n    Outcome::Success(c.core.valid())\n}\n"
    hand=physical(projected/"hand_operations.rs")+physical(component/"hand_observer.rs")
    require(hand.count(removed)==1,"different exact pure retained hand removal")
    assets={
        "hand_operations":hand.replace(removed,b"",1),
        "reader":physical(projected/"reader.rs")+physical(component/"reader_observer.rs"),
        "vlog_read":physical(projected/"vlog_read.rs"),
        "go_native_local_inventory":physical(runtime/"go_native_local_inventory.rs")+physical(runtime/"go_native_local_inventory_read.rs"),
        "codec":physical(data/"treedb_readonly_codec_dict0/codec.rs"),
        "leaf_read":physical(data/"treedb_readonly_stored_leaf_read/leaf_read.rs"),
        "root_read":physical(data/"treedb_readonly_selected_root/root_read.rs"),
        "root_v1":physical(data/"treedb_readonly_public_bounded/root_v1.rs"),
    }
    require(set(assets)==set(HAND_SOURCE_PINS)==set(HAND_MODULES),"different actual independently pinned module roster")
    def rejects(check,detail):
        try:check()
        except ValueError:return
        raise ValueError("accepted altered component custody "+detail)
    for name,raw in assets.items():
        path="src/"+name+".rs"
        check_independent_overlay_file(path,raw)
        changed=raw+b" ";reported=(len(changed),sha(changed))
        require(pin(changed)==reported,"different recomputed caller file ledger control")
        rejects(lambda:check_independent_overlay_file(path,changed),name)
    # The original generated source is deliberately not reproduced by the
    # default tests. A same-length altered candidate with a matching caller
    # ledger must still fail the actual independent full-module pin.
    wrong=b"x"*VALID_GENERATED[0]
    require(pin(wrong)==(len(wrong),sha(wrong)),"different generated negative ledger")
    rejects(lambda:check_independent_overlay_file(RUST_PATH,wrong),"generated counterpart prefix/body/caller")
    example={"schema":"pure-control","adapters":[{"id":"one","abi":"original"}]}
    raw=(json.dumps(example,sort_keys=True)+"\n").encode();expected=sha(raw)
    check_authored_manifest(raw,example,expected)
    changed={"schema":"pure-control","adapters":[{"id":"one","abi":"changed"}]}
    altered=(json.dumps(changed,sort_keys=True)+"\n").encode()
    rejects(lambda:check_authored_manifest(altered,changed,expected),"changed raw manifest and recomputed object")
    rejects(lambda:check_authored_manifest(raw,changed,expected),"changed manifest object only")
def dependency_parsers(repo,*,qualification_pin=True):
    # Reuse the already-qualified exact Cargo and direct rustc dep-info
    # dialects as pure functions; no generic Make expansion or replay.
    name="scripts/verify/verify-typed-ir.py"
    raw=tracked(repo,name,"c9adc5564e1ada37001fd8235c1ea163f399b2be" if qualification_pin else None)
    module=types.ModuleType("owned_component_verified_dependency_parsers")
    module.__file__=str(repo/name)
    exec(compile(raw,str(repo/name),"exec"),module.__dict__)
    return module
def verified_tool_command(tool,*args):
    require(isinstance(tool,Path) and tool.is_absolute() and tool.resolve(strict=True)==tool and
        stat.S_ISREG(tool.lstat().st_mode) and os.access(tool,os.X_OK),"different recorded absolute executable")
    return [tool,*args]
def go_module_string(value):
    require(isinstance(value,str) and not any(0xD800<=ord(c)<=0xDFFF for c in value),"unrepresentable Go module path")
    # Go interpreted strings support actual Unicode scalar values and the
    # shared ASCII escapes, but not JSON's UTF-16 surrogate pair escapes.
    return json.dumps(value,ensure_ascii=False).replace("\x7f","\\u007f")
def check_go_module_path():
    tool=Path(shutil.which("go") or "").resolve(strict=True)
    env={**os.environ,"GOENV":"off","GOWORK":"off","GOTOOLCHAIN":"local","GOPROXY":"off","GOSUMDB":"off","GOVCS":"*:off","GOFLAGS":""}
    with tempfile.TemporaryDirectory(prefix="owned Go module path ") as tmp:
        root=Path(tmp).resolve(strict=True)
        replace=root/"source 🧪 path";replace.mkdir()
        text=('module example.test/path-control\n\ngo 1.26\n\nrequire example.test/dep v0.0.0\n'
            'replace example.test/dep => '+go_module_string(str(replace))+'\n')
        (root/"go.mod").write_text(text,encoding="utf-8")
        raw=subprocess.check_output(verified_tool_command(tool,"mod","edit","-json"),cwd=root,env=env)
        parsed=json.loads(raw)
        rows=parsed.get("Replace",[])
        require(len(rows)==1 and rows[0]["Old"]["Path"]=="example.test/dep" and rows[0]["Old"].get("Version","")=="" and
            rows[0]["New"]["Path"]==str(replace) and rows[0]["New"].get("Version","")=="","different actual Go-parsed Unicode module path")
def check_dependency_and_tool_paths():
    repo=Path(__file__).resolve().parents[2]
    parser=dependency_parsers(repo,qualification_pin=False)
    with tempfile.TemporaryDirectory(prefix="owned component path ") as tmp:
        root=Path(tmp).resolve(strict=True);crate=root/"source crate";crate.mkdir()
        source=crate/"src file.rs";source.write_bytes(b"// pure dependency grammar control\n")
        executable=root/"test exe";executable.write_bytes(b"never executed");executable.chmod(0o700)
        dependency=root/"test exe.d"
        escaped=lambda path:str(path).replace(" ","\\ ")
        cargo=(escaped(executable)+": "+escaped(source)+"\n").encode()
        dependency.write_bytes(cargo)
        require(parser.bound_dependency_sources(cargo,dependency,executable,crate)=={source},"different exact Cargo escaped-space dependency")
        direct=(str(dependency)+": "+escaped(source)+"\n"+str(executable)+": "+escaped(source)+"\n").encode()
        dependency.write_bytes(direct)
        require(parser.direct_rustc_test_sources(direct,dependency,executable,crate)=={source},"different exact direct rustc escaped-space dependency")
        def rejects(call,detail):
            try:call()
            except (RuntimeError,ValueError):return
            raise ValueError("accepted missing actual source/tool identity "+detail)
        rejects(lambda:parser.bound_dependency_sources((escaped(dependency)+": "+escaped(source)+"\n").encode(),dependency,executable,crate),"Cargo actual target")
        rejects(lambda:parser.direct_rustc_test_sources((str(dependency)+": "+escaped(source)+"\n").encode(),dependency,executable,crate),"direct rustc actual target")
        copied=root/"copied dependency";copied.mkdir()
        copied_source=copied/"src file.rs";copied_source.write_bytes(b"// pure copied dependency grammar control\n")
        library=root/"linked library.rlib";library.write_bytes(b"never linked or run")
        dep_library=root/"linked library.d"
        relative=Path("..")/copied.name/copied_source.name
        library_raw=(str(dep_library)+": "+escaped(relative)+"\n"+str(library)+": "+escaped(relative)+"\n").encode()
        dep_library.write_bytes(library_raw)
        require(parser.direct_rustc_test_sources(library_raw,dep_library,library,crate,source_root=copied)=={copied_source},
            "different exact copied dependency escaped-space source rule")
        rejects(lambda:parser.direct_rustc_test_sources(library_raw,dep_library,library,crate),"copied prerequisite cannot enter ordinary crate scope")
        rejects(lambda:parser.direct_rustc_test_sources((str(dep_library)+": "+escaped(relative)+"\n").encode(),dep_library,library,crate,source_root=copied),"copied actual linked library rule")
        outside=(str(dep_library)+": "+escaped(source)+"\n"+str(library)+": "+escaped(source)+"\n").encode()
        rejects(lambda:parser.direct_rustc_test_sources(outside,dep_library,library,crate,source_root=copied),"copied source root escape")
        require(verified_tool_command(executable,"list")==[executable,"list"] and verified_tool_command(executable,"build")==[executable,"build"],"different recorded absolute Go invocation")
        rejects(lambda:verified_tool_command(Path("relative-go"),"list"),"relative Go executable")
def physical(p):
    require(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"different physical input: "+str(p))
    return p.read_bytes()
def blob(b): return hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()
def write(p,b):
    p.parent.mkdir(parents=True,exist_ok=True)
    with p.open("xb") as out: out.write(b)
def jsonfile(p,obj): write(p,(json.dumps(obj,sort_keys=True,indent=2)+"\n").encode())
def git(root,*args):
    return subprocess.check_output(["git","--no-replace-objects","-C",str(root),*args],text=True,stderr=subprocess.STDOUT).strip()
def source_pin(root,commit,tree):
    require(git(root,"rev-parse","HEAD")==commit and git(root,"rev-parse","HEAD^{tree}")==tree
        and not git(root,"status","--porcelain","--untracked-files=normal"),"different pinned source checkout")
def tracked(repo,name,want=None):
    p=repo/name
    require(git(repo,"ls-files","--error-unmatch","--",name)==name,"untracked component source: "+name)
    b=physical(p)
    require(git(repo,"hash-object","--",name)==git(repo,"rev-parse","HEAD:"+name)==blob(b)
        and (want is None or blob(b)==want),"different physical component source: "+name)
    return b
def census(root):
    rows={}
    for p in sorted(root.rglob("*")):
        require(not p.is_symlink(),"unexpected physical link: "+str(p))
        if p.is_dir(): continue
        rows[p.relative_to(root).as_posix()]=pin(physical(p))
    return rows
def run(proof,tag,argv,cwd,env,timeout=300,expect=None):
    try:
        cmd=subprocess.run([str(x) for x in argv],cwd=cwd,env=env,stdin=subprocess.DEVNULL,
            stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=timeout,check=False)
    except subprocess.TimeoutExpired as err:
        write(proof/(tag+".stdout"),err.stdout or b"");write(proof/(tag+".stderr"),err.stderr or b"")
        jsonfile(proof/(tag+".status.json"),{"timed_out":True})
        print("FIRST TIMED OUT COMPONENT PHASE:",tag,flush=True)
        raise
    write(proof/(tag+".stdout"),cmd.stdout);write(proof/(tag+".stderr"),cmd.stderr)
    jsonfile(proof/(tag+".status.json"),{"exit":cmd.returncode,"stdout":pin(cmd.stdout),"stderr":pin(cmd.stderr)})
    if cmd.returncode!=0 or (expect is not None and (cmd.stdout,cmd.stderr)!=expect):
        print("FIRST FAILED COMPONENT PHASE:",tag,flush=True)
        print(cmd.stdout.decode(errors="replace")[-16000:],flush=True)
        print(cmd.stderr.decode(errors="replace")[-16000:],flush=True)
        raise ValueError("actual failed component phase "+tag)
    return cmd.stdout


def assemble(repo,overlay,minlz,crate,proof):
    source_profile=json.loads(physical(overlay/"source-authored-candidate-profile.json"))
    receipt=json.loads(physical(overlay/"physical-source-overlay.json"))
    require(source_profile["Schema"]=="go2rust-owned-observer-candidate-source-profile/v1" and
        source_profile["AuthoredSourceSHA256"]==receipt["AuthoredSourceSHA256"]==SOURCE_MANIFEST and
        source_profile["SourceReport"]["manifest_sha256"]==SOURCE_MANIFEST and
        source_profile["ExecutableOwnerAdmission"] is False and
        receipt["Schema"]=="go2rust-owned-observer-physical-source-candidate/v1" and
        receipt["Declaration"]==ORIGINAL and receipt["OriginalABI"]==ORIGINAL_ABI and
        receipt["GoFile"]=="internal/tree/iterator.go" and
        receipt["GoSHA256"]=="39b864102630b7156cc07590a100b818d6b730c4e3743b057816559d52f20e6c" and
        receipt["DeclarationSHA256"]=="4678c6084c4c626eae6d58f5e57a3e57265cfa049d5c2db7ac67d8fe5579b212" and
        receipt["BodySHA256"]=="7945b6561e3a4aff4478419ca273e86a6f39ed8b8c1575912e304873fb30974b" and
        receipt["GeneratedABI"]==GENERATED_ABI and receipt["SnapshotABI"]==SNAPSHOT_ABI and
        receipt["OriginalHandSourceBytesVerified"] is True and receipt["ExecutableOwnerAdmission"] is False and
        receipt["CargoLockAuthored"] is False,"different actual fresh source-only profile/physical overlay")
    rows=receipt["Rows"]
    require(rows==source_profile["Rows"] and len(rows)==17 and
        len({r["Source"]["id"] for r in rows})==17 and all(r["Active"] is False for r in rows),
        "different complete actual nonactivated source ownership")
    by_id={r["Source"]["id"]:r for r in rows}
    require(by_id[ORIGINAL]["Disposition"]=="generated_candidate_nonactivated" and
        by_id[ORIGINAL]["CandidateGeneratedABI"]==GENERATED_ABI and
        by_id[ORIGINAL]["IndependentSnapshotABI"]==SNAPSHOT_ABI and
        all(r["Disposition"]=="retained_source_only_nonactivated" for r in rows if r["Source"]["id"]!=ORIGINAL),
        "different exact selected generated candidate and retained source rows")
    authored=source_profile["AuthoredSource"]
    authored_raw=physical(overlay/"source-authored-manifest.json")
    check_authored_manifest(authored_raw,authored,SOURCE_MANIFEST)
    require(authored["adapters"]==[r["Source"] for r in rows] and
        authored["resource"]["state"]=="Database" and authored["child"]["state"]=="Cursor" and
        authored["resource"]["rust_file"]=="hand_operations.rs" and
        len(authored["error_roots"])==1 and authored["error_roots"][0]["variable"]=="ErrClosed",
        "different actual selected original owner/derived source and error role type")
    opened=by_id["go.func/v1:treedb.dev/readonly#Open"]["Source"]
    derived=by_id["go.method/v1:treedb.dev/readonly#DB.Iterator"]["Source"]
    prior={r["declaration"]:r for r in source_profile["Candidate"]["UnchangedPriorDescriptorCustody"]}
    open_prior=prior[opened["id"]];derive_prior=prior[derived["id"]]
    require(opened["abi_sha256"]==open_prior["checked_source_abi_sha256"]=="bd064172d3bbf0993a05ee7382c1d7fb26e3071fc1d5984a91b1fafe2f4439a4" and
        derived["abi_sha256"]==derive_prior["checked_source_abi_sha256"]=="98ab6fe2264694e1cccea71c879ad04ec7d4f85ad35a2217fc7908894d4bf31f" and
        open_prior["hand"]==opened["hand"] and open_prior["state_access"]=="construct_owner" and
        derive_prior["hand"]==derived["hand"] and derive_prior["state_access"]=="owner_read_derive",
        "different newly authored retained owner/factory source ABI")
    require(opened["mode"]=="construct_owned_projected" and opened["hand"]=="open_fields" and
        opened["result_policy"]=="owned_pointer" and
        opened["projected_fields"]==[{"name":"Dir","mode":"raw_string_bytes"},{"name":"RemoteSegments","mode":"zero_nil_slice"},
            {"name":"VerifyChecksums","mode":"value_scalar"},{"name":"RequireLatestRoot","mode":"zero_false"}] and
        derived["mode"]=="derive_interface" and derived["hand"]=="iterator" and
        derived["result_policy"]=="selected_concrete_with_runtime_guard" and
        derived["byte_inputs"]==[{"parameter":0,"mode":"retained_fresh_bound","maximum":65536},{"parameter":1,"mode":"retained_fresh_bound","maximum":65536}],
        "different current checked source owner/factory ABI disposition")
    expected={RUST_PATH,"Cargo.library.template.toml"}|{"src/"+name+".rs" for name in HAND_MODULES}
    files=receipt["Files"]
    require(len(files)==10 and {f["Path"] for f in files}==expected and
        set(census(overlay))==expected|{"source-authored-candidate-profile.json","physical-source-overlay.json","source-authored-manifest.json"},
        "different complete physical source candidate roster")
    for f in files:
        name=f["Path"];raw=physical(overlay/name)
        require(pin(raw)==(f["Bytes"],f["SHA256"]),"different physically emitted candidate source: "+name)
        check_independent_overlay_file(name,raw)
        if name!="Cargo.library.template.toml":
            require(f["Role"]==("compiler_generated_original_declaration_candidate" if name==RUST_PATH else "retained_handwritten_candidate_source"),
                "different generated/hand candidate physical file role")
            write(crate/name,raw)
    generated=physical(crate/RUST_PATH)
    first=receipt["GeneratedBody"];second=receipt["CallerBoundary"]
    candidate=source_profile["Candidate"]
    require(first["Path"]==second["Path"]==RUST_PATH and
        0<first["Start"]<first["End"]==second["Start"]<second["End"]==len(generated) and
        generated[first["Start"]:first["End"]]==candidate["Generated"]["Rust"].encode() and
        generated[second["Start"]:second["End"]]==candidate["CallerRust"].encode() and
        sha(generated[first["Start"]:first["End"]])==first["SHA256"] and
        sha(generated[second["Start"]:second["End"]])==second["SHA256"]==candidate["CallerRustSHA256"] and
        sha(generated[first["Start"]:second["End"]])==candidate["GeneratedSourceSHA256"],
        "different actual generated body/caller physical source boundary")
    snapshot=receipt["SnapshotProvider"]
    require(snapshot==candidate["SnapshotProvider"] and snapshot["SnapshotABI"]==SNAPSHOT_ABI and
        snapshot["RustFunction"]=="crate::hand_operations::valid_observations" and
        snapshot["HasOriginalGoDeclaration"] is False and snapshot["NeedsIndependentLiveOwnerSnapshot"] is True and
        sha(physical(crate/"src/hand_operations.rs"))==snapshot["CandidateHandSHA256"] and
        b"pub(crate) fn valid(" not in physical(crate/"src/hand_operations.rs"),
        "different separate candidate snapshot and removed original public hand observer")
    for module,digest in RUNTIME_ROWS.items():
        write(crate/"src"/(module+".rs"),tracked(repo,"internal/compiler/runtime/"+module+".rs",digest))
    # The private compile-only binder is distinct from Go-generated body
    # ownership. It uses the actual checked and explicit hand ABI roles,
    # but this test executable is compiled, never executed.
    lib="".join("mod "+m+";\n" for m in RUNTIME_ROWS)+"".join("#[forbid(unsafe_code)]\nmod "+m+";\n" for m in HAND_MODULES)
    lib+='#[path="go/internal/tree/iterator.rs"]\nmod original_valid;\n'
    lib+=r"""
mod generated_resource {
    #[derive(Clone,Copy,Debug)]
    pub(crate) enum RootRole { ErrClosed }
}
use crate::generated_resource::RootRole;
use crate::go_native_local_resource::new_local_resource;
use crate::go_native_owned_resource_lifecycle::{DerivedHandle,Outcome,ReceiverErrorPolicy,construct_derived_resource};
use crate::go_native_readonly_snapshot::LocalResourceOperationFault;
type Child=DerivedHandle<hand_operations::Database,hand_operations::Cursor>;

fn compile_only_checked_owner(dir:&[u8],start:&[u8],end:&[u8])->Outcome<Child,RootRole>{
    if start.len()>65536||end.len()>65536 {
        return Outcome::Unsupported(LocalResourceOperationFault::Unsupported("unselected input maximum"));
    }
    let owner=match hand_operations::open_fields(dir,0,true,false){
        Outcome::Success(state)=>new_local_resource(state),
        Outcome::SourceError(role)=>return Outcome::SourceError(role),
        Outcome::Unsupported(fault)=>return Outcome::Unsupported(fault),
    };
    construct_derived_resource(&owner,ReceiverErrorPolicy{nil:None,retired:None},
        |state| hand_operations::iterator(state,Some(start),Some(end)))
}
fn compile_only_checked_original_valid(dir:&[u8],start:&[u8],end:&[u8])->Outcome<bool,RootRole>{
    match compile_only_checked_owner(dir,start,end){
        Outcome::Success(child)=>Outcome::Success(original_valid::invoke(child)),
        Outcome::SourceError(role)=>Outcome::SourceError(role),
        Outcome::Unsupported(fault)=>Outcome::Unsupported(fault),
    }
}
#[test]
fn checked_original_valid_owner_link_compiles_only(){
    std::hint::black_box(compile_only_checked_original_valid as fn(&[u8],&[u8],&[u8])->Outcome<bool,RootRole>);
}
"""
    write(crate/"src/lib.rs",lib.encode())
    template=physical(overlay/"Cargo.library.template.toml")
    require(sha(template)=="9623497bc846da1b210925a985c812d76ff01dacf92a2b5750889652d5410e2d","different explicit tracked current dependency template")
    newname=b'name = "'+ROOT_NAME.encode()+b'"'
    require(template.count(b'name = "treedb-readonly-dict0-probe"')==1 and template.count(b'"../minlz-source/crates/minlz"')==1,
        "different current dependency template markers")
    manifest=template.replace(b'name = "treedb-readonly-dict0-probe"',newname).replace(b'"../minlz-source/crates/minlz"',toml_string(str(minlz/"crates/minlz")).encode())
    write(crate/"Cargo.toml",manifest)
    write(proof/"physical-source-overlay.json",physical(overlay/"physical-source-overlay.json"))
    write(proof/"source-authored-candidate-profile.json",physical(overlay/"source-authored-candidate-profile.json"))
    write(proof/"source-authored-manifest.json",authored_raw)
    write(proof/"actual-generated-original.rs",generated)
    write(proof/"actual-compile-only-owner.rs",lib.encode())
    write(proof/"actual-Cargo.toml",manifest)
    jsonfile(proof/"compile-owner-source-roles.json",{"owner":opened,"derive":derived,"generated":ORIGINAL,
        "original_source_manifest":SOURCE_MANIFEST,"old_abi":ORIGINAL_ABI,"generated_abi":GENERATED_ABI,"non_go_snapshot_abi":SNAPSHOT_ABI,
        "hand_owner_active_semantics":False,"test_executable_run":False,"native_or_database_access":False,
        "source_files":census(crate)})
    return generated

def prepare_rust_build(crate,minlz,work,proof,root_name):
    tools=work/"rust-tools";tools.mkdir()
    rust=Path(subprocess.check_output(["rustup","which","--toolchain","1.93.1","rustc"],text=True).strip()).resolve(strict=True)
    cargo=Path(subprocess.check_output(["rustup","which","--toolchain","1.93.1","cargo"],text=True).strip()).resolve(strict=True)
    tool_rows={}
    for name in ("rustc","cargo","rustdoc","cc","gcc","ar","as","ld","ranlib","strip","pkg-config","sh","uname"):
        target=rust if name=="rustc" else cargo if name=="cargo" else rust.parent/name if name=="rustdoc" else Path(shutil.which(name) or "").resolve(strict=True)
        b=physical(target);require(os.access(target,os.X_OK),"missing actual Rust tool "+name)
        (tools/name).symlink_to(target);tool_rows[name]={"path":str(target),"pin":pin(b)}
    require(shutil.which("go",path=str(tools)) is None,"Go tool present in Rust-only PATH")
    home=work/"rust-home";home.mkdir()
    tmp=work/"rust-tmp";tmp.mkdir()
    acquire=work/"cargo-acquire";acquire.mkdir()
    offline=work/"cargo-offline";offline.mkdir()
    target=work/"cargo-target"
    env={"PATH":str(tools),"HOME":str(home),"TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC","CARGO_HOME":str(acquire),
         "RUSTC":str(rust),"CARGO_TARGET_DIR":str(target),"CARGO_INCREMENTAL":"0","CARGO_TERM_COLOR":"never"}
    version=run(proof,"rust-version",[rust,"--version","--verbose"],crate,env)
    require(b"rustc 1.93.1 " in version and b"host: x86_64-unknown-linux-gnu" in version,"different checked Rust host profile")
    require(tool_rows["rustc"]["pin"]==(656984,"bd1875234c27f9f0c9f9c700ade69f7e83d25e368f38407d32b4b0e2cbc2426d") and
        tool_rows["cargo"]["pin"]==(40754960,"6bbe4f5601b419b69ec2001b5e64c997770f620e1493ad7007b78e505457796f"),"different actual pinned Rust tool bytes")
    jsonfile(proof/"rust-exact-tools.json",tool_rows)
    acquire_env=dict(env,CARGO_REGISTRIES_CRATES_IO_PROTOCOL="sparse",CARGO_NET_RETRY="0")
    run(proof,"fresh-lock",[cargo,"generate-lockfile"],crate,acquire_env,timeout=300)
    lock=physical(crate/"Cargo.lock");packages=tomllib.loads(lock.decode())["package"]
    registry={}
    locals=[]
    for p in packages:
        key=p["name"]+"-"+p["version"]
        if "source" not in p:locals.append((p["name"],p["version"]));continue
        require(p["name"] in REGISTRY_NAMES and p["source"]=="registry+https://github.com/rust-lang/crates.io-index"
            and len(p["checksum"])==64 and key not in registry,"different checked registry dependency: "+key)
        registry[key]=p["checksum"]
    require(sorted(locals)==[( "minio-minlz","1.3.0"),(root_name,"0.1.0")] and
        {"zstd-0.13.3","sha2-0.10.9","serde_json-1.0.145"}<=set(registry),"different exact component dependency roots")
    vendor=work/"cargo-vendor"
    run(proof,"fresh-vendor",[cargo,"vendor","--locked","--versioned-dirs",vendor],crate,acquire_env,timeout=600)
    require({p.name for p in vendor.iterdir()}==set(registry) and all(p.is_dir() and not p.is_symlink() for p in vendor.iterdir()),
        "different exact vendor package roster")
    licenses={}
    for name,digest in registry.items():
        directory=vendor/name
        files=census(directory)
        receipt=json.loads(physical(directory/".cargo-checksum.json"))
        require(receipt["package"]==digest and set(files)==set(receipt["files"])|{".cargo-checksum.json"} and
            all(files[n][1]==v for n,v in receipt["files"].items()),"different exact registry package bytes: "+name)
        package=tomllib.loads(physical(directory/"Cargo.toml").decode())["package"]
        require(package["name"]+"-"+package["version"]==name and package.get("license"),"different actual registry manifest identity: "+name)
        licenses[name]=package["license"]
    config=f'[source.crates-io]\nreplace-with = "vendored-sources"\n[source.vendored-sources]\ndirectory = {toml_string(str(vendor))}\n[net]\noffline = true\n'
    write(offline/"config.toml",config.encode())
    require(physical(crate/"Cargo.lock")==lock,"changed actual source lock after vendoring")
    env=dict(env,CARGO_HOME=str(offline),CARGO_NET_OFFLINE="true")
    metadata=json.loads(run(proof,"rust-offline-metadata",[cargo,"metadata","--offline","--locked","--format-version","1"],crate,env))
    actual={p["name"]+"-"+p["version"]:p for p in metadata["packages"] if p.get("source") is not None}
    require(set(actual)<=set(registry) and {"zstd-0.13.3","sha2-0.10.9","serde_json-1.0.145"}<=set(actual) and
        all(actual[n]["source"]=="registry+https://github.com/rust-lang/crates.io-index" and actual[n]["license"]==licenses[n] and
        Path(actual[n]["manifest_path"]).resolve(strict=True)==Path(actual[n]["manifest_path"]) and Path(actual[n]["manifest_path"])==vendor/n/"Cargo.toml" for n in actual),"different actual offline Cargo source closure")
    local_manifests={p["name"]:p["manifest_path"] for p in metadata["packages"] if p.get("source") is None}
    require(local_manifests=={"minio-minlz":str(minlz/"crates/minlz/Cargo.toml"),root_name:str(crate/"Cargo.toml")},"different actual offline local Cargo source roots")

    return cargo,env,target,vendor,registry,actual,licenses,lock

def compile_only(repo,overlay,minlz,work,proof):
    source_pin(minlz,MINLZ,MINLZ_TREE)
    crate=work/"rust";crate.mkdir()
    generated=assemble(repo,overlay,minlz,crate,proof)
    cargo,env,target,vendor,registry,actual,licenses,lock=prepare_rust_build(crate,minlz,work,proof,ROOT_NAME)
    before=census(crate);vendor_before=census(vendor)
    source_paths=sorted((crate/"src").rglob("*.rs"))
    require(len(source_paths)==14 and all(p.is_file() and p.resolve(strict=True)==p for p in source_paths),"different exact compile-only generated/hand/runtime physical Rust source roster")
    jsonfile(proof/"fresh-lock-source-dependency-custody.json",{"source":before,"lock":pin(lock),"vendor":vendor_before,"registry":registry,
        "minlz_commit":MINLZ,"minlz_tree":MINLZ_TREE,"generated_fragment":pin(generated),"active_registry":sorted(actual),
        "inactive_lock_registry":sorted(set(registry)-set(actual)),"licenses":licenses,"old_dependency_lock_reconstructed":False})
    write(proof/"fresh-Cargo.lock",lock)
    dep_parser=dependency_parsers(repo)
    for mode,flag in [("debug",[]),("release",["--release"])]:
        raw=run(proof,"rust-"+mode+"-compile-only",[cargo,"test","--no-run","--lib","--offline","--locked","--message-format=json-render-diagnostics",*flag],crate,env,timeout=600)
        rows=[json.loads(x) for x in raw.splitlines()]
        bins=[x for x in rows if x.get("reason")=="compiler-artifact" and x.get("executable") and
            x.get("target",{}).get("kind")==["lib"] and x.get("profile",{}).get("test") is True and x.get("manifest_path")==str(crate/"Cargo.toml")]
        require(len(bins)==1,"different actual compile-only test artifact")
        binary=Path(bins[0]["executable"]);require(binary.parent==target/mode/"deps","different actual compile-only executable path")
        bp=pin(physical(binary));dependency=binary.with_suffix(".d");dep=physical(dependency)
        linked=dep_parser.direct_rustc_test_sources(dep,dependency,binary,crate)
        require(set(source_paths)<=linked,"missing actual linked generated/hand/runtime compile-only prerequisite")
        write(proof/("rust-"+mode+".d"),dep)
        jsonfile(proof/("rust-"+mode+"-compile-only-binary.json"),{"path":str(binary),"pin":bp,"executed":False})
        require(census(crate)==before and census(vendor)==vendor_before and pin(physical(binary))==bp,"changed current compiled source/dependency/binary custody")
        source_pin(minlz,MINLZ,MINLZ_TREE)
        print("ACTUAL "+mode+" COMPILED ORIGINAL VALID SOURCE COUNTERPART AND HAND OWNER "+json.dumps({"dep_info_sha256":sha(dep),
            "generated":pin(generated),"binary":bp,"source_prerequisites":len(source_paths),"executed":False},sort_keys=True),flush=True,)

def main():
    # Pure path serialization self-test; no source input, toolchain or app.
    if __import__("sys").argv[1:]==["--check-toml-paths"]:
        check_toml_paths();check_standalone_custody();check_dependency_and_tool_paths();print("PASS exact Go-free TOML/standalone component custody, dependency paths and recorded tool");return
    if __import__("sys").argv[1:]==["--check-go-module-path"]:
        check_go_module_path();print("PASS exact Go module path serialization");return
    check_toml_paths()
    check_standalone_custody()
    check_dependency_and_tool_paths()
    parser=argparse.ArgumentParser(description=__doc__)
    for name in ("repo","overlay","minlz","work","proof"):parser.add_argument("--"+name,type=Path,required=True)
    a=parser.parse_args()
    for path in (a.repo,a.overlay,a.minlz):
        require(path.is_absolute() and path.resolve(strict=True)==path and path.is_dir(),"different canonical source input")
    for path in (a.work,a.proof):
        require(path.is_absolute() and path.parent.resolve(strict=True)==path.parent and not path.exists(),"different fresh compile output")
        path.mkdir()
    compile_only(a.repo,a.overlay,a.minlz,a.work,a.proof)
if __name__=="__main__":
    main()
