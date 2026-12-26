#!/usr/bin/env python3
"""Fresh ordinary typed-IR sequential local fresh record-field fixed owner-element atomic.Pointer[T] slice qualification."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys

PINS = {
    "go.mod.txt": ("6d98c4f9d2a4ee3fda073f597558b1419506ec3f", 58),
    "main.go.txt": ("22c5e3aca3fab924383c3a5a2028d9d3d5d5b3ca", 1939),
}
SCHEMA = "typed-ir-sequential-stock-atomic-pointer-field-slice-ordinary-qualification/v1"


def require(ok, reason):
    if not ok:
        raise RuntimeError(reason)

def digest(raw):
    return {"bytes": len(raw), "sha256": hashlib.sha256(raw).hexdigest()}

def git_blob(raw):
    return hashlib.sha1(("blob %d\0" % len(raw)).encode() + raw).hexdigest()

def write(path, raw):
    path = Path(path)
    require(not path.exists(), "unexpected prior output: " + str(path))
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(raw)

def emit(path, value):
    write(path, (json.dumps(value, sort_keys=True, indent=2)+"\n").encode())

def capture(proof, name, argv, cwd, env, timeout=180):
    emit(proof/(name+".request.json"), {"argv": [str(x) for x in argv], "cwd": str(cwd), "environment": env})
    try:
        done = subprocess.run([str(x) for x in argv], cwd=cwd, env=env,
                              stdout=subprocess.PIPE, stderr=subprocess.PIPE, check=False, timeout=timeout)
        out, err, status = done.stdout, done.stderr, done.returncode
        process_outcome = "signal" if status < 0 else "exit"
    except subprocess.TimeoutExpired as e:
        out, err, status = e.stdout or b"", e.stderr or b"", 124
        process_outcome = "timeout"
    except OSError as e:
        out, err, status = b"", str(e).encode("utf-8",errors="replace"), 125
        process_outcome = "launch_error"
    write(proof/(name+".stdout"), out)
    write(proof/(name+".stderr"), err)
    emit(proof/(name+".status.json"), {"exit": status, "process_outcome": process_outcome, "stdout": digest(out), "stderr": digest(err)})
    return status, out, err

def enforce(result, name):
    code, out, err = result
    require(code == 0, name + " exit " + str(code) + " (raw evidence retained): " + err[-2000:].decode(errors="replace"))
    return out, err

def census(root):
    root = root.resolve(strict=True)
    rows = {}
    for p in sorted(root.rglob("*")):
        require(not p.is_symlink(), "unexpected symlink in current emitted/source tree: " + str(p))
        if p.is_dir():
            continue
        require(p.is_file(), "unexpected nonregular emitted/source path")
        rows[p.relative_to(root).as_posix()] = digest(p.read_bytes())
    return rows

def go_environment():
    env = dict(os.environ)
    # A fixed ordinary source environment, not a hidden append profile.
    env.update({"GOENV":"off", "GOWORK":"off", "GOFLAGS":"", "GOEXPERIMENT":"",
                "GOTOOLCHAIN":"local", "GOTELEMETRY":"off", "GOOS":"linux", "GOARCH":"amd64", "GOAMD64":"v1",
                "CGO_ENABLED":"0", "GOPROXY":"off", "GOSUMDB":"off", "LC_ALL":"C", "TZ":"UTC"})
    # Requests store only this explicit harmless subset, never runner tokens.
    return {k:env[k] for k in ("PATH","HOME","TMPDIR","GOENV","GOWORK","GOFLAGS","GOEXPERIMENT","GOTOOLCHAIN",
                               "GOTELEMETRY","GOOS","GOARCH","GOAMD64","CGO_ENABLED","GOPROXY","GOSUMDB","LC_ALL","TZ") if k in env}

def translation_failure(status, process_outcome, stderr, diagnostic, source_paths):
    if process_outcome == "timeout":
        return "TRANSLATOR_TIMEOUT"
    if process_outcome == "signal":
        return "TRANSLATOR_ABNORMAL_SIGNAL"
    if process_outcome == "launch_error":
        return "TRANSLATOR_LAUNCH_FAILURE"
    if process_outcome != "exit" or status != 2:
        return "TRANSLATOR_FAILURE"
    try:
        normal = json.loads(stderr)
    except (UnicodeDecodeError, json.JSONDecodeError):
        return "TRANSLATOR_FAILURE"
    if (type(normal) is dict and set(normal) == {"code","path","line","column","detail"}
            and type(normal["code"]) is str and normal["code"].startswith("typed-ir")
            and type(normal["path"]) is str and type(normal["detail"]) is str and normal["detail"]
            and type(normal["line"]) is int and type(normal["column"]) is int
            and type(diagnostic) is dict and diagnostic.get("schema") == "go2rust-typed-ir-diagnostics/v1"
            and diagnostic.get("status") == "failed" and diagnostic.get("scope") == "reachable"
            and type(diagnostic.get("stage")) is str
            and diagnostic.get("normal_failure") == normal
            and ((diagnostic["stage"] == "source" and normal["code"] == "typed-ir-source")
                 or (diagnostic["stage"] in {"graph","lower","interface","stock","providers","verify","emit"}
                     and normal["code"] == "typed-ir-unsupported"))):
        source_path=normal["path"]
        # A checked code/stage pair with no canonical source/body
        # location can be a global compiler invariant or missing
        # implementation. Do not promote it into a source refusal.
        located=(source_path in source_paths and bool(source_path) and not source_path.startswith("/") and source_path.endswith(".go")
                 and all(part not in ("",".","..") for part in source_path.split("/"))
                 and normal["line"]>0 and normal["column"]>0)
        return "SOURCE_REFUSED" if located else "UNLOCATED_TYPED_IR_REFUSAL"
    return "TRANSLATOR_FAILURE"

def check_failure_classification():
    normal={"code":"typed-ir-unsupported","path":"main.go","line":7,"column":2,"detail":"checked refusal example"}
    raw=json.dumps(normal).encode()
    report={"schema":"go2rust-typed-ir-diagnostics/v1","status":"failed","scope":"reachable","stage":"lower","normal_failure":normal}
    controls=[
        (2,"exit",raw,report,"SOURCE_REFUSED"),
        (2,"exit",json.dumps({**normal,"path":"","line":0,"column":0}).encode(),
         {**report,"stage":"stock","normal_failure":{**normal,"path":"","line":0,"column":0}},"UNLOCATED_TYPED_IR_REFUSAL"),
        (2,"exit",json.dumps({**normal,"path":"","line":0,"column":0,"detail":"missing typed IR program tables"}).encode(),
         {**report,"stage":"verify","normal_failure":{**normal,"path":"","line":0,"column":0,"detail":"missing typed IR program tables"}},"UNLOCATED_TYPED_IR_REFUSAL"),
        (2,"exit",json.dumps({**normal,"line":0,"column":0}).encode(),
         {**report,"normal_failure":{**normal,"line":0,"column":0}},"UNLOCATED_TYPED_IR_REFUSAL"),
        (2,"exit",json.dumps({**normal,"path":"../main.go"}).encode(),
         {**report,"normal_failure":{**normal,"path":"../main.go"}},"UNLOCATED_TYPED_IR_REFUSAL"),
        (2,"exit",json.dumps({**normal,"path":"other.go"}).encode(),
         {**report,"normal_failure":{**normal,"path":"other.go"}},"UNLOCATED_TYPED_IR_REFUSAL"),
        (2,"exit",raw,None,"TRANSLATOR_FAILURE"),
        (2,"exit",b"not JSON",report,"TRANSLATOR_FAILURE"),
        (2,"exit",raw,{**report,"normal_failure":{**normal,"detail":"different"}},"TRANSLATOR_FAILURE"),
        (124,"timeout",raw,report,"TRANSLATOR_TIMEOUT"),
        (-9,"signal",raw,report,"TRANSLATOR_ABNORMAL_SIGNAL"),
        (125,"launch_error",raw,report,"TRANSLATOR_LAUNCH_FAILURE"),
        (124,"exit",raw,report,"TRANSLATOR_FAILURE"),
        (1,"exit",raw,report,"TRANSLATOR_FAILURE"),
        (2,"exit",json.dumps({**normal,"code":"typed-ir-source"}).encode(),
         {**report,"stage":"source","normal_failure":{**normal,"code":"typed-ir-source"}},"SOURCE_REFUSED"),
        (2,"exit",json.dumps({**normal,"code":"typed-ir-publication"}).encode(),
         {**report,"stage":"publication","normal_failure":{**normal,"code":"typed-ir-publication"}},"TRANSLATOR_FAILURE"),
        (2,"exit",raw,{**report,"stage":"publication"},"TRANSLATOR_FAILURE"),
        (2,"exit",json.dumps({**normal,"code":"typed-ir-source"}).encode(),
         {**report,"stage":"custody","normal_failure":{**normal,"code":"typed-ir-source"}},"TRANSLATOR_FAILURE"),
    ]
    for status,outcome,stderr,diagnostic,want in controls:
        require(translation_failure(status,outcome,stderr,diagnostic,{"main.go"})==want,"incorrect translation failure classification")

# Distinct fresh source-only controls. None is compiled or executed as
# a native app, and no Rust artifact may exist for any refused source.
def check_pointer_adverse(repo,proof,work,compiler,env,mod):
    controls=[
      ("field-rebind",b"""package main
import "sync/atomic"
type Item struct{ n int }
type Owner struct{ slots []atomic.Pointer[Item] }
func main(){o:=&Owner{slots:make([]atomic.Pointer[Item],2)};o.slots[0].Store(&Item{n:3});o.slots=make([]atomic.Pointer[Item],2);println(o.slots[0].Load()==nil)}
""",{"stock Pointer fixed owner field slice has unproved source/IR use","stock Pointer fixed owner slice has unproved source/IR use","stock Pointer refuses an unsafe or by-value owner SSA value","stock Pointer refuses unsupported ordinary local storage","stock Pointer owner or containing record is address-only, not a value transfer","stock Pointer owner alias cannot enter an interface, conversion, or dynamic source route","stock Pointer ordinary scope refuses global owner or unsafe storage","stock Pointer owner pointer cannot escape as a return","stock Pointer ordinary scope requires checked concrete function signature"}),
      ("field-element-copy",b"""package main
import "sync/atomic"
type Item struct{ n int }
type Owner struct{ slots []atomic.Pointer[Item] }
func main(){o:=&Owner{slots:make([]atomic.Pointer[Item],2)};o.slots[0].Store(&Item{n:3});value:=o.slots[0];println(value.Load()==nil)}
""",{"stock Pointer fixed owner field slice has unproved source/IR use","stock Pointer fixed owner slice has unproved source/IR use","stock Pointer refuses an unsafe or by-value owner SSA value","stock Pointer refuses unsupported ordinary local storage","stock Pointer owner or containing record is address-only, not a value transfer","stock Pointer owner alias cannot enter an interface, conversion, or dynamic source route","stock Pointer ordinary scope refuses global owner or unsafe storage","stock Pointer owner pointer cannot escape as a return","stock Pointer ordinary scope requires checked concrete function signature"}),
      ("field-element-store",b"""package main
import "sync/atomic"
type Item struct{ n int }
type Owner struct{ slots []atomic.Pointer[Item] }
func main(){o:=&Owner{slots:make([]atomic.Pointer[Item],2)};o.slots[0].Store(&Item{n:3});o.slots[1]=o.slots[0];println(o.slots[1].Load()==nil)}
""",{"stock Pointer fixed owner field slice has unproved source/IR use","stock Pointer fixed owner slice has unproved source/IR use","stock Pointer refuses an unsafe or by-value owner SSA value","stock Pointer refuses unsupported ordinary local storage","stock Pointer owner or containing record is address-only, not a value transfer","stock Pointer owner alias cannot enter an interface, conversion, or dynamic source route","stock Pointer ordinary scope refuses global owner or unsafe storage","stock Pointer owner pointer cannot escape as a return","stock Pointer ordinary scope requires checked concrete function signature"}),
      ("field-append",b"""package main
import "sync/atomic"
type Item struct{ n int }
type Owner struct{ slots []atomic.Pointer[Item] }
func main(){o:=&Owner{slots:make([]atomic.Pointer[Item],2)};o.slots[0].Store(&Item{n:3});o.slots=append(o.slots,atomic.Pointer[Item]{});println(len(o.slots))}
""",{"stock Pointer fixed owner field slice has unproved source/IR use","stock Pointer fixed owner slice has unproved source/IR use","stock Pointer refuses an unsafe or by-value owner SSA value","stock Pointer refuses unsupported ordinary local storage","stock Pointer owner or containing record is address-only, not a value transfer","stock Pointer owner alias cannot enter an interface, conversion, or dynamic source route","stock Pointer ordinary scope refuses global owner or unsafe storage","stock Pointer owner pointer cannot escape as a return","stock Pointer ordinary scope requires checked concrete function signature"}),
      ("field-copy",b"""package main
import "sync/atomic"
type Item struct{ n int }
type Owner struct{ slots []atomic.Pointer[Item] }
func main(){o:=&Owner{slots:make([]atomic.Pointer[Item],2)};o.slots[0].Store(&Item{n:3});other:=&Owner{slots:make([]atomic.Pointer[Item],2)};println(copy(other.slots,o.slots))}
""",{"stock Pointer fixed owner field slice has unproved source/IR use","stock Pointer fixed owner slice has unproved source/IR use","stock Pointer refuses an unsafe or by-value owner SSA value","stock Pointer refuses unsupported ordinary local storage","stock Pointer owner or containing record is address-only, not a value transfer","stock Pointer owner alias cannot enter an interface, conversion, or dynamic source route","stock Pointer ordinary scope refuses global owner or unsafe storage","stock Pointer owner pointer cannot escape as a return","stock Pointer ordinary scope requires checked concrete function signature"}),
      ("field-clear",b"""package main
import "sync/atomic"
type Item struct{ n int }
type Owner struct{ slots []atomic.Pointer[Item] }
func main(){o:=&Owner{slots:make([]atomic.Pointer[Item],2)};o.slots[0].Store(&Item{n:3});clear(o.slots);println(o.slots[0].Load()==nil)}
""",{"stock Pointer fixed owner field slice has unproved source/IR use","stock Pointer fixed owner slice has unproved source/IR use","stock Pointer refuses an unsafe or by-value owner SSA value","stock Pointer refuses unsupported ordinary local storage","stock Pointer owner or containing record is address-only, not a value transfer","stock Pointer owner alias cannot enter an interface, conversion, or dynamic source route","stock Pointer ordinary scope refuses global owner or unsafe storage","stock Pointer owner pointer cannot escape as a return","stock Pointer ordinary scope requires checked concrete function signature"}),
      ("owner-value-copy",b"""package main
import "sync/atomic"
type Item struct{ n int }
type Owner struct{ slots []atomic.Pointer[Item] }
func main(){o:=&Owner{slots:make([]atomic.Pointer[Item],2)};o.slots[0].Store(&Item{n:3});other:=*o;println(other.slots[0].Load()==nil)}
""",{"stock Pointer fixed owner field slice has unproved source/IR use","stock Pointer fixed owner slice has unproved source/IR use","stock Pointer refuses an unsafe or by-value owner SSA value","stock Pointer refuses unsupported ordinary local storage","stock Pointer owner or containing record is address-only, not a value transfer","stock Pointer owner alias cannot enter an interface, conversion, or dynamic source route","stock Pointer ordinary scope refuses global owner or unsafe storage","stock Pointer owner pointer cannot escape as a return","stock Pointer ordinary scope requires checked concrete function signature"}),
      ("opaque-owner",b"""package main
import "sync/atomic"
type Item struct{ n int }
type Owner struct{ slots []atomic.Pointer[Item] }
func main(){o:=&Owner{slots:make([]atomic.Pointer[Item],2)};o.slots[0].Store(&Item{n:3});var box any=o;println(box!=nil)}
""",{"stock Pointer fixed owner field slice has unproved source/IR use","stock Pointer fixed owner slice has unproved source/IR use","stock Pointer refuses an unsafe or by-value owner SSA value","stock Pointer refuses unsupported ordinary local storage","stock Pointer owner or containing record is address-only, not a value transfer","stock Pointer owner alias cannot enter an interface, conversion, or dynamic source route","stock Pointer ordinary scope refuses global owner or unsafe storage","stock Pointer owner pointer cannot escape as a return","stock Pointer ordinary scope requires checked concrete function signature"}),
      ("opaque-header",b"""package main
import "sync/atomic"
type Item struct{ n int }
type Owner struct{ slots []atomic.Pointer[Item] }
func main(){o:=&Owner{slots:make([]atomic.Pointer[Item],2)};o.slots[0].Store(&Item{n:3});alias:=o.slots;var box any=alias;println(box!=nil)}
""",{"stock Pointer fixed owner field slice has unproved source/IR use","stock Pointer fixed owner slice has unproved source/IR use","stock Pointer refuses an unsafe or by-value owner SSA value","stock Pointer refuses unsupported ordinary local storage","stock Pointer owner or containing record is address-only, not a value transfer","stock Pointer owner alias cannot enter an interface, conversion, or dynamic source route","stock Pointer ordinary scope refuses global owner or unsafe storage","stock Pointer owner pointer cannot escape as a return","stock Pointer ordinary scope requires checked concrete function signature"}),
      ("constructor-return",b"""package main
import "sync/atomic"
type Item struct{ n int }
type Owner struct{ slots []atomic.Pointer[Item] }
func makeOwner()*Owner{return &Owner{slots:make([]atomic.Pointer[Item],2)}}
func main(){o:=makeOwner();o.slots[0].Store(&Item{n:1});println(o.slots[0].Load()==nil)}
""",{"stock Pointer fixed owner field slice has unproved source/IR use","stock Pointer fixed owner slice has unproved source/IR use","stock Pointer refuses an unsafe or by-value owner SSA value","stock Pointer refuses unsupported ordinary local storage","stock Pointer owner or containing record is address-only, not a value transfer","stock Pointer owner alias cannot enter an interface, conversion, or dynamic source route","stock Pointer ordinary scope refuses global owner or unsafe storage","stock Pointer owner pointer cannot escape as a return","stock Pointer ordinary scope requires checked concrete function signature"}),
      ("global-owner",b"""package main
import "sync/atomic"
type Item struct{ n int }
type Owner struct{ slots []atomic.Pointer[Item] }
var global *Owner
func main(){global=&Owner{slots:make([]atomic.Pointer[Item],2)};println(global.slots[0].Load()==nil)}
""",{"stock Pointer fixed owner field slice has unproved source/IR use","stock Pointer fixed owner slice has unproved source/IR use","stock Pointer refuses an unsafe or by-value owner SSA value","stock Pointer refuses unsupported ordinary local storage","stock Pointer owner or containing record is address-only, not a value transfer","stock Pointer owner alias cannot enter an interface, conversion, or dynamic source route","stock Pointer ordinary scope refuses global owner or unsafe storage","stock Pointer owner pointer cannot escape as a return","stock Pointer ordinary scope requires checked concrete function signature"}),
      ("header-rebind",b"""package main
import "sync/atomic"
type Item struct{ n int }
type Owner struct{ slots []atomic.Pointer[Item] }
func main(){o:=&Owner{slots:make([]atomic.Pointer[Item],2)};o.slots[0].Store(&Item{n:3});alias:=o.slots;alias=make([]atomic.Pointer[Item],2);println(alias[0].Load()==nil)}
""",{"stock Pointer fixed owner field slice has unproved source/IR use","stock Pointer fixed owner slice has unproved source/IR use","stock Pointer refuses an unsafe or by-value owner SSA value","stock Pointer refuses unsupported ordinary local storage","stock Pointer owner or containing record is address-only, not a value transfer","stock Pointer owner alias cannot enter an interface, conversion, or dynamic source route","stock Pointer ordinary scope refuses global owner or unsafe storage","stock Pointer owner pointer cannot escape as a return","stock Pointer ordinary scope requires checked concrete function signature"}),
      ("field-subslice",b"""package main
import "sync/atomic"
type Item struct{ n int }
type Owner struct{ slots []atomic.Pointer[Item] }
func main(){o:=&Owner{slots:make([]atomic.Pointer[Item],2)};o.slots[0].Store(&Item{n:3});alias:=o.slots[1:];println(alias[0].Load()==nil)}
""",{"stock Pointer fixed owner field slice has unproved source/IR use","stock Pointer fixed owner slice has unproved source/IR use","stock Pointer refuses an unsafe or by-value owner SSA value","stock Pointer refuses unsupported ordinary local storage","stock Pointer owner or containing record is address-only, not a value transfer","stock Pointer owner alias cannot enter an interface, conversion, or dynamic source route","stock Pointer ordinary scope refuses global owner or unsafe storage","stock Pointer owner pointer cannot escape as a return","stock Pointer ordinary scope requires checked concrete function signature"}),
    ]
    receipts={}
    for name,main,wanted in controls:
        src=work/("adverse-source-"+name);src.mkdir()
        write(src/"go.mod",mod);write(src/"main.go",main)
        write(proof/"adverse"/name/"go.mod",mod);write(proof/"adverse"/name/"main.go",main)
        before=census(src)
        out=work/("adverse-output-"+name)
        diagnostic=proof/("adverse-"+name+".diagnostics.json")
        label="adverse-"+name
        code,_,err=capture(proof,label,[compiler,"translate","--source",src,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none","--diagnostics",diagnostic,"--diagnostic-scope","reachable","--out",out],repo,env,timeout=300)
        status=json.loads((proof/(label+".status.json")).read_bytes())
        report=json.loads(diagnostic.read_bytes()) if diagnostic.is_file() and not diagnostic.is_symlink() else None
        require(translation_failure(code,status["process_outcome"],err,report,set(before))=="SOURCE_REFUSED" and not out.exists(),"adverse source must be an actual checked refusal, not translated or run: "+name)
        reject=json.loads(err)
        require(reject["detail"] in wanted,"different actual checked owner-slice/copy/escape refusal: "+name)
        require(census(src)==before,"actual adverse source bytes changed")
        receipts[name]={"source":before,"exit":code,"reject":reject,"no_emitted_output":True,"native_started":False,"rust_started":False}
    emit(proof/"ADVERSE-SOURCE-RESULTS.json",receipts)
    return receipts

def source_stage(repo, proof, work):
    check_failure_classification()
    require(not proof.exists() and not work.exists(), "source proof must be fresh")
    proof.mkdir(); work.mkdir()
    src = work/"source"; src.mkdir()
    for name, (git, size) in PINS.items():
        path = repo/"testdata"/"typed_ir"/"atomic_pointer_field_slice_neutral"/name
        require(path.is_file() and not path.is_symlink(), "actual regular pinned input")
        raw = path.read_bytes()
        require(len(raw)==size and git_blob(raw)==git, "different actual source fixture bytes: "+name)
        write(src/name[:-4], raw)
        write(proof/"original"/name[:-4], raw)
    source_before = census(src)
    emit(proof/"SOURCE-INPUTS.json", source_before)
    env=go_environment()
    go=Path(shutil.which("go", path=env["PATH"]) or "").resolve(strict=True)
    raw,_=enforce(capture(proof,"go-version",[go,"version"],repo,env),"Go version")
    require(raw==b"go version go1.26.3 linux/amd64\n","different actual pinned Go executable")
    raw,_=enforce(capture(proof,"go-profile",[go,"env","-json","GOVERSION","GOOS","GOARCH","GOAMD64","GOFLAGS","GOEXPERIMENT","CGO_ENABLED"],repo,env),"Go profile")
    profile=json.loads(raw)
    require(profile=={"GOVERSION":"go1.26.3","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","GOFLAGS":"","GOEXPERIMENT":"","CGO_ENABLED":"0"},"different actual Go profile")
    compiler=work/"go2rust"
    enforce(capture(proof,"compiler-build",[go,"build","-trimpath","-buildvcs=false","-o",compiler,"."],repo,env,timeout=300),"current compiler build")
    compiler_pin=digest(compiler.read_bytes())
    emit(proof/"COMPILER.json",compiler_pin)
    enforce(capture(proof,"compiler-build-info",[go,"version","-m",compiler],repo,env),"compiler build info")
    out=proof/"emitted"
    diagnostics=proof/"SOURCE-DIAGNOSTICS.json"
    code,_,err=capture(proof,"translate",[compiler,"translate","--source",src,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none","--diagnostics",diagnostics,"--diagnostic-scope","reachable","--out",out],repo,env,timeout=300)
    require(census(src)==source_before,"actual immutable source input changed")
    if code != 0:
        process=json.loads((proof/"translate.status.json").read_bytes())["process_outcome"]
        diagnostic=None
        if diagnostics.is_file() and not diagnostics.is_symlink():
            try:
                diagnostic=json.loads(diagnostics.read_bytes())
            except (UnicodeDecodeError,json.JSONDecodeError):
                pass
        status=translation_failure(code,process,err,diagnostic,set(source_before))
        emit(proof/"STOP.json",{"schema":SCHEMA,"status":status,"stage":"actual_checked_ordinary_typed_ir_source",
                                  "exit":code,"process_outcome":process,"checked_diagnostic_corroborated":status=="SOURCE_REFUSED",
                                  "compiler":compiler_pin,"source":source_before,"emitted_output_exists":out.exists(),
                                  "native_started":False,"rust_started":False,"stderr":digest(err)})
        raise RuntimeError(status+"; no native/Rust work: "+err[-2000:].decode(errors="replace"))
    require(out.is_dir() and (out/"Cargo.toml").is_file() and (out/"Cargo.lock").is_file()
            and (out/"src"/"main.rs").is_file() and (out/"go2rust-manifest.json").is_file(),"genuine ordinary generated crate missing")
    manifest=json.loads((out/"go2rust-manifest.json").read_bytes())
    require(manifest.get("backend")=="typed-ir","different actual typed-IR backend receipt")
    emitted=census(out)
    require(any(n.endswith(".rs") for n in emitted),"actual generated Rust missing")
    emit(proof/"EMITTED-CENSUS.json",emitted)
    adverse=check_pointer_adverse(repo,proof,work,compiler,env,(src/"go.mod").read_bytes())
    require(census(src)==source_before and census(out)==emitted,"actual positive source/emitted bytes changed by adverse checks")
    emit(proof/"SOURCE-RESULT.json",{"schema":SCHEMA,"status":"ACTUAL_ORDINARY_SOURCE_EMITTED","compiler":compiler_pin,"source":source_before,"adverse_checked":len(adverse),
                                        "emitted":emitted,"native_started":False,"rust_started":False,"authored_ordinary_sequential_stock_atomic_pointer_field_slice_scope":True,"concurrency_claim":False,
                                        "storage_claim":False,"default_append_allocator_claim":False})

def runtime_stage(repo, proof, work):
    require((proof/"SOURCE-RESULT.json").is_file() and not (proof/"STOP.json").exists(),"actual source emission is mandatory")
    result=json.loads((proof/"SOURCE-RESULT.json").read_bytes())
    require(result.get("schema")==SCHEMA and result.get("status")=="ACTUAL_ORDINARY_SOURCE_EMITTED" and result.get("adverse_checked")==13,"different actual positive/adverse source result")
    adverse=json.loads((proof/"ADVERSE-SOURCE-RESULTS.json").read_bytes())
    require(set(adverse)=={"field-rebind","field-element-copy","field-element-store","field-append","field-copy","field-clear","owner-value-copy","opaque-owner","opaque-header","constructor-return","global-owner","header-rebind","field-subslice"} and all(r["no_emitted_output"] and not r["native_started"] and not r["rust_started"] for r in adverse.values()),"actual thirteen source-only adverse refusals required")
    src=work/"source"; out=proof/"emitted"
    source_before=result["source"]; emitted=result["emitted"]
    require(census(src)==source_before and census(out)==emitted,"different actual source or emitted bytes")
    rustup=Path(shutil.which("rustup") or "").resolve(strict=True)
    env={"PATH":"/usr/bin:/bin","HOME":os.environ["HOME"],"LC_ALL":"C","TZ":"UTC","RUSTUP_TOOLCHAIN":"1.93.1"}
    raw,_=enforce(capture(proof,"rustc-path",[rustup,"which","--toolchain","1.93.1","rustc"],work,env),"rustc path")
    rustc=Path(raw.decode().strip()).resolve(strict=True)
    raw,_=enforce(capture(proof,"cargo-path",[rustup,"which","--toolchain","1.93.1","cargo"],work,env),"cargo path")
    cargo=Path(raw.decode().strip()).resolve(strict=True)
    require(cargo.parent==rustc.parent,"different actual Rust toolchain")
    build_home=work/"rust-home"; build_home.mkdir()
    cargo_home=work/"cargo-home"; cargo_home.mkdir()
    tmp=work/"rust-tmp"; tmp.mkdir()
    target=work/"target"
    # The hosted /usr/bin and its /bin alias may contain Go. Supply
    # only the actual C linker driver and binutils needed for a stock
    # dependency-free Rust executable; keep all general system paths out.
    native_tools=work/"rust-native-tools"; native_tools.mkdir()
    native_tool_receipt={}
    for name in ("cc","as","ld"):
        original=Path("/usr/bin")/name
        tool=original.resolve(strict=True)
        require(tool.is_file() and os.access(tool,os.X_OK),"required actual native linker tool unavailable")
        (native_tools/name).symlink_to(tool)
        native_tool_receipt[name]={"path":str(tool),"sha256":digest(tool.read_bytes())}
    emit(proof/"rust-native-tools.json",native_tool_receipt)
    build_env={"PATH":str(rustc.parent)+":"+str(native_tools),"HOME":str(build_home),"CARGO_HOME":str(cargo_home),"RUSTC":str(rustc),
               "CARGO_TARGET_DIR":str(target),"CARGO_NET_OFFLINE":"true","TMPDIR":str(tmp),"LC_ALL":"C","TZ":"UTC"}
    require(shutil.which("go",path=build_env["PATH"]) is None,"Go present in Rust build PATH")
    raw,_=enforce(capture(proof,"rust-version",[rustc,"--version"],work,build_env),"Rust version")
    require(raw.startswith(b"rustc 1.93.1 "),"different actual Rust compiler")
    raw,_=enforce(capture(proof,"cargo-metadata",[cargo,"metadata","--offline","--locked","--format-version","1","--manifest-path",out/"Cargo.toml"],work,build_env),"Cargo metadata")
    meta=json.loads(raw)
    packages=meta["packages"]
    require(len(packages)==1 and packages[0]["name"]=="go2rust-output","unexpected dependency or crate target")
    targets=packages[0]["targets"]
    require(len(targets)==1 and targets[0]["kind"]==["bin"] and targets[0]["name"]=="go2rust-output"
            and Path(targets[0]["src_path"]).resolve()==(out/"src"/"main.rs").resolve(),"different actual single emitted binary")
    bins={}
    for mode in ("debug","release"):
        flags=["--release"] if mode=="release" else []
        enforce(capture(proof,mode+"-build",[cargo,"build","--offline","--locked","--bin","go2rust-output","--manifest-path",out/"Cargo.toml",*flags],work,build_env,timeout=300),mode+" fresh Rust build")
        elf=target/mode/"go2rust-output"; dep=target/mode/"go2rust-output.d"
        raw=elf.read_bytes(); require(raw.startswith(b"\x7fELF") and dep.is_file(),"actual Rust ELF and dep-info mandatory")
        write(proof/(mode+"-executable.bin"),raw)
        depraw=dep.read_bytes(); write(proof/(mode+".d"),depraw)
        prefix=str(elf)+": "
        matching=[line for line in depraw.decode().splitlines() if line.startswith(prefix)]
        require(len(matching)==1,"actual unique executable dep-info rule")
        linked={}
        for name in matching[0][len(prefix):].split():
            path=Path(name).resolve(strict=True)
            require(out.resolve() in path.parents,"unexpected linked source outside ordinary generated crate")
            rel=path.relative_to(out.resolve()).as_posix()
            require(rel in emitted and digest(path.read_bytes())==emitted[rel] and rel not in linked,"different actual linked generated file")
            linked[rel]=emitted[rel]
        require("src/main.rs" in linked,"actual emitted main is linked")
        emit(proof/(mode+"-linked.json"),linked)
        detached=work/(mode+"-detached"); detached.mkdir()
        exe=detached/"observer"; write(exe,raw); exe.chmod(0o500)
        bins[mode]=exe
    require(census(src)==source_before and census(out)==emitted,"actual immutable source or generated bytes changed")
    # Only now, after both genuine Rust builds, build and run the one new
    # authored Go fixture. No previously recorded native program is run.
    go_env=go_environment()
    go=Path(shutil.which("go",path=go_env["PATH"]) or "").resolve(strict=True)
    native=work/"native"
    enforce(capture(proof,"native-build",[go,"build","-trimpath","-buildvcs=false","-o",native,"."],src,go_env),"one fresh native build")
    write(proof/"native-executable.bin",native.read_bytes())
    run_home=work/"run-home"; run_home.mkdir()
    run_tmp=work/"run-tmp"; run_tmp.mkdir()
    empty=work/"empty-path"; empty.mkdir()
    run_env={"PATH":str(empty),"HOME":str(run_home),"TMPDIR":str(run_tmp),"LC_ALL":"C","TZ":"UTC"}
    native_out,native_err=enforce(capture(proof,"native-run",[native],work,run_env,timeout=30),"one fresh native observation")
    count=10
    require(native_out==b"" and len(native_err.split(b"\n"))==count+1 and native_err.endswith(b"\n"),"actual complete sequential typed atomic Pointer[T] rows")
    for mode,exe in bins.items():
        actual_out,actual_err=enforce(capture(proof,mode+"-run",[exe],exe.parent,run_env,timeout=30),mode+" detached Go-free observation")
        require(actual_out==native_out and actual_err==native_err,"actual "+mode+" differs from one new native ordinary baseline")
    # Independent source-level conditions, not a concurrency proof.
    expected=[
      "field-shape 3 3 true true true",
      "field-link true true true",
      "separate-owner true true true",
      "same-value-fail false true",
      "field-address true true true",
      "field-captured true true true",
      "field-loaded-alias true 47 47 24",
      "field-saved-clear true true true",
      "field-occupied-swap true true true",
      "field-header-clear true true true",
    ]
    exact=("\n".join(expected)+"\n").encode()
    require(native_err==exact,"actual sequential fixed record-field atomic.Pointer[T] owner-element slice backing/identity/alias/swap/CAS/capture semantics differ")
    require(census(src)==source_before and census(out)==emitted,"actual immutable source and emitted crate changed")
    emit(proof/"RESULT.json",{"schema":SCHEMA,"status":"PASS_ACTUAL_ORDINARY_SEQUENTIAL_STOCK_ATOMIC_POINTER_FIELD_SLICE","source":source_before,
                              "emitted":emitted,"raw_stdout":digest(native_out),"raw_stderr":digest(native_err),"observations":len(expected),
                              "fresh_native_runs":1,"fresh_rust_debug_release_runs":2,"adverse_source_only_refusals":13,"concurrency_claim":False,"storage_claim":False})

def main():
    parser=argparse.ArgumentParser()
    parser.add_argument("stage",choices=("source","runtime"))
    parser.add_argument("--repository",type=Path,required=True)
    parser.add_argument("--proof",type=Path,required=True)
    parser.add_argument("--work",type=Path,required=True)
    a=parser.parse_args()
    repo=a.repository.resolve(strict=True); proof=a.proof.absolute(); work=a.work.absolute()
    require(repo not in proof.parents and repo not in work.parents and proof!=work and proof not in work.parents and work not in proof.parents,
            "distinct out-of-repository fresh work and proof roots")
    if a.stage=="source":source_stage(repo,proof,work)
    else:runtime_stage(repo,proof,work)
if __name__=="__main__":
    main()
